# PAAN Specification Set — Index & Conventions

Primeasia Alumni Network (PAAN) · Alumni Management & Engagement Platform

This directory holds the implementation-ready specification set for PAAN. The
frozen product baseline is [`../requierments.md`](../requierments.md) (PRD +
architecture baseline). Every document in this set derives from that baseline;
when a document and the baseline disagree, the baseline wins until an approved
amendment is recorded here.

## Documents

| # | Document | File |
| --- | --- | --- |
| 01 | Product Requirements Document | `01-product/PRD.md` |
| 01 | Product Vision | `01-product/product-vision.md` |
| 01 | Functional Requirements | `01-product/functional-requirements.md` |
| 01 | Acceptance Criteria | `01-product/acceptance-criteria.md` |
| 02 | System Architecture | `02-architecture/system-architecture.md` |
| 02 | Domain Architecture | `02-architecture/domain-architecture.md` |
| 02 | Architecture Decisions (ADR) | `02-architecture/architecture-decisions.md` |
| 02 | Deployment Architecture | `02-architecture/deployment-architecture.md` |
| 02 | Integration Architecture | `02-architecture/integration-architecture.md` |
| 03 | Domain specs (identity, academic, membership, community, career, events, finance, governance) | `03-domain/*.md` |
| 04 | Database ERD | `04-database/erd.md` |
| 04 | Schema Specification | `04-database/schema-specification.md` |
| 04 | Data Dictionary | `04-database/data-dictionary.md` |
| 05 | OpenAPI contract | `05-api/openapi.yaml` |
| 05 | API Conventions | `05-api/api-conventions.md` |
| 05 | Authentication (API) | `05-api/authentication.md` |
| 06 | Design System | `06-ux/design-system.md` |
| 06 | Sitemap | `06-ux/sitemap.md` |
| 06 | Screen Specifications | `06-ux/screen-specifications.md` |
| 07 | Threat Model | `07-security/threat-model.md` |
| 07 | Access Control | `07-security/access-control.md` |
| 07 | Privacy Policy Requirements | `07-security/privacy-policy-requirements.md` |
| 08 | Testing Strategy | `08-testing/testing-strategy.md` |
| 08 | Test Cases | `08-testing/test-cases.md` |
| 09 | Deployment | `09-operations/deployment.md` |
| 09 | Monitoring | `09-operations/monitoring.md` |
| 09 | Backup & Recovery | `09-operations/backup-recovery.md` |
| 09 | Incident Response | `09-operations/incident-response.md` |
| 10 | AI Development Guide | `10-ai-development/AGENTS.md` |
| 10 | Coding Standards | `10-ai-development/coding-standards.md` |
| 10 | Implementation Rules | `10-ai-development/implementation-rules.md` |
| 10 | Definition of Done | `10-ai-development/definition-of-done.md` |

## Traceability

- Functional requirements keep their baseline IDs: `PA-01` … `PA-26`,
  sub-requirements `PA-01-001`, etc. Every spec, test case, and acceptance item
  references these IDs so nothing drifts from the baseline.
- Provisional policy decisions keep their IDs: `DEC-01` … `DEC-12`. They are
  defaults pending association approval — never presented as final policy.
- Non-functional requirements keep `NFR-01` … `NFR-15`.

## Non-negotiable technical conventions

These apply to every specification and to the code. Deviations require an
amendment recorded in this file.

### Stack

- Backend: **Laravel Go** (`go.laravel.com` v0.2.0), Go 1.27, module `app`.
  Framework docs for the installed version:
  `/home/arifkhan/go/pkg/mod/go.laravel.com@v0.2.0/docs/` — the source of
  truth for every framework API. Never invent framework APIs.
- Frontend: React 19 + Inertia v3 + TypeScript + Tailwind CSS v4.
- Database: PostgreSQL. Cache/queue: framework-supported stores (Redis-capable).
- Storage: S3-compatible adapter behind the framework filesystem abstraction.

### Keys and relationships

- Domain entities (all new tables except framework-owned ones) use
  **UUIDv7 primary keys**: `table.UUID()` in migrations, `uuid.UUID` in models.
  The framework generates a time-ordered v7 UUID on create when the field is
  zero.
- Framework-owned tables keep their scaffold keys: `users.id` is `int64`
  (auto-increment), as are `sessions`, `cache`, `jobs`, `workflow_*`.
- Foreign keys to `users` are `ForeignID("user_id")` → `int64`. Foreign keys
  between domain entities are `ForeignUUID`.
- Every FK declares its referential action explicitly (`CascadeOnDelete`,
  `NullOnDelete`, or `RestrictOnDelete`); no silent defaults.

### Money

- All monetary amounts are `table.Decimal(total, places)` /
  `numeric.Decimal` — never floats.
- Base reporting currency is **BDT**. Foreign-currency receipts store original
  currency, original amount, exchange rate, and BDT equivalent as separate
  fields.
- Posted financial records (journal entries and their lines) are immutable:
  corrections happen by reversal + correcting entry.

### Time

- Store UTC. Display timezone configurable, default `Asia/Dhaka`.
- Read the clock through `date.Now(ctx)` in application code.

### Status enums and lifecycles

- Status columns are text with a named string type + constants declared next
  to the model (e.g. `models.VerificationStatus`), constrained in the
  migration with `table.Enum` or a check.
- Every state machine (verification, membership, event, job application,
  financial approval, election) is specified in `03-domain/*.md` with allowed
  transitions, actor permissions, emitted events, and audit requirements —
  and implemented as an explicit transition function, never as a free-form
  status update.

### Field visibility

- Profile fields carry one of: `public`, `verified_members`, `connections`,
  `private`. Default for personal contact data (email, phone, exact address)
  is `private`. Public directory output only ever includes fields explicitly
  set to `public` by the member.

### API

- Base path `/api/v1`. JSON in and out. UUID identifiers in URLs.
- Standard error envelope:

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

- Error codes are defined centrally in `05-api/openapi.yaml`.
- Critical operations (payments, verification decisions, ballot submission,
  event registration) require idempotency keys.

### Authorization

- RBAC = role + scope (department / chapter) + resource ownership, deny by
  default, least privilege, maker-checker separation for financial approvals.
- Roles are seeded data, not hardcoded checks. Permissions are named strings
  (`membership.verify`, `finance.post`, …) seeded into `permissions`.
- Policies live in `policies/` (or the model file for model-specific
  abilities) per framework convention.

## Writing rules for this set

1. Specifications are implementation-ready: exact table names, column names,
   endpoint paths, permission strings, and state transitions — not vibes.
2. No MVP / phase language. The scope is the full agreed scope; internal
   development sequence lives only in `02-architecture/system-architecture.md`.
3. Mermaid is embedded as fenced ```mermaid blocks (the source of the
   exported images in `../diagrame/`).
4. Framework-dependent claims cite the installed framework docs.
5. Anything the association must decide stays marked `DEC-xx (provisional)`.
