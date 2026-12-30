package chatbot

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
)

const (
	// Someone who writes this often within pesterWindow while it's asleep gets
	// the embed instead of another line, and then nothing for a while.
	pesterMessages = 4
	pesterWindow   = 10 * time.Minute
	embedInterval  = 30 * time.Minute
	// The least time between two sleeping lines in a channel.
	sleepTalkInterval = 10 * time.Second
	murmurInterval    = 30 * time.Minute
	// How long before going to bed it shows.
	bedtimeNotice = 45 * time.Minute
	sleepColor    = discord.Color(0x8E9BD8)
)

// How much of a limit is used up when it gets tired. The names are the keys of
// a personality's tired lines, together with bedtime.
var tiredLevels = []struct {
	used float64
	name string
}{{0.92, "almost"}, {0.8, "very"}, {0.6, "little"}}

// rest is whether the character is asleep, or how tired it is.
type rest struct {
	asleep bool
	wakeAt time.Time
	// tired is a key of Personality.Tired, empty if it's not.
	tired string
	// used is how much of the nearest limit is, from 0 to 1.
	used float64
}

func parseClock(s string) (time.Duration, error) {
	t, err := time.Parse("15:04", s)
	return time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute, err
}

// at is a time of a day. It doesn't add hours to midnight, as some days have 23
// or 25.
func at(day time.Time, clock time.Duration) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, int(clock/time.Minute), 0, 0, day.Location())
}

// night is when it goes to bed on a day, and when it gets up after that. Both
// vary a bit, and are later at weekends.
func (p *Plugin) night(day time.Time) (bed, wake time.Time) {
	s := p.cfg.Sleep
	bedtime, _ := parseClock(s.Bedtime)
	wakeUp, _ := parseClock(s.WakeUp)
	if bedtime < 12*time.Hour {
		bedtime += 24 * time.Hour
	}
	if wd := day.Weekday(); wd == time.Friday || wd == time.Saturday {
		bedtime += s.WeekendShift
		wakeUp += s.WeekendShift
	}
	vary := func(what string) time.Duration {
		if s.Variation < time.Minute {
			return 0
		}
		h := fnv.New32a()
		h.Write([]byte(day.Format(time.DateOnly) + what))
		return time.Duration(h.Sum32()%uint32(s.Variation/time.Minute)) * time.Minute
	}
	// It never gets up earlier than WakeUp, when the limits start over.
	return at(day, bedtime+vary("bed")-s.Variation/2), at(day.AddDate(0, 0, 1), wakeUp+vary("wake"))
}

// wakeAfter is the first time it gets up at or after a time.
func (p *Plugin) wakeAfter(t time.Time) time.Time {
	day := p.local(t).AddDate(0, 0, -2)
	for {
		if _, wake := p.night(day); !wake.Before(t) {
			return wake
		}
		day = day.AddDate(0, 0, 1)
	}
}

// periods are the starts of the day and month the limits are for. If it sleeps,
// a day is from one morning to the next, so a used up limit is over after a
// night's sleep.
func (p *Plugin) periods(now time.Time) (day, month time.Time) {
	var start time.Duration
	if p.cfg.Sleep.Enabled {
		start, _ = parseClock(p.cfg.Sleep.WakeUp)
	}
	local := p.local(now)
	date := at(local, 0)
	if local.Before(at(date, start)) {
		date = date.AddDate(0, 0, -1)
	}
	first := date.AddDate(0, 0, 1-date.Day())
	return at(date, start).UTC(), at(first, start).UTC()
}

type limitPeriod struct {
	name string
	// since is when it began, until when it ends.
	since, until     time.Time
	requests, tokens int64
	cost             float64
}

func (p *Plugin) limitPeriods(now time.Time) []limitPeriod {
	day, month := p.periods(now)
	l := p.cfg.Limits
	return []limitPeriod{
		{"daily", day, p.local(day).AddDate(0, 0, 1).UTC(), l.DailyRequests, l.DailyTokens, l.DailyCostUSD},
		{"monthly", month, p.local(month).AddDate(0, 1, 0).UTC(), l.MonthlyRequests, l.MonthlyTokens, l.MonthlyCostUSD},
	}
}

// used is how much of the nearest limit is used up.
func (l limitPeriod) used(u UsageTotals) float64 {
	res := 0.0
	if l.requests > 0 {
		res = max(res, float64(u.Requests)/float64(l.requests))
	}
	if l.tokens > 0 {
		res = max(res, float64(u.InputTokens+u.OutputTokens)/float64(l.tokens))
	}
	if l.cost > 0 {
		res = max(res, u.CostUSD/l.cost)
	}
	return res
}

// rest is always awake and never tired without Sleep.Enabled.
func (p *Plugin) rest(ctx context.Context) (rest, error) {
	if !p.cfg.Sleep.Enabled {
		return rest{}, nil
	}
	now := p.now()
	var res rest
	today := p.local(now)
	for _, day := range []time.Time{today.AddDate(0, 0, -1), today} {
		bed, wake := p.night(day)
		if !now.Before(bed) && now.Before(wake) {
			res.asleep, res.wakeAt = true, wake
		} else if left := bed.Sub(now); left > 0 && left <= bedtimeNotice {
			res.tired = "bedtime"
		}
	}

	for _, period := range p.limitPeriods(now) {
		total, err := p.store.ChatbotUsage(ctx, "", 0, period.since)
		if err != nil {
			return rest{}, fmt.Errorf("failed to get chatbot usage: %w", err)
		}
		used := period.used(total)
		res.used = max(res.used, used)
		if used >= 1 {
			res.sleepUntil(p.wakeAfter(period.until))
		}
	}
	p.limitsMu.Lock()
	until := p.exhaustedUntil
	p.limitsMu.Unlock()
	if now.Before(until) {
		res.sleepUntil(p.wakeAfter(until))
	}
	for _, level := range tiredLevels {
		if res.used >= level.used {
			res.tired = level.name
			break
		}
	}
	return res, nil
}

// Asleep implements plugin.Sleeper.
func (i *instance) Asleep(ctx context.Context) (bool, error) {
	if !i.p.cfg.allowsApp(i.appID) {
		return false, nil
	}
	rest, err := i.p.rest(ctx)
	return rest.asleep, err
}

func (r *rest) sleepUntil(t time.Time) {
	r.asleep = true
	if t.After(r.wakeAt) {
		r.wakeAt = t
	}
}

// exhausted sends it to sleep until a limit is over. A bit is always left of
// it, as a request is only sent if there's enough for a long answer.
func (p *Plugin) exhausted(limit *errLimit) {
	p.limitsMu.Lock()
	defer p.limitsMu.Unlock()
	if limit.until.After(p.exhaustedUntil) {
		p.exhaustedUntil = limit.until
	}
}

// sleepTalk answers without a model while it's asleep: with a line that shows
// it, and with an embed if someone keeps writing.
func (i *instance) sleepTalk(ctx context.Context, c plugin.Context, msg Message, direct bool, wakeAt time.Time) error {
	p, _ := i.p.personality.get()
	if seriousPattern.MatchString(msg.Content) && p.Sleep.Serious != "" {
		// This is no time for a dream.
		_, err := send(ctx, c, msg.ChannelID, msg.ID, p.escapeKaomojis(p.Sleep.Serious))
		return err
	}

	if !direct {
		// People in an AI channel who don't talk to it only hear it at times.
		if !i.passed(i.nextMurmur, msg.ChannelID, murmurInterval) {
			return nil
		}
		return i.murmur(ctx, c, msg, p)
	}

	now := i.p.now()
	i.mu.Lock()
	key := pester{msg.ChannelID, msg.AuthorID}
	times := slices.DeleteFunc(i.pestering[key], func(t time.Time) bool { return now.Sub(t) > pesterWindow })
	i.pestering[key] = append(times, now)
	n := len(times) + 1
	i.mu.Unlock()

	if n >= pesterMessages {
		if !i.passed(i.nextEmbed, msg.ChannelID, embedInterval) {
			return nil
		}
		return sendSleepEmbed(ctx, c, msg, p, wakeAt)
	}
	if !i.passed(i.nextSleepTalk, msg.ChannelID, sleepTalkInterval) {
		return nil
	}
	return i.murmur(ctx, c, msg, p)
}

// murmur sends a line it didn't say lately.
func (i *instance) murmur(ctx context.Context, c plugin.Context, msg Message, p *Personality) error {
	if len(p.Sleep.Talk) == 0 {
		return nil
	}
	i.mu.Lock()
	fresh := slices.DeleteFunc(slices.Clone(p.Sleep.Talk), func(s string) bool { return slices.Contains(i.recentTalk, s) })
	if len(fresh) == 0 {
		fresh = p.Sleep.Talk
	}
	line := fresh[rand.IntN(len(fresh))]
	i.recentTalk = append(i.recentTalk, line)
	i.recentTalk = i.recentTalk[max(0, len(i.recentTalk)-len(p.Sleep.Talk)/2):]
	i.mu.Unlock()

	sent, err := send(ctx, c, msg.ChannelID, msg.ID, p.escapeKaomojis(line))
	if err != nil || sent == nil {
		return err
	}
	if out, err := i.p.store.ChatbotOptedOut(ctx, i.appID, msg.AuthorID); err == nil && !out {
		i.saveReply(ctx, sent, msg.GuildID, msg.ChannelID, msg.ID, p.Name, line)
	}
	return nil
}

type pester struct {
	channelID discord.ChannelID
	userID    discord.UserID
}

func sendSleepEmbed(ctx context.Context, c plugin.Context, msg Message, p *Personality, wakeAt time.Time) error {
	text := strings.ReplaceAll(p.Sleep.EmbedText, "{wake}", fmt.Sprintf("<t:%d:R>", wakeAt.Unix()))
	if text == "" {
		return nil
	}
	text = p.escapeKaomojis(text)
	_, err := c.Discord().CreateMessage(ctx, msg.ChannelID, api.SendMessageData{
		Embeds:          []discord.Embed{{Title: p.Sleep.EmbedTitle, Description: text, Color: sleepColor}},
		AllowedMentions: &api.AllowedMentions{Parse: []api.AllowedMentionType{}, RepliedUser: option.False},
	})
	var httpErr *httputil.HTTPError
	if errors.As(err, &httpErr) && httpErr.Status == http.StatusForbidden {
		// It may lack the permission to embed.
		_, err = send(ctx, c, msg.ChannelID, 0, "**"+p.Sleep.EmbedTitle+"**\n"+text)
	}
	return err
}

// directLeft is how many more answers someone gets in direct messages today.
// Without a limit, it's negative.
func (i *instance) directLeft(ctx context.Context, channelID discord.ChannelID) (int, error) {
	limit := i.p.cfg.Limits.DailyDirect
	if limit <= 0 {
		return -1, nil
	}
	day, _ := i.p.periods(i.p.now())
	n, err := i.p.store.ChatbotDirectReplies(ctx, i.appID, channelID, day)
	return max(0, limit-n), err
}

// sendDirectLimit says that it's enough for today, but not each time.
func (i *instance) sendDirectLimit(ctx context.Context, c plugin.Context, msg Message) {
	p, _ := i.p.personality.get()
	line := p.Lines.Direct
	if seriousPattern.MatchString(msg.Content) {
		line = p.Sleep.Serious
	} else if !i.passed(i.nextNotice, msg.ChannelID, limitNoticeInterval) {
		return
	}
	if line == "" {
		return
	}
	if _, err := send(ctx, c, msg.ChannelID, msg.ID, p.escapeKaomojis(line)); err != nil {
		slog.Error("Failed to send the chatbot's notice", slog.String("app_id", i.appID), slog.String("error", err.Error()))
	}
}
