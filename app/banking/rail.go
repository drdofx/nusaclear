package banking

import (
	"context"
	"fmt"

	"banking-architecture/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

type RailEngine struct {
	peers *PeerClient
}

func NewRailEngine(peers *PeerClient) *RailEngine {
	return &RailEngine{peers: peers}
}

// Settle atomically checks/records settlement or liquidity rejection for a
// transfer ID. It returns created=true only when a new settlement is committed.
func (e *RailEngine) Settle(ctx context.Context, input models.Instruction) (models.Receipt, bool, error) {
	ApplyDefaults(&input)
	if !ValidInstruction(input) {
		return models.Receipt{}, false, ErrInvalidInput
	}
	now := date.Now(ctx).UTC()
	var receipt models.Receipt
	var created bool

	err := db.Transaction(ctx, func(txCtx context.Context) error {
		var ada models.Position
		if err := db.Table("positions").WhereEq("bank", "Ada").LockForUpdate().FirstInto(txCtx, &ada); err != nil {
			return err
		}
		existing, err := e.Lookup(txCtx, input.ID)
		if err == nil {
			if !ReceiptMatches(existing, input) {
				return fmt.Errorf("%w: settlement reference already used for %s", ErrConflict, input.ID)
			}
			receipt = existing
			return nil
		}
		if !db.IsNotFound(err) {
			return err
		}

		receipt = models.Receipt{
			ID:          input.ID,
			Amount:      input.Amount,
			Sender:      input.Sender,
			Beneficiary: input.Beneficiary,
		}
		if ada.Balance < input.Amount {
			receipt.Rejection = LiquidityRejection
			return db.Table("rejections").Insert(txCtx, db.Values{
				"transfer_id": input.ID,
				"amount":      input.Amount,
				"sender":      input.Sender,
				"beneficiary": input.Beneficiary,
				"reason":      LiquidityRejection,
			})
		}

		receipt.Reference = "rail-" + input.ID
		if _, err := db.Table("positions").WhereEq("bank", "Ada").Decrement(txCtx, "balance", input.Amount); err != nil {
			return err
		}
		if _, err := db.Table("positions").WhereEq("bank", "Bima").Increment(txCtx, "balance", input.Amount); err != nil {
			return err
		}
		if err := db.Table("settlements").Insert(txCtx, db.Values{
			"transfer_id":   input.ID,
			"reference":     receipt.Reference,
			"amount":        input.Amount,
			"sender":        input.Sender,
			"beneficiary":   input.Beneficiary,
			"attempts":      0,
			"recover_after": now.Add(RecoverCooldown),
		}); err != nil {
			return err
		}
		created = true
		return nil
	})
	return receipt, created, err
}

func (e *RailEngine) Lookup(ctx context.Context, id string) (models.Receipt, error) {
	var settlement models.Settlement
	err := db.Table("settlements").WhereEq("transfer_id", id).FirstInto(ctx, &settlement)
	if err == nil {
		return models.Receipt{
			ID:          settlement.TransferID,
			Reference:   settlement.Reference,
			Amount:      settlement.Amount,
			Sender:      settlement.Sender,
			Beneficiary: settlement.Beneficiary,
		}, nil
	}
	if !db.IsNotFound(err) {
		return models.Receipt{}, err
	}

	var rejected struct {
		TransferID  string `db:"transfer_id"`
		Amount      int64  `db:"amount"`
		Sender      string `db:"sender"`
		Beneficiary string `db:"beneficiary"`
		Reason      string `db:"reason"`
	}
	err = db.Table("rejections").WhereEq("transfer_id", id).FirstInto(ctx, &rejected)
	if err != nil {
		return models.Receipt{}, err
	}
	return models.Receipt{
		ID:          rejected.TransferID,
		Amount:      rejected.Amount,
		Sender:      rejected.Sender,
		Beneficiary: rejected.Beneficiary,
		Rejection:   rejected.Reason,
	}, nil
}

// DeliverCredit notifies Bima once per settlement reference and records delivery acknowledgement.
func (e *RailEngine) DeliverCredit(ctx context.Context, id string) error {
	var settlement models.Settlement
	err := db.Table("settlements").WhereEq("transfer_id", id).FirstInto(ctx, &settlement)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	delivered, err := db.Table("deliveries").WhereEq("reference", settlement.Reference).Exists(ctx)
	if err != nil || delivered {
		return err
	}
	if _, err := db.Table("settlements").WhereEq("transfer_id", id).Increment(ctx, "attempts", 1); err != nil {
		return err
	}
	receipt := models.Receipt{
		ID:          settlement.TransferID,
		Reference:   settlement.Reference,
		Amount:      settlement.Amount,
		Sender:      settlement.Sender,
		Beneficiary: settlement.Beneficiary,
	}
	if err := e.peers.DeliverCredit(ctx, receipt); err != nil {
		return err
	}
	_, err = db.Table("deliveries").InsertOrIgnore(ctx, db.Values{
		"reference": settlement.Reference,
	})
	if err != nil {
		return err
	}
	_, err = db.Table("settlements").WhereEq("transfer_id", id).Update(ctx, db.Values{
		"recover_after": nil,
	})
	return err
}

func (e *RailEngine) DeliveryAttempts(ctx context.Context, id string) (int, error) {
	attempts, err := db.Table("settlements").WhereEq("transfer_id", id).Value[int](ctx, "attempts")
	if db.IsNotFound(err) {
		return 0, nil
	}
	return attempts, err
}
