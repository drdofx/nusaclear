package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"banking-architecture/banking"
	"banking-architecture/models"
	"banking-architecture/tests"
	"go.laravel.com/db"
	"go.laravel.com/queue"
)

func TestAdaValidationIdempotencyAndWorker(t *testing.T) {
	var lookups, submits atomic.Int32
	rail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+tests.TestToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/settlements/tx-001":
			if lookups.Add(1) == 1 {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			json.NewEncoder(w).Encode(models.Receipt{
				ID:          "tx-001",
				Reference:   "rail-tx-001",
				Amount:      100_000,
				Sender:      "rani",
				Beneficiary: "dimas",
			})
		case r.Method == http.MethodPost && r.URL.Path == "/settlements":
			submits.Add(1)
			json.NewEncoder(w).Encode(models.Receipt{
				ID:          "tx-001",
				Reference:   "rail-tx-001",
				Amount:      100_000,
				Sender:      "rani",
				Beneficiary: "dimas",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/settlements/tx-001/delivery":
			json.NewEncoder(w).Encode(map[string]int{"attempts": 1})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer rail.Close()

	bima := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/credits/tx-001" {
			json.NewEncoder(w).Encode(models.Receipt{
				ID:          "tx-001",
				Reference:   "rail-tx-001",
				Amount:      100_000,
				Sender:      "rani",
				Beneficiary: "dimas",
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer bima.Close()

	app := tests.New(t, "ada", map[string]string{
		"RAIL_URL": rail.URL,
		"BIMA_URL": bima.URL,
	})

	app.Get("/").AssertStatus(200)
	app.Get("/transfers/tx-001").AssertStatus(404)

	// Invalid ID format returns structured 422 validation errors.
	app.WithHeader("Idempotency-Key", "tx-bad").
		PostJSON("/transfers", map[string]any{"transfer_id": "bad id!", "amount_rp": 0, "sender": "bad sender!"}).
		AssertStatus(422).
		AssertInvalid("transfer_id", "amount_rp", "sender")

	// Non-existent dynamic sender returns 409 and leaves no row.
	app.WithHeader("Idempotency-Key", "tx-ghost").
		PostJSON("/transfers", map[string]any{"transfer_id": "tx-ghost", "amount_rp": 1000, "sender": "ghost"}).
		AssertStatus(409)
	app.Get("/transfers/tx-ghost").AssertStatus(404)

	// Mismatched Idempotency-Key returns 400.
	app.WithHeader("Idempotency-Key", "other-key").
		PostJSON("/transfers", map[string]any{"transfer_id": "tx-001", "amount_rp": 100_000}).
		AssertStatus(400)

	// Valid submission + idempotent replay + conflict.
	client := app.WithHeader("Idempotency-Key", "tx-001")
	client.PostJSON("/transfers", map[string]any{"transfer_id": "tx-001", "amount_rp": 100_000}).AssertStatus(202)
	client.PostJSON("/transfers", map[string]any{"transfer_id": "tx-001", "amount_rp": 100_000}).AssertStatus(202)
	client.PostJSON("/transfers", map[string]any{"transfer_id": "tx-001", "amount_rp": 100_000, "sender": "sari"}).AssertStatus(409)

	// Insufficient funds leaves zero transfer/hold rows.
	app.WithHeader("Idempotency-Key", "tx-too-big").
		PostJSON("/transfers", map[string]any{"transfer_id": "tx-too-big", "amount_rp": 250_000, "sender": "rani"}).
		AssertStatus(409)
	app.Get("/transfers/tx-too-big").AssertStatus(404)

	// Process queued job via Laravel queue worker.
	ctx := app.Context()
	worker, err := queue.From(ctx).Worker("database")
	if err != nil {
		t.Fatal(err)
	}
	job, err := worker.Reserve(ctx, []string{"default"})
	if err != nil || job == nil {
		t.Fatalf("reserve: %v, %v", job, err)
	}
	result, err := worker.Process(ctx, job)
	if err != nil || result.Outcome != queue.Succeeded || result.Name != "banking.settleTransfer" {
		t.Fatalf("process: %+v, %v", result, err)
	}

	app.Get("/transfers/tx-001").
		AssertStatus(200).
		AssertJSONPath("status", "debited").
		AssertJSONPath("settlement_reference", "rail-tx-001")

	app.Get("/operations/transfers/tx-001").
		AssertStatus(200).
		AssertJSONPath("ada.status", "debited").
		AssertJSONPath("rail.status", "settled").
		AssertJSONPath("bima.status", "credited")

	if submits.Load() != 1 {
		t.Fatalf("expected 1 rail submit, got %d", submits.Load())
	}
	balance, err := db.Table("accounts").WhereEq("id", "rani").Value[int64](ctx, "balance")
	if err != nil || balance != 200_000 {
		t.Fatalf("rani balance = %d, err = %v", balance, err)
	}
	// Verify double-entry GL lines balance for the transfer.
	debits, err := db.Table("journal_lines").WhereEq("entry_id", "ada-tx-001").WhereEq("side", "debit").Sum[int64](ctx, "amount")
	if err != nil || debits != 100_000 {
		t.Fatalf("ada-tx-001 debits = %d, err = %v", debits, err)
	}
	credits, err := db.Table("journal_lines").WhereEq("entry_id", "ada-tx-001").WhereEq("side", "credit").Sum[int64](ctx, "amount")
	if err != nil || credits != 100_000 {
		t.Fatalf("ada-tx-001 credits = %d, err = %v", credits, err)
	}
}

func TestAdaRejectionReleasesHold(t *testing.T) {
	rail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(models.Receipt{
			ID:          "tx-rej",
			Amount:      100_000,
			Sender:      "rani",
			Beneficiary: "dimas",
			Rejection:   banking.LiquidityRejection,
		})
	}))
	defer rail.Close()

	app := tests.New(t, "ada", map[string]string{"RAIL_URL": rail.URL})
	app.WithHeader("Idempotency-Key", "tx-rej").
		PostJSON("/transfers", map[string]any{"transfer_id": "tx-rej", "amount_rp": 100_000}).
		AssertStatus(202)

	ctx := app.Context()
	worker, err := queue.From(ctx).Worker("database")
	if err != nil {
		t.Fatal(err)
	}
	job, err := worker.Reserve(ctx, []string{"default"})
	if err != nil || job == nil {
		t.Fatalf("reserve: %v, %v", job, err)
	}
	if result, err := worker.Process(ctx, job); err != nil || result.Outcome != queue.Succeeded {
		t.Fatalf("process: %+v, %v", result, err)
	}

	app.Get("/transfers/tx-rej").
		AssertStatus(200).
		AssertJSONPath("status", "rejected").
		AssertJSONPath("rejection_reason", banking.LiquidityRejection)

	holds, err := db.Table("holds").Count(ctx)
	if err != nil || holds != 0 {
		t.Fatalf("holds = %d, err = %v", holds, err)
	}
	balance, err := db.Table("accounts").WhereEq("id", "rani").Value[int64](ctx, "balance")
	if err != nil || balance != 300_000 {
		t.Fatalf("rani balance = %d, err = %v", balance, err)
	}
}
