package seeders

import (
	"context"

	"banking-architecture/models"
	"go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

// For returns idempotent seeders for the given runtime role.
func For(role string) []laravel.Seeder {
	switch role {
	case "ada":
		return []laravel.Seeder{
			{Name: "ada_accounts", Run: seedAdaAccounts},
			{Name: "ada_gl_opening", Run: seedAdaGLOpening},
		}
	case "bima":
		return []laravel.Seeder{
			{Name: "bima_accounts", Run: seedBimaAccounts},
			{Name: "bima_gl_opening", Run: seedBimaGLOpening},
		}
	case "rail":
		return []laravel.Seeder{
			{Name: "rail_positions", Run: seedRailPositions},
		}
	default:
		return nil
	}
}

func seedGLAccounts(ctx context.Context) error {
	_, err := db.Table("gl_accounts").Upsert(ctx, []db.Values{
		{"code": models.GLSettlementAsset, "name": "settlement_asset", "type": "asset"},
		{"code": models.GLCustomerDepositLiability, "name": "customer_deposit_liability", "type": "liability"},
		{"code": models.GLOpeningEquity, "name": "opening_equity", "type": "equity"},
	}, []string{"code"}, []string{})
	return err
}

func seedOpeningEntry(ctx context.Context, entryID, description string, lines []db.Values) error {
	now := date.Now(ctx).UTC()
	inserted, err := db.Table("journal_entries").InsertOrIgnore(ctx, db.Values{
		"id":            entryID,
		"entry_type":    models.EntryTypeOpening,
		"description":   description,
		"business_date": now.Format("2006-01-02"),
		"posted_at":     now,
	})
	if err != nil || inserted == 0 {
		return err
	}
	return db.Table("journal_lines").Insert(ctx, lines...)
}

func seedAdaAccounts(ctx context.Context) error {
	_, err := db.Table("accounts").Upsert(ctx, []db.Values{
		{"id": "rani", "balance": int64(300_000)},
		{"id": "sari", "balance": int64(300_000)},
	}, []string{"id"}, []string{})
	return err
}

func seedAdaGLOpening(ctx context.Context) error {
	if err := seedGLAccounts(ctx); err != nil {
		return err
	}
	if err := seedOpeningEntry(ctx, "opening-ada-deposits", "Opening customer deposit liabilities", []db.Values{
		{"id": "opening-ada-deposits:d1", "entry_id": "opening-ada-deposits", "gl_account": models.GLOpeningEquity, "customer_account": nil, "side": models.SideDebit, "amount": int64(600_000)},
		{"id": "opening-ada-deposits:c1", "entry_id": "opening-ada-deposits", "gl_account": models.GLCustomerDepositLiability, "customer_account": "rani", "side": models.SideCredit, "amount": int64(300_000)},
		{"id": "opening-ada-deposits:c2", "entry_id": "opening-ada-deposits", "gl_account": models.GLCustomerDepositLiability, "customer_account": "sari", "side": models.SideCredit, "amount": int64(300_000)},
	}); err != nil {
		return err
	}
	return seedOpeningEntry(ctx, "opening-ada-rail-position", "Opening prefunded rail settlement asset", []db.Values{
		{"id": "opening-ada-rail-position:d1", "entry_id": "opening-ada-rail-position", "gl_account": models.GLSettlementAsset, "customer_account": nil, "side": models.SideDebit, "amount": int64(500_000)},
		{"id": "opening-ada-rail-position:c1", "entry_id": "opening-ada-rail-position", "gl_account": models.GLOpeningEquity, "customer_account": nil, "side": models.SideCredit, "amount": int64(500_000)},
	})
}

func seedBimaAccounts(ctx context.Context) error {
	_, err := db.Table("accounts").Upsert(ctx, []db.Values{
		{"id": "dimas", "balance": int64(0)},
		{"id": "tono", "balance": int64(0)},
	}, []string{"id"}, []string{})
	return err
}

func seedBimaGLOpening(ctx context.Context) error {
	if err := seedGLAccounts(ctx); err != nil {
		return err
	}
	return seedOpeningEntry(ctx, "opening-bima-rail-position", "Opening prefunded rail settlement asset", []db.Values{
		{"id": "opening-bima-rail-position:d1", "entry_id": "opening-bima-rail-position", "gl_account": models.GLSettlementAsset, "customer_account": nil, "side": models.SideDebit, "amount": int64(200_000)},
		{"id": "opening-bima-rail-position:c1", "entry_id": "opening-bima-rail-position", "gl_account": models.GLOpeningEquity, "customer_account": nil, "side": models.SideCredit, "amount": int64(200_000)},
	})
}

func seedRailPositions(ctx context.Context) error {
	_, err := db.Table("positions").Upsert(ctx, []db.Values{
		{"bank": "Ada", "balance": int64(500_000), "opening_balance": int64(500_000)},
		{"bank": "Bima", "balance": int64(200_000), "opening_balance": int64(200_000)},
	}, []string{"bank"}, []string{})
	return err
}
