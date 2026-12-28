package feature_test

import (
	"testing"

	"banking-architecture/tests"
	"go.laravel.com/db"
)

func TestBimaCreditAuthValidationAndIdempotency(t *testing.T) {
	app := tests.New(t, "bima", nil)

	app.PostJSON("/credits", map[string]any{"transfer_id": "tx-1"}).AssertStatus(401)

	client := app.WithHeader("Authorization", "Bearer "+tests.TestToken)
	client.Get("/credits/tx-1").AssertStatus(404)
	client.PostJSON("/credits", map[string]any{
		"transfer_id":          "tx-1",
		"settlement_reference": "wrong-ref",
		"amount_rp":            100_000,
		"sender":               "rani",
		"beneficiary":          "dimas",
	}).AssertStatus(422)

	receipt := map[string]any{
		"transfer_id":          "tx-1",
		"settlement_reference": "rail-tx-1",
		"amount_rp":            100_000,
		"sender":               "rani",
		"beneficiary":          "dimas",
	}
	client.PostJSON("/credits", receipt).AssertStatus(204)
	client.PostJSON("/credits", receipt).AssertStatus(204)
	client.Get("/credits/tx-1").AssertStatus(200).AssertJSONPath("settlement_reference", "rail-tx-1")

	ctx := app.Context()
	balance, err := db.Table("accounts").WhereEq("id", "dimas").Value[int64](ctx, "balance")
	if err != nil || balance != 100_000 {
		t.Fatalf("dimas balance = %d, err = %v", balance, err)
	}
	journals, err := db.Table("journals").Count(ctx)
	if err != nil || journals != 1 {
		t.Fatalf("journals = %d, err = %v", journals, err)
	}
}
