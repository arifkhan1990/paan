# PAAN — Testing Strategy

Scope: test layers, what each layer must cover per domain, the framework test harness, quality
gates, and how "done" is proven. Test cases themselves: [`test-cases.md`](test-cases.md).

Framework basis: `docs/testing.md`, `docs/factories.md`, `docs/seeding.md`, `docs/queues.md`
("testing a job"), `docs/events.md` ("testing events"), `docs/authorization.md` ("testing"),
`docs/inertia.md` ("testing pages") of `go.laravel.com` v0.2.0.

---

## 1. Principles

1. **Tests are acceptance evidence.** A requirement is met when a test (or a documented manual
   check for visual/UX items) proves it and the test runs in CI.
2. **Test behaviour, not implementation.** Assert HTTP responses, database state, emitted
   events, ledger balances, and audit rows — not private function call sequences.
3. **Every bug gets a regression test** that fails before the fix and passes after.
4. **Determinism is mandatory.** No sleeps, no real network, no wall-clock dependence, no
   dependence on execution order. Time moves through the framework clock; randomness comes from
   factories with fixed seeds where it matters.
5. **Coverage percentage is a diagnostic, not a gate.** The gate is requirement traceability plus
   explicit tests for every state machine, every authorization boundary, and every money path.
6. **Critical paths get adversarial tests**: duplicates, concurrency, replay, rollback,
   out-of-order delivery, and privilege escalation.

## 2. Test layers

| Layer | What it proves | Where it lives | Runtime | Gate |
| --- | --- | --- | --- | --- |
| **Unit** | Pure business rules: money arithmetic, visibility projection, state transition tables, capacity math, tally rules, slug/metadata builders | `_test.go` beside the code, same package (no app needed) | milliseconds | Every exported rule has a table-driven test |
| **Integration** | Domain code against real PostgreSQL: constraints, transactions, unique keys, query correctness, outbox write atomicity | `tests/feature` via `tests.New(t)` (framework starts the app and a per-package DB copy) | fast seconds | Must pass |
| **Feature / HTTP** | Complete request → middleware → policy → handler → action → response, including Inertia props and JSON payloads | `tests/feature` (`client.Get/Post/…`) | seconds | Must pass |
| **Contract** | `05-api/openapi.yaml` matches routes, request bodies, response shapes, and error codes | `tests/contract` + CI diff step | fast | Divergence fails the build |
| **Authorization** | Role × scope × ownership matrix; deny-by-default; maker-checker; cross-department/chapter isolation | `tests/feature/authorization_*_test.go`, table-driven | seconds | Every protected route appears in the matrix |
| **Workflow / state** | Every transition allowed/denied, emitted event, audit record, history row | `tests/feature/*_state_test.go` | seconds | One test per transition per machine |
| **E2E** | Real browser journeys across public site, portal, and admin console | Playwright suite against a seeded staging-like environment | minutes | Critical journeys only (§9) |
| **Security** | Authn/authz abuse, XSS/CSRF/SQLi, upload validation, signed URL expiry, rate limits, header hygiene | `tests/feature/security_*` + manual/ZAP scan | seconds–minutes | No open Critical/High (NFR-06) |
| **Performance** | Latency and concurrency targets | k6/vegeta scripts against staging | tens of minutes | NFR-01/02 targets met (§8) |
| **Recovery** | Backup restore, RPO/RTO, outbox replay, webhook replay after outage | Scripted drill on staging | hours (scheduled) | Drill report signed |
| **Regression** | Previously fixed defects and cross-domain invariants | Dedicated `tests/feature/regression_*` | seconds | Grows monotonically |

## 3. Coverage per domain

`●` = required, `○` = required where the domain has the concern.

| Domain | Unit | Integration | Feature | Contract | Authz | State | Security |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Identity & Access | ● | ● | ● | ● | ● | ● | ● |
| Academic Registry | ● | ● | ● | ● | ● | ○ | ○ |
| Verification | ● | ● | ● | ● | ● | ● | ● |
| Membership | ● | ● | ● | ● | ● | ● | ● |
| Profiles | ● | ● | ● | ● | ● | ○ | ● |
| Directory | ● | ● | ● | ● | ● | — | ● |
| Networking | ● | ● | ● | ● | ● | ○ | ● |
| Messaging | ● | ● | ● | ● | ● | ○ | ● |
| Careers | ● | ● | ● | ● | ● | ● | ○ |
| Mentorship | ● | ● | ● | ● | ● | ● | ○ |
| Events & Ticketing | ● | ● | ● | ● | ● | ● | ● |
| Chapters | ● | ● | ● | ● | ● | ● | ○ |
| Finance & Ledger | ● | ● | ● | ● | ● | ● | ● |
| Giving | ● | ● | ● | ● | ● | ● | ● |
| Recognition | ● | ● | ● | ● | ● | ● | ○ |
| Governance / Elections | ● | ● | ● | ● | ● | ● | ● |
| CMS | ● | ● | ● | ● | ● | ● | ● |
| Communication | ● | ● | ● | ● | ● | ○ | ● |
| Reporting | ● | ● | ● | ● | ● | — | ○ |
| Audit | ● | ● | ● | ○ | ● | — | ● |
| Platform (outbox, settings, webhooks) | ● | ● | ● | ● | ○ | ● | ● |

The authorization matrix is generated from the route table so a new route without a matrix entry
fails a test — this is the cheapest defence against privilege escalation.

## 4. Framework test harness

### 4.1 The one entry point

```go
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client
```

`tests.New` (in `tests/tests.go`) builds the application from the **same** `bootstrap.Options()`
that `main.go` uses, applies test environment overrides, and adds
`laraveltest.RefreshDatabase`. Consequences to design around:

- Every test gets its own migrated database copy and runs inside a transaction that is never
  committed; its writes disappear at the end (`docs/testing.md`).
- `tests.New` called twice creates a **different application** (own encryption key, database
  transaction, clock). For a second user/session within one test, use `client.NewBrowser()`.
- Rows written by a test are not visible to a separately started worker process. Therefore queue
  processing in tests is synchronous (`QUEUE_CONNECTION=sync` in `tests/tests.go`), and jobs are
  tested by calling their `Handle` directly or with `client.Attempt`.

### 4.2 Overrides and fixtures

| Need | Mechanism |
| --- | --- |
| Change an env value for one test | `tests.New(t, laraveltest.Env(map[string]string{...}))` |
| Seed rows most tests need (roles, permissions, chart of accounts, departments) | `laraveltest.SeedOnce("roles", "permissions", …)` in `tests.New` |
| Seed rows for one test | `client.Seed("donations")` (runs inside the test transaction) |
| Create models | `client.Create(factories.Donation, func(d *models.Donation){…})`, `client.CreateMany(n, factory)` |
| Fake filesystem | `laraveltest.FakeDisk("public")` in option list |
| Fake an external system | `payments/sandbox` via `services.From(client.Context()).Payments = …` |
| Act as a member | `client.ActingAs(&user).Get("/profile")` |
| Check auth state | `AssertAuthenticated`, `AssertAuthenticatedAs(&user)`, `AssertGuest` |
| Move time | `client.Travel(25*time.Hour)`, `TravelTo`, `Freeze`, `TravelBack` |
| Call domain code directly | `actions.DecideVerification(client.Context(), …)` |
| Run one job attempt | `client.Attempt(job)` |
| Run a command | `client.Command("outbox:relay").AssertSuccessful()` |

### 4.3 Fakes and assertions

| Subsystem | Fake | Assertion |
| --- | --- | --- |
| Events | `eventtest.New(client)` | `AssertDispatched[events.AlumniVerified]()`, `AssertNotDispatched` |
| Mail | `mailtest.New(client)` | `AssertSent[mails.Receipt]()` |
| Notifications | `notificationtest.New(client)` | `AssertSentTo(user, notifications.MembershipSuspended{})` |
| Queue | `queuetest.New(client)` | `AssertPushed`, `AssertPushedOn("high", jobs.…)` |
| HTTP client | `httpclienttest.New(client)` | request assertions, response stubs |
| Filesystem | `laraveltest.FakeDisk` | storage assertions |
| Inertia | — | `AssertInertia("Membership/Card").AssertProp("member.alumni_id", …)` |
| JSON | — | `AssertJSONPath`, `AssertJSONStructure`, `AssertJSONMatches` (fails on unexpected keys) |
| Database | — | `AssertDatabaseHas`, `AssertDatabaseCount`, `AssertDatabaseEmpty`, `AssertModelExists` |
| Errors | — | `AssertError`, `AssertErrorWhere`, `AssertReported` |
| Head metadata | — | `AssertTitle`, `AssertMeta`, `AssertMetaMissing` |

Rules:

- `AssertJSONMatches` is the default for API payload tests because it fails when an unintended
  key appears — this is how "no private field leaked" becomes a structural guarantee.
- `AssertDatabaseHas` with `nil` matches SQL NULL; use it for `deleted_at`, `decided_at`, etc.
- Assertions return the response, so chains read as the user journey.
- A fake is one-per-application; calling the same fake's `New` twice for one client fails the
  test.

### 4.4 Test data rules

- Factories must produce **valid, policy-compliant** rows by default (a member factory creates a
  verified member with an active membership; an unverified variant is explicit).
- Money fixtures use `money.FromString("10000.00", "BDT")`, never float literals.
- Every fixture that represents a person uses obviously synthetic names/emails
  (`test+<uuid>@example.test`) — no real alumni data in any environment below production.
- Seeds are idempotent and versioned; `SeedOnce` content must be the same for every test in a
  package (the framework enforces this).

## 5. Authorization test matrix

Generated and checked in as data:

```
roles: 16 seeded roles
scopes: global, department(cse), department(csit), chapter(CA), chapter(BD)
routes: every route in routes/web.go and routes/api.go that is not public
```

For each (role, scope, route) the test asserts one of:

| Expectation | Meaning |
| --- | --- |
| `allow` | `2xx` (or the documented success status) |
| `deny` | `403` and no state change, and an audit row when the actor is privileged |
| `notfound` | `404` where record existence must not leak across scopes |
| `guest` | Redirect to login (web) or `401` (API) |

Mandatory scenarios (from the baseline's critical list):

- Unverified user cannot enter the member portal.
- A member cannot read another member's `private` fields.
- A department coordinator cannot manage an unrelated department.
- A chapter coordinator cannot touch another chapter's restricted operations.
- Auditor can read financial and audit data but cannot mutate anything.
- Preparer cannot approve their own financial entry.
- Moderator cannot change membership status; membership officer cannot post ledger entries.

## 6. State-machine testing

For each machine in [`../02-architecture/domain-architecture.md`](../02-architecture/domain-architecture.md) §7:

1. **Allowed transitions** — every legal edge is exercised from a fixture in the source state;
   assert new state, history row, emitted event, audit row.
2. **Forbidden transitions** — a table of (from, to) pairs that must be rejected; assert typed
   error, unchanged state, no event, no partial writes.
3. **Actor rules** — the same transition attempted by each role; only the authorised role
   succeeds.
4. **Idempotency** — repeating the same transition request with the same idempotency key returns
   the original result and creates no second record.
5. **Concurrency** — two simultaneous legal transitions where only one may win (capacity,
   ballot, approval).

Machines and their test files:

| Machine | File |
| --- | --- |
| Verification | `tests/feature/verification_state_test.go` |
| Membership | `tests/feature/membership_state_test.go` |
| Event | `tests/feature/event_state_test.go` |
| Job application | `tests/feature/application_state_test.go` |
| Financial approval / posting | `tests/feature/finance_approval_state_test.go` |
| Election | `tests/feature/election_state_test.go` |

## 7. Data and reporting tests

Metric definitions are code (`reporting/`) with a documented formula and version. Each metric
gets:

- A fixture set with a hand-computed expected value.
- A boundary test (empty dataset, one row, excluded rows: suspended members, unverified users,
  reversed entries).
- A scope test (global vs. department vs. chapter viewer).

Report tests assert **reconciliation**, not just numbers: donations total = ledger income
accounts for the period; event income = confirmed registrations × ticket price − refunds; fund
balances = sum of fund-tagged lines.

## 8. Performance and load testing

Targets (engineering targets, NFR-02):

| Scenario | Target |
| --- | --- |
| Standard API read (directory page, profile, event list) | p95 ≤ 500 ms |
| Authenticated session concurrency | 1,000 concurrent sessions |
| Sustained workload | 100 req/s for 30 min |
| Burst | 300 req/s for 60 s |
| Hot paths under load | directory search, event registration, donation webhook bursts, ballot submission window |

Method:

- k6 scripts committed in `tests/load/`, run against staging with production-shaped data volume.
- Webhook burst test replays N distinct signed payloads concurrently and asserts exactly N
  donations, one ledger entry each, and no duplicate receipts.
- Registration burst test asserts capacity is never exceeded and the waitlist is ordered.
- Results recorded with date, dataset size, instance count, and p50/p95/p99 — a number without
  context is not evidence.

## 9. End-to-end journeys

Playwright, run against a seeded environment, covering the journeys that would be catastrophic to
break:

1. Register → verify email → submit verification → admin approves → member portal access.
2. Member edits profile, changes a field to `private`, confirms it disappears from the public
   directory.
3. Member registers for a paid event → provider sandbox payment → confirmed → QR check-in.
4. Member donates (foreign currency, anonymous) → receipt → appears in finance reconciliation.
5. Admin creates a financial entry → second admin approves → posts → appears in trial balance.
6. Election rehearsal: roll freeze → ballot → close → verify → publish.
7. Moderator removes a reported post; author sees the moderation notice.
8. Chapter coordinator creates a chapter event; a member of another chapter cannot manage it.

E2E tests are intentionally few and slow; anything cheaper belongs in feature tests.

## 10. Security testing

| Area | Test |
| --- | --- |
| Authentication | Session fixation, rotation on login, logout revocation, lockout, MFA bypass attempts |
| Authorization | Matrix (§5), IDOR probes on every `{id}` route, mass-assignment probes |
| Injection | SQL injection via filters/sorts (allow-list assertion), XSS in posts/comments/bios/CMS |
| CSRF | State-changing web routes without token are rejected |
| Uploads | MIME spoofing, oversized files, double extensions, executable content, SVG with script |
| Files | Direct object URL denied; expired signed URL denied; cross-user document access denied |
| Rate limits | Login, registration, password reset, API, messaging |
| Headers | HSTS, CSP, `X-Content-Type-Options`, frame options |
| Secrets | Response/log/trace scans for tokens and hashes |
| Privacy | Payload scans for private fields across every role |
| Dependencies | `govulncheck`, npm audit, container scan |

OWASP ASVS is the reference checklist (NFR-06); findings are tracked with severity and must be
closed before release for Critical/High.

## 11. Recovery testing

Executed on staging, scheduled, and recorded as evidence for NFR-09:

1. **PITR restore** to a timestamp ≤ 15 minutes before "now"; measure wall-clock to service.
2. **Object storage restore** of a deleted document from versioning.
3. **Outbox replay**: stop the relay, generate events, start it, assert exactly-once effects.
4. **Webhook replay**: replay a stored `webhook_events` payload; assert no duplicate donations.
5. **Queue loss**: purge the queue, confirm the outbox re-enqueues and no business fact is lost.
6. **Failed deploy rollback** with a schema change present.

Procedure detail: [`../09-operations/backup-recovery.md`](../09-operations/backup-recovery.md).

## 12. Quality gates

A change is not mergeable unless:

| Gate | Check |
| --- | --- |
| G-1 | `go test ./...` passes, including `-race` for the feature package |
| G-2 | `go vet ./...` clean; `gofmt -l .` empty |
| G-3 | `npm run types:check` and `npm run check` clean |
| G-4 | New/changed behaviour has tests at the right layer (§2) |
| G-5 | Every new protected route has an authorization matrix entry |
| G-6 | Every new state or transition has allowed/denied tests |
| G-7 | OpenAPI updated when an API surface changed; contract check passes |
| G-8 | No new Critical/High security finding |
| G-9 | Migration reviewed for forward compatibility and deploy safety |
| G-10 | Docs updated (`docs/` spec affected by the change) |
| G-11 | Audit coverage: every privileged mutation writes an audit row (asserted in tests) |
| G-12 | No secret, token, or password hash in code, fixtures, logs, or responses |

A release additionally requires the acceptance criteria in
[`../01-product/acceptance-criteria.md`](../01-product/acceptance-criteria.md).

## 13. Definition of Done linkage

A feature is done when all of the following are true; each maps to a gate above.

1. Implemented against its requirement IDs (`PA-…`). → G-4, traceability table
2. Business rules implemented, including the edge cases listed in the requirement's acceptance
   condition. → G-4, G-6
3. Permissions verified for every affected role and scope. → G-5
4. Tests pass at unit/integration/feature level, plus state and contract where applicable. → G-1, G-6, G-7
5. API documentation updated (contract + conventions). → G-7
6. Error handling complete: typed errors, standard envelope, user-visible messages. → review
7. Audit requirements satisfied for every privileged action. → G-11
8. User-facing documentation/help text updated where the member sees a change. → G-10
9. Operations impact assessed (new job, new env var, new alert, new backup need). → review
10. Definition of Done record attached to the change with the requirement IDs and test names.
    → `10-ai-development/definition-of-done.md`

## 14. Non-goals and anti-patterns

- Testing framework behaviour (e.g. that the session middleware sets a cookie) — trust the
  framework, test PAAN's use of it.
- Snapshot tests of entire HTML pages; they break on unrelated copy changes and prove nothing.
- Mocking the database. Use the real one via `tests.New`; mock only external systems.
- A single giant feature test per module. Prefer many small, named tests that map to requirement
  IDs.
- Chasing a coverage percentage. Add tests where a bug would be expensive, not where the line
  count is high.
