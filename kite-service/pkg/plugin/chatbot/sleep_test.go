package chatbot

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sleepConfig is awake when the bot's clock starts, at 12:00.
func sleepConfig() Config {
	cfg := testConfig()
	cfg.DirectMessages = true
	cfg.Sleep = SleepConfig{Enabled: true, Bedtime: "23:00", WakeUp: "07:30", WeekendShift: time.Hour, Variation: 30 * time.Minute}
	return cfg
}

func (b *bot) until(clock string) {
	target, _ := time.Parse("2006-01-02 15:04", clock)
	b.sleep(time.Until(target))
}

func TestNights(t *testing.T) {
	cfg := sleepConfig()
	cfg.Initiative.Timezone = "Europe/Berlin"
	require.NoError(t, cfg.Validate())
	p := NewPlugin(cfg, newMemStore())
	wakes := map[string]bool{}
	for d := range 366 {
		day := time.Date(2026, 1, 1+d, 12, 0, 0, 0, p.location)
		bed, wake := p.night(day)
		wakes[wake.Format("15:04")] = true
		length := wake.Sub(bed)
		assert.True(t, length >= 7*time.Hour && length <= 10*time.Hour, "%s: %s", day, length)
		// A limit that's used up is over once it's up, on every day of the year.
		start, _ := p.periods(wake)
		assert.Equal(t, wake.Format(time.DateOnly), p.local(start).Format(time.DateOnly))
		assert.False(t, wake.Before(start))
		assert.Equal(t, wake, p.wakeAfter(start))
		before, _ := p.periods(bed)
		assert.True(t, before.Before(start))
	}
	assert.Greater(t, len(wakes), 20, "it isn't a machine")
	fri, _ := p.night(time.Date(2027, 1, 1, 12, 0, 0, 0, p.location))
	assert.False(t, fri.Before(time.Date(2027, 1, 1, 23, 45, 0, 0, p.location)), "later on a Friday")

	for _, bad := range [][2]string{{"x", "07:30"}, {"23:00", "13:00"}, {"07:00", "07:30"}} {
		cfg.Sleep.Bedtime, cfg.Sleep.WakeUp = bad[0], bad[1]
		assert.ErrorContains(t, cfg.Validate(), "sleep", bad)
	}
}

func TestSleepingLines(t *testing.T) {
	p := nuggette(t)
	assert.GreaterOrEqual(t, len(p.Sleep.Talk), 20)
	for _, s := range append(slices.Clone(p.Sleep.Talk), p.Lines.Direct, p.Sleep.EmbedText, p.Sleep.Serious) {
		assert.Equal(t, s, unescape(p.escapeKaomojis(s)))
	}
	assert.Contains(t, p.Sleep.EmbedText, "{wake}")
	assert.NotEmpty(t, p.Sleep.EmbedTitle)
	for _, name := range []string{"little", "very", "almost", "bedtime"} {
		assert.NotEmpty(t, p.Tired[name], name)
	}
}

func TestSleepsAtNight(t *testing.T) {
	testBotWith(t, "without the model", sleepConfig(), func(t *testing.T, b *bot) {
		b.until("2026-12-29 22:35")
		b.send(mention(b.message(general, timo, "hi")))
		b.wait()
		require.Len(t, b.model.requests, 1)
		assert.Contains(t, prompts(b.model.requests[0]), "almost your bedtime")

		b.until("2026-12-30 02:00")
		p := nuggette(t)
		talk := func(s string) bool {
			return slices.ContainsFunc(p.Sleep.Talk, func(line string) bool { return p.escapeKaomojis(line) == s })
		}
		for range 3 {
			b.send(mention(b.message(general, timo, "wake up!")))
			b.sleep(20 * time.Second)
		}
		sent := b.sent()[1:]
		require.Len(t, sent, 3)
		for n, s := range sent {
			assert.True(t, talk(s), s)
			assert.NotContains(t, sent[:n], s, "they vary")
		}
		for range 5 {
			b.send(mention(b.message(general, timo, "wake up!!!")))
			b.sleep(20 * time.Second)
		}
		require.Len(t, b.sent(), 5, "one embed, then quiet")
		embed := b.discord.sent[4].Embeds
		require.Len(t, embed, 1)
		assert.Contains(t, embed[0].Title, "asleep")
		assert.Regexp(t, `<t:\d+:R>`, embed[0].Description)
		b.send(mention(b.message(general, mia, "good night")))
		assert.Len(t, b.sent(), 6, "others still hear it")
		assert.Len(t, b.model.requests, 1)
		assert.Contains(t, b.ai(mia, general, "status", nil), "Asleep")

		b.until("2026-12-30 08:05")
		b.send(mention(b.message(general, timo, "good morning")))
		b.wait()
		assert.Len(t, b.model.requests, 2, "it's up again")
		assert.Contains(t, prompts(b.model.requests[1]), "wake up!", "and saw what they wrote")
	})
	testBotWith(t, "in AI channels", sleepConfig(), func(t *testing.T, b *bot) {
		b.store.channels[general] = Channel{ID: general, GuildID: guildID, Settings: ChannelSettings{Mode: ChannelModeAll}}
		b.until("2026-12-30 02:00")
		for range 10 {
			b.send(b.message(general, timo, "chatting"))
			b.send(b.message(general, mia, "yes"))
			b.sleep(30 * time.Second)
		}
		assert.Len(t, b.sent(), 1, "it doesn't disturb people who talk to each other")
	})
	testBotWith(t, "not when someone needs help", sleepConfig(), func(t *testing.T, b *bot) {
		b.until("2026-12-30 02:00")
		b.send(mention(b.message(general, timo, "I want to die")))
		require.Len(t, b.sent(), 1)
		assert.Contains(t, b.sent()[0], "findahelpline.com")
	})
	cfg := sleepConfig()
	cfg.Initiative = InitiativeConfig{PerDay: 5}
	testBotWith(t, "doesn't write by itself", cfg, func(t *testing.T, b *bot) {
		startedLife(b)
		b.store.people[timo] = Person{GuildID: guildID, UserID: timo, Name: "Timo"}
		b.until("2026-12-30 00:00")
		b.store.plans = []Plan{{ID: "a", GuildID: guildID, UserID: timo, ChannelID: general, About: "the exam", DueAt: b.i.p.now()}}
		b.until("2026-12-30 07:00")
		assert.Empty(t, b.sent())
		b.until("2026-12-30 08:20")
		assert.Len(t, b.sent(), 1)
	})
}

func TestGetsTired(t *testing.T) {
	cfg := sleepConfig()
	cfg.Limits.DailyCostUSD = 1
	spend := func(b *bot, cost float64) {
		b.store.usage = []Usage{{Status: usageOK, CostUSD: cost, CreatedAt: b.i.p.now()}}
	}
	testBotWith(t, "the closer the limit is", cfg, func(t *testing.T, b *bot) {
		p := nuggette(t)
		for n, c := range []struct {
			cost  float64
			tired string
		}{{0.5, ""}, {0.65, "little"}, {0.85, "very"}, {0.95, "almost"}} {
			spend(b, c.cost)
			b.send(mention(b.message(general, timo, "hi")))
			b.wait()
			require.Len(t, b.model.requests, n+1)
			for _, name := range []string{"little", "very", "almost"} {
				assert.Equal(t, name == c.tired, strings.Contains(prompts(b.model.requests[n]), p.Tired[name]), "%v %s", c.cost, name)
			}
		}
		spend(b, 1)
		b.send(mention(b.message(general, timo, "hi")))
		b.wait()
		assert.Len(t, b.model.requests, 4, "it fell asleep")
		assert.Len(t, b.sent(), 5)
		b.until("2026-12-30 08:05")
		b.send(mention(b.message(general, timo, "hi")))
		b.wait()
		assert.Len(t, b.model.requests, 5, "and is fresh the next morning")
		assert.Contains(t, b.ai(mia, general, "status", nil), "Energy left")
	})
	testBotWith(t, "asleep from the first request that doesn't fit", cfg, func(t *testing.T, b *bot) {
		m := b.i.p.models["test"]
		m.cfg.OutputPrice = 1000
		b.i.p.models["test"] = m
		spend(b, 0.9) // An answer can cost 0.3.
		for range 2 {
			b.send(mention(b.message(general, timo, "hi")))
			b.wait()
		}
		assert.Empty(t, b.model.requests)
		require.Len(t, b.sent(), 2)
		assert.NotContains(t, b.sent()[0], "out of energy")
		assert.Contains(t, b.ai(mia, general, "status", nil), "Asleep")
	})
}

func TestAsleep(t *testing.T) {
	cfg := sleepConfig()
	cfg.Limits.DailyCostUSD = 1
	testBotWith(t, "at night and when a limit is used up", cfg, func(t *testing.T, b *bot) {
		check := func(clock string, want bool) {
			t.Helper()
			b.until(clock)
			asleep, err := b.i.Asleep(t.Context())
			require.NoError(t, err)
			assert.Equal(t, want, asleep, clock)
		}
		check("2026-12-29 22:35", false)
		check("2026-12-30 02:00", true)
		check("2026-12-30 08:05", false)
		b.store.usage = []Usage{{Status: usageOK, CostUSD: 1, CreatedAt: b.i.p.now()}}
		check("2026-12-30 15:00", true)
		check("2026-12-31 08:05", false)
	})
}

func TestDirectLimit(t *testing.T) {
	cfg := sleepConfig()
	cfg.Limits.DailyDirect = 10
	dm := func(b *bot, user discord.UserID, text string) *gateway.MessageCreateEvent {
		e := b.message(discord.ChannelID(1000+user), user, text)
		e.GuildID = 0
		return e
	}
	testBotWith(t, "ten answers a day for each member", cfg, func(t *testing.T, b *bot) {
		for range 14 {
			b.send(dm(b, timo, "hi"))
			b.wait()
		}
		assert.Len(t, b.model.requests, 10)
		assert.NotContains(t, prompts(b.model.requests[8]), "last private message")
		assert.Contains(t, prompts(b.model.requests[9]), "last private message")
		require.Len(t, b.sent(), 11, "it says so once")
		assert.Contains(t, b.sent()[10], "tomorrow")
		b.send(dm(b, mia, "hi"))
		b.send(mention(b.message(general, timo, "hi")))
		b.wait()
		assert.Len(t, b.model.requests, 12, "others and the server aren't affected")
		b.until("2026-12-30 09:00")
		b.send(dm(b, timo, "hi"))
		b.wait()
		assert.Len(t, b.model.requests, 13)
	})
}
