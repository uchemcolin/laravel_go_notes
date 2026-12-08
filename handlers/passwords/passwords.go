package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ForgotPassword struct {
	Email string `json:"email"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

func ShowForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword")
}

func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	// Flash a status message for Inertia to read on the next request.
	inertia.Flash(r, "status", "If that email has an account, we've sent it a reset link.")

	return web.Back()
}

type ResetPassword struct {
	Email    string `json:"email"`
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (f *ResetPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

func ShowResetPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
	})
}

func ResetPasswordHandler(r *web.Request) *web.Response {
	form, err := r.Validate[ResetPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Your password has been reset.")
	return web.Redirect("/login")
}
