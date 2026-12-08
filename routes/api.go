package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apiincidents"
	"app/handlers/apitokens"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(auth.Via(apitokens.User), middleware.ThrottlePerMinute(60)).Group(func(route *routing.Router) {
		route.Get("/incidents", apiincidents.Index)
		route.Post("/incidents", apiincidents.Store)
		route.Get("/incidents/{incident}", apiincidents.Show)
		route.Post("/incidents/{incident}/status", apiincidents.UpdateStatus)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
