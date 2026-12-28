package routes

import (
	"banking-architecture/handlers/accounts"
	"banking-architecture/handlers/credits"
	"banking-architecture/handlers/metrics"
	"banking-architecture/handlers/reconciliation"
	"banking-architecture/handlers/settlements"
	"banking-architecture/handlers/transfers"
	"banking-architecture/middleware"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(role string) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, _ *config.Config) {
		route = route.Limits(web.Limits{Body: 4096}).Middleware(web.MiddlewareFunc(middleware.RecordMetrics))
		route.Get("/metrics", metrics.Show)
		switch role {
		case "ada":
			route.Post("/transfers", transfers.Store)
			route.Get("/transfers/{id}", transfers.Show)

			ops := route.Middleware(web.MiddlewareFunc(middleware.RequireOperatorToken))
			ops.Get("/operations/transfers/{id}", transfers.Trace)
			ops.Get("/accounts", accounts.Index)
			ops.Post("/accounts", accounts.Store)
			ops.Get("/reconciliation/eod", reconciliation.EOD)
		case "rail":
			internal := route.Middleware(web.MiddlewareFunc(middleware.RequireRailToken))
			internal.Post("/settlements", settlements.Store)
			internal.Get("/settlements/{id}", settlements.Show)
			internal.Get("/settlements/{id}/delivery", settlements.Delivery)
			internal.Get("/reports/settlements", reconciliation.RailReport)
		case "bima":
			internal := route.Middleware(web.MiddlewareFunc(middleware.RequireRailToken))
			internal.Post("/credits", credits.Store)
			internal.Get("/credits/{id}", credits.Show)

			ops := route.Middleware(web.MiddlewareFunc(middleware.RequireOperatorToken))
			ops.Get("/accounts", accounts.Index)
			ops.Post("/accounts", accounts.Store)
			ops.Get("/reconciliation/eod", reconciliation.EOD)
		}
	}
}
