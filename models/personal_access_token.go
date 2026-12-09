// Package models contains the application's database models and their relationships.
package models

import "time"

// PersonalAccessToken represents an API access token issued to a user.
// It stores the token hash, granted permissions, usage information,
// expiration details, and associated timestamps.
type PersonalAccessToken struct {
	// Unique identifier for the personal access token.
	ID int64 `json:"id"`

	// ID of the user who owns the access token.
	UserID int64 `json:"user_id"`

	// Name assigned to the token, typically identifying the device or application.
	Name string `json:"name"`

	// Hashed token secret used for authentication.
	// Excluded from JSON responses to prevent exposing sensitive token data.
	Token string `json:"-"`

	// Permissions or abilities granted to the token.
	// Determines which application resources and actions the token can access.
	Abilities *string `json:"abilities"`

	// Timestamp indicating when the token was last used.
	// Remains nil if the token has not been used.
	LastUsedAt *time.Time `json:"last_used_at"`

	// Timestamp indicating when the token expires.
	// Remains nil if the token has no expiration.
	ExpiresAt *time.Time `json:"expires_at"`

	// Timestamp indicating when the token was created.
	CreatedAt time.Time `json:"created_at"`

	// Timestamp indicating when the token was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}
