package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/assert"
)

// memoryAppStore has the app a1 of the user owner.
type memoryAppStore struct {
	store.AppStore
	app     *model.App
	reason  string
	deleted bool
}

func (s *memoryAppStore) App(ctx context.Context, id string) (*model.App, error) {
	if s.deleted || id != s.app.ID {
		return nil, store.ErrNotFound
	}
	return s.app, nil
}

func (s *memoryAppStore) ApproveApp(ctx context.Context, id string, now time.Time) (*model.App, error) {
	if s.app.ReviewStatus == model.AppReviewStatusApproved {
		return nil, store.ErrNotFound
	}
	s.app.ReviewStatus, s.app.Enabled = model.AppReviewStatusApproved, true
	return s.app, nil
}

func (s *memoryAppStore) BlockApp(ctx context.Context, id string, reason string, now time.Time) (*model.App, error) {
	s.app.ReviewStatus, s.app.Enabled, s.reason = model.AppReviewStatusBlocked, false, reason
	return s.app, nil
}

func (s *memoryAppStore) DeleteApp(ctx context.Context, id string) error {
	s.deleted = true
	return nil
}

func call(h handler.HandlerFunc, appID string, body string) int {
	srv := handler.APIHandler(func(c *handler.Context) error {
		c.Session = &model.Session{UserID: "admin"}
		return h(c)
	})
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.SetPathValue("appID", appID)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, r)
	return rec.Code
}

func TestAdminApps(t *testing.T) {
	s := &memoryAppStore{app: &model.App{ID: "a1", OwnerUserID: "owner", ReviewStatus: model.AppReviewStatusPending}}
	h := &AppHandler{appStore: s}
	approve := handler.Typed(h.HandleAdminAppApprove)
	block := handler.TypedWithBody(h.HandleAdminAppBlock)
	remove := handler.TypedWithBody(h.HandleAdminAppRemove)

	assert.Equal(t, http.StatusNotFound, call(approve, "other", ""))
	assert.Equal(t, http.StatusOK, call(approve, "a1", ""))
	assert.True(t, s.app.Enabled)
	assert.Equal(t, http.StatusBadRequest, call(approve, "a1", ""))

	// The owner is told why, so it needs a reason.
	assert.Equal(t, http.StatusBadRequest, call(block, "a1", `{}`))
	assert.True(t, s.app.Enabled)
	assert.Equal(t, http.StatusOK, call(block, "a1", `{"reason": "Spam"}`))
	assert.False(t, s.app.Enabled)
	assert.Equal(t, "Spam", s.reason)

	assert.Equal(t, http.StatusBadRequest, call(remove, "a1", `{}`))
	assert.False(t, s.deleted)
	assert.Equal(t, http.StatusOK, call(remove, "a1", `{"reason": "Spam"}`))
	assert.True(t, s.deleted)
}

func TestRequireApprovedApp(t *testing.T) {
	for status, want := range map[model.AppReviewStatus]int{
		model.AppReviewStatusApproved: http.StatusOK,
		model.AppReviewStatusPending:  http.StatusForbidden,
		model.AppReviewStatusBlocked:  http.StatusForbidden,
	} {
		got := call(func(c *handler.Context) error {
			c.App = &model.App{ReviewStatus: status}
			return RequireApprovedApp(func(c *handler.Context) error { return nil })(c)
		}, "a1", "")
		assert.Equal(t, want, got, status)
	}
}

func TestNewAppStatus(t *testing.T) {
	r := ReviewConfig{RequireApproval: true, AdminUserIDs: []string{"admin"}}
	assert.Equal(t, model.AppReviewStatusPending, r.NewAppStatus("user"))
	assert.Equal(t, model.AppReviewStatusApproved, r.NewAppStatus("admin"))
	assert.Equal(t, model.AppReviewStatusApproved, ReviewConfig{}.NewAppStatus("user"))
}
