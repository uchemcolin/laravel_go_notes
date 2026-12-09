package api

import (
	"app/models"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

func (f *ForgotPasswordRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

func ForgotPassword(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"message": "If that email has an account, we've sent it a reset link."})
}

type ResetPasswordRequest struct {
	Email    string `json:"email"`
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (f *ResetPasswordRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[ResetPasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"message": "Your password has been reset."})
}
