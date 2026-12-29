package chatbot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/chatbot/llm"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
)

const (
	typingInterval      = 8 * time.Second
	errorNoticeInterval = time.Minute
	limitNoticeInterval = time.Hour
	digestRetryInterval = 15 * time.Minute
	pruneInterval       = time.Hour
	maxReplyParts       = 3
	maxChainLength      = 8
)

// instance is the chatbot of one app.
type instance struct {
	p     *Plugin
	appID string
	// ctx ends when the plugin is turned off.
	ctx    context.Context
	cancel context.CancelFunc

	mu        sync.Mutex
	selfID    discord.UserID
	queues    map[discord.ChannelID]*queue
	lastReply map[discord.UserID]time.Time
	// The times something may happen in a channel again.
	nextSpontaneous map[discord.ChannelID]time.Time
	nextNotice      map[discord.ChannelID]time.Time
	nextDigest      map[discord.ChannelID]time.Time
	nextPrune       time.Time
	digesting       map[discord.ChannelID]bool
	recentKaomojis  map[discord.ChannelID][]string
	// lastProblem is why the last request failed, for /ai status.
	lastProblem   string
	lastProblemAt time.Time
}

func newInstance(p *Plugin, appID string) *instance {
	ctx, cancel := context.WithCancel(context.Background())
	return &instance{
		p:               p,
		appID:           appID,
		ctx:             ctx,
		cancel:          cancel,
		queues:          make(map[discord.ChannelID]*queue),
		lastReply:       make(map[discord.UserID]time.Time),
		nextSpontaneous: make(map[discord.ChannelID]time.Time),
		nextNotice:      make(map[discord.ChannelID]time.Time),
		nextDigest:      make(map[discord.ChannelID]time.Time),
		digesting:       make(map[discord.ChannelID]bool),
		recentKaomojis:  make(map[discord.ChannelID][]string),
	}
}

func (i *instance) Update(ctx context.Context, config plugin.ConfigValues) error { return nil }

func (i *instance) Close() error {
	i.cancel()
	return nil
}

func (i *instance) HandleComponent(c plugin.Context, event *gateway.InteractionCreateEvent) error {
	return nil
}

func (i *instance) HandleModal(c plugin.Context, event *gateway.InteractionCreateEvent) error {
	return nil
}

func (i *instance) allowed(guildID discord.GuildID) bool {
	return guildID.IsValid() && i.p.cfg.allowsApp(i.appID) && i.p.cfg.allowsGuild(guildID.String())
}

func (i *instance) HandleEvent(c plugin.Context, event gateway.Event) error {
	switch e := event.(type) {
	case *gateway.MessageCreateEvent:
		if i.allowed(e.GuildID) {
			return i.handleMessage(c, e)
		}
	case *gateway.MessageUpdateEvent:
		// Discord also sends updates for link previews, without an author.
		if i.allowed(e.GuildID) && e.Author.ID.IsValid() && !e.Author.Bot && e.EditedTimestamp.IsValid() {
			return i.p.store.EditChatbotMessage(c, i.appID, e.ID, redactSensitive(plainContent(&e.Message)))
		}
	case *gateway.MessageDeleteEvent:
		if i.allowed(e.GuildID) {
			i.dropQueued(e.ChannelID, e.ID)
			return i.p.store.DeleteChatbotMessages(c, i.appID, []discord.MessageID{e.ID})
		}
	case *gateway.MessageDeleteBulkEvent:
		if i.allowed(e.GuildID) {
			i.dropQueued(e.ChannelID, e.IDs...)
			return i.p.store.DeleteChatbotMessages(c, i.appID, e.IDs)
		}
	}
	return nil
}

func (i *instance) handleMessage(c plugin.Context, e *gateway.MessageCreateEvent) error {
	// Bots never get an answer, itself included, so two can't keep each other
	// going.
	if e.Author.Bot || e.WebhookID.IsValid() ||
		(e.Type != discord.DefaultMessage && e.Type != discord.InlinedReplyMessage) {
		return nil
	}

	settings, err := i.p.store.ChatbotGuild(c, i.appID, e.GuildID)
	if err != nil {
		return fmt.Errorf("failed to get chatbot settings: %w", err)
	}
	if !settings.Enabled {
		return nil
	}
	channel, err := i.p.store.ChatbotChannel(c, i.appID, e.GuildID, e.ChannelID)
	if err != nil {
		return fmt.Errorf("failed to get chatbot channel: %w", err)
	}
	if channel.Settings.Mode == ChannelModeOff {
		return nil
	}
	selfID, err := i.self(c)
	if err != nil {
		return err
	}

	direct := slices.ContainsFunc(e.Mentions, func(u discord.GuildUser) bool { return u.ID == selfID }) ||
		(e.ReferencedMessage != nil && e.ReferencedMessage.Author.ID == selfID)
	msg := i.toMessage(&e.Message, e.Member, selfID)
	answer := direct || (channel.Settings.Mode == ChannelModeAll && msg.Content != "")
	uninvited := !answer && msg.Content != "" && i.joinsIn(e.ChannelID, channel.Settings)
	if !answer && !uninvited && !channel.Tracked {
		// Channels it isn't part of are none of its business.
		return nil
	}

	optedOut, err := i.p.store.ChatbotOptedOut(c, i.appID, e.Author.ID)
	if err != nil {
		return fmt.Errorf("failed to get chatbot opt-out: %w", err)
	}
	if optedOut && !direct {
		return nil
	}
	if !optedOut {
		if err := i.p.store.SaveChatbotMessage(c, i.appID, msg); err != nil {
			return fmt.Errorf("failed to save chatbot message: %w", err)
		}
	}
	if !answer && !uninvited {
		return nil
	}

	cooldown := i.p.cfg.Behavior.UserCooldown
	if settings.CooldownSeconds != nil {
		cooldown = time.Duration(*settings.CooldownSeconds) * time.Second
	}
	i.enqueue(c, request{
		msg:        msg,
		referenced: e.ReferencedMessage,
		direct:     direct,
		uninvited:  uninvited,
		optedOut:   optedOut,
	}, cooldown)
	return nil
}

func (i *instance) toMessage(msg *discord.Message, member *discord.Member, selfID discord.UserID) Message {
	res := Message{
		ID:         msg.ID,
		GuildID:    msg.GuildID,
		ChannelID:  msg.ChannelID,
		AuthorID:   msg.Author.ID,
		AuthorName: cleanName(displayName(&msg.Author, member)),
		FromSelf:   msg.Author.ID == selfID,
		CreatedAt:  msg.ID.Time().UTC(),
	}
	if res.FromSelf {
		res.Content = unescape(cleanUntrusted(msg.Content))
	} else {
		res.Content = redactSensitive(plainContent(msg))
	}
	if msg.Reference != nil && msg.Type == discord.InlinedReplyMessage {
		res.ReplyToID = msg.Reference.MessageID
	}
	return res
}

func (i *instance) joinsIn(channelID discord.ChannelID, settings ChannelSettings) bool {
	if settings.SpontaneousPercent <= 0 || rand.IntN(100) >= settings.SpontaneousPercent {
		return false
	}
	return i.passed(i.nextSpontaneous, channelID, i.p.cfg.Behavior.SpontaneousCooldown)
}

// passed reports whether it's time for something again, and if so, sets when
// the next time is.
func (i *instance) passed(next map[discord.ChannelID]time.Time, channelID discord.ChannelID, interval time.Duration) bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	now := i.p.now()
	if now.Before(next[channelID]) {
		return false
	}
	next[channelID] = now.Add(interval)
	return true
}

func (i *instance) self(c plugin.Context) (discord.UserID, error) {
	i.mu.Lock()
	id := i.selfID
	i.mu.Unlock()
	if id.IsValid() {
		return id, nil
	}

	raw, err := c.Discord().APIRequest(c, provider.DiscordAPIRequest{Method: http.MethodGet, Path: "users/@me"})
	if err != nil {
		return 0, fmt.Errorf("failed to get the bot's user: %w", err)
	}
	var user discord.User
	if err := json.Unmarshal(raw, &user); err != nil || !user.ID.IsValid() {
		return 0, errors.New("failed to read the bot's user")
	}
	i.mu.Lock()
	i.selfID = user.ID
	i.mu.Unlock()
	return user.ID, nil
}

// respond answers a batch of messages.
func (i *instance) respond(c plugin.Context, b *batch) {
	ctx := i.ctx
	last := b.requests[len(b.requests)-1]
	guildID, channelID, userID := last.msg.GuildID, last.msg.ChannelID, last.msg.AuthorID
	log := slog.With(slog.String("app_id", i.appID), slog.String("channel_id", channelID.String()))

	// These may have changed while the messages waited.
	settings, err := i.p.store.ChatbotGuild(ctx, i.appID, guildID)
	if err != nil || !settings.Enabled {
		return
	}
	channel, err := i.p.store.ChatbotChannel(ctx, i.appID, guildID, channelID)
	if err != nil || channel.Settings.Mode == ChannelModeOff {
		return
	}
	modelName := i.p.modelName(settings)
	if problem := i.p.models[modelName].problem; problem != "" {
		i.setProblem(problem)
		return
	}

	stopTyping := i.showTyping(ctx, c, channelID)
	defer stopTyping()

	if !channel.Tracked {
		if err := i.startTracking(ctx, c, channel, last.msg.ID); err != nil {
			log.Error("Failed to load the channel's messages for the chatbot", slog.String("error", err.Error()))
		}
	}
	personality, _ := i.p.personality.get()
	in, err := i.promptInput(ctx, c, b, channel, personality)
	if err != nil {
		log.Error("Failed to collect the chatbot's context", slog.String("error", err.Error()))
		return
	}
	prompt := buildPrompt(in, i.p.cfg.Context)

	i.mu.Lock()
	i.lastReply[userID] = i.p.now()
	i.mu.Unlock()

	usage := i.p.usageBase(guildID, channelID, userID, purposeChat, modelName)
	res, err := i.p.generate(ctx, i.appID, usage, prompt.Messages, i.p.cfg.Generation.MaxTokens)
	var text string
	if err == nil {
		text = cleanReply(res.Text, personality, prompt.Names)
		if text == "" {
			err = &llm.Error{Kind: llm.ErrorResponse, Message: "nothing was left of the answer"}
		} else if leaksRules(text, personality) {
			err = &llm.Error{Kind: llm.ErrorResponse, Message: "the answer repeated the instructions"}
		}
	}
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		i.setProblem(err.Error())
		log.Warn("The chatbot couldn't answer", slog.String("error", err.Error()))
		if last.direct {
			i.sendNotice(ctx, c, last, personality, err)
		}
		return
	}

	i.mu.Lock()
	recent := slices.Clone(i.recentKaomojis[channelID])
	i.mu.Unlock()
	var question strings.Builder
	for _, m := range in.Current {
		question.WriteString(m.Content + "\n")
	}
	text = personality.decorate(text, question.String(), settings.Kaomojis, recent)
	for _, span := range personality.kaomojiSpans(text) {
		recent = append(recent, text[span[0]:span[1]])
	}
	i.mu.Lock()
	i.recentKaomojis[channelID] = recent[max(0, len(recent)-4):]
	i.mu.Unlock()

	stopTyping()
	for n, part := range splitMessage(personality.escapeKaomojis(text), maxReplyParts) {
		var replyTo discord.MessageID
		if n == 0 && last.direct {
			replyTo = last.msg.ID
		}
		sent, err := send(ctx, c, channelID, replyTo, part)
		if err != nil {
			i.setProblem("Discord didn't take the reply")
			log.Error("Failed to send the chatbot's reply", slog.String("error", err.Error()))
			return
		}
		if last.optedOut || sent == nil {
			// The reply may repeat what they said.
			continue
		}
		err = i.p.store.SaveChatbotMessage(ctx, i.appID, Message{
			ID:         sent.ID,
			GuildID:    guildID,
			ChannelID:  channelID,
			AuthorID:   sent.Author.ID,
			AuthorName: personality.Name,
			FromSelf:   true,
			Content:    unescape(part),
			ReplyToID:  last.msg.ID,
			CreatedAt:  sent.ID.Time().UTC(),
		})
		if err != nil {
			log.Error("Failed to save the chatbot's reply", slog.String("error", err.Error()))
		}
	}

	go i.maintain(c, guildID, channelID, last.msg.ID, settings)
}

func (i *instance) setProblem(problem string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.lastProblem, i.lastProblemAt = problem, i.p.now()
}

// sendNotice says that there's no answer, but not each time.
func (i *instance) sendNotice(ctx context.Context, c plugin.Context, r request, p *Personality, err error) {
	line, interval := p.Lines.Error, errorNoticeInterval
	var limit *errLimit
	if errors.As(err, &limit) {
		line, interval = p.Lines.Limit, limitNoticeInterval
	}
	if line == "" || !i.passed(i.nextNotice, r.msg.ChannelID, interval) {
		return
	}
	if _, err := send(ctx, c, r.msg.ChannelID, r.msg.ID, p.escapeKaomojis(line)); err != nil {
		slog.Error("Failed to send the chatbot's notice", slog.String("app_id", i.appID), slog.String("error", err.Error()))
	}
}

func send(ctx context.Context, c plugin.Context, channelID discord.ChannelID, replyTo discord.MessageID, text string) (*discord.Message, error) {
	data := api.SendMessageData{
		Content: text,
		// An empty list turns off every mention in the text.
		AllowedMentions: &api.AllowedMentions{Parse: []api.AllowedMentionType{}, RepliedUser: option.False},
	}
	if replyTo.IsValid() {
		data.Reference = &discord.MessageReference{MessageID: replyTo}
	}
	msg, err := c.Discord().CreateMessage(ctx, channelID, data)
	var httpErr *httputil.HTTPError
	if replyTo.IsValid() && errors.As(err, &httpErr) && httpErr.Status == http.StatusBadRequest {
		// The message was deleted in the meantime.
		data.Reference = nil
		msg, err = c.Discord().CreateMessage(ctx, channelID, data)
	}
	return msg, err
}

// showTyping shows the typing indicator until the returned function is called.
func (i *instance) showTyping(ctx context.Context, c plugin.Context, channelID discord.ChannelID) func() {
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		ticker := time.NewTicker(typingInterval)
		defer ticker.Stop()
		for ctx.Err() == nil {
			// It's only decoration, so errors don't matter.
			_, _ = c.Discord().APIRequest(ctx, provider.DiscordAPIRequest{
				Method: http.MethodPost,
				Path:   "channels/" + channelID.String() + "/typing",
			})
			select {
			case <-ctx.Done():
			case <-ticker.C:
			}
		}
	}()
	return cancel
}

// startTracking begins to keep the channel's messages, with the last ones from
// before, so the chatbot knows what's going on when it's first asked.
func (i *instance) startTracking(ctx context.Context, c plugin.Context, channel Channel, before discord.MessageID) error {
	if err := i.p.store.TrackChatbotChannel(ctx, i.appID, channel.GuildID, channel.ID); err != nil {
		return err
	}
	selfID, err := i.self(c)
	if err != nil {
		return err
	}
	raw, err := c.Discord().APIRequest(ctx, provider.DiscordAPIRequest{
		Method: http.MethodGet,
		Path:   fmt.Sprintf("channels/%s/messages?limit=%d&before=%s", channel.ID, i.p.cfg.Context.ChannelMessages, before),
	})
	if err != nil {
		return err
	}
	var messages []discord.Message
	if err := json.Unmarshal(raw, &messages); err != nil {
		return err
	}

	optedOut := make(map[discord.UserID]bool)
	for _, m := range messages {
		if m.ID <= channel.ClearedUntil || m.WebhookID.IsValid() || (m.Author.Bot && m.Author.ID != selfID) ||
			(m.Type != discord.DefaultMessage && m.Type != discord.InlinedReplyMessage) {
			continue
		}
		out, ok := optedOut[m.Author.ID]
		if !ok {
			if out, err = i.p.store.ChatbotOptedOut(ctx, i.appID, m.Author.ID); err != nil {
				return err
			}
			optedOut[m.Author.ID] = out
		}
		// Discord leaves out the server here.
		m.GuildID = channel.GuildID
		msg := i.toMessage(&m, nil, selfID)
		if out || msg.Content == "" {
			continue
		}
		if err := i.p.store.SaveChatbotMessage(ctx, i.appID, msg); err != nil {
			return err
		}
	}
	return nil
}

func (i *instance) promptInput(ctx context.Context, c plugin.Context, b *batch, channel Channel, p *Personality) (promptInput, error) {
	last := b.requests[len(b.requests)-1]
	in := promptInput{
		Personality:  p,
		Summary:      channel.Summary,
		Uninvited:    b.uninvited(),
		ChannelNames: make(map[discord.ChannelID]string),
	}
	var topic strings.Builder
	for _, r := range b.requests {
		if r.msg.AuthorID == last.msg.AuthorID {
			m := r.msg
			if m.Content == "" {
				m.Content = "[mentions you without saying anything]"
			}
			in.Current = append(in.Current, m)
			topic.WriteString(m.Content + "\n")
		}
	}

	cfg := i.p.cfg.Context
	history, err := i.p.store.ChatbotMessages(ctx, i.appID, last.msg.ChannelID, last.msg.ID, cfg.ChannelMessages)
	if err != nil {
		return in, err
	}
	in.History = history
	for _, m := range history[:min(5, len(history))] {
		topic.WriteString(m.Content + "\n")
	}

	if in.Chain, err = i.replyChain(ctx, last, history); err != nil {
		return in, err
	}

	visible := i.visibility(ctx, c, last.msg.GuildID, last.msg.ChannelID)
	if !last.optedOut {
		if in.FromAuthor, err = i.authorMessages(ctx, last.msg, topic.String(), history, visible); err != nil {
			return in, err
		}
		for _, m := range in.FromAuthor {
			if _, ok := in.ChannelNames[m.ChannelID]; !ok && m.ChannelID != last.msg.ChannelID {
				if ch, err := c.Discord().Channel(ctx, m.ChannelID); err == nil && ch != nil {
					in.ChannelNames[m.ChannelID] = ch.Name
				}
			}
		}
	}

	recall := func(userID discord.UserID) ([]Memory, error) {
		list, err := i.p.store.ChatbotMemories(ctx, i.appID, last.msg.GuildID, userID)
		return slices.DeleteFunc(list, func(m Memory) bool { return !visible(m.ChannelID) }), err
	}
	personal, err := recall(last.msg.AuthorID)
	if err != nil {
		return in, err
	}
	server, err := recall(0)
	if err != nil {
		return in, err
	}
	in.Personal, in.Server = recallMemories(personal, server, topic.String(), i.p.cfg.Memory.MaxRecalled, i.p.now())
	return in, nil
}

// replyChain follows what the message replies to, nearest first.
func (i *instance) replyChain(ctx context.Context, r request, history []Message) ([]Message, error) {
	var chain []Message
	for id := r.msg.ReplyToID; id.IsValid() && len(chain) < maxChainLength; {
		var next *Message
		if n := slices.IndexFunc(history, func(m Message) bool { return m.ID == id }); n >= 0 {
			next = &history[n]
		} else {
			var err error
			if next, err = i.p.store.ChatbotMessage(ctx, i.appID, r.msg.ChannelID, id); err != nil {
				return nil, err
			}
		}
		if next == nil && len(chain) == 0 && r.referenced != nil {
			// Too old to be stored, but Discord sent it along.
			out, err := i.p.store.ChatbotOptedOut(ctx, i.appID, r.referenced.Author.ID)
			if err != nil {
				return nil, err
			}
			if !out {
				i.mu.Lock()
				selfID := i.selfID
				i.mu.Unlock()
				m := i.toMessage(r.referenced, nil, selfID)
				next = &m
			}
		}
		if next == nil {
			break
		}
		chain = append(chain, *next)
		id = next.ReplyToID
	}
	return chain, nil
}

// authorMessages are older messages of the author that fit the topic, newest
// first, also from other channels everyone can read.
func (i *instance) authorMessages(ctx context.Context, msg Message, topic string, history []Message, visible func(discord.ChannelID) bool) ([]Message, error) {
	limit := i.p.cfg.Context.AuthorMessages
	if limit == 0 {
		return nil, nil
	}
	list, err := i.p.store.ChatbotAuthorMessages(ctx, i.appID, msg.GuildID, msg.AuthorID, msg.ID, 200)
	if err != nil {
		return nil, err
	}
	topicTerms := terms(topic)
	type scored struct {
		Message
		score float64
	}
	var found []scored
	for _, m := range list {
		if slices.ContainsFunc(history, func(h Message) bool { return h.ID == m.ID }) || !visible(m.ChannelID) {
			continue
		}
		if score := overlap(terms(m.Content), topicTerms); score > 0 {
			found = append(found, scored{m, score})
		}
	}
	slices.SortStableFunc(found, func(a, b scored) int {
		switch {
		case a.score > b.score:
			return -1
		case a.score < b.score:
			return 1
		}
		return 0
	})
	var res []Message
	for _, s := range found[:min(limit, len(found))] {
		res = append(res, s.Message)
	}
	slices.SortFunc(res, func(a, b Message) int {
		if a.ID > b.ID {
			return -1
		}
		return 1
	})
	return res, nil
}

// visibility returns whether something from a channel can be brought up in the
// channel here. It's checked each time, as channels can become private.
func (i *instance) visibility(ctx context.Context, c plugin.Context, guildID discord.GuildID, here discord.ChannelID) func(discord.ChannelID) bool {
	known := map[discord.ChannelID]bool{0: true, here: true}
	return func(channelID discord.ChannelID) bool {
		res, ok := known[channelID]
		if !ok {
			res = i.shares(ctx, c, guildID, channelID)
			known[channelID] = res
		}
		return res
	}
}

// shares is whether what's said in a channel can be brought up elsewhere in
// the server.
func (i *instance) shares(ctx context.Context, c plugin.Context, guildID discord.GuildID, channelID discord.ChannelID) bool {
	channel, err := i.p.store.ChatbotChannel(ctx, i.appID, guildID, channelID)
	if err != nil {
		return false
	}
	switch channel.Settings.Sharing {
	case SharingShared:
		return true
	case SharingIsolated:
		return false
	}
	return everyoneCanRead(ctx, c, guildID, channelID)
}

// everyoneCanRead is false if in doubt.
func everyoneCanRead(ctx context.Context, c plugin.Context, guildID discord.GuildID, channelID discord.ChannelID) bool {
	channel, err := c.Discord().Channel(ctx, channelID)
	if err != nil || channel == nil || channel.GuildID != guildID {
		return false
	}
	switch channel.Type {
	case discord.GuildPrivateThread:
		return false
	case discord.GuildPublicThread, discord.GuildAnnouncementThread:
		channel, err = c.Discord().Channel(ctx, channel.ParentID)
		if err != nil || channel == nil {
			return false
		}
	}
	if channel.NSFW {
		return false
	}

	everyone, err := c.Discord().Role(ctx, guildID, discord.RoleID(guildID))
	if err != nil || everyone == nil {
		return false
	}
	canRead := everyone.Permissions&(discord.PermissionViewChannel|discord.PermissionAdministrator) != 0
	for _, o := range channel.Overwrites {
		if o.ID != discord.Snowflake(guildID) || o.Type != discord.OverwriteRole {
			continue
		}
		if o.Deny&discord.PermissionViewChannel != 0 {
			canRead = false
		}
		if o.Allow&discord.PermissionViewChannel != 0 {
			canRead = true
		}
	}
	return canRead
}

// maintain runs after a reply: it updates the summary and memories once there
// are enough new messages, and deletes old messages.
func (i *instance) maintain(c plugin.Context, guildID discord.GuildID, channelID discord.ChannelID, until discord.MessageID, settings GuildSettings) {
	i.mu.Lock()
	now := i.p.now()
	prune := i.p.cfg.Memory.RetentionDays > 0 && !now.Before(i.nextPrune)
	if prune {
		i.nextPrune = now.Add(pruneInterval)
	}
	busy := i.digesting[channelID] || now.Before(i.nextDigest[channelID])
	if !busy {
		i.digesting[channelID] = true
	}
	i.mu.Unlock()

	if prune {
		if err := i.p.store.DeleteChatbotMessagesBefore(i.ctx, i.appID, now.AddDate(0, 0, -i.p.cfg.Memory.RetentionDays)); err != nil {
			slog.Error("Failed to delete old chatbot messages", slog.String("app_id", i.appID), slog.String("error", err.Error()))
		}
	}
	if busy {
		return
	}

	err := i.digest(c, guildID, channelID, until, settings)
	i.mu.Lock()
	delete(i.digesting, channelID)
	if err != nil {
		// The old summary stays, so there's no hurry.
		i.nextDigest[channelID] = i.p.now().Add(digestRetryInterval)
	}
	i.mu.Unlock()
	if err != nil && i.ctx.Err() == nil {
		slog.Warn("Failed to update the chatbot's memory", slog.String("app_id", i.appID), slog.String("error", err.Error()))
	}
}

func (i *instance) digest(c plugin.Context, guildID discord.GuildID, channelID discord.ChannelID, until discord.MessageID, settings GuildSettings) error {
	ctx := i.ctx
	cfg := i.p.cfg
	channel, err := i.p.store.ChatbotChannel(ctx, i.appID, guildID, channelID)
	if err != nil {
		return err
	}
	messages, err := i.p.store.ChatbotMessages(ctx, i.appID, channelID, until, 100)
	if err != nil {
		return err
	}
	messages = slices.DeleteFunc(messages, func(m Message) bool { return m.ID <= channel.SummaryUntil })
	if len(messages) < cfg.Memory.SummaryEvery {
		return nil
	}
	slices.Reverse(messages)

	// What's known, without what can't be brought up in this channel.
	visible := i.visibility(ctx, c, guildID, channelID)
	var known []Memory
	authors := []discord.UserID{0}
	for _, m := range messages {
		if !m.FromSelf && !slices.Contains(authors, m.AuthorID) {
			authors = append(authors, m.AuthorID)
		}
	}
	learn := cfg.Memory.Learn && (settings.Learn == nil || *settings.Learn)
	if learn {
		for _, id := range authors {
			list, err := i.p.store.ChatbotMemories(ctx, i.appID, guildID, id)
			if err != nil {
				return err
			}
			for _, m := range list[:min(10, len(list))] {
				if visible(m.ChannelID) {
					known = append(known, m)
				}
			}
		}
	}

	personality, _ := i.p.personality.get()
	system, user := digestPrompt(personality.Name, channel.Summary, known, messages, cfg.Context)
	usage := i.p.usageBase(guildID, channelID, 0, purposeMemory, i.p.modelName(settings))
	// Room for the summary and the facts.
	res, err := i.p.generate(ctx, i.appID, usage, []llm.Message{
		{Role: llm.RoleSystem, Content: system},
		{Role: llm.RoleUser, Content: user},
	}, cfg.Context.Summary+400)
	if err != nil {
		return err
	}
	d, err := parseDigest(res.Text)
	if err != nil {
		return err
	}

	summary := truncateTokens(redactSensitive(cleanUntrusted(d.Summary)), cfg.Context.Summary, false)
	last := messages[len(messages)-1].ID
	if err := i.p.store.SetChatbotChannelSummary(ctx, i.appID, channelID, summary, channel.SummaryUntil, last); err != nil {
		return err
	}
	if !learn {
		return nil
	}

	for _, n := range d.Outdated[:min(5, len(d.Outdated))] {
		// What someone asked to remember only goes when someone asks.
		if n >= 1 && n <= len(known) && !known[n-1].Explicit {
			if err := i.p.store.DeleteChatbotMemory(ctx, i.appID, guildID, known[n-1].UserID, known[n-1].ID); err != nil {
				return err
			}
		}
	}
	for _, m := range d.memories(messages, cfg.Memory.MinConfidence, i.p.now()) {
		if m.UserID.IsValid() {
			// They may have opted out in the meantime.
			if out, err := i.p.store.ChatbotOptedOut(ctx, i.appID, m.UserID); err != nil || out {
				continue
			}
		}
		if err := i.p.remember(ctx, i.appID, m); err != nil && !errors.Is(err, errMemoryFull) {
			return err
		}
	}
	return nil
}

var errMemoryFull = errors.New("there's no room for more memories")

// remember saves a memory. It replaces one that says the same, or if there are
// too many, the least useful learned one.
func (p *Plugin) remember(ctx context.Context, appID string, m Memory) error {
	list, err := p.store.ChatbotMemories(ctx, appID, m.GuildID, m.UserID)
	if err != nil {
		return err
	}
	for _, old := range list {
		// Not one from another channel, which may be private.
		if old.ChannelID != m.ChannelID || !similar(old.Content, m.Content) {
			continue
		}
		if old.Explicit && !m.Explicit {
			return nil
		}
		m.ID, m.CreatedAt = old.ID, old.CreatedAt
		m.Confidence = max(m.Confidence, old.Confidence)
		return p.store.SaveChatbotMemory(ctx, appID, m)
	}

	limit := p.cfg.Memory.PerMember
	if !m.UserID.IsValid() {
		limit = p.cfg.Memory.PerServer
	}
	if len(list) >= limit {
		worst, ok := evict(list, p.now())
		if !ok {
			return errMemoryFull
		}
		if err := p.store.DeleteChatbotMemory(ctx, appID, m.GuildID, m.UserID, worst.ID); err != nil {
			return err
		}
	}
	m.ID = newMemoryID()
	return p.store.SaveChatbotMemory(ctx, appID, m)
}
