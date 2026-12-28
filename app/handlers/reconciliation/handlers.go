package reconciliation

import (
	"net/http"

	"banking-architecture/services"
	"go.laravel.com/web"
)

func EOD(r *web.Request) *web.Response {
	svc := services.From(r)
	switch svc.Role {
	case "ada":
		report, err := svc.Ada.Reconcile(r)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(report).WithHeader("Cache-Control", "no-store")
	case "bima":
		report, err := svc.Bima.Reconcile(r)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(report).WithHeader("Cache-Control", "no-store")
	default:
		return web.Abort(http.StatusNotFound)
	}
}

func RailReport(r *web.Request) *web.Response {
	report, err := services.From(r).Rail.SettlementReport(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(report).WithHeader("Cache-Control", "no-store")
}
