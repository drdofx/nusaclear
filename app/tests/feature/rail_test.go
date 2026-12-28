package feature_test

import (
	"testing"

	"banking-architecture/banking"
	"banking-architecture/tests"
	"go.laravel.com/db"
)

func TestRailSettlementAuthIdempotencyAndLiquidityRejection(t *testing.T) {
	app := tests.New(t, "rail", nil)

	app.PostJSON("/settlements", map[string]any{"transfer_id": "tx-1", "amount_rp": 100_000}).AssertStatus(401)

	client := app.WithHeader("Authorization", "Bearer "+tests.TestToken)
	client.Get("/settlements/tx-1").AssertStatus(404)
	client.PostJSON("/settlements", map[string]any{"transfer_id": "tx-1", "amount_rp": 100_000}).
		AssertStatus(200).
		AssertJSONPath("settlement_reference", "rail-tx-1")
	client.PostJSON("/settlements", map[string]any{"transfer_id": "tx-1", "amount_rp": 100_000}).
		AssertStatus(200).
		AssertJSONPath("settlement_reference", "rail-tx-1")
	client.PostJSON("/settlements", map[string]any{"transfer_id": "tx-1", "amount_rp": 50_000}).
		AssertStatus(409)

	ctx := app.Context()
	if _, err := db.Table("positions").WhereEq("bank", "Ada").Update(ctx, db.Values{"balance": int64(50_000)}); err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/settlements", map[string]any{"transfer_id": "tx-rej", "amount_rp": 100_000}).
		AssertStatus(200).
		AssertJSONPath("rejection_reason", banking.LiquidityRejection)

	adaPos, err := db.Table("positions").WhereEq("bank", "Ada").Value[int64](ctx, "balance")
	if err != nil || adaPos != 50_000 {
		t.Fatalf("Ada position = %d, err = %v", adaPos, err)
	}
	bimaPos, err := db.Table("positions").WhereEq("bank", "Bima").Value[int64](ctx, "balance")
	if err != nil || bimaPos != 300_000 {
		t.Fatalf("Bima position = %d, err = %v", bimaPos, err)
	}
}
