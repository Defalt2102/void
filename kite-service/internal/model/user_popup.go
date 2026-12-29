package model

import (
	"time"

	"gopkg.in/guregu/null.v4"
)

// UserPopup is a message the admins show users in the dashboard until they
// close it.
type UserPopup struct {
	ID      string
	Title   string
	Content string
	// UserID is who it's for, null for everyone.
	UserID          null.String
	CreatedByUserID null.String
	CreatedAt       time.Time

	// Only set for the admins.
	UserDisplayName     string
	UserDiscordUsername string
	// Reads is how many users closed it.
	Reads int
}
