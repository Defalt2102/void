package chatbot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
)

const (
	initiativeInterval = 5 * time.Minute
	// The least time between two messages nobody asked for.
	initiativeGap = 3 * time.Hour
	// How long to wait after one that didn't work out.
	initiativeRetry = 30 * time.Minute
	// Asking how something went makes no sense much later.
	planExpiry = 36 * time.Hour
	starterGap = 48 * time.Hour
	// Starters come at a random time, on average after this many tries.
	starterTries = 12
	// More than any admin should want.
	maxInitiatives = 5

	latestMessage = discord.MessageID(math.MaxInt64)
)

// errSkipped is returned if the model found that there's nothing to say.
var errSkipped = errors.New("there's nothing to say")

// keepContext remembers how to reach Discord, and starts to look for reasons
// to write. Plugins only get that with an event, so it takes one after a start.
func (i *instance) keepContext(c plugin.Context) {
	i.mu.Lock()
	defer i.mu.Unlock()
	first := i.lastContext == nil
	i.lastContext = c
	if first && i.p.cfg.Initiative.PerDay > 0 && i.ctx.Err() == nil {
		go i.live()
	}
}

func (i *instance) live() {
	ticker := time.NewTicker(initiativeInterval)
	defer ticker.Stop()
	for {
		select {
		case <-i.ctx.Done():
			return
		case <-ticker.C:
		}
		i.mu.Lock()
		c := i.lastContext
		i.mu.Unlock()
		for _, s := range i.p.cfg.GuildIDs {
			if id, err := discord.ParseSnowflake(s); err == nil {
				i.initiateSafely(c, discord.GuildID(id))
			}
		}
	}
}

// initiateSafely keeps a bug from taking down all apps of the service.
func (i *instance) initiateSafely(c plugin.Context, guildID discord.GuildID) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("The chatbot panicked", slog.String("app_id", i.appID), slog.Any("error", r), slog.String("stack", string(debug.Stack())))
		}
	}()
	err := i.initiate(i.ctx, c, guildID)
	if err == nil {
		return
	}
	i.mu.Lock()
	i.nextInitiative[guildID] = i.p.now().Add(initiativeRetry)
	i.mu.Unlock()
	if !errors.Is(err, errSkipped) && i.ctx.Err() == nil {
		slog.Warn("The chatbot couldn't write by itself", slog.String("app_id", i.appID), slog.String("error", err.Error()))
	}
}

// initiativeLimit is how many messages a day it may write by itself.
func (p *Plugin) initiativeLimit(settings GuildSettings) int {
	if p.cfg.Initiative.PerDay <= 0 {
		return 0
	}
	if settings.Initiative != nil {
		return min(*settings.Initiative, maxInitiatives)
	}
	return p.cfg.Initiative.PerDay
}

// initiativesToday is how many of them it already wrote.
func (p *Plugin) initiativesToday(s GuildState) int {
	if s.InitiativeDay != p.local(p.now()).Format(time.DateOnly) {
		return 0
	}
	return s.Initiatives
}

// countInitiative uses up one of the day, and returns false if there's none.
func (i *instance) countInitiative(ctx context.Context, guildID discord.GuildID, settings GuildSettings, starter bool) (ok bool, err error) {
	err = i.changeState(ctx, guildID, func(s *GuildState) {
		n := i.p.initiativesToday(*s)
		if ok = n < i.p.initiativeLimit(settings); !ok {
			return
		}
		now := i.p.now()
		s.InitiativeDay, s.Initiatives, s.LastInitiative = i.p.local(now).Format(time.DateOnly), n+1, now
		if starter {
			s.LastStarter = now
		}
	})
	return ok && err == nil, err
}

func (c InitiativeConfig) quiet(hour int) bool {
	if c.QuietFrom > c.QuietUntil {
		return hour >= c.QuietFrom || hour < c.QuietUntil
	}
	return hour >= c.QuietFrom && hour < c.QuietUntil
}

// initiate writes at most one message, if there's a reason to: a birthday,
// something to ask about, or that it has been quiet.
func (i *instance) initiate(ctx context.Context, c plugin.Context, guildID discord.GuildID) error {
	settings, err := i.p.store.ChatbotGuild(ctx, i.appID, guildID)
	if err != nil || !settings.Enabled || i.p.models[i.p.modelName(settings)].problem != "" {
		return err
	}
	rest, err := i.p.rest(ctx)
	if err != nil || rest.asleep {
		return err
	}
	now := i.p.now()
	local := i.p.local(now)
	state, err := i.p.store.ChatbotState(ctx, i.appID, guildID)
	if err != nil {
		return err
	}
	i.mu.Lock()
	retry := i.nextInitiative[guildID]
	i.mu.Unlock()
	if i.p.cfg.Initiative.quiet(local.Hour()) || now.Before(retry) ||
		i.p.initiativesToday(state) >= i.p.initiativeLimit(settings) || now.Sub(state.LastInitiative) < initiativeGap {
		return nil
	}

	if done, err := i.congratulate(ctx, c, guildID, settings, state); done || err != nil {
		return err
	}
	if done, err := i.followUp(ctx, c, guildID, settings, state); done || err != nil {
		return err
	}
	return i.startTalking(ctx, c, guildID, settings, state)
}

// isMember is false for people who left, who aren't written to.
func isMember(ctx context.Context, c plugin.Context, guildID discord.GuildID, userID discord.UserID) (bool, error) {
	member, err := c.Discord().Member(ctx, guildID, userID)
	if errors.Is(err, provider.ErrNotFound) {
		return false, nil
	}
	return err == nil && member != nil, err
}

func (i *instance) congratulate(ctx context.Context, c plugin.Context, guildID discord.GuildID, settings GuildSettings, state GuildState) (bool, error) {
	list, err := i.p.store.ChatbotBirthdays(ctx, i.appID, guildID)
	if err != nil {
		return false, err
	}
	today := i.p.local(i.p.now())
	var public []Person
	for _, p := range list {
		if !p.Birthday.on(today) || p.Birthday.WishedYear >= today.Year() {
			continue
		}
		if member, err := isMember(ctx, c, guildID, p.UserID); err != nil {
			return false, err
		} else if !member {
			continue
		}
		if !p.Birthday.DM && i.shares(ctx, c, guildID, p.Birthday.ChannelID) {
			public = append(public, p)
			continue
		}
		// Not everyone knows about it, so it stays where they said it.
		where := place{guildID: guildID, channelID: p.Birthday.ChannelID, dm: p.Birthday.DM}
		return true, i.wish(ctx, c, guildID, where, []Person{p}, settings, state)
	}
	if len(public) == 0 {
		return false, nil
	}
	channelID, _, err := i.homeChannel(ctx, c, guildID)
	if err != nil {
		return false, err
	}
	if !channelID.IsValid() {
		channelID = public[0].Birthday.ChannelID
	}
	// Everyone in one message, or the day's limit could leave someone out.
	return true, i.wish(ctx, c, guildID, place{guildID: guildID, channelID: channelID}, public[:min(10, len(public))], settings, state)
}

func (i *instance) wish(ctx context.Context, c plugin.Context, guildID discord.GuildID, where place, people []Person, settings GuildSettings, state GuildState) error {
	var names []string
	var ids []discord.UserID
	for _, p := range people {
		names, ids = append(names, cleanName(p.Name)), append(ids, p.UserID)
	}
	return i.write(ctx, c, where, settings, state, initiative{
		who:  people,
		ping: ids,
		task: fmt.Sprintf("Today is the birthday of %s! Congratulate them in one to three sentences, warmly and in your own way. Don't mention their age. They're already mentioned in front of your message.",
			strings.Join(names, " and ")),
		before: func() error {
			for _, id := range ids {
				if err := i.changePerson(ctx, guildID, id, func(p *Person) { p.Birthday.WishedYear = i.p.local(i.p.now()).Year() }); err != nil {
					return err
				}
			}
			return nil
		},
	})
}

func (i *instance) followUp(ctx context.Context, c plugin.Context, guildID discord.GuildID, settings GuildSettings, state GuildState) (bool, error) {
	plans, err := i.p.store.ChatbotPlans(ctx, i.appID, guildID, 0)
	if err != nil {
		return false, err
	}
	now := i.p.now()
	for _, plan := range plans {
		if plan.DueAt.After(now) {
			break
		}
		member, err := isMember(ctx, c, guildID, plan.UserID)
		if err != nil {
			return false, err
		}
		person, err := i.p.store.ChatbotPerson(ctx, i.appID, guildID, plan.UserID)
		if err != nil {
			return false, err
		}
		if !member || person == nil || now.Sub(plan.DueAt) > planExpiry {
			if err := i.p.store.DeleteChatbotPlan(ctx, i.appID, plan.ID); err != nil {
				return false, err
			}
			continue
		}

		where := place{guildID: guildID, channelID: plan.ChannelID, dm: plan.DM}
		said := ""
		if msg, err := i.p.store.ChatbotMessage(ctx, i.appID, plan.ChannelID, plan.MessageID); err != nil {
			return false, err
		} else if msg != nil {
			said = fmt.Sprintf(" On %s, they wrote: %q.", i.p.local(msg.CreatedAt).Format("Monday, 2 January"), truncateTokens(msg.Content, 100, false))
		}
		done := func() error { return i.p.store.DeleteChatbotPlan(ctx, i.appID, plan.ID) }
		err = i.write(ctx, c, where, settings, state, initiative{
			who:     []Person{*person},
			ping:    []discord.UserID{plan.UserID},
			replyTo: plan.MessageID,
			task: fmt.Sprintf("You wanted to ask %s about this: %q.%s By now it should be over, so ask them, in one or two short sentences, like a friend who didn't forget. Only write about that, not about anything else from above. "+
				"If the messages above show that it was already talked about, was cancelled or isn't over yet, write only [skip].", cleanName(person.Name), plan.About, said),
			before: done,
		})
		if errors.Is(err, errSkipped) {
			return true, errors.Join(done(), errSkipped)
		}
		return true, err
	}
	return false, nil
}

func (i *instance) startTalking(ctx context.Context, c plugin.Context, guildID discord.GuildID, settings GuildSettings, state GuildState) error {
	after := i.p.cfg.Initiative.StarterAfter
	now := i.p.now()
	if after <= 0 || now.Sub(state.LastStarter) < starterGap || rand.IntN(starterTries) > 0 {
		return nil
	}
	channelID, last, err := i.homeChannel(ctx, c, guildID)
	if err != nil || !channelID.IsValid() || last == nil {
		return err
	}
	// If nobody answered the last time, it doesn't ask again.
	if last.FromSelf || now.Sub(last.CreatedAt) < after {
		return nil
	}
	task := "Start a conversation in one or two short sentences: share a small thought, or ask one light question that's easy to answer."
	if i.p.local(now).Hour() < 11 {
		task = "Say good morning to everyone, in one or two short sentences, with something small from your morning."
	}
	return i.write(ctx, c, place{guildID: guildID, channelID: channelID}, settings, state, initiative{
		starter: true,
		task:    task + " Nobody has written for a while, but don't mention that, don't ask where everyone is, and don't name anyone. Don't come back to what was said further up.",
	})
}

// homeChannel is where it writes to everyone: a channel it takes part in and
// everyone can read, best an AI channel, with its last message.
func (i *instance) homeChannel(ctx context.Context, c plugin.Context, guildID discord.GuildID) (discord.ChannelID, *Message, error) {
	channels, err := i.p.store.ChatbotChannels(ctx, i.appID, guildID)
	if err != nil {
		return 0, nil, err
	}
	rank := func(s ChannelSettings) int {
		switch {
		case s.Mode == ChannelModeAll:
			return 2
		case s.SpontaneousPercent > 0:
			return 1
		}
		return 0
	}
	var best Channel
	var bestLast *Message
	for _, ch := range channels {
		if ch.Settings.Mode == ChannelModeOff || !ch.Tracked || !everyoneCanRead(ctx, c, guildID, ch.ID) {
			continue
		}
		list, err := i.p.store.ChatbotMessages(ctx, i.appID, ch.ID, latestMessage, 1)
		if err != nil {
			return 0, nil, err
		}
		if len(list) == 0 {
			continue
		}
		better := bestLast == nil || rank(ch.Settings) > rank(best.Settings) ||
			(rank(ch.Settings) == rank(best.Settings) && list[0].ID > bestLast.ID)
		if better {
			best, bestLast = ch, &list[0]
		}
	}
	return best.ID, bestLast, nil
}

type place struct {
	// guildID is the server also for direct messages.
	guildID   discord.GuildID
	channelID discord.ChannelID
	dm        bool
}

// stored is the server's ID that data from there is saved with.
func (p place) stored() discord.GuildID {
	if p.dm {
		return 0
	}
	return p.guildID
}

type initiative struct {
	task    string
	who     []Person
	ping    []discord.UserID
	replyTo discord.MessageID
	starter bool
	// before runs right before sending, so nothing is ever sent twice.
	before func() error
}

// write sends a message nobody asked for.
func (i *instance) write(ctx context.Context, c plugin.Context, where place, settings GuildSettings, state GuildState, what initiative) error {
	channel, err := i.p.store.ChatbotChannel(ctx, i.appID, where.stored(), where.channelID)
	if err != nil {
		return err
	}
	if channel.Settings.Mode == ChannelModeOff || (where.dm && !i.p.cfg.DirectMessages) {
		if what.before != nil {
			return what.before()
		}
		return nil
	}
	personality, _ := i.p.personality.get()
	in := promptInput{
		Personality: personality,
		DM:          where.dm,
		Summary:     channel.Summary,
		SummaryAt:   channel.SummaryUntil.Time(),
		MamaID:      i.p.cfg.mamaID(),
		Now:         i.p.local(i.p.now()),
		State:       state,
		Task:        what.task,
	}
	if in.History, err = i.p.store.ChatbotMessages(ctx, i.appID, where.channelID, latestMessage, 20); err != nil {
		return err
	}
	if len(what.who) == 1 {
		in.Person = &what.who[0]
		personal, err := i.recall(ctx, c, where.stored(), where.channelID, where.guildID, in.Person.UserID)
		if err != nil {
			return err
		}
		in.Personal, _ = recallMemories(related(personal, what.task, 0), nil, what.task, i.p.cfg.Memory.MaxRecalled, i.p.now())
	}
	i.mu.Lock()
	in.KaomojiIdeas = personality.kaomojiIdeas(kaomojiIdeas, i.recentKaomojis[where.channelID])
	i.mu.Unlock()

	var userID discord.UserID
	if len(what.who) == 1 {
		userID = what.who[0].UserID
	}
	i.mu.Lock()
	recent := slices.Clone(i.recentKaomojis[where.channelID])
	i.mu.Unlock()
	usage := i.p.usageBase(where.stored(), where.channelID, userID, purposeInitiative, i.p.modelName(settings))
	text, err := i.compose(ctx, in, usage, settings, recent)
	if err != nil {
		return err
	}

	if ok, err := i.countInitiative(ctx, where.guildID, settings, what.starter); err != nil || !ok {
		return err
	}
	if what.before != nil {
		if err := what.before(); err != nil {
			return err
		}
	}
	stopTyping := i.showTyping(ctx, c, where.channelID)
	i.pause(ctx, where.channelID, typingTime(text))
	stopTyping()

	content := splitMessage(personality.escapeKaomojis(text), 1)[0]
	if !what.replyTo.IsValid() {
		var mentions strings.Builder
		for _, id := range what.ping {
			mentions.WriteString(id.Mention() + " ")
		}
		if len(what.ping) > 0 && !where.dm {
			content = mentions.String() + content
		}
	}
	sent, err := send(ctx, c, where.channelID, what.replyTo, content, what.ping...)
	if err != nil || sent == nil {
		return err
	}
	i.saveReply(ctx, sent, where.stored(), where.channelID, what.replyTo, personality.Name, text)
	return nil
}
