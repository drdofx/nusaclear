package banking

import (
	"context"
	"fmt"

	"banking-architecture/models"
	"go.laravel.com/db"
)

type BimaEngine struct{}

func NewBimaEngine() *BimaEngine {
	return &BimaEngine{}
}

// Credit posts an inbound settlement once per transfer ID / rail reference.
func (e *BimaEngine) Credit(ctx context.Context, settled models.Receipt) error {
	if !ValidSettlement(settled) {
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
