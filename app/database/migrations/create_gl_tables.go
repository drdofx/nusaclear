package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGLTables(ctx context.Context) error {
	if err := schema.Create(ctx, "gl_accounts", func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("name")
		table.Text("type")
		table.Check("gl_accounts_type_check", "type IN ('asset','liability','equity')")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "journal_entries", func(table *schema.Blueprint) {
		table.Text("id").Primary()
		table.Text("transfer_id").Nullable().Unique()
		table.Text("rail_reference").Nullable().Unique()
		table.Text("entry_type")
		table.Text("description")
		table.Text("business_date")
		table.Timestamp("posted_at").Nullable()
		table.Check("journal_entries_type_check", "entry_type IN ('opening','transfer')")
		table.Index("business_date")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "journal_lines", func(table *schema.Blueprint) {
		table.Text("id").Primary()
		table.Text("entry_id")
		table.Text("gl_account")
		table.Text("customer_account").Nullable()
		table.Text("side")
		table.BigInteger("amount")
		table.Check("journal_lines_side_check", "side IN ('debit','credit')")
		table.Check("journal_lines_amount_positive", "amount > 0")
		table.Foreign("entry_id").References("journal_entries", "id")
		table.Foreign("gl_account").References("gl_accounts", "code")
		table.Index("entry_id")
		table.Index("gl_account")
	})
}

func addRailOpeningBalance(ctx context.Context) error {
	return schema.Alter(ctx, "positions", func(table *schema.Blueprint) {
		table.BigInteger("opening_balance").Default(0)
	})
}
