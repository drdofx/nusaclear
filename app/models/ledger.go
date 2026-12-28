package models

const (
	GLSettlementAsset          = "1100"
	GLCustomerDepositLiability = "2100"
	GLOpeningEquity            = "3100"

	SideDebit  = "debit"
	SideCredit = "credit"

	EntryTypeOpening  = "opening"
	EntryTypeTransfer = "transfer"

	ReconMatched        = "matched"
	ReconMissingAtBank  = "missing_at_bank"
	ReconMissingAtRail  = "missing_at_rail"
	ReconAmountMismatch = "amount_mismatch"
)

type AccountSummary struct {
	ID        string `json:"id"`
	Posted    int64  `json:"posted_rp"`
	Held      int64  `json:"held_rp"`
	Available int64  `json:"available_rp"`
}

type GLAccountBalance struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Debits  int64  `json:"debits_rp"`
	Credits int64  `json:"credits_rp"`
	Balance int64  `json:"balance_rp"`
}

type JournalEntry struct {
	ID            string  `json:"id" db:"id"`
	TransferID    *string `json:"transfer_id,omitempty" db:"transfer_id"`
	RailReference *string `json:"settlement_reference,omitempty" db:"rail_reference"`
	EntryType     string  `json:"entry_type" db:"entry_type"`
	Description   string  `json:"description" db:"description"`
	BusinessDate  string  `json:"business_date" db:"business_date"`
}

type JournalLine struct {
	ID              string  `json:"id" db:"id"`
	EntryID         string  `json:"entry_id" db:"entry_id"`
	GLAccount       string  `json:"gl_account" db:"gl_account"`
	CustomerAccount *string `json:"customer_account,omitempty" db:"customer_account"`
	Side            string  `json:"side" db:"side"`
	Amount          int64   `json:"amount_rp" db:"amount"`
}

type RailPositionSummary struct {
	Bank    string `json:"bank"`
	Opening int64  `json:"opening_rp"`
	Inflow  int64  `json:"inflow_rp"`
	Outflow int64  `json:"outflow_rp"`
	Closing int64  `json:"closing_rp"`
}

type RailSettlementReport struct {
	Positions   []RailPositionSummary `json:"positions"`
	Settlements []Receipt             `json:"settlements"`
}

type ReconciliationException struct {
	SettlementReference string `json:"settlement_reference"`
	TransferID          string `json:"transfer_id,omitempty"`
	Category            string `json:"category"`
	BankAmountRP        int64  `json:"bank_amount_rp,omitempty"`
	RailAmountRP        int64  `json:"rail_amount_rp,omitempty"`
	Owner               string `json:"owner"`
	Action              string `json:"recommended_action"`
}

type EODReport struct {
	Role                   string                    `json:"role"`
	BusinessDate           string                    `json:"business_date"`
	TotalDebitsRP          int64                     `json:"total_debits_rp"`
	TotalCreditsRP         int64                     `json:"total_credits_rp"`
	TrialBalanceOK         bool                      `json:"trial_balance_ok"`
	SubledgerTotalRP       int64                     `json:"subledger_total_rp"`
	OpenHoldsTotalRP       int64                     `json:"open_holds_total_rp"`
	GLDepositControlRP     int64                     `json:"gl_deposit_control_rp"`
	SubledgerReconciled    bool                      `json:"subledger_reconciled"`
	GLSettlementAssetRP    int64                     `json:"gl_settlement_asset_rp"`
	RailPositionOpeningRP  int64                     `json:"rail_position_opening_rp"`
	RailPositionMovementRP int64                     `json:"rail_position_movement_rp"`
	RailPositionClosingRP  int64                     `json:"rail_position_closing_rp"`
	SettlementReconciled   bool                      `json:"settlement_reconciled"`
	MatchedCount           int                       `json:"matched_count"`
	Exceptions             []ReconciliationException `json:"exceptions"`
	GLAccounts             []GLAccountBalance        `json:"gl_accounts"`
	Clean                  bool                      `json:"clean"`
}
