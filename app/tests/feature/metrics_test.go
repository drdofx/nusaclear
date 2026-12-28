package feature_test

import (
	"strings"
	"testing"

	"banking-architecture/tests"
)

func TestMetricsEndpointsExposePrometheusFormat(t *testing.T) {
	ada := tests.New(t, "ada", nil)
	ada.Get("/accounts").AssertStatus(200)
	adaBody := ada.Get("/metrics").AssertStatus(200).Body
	for _, want := range []string{
		"nusaclear_http_requests_total",
		"nusaclear_http_request_duration_seconds_bucket",
		"nusaclear_open_holds",
		"nusaclear_subledger_total_rp",
		"nusaclear_queue_jobs_pending",
	} {
		if !strings.Contains(adaBody, want) {
			t.Fatalf("ada /metrics missing %q:\n%s", want, adaBody)
		}
	}

	rail := tests.New(t, "rail", nil)
	railBody := rail.Get("/metrics").AssertStatus(200).Body
	for _, want := range []string{
		"nusaclear_rail_position_rp{bank=\"Ada\"} 500000",
		"nusaclear_rail_position_rp{bank=\"Bima\"} 200000",
		"nusaclear_undelivered_settlements",
	} {
		if !strings.Contains(railBody, want) {
			t.Fatalf("rail /metrics missing %q:\n%s", want, railBody)
		}
	}
}
