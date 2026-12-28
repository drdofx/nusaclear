package banking

import (
	"context"
	"sort"

	"banking-architecture/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

// ReconcileEOD rolls up the deposit subledger into GL control accounts, checks
// trial balance equality, compares the bank settlement asset against the rail
// closing position, and matches individual transfers by settlement reference.
func ReconcileEOD(ctx context.Context, role, bankName string, withHolds bool, report models.RailSettlementReport) (models.EODReport, error) {
	now := date.Now(ctx).UTC()
	out := models.EODReport{
		Role:         role,
		BusinessDate: now.Format("2006-01-02"),
		Exceptions:   []models.ReconciliationException{},
		GLAccounts:   []models.GLAccountBalance{},
	}

	type glRow struct {
		Code string `db:"code"`
		Name string `db:"name"`
		Type string `db:"type"`
	}
	glRows, err := db.Table("gl_accounts").OrderBy("code").Get[glRow](ctx)
	if err != nil {
		return out, err
	}
	for _, row := range glRows {
		debits, err := db.Table("journal_lines").WhereEq("gl_account", row.Code).WhereEq("side", models.SideDebit).Sum[int64](ctx, "amount")
		if err != nil {
			return out, err
		}
		credits, err := db.Table("journal_lines").WhereEq("gl_account", row.Code).WhereEq("side", models.SideCredit).Sum[int64](ctx, "amount")
		if err != nil {
			return out, err
		}
		balance := credits - debits
		if row.Type == "asset" {
			balance = debits - credits
		}
		out.TotalDebitsRP += debits
		out.TotalCreditsRP += credits
		out.GLAccounts = append(out.GLAccounts, models.GLAccountBalance{
			Code:    row.Code,
			Name:    row.Name,
			Type:    row.Type,
			Debits:  debits,
			Credits: credits,
			Balance: balance,
		})
		switch row.Code {
		case models.GLSettlementAsset:
			out.GLSettlementAssetRP = balance
		case models.GLCustomerDepositLiability:
			out.GLDepositControlRP = balance
		}
	}
	out.TrialBalanceOK = out.TotalDebitsRP == out.TotalCreditsRP

	out.SubledgerTotalRP, err = db.Table("accounts").Sum[int64](ctx, "balance")
	if err != nil {
		return out, err
	}
	if withHolds {
		out.OpenHoldsTotalRP, err = db.Table("holds").Sum[int64](ctx, "amount")
		if err != nil {
			return out, err
		}
	}
	out.SubledgerReconciled = out.GLDepositControlRP == out.SubledgerTotalRP

	for _, pos := range report.Positions {
		if pos.Bank == bankName {
			out.RailPositionOpeningRP = pos.Opening
			out.RailPositionMovementRP = pos.Inflow - pos.Outflow
			out.RailPositionClosingRP = pos.Closing
			out.SettlementReconciled = out.GLSettlementAssetRP == pos.Closing
			break
		}
	}

	journals, err := db.Table("journals").Get[models.Journal](ctx)
	if err != nil {
		return out, err
	}
	bankByRef := make(map[string]models.Journal, len(journals))
	for _, j := range journals {
		bankByRef[j.RailReference] = j
	}
	railByRef := make(map[string]models.Receipt, len(report.Settlements))
	for _, s := range report.Settlements {
		railByRef[s.Reference] = s
	}

	refs := make(map[string]struct{}, len(bankByRef)+len(railByRef))
	for ref := range bankByRef {
		refs[ref] = struct{}{}
	}
	for ref := range railByRef {
		refs[ref] = struct{}{}
	}
	sortedRefs := make([]string, 0, len(refs))
	for ref := range refs {
		sortedRefs = append(sortedRefs, ref)
	}
	sort.Strings(sortedRefs)

	for _, ref := range sortedRefs {
		bankJournal, inBank := bankByRef[ref]
		railReceipt, inRail := railByRef[ref]
		switch {
		case inBank && inRail && bankJournal.Amount == railReceipt.Amount:
			out.MatchedCount++
		case inRail && !inBank:
			action := "Trigger beneficiary credit recovery or manual posting review"
			if role == "ada" {
				action = "Verify pending hold and trigger sender debit recovery"
			}
			out.Exceptions = append(out.Exceptions, models.ReconciliationException{
				SettlementReference: ref,
				TransferID:          railReceipt.ID,
				Category:            models.ReconMissingAtBank,
				RailAmountRP:        railReceipt.Amount,
				Owner:               role,
				Action:              action,
			})
		case inBank && !inRail:
			out.Exceptions = append(out.Exceptions, models.ReconciliationException{
				SettlementReference: ref,
				TransferID:          bankJournal.TransferID,
				Category:            models.ReconMissingAtRail,
				BankAmountRP:        bankJournal.Amount,
				Owner:               "rail_and_" + role,
				Action:              "Escalate critical ledger break: bank posted without rail settlement",
			})
		default:
			out.Exceptions = append(out.Exceptions, models.ReconciliationException{
				SettlementReference: ref,
				TransferID:          railReceipt.ID,
				Category:            models.ReconAmountMismatch,
				BankAmountRP:        bankJournal.Amount,
				RailAmountRP:        railReceipt.Amount,
				Owner:               "ops_and_" + role,
				Action:              "Hold close and investigate amount discrepancy before posting adjustment",
			})
		}
	}

	out.Clean = out.TrialBalanceOK &&
		out.SubledgerReconciled &&
		out.SettlementReconciled &&
		len(out.Exceptions) == 0
	return out, nil
}
