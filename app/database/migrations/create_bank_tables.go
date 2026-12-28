package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdaTables(ctx context.Context) error {
	if err := createAccountAndJournalTables(ctx); err != nil {
		return err
	}
	if err := schema.Create(ctx, "transfers", func(table *schema.Blueprint) {
		table.Text("id").Primary()
		table.BigInteger("amount")
		table.Text("sender")
		table.Text("beneficiary")
		table.Text("status").Default("pending")
		table.Text("rail_reference").Default("")
		table.Text("rejection_reason").Default("")
		table.Integer("attempts").Default(0)
		table.Timestamp("recover_after").Nullable()
		table.Check("transfers_amount_positive", "amount > 0")
		table.Check("transfers_status_check", "status IN ('pending','debited','rejected')")
		table.Check("transfers_attempts_non_negative", "attempts >= 0")
		table.Index("status", "recover_after", "id")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "holds", func(table *schema.Blueprint) {
		table.Text("transfer_id").Primary()
		table.BigInteger("amount")
		table.Text("sender")
		table.Text("beneficiary")
		table.Check("holds_amount_positive", "amount > 0")
		table.Foreign("transfer_id").References("transfers", "id")
		table.Index("sender")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "rejections", func(table *schema.Blueprint) {
		table.Text("transfer_id").Primary()
		table.BigInteger("amount")
		table.Text("sender")
		table.Text("beneficiary")
		table.Text("reason")
		table.Check("rejections_amount_positive", "amount > 0")
		table.Check("rejections_reason_check", "reason = 'insufficient_rail_liquidity'")
		table.Foreign("transfer_id").References("transfers", "id")
	})
}

func createBimaTables(ctx context.Context) error {
	return createAccountAndJournalTables(ctx)
}

func createAccountAndJournalTables(ctx context.Context) error {
	if err := schema.Create(ctx, "accounts", func(table *schema.Blueprint) {
		table.Text("id").Primary()
		table.BigInteger("balance")
		table.Check("accounts_balance_non_negative", "balance >= 0")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "journals", func(table *schema.Blueprint) {
		table.Text("transfer_id").Primary()
		table.Text("rail_reference").Unique()
		table.BigInteger("amount")
		table.Text("debit")
		table.Text("credit")
		table.Text("sender")
		table.Text("beneficiary")
		table.Check("journals_amount_positive", "amount > 0")
	})
}
