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

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/v1/tokens", api.IssueToken).
		Middleware(middleware.ThrottlePerMinute(5))

	route.Post("/v1/forgot-password", api.ForgotPassword).
		Middleware(middleware.ThrottlePerMinute(5))

	route.Post("/v1/reset-password", api.ResetPassword).Middleware(middleware.ThrottlePerMinute(5))

	route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
		route.Get("/v1/notes", apiv1.Index)
		route.Post("/v1/notes", apiv1.Store)
		route.Get("/v1/notes/{note}", apiv1.Show)
		route.Put("/v1/notes/{note}", apiv1.Update)
		route.Delete("/v1/notes/{note}", apiv1.Destroy)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
