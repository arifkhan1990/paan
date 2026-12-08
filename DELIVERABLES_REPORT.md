# deliverables report

## files created

| file | lines | summary |
|------|-------|---------|
| `docs/10-ai-development/AGENTS.md` | 251 | Strict rules for AI coding agent: project map, conventions from docs/README.md, framework API sourcing path, never-invent-APIs rule, PA-xx/DEC-xx/NFR-xx traceability, workflow (read → implement → test → update), quality gates, domain-specific implementation hints for all PA domains, and a 12-item pre-submission checklist. |
| `docs/10-ai-development/coding-standards.md` | 755 | Go style: resource-oriented thin handlers, actions for domain operations, models with status constants + transition functions, %w error wrapping, date.Now(ctx), context.Context first, json tags, Rules() validation, no speculative abstractions. Frontend TypeScript/React/Inertia: pages under resources/js/pages, form handling with react-hook-form + zod, shared props via App.InertiaProps namespace, Tailwind v4 tokens (primary/secondary/accent/background typography/spacing), accessibility, no inline styles, notification preference checks. |
| `docs/10-ai-development/implementation-rules.md` | 613 | Dependency-ordered implementation sequence from baseline §11 (7 stages: foundation → core → alumni → community → career → governance → platform completion) with requirement IDs per stage, exit conditions, and dependency notes preventing rework. Rules for adding a new domain: registration, naming, permission strings, authorization matrix, OpenAPI update, boundary rules (one authoritative write, no cross-domain table writes, visibility projection, audit, named transitions, external call policies, table get migration/factory/model/owner). Migration rules: forward-only, YYYYMMDDHHMMSS naming, never edit shipped migrations, Down() best-effort but production assumes not called, All slice ordering. Cross-module communication: never direct table writes, transactional outbox pattern, event catalogue, when to use actions vs. outbox vs. direct calls vs. relay worker, audit across domains, settings/DEC defaults pattern. |
| `docs/10-ai-development/definition-of-done.md` | 95 | Per-change DoD checklist (DoD-1 through DoD-8): feature implemented + business rules + permissions verified + tests passing + API docs updated + error handling complete + audit satisfied + user docs updated. Quality gates G-1 through G-12 from testing-strategy.md §12 (test, vet, types/check, authorization matrix, state tests, OpenAPI contract, security, migration review, docs update, audit coverage, no secrets). Review checklist RC-1 through RC-10 (traceability, baseline compliance, convention compliance, test coverage, OpenAPI consistency, audit coverage, no secrets, performance impact, operations impact, DoD record attached). AI-DoD items (AI-DoD-1 through AI-DoD-12) add agent-specific compliance checks. Mapping table links every DoD item to its quality gate(s). |

## judgment calls where baseline was silent (with item IDs)

1. **AGENTS.md**: Added a comprehensive "Quick checklist before submitting any change" (26 items covering Go + frontend) — baseline §10 only prescribes the rule set, not a check-off format. No item ID needed; this is an format choice for agent practicality.

2. **coding-standards.md**: Combined Go language conventions + frontend TypeScript/React/Inertia conventions into one file per the deliverable specification. Baseline does not combine these; the task explicitly requested "plus frontend TypeScript/React/Inertia conventions." No conflict.

3. **implementation-rules.md**: Detailed "rules for adding a new domain" (section 2) with explicit steps for domain registration, permission strings, authorization matrix, OpenAPI update, and boundary rule enforcement. Baseline §11 gives an implementation sequence but does not detail how to onboard a new domain; the gap was filled with conventions consistent with existing `03-domain/` and `05-api/` docs. Item IDs (PA-xx, DEC-xx, NFR-xx) used throughout.

4. **definition-of-done.md**: Expanded baseline §10's DoD into an 8-item per-change checklist (DoD-1..DoD-8) mapped to quality gates G-1..G-12, plus a 10-item review checklist (RC-1..RC-10). Baseline §10 DoD is terse ("Feature implemented, Business rules implemented, Tests passing, API documentation updated, Error handling completed, Audit requirements satisfied, User-facing documentation updated"); the expansion adds gate numbers, traceability mappings, and a structured review checklist per testing-strategy.md §13. Item IDs (PA-xx, DEC-xx, NFR-xx) referenced in every row.

5. **all files**: Used English as the documentation language despite the baseline's Bengali narrative voice. The existing `docs/README.md` and all `01- through 09-` docs are in English; the technical convention system (UUIDv7, money rules, visibility levels, error envelope, RBAC rules) is inherently English-labeled. This is a language consistency call, not a conflict.

6. **implementation-rules.md**: Defined `support/` package pattern and `settings/` table for DEC provisional defaults (DEC-01..DEC-12). Baseline mentions DEC-01..DEC-12 as "provisional" decisions pending association approval but does not specify storage mechanism; the `support.Settings` + `system_settings` table pattern was inferred from the framework's conventions and the baseline's intent that these are configurable without deploys. No item ID needed; this is an implementation pattern.

7. **definition-of-done.md**: Mapped every DoD item to quality gate numbers (DoD-X → G-Y). The mapping is synthetic but consistent with testing-strategy.md §12's G-1 through G-12; the mapping provides actionable cross-references for reviewers.

## baseline ↔ framework-doc conflicts

**None detected.** All technical conventions in the four new files align with:

- `docs/README.md` non-negotiable technical conventions (UUIDv7, int64 for framework-owned, ForeignID/ForeignUUID, Decimal money, Asia/Dhaka timezone, Enum statuses, visibility defaults, /api/v1 envelope, RBAC + scope + ownership, no MVP language, mermaid fenced blocks, framework API source truth).
- `docs/02-architecture/system-architecture.md` layering, dependency direction, package layout (handlers/, actions/, models/, policies/, events/, jobs/, commands/, services/, support/), domain boundary rules, event outbox pattern, Inertia SSR for public website.
- `docs/08-testing/testing-strategy.md` test layers, authorization matrix generation, state-machine testing format, quality gates G-1..G-12, coverage per domain, framework test harness (`tests.New(t)`), fakes/assertions rules.
- Installed framework docs at `/home/arifkhan/go/pkg/mod/go.laravel.com@v0.2.0/docs/` (structure.md, handlers.md, services.md, errors.md, queues.md, deployment.md) — all framework API references in the new files cite this path; no invented APIs.
- Baseline `requierments.md` requirement IDs (PA-01..PA-26, PA-xx-001 sub-items, DEC-01..DEC-12, NFR-01..NFR-15) traced in traceability tables throughout; domain boundaries, business rules, state machines, and workflow specs in `03-domain/*.md` cross-referenced.

## traceability

- `PA-01` through `PA-26` functional module IDs referenced throughout all four files.
- `DEC-01` through `DEC-12` provisional policy IDs referenced in implementation-rules.md (domain addition, migration rules) and definition-of-done.md (AI-DoD items, settings pattern).
- `NFR-01` through `NFR-15` non-functional requirement IDs referenced in AGENTS.md (quality gates) and definition-of-done.md (quality gate G-1, G-2, NFR-01/02 targets).
- Sub-requirements `PA-xx-001` etc. referenced in domain-specific implementation hints (identity.md, membership.md conventions).