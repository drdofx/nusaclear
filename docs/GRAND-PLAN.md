# Banking architecture grand plan

**Goal**  
Understand how a bank handles money from customer instruction through account posting, interbank settlement, reconciliation, and general ledger reporting. Use two fictional banks and synthetic IDR transactions. The main deliverable is a set of diagrams and small executable examples that answer who owns each balance and state.

**Starting point**  
Payment Lab already covers wallet posting, duplicate requests, asynchronous recovery, reconciliation and merchant payout. Apply those ideas to bank deposits and interbank transfers, where the sender, recipient and settlement operator maintain separate records. Keep this track separate from the Bill Payment starter.

## Design assumptions

- Ada Bank and Bima Bank each own their customer deposit ledger. The payment hub owns its local transfer instruction and state. The fictional rail owns participant positions and the authoritative settlement record.
- Start with one transfer rail and prefunded participant balances. The model uses gross settlement and a final settlement reference. Document simulated message order and bank policy choices explicitly.
- Track customer available funds, customer posted balance, instruction status, interbank settlement status, and beneficiary posting separately. Agree on their meanings before picking storage or API patterns.
- Use integer rupiah, stable references, immutable balanced journals, and synthetic accounts. Keep the initial diagrams independent of the implementation stack.

## Phase 1 — Read the bank's books

**Question**  
What does a bank owe the customer, and how does a posting change that?

- [ ] Map digital channels, payment hub, core deposit subledger, bank general ledger, and external payment infrastructure. Identify which record answers balance, status, and accounting questions.
- [ ] Model a same-bank transfer of Rp100,000 with Rp300,000 in the sender's account. Show available and posted balances before and after. Record debit to the sender deposit liability and credit to the beneficiary deposit liability.
- [ ] Produce a one-page journal worksheet and a failure case for insufficient funds.

**Exit check**  
Both customer balances and the journal agree, total deposit liability across the two customers stays constant, and insufficient funds produces zero new postings.

## Phase 2 — Map a transfer between banks

**Question**  
Who can say the transfer is final, and what can each bank know before that point?

- [ ] Draw a sequence diagram for Rp100,000 from Ada Bank to Bima Bank. Include submission, local validation or funds reservation, rail acceptance, interbank settlement, beneficiary posting, and customer status.
- [ ] Draw an ownership table for the transfer ID, rail reference, participant position, customer hold, and journal references. Mark which updates can be atomic and which cross a network boundary.
- [ ] Add a timestamped accounting worksheet for a successful transfer after settlement. For the simplified model, Ada Bank debits sender deposit liability and credits its settlement asset. Bima Bank debits its settlement asset and credits beneficiary deposit liability. The rail reduces Ada's position and increases Bima's by the same amount. Label any earlier reservation or clearing entries separately if the chosen flow introduces them.
- [ ] Write a second sequence where the rail settles but its response to Ada Bank is lost. Specify which state stays uncertain, how Ada queries the same reference, and why a new transfer ID would be unsafe.

**Exit check**  
Explain the difference between funds reserved, rail accepted, interbank settled, and beneficiary credited using one timeline. Both bank journals balance and the total rail position remains constant.

## Phase 3 — Simulate the boundary between banks

[Implementation and verification](03-interbank-simulator.md)

**Question**  
Can both banks recover when they receive the same instruction twice or learn the outcome late?

- [x] Verify the accounting scenarios in a Go CLI with independent SQLite databases. It exercises normal transfer, a missing settlement response and replay. [CLI quickstart](../README.md)
- [x] Build the channel-facing Go transfer API and independent Ada, Bima and rail runtimes. The app exposes `POST /transfers` and `GET /transfers/{id}` with HTTP between three Go runtimes and separate PostgreSQL databases and credentials. The API supports two sender accounts and two beneficiary accounts. Local transactions own their postings and work records.
- [x] Run the transfer across those process boundaries. Ada records the hold and pending work together, a worker submits to the rail, and Bima posts from trusted settlement delivery. Persist the original submission reference before the call. Inject a lost response after rail commit and restart Ada during recovery. Verify the owner states and final journals through the normal service entry points.
- [x] Add a customer transfer screen and an operator trace using the same APIs. The trace shows the transfer reference, what each owner has confirmed, retry attempts, and unresolved cases.
- [x] Add one test per outcome: duplicate submission, rail rejects for insufficient participant liquidity, rail settles then reply is lost, and beneficiary credit delivery is retried.
- [x] Expose a trace by transfer reference with the instruction status, settlement reference, and resulting journal IDs.

**Exit check**  
One successful transfer produces one movement of participant funds and one posting at each bank. Duplicate delivery creates no extra financial effect. Rejection releases any hold and posts no beneficiary credit. Recovery can finish without submitting a new financial instruction.

## Phase 4 — Reconcile and close the day

[Implementation and verification](04-reconciliation-and-eod.md)

**Question**  
How does operations distinguish a timing gap from a posting error?

- [x] Compare bank instructions and journals against a rail report using the settlement reference. Include one match, one missing beneficiary posting, and one amount mismatch.
- [x] Produce an exception report showing both sides, the current owners, and the action each owner can take. A missing credit on an already settled transfer leads to posting recovery or review.
- [x] Roll up the deposit subledger into a simplified GL control account. Reconcile the bank settlement asset balance to its rail position using opening position, movement, and closing position.

**Exit check**  
Explain why an operational transfer status can disagree with one of the books. Locate seeded breaks and demonstrate a balanced end-of-day report for the clean scenario.

## Operational verification

- [ ] Run the containerized services and migrations from a clean checkout. Exercise HTTP and PostgreSQL integration tests in CI. Protect operator access before exposing a staging environment.
- [ ] Deploy the service stack to staging. Capture transfer and rail latency, pending age, processing lag, and recovery errors. Trace transactions by internal and rail references.
- [ ] Run a reproducible concurrent load test with rail slowdown and worker restarts. Report throughput, latency percentiles, maximum backlog and time to recover. Query both banks and the rail after the run to check for missing or duplicate postings and residual holds.

## Phase 5 — Extend the architecture map

Study one topic at a time after the transfer path is clear:

- **Virtual accounts and collections.** Trace how an incoming transfer is attributed to an invoice and reconciled. Connect this to Payment Lab.
- **Card payments.** Map issuer, acquirer and network. Separate authorization and holds from clearing and settlement.
- **Credit products.** Follow loan origination, drawdown, principal, accrued interest, and repayment through a loan subledger and GL.
- **Control and operations.** Place limits, fraud screening, AML monitoring, exception queues, audit logs, and liquidity management at the points where their inputs and decisions are available.

## Phase 6 — Compare fiat and stablecoin settlement

**Question**  
What changes when two institutions settle in a USD-denominated token on a blockchain?

- [ ] Compare the Phase 2 fiat sequence with a separate synthetic USD scenario. Identify the payment instruction, the blockchain network carrying the transfer, and the token used as the settlement asset. Use a local chain or testnet with test tokens.
- [ ] Map the internal transfer ID to the on-chain transaction ID and token transfer event. Define when the receiving institution considers the transfer final and when it posts the customer credit.
- [ ] Simulate a submission timeout after the transaction reaches the chain. Recover its status from stored transaction metadata before deciding whether to submit again. Verify that recovery produces one token transfer and one beneficiary credit.
- [ ] Reconcile opening balance, token movements, and closing balance against internal journals. Track network fees separately and seed one discrepancy for operator review.

**Exit check**  
Explain how settlement evidence and finality differ from the fiat model. Trace a transfer from instruction to token movement to journal, and demonstrate that an ambiguous submission produces no duplicate payment.

## First working session

Use **Phase 1 and the normal flow in Phase 2**. Produce an architecture map, side-by-side sequences for the internal and external transfer, and the before/after journal worksheet. Review those together before designing schemas or services.

## References

- Use Bank Indonesia's infrastructure materials to compare real-time retail payments, scheduled clearing, and large-value settlement with the fictional rail. [BI-FAST FAQ](https://www.bi.go.id/id/fungsi-utama/sistem-pembayaran/ritel/infrastruktur/Documents/FAQ_BI-FAST.pdf) · [Sistem BI-RTGS](https://www.bi.go.id/id/fungsi-utama/sistem-pembayaran/nilai-besar/rtgs/default.aspx)
- Revisit the existing [Payment Lab flows](../../payment-lab-monorepo/docs/flows.md) when comparing merchant payout with interbank transfers.
- Read an institutional example of USDC settlement between a payment network and participating banks. [Visa — USDC settlement](https://usa.visa.com/about-visa/newsroom/press-releases.releaseId.21951.html)
