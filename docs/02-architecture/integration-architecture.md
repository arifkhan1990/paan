# PAAN — Integration Architecture

Scope: how PAAN talks to the outside world — payments, email, storage, a future authorised
academic verification channel, and external API consumers — without letting any provider's
shape leak into the domain.

Related: [`domain-architecture.md`](domain-architecture.md) §6 (webhook intake and outbox),
[`../05-api/api-conventions.md`](../05-api/api-conventions.md) (wire conventions),
[`../07-security/threat-model.md`](../07-security/threat-model.md).

---

## 1. Principles

| # | Principle | Consequence |
| --- | --- | --- |
| I-01 | **Ports and adapters.** A domain depends on an interface it owns; providers implement it. | `payments.Provider`, `storage` disks, `academic.Channel`; no provider SDK import outside the adapter package |
| I-02 | **The provider is not the source of truth.** PAAN's records are authoritative; provider state is evidence. | A payment is confirmed by a verified notification *and* recorded in PAAN's ledger; the provider dashboard is never the books |
| I-03 | **Every inbound message is verified before it is believed.** | Signature check on raw bytes, replay protection, payload stored, then translated to a domain fact |
| I-04 | **Every outbound call is idempotent or safely retryable.** | Deterministic idempotency keys derived from the domain fact; timeouts on every call |
| I-05 | **Integration failures are business states, not exceptions.** | `pending`, `failed`, `unmatched`, `dead` are first-class, reportable states |
| I-06 | **No sensitive payment data touches PAAN.** | Provider-hosted checkout or tokenisation only; no PAN/CVV storage, ever |
| I-07 | **Secrets live in the environment, read once in `services.New`.** | Never in code, docs, seeds, logs, or fixtures |

## 2. Adapter layout

```
payments/
├── payments.go        Provider interface, IntentRequest/Intent/Refund, Event, errors
├── registry.go        provider lookup by key from settings/env (DEC-12)
├── sandbox/           deterministic fake provider used by tests and local dev
└── <provider>/        adapter: HTTP client, signature verification, payload mapping

mails/                 mailables (framework mail)
notifications/         notification definitions (framework notifications)
documents/             private document policy: validation, storage keys, temporary URLs
academic/              registry rules + Channel interface for authorised verification
support/idempotency    idempotency helper used by adapters and handlers
```

Wiring happens once:

```go
// services/services.go
type Services struct {
	Payments payments.Provider
	Academic academic.Channel   // nil/disabled until configured
	// storage, mail, cache, queue come from the framework, not from here
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Payments: payments.FromConfig(env),
		Academic: academic.FromConfig(env),
	}
}
```

Tests replace the field on the services the client context returns — the framework
documented approach for external systems (`docs/testing.md`, "Replacing dependencies").

## 3. Payments

### 3.1 Interface

```go
package payments

type Provider interface {
	// Name is the stable key used in records and routes: "sandbox", "sslcommerz", "stripe", …
	Name() string

	// CreateIntent creates or returns a provider-side payment for a PAAN payment intent.
	// IdempotencyKey must be deterministic for the domain fact (e.g. "donation:<uuid>").
	CreateIntent(ctx context.Context, req IntentRequest) (Intent, error)

	// Refund requests a full or partial refund against a provider transaction.
	Refund(ctx context.Context, req RefundRequest) (RefundResult, error)

	// ParseWebhook verifies the signature over the raw body and returns normalised events.
	// It must reject an invalid signature with ErrInvalidSignature.
	ParseWebhook(ctx context.Context, headers http.Header, body []byte) ([]Event, error)

	// FetchSettlement returns provider-side transactions for a window, for reconciliation.
	FetchSettlement(ctx context.Context, window SettlementWindow) ([]SettlementLine, error)
}

type IntentRequest struct {
	AmountMinor        int64      // provider minor units of Currency
	Currency           string     // ISO 4217
	BaseAmount         decimal    // BDT equivalent computed at capture
	ExchangeRate       decimal
	Reference          string     // PAAN payment_intent UUID
	IdempotencyKey     string
	Description        string
	CustomerEmail      string
	ReturnURL, CancelURL string
	Metadata           map[string]string
}

type Event struct {
	ProviderEventID string
	Kind            EventKind // payment_succeeded, payment_failed, refund_succeeded, dispute_opened
	ProviderTxnID   string
	Reference       string    // PAAN payment_intent UUID
	AmountMinor     int64
	Currency        string
	OccurredAt      time.Time
	Raw             json.RawMessage
}
```

Provider-specific states are mapped in the adapter; the domain only ever sees
`PaymentConfirmed`, `PaymentFailed`, `PaymentRefunded`, `PaymentDisputed` and the ledger.

### 3.2 Payment lifecycle

```mermaid
sequenceDiagram
  participant U as Donor / member
  participant W as PAAN web
  participant A as actions (giving / events / membership)
  participant DB as PostgreSQL
  participant P as Payment provider
  participant WH as /api/v1/webhooks/payments/{provider}

  U->>W: Start donation (amount, currency, anonymity)
  W->>A: CreateDonation
  A->>DB: BEGIN: donations(pending) + payment_intents(pending, idempotency_key) + outbox
  A->>DB: COMMIT
  A->>P: CreateIntent(idempotency_key)
  P-->>A: checkout URL + provider txn id
  A->>DB: payment_intents.status = awaiting_provider
  A-->>W: redirect URL
  W-->>U: provider-hosted checkout
  U->>P: pays
  P->>WH: signed webhook (payment_succeeded)
  WH->>WH: verify signature (raw body), store webhook_events (unique provider_event_id)
  WH->>DB: BEGIN: payment_transactions(confirmed) + outbox(PaymentConfirmed)
  WH->>DB: COMMIT
  WH-->>P: 200
  Note over A,DB: listener: DonationReceived → ledger.Post (balanced) + donation_receipts + notify
  U->>W: returns to return_url
  W-->>U: status page reads PAAN state (pending until confirmed)
```

Rules:

- The **return URL never confirms** anything (`PA-12-004`, `PA-15-001`). It only renders state.
- A webhook is accepted only after signature verification on the raw bytes (`r.Body`) and
  duplicate detection on `(provider, provider_event_id)`.
- The webhook handler writes payment state and the outbox in **one** transaction; it does not
  post to the ledger inline. Ledger posting is a consumer, so a ledger outage cannot cause a
  provider retry storm, and a replay cannot double-post (natural key on
  `journal_entries.source_type/source_id`).
- `payment_intents.status`: `draft → pending → awaiting_provider → confirmed | failed | expired
  | cancelled`. Expiry is a scheduled job using `date.Now(ctx)`.

### 3.3 Refunds

```mermaid
sequenceDiagram
  participant F as Finance (maker)
  participant A as actions.RefundDonation
  participant P as Provider
  participant DB as PostgreSQL

  F->>A: refund request (amount, reason) — approval required
  A->>DB: approvals(draft → submitted → approved) [maker ≠ checker]
  A->>P: Refund(idempotency_key = refund:<uuid>)
  P-->>A: accepted / failed
  A->>DB: BEGIN: payment_refunds(processing) + outbox
  A->>DB: COMMIT
  P->>DB: webhook refund_succeeded → payment_refunds(completed) + outbox(DonationRefunded)
  Note over A,DB: consumer: ledger reversal entry + correcting line, receipt void/credit note
```

Partial refunds are supported; each refund has its own idempotency key and its own reversal
entry. A refund cannot exceed the captured amount (validated against
`payment_transactions`).

### 3.4 Reconciliation

- `FetchSettlement` (or a CSV import for providers without an API) produces `SettlementLine`s.
- Matching keys, in order: provider transaction ID → PAAN reference → amount+currency+date
  window.
- `reconciliations` stores the run: window, provider, matched count, unmatched lines, total
  difference, actor, and completion time.
- Unmatched provider money is never silently booked. It lands as an `unmatched` item with an
  ageing report, and finance resolves it by creating the missing donation/expense or disputing.
- Difference must be explainable: the report shows provider total, PAAN total, and the itemised
  bridge.
- Reconciliation is a **required** operational task per fiscal period (DEC-08); its completion
  emits `ReconciliationCompleted` and is audited.

### 3.5 Provider selection and safety

| Concern | Rule |
| --- | --- |
| Which providers | Pluggable per DEC-12 (provisional). Local (Bangladesh) and international providers coexist; a payment intent records the provider used |
| Credentials | Environment only, read in `services.New`, never logged; rotation documented in `09-operations/deployment.md` |
| Card data | Never stored or transmitted through PAAN servers; hosted checkout or tokenisation only |
| Sandbox | `payments/sandbox` implements the interface deterministically for local dev and tests; CI never calls a real provider |
| Failure | Timeouts (connect/read) on every call; provider `5xx` → intent stays `pending`, retried by reconciliation, not by hammering |
| Disputes | Recorded as `payment_disputes` state on the transaction (mapped event), surfaced to finance |

## 4. Email and notifications

The framework provides `mail` and `notifications` with a configurable mailer
(`MAIL_MAILER`, `log` in tests). PAAN adds policy, not a second transport.

| Layer | Responsibility |
| --- | --- |
| `notifications/`, `mails/` | Message definitions: subject, template, variables, channel |
| `notify/` | Decide *whether* to send: category, preference, suppression, rate, digest |
| `notification_templates` | Editable subject/body with declared variables, validated on save |
| `notification_deliveries` | One row per attempt: channel, recipient, template, provider message ID, terminal state |
| Queue job | `jobs.SendNotification` — retries with backoff; permanent failures recorded, not retried |

Rules:

- A member's preference is checked at send time, not at enqueue time, so an opt-out after
  enqueue still suppresses delivery.
- Bounces/complaints from the provider webhook update `notification_deliveries` and suppress the
  address for non-transactional categories.
- Transactional messages (password reset, verification decision, receipt) are exempt from
  marketing preferences but not from the suppression list of hard-bounced addresses — a hard
  bounce requires the member to update the address.
- Every send is attributable to an event or a campaign; there is no ad-hoc inline mail in a
  handler (`PA-21-001`).
- Provider swap = configuration change; the port is the framework mailer.

## 5. Storage and documents

The framework's `storage` package provides disks (`local`, `public`, `s3`, plus configured
custom disks); `FILESYSTEM_DISK` selects the default. PAAN's rules:

| Concern | Rule |
| --- | --- |
| Default disk | Private (`local` in dev, S3-compatible private bucket in production) |
| Public assets | Only CMS media explicitly marked public, on the `public` disk or CDN-fronted bucket |
| Private documents | Verification evidence, receipts, ID scans, exported reports → private disk, keyed by domain and UUID, never by user-supplied filename |
| Access | Authorised handler issues a temporary/signed URL with a short TTL; every issuance is audited for evidence documents |
| Upload validation | Size limit, MIME allow-list, extension allow-list, image decode check; `rule.Image`/`rule.Mimes` at validation; opaque storage keys |
| Image handling | Strip EXIF (including GPS) from public images; generate sized derivatives |
| Deletion | Retention job deletes objects and writes a tombstone row; object deletion is idempotent |
| Backup | Buckets versioned/replicated per `09-operations/backup-recovery.md`; object storage is *not* the backup for financial records — the ledger is |

Local disk in development mirrors the production layout so a path bug is caught before deploy.

## 6. Academic verification channel (future, authorised only)

The baseline forbids scraping and unofficial access. A university-authorised channel is
permitted when it exists, and must be optional.

```go
package academic

// Channel is an authorised source of academic facts. Disabled unless configured.
type Channel interface {
	Name() string
	Lookup(ctx context.Context, req LookupRequest) (LookupResult, error)
}
```

Rules:

- **Disabled by default.** Enabling requires configured credentials, a signed authorisation on
  file, and an association decision recorded (PA-04, DEC-04).
- **Consent is a precondition.** `user_consents` must contain a consent for the specific
  channel and purpose before a lookup; without it the case stays manual.
- **Result is evidence, not truth.** A successful lookup creates `academic_record_sources` entry
  of type `university_authorised` and a reviewable case; a human still decides (the baseline's
  verification model is manual + authorised records).
- **Failure falls back, never blocks.** Timeout or denial → manual document review path.
- **Audited.** Every lookup records requester, subject, timestamp, outcome, and purpose; no bulk
  lookups.
- **Rate-limited and allow-listed.** One lookup per case, per day, unless a supervisor
  overrides with a reason.

## 7. External API consumers

The REST API is the integration boundary (ADR-010). Concretely:

| Concern | Rule |
| --- | --- |
| Contract | `05-api/openapi.yaml`; generated/validated against routes and handlers; divergence fails CI |
| Base path | `/api/v1` |
| Identifiers | Domain UUIDs only; never `users.id` |
| Authentication | Bearer token issued to a member or a service client; stored as SHA-256 hash, never plaintext; per-token scopes |
| Authorization | The same policies as the web app; a token authenticates, it does not authorize |
| Rate limits | Per token and per IP; `429` with `Retry-After` and `X-RateLimit-*` |
| Idempotency | Required header (`Idempotency-Key`) on payments, verification decisions, ballot submission, event registration; replay returns the stored response |
| Correlation | `X-Request-Id` accepted or generated, echoed, and present in every error envelope |
| Errors | Standard envelope; codes are stable and documented centrally |
| Pagination | Page-based for admin listings; cursor for feeds and large directories |
| Versioning | Additive changes within `v1`; breaking changes require `v2` with a deprecation window and `Deprecation`/`Sunset` headers |
| Client categories | Member mobile app (first-party), partner read-only integrations, internal automation; each gets its own token and scope set |
| Audit | Writes through the API are audited exactly like web writes (same action layer) |

**Outbound integrations (partner callbacks)** are not in scope for launch but the design
supports them: an `outbox` consumer posts signed payloads with retries and a dead-letter state,
so adding them later needs no new consistency mechanism.

## 8. Integration test matrix

| Integration | Test approach | What must be proven |
| --- | --- | --- |
| Payments — intent | `payments/sandbox` + `httpclienttest` | Deterministic idempotency key; duplicate create returns the same intent |
| Payments — webhook | `PostBody` with a computed signature (`docs/testing.md`) | Valid accepted, invalid `400`, replay no-op, state + outbox in one transaction |
| Payments — refund | sandbox + time travel | Approval enforced; reversal entries; partial refund math |
| Payments — reconciliation | fixture settlement file | Matched/unmatched classification; totals bridge to zero |
| Email | `mailtest.New` | Sent for the right event, suppressed by preference, logged per attempt |
| Storage | `laraveltest.FakeDisk` | Private default; signed URL required; EXIF stripped |
| Academic channel | fake `academic.Channel` | Disabled by default; consent required; failure falls back to manual |
| External API | contract tests + token scope tests | Contract matches, scopes enforced, idempotency honoured |
