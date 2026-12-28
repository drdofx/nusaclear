package banking

import "errors"

const (
	LiquidityRejection       = "insufficient_rail_liquidity"
	DefaultMaxTransferAmount = int64(10_000_000)
)

var (
	ErrInvalidInput      = errors.New("invalid transfer input")
	ErrRejected          = errors.New("transfer rejected")
	ErrConflict          = errors.New("reference already used with different input")
	ErrSettlementUnknown = errors.New("settlement outcome still unknown")
	ErrUnbalancedJournal = errors.New("journal entry debits do not equal credits")
)
