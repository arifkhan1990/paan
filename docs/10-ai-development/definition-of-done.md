# 10 · Definition of Done — PAAN

Per-change checklist expanded from the baseline section 10, quality gates that block acceptance, and the review checklist.

---

## 1. Per-change Definition of Done checklist

A change (feature, bug fix, refactor) is **done** only when **every** item in the following checklist is satisfied. Each item maps to a quality gate (from `docs/08-testing/testing-strategy.md` §12) and a requirement traceability entry.

### 1.1 Feature implementation

| # | Check | Requirement | Verification |
|---|---|---|---|
| **DoD-1** | Feature implemented against requirement IDs | All affected `PA-xx` (and `DEC-xx`, `NFR-xx`) IDs are listed in a traceability table in the changed file or in a linked spec. | Traceability table present; every listed ID can be verified against `requierments.md`. |
| **DoD-2** | Business rules implemented, including edge cases | All business rules listed in the domain's `03-domain/*.md` BR-xxx section are coded and tested. Edge cases from the baseline's acceptance criteria are handled. | Business rule test cases exist and pass; edge cases from BR-xxx are covered. |
| **DoD-3** | Permissions verified for every affected role and scope | Authorization matrix has entries for every (role, scope, route) combination affected by the change. | `go test ./... -run=Authorization` passes; matrix entries exist for new/changed routes. |
| **DoD-4** | Tests pass at unit/integration/feature level | Unit: `_test.go` table-driven tests pass. Integration: `tests/feature` via `tests.New(t)` passes. Feature: HTTP journeys return expected statuses and data. | `go test ./...` passes (including `-race`). Specific test suites run and pass. |
| **DoD-5** | API documentation updated (contract + conventions) | `05-api/openapi.yaml` updated if API surface changed; contract tests pass. | OpenAPI lint passes; `go test ./tests/contract/...` passes. |
| **DoD-6** | Error handling complete: typed errors, standard envelope, user-visible messages | Errors are wrapped with `%w` where appropriate; API returns the standard error envelope (`{"error":{code,message,request_id,details}}`); user-facing messages are present for all failure paths. | `go vet ./...` clean; error envelope tested in feature tests; `support.RenderError` used. |
| **DoD-7** | Audit requirements satisfied for every privileged action | Every privileged mutation writes an audit row (actor, action, resource type, resource ID, timestamp, request ID, before/after). Asserted in tests. | Audit test assertions pass; `audit.Record*` called in the same transaction as the business change. |
| **DoD-8** | User-facing documentation/help text updated where the member sees a change | If the change alters a UI flow, a help text, or a page, the relevant `docs/` entry is updated. | Documentation diff shows the change; linked from the change record. |

### 1.2 Quality gates that block acceptance

These are the **G-x** gates from `docs/08-testing/testing-strategy.md` §12. A change must not be mergeable unless **all** gates pass.

| Gate | Condition | Enforcer |
|---|---|---|
| **G-1** | `go test ./...` passes, including `-race` for the feature package | CI pipeline |
| **G-2** | `go vet ./...` clean; `gofmt -l .` empty | CI pipeline + pre-commit |
| **G-3** | `npm run types:check` and `npm run check` clean | CI pipeline |
| **G-4** | New/changed behaviour has tests at the right layer (§2 of testing-strategy) | Code reviewer + CI |
| **G-5** | Every new protected route has an authorization matrix entry | CI (generated from route table) |
| **G-6** | Every new state or transition has allowed/denied tests | CI (state test files) |
| **G-7** | OpenAPI updated when an API surface changed; contract check passes | CI (contract test suite) |
| **G-8** | No new Critical/High security finding | Security engineer review + `govulncheck` |
| **G-9** | Migration reviewed for forward compatibility and deploy safety | Code reviewer + CI (migration order check) |
| **G-10** | Docs updated (`docs/` spec affected by the change) | Code reviewer |
| **G-11** | Audit coverage: every privileged mutation writes an audit row (asserted in tests) | CI (audit test assertions) |
| **G-12** | No secret, token, or password hash in code, fixtures, logs, or responses | CI (secret scanning) + reviewer |

**A change is not mergeable unless every gate passes.** If any gate fails, the change must be fixed before merging.

### 1.3 Review checklist (pre-merge)

Before a change is approved and merged, the reviewer (or code reviewer) confirms each item:

- [ ] **RC-1** Requirement traceability: the change traceability table lists all affected `PA-xx`, `DEC-xx`, `NFR-xx` IDs. Unlisted items are flagged and resolved.
- [ ] **RC-2** Baseline compliance: the change does not contradict the frozen baseline (`requierments.md`) without a documented `DEC-xx` provisional decision amendment.
- [ ] **RC-3** Convention compliance: Go code matches `coding-standards.md` §1 (handler/action/model patterns, error wrapping, money, time, JSON tags, validation). Frontend matches §2 (Inertia props, Tailwind v4, forms, accessibility).
- [ ] **RC-4** Test coverage: tests exist at the appropriate layer for all new behavior; no "chasing a coverage percentage" — tests map to requirement IDs and edge cases.
- [ ] **RC-5** OpenAPI consistency: if an API surface changed, `05-api/openapi.yaml` is updated and contract tests pass.
- [ ] **RC-6** Audit coverage: every privileged mutation in the change writes an audit row; the audit test assertions pass.
- [ ] **RC-7** No secrets: no credentials, tokens, or password hashes in code, fixtures, logs, or responses. `git diff` checked for accidental commits of `~/.secrets` values.
- [ ] **RC-8** Performance impact: if the change affects critical paths (directory search, event registration, donation webhook, ballot submission), a performance impact note is documented (or a load test runs).
- [ ] **RC-9** Operations impact: new jobs, new env vars, new alerts, new backup needs are documented. Operations team is notified if needed.
- [ ] **RC-10** Definition of Done record: the `10-ai-development/definition-of-done.md` checklist is attached to the change (e.g. in a PR comment or linked issue), with all items checked off and requirement IDs referenced.

---

## 2. Mapping DoD items to quality gates

| DoD Item | Related Quality Gate(s) | Description |
|---|---|---|
| DoD-1 → G-4 | Traceability table + test mapping | Ensures every new behavior maps to a requirement ID and has a test. |
| DoD-2 → G-4, G-6 | Business rule tests + state transition tests | Verifies the core business rules are implemented and every state transition has allowed/denied tests. |
| DoD-3 → G-5 | Authorization matrix | Ensures every new protected route has a matrix entry preventing privilege escalation. |
| DoD-4 → G-1, G-6 | Full test suite + state tests | Verifies tests pass at all layers and state machines have complete test coverage. |
| DoD-5 → G-7 | OpenAPI + contract tests | Ensures the API contract is kept in sync with code changes. |
| DoD-6 → G-8, G-12 | Error handling + secret scanning | Verifies errors are properly typed/wrapped and no secrets leak into code/fixtures. |
| DoD-7 → G-11 | Audit test assertions | Verifies every privileged path has an audit row and it's tested. |
| DoD-8 → G-10 | Docs updated | Ensures user-facing docs keep pace with code changes. |

---

## 3. DoD for AI-generated code

When an AI coding agent produces code for this repo, the following additional checks apply (on top of the regular DoD):

- [ ] **AI-DoD-1** The code follows the project's Go/TypeScript conventions (per `coding-standards.md`) — no speculative abstractions, proper error wrapping, correct JSON tags, proper money/time handling.
- [ ] **AI-DoD-2** Requirement IDs are traced: every new code path references at least one `PA-xx` or `DEC-xx` or `NFR-xx` ID in a comment or traceability table.
- [ ] **AI-DoD-3** Framework APIs are verified against the installed docs at `/home/arifkhan/go/pkg/mod/go.laravel.com@v0.2.0/docs/` — no invented APIs.
- [ ] **AI-DoD-4** UUIDv7 is used for domain entity primary keys; int64 for framework-owned tables; ForeignID/ForeignUUID for FKs.
- [ ] **AI-DoD-5** Monetary amounts use `numeric.Decimal`; no `float64` for money.
- [ ] **AI-DoD-6** Time via `date.Now(ctx)`; no `time.Now()` in application code.
- [ ] **AI-DoD-7** Status enums have named constants and `table.Enum` constraints in migrations.
- [ ] **AI-DoD-8** Policies in `policies/` returning `auth.Ability`; `auth.Authorize(r, …)` in handlers/actions.
- [ ] **AI-DoD-9** Visibility projection (`visibility.Apply()`) on every personal-data listing.
- [ ] **AI-DoD-10** No MVP/phase language in any documentation or code comments.
- [ ] **AI-DoD-11** Mermaid diagrams (if any) fenced with ```mermaid.
- [ ] **AI-DoD-12** Traceability table present in the file(s) modified; `UNTRACEABLE` flagged and resolved.

If any AI-DoD item fails, the code must be revised before the change can satisfy the regular DoD checklist.

---