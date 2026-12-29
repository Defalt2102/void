package chatbot

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/chatbot/llm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (d *fakeDiscord) CreatePrivateChannel(_ context.Context, user discord.UserID) (*discord.Channel, error) {
	if user == ownerID {
		return nil, &httputil.HTTPError{Status: http.StatusForbidden}
	}
	return &discord.Channel{ID: map[discord.UserID]discord.ChannelID{timo: timoDM, mia: miaDM}[user]}, nil
}

func (d *fakeDiscord) EditInteractionResponse(_ context.Context, _ discord.AppID, _ string, r api.EditInteractionResponseData) (*discord.Message, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.replies[len(d.replies)-1].Content = r.Content
	return nil, nil
}

func TestSay(t *testing.T) {
	cfg := sleepConfig()
	cfg.MamaID = mia.String()
	say := func(b *bot, by, to discord.UserID) string {
		return b.ai(by, general, "say", map[string]any{"user": to.String(), "instruction": "go say hi and introduce yourself"})
	}
	testBotWith(t, "sends it and shows what", cfg, func(t *testing.T, b *bot) {
		b.store.memories = []Memory{{ID: "x", UserID: timo, ChannelID: timoDM, Content: "Has a secret crush", Confidence: 1, Relevance: 1}}
		b.store.messages = append(b.store.messages, Message{ID: 1, ChannelID: timoDM, AuthorID: timo, AuthorName: "Timo", Content: "don't tell anyone", CreatedAt: b.i.p.now()})
		b.model.reply = "Mama told me to say hi~ I'm Nuggette (＾▽＾)"
		feedback := say(b, mia, timo)
		require.Len(t, b.sent(), 1)
		assert.Contains(t, feedback, timo.Mention())
		assert.Contains(t, feedback, b.sent()[0], "it shows exactly what was sent")
		require.Len(t, b.model.requests, 1)
		prompt := prompts(b.model.requests[0])
		assert.Contains(t, prompt, `Mama asked you to do this: "go say hi and introduce yourself"`)
		assert.NotContains(t, prompt, "secret crush", "who asked would read it")
		assert.NotContains(t, prompt, "don't tell anyone")

		b.send(b.dm(timoDM, timo, "oh hi!"))
		wait()
		require.Len(t, b.model.requests, 2)
		assert.Contains(t, prompts(b.model.requests[1]), "Mama told me to say hi", "it knows what it wrote")
	})
	testBotWith(t, "not always", cfg, func(t *testing.T, b *bot) {
		assert.Contains(t, say(b, timo, mia), "Manage Server")
		assert.Contains(t, say(b, mia, stranger), "aren't in this server")
		assert.Contains(t, say(b, mia, ownerID), "don't accept direct messages")
		assert.Empty(t, b.model.requests)
		b.model.err = &llm.Error{Kind: llm.ErrorResponse, Message: "status 500"}
		assert.Contains(t, say(b, mia, timo), "nothing was sent")
		b.model.err = nil
		time.Sleep(14 * time.Hour)
		assert.Contains(t, say(b, mia, timo), "asleep")
		assert.Empty(t, b.sent())
	})
}

func TestSaySecretly(t *testing.T) {
	for text, secret := range map[string]bool{
		"ask if they want to play, dont mention me": true, "say hi but don't tell them I sent you": true, "say hi anonymously": true,
		"wish them luck without saying who sent you": true, "sag hallo, aber erwähne mich nicht": true, "sag hallo ohne mich zu erwähnen": true,
		"go say hi and introduce yourself": false, "tell them I'm not coming today": false, "sag ihm auf deutsch gute besserung": false,
		"don't be shy, tell them they did great": false,
	} {
		assert.Equal(t, secret, secretPattern.MatchString(text), text)
		assert.Equal(t, !secret, strings.Contains(sayTask("Lina", "Timo", text), "Lina"), text)
	}
	cfg := testConfig()
	cfg.DirectMessages = true
	testBotWith(t, "or not at all", cfg, func(t *testing.T, b *bot) {
		options := map[string]any{"user": timo.String(), "instruction": "say hi, dont mention me"}
		b.model.reply = "Mama sent me to say hi~"
		assert.Contains(t, b.ai(mia, general, "say", options), "nothing was sent")
		assert.Empty(t, b.sent())
		b.model.reply = "Hi Timmy~"
		assert.Contains(t, b.ai(mia, general, "say", options), "Sent to")
		assert.Len(t, b.sent(), 1)
	})
}
