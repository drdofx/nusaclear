package banking

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"banking-architecture/database/migrations"
	"banking-architecture/database/seeders"
	"banking-architecture/models"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
)

const (
	demoTransferID = "transfer-001"
	demoAmount     = int64(100_000)
)

type demoSnapshot struct {
	posted, available, recipient, adaPosition, bimaPosition int64
	holds, adaJournals, bimaJournals, settlements           int
}

type demoSystem struct {
	adaDB, bimaDB, railDB *db.DB
	ada                   *AdaEngine
	bima                  *BimaEngine
	rail                  *RailEngine
}

func openDemoDB(ctx context.Context, path, role string, init bool) (*db.DB, error) {
	conn, err := db.Open(db.Config{URL: "sqlite:" + path, MaxConnections: 1}, sqlite.Driver)
	if err != nil {
		return nil, err
	}
	connCtx := conn.Context(ctx)
	if init {
		for _, m := range migrations.For(role) {
			if err := m.Run(connCtx); err != nil {
				conn.Close()
				return nil, fmt.Errorf("migrate %s (%s): %w", role, m.Name, err)
			}
		}
		for _, s := range seeders.For(role) {
			if err := s.Run(connCtx); err != nil {
				conn.Close()
				return nil, fmt.Errorf("seed %s (%s): %w", role, s.Name, err)
			}
		}
	}
	return conn, nil
}

func openDemoSystem(ctx context.Context, dir string, init bool) (*demoSystem, func(), error) {
	var opened []*db.DB
	cleanup := func() {
		for _, conn := range opened {
			conn.Close()
		}
	}
	open := func(role string) (*db.DB, error) {
		conn, err := openDemoDB(ctx, filepath.Join(dir, role+".db"), role, init)
		if err != nil {
			return nil, err
		}
		opened = append(opened, conn)
		return conn, nil
	}
	adaDB, err := open("ada")
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	bimaDB, err := open("bima")
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	railDB, err := open("rail")
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	return &demoSystem{
		adaDB:  adaDB,
		bimaDB: bimaDB,
		railDB: railDB,
		ada:    NewAdaEngine(nil),
		bima:   NewBimaEngine(nil),
		rail:   NewRailEngine(nil),
	}, cleanup, nil
}

func (s *demoSystem) snapshot(ctx context.Context) (demoSnapshot, error) {
	adaCtx := s.adaDB.Context(ctx)
	bimaCtx := s.bimaDB.Context(ctx)
	railCtx := s.railDB.Context(ctx)

	var st demoSnapshot
	var err error
	if st.posted, err = db.Table("accounts").WhereEq("id", "rani").Value[int64](adaCtx, "balance"); err != nil {
		return st, err
	}
	held, err := db.Table("holds").WhereEq("sender", "rani").Sum[int64](adaCtx, "amount")
	if err != nil {
		return st, err
	}
	st.available = st.posted - held
	if st.recipient, err = db.Table("accounts").WhereEq("id", "dimas").Value[int64](bimaCtx, "balance"); err != nil {
		return st, err
	}
	if st.adaPosition, err = db.Table("positions").WhereEq("bank", "Ada").Value[int64](railCtx, "balance"); err != nil {
		return st, err
	}
	if st.bimaPosition, err = db.Table("positions").WhereEq("bank", "Bima").Value[int64](railCtx, "balance"); err != nil {
		return st, err
	}
	if st.holds, err = db.Table("holds").Count(adaCtx); err != nil {
		return st, err
	}
	if st.adaJournals, err = db.Table("journals").Count(adaCtx); err != nil {
		return st, err
	}
	if st.bimaJournals, err = db.Table("journals").Count(bimaCtx); err != nil {
		return st, err
	}
	if st.settlements, err = db.Table("settlements").Count(railCtx); err != nil {
		return st, err
	}
	return st, nil
}

func (s *demoSystem) verify(ctx context.Context, want demoSnapshot) error {
	got, err := s.snapshot(ctx)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("unexpected accounting state: got %+v, want %+v", got, want)
	}
	return nil
}

// Demo exercises the real Ada, Rail, and Bima engines across three independent
// SQLite databases migrated and seeded with the framework's migrations/seeders.
func Demo(ctx context.Context, lostResponse bool) error {
	dir, err := os.MkdirTemp("", "banking-transfer-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	s, closeDBs, err := openDemoSystem(ctx, dir, true)
	if err != nil {
		return err
	}
	defer closeDBs()

	instruction := models.Instruction{ID: demoTransferID, Amount: demoAmount, Sender: "rani", Beneficiary: "dimas"}
	if _, _, err := s.ada.Reserve(s.adaDB.Context(ctx), instruction); err != nil {
		return err
	}
	fmt.Println("Ada reserved Rp100,000 of Rani's available balance.")
	settled, _, err := s.rail.Settle(s.railDB.Context(ctx), instruction)
	if err != nil {
		return err
	}
	fmt.Printf("Rail settled Rp100,000 between the banks (%s).\n", settled.Reference)

	if lostResponse {
		if err := s.bima.Credit(s.bimaDB.Context(ctx), settled); err != nil {
			return err
		}
		if err := s.verify(ctx, demoSnapshot{300_000, 200_000, 100_000, 400_000, 300_000, 1, 0, 1, 1}); err != nil {
			return err
		}
		fmt.Println("Reply lost. Ada is pending with its hold. Bima already credited Dimas.")

		closeDBs()
		reopened, closeReopened, err := openDemoSystem(ctx, dir, false)
		if err != nil {
			return err
		}
		defer closeReopened()
		s = reopened
		settled, err = s.rail.Lookup(s.railDB.Context(ctx), demoTransferID)
		if err != nil {
			return err
		}
		fmt.Printf("Ada recovered rail settlement %s using %s.\n", settled.Reference, demoTransferID)
	}

	if err := s.ada.PostDebit(s.adaDB.Context(ctx), settled); err != nil {
		return err
	}
	if err := s.bima.Credit(s.bimaDB.Context(ctx), settled); err != nil {
		return err
	}
	if _, _, err := s.ada.Reserve(s.adaDB.Context(ctx), instruction); err != nil {
		return err
	}
	replayed, _, err := s.rail.Settle(s.railDB.Context(ctx), instruction)
	if err != nil {
		return err
	}
	if replayed != settled {
		return fmt.Errorf("unexpected replay receipt: %+v", replayed)
	}
	if err := s.ada.PostDebit(s.adaDB.Context(ctx), replayed); err != nil {
		return err
	}
	if err := s.bima.Credit(s.bimaDB.Context(ctx), replayed); err != nil {
		return err
	}
	if err := s.verify(ctx, demoSnapshot{200_000, 200_000, 100_000, 400_000, 300_000, 0, 1, 1, 1}); err != nil {
		return err
	}
	fmt.Println("PASS: one rail movement, one sender debit, one beneficiary credit, zero active holds after replay.")
	return nil
}
