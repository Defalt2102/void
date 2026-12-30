package plugin

import (
	"context"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/utils/ws"
)

type Plugin interface {
	ID() string
	Metadata() Metadata
	Config() Config
	Events() []Event
	Commands() []Command

	Instance(ctx context.Context, appID string, config ConfigValues) (PluginInstance, error)
}

type PluginInstance interface {
	Update(ctx context.Context, config ConfigValues) error
	HandleEvent(c Context, event gateway.Event) error
	HandleCommand(c Context, event *gateway.InteractionCreateEvent) error
	HandleComponent(c Context, event *gateway.InteractionCreateEvent) error
	HandleModal(c Context, event *gateway.InteractionCreateEvent) error
	Close() error
}

// Sleeper is implemented by instances with a character that sleeps, so flows
// can run when it falls asleep or wakes up.
type Sleeper interface {
	Asleep(ctx context.Context) (bool, error)
}

type Metadata struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Author      string `json:"author"`
}

type Event struct {
	ID          string      `json:"id"`
	Source      EventSource `json:"source"`
	Type        EventType   `json:"type"`
	Description string      `json:"description"`
	// DirectMessages is set if the plugin also gets the event from DMs, where
	// it has no server. It's for message events only.
	DirectMessages bool `json:"direct_messages,omitempty"`
}

type EventSource string

const (
	EventSourceDiscord EventSource = "discord"
)

type EventType string

const (
	EventTypeMessageCreate         EventType = "message_create"
	EventTypeMessageUpdate         EventType = "message_update"
	EventTypeMessageDelete         EventType = "message_delete"
	EventTypeMessageDeleteBulk     EventType = "message_delete_bulk"
	EventTypeMessageReactionAdd    EventType = "message_reaction_add"
	EventTypeMessageReactionRemove EventType = "message_reaction_remove"
)

func (t EventType) DiscordEventType() ws.EventType {
	return ws.EventType(strings.ToUpper(string(t)))
}

type Command struct {
	ID   string                `json:"id"`
	Data api.CreateCommandData `json:"data"`
}
