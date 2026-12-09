package auth

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// LoginForm defines the fields required to authenticate a user.
// It also supports an optional remember-me preference for persistent sessions.
type LoginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"` // Determines whether the session should be remembered.
}

// Rules defines the validation rules for the login form.
// A valid email address and password are required.
func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// ShowLogin renders the login page.
// It serves as the entry point for users who want to authenticate.
func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

// Login validates the submitted credentials and authenticates the user.
// On successful authentication, the user is redirected to the intended page
// or the notes listing page when no intended destination is available.
func Login(r *web.Request) *web.Response {
	// Validate the submitted login credentials.
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Verify the user's credentials and establish an authenticated session.
	// The remember preference determines whether the session should persist.
	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Fail(err)
	}

	// Redirect the authenticated user to their intended destination.
	// If no intended destination exists, redirect to the notes listing page.
	return auth.RedirectIntended("/notes")
}

// Logout terminates the authenticated user's session
// and redirects them to the login page.
func Logout(r *web.Request) *web.Response {
	// Invalidate the current authenticated session.
	auth.Logout(r)

	// Redirect the user to the login page.
	return web.Redirect("/login")
}
