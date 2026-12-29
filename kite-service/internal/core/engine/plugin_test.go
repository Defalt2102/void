package engine

import (
	"testing"

	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	"github.com/stretchr/testify/assert"
)

type panickingPluginInstance struct{ plugin.PluginInstance }

func (panickingPluginInstance) HandleEvent(plugin.Context, gateway.Event) error { panic("test") }

func TestPluginPanicIsRecovered(t *testing.T) {
	p := &pluginInstance{model: &model.PluginInstance{PluginID: "test"}, instance: panickingPluginInstance{}}
	assert.NotPanics(t, func() { p.HandleEvent(t.Context(), nil, &gateway.MessageCreateEvent{}) })
}
