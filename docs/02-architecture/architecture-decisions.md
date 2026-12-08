# PAAN — Architecture Decision Records

Each ADR: **Context → Decision → Consequences → Status**. Decisions ADR-001…ADR-012 are the
baseline's significant decisions; the alternatives recorded here are the ones that were
actually seriously considered.

Status vocabulary:

- **Accepted** — binding; changing it requires a new ADR that supersedes this one.
- **Accepted (policy-dependent)** — the technical shape is fixed; a value is provisional
  (`DEC-xx`).
- **Amended** — accepted with a recorded correction (the amendment is written into the ADR).

---

## ADR-001 — Modular monolith with domain boundaries

**Status:** Accepted.

**Context.** PAAN spans identity, academic registry, membership, community, careers,
mentorship, events, chapters, finance, giving, governance, CMS, and reporting. One developer
builds and operates it with AI assistance. Correctness requirements are transactional and
cross-cutting: a donation confirmation must post a balanced ledger entry, issue a receipt, and
notify the donor exactly once. Traffic is modest and spiky (event registration, campaign
launches). The baseline requires clear domain ownership without microservice operations.

**Decision.** Build one Go binary deploying one PostgreSQL database, with domains isolated by
Go packages, per-domain table ownership, application services in `actions/`, and domain events
through a transactional outbox. No service mesh, no RPC between domains.

**Alternatives rejected.**

- *Microservices per domain* — multiplies CI, deploy, secrets, tracing, and on-call costs; moves
  ledger/ballot/oversell correctness from a database constraint to a distributed protocol.
- *Layered monolith without domain boundaries* (`handlers` → one giant `services` package) —
  reproduces the coupling the baseline explicitly forbids and makes later extraction
  impractical.
- *Package-per-feature with shared tables* — the same coupling with more folders.

**Consequences.**

- Positive: one transaction can enforce ledger balance and single-ballot rules; one deployment;
  one debugging surface; extraction of a domain (reporting, notifications, webhook intake) later
  becomes a worker split because events already exist.
- Negative: one blast radius — a bad migration affects everything; discipline is required
  because the compiler will not stop cross-domain table access. Mitigations: dependency rule in
  [`system-architecture.md`](system-architecture.md) §3, review checklist, and tests that assert
  domain ownership (see [`../08-testing/testing-strategy.md`](../08-testing/testing-strategy.md) §5).
- Negative: scaling is coarse-grained (whole app). Acceptable under NFR-11; the app is stateless.

---

## ADR-002 — Laravel Go as backend framework

**Status:** Accepted (with mandatory risk mitigation).

**Context.** The baseline mandates Laravel Go — Go, not PHP — at beta maturity (first beta
December 2026; installed version `go.laravel.com` v0.2.0, Go 1.27). It provides routing,
middleware, sessions/auth, models, typed validation, queues, workflows, mail, Inertia, and
testing. The platform must survive framework churn without rewriting business logic.

**Decision.** Use Laravel Go, and gate architecture lock behind a documented **framework
capability validation** performed in development step 1
([`system-architecture.md`](system-architecture.md) §8):

| Capability | Validation | Fallback if inadequate |
| --- | --- | --- |
| PostgreSQL driver + transactions | `db.Transaction` with nested savepoints; rollback test | Direct `pgx` in `models/` behind the same call sites |
| Session auth + CSRF | Login, rotation, revocation tests | Custom request guard using the documented `auth.Via` extension point |
| Authorization | `auth.Ability` + `auth.Authorize` scope checks | Central `identity.Can` gate called explicitly in handlers |
| Queue persistence + retry | Job retry/backoff, `queue:restart`, failed-job storage | Redis/SQS driver; outbox relay becomes the retry owner |
| Durable workflows | Long-running onboarding/renewal flow with wait/resume | Scheduled jobs + state columns (the flow is already a state machine) |
| Inertia + SSR | `npm run build:ssr`, `INERTIA_SSR=true` on staging | Inertia without SSR if SEO is satisfied by prerender; see ADR-003 |
| Storage adapters | S3-compatible disk, temporary URLs, fake disk in tests | Adapter package over `aws-sdk-go-v2` with the same interface |
| Migrations | Forward migrations, schema dumps, `migrate --force` | Plain SQL migrations in the same runner |
| Testing utilities | `tests.New`, `RefreshDatabase`, fakes, `AssertInertia` | Plain `httptest` harness with the same helper names |
| Broadcasting | Channel authorization + private channel test | Polling notifications (already a supported degradation) |

**Consequences.**

- Positive: idiomatic Go with Laravel's ergonomics; the framework's conventions (handlers per
  resource, services struct, outbox-friendly transactions, fakes) match this architecture.
- Negative: beta API churn. Mitigation: business rules live in domain packages with no
  framework imports beyond `context`, `db`, `model`, `event`, and `web` at the edges; the
  framework is pinned in `go.mod`; upgrade procedure follows
  `.agents/skills/upgrading-laravel-go/SKILL.md` and the bundled `docs/upgrade.md`; every
  upgrade runs the full suite plus the capability checklist.
- Negative: platforms gaps must be built, not assumed. Each gap becomes a documented package
  (`outbox/`, `settings/`, `documents/`) rather than a hidden dependency on a framework internal.
- Risk register entry: if the framework becomes unmaintained, `handlers`/`web`/`inertia` are the
  only layers to replace; domain packages, schema, and contracts survive.

---

## ADR-003 — React + Inertia instead of a separate Next.js app

**Status:** Accepted (see amendment 1 for SSR).

**Context.** The baseline's earlier proposal used Next.js; the frozen baseline (§5.2) changes
the decision to React + Inertia because Laravel Go supplies Inertia integration and SSR
capabilities. A separate SPA would duplicate authentication, cross-origin session handling, and
deployment surface, and would require maintaining an API contract for its own screens.

**Decision.** Server-driven pages: handlers return Inertia responses rendering
`resources/js/pages/*.tsx`; shared props from the framework's Inertia middleware; TypeScript
types generated/kept in sync with page props. A versioned REST API exists in parallel for
external clients.

**Consequences.**

- Positive: one auth mechanism, one deploy, no CORS/session duplication, server-side data access
  without an internal HTTP hop.
- Positive: SEO is achievable because pages are server-rendered (NFR-13) — public routes are
  HTML with content, not an empty shell.
- Negative: no independent frontend deploy or CDN-first SPA architecture; frontend changes ship
  with backend changes. Acceptable for a single team.
- Negative: interactive richness depends on Inertia's navigation model; heavy client state (feed,
  messaging) needs deliberate component design (`06-ux/screen-specifications.md`).
- Amendment 1: SSR is required for public content (NFR-13). If SSR proves unstable on the
  installed framework, public routes may be rendered as plain server views while member/admin
  routes remain Inertia; the SEO acceptance criterion is unchanged.

---

## ADR-004 — PostgreSQL as the single authoritative store

**Status:** Accepted. **Amended** — see "Framework constraint" below.

**Context.** The data is deeply relational (academic hierarchy, memberships, ledger,
committees, elections), requires strong transactional guarantees (NFR-07), partial-unique and
exclusion constraints (one ballot per voter, capacity), JSONB for event payloads and content
blocks, and advanced indexing for directory search.

**Decision.** PostgreSQL is the only authoritative datastore. Cache and queue are Redis-capable
but never authoritative. Search uses PostgreSQL indexes (and optional `pg_trgm`/`tsvector`)
until volume justifies an external engine.

**Consequences.**

- Positive: real constraints enforce business rules at the last line of defence (unique
  `(election_id, member_id)`, `Σ debit = Σ credit` checked in a posting function plus a
  constraint-friendly schema, capacity via row locks).
- Positive: `jsonb` suits outbox payloads, content blocks, and audit metadata.
- Negative: operational skill required (vacuum, bloat, PITR); mitigated by managed PostgreSQL or
  a documented self-hosted runbook ([`../09-operations/backup-recovery.md`](../09-operations/backup-recovery.md)).
- Negative: single-writer pressure on hot tables (event capacity). Mitigated with short
  transactions and row-level locking; partitioned counters if needed.

**Framework constraint (amendment).** The installed framework's migrations are **forward-only**:
there is no `down` function or rollback command (`docs/migrations.md`). The baseline's "reversible
where safe" cannot be satisfied literally. Resolution: schema changes follow expand → migrate →
contract; every destructive change ships behind a verified backup and a documented compensating
migration; rollback of an application release never implies schema rollback. Risk mitigation is
recorded in [`deployment-architecture.md`](deployment-architecture.md) §6.

---

## ADR-005 — UUIDv7 domain keys, int64 framework keys

**Status:** Accepted.

**Context.** External clients (API, future mobile) need non-enumerable, merge-safe identifiers.
The framework's `users` table and its own tables (`sessions`, `cache`, `jobs`, `workflow_*`)
use auto-increment `int64`. Mixing without a rule produces inconsistent FKs and broken joins.

**Decision.**

| Kind | Key |
| --- | --- |
| Domain tables (everything PAAN creates, except framework-owned) | `uuid.UUID` primary key, generated by the framework as time-ordered v7 on create when zero |
| `users` and framework-owned tables | `int64` auto-increment |
| FK to a user from a domain table | `table.ForeignID("user_id")` → `int64` |
| FK between domain tables | `table.ForeignUUID(...)` → `uuid.UUID` |
| Public API identifiers | the domain UUID (never the user `int64`) |

**Consequences.**

- Positive: UUIDv7 keeps index locality while remaining globally unique; exposes no row counts;
  safe for offline/imported data (association archives).
- Positive: framework integration untouched — session/auth/jobs keep their native keys.
- Negative: two identifier types require discipline; `int64` user IDs must never appear in URLs
  or API payloads. Enforced by serializer tests.
- Negative: slightly larger indexes than `bigint`; accepted for the benefits.
- Every FK declares its referential action explicitly (`CascadeOnDelete`, `NullOnDelete`,
  `RestrictOnDelete`); no silent defaults.

---

## ADR-006 — Double-entry ledger for all money

**Status:** Accepted.

**Context.** The association handles membership fees, donations, fundraising pledges, event
income, scholarships, and expenses, and must publish transparent financial reports. A
"sum the donations" model cannot answer "what is restricted?", "what did we spend against this
fund?", or "why does the bank balance differ from the books?".

**Decision.** All financial facts post to a double-entry ledger: `chart_of_accounts`,
`financial_funds`, `fiscal_periods`, `journal_entries`, `journal_entry_lines`. Every posting is
balanced (Σ debit = Σ credit), immutable once posted, and corrected only by a reversal plus a
correcting entry. Donations, event income, fees, scholarships, and expenses are *sources* that
produce entries; they are not the books.

**Consequences.**

- Positive: reports (trial balance, income/expenditure, balance, fund statements) are derived and
  reconcile by construction; restricted funds are auditable.
- Positive: refunds and mistakes have a real representation instead of a deleted row.
- Negative: every money-touching feature needs accounting treatment (which accounts, which fund,
  which period, which approval band). This is captured per feature in `03-domain/finance.md`.
- Negative: developers must not "just add a total column"; any aggregate is a report over the
  ledger.
- Enforcement: posting function validates balance and period state; DB denies updates to posted
  rows (privileges + guard); tests assert immutability and balance on every money flow.

---

## ADR-007 — Scoped RBAC: role + scope + ownership

**Status:** Accepted.

**Context.** The baseline lists 16 roles, requires deny-by-default, least privilege, department
and chapter scoping, resource ownership, separation of duties, temporary elevated access, and
auditable authorization. Role-only checks cannot express "membership officer for CSE only" or
"chapter coordinator for Canada only", and would let a President read every private profile.

**Decision.** Authorization = **role** (from seeded `roles` with named `permissions`) +
**scope** (department, chapter, or global) + **resource ownership**, evaluated in `policies/`
returning `auth.Ability`. Roles are data; policy functions read assignments and scopes. Scoped
assignments live in `role_assignments` with `scope_type` (`global`, `department`, `chapter`) and
`scope_id`, plus optional `expires_at`.

**Consequences.**

- Positive: office does not confer data access; coordinators are naturally confined;
  maker-checker is expressible as a policy predicate (`actor != entry.prepared_by`).
- Positive: temporary elevated access is a row with an expiry, not a config edit.
- Negative: every policy needs scope plumbing; a missing scope check is a silent privilege
  escalation. Mitigation: a matrix test enumerates role × scope × route
  ([`../08-testing/testing-strategy.md`](../08-testing/testing-strategy.md) §5).
- Negative: permission cache must invalidate on assignment change (on `RoleAssigned`/`RoleRevoked`).
- Cross-cutting rule: refusal of a privileged action is audited (`PA-24-006`).

---

## ADR-008 — Field-level profile visibility

**Status:** Accepted.

**Context.** Alumni data includes employer, title, city, contact details, and academic history.
Publishing it by default would be a privacy failure; hiding everything would defeat the
directory. Members must control disclosure per field, and the public directory must be provably
safe.

**Decision.** Four visibility levels per field group: `public`, `verified_members`,
`connections`, `private`. Personal contact data (email, phone, exact address) defaults to
`private`. All reads of personal data pass through a projection function
(`visibility.Apply(viewer, record)`); the public directory is an allow-list projection of
`public` fields of verified members.

**Consequences.**

- Positive: privacy is enforceable and testable per viewer class; consent (DEC-11) maps to a
  visibility choice.
- Positive: one implementation point means the API, Inertia props, exports, and search results
  cannot disagree.
- Negative: projections cost CPU and are easy to bypass by a careless direct query. Mitigation:
  repository-level rule that personal-data reads go through `profiles.Project`, plus payload
  tests per viewer class, plus a lint/review checklist item.
- Negative: visibility-aware search requires the projection in the query or a maintained
  projection table; performance work is confined to `directory/`.

---

## ADR-009 — Transactional outbox with idempotent consumers

**Status:** Accepted.

**Context.** Critical flows must not lose side effects, and must not fire side effects for work
that rolled back. The framework dispatches events after commit, but a listener failure after
commit silently loses the effect (`docs/events.md`); there is no built-in durable event store.

**Decision.** Every cross-domain event is written to `outbox_events` inside the producing
transaction. A relay job dispatches from the outbox with at-least-once delivery. Consumers are
idempotent by natural key, by `outbox_consumptions (event_id, consumer)`, or by
`idempotency_keys` for external calls. Failed events retry with backoff and dead-letter with an
alert.

**Consequences.**

- Positive: no lost notifications, projections, or receipts; replay is possible after an outage.
- Positive: financial and election events have a durable, ordered record separate from the audit
  log.
- Negative: an extra write per event and a relay to operate and monitor (queue depth, dead
  letters). Monitoring covers both ([`../09-operations/monitoring.md`](../09-operations/monitoring.md)).
- Negative: consumers must be written for duplicates. Enforced by a test pattern: every consumer
  test runs the handler twice and asserts a single effect.
- Detail: relay, payload contract, and dedupe layers in
  [`domain-architecture.md`](domain-architecture.md) §6.

---

## ADR-010 — Versioned REST API with OpenAPI as the contract

**Status:** Accepted.

**Context.** The member portal is Inertia-driven, but a future mobile app and partner
integrations need a stable machine interface. The baseline mandates `/api/v1`, JSON, UUIDs, a
standard error envelope, idempotency, rate limiting, request correlation, and an OpenAPI
specification with an explicit backward-compatibility policy.

**Decision.** All external interfaces live under `/api/v1`, documented in
`05-api/openapi.yaml`, which is the **boundary artifact**: implementation and contract are
tested for divergence. Backward-compatible changes only within `v1` (additive fields, new
endpoints, new optional parameters); breaking changes require `/api/v2` and a documented
deprecation window.

**Consequences.**

- Positive: mobile and partner clients integrate without reading Go code; contract tests catch
  accidental breakage (a field removed, a type changed, an error code renamed).
- Positive: error codes are centrally owned, so clients can branch on `code`, not prose.
- Negative: two presentation surfaces (Inertia props and API resources) for overlapping data.
  Mitigation: shared projection functions (`visibility.Apply`, resource assemblers) so both use
  one source of truth.
- Negative: contract maintenance discipline; mitigated by generating the spec skeleton from the
  route table and failing CI when routes and spec diverge.

---

## ADR-011 — BDT as base reporting currency with explicit FX capture

**Status:** Accepted (policy-dependent: provider set per DEC-12).

**Context.** Alumni live worldwide and will donate in foreign currency; the association reports
and budgets in Bangladesh. Storing one converted number loses the audit trail and makes
reconciliation with provider settlements impossible.

**Decision.** BDT is the base reporting currency. A foreign-currency receipt stores
`original_currency`, `original_amount`, `exchange_rate`, `base_currency` = BDT,
`base_amount`, and the rate source/time. Ledger entries are posted in BDT; the original values
stay on the source record (`donations`, `payment_transactions`). Rate capture is per transaction,
not per day.

**Consequences.**

- Positive: reconciliation matches provider settlements exactly; reports are single-currency;
  the audit trail explains every conversion.
- Positive: exchange gains/losses on refunds are representable as separate ledger lines.
- Negative: rounding policy must be explicit (half-up at 2 decimals for BDT; source currency at
  its own minor units). One `money/` implementation owns it.
- Negative: a rate is trusted at capture time; no retroactive revaluation. Documented as policy.

---

## ADR-012 — Department as an entity, not an enum

**Status:** Accepted.

**Context.** Initial scope is CSE and CSIT, but the association intends to onboard further
departments. An enum or per-department code branch would force a schema change, redeploys, and
duplicated logic for every new department — the exact rework the baseline forbids.

**Decision.** Departments are rows (`departments`) in a registry with faculty, degree
programmes, academic sessions, cohorts, and batches. Department scope is data on
`role_assignments`. Verification, profiles, directory filters, events, chapters, and reports
all read departments from the registry. No `switch department` appears in application code.

**Consequences.**

- Positive: "add EEE" is an admin operation (seed/console) plus a coordinator assignment.
- Positive: reporting and filters generalise immediately; no migration for a new department.
- Negative: department-specific policy (e.g. different document requirements) must be expressed
  as configuration, not code branches. Where genuinely needed, a `department_policies` style
  table is preferred over conditional logic.
- Negative: deactivating a department must be handled carefully (existing records stay readable;
  new records rejected) — an explicit lifecycle, not a delete.

---

## Framework constraint notes (not separate ADRs)

Recorded here because they correct assumptions a reader might carry from generic Laravel
knowledge. All verified against the installed docs.

| Constraint | Consequence for PAAN |
| --- | --- |
| Migrations are forward-only; no rollback command (`migrations.md`) | Expand/contract releases; compensating migrations; backup before destructive change (ADR-004 amendment) |
| No repository abstraction is prescribed; direct model queries are idiomatic (`structure.md`, `services.md`) | Repositories only where a second implementation exists (`payments.Provider`, storage disks) |
| `services.New` builds once and is shared across requests (`structure.md`) | Services are goroutine-safe; per-request values are arguments, never fields |
| Unregistered jobs error on dispatch; unregistered listeners fail silently (`structure.md`) | Every job/listener/command is added to its `All` slice in the same change that creates it; a test asserts registration |
| Events/jobs dispatched inside a transaction run after commit; a post-commit listener failure does not roll back (`events.md`, `queues.md`) | Outbox owns retries; listeners must never be the only record of a fact |
| Error responses are JSON for `/api` routes and `r.ExpectsJSON()`, HTML otherwise; envelope is customisable via `web.Errors.Render` (`errors.md`) | The PAAN error envelope is implemented once in `support.RenderError` |
| Rate limiting is framework-provided (`rate-limiting.md`) | Login throttling and API limits use it; limits are configuration |
| No built-in idempotency store (`http-client.md` only mentions sending the header) | `idempotency_keys` + `support.Idempotent` are PAAN code |
| Search is database-backed by default (`SEARCH_ENGINE=database` in the test env) | Directory search is PostgreSQL-first; an external engine is an adapter later |
