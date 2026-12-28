package feature_test

import (
	"testing"

	"banking-architecture/banking"
	"banking-architecture/models"
	"banking-architecture/tests"
)

func TestReconciliationCleanAndSeededBreaks(t *testing.T) {
	ada := tests.New(t, "ada", nil)
	bima := tests.New(t, "bima", nil)
	adaCtx := ada.Context()
	bimaCtx := bima.Context()

	// Create a dynamic account and verify GL stays balanced.
	ada.PostJSON("/accounts", map[string]any{"id": "budi", "opening_balance_rp": 150_000}).
		AssertStatus(201).
		AssertJSONPath("posted_rp", 150_000)
	ada.Get("/accounts").AssertStatus(200)

	// Run one clean transfer through Ada and Bima engines.
	adaEng := banking.NewAdaEngine(nil)
	bimaEng := banking.NewBimaEngine(nil)
	tx := models.Instruction{ID: "eod-001", Amount: 100_000, Sender: "rani", Beneficiary: "dimas"}
	receipt := models.Receipt{ID: "eod-001", Reference: "rail-eod-001", Amount: 100_000, Sender: "rani", Beneficiary: "dimas"}

	if _, _, err := adaEng.Reserve(adaCtx, tx); err != nil {
		t.Fatal(err)
	}
	if err := adaEng.PostDebit(adaCtx, receipt); err != nil {
		t.Fatal(err)
	}
	if err := bimaEng.Credit(bimaCtx, receipt); err != nil {
		t.Fatal(err)
	}

	cleanRailReport := models.RailSettlementReport{
		Positions: []models.RailPositionSummary{
			{Bank: "Ada", Opening: 500_000, Inflow: 0, Outflow: 100_000, Closing: 400_000},
			{Bank: "Bima", Opening: 200_000, Inflow: 100_000, Outflow: 0, Closing: 300_000},
		},
		Settlements: []models.Receipt{receipt},
	}

	adaReport, err := banking.ReconcileEOD(adaCtx, "ada", "Ada", true, cleanRailReport)
	if err != nil {
		t.Fatal(err)
	}
	if !adaReport.Clean || !adaReport.TrialBalanceOK || !adaReport.SubledgerReconciled || !adaReport.SettlementReconciled || adaReport.MatchedCount != 1 {
		t.Fatalf("expected clean Ada EOD report, got %+v", adaReport)
	}
	if adaReport.SubledgerTotalRP != 650_000 || adaReport.GLDepositControlRP != 650_000 {
		t.Fatalf("expected Ada subledger & GL 2100 = 650000, got %+v", adaReport)
	}

	bimaReport, err := banking.ReconcileEOD(bimaCtx, "bima", "Bima", false, cleanRailReport)
	if err != nil {
		t.Fatal(err)
	}
	if !bimaReport.Clean || bimaReport.GLSettlementAssetRP != 300_000 || bimaReport.SubledgerTotalRP != 100_000 {
		t.Fatalf("expected clean Bima EOD report, got %+v", bimaReport)
	}

	// Seeded breaks: missing_at_bank, amount_mismatch, missing_at_rail.
	brokenReport := models.RailSettlementReport{
		Positions: []models.RailPositionSummary{
			{Bank: "Bima", Opening: 200_000, Inflow: 150_000, Outflow: 0, Closing: 350_000},
		},
		Settlements: []models.Receipt{
			// Amount mismatch against Bima's posted 100,000.
			{ID: "eod-001", Reference: "rail-eod-001", Amount: 120_000, Sender: "rani", Beneficiary: "dimas"},
			// Settled at rail but never posted at Bima.
			{ID: "eod-missing", Reference: "rail-eod-missing", Amount: 30_000, Sender: "sari", Beneficiary: "tono"},
		},
	}
	// Also post an extra receipt at Bima missing on rail report.
	orphan := models.Receipt{ID: "eod-orphan", Reference: "rail-eod-orphan", Amount: 25_000, Sender: "rani", Beneficiary: "dimas"}
	if err := bimaEng.Credit(bimaCtx, orphan); err != nil {
		t.Fatal(err)
	}

	breaks, err := banking.ReconcileEOD(bimaCtx, "bima", "Bima", false, brokenReport)
	if err != nil {
		t.Fatal(err)
	}
	if breaks.Clean {
		t.Fatalf("expected exceptions in broken EOD report, got clean: %+v", breaks)
	}
	categories := map[string]bool{}
	for _, ex := range breaks.Exceptions {
		categories[ex.Category] = true
	}
	for _, want := range []string{models.ReconAmountMismatch, models.ReconMissingAtBank, models.ReconMissingAtRail} {
		if !categories[want] {
			t.Fatalf("expected exception category %q in %+v", want, breaks.Exceptions)
		}
	}
}

func TestOperatorAuthEnforcedWhenConfigured(t *testing.T) {
	const opToken = "operator-secret-token-16"
	app := tests.New(t, "ada", map[string]string{
		"OPERATOR_TOKEN": opToken,
	})
	app.Get("/accounts").AssertStatus(401)
	app.Get("/reconciliation/eod").AssertStatus(401)
	app.WithHeader("Authorization", "Bearer "+opToken).Get("/accounts").AssertStatus(200)
}
