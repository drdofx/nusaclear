package commands

import (
	"context"
	"fmt"

	"banking-architecture/database/migrations"
	"banking-architecture/database/seeders"
	"banking-architecture/services"
	"go.laravel.com/console"
	"go.laravel.com/db"
)

type Setup struct{}

func (Setup) Name() string { return "banking:setup" }
func (Setup) Description() string {
	return "Run pending migrations and idempotent seeders for this role"
}

func (Setup) Run(ctx context.Context, c *console.Console) error {
	role := services.From(ctx).Role
	ran, err := db.Migrator{
		DB:         db.From(ctx),
		Migrations: migrations.For(role),
	}.Migrate(ctx)
	if err != nil {
		return fmt.Errorf("migrate %s: %w", role, err)
	}
	if err := db.Transaction(ctx, func(txCtx context.Context) error {
		for _, seeder := range seeders.For(role) {
			if err := seeder.Run(txCtx); err != nil {
				return fmt.Errorf("seed %s (%s): %w", role, seeder.Name, err)
			}
		}
		return nil
	}); err != nil {
		return err
	}
	fmt.Fprintf(c.Stdout(), "Setup complete for role %s (%d migration(s) ran).\n", role, ran)
	return nil
}
