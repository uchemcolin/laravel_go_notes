package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// TokenRequest defines the payload required to authenticate a user
// and generate a personal access token for API access.
type TokenRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Device   string `json:"device_name"`
}

// Rules defines the validation rules for API token generation.
// A valid email, password, and device name are required.
// The device name cannot exceed 255 characters.
func (f *TokenRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.Device, rule.Required, rule.Max(255)),
	)
}

// IssueToken authenticates a user and generates a personal access token
// for accessing protected API endpoints.
func IssueToken(r *web.Request) *web.Response {
	// Validate the incoming authentication request.
	form, err := r.Validate[TokenRequest]()
	if err != nil {
		return web.Fail(err)
	}

	// Verify the user's email and password credentials.
	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	// Return a validation error when the credentials are invalid.
	if user == nil {
		return web.Invalid("email", "These credentials do not match our records.")
	}

	// Generate 32 cryptographically secure random bytes for the token secret.
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return web.Fail(err)
	}

	// Encode the generated secret as a hexadecimal string.
	secret := hex.EncodeToString(raw)

	// Hash the token secret before storing it in the database.
	// The original secret is only returned to the client.
	hash := sha256.Sum256([]byte(secret))

	// Define the permissions granted to this personal access token.
	abilities := `["notes:read","notes:write"]`

	// Set the token expiration time to 24 hours from issuance.
	expires := time.Now().Add(24 * time.Hour)

	// Create a personal access token associated with the authenticated user.
	pat := models.PersonalAccessToken{
		UserID:    user.ID,
		Name:      form.Device,
		Token:     hex.EncodeToString(hash[:]),
		Abilities: &abilities,
		ExpiresAt: &expires,
	}

	// Persist the hashed token and its associated metadata.
	if err := model.Create(r, &pat); err != nil {
		return web.Fail(err)
	}

	// Return the plain-text token and its expiration timestamp.
	// The token follows the ID|secret format expected by the authentication system.
	return web.JSON(map[string]string{
		"token":      fmt.Sprintf("%d|%s", pat.ID, secret),
		"expires_at": expires.Format(time.RFC3339),
	})
}
