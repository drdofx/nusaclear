# Step 3 — Observability stack (OTel, Tempo, Prometheus, Loki, Grafana)

NusaClear ships with an optional observability overlay that adds distributed tracing, Prometheus business metrics, alerting rules, Loki log storage, and a pre-provisioned Grafana dashboard.

## Architecture

- **Distributed traces:** `go.laravel.com` natively instruments HTTP requests, database queries, queue jobs, and outgoing `httpclient` calls. Custom domain spans (`banking.reserve`, `banking.settle`, `banking.credit`) enrich each transfer timeline. Spans flow via OTLP HTTP to **OpenTelemetry Collector** (`:4318`) and are stored in **Tempo** (`:3200`).
- **Metrics & alerts:** Each runtime exposes a dependency-free Prometheus text endpoint at `GET /metrics`:
  - HTTP counters & latency histograms keyed by cardinality-safe route templates (`r.Route().URI`).
  - Core-banking gauges: `nusaclear_transfers_by_status`, `nusaclear_open_holds`, `nusaclear_open_holds_amount_rp`, `nusaclear_subledger_total_rp`, `nusaclear_rail_position_rp`, `nusaclear_undelivered_settlements`, `nusaclear_queue_jobs_pending`, `nusaclear_queue_jobs_failed`.
  - **Prometheus** scrapes `ada-api:8161`, `rail-api:8162`, and `bima-api:8163` every 5s and evaluates alert rules in `observability/prometheus/alerts.yml`.
- **Logs:** **Loki** is provisioned as a datasource and OTLP log receiver (`otel-collector` → `http://loki:3100/otlp`). On Docker/Kubernetes deployments, attach Promtail/Alloy/Fluent Bit or configure an OTel log exporter to forward container stdout logs.
- **Dashboards:** **Grafana** (`http://127.0.0.1:3001`, default `admin`/`admin`) auto-provisions Prometheus, Tempo, Loki, and the **NusaClear — Core Banking Operations** dashboard.

## Run with the full stack

```sh
cd app
export APP_KEY="base64:$(openssl rand -base64 32)"
export RAIL_TOKEN="replace-with-local-dev-token-16chars+"
docker build -t localhost/nusaclear:local .
docker compose -f compose.stack.yaml -f compose.observability.yaml up -d
```

- **Ada API / UI:** `http://127.0.0.1:8161`
- **Grafana:** `http://127.0.0.1:3001` (`admin` / `admin` — override with `GRAFANA_ADMIN_USER` / `GRAFANA_ADMIN_PASSWORD`)
- **Prometheus:** `http://127.0.0.1:9090`
- **OTLP HTTP endpoint:** `http://127.0.0.1:4318`

Generate traffic with k6 (`k6 run load/transfer_load.js`), then inspect live RPS, p50/p95/p99 latency, rail liquidity movement, and end-to-end traces in Grafana → Explore → Tempo.

> Note: in production/Kubernetes, restrict `/metrics` to the internal cluster network or a dedicated monitoring port.
