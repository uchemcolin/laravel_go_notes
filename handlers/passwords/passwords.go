package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// ForgotPassword defines the input required to request a password reset link.
type ForgotPassword struct {
	Email string `json:"email"`
}

// Rules defines the validation rules for a password reset request.
// A valid email address is required.
func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

// ShowForgotPassword renders the forgot password page,
// allowing users to request a password reset link.
func ShowForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword")
}

// SendResetLink validates the submitted email address and sends a password
// reset link if an associated user account exists.
// A generic status message is flashed to prevent account enumeration.
func SendResetLink(r *web.Request) *web.Response {
	// Validate the submitted email address.
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	// Generate and send a password reset link to the submitted email address.
	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	// Flash a generic status message for Inertia to retrieve on the next request.
	// This avoids revealing whether an account exists for the submitted email.
	inertia.Flash(r, "status", "If that email has an account, we've sent it a reset link.")

	// Return the user to the previous page to display the status message.
	return web.Back()
}

// ResetPassword defines the input required to reset an account password.
// It includes the user's email address, reset token, and new password.
type ResetPassword struct {
	Email    string `json:"email"`
	Token    string `json:"token"`
	Password string `json:"password"`
}

// Rules defines the validation rules for resetting an account password.
// A valid email, reset token, and password of at least eight characters are required.
func (f *ResetPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

// ShowResetPassword renders the password reset page.
// It passes the reset token from the URL path and the email address
// from the query string to the frontend.
func ShowResetPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
	})
}

// ResetPasswordHandler validates the submitted reset details,
// verifies the password reset token, and updates the user's password.
// On success, it flashes a confirmation message and redirects to login.
func ResetPasswordHandler(r *web.Request) *web.Response {
	// Validate the submitted password reset details.
	form, err := r.Validate[ResetPassword]()
	if err != nil {
		return web.Fail(err)
	}

	// Verify the reset token and update the associated user's password.
	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}

	// Flash a success message for Inertia to retrieve on the next request.
	inertia.Flash(r, "status", "Your password has been reset.")

	// Redirect the user to the login page after a successful password reset.
	return web.Redirect("/login")
}
