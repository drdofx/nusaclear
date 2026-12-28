package middleware

import (
	"crypto/subtle"
	"net/http"

	"banking-architecture/services"
	"go.laravel.com/web"
)

// RequireRailToken guards internal rail and beneficiary-bank endpoints with a
// constant-time Bearer token check.
func RequireRailToken(r *web.Request, next web.Next) *web.Response {
	token := services.From(r).Token
	if len(token) < 16 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
		return web.Abort(http.StatusUnauthorized)
	}
	return next(r)
}
