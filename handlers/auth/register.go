// Package auth contains handlers for authentication-related routes.
package auth

import (
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

type RegisterForm struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *RegisterForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, hash.Password, rule.Min(8)),
	)
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Password: hashed,
	}

	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	// Queue the welcome email (sent by the queue worker).
	mail.To(&user).Queue(r, mails.Welcome{Name: user.Name})

	return web.Redirect("/login")
}
