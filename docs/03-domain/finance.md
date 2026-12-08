# 03 · Finance, Donations & Fundraising Domain

Requirement coverage: **PA-14** (accounts, budgets, ledgers, expenses, reports),
**PA-15** (campaigns, contributions, receipts, refunds), **PA-16** (campaign
targets, pledges, reconciliation), **PA-17** (scholarships funded from the
ledger), supporting **PA-24** (audit) and **PA-25** (payment integration).
Provisional decisions referenced: **DEC-01** (membership fee configurable),
**DEC-06** (donor anonymity), **DEC-07** (configurable multi-level approval),
**DEC-08** (configurable fiscal year), **DEC-12** (pluggable payment providers).

This is the most constrained domain in PAAN. Money is where correctness is
non-negotiable: every posted entry balances, nothing posted is edited, and no
one approves their own work.

---

## 1. Purpose and boundary

Finance is a **double-entry general ledger** with funds, budgets, payment
processing, donation/pledge management, reconciliation, receipts, and financial
reporting. All other domains *request* financial effects through this domain's
application services; none of them writes a ledger row.

| In scope | Out of scope |
| --- | --- |
| Chart of accounts, funds, fiscal periods | Membership status (`membership.md`) |
| Budgets and budget-vs-actual | Event registration/ticket logic (`events.md`) |
| Journal entries and lines, posting, reversal | Chapter records (`chapters.md`) |
| Operating transactions (income/expense) and approvals | Scholarship eligibility decisions (`scholarships` below covers the programme) |
| Donations, campaigns, pledges, receipts | Member profile data (`community.md`) |
| Payment intents, transactions, refunds, webhooks | Notification content (`notifications.md`) |
| Reconciliation and settlement matching | Tax advice or statutory filings (association/accountant responsibility) |
| Financial reports and exports | |
| Scholarship programmes and awards (funded) | |

**Boundary rule.** Other domains may hold a `payment_intent_id` or a
`journal_entry_id`, never an amount that the ledger does not also hold. An
`event_payments` row, a `membership_renewals` fee, or a `donations` row is a
*business fact*; the ledger is the *accounting fact*. Both exist and are linked;
when they disagree, the ledger wins and a reconciliation item is raised.

---

## 2. Aggregate roots and entities

| Aggregate root | Entities | Tables |
| --- | --- | --- |
| `ChartOfAccount` | — | `chart_of_accounts` |
| `FinancialFund` | — | `financial_funds` |
| `FiscalPeriod` | budgets, journal entries | `fiscal_periods`, `budgets`, `budget_lines` |
| `JournalEntry` | lines, reversal link | `journal_entries`, `journal_entry_lines` |
| `FinancialTransaction` | expense detail, approvals | `financial_transactions`, `expenses`, `approvals`, `approval_policies` |
| `PaymentIntent` | transactions, refunds, webhooks | `payment_intents`, `payment_transactions`, `payment_refunds`, `payment_webhook_events`, `exchange_rates` |
| `Donation` | receipt | `donations`, `donation_receipts` |
| `DonationCampaign` | goals | `donation_campaigns`, `fundraising_goals` |
| `Pledge` | installments | `pledges`, `pledge_installments` |
| `Reconciliation` | items | `reconciliations`, `reconciliation_items` |
| `ScholarshipProgramme` | applications | `scholarship_programmes`, `scholarship_applications` |

```mermaid
erDiagram
    chart_of_accounts ||--o{ journal_entry_lines : posts_to
    financial_funds ||--o{ journal_entry_lines : restricts
    fiscal_periods ||--o{ journal_entries : contains
    fiscal_periods ||--o{ budgets : plans
    budgets ||--o{ budget_lines : details
    journal_entries ||--o{ journal_entry_lines : contains
    financial_transactions ||--o| journal_entries : produces
    financial_transactions ||--o| expenses : details
    financial_transactions ||--o{ approvals : requires
    payment_intents ||--o{ payment_transactions : settles
    payment_transactions ||--o{ payment_refunds : refunded_by
    payment_transactions ||--o{ payment_webhook_events : confirmed_by
    payment_intents ||--o| donations : realises
    donation_campaigns ||--o{ donations : receives
    donation_campaigns ||--o{ fundraising_goals : targets
    pledges ||--o{ pledge_installments : schedules
    pledge_installments ||--o| donations : pays
    donations ||--o| donation_receipts : receipts
    reconciliations ||--o{ reconciliation_items : matches
    scholarship_programmes ||--o{ scholarship_applications : receives
    scholarship_programmes }o--|| financial_funds : funded_by
```

---

## 3. Accounting model

### 3.1 Chart of accounts

| `account_type` | `normal_balance` | Examples (seeded, editable by Treasurer with `finance.account.manage`) |
| --- | --- | --- |
| `asset` | debit | `1000` Cash on hand, `1010` Bank – BDT, `1020` Bank – foreign currency, `1100` Payment provider clearing, `1200` Accounts receivable, `1300` Prepaid expenses |
| `liability` | credit | `2000` Accounts payable, `2100` Deferred event revenue, `2200` Refund liability |
| `equity` | credit | `3000` Unrestricted net assets, `3010` Opening balance equity |
| `income` | credit | `4000` Membership income, `4010` Event income, `4020` Donation income (unrestricted), `4021` Donation income (restricted), `4030` Scholarship fund contributions, `4040` Investment income, `4050` Other income |
| `expense` | debit | `5000` Programme expenses, `5010` Event expenses, `5020` Administrative expenses, `5030` Scholarship awards, `5040` Bank charges, `5050` Foreign exchange loss |

Rules:

- `chart_of_accounts.account_code` is unique, four-digit, grouped by type; new
  codes must fall inside their type's range and never reuse a retired code.
- An account with posted lines cannot change `account_type`, `normal_balance`,
  or `account_code`; only `name`, `description`, and `is_active` may change.
- Inactive accounts cannot receive new lines; existing lines keep the account.
- Fund-specific reporting uses `journal_entry_lines.fund_id`, not separate
  accounts (a restricted donation and an unrestricted donation to the same
  purpose both credit `4020`/`4021` and are separated by fund).
- Cost-centre dimensions `department_id` and `chapter_id` are optional columns
  on lines; they never affect the balance, only reporting.

### 3.2 Double-entry invariants (database-enforced where possible)

| # | Invariant | Enforcement |
| --- | --- | --- |
| INV-01 | For every `journal_entries` row with `status = posted`, `SUM(debit_amount) = SUM(credit_amount)` and both equal `total_debit`/`total_credit`. | Transactional service check + posting-time recheck + nightly integrity job that raises `ledger_imbalance`. |
| INV-02 | Every `journal_entry_lines` row has exactly one of debit/credit > 0 and the other = 0; both non-negative. | Check constraints `journal_entry_lines_one_sided_check`, `journal_entry_lines_non_negative_check`. |
| INV-03 | A journal entry has at least two lines. | Service check; DB trigger on transition to `posted`. |
| INV-04 | Posted entries are immutable: no UPDATE or DELETE of header amounts/dates or of any line. Only `status` may change to `reversed`, and only through the reversal service. | Append-only application paths + DB triggers `journal_entries_posted_immutable`, `journal_entry_lines_posted_immutable`. |
| INV-05 | Reversal mirrors the original exactly (debits↔credits, same accounts, funds, dimensions), references `reversal_of_entry_id`, and both entries are `posted`. | Reversal service + check on totals. |
| INV-06 | A correcting entry is a new, balanced entry; it never edits the original. | INV-04. |
| INV-07 | Entries are only posted inside an open fiscal period. | Posting service checks `fiscal_periods.status IN ('open','closing')`; `locked`/`closed` refuses posting. |
| INV-08 | Money is `numeric.Decimal` with 4 decimal places internally, rounded to 2 for BDT presentation using half-away-from-zero. | `table.Decimal(...,18,4)` on amounts; `numeric.Decimal` in Go. |
| INV-09 | Base currency is BDT. Any foreign-currency entry stores original currency, original amount, `exchange_rate`, and `base_amount` computed at posting. | Columns on entries, lines, transactions, payments, donations. |
| INV-10 | The sum of all posted debit balances equals the sum of all posted credit balances, globally, at all times. | Trial-balance report + nightly check. |

### 3.3 Posting examples

Donation of BDT 10,000 to the scholarship fund (restricted), received via
provider clearing:

| Account | Debit | Credit | Fund |
| --- | --- | --- | --- |
| `1100` Payment provider clearing | 10,000.00 | 0 | — |
| `4021` Donation income (restricted) | 0 | 10,000.00 | Scholarship Fund |

Settlement from provider to bank (fee 200):

| Account | Debit | Credit |
| --- | --- | --- |
| `1010` Bank – BDT | 9,800.00 | 0 |
| `5040` Bank charges | 200.00 | 0 |
| `1100` Payment provider clearing | 0 | 10,000.00 |

Event ticket sale of BDT 2,000 for an event that has not happened:

| Account | Debit | Credit |
| --- | --- | --- |
| `1100` Payment provider clearing | 2,000.00 | 0 |
| `2100` Deferred event revenue | 0 | 2,000.00 |

Revenue recognition at event completion:

| Account | Debit | Credit |
| --- | --- | --- |
| `2100` Deferred event revenue | 2,000.00 | 0 |
| `4010` Event income | 0 | 2,000.00 |

Refund of a donation (full):

| Account | Debit | Credit | Fund |
| --- | --- | --- | --- |
| `4021` Donation income (restricted) | 10,000.00 | 0 | Scholarship Fund |
| `2200` Refund liability | 0 | 10,000.00 | — |

Then settlement of the refund:

| Account | Debit | Credit |
| --- | --- | --- |
| `2200` Refund liability | 10,000.00 | 0 |
| `1100` Payment provider clearing | 0 | 10,000.00 |

Restricted fund release when a scholarship is awarded (BDT 25,000):

| Account | Debit | Credit | Fund |
| --- | --- | --- | --- |
| `5030` Scholarship awards | 25,000.00 | 0 | Scholarship Fund |
| `1010` Bank – BDT | 0 | 25,000.00 | — |

---

## 4. Business rules

### Chart, funds, periods, budgets

| ID | Rule |
| --- | --- |
| BR-FIN-001 | Only `finance.account.manage` (Treasurer) may create or deactivate accounts. Account codes are unique and immutable once used. |
| BR-FIN-002 | `financial_funds.fund_type` ∈ {`unrestricted`, `restricted`, `endowment`}. A restricted fund has `restriction_notes` and, where applicable, a `donor_user_id` and `restriction_expires_on`. |
| BR-FIN-003 | Spending from a restricted fund requires lines that debit an expense account **and** carry that `fund_id`; the fund balance must not go negative (`restricted_fund_overdrawn`). |
| BR-FIN-004 | Unrestricted funds may absorb any operating income/expense. Transfers between funds are balanced entries (`finance.fund.transfer`) with a written purpose and approval. |
| BR-FIN-005 | Fiscal periods follow DEC-08: the association configures `fiscal_year_start_month` (default July). Periods are generated for the year, must not overlap, and move `open` → `closing` → `closed` → `locked`. |
| BR-FIN-006 | Posting into a `closing` period is allowed only with `finance.period.override` and is flagged; posting into `closed`/`locked` is refused. Closing a period requires all entries posted or reversed and all reconciliations balanced or explained. |
| BR-FIN-007 | Reopening a `closed` period requires two approvers (`finance.period.reopen`) and an audit reason; `locked` is never reopened. |
| BR-FIN-008 | Budgets are per fiscal period, optional department/chapter/fund dimension, with lines mapped to expense/income accounts. `budgets.status`: `draft`, `submitted`, `approved`, `rejected`, `closed`. |
| BR-FIN-009 | Budget approval needs `finance.budget.approve` and the approver must not be the creator. Actuals are computed from posted lines tagged with the same dimension; `budget_lines.actual_amount` is a cache refreshed on posting. |
| BR-FIN-010 | Spending above a budget line by more than the configured tolerance (default 10%) raises `budget_overrun` and requires `finance.budget.override` on the expense approval. It never blocks posting automatically. |

### Journal entries and transactions

| ID | Rule |
| --- | --- |
| BR-FIN-011 | Every financial effect is a `journal_entries` row with ≥2 `journal_entry_lines`, balanced (INV-01..03). |
| BR-FIN-012 | `journal_entries.status`: `draft`, `pending_approval`, `approved`, `posted`, `rejected`, `reversed`. Only `posted` affects balances. |
| BR-FIN-013 | `financial_transactions` is the operational request layer (income, expense, transfer, donation, event income, membership fee, refund, adjustment). It carries the business description, counterparty, and approval chain, and produces exactly one journal entry on approval. |
| BR-FIN-014 | Approval applies to the transaction or, for manual journal entries, to the entry. A transaction cannot be approved without an approver and a posted entry cannot exist without an approved transaction (except system postings, see BR-FIN-020). |
| BR-FIN-015 | **Maker-checker:** `created_by ≠ approved_by` at every approval level. A person who prepared, reviewed, or adjusted a transaction may not be its final approver. Violations return `MAKER_CHECKER_VIOLATION`. |
| BR-FIN-016 | Multi-level approval is configuration (`approval_policies`): thresholds by amount and currency, required levels, and role per level. Defaults (DEC-07 provisional): ≤ BDT 10,000 one approver; 10,001–100,000 two levels (Finance Reviewer, Treasurer); > 100,000 three levels (Reviewer, Treasurer, President). |
| BR-FIN-017 | An approval level is `approvals` with `(approvable_type, approvable_id, approval_level)` unique. Approving level *n* requires level *n−1* approved; rejection at any level terminates the chain. |
| BR-FIN-018 | Rejection requires a reason and returns the transaction to `draft` (editable) or `rejected` (terminal). Resubmission after edits restarts the chain at level 1, preserving prior approvals as history. |
| BR-FIN-019 | Temporary elevated approval rights (`role_assignments.expires_at`) are honoured only until expiry; expired assignments cannot approve. |
| BR-FIN-020 | System-generated postings (provider fee, FX difference, deferred revenue release, donation confirmation) bypass the human chain but must be produced by a registered system posting rule with a fixed account mapping, and are marked `source_type` accordingly. They still balance, are immutable, and are audited. |
| BR-FIN-021 | Posting is a single transaction: validate balance → validate period → write entry `posted` → write lines → update transaction status → update budget actuals → write outbox `JournalEntryPosted` → audit. Any failure rolls back everything. |
| BR-FIN-022 | A posted entry may only be reversed. Reversal requires `finance.transaction.reverse`, a reason, and an approval chain matched to the original amount. The original keeps its data; `reversing_entry_id` and `reversal_of_entry_id` link the pair, and the original status becomes `reversed`. |
| BR-FIN-023 | Reversal cannot be partial: a partial correction is a new correcting entry for the delta, referencing the original in `description` and `source_id`. |
| BR-FIN-024 | Entry numbers are sequential per fiscal year (`JE-2026-000123`), generated under a row lock on the period counter; gaps are not permitted. Transaction numbers follow `TX-2026-000123`. |
| BR-FIN-025 | Idempotency: every externally-triggered posting carries an `idempotency_key` unique per source; replay returns the existing entry. |
| BR-FIN-026 | Deleting a transaction is allowed only in `draft` with no approvals; deleting a journal entry is never allowed. |

### Payments, receipts, reconciliation

| ID | Rule |
| --- | --- |
| BR-FIN-027 | Payment providers sit behind a `PaymentProvider` interface (create intent, confirm, refund, verify webhook, parse event). Provider names are data (`payment_intents.provider`), not code branches in domain logic (DEC-12). |
| BR-FIN-028 | `payment_intents` is created with a server-computed amount and currency; the client may not supply amounts. Amount must match the originating business object (donation, registration, membership renewal, pledge installment) or the intent is rejected. |
| BR-FIN-029 | One intent may have several `payment_transactions` (retries) but only one `succeeded` charge for the same purpose; duplicate success returns the existing transaction (idempotent). |
| BR-FIN-030 | Webhooks are verified by signature against the provider secret, stored in `payment_webhook_events` with the provider event id unique per provider, and processed idempotently. A duplicate event is recorded with `status = duplicate` and changes nothing. |
| BR-FIN-031 | A browser redirect never confirms payment. Confirmation comes from a verified webhook or reconciliation. Until then the business object stays `pending`. |
| BR-FIN-032 | Failed payments record the failure reason, increment attempts, and allow a retry within the intent's lifetime; after expiry the intent is `expired` and the business object is cancelled or waitlisted per its domain rules. |
| BR-FIN-033 | Refunds require `payment_refunds` with reason, amount ≤ captured amount minus prior refunds, and an approval chain by amount (`finance.refund.approve`). A refund posts a reversal/refund entry (see §3.3) and updates the business object. |
| BR-FIN-034 | Partial refunds are allowed for event tickets (per policy) and donations only with Treasurer approval; the platform never nets a refund against a new charge. |
| BR-FIN-035 | Receipts (`donation_receipts`) are issued automatically for confirmed donations, numbered sequentially (`RCPT-2026-000123`), immutable, and re-issuable only as a new version that voids the prior one (`status = voided`). A receipt shows donor name (or "Anonymous donor" when `donations.is_anonymous`), amount, currency, date, campaign, and verification code. |
| BR-FIN-036 | Reconciliation matches provider settlement reports to `payment_transactions` and the `1100` clearing account per settlement date. `reconciliations.status`: `open`, `in_progress`, `balanced`, `discrepancy`, `closed`. |
| BR-FIN-037 | Unmatched items become `reconciliation_items` with a reason (`missing_in_ledger`, `missing_at_provider`, `amount_mismatch`, `fee_mismatch`, `duplicate`). A reconciliation cannot be `closed` while any item is unmatched (`reconciliation_incomplete`). |
| BR-FIN-038 | Exchange rates are stored per pair and effective date (`exchange_rates`), sourced from the configured rate provider or manual entry by the Treasurer. A posting uses the rate effective on the transaction date; changing a rate never rewrites posted entries. |
| BR-FIN-039 | Foreign-currency receipts store `currency`, `amount`, `exchange_rate`, `amount_base`; the rate used is copied onto the journal entry so the historical rate is provable. FX differences on settlement post to `5050`. |
| BR-FIN-040 | Card data, provider secrets, and bank credentials are never stored in PAAN tables. Only provider references (`provider_intent_id`, `provider_transaction_id`) and non-sensitive response metadata are kept. |

### Donations, campaigns, pledges

| ID | Rule |
| --- | --- |
| BR-FIN-041 | A donation may be made by a member or a guest (`donor_user_id` nullable), is always tied to a fund, and optionally to a campaign. Amount > 0, currency ISO-4217. |
| BR-FIN-042 | `donations.status`: `pending`, `confirmed`, `failed`, `refunded`, `partially_refunded`, `cancelled`. Only `confirmed` donations produce income, receipts, and campaign totals. |
| BR-FIN-043 | Donor anonymity (DEC-06) is donor-selectable and enforced at presentation: `is_anonymous = true` hides the name in public campaign pages, reports, and receipts ("Anonymous donor"), but the ledger and auditor view retain the true donor for compliance. |
| BR-FIN-044 | Recurring donations are modelled as pledges with installments; each successful installment creates a `donations` row linked to `pledge_installment_id`. There is no separate recurring-charge engine. |
| BR-FIN-045 | Campaign status: `draft`, `pending_approval`, `active`, `paused`, `completed`, `cancelled`. Campaigns have a goal amount and optional window; `raised_amount` is a cache of confirmed donations, never manually editable. |
| BR-FIN-046 | A campaign may only receive donations while `active`; donations in flight when a campaign closes still confirm and post, but no new intents are created. |
| BR-FIN-047 | Pledges: `pledged_amount`, `installment_count`, `frequency`; installments are generated at creation with due dates. `pledges.status`: `draft`, `active`, `fulfilled`, `defaulted`, `cancelled`. |
| BR-FIN-048 | An installment overdue by more than `pledge_grace_days` (default 30) marks the installment `overdue` and the pledge `defaulted` if two consecutive installments are overdue; the donor is notified and may resume, which reactivates the pledge. |
| BR-FIN-049 | A pledge's `fulfilled_amount` equals the sum of paid installments; the pledge becomes `fulfilled` when paid ≥ pledged (over-payment is allowed and posted as donation income with a note). |
| BR-FIN-050 | Donation refunds follow BR-FIN-033; the campaign's `raised_amount` and the fund balance decrease accordingly, and the receipt is voided (a new receipt is not issued for a refund). |

### Scholarships (PA-17)

| ID | Rule |
| --- | --- |
| BR-FIN-051 | A scholarship programme is funded by exactly one restricted fund, has an award amount, a slot count, eligibility criteria, and an application window. Programme status: `draft`, `open`, `closed`, `awarding`, `completed`, `cancelled`. |
| BR-FIN-052 | Applications are reviewed by a scholarship committee (`scholarship.review`); an award decision requires `scholarship.award` and must not be made by an applicant's declared relative. |
| BR-FIN-053 | Awarding creates an expense transaction (`source_type = scholarship_award`) debiting `5030` against the restricted fund; the award cannot exceed the fund's available balance (`restricted_fund_insufficient`). |
| BR-FIN-054 | Disbursement follows the standard approval chain; the award is only paid after posting, and the applicant is notified with the amount and reference. |

### Reporting and audit

| ID | Rule |
| --- | --- |
| BR-FIN-055 | Reports: trial balance, income & expenditure, balance sheet, fund statement (restricted/unrestricted movements), budget vs actual, donation summary by campaign/fund/donor, event profitability, chapter statement, pledge aging, reconciliation status. All derive from posted entries only. |
| BR-FIN-056 | Report exports (CSV/XLSX/PDF) are generated asynchronously (`report_exports`), stored privately, expire after 7 days, and record the requesting user and parameters. |
| BR-FIN-057 | Auditors (`audit.view`, `finance.report.view`) have read-only access to every finance table and report, including donor identity on anonymous donations, with access itself audited. |
| BR-FIN-058 | Every state change on a transaction, entry, refund, campaign, pledge, fund, budget, period, and reconciliation writes `audit_logs` with before/after values, actor, request id, and approval reference. |
| BR-FIN-059 | Financial records are retained permanently for posted entries and receipts; drafts may be purged after 24 months. Deleting a user never deletes their donations or receipts — donor identity is anonymised only where law permits, and the ledger keeps `donor_user_id` as a tombstone reference. |
| BR-FIN-060 | The finance domain publishes `JournalEntryPosted` only after commit (transactional outbox), and consumers must be idempotent on `entry_id`. |

---

## 5. State machines

### 5.1 Financial transaction (baseline PA-14 approval diagram)

```mermaid
stateDiagram-v2
    [*] --> draft: created
    draft --> pending_review: submitted
    pending_review --> pending_approval: review passed
    pending_review --> draft: returned for changes
    pending_approval --> pending_approval: level approved (next level)
    pending_approval --> approved: final approval
    pending_review --> rejected: rejected
    pending_approval --> rejected: rejected
    approved --> posted: posting service
    posted --> reversed: reversal posted
    rejected --> [*]
    reversed --> [*]
```

| # | From → To | Actor | Permission | Event | Audit |
| --- | --- | --- | --- | --- | --- |
| F1 | ∅ → `draft` | Finance officer / any posting originator | `finance.transaction.create` | `FinancialTransactionDrafted` | no |
| F2 | `draft` → `pending_review` | Creator | ownership + `finance.transaction.submit` | `FinancialTransactionSubmitted` | yes |
| F3 | `pending_review` → `pending_approval` | Finance reviewer | `finance.transaction.review` | `FinancialTransactionReviewed` | yes |
| F4 | `pending_review` → `draft` | Reviewer | `finance.transaction.review` | `FinancialTransactionReturned` | yes, reason |
| F5 | `pending_approval` → `pending_approval` | Approver at level n | `finance.transaction.approve` | `FinancialTransactionLevelApproved` | yes |
| F6 | `pending_approval` → `approved` | Final approver | `finance.transaction.approve` | `FinancialTransactionApproved` | yes |
| F7 | `pending_review`/`pending_approval` → `rejected` | Reviewer/approver | review/approve | `FinancialTransactionRejected` | yes, reason |
| F8 | `approved` → `posted` | Posting service (system, on behalf of approver) | system | `JournalEntryPosted` | yes |
| F9 | `posted` → `reversed` | Finance officer with approval | `finance.transaction.reverse` | `JournalEntryReversed` | yes |

Guards: F5 requires the previous level approved and `actor ≠ created_by` and
`actor` not in the reviewer set (BR-FIN-015); F6 requires the final configured
level; F8 requires a balanced draft entry and an open period.

### 5.2 Journal entry (`journal_entries.status`)

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> pending_approval: manual entry submitted
    pending_approval --> approved: approved
    pending_approval --> rejected: rejected
    approved --> posted: posted
    draft --> posted: system posting rule
    posted --> reversed: reversal entry
    rejected --> [*]
    reversed --> [*]
```

### 5.3 Donation (baseline 9.2 workflow)

```mermaid
sequenceDiagram
    autonumber
    actor D as Donor
    participant P as PAAN (Donations)
    participant PP as Payment Provider
    participant F as Finance Ledger
    D->>P: choose campaign / amount / anonymity
    P->>P: validate fund + campaign + amount
    P->>PP: create payment intent (server amount)
    PP-->>P: provider intent + checkout URL
    P-->>D: redirect to hosted checkout
    D->>PP: pay
    PP-->>P: signed webhook (charge succeeded)
    P->>P: verify signature + idempotency
    P->>F: post balanced journal entry (Dr clearing / Cr income, fund)
    F-->>P: entry posted
    P->>P: donation = confirmed, campaign totals updated
    P->>P: issue immutable receipt
    P-->>D: confirmation + receipt
    Note over P,PP: Browser success page is never treated as confirmation
```

Donation status transitions: `pending` → `confirmed` (verified payment) |
`failed` (final failure) | `cancelled` (expired/abandoned); `confirmed` →
`refunded` | `partially_refunded` (approved refund). `failed` → `pending` only
via a new intent.

### 5.4 Pledge and installment

Pledge: `draft` → `active` → `fulfilled` | `defaulted` | `cancelled`;
`defaulted` → `active` on resumed payment. Installment: `scheduled` → `paid` |
`overdue` | `waived`; `overdue` → `paid` on late payment.

### 5.5 Reconciliation and period

Reconciliation: `open` → `in_progress` → `balanced` | `discrepancy`;
`discrepancy` → `in_progress` (items resolved) → `balanced`; `balanced` →
`closed`. Fiscal period: `open` → `closing` → `closed` → `locked` (one-way
except the audited reopen of `closed` → `open`).

---

## 6. Domain events

### Emitted

| Event | Consumers |
| --- | --- |
| `FinancialTransactionDrafted/Submitted/Reviewed/Approved/Rejected` | notifications (approvers, creator), audit |
| `JournalEntryPosted` | reporting, audit, analytics, budget cache |
| `JournalEntryReversed` | reporting, audit, notifications (treasurer) |
| `PaymentIntentCreated`, `PaymentSucceeded`, `PaymentFailed`, `PaymentExpired` | events (registration confirmation), membership (renewal), donations, notifications |
| `PaymentRefunded` / `PaymentPartiallyRefunded` | events, donations, notifications |
| `DonationReceived` | finance (posting), campaign totals, notifications (thank-you), recognition (major donor prompts) |
| `DonationRefunded` | campaign totals, notifications, audit |
| `PledgeCreated`, `PledgeInstallmentPaid`, `PledgeDefaulted` | notifications, finance, analytics |
| `DonationReceiptIssued` / `DonationReceiptVoided` | notifications, audit |
| `ReconciliationCompleted` / `ReconciliationDiscrepancyFound` | treasurer alerts, audit |
| `FiscalPeriodClosed` | reporting (freeze), audit |
| `BudgetApproved` / `BudgetOverrun` | department/chapter leadership, notifications |
| `ScholarshipAwarded` / `ScholarshipApplicationDecided` | notifications, recognition, analytics |

### Consumed

| Event | Source | Reaction |
| --- | --- | --- |
| `AlumniVerified` | membership | No ledger entry; enables member fee schedules. |
| `MembershipActivated`/`MembershipRenewed` | membership | Creates a membership fee transaction (`membership_fee`) when the type's fee > 0, linking `membership_id`. |
| `EventRegistered` (paid) / `EventCancelled` | events | Creates deferred revenue and, on cancellation, refund intents with full-refund policy. |
| `EventCompleted` | events | Releases deferred event revenue to income (system posting rule). |
| `ChapterArchived` | chapters | Blocks new chapter-tagged postings; requires closing transfer. |
| `UserDeletionCompleted` | identity | Anonymises donor display fields where permitted; ledger and receipts retained. |

---

## 7. Data ownership

| Data | Creator | Finance Reviewer | Treasurer | President | Auditor | Others |
| --- | --- | --- | --- | --- | --- | --- |
| Chart of accounts | — | R | RW | R | R | — |
| Funds | — | R | RW | R | R | — |
| Fiscal periods / budgets | — | R | RW / approve | R | R | — |
| Transactions | RW (own draft) | R + review | R + approve | R + approve above threshold | R | — |
| Journal entries | system | R | R | R | R | — |
| Payments/intents | system | R | R | R | R | originator sees own status |
| Donations (donor identity) | donor sees own | R | R | R | R | anonymous to public |
| Receipts | donor sees own | R | R | R | R | public verification by code only |
| Reports | requester | R | R | R | R | scoped dept/chapter summaries |
| Reconciliation | — | RW | RW | R | R | — |

Baseline rule 4 is the defining constraint: **financial transaction records are
never editable by ordinary administrators** — only the Treasurer and finance
roles can act, and only through approval and posting. Rule 5: posted entries and
audit are tamper-resistant. Rule 6: retention and anonymisation per BR-FIN-059.

---

## 8. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| Webhook arrives twice | `payment_webhook_events` unique on `(provider, provider_event_id)`; second is recorded `duplicate` and ignored. |
| Webhook arrives before the intent transaction commits | Handler retries with backoff and a lookup by `provider_intent_id`; unresolved events stay `failed` and alert monitoring. |
| Amount mismatch between ledger and provider settlement | Reconciliation item `amount_mismatch`; the clearing account balance is not adjusted manually — a fee/FX entry is posted after investigation. |
| Approval by the creator attempted via direct API | `MAKER_CHECKER_VIOLATION`; security event recorded. |
| Approver's role expires mid-chain | Their approval stands if made while valid; later levels re-evaluate current assignments. |
| Period closes with an in-flight approval | Posting fails; entry stays `approved` and is posted into the next open period after the treasurer re-dates it with an audit note. |
| Reversal of a reversal | Not allowed; a new correcting entry is required (`REVERSAL_OF_REVERSAL_FORBIDDEN`). |
| Refund exceeds captured amount | Rejected (`REFUND_EXCEEDS_CAPTURED`). |
| Provider outage during checkout | Intent expires; business object cancels or waitlists; no ledger entry is created. |
| Donor claims a payment that never arrived | Reconciliation/manual investigation; only a verified provider transaction creates a donation. |
| Duplicate donation from a double-click | Idempotency key on the intent plus `UNIQUE (payment_intent_id)` on donations; the second request returns the first. |
| Restricted fund overspend | Posting refused; the treasurer must release funds or reclassify with approval. |
| Negative budget | Rejected; budgets and lines are non-negative. |
| Currency not supported by provider | Intent creation refused with `CURRENCY_UNSUPPORTED`; the donor is offered BDT. |
| Manual journal entry with a single line | Rejected at validation (`UNBALANCED_ENTRY`); nothing is written. |
| Ledger integrity job finds an imbalance | The platform freezes posting (`finance.posting_frozen` flag), alerts treasurer and auditor; investigation before unfreeze. |
| Anonymous donor requests a receipt | Receipt is issued with "Anonymous donor" and delivered privately to the donor's email; the ledger still records the donor id. |
| Scholarship award exceeds available fund | `restricted_fund_insufficient`; award cannot be approved until funds are available. |

Error codes: `UNBALANCED_ENTRY`, `PERIOD_CLOSED`, `MAKER_CHECKER_VIOLATION`,
`APPROVAL_LEVEL_OUT_OF_ORDER`, `TRANSACTION_NOT_APPROVED`,
`POSTED_ENTRY_IMMUTABLE`, `REVERSAL_OF_REVERSAL_FORBIDDEN`,
`RESTRICTED_FUND_OVERDRAWN`, `RESTRICTED_FUND_INSUFFICIENT`,
`REFUND_EXCEEDS_CAPTURED`, `CURRENCY_UNSUPPORTED`,
`RECONCILIATION_INCOMPLETE`, `DUPLICATE_PAYMENT_EVENT`, `BUDGET_NEGATIVE`,
`BUDGET_OVERRUN`, `IDEMPOTENCY_KEY_REUSED`.

---

## 9. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-14 chart of accounts | §3.1, BR-FIN-001/002 |
| PA-14 double-entry general ledger | §3.2, BR-FIN-011..013, INV-01..10 |
| PA-14 fund management (restricted/unrestricted) | BR-FIN-002..004 |
| PA-14 budgeting | BR-FIN-005..010 |
| PA-14 income/expenses | BR-FIN-013, §3.3 |
| PA-14 approvals / multi-level | BR-FIN-014..019, §5.1, DEC-07 |
| PA-14 financial reports | BR-FIN-055/056 |
| PA-15 donation campaigns and contributions | BR-FIN-041..046, §5.3 |
| PA-15 receipts and refunds | BR-FIN-033..035, 050 |
| PA-16 pledges, targets, reconciliation | BR-FIN-036..039, 047..049 |
| PA-17 scholarships | BR-FIN-051..054 |
| PA-24 audit | BR-FIN-057..060 |
| PA-25 payment integration, idempotent webhooks | BR-FIN-027..032, 040 |
| Immutability + reversal | BR-FIN-021..026, INV-04/05 |
| BDT base + FX | BR-FIN-038/039, INV-09 |
| Maker-checker | BR-FIN-015, F5 guard |
