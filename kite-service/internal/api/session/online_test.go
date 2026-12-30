package session

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/util"
)

func TestOnlineUsers(t *testing.T) {
	now := time.Now().UTC()
	key, expired := util.SecureKey(), util.SecureKey()
	sessionStore := &fakeSessionStore{sessions: map[string]*model.Session{
		util.HashKey(key):     {KeyHash: util.HashKey(key), UserID: "user", ExpiresAt: now.Add(SessionExpiry)},
		util.HashKey(expired): {KeyHash: util.HashKey(expired), UserID: "gone", ExpiresAt: now.Add(-time.Minute)},
	}}
	tokenStore := &fakeAPITokenStore{tokens: map[string]*model.APIToken{
		util.HashKey("kite_token"): {ID: "token", UserID: "program", Scopes: write},
	}}
	manager := NewSessionManager(SessionManagerConfig{}, sessionStore, tokenStore)

	withCookie := func(key string) *http.Request {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: key})
		return req
	}
	serve(t, manager.RequireSession, allow, withCookie(expired))
	serve(t, manager.RequireSession, allow, tokenRequest(http.MethodGet, "kite_token"))
	if got := manager.OnlineUsers(); got != 0 {
		t.Errorf("expired login and API token: got %d online, want 0", got)
	}

	serve(t, manager.RequireSession, allow, withCookie(key))
	serve(t, manager.RequireSession, allow, withCookie(key))
	if got := manager.OnlineUsers(); got != 1 {
		t.Errorf("two requests by one user: got %d online, want 1", got)
	}

	manager.markSeen("user", now.Add(-OnlineWindow-time.Second))
	if got := manager.OnlineUsers(); got != 0 {
		t.Errorf("after the window: got %d online, want 0", got)
	}
}
