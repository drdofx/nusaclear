# Phase 3 — Interbank transfer simulator

Phase 3 puts the [transfer state model](02-transfer-state-model.md) behind a Laravel Go HTTP API, durable database queue workers, and a small browser UI. Ada, the rail, and Bima run as separate Laravel Go processes with their own PostgreSQL databases and credentials. The synthetic accounts are Rani and Sari at Ada and Dimas and Tono at Bima.

| Owner | Durable records | Runtime responsibility |
| --- | --- | --- |
| Ada | `accounts`, `transfers` (with `attempts` and `recover_after`), `holds`, `journals`, `rejections`, queue tables | Atomically claim transfer ID via PK insert, reserve funds per sender account (no global cross-account lock), dispatch `banking.settleTransfer`, look up or submit to rail, then post debit or release hold. |
| Rail | `positions`, `settlements` (with `attempts` and `recover_after`), `deliveries`, `rejections`, queue tables | Settle or reject once, then dispatch `banking.deliverCredit` to retry notification of settled transfers to Bima. |
| Bima | `accounts`, `journals`, queue tables | Credit the beneficiary once when it receives a verified settlement receipt. |

## Architecture highlights (Laravel Go refactor)

- **Clean framework layout:** `bootstrap/`, `models/`, `banking/`, `services/`, `middleware/`, `routes/web.go` & `routes/api.go`, `handlers/<domain>/`, `jobs/`, `commands/`, `database/migrations/`, `database/seeders/`, and `tests/feature/`.
- **Context-bound DB & transactions:** Database connections stay on `context.Context` via `db.Table` / `db.Transaction` (no raw `*sql.DB` pool extraction).
- **Schema migrations & idempotent seeders:** `schema.Create` + `queue.CreateTables` define portable PostgreSQL/SQLite tables; `db:seed` populates accounts and participant positions idempotently.
- **Validated HTTP handlers:** Input structs implement `validation.Rules` (`422` field errors), separate from `Idempotency-Key` checks (`400`) and conflicts/insufficient funds (`409`).
- **Reusable peer HTTP client:** `banking.PeerClient` wraps `go.laravel.com/httpclient` so bank-to-rail and rail-to-bank calls get consistent timeouts and OpenTelemetry propagation.
- **Durable queue workers & recovery sweep:** Laravel's `queue:work --concurrency 4 --sleep 1` replaces the old single-row `LIMIT 1` polling loop, eliminating head-of-line blocking and adding retries with backoff. `banking:recover` (scheduled every minute) catches any transfer or settlement left pending across crashes.

## Try it

Follow the [run guide](../README.md#run-the-laravel-go-app), then open `http://127.0.0.1:8161/`. Use **Send money** to choose both accounts and submit a transfer. Use **Operator trace** to look up its reference and refresh the observed state of each owner.

| Route | Result |
| --- | --- |
| `GET /` | Browser UI served from `routes/web.go`. |
| `POST /transfers` | Validate input (`422`), reserve funds, and dispatch `banking.settleTransfer`. `Idempotency-Key` must match `transfer_id`. |
| `GET /transfers/{id}` | Read Ada's local status, attempts, and settlement reference or rejection reason. |
| `GET /operations/transfers/{id}` | Read Ada's status alongside rail and Bima observations, attempts, and journal references. |

## Verified scenarios

| Scenario | Expected result |
| --- | --- |
| Validation errors | Invalid ID, amount, sender, or receipt returns structured `422` errors. |
| Normal transfer | One rail movement, one sender debit, one beneficiary credit, and zero remaining holds. |
| Concurrent replay | Two submissions with identical input return `202`. Reusing the ID with changed input returns `409`. Insufficient funds returns `409` with zero lingering transfer/hold rows. |
| Rail commits and the response is lost | Ada stays `pending` and retains the hold. After worker restart, lookup by the original ID recovers settlement and posts the debit. |
| Bima cannot receive the credit yet | Rail queue job retries delivery with backoff. A duplicate receipt adds zero extra credits. |
| Rail liquidity is insufficient | Rail records a definitive rejection. Ada releases the hold. Both banks post zero new journals and the rail moves zero funds. |

Run the [Phase 3 verification commands](../README.md#verify-phase-3) for `go vet`, `go test -race` (`laraveltest` feature tests + SQLite demo), and the disposable PostgreSQL 17 integration check.

[Grand plan](GRAND-PLAN.md)
