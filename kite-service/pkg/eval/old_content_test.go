package eval

import (
	"testing"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/kitecloud/kite/kite-service/pkg/guildevent"
)

func TestMessageOldContent(t *testing.T) {
	update := gateway.MessageUpdateEvent{Message: discord.Message{ID: 1, ChannelID: 2, GuildID: testGuildID, Content: "new"}}

	env := NewEventEnv(&guildevent.MessageEdit{MessageUpdateEvent: update, Old: &discord.Message{Content: "old"}}, nil)
	if env.Message.Content != "new" || env.Message.OldContent != "old" {
		t.Errorf("message %q, before %q, want new and old", env.Message.Content, env.Message.OldContent)
	}

	// The bot didn't have the message.
	env = NewEventEnv(&guildevent.MessageEdit{MessageUpdateEvent: update}, nil)
	if env.Message.OldContent != "" {
		t.Errorf("before %q, want empty", env.Message.OldContent)
	}

	res, err := Eval(t.Context(), `message.old_content + " → " + message.content`, NewContext(Env{"message": NewEventEnv(
		&guildevent.MessageEdit{MessageUpdateEvent: update, Old: &discord.Message{Content: "old"}}, nil).Message}))
	if err != nil || res.String() != "old → new" {
		t.Errorf("got %q, %v", res.String(), err)
	}
}
