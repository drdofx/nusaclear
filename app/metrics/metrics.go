package metrics

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"banking-architecture/models"
	"go.laravel.com/db"
)

var durationBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5}

type reqKey struct {
	method string
	route  string
	status int
}

type durKey struct {
	method string
	route  string
}

type histogram struct {
	buckets []uint64
	count   uint64
	sum     float64
}

// Registry tracks cardinality-safe HTTP and domain metrics and renders them in
// Prometheus text exposition format with zero extra dependencies.
type Registry struct {
	role string

	mu        sync.Mutex
	requests  map[reqKey]uint64
	durations map[durKey]*histogram
}

func New(role string) *Registry {
	return &Registry{
		role:      role,
		requests:  make(map[reqKey]uint64),
		durations: make(map[durKey]*histogram),
	}
}

func (r *Registry) ObserveHTTP(method, route string, status int, seconds float64) {
	if route == "" {
		route = "unknown"
	}
	if status == 0 {
		status = 200
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests[reqKey{method: method, route: route, status: status}]++
	dk := durKey{method: method, route: route}
	h, ok := r.durations[dk]
	if !ok {
		h = &histogram{buckets: make([]uint64, len(durationBuckets))}
		r.durations[dk] = h
	}
	h.count++
	h.sum += seconds
	for i, bound := range durationBuckets {
		if seconds <= bound {
			h.buckets[i]++
		}
	}
}

func (r *Registry) Render(ctx context.Context) string {
	var b strings.Builder

	r.mu.Lock()
	reqKeys := make([]reqKey, 0, len(r.requests))
	for k := range r.requests {
		reqKeys = append(reqKeys, k)
	}
	sort.Slice(reqKeys, func(i, j int) bool {
		if reqKeys[i].method != reqKeys[j].method {
			return reqKeys[i].method < reqKeys[j].method
		}
		if reqKeys[i].route != reqKeys[j].route {
			return reqKeys[i].route < reqKeys[j].route
		}
		return reqKeys[i].status < reqKeys[j].status
	})
	b.WriteString("# HELP nusaclear_http_requests_total Total HTTP requests handled by NusaClear.\n")
	b.WriteString("# TYPE nusaclear_http_requests_total counter\n")
	for _, k := range reqKeys {
		fmt.Fprintf(&b, "nusaclear_http_requests_total{role=%q,method=%q,route=%q,status=%q} %d\n",
			r.role, k.method, k.route, fmt.Sprintf("%d", k.status), r.requests[k])
	}

	durKeys := make([]durKey, 0, len(r.durations))
	for k := range r.durations {
		durKeys = append(durKeys, k)
	}
	sort.Slice(durKeys, func(i, j int) bool {
		if durKeys[i].method != durKeys[j].method {
			return durKeys[i].method < durKeys[j].method
		}
		return durKeys[i].route < durKeys[j].route
	})
	b.WriteString("# HELP nusaclear_http_request_duration_seconds HTTP request latency in seconds.\n")
	b.WriteString("# TYPE nusaclear_http_request_duration_seconds histogram\n")
	for _, k := range durKeys {
		h := r.durations[k]
		for i, bound := range durationBuckets {
			fmt.Fprintf(&b, "nusaclear_http_request_duration_seconds_bucket{role=%q,method=%q,route=%q,le=%q} %d\n",
				r.role, k.method, k.route, formatBound(bound), h.buckets[i])
		}
		fmt.Fprintf(&b, "nusaclear_http_request_duration_seconds_bucket{role=%q,method=%q,route=%q,le=\"+Inf\"} %d\n",
			r.role, k.method, k.route, h.count)
		fmt.Fprintf(&b, "nusaclear_http_request_duration_seconds_sum{role=%q,method=%q,route=%q} %.6f\n",
			r.role, k.method, k.route, h.sum)
		fmt.Fprintf(&b, "nusaclear_http_request_duration_seconds_count{role=%q,method=%q,route=%q} %d\n",
			r.role, k.method, k.route, h.count)
	}
	r.mu.Unlock()

	r.renderDomainGauges(ctx, &b)
	return b.String()
}

func (r *Registry) renderDomainGauges(ctx context.Context, b *strings.Builder) {
	if jobsPending, err := db.Table("jobs").Count(ctx); err == nil {
		writeGauge(b, "nusaclear_queue_jobs_pending", "Pending jobs in the database queue.", r.role, int64(jobsPending))
	}
	if jobsFailed, err := db.Table("failed_jobs").Count(ctx); err == nil {
		writeGauge(b, "nusaclear_queue_jobs_failed", "Failed jobs awaiting operator attention.", r.role, int64(jobsFailed))
	}

	switch r.role {
	case "ada":
		for _, status := range []string{models.StatusPending, models.StatusDebited, models.StatusRejected} {
			if count, err := db.Table("transfers").WhereEq("status", status).Count(ctx); err == nil {
				if status == models.StatusPending {
					b.WriteString("# HELP nusaclear_transfers_by_status Current transfer count by status.\n")
					b.WriteString("# TYPE nusaclear_transfers_by_status gauge\n")
				}
				fmt.Fprintf(b, "nusaclear_transfers_by_status{role=%q,status=%q} %d\n", r.role, status, count)
			}
		}
		if holds, err := db.Table("holds").Count(ctx); err == nil {
			writeGauge(b, "nusaclear_open_holds", "Number of active funds reservations.", r.role, int64(holds))
		}
		if heldAmt, err := db.Table("holds").Sum[int64](ctx, "amount"); err == nil {
			writeGauge(b, "nusaclear_open_holds_amount_rp", "Total rupiah currently reserved in active holds.", r.role, heldAmt)
		}
		if subledger, err := db.Table("accounts").Sum[int64](ctx, "balance"); err == nil {
			writeGauge(b, "nusaclear_subledger_total_rp", "Total posted customer deposit balance in rupiah.", r.role, subledger)
		}
	case "rail":
		type posRow struct {
			Bank    string `db:"bank"`
			Balance int64  `db:"balance"`
		}
		if positions, err := db.Table("positions").OrderBy("bank").Get[posRow](ctx); err == nil {
			b.WriteString("# HELP nusaclear_rail_position_rp Prefunded participant position on the settlement rail.\n")
			b.WriteString("# TYPE nusaclear_rail_position_rp gauge\n")
			for _, p := range positions {
				fmt.Fprintf(b, "nusaclear_rail_position_rp{bank=%q} %d\n", p.Bank, p.Balance)
			}
		}
		if undelivered, err := db.Table("settlements").
			WhereRaw("NOT EXISTS (SELECT 1 FROM deliveries WHERE deliveries.reference = settlements.reference)").
			Count(ctx); err == nil {
			writeGauge(b, "nusaclear_undelivered_settlements", "Settled transfers awaiting beneficiary credit confirmation.", r.role, int64(undelivered))
		}
		if settledCount, err := db.Table("settlements").Count(ctx); err == nil {
			writeGauge(b, "nusaclear_settlements_total", "Total committed rail settlements.", r.role, int64(settledCount))
		}
	case "bima":
		if journals, err := db.Table("journals").Count(ctx); err == nil {
			writeGauge(b, "nusaclear_journals_total", "Total posted inbound credit journals.", r.role, int64(journals))
		}
		if subledger, err := db.Table("accounts").Sum[int64](ctx, "balance"); err == nil {
			writeGauge(b, "nusaclear_subledger_total_rp", "Total posted customer deposit balance in rupiah.", r.role, subledger)
		}
	}
}

func writeGauge(b *strings.Builder, name, help, role string, value int64) {
	fmt.Fprintf(b, "# HELP %s %s\n", name, help)
	fmt.Fprintf(b, "# TYPE %s gauge\n", name)
	fmt.Fprintf(b, "%s{role=%q} %d\n", name, role, value)
}

func formatBound(v float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", v), "0"), ".")
}
