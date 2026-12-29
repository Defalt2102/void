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

// Only approved apps can be started, whatever the owner does.
func TestAppReview(t *testing.T) {
	c := testDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	_, err := c.DB.Exec(ctx, `
INSERT INTO users (id, email, display_name, discord_id, discord_username, created_at, updated_at)
VALUES ('review_owner', 'review@example.com', 'Owner', 'review_owner', 'review_owner', now(), now()) ON CONFLICT DO NOTHING;
DELETE FROM user_bans WHERE user_id = 'review_owner';
DELETE FROM apps WHERE owner_user_id = 'review_owner';`)
	require.NoError(t, err)

	create := func(id string, status model.AppReviewStatus) *model.App {
		app, err := c.CreateApp(ctx, &model.App{
			ID: id, Name: "Bot", OwnerUserID: "review_owner", CreatorUserID: "review_owner",
			DiscordToken: "t", DiscordID: id, ReviewStatus: status, CreatedAt: now, UpdatedAt: now,
		})
		require.NoError(t, err)
		return app
	}
	start := func(id string) *model.App {
		app, err := c.UpdateApp(ctx, store.AppUpdateOpts{ID: id, Name: "Bot", DiscordToken: "t", Enabled: true, UpdatedAt: now})
		require.NoError(t, err)
		return app
	}

	assert.True(t, create("review_other", "").Enabled)
	app := create("review_app", model.AppReviewStatusPending)
	assert.False(t, app.Enabled)
	assert.Equal(t, model.AppDisabledReasonPending, app.DisabledReason.String)

	app = start("review_app")
	assert.False(t, app.Enabled)
	assert.Equal(t, model.AppDisabledReasonPending, app.DisabledReason.String)

	// It's first, though the other one is as new.
	apps, err := c.AppsWithOwner(ctx)
	require.NoError(t, err)
	assert.Equal(t, "review_app", apps[0].App.ID)
	assert.Equal(t, "review_owner", apps[0].Owner.ID)

	app, err = c.ApproveApp(ctx, "review_app", now)
	require.NoError(t, err)
	assert.True(t, app.Enabled)
	assert.Equal(t, null.String{}, app.DisabledReason)
	_, err = c.ApproveApp(ctx, "review_app", now)
	assert.ErrorIs(t, err, store.ErrNotFound)

	app, err = c.BlockApp(ctx, "review_app", "Spam", now)
	require.NoError(t, err)
	assert.False(t, app.Enabled)
	app = start("review_app")
	assert.False(t, app.Enabled)
	assert.Equal(t, "Spam", app.DisabledReason.String)

	// Lifting a ban doesn't start a blocked app.
	require.NoError(t, c.BanUser(ctx, &model.UserBan{UserID: "review_owner", Feature: model.UserBanFeatureKite, Reason: "Spam", CreatedAt: now}))
	require.NoError(t, c.UnbanUser(ctx, "review_owner", model.UserBanFeatureKite))
	app, err = c.App(ctx, "review_app")
	require.NoError(t, err)
	assert.False(t, app.Enabled)
	other, err := c.App(ctx, "review_other")
	require.NoError(t, err)
	assert.True(t, other.Enabled)

	// Approving doesn't start the app of a banned user, but unbanning them does.
	require.NoError(t, c.BanUser(ctx, &model.UserBan{UserID: "review_owner", Feature: model.UserBanFeatureKite, Reason: "Spam", CreatedAt: now}))
	app, err = c.ApproveApp(ctx, "review_app", now)
	require.NoError(t, err)
	assert.False(t, app.Enabled)
	require.NoError(t, c.UnbanUser(ctx, "review_owner", model.UserBanFeatureKite))
	app, err = c.App(ctx, "review_app")
	require.NoError(t, err)
	assert.True(t, app.Enabled)

	_, err = c.BlockApp(ctx, "review_missing", "Spam", now)
	assert.ErrorIs(t, err, store.ErrNotFound)
	require.NoError(t, c.DeleteApp(ctx, "review_app"))
	require.NoError(t, c.DeleteApp(ctx, "review_other"))
}
