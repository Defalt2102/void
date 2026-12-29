package userpopup

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/api/handler"
	"github.com/kitecloud/kite/kite-service/internal/api/wire"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/internal/util"
	"gopkg.in/guregu/null.v4"
)

// UserPopupHandler lets the admins show users messages in the dashboard.
type UserPopupHandler struct {
	userStore store.UserStore
}

func NewUserPopupHandler(userStore store.UserStore) *UserPopupHandler {
	return &UserPopupHandler{userStore: userStore}
}

// HandleUserPopupList lists what the user hasn't closed yet, oldest first.
func (h *UserPopupHandler) HandleUserPopupList(c *handler.Context) (*wire.UserPopupListResponse, error) {
	popups, err := h.userStore.UnreadUserPopups(c.Context(), c.Session.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get unread popups: %w", err)
	}

	res := make([]*wire.UserPopup, len(popups))
	for i, p := range popups {
		res[i] = wire.UserPopupToWire(p)
	}
	return &res, nil
}

// HandleUserPopupRead remembers that the user closed a popup.
func (h *UserPopupHandler) HandleUserPopupRead(c *handler.Context) (*wire.UserPopupReadResponse, error) {
	if err := h.userStore.ReadUserPopup(c.Context(), c.Param("popupID"), c.Session.UserID, time.Now().UTC()); err != nil {
		return nil, fmt.Errorf("failed to mark popup as read: %w", err)
	}
	return &wire.UserPopupReadResponse{}, nil
}

// HandleAdminPopupList lists all popups, newest first.
func (h *UserPopupHandler) HandleAdminPopupList(c *handler.Context) (*wire.AdminPopupListResponse, error) {
	popups, err := h.userStore.UserPopups(c.Context())
	if err != nil {
		return nil, fmt.Errorf("failed to get popups: %w", err)
	}

	res := make([]*wire.AdminPopup, len(popups))
	for i, p := range popups {
		res[i] = wire.AdminPopupToWire(p)
	}
	return &res, nil
}

// HandleAdminPopupCreate shows a message to a user or everyone.
func (h *UserPopupHandler) HandleAdminPopupCreate(c *handler.Context, req wire.AdminPopupCreateRequest) (*wire.AdminPopupCreateResponse, error) {
	popup := &model.UserPopup{
		ID:              util.UniqueID(),
		Title:           req.Title,
		Content:         req.Content,
		CreatedByUserID: null.StringFrom(c.Session.UserID),
		CreatedAt:       time.Now().UTC(),
	}
	if !req.Everyone {
		user, err := h.recipient(c.Context(), strings.TrimPrefix(strings.TrimSpace(req.Recipient), "@"))
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, handler.ErrNotFound("unknown_user", "no user of Voidlink has this Discord ID or username")
			}
			return nil, fmt.Errorf("failed to get user: %w", err)
		}
		popup.UserID = null.StringFrom(user.ID)
	}

	if err := h.userStore.CreateUserPopup(c.Context(), popup); err != nil {
		return nil, fmt.Errorf("failed to create popup: %w", err)
	}
	return &wire.AdminPopupCreateResponse{}, nil
}

func (h *UserPopupHandler) recipient(ctx context.Context, idOrUsername string) (*model.User, error) {
	user, err := h.userStore.UserByDiscordID(ctx, idOrUsername)
	if errors.Is(err, store.ErrNotFound) {
		return h.userStore.UserByDiscordUsername(ctx, idOrUsername)
	}
	return user, err
}

// HandleAdminPopupDelete takes a popup back, so who hasn't seen it won't.
func (h *UserPopupHandler) HandleAdminPopupDelete(c *handler.Context) (*wire.AdminPopupDeleteResponse, error) {
	if err := h.userStore.DeleteUserPopup(c.Context(), c.Param("popupID")); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, handler.ErrNotFound("unknown_popup", "popup not found")
		}
		return nil, fmt.Errorf("failed to delete popup: %w", err)
	}
	return &wire.AdminPopupDeleteResponse{}, nil
}
