package models

import "time"

const (
	StatusPending  = "pending"
	StatusDebited  = "debited"
	StatusRejected = "rejected"
	StatusSettled  = "settled"
	StatusCredited = "credited"
)

type Account struct {
	ID      string `json:"id"`
	Balance int64  `json:"balance"`
}

type Transfer struct {
	ID              string     `json:"transfer_id" db:"id"`
	Amount          int64      `json:"amount_rp" db:"amount"`
	Sender          string     `json:"sender" db:"sender"`
	Beneficiary     string     `json:"beneficiary" db:"beneficiary"`
	Status          string     `json:"status" db:"status"`
	RailReference   string     `json:"settlement_reference,omitempty" db:"rail_reference"`
	RejectionReason string     `json:"rejection_reason,omitempty" db:"rejection_reason"`
	Attempts        int        `json:"attempts" db:"attempts"`
	RecoverAfter    *time.Time `json:"-" db:"recover_after"`
}

func (Transfer) TableName() string { return "transfers" }

type Hold struct {
	TransferID  string `json:"transfer_id" db:"transfer_id"`
	Amount      int64  `json:"amount_rp" db:"amount"`
	Sender      string `json:"sender" db:"sender"`
	Beneficiary string `json:"beneficiary" db:"beneficiary"`
}

type Journal struct {
	TransferID    string `json:"transfer_id" db:"transfer_id"`
	RailReference string `json:"settlement_reference" db:"rail_reference"`
	Amount        int64  `json:"amount_rp" db:"amount"`
	Debit         string `json:"debit" db:"debit"`
	Credit        string `json:"credit" db:"credit"`
	Sender        string `json:"sender" db:"sender"`
	Beneficiary   string `json:"beneficiary" db:"beneficiary"`
}

type Position struct {
	Bank    string `json:"bank" db:"bank"`
	Balance int64  `json:"balance" db:"balance"`
}

type Settlement struct {
	TransferID   string     `json:"transfer_id" db:"transfer_id"`
	Reference    string     `json:"settlement_reference" db:"reference"`
	Amount       int64      `json:"amount_rp" db:"amount"`
	Sender       string     `json:"sender" db:"sender"`
	Beneficiary  string     `json:"beneficiary" db:"beneficiary"`
	Attempts     int        `json:"attempts" db:"attempts"`
	RecoverAfter *time.Time `json:"-" db:"recover_after"`
}

// Instruction is the immutable request contract shared across Ada and the rail.
type Instruction struct {
	ID          string `json:"transfer_id"`
	Amount      int64  `json:"amount_rp"`
	Sender      string `json:"sender,omitempty"`
	Beneficiary string `json:"beneficiary,omitempty"`
}

// Receipt is the authoritative terminal outcome returned by the rail and delivered to Bima.
type Receipt struct {
	ID          string `json:"transfer_id"`
	Reference   string `json:"settlement_reference"`
	Amount      int64  `json:"amount_rp"`
	Sender      string `json:"sender"`
	Beneficiary string `json:"beneficiary"`
	Rejection   string `json:"rejection_reason,omitempty"`
}

type OwnerTrace struct {
	Status   string `json:"status"`
	Journal  string `json:"journal_reference,omitempty"`
	Attempts int    `json:"attempts,omitempty"`
}

type Trace struct {
	Transfer Transfer   `json:"transfer"`
	Ada      OwnerTrace `json:"ada"`
	Rail     OwnerTrace `json:"rail"`
	Bima     OwnerTrace `json:"bima"`
}
