package wire

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"gopkg.in/guregu/null.v4"
)

// UserPopup is a message from the admins that the user hasn't closed yet.
type UserPopup struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type UserPopupListResponse = []*UserPopup

type UserPopupReadResponse struct{}

// AdminPopup is a popup with who it's for, for the admins.
type AdminPopup struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	// UserID is who it's for, null for everyone.
	UserID              null.String `json:"user_id"`
	UserDisplayName     string      `json:"user_display_name"`
	UserDiscordUsername string      `json:"user_discord_username"`
	// Reads is how many users closed it.
	Reads     int       `json:"reads"`
	CreatedAt time.Time `json:"created_at"`
}

type AdminPopupListResponse = []*AdminPopup

type AdminPopupCreateRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	// Everyone sends it to all users. Otherwise Recipient is the Discord ID or
	// username of who gets it.
	Everyone  bool   `json:"everyone"`
	Recipient string `json:"recipient,omitempty"`
}

func (req AdminPopupCreateRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Title, validation.Required, validation.Length(1, 100)),
		validation.Field(&req.Content, validation.Required, validation.Length(1, 2000)),
		validation.Field(&req.Recipient, validation.When(req.Everyone, validation.Empty), validation.When(!req.Everyone, validation.Required)),
	)
}

type AdminPopupCreateResponse struct{}

type AdminPopupDeleteResponse struct{}

func UserPopupToWire(p *model.UserPopup) *UserPopup {
	return &UserPopup{ID: p.ID, Title: p.Title, Content: p.Content, CreatedAt: p.CreatedAt}
}

func AdminPopupToWire(p *model.UserPopup) *AdminPopup {
	return &AdminPopup{
		ID:                  p.ID,
		Title:               p.Title,
		Content:             p.Content,
		UserID:              p.UserID,
		UserDisplayName:     p.UserDisplayName,
		UserDiscordUsername: p.UserDiscordUsername,
		Reads:               p.Reads,
		CreatedAt:           p.CreatedAt,
	}
}
