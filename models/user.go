// Package models contains the application's database models,
// authentication-related structures, and model relationships.
package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

// User represents an application user and their associated account information.
// It contains profile details, authentication credentials, email verification
// status, and account timestamps.
type User struct {
	// Unique identifier for the user account.
	ID int64 `json:"id"`

	// Full name of the user.
	Name string `json:"name"`

	// Email address associated with the user account.
	Email string `json:"email"`

	// Timestamp indicating when the user's email address was verified.
	// Remains nil when the email address has not been verified.
	EmailVerifiedAt *time.Time `json:"email_verified_at"`

	// Hashed password used for user authentication.
	// Excluded from JSON responses to prevent exposing sensitive credentials.
	Password string `json:"-"`

	// Token used to maintain persistent authentication sessions.
	// Excluded from JSON responses for security.
	RememberToken *string `json:"-"`

	// API authentication token required by the authentication guard.
	// Excluded from JSON responses to prevent exposing authentication credentials.
	APIToken *string `json:"-"`

	// Timestamp indicating when the user account was created.
	CreatedAt time.Time `json:"created_at"`

	// Timestamp indicating when the user account was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}

// CurrentUser retrieves the currently authenticated user from the given context.
// Returns the authenticated user as a User model.
func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// MailAddress returns the user's name and email address as a mail.Address.
// This allows the user model to be used directly as a recipient
// when sending application emails through the mail package.
func (u *User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}
