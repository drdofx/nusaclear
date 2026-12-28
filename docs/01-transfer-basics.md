# Transfer basics

Use two fictional banks, Ada and Bima. Rani starts with Rp300,000 at Ada. Dimas starts with Rp0. Each case runs independently. Amounts in the tables are rupiah.

## Who owns which record

| Component | Record it owns | Question it answers |
| --- | --- | --- |
| Mobile channel | Customer session and request reference | Who asked to send money and where can they see the result? |
| Payment hub | Transfer instruction and workflow status | What happened to this instruction and what action is due? |
| Bank core | Customer account postings and funds reservations | What does the bank owe this customer and what can they spend? |
| Interbank rail | Participant positions and settlement record | Did value move from one participating bank to the other? |
| Bank GL | Accounting balances and control accounts | Do the bank's books agree with its subledgers and external positions? |

## A. Rp100,000 within Ada Bank

```mermaid
sequenceDiagram
    actor R as Rani
    participant C as Mobile channel
    participant A as Ada core
    R->>C: Transfer Rp100,000 to Dimas
    C->>A: Submit instruction with transfer ID
    A->>A: Check available funds and post both accounts atomically
    A-->>C: Posted with journal reference
    C-->>R: Transfer complete
```

| Customer | Posted before | Available before | Posted after | Available after |
| --- | ---: | ---: | ---: | ---: |
| Rani | 300,000 | 300,000 | 200,000 | 200,000 |
| Dimas | 0 | 0 | 100,000 | 100,000 |

**Ada's journal.** Debit Rani's deposit liability Rp100,000 and credit Dimas's deposit liability Rp100,000. From Ada's perspective, a deposit is money the bank owes the customer. The debit reduces what Ada owes Rani and the credit increases what it owes Dimas. Ada's total deposit liability across these accounts stays Rp300,000.

**Failure case — insufficient funds.** If Rani tries to send Rp350,000 when her available balance is Rp300,000, Ada rejects the instruction during validation before posting. Both balances stay unchanged (Rani Rp300,000, Dimas Rp0) and **zero new journal entries** are written.

## B. Rp100,000 from Ada to Bima

Assume the fictional rail settles each transfer immediately when it accepts it and has prefunded participant positions. The banks receive settlement confirmation and post independently. The diagram shows the sender posting first for illustration.

```mermaid
sequenceDiagram
    actor R as Rani
    participant H as Ada payment hub
    participant A as Ada core
    participant Rail as Interbank rail
    participant B as Bima core
    R->>H: Transfer Rp100,000 to Dimas at Bima
    H->>A: Reserve Rp100,000 on Rani's account
    H->>Rail: Submit transfer with stable reference
    Rail->>Rail: Debit Ada position and credit Bima position
    Rail-->>H: Final settlement reference
    H->>A: Post sender debit and consume reservation
    Rail-->>B: Notify Bima of the settled inbound transfer
    B->>B: Post beneficiary credit
```

| Checkpoint | Rani posted at Ada | Rani available at Ada | Dimas posted at Bima | Ada rail position | Bima rail position |
| --- | ---: | ---: | ---: | ---: | ---: |
| Before transfer | 300,000 | 300,000 | 0 | 500,000 | 200,000 |
| Ada reserves funds | 300,000 | 200,000 | 0 | 500,000 | 200,000 |
| Rail settles | 300,000 | 200,000 | 0 | 400,000 | 300,000 |
| Ada posts and consumes reservation | 200,000 | 200,000 | 0 | 400,000 | 300,000 |
| Bima posts | 200,000 | 200,000 | 100,000 | 400,000 | 300,000 |

| Bank | Debit | Credit | Amount |
| --- | --- | --- | ---: |
| Ada | Rani deposit liability | Settlement asset | 100,000 |
| Bima | Settlement asset | Dimas deposit liability | 100,000 |

The hold reduces available funds before posting. Consuming it as part of the sender posting keeps the available amount at Rp200,000. When the rail settles, the combined position stays Rp700,000. Between rail settlement and each bank's posting, the rail and local books are at different processing checkpoints. The example shows the final journals and assumes no fees, FX, or intermediate clearing entries.

## Exercise — The response disappears

Freeze the interbank sequence immediately after the rail settles, before Ada receives its response.

1. What can Ada show Rani based on the information it has at that moment?
2. Which party can confirm whether participant funds already moved?
3. What reference should Ada use to recover the result?
4. If Bima got the notification and credited Dimas already, which posting is still outstanding?

### Answer key

1. **Ada shows the transfer as pending.** Rani's posted balance is Rp300,000 and available balance is Rp200,000. The Rp100,000 reservation remains active while Ada is waiting for an authoritative outcome.
2. **The rail confirms settlement.** Its record shows Ada's position fell by Rp100,000 and Bima's rose by Rp100,000. Bima's core confirms whether the beneficiary credit was posted.
3. **Ada queries using the original submission reference.** When the rail confirms settlement, Ada records the settlement reference and continues local posting. A new submission reference could cause a second movement of funds.
4. **Ada still needs to post Rani's debit.** Post the debit and consume the reservation in one local transaction. Posted balance drops to Rp200,000 and available balance stays at Rp200,000. Bima's already-posted credit remains recorded.

At this checkpoint, Ada's transfer can be pending, the rail transfer can be settled, and Bima can already have credited Dimas. Each status comes from its owner's record.

## Next — Model transfer state and allowed actions

| Checkpoint | Ada's action | Bima's action |
| --- | --- | --- |
| Funds reserved and instruction submitted | Keep the hold while waiting for the rail outcome | Wait for settlement evidence |
| Response lost and rail outcome unknown to Ada | Keep the hold and query by original reference | Post once if independently notified of final settlement |
| Rail confirms final settlement | Post the sender debit and consume the hold once | Post the beneficiary credit once if still outstanding |
| Rail definitively rejects an unsettled instruction | Release the hold | Leave the beneficiary balance unchanged |

Before implementation, define the minimum references and idempotency rules for each action. The first executable slice covers the happy path and lost rail response. Verify one movement of participant positions and one customer posting per bank. Add the rejection and duplicate-delivery cases from the grand plan after that slice works.

[Grand plan](GRAND-PLAN.md)
