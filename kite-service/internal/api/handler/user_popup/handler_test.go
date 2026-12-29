package userpopup

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/assert"
	"gopkg.in/guregu/null.v4"
)

// memoryUserStore has the user u1 with the Discord ID 456 and the username
// luna.
type memoryUserStore struct {
	store.UserStore
	created []*model.UserPopup
}

func (s *memoryUserStore) UserByDiscordID(ctx context.Context, id string) (*model.User, error) {
	if id == "456" {
		return &model.User{ID: "u1"}, nil
	}
	return nil, store.ErrNotFound
}

func (s *memoryUserStore) UserByDiscordUsername(ctx context.Context, name string) (*model.User, error) {
	if name == "luna" {
		return &model.User{ID: "u1"}, nil
	}
	return nil, store.ErrNotFound
}

func (s *memoryUserStore) CreateUserPopup(ctx context.Context, p *model.UserPopup) error {
	s.created = append(s.created, p)
	return nil
}

func TestAdminPopupCreate(t *testing.T) {
	for _, test := range []struct {
		body   string
		status int
		userID null.String
	}{
		{`{"title": "T", "content": "C", "everyone": true}`, http.StatusOK, null.String{}},
		{`{"title": "T", "content": "C", "recipient": "456"}`, http.StatusOK, null.StringFrom("u1")},
		{`{"title": "T", "content": "C", "recipient": "@luna"}`, http.StatusOK, null.StringFrom("u1")},
		{`{"title": "T", "content": "C", "recipient": "nobody"}`, http.StatusNotFound, null.String{}},
		// Without a recipient it doesn't go to everyone by accident.
		{`{"title": "T", "content": "C"}`, http.StatusBadRequest, null.String{}},
		{`{"title": "T", "everyone": true}`, http.StatusBadRequest, null.String{}},
	} {
		s := &memoryUserStore{}
		h := NewUserPopupHandler(s)
		srv := handler.APIHandler(func(c *handler.Context) error {
			c.Session = &model.Session{UserID: "admin"}
			return handler.TypedWithBody(h.HandleAdminPopupCreate)(c)
		})
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body))
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, r)

		assert.Equal(t, test.status, rec.Code, test.body)
		if test.status != http.StatusOK {
			assert.Empty(t, s.created, test.body)
			continue
		}
		assert.Equal(t, test.userID, s.created[0].UserID, test.body)
	}
}
