package chatbot

import (
	"strings"
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// lifeConfig lets it write by itself. The bot's clock starts at 12:00 UTC.
func lifeConfig() Config {
	cfg := testConfig()
	cfg.DirectMessages = true
	cfg.Initiative = InitiativeConfig{Timezone: "UTC", PerDay: 2, QuietFrom: 22, QuietUntil: 9}
	return cfg
}

// started is a bot that got its first event and takes part in general.
func startedLife(b *bot) {
	b.store.channels[general] = Channel{ID: general, GuildID: guildID, Tracked: true}
	b.send(b.message(general, ownerID, "just talking"))
}

func TestMood(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	var s GuildState
	assert.Empty(t, moodName(s.moodNow(now)))
	for range 5 {
		s.addMood(kindMood, now)
	}
	assert.Equal(t, 1.0, s.Mood, "there's a limit")
	assert.Equal(t, "glowing", moodName(s.moodNow(now)))
	assert.Equal(t, "happy", moodName(s.moodNow(now.Add(moodHalfLife))))
	assert.Empty(t, moodName(s.moodNow(now.Add(12*time.Hour))), "it fades")

	for _, text := range []string{"shut up nuggy", "you're so annoying", "i hate you", "du bist so dumm", "bad maid"} {
		assert.True(t, isRude(text), text)
	}
	for _, text := range []string{"this boss is stupid", "i hate mondays", "you're not bad", "my dumb exam"} {
		assert.False(t, isRude(text), text)
	}

	testBot(t, "changes with how it's treated", func(t *testing.T, b *bot) {
		b.send(mention(b.message(general, timo, "good girl, headpats")))
		b.send(b.message(general, timo, "thank you mia"))
		wait()
		assert.InDelta(t, kindMood, b.store.states[guildID].Mood, 0.01, "only what's said to it counts")
		b.send(mention(b.message(general, mia, "hi")))
		wait()
		assert.Contains(t, prompts(b.model.requests[1]), "someone was kind to you")
		assert.NotContains(t, prompts(b.model.requests[1]), "kind to you, user301")
	})
}

func TestTimeOfDay(t *testing.T) {
	p := nuggette(t)
	for _, name := range timeNames {
		assert.NotEmpty(t, p.Times[name], name)
	}
	for _, name := range moodNames {
		assert.NotEmpty(t, p.Moods[name], name)
	}
	for _, name := range bondNames {
		assert.Contains(t, p.Bonds[name], "{name}", name)
	}
	cfg := testConfig()
	cfg.Initiative.Timezone = "America/Los_Angeles"
	testBotWith(t, "where it lives", cfg, func(t *testing.T, b *bot) {
		b.send(mention(b.message(general, timo, "hi")))
		wait()
		text := prompts(b.model.requests[0])
		assert.Contains(t, text, "Tuesday, 29 December 2026, 04:00")
		assert.Contains(t, text, p.Times["night"])
	})
	cfg.Initiative.Timezone = "Nowhere"
	assert.ErrorContains(t, cfg.Validate(), "time zone")
}

func TestBonds(t *testing.T) {
	assert.Equal(t, "new", bondName(nil))
	assert.Equal(t, "new", bondName(&Person{Replies: 5, Days: 1}))
	assert.Equal(t, "familiar", bondName(&Person{Replies: 31, Days: 1}))
	assert.Equal(t, "familiar", bondName(&Person{Replies: 500, Days: 1}), "it takes time too")
	assert.Equal(t, "friend", bondName(&Person{Replies: 50, Days: 5}))
	assert.Equal(t, "close", bondName(&Person{Replies: 200, Days: 12}))

	cfg := testConfig()
	cfg.MamaID = mia.String()
	testBotWith(t, "grow with each answer", cfg, func(t *testing.T, b *bot) {
		b.send(mention(b.message(general, timo, "hi")))
		b.send(mention(b.message(general, mia, "hi")))
		wait()
		assert.Contains(t, prompts(b.model.requests[0]), "You hardly know user301")
		assert.Contains(t, prompts(b.model.requests[1]), "user302 is one of your favorite people", "Mama always is")
		assert.Equal(t, 1, b.store.people[timo].Replies)
		assert.Equal(t, 1, b.store.people[timo].Days)
		time.Sleep(24 * time.Hour)
		b.send(mention(b.message(general, timo, "hi")))
		wait()
		assert.Equal(t, 2, b.store.people[timo].Days)
		b.store.optOuts[timo] = true
		b.send(mention(b.message(general, timo, "hi")))
		wait()
		assert.Equal(t, 2, b.store.people[timo].Replies, "nothing is kept about them anymore")
	})
}

func TestMissedPeople(t *testing.T) {
	testBotWith(t, "welcomed once", lifeConfig(), func(t *testing.T, b *bot) {
		startedLife(b)
		b.store.people[timo] = Person{GuildID: guildID, UserID: timo, Name: "Timo", Replies: 30, Days: 4, LastSeen: b.i.p.now()}
		time.Sleep(8 * 24 * time.Hour)
		b.send(b.message(general, timo, "hey everyone"))
		wait()
		require.Len(t, b.sent(), 1, "it's glad without being asked")
		assert.Contains(t, prompts(b.model.requests[0]), "is back after 8 days")
		assert.Equal(t, 1, b.store.states[guildID].Initiatives, "but it counts")
		b.send(mention(b.message(general, timo, "missed you too")))
		wait()
		assert.NotContains(t, prompts(b.model.requests[1]), "is back after")
	})
	testBotWith(t, "strangers aren't", lifeConfig(), func(t *testing.T, b *bot) {
		startedLife(b)
		b.store.people[timo] = Person{GuildID: guildID, UserID: timo, Replies: 1, Days: 1, LastSeen: b.i.p.now()}
		time.Sleep(8 * 24 * time.Hour)
		b.send(b.message(general, timo, "hey everyone"))
		wait()
		assert.Empty(t, b.sent())
	})
}

func TestWordlessAnswers(t *testing.T) {
	testBot(t, "only a reaction", func(t *testing.T, b *bot) {
		b.model.reply = "[react: 😂]"
		e := mention(b.message(general, timo, "haha"))
		b.send(e)
		wait()
		assert.Empty(t, b.sent())
		assert.Equal(t, "😂", b.discord.reacted[e.ID])
		assert.Equal(t, 1, b.store.people[timo].Replies)
	})
	testBot(t, "questions get words", func(t *testing.T, b *bot) {
		b.model.reply = "[react: 😂]"
		b.send(mention(b.message(general, timo, "are you there?")))
		wait()
		assert.Len(t, b.sent(), 1)
	})
}

func TestHumanTiming(t *testing.T) {
	assert.Less(t, typingTime("hehe~"), 2*time.Second)
	assert.Equal(t, maxTypingTime, typingTime(strings.Repeat("long ", 200)))

	p := nuggette(t)
	assert.Equal(t, []string{"I baked cookies this morning! (＾▽＾)", "Do you want one, or are you more of a cake person?"},
		p.splitAtSentence("I baked cookies this morning! (＾▽＾) Do you want one, or are you more of a cake person?"))
	assert.Len(t, p.splitAtSentence("I dusted all of the channels today and I'm really proud of it~ (｡•̀ᴗ-)✧"), 1, "a kaomoji doesn't stand alone")
	assert.Len(t, p.splitAtSentence("*sweeps the floor. then stops and looks up at the sky* hello there"), 1, "actions stay whole")

	cfg := testConfig()
	cfg.Behavior.HumanTiming = true
	testBotWith(t, "takes a moment", cfg, func(t *testing.T, b *bot) {
		b.model.reply = strings.Repeat("a", 60) + " (＾▽＾)"
		b.send(mention(b.message(general, timo, "hi")))
		time.Sleep(4 * time.Second)
		assert.Empty(t, b.sent(), "still typing")
		assert.Positive(t, b.discord.typing)
		wait()
		assert.Len(t, b.sent(), 1)
	})
}

func TestNotes(t *testing.T) {
	msg := Message{Content: "my birthday is on may 3rd"}
	rest, notes := cutNotes("Yay~ [birthday: 05-03] [ask: 2026-12-31 | how the exam went]", msg)
	assert.Equal(t, "Yay~", rest)
	assert.Len(t, notes, 2)
	rest, notes = cutNotes("Yay~ [ask: whenever] [birthday: soon]", msg)
	assert.Equal(t, "Yay~", rest, "broken ones aren't shown either")
	assert.Empty(t, notes)

	_, ok := parseBirthday("05-03", msg.Content)
	assert.True(t, ok)
	for _, v := range []string{"13-03", "02-30", "0-1", "x"} {
		_, ok = parseBirthday(v, msg.Content)
		assert.False(t, ok, v)
	}
	_, ok = parseBirthday("05-03", "I like may")
	assert.False(t, ok, "made up")
	leap := Birthday{Month: 2, Day: 29}
	assert.True(t, leap.on(time.Date(2027, 2, 28, 9, 0, 0, 0, time.UTC)))
	assert.False(t, leap.on(time.Date(2028, 2, 28, 9, 0, 0, 0, time.UTC)))
}

func TestFollowUp(t *testing.T) {
	testBotWith(t, "asks once, on that evening", lifeConfig(), func(t *testing.T, b *bot) {
		startedLife(b)
		b.model.reply = "Good luck~ [ask: 2026-12-31 | how the exam went]"
		e := mention(b.message(general, timo, "I have an exam on thursday"))
		b.send(e)
		wait()
		assert.NotContains(t, b.sent()[0], "ask")
		require.Len(t, b.store.plans, 1)
		assert.Contains(t, b.ai(timo, general, "memories", nil), "how the exam went", "they can see it")
		assert.NotContains(t, b.ai(mia, general, "memories", nil), "exam")

		b.model.reply = "How did it go?"
		time.Sleep(48 * time.Hour) // The 31st, 12:01
		require.Len(t, b.sent(), 1, "not before")
		time.Sleep(10 * time.Hour)
		require.Len(t, b.sent(), 2)
		sent := b.discord.sent[1]
		assert.Equal(t, e.ID, sent.Reference.MessageID)
		assert.Equal(t, []discord.UserID{timo}, sent.AllowedMentions.Users, "only they are pinged")
		assert.Empty(t, sent.AllowedMentions.Parse)
		assert.Contains(t, prompts(b.model.requests[1]), "I have an exam on thursday")
		time.Sleep(72 * time.Hour)
		assert.Len(t, b.sent(), 2)
		assert.Empty(t, b.store.plans)
	})
	testBotWith(t, "not if it was already talked about", lifeConfig(), func(t *testing.T, b *bot) {
		startedLife(b)
		b.store.people[timo] = Person{GuildID: guildID, UserID: timo, Name: "Timo"}
		b.store.plans = []Plan{{ID: "a", GuildID: guildID, UserID: timo, ChannelID: general, About: "the exam", DueAt: b.i.p.now()}}
		b.model.reply = "[skip]"
		time.Sleep(3 * time.Hour)
		assert.Len(t, b.model.requests, 1)
		assert.Empty(t, b.sent())
		assert.Empty(t, b.store.plans)
		assert.Zero(t, b.store.states[guildID].Initiatives)
	})
	testBotWith(t, "not at night, and not for sensitive things", lifeConfig(), func(t *testing.T, b *bot) {
		startedLife(b)
		msg := Message{ID: 1, GuildID: guildID, ChannelID: general, AuthorID: timo, AuthorName: "Timo"}
		require.NoError(t, b.i.keepNote(t.Context(), guildID, note{msg: msg, when: "2026-12-30", about: "how the therapy went"}))
		require.NoError(t, b.i.keepNote(t.Context(), guildID, note{msg: msg, when: "2026-12-01", about: "how the trip went"}))
		assert.Empty(t, b.store.plans)
		b.store.people[timo] = Person{GuildID: guildID, UserID: timo, Name: "Timo"}
		b.store.plans = []Plan{{ID: "a", GuildID: guildID, UserID: timo, ChannelID: general, About: "the exam", DueAt: b.i.p.now().Add(11 * time.Hour)}}
		time.Sleep(20 * time.Hour) // 08:00
		assert.Empty(t, b.sent())
		time.Sleep(2 * time.Hour)
		assert.Len(t, b.sent(), 1)
	})
	testBotWith(t, "can be forgotten", lifeConfig(), func(t *testing.T, b *bot) {
		b.store.people[timo] = Person{GuildID: guildID, UserID: timo, Name: "Timo", Birthday: Birthday{Month: 5, Day: 3}}
		b.store.plans = []Plan{{ID: "abc", GuildID: guildID, UserID: timo, About: "the exam", DueAt: b.i.p.now()}}
		assert.Contains(t, b.ai(mia, general, "forget", map[string]any{"memory": "abc"}), "no memory")
		assert.Contains(t, b.ai(timo, general, "memories", nil), "3 May")
		assert.Equal(t, "Forgotten.", b.ai(timo, general, "forget", map[string]any{"memory": "abc"}))
		assert.Equal(t, "Forgotten.", b.ai(timo, general, "forget", map[string]any{"memory": "birthday"}))
		assert.Empty(t, b.store.plans)
		assert.False(t, b.store.people[timo].Birthday.known())
	})
}

func TestBirthdays(t *testing.T) {
	testBotWith(t, "learned and wished once a year", lifeConfig(), func(t *testing.T, b *bot) {
		startedLife(b)
		b.model.reply = "Noted~ [birthday: 12-31]"
		b.send(mention(b.message(general, timo, "my birthday is on new year's eve")))
		wait()
		require.True(t, b.store.people[timo].Birthday.known())
		b.model.reply = "Happy birthday!"
		time.Sleep(4 * 24 * time.Hour)
		require.Len(t, b.sent(), 2)
		assert.True(t, strings.HasPrefix(b.sent()[1], "<@301> Happy birthday!"), b.sent()[1])
		assert.Equal(t, []discord.UserID{timo}, b.discord.sent[1].AllowedMentions.Users)
	})
	testBotWith(t, "everyone's in one message, but private ones stay private", lifeConfig(), func(t *testing.T, b *bot) {
		startedLife(b)
		day := func(channel discord.ChannelID) Birthday { return Birthday{Month: 12, Day: 29, ChannelID: channel} }
		b.store.people[timo] = Person{GuildID: guildID, UserID: timo, Name: "Timo", Birthday: day(general)}
		b.store.people[mia] = Person{GuildID: guildID, UserID: mia, Name: "Mia", Birthday: day(random)}
		b.store.people[ownerID] = Person{GuildID: guildID, UserID: ownerID, Name: "Owner", Birthday: day(private)}
		time.Sleep(9 * time.Hour)
		require.Len(t, b.model.requests, 2)
		text := prompts(b.model.requests[0]) + prompts(b.model.requests[1])
		assert.Contains(t, text, "birthday of Timo and Mia!")
		assert.Contains(t, text, "birthday of Owner!")
		for _, m := range b.store.messages {
			if m.FromSelf && m.ChannelID == private {
				return
			}
		}
		t.Error("the private one belongs in the private channel")
	})
}

func TestStartsTalking(t *testing.T) {
	cfg := lifeConfig()
	cfg.Initiative.StarterAfter = 24 * time.Hour
	testBotWith(t, "after a quiet day, and waits for an answer", cfg, func(t *testing.T, b *bot) {
		startedLife(b)
		time.Sleep(23 * time.Hour)
		assert.Empty(t, b.sent())
		time.Sleep(6 * 24 * time.Hour)
		assert.Len(t, b.sent(), 1, "it doesn't talk to itself")
		assert.Nil(t, b.discord.sent[0].Reference)
	})
	testBotWith(t, "can be turned off", cfg, func(t *testing.T, b *bot) {
		assert.Contains(t, b.ai(mia, general, "settings", map[string]any{"initiative": 0}), "by itself:** 0 a day")
		startedLife(b)
		time.Sleep(7 * 24 * time.Hour)
		assert.Empty(t, b.sent())
	})
}

func TestInitiativeLimit(t *testing.T) {
	testBotWith(t, "two a day, hours apart", lifeConfig(), func(t *testing.T, b *bot) {
		startedLife(b)
		b.store.people[timo] = Person{GuildID: guildID, UserID: timo, Name: "Timo"}
		for _, id := range []string{"a", "b", "c", "d"} {
			b.store.plans = append(b.store.plans, Plan{ID: id, GuildID: guildID, UserID: timo, ChannelID: general, About: "exam " + id, DueAt: b.i.p.now()})
		}
		time.Sleep(time.Hour)
		assert.Len(t, b.sent(), 1)
		time.Sleep(8 * time.Hour)
		assert.Len(t, b.sent(), 2)
		assert.Contains(t, b.ai(mia, general, "status", nil), "2 of 2")
		time.Sleep(6 * time.Hour)
		assert.Len(t, b.sent(), 2, "that's all for the day")
	})
	testBotWith(t, "a failed one isn't tried over and over", lifeConfig(), func(t *testing.T, b *bot) {
		startedLife(b)
		b.store.people[timo] = Person{GuildID: guildID, UserID: timo, Name: "Timo"}
		b.store.plans = []Plan{{ID: "a", GuildID: guildID, UserID: timo, ChannelID: general, About: "exam", DueAt: b.i.p.now()}}
		b.model.err = assert.AnError
		time.Sleep(2 * time.Hour)
		assert.LessOrEqual(t, len(b.model.requests), 4)
		b.model.err = nil
		time.Sleep(time.Hour)
		assert.Len(t, b.sent(), 1, "it still asks once it works")
	})
}
