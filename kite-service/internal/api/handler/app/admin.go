package app

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/core/notify"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
)

// ReviewConfig is how the admins decide which apps can run.
type ReviewConfig struct {
	// RequireApproval makes new apps wait for an admin, except the admins' own.
	RequireApproval bool
	AdminUserIDs    []string
	// Notifier may be nil.
	Notifier *notify.Notifier
}

// NewAppStatus is the review status of a new app of the user.
func (r ReviewConfig) NewAppStatus(userID string) model.AppReviewStatus {
	if r.RequireApproval && !slices.Contains(r.AdminUserIDs, userID) {
		return model.AppReviewStatusPending
	}
	return model.AppReviewStatusApproved
}

// RequireApprovedApp refuses requests that let the bot of an app do something
// in Discord while the admins don't let the app run. It needs the app.
func RequireApprovedApp(next handler.HandlerFunc) handler.HandlerFunc {
	return func(c *handler.Context) error {
		if err := checkApproved(c.App); err != nil {
			return err
		}
		return next(c)
	}
}

func checkApproved(app *model.App) error {
	switch app.ReviewStatus {
	case model.AppReviewStatusPending:
		return handler.ErrForbidden("app_pending", "An admin of Voidlink has to approve this app first")
	case model.AppReviewStatusBlocked:
		return handler.ErrForbidden("app_blocked", "An admin of Voidlink disabled this app, so only an admin can start it again")
	}
	return nil
}

// HandleAdminAppList lists everyone's apps, the ones waiting for approval
// first.
func (h *AppHandler) HandleAdminAppList(c *handler.Context) (*wire.AdminAppListResponse, error) {
	apps, err := h.appStore.AppsWithOwner(c.Context())
	if err != nil {
		return nil, fmt.Errorf("failed to get apps: %w", err)
	}

	res := make([]*wire.AdminApp, len(apps))
	for i, app := range apps {
		res[i] = wire.AdminAppToWire(app)
	}
	return &res, nil
}

// HandleAdminAppEntityList lists the names of what's in an app, so an admin can
// tell what it does.
func (h *AppHandler) HandleAdminAppEntityList(c *handler.Context) (*wire.AppEntityListResponse, error) {
	if err := h.loadAdminApp(c); err != nil {
		return nil, err
	}
	return h.HandleAppEntityList(c)
}

// HandleAdminAppApprove lets an app run that waited for approval or was
// blocked, and starts it.
func (h *AppHandler) HandleAdminAppApprove(c *handler.Context) (*wire.AdminAppApproveResponse, error) {
	if err := h.loadAdminApp(c); err != nil {
		return nil, err
	}

	app, err := h.appStore.ApproveApp(c.Context(), c.App.ID, time.Now().UTC())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, handler.ErrBadRequest("app_approved", "This app is approved already")
		}
		return nil, fmt.Errorf("failed to approve app: %w", err)
	}

	logAdminAction(c, "approved")
	h.tellOwner(c, func(owner *model.User) { h.review.Notifier.AppApproved(owner, app) })
	return wire.AppToWire(app), nil
}

// HandleAdminAppBlock stops an app until an admin approves it again.
func (h *AppHandler) HandleAdminAppBlock(c *handler.Context, req wire.AdminAppBlockRequest) (*wire.AdminAppBlockResponse, error) {
	if err := h.loadAdminApp(c); err != nil {
		return nil, err
	}

	app, err := h.appStore.BlockApp(c.Context(), c.App.ID, req.Reason, time.Now().UTC())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, handler.ErrNotFound("unknown_app", "App not found")
		}
		return nil, fmt.Errorf("failed to block app: %w", err)
	}

	logAdminAction(c, "blocked")
	h.tellOwner(c, func(owner *model.User) { h.review.Notifier.AppBlocked(owner, app, req.Reason) })
	return wire.AppToWire(app), nil
}

// HandleAdminAppRemove deletes anyone's app for good.
func (h *AppHandler) HandleAdminAppRemove(c *handler.Context, req wire.AdminAppRemoveRequest) (*wire.AdminAppRemoveResponse, error) {
	if err := h.loadAdminApp(c); err != nil {
		return nil, err
	}
	if err := h.deleteApp(c); err != nil {
		return nil, err
	}

	logAdminAction(c, "deleted")
	h.tellOwner(c, func(owner *model.User) { h.review.Notifier.AppRemoved(owner, c.App, req.Reason) })
	return &wire.AdminAppRemoveResponse{}, nil
}

// loadAdminApp sets the app of the request, which admins need no access to.
func (h *AppHandler) loadAdminApp(c *handler.Context) error {
	app, err := h.appStore.App(c.Context(), c.Param("appID"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return handler.ErrNotFound("unknown_app", "App not found")
		}
		return fmt.Errorf("failed to get app: %w", err)
	}
	c.App = app
	return nil
}

// tellOwner sends the owner a message, unless they did it themselves. It's
// done already, so a failure only means they aren't told.
func (h *AppHandler) tellOwner(c *handler.Context, send func(owner *model.User)) {
	if h.review.Notifier == nil || c.App.OwnerUserID == c.Session.UserID {
		return
	}
	owner, err := h.userStore.User(c.Context(), c.App.OwnerUserID)
	if err != nil {
		slog.Error("Failed to get owner of app", slog.String("app_id", c.App.ID), slog.String("error", err.Error()))
		return
	}
	send(owner)
}

func logAdminAction(c *handler.Context, action string) {
	slog.Info(
		"Admin decided about an app",
		slog.String("action", action),
		slog.String("app_id", c.App.ID),
		slog.String("app_name", c.App.Name),
		slog.String("owner_user_id", c.App.OwnerUserID),
		slog.String("admin_user_id", c.Session.UserID),
	)
}
