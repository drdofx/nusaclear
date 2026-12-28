package banking

import (
	"context"
	"fmt"

	"banking-architecture/models"
	"go.laravel.com/db"
	"go.laravel.com/tracing"
)

type BimaEngine struct {
	peers     *PeerClient
	maxAmount int64
}

func NewBimaEngine(peers *PeerClient, maxAmount ...int64) *BimaEngine {
	limit := DefaultMaxTransferAmount
	if len(maxAmount) > 0 && maxAmount[0] > 0 {
		limit = maxAmount[0]
	}
	return &BimaEngine{peers: peers, maxAmount: limit}
}

func (e *BimaEngine) MaxAmount() int64 { return e.maxAmount }

func (e *BimaEngine) Accounts(ctx context.Context) ([]models.AccountSummary, error) {
	return listAccounts(ctx, false)
}

func (e *BimaEngine) Reconcile(ctx context.Context) (models.EODReport, error) {
	report, err := e.peers.SettlementReport(ctx)
	if err != nil {
		return models.EODReport{}, err
	}
	return ReconcileEOD(ctx, "bima", "Bima", false, report)
}

// Credit posts an inbound settlement once per transfer ID / rail reference.
func (e *BimaEngine) Credit(ctx context.Context, settled models.Receipt) error {
	ctx, span := tracing.Start(ctx, "banking.credit", "transfer.id", settled.ID, "amount_rp", settled.Amount)
	defer span.End()
	if !ValidSettlement(settled, e.maxAmount) {
		return ErrInvalidInput
	}
	return db.Transaction(ctx, func(txCtx context.Context) error {
		if _, err := lockAccountBalance(txCtx, settled.Beneficiary); err != nil {
			return err
		}
		var existing models.Journal
		err := db.Table("journals").WhereEq("transfer_id", settled.ID).FirstInto(txCtx, &existing)
		switch {
		case err == nil:
			if existing.RailReference == settled.Reference &&
				existing.Amount == settled.Amount &&
				existing.Sender == settled.Sender &&
				existing.Beneficiary == settled.Beneficiary {
				return nil
			}
			return fmt.Errorf("%w: conflicting receipt for credit %s", ErrConflict, settled.ID)
		case !db.IsNotFound(err):
			return err
		}

		if _, err := db.Table("accounts").WhereEq("id", settled.Beneficiary).Increment(txCtx, "balance", settled.Amount); err != nil {
			return err
		}
		if err := postBalancedEntry(
			txCtx,
			"bima-"+settled.ID,
			strPtr(settled.ID),
			strPtr(settled.Reference),
			models.EntryTypeTransfer,
			fmt.Sprintf("Inbound transfer %s from %s", settled.ID, settled.Sender),
			[]journalLineSpec{
				{GLAccount: models.GLSettlementAsset, Side: models.SideDebit, Amount: settled.Amount},
				{GLAccount: models.GLCustomerDepositLiability, CustomerAccount: strPtr(settled.Beneficiary), Side: models.SideCredit, Amount: settled.Amount},
			},
		); err != nil {
			return err
		}
		return db.Table("journals").Insert(txCtx, db.Values{
			"transfer_id":    settled.ID,
			"rail_reference": settled.Reference,
			"amount":         settled.Amount,
			"debit":          "settlement asset",
			"credit":         settled.Beneficiary + " deposit liability",
			"sender":         settled.Sender,
			"beneficiary":    settled.Beneficiary,
		})
	})
}

func (e *BimaEngine) CreditStatus(ctx context.Context, id string) (models.Receipt, error) {
	var journal models.Journal
	if err := db.Table("journals").WhereEq("transfer_id", id).FirstInto(ctx, &journal); err != nil {
		return models.Receipt{}, err
	}
	return models.Receipt{
		ID:          journal.TransferID,
		Reference:   journal.RailReference,
		Amount:      journal.Amount,
		Sender:      journal.Sender,
		Beneficiary: journal.Beneficiary,
	}, nil
}
