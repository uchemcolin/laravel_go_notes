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

func Web(route *routing.Router, cfg *config.Config) {
	// Public routes
	route.Get("/", welcome.Show)
	route.Get("/register", auth.Show)
	route.Post("/register", auth.Store)
	route.Get("/login", auth.ShowLogin).Name("login")
	route.Post("/login", auth.Login)
	route.Post("/logout", auth.Logout)

	// Guest-only routes (signed-in users get redirected away).
	route.Middleware(frameworkauth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/forgot-password", passwords.ShowForgotPassword)
		route.Post("/forgot-password", passwords.SendResetLink)
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPasswordHandler)
	})

	// Authenticated routes
	route.Middleware(frameworkauth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/notes", notes.Index)
		route.Post("/notes", notes.Store)
		route.Get("/notes/{note}", notes.Show)
		route.Get("/notes/{note}/edit", notes.ShowEdit)
		route.Put("/notes/{note}", notes.Update)
		route.Delete("/notes/{note}", notes.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
