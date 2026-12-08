# PAAN — System Architecture

Scope: application shape, layering, package layout, cross-cutting mechanisms, and the
internal build order. Domain boundaries and data ownership: [`domain-architecture.md`](domain-architecture.md).
Decisions and rationale: [`architecture-decisions.md`](architecture-decisions.md).

Framework: Laravel Go (`go.laravel.com` v0.2.0), Go 1.27, module `app`. Framework APIs
cited below are from the installed docs at
`/home/arifkhan/go/pkg/mod/go.laravel.com@v0.2.0/docs/` (notably `structure.md`,
`handlers.md`, `services.md`, `errors.md`, `queues.md`, `deployment.md`).

---

## 1. Architectural shape

**Modular monolith + domain boundaries + API-first integration** (ADR-001).

One deployable Go binary, one PostgreSQL database, one codebase. Business domains are
isolated by Go packages, explicit data ownership, application services, and domain events —
not by network boundaries.

### 1.1 Why not microservices

| Microservices would give | PAAN's reality |
| --- | --- |
| Independent scaling | Traffic is modest and spiky around events and campaigns; horizontal scaling of one binary covers it (NFR-11) |
| Independent deploys | One developer, one release train; independent deploys add coordination cost with no beneficiary |
| Fault isolation | A single PostgreSQL transaction covers "donation confirmed → ledger posted → receipt issued" — splitting it converts a bug into a distributed-consistency bug |
| Polyglot freedom | The stack is deliberately fixed: Go, React, PostgreSQL (ADR-002, ADR-004) |

Cost of microservices here: N services × (CI, deploy, secrets, migrations, tracing,
on-call, local dev) for a platform whose hardest correctness requirement (double-entry
ledger balance, one-vote-per-voter, no oversell) is *easier* with one database.

Mitigation of the usual monolith downsides:

- Package-level boundaries with an enforced dependency direction (§4).
- Per-domain tables with no cross-domain writes (§5, [`domain-architecture.md`](domain-architecture.md)).
- Events through a transactional outbox so a future extraction of a domain (notifications,
  reporting, payments webhook intake) is a worker split, not a rewrite.

### 1.2 Why not multi-university SaaS

Multi-tenancy would force a `tenant_id` on every table, tenant-scoped RBAC, tenant-level
billing, per-tenant configuration, and cross-tenant isolation proofs — complexity that
buys nothing for an association-owned platform. The agreed expansion axis is **departments
within one university**, which is a data model concern solved by ADR-012 (department as an
entity) and scoped roles (DEC-05).

Introducing a second university later must be additive: a `universities` row already exists
as the registry root, so the future decision is "tenancy strategy", not "re-architecture".

## 2. System context

```mermaid
flowchart LR
  subgraph people["People"]
    PV["Public visitor"]
    AL["Verified alumnus"]
    ST["Student mentee"]
    LD["Association leadership"]
    CC["Chapter coordinator"]
    MOD["Moderator"]
    AUD["Auditor"]
    OPS["System operator"]
  end

  subgraph paan["PAAN — Laravel Go modular monolith"]
    WEB["Public site<br/>(Inertia SSR)"]
    PORTAL["Member portal<br/>(Inertia)"]
    ADMIN["Admin console<br/>(Inertia)"]
    API["REST API /api/v1"]
    JOBS["Queue workers + scheduler"]
  end

  subgraph infra["Infrastructure"]
    PG[("PostgreSQL<br/>authoritative store")]
    REDIS[("Redis-compatible<br/>cache · queue · locks")]
    OBJ[("S3-compatible<br/>object storage")]
    OTEL["OTLP collector<br/>(traces · logs · metrics)"]
  end

  subgraph external["External systems"]
    PAY["Payment providers<br/>(adapter per provider)"]
    MAIL["Email provider"]
    OAUTH["Google OAuth"]
    ACAD["Authorised academic<br/>verification channel"]
    EXT["Future mobile / partner<br/>clients (OpenAPI)"]
  end

  PV --> WEB
  AL --> PORTAL
  ST --> PORTAL
  LD --> ADMIN
  CC --> ADMIN
  MOD --> ADMIN
  AUD --> ADMIN
  OPS --> ADMIN
  EXT --> API

  WEB --> PG
  PORTAL --> PG
  ADMIN --> PG
  API --> PG
  JOBS --> PG
  WEB -.cache.-> REDIS
  PORTAL -.cache.-> REDIS
  JOBS -.queue.-> REDIS
  PORTAL -- uploads --> OBJ
  ADMIN -- private docs --> OBJ
  API --> PAY
  JOBS --> PAY
  PAY -- signed webhooks --> API
  JOBS --> MAIL
  WEB --> OAUTH
  JOBS --> ACAD
  paan -.OTLP.-> OTEL
```

Notes that matter for implementation:

- **Webhooks are API routes**: stateless, signature-verified, idempotent, and never behind
  session middleware.
- **Queue workers and the scheduler are the same binary** (`./app queue:work`,
  `./app schedule:run`), which is why no job may assume in-process state.
- **Object storage is private by default**; nothing personal is served from a public bucket.

## 3. Application layering

```mermaid
flowchart TB
  subgraph edge["1 · Edge"]
    REQ["HTTP request / Inertia visit / webhook"]
  end

  subgraph mw["2 · Framework middleware + authorization"]
    SESS["Session · CSRF · cookies · Inertia"]
    GUARD["auth.Authenticate / auth.Via(guard)"]
    ABIL["policy ability check<br/>(auth.Authorize)"]
    RL["rate limiter · idempotency key"]
  end

  subgraph http["3 · Handlers — handlers/&lt;resource&gt;"]
    BIND["r.Validate / r.Query / r.Bind"]
    RESP["Inertia render · web.JSON · web.Fail"]
  end

  subgraph app["4 · Application services — actions/ and domain packages"]
    TX["db.Transaction"]
    TRANS["state transitions"]
    ORCH["cross-domain orchestration"]
  end

  subgraph dom["5 · Domain model"]
    MODEL["models/ (persistence + invariants)"]
    DOMAIN["domain packages: ledger, membership,<br/>verification, elections, ticketing, …"]
    VO["value types: money, visibility, uuids"]
  end

  subgraph port["6 · Ports and providers"]
    PAYI["payments.Provider (interface)"]
    MAILI["mail + notifications"]
    STORI["storage disks / documents"]
    ACADI["academic verification channel"]
  end

  subgraph infra["7 · Infrastructure"]
    PGQ["PostgreSQL via db/model query builder"]
    RDS["Redis cache, locks, queue"]
    S3["S3-compatible disks"]
    OTL["OpenTelemetry spans"]
  end

  REQ --> SESS --> GUARD --> ABIL --> RL --> BIND --> TX
  BIND --> RESP
  TX --> TRANS --> DOMAIN --> MODEL --> PGQ
  TX --> ORCH
  ORCH --> DOMAIN
  DOMAIN --> VO
  ORCH --> PAYI
  ORCH --> STORI
  DOMAIN --> ACADI
  MODEL --> RDS
  STORI --> S3
  REQ -.spans.-> OTL
  JOBSRC["queue workers · scheduler"] -.spans.-> OTL
```

**Dependency rule (enforced in review, asserted by `go vet` and import checks):**

```
routes → handlers → actions → domain packages → models → (framework: db, model, web)
                 ↘ policies ↗
events/listeners/jobs/commands → actions → domain packages
services → adapters (payments, mail, storage, academic)
nothing imports handlers; nothing imports bootstrap except main/tests
```

Forbidden, explicitly:

- A handler writing SQL against another domain's table.
- A domain package importing `handlers/`, `bootstrap/`, or a provider SDK.
- A job/listener reaching into `bootstrap` (import cycle — see framework `structure.md`).
- Provider SDK types in signatures outside the adapter package.

## 4. Package layout (Laravel Go conventions)

The framework does **not** nest code under `app/`: `go.mod` names the module `app`, and
root directories become packages (`app/handlers/posts`, `app/models`). Globals are wired
once in `bootstrap.Options()` (`structure.md`). Layout:

```
paan/
├── main.go                      laravel.Run(bootstrap.Options())
├── bootstrap/app.go             Options(): routes, middleware, drivers, migrations,
│                                seeders, commands, schedule, listeners, jobs, services,
│                                errors.Render, proxy trust, health path
├── routes/
│   ├── web.go                   public + portal + admin (session, CSRF, Inertia)
│   ├── api.go                   /api/v1 + webhooks (stateless)
│   └── channels.go              private/presence channel authorization
├── handlers/                    one package per resource, CRUD verbs only
│   ├── welcome/                 scaffold
│   ├── accounts/                register, login, logout, password reset, MFA, sessions
│   ├── profiles/                own profile + privacy settings
│   ├── directory/               search, saved alumni, public listing
│   ├── verification/            cases, evidence, decisions, appeals
│   ├── memberships/             status, card, renewals
│   ├── academic/                registry resources (departments, programmes, batches)
│   ├── connections/  posts/  comments/  messages/  reports/
│   ├── companies/  vacancies/  applications/  referrals/
│   ├── mentors/  mentorship/  sessions/
│   ├── events/  tickets/  registrations/  attendance/  certificates/
│   ├── chapters/  chapter-members/  chapter-events/
│   ├── ledger-accounts/          finance account routes (/finance/accounts)
│   ├── journal-entries/  expenses/  approvals/  reconciliations/
│   ├── donations/  campaigns/  pledges/  receipts/
│   ├── scholarships/  achievements/  nominations/
│   ├── committees/  elections/  ballots/  meetings/  resolutions/
│   ├── pages/  articles/  menus/  media/
│   ├── notifications/  announcements/  templates/
│   ├── roles/  users/  settings/  reports/  audits/
│   └── webhooks/                provider callbacks (signature middleware)
├── actions/                     multi-step domain operations, grouped by domain file
│   ├── identity.go  academic.go  membership.go  verification.go
│   ├── community.go  messaging.go  careers.go  mentorship.go
│   ├── events.go  chapters.go  giving.go  fundraising.go  scholarships.go
│   ├── finance.go  governance.go  elections.go  content.go  notifications.go
│   └── reporting.go
├── models/                      one file per table-backed model + status string types
├── policies/                    one file per resource; returns auth.Ability
├── events/                      domain event structs (outbox payloads)
├── listeners/                   event handlers + listeners.go All
├── jobs/                        queued jobs + jobs.go All
├── commands/                    console commands + commands.go All + schedule.go
├── services/                    Services struct + New(env, app) + From(ctx)
├── academic/ membership/ verification/ visibility/ directory/      domain packages
├── community/ messaging/ careers/ mentorship/ ticketing/ chapters/
├── ledger/ giving/ scholarships/ recognition/ governance/ elections/
├── content/ notify/ reporting/ audit/ outbox/ settings/ documents/
├── payments/                    Provider interface + one adapter subpackage per provider
├── mails/  notifications/       mailables and notification definitions
├── support/                     error envelope, request ID, pagination, money helpers,
│                                visibility helpers, validation rules shared across domains
├── database/
│   ├── migrations/              migrations.go All
│   ├── seeders/                 roles, permissions, chart of accounts, departments
│   ├── factories/
│   └── schema/                  squashed dumps
├── resources/                   js/pages, js/components, css, views/app.html
├── tests/feature/                feature_test package; tests.New(t)
└── tests/                       tests.go (test app + RefreshDatabase)
```

Naming notes (deliberate, because Go packages can't collide):

- `events/` is the **domain-event** package (framework convention). The Events module (PA-12)
  therefore lives in `handlers/events`, `models.Event`, and `ticketing/` for capacity,
  waitlist, QR credentials, and check-in. No package named `events` is created for the
  module.
- `handlers/jobs` is not created: `jobs/` is the queue package. Careers vacancies live in
  `handlers/vacancies`, `handlers/applications`.
- `handlers/accounts` (account/auth) vs. finance accounts: the chart of accounts lives in
  `handlers/finance-accounts` → package `financeaccounts` is invalid Go style, so it is
  `handlers/ledger-accounts` → package `ledgeraccounts`. Rule: finance account routes are
  named `/finance/accounts` and the package is `ledgeraccounts`.
- `support/` is the only shared utility package. If `support/` starts importing domain
  packages, the abstraction is wrong.

### 4.1 Reconciliation with the baseline's proposed structure

The baseline (§6) proposed `app/domains/<domain>/{domain,application,infrastructure,interfaces}`
with layered sub-folders per domain, while noting that placement must follow the generated
starter and real framework conventions. This specification resolves that:

| Baseline proposal | Adopted structure | Reason |
| --- | --- | --- |
| `app/domains/…` nesting | root packages (`membership/`, `ledger/`, …) | Module is `app`; there is no `app/` directory (`structure.md`) |
| per-domain `domain/entities`, `valueobjects` | `models/` for tables; small value types (`money/`, `visibility/`) inside domain packages | Framework persistence convention; avoid a second object model |
| per-domain `application/commands|queries|handlers` | `actions/` (operations) + `handlers/<resource>` (HTTP) + `models` queries | Matches framework guidance: lean CRUD handlers, reusable action functions, direct model queries |
| per-domain `infrastructure/persistence` (repositories) | `models/` + query builder; repositories only where a real second implementation exists (e.g. `payments.Provider`) | Framework docs warn against speculative repository interfaces |
| per-domain `interfaces/http/requests|responses` | handler-local request structs with `Rules()`; response structs in `handlers/<resource>` | `r.Validate`/`r.Query` are typed structs, not middleware concerns |
| `app/shared/authorization|errors|pagination|valueobjects` | `policies/` (framework convention), `support/`, `visibility/`, `money/` | Policies are a first-class package; the rest split by meaning, not by kind |
| `app/integrations/{payments,email,storage,academic}` | `payments/` (interface + adapters), `mails/`+`notifications/`, framework `storage` disks + `documents/`, `academic/` channel | Integrations are ports with adapters, wired in `services/services.go` |
| `tests/{Unit,Integration,Feature,Contract,E2E}` | `tests/feature` (framework) + in-package `_test.go` for pure logic + `tests/contract` | `laraveltest` builds one app per test; running `go test ./...` covers all layers |

The baseline's intent — clear domain ownership, no anemic cross-domain access — is preserved
by §5 and by [`domain-architecture.md`](domain-architecture.md); only the physical layout
changed.

### 4.2 Wiring in `bootstrap/app.go`

Everything Laravel must know about is listed once:

```go
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{Web: routes.Web, API: routes.API, Channels: routes.Channels, Health: "/up"},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})
			m.API.Append(apikeys.Throttle{})        // rate limiting
			m.Proxies = cfg.Strings("TRUSTED_PROXIES") // load balancer (deployment.md)
		},
		Errors:     web.Errors{Render: support.RenderError}, // standard envelope
		Views:      resources.Views,
		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,
		Commands:   commands.All,
		Schedule:   commands.Schedule,
		Listeners:  listeners.All,
		Jobs:       jobs.All,
		Services:   laravel.BuildServices(services.New),
	}
}
```

Rules that follow from the framework (`structure.md`):

- A **job, listener, command, or feature flag** that is not listed is never run — jobs error
  on dispatch, listeners fail silently. Register every one in its `All` slice.
- `services.New` runs **once**; every service must be goroutine-safe and must not hold
  per-request state (pass the user/request values as arguments).
- Middleware has no dedicated package; each middleware lives in the package of the feature it
  belongs to (`payments.VerifySignature`, `apikeys.Throttle`).

## 5. Cross-cutting mechanisms

Each mechanism has exactly one implementation home so behaviour cannot drift.

| Mechanism | Home | Contract |
| --- | --- | --- |
| Standard error envelope | `support.RenderError` via `web.Errors.Render` | `{"error":{code,message,request_id,details}}`; codes owned by `05-api/openapi.yaml` |
| Request correlation | global middleware writing `X-Request-Id` (inbound honoured, else generated) | Propagated into logs, audit rows, error envelope |
| Authorization | `policies/` returning `auth.Ability`; `auth.Authorize(r, …)` in handlers/actions | Deny by default; scope checks read role assignments + department/chapter scope |
| Permission data | `roles`, `permissions`, `role_assignments` tables, cached | Policy helpers in `policies/roles.go` read them; no string literal checks scattered |
| Idempotency | `idempotency_keys` table + `support.Idempotent` wrapper | Key + actor + route + request hash; replay returns stored response |
| Field visibility | `visibility/` projection functions | Every read path that returns personal data goes through `visibility.Apply(viewer, fields)` |
| Money | `money/` value type over `numeric.Decimal` | Parse/sum/round/convert; BDT base; no `float64` |
| State machines | transition functions in domain packages | `func (c *Case) Decide(actor, decision, reason) error` style; invalid transitions typed errors |
| Domain events | `outbox/` + `events/` + `listeners/` | Written in the same transaction; relay job dispatches; consumers idempotent |
| Audit | `audit/` writer | Called inside the transaction; append-only; hash-chained for finance/elections |
| Notifications | `notify/` + `notifications/` | Produced from events/announcements; preferences resolved centrally |
| Time | `date.Now(ctx)` only | Tests use `client.Travel` |
| Files | framework `storage` package; `documents/` for private document access | Private disks by default; temporary/signed URLs |
| Tracing | OpenTelemetry auto-instrumentation + spans in `actions/` for critical flows | Donation webhook, verification decision, ballot submission, event registration |
| Settings / DEC defaults | `settings/` (data) with env fallback | Policy values change without deploys |

### 5.1 One request, traced through the layers

Example: **membership officer approves a verification case** (`POST /api/v1/verification-cases/{id}/decision`).

1. `routes/api.go` registers `verification.Decide` under `auth.Authenticate{}` + `apitokens.User`.
2. `handlers/verification.Decide` → `r.Validate[DecisionInput]()` (typed input + rules).
3. `auth.Authorize(r, policies.DecideVerification(&case))` → ability reads role assignment
   (`membership_officer`) + department scope; denial is `auth.Deny` (`403`) and an audited refusal.
4. `actions.DecideVerification(r, case, input)`:
   `db.Transaction(ctx, …)` → `verification.Case.Decide(...)` (state machine) →
   `model.Update` case + `verification_reviews` insert → `membership.Activate(...)` for
   approval → `audit.Record(...)` → `outbox.Record(events.AlumniVerified{...})`.
5. On commit, listeners/jobs run: directory projection refresh, notification fan-out,
   membership card issuance. A listener failure does not roll back the decision (framework
   behaviour: `event.Dispatch` inside a transaction runs after commit).
6. Response: `200` with the case resource; `X-Request-Id` present; the audit row references
   the same request ID.

## 6. Runtime topology inside one process

| Concern | Implementation |
| --- | --- |
| HTTP server | `./app` binary, `SERVER_HOST`/`SERVER_PORT`, graceful shutdown via `SERVER_SHUTDOWN_TIMEOUT` |
| Sessions | shared store (database or Redis) so any instance serves any request |
| Cache / locks | Redis-compatible store; used for rate limits, permission cache, scheduler single-runner locks |
| Queue | `QUEUE_CONNECTION` → database for simple deployments, Redis/SQS for scale; workers are the same binary |
| Scheduler | one cron entry `./app schedule:run`; tasks that must run once use `OnOneRunner` with a shared cache store |
| Realtime | framework broadcasting; channel authorization in `routes/channels.go`; notifications fall back to polling if broadcasting is disabled |
| Files | S3-compatible disk; local disk only in development |
| Traces | OTLP export configured purely by environment variables (`OTEL_*`) |

No process holds authoritative state in memory. This is what makes NFR-11 (horizontal
scaling) true rather than aspirational.

## 7. Failure and consistency model

| Failure | Behaviour |
| --- | --- |
| Listener/job failure after commit | Mutation persists; event stays in `outbox_events` with `pending`/`failed`; relay retries with backoff; dead-letter after policy limit with an alert |
| Duplicate webhook | `idempotency_keys` + provider event ID uniqueness; second delivery is a no-op with the stored response |
| Partial cross-domain work | Forbidden by design: multi-step work runs in one transaction; only side effects (mail, provider calls) leave it, via outbox |
| Queue backlog | Workers scale horizontally; `queue:work --max-time` recycles; backlog alert in monitoring |
| Database failover | Application retries connection per framework driver; requests fail fast with `503` rather than hanging |
| Provider outage | Payment intents stay `pending`; reconciliation later resolves; no donation is recorded without verified notification |
| Deploy mid-request | Graceful shutdown drains in-flight work; workers restarted with `queue:restart` |

## 8. Internal development sequence

**This is an internal engineering order — not phases, not an MVP.** The delivered product is
the complete agreed scope (baseline §11). The order exists so dependencies are built before
dependents and so the framework validation gates are satisfied before architecture is locked.

| Step | Foundation → completion | Packages and artifacts | Exit condition |
| --- | --- | --- | --- |
| **1. Project foundation** | Repo, framework, frontend, environment, database baseline, conventions | `bootstrap/app.go`, `routes/`, `resources/`, `support/`, `database/migrations`, CI skeleton, coding standards (`10-ai-development/`) | Local + CI builds; `/up` healthy; test harness (`tests.New`) runs; framework capability record started (ADR-002 checklist) |
| **2. Core architecture** | Domain boundaries, identity, authorization, data ownership, API contract, state-machine framework | `models/User`, `policies/`, `roles`/`permissions` seeders, `audit/`, `outbox/`, `visibility/`, `money/`, `support.RenderError`, `05-api/openapi.yaml` skeleton | A protected endpoint enforces role+scope; audit row + request ID proven; OpenAPI lint passes |
| **3. Alumni management** | Registration, verification, profiles, academic history, membership, directory | `handlers/accounts`, `handlers/verification`, `handlers/memberships`, `handlers/profiles`, `handlers/directory`, `academic/`, `membership/`, `verification/`, `directory/` | PA‑02…PA‑07 acceptance tests green; public directory respects visibility |
| **4. Community & engagement** | Networking, posts, messaging, chapters, notifications | `community/`, `messaging/`, `chapters/`, `notify/`, `handlers/connections|posts|messages|chapters` | PA‑08/09/13/21 green; moderation queue works; notification preferences honoured |
| **5. Career & programmes** | Job board, mentorship, events, scholarships, donations | `careers/`, `mentorship/`, `ticketing/`, `giving/`, `scholarships/`, `payments/` | PA‑10…PA‑12, PA‑15…PA‑17 green; provider webhook idempotency proven |
| **6. Governance & administration** | Elections, committees, CMS, reports, financial management, audit completion | `governance/`, `elections/`, `content/`, `reporting/`, `ledger/`, `handlers/finance*`, `handlers/elections`, `handlers/reports` | PA‑14/18/19/20/22/23/24 green; trial balance reconciles; election rehearsal complete |
| **7. Platform completion** | Security hardening, performance, accessibility, SEO, monitoring, deployment, backup, recovery, full regression | `09-operations/`, `08-testing/`, hardening changes | Full acceptance criteria checked with evidence ([`../01-product/acceptance-criteria.md`](../01-product/acceptance-criteria.md)) |

Dependency notes that prevent rework:

- Steps 3–6 all depend on step 2's audit, outbox, visibility, and money primitives. Building
  a feature before them means retrofitting those concerns later.
- Finance (step 6) depends on `payments/` (step 5) and `money/` (step 2); donations must not
  be implemented before the ledger can post.
- Elections (step 6) depend on membership state (step 3) because eligibility reads it.
- Reporting (step 6) depends on the tables it aggregates; metric definitions are written as
  each domain lands, not at the end.

## 9. Constraints this architecture imposes on every feature

1. **One authoritative write per fact.** A profile's academic section is a projection of the
   registry, never a second editable copy.
2. **No cross-domain table writes.** Use `actions/` orchestration or events.
3. **Every listing that returns personal data goes through `visibility/`.**
4. **Every mutation that a privileged actor performs is audited in the same transaction.**
5. **Every state change is a named transition with allowed-from states.**
6. **Every external call has a timeout, a retry policy, and an idempotency story.**
7. **Every new table gets a migration, a factory, a model, and a documented owner domain.**
8. **No feature ships without its tests, OpenAPI update, and docs update** (Definition of
   Done, `10-ai-development/definition-of-done.md`).
