# Phase 4 — Double-entry GL, reconciliation, and end-of-day close

Phase 4 adds a true double-entry general ledger, dynamic deposit accounts, operator access control, reconciliation against the rail settlement report, and a reproducible k6 load script.

## Chart of accounts and opening balances

Both Ada Bank and Bima Bank maintain `gl_accounts`, `journal_entries`, and immutable `journal_lines`. Every entry enforces `SUM(debits) == SUM(credits)` inside the posting transaction.

| GL code | Name | Type | Normal side |
| --- | --- | --- | --- |
| `1100` | `settlement_asset` | asset | debit |
| `2100` | `customer_deposit_liability` | liability | credit |
| `3100` | `opening_equity` | equity | credit |

Opening entries seeded idempotently via `db:seed` establish balanced Trial Balances from day zero:

| Bank | GL `1100` (settlement asset) | GL `2100` (deposit liability) | GL `3100` (opening equity) | Rail opening position |
| --- | ---: | ---: | ---: | ---: |
| Ada | 500,000 | 600,000 (`rani` 300k + `sari` 300k) | -100,000 | 500,000 |
| Bima | 200,000 | 0 (`dimas` 0 + `tono` 0) | 200,000 | 200,000 |

When a Rp100,000 transfer settles from Rani (Ada) to Dimas (Bima):

- **Ada:** Dr `2100` (`rani`) Rp100,000 / Cr `1100` Rp100,000 → `1100` = Rp400,000, `2100` = Rp500,000.
- **Bima:** Dr `1100` Rp100,000 / Cr `2100` (`dimas`) Rp100,000 → `1100` = Rp300,000, `2100` = Rp100,000.
- **Rail:** Ada closes at Rp400,000, Bima closes at Rp300,000.

## Dynamic accounts & limits

- Hardcoded account allowlists were removed; sender and beneficiary IDs are validated by format (`422`) and verified against the bank's `accounts` table inside the transaction (`409` if missing).
- `POST /accounts` creates an account with a balanced opening equity entry so `GL 2100` always equals `SUM(accounts.balance)`.
- `MAX_TRANSFER_AMOUNT_RP` configures the per-transfer limit (default `10000000`).

## Operator access control

Operational and ledger endpoints (`/operations/transfers/{id}`, `/accounts`, `/reconciliation/eod`) are guarded by `middleware.RequireOperatorToken`:

- When `APP_ENV=production`, `OPERATOR_TOKEN` must be set (≥16 chars) and sent as `Authorization: Bearer <token>`.
- In `local`/`testing`, the token is enforced whenever `OPERATOR_TOKEN` is configured; leaving it empty keeps local loopback browser exploration frictionless.

## Reconciliation and exception report

Each bank compares its books against the rail's `GET /reports/settlements` output by `settlement_reference`:

- **Trial balance check:** `SUM(all debits) == SUM(all credits)` across `journal_lines`.
- **Subledger rollup:** `GL 2100 == SUM(accounts.balance)` (open holds reported separately on Ada).
- **Settlement tie-out:** `GL 1100 == rail closing position` (showing opening, net movement, and closing).
- **Per-reference exception categories:**

| Category | Meaning | Owner | Action |
| --- | --- | --- | --- |
| `matched` | Bank journal and rail settlement agree | — | No action |
| `missing_at_bank` | Rail settled, bank has no journal | Bank (`ada` / `bima`) | Trigger posting recovery or manual posting review |
| `missing_at_rail` | Bank posted without matching rail settlement | `rail_and_<bank>` | Escalate critical ledger break |
| `amount_mismatch` | Both exist, amounts differ | `ops_and_<bank>` | Hold close and investigate before posting adjustment |

Run interactively via API (`GET /reconciliation/eod`) or as a batch job:

```sh
cd app
go run . banking:reconcile
go run . banking:reconcile --json
```

`banking:reconcile` exits non-zero whenever `clean` is `false`.

## Load testing with k6

With the stack running (`compose.stack.yaml`) and k6 installed:

```sh
k6 run load/transfer_load.js
```

After the load run, confirm zero unbalanced entries, zero duplicate postings, zero stuck holds, and clean EOD reconciliation on both Ada and Bima via `GET /reconciliation/eod` (with `Authorization: Bearer $OPERATOR_TOKEN`).

[Grand plan](GRAND-PLAN.md)
