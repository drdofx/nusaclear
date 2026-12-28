package routes

import (
	"banking-architecture/resources"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(role string) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, _ *config.Config) {
		if role == "ada" {
			route.Get("/", func(_ *web.Request) *web.Response {
				return web.HTML(resources.Transfers)
			})
		}
	}
}
