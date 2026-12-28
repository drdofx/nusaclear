package middleware

import (
	"time"

	"banking-architecture/services"
	"go.laravel.com/web"
)

// RecordMetrics observes HTTP request counts and durations per route template.
func RecordMetrics(r *web.Request, next web.Next) *web.Response {
	if r.URL.Path == "/metrics" {
		return next(r)
	}
	started := time.Now()
	res := next(r)
	status := 200
	if res != nil && res.Status != 0 {
		status = res.Status
	}
	route := r.Route().URI
	if route == "" {
		route = r.URL.Path
	}
	services.From(r).Metrics.ObserveHTTP(r.Method, route, status, time.Since(started).Seconds())
	return res
}
