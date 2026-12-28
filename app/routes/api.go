package routes

import (
	"banking-architecture/handlers/credits"
	"banking-architecture/handlers/settlements"
	"banking-architecture/handlers/transfers"
	"banking-architecture/middleware"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(role string) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, _ *config.Config) {
		route = route.Limits(web.Limits{Body: 4096})
		switch role {
		case "ada":
			route.Post("/transfers", transfers.Store)
			route.Get("/transfers/{id}", transfers.Show)
			route.Get("/operations/transfers/{id}", transfers.Trace)
		case "rail":
			internal := route.Middleware(web.MiddlewareFunc(middleware.RequireRailToken))
			internal.Post("/settlements", settlements.Store)
			internal.Get("/settlements/{id}", settlements.Show)
			internal.Get("/settlements/{id}/delivery", settlements.Delivery)
		case "bima":
			internal := route.Middleware(web.MiddlewareFunc(middleware.RequireRailToken))
			internal.Post("/credits", credits.Store)
			internal.Get("/credits/{id}", credits.Show)
		}
	}
}
