package chatbot

import (
	"context"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
)

// Message is a message of a channel the chatbot takes part in.
type Message struct {
	ID        discord.MessageID
	GuildID   discord.GuildID
	ChannelID discord.ChannelID
	AuthorID  discord.UserID
	// AuthorName is the display name when the message was sent.
	AuthorName string
	// FromSelf is set for the chatbot's own messages.
	FromSelf  bool
	Content   string
	ReplyToID discord.MessageID
	CreatedAt time.Time
}

// Memory is a fact about a member, or about the server without a UserID.
type Memory struct {
	ID      string
	GuildID discord.GuildID
	UserID  discord.UserID
	// ChannelID is where the fact comes from. It's only recalled where
	// everyone could have read it. Without one, it's for the whole server.
	ChannelID discord.ChannelID
	MessageID discord.MessageID
	Content   string
	// Explicit is set if someone asked to remember it with /ai remember.
	// Others were learned from a conversation.
	Explicit   bool
	Confidence float64
	// Relevance is how useful it is in general, from 0 to 1.
	Relevance float64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// GuildSettings are set with /ai. Fields that are nil or empty use the config.
type GuildSettings struct {
	Enabled         bool   `json:"enabled"`
	Model           string `json:"model,omitempty"`
	CooldownSeconds *int   `json:"cooldown_seconds,omitempty"`
	Learn           *bool  `json:"learn,omitempty"`
	Kaomojis        string `json:"kaomojis,omitempty"`
}

type ChannelSettings struct {
	// Mode is when the chatbot answers in the channel.
	Mode ChannelMode `json:"mode,omitempty"`
	// SpontaneousPercent is the chance to join in without being asked.
	SpontaneousPercent int         `json:"spontaneous_percent,omitempty"`
	Sharing            SharingMode `json:"sharing,omitempty"`
}

type ChannelMode string

const (
	// ChannelModeMentions answers mentions and replies.
	ChannelModeMentions ChannelMode = ""
	// ChannelModeAll answers every message.
	ChannelModeAll ChannelMode = "all"
	ChannelModeOff ChannelMode = "off"
)

type SharingMode string

const (
	// SharingAuto shares what's said in the channel with the rest of the
	// server if everyone can read the channel.
	SharingAuto     SharingMode = ""
	SharingShared   SharingMode = "shared"
	SharingIsolated SharingMode = "isolated"
)

type Channel struct {
	ID       discord.ChannelID
	GuildID  discord.GuildID
	Settings ChannelSettings
	Summary  string
	// SummaryUntil is the last message that's part of the summary.
	SummaryUntil discord.MessageID
	// ClearedUntil is the last message from before /ai clearcontext.
	ClearedUntil discord.MessageID
	// Tracked is set once the chatbot took part in the channel, which is when
	// it starts to keep its messages.
	Tracked bool
}

// Usage is one request to a model.
type Usage struct {
	GuildID      discord.GuildID
	ChannelID    discord.ChannelID
	UserID       discord.UserID
	Purpose      string
	Model        string
	Status       string
	InputTokens  int
	OutputTokens int
	CostUSD      float64
	Latency      time.Duration
	CreatedAt    time.Time
}

type UsageTotals struct {
	Requests     int64
	Failed       int64
	InputTokens  int64
	OutputTokens int64
	CostUSD      float64
	// AvgLatency is of the successful requests.
	AvgLatency time.Duration
}

// Store keeps the data of one app's chatbot apart from the others'.
type Store interface {
	// ChatbotGuild returns empty settings for a server without any.
	ChatbotGuild(ctx context.Context, appID string, guildID discord.GuildID) (GuildSettings, error)
	SetChatbotGuild(ctx context.Context, appID string, guildID discord.GuildID, settings GuildSettings) error
	// ResetChatbotGuild deletes everything about a server but its usage.
	ResetChatbotGuild(ctx context.Context, appID string, guildID discord.GuildID) error

	// ChatbotChannel returns an empty channel if there's none.
	ChatbotChannel(ctx context.Context, appID string, guildID discord.GuildID, channelID discord.ChannelID) (Channel, error)
	ChatbotChannels(ctx context.Context, appID string, guildID discord.GuildID) ([]Channel, error)
	SetChatbotChannelSettings(ctx context.Context, appID string, guildID discord.GuildID, channelID discord.ChannelID, settings ChannelSettings) error
	TrackChatbotChannel(ctx context.Context, appID string, guildID discord.GuildID, channelID discord.ChannelID) error
	// SetChatbotChannelSummary does nothing if the summary isn't until
	// previousUntil anymore, like after the channel was cleared.
	SetChatbotChannelSummary(ctx context.Context, appID string, channelID discord.ChannelID, summary string, previousUntil, until discord.MessageID) error
	// ClearChatbotChannel deletes the channel's messages and summary.
	ClearChatbotChannel(ctx context.Context, appID string, guildID discord.GuildID, channelID discord.ChannelID, until discord.MessageID) error

	// SaveChatbotMessage does nothing if there's one with the ID.
	SaveChatbotMessage(ctx context.Context, appID string, msg Message) error
	EditChatbotMessage(ctx context.Context, appID string, id discord.MessageID, content string) error
	// DeleteChatbotMessages also deletes what was learned from them.
	DeleteChatbotMessages(ctx context.Context, appID string, ids []discord.MessageID) error
	// ChatbotMessages returns the last messages of the channel until a
	// message, including it, with the newest first.
	ChatbotMessages(ctx context.Context, appID string, channelID discord.ChannelID, until discord.MessageID, limit int) ([]Message, error)
	ChatbotMessage(ctx context.Context, appID string, channelID discord.ChannelID, id discord.MessageID) (*Message, error)
	// ChatbotAuthorMessages returns the author's last messages of all of the
	// server's channels, with the newest first.
	ChatbotAuthorMessages(ctx context.Context, appID string, guildID discord.GuildID, authorID discord.UserID, before discord.MessageID, limit int) ([]Message, error)
	DeleteChatbotMessagesBefore(ctx context.Context, appID string, before time.Time) error

	// ChatbotMemories returns the memories about a member, or about the
	// server for a zero userID, with the last updated first.
	ChatbotMemories(ctx context.Context, appID string, guildID discord.GuildID, userID discord.UserID) ([]Memory, error)
	SaveChatbotMemory(ctx context.Context, appID string, memory Memory) error
	DeleteChatbotMemory(ctx context.Context, appID string, guildID discord.GuildID, userID discord.UserID, id string) error

	// DeleteChatbotUserData deletes the member's messages and memories, the
	// replies to them, and the summaries of channels they wrote in.
	DeleteChatbotUserData(ctx context.Context, appID string, userID discord.UserID) error
	ChatbotOptedOut(ctx context.Context, appID string, userID discord.UserID) (bool, error)
	SetChatbotOptedOut(ctx context.Context, appID string, userID discord.UserID, optedOut bool) error

	StartChatbotUsage(ctx context.Context, appID string, usage Usage) (int64, error)
	FinishChatbotUsage(ctx context.Context, id int64, usage Usage) error
	// ChatbotUsage sums up the requests since a time, of all apps and servers
	// for an empty appID.
	ChatbotUsage(ctx context.Context, appID string, guildID discord.GuildID, since time.Time) (UsageTotals, error)
}
