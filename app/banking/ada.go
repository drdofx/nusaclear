package banking

import (
	"context"
	"errors"
	"fmt"
	"time"

	"banking-architecture/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/tracing"
)

const RecoverCooldown = 1 * time.Minute

type AdaEngine struct {
	peers     *PeerClient
	maxAmount int64
}

func NewAdaEngine(peers *PeerClient, maxAmount ...int64) *AdaEngine {
	limit := DefaultMaxTransferAmount
	if len(maxAmount) > 0 && maxAmount[0] > 0 {
		limit = maxAmount[0]
	}
	return &AdaEngine{peers: peers, maxAmount: limit}
}

func (e *AdaEngine) MaxAmount() int64 { return e.maxAmount }

func (e *AdaEngine) Accounts(ctx context.Context) ([]models.AccountSummary, error) {
	return listAccounts(ctx, true)
}

func (e *AdaEngine) Reconcile(ctx context.Context) (models.EODReport, error) {
	report, err := e.peers.SettlementReport(ctx)
	if err != nil {
		return models.EODReport{}, err
	}
	return ReconcileEOD(ctx, "ada", "Ada", true, report)
}

// Reserve atomically claims the transfer ID, verifies available balance on the
// sender's account (no global cross-account lock), and creates the hold.
func (e *AdaEngine) Reserve(ctx context.Context, input models.Instruction) (models.Transfer, bool, error) {
	ctx, span := tracing.Start(ctx, "banking.reserve", "transfer.id", input.ID, "amount_rp", input.Amount)
	defer span.End()
	ApplyDefaults(&input)
	if !ValidInstruction(input, e.maxAmount) {
		return models.Transfer{}, false, ErrInvalidInput
	}
	now := date.Now(ctx).UTC()
	var transfer models.Transfer
	var created bool

	err := db.Transaction(ctx, func(txCtx context.Context) error {
		inserted, err := db.Table("transfers").InsertOrIgnore(txCtx, db.Values{
			"id":               input.ID,
			"amount":           input.Amount,
			"sender":           input.Sender,
			"beneficiary":      input.Beneficiary,
			"status":           models.StatusPending,
			"rail_reference":   "",
			"rejection_reason": "",
			"attempts":         0,
			"recover_after":    now.Add(RecoverCooldown),
		})
		if err != nil {
			return err
		}
		if inserted == 0 {
			existing, err := model.Query[models.Transfer]().Find(txCtx, input.ID)
			if err != nil {
				return err
			}
			if existing.Amount != input.Amount || existing.Sender != input.Sender || existing.Beneficiary != input.Beneficiary {
				return fmt.Errorf("%w: transfer ID %s", ErrConflict, input.ID)
			}
			transfer = existing
			return nil
		}

		balance, err := lockAccountBalance(txCtx, input.Sender)
		if err != nil {
			return err
		}
		held, err := db.Table("holds").WhereEq("sender", input.Sender).Sum[int64](txCtx, "amount")
		if err != nil {
			return err
		}
		if input.Amount > balance-held {
			return fmt.Errorf("%w: insufficient available funds", ErrRejected)
		}
		if err := db.Table("holds").Insert(txCtx, db.Values{
			"transfer_id": input.ID,
			"amount":      input.Amount,
			"sender":      input.Sender,
			"beneficiary": input.Beneficiary,
		}); err != nil {
			return err
		}
		transfer = models.Transfer{
			ID:          input.ID,
			Amount:      input.Amount,
			Sender:      input.Sender,
			Beneficiary: input.Beneficiary,
			Status:      models.StatusPending,
		}
		created = true
		return nil
	})
	return transfer, created, err
}

// ProcessPending queries the rail by the original transfer ID before ever
// submitting, ensuring recovery never creates a duplicate financial instruction.
func (e *AdaEngine) ProcessPending(ctx context.Context, id string) error {
	transfer, err := e.Transfer(ctx, id)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if transfer.Status != models.StatusPending {
		return nil
	}

	if _, err := db.Table("transfers").WhereEq("id", id).Increment(ctx, "attempts", 1); err != nil {
		return err
	}

	input := models.Instruction{
		ID:          transfer.ID,
		Amount:      transfer.Amount,
		Sender:      transfer.Sender,
		Beneficiary: transfer.Beneficiary,
	}

	receipt, found, err := e.peers.LookupSettlement(ctx, id)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSettlementUnknown, err)
	}
	if !found {
		receipt, err = e.peers.SubmitSettlement(ctx, input)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrSettlementUnknown, err)
		}
	}
	if !ReceiptMatches(receipt, input) {
		return fmt.Errorf("invalid settlement confirmation for %s", id)
	}
	if receipt.Reference == "" && receipt.Rejection == LiquidityRejection {
		return e.ReleaseRejection(ctx, receipt)
	}
	if !ValidSettlement(receipt, e.maxAmount) {
		return errors.New("invalid terminal rail outcome")
	}
	return e.PostDebit(ctx, receipt)
}

func (e *AdaEngine) PostDebit(ctx context.Context, settled models.Receipt) error {
	return db.Transaction(ctx, func(txCtx context.Context) error {
		if _, err := lockAccountBalance(txCtx, settled.Sender); err != nil {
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
			return fmt.Errorf("%w: conflicting receipt for posted transfer %s", ErrConflict, settled.ID)
		case !db.IsNotFound(err):
			return err
		}

		if err := consumeHold(txCtx, settled); err != nil {
			return err
		}
		if _, err := db.Table("accounts").WhereEq("id", settled.Sender).Decrement(txCtx, "balance", settled.Amount); err != nil {
			return err
		}
		if err := postBalancedEntry(
			txCtx,
			"ada-"+settled.ID,
			strPtr(settled.ID),
			strPtr(settled.Reference),
			models.EntryTypeTransfer,
			fmt.Sprintf("Outbound transfer %s to %s", settled.ID, settled.Beneficiary),
			[]journalLineSpec{
				{GLAccount: models.GLCustomerDepositLiability, CustomerAccount: strPtr(settled.Sender), Side: models.SideDebit, Amount: settled.Amount},
				{GLAccount: models.GLSettlementAsset, Side: models.SideCredit, Amount: settled.Amount},
			},
		); err != nil {
			return err
		}
		if err := db.Table("journals").Insert(txCtx, db.Values{
			"transfer_id":    settled.ID,
			"rail_reference": settled.Reference,
			"amount":         settled.Amount,
			"debit":          settled.Sender + " deposit liability",
			"credit":         "settlement asset",
			"sender":         settled.Sender,
			"beneficiary":    settled.Beneficiary,
		}); err != nil {
			return err
		}
		_, err = db.Table("transfers").WhereEq("id", settled.ID).Update(txCtx, db.Values{
			"status":         models.StatusDebited,
			"rail_reference": settled.Reference,
			"recover_after":  nil,
		})
		return err
	})
}

func (e *AdaEngine) ReleaseRejection(ctx context.Context, rejected models.Receipt) error {
	return db.Transaction(ctx, func(txCtx context.Context) error {
		if _, err := lockAccountBalance(txCtx, rejected.Sender); err != nil {
			return err
		}
		var existing struct {
			Amount      int64  `db:"amount"`
			Sender      string `db:"sender"`
			Beneficiary string `db:"beneficiary"`
			Reason      string `db:"reason"`
		}
		err := db.Table("rejections").WhereEq("transfer_id", rejected.ID).FirstInto(txCtx, &existing)
		switch {
		case err == nil:
			if existing.Amount == rejected.Amount &&
				existing.Sender == rejected.Sender &&
				existing.Beneficiary == rejected.Beneficiary &&
				existing.Reason == rejected.Rejection {
				return nil
			}
			return fmt.Errorf("%w: conflicting rail rejection for %s", ErrConflict, rejected.ID)
		case !db.IsNotFound(err):
			return err
		}

		if err := consumeHold(txCtx, rejected); err != nil {
			return err
		}
		if err := db.Table("rejections").Insert(txCtx, db.Values{
			"transfer_id": rejected.ID,
			"amount":      rejected.Amount,
			"sender":      rejected.Sender,
			"beneficiary": rejected.Beneficiary,
			"reason":      rejected.Rejection,
		}); err != nil {
			return err
		}
		_, err = db.Table("transfers").WhereEq("id", rejected.ID).Update(txCtx, db.Values{
			"status":           models.StatusRejected,
			"rejection_reason": rejected.Rejection,
			"recover_after":    nil,
		})
		return err
	})
}

func (e *AdaEngine) Transfer(ctx context.Context, id string) (models.Transfer, error) {
	return model.Query[models.Transfer]().Find(ctx, id)
}

func (e *AdaEngine) Trace(ctx context.Context, id string) (models.Trace, error) {
	transfer, err := e.Transfer(ctx, id)
	if err != nil {
		return models.Trace{}, err
	}
	trace := models.Trace{
		Transfer: transfer,
		Ada:      models.OwnerTrace{Status: transfer.Status, Attempts: transfer.Attempts},
	}
	if transfer.Status == models.StatusDebited {
		trace.Ada.Journal = id
	}

	receipt, found, err := e.peers.LookupSettlement(ctx, id)
	switch {
	case err != nil:
		trace.Rail.Status = "unavailable"
	case !found:
		trace.Rail.Status = "not recorded"
	case receipt.Rejection == LiquidityRejection:
		trace.Rail.Status = models.StatusRejected
	case ValidSettlement(receipt, e.maxAmount):
		trace.Rail.Status = models.StatusSettled
		trace.Transfer.RailReference = receipt.Reference
		if attempts, err := e.peers.DeliveryAttempts(ctx, id); err == nil {
			trace.Rail.Attempts = attempts
		}
	default:
		trace.Rail.Status = "unavailable"
	}

	credit, found, err := e.peers.LookupCredit(ctx, id)
	switch {
	case err != nil:
		trace.Bima.Status = "unavailable"
	case !found:
		trace.Bima.Status = "not recorded"
	case ValidSettlement(credit, e.maxAmount):
		trace.Bima = models.OwnerTrace{Status: models.StatusCredited, Journal: credit.ID}
	default:
		trace.Bima.Status = "unavailable"
	}
	return trace, nil
}

func lockAccountBalance(ctx context.Context, accountID string) (int64, error) {
	var account models.Account
	err := db.Table("accounts").WhereEq("id", accountID).LockForUpdate().FirstInto(ctx, &account)
	if db.IsNotFound(err) {
		return 0, fmt.Errorf("%w: account unavailable", ErrRejected)
	}
	return account.Balance, err
}

func consumeHold(ctx context.Context, receipt models.Receipt) error {
	var hold models.Hold
	if err := db.Table("holds").WhereEq("transfer_id", receipt.ID).FirstInto(ctx, &hold); err != nil {
		return err
	}
	if hold.Amount != receipt.Amount || hold.Sender != receipt.Sender || hold.Beneficiary != receipt.Beneficiary {
		return fmt.Errorf("%w: rail outcome differs from hold for %s", ErrConflict, receipt.ID)
	}
	_, err := db.Table("holds").WhereEq("transfer_id", receipt.ID).Delete(ctx)
	return err
}
