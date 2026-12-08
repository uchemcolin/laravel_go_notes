package auth

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// LoginForm defines the login input fields.
// Rules are similar to RegisterForm but only check presence.
type LoginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"` // optional, for "remember me"
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// ShowLogin renders the login page (GET /login).
func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

// Login handles form submission (POST /login).
func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Attempt verifies email/password and logs the user into the session.
	// If credentials are wrong, it returns a validation error on "email".
	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Fail(err)
	}

	// Redirect to intended page (or /notes after we build it)
	//return auth.RedirectIntended("/")

	// Redirect to notes list after successful login
	return auth.RedirectIntended("/notes")
}

// Logout logs the user out and redirects to the login page.
func Logout(r *web.Request) *web.Response {
	auth.Logout(r)
	return web.Redirect("/login")
}
