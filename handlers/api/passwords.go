package api

import (
	"app/models"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// ForgotPasswordRequest defines the payload required to request a password reset.
type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

// Rules defines the validation rules for a password reset request.
// A valid email address is required.
func (f *ForgotPasswordRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

// ForgotPassword validates the submitted email address and sends a password
// reset link if an account associated with the email address exists.
// It returns a generic response to prevent account enumeration.
func ForgotPassword(r *web.Request) *web.Response {
	// Validate the incoming request.
	form, err := r.Validate[ForgotPasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	// Generate and send a password reset link to the submitted email address.
	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	// Return a generic response regardless of whether the email belongs to an account.
	return web.JSON(map[string]string{
		"message": "If that email has an account, we've sent it a reset link.",
	})
}

// ResetPasswordRequest defines the payload required to reset an account password.
type ResetPasswordRequest struct {
	Email    string `json:"email"`
	Token    string `json:"token"`
	Password string `json:"password"`
}

// Rules defines the validation rules for a password reset request.
// A valid email, reset token, and password of at least eight characters are required.
func (f *ResetPasswordRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

// ResetPassword validates the submitted credentials and reset token,
// then updates the account password if the reset request is valid.
func ResetPassword(r *web.Request) *web.Response {
	// Validate the incoming password reset request.
	form, err := r.Validate[ResetPasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	// Verify the reset token and update the user's password.
	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}

	// Return a success response after the password has been reset.
	return web.JSON(map[string]string{
		"message": "Your password has been reset.",
	})
}
