package chatbot

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommandDefinition(t *testing.T) {
	p := NewPlugin(testConfig(), newMemStore())
	require.Len(t, p.Commands(), 1)
	raw, err := json.Marshal(p.Commands()[0].Data)
	require.NoError(t, err)
	var data struct {
		Contexts []int `json:"contexts"`
		Options  []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Options     []struct {
				Name        string `json:"name"`
				Description string `json:"description"`
			} `json:"options"`
		} `json:"options"`
	}
	require.NoError(t, json.Unmarshal(raw, &data))
	assert.Equal(t, []int{0}, data.Contexts, "not in direct messages")

	var names []string
	for _, sub := range data.Options {
		names = append(names, sub.Name)
		assert.LessOrEqual(t, len(sub.Description), 100)
		for _, o := range sub.Options {
			assert.NotEmpty(t, o.Description)
			assert.LessOrEqual(t, len(o.Description), 100, o.Name)
		}
	}
	handled := slices.Concat(slices.Collect(maps.Keys(adminCommands)), slices.Collect(maps.Keys(memberCommands)))
	assert.ElementsMatch(t, handled, names)
	assert.ElementsMatch(t, []string{"enable", "disable", "status", "settings", "say", "usage", "reset", "personality", "remember", "forget", "memories", "clearcontext", "model"}, names)
	assert.Contains(t, p.ResourceIDs(), "cmd_ai")
	assert.Contains(t, p.ResourceIDs(), "event_message_create")
}

func TestAdminCommandsNeedPermission(t *testing.T) {
	testBot(t, "members", func(t *testing.T, b *bot) {
		b.store.memories = []Memory{{ID: "lore", GuildID: guildID, Content: "Lore"}}
		before := b.store.guilds[guildID]
		for name := range adminCommands {
			reply := b.ai(timo, general, name, map[string]any{"confirm": true, "name": "other", "cooldown": 0})
			assert.Contains(t, reply, "Manage Server permission", name)
		}
		assert.Contains(t, b.ai(timo, general, "remember", map[string]any{"text": "x y z", "about": "server"}), "Manage Server permission")
		assert.Contains(t, b.ai(timo, general, "forget", map[string]any{"memory": "all", "about": "server"}), "Manage Server permission")
		assert.Equal(t, before, b.store.guilds[guildID])
		assert.Len(t, b.store.memories, 1)
	})
	testBot(t, "admins and the owner", func(t *testing.T, b *bot) {
		for _, user := range []discord.UserID{mia, ownerID} {
			for name := range adminCommands {
				assert.NotContains(t, b.ai(user, general, name, nil), "permission", name)
			}
		}
	})
	testBot(t, "other servers", func(t *testing.T, b *bot) {
		b.i.p.cfg.GuildIDs = nil
		assert.Contains(t, b.ai(mia, general, "enable", nil), "isn't set up")
	})
}

func TestAdminCommands(t *testing.T) {
	testBot(t, "enable and disable", func(t *testing.T, b *bot) {
		b.ai(mia, general, "disable", nil)
		assert.False(t, b.store.guilds[guildID].Enabled)
		assert.Contains(t, b.ai(mia, general, "enable", map[string]any{"channel": random.String()}), "every message in <#201>")
		assert.True(t, b.store.guilds[guildID].Enabled)
		assert.Equal(t, ChannelModeAll, b.store.channels[random].Settings.Mode)
		b.ai(mia, general, "enable", map[string]any{"channel": random.String(), "mode": "mentions"})
		assert.Equal(t, ChannelModeMentions, b.store.channels[random].Settings.Mode)
		b.ai(mia, general, "disable", map[string]any{"channel": random.String()})
		assert.Equal(t, ChannelModeOff, b.store.channels[random].Settings.Mode)
		assert.True(t, b.store.guilds[guildID].Enabled)
		assert.Contains(t, b.ai(mia, general, "enable", map[string]any{"mode": "all"}), "Pick a channel")
	})
	testBot(t, "settings", func(t *testing.T, b *bot) {
		reply := b.ai(mia, general, "settings", nil)
		assert.Contains(t, reply, "5s")
		reply = b.ai(mia, general, "settings", map[string]any{"cooldown": 0, "learn": false, "kaomojis": "sometimes", "spontaneous": 5, "memories": "isolated"})
		assert.Contains(t, reply, "0s")
		assert.Contains(t, reply, "joins in 5%")
		s := b.store.guilds[guildID]
		assert.Equal(t, 0, *s.CooldownSeconds)
		assert.False(t, *s.Learn)
		assert.Equal(t, KaomojisSometimes, s.Kaomojis)
		assert.Equal(t, ChannelSettings{SpontaneousPercent: 5, Sharing: SharingIsolated}, b.store.channels[general].Settings)

		assert.Contains(t, b.ai(mia, general, "settings", map[string]any{"cooldown": -1}), "isn't allowed")
		assert.Contains(t, b.ai(mia, general, "settings", map[string]any{"memories": "shared", "channel": private.String()}), "in the channel itself")
		assert.Empty(t, b.store.channels[private].Settings.Sharing)
	})
	testBot(t, "model", func(t *testing.T, b *bot) {
		assert.Contains(t, b.ai(mia, general, "model", nil), "**test** (in use)")
		assert.Contains(t, b.ai(mia, general, "model", map[string]any{"name": "other"}), "**other** (in use)")
		assert.Contains(t, b.ai(mia, general, "model", map[string]any{"name": "https://evil.example"}), "no model")
		assert.Equal(t, "other", b.store.guilds[guildID].Model)
		b.send(mention(b.message(general, timo, "hi")))
		b.wait()
		assert.Equal(t, "other", b.store.usage[0].Model)
	})
	testBot(t, "clearcontext", func(t *testing.T, b *bot) {
		b.send(mention(b.message(general, timo, "the old topic")))
		b.wait()
		b.ai(mia, general, "clearcontext", nil)
		b.send(mention(b.message(general, timo, "hi")))
		b.wait()
		assert.NotContains(t, prompts(b.model.requests[1]), "the old topic")
	})
	testBot(t, "reset", func(t *testing.T, b *bot) {
		b.send(mention(b.message(general, timo, "hi")))
		b.wait()
		assert.Contains(t, b.ai(mia, general, "reset", map[string]any{"confirm": false}), "Nothing was deleted")
		assert.NotEmpty(t, b.store.messages)
		b.ai(mia, general, "reset", map[string]any{"confirm": true})
		assert.Empty(t, b.store.messages)
		assert.False(t, b.store.guilds[guildID].Enabled)
		assert.NotEmpty(t, b.store.usage)
	})
	testBot(t, "usage and personality", func(t *testing.T, b *bot) {
		b.send(mention(b.message(general, timo, "hi")))
		b.wait()
		assert.Contains(t, b.ai(mia, general, "usage", nil), "Requests: 1")
		reply := b.ai(mia, general, "personality", nil)
		assert.Contains(t, reply, "Nuggette")
		assert.NotContains(t, reply, "Too long")
	})
}

func TestMemberCommands(t *testing.T) {
	testBot(t, "remember, memories and forget", func(t *testing.T, b *bot) {
		assert.Contains(t, b.ai(timo, general, "memories", nil), "nothing yet")
		b.ai(timo, general, "remember", map[string]any{"text": "I love strawberry cake"})
		b.ai(mia, general, "remember", map[string]any{"text": "I love violins"})
		b.ai(mia, general, "remember", map[string]any{"text": "Friday is movie night", "about": "server"})

		reply := b.ai(timo, general, "memories", nil)
		assert.Contains(t, reply, "strawberry")
		assert.NotContains(t, reply, "violins", "others' memories are never shown")
		assert.NotContains(t, b.ai(mia, general, "memories", nil), "strawberry", "not to admins either")
		assert.Contains(t, b.ai(timo, general, "memories", map[string]any{"about": "server"}), "movie night")

		id := func(user discord.UserID) string {
			list, _ := b.store.ChatbotMemories(t.Context(), testApp, guildID, user)
			require.Len(t, list, 1)
			return list[0].ID
		}
		assert.Contains(t, b.ai(timo, general, "forget", map[string]any{"memory": id(mia)}), "no memory with that ID")
		assert.Equal(t, "Forgotten.", b.ai(timo, general, "forget", map[string]any{"memory": id(timo)}))
		assert.Equal(t, "Forgotten.", b.ai(mia, general, "forget", map[string]any{"memory": id(0), "about": "server"}))
		assert.Len(t, b.store.memories, 1)
	})
	testBot(t, "keeps no secrets", func(t *testing.T, b *bot) {
		assert.Contains(t, b.ai(timo, general, "remember", map[string]any{"text": "my password: hunter2"}), "don't keep")
		assert.Empty(t, b.store.memories)
	})
	testBot(t, "private channels stay private", func(t *testing.T, b *bot) {
		assert.Contains(t, b.ai(mia, private, "remember", map[string]any{"text": "The surprise party is on Monday", "about": "server"}), "only comes up in this channel")
		assert.NotContains(t, b.ai(timo, general, "memories", map[string]any{"about": "server"}), "surprise")
		assert.Contains(t, b.ai(timo, private, "memories", map[string]any{"about": "server"}), "surprise")
	})
	testBot(t, "opting out", func(t *testing.T, b *bot) {
		b.ai(timo, general, "remember", map[string]any{"text": "I love strawberry cake"})
		b.ai(timo, general, "memories", map[string]any{"privacy": "out"})
		assert.Empty(t, b.store.memories)
		assert.Contains(t, b.ai(timo, general, "remember", map[string]any{"text": "I love cake"}), "opted out")
		b.send(mention(b.message(general, timo, "a secret thing")))
		b.wait()
		assert.Len(t, b.sent(), 1, "it still answers")
		assert.Empty(t, b.store.messages, "but keeps nothing")
		b.ai(timo, general, "memories", map[string]any{"privacy": "in"})
		assert.Contains(t, b.ai(timo, general, "remember", map[string]any{"text": "I love cake"}), "Got it")
	})
	testBot(t, "pages", func(t *testing.T, b *bot) {
		for i := range 20 {
			b.store.memories = append(b.store.memories, Memory{ID: fmt.Sprint("m", i), GuildID: guildID, UserID: timo, Content: fmt.Sprintf("Fact %d", i)})
		}
		assert.Contains(t, b.ai(timo, general, "memories", nil), "page 1 of 3")
		assert.Contains(t, b.ai(timo, general, "memories", map[string]any{"page": 99}), "Fact 19")
	})
}
