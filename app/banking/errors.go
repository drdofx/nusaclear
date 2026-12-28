package banking

import "errors"

const (
	LiquidityRejection = "insufficient_rail_liquidity"
	MaxTransferAmount  = int64(300_000)
)

var (
	ErrInvalidInput      = errors.New("invalid transfer input")
	ErrRejected          = errors.New("transfer rejected")
	ErrConflict          = errors.New("reference already used with different input")
	ErrSettlementUnknown = errors.New("settlement outcome still unknown")
)
