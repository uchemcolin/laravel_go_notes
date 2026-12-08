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

type TokenRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Device   string `json:"device_name"`
}

func (f *TokenRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.Device, rule.Required, rule.Max(255)),
	)
}

func IssueToken(r *web.Request) *web.Response {
	form, err := r.Validate[TokenRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("email", "These credentials do not match our records.")
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return web.Fail(err)
	}
	secret := hex.EncodeToString(raw)

	hash := sha256.Sum256([]byte(secret))
	abilities := `["notes:read","notes:write"]`
	expires := time.Now().Add(24 * time.Hour)

	pat := models.PersonalAccessToken{
		UserID:    user.ID,
		Name:      form.Device,
		Token:     hex.EncodeToString(hash[:]),
		Abilities: &abilities,
		ExpiresAt: &expires,
	}
	if err := model.Create(r, &pat); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{
		"token":      fmt.Sprintf("%d|%s", pat.ID, secret),
		"expires_at": expires.Format(time.RFC3339),
	})
}
