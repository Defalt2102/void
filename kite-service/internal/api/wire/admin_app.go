package wire

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/kitecloud/kite/kite-service/internal/model"
)

// AdminApp is anyone's app with its owner, for the admins.
type AdminApp struct {
	App   App   `json:"app"`
	Owner *User `json:"owner"`
}

type AdminAppListResponse = []*AdminApp

type AdminAppApproveResponse = App

// AdminAppBlockRequest stops an app until an admin approves it again.
type AdminAppBlockRequest struct {
	// Reason is shown to the owner.
	Reason string `json:"reason"`
}

func (req AdminAppBlockRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Reason, validation.Required, validation.Length(1, 1000)),
	)
}

type AdminAppBlockResponse = App

// AdminAppRemoveRequest deletes an app and everything in it for good.
type AdminAppRemoveRequest struct {
	// Reason is sent to the owner.
	Reason string `json:"reason"`
}

func (req AdminAppRemoveRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.Reason, validation.Required, validation.Length(1, 1000)),
	)
}

type AdminAppRemoveResponse struct{}

func AdminAppToWire(app *model.AppWithOwner) *AdminApp {
	return &AdminApp{
		App:   *AppToWire(app.App),
		Owner: UserToWire(app.Owner, false),
	}
}
