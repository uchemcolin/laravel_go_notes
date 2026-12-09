package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/api/apitokens"
	apiv1 "app/handlers/api/v1"
)

// API registers the application's API routes, including authentication,
// password management, and protected note management endpoints.
func API(route *routing.Router, cfg *config.Config) {
	// Register a public endpoint for retrieving application version information.
	route.Get("/version", version)

	// Register the API token issuance endpoint.
	// Limit requests to five attempts per minute to reduce authentication abuse.
	route.Post("/v1/tokens", api.IssueToken).
		Middleware(middleware.ThrottlePerMinute(5))

	// Register the forgot password endpoint.
	// Rate limiting helps prevent automated password reset requests.
	route.Post("/v1/forgot-password", api.ForgotPassword).
		Middleware(middleware.ThrottlePerMinute(5))

	// Register the password reset endpoint.
	// Limit requests to five attempts per minute to reduce token guessing attempts.
	route.Post("/v1/reset-password", api.ResetPassword).
		Middleware(middleware.ThrottlePerMinute(5))

	// Group routes that require personal access token authentication.
	// Requests must be authenticated through the configured API token guard.
	route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
		// Retrieve the authenticated user's notes.
		route.Get("/v1/notes", apiv1.Index)

		// Create a new note for the authenticated user.
		route.Post("/v1/notes", apiv1.Store)

		// Retrieve a specific note belonging to the authenticated user.
		route.Get("/v1/notes/{note}", apiv1.Show)

		// Update an existing note belonging to the authenticated user.
		route.Put("/v1/notes/{note}", apiv1.Update)

		// Delete a specific note belonging to the authenticated user.
		route.Delete("/v1/notes/{note}", apiv1.Destroy)
	})
}

// version returns the current Laravel Go framework version as JSON.
func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"laravel": laravel.Version,
	})
}
