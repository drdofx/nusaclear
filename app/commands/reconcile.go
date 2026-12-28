package commands

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"

	"banking-architecture/models"
	"banking-architecture/services"
	"go.laravel.com/console"
)

type Reconcile struct {
	jsonOutput bool
}

func (Reconcile) Name() string        { return "banking:reconcile" }
func (Reconcile) Description() string { return "Run end-of-day GL rollup and rail reconciliation" }

func (r *Reconcile) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&r.jsonOutput, "json", false, "Print EOD report as JSON")
}

func (r *Reconcile) Run(ctx context.Context, c *console.Console) error {
	svc := services.From(ctx)
	var (
		report models.EODReport
		err    error
	)
	switch svc.Role {
	case "ada":
		report, err = svc.Ada.Reconcile(ctx)
	case "bima":
		report, err = svc.Bima.Reconcile(ctx)
	default:
		return fmt.Errorf("banking:reconcile requires BANKING_ROLE=ada or bima (got %s)", svc.Role)
	}
	if err != nil {
		return err
	}

	if r.jsonOutput {
		enc := json.NewEncoder(c.Stdout())
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(c.Stdout(), "EOD Reconciliation [%s] %s\n", report.Role, report.BusinessDate)
		fmt.Fprintf(c.Stdout(), "  Trial balance:     %d Dr / %d Cr (ok=%v)\n", report.TotalDebitsRP, report.TotalCreditsRP, report.TrialBalanceOK)
		fmt.Fprintf(c.Stdout(), "  Deposit subledger: %d (GL 2100=%d, holds=%d, ok=%v)\n", report.SubledgerTotalRP, report.GLDepositControlRP, report.OpenHoldsTotalRP, report.SubledgerReconciled)
		fmt.Fprintf(c.Stdout(), "  Settlement asset:  GL 1100=%d vs Rail=%d (open=%d move=%d, ok=%v)\n", report.GLSettlementAssetRP, report.RailPositionClosingRP, report.RailPositionOpeningRP, report.RailPositionMovementRP, report.SettlementReconciled)
		fmt.Fprintf(c.Stdout(), "  Matched transfers: %d | Exceptions: %d\n", report.MatchedCount, len(report.Exceptions))
		for _, ex := range report.Exceptions {
			fmt.Fprintf(c.Stdout(), "  - [%s] ref=%s bank=%d rail=%d owner=%s action=%s\n", ex.Category, ex.SettlementReference, ex.BankAmountRP, ex.RailAmountRP, ex.Owner, ex.Action)
		}
	}
	if !report.Clean {
		return errors.New("reconciliation finished with exceptions or imbalanced books")
	}
	return nil
}
