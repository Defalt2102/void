package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kitecloud/kite/kite-service/internal/db/postgres/pgmodel"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"gopkg.in/guregu/null.v4"
)

func (c *Client) UserPopups(ctx context.Context) ([]*model.UserPopup, error) {
	rows, err := c.Q.GetUserPopups(ctx)
	if err != nil {
		return nil, err
	}

	res := make([]*model.UserPopup, len(rows))
	for i, row := range rows {
		res[i] = rowToUserPopup(row.UserPopup)
		res[i].UserDisplayName = row.DisplayName.String
		res[i].UserDiscordUsername = row.DiscordUsername.String
		res[i].Reads = int(row.Reads)
	}
	return res, nil
}

func (c *Client) CreateUserPopup(ctx context.Context, popup *model.UserPopup) error {
	return c.Q.CreateUserPopup(ctx, pgmodel.CreateUserPopupParams{
		ID:              popup.ID,
		Title:           popup.Title,
		Content:         popup.Content,
		UserID:          pgtype.Text{String: popup.UserID.String, Valid: popup.UserID.Valid},
		CreatedByUserID: pgtype.Text{String: popup.CreatedByUserID.String, Valid: popup.CreatedByUserID.Valid},
		CreatedAt:       pgtype.Timestamp{Time: popup.CreatedAt.UTC(), Valid: true},
	})
}

func (c *Client) DeleteUserPopup(ctx context.Context, id string) error {
	n, err := c.Q.DeleteUserPopup(ctx, id)
	if err == nil && n == 0 {
		return store.ErrNotFound
	}
	return err
}

func (c *Client) UnreadUserPopups(ctx context.Context, userID string) ([]*model.UserPopup, error) {
	rows, err := c.Q.GetUnreadUserPopups(ctx, userID)
	if err != nil {
		return nil, err
	}

	res := make([]*model.UserPopup, len(rows))
	for i, row := range rows {
		res[i] = rowToUserPopup(row)
	}
	return res, nil
}

func (c *Client) ReadUserPopup(ctx context.Context, id string, userID string, now time.Time) error {
	return c.Q.ReadUserPopup(ctx, pgmodel.ReadUserPopupParams{
		PopupID:      id,
		ReaderUserID: userID,
		ReadAt:       pgtype.Timestamp{Time: now.UTC(), Valid: true},
	})
}

func rowToUserPopup(row pgmodel.UserPopup) *model.UserPopup {
	return &model.UserPopup{
		ID:              row.ID,
		Title:           row.Title,
		Content:         row.Content,
		UserID:          null.NewString(row.UserID.String, row.UserID.Valid),
		CreatedByUserID: null.NewString(row.CreatedByUserID.String, row.CreatedByUserID.Valid),
		CreatedAt:       row.CreatedAt.Time,
	}
}
