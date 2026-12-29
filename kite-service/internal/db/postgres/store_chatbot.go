package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kitecloud/kite/kite-service/internal/db/postgres/pgmodel"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/chatbot"
)

var _ chatbot.Store = (*Client)(nil)

// formatSnowflake returns an empty string for a missing ID.
func formatSnowflake[T ~uint64](id T) string {
	if id == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(id), 10)
}

func parseSnowflake[T ~uint64](s string) (T, error) {
	if s == "" {
		return 0, nil
	}
	id, err := strconv.ParseUint(s, 10, 64)
	return T(id), err
}

func timestamp(t time.Time) pgtype.Timestamp {
	return pgtype.Timestamp{Time: t.UTC(), Valid: true}
}

// chatbotTx runs the queries in a transaction.
func (c *Client) chatbotTx(ctx context.Context, run func(q *pgmodel.Queries) error) error {
	tx, err := c.DB.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := run(c.Q.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (c *Client) ChatbotGuild(ctx context.Context, appID string, guildID discord.GuildID) (chatbot.GuildSettings, error) {
	var res chatbot.GuildSettings
	row, err := c.Q.GetChatbotGuild(ctx, pgmodel.GetChatbotGuildParams{AppID: appID, GuildID: formatSnowflake(guildID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return res, nil
	} else if err != nil {
		return res, err
	}
	return res, json.Unmarshal(row.Settings, &res)
}

func (c *Client) SetChatbotGuild(ctx context.Context, appID string, guildID discord.GuildID, settings chatbot.GuildSettings) error {
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return c.Q.SetChatbotGuild(ctx, pgmodel.SetChatbotGuildParams{AppID: appID, GuildID: formatSnowflake(guildID), Settings: raw})
}

func (c *Client) ResetChatbotGuild(ctx context.Context, appID string, guildID discord.GuildID) error {
	guild := formatSnowflake(guildID)
	return c.chatbotTx(ctx, func(q *pgmodel.Queries) error {
		return errors.Join(
			q.DeleteChatbotGuild(ctx, pgmodel.DeleteChatbotGuildParams{AppID: appID, GuildID: guild}),
			q.DeleteChatbotGuildChannels(ctx, pgmodel.DeleteChatbotGuildChannelsParams{AppID: appID, GuildID: guild}),
			q.DeleteChatbotGuildMessages(ctx, pgmodel.DeleteChatbotGuildMessagesParams{AppID: appID, GuildID: guild}),
			q.DeleteChatbotGuildMemories(ctx, pgmodel.DeleteChatbotGuildMemoriesParams{AppID: appID, GuildID: guild}),
			q.DeleteChatbotGuildPeople(ctx, pgmodel.DeleteChatbotGuildPeopleParams{AppID: appID, GuildID: guild}),
			q.DeleteChatbotGuildPlans(ctx, pgmodel.DeleteChatbotGuildPlansParams{AppID: appID, GuildID: guild}),
		)
	})
}

func (c *Client) ChatbotChannel(ctx context.Context, appID string, guildID discord.GuildID, channelID discord.ChannelID) (chatbot.Channel, error) {
	row, err := c.Q.GetChatbotChannel(ctx, pgmodel.GetChatbotChannelParams{
		AppID: appID, GuildID: formatSnowflake(guildID), ChannelID: formatSnowflake(channelID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return chatbot.Channel{ID: channelID, GuildID: guildID}, nil
	} else if err != nil {
		return chatbot.Channel{}, err
	}
	return rowToChatbotChannel(row)
}

func (c *Client) ChatbotChannels(ctx context.Context, appID string, guildID discord.GuildID) ([]chatbot.Channel, error) {
	rows, err := c.Q.GetChatbotChannels(ctx, pgmodel.GetChatbotChannelsParams{AppID: appID, GuildID: formatSnowflake(guildID)})
	if err != nil {
		return nil, err
	}
	return decodeAll(rows, rowToChatbotChannel)
}

func (c *Client) SetChatbotChannelSettings(ctx context.Context, appID string, guildID discord.GuildID, channelID discord.ChannelID, settings chatbot.ChannelSettings) error {
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return c.Q.SetChatbotChannelSettings(ctx, pgmodel.SetChatbotChannelSettingsParams{
		AppID: appID, GuildID: formatSnowflake(guildID), ChannelID: formatSnowflake(channelID), Settings: raw,
	})
}

func (c *Client) TrackChatbotChannel(ctx context.Context, appID string, guildID discord.GuildID, channelID discord.ChannelID) error {
	return c.Q.TrackChatbotChannel(ctx, pgmodel.TrackChatbotChannelParams{
		AppID: appID, GuildID: formatSnowflake(guildID), ChannelID: formatSnowflake(channelID),
	})
}

func (c *Client) SetChatbotChannelSummary(ctx context.Context, appID string, channelID discord.ChannelID, summary string, previousUntil, until discord.MessageID) error {
	return c.Q.SetChatbotChannelSummary(ctx, pgmodel.SetChatbotChannelSummaryParams{
		AppID: appID, ChannelID: formatSnowflake(channelID), Summary: summary, Until: int64(until), PreviousUntil: int64(previousUntil),
	})
}

func (c *Client) ClearChatbotChannel(ctx context.Context, appID string, guildID discord.GuildID, channelID discord.ChannelID, until discord.MessageID) error {
	channel := formatSnowflake(channelID)
	return c.chatbotTx(ctx, func(q *pgmodel.Queries) error {
		return errors.Join(
			q.ClearChatbotChannel(ctx, pgmodel.ClearChatbotChannelParams{
				AppID: appID, GuildID: formatSnowflake(guildID), ChannelID: channel, Until: int64(until),
			}),
			q.DeleteChatbotChannelMessages(ctx, pgmodel.DeleteChatbotChannelMessagesParams{AppID: appID, ChannelID: channel, ID: int64(until)}),
		)
	})
}

func (c *Client) SaveChatbotMessage(ctx context.Context, appID string, msg chatbot.Message) error {
	return c.Q.SaveChatbotMessage(ctx, pgmodel.SaveChatbotMessageParams{
		AppID:      appID,
		ID:         int64(msg.ID),
		GuildID:    formatSnowflake(msg.GuildID),
		ChannelID:  formatSnowflake(msg.ChannelID),
		AuthorID:   formatSnowflake(msg.AuthorID),
		AuthorName: msg.AuthorName,
		FromSelf:   msg.FromSelf,
		Content:    msg.Content,
		ReplyToID:  int64(msg.ReplyToID),
		CreatedAt:  timestamp(msg.CreatedAt),
	})
}

func (c *Client) EditChatbotMessage(ctx context.Context, appID string, id discord.MessageID, content string) error {
	return c.Q.EditChatbotMessage(ctx, pgmodel.EditChatbotMessageParams{AppID: appID, ID: int64(id), Content: content})
}

func (c *Client) DeleteChatbotMessages(ctx context.Context, appID string, ids []discord.MessageID) error {
	list := make([]int64, len(ids))
	for i, id := range ids {
		list[i] = int64(id)
	}
	return c.chatbotTx(ctx, func(q *pgmodel.Queries) error {
		return errors.Join(
			q.DeleteChatbotMemoriesFromMessages(ctx, pgmodel.DeleteChatbotMemoriesFromMessagesParams{AppID: appID, Ids: list}),
			q.DeleteChatbotPlansFromMessages(ctx, pgmodel.DeleteChatbotPlansFromMessagesParams{AppID: appID, Ids: list}),
			q.ClearChatbotBirthdaysFromMessages(ctx, pgmodel.ClearChatbotBirthdaysFromMessagesParams{AppID: appID, Ids: list}),
			q.DeleteChatbotMessages(ctx, pgmodel.DeleteChatbotMessagesParams{AppID: appID, Ids: list}),
		)
	})
}

func (c *Client) ChatbotMessages(ctx context.Context, appID string, channelID discord.ChannelID, until discord.MessageID, limit int) ([]chatbot.Message, error) {
	rows, err := c.Q.GetChatbotMessages(ctx, pgmodel.GetChatbotMessagesParams{
		AppID: appID, ChannelID: formatSnowflake(channelID), Until: int64(until), MaxRows: int32(limit),
	})
	if err != nil {
		return nil, err
	}
	return decodeAll(rows, rowToChatbotMessage)
}

func (c *Client) ChatbotMessage(ctx context.Context, appID string, channelID discord.ChannelID, id discord.MessageID) (*chatbot.Message, error) {
	row, err := c.Q.GetChatbotMessage(ctx, pgmodel.GetChatbotMessageParams{AppID: appID, ChannelID: formatSnowflake(channelID), ID: int64(id)})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	msg, err := rowToChatbotMessage(row)
	return &msg, err
}

func (c *Client) ChatbotAuthorMessages(ctx context.Context, appID string, guildID discord.GuildID, authorID discord.UserID, before discord.MessageID, limit int) ([]chatbot.Message, error) {
	rows, err := c.Q.GetChatbotAuthorMessages(ctx, pgmodel.GetChatbotAuthorMessagesParams{
		AppID: appID, GuildID: formatSnowflake(guildID), AuthorID: formatSnowflake(authorID), Before: int64(before), MaxRows: int32(limit),
	})
	if err != nil {
		return nil, err
	}
	return decodeAll(rows, rowToChatbotMessage)
}

func (c *Client) DeleteChatbotMessagesBefore(ctx context.Context, appID string, before time.Time) error {
	return c.Q.DeleteChatbotMessagesBefore(ctx, pgmodel.DeleteChatbotMessagesBeforeParams{AppID: appID, CreatedAt: timestamp(before)})
}

func (c *Client) ChatbotMemories(ctx context.Context, appID string, guildID discord.GuildID, userID discord.UserID) ([]chatbot.Memory, error) {
	rows, err := c.Q.GetChatbotMemories(ctx, pgmodel.GetChatbotMemoriesParams{
		AppID: appID, GuildID: formatSnowflake(guildID), UserID: formatSnowflake(userID),
	})
	if err != nil {
		return nil, err
	}
	return decodeAll(rows, rowToChatbotMemory)
}

func (c *Client) SaveChatbotMemory(ctx context.Context, appID string, memory chatbot.Memory) error {
	return c.Q.SaveChatbotMemory(ctx, pgmodel.SaveChatbotMemoryParams{
		AppID:      appID,
		ID:         memory.ID,
		GuildID:    formatSnowflake(memory.GuildID),
		UserID:     formatSnowflake(memory.UserID),
		ChannelID:  formatSnowflake(memory.ChannelID),
		MessageID:  int64(memory.MessageID),
		Content:    memory.Content,
		Explicit:   memory.Explicit,
		Confidence: memory.Confidence,
		Relevance:  memory.Relevance,
		CreatedAt:  timestamp(memory.CreatedAt),
		UpdatedAt:  timestamp(memory.UpdatedAt),
		ExpiresAt:  pgtype.Timestamp{Time: memory.ExpiresAt.UTC(), Valid: !memory.ExpiresAt.IsZero()},
	})
}

func (c *Client) DeleteExpiredChatbotMemories(ctx context.Context, appID string, now time.Time) error {
	return c.Q.DeleteExpiredChatbotMemories(ctx, pgmodel.DeleteExpiredChatbotMemoriesParams{AppID: appID, ExpiresAt: timestamp(now)})
}

func (c *Client) DeleteChatbotMemory(ctx context.Context, appID string, guildID discord.GuildID, userID discord.UserID, id string) error {
	return c.Q.DeleteChatbotMemory(ctx, pgmodel.DeleteChatbotMemoryParams{
		AppID: appID, GuildID: formatSnowflake(guildID), UserID: formatSnowflake(userID), ID: id,
	})
}

func (c *Client) DeleteChatbotUserData(ctx context.Context, appID string, userID discord.UserID) error {
	user := formatSnowflake(userID)
	return c.chatbotTx(ctx, func(q *pgmodel.Queries) error {
		// The messages go last, as the others look for them.
		return errors.Join(
			q.DeleteChatbotUserMemories(ctx, pgmodel.DeleteChatbotUserMemoriesParams{AppID: appID, UserID: user}),
			q.ClearChatbotUserSummaries(ctx, pgmodel.ClearChatbotUserSummariesParams{AppID: appID, UserID: user}),
			q.DeleteChatbotUserMessages(ctx, pgmodel.DeleteChatbotUserMessagesParams{AppID: appID, UserID: user}),
			q.DeleteChatbotUserPeople(ctx, pgmodel.DeleteChatbotUserPeopleParams{AppID: appID, UserID: user}),
			q.DeleteChatbotUserPlans(ctx, pgmodel.DeleteChatbotUserPlansParams{AppID: appID, UserID: user}),
			q.ClearChatbotUserUsage(ctx, pgmodel.ClearChatbotUserUsageParams{AppID: appID, UserID: user}),
		)
	})
}

func (c *Client) ChatbotOptedOut(ctx context.Context, appID string, userID discord.UserID) (bool, error) {
	return c.Q.GetChatbotOptedOut(ctx, pgmodel.GetChatbotOptedOutParams{AppID: appID, UserID: formatSnowflake(userID)})
}

func (c *Client) SetChatbotOptedOut(ctx context.Context, appID string, userID discord.UserID, optedOut bool) error {
	if optedOut {
		return c.Q.CreateChatbotOptOut(ctx, pgmodel.CreateChatbotOptOutParams{AppID: appID, UserID: formatSnowflake(userID)})
	}
	return c.Q.DeleteChatbotOptOut(ctx, pgmodel.DeleteChatbotOptOutParams{AppID: appID, UserID: formatSnowflake(userID)})
}

func (c *Client) StartChatbotUsage(ctx context.Context, appID string, usage chatbot.Usage) (int64, error) {
	return c.Q.StartChatbotUsage(ctx, pgmodel.StartChatbotUsageParams{
		AppID:        appID,
		GuildID:      formatSnowflake(usage.GuildID),
		ChannelID:    formatSnowflake(usage.ChannelID),
		UserID:       formatSnowflake(usage.UserID),
		Purpose:      usage.Purpose,
		Model:        usage.Model,
		Status:       usage.Status,
		InputTokens:  int64(usage.InputTokens),
		OutputTokens: int64(usage.OutputTokens),
		CostUsd:      usage.CostUSD,
		CreatedAt:    timestamp(usage.CreatedAt),
	})
}

func (c *Client) FinishChatbotUsage(ctx context.Context, id int64, usage chatbot.Usage) error {
	return c.Q.FinishChatbotUsage(ctx, pgmodel.FinishChatbotUsageParams{
		ID:           id,
		Status:       usage.Status,
		InputTokens:  int64(usage.InputTokens),
		OutputTokens: int64(usage.OutputTokens),
		CostUsd:      usage.CostUSD,
		LatencyMs:    usage.Latency.Milliseconds(),
	})
}

func (c *Client) ChatbotDirectReplies(ctx context.Context, appID string, channelID discord.ChannelID, since time.Time) (int, error) {
	n, err := c.Q.CountChatbotDirectReplies(ctx, pgmodel.CountChatbotDirectRepliesParams{
		AppID: appID, ChannelID: formatSnowflake(channelID), CreatedAt: timestamp(since),
	})
	return int(n), err
}

func (c *Client) ChatbotUsage(ctx context.Context, appID string, guildID discord.GuildID, since time.Time) (chatbot.UsageTotals, error) {
	row, err := c.Q.GetChatbotUsage(ctx, pgmodel.GetChatbotUsageParams{
		AppID: appID, GuildID: formatSnowflake(guildID), Since: timestamp(since),
	})
	if err != nil {
		return chatbot.UsageTotals{}, err
	}
	return chatbot.UsageTotals{
		Requests:     row.Requests,
		Failed:       row.Failed,
		InputTokens:  row.InputTokens,
		OutputTokens: row.OutputTokens,
		CostUSD:      row.CostUsd,
		AvgLatency:   time.Duration(row.AvgLatencyMs * float64(time.Millisecond)),
	}, nil
}

func (c *Client) ChatbotState(ctx context.Context, appID string, guildID discord.GuildID) (chatbot.GuildState, error) {
	var res chatbot.GuildState
	raw, err := c.Q.GetChatbotState(ctx, pgmodel.GetChatbotStateParams{AppID: appID, GuildID: formatSnowflake(guildID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return res, nil
	} else if err != nil {
		return res, err
	}
	return res, json.Unmarshal(raw, &res)
}

func (c *Client) SetChatbotState(ctx context.Context, appID string, guildID discord.GuildID, state chatbot.GuildState) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return c.Q.SetChatbotState(ctx, pgmodel.SetChatbotStateParams{AppID: appID, GuildID: formatSnowflake(guildID), State: raw})
}

func (c *Client) ChatbotPerson(ctx context.Context, appID string, guildID discord.GuildID, userID discord.UserID) (*chatbot.Person, error) {
	row, err := c.Q.GetChatbotPerson(ctx, pgmodel.GetChatbotPersonParams{
		AppID: appID, GuildID: formatSnowflake(guildID), UserID: formatSnowflake(userID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	person, err := rowToChatbotPerson(row)
	return &person, err
}

func (c *Client) SaveChatbotPerson(ctx context.Context, appID string, p chatbot.Person) error {
	return c.Q.SaveChatbotPerson(ctx, pgmodel.SaveChatbotPersonParams{
		AppID:              appID,
		GuildID:            formatSnowflake(p.GuildID),
		UserID:             formatSnowflake(p.UserID),
		Name:               p.Name,
		Replies:            int32(p.Replies),
		Days:               int32(p.Days),
		LastSeen:           timestamp(p.LastSeen),
		AwaySince:          pgtype.Timestamp{Time: p.AwaySince.UTC(), Valid: !p.AwaySince.IsZero()},
		BirthdayMonth:      int32(p.Birthday.Month),
		BirthdayDay:        int32(p.Birthday.Day),
		BirthdayChannelID:  formatSnowflake(p.Birthday.ChannelID),
		BirthdayDm:         p.Birthday.DM,
		BirthdayMessageID:  int64(p.Birthday.MessageID),
		BirthdayWishedYear: int32(p.Birthday.WishedYear),
	})
}

func (c *Client) ChatbotBirthdays(ctx context.Context, appID string, guildID discord.GuildID) ([]chatbot.Person, error) {
	rows, err := c.Q.GetChatbotBirthdays(ctx, pgmodel.GetChatbotBirthdaysParams{AppID: appID, GuildID: formatSnowflake(guildID)})
	if err != nil {
		return nil, err
	}
	return decodeAll(rows, rowToChatbotPerson)
}

func (c *Client) ChatbotPlans(ctx context.Context, appID string, guildID discord.GuildID, userID discord.UserID) ([]chatbot.Plan, error) {
	rows, err := c.Q.GetChatbotPlans(ctx, pgmodel.GetChatbotPlansParams{
		AppID: appID, GuildID: formatSnowflake(guildID), UserID: formatSnowflake(userID),
	})
	if err != nil {
		return nil, err
	}
	return decodeAll(rows, rowToChatbotPlan)
}

func (c *Client) SaveChatbotPlan(ctx context.Context, appID string, p chatbot.Plan) error {
	return c.Q.SaveChatbotPlan(ctx, pgmodel.SaveChatbotPlanParams{
		AppID:     appID,
		ID:        p.ID,
		GuildID:   formatSnowflake(p.GuildID),
		UserID:    formatSnowflake(p.UserID),
		ChannelID: formatSnowflake(p.ChannelID),
		Dm:        p.DM,
		MessageID: int64(p.MessageID),
		About:     p.About,
		DueAt:     timestamp(p.DueAt),
	})
}

func (c *Client) DeleteChatbotPlan(ctx context.Context, appID string, id string) error {
	return c.Q.DeleteChatbotPlan(ctx, pgmodel.DeleteChatbotPlanParams{AppID: appID, ID: id})
}

func rowToChatbotPerson(row pgmodel.ChatbotPerson) (chatbot.Person, error) {
	guildID, err1 := parseSnowflake[discord.GuildID](row.GuildID)
	userID, err2 := parseSnowflake[discord.UserID](row.UserID)
	channelID, err3 := parseSnowflake[discord.ChannelID](row.BirthdayChannelID)
	return chatbot.Person{
		GuildID:   guildID,
		UserID:    userID,
		Name:      row.Name,
		Replies:   int(row.Replies),
		Days:      int(row.Days),
		LastSeen:  row.LastSeen.Time,
		AwaySince: row.AwaySince.Time,
		Birthday: chatbot.Birthday{
			Month:      time.Month(row.BirthdayMonth),
			Day:        int(row.BirthdayDay),
			ChannelID:  channelID,
			DM:         row.BirthdayDm,
			MessageID:  discord.MessageID(row.BirthdayMessageID),
			WishedYear: int(row.BirthdayWishedYear),
		},
	}, errors.Join(err1, err2, err3)
}

func rowToChatbotPlan(row pgmodel.ChatbotPlan) (chatbot.Plan, error) {
	guildID, err1 := parseSnowflake[discord.GuildID](row.GuildID)
	userID, err2 := parseSnowflake[discord.UserID](row.UserID)
	channelID, err3 := parseSnowflake[discord.ChannelID](row.ChannelID)
	return chatbot.Plan{
		ID:        row.ID,
		GuildID:   guildID,
		UserID:    userID,
		ChannelID: channelID,
		DM:        row.Dm,
		MessageID: discord.MessageID(row.MessageID),
		About:     row.About,
		DueAt:     row.DueAt.Time,
	}, errors.Join(err1, err2, err3)
}

func rowToChatbotChannel(row pgmodel.ChatbotChannel) (chatbot.Channel, error) {
	id, err1 := parseSnowflake[discord.ChannelID](row.ChannelID)
	guildID, err2 := parseSnowflake[discord.GuildID](row.GuildID)
	res := chatbot.Channel{
		ID:           id,
		GuildID:      guildID,
		Summary:      row.Summary,
		SummaryUntil: discord.MessageID(row.SummaryUntil),
		ClearedUntil: discord.MessageID(row.ClearedUntil),
		Tracked:      row.Tracked,
	}
	return res, errors.Join(err1, err2, json.Unmarshal(row.Settings, &res.Settings))
}

func rowToChatbotMessage(row pgmodel.ChatbotMessage) (chatbot.Message, error) {
	guildID, err1 := parseSnowflake[discord.GuildID](row.GuildID)
	channelID, err2 := parseSnowflake[discord.ChannelID](row.ChannelID)
	authorID, err3 := parseSnowflake[discord.UserID](row.AuthorID)
	return chatbot.Message{
		ID:         discord.MessageID(row.ID),
		GuildID:    guildID,
		ChannelID:  channelID,
		AuthorID:   authorID,
		AuthorName: row.AuthorName,
		FromSelf:   row.FromSelf,
		Content:    row.Content,
		ReplyToID:  discord.MessageID(row.ReplyToID),
		CreatedAt:  row.CreatedAt.Time,
	}, errors.Join(err1, err2, err3)
}

func rowToChatbotMemory(row pgmodel.ChatbotMemory) (chatbot.Memory, error) {
	guildID, err1 := parseSnowflake[discord.GuildID](row.GuildID)
	userID, err2 := parseSnowflake[discord.UserID](row.UserID)
	channelID, err3 := parseSnowflake[discord.ChannelID](row.ChannelID)
	return chatbot.Memory{
		ID:         row.ID,
		GuildID:    guildID,
		UserID:     userID,
		ChannelID:  channelID,
		MessageID:  discord.MessageID(row.MessageID),
		Content:    row.Content,
		Explicit:   row.Explicit,
		Confidence: row.Confidence,
		Relevance:  row.Relevance,
		CreatedAt:  row.CreatedAt.Time,
		UpdatedAt:  row.UpdatedAt.Time,
		ExpiresAt:  row.ExpiresAt.Time,
	}, errors.Join(err1, err2, err3)
}
