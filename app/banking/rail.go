package banking

import (
	"context"
	"fmt"

	"banking-architecture/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/tracing"
)

type RailEngine struct {
	peers     *PeerClient
	maxAmount int64
}

func NewRailEngine(peers *PeerClient, maxAmount ...int64) *RailEngine {
	limit := DefaultMaxTransferAmount
	if len(maxAmount) > 0 && maxAmount[0] > 0 {
		limit = maxAmount[0]
	}
	return &RailEngine{peers: peers, maxAmount: limit}
}

func (e *RailEngine) MaxAmount() int64 { return e.maxAmount }

// Settle atomically checks/records settlement or liquidity rejection for a
// transfer ID. It returns created=true only when a new settlement is committed.
func (e *RailEngine) Settle(ctx context.Context, input models.Instruction) (models.Receipt, bool, error) {
	ctx, span := tracing.Start(ctx, "banking.settle", "transfer.id", input.ID, "amount_rp", input.Amount)
	defer span.End()
	ApplyDefaults(&input)
	if !ValidInstruction(input, e.maxAmount) {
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

// SettlementReport returns opening/movement/closing positions plus every settled transfer.
func (e *RailEngine) SettlementReport(ctx context.Context) (models.RailSettlementReport, error) {
	type posRow struct {
		Bank    string `db:"bank"`
		Balance int64  `db:"balance"`
		Opening int64  `db:"opening_balance"`
	}
	positions, err := db.Table("positions").OrderBy("bank").Get[posRow](ctx)
	if err != nil {
		return models.RailSettlementReport{}, err
	}
	settlements, err := db.Table("settlements").OrderBy("transfer_id").Get[models.Settlement](ctx)
	if err != nil {
		return models.RailSettlementReport{}, err
	}
	totalSettled := int64(0)
	receipts := make([]models.Receipt, 0, len(settlements))
	for _, s := range settlements {
		totalSettled += s.Amount
		receipts = append(receipts, models.Receipt{
			ID:          s.TransferID,
			Reference:   s.Reference,
			Amount:      s.Amount,
			Sender:      s.Sender,
			Beneficiary: s.Beneficiary,
		})
	}
	summaries := make([]models.RailPositionSummary, 0, len(positions))
	for _, p := range positions {
		var inflow, outflow int64
		if p.Bank == "Ada" {
			outflow = totalSettled
		} else if p.Bank == "Bima" {
			inflow = totalSettled
		}
		summaries = append(summaries, models.RailPositionSummary{
			Bank:    p.Bank,
			Opening: p.Opening,
			Inflow:  inflow,
			Outflow: outflow,
			Closing: p.Balance,
		})
	}
	return models.RailSettlementReport{Positions: summaries, Settlements: receipts}, nil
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
