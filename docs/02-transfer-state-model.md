# Interbank transfer state model

This is the implementation contract for the first simulator slice. [Transfer worksheet](01-transfer-basics.md) · [Grand plan](GRAND-PLAN.md)

## Identity and ownership

| Owner | Record | Identity and invariant |
| --- | --- | --- |
| Ada | Outbound instruction and hold | Ada creates one transfer ID. A replay with identical sender, beneficiary, amount and currency returns the existing instruction. Changed input conflicts. One active hold per transfer ID. |
| Rail | Gross settlement | The pair of sending bank and submission reference identifies the request. Ada uses its transfer ID as the submission reference. The rail creates one settlement reference and atomically moves both positions with the result. |
| Bima | Inbound credit | One credit per rail settlement reference. Validate the recipient, amount and currency against trusted settlement evidence before posting. |

Persist all money amounts as integer rupiah. Keep independent records for Ada, Bima and the rail. A local transaction can update records within one owner. Delivery between owners can be repeated.

## Allowed transitions

| Owner | From | Trigger | To and committed effect |
| --- | --- | --- | --- |
| Ada | No instruction | Valid request with sufficient available funds | `pending`. Create instruction and reserve funds in one transaction. |
| Ada | `pending` | Timeout or missing response | `pending`. Keep the hold and query the original submission reference. |
| Rail | No settlement record | Valid instruction with sufficient prefunding | `settled`. Debit Ada's position, credit Bima's position and persist the settlement result atomically. |
| Ada | `pending` | Verified settlement | `debited`. Post the sender debit, consume the hold and save the settlement reference atomically. |
| Bima | No inbound record | Verified final settlement for Bima | `credited`. Record the event and credit the beneficiary atomically. |
| Rail | No settlement record | Definitive rejection | `rejected`. Persist the rejection with zero movement. |
| Ada | `pending` | Verified definitive rejection | `rejected`. Release the hold atomically. |

Repeats of a matching terminal result return the recorded result. A conflicting terminal result is an exception. An absent lookup is inconclusive in this model because the original submission may still be in flight. Any repeat submission uses the same reference and immutable request fields.

## First executable slice

Use one codebase with independently persisted owner records. Choose the runtime and database during the implementation plan after reviewing this contract.

1. **Normal transfer.** Seed the worksheet balances and move Rp100,000. Confirm Ada goes from `pending` to `debited`, the rail settles, and Bima credits the beneficiary.
2. **Response lost after rail commits.** Pause Ada after the rail commits and allow Bima to credit first. Assert Ada still has the hold and Rani's posted and available balances are Rp300,000 and Rp200,000. Resume Ada by querying the original reference, then assert both Rani balances are Rp200,000 and Dimas's posted balance is Rp100,000.
3. **Replay.** Submit the same instruction and redeliver settlement after completion. Verify one rail movement, one sender debit, one beneficiary credit and zero active holds.

Acceptance uses the same totals as the worksheet. Rail positions end at Rp400,000 and Rp300,000. Both bank journals balance. The trace exposes the transfer ID, settlement reference and each bank's journal reference.

The [Phase 3 integration check](../README.md#verify-phase-3) exercises definitive rejection and duplicate delivery in addition to the first slice. The operator trace shows each owner’s observed status, attempts, settlement reference, and posting references.
