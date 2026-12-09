// Package auth contains handlers for authentication-related routes,
// including user registration, login, and account management.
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

// RegisterForm defines the fields required to create a new user account.
type RegisterForm struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Rules defines the validation rules for user registration.
// It ensures the name is provided, the email is valid and unique,
// and the password meets the application's security requirements.
func (f *RegisterForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, hash.Password, rule.Min(8)),
	)
}

// Show renders the user registration page.
func Show(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register")
}

// Store validates the registration details, creates a new user account,
// queues a welcome email, and redirects the user to the login page.
func Store(r *web.Request) *web.Response {
	// Validate the submitted registration details.
	form, err := r.Validate[RegisterForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Hash the submitted password before storing it in the database.
	// This ensures that plain-text passwords are never persisted.
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	// Initialize the new user with the validated registration details.
	user := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Password: hashed,
	}

	// Persist the newly registered user in the database.
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	// Queue a welcome email for asynchronous delivery by the queue worker.
	mail.To(&user).Queue(r, mails.Welcome{Name: user.Name})

	// Redirect the newly registered user to the login page.
	return web.Redirect("/login")
}
