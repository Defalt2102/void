package chatbot

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLifespan(t *testing.T) {
	for _, c := range []struct {
		fact, lasts string
		relevance   float64
		want        time.Duration
	}{
		{"Has a cat named Mochi", "always", 0.8, 0},
		{"Has a cat named Mochi", "", 0.8, 0},
		{"Is on vacation in Spain", "days", 0.8, passingLife},
		{"Has an exam in two days", "always", 0.9, passingLife},
		{"Schreibt morgen eine Prüfung", "always", 0.9, passingLife},
		{"Is learning for the driving test", "weeks", 0.8, weeksLife},
		{"Once bought a blue mug", "always", 0.3, weeksLife},
	} {
		assert.Equal(t, c.want, lifespan(c.fact, c.lasts, c.relevance), c.fact)
	}
	d := digest{Facts: []digestFact{
		{Message: 1, About: "author", Fact: "Is parking the car", Confidence: 1, Relevance: 1, Lasts: "hours"},
		{Message: 1, About: "author", Fact: "Is visiting Rome", Confidence: 1, Relevance: 1, Lasts: "days"},
	}}
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	got := d.memories([]Message{chat(1, timo, "Timo", "parking, then off to Rome")}, 0.5, now)
	require.Len(t, got, 1, "what someone is doing right now isn't remembered")
	assert.Equal(t, now.Add(passingLife), got[0].ExpiresAt)
}

func TestRelatedMemories(t *testing.T) {
	list := []Memory{
		{ID: "cat", Content: "Has a cat named Mochi"},
		{ID: "printer", Content: "Owns a 3D printer"},
		{ID: "guitar", Content: "Plays the guitar"},
		{ID: "bread", Content: "Bakes sourdough bread"},
		{ID: "nick", Content: "Is called Lucks for short"},
		{ID: "asked", Content: "Wants short answers", Explicit: true},
	}
	ids := func(list []Memory) string {
		var res []string
		for _, m := range list {
			res = append(res, m.ID)
		}
		return strings.Join(res, " ")
	}
	assert.Equal(t, "printer nick asked", ids(related(list, "my printer is jammed", 0)))
	assert.Equal(t, "nick asked", ids(related(list, "good morning", 0)))
	assert.Equal(t, ids(list), ids(related(list, "good morning", 100)))
	extra := 0
	for range 1000 {
		n := len(related(list, "good morning", 15)) - 2
		assert.LessOrEqual(t, n, maxUnrelated)
		if n > 0 {
			extra++
		}
	}
	assert.InDelta(t, 150, extra, 70, "only now and then")
}

func TestLetsGoOfOldTalk(t *testing.T) {
	p, cfg := nuggette(t), testConfig().Context
	now := time.Date(2026, 12, 29, 20, 0, 0, 0, time.UTC)
	said := func(id int, ago time.Duration, text string) Message {
		m := chat(id, timo, "Timo", text)
		m.CreatedAt = now.Add(-ago)
		return m
	}
	in := promptInput{Personality: p, Now: now, Current: []Message{said(100, 0, "hey")}, Summary: "Timo was driving.", SummaryAt: now.Add(-3 * time.Hour)}
	for n := range 30 {
		in.History = append(in.History, said(99-n, 3*time.Hour+time.Duration(n)*time.Minute, fmt.Sprintf("old-%d.", n)))
	}
	text := ""
	for _, m := range buildPrompt(in, cfg).Messages {
		text += m.Content + "\n"
	}
	assert.Contains(t, text, "[3 hours later.")
	assert.Equal(t, 1, strings.Count(text, " later. What people"))
	assert.Contains(t, text, "old-0.")
	assert.Contains(t, text, "old-11.")
	assert.NotContains(t, text, "old-12.", "what's long over fades")
	assert.Contains(t, text, "Timo was driving.")

	in.History = []Message{said(99, 5*time.Minute, "just now")}
	in.SummaryAt = now.Add(-3 * 24 * time.Hour)
	text = ""
	for _, m := range buildPrompt(in, cfg).Messages {
		text += m.Content + "\n"
	}
	assert.NotContains(t, text, " later. What people")
	assert.NotContains(t, text, "Timo was driving.", "the notes are days old")
}

func TestForgets(t *testing.T) {
	testBot(t, "memories that ran out", func(t *testing.T, b *bot) {
		b.store.memories = []Memory{
			{ID: "trip", GuildID: guildID, UserID: timo, Content: "Is visiting Rome", Confidence: 1, Relevance: 1, ExpiresAt: b.i.p.now().Add(30 * time.Minute)},
			{ID: "cat", GuildID: guildID, UserID: timo, Content: "Has a cat named Mochi", Confidence: 1, Relevance: 1},
		}
		b.send(mention(b.message(general, timo, "hi")))
		b.wait()
		assert.Contains(t, prompts(b.model.requests[0]), "Is visiting Rome")
		b.sleep(40 * time.Minute)
		require.Len(t, b.store.memories, 2, "the cleanup is once an hour")
		assert.NotContains(t, b.ai(timo, general, "memories", nil), "Rome")
		b.sleep(2 * time.Hour)
		b.send(mention(b.message(general, timo, "hi")))
		b.wait()
		assert.NotContains(t, prompts(b.model.requests[1]), "Is visiting Rome")
		assert.Contains(t, prompts(b.model.requests[1]), "Mochi")
		b.sleep(25 * time.Hour)
		b.send(mention(b.message(general, timo, "hi")))
		b.wait()
		require.Len(t, b.store.memories, 1)
		assert.Equal(t, "cat", b.store.memories[0].ID)
	})
	testBot(t, "renews long notes right away, once", func(t *testing.T, b *bot) {
		b.store.channels[general] = Channel{ID: general, GuildID: guildID, Summary: strings.Repeat("Timo parked the car. ", 200)}
		b.model.digest = `{"summary": "They chat."}`
		for range 3 {
			b.send(mention(b.message(general, timo, "hi")))
			b.wait()
		}
		assert.Len(t, b.model.digests, 1)
		assert.Equal(t, "They chat.", b.store.channels[general].Summary)
	})
}
