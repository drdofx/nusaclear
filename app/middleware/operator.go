package middleware

import (
	"crypto/subtle"
	"net/http"

	"banking-architecture/services"
	"go.laravel.com/web"
)

// RequireOperatorToken protects operational, ledger, and reconciliation routes.
// In production, OPERATOR_TOKEN must always be set (>=16 chars). In local/testing
// modes, access is enforced whenever OPERATOR_TOKEN is configured.
func RequireOperatorToken(r *web.Request, next web.Next) *web.Response {
	svc := services.From(r)
	if svc.OperatorToken == "" && svc.AppEnv != "production" {
		return next(r)
	}
	if len(svc.OperatorToken) < 16 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+svc.OperatorToken)) != 1 {
		return web.Abort(http.StatusUnauthorized)
	}
	return next(r)
}
