package chatbot

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // The image has no time zones.

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/chatbot/llm"
)

// Config is the [chatbot] section of the config file, see default.toml for
// what the settings do.
type Config struct {
	Enabled bool `toml:"enabled"`
	// LiveRequests has to be on before anything is sent to a model.
	LiveRequests bool `toml:"live_requests"`
	// AppIDs are the only apps that get the chatbot, and GuildIDs the only
	// servers it answers in. Everyone else would spend the host's money.
	AppIDs   []string `toml:"app_ids"`
	GuildIDs []string `toml:"guild_ids"`
	// DirectMessages lets members of those servers also chat with it in DMs.
	DirectMessages bool `toml:"direct_messages"`
	// MamaID is the user the character sees as its Mama. Only she hears
	// everything it remembers. It's an ID, as anyone can take a name.
	MamaID string `toml:"mama_id"`

	// Model is the default, one of the names in Models.
	Model           string                 `toml:"model"`
	Models          map[string]ModelConfig `toml:"models"`
	PersonalityFile string                 `toml:"personality_file"`

	Generation GenerationConfig `toml:"generation"`
	Context    ContextConfig    `toml:"context"`
	Memory     MemoryConfig     `toml:"memory"`
	Behavior   BehaviorConfig   `toml:"behavior"`
	Initiative InitiativeConfig `toml:"initiative"`
	Sleep      SleepConfig      `toml:"sleep"`
	Limits     LimitsConfig     `toml:"limits"`
}

// ModelConfig is a model admins can pick with /ai model.
type ModelConfig struct {
	Provider string `toml:"provider"`
	BaseURL  string `toml:"base_url"`
	Model    string `toml:"model"`
	// APIKeyEnv is the name of the environment variable with the API key. The
	// key itself never is in the config, so it can't end up in a log of it.
	APIKeyEnv string `toml:"api_key_env"`

	InputFormat string   `toml:"input_format"`
	Mode        string   `toml:"mode"`
	Stream      bool     `toml:"stream"`
	Parameters  []string `toml:"parameters"`
	// ThinkingTokens is the room for the thoughts of a model that always
	// thinks and counts that toward max_tokens. It's added to every request.
	ThinkingTokens int `toml:"thinking_tokens"`

	// Prices in USD per million tokens. Negative means they aren't known yet,
	// and the model isn't used until they're set.
	InputPrice  float64 `toml:"input_price"`
	OutputPrice float64 `toml:"output_price"`
}

type GenerationConfig struct {
	Temperature       float64 `toml:"temperature"`
	TopP              float64 `toml:"top_p"`
	TopK              int     `toml:"top_k"`
	RepetitionPenalty float64 `toml:"repetition_penalty"`
	MaxTokens         int     `toml:"max_tokens"`
	Reasoning         bool    `toml:"reasoning"`
}

// ContextConfig is how many tokens each part of the prompt can have.
type ContextConfig struct {
	Budget         int `toml:"budget"`
	System         int `toml:"system"`
	ServerLore     int `toml:"server_lore"`
	PersonalMemory int `toml:"personal_memory"`
	Summary        int `toml:"summary"`
	RecentMessages int `toml:"recent_messages"`
	CurrentMessage int `toml:"current_message"`
	OutputReserve  int `toml:"output_reserve"`
	Formatting     int `toml:"formatting"`

	ChannelMessages int `toml:"channel_messages"`
	AuthorMessages  int `toml:"author_messages"`
}

type MemoryConfig struct {
	// Learn lets the chatbot remember facts by itself, in the same request
	// that updates a channel's summary.
	Learn         bool    `toml:"learn"`
	MinConfidence float64 `toml:"min_confidence"`
	SummaryEvery  int     `toml:"summary_every"`
	PerMember     int     `toml:"per_member"`
	PerServer     int     `toml:"per_server"`
	// MaxRecalled is how many memories a prompt has at most.
	MaxRecalled int `toml:"max_recalled"`
	// UnrelatedPercent is how often a prompt has memories that have nothing to
	// do with the conversation. Models bring up what they're given.
	UnrelatedPercent int `toml:"unrelated_percent"`
	RetentionDays    int `toml:"retention_days"`
}

type BehaviorConfig struct {
	Debounce            time.Duration `toml:"debounce"`
	UserCooldown        time.Duration `toml:"user_cooldown"`
	RequestTimeout      time.Duration `toml:"request_timeout"`
	SpontaneousCooldown time.Duration `toml:"spontaneous_cooldown"`
	// HumanTiming makes it take as long as someone who types, and sometimes
	// send two short messages instead of one.
	HumanTiming bool `toml:"human_timing"`
}

// InitiativeConfig is about when the character lives, and when it writes
// without being asked.
type InitiativeConfig struct {
	// Timezone is where it lives, like Europe/Berlin.
	Timezone string `toml:"timezone"`
	// PerDay is the most messages a day it writes by itself in a server, which
	// admins can change. With 0, nobody can.
	PerDay int `toml:"per_day"`
	// It never starts to write from hour QuietFrom to hour QuietUntil.
	QuietFrom  int `toml:"quiet_from"`
	QuietUntil int `toml:"quiet_until"`
	// StarterAfter is how long it's quiet before it starts a conversation. 0
	// turns that off.
	StarterAfter time.Duration `toml:"starter_after"`
}

// SleepConfig is when the character sleeps, in Initiative.Timezone. It also
// sleeps when a limit is used up, and doesn't use the model then.
type SleepConfig struct {
	Enabled bool `toml:"enabled"`
	// Bedtime and WakeUp are like 23:00.
	Bedtime string `toml:"bedtime"`
	WakeUp  string `toml:"wake_up"`
	// WeekendShift is how much later both are on Friday and Saturday nights,
	// and Variation how much they differ from day to day.
	WeekendShift time.Duration `toml:"weekend_shift"`
	Variation    time.Duration `toml:"variation"`
}

// LimitsConfig are limits of the whole host, as all servers use its API keys.
// Zero turns a limit off.
type LimitsConfig struct {
	DailyRequests   int64   `toml:"daily_requests"`
	MonthlyRequests int64   `toml:"monthly_requests"`
	DailyTokens     int64   `toml:"daily_tokens"`
	MonthlyTokens   int64   `toml:"monthly_tokens"`
	DailyCostUSD    float64 `toml:"daily_cost_usd"`
	MonthlyCostUSD  float64 `toml:"monthly_cost_usd"`
	// DailyDirect is how many answers each member gets in DMs.
	DailyDirect int `toml:"daily_direct"`
}

func (c Config) Validate() error {
	var errs []error
	check := func(ok bool, format string, args ...any) {
		if !ok {
			errs = append(errs, fmt.Errorf("chatbot."+format, args...))
		}
	}

	_, ok := c.Models[c.Model]
	check(ok, "model %q isn't in chatbot.models", c.Model)
	for name, m := range c.Models {
		check(m.ThinkingTokens >= 0, "models.%s.thinking_tokens can't be negative", name)
	}

	x := c.Context
	for _, n := range []int{x.System, x.ServerLore, x.PersonalMemory, x.Summary, x.RecentMessages, x.CurrentMessage, x.OutputReserve, x.Formatting} {
		check(n > 0, "context: every part needs more than 0 tokens")
	}
	sum := x.System + x.ServerLore + x.PersonalMemory + x.Summary + x.RecentMessages + x.CurrentMessage + x.OutputReserve + x.Formatting
	check(sum <= x.Budget, "context: the parts have %d tokens, more than the budget of %d", sum, x.Budget)
	check(c.Generation.MaxTokens > 0 && c.Generation.MaxTokens <= x.OutputReserve,
		"generation.max_tokens has to be between 1 and context.output_reserve")
	check(x.ChannelMessages > 0 && x.ChannelMessages <= 100, "context.channel_messages has to be between 1 and 100")
	check(x.AuthorMessages >= 0, "context.author_messages can't be negative")
	check(c.Memory.SummaryEvery > 0, "memory.summary_every has to be more than 0")
	check(c.Memory.PerMember > 0 && c.Memory.PerServer > 0, "memory: per_member and per_server have to be more than 0")
	check(c.Behavior.Debounce >= 0 && c.Behavior.UserCooldown >= 0, "behavior: times can't be negative")
	check(c.Behavior.RequestTimeout > 0, "behavior.request_timeout has to be more than 0")
	_, err := time.LoadLocation(c.Initiative.Timezone)
	check(err == nil, "initiative.timezone %q isn't a time zone", c.Initiative.Timezone)
	check(c.Initiative.PerDay >= 0 && c.Initiative.PerDay <= maxInitiatives, "initiative.per_day has to be between 0 and %d", maxInitiatives)
	hour := func(h int) bool { return h >= 0 && h <= 23 }
	check(hour(c.Initiative.QuietFrom) && hour(c.Initiative.QuietUntil), "initiative: quiet_from and quiet_until have to be hours from 0 to 23")
	if c.Sleep.Enabled {
		bed, err1 := parseClock(c.Sleep.Bedtime)
		wake, err2 := parseClock(c.Sleep.WakeUp)
		check(err1 == nil && err2 == nil, "sleep: bedtime and wake_up have to be times like 23:00")
		check(c.Sleep.WeekendShift >= 0 && c.Sleep.WeekendShift <= 4*time.Hour && c.Sleep.Variation >= 0 && c.Sleep.Variation <= 2*time.Hour,
			"sleep: weekend_shift can be up to 4h, and variation up to 2h")
		night := (wake - bed + 24*time.Hour) % (24 * time.Hour)
		check(wake < 12*time.Hour && night >= 3*time.Hour && night <= 14*time.Hour, "sleep: it has to get up before noon, after 3 to 14 hours")
	}
	return errors.Join(errs...)
}

// loadedModel is a model from the config, or the reason it can't be used.
type loadedModel struct {
	cfg      ModelConfig
	provider llm.Provider
	problem  string
}

// loadModels never fails, so a model that isn't set up doesn't keep the
// others, or the rest of the service, from working.
func loadModels(cfg Config) map[string]loadedModel {
	res := make(map[string]loadedModel, len(cfg.Models))
	for name, m := range cfg.Models {
		res[name] = loadModel(cfg, m)
	}
	return res
}

func loadModel(cfg Config, m ModelConfig) loadedModel {
	key := ""
	if m.APIKeyEnv != "" {
		key = os.Getenv(m.APIKeyEnv)
	}
	provider, err := llm.New(llm.Config{
		Kind:        m.Provider,
		BaseURL:     m.BaseURL,
		Model:       m.Model,
		APIKey:      key,
		Parameters:  m.Parameters,
		Stream:      m.Stream,
		InputFormat: m.InputFormat,
		Mode:        m.Mode,
	})
	res := loadedModel{cfg: m, provider: provider}
	switch {
	case err != nil:
		res.problem = err.Error()
	case m.Provider == llm.KindMock:
		// It sends nothing and costs nothing.
	case !cfg.LiveRequests:
		res.problem = "live requests are off, set chatbot.live_requests to turn them on"
	case m.APIKeyEnv != "" && key == "":
		res.problem = "the environment variable " + m.APIKeyEnv + " isn't set"
	case m.InputPrice < 0 || m.OutputPrice < 0:
		res.problem = "its input_price and output_price aren't set, so its costs can't be limited"
	}
	return res
}

// splitList splits values at commas, as a list set with an environment
// variable is one value.
func splitList(list []string) []string {
	var res []string
	for _, v := range list {
		for _, part := range strings.Split(v, ",") {
			if part = strings.TrimSpace(part); part != "" {
				res = append(res, part)
			}
		}
	}
	return res
}

// mamaID is zero without one.
func (c Config) mamaID() discord.UserID {
	id, err := discord.ParseSnowflake(strings.TrimSpace(c.MamaID))
	if err != nil {
		return 0
	}
	return discord.UserID(id)
}

func (c Config) isMama(userID discord.UserID) bool {
	return userID.IsValid() && userID == c.mamaID()
}

func (c Config) allowsApp(appID string) bool     { return slices.Contains(c.AppIDs, appID) }
func (c Config) allowsGuild(guildID string) bool { return slices.Contains(c.GuildIDs, guildID) }
