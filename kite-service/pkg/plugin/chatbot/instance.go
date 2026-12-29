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
	// More than overwhelmedPings mentions and replies in overwhelmedWindow are
	// too much for it.
	overwhelmedPings    = 2
	overwhelmedWindow   = 3 * time.Second
	overwhelmedInterval = 30 * time.Minute
	// How many kaomojis from the personality the model gets to pick from.
	kaomojiIdeas = 14
)

// instance is the chatbot of one app.
type instance struct {
	p     *Plugin
	appID string
	// ctx ends when the plugin is turned off.
	ctx    context.Context
	cancel context.CancelFunc

	// lifeMu is held while the state, a person or a plan is changed.
	lifeMu sync.Mutex

	mu sync.Mutex
	// lastContext is from the last event, to write without one.
	lastContext    plugin.Context
	nextInitiative map[discord.GuildID]time.Time
	selfID         discord.UserID
	queues         map[discord.ChannelID]*queue
	lastReply      map[discord.UserID]time.Time
	// The times something may happen in a channel again.
	nextSpontaneous map[discord.ChannelID]time.Time
	nextNotice      map[discord.ChannelID]time.Time
	nextDigest      map[discord.ChannelID]time.Time
	nextOverwhelmed map[discord.ChannelID]time.Time
	nextSleepTalk   map[discord.ChannelID]time.Time
	nextEmbed       map[discord.ChannelID]time.Time
	nextMurmur      map[discord.ChannelID]time.Time
	// pestering are the times someone wrote while it's asleep, and recentTalk
	// what it said in its sleep.
	pestering  map[pester][]time.Time
	recentTalk []string
	// pings are the times of the last mentions and replies.
	pings          map[discord.ChannelID][]time.Time
	nextPrune      time.Time
	digesting      map[discord.ChannelID]bool
	recentKaomojis map[discord.ChannelID][]string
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
		nextInitiative:  make(map[discord.GuildID]time.Time),
		nextSpontaneous: make(map[discord.ChannelID]time.Time),
		nextNotice:      make(map[discord.ChannelID]time.Time),
		nextDigest:      make(map[discord.ChannelID]time.Time),
		nextOverwhelmed: make(map[discord.ChannelID]time.Time),
		nextSleepTalk:   make(map[discord.ChannelID]time.Time),
		nextEmbed:       make(map[discord.ChannelID]time.Time),
		nextMurmur:      make(map[discord.ChannelID]time.Time),
		pestering:       make(map[pester][]time.Time),
		pings:           make(map[discord.ChannelID][]time.Time),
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

// reads is whether it may handle messages from there. DMs have no server.
func (i *instance) reads(guildID discord.GuildID) bool {
	if !guildID.IsValid() {
		return i.p.cfg.DirectMessages && i.p.cfg.allowsApp(i.appID)
	}
	return i.allowed(guildID)
}

// settings returns the server's settings and its ID. For DMs, it's the first
// server from the config the user is a member of and the chatbot is on in, so
// nobody else can spend the host's money. If there's none, it's off.
func (i *instance) settings(ctx context.Context, c plugin.Context, guildID discord.GuildID, userID discord.UserID) (GuildSettings, discord.GuildID, error) {
	if guildID.IsValid() {
		settings, err := i.p.store.ChatbotGuild(ctx, i.appID, guildID)
		return settings, guildID, err
	}
	for _, s := range i.p.cfg.GuildIDs {
		id, err := discord.ParseSnowflake(s)
		if err != nil {
			continue
		}
		home := discord.GuildID(id)
		settings, err := i.p.store.ChatbotGuild(ctx, i.appID, home)
		if err != nil {
			return GuildSettings{}, 0, err
		}
		if !settings.Enabled {
			continue
		}
		// It also fails if the bot isn't in the server anymore, which mustn't
		// keep the others from counting.
		if member, err := c.Discord().Member(ctx, home, userID); err == nil && member != nil {
			return settings, home, nil
		} else if err != nil && !errors.Is(err, provider.ErrNotFound) {
			slog.Warn("Failed to check if a user can chat in direct messages", slog.String("app_id", i.appID), slog.String("error", err.Error()))
		}
	}
	return GuildSettings{}, 0, nil
}

func (i *instance) HandleEvent(c plugin.Context, event gateway.Event) error {
	switch e := event.(type) {
	case *gateway.MessageCreateEvent:
		if i.reads(e.GuildID) {
			i.keepContext(c)
			return i.handleMessage(c, e)
		}
	case *gateway.MessageUpdateEvent:
		// Discord also sends updates for link previews, without an author.
		if i.reads(e.GuildID) && e.Author.ID.IsValid() && !e.Author.Bot && e.EditedTimestamp.IsValid() {
			return i.p.store.EditChatbotMessage(c, i.appID, e.ID, redactSensitive(plainContent(&e.Message)))
		}
	case *gateway.MessageDeleteEvent:
		if i.reads(e.GuildID) {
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

	settings, home, err := i.settings(c, c, e.GuildID, e.Author.ID)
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

	pinged := slices.ContainsFunc(e.Mentions, func(u discord.GuildUser) bool { return u.ID == selfID }) ||
		(e.ReferencedMessage != nil && e.ReferencedMessage.Author.ID == selfID)
	msg := i.toMessage(&e.Message, e.Member, selfID)
	personality, _ := i.p.personality.get()
	pointed := e.GuildID.IsValid() && (pinged || personality.isCalled(msg.Content))
	// Everything in a DM is meant for it.
	direct := pointed || !e.GuildID.IsValid()
	answer := direct || (channel.Settings.Mode == ChannelModeAll && msg.Content != "")
	rest, err := i.p.rest(c)
	if err != nil {
		return err
	}
	uninvited := !answer && !rest.asleep && msg.Content != "" && i.joinsIn(e.ChannelID, channel.Settings)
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
		missed, err := i.meet(c, home, msg)
		if err != nil {
			return fmt.Errorf("failed to save who the chatbot met: %w", err)
		}
		if missed && !answer && !uninvited && !rest.asleep && msg.Content != "" {
			// It's glad to see them again, and says so if it may.
			if uninvited, err = i.countInitiative(c, home, settings, false); err != nil {
				return fmt.Errorf("failed to save chatbot state: %w", err)
			}
		}
		if direct && !rest.asleep {
			if err := i.feel(c, home, msg.Content); err != nil {
				return fmt.Errorf("failed to save chatbot state: %w", err)
			}
		}
	}
	if !answer && !uninvited {
		return nil
	}
	if rest.asleep {
		return i.sleepTalk(c, c, msg, direct, rest.wakeAt)
	}

	cooldown := i.p.cfg.Behavior.UserCooldown
	if settings.CooldownSeconds != nil {
		cooldown = time.Duration(*settings.CooldownSeconds) * time.Second
	}
	i.enqueue(c, request{
		msg:        msg,
		referenced: e.ReferencedMessage,
		direct:     direct,
		pointed:    pointed,
		uninvited:  uninvited,
		optedOut:   optedOut,
	}, cooldown)
	if pinged && e.GuildID.IsValid() && i.overwhelmed(e.ChannelID) && personality.Lines.Overwhelmed != "" {
		if _, err := send(c, c, e.ChannelID, 0, personality.escapeKaomojis(personality.Lines.Overwhelmed)); err != nil {
			return fmt.Errorf("failed to send the chatbot's notice: %w", err)
		}
	}
	return nil
}

// overwhelmed counts a mention or reply, and reports whether it's time to ask
// everyone to slow down.
func (i *instance) overwhelmed(channelID discord.ChannelID) bool {
	i.mu.Lock()
	now := i.p.now()
	pings := slices.DeleteFunc(i.pings[channelID], func(t time.Time) bool { return now.Sub(t) > overwhelmedWindow })
	pings = append(pings, now)
	i.pings[channelID] = pings
	i.mu.Unlock()
	return len(pings) > overwhelmedPings && i.passed(i.nextOverwhelmed, channelID, overwhelmedInterval)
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
	settings, home, err := i.settings(ctx, c, guildID, userID)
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

	left := -1
	if !guildID.IsValid() {
		if left, err = i.directLeft(ctx, channelID); err != nil {
			log.Error("Failed to count the chatbot's direct messages", slog.String("error", err.Error()))
			return
		}
		if left == 0 {
			i.sendDirectLimit(ctx, c, last.msg)
			return
		}
	}
	rest, err := i.p.rest(ctx)
	if err != nil {
		log.Error("Failed to check if the chatbot is tired", slog.String("error", err.Error()))
		return
	}

	started := i.p.now()
	stopTyping := i.showTyping(ctx, c, channelID)
	defer func() { stopTyping() }()

	if !channel.Tracked {
		if err := i.startTracking(ctx, c, channel, last.msg.ID); err != nil {
			log.Error("Failed to load the channel's messages for the chatbot", slog.String("error", err.Error()))
		}
	}
	personality, _ := i.p.personality.get()
	in, err := i.promptInput(ctx, c, b, channel, home, personality)
	if err != nil {
		log.Error("Failed to collect the chatbot's context", slog.String("error", err.Error()))
		return
	}
	in.Tired, in.LastDirect = rest.tired, left == 1
	i.mu.Lock()
	in.KaomojiIdeas = personality.kaomojiIdeas(kaomojiIdeas, i.recentKaomojis[channelID])
	i.mu.Unlock()
	prompt := buildPrompt(in, i.p.cfg.Context)

	i.mu.Lock()
	i.lastReply[userID] = i.p.now()
	i.mu.Unlock()

	usage := i.p.usageBase(guildID, channelID, userID, purposeChat, modelName)
	res, err := i.p.generate(ctx, i.appID, usage, prompt.Messages, i.p.cfg.Generation.MaxTokens)
	var question strings.Builder
	noted := last.msg
	for _, m := range in.Current {
		question.WriteString(m.Content + "\n")
		if birthdayWords.MatchString(m.Content) {
			noted = m
		}
	}
	var text, reaction string
	var notes []note
	// Some messages only need a reaction, but questions need words.
	wordless := false
	if err == nil {
		text, reaction = cutReaction(res.Text)
		text, notes = cutNotes(text, noted)
		text = cleanReply(text, personality, prompt.Names)
		wordless = text == "" && reaction != ""
		if wordless && strings.Contains(question.String(), "?") {
			wordless, text = false, personality.kaomoji("happy")
		}
		if wordless {
			i.pause(ctx, channelID, thinkingTime)
			stopTyping()
			if !i.react(ctx, c, last, reaction, personality) {
				// It can't react there, and silence would look rude.
				wordless, reaction, text = false, "", personality.kaomoji("happy")
			}
		}
		if text == "" && !wordless {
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
		var limit *errLimit
		if i.p.cfg.Sleep.Enabled && errors.As(err, &limit) {
			i.p.exhausted(limit)
			stopTyping()
			if !last.uninvited {
				if err := i.sleepTalk(ctx, c, last.msg, last.direct, i.p.wakeAfter(limit.until)); err != nil {
					log.Error("Failed to send the chatbot's notice", slog.String("error", err.Error()))
				}
			}
			return
		}
		log.Warn("The chatbot couldn't answer", slog.String("error", err.Error()))
		if last.direct {
			i.sendNotice(ctx, c, last, personality, err)
		}
		return
	}

	if !last.optedOut {
		if err := i.answered(ctx, home, userID); err != nil {
			log.Error("Failed to save who the chatbot answered", slog.String("error", err.Error()))
		}
		if i.learns(settings) {
			i.keepNotes(ctx, home, notes)
		}
	}
	if wordless {
		go i.maintain(c, guildID, home, channelID, last.msg.ID, settings)
		return
	}

	i.mu.Lock()
	recent := slices.Clone(i.recentKaomojis[channelID])
	i.mu.Unlock()
	text = personality.decorate(text, question.String(), settings.Kaomojis, recent)
	for _, span := range personality.kaomojiSpans(text) {
		recent = append(recent, text[span[0]:span[1]])
	}
	i.mu.Lock()
	i.recentKaomojis[channelID] = recent[max(0, len(recent)-12):]
	i.mu.Unlock()

	texts := []string{text}
	if i.p.cfg.Behavior.HumanTiming {
		texts = personality.splitTalk(text)
	}
	var parts []string
	for _, s := range texts {
		parts = append(parts, splitMessage(personality.escapeKaomojis(s), maxReplyParts-len(parts))...)
	}
	i.react(ctx, c, last, reaction, personality)
	for n, part := range parts {
		if n > 0 {
			started = i.p.now()
			stopTyping = i.showTyping(ctx, c, channelID)
		}
		i.pause(ctx, channelID, typingTime(part)-i.p.now().Sub(started))
		stopTyping()
		var replyTo discord.MessageID
		if n == 0 && !last.uninvited && guildID.IsValid() {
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
		i.saveReply(ctx, sent, guildID, channelID, last.msg.ID, personality.Name, unescape(part))
	}

	go i.maintain(c, guildID, home, channelID, last.msg.ID, settings)
}

// answered brings the chatbot and who it answered a bit closer.
func (i *instance) answered(ctx context.Context, home discord.GuildID, userID discord.UserID) error {
	return i.changePerson(ctx, home, userID, func(p *Person) {
		p.Replies++
		p.AwaySince = time.Time{}
		if today := i.p.local(i.p.now()); p.Birthday.on(today) {
			// It knew while it answered.
			p.Birthday.WishedYear = today.Year()
		}
	})
}

func (i *instance) learns(settings GuildSettings) bool {
	return i.p.cfg.Memory.Learn && (settings.Learn == nil || *settings.Learn)
}

func (i *instance) saveReply(ctx context.Context, sent *discord.Message, guildID discord.GuildID, channelID discord.ChannelID, replyTo discord.MessageID, name, content string) {
	err := i.p.store.SaveChatbotMessage(ctx, i.appID, Message{
		ID:         sent.ID,
		GuildID:    guildID,
		ChannelID:  channelID,
		AuthorID:   sent.Author.ID,
		AuthorName: name,
		FromSelf:   true,
		Content:    content,
		ReplyToID:  replyTo,
		CreatedAt:  sent.ID.Time().UTC(),
	})
	if err != nil {
		slog.Error("Failed to save the chatbot's reply", slog.String("app_id", i.appID), slog.String("error", err.Error()))
	}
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

// send sends a text that can only ping the given users.
func send(ctx context.Context, c plugin.Context, channelID discord.ChannelID, replyTo discord.MessageID, text string, ping ...discord.UserID) (*discord.Message, error) {
	data := api.SendMessageData{
		Content: text,
		// An empty list turns off every other mention in the text.
		AllowedMentions: &api.AllowedMentions{Parse: []api.AllowedMentionType{}, Users: ping, RepliedUser: option.False},
	}
	if len(ping) > 0 {
		data.AllowedMentions.RepliedUser = option.True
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
		// Discord leaves out the server here. DMs have none.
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

// promptInput collects what the model gets to know. home is the server, or for
// DMs the one the user is a member of.
func (i *instance) promptInput(ctx context.Context, c plugin.Context, b *batch, channel Channel, home discord.GuildID, p *Personality) (promptInput, error) {
	last := b.requests[len(b.requests)-1]
	in := promptInput{
		Personality:  p,
		DM:           !last.msg.GuildID.IsValid(),
		Summary:      channel.Summary,
		SummaryAt:    channel.SummaryUntil.Time(),
		Uninvited:    b.uninvited(),
		MamaID:       i.p.cfg.mamaID(),
		ChannelNames: make(map[discord.ChannelID]string),
		Now:          i.p.local(i.p.now()),
	}
	var err error
	if in.State, err = i.p.store.ChatbotState(ctx, i.appID, home); err != nil {
		return in, err
	}
	if in.Person, err = i.p.store.ChatbotPerson(ctx, i.appID, home, last.msg.AuthorID); err != nil {
		return in, err
	}
	var topic strings.Builder
	for _, r := range b.requests {
		m := r.msg
		if m.Content == "" {
			m.Content = "[mentions you without saying anything]"
			if in.DM {
				m.Content = "[sends you something without text]"
			}
		}
		in.Current = append(in.Current, m)
		topic.WriteString(m.Content + "\n")
	}
	in.AsksForAll = asksForAllMemories(topic.String())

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

	personal, err := i.recall(ctx, c, last.msg.GuildID, last.msg.ChannelID, home, last.msg.AuthorID)
	if err != nil {
		return in, err
	}
	server, err := i.recall(ctx, c, last.msg.GuildID, last.msg.ChannelID, home, 0)
	if err != nil {
		return in, err
	}
	limit := i.p.cfg.Memory.MaxRecalled
	if in.AsksForAll && in.MamaID.IsValid() {
		if i.p.cfg.isMama(last.msg.AuthorID) {
			limit = len(personal) + len(server)
		} else {
			// It can't tell what it doesn't get.
			personal, server = nil, nil
			in.Summary, in.FromAuthor = "", nil
		}
	}
	if !in.AsksForAll {
		personal = related(personal, topic.String(), i.p.cfg.Memory.UnrelatedPercent)
		server = related(server, topic.String(), i.p.cfg.Memory.UnrelatedPercent)
	}
	in.Personal, in.Server = recallMemories(personal, server, topic.String(), limit, i.p.now())
	return in, nil
}

// recall returns what can be brought up in a channel about a member, or about
// the server.
func (i *instance) recall(ctx context.Context, c plugin.Context, guildID discord.GuildID, channelID discord.ChannelID, home discord.GuildID, userID discord.UserID) ([]Memory, error) {
	visible := i.visibility(ctx, c, guildID, channelID)
	list, err := i.p.store.ChatbotMemories(ctx, i.appID, guildID, userID)
	now := i.p.now()
	list = slices.DeleteFunc(list, func(m Memory) bool { return !visible(m.ChannelID) || m.expired(now) })
	if err != nil || guildID.IsValid() {
		return list, err
	}
	// It's the same character in DMs, so it knows what everyone in the
	// server can. What's said in DMs never gets to the server.
	shared := i.visibility(ctx, c, home, 0)
	server, err := i.p.store.ChatbotMemories(ctx, i.appID, home, userID)
	return append(list, slices.DeleteFunc(server, func(m Memory) bool { return !shared(m.ChannelID) || m.expired(now) })...), err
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

// everyoneCanRead is false if in doubt, and for DMs.
func everyoneCanRead(ctx context.Context, c plugin.Context, guildID discord.GuildID, channelID discord.ChannelID) bool {
	if !guildID.IsValid() {
		return false
	}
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
func (i *instance) maintain(c plugin.Context, guildID, home discord.GuildID, channelID discord.ChannelID, until discord.MessageID, settings GuildSettings) {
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
		if err := i.p.store.DeleteExpiredChatbotMemories(i.ctx, i.appID, now); err != nil {
			slog.Error("Failed to forget old chatbot memories", slog.String("app_id", i.appID), slog.String("error", err.Error()))
		}
		if err := i.p.store.DeleteChatbotMessagesBefore(i.ctx, i.appID, now.AddDate(0, 0, -i.p.cfg.Memory.RetentionDays)); err != nil {
			slog.Error("Failed to delete old chatbot messages", slog.String("app_id", i.appID), slog.String("error", err.Error()))
		}
	}
	if busy {
		return
	}

	err := i.digest(c, guildID, home, channelID, until, settings)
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

func (i *instance) digest(c plugin.Context, guildID, home discord.GuildID, channelID discord.ChannelID, until discord.MessageID, settings GuildSettings) error {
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
	// One from before summaries were kept short is renewed right away.
	tooLong := len(messages) > 0 && estimateTokens(channel.Summary) > summaryTokens+50
	if len(messages) < cfg.Memory.SummaryEvery && !tooLong {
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
	learn := i.learns(settings)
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
	system, user := digestPrompt(personality.Name, channel.Summary, known, messages, cfg.Context, i.p.location)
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

	summary := truncateTokens(redactSensitive(cleanUntrusted(d.Summary)), min(cfg.Context.Summary, summaryTokens), false)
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
		if !m.UserID.IsValid() && !guildID.IsValid() {
			// DMs have no server to remember something about.
			continue
		}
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
	i.keepNotes(ctx, home, d.notes(messages))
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
