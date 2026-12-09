package routes

import (
	"net/http"

	frameworkauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/auth"
	"app/handlers/notes"
	"app/handlers/passwords"
	"app/handlers/welcome"
)

// Web registers the application's web routes, including public pages,
// authentication, password management, and protected note management pages.
func Web(route *routing.Router, cfg *config.Config) {
	// Register routes that are publicly accessible without authentication.
	route.Get("/", welcome.Show)
	route.Get("/register", auth.Show)
	route.Post("/register", auth.Store)
	route.Get("/login", auth.ShowLogin).Name("login")
	route.Post("/login", auth.Login)
	route.Post("/logout", auth.Logout)

	// Register guest-only routes.
	// Authenticated users are redirected away from these pages.
	// These routes handle forgotten passwords and password reset requests.
	route.Middleware(frameworkauth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		// Display the forgot password form.
		route.Get("/forgot-password", passwords.ShowForgotPassword)

		// Process the submitted email and send a password reset link.
		route.Post("/forgot-password", passwords.SendResetLink)

		// Display the password reset form using the token from the URL.
		// Assign a route name for generating password reset URLs.
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")

		// Validate the reset token and update the user's password.
		route.Post("/reset-password", passwords.ResetPasswordHandler)
	})

	// Register routes that require an authenticated user session.
	// Unauthenticated users are redirected to the login page.
	route.Middleware(frameworkauth.Authenticate{}).Group(func(route *routing.Router) {
		// Display the authenticated user's notes.
		route.Get("/notes", notes.Index)

		// Create a new note.
		route.Post("/notes", notes.Store)

		// Display an individual note.
		route.Get("/notes/{note}", notes.Show)

		// Display the edit form for an existing note.
		route.Get("/notes/{note}/edit", notes.ShowEdit)

		// Update an existing note.
		route.Put("/notes/{note}", notes.Update)

		// Delete an existing note.
		route.Delete("/notes/{note}", notes.Destroy)
	})

	// Handle requests that do not match any registered route.
	// Return a 404 Not Found response.
	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
