package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRailTables(ctx context.Context) error {
	if err := schema.Create(ctx, "positions", func(table *schema.Blueprint) {
		table.Text("bank").Primary()
		table.BigInteger("balance")
		table.Check("positions_balance_non_negative", "balance >= 0")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "settlements", func(table *schema.Blueprint) {
		table.Text("transfer_id").Primary()
		table.Text("reference").Unique()
		table.BigInteger("amount")
		table.Text("sender")
		table.Text("beneficiary")
		table.Integer("attempts").Default(0)
		table.Timestamp("recover_after").Nullable()
		table.Check("settlements_amount_positive", "amount > 0")
		table.Check("settlements_attempts_non_negative", "attempts >= 0")
		table.Index("recover_after", "transfer_id")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "deliveries", func(table *schema.Blueprint) {
		table.Text("reference").Primary()
		table.Foreign("reference").References("settlements", "reference")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "rejections", func(table *schema.Blueprint) {
		table.Text("transfer_id").Primary()
		table.BigInteger("amount")
		table.Text("sender")
		table.Text("beneficiary")
		table.Text("reason")
		table.Check("rail_rejections_amount_positive", "amount > 0")
		table.Check("rail_rejections_reason_check", "reason = 'insufficient_rail_liquidity'")
	})
}
