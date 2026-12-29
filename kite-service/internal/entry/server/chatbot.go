package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/internal/util"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/chatbot"
)

type chatbotStore interface {
	App(ctx context.Context, id string) (*model.App, error)
	PluginInstance(ctx context.Context, appID string, pluginID string) (*model.PluginInstance, error)
	CreatePluginInstance(ctx context.Context, instance *model.PluginInstance) (*model.PluginInstance, error)
	UpdatePluginInstance(ctx context.Context, instance *model.PluginInstance) (*model.PluginInstance, error)
}

// addChatbotToApps adds the chatbot to the apps in the config, as plugins
// can't be added in the dashboard. A missing app doesn't keep the server from
// starting.
func addChatbotToApps(ctx context.Context, s chatbotStore, p *chatbot.Plugin) {
	for _, appID := range p.AppIDs() {
		if err := addChatbotToApp(ctx, s, p, appID); err != nil {
			slog.Error("Failed to add the chatbot to an app", slog.String("app_id", appID), slog.String("error", err.Error()))
		}
	}
}

func addChatbotToApp(ctx context.Context, s chatbotStore, p *chatbot.Plugin, appID string) error {
	now := time.Now().UTC()
	instance, err := s.PluginInstance(ctx, appID, p.ID())
	if err == nil {
		// Saving it queues a deploy of the app's commands, which does nothing
		// unless they changed, like with other models in the config. It stays
		// off if someone turned it off.
		instance.UpdatedAt = now
		if _, err := s.UpdatePluginInstance(ctx, instance); err != nil {
			return fmt.Errorf("failed to update plugin instance: %w", err)
		}
		return nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("failed to get plugin instance: %w", err)
	}

	app, err := s.App(ctx, appID)
	if err != nil {
		return fmt.Errorf("failed to get app: %w", err)
	}
	_, err = s.CreatePluginInstance(ctx, &model.PluginInstance{
		ID:                 util.UniqueID(),
		PluginID:           p.ID(),
		Enabled:            true,
		AppID:              app.ID,
		CreatorUserID:      app.OwnerUserID,
		Config:             plugin.ConfigValues{},
		EnabledResourceIDs: p.ResourceIDs(),
		CreatedAt:          now,
		UpdatedAt:          now,
	})
	if err != nil {
		return fmt.Errorf("failed to create plugin instance: %w", err)
	}
	return nil
}
