package seeders

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/db"
)

// For returns idempotent seeders for the given runtime role.
func For(role string) []laravel.Seeder {
	switch role {
	case "ada":
		return []laravel.Seeder{{Name: "ada_accounts", Run: seedAdaAccounts}}
	case "bima":
		return []laravel.Seeder{{Name: "bima_accounts", Run: seedBimaAccounts}}
	case "rail":
		return []laravel.Seeder{{Name: "rail_positions", Run: seedRailPositions}}
	default:
		return nil
	}
}

func seedAdaAccounts(ctx context.Context) error {
	_, err := db.Table("accounts").Upsert(ctx, []db.Values{
		{"id": "rani", "balance": int64(300_000)},
		{"id": "sari", "balance": int64(300_000)},
	}, []string{"id"}, []string{})
	return err
}

func seedBimaAccounts(ctx context.Context) error {
	_, err := db.Table("accounts").Upsert(ctx, []db.Values{
		{"id": "dimas", "balance": int64(0)},
		{"id": "tono", "balance": int64(0)},
	}, []string{"id"}, []string{})
	return err
}

func seedRailPositions(ctx context.Context) error {
	_, err := db.Table("positions").Upsert(ctx, []db.Values{
		{"bank": "Ada", "balance": int64(500_000)},
		{"bank": "Bima", "balance": int64(200_000)},
	}, []string{"bank"}, []string{})
	return err
}
