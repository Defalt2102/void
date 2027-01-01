// Package chatbot is a plugin that lets a character chat in Discord servers,
// with a language model. By default it's Nuggette, the maid of the Nugget
// Guild. See config.go for its settings and kite-docs/docs/guides/chatbot.md
// for how to set it up.
package chatbot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/chatbot/llm"
)

const PluginID = "chatbot"

type Plugin struct {
	cfg         Config
	store       Store
	models      map[string]loadedModel
	personality *personalityLoader

	// limitsMu is held while a request is checked against the limits and
	// counted, so two at once can't both take the last one.
	limitsMu sync.Mutex
	// exhaustedUntil is set when a request didn't fit in a limit anymore.
	exhaustedUntil time.Time
	// slots limits how many requests run at once.
	slots chan struct{}
	now   func() time.Time
	// location is the time zone the character lives in.
	location *time.Location
}

func NewPlugin(cfg Config, store Store) *Plugin {
	cfg.AppIDs, cfg.GuildIDs = splitList(cfg.AppIDs), splitList(cfg.GuildIDs)
	location, err := time.LoadLocation(cfg.Initiative.Timezone)
	if err != nil {
		// Validate reports it.
		location = time.UTC
	}
	return &Plugin{
		location:    location,
		cfg:         cfg,
		store:       store,
		models:      loadModels(cfg),
		personality: newPersonalityLoader(cfg.PersonalityFile),
		slots:       make(chan struct{}, 4),
		now:         func() time.Time { return time.Now().UTC() },
	}
}

// AppIDs are the apps that get the chatbot.
func (p *Plugin) AppIDs() []string { return p.cfg.AppIDs }

func (p *Plugin) ID() string { return PluginID }

func (p *Plugin) Metadata() plugin.Metadata {
	return plugin.Metadata{
		Name:        "AI chatbot",
		Description: "Lets a character with its own personality and memory chat with your members.",
		Icon:        "message-circle-heart",
		Author:      "Voidlink",
	}
}

func (p *Plugin) Config() plugin.Config { return plugin.Config{} }

func (p *Plugin) Events() []plugin.Event {
	return []plugin.Event{
		{
			ID:             "event_message_create",
			Source:         plugin.EventSourceDiscord,
			Type:           plugin.EventTypeMessageCreate,
			Description:    "Answer mentions, replies and messages in AI channels",
			DirectMessages: p.cfg.DirectMessages,
		},
		{
			ID:             "event_message_update",
			Source:         plugin.EventSourceDiscord,
			Type:           plugin.EventTypeMessageUpdate,
			Description:    "Update remembered messages when they're edited",
			DirectMessages: p.cfg.DirectMessages,
		},
		{
			ID:             "event_message_delete",
			Source:         plugin.EventSourceDiscord,
			Type:           plugin.EventTypeMessageDelete,
			Description:    "Forget messages when they're deleted",
			DirectMessages: p.cfg.DirectMessages,
		},
		{
			ID:          "event_message_delete_bulk",
			Source:      plugin.EventSourceDiscord,
			Type:        plugin.EventTypeMessageDeleteBulk,
			Description: "Forget messages when many are deleted at once",
		},
	}
}

// ResourceIDs are the IDs of all events and commands.
func (p *Plugin) ResourceIDs() []string {
	var res []string
	for _, e := range p.Events() {
		res = append(res, e.ID)
	}
	for _, c := range p.Commands() {
		res = append(res, c.ID)
	}
	return res
}

func (p *Plugin) Instance(ctx context.Context, appID string, config plugin.ConfigValues) (plugin.PluginInstance, error) {
	return newInstance(p, appID), nil
}

// errLimit is returned instead of sending a request over a limit.
type errLimit struct {
	name string
	// until is when it's over.
	until time.Time
}

func (e *errLimit) Error() string { return "the " + e.name + " limit is reached" }

// errNotReady is returned when the model can't be used yet.
type errNotReady struct{ reason string }

func (e *errNotReady) Error() string { return e.reason }

const (
	purposeChat   = "chat"
	purposeMemory = "memory"
	// Messages it writes by itself.
	purposeInitiative = "initiative"

	usagePending = "pending"
	usageOK      = "ok"
	usageFailed  = "failed"
)

func (p *Plugin) modelName(settings GuildSettings) string {
	if _, ok := p.models[settings.Model]; ok {
		return settings.Model
	}
	return p.cfg.Model
}

// generate sends a request to a model. It's the only place that does, so
// nothing gets around the limits.
func (p *Plugin) generate(ctx context.Context, appID string, usage Usage, messages []llm.Message, maxTokens int) (*llm.Response, error) {
	model, ok := p.models[usage.Model]
	if !ok {
		return nil, &errNotReady{reason: "the model isn't in the config"}
	}
	if model.problem != "" {
		return nil, &errNotReady{reason: model.problem}
	}
	maxTokens += model.cfg.ThinkingTokens

	select {
	case p.slots <- struct{}{}:
		defer func() { <-p.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	price := func(input, output int) float64 {
		return (float64(input)*model.cfg.InputPrice + float64(output)*model.cfg.OutputPrice) / 1e6
	}
	usage.Status = usagePending
	usage.CreatedAt = p.now()
	usage.InputTokens, usage.OutputTokens = promptTokens(messages), maxTokens
	usage.CostUSD = price(usage.InputTokens, usage.OutputTokens)

	id, err := p.reserve(ctx, appID, usage)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, p.cfg.Behavior.RequestTimeout)
	defer cancel()
	g := p.cfg.Generation
	start := time.Now()
	res, err := model.provider.Generate(ctx, llm.Request{
		Messages: messages,
		Sampling: llm.Sampling{
			Temperature:       g.Temperature,
			TopP:              g.TopP,
			TopK:              g.TopK,
			RepetitionPenalty: g.RepetitionPenalty,
			MaxTokens:         maxTokens,
			Reasoning:         g.Reasoning,
		},
		ContextSize: p.cfg.Context.Budget,
	})
	usage.Latency = time.Since(start)

	if err != nil {
		usage.Status = usageFailed
		var e *llm.Error
		if errors.As(err, &e) && e.NotBilled {
			usage.InputTokens, usage.OutputTokens, usage.CostUSD = 0, 0, 0
		}
		// Otherwise it may have cost something, so the estimate stays.
	} else {
		usage.Status = usageOK
		if res.InputTokens > 0 {
			usage.InputTokens = res.InputTokens
		}
		usage.OutputTokens = res.OutputTokens
		if res.OutputTokens == 0 {
			usage.OutputTokens = estimateTokens(res.Text)
		}
		// Published prices can be wrong, so the higher one counts.
		usage.CostUSD = max(res.CostUSD, price(usage.InputTokens, usage.OutputTokens))
	}

	// Not with ctx, which may have run out.
	finishCtx, cancelFinish := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancelFinish()
	if err := p.store.FinishChatbotUsage(finishCtx, id, usage); err != nil {
		slog.Error("Failed to store chatbot usage", slog.String("app_id", appID), slog.String("error", err.Error()))
	}
	return res, err
}

// reserve counts a request at the most it can cost before it's sent.
func (p *Plugin) reserve(ctx context.Context, appID string, usage Usage) (int64, error) {
	p.limitsMu.Lock()
	defer p.limitsMu.Unlock()

	tokens := int64(usage.InputTokens + usage.OutputTokens)
	for _, period := range p.limitPeriods(usage.CreatedAt) {
		used, err := p.store.ChatbotUsage(ctx, "", 0, period.since)
		if err != nil {
			return 0, fmt.Errorf("failed to get chatbot usage: %w", err)
		}
		switch {
		case period.requests > 0 && used.Requests+1 > period.requests:
			return 0, &errLimit{name: period.name + " request", until: period.until}
		case period.tokens > 0 && used.InputTokens+used.OutputTokens+tokens > period.tokens:
			return 0, &errLimit{name: period.name + " token", until: period.until}
		case period.cost > 0 && usage.CostUSD > 0 && used.CostUSD+usage.CostUSD > period.cost:
			return 0, &errLimit{name: period.name + " cost", until: period.until}
		}
	}

	id, err := p.store.StartChatbotUsage(ctx, appID, usage)
	if err != nil {
		return 0, fmt.Errorf("failed to store chatbot usage: %w", err)
	}
	return id, nil
}

func (p *Plugin) usageBase(guildID discord.GuildID, channelID discord.ChannelID, userID discord.UserID, purpose, model string) Usage {
	return Usage{GuildID: guildID, ChannelID: channelID, UserID: userID, Purpose: purpose, Model: model}
}
