# NusaClear

[![CI](https://github.com/drdofx/nusaclear/actions/workflows/ci.yml/badge.svg)](https://github.com/drdofx/nusaclear/actions/workflows/ci.yml)

An interbank transfer and core banking simulator built with **Go**, **Laravel Go** (`go.laravel.com`), and **PostgreSQL 17**. It models two independent banks (**Ada Bank**, **Bima Bank**) and a gross-settlement **rail** communicating over HTTP with isolated databases, durable database-backed queues, idempotency, and crash-safe recovery.

[Grand plan](docs/GRAND-PLAN.md) · [Transfer worksheet](docs/01-transfer-basics.md) · [State model](docs/02-transfer-state-model.md) · [Phase 3 simulator](docs/03-interbank-simulator.md) · [Phase 4 reconciliation & EOD](docs/04-reconciliation-and-eod.md) · [Observability](docs/05-observability.md) · [Platform & infra](docs/06-platform-and-infra.md)

## Quick start — standalone SQLite demo

Run the accounting invariants without PostgreSQL or `.env`:

```sh
cd app
go run . banking:demo normal
go run . banking:demo lost-response
go test -race ./...
```

Both scenarios transfer Rp100,000 from Rani at Ada Bank to Dimas at Bima Bank across three disposable SQLite databases initialized with the framework migrations and seeders. The lost-response scenario lets Bima credit Dimas while Ada still holds Rani's funds, reopens the three databases, recovers via lookup using the original reference, posts Ada's debit, and replays every step to verify zero duplicate postings and zero remaining holds.

## Run the full containerized stack

Build the distroless multi-stage image and run all three roles (HTTP APIs, concurrent queue workers, schedulers, migrations, seeders, and PostgreSQL 17):

```sh
cd app
export APP_KEY="base64:$(openssl rand -base64 32)"
export RAIL_TOKEN="replace-with-local-dev-token-16chars+"
docker build -t localhost/nusaclear:local .
docker compose -f compose.stack.yaml up -d
```

Only `ada-api` is exposed on `http://127.0.0.1:8161`; `rail-api`, `bima-api`, and `postgres` stay on the internal Compose network. Stop and clean up with `docker compose -f compose.stack.yaml down -v`.

## Run locally with Go + PostgreSQL

`app/` follows the [Laravel Go directory structure](https://laravel.com/go/docs/main/structure):

- `bootstrap/` — HTTP, middleware, queues, scheduled tasks, commands, migrations, seeders, and DI wiring.
- `models/` — domain structs (`Account`, `Transfer`, `Hold`, `Journal`, `Position`, `Settlement`, `Instruction`, `Receipt`, `Trace`).
- `banking/` — owner engines (`AdaEngine`, `RailEngine`, `BimaEngine`), reusable `PeerClient` (`go.laravel.com/httpclient`), validation helpers, and SQLite demo runner.
- `services/` — thin DI container (`Services`, `New`, `From`) attached via `laravel.BuildServices`.
- `middleware/` — constant-time Bearer token auth for internal rail/Bima endpoints.
- `routes/web.go` & `routes/api.go` — browser UI (`APP_KEY` required) and stateless JSON APIs.
- `handlers/<domain>/` — validated HTTP handlers (`422` field errors via `validation.Rules`) and job dispatch.
- `jobs/` — durable Laravel queue jobs (`banking.settleTransfer`, `banking.deliverCredit`) with retries and backoff.
- `commands/` — `banking:recover` (scheduled every minute) and `banking:demo`.
- `database/migrations/` & `database/seeders/` — portable `schema.Create` + `queue.CreateTables` migrations and idempotent seeders.
- `tests/feature/` — `laraveltest` feature tests (`RefreshDatabase` + `SeedOnce`).

```sh
cd app
cp .env.example .env
go run . key:generate
docker compose up -d postgres
```

> If you have an older PostgreSQL volume from the pre-refactor schema, reset it once with `docker compose down -v && docker compose up -d postgres`.

Start each role in its own terminal from `app/`:

```sh
# Bima
BANKING_ROLE=bima APP_URL=http://127.0.0.1:8163 \
  DATABASE_URL='postgres://bima:bima_dev@127.0.0.1:55441/bima?sslmode=disable' \
  sh -c 'go run . migrate && go run . db:seed && go run . serve --port 8163'

# Rail API + worker
BANKING_ROLE=rail APP_URL=http://127.0.0.1:8162 \
  DATABASE_URL='postgres://rail:rail_dev@127.0.0.1:55441/rail?sslmode=disable' \
  sh -c 'go run . migrate && go run . db:seed && go run . serve --port 8162'
BANKING_ROLE=rail DATABASE_URL='postgres://rail:rail_dev@127.0.0.1:55441/rail?sslmode=disable' \
  go run . queue:work --concurrency 4 --sleep 1

# Ada API + worker (reads role and DATABASE_URL from .env)
go run . migrate && go run . db:seed && go run . serve --port 8161
go run . queue:work --concurrency 4 --sleep 1
```

Open `http://127.0.0.1:8161/` to submit transfers (Rani/Sari → Dimas/Tono) and inspect the operator trace.

```sh
curl -fsS http://127.0.0.1:8161/transfers \
  -H 'Content-Type: application/json' -H 'Idempotency-Key: transfer-001' \
  --data '{"transfer_id":"transfer-001","amount_rp":100000}'
curl -fsS http://127.0.0.1:8161/transfers/transfer-001
curl -fsS http://127.0.0.1:8161/operations/transfers/transfer-001
```

To simulate a real HTTP disconnect after settlement commit, restart the rail with `DROP_RAIL_RESPONSE=1` and submit a fresh transfer ID. Ada recovers via lookup on retry, and the rail delivers Bima's credit independently.

## Verification

With Go, Python 3, and Docker or Podman available:

```sh
cd app
go vet ./...
go test -race ./...
python3 scripts/verify_phase3.py
```

[GitHub Actions CI](.github/workflows/ci.yml) runs formatting checks, `go vet`, `go test -race`, standalone SQLite demos, the disposable PostgreSQL 17 E2E suite, and the container image build on every push and pull request.

## Reconciliation, dynamic accounts & load testing

- **Double-entry GL:** `gl_accounts`, `journal_entries`, and immutable `journal_lines` enforce `SUM(debits) == SUM(credits)` inside every posting transaction.
- **Dynamic accounts:** `GET /accounts` and `POST /accounts` (creates a balanced opening equity entry).
- **Operator auth:** `/operations/*`, `/accounts`, and `/reconciliation/eod` require `OPERATOR_TOKEN` in production (or whenever configured).
- **EOD reconciliation:** `GET /reconciliation/eod` or `go run . banking:reconcile [--json]` (exits non-zero on exceptions or unbalanced books).
- **Load testing:** `k6 run load/transfer_load.js` against the running stack. See [Phase 4 docs](docs/04-reconciliation-and-eod.md).

## Operations dashboard (`web/`)

A Next.js App Router dashboard (`web/`) provides live overview metrics, transfer submission with dynamic accounts, operator trace timelines, EOD GL reconciliation & exception workbench, and account creation. All privileged API calls go through server-side BFF route handlers (`web/src/app/api/*`) so `OPERATOR_TOKEN` is never exposed to the browser.

```sh
# With the stack running:
cd app
docker compose -f compose.stack.yaml -f compose.dashboard.yaml up -d --build dashboard
# Open http://127.0.0.1:3000

# Or local dev server:
cd web
cp .env.example .env.local
npm install && npm run dev
```

## Roadmap

- [x] **Phase 1–3:** Transfer model, Laravel Go refactor, PostgreSQL multi-process runtime, durable queues, recovery, and operator trace UI.
- [x] **Repo & CI Foundation:** MIT license, distroless `Dockerfile`, full `compose.stack.yaml`, GitHub Actions CI.
- [x] **Hardening & Phase 4:** Double-entry journal lines (`journal_entries` + `journal_lines`), GL control accounts, dynamic accounts, operator auth, reconciliation & EOD close, k6 load test script.
- [x] **Observability:** `/metrics` Prometheus exposition + OTel domain spans, OTel Collector + Tempo + Prometheus (+ alerts) + Loki + auto-provisioned Grafana dashboard via `compose.observability.yaml`.
- [x] **Dashboard (`web/`):** Next.js App Router + TypeScript + Tailwind + TanStack Query operations console, server-side BFF proxy, trace timeline, and reconciliation workbench.
- [x] **Platform / Infra (`infra/`):** Kubernetes (Kustomize base + local/production overlays, `banking:setup` initContainers, EOD CronJobs, NetworkPolicies, PDBs), Terraform module, and Ansible host hardening playbook. See [Platform & infra docs](docs/06-platform-and-infra.md).

## License

[MIT](LICENSE)
