package engine

import (
	"testing"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/kitecloud/kite/kite-service/pkg/eval"
	"github.com/kitecloud/kite/kite-service/pkg/guildevent"
)

// Filters and stored triggers get Discord's event of an edit, placeholders
// also the text from before it.
func TestFlowContextDataOfEdits(t *testing.T) {
	edit := &guildevent.MessageEdit{
		MessageUpdateEvent: gateway.MessageUpdateEvent{Message: discord.Message{ID: 3, ChannelID: 2, GuildID: 1, Content: "new"}},
		Old:                &discord.Message{Content: "old"},
	}
	data := flowContextData(edit)
	if _, ok := data.Event().(*gateway.MessageUpdateEvent); !ok {
		t.Fatalf("event %T, want Discord's", data.Event())
	}
	if data.MessageID() != 3 || data.ChannelID() != 2 {
		t.Fatalf("message %d in %d, want 3 in 2", data.MessageID(), data.ChannelID())
	}

	env := eval.NewEventEnv(placeholderEvent(data), nil)
	if env.Message.Content != "new" || env.Message.OldContent != "old" {
		t.Fatalf("message %q, before %q, want new and old", env.Message.Content, env.Message.OldContent)
	}
}

// The Voidlink bot sends each event to the app of its server, so an event without
// a guild ID never runs a flow there.
func TestEventGuildIDOfDerivedEvents(t *testing.T) {
	const guildID discord.GuildID = 1
	events := map[string]gateway.Event{
		"message edit": &guildevent.MessageEdit{MessageUpdateEvent: gateway.MessageUpdateEvent{
			Message: discord.Message{GuildID: guildID},
		}},
		"message delete": &guildevent.MessageDelete{MessageDeleteEvent: gateway.MessageDeleteEvent{GuildID: guildID}},
		"boost remove":   &guildevent.BoostRemove{GuildMemberUpdateEvent: gateway.GuildMemberUpdateEvent{GuildID: guildID}},
		"voice state update": &guildevent.VoiceStateUpdate{VoiceStateUpdateEvent: gateway.VoiceStateUpdateEvent{
			VoiceState: discord.VoiceState{GuildID: guildID},
		}},
	}
	for name, event := range events {
		if got := EventGuildID(event); got != guildID {
			t.Errorf("%s: guild ID %d, want %d", name, got, guildID)
		}
	}
}
