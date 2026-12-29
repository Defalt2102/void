package chatbot

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	timoDM   = discord.ChannelID(210)
	miaDM    = discord.ChannelID(211)
	stranger = discord.UserID(399)
)

// Member knows everyone in the server but the stranger.
func (d *fakeDiscord) Member(_ context.Context, guild discord.GuildID, user discord.UserID) (*discord.Member, error) {
	if guild != guildID || user == stranger {
		return nil, provider.ErrNotFound
	}
	return &discord.Member{User: discord.User{ID: user}}, nil
}

func dmConfig() Config {
	cfg := testConfig()
	cfg.DirectMessages = true
	return cfg
}

func (b *bot) dm(channel discord.ChannelID, author discord.UserID, content string) *gateway.MessageCreateEvent {
	e := b.message(channel, author, content)
	e.GuildID = 0
	return e
}

func (b *bot) dmCommand(user discord.UserID, channel discord.ChannelID, name string, options map[string]any) string {
	b.t.Helper()
	sub := discord.CommandInteractionOption{Name: name, Type: discord.SubcommandOptionType}
	for k, v := range options {
		raw, err := json.Marshal(v)
		require.NoError(b.t, err)
		sub.Options = append(sub.Options, discord.CommandInteractionOption{Name: k, Value: raw})
	}
	require.NoError(b.t, b.i.HandleCommand(b.c, &gateway.InteractionCreateEvent{InteractionEvent: discord.InteractionEvent{
		ID: discord.InteractionID(b.discord.newID()), ChannelID: channel, User: &discord.User{ID: user},
		Data: &discord.CommandInteraction{Name: "ai", Options: discord.CommandInteractionOptions{sub}},
	}}))
	return b.discord.replies[len(b.discord.replies)-1].Content.Val
}

func TestDirectMessages(t *testing.T) {
	testBot(t, "off by default", func(t *testing.T, b *bot) {
		b.send(b.dm(timoDM, timo, "hi"))
		b.wait()
		assert.Empty(t, b.model.requests)
		assert.Empty(t, b.store.messages)
		for _, e := range b.i.p.Events() {
			assert.False(t, e.DirectMessages)
		}
		assert.Contains(t, b.dmCommand(timo, timoDM, "memories", nil), "only works in a server")
	})
	testBotWith(t, "answers without a mention", dmConfig(), func(t *testing.T, b *bot) {
		b.send(b.dm(timoDM, timo, "hi there"))
		b.wait()
		require.Equal(t, []string{"Hello~ (＾▽＾)"}, b.sent())
		assert.Nil(t, b.discord.sent[0].Reference)
		p := prompts(b.model.requests[0])
		assert.Contains(t, p, "hi there")
		assert.Contains(t, p, "private direct message")

		b.send(b.dm(timoDM, timo, "and now?"))
		b.wait()
		require.Len(t, b.model.requests, 2)
		assert.Contains(t, prompts(b.model.requests[1]), "hi there", "it remembers the conversation")
	})
	testBotWith(t, "only members of a server it's on in", dmConfig(), func(t *testing.T, b *bot) {
		b.send(b.dm(miaDM, stranger, "hi"))
		b.wait()
		assert.Empty(t, b.model.requests)
		assert.Empty(t, b.store.messages)

		b.store.guilds[guildID] = GuildSettings{}
		b.send(b.dm(timoDM, timo, "hi"))
		b.wait()
		assert.Empty(t, b.model.requests)
	})
	testBotWith(t, "never bots", dmConfig(), func(t *testing.T, b *bot) {
		e := b.dm(timoDM, botID, "hi")
		e.Author.Bot = true
		b.send(e)
		b.wait()
		assert.Empty(t, b.model.requests)
	})
	testBotWith(t, "stay private", dmConfig(), func(t *testing.T, b *bot) {
		b.store.memories = []Memory{
			{ID: "dm", UserID: timo, ChannelID: timoDM, Content: "Plans a surprise party", Confidence: 1},
			{ID: "own", GuildID: guildID, UserID: timo, Content: "Loves strawberries", Confidence: 1},
			{ID: "lore", GuildID: guildID, Content: "The guild mascot is a nugget", Confidence: 1},
			{ID: "secret", GuildID: guildID, UserID: timo, ChannelID: private, Content: "Said in a private channel", Confidence: 1},
			{ID: "mia", GuildID: guildID, UserID: mia, Content: "Mia paints", Confidence: 1},
		}
		b.send(b.dm(timoDM, timo, "my surprise party secret"))
		b.wait()
		require.Len(t, b.model.requests, 1)
		p := prompts(b.model.requests[0])
		assert.Contains(t, p, "Plans a surprise party")
		assert.Contains(t, p, "Loves strawberries")
		assert.Contains(t, p, "mascot is a nugget")
		assert.NotContains(t, p, "Said in a private channel")
		assert.NotContains(t, p, "Mia paints")

		b.send(mention(b.message(general, timo, "surprise party?")))
		b.send(b.dm(miaDM, mia, "surprise party?"))
		b.wait()
		require.Len(t, b.model.requests, 3)
		for _, req := range b.model.requests[1:] {
			assert.NotContains(t, prompts(req), "Plans a surprise")
			assert.NotContains(t, prompts(req), "party secret")
		}
	})
	testBotWith(t, "learns about the member, not a server", dmConfig(), func(t *testing.T, b *bot) {
		b.model.digest = `{"summary": "They chat.", "facts": [
			{"message": 1, "about": "author", "fact": "Plays the violin", "confidence": 0.9, "relevance": 0.5},
			{"message": 1, "about": "server", "fact": "Friday is game night", "confidence": 0.9, "relevance": 0.5}]}`
		for range 31 {
			b.send(b.dm(timoDM, timo, "I play the violin"))
		}
		b.wait()
		require.Len(t, b.model.digests, 1)
		require.Len(t, b.store.memories, 1)
		m := b.store.memories[0]
		assert.Equal(t, timo, m.UserID)
		assert.Equal(t, timoDM, m.ChannelID)
		assert.False(t, m.GuildID.IsValid())
	})
	testBotWith(t, "deleted messages get no answer", dmConfig(), func(t *testing.T, b *bot) {
		e := b.dm(timoDM, timo, "oops")
		b.send(e)
		b.send(&gateway.MessageDeleteEvent{ID: e.ID, ChannelID: timoDM})
		b.wait()
		assert.Empty(t, b.model.requests)
		assert.Empty(t, b.store.messages)
	})
	testBotWith(t, "commands", dmConfig(), func(t *testing.T, b *bot) {
		assert.Contains(t, b.dmCommand(timo, timoDM, "remember", map[string]any{"text": "I like tea"}), "I'll remember")
		assert.Contains(t, b.dmCommand(timo, timoDM, "memories", nil), "I like tea")
		assert.NotContains(t, b.dmCommand(mia, miaDM, "memories", nil), "I like tea")
		assert.NotContains(t, b.ai(timo, general, "memories", nil), "I like tea")
		assert.Contains(t, b.dmCommand(timo, timoDM, "remember", map[string]any{"text": "lore", "about": "server"}), "permission")
		for name := range adminCommands {
			assert.Contains(t, b.dmCommand(ownerID, timoDM, name, map[string]any{"confirm": true}), "only works in a server", name)
		}
		b.dmCommand(timo, timoDM, "forget", map[string]any{"memory": "all"})
		assert.Empty(t, b.store.memories)
	})
}

// Any number of channels can be AI channels at once, each on its own.
func TestManyAIChannels(t *testing.T) {
	testBot(t, "enable and disable", func(t *testing.T, b *bot) {
		for _, ch := range []discord.ChannelID{general, random, private} {
			assert.Contains(t, b.ai(mia, general, "enable", map[string]any{"channel": ch.String()}), "every message in "+ch.Mention())
		}
		status := b.ai(mia, general, "status", nil)
		for _, ch := range []discord.ChannelID{general, random, private} {
			assert.Contains(t, status, ch.Mention()+": answers every message")
			b.send(b.message(ch, timo, "hi all"))
			b.wait()
		}
		require.Len(t, b.sent(), 3)

		b.ai(mia, general, "disable", map[string]any{"channel": random.String()})
		b.send(b.message(random, timo, "still there?"))
		b.send(b.message(general, timo, "and here?"))
		b.wait()
		assert.Len(t, b.sent(), 4, "the others stay on")
	})
}
