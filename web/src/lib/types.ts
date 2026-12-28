export interface AccountSummary {
  id: string;
  posted_rp: number;
  held_rp: number;
  available_rp: number;
}

export interface Transfer {
  transfer_id: string;
  amount_rp: number;
  sender: string;
  beneficiary: string;
  status: "pending" | "debited" | "rejected" | string;
  settlement_reference?: string;
  rejection_reason?: string;
  attempts: number;
}

export interface OwnerTrace {
  status: string;
  journal_reference?: string;
  attempts?: number;
}

export interface TraceResponse {
  transfer: Transfer;
  ada: OwnerTrace;
  rail: OwnerTrace;
  bima: OwnerTrace;
}

export interface GLAccountBalance {
  code: string;
  name: string;
  type: string;
  debits_rp: number;
  credits_rp: number;
  balance_rp: number;
}

export interface ReconciliationException {
  settlement_reference: string;
  transfer_id?: string;
  category: "matched" | "missing_at_bank" | "missing_at_rail" | "amount_mismatch" | string;
  bank_amount_rp?: number;
  rail_amount_rp?: number;
  owner: string;
  recommended_action: string;
}

export interface EODReport {
  role: string;
  business_date: string;
  total_debits_rp: number;
  total_credits_rp: number;
  trial_balance_ok: boolean;
  subledger_total_rp: number;
  open_holds_total_rp: number;
  gl_deposit_control_rp: number;
  subledger_reconciled: boolean;
  gl_settlement_asset_rp: number;
  rail_position_opening_rp: number;
  rail_position_movement_rp: number;
  rail_position_closing_rp: number;
  settlement_reconciled: boolean;
  matched_count: number;
  exceptions: ReconciliationException[];
  gl_accounts: GLAccountBalance[];
  clean: boolean;
}

export function formatIDR(value: number): string {
  return "Rp" + new Intl.NumberFormat("id-ID").format(value);
}
