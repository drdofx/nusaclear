package banking

import (
	"context"
	"fmt"

	"banking-architecture/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

type journalLineSpec struct {
	GLAccount       string
	CustomerAccount *string
	Side            string
	Amount          int64
}

func strPtr(v string) *string { return &v }

// postBalancedEntry enforces debits == credits before writing an immutable
// journal entry header and its lines inside the caller's transaction.
func postBalancedEntry(ctx context.Context, entryID string, transferID, railRef *string, entryType, description string, lines []journalLineSpec) error {
	var debits, credits int64
	for _, line := range lines {
		if line.Amount <= 0 {
			return fmt.Errorf("%w: non-positive line amount", ErrUnbalancedJournal)
		}
		switch line.Side {
		case models.SideDebit:
			debits += line.Amount
		case models.SideCredit:
			credits += line.Amount
		default:
			return fmt.Errorf("%w: invalid side %q", ErrUnbalancedJournal, line.Side)
		}
	}
	if len(lines) < 2 || debits != credits {
		return fmt.Errorf("%w: debits=%d credits=%d", ErrUnbalancedJournal, debits, credits)
	}

	now := date.Now(ctx).UTC()
	if err := db.Table("journal_entries").Insert(ctx, db.Values{
		"id":             entryID,
		"transfer_id":    transferID,
		"rail_reference": railRef,
		"entry_type":     entryType,
		"description":    description,
		"business_date":  now.Format("2006-01-02"),
		"posted_at":      now,
	}); err != nil {
		return err
	}

	rows := make([]db.Values, len(lines))
	for i, line := range lines {
		rows[i] = db.Values{
			"id":               fmt.Sprintf("%s:%s%d", entryID, line.Side[:1], i+1),
			"entry_id":         entryID,
			"gl_account":       line.GLAccount,
			"customer_account": line.CustomerAccount,
			"side":             line.Side,
			"amount":           line.Amount,
		}
	}
	return db.Table("journal_lines").Insert(ctx, rows...)
}

func listAccounts(ctx context.Context, withHolds bool) ([]models.AccountSummary, error) {
	accounts, err := db.Table("accounts").OrderBy("id").Get[models.Account](ctx)
	if err != nil {
		return nil, err
	}
	summaries := make([]models.AccountSummary, 0, len(accounts))
	for _, acc := range accounts {
		var held int64
		if withHolds {
			held, err = db.Table("holds").WhereEq("sender", acc.ID).Sum[int64](ctx, "amount")
			if err != nil {
				return nil, err
			}
		}
		summaries = append(summaries, models.AccountSummary{
			ID:        acc.ID,
			Posted:    acc.Balance,
			Held:      held,
			Available: acc.Balance - held,
		})
	}
	return summaries, nil
}

// CreateAccount adds a deposit account and posts a balanced opening equity entry
// so GL 2100 stays reconciled to the customer deposit subledger.
func CreateAccount(ctx context.Context, id string, openingBalance int64) (models.AccountSummary, error) {
	if !ValidID(id) || openingBalance < 0 {
		return models.AccountSummary{}, ErrInvalidInput
	}
	err := db.Transaction(ctx, func(txCtx context.Context) error {
		inserted, err := db.Table("accounts").InsertOrIgnore(txCtx, db.Values{
			"id":      id,
			"balance": openingBalance,
		})
		if err != nil {
			return err
		}
		if inserted == 0 {
			return fmt.Errorf("%w: account %s already exists", ErrConflict, id)
		}
		if openingBalance == 0 {
			return nil
		}
		return postBalancedEntry(
			txCtx,
			"opening-account-"+id,
			nil,
			nil,
			models.EntryTypeOpening,
			"Opening deposit balance for "+id,
			[]journalLineSpec{
				{GLAccount: models.GLOpeningEquity, Side: models.SideDebit, Amount: openingBalance},
				{GLAccount: models.GLCustomerDepositLiability, CustomerAccount: strPtr(id), Side: models.SideCredit, Amount: openingBalance},
			},
		)
	})
	if err != nil {
		return models.AccountSummary{}, err
	}
	return models.AccountSummary{ID: id, Posted: openingBalance, Available: openingBalance}, nil
}
