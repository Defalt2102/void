package notify

import (
	"fmt"

	"github.com/kitecloud/kite/kite-service/internal/model"
)

// AppPending tells the admins that a new app waits for approval.
func (n *Notifier) AppPending(app *model.App) {
	if n == nil {
		return
	}
	n.Review(fmt.Sprintf("The app **%s** waits for approval: %s/admin/apps", escape(app.Name), n.appBaseURL))
}

// AppApproved tells the owner that their app can run now.
func (n *Notifier) AppApproved(owner *model.User, app *model.App) {
	if n == nil {
		return
	}
	n.DM(owner.DiscordID, fmt.Sprintf("Voidlink approved your app **%s**, so it can run now: %s/apps/%s", escape(app.Name), n.appBaseURL, app.ID))
}

// AppBlocked tells the owner that an admin stopped their app and why.
func (n *Notifier) AppBlocked(owner *model.User, app *model.App, reason string) {
	if n == nil {
		return
	}
	n.DM(owner.DiscordID, fmt.Sprintf("Voidlink disabled your app **%s**: %s\n\nOnly an admin can start it again. To appeal, ask on our Discord server.", escape(app.Name), reason))
}

// AppRemoved tells the owner that an admin deleted their app and why.
func (n *Notifier) AppRemoved(owner *model.User, app *model.App, reason string) {
	if n == nil {
		return
	}
	n.DM(owner.DiscordID, fmt.Sprintf("Voidlink deleted your app **%s**: %s", escape(app.Name), reason))
}
