package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/chatbot"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChatbotStore(t *testing.T) {
	c := testDB(t)
	ctx := context.Background()
	_, err := c.DB.Exec(ctx, `
INSERT INTO users (id, email, display_name, discord_id, discord_username, created_at, updated_at)
VALUES ('chatbot_user', 'chatbot@example.com', 'Test', 'chatbot_user', 'test', now(), now()) ON CONFLICT DO NOTHING;
DELETE FROM apps WHERE id IN ('chatbot_a', 'chatbot_b');
DELETE FROM chatbot_usage WHERE app_id IN ('chatbot_a', 'chatbot_b');
INSERT INTO apps (id, name, owner_user_id, creator_user_id, discord_token, discord_id, created_at, updated_at) VALUES
('chatbot_a', 'A', 'chatbot_user', 'chatbot_user', 't', 'chatbot_a', now(), now()),
('chatbot_b', 'B', 'chatbot_user', 'chatbot_user', 't', 'chatbot_b', now(), now());`)
	require.NoError(t, err)

	const a, b = "chatbot_a", "chatbot_b"
	const guild, otherGuild = discord.GuildID(1), discord.GuildID(2)
	const channel, otherChannel = discord.ChannelID(10), discord.ChannelID(11)
	const timo, mia, self = discord.UserID(20), discord.UserID(21), discord.UserID(22)
	now := time.Now().UTC().Truncate(time.Microsecond)
	message := func(id discord.MessageID, author discord.UserID) chatbot.Message {
		return chatbot.Message{
			ID: id, GuildID: guild, ChannelID: channel, AuthorID: author, AuthorName: "Name", FromSelf: author == self,
			Content: "Hi (´；ω；`)", CreatedAt: now,
		}
	}
	ids := func(app string) []discord.MessageID {
		list, err := c.ChatbotMessages(ctx, app, channel, 1<<62, 100)
		require.NoError(t, err)
		res := []discord.MessageID{}
		for _, m := range list {
			res = append(res, m.ID)
		}
		return res
	}

	// Settings.
	settings, err := c.ChatbotGuild(ctx, a, guild)
	require.NoError(t, err)
	assert.Equal(t, chatbot.GuildSettings{}, settings)
	seconds := 0
	settings = chatbot.GuildSettings{Enabled: true, CooldownSeconds: &seconds}
	require.NoError(t, c.SetChatbotGuild(ctx, a, guild, settings))
	require.NoError(t, c.SetChatbotGuild(ctx, a, guild, settings))
	got, err := c.ChatbotGuild(ctx, a, guild)
	require.NoError(t, err)
	assert.Equal(t, settings, got)
	got, err = c.ChatbotGuild(ctx, b, guild)
	require.NoError(t, err)
	assert.False(t, got.Enabled, "apps are separate")

	// Channels keep their other fields when one changes.
	require.NoError(t, c.TrackChatbotChannel(ctx, a, guild, channel))
	require.NoError(t, c.SetChatbotChannelSettings(ctx, a, guild, channel, chatbot.ChannelSettings{Mode: chatbot.ChannelModeAll}))
	require.NoError(t, c.SetChatbotChannelSummary(ctx, a, channel, "summary", 0, 5))
	require.NoError(t, c.SetChatbotChannelSummary(ctx, a, channel, "too late", 0, 6))
	ch, err := c.ChatbotChannel(ctx, a, guild, channel)
	require.NoError(t, err)
	assert.Equal(t, chatbot.Channel{
		ID: channel, GuildID: guild, Tracked: true, Summary: "summary", SummaryUntil: 5, Settings: chatbot.ChannelSettings{Mode: chatbot.ChannelModeAll},
	}, ch)
	list, err := c.ChatbotChannels(ctx, a, guild)
	require.NoError(t, err)
	assert.Equal(t, []chatbot.Channel{ch}, list)

	// Messages.
	for _, m := range []chatbot.Message{message(1, timo), message(3, mia), message(2, timo), message(2, timo)} {
		require.NoError(t, c.SaveChatbotMessage(ctx, a, m))
	}
	reply := message(4, self)
	reply.ReplyToID = 2
	require.NoError(t, c.SaveChatbotMessage(ctx, a, reply))
	require.NoError(t, c.SaveChatbotMessage(ctx, b, message(1, timo)))
	assert.Equal(t, []discord.MessageID{4, 3, 2, 1}, ids(a))
	limited, err := c.ChatbotMessages(ctx, a, channel, 3, 2)
	require.NoError(t, err)
	assert.Equal(t, []chatbot.Message{message(3, mia), message(2, timo)}, limited)
	byTimo, err := c.ChatbotAuthorMessages(ctx, a, guild, timo, 2, 10)
	require.NoError(t, err)
	assert.Equal(t, []chatbot.Message{message(1, timo)}, byTimo)
	none, err := c.ChatbotAuthorMessages(ctx, a, otherGuild, timo, 100, 10)
	require.NoError(t, err)
	assert.Empty(t, none)
	missing, err := c.ChatbotMessage(ctx, a, otherChannel, 1)
	require.NoError(t, err)
	assert.Nil(t, missing)
	require.NoError(t, c.EditChatbotMessage(ctx, a, 1, "edited"))
	one, err := c.ChatbotMessage(ctx, a, channel, 1)
	require.NoError(t, err)
	assert.Equal(t, "edited", one.Content)

	// Memories.
	memory := func(id string, user discord.UserID, from discord.MessageID, explicit bool) chatbot.Memory {
		return chatbot.Memory{
			ID: id, GuildID: guild, UserID: user, ChannelID: channel, MessageID: from, Content: id, Explicit: explicit,
			Confidence: 0.9, Relevance: 0.5, CreatedAt: now, UpdatedAt: now,
		}
	}
	memories := func(user discord.UserID) []string {
		list, err := c.ChatbotMemories(ctx, a, guild, user)
		require.NoError(t, err)
		res := []string{}
		for _, m := range list {
			res = append(res, m.ID)
		}
		return res
	}
	for _, m := range []chatbot.Memory{
		memory("t1", timo, 1, false), memory("m1", mia, 3, false), memory("lore1", 0, 1, false), memory("lore2", 0, 1, true), memory("lore3", 0, 3, false),
	} {
		require.NoError(t, c.SaveChatbotMemory(ctx, a, m))
	}
	changed := memory("t1", timo, 1, true)
	changed.Content, changed.UpdatedAt = "new", now.Add(time.Second)
	require.NoError(t, c.SaveChatbotMemory(ctx, a, changed))
	stored, err := c.ChatbotMemories(ctx, a, guild, timo)
	require.NoError(t, err)
	assert.Equal(t, []chatbot.Memory{changed}, stored)
	require.NoError(t, c.DeleteChatbotMemory(ctx, a, guild, timo, "m1"))
	assert.Equal(t, []string{"m1"}, memories(mia), "only the owner's can be deleted")
	require.NoError(t, c.DeleteChatbotMessages(ctx, a, []discord.MessageID{3}))
	assert.Equal(t, []string{}, memories(mia), "what was learned from a message goes with it")
	assert.Equal(t, []string{"lore1", "lore2"}, memories(0))

	passing := memory("passing", mia, 0, false)
	passing.ExpiresAt = now.Add(time.Hour)
	require.NoError(t, c.SaveChatbotMemory(ctx, a, passing))
	kept, err := c.ChatbotMemories(ctx, a, guild, mia)
	require.NoError(t, err)
	assert.Equal(t, []chatbot.Memory{passing}, kept)
	require.NoError(t, c.DeleteExpiredChatbotMemories(ctx, a, now))
	assert.Equal(t, []string{"passing"}, memories(mia))
	require.NoError(t, c.DeleteExpiredChatbotMemories(ctx, a, passing.ExpiresAt))
	assert.Equal(t, []string{}, memories(mia))
	assert.Equal(t, []string{"lore1", "lore2"}, memories(0), "others stay")

	// Usage.
	id, err := c.StartChatbotUsage(ctx, a, chatbot.Usage{GuildID: guild, UserID: timo, Status: "pending", InputTokens: 900, CostUSD: 1, CreatedAt: now})
	require.NoError(t, err)
	require.NoError(t, c.FinishChatbotUsage(ctx, id, chatbot.Usage{Status: "ok", InputTokens: 100, OutputTokens: 5, CostUSD: 0.25, Latency: 1500 * time.Millisecond}))
	_, err = c.StartChatbotUsage(ctx, b, chatbot.Usage{GuildID: guild, Status: "failed", InputTokens: 1, CreatedAt: now})
	require.NoError(t, err)
	totals, err := c.ChatbotUsage(ctx, a, guild, now.Add(-time.Minute))
	require.NoError(t, err)
	assert.Equal(t, chatbot.UsageTotals{Requests: 1, InputTokens: 100, OutputTokens: 5, CostUSD: 0.25, AvgLatency: 1500 * time.Millisecond}, totals)
	totals, err = c.ChatbotUsage(ctx, "", 0, now)
	require.NoError(t, err)
	assert.Equal(t, int64(2), totals.Requests, "limits count all apps")
	totals, err = c.ChatbotUsage(ctx, "", 0, now.Add(time.Minute))
	require.NoError(t, err)
	assert.Equal(t, chatbot.UsageTotals{}, totals)

	for n, u := range []chatbot.Usage{
		{ChannelID: channel, UserID: timo, Purpose: "chat", Status: "ok"}, {ChannelID: channel, UserID: timo, Purpose: "chat", Status: "ok"},
		{ChannelID: channel, Purpose: "chat", Status: "failed"}, {ChannelID: channel, Purpose: "memory", Status: "ok"},
		{ChannelID: otherChannel, Purpose: "chat", Status: "ok"}, {ChannelID: channel, GuildID: guild, Purpose: "chat", Status: "ok"},
	} {
		u.CreatedAt = now.Add(time.Duration(n) * time.Millisecond)
		_, err := c.StartChatbotUsage(ctx, a, u)
		require.NoError(t, err)
	}
	direct, err := c.ChatbotDirectReplies(ctx, a, channel, now)
	require.NoError(t, err)
	assert.Equal(t, 2, direct)

	// Opting out and deleting a member's data.
	require.NoError(t, c.SaveChatbotMessage(ctx, a, message(6, mia)))
	require.NoError(t, c.SetChatbotOptedOut(ctx, a, timo, true))
	out, err := c.ChatbotOptedOut(ctx, a, timo)
	require.NoError(t, err)
	assert.True(t, out)
	require.NoError(t, c.DeleteChatbotUserData(ctx, a, timo))
	assert.Equal(t, []discord.MessageID{6}, ids(a), "their messages and the reply to them are gone")
	assert.Equal(t, []string{}, memories(timo))
	assert.Equal(t, []string{"lore2"}, memories(0))
	require.NoError(t, c.SetChatbotChannelSummary(ctx, a, channel, "about timo", 5, 6))
	ch, err = c.ChatbotChannel(ctx, a, guild, channel)
	require.NoError(t, err)
	assert.Empty(t, ch.Summary, "a summary that was being written isn't saved")
	require.NoError(t, c.SaveChatbotMessage(ctx, a, message(7, timo)))
	require.NoError(t, c.SaveChatbotMemory(ctx, a, memory("t2", timo, 7, false)))
	assert.Equal(t, []discord.MessageID{6}, ids(a))
	assert.Equal(t, []string{}, memories(timo))
	assert.Equal(t, []discord.MessageID{1}, ids(b), "the other app keeps its own")
	require.NoError(t, c.SetChatbotOptedOut(ctx, a, timo, false))
	require.NoError(t, c.SaveChatbotMessage(ctx, a, message(7, timo)))
	assert.Equal(t, []discord.MessageID{7, 6}, ids(a))

	// Mood, people and plans.
	state := chatbot.GuildState{Mood: 0.5, MoodAt: now, InitiativeDay: "2026-12-29", Initiatives: 1}
	require.NoError(t, c.SetChatbotState(ctx, a, guild, state))
	require.NoError(t, c.SetChatbotGuild(ctx, a, guild, settings))
	gotState, err := c.ChatbotState(ctx, a, guild)
	require.NoError(t, err)
	assert.Equal(t, state, gotState, "changing settings keeps it")
	empty, err := c.ChatbotState(ctx, a, otherGuild)
	require.NoError(t, err)
	assert.Equal(t, chatbot.GuildState{}, empty)

	person := func(id discord.UserID, from discord.MessageID) chatbot.Person {
		return chatbot.Person{GuildID: guild, UserID: id, Name: "Name", Replies: 3, Days: 2, LastSeen: now, AwaySince: now.Add(-time.Hour),
			Birthday: chatbot.Birthday{Month: 5, Day: 3, ChannelID: channel, DM: true, MessageID: from, WishedYear: 2025}}
	}
	plan := func(id string, user discord.UserID, from discord.MessageID) chatbot.Plan {
		return chatbot.Plan{ID: id, GuildID: guild, UserID: user, ChannelID: channel, DM: true, MessageID: from, About: "the exam", DueAt: now}
	}
	people := func() int {
		list, err := c.ChatbotBirthdays(ctx, a, guild)
		require.NoError(t, err)
		return len(list)
	}
	plans := func(user discord.UserID) int {
		list, err := c.ChatbotPlans(ctx, a, guild, user)
		require.NoError(t, err)
		return len(list)
	}
	nobody, err := c.ChatbotPerson(ctx, a, guild, timo)
	require.NoError(t, err)
	assert.Nil(t, nobody)
	for n, id := range []discord.UserID{timo, mia} {
		require.NoError(t, c.SaveChatbotPerson(ctx, a, person(id, discord.MessageID(50+n))))
		require.NoError(t, c.SaveChatbotPlan(ctx, a, plan(id.String(), id, discord.MessageID(50+n))))
	}
	known, err := c.ChatbotPerson(ctx, a, guild, timo)
	require.NoError(t, err)
	assert.Equal(t, person(timo, 50), *known)
	stored2, err := c.ChatbotPlans(ctx, a, guild, timo)
	require.NoError(t, err)
	assert.Equal(t, []chatbot.Plan{plan("20", timo, 50)}, stored2)
	assert.Equal(t, 2, plans(0))
	assert.Equal(t, 2, people())
	require.NoError(t, c.DeleteChatbotMessages(ctx, a, []discord.MessageID{50}))
	assert.Equal(t, 1, plans(0), "they go with the message")
	assert.Equal(t, 1, people())
	require.NoError(t, c.SetChatbotOptedOut(ctx, a, mia, true))
	require.NoError(t, c.DeleteChatbotUserData(ctx, a, mia))
	require.NoError(t, c.SaveChatbotPerson(ctx, a, person(mia, 60)))
	require.NoError(t, c.SaveChatbotPlan(ctx, a, plan("x", mia, 60)))
	assert.Zero(t, plans(0)+people(), "nothing about someone who opted out")
	require.NoError(t, c.SaveChatbotPerson(ctx, a, person(timo, 61)))
	require.NoError(t, c.SaveChatbotPlan(ctx, a, plan("y", timo, 61)))
	require.NoError(t, c.DeleteChatbotPlan(ctx, b, "y"))
	assert.Equal(t, 1, plans(timo), "apps are separate")

	// Clearing, retention and reset.
	require.NoError(t, c.ClearChatbotChannel(ctx, a, guild, channel, 6))
	assert.Equal(t, []discord.MessageID{7}, ids(a))
	ch, err = c.ChatbotChannel(ctx, a, guild, channel)
	require.NoError(t, err)
	assert.Equal(t, discord.MessageID(6), ch.ClearedUntil)
	assert.Equal(t, chatbot.ChannelModeAll, ch.Settings.Mode)
	require.NoError(t, c.DeleteChatbotMessagesBefore(ctx, a, now))
	assert.Equal(t, []discord.MessageID{7}, ids(a))
	require.NoError(t, c.DeleteChatbotMessagesBefore(ctx, a, now.Add(time.Second)))
	assert.Empty(t, ids(a))
	require.NoError(t, c.ResetChatbotGuild(ctx, a, guild))
	got, err = c.ChatbotGuild(ctx, a, guild)
	require.NoError(t, err)
	assert.False(t, got.Enabled)
	assert.Equal(t, []string{}, memories(0))
	assert.Zero(t, plans(0)+people())
}
