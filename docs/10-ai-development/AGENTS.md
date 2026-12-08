# 10 · AI Development Guide — PAAN

**Purpose:** Strict rules for an AI coding agent working in this repo. Every file you write must comply exactly with the conventions and traceability rules in this document and the baseline (`requierments.md`). When in doubt, consult the installed framework docs first and re-read the baseline.

---

## 1. Project map — where things live

| Top-level package | Purpose | Key sub-packages |
|---|---|---|
| `app/handlers/` | HTTP handlers (Inertia + JSON) — one package per resource, CRUD verbs only | `accounts/`, `profiles/`, `verification/`, `memberships/`, `directory/`, `connections/`, `posts/`, `messages/`, `companies/`, `vacancies/`, `applications/`, `referrals/`, `mentors/`, `mentorship/`, `sessions/`, `events/`, `tickets/`, `registrations/`, `attendance/`, `chapters/`, `chapter-members/`, `chapter-events/`, `ledger-accounts/`, `journal-entries/`, `expenses/`, `approvals/`, `reconciliations/`, `donations/`, `campaigns/`, `pledges/`, `receipts/`, `scholarships/`, `achievements/`, `nominations/`, `committees/`, `elections/`, `ballots/`, `meetings/`, `resolutions/`, `pages/`, `articles/`, `menus/`, `media/`, `notifications/`, `announcements/`, `templates/`, `roles/`, `users/`, `settings/`, `reports/`, `audits/`, `webhooks/` |
| `app/actions/` | Multi-step domain operations, grouped by domain file | `identity.go`, `academic.go`, `membership.go`, `verification.go`, `community.go`, `messaging.go`, `careers.go`, `mentorship.go`, `finance.go`, `governance.go`, `elections.go`, `content.go`, `notifications.go`, `reporting.go` |
| `app/models/` | One file per table-backed model + status string types | `user.go`, `verification_case.go`, `membership.go`, `profile.go`, `alumni_id.go`, … |
| `app/policies/` | One file per resource; returns `auth.Ability` | `roles.go`, `verification.go`, `membership.go`, `profile.go`, `finance.go`, `elections.go`, `governance.go` |
| `app/events/` | Domain event structs (outbox payloads) | `user_registered.go`, `email_verified.go`, `verification_submitted.go`, `alumni_verified.go`, `membership_suspended.go`, `membership_activated.go`, `membership_reinstated.go`, `membership_resigned.go`, `journal_entry_posted.go`, `donation_received.go`, `chapter_created.go`, `election_published.go`, `content_published.go` |
| `app/jobs/` | Queued jobs + `jobs.go` All | — |
| `app/commands/` | Console commands + `commands.go` All + `schedule.go` | — |
| `app/services/` | Services struct + `New(env, app)` + `From(ctx)` | — |
| `app/academic/`, `membership/`, `verification/`, `directory/`, `community/`, `messaging/`, `careers/`, `mentorship/`, `events/`, `chapters/`, `ledger/`, `giving/`, `scholarships/`, `recognition/`, `governance/`, `elections/` | Domain packages with business rules, state machines, transition functions | `domain/`, `events/`, `errors/`, `rules/`, `valueobjects/` |
| `app/support/` | Shared utility: error envelope, request ID, pagination, money helpers, visibility helpers, validation rules | — |
| `app/payments/` | Provider interface + one adapter subpackage per provider | — |
| `app/mails/` / `app/notifications/` | Mailables and notification definitions | — |
| `app/database/migrations/` | All migrations + `migrations.go` | — |
| `app/resources/js/pages/` | Inertia React page components (one per screen) | `dashboard.tsx`, `profile.tsx`, `directory.tsx`, `connections.tsx`, `community.tsx`, `messaging.tsx`, `careers.tsx`, `mentorship.tsx`, `events.tsx`, `chapters.tsx`, `donations.tsx`, `membership.tsx`, `settings.tsx` |
| `app/resources/js/Components/` | Reusable React components | — |
| `app/resources/js/Layouts/` | Page layouts | — |
| `app/resources/js/Types/` | TypeScript type definitions shared across frontend | — |
| `tests/feature/` | Feature and direct component tests using `tests.New(t)` | `*_state_test.go`, `*_authorization_test.go`, `*_regression_test.go`, `security_*_test.go` |
| `tests/contract/` | Contract tests for OpenAPI compatibility | — |
| `tests/load/` | k6/vegeta performance scripts | — |
| `docs/10-ai-development/` | AI agent instructions (this section) | `AGENTS.md`, `coding-standards.md`, `implementation-rules.md`, `definition-of-done.md` |

**Framework API source of truth:** `/home/arifkhan/go/pkg/mod/go.laravel.com@v0.2.0/docs/` — notably `structure.md`, `handlers.md`, `services.md`, `errors.md`, `queues.md`, `deployment.md`. Never invent a framework API. If you are unsure whether a function or struct exists, look it up there before writing code.

---

## 2. Non-negotiable technical conventions (from `docs/README.md`)

These apply to every specification and to the code. Deviations require an amendment recorded in `docs/README.md`.

### 2.1 Keys and relationships
- **Domain entities** (all new tables except framework-owned ones) use **UUIDv7 primary keys**: `table.UUID()` in migrations, `uuid.UUID` in models. The framework generates a time-ordered v7 UUID on create when the field is zero.
- **Framework-owned tables** keep their scaffold keys: `users.id` is `int64` (auto-increment), as are `sessions`, `cache`, `jobs`, `workflow_*`.
- **Foreign keys to `users`** are `ForeignID("user_id")` → `int64`. **Foreign keys between domain entities** are `ForeignUUID`.
- Every FK declares its referential action explicitly (`CascadeOnDelete`, `NullOnDelete`, or `RestrictOnDelete`); no silent defaults.
- **Money**: All monetary amounts are `table.Decimal(total, places)` / `numeric.Decimal` — never floats.
- **Base reporting currency is BDT**. Foreign-currency receipts store original currency, original amount, exchange rate, and BDT equivalent as separate fields.
- **Posted financial records** (journal entries and their lines) are immutable: corrections happen by reversal + correcting entry.
- **Time**: Store UTC. Display timezone configurable, default `Asia/Dhaka`. Read the clock through `date.Now(ctx)` in application code.

### 2.2 Status enums and lifecycles
- **Status columns** are text with a named string type + constants declared next to the model (e.g. `models.VerificationStatus`), constrained in the migration with `table.Enum` or a check.
- **Every state machine** (verification, membership, event, job application, financial approval, election) is specified in `03-domain/*.md` with allowed transitions, actor permissions, emitted events, and audit requirements — and implemented as an explicit transition function, never as a free-form status update.
- **Field visibility**: Profile fields carry one of: `public`, `verified_members`, `connections`, `private`. Default for personal contact data (email, phone, exact address) is `private`. Public directory output only ever includes fields explicitly set to `public` by the member.

### 2.3 API
- **Base path** `/api/v1`. JSON in and out. UUID identifiers in URLs.
- **Standard error envelope**:

```json
{
  "error": {
    "code": "MEMBERSHIP_VERIFICATION_REQUIRED",
    "message": "Verified membership is required.",
    "request_id": "request-identifier",
    "details": {}
  }
}
```

- **Error codes** are defined centrally in `05-api/openapi.yaml`.
- **Critical operations** (payments, verification decisions, ballot submission, event registration) require idempotency keys.

### 2.4 Authorization
- **RBAC** = role + scope (department / chapter) + resource ownership, deny by default, least privilege, maker-checker separation for financial approvals.
- **Roles** are seeded data, not hardcoded checks. **Permissions** are named strings (`membership.verify`, `finance.post`, …) seeded into `permissions`.
- **Policies** live in `policies/` (or the model file for model-specific abilities) per framework convention.
- **Least privilege** and **deny by default** are enforced in every policy.

### 2.5 Writing rules for this set
1. Specifications are implementation-ready: exact table names, column names, endpoint paths, permission strings, and state transitions — not vibes.
2. No MVP / phase language. The scope is the full agreed scope; internal development sequence lives only in `02-architecture/system-architecture.md`.
3. Mermaid is embedded as fenced ```mermaid blocks (the source of the exported images in `../diagrame/`).
4. Framework-dependent claims cite the installed framework docs.
5. Anything the association must decide stays marked `DEC-xx (provisional)`.

---

## 3. "Consult the installed framework docs first" rule

Before writing any Go code, always check the framework documentation at `/home/arifkhan/go/pkg/mod/go.laravel.com@v0.2.0/docs/`. If the API you need is not there, ask the human reviewer — do not invent it.

Common framework conventions to verify first:
- `laravel.Options()` structure and wiring in `bootstrap/app.go`
- Route registration: `routes.Web`, `routes.API`, `routes.Channels` in `routes/web.go`, `routes/api.go`
- Handler pattern: `r.Validate`, `r.Query`, `r.Bind` for request typing; `Inertia render` or `web.JSON` / `web.Fail` for responses
- Model pattern: `models.Model` with query builder; status type constants beside the model
- Policy pattern: `policies/FILE.go` returning `auth.Ability`; `auth.Authorize(r, …)` in handlers
- Error envelope: `web.Errors{Render: support.RenderError}`; `support.RenderError` produces the standard envelope
- Migration pattern: `migrations.All`; `migration.Up()` / `Down()`; UUIDv7 via `migration.UUID()`
- Query builder: `db.Query`, `db.Exec`, `db.Transaction`
- Validation: `r.Validate(support.Rules{...})` or form struct with `Rules()`; `r.Query` for list endpoints
- Session/middleware: `m.Web.Append(auth.Session[models.User]{})`; Inertia middleware
- Queue: `jobs.All`; job struct with `Handle(ctx)`; `client.Attempt(job)` in tests
- Scheduler: `commands.Schedule`; `schedule:run`; `OnOneRunner` with cache store
- File storage: framework `storage` package; S3-compatible disk behind filesystem abstraction; `documents/` for private document access
- OpenAPI: `05-api/openapi.yaml` central contract; `contract` tests compare routes/request/response

---

## 4. Never-invent-APIs rule

- Never create new endpoint paths, request/response schemas, permission strings, or error codes without matching the baseline (`requierments.md`) or getting an explicit DEC decision.
- If a feature is not defined in the baseline, mark it as a `DEC-xx` provisional decision and do not implement it until approved.
- API surface must match `05-api/openapi.yaml` — any change requires updating that file and running contract tests.

---

## 5. Requirement-ID traceability

Every change, code path, test, and documentation update must trace back to a baseline requirement ID. The mapping is:

| ID | Scope |
|---|---|
| **PA-01** … **PA-26** | Functional modules (public website, identity, academic registry, verification, membership, alumni profiles, directory, networking, messaging, careers, mentorship, events, chapters, finance, donations, fundraising, scholarships, recognition, governance, CMS, communication, administration, analytics, audit, integration, platform operations) |
| **PA-xx-001** etc. | Sub-requirements within each module (e.g. PA-01-001: Homepage must be editable through CMS) |
| **DEC-01** … **DEC-12** | Provisional policy decisions (membership fee, lifetime membership, alumni ID, verification authority, department access, donation anonymity, financial approval, fiscal year, election eligibility, platform language, public alumni data, payment providers) |
| **NFR-01** … **NFR-15** | Non-functional requirements (availability, API latency, responsive UI, accessibility, security, database, backup, recovery, observability, scalability, maintainability, SEO, data privacy, localization) |

**Traceability requirement:** Every file you create or modify must include a traceability table or comment block mapping the items in that file to their requirement IDs. If a file does not correspond to any requirement, flag it with `UNTRACEABLE` and consult the reviewer.

Example traceability table:

```
<!-- Traceability: PA-02, PA-04, PA-05, NFR-06, NFR-14 -->
```

---

## 6. Workflow: read spec → implement → test → update spec

1. **Read the spec** — start with the baseline `requierments.md` section relevant to the task. Then read the corresponding `docs/03-domain/*.md`, `docs/05-api/`, `docs/08-testing/` for conventions and test expectations.
2. **Implement** — write Go code or TypeScript following the conventions in `docs/10-ai-development/coding-standards.md`, the framework APIs from the installed docs, and the project structure from `docs/02-architecture/system-architecture.md`. Never commit unless asked; use `git mv/status` when the project is a git repo.
3. **Test** — write tests at the appropriate layer (unit, integration, feature, contract, authorization, state, security) per `docs/08-testing/testing-strategy.md`. Every new protected route must have an authorization matrix entry; every new state or transition must have allowed/denied tests.
4. **Update spec** — if implementation reveals ambiguities or gaps in the baseline, document them as `DEC-xx` provisional decisions and update the relevant `docs/` file. Mark the traceability table accordingly.

**Quality gates that block acceptance** (from `docs/08-testing/testing-strategy.md` §12):
- G-1: `go test ./...` passes, including `-race` for the feature package
- G-2: `go vet ./...` clean; `gofmt -l .` empty
- G-3: `npm run types:check` and `npm run check` clean
- G-4: New/changed behaviour has tests at the right layer
- G-5: Every new protected route has an authorization matrix entry
- G-6: Every new state or transition has allowed/denied tests
- G-7: OpenAPI updated when an API surface changed; contract check passes
- G-8: No new Critical/High security finding
- G-9: Migration reviewed for forward compatibility and deploy safety
- G-10: Docs updated (`docs/` spec affected by the change)
- G-11: Audit coverage: every privileged mutation writes an audit row (asserted in tests)
- G-12: No secret, token, or password hash in code, fixtures, logs, or responses

A release additionally requires the acceptance criteria in `../01-product/acceptance-criteria.md`.

---

## 7. Domain-specific implementation hints

### 7.1 Identity & Access (PA-02)
- Use `uuid.UUID` for `user_mfa_methods`, `user_login_attempts`, `account_recovery_requests`.
- State machine: `users.status` transitions are in `identity.md §4.1`; implement as `func (u *User) Suspend(actor, reason) error` style transition functions.
- Every successful login creates `user_sessions` row; every revocation sets `revoked_at` and flags the framework session.
- MFA is mandatory for accounts with `roles.requires_mfa = true` (owner, super admin, treasurer, finance approver, election board, auditor).

### 7.2 Verification & Membership (PA-04 / PA-05)
- Verification cases start `draft` → `submitted` → `under_review` → (`verified` / `rejected` / `escalated`).
- Only the verification authority (`membership.verify` permission) may decide `verified` or `rejected`.
- Every decision requires a non-empty reviewer, a decision reason, and a decision timestamp.
- Alumni ID (DEC-03) is generated exactly once at first `verified` decision from `alumni_id_sequence` under row lock. Format: `PAAN-<issue_year>-<6-digit zero-padded sequence>`.
- Membership status (`pending_verification`, `active`, `suspended`, `expired`, `rejected`, `resigned`, `deceased`, `superseded`) is independent of `users.status`.
- Membership cards exist only for `active` memberships; card status is `active`, `expired`, `revoked`, or `replaced`.

### 7.3 Finance & Double-Entry Ledger
- All monetary amounts are `numeric.Decimal` over BDT base currency.
- Every financial transaction has a `purpose` field (e.g. `membership_fee`, `donation`, `refund`).
- Double-entry: every journal entry has equal debit and credit sums; posted entries are immutable; corrections happen by reversal + correcting entry.
- Financial approval requires maker-checker separation: the person who creates a transaction cannot final-approve it.
- Payment intents have idempotency keys; webhook signature validation and duplicate webhook protection are mandatory.

### 7.4 Events & Domain Events
- Domain events are written to `outbox_events` in the same transaction as the business record.
- Event consumers must be idempotent — repeating the same event with the same idempotency key returns the stored result and creates no second record.
- Every state change emits the documented event; no state change happens without an event emission.
- Tracing: OpenTelemetry spans in `actions/` for critical flows (donation webhook, verification decision, ballot submission, event registration).

### 7.5 Elections & Governance
- Election eligibility reads membership state (BR-MEM-025: suspended/expired/rejected members excluded).
- One voter cannot submit multiple valid ballots — vote secrecy and voter eligibility are separately stored.
- Maker-checker separation is mandatory for financial approvals and election result certification.
- Election results cannot be published until the vote is closed and independent result verification passes.

### 7.6 CMS & Content
- CMS pages, articles, menus support draft → review → publish workflow with revision history.
- Multi-author support: each revision has an author; content approval requires a separate approver.
- SEO metadata per page; social sharing metadata (og:title, og:description, twitter:card, etc.).

### 7.7 Chapters
- A member can belong to multiple chapters if association policy permits.
- Chapter events are separate from general events; chapter administrators have chapter-scoped permissions.
- Chapter financial reporting is separate from general finance.

### 7.8 Notifications & Preferences
- Notifications are produced from events/announcements; preferences are resolved centrally.
- Every notification has a preference gate: if the recipient's preference suppresses a category, the notification is not dispatched.
- Notification preferences per user are stored and honored; bulk preference updates are allowed for administrators.

### 7.9 Directory & Privacy
- Public directory output only includes fields explicitly set to `public` by the member.
- Personal contact data (email, phone, exact residential address) defaults to `private`.
- Visibility projection: every listing that returns personal data goes through `visibility.Apply(viewer, fields)`.
- Directory publication consent (`directory_publication`) defaults to *withheld*; members must explicitly opt-in.

### 7.10 Academic Registry (PA-03)
- Departments are a database entity, not a hardcoded enum. New departments can be added without application redesign.
- Academic records have ownership: only authorized academic/membership administrators may modify.
- Academic record sources are tracked (`academic_record_sources`) for verification provenance.
- Graduation year and academic batch are separate attributes because one graduation year can have multiple admission batches.

---

## 8. Quick checklist before submitting any change

- [ ] Traceability table present, mapping requirement IDs (PA-xx, DEC-xx, NFR-xx)
- [ ] Framework APIs verified against `/home/arifkhan/go/pkg/mod/go.laravel.com@v0.2.0/docs/`
- [ ] UUIDv7 for domain entities, int64 for framework-owned tables
- [ ] Monetary amounts use `numeric.Decimal`, never `float64`
- [ ] Time via `date.Now(ctx)`; UTC storage, configurable display timezone
- [ ] Status enums have named constants + `table.Enum` constraint in migration
- [ ] Visibility projection (`visibility.Apply()`) on every personal-data listing
- [ ] Policies in `policies/` returning `auth.Ability`; `auth.Authorize(r, …)` in handlers/actions
- [ ] Errors wrapped with `%w`, standard envelope format
- [ ] JSON tags on all struct fields exposed via API
- [ ] Validation form structs use `Rules()`; no raw SQL in validation
- [ ] No speculative abstractions (no speculative repositories, no abstract wrappers)
- [ ] Tests at the right layer per `docs/08-testing/testing-strategy.md` §2
- [ ] Authorization matrix entry for every new protected route
- [ ] State transition tests: allowed/denied, actor rules, idempotency, concurrency
- [ ] OpenAPI (`05-api/openapi.yaml`) updated if API surface changed; contract tests pass
- [ ] Audit row written for every privileged mutation (asserted in tests)
- [ ] No secrets, tokens, or password hashes in code, fixtures, logs, or responses
- [ ] Mermaid diagrams fenced with ```mermaid where useful
- [ ] No MVP / phase language in any documentation

---