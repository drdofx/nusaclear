package metrics

import (
	"banking-architecture/services"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	body := services.From(r).Metrics.Render(r)
	return web.Text(body).
		WithHeader("Content-Type", "text/plain; version=0.0.4; charset=utf-8").
		WithHeader("Cache-Control", "no-store")
}
