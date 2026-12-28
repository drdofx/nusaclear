package migrations

import (
	"go.laravel.com/db"
	"go.laravel.com/queue"
)

// For returns the ordered migrations for the given runtime role.
func For(role string) []db.Migration {
	base := []db.Migration{
		{Name: "0001_create_queue_tables", Run: queue.CreateTables},
	}
	switch role {
	case "ada":
		return append(base,
			db.Migration{Name: "0002_create_ada_bank_tables", Run: createAdaTables},
			db.Migration{Name: "0003_create_gl_ledger_tables", Run: createGLTables},
		)
	case "bima":
		return append(base,
			db.Migration{Name: "0002_create_bima_bank_tables", Run: createBimaTables},
			db.Migration{Name: "0003_create_gl_ledger_tables", Run: createGLTables},
		)
	case "rail":
		return append(base,
			db.Migration{Name: "0002_create_rail_tables", Run: createRailTables},
			db.Migration{Name: "0003_add_rail_opening_balance", Run: addRailOpeningBalance},
		)
	default:
		return nil
	}
}
