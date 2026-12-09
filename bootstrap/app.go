package bootstrap

import (
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"

	// "go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

// Options configures the application by registering its routes, middleware,
// database drivers, migrations, seeders, views, commands, jobs,
// event listeners, and application services.
func Options() laravel.Options {
	return laravel.Options{
		// Register application routes for web requests, API endpoints,
		// and broadcasting channels. The health check endpoint is exposed at /up.
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},

		// Register application middleware.
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Enable session-based authentication for web requests.
			m.Web.Append(auth.Session[models.User]{})

			// Configure Inertia middleware to share frontend properties
			// and render the appropriate application error page.
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})

			// Configure Cross-Origin Resource Sharing (CORS) for API routes.
			// Allowed origins are loaded from the CORS_ALLOWED_ORIGINS environment variable.
			// Multiple origins should be separated by commas.
			m.Global.Append(middleware.HandleCORS{
				Paths:          []string{"api/*"},
				AllowedOrigins: corsAllowedOrigins(),
				AllowedMethods: []string{
					"GET",
					"POST",
					"PUT",
					"PATCH",
					"DELETE",
					"OPTIONS",
				},
				AllowedHeaders: []string{
					"Authorization",
					"Content-Type",
					"Accept",
				},
			})
		},

		// Register frontend view templates and rendering resources.
		Views: resources.Views,

		// Configure the database driver used by the application.
		// SQLite is currently enabled, with PostgreSQL available as an alternative.
		// Drivers: []db.Driver{postgres.Driver},
		Drivers: []db.Driver{sqlite.Driver},

		// Register database migrations, schema definitions, and seeders.
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		// Register application console commands and scheduled tasks.
		Commands: commands.All,
		Schedule: commands.Schedule,

		// Register event listeners and background jobs.
		Listeners: listeners.All,
		Jobs:      jobs.All,

		// Register application services and their dependencies.
		Services: laravel.BuildServices(services.New),
	}
}

// corsAllowedOrigins retrieves and parses the allowed CORS origins
// from the environment. It falls back to localhost when no value is configured.
func corsAllowedOrigins() []string {
	origins := os.Getenv("CORS_ALLOWED_ORIGINS")

	if origins == "" {
		origins = "http://localhost:3000"
	}

	var allowed []string

	for _, origin := range strings.Split(origins, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			allowed = append(allowed, origin)
		}
	}

	return allowed
}

// share defines the properties that are globally available
// to the frontend through Inertia on every web request.
func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		// Application name from the application configuration.
		"name": config.From(r).App.Name,

		// Current session status, typically used for flash messages.
		"status": r.Session().Get("status"),
	}, nil
}
