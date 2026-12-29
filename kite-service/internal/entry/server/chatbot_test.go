package server

import (
	"context"
	"testing"

	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/pkg/plugin/chatbot"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeChatbotStore struct {
	instances map[string]*model.PluginInstance
	updates   int
}

func (s *fakeChatbotStore) App(_ context.Context, id string) (*model.App, error) {
	if id == "missing" {
		return nil, store.ErrNotFound
	}
	return &model.App{ID: id, OwnerUserID: "owner"}, nil
}

func (s *fakeChatbotStore) PluginInstance(_ context.Context, appID string, _ string) (*model.PluginInstance, error) {
	if i, ok := s.instances[appID]; ok {
		return i, nil
	}
	return nil, store.ErrNotFound
}

func (s *fakeChatbotStore) CreatePluginInstance(_ context.Context, i *model.PluginInstance) (*model.PluginInstance, error) {
	s.instances[i.AppID] = i
	return i, nil
}

func (s *fakeChatbotStore) UpdatePluginInstance(_ context.Context, i *model.PluginInstance) (*model.PluginInstance, error) {
	s.updates++
	s.instances[i.AppID] = i
	return i, nil
}

func TestAddChatbotToApps(t *testing.T) {
	s := &fakeChatbotStore{instances: map[string]*model.PluginInstance{}}
	p := chatbot.NewPlugin(chatbot.Config{AppIDs: []string{"missing, app"}}, nil)

	addChatbotToApps(context.Background(), s, p)
	require.Len(t, s.instances, 1, "a missing app doesn't stop the others")
	i := s.instances["app"]
	assert.True(t, i.Enabled)
	assert.Equal(t, "owner", i.CreatorUserID)
	assert.Equal(t, p.ResourceIDs(), i.EnabledResourceIDs)

	i.Enabled = false
	addChatbotToApps(context.Background(), s, p)
	assert.Equal(t, 1, s.updates)
	assert.False(t, s.instances["app"].Enabled, "it stays off if someone turned it off")
}
