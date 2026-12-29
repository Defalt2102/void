package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

func TestUserPopups(t *testing.T) {
	c := testDB(t)
	ctx := context.Background()
	_, err := c.DB.Exec(ctx, `
DELETE FROM user_popups;
DELETE FROM users WHERE id IN ('popup_a', 'popup_b', 'popup_new');
INSERT INTO users (id, email, display_name, discord_id, discord_username, created_at, updated_at) VALUES
('popup_a', 'a@example.com', 'A', 'popup_a', 'popup_a', '2026-01-01', now()),
('popup_b', 'b@example.com', 'B', 'popup_b', 'popup_b', '2026-01-01', now()),
('popup_new', 'new@example.com', 'New', 'popup_new', 'popup_new', '2026-03-01', now());`)
	require.NoError(t, err)

	at := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(t, c.CreateUserPopup(ctx, &model.UserPopup{ID: "p_all", Title: "All", Content: "Hi", CreatedAt: at}))
	require.NoError(t, c.CreateUserPopup(ctx, &model.UserPopup{ID: "p_a", Title: "A", Content: "Hi", UserID: null.StringFrom("popup_a"), CreatedAt: at.Add(time.Hour)}))

	unread := func(userID string) []string {
		popups, err := c.UnreadUserPopups(ctx, userID)
		require.NoError(t, err)
		ids := []string{}
		for _, p := range popups {
			ids = append(ids, p.ID)
		}
		return ids
	}
	assert.Equal(t, []string{"p_all", "p_a"}, unread("popup_a"))
	assert.Equal(t, []string{"p_all"}, unread("popup_b"))
	// They joined after it was sent.
	assert.Empty(t, unread("popup_new"))

	require.NoError(t, c.ReadUserPopup(ctx, "p_all", "popup_a", at))
	require.NoError(t, c.ReadUserPopup(ctx, "p_all", "popup_a", at))
	// It isn't theirs, so it doesn't count.
	require.NoError(t, c.ReadUserPopup(ctx, "p_a", "popup_b", at))
	assert.Equal(t, []string{"p_a"}, unread("popup_a"))
	assert.Equal(t, []string{"p_all"}, unread("popup_b"))

	popups, err := c.UserPopups(ctx)
	require.NoError(t, err)
	require.Len(t, popups, 2)
	assert.Equal(t, "A", popups[0].UserDisplayName)
	assert.Equal(t, 0, popups[0].Reads)
	assert.Equal(t, 1, popups[1].Reads)

	require.NoError(t, c.DeleteUserPopup(ctx, "p_all"))
	assert.ErrorIs(t, c.DeleteUserPopup(ctx, "p_all"), store.ErrNotFound)
	assert.Empty(t, unread("popup_b"))
	require.NoError(t, c.DeleteUserPopup(ctx, "p_a"))
}
