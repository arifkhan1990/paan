# 10 · Implementation Rules — PAAN

Dependency-ordered implementation sequence, domain addition rules, migration rules, and cross-module communication conventions.

---

## 1. Dependency-ordered implementation sequence

The baseline (§11, §8.2) defines an internal engineering order — not phases, not an MVP. The delivered product is the complete agreed scope. This order exists so dependencies are built before dependents and so framework validation gates are satisfied before architecture is locked.

### 1.1 Implementation stages (conforming to §8.2 of system-architecture.md)

| Stage | Packages and artifacts | Exit condition |
|---|---|---|
| **1. Project foundation** | Repo, framework, frontend, environment, database baseline, conventions | `bootstrap/app.go`, `routes/`, `resources/`, `support/`, `database/migrations`, CI skeleton, coding standards (`10-ai-development/`). Local + CI builds; `/up` healthy; test harness (`tests.New`) runs; framework capability record started (ADR-002 checklist). |
| **2. Core architecture** | Domain boundaries, identity, authorization, data ownership, API contract, state-machine framework | `models/User`, `policies/`, `roles`/`permissions` seeders, `audit/`, `outbox/`, `visibility/`, `money/`, `support.RenderError`, `05-api/openapi.yaml` skeleton. A protected endpoint enforces role+scope; audit row + request ID proven; OpenAPI lint passes. |
| **3. Alumni management** | Registration, verification, profiles, academic history, membership, directory | `handlers/accounts`, `handlers/verification`, `handlers/memberships`, `handlers/profiles`, `handlers/directory`, `academic/`, `membership/`, `verification/`, `directory/`. PA‑02…PA‑07 acceptance tests green; public directory respects visibility. |
| **4. Community & engagement** | Networking, posts, messaging, chapters, notifications | `community/`, `messaging/`, `chapters/`, `notify/`, `handlers/connections|posts|messages|chapters`. PA‑08/09/13/21 green; moderation queue works; notification preferences honoured. |
| **5. Career & programmes** | Job board, mentorship, events, scholarships, donations | `careers/`, `mentorship/`, `ticketing/`, `giving/`, `scholarships/`, `payments/`. PA‑10…PA‑12, PA‑15…PA‑17 green; provider webhook idempotency proven. |
| **6. Governance & administration** | Elections, committees, CMS, reports, financial management, audit completion | `governance/`, `elections/`, `content/`, `reporting/`, `ledger/`, `handlers/finance*`, `handlers/elections`, `handlers/reports`. PA‑14/18/19/20/22/23/24 green; trial balance reconciles; election rehearsal complete. |
| **7. Platform completion** | Security hardening, performance, accessibility, SEO, monitoring, deployment, backup, recovery, full regression | `09-operations/`, `08-testing/`, hardening changes. Full acceptance criteria checked with evidence (`../01-product/acceptance-criteria.md`). |

### 1.2 Dependency notes that prevent rework

- **Steps 3–6 all depend on stage 2's audit, outbox, visibility, and money primitives.** Building a feature before them means retrofitting those concerns later.
- **Finance (stage 5)** depends on `payments/` (stage 4) and `money/` (stage 2); donations must not be implemented before the ledger can post.
- **Elections (stage 6)** depend on membership state (stage 3) because eligibility reads it.
- **Reporting (stage 6)** depends on the tables it aggregates; metric definitions are written as each domain lands, not at the end.
- **Platform completion (stage 7)** depends on all prior stages being complete; regression tests grow monotonically.

### 1.3 Requirement ID mapping per stage

| Stage | Primary requirement IDs |
|---|---|
| 1 | NFR-11, NFR-12, CI setup |
| 2 | PA-22, PA-24, NFR-06, NFR-11 |
| 3 | PA-02, PA-03, PA-04, PA-05, PA-06, PA-07 |
| 4 | PA-08, PA-09, PA-13, PA-21 |
| 5 | PA-10, PA-11, PA-12, PA-15, PA-16, PA-17 |
| 6 | PA-14, PA-18, PA-19, PA-20, PA-22, PA-23, PA-24 |
| 7 | All — full regression against acceptance criteria |

---

## 2. Rules for adding a new domain

Adding a new domain (e.g. a new functional module) must follow these rules to preserve consistency, traceability, and the modular monolith architecture.

### 2.1 Domain registration

1. **Create a domain architecture entry** in `docs/03-domain/<domain-name>.md` following the format of existing domain files (identity.md, membership.md, etc.). Include:
   - Purpose and boundary (in-scope / out-of-scope)
   - Aggregate roots and entities with tables
   - Business rules with BR-<domain>-NNN IDs
   - State machines with mermaid diagrams and transition tables
   - Domain events (emitted + consumed)
   - Data ownership matrix
   - Requirement traceability table (PA-xx, DEC-xx, NFR-xx)

2. **Register the domain in the project structure**:
   - Add the domain package under `app/<domain>/` (e.g. `app/finance/`, `app/governance/`, `app/scholarships/`).
   - Create sub-folders: `domain/`, `application/`, `infrastructure/`, `events/`, `errors/`, `valueobjects/`.
   - Register the domain's migration folder in `database/migrations/migrations.go` (the `All` slice).
   - Register the domain's seed data (roles, permissions, chart of accounts entries, etc.) in `database/seeders/` — each domain seeds its own domain-specific data.

3. **Add domain-specific permissions**:
   - Define permission strings in `app/support/visibility/` or a dedicated `permissions.go` within the domain.
   - Seed the permission into the `permissions` table via the seeder.
   - Create a policy file `app/policies/<domain>.go` returning `auth.Ability` for the domain's resources.

4. **Update the authorization matrix** (`tests/feature/authorization_matrix_test.go` or equivalent):
   - Every new route must have an entry for each role × scope × route combination.
   - The matrix is generated and checked in CI; a new route without a matrix entry fails the build.

5. **Update OpenAPI contract** (`05-api/openapi.yaml`):
   - Add the new domain's endpoints, request/response schemas, and error codes.
   - Run contract tests (`go test ./tests/contract/...`) to verify compatibility.

### 2.2 Naming conventions for new domains

- **Package name**: lowercase, matching the directory name (e.g. `finance`, `governance`, `scholarships`).
- **Model type constants**: exported constants beside the model (e.g. `models.FinanceStatus`, `models.GovernanceStatus`).
- **State machine transition functions**: `func (X) Decide(...) error` style; named transitions only.
- **Domain event names**: PascalCase, emitted via `outbox.Record()`. Convention: `<Domain><Event>` (e.g. `FinanceJournalEntryPosted`, `GovernanceElectionPublished`).
- **Permission strings**: lowercase with dot separator (e.g. `finance.post`, `governance.electorate.view`).
- **Migration naming**: `YYYYMMDDHHMMSS_descriptive.go` — chronological order, forward-only.

### 2.3 Domain boundary rules (from system-architecture.md §9)

When adding a new domain, these boundary rules must be respected:

1. **One authoritative write per fact.** A fact belongs to exactly one domain. Other domains read it through a read model or domain event.
2. **No cross-domain table writes.** A domain never writes another domain's table directly. Use `actions/` orchestration or domain events for cross-domain work.
3. **Every listing that returns personal data goes through `visibility/`.** Even new domains must project data through the visibility projection functions.
4. **Every privileged mutation is audited in the same transaction.** New domains must write audit rows for all privileged actions.
5. **Every state change is a named transition with allowed-from states.** No free-form status updates.
6. **Every external call has a timeout, a retry policy, and an idempotency story.**
7. **Every new table gets a migration, a factory, a model, and a documented owner domain.**
8. **No feature ships without its tests, OpenAPI update, and docs update** (definition of done, `10-ai-development/definition-of-done.md`).

---

## 3. Migration rules

### 3.1 Forward-only migrations

- **Never edit an existing migration file** that has already been applied to a database. If a change is needed, create a **new migration** that adds/moves data or alters the schema forward.
- Migration naming convention: `YYYYMMDDHHMMSS_description.go` — chronological order.
- If a migration must be reversed, write a `Down()` that is safe and idempotent, but **assume `Down()` will not be called in production** — treat migrations as forward-only.
- Database schema changes that risk data loss require **explicit approval and a backup strategy** (per `requierments.md §1186`).

### 3.2 Migration structure

Each migration file exports `Up()` and `Down()` functions:

```go
package migrations

import "github.com/cursor/laravel-go/database/migration"

func Up() error {
    // Create table, add columns, insert seed data, etc.
    // Use UUIDv7 for domain entity tables: migration.UUID("id")
    // Use ForeignID("user_id") → int64 for FK to users
    // Use ForeignUUID for FK between domain entities
    // Declare referential actions explicitly: CascadeOnDelete, NullOnDelete, RestrictOnDelete
    return nil
}

func Down() error {
    // Safe reverse — assume not called in production
    // If dropping tables, use IF EXISTS / CASCADE cautiously
    // If renaming columns, document the data loss risk
    return nil
}
```

### 3.3 Migration do-not-do list

- ❌ Do **not** modify a shipped migration's `Up()` or `Down()` after it has been applied.
- ❌ Do **not** use `float` or `double` for monetary columns — use `numeric(total, places)` or `decimal(total, places)`.
- ❌ Do **not** omit the `OnDelete` action on foreign keys.
- ❌ Do **not** create a table without a primary key (UUIDv7 for domain entities, auto-increment int64 for framework-owned).
- ❌ Do **not** add a column without a default value or `NULL` capability if the column is optional.

### 3.4 Migration and the `migrations.go All` slice

- All migration files are listed in `database/migrations/migrations.go` via the `All` slice.
- New migrations are added by appending to the `All` slice in chronological order.
- The framework runs `migrations.All` during `bootstrap.Options()` setup (`requierments.md` references `Migrations: migrations.All`).
- Migration order matters: if migration A creates a table that migration B references, A must precede B in the `All` slice.

### 3.5 Example: forward migration for verification cases

```go
// database/migrations/20240101_000001_create_verification_cases.go
package migrations

import (
    "fmt"
    "github.com/cursor/laravel-go/database/migration"
)

func Up() error {
    return migration.Table("verification_cases").Create(&migration.TableCreation{
        Columns: map[string]migration.Column{
            "id": {
                Type:       "uuid",
                Default:    "gen_random_uuid()",
                IsPrimary:  true,
                Comment:    "UUIDv7 primary key, time-ordered on create",
            },
            "user_id": {
                Type:      "uuid",
                Comment:   "FK to users (framework-owned, int64)",
                Default:   "NULL",
                OnDelete:  "Restrict",
            },
            "status": {
                Type:      "text",
                Enum:      []string{"draft", "submitted", "under_review", "verified", "rejected", "resubmitted", "appealed", "withdrawn", "escalated"},
                Default:   "draft",
                Comment:   "Verification case status — explicit transitions only",
            },
            "decided_at": {
                Type: "timestamptz",
                Comment: "Timestamp when the decision was made",
            },
            "decision_reason": {
                Type: "text",
                Comment: "Human-readable reason for the decision",
            },
            "reviewer_id": {
                Type:      "uuid",
                Comment:   "FK to users (the reviewing member)",
                Default:   "NULL",
                OnDelete:  "Restrict",
            },
            "membership_id": {
                Type:      "uuid",
                Comment:   "FK to memberships",
                Default:   "NULL",
                OnDelete:  "SetNull",
            },
            "academic_record_id": {
                Type:      "uuid",
                Comment:   "FK to academic_records",
                Default:   "NULL",
                OnDelete:  "Restrict",
            },
            "duplicate_flag": {
                Type: "boolean",
                Default:  false,
                Comment: "Set when duplicate identity detection triggers",
            },
            "request_id": {
                Type:      "varchar(36)",
                Comment: "Request correlation ID from the incoming API request",
            },
        },
        ForeignKeys: []migration.ForeignKey{
            {
                Column:    "user_id",
                References: "users",
                RefColumn: "id",
                OnDelete:  "Restrict",
            },
            {
                Column:    "membership_id",
                References: "memberships",
                RefColumn: "id",
                OnDelete:  "SetNull",
            },
            {
                Column:    "academic_record_id",
                References: "academic_records",
                RefColumn: "id",
                OnDelete:  "Restrict",
            },
            {
                Column:    "reviewer_id",
                References: "users",
                RefColumn: "id",
                OnDelete:  "Restrict",
            },
        },
    })
}

func Down() error {
    // Forward-only: in production, Down is never run.
    // Safely drop only if no data depends on this table.
    return migration.Table("verification_cases").Drop()
}
```

### 3.6 New migration for schema evolution

When the schema needs to evolve (new column, new table, index change):

1. Create a **new** migration file with a later timestamp than all existing migrations.
2. The `Up()` function adds the new column or creates the new table.
3. The `Down()` function is best-effort but production assumes it won't run.
4. If the new column has a default value, set it in the migration so existing rows are not broken.
5. If the change is data-moving (e.g. migrating data from one column to another), create a seeder/factory step within the migration's `Up()`.

Example: adding a `verified_at` column to verification cases:

```go
// database/migrations/20240615_000100_add_verification_timestamps.go
package migrations

func Up() error {
    return migration.Table("verification_cases").Alter(&migration.TableAlteration{
        Action: "add_column",
        Column: "verified_at",
        Type:   "timestamptz",
        Default: "NULL",
        Comment: "When the case was verified (null if not yet verified)",
    })
}

func Down() error {
    // Best-effort reverse; production assumes this won't run
    return migration.Table("verification_cases").DropColumn("verified_at")
}
```

---

## 4. Cross-module communication rules

### 4.1 Never direct table writes between domains

**Rule:** A domain module must **never** write directly to another domain's database table. All cross-domain interaction happens through:

1. **Domain events** via the transactional outbox (`outbox_events`).
2. **Application services/actions** that orchestrate work across domains.
3. **Explicit API calls** through the REST API or Inertia endpoints.

### 4.2 Transactional outbox pattern

Critical workflows must use the transactional outbox pattern:

1. **Write the business record** in the same database transaction.
2. **Write the domain event** to `outbox_events` in the same transaction.
3. **Commit the transaction.**
4. **A relay worker** (queue job) reads pending outbox events and dispatches them to the appropriate consumers.
5. **Consumers are idempotent** — repeating the same event with the same idempotency key returns the stored result and creates no second record.

Example workflow: membership officer approves a verification case (from `AGENTS.md` §6):

```go
// actions/verification.go — DecideVerification
func DecideVerification(ctx context.Context, vc *models.VerificationCase, decision, reason string) (models.VerificationCase, error) {
    tx := db.MustBegin(ctx)

    // 1. Update the case status
    vc.Decide(decision, reason)

    // 2. Write audit record
    if err := audit.RecordDecision(tx, user, vc, decision, reason); err != nil {
        tx.Rollback()
        return *vc, err
    }

    // 3. Emit domain event via outbox (same tx)
    event := events.AlumniVerified{
        CaseID:    vc.ID,
        UserID:    vc.UserID,
        MembershipID: vc.MembershipID,
        AlumniID:  vc.AlumniID,
        VerifiedAt: vc.DecidedAt,
    }
    if err := outbox.Record(tx, event); err != nil {
        tx.Rollback()
        return *vc, err
    }

    // 4. Commit — the relay worker will dispatch the event
    if err := tx.Commit(ctx); err != nil {
        return *vc, fmt.Errorf("%.w: commit failed: %w", models.ErrCommitFailed, err)
    }

    return *vc, nil
}
```

The relay worker then dispatches `AlumniVerified` to consumers:
- **Identity domain**: assigns the `Verified Alumni` role with scope `global` to the user.
- **Directory domain**: refreshes the member's visibility in the public directory.
- **Notifications domain**: sends a "welcome to the member portal" notification.
- **Finance domain**: if the user has a pending membership fee, queue the payment setup.

### 4.3 Domain events catalogue (from `docs/03-domain/identity.md` and `docs/03-domain/membership.md`)

| Event | Trigger | Consumers |
|---|---|---|
| `UserRegistered` | Registration complete | notifications (welcome), membership (create pending shell), audit |
| `EmailVerified` | Email verified | membership (allow verification submission), notifications |
| `VerificationSubmitted` | Evidence submitted | notifications, admin queue, audit |
| `AlumniVerified` | Verification approved | identity (role assignment), directory (listing eligibility), notifications, analytics |
| `VerificationRejected` | Decision reject | notifications, audit |
| `MembershipSuspended` | Membership suspended | access control (session revocation confirm), community (hide content), notifications |
| `MembershipReinstated` | Membership reinstated | access control, notifications |
| `MembershipResigned` | Member resigns | access control, notifications, analytics |
| `MemberRecordedDeceased` | Record deceased | notifications suppression, directory removal |
| `MembershipCardIssued` / `MembershipCardRevoked` | Card issue/revocation | notifications, audit |
| `JournalEntryPosted` | Financial entry posted | reporting, audit |
| `DonationReceived` | Payment confirmed | donations, finance |
| `ElectionPublished` | Election opened | governance |
| `ContentPublished` | Content published | CMS, public website |
| `ConnectionAccepted` | Connection approved | networking, notifications |
| `PostCreated` | Post created | networking, directory (if visible) |
| `CommentAdded` | Comment added | networking |
| `ChapterCreated` | Chapter approved | chapters |
| `AcademicRecordVerified` | Academic record verified | verification (sets prerequisite flag) |

### 4.4 Outbox event structure

Every domain event written to the outbox has this minimum structure:

```go
type AlumniVerified struct {
    ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
    CaseID    uuid.UUID // the verification case that was approved
    UserID    uuid.UUID // the user who was verified
    MembershipID uuid.UUID // the membership that was activated
    AlumniID  string    // the permanent alumni ID (PAAN-YYYY-NNNNNN)
    VerifiedAt time.Time // when the decision was made
    RequestID string    // correlation ID from the incoming API request
    // Auditor fields
    CreatedAt time.Time
    CreatedBy uuid.UUID // who approved the decision
}
```

The `outbox_events` table schema (in the framework):

```sql
CREATE TABLE outbox_events (
    id UUID PRIMARY KEY,
    event_type VARCHAR(128) NOT NULL,   -- e.g. "AlumniVerified"
    payload JSONB NOT NULL,              -- the event struct as JSON
    occurred_at TIMESTAMP NOT NULL,      -- when the event was generated
    delivered_at TIMESTAMP,              -- when the relay delivered it
    attempts INTEGER DEFAULT 0,         -- retry count
    error_details TEXT,                 -- last error if delivery failed
    CONSTRAINT uq_outbox_request_id UNIQUE (request_id) -- idempotency
);
```

### 4.5 Event consumers must be idempotent

- **Idempotency key**: each event carries a `request_id` (from the incoming API request). If the same `request_id` is delivered again, the consumer returns the stored result and creates no second record.
- **Database unique constraints**: where applicable, unique constraints prevent duplicate effects (e.g., a user can only be assigned a role once; a journal entry can only be posted once).
- **Relay worker**: reads `status = 'pending'` events, dispatches to consumers, updates `status = 'delivered'` on success, or `status = 'failed'` after max retries with an alert.

Example idempotent consumer:

```go
// listeners/alumni_verified_listener.go
package listeners

import (
    "context"
    "app/models"
    "app/audit"
    "app/events"
)

func Handle(c context.Context, event events.AlumniVerified) error {
    // Look up existing assignment — if already assigned, return stored result (idempotent)
    existing, err := models.GetVerifiedAlumniAssignment(event.UserID, event.CaseID)
    if err == nil {
        // Already processed — idempotent return
        return nil
    }

    // Assign the Verified Alumni role
    user := models.MustGetUser(event.UserID)
    if err := auth.AssignRole(user, "verified_alumni", "global"); err != nil {
        return err
    }

    // Audit the assignment
    if err := audit.RecordRoleAssignment(event.UserID, "verified_alumni", "global", event.CreatedBy); err != nil {
        return err
    }

    return nil
}
```

### 4.6 Cross-domain orchestration via actions

For complex multi-domain workflows, use actions in `actions/` to orchestrate. An action can:

1. Begin a transaction.
2. Update multiple domains' tables (each within the same transaction).
3. Emit multiple domain events via the outbox.
4. Commit the transaction.

The action pattern ensures atomicity across domains where business rules require it, but the general principle is: **prefer events over direct writes**.

Example: membership renewal (cross-domain: membership + finance + identity):

```go
// actions/giving.go — RenewMembership
func RenewMembership(ctx context.Context, membershipID uuid.UUID, paymentID uuid.UUID) (models.Membership, error) {
    tx := db.MustBegin(ctx)

    // 1. Look up the current membership
    mem, err := models.MembershipByID(membershipID)
    if err != nil {
        tx.Rollback()
        return *mem, err
    }

    // 2. Create new membership row (next term)
    newMem := models.Membership{
        UserID:       mem.UserID,
        MembershipTypeID: mem.MembershipTypeID,
        Status:       "pending_verification", // start new term with pending status
        PreviousMembershipID: &membershipID,
        ExpiresAt:    calculateNextExpiry(mem.MembershipTypeID),
    }
    if err := models.Create(tx, newMem); err != nil {
        tx.Rollback()
        return *newMem, err
    }

    // 3. Mark old membership as superseded
    mem.Status = "superseded"
    if err := models.Save(tx, mem); err != nil {
        tx.Rollback()
        return *newMem, err
    }

    // 4. Record financial transaction
    if err := finance.PostJournalEntry(tx, models.JournalEntry{
        Purpose:      "membership_renewal",
        DebitAmount:  numeric.MustFromString("0"),
        CreditAmount: numeric.MustFromString(renewalFee),
        Currency:     "BDT",
        Description:  fmt.Sprintf("Membership renewal for %s (prev: %s)", newMem.ID, mem.ID),
        RelatedID:    newMem.ID,
    }); err != nil {
        tx.Rollback()
        return *newMem, err
    }

    // 5. Emit events
    if err := outbox.Record(tx, events.MembershipRenewed{
        MembershipID: newMem.ID,
        PreviousID:   membershipID,
        ValidFrom:    newMem.ExpiresAt, // or start date
        ValidTo:      newMem.ExpiresAt, // end date
    }); err != nil {
        tx.Rollback()
        return *newMem, err
    }

    // 6. Commit
    if err := tx.Commit(ctx); err != nil {
        return *newMem, fmt.Errorf("%.w: commit failed: %w", models.ErrCommitFailed, err)
    }

    return *newMem, nil
}
```

### 4.7 Communication summary: when to use what

| Situation | Mechanism |
|---|---|
| Single-domain state change | Direct model transition function + outbox event (if other domains need to know) |
| Cross-domain state change (e.g. verification → membership) | Action in `actions/` that updates both domains + emits events for each |
| Notification after an event | Outbox event + dedicated listener (decoupled) |
| Real-time reaction (e.g. session revocation on suspend) | Direct call within the same transaction (synchronous) |
| Background processing (e.g. directory refresh, email send) | Outbox relay worker (asynchronous, idempotent) |
| Financial entries that must be atomic with business event | Same transaction: model update + journal entry + outbox event |
| Election vote recording | Same transaction: ballot insert + voter eligibility check + event emission; idempotency via unique constraint on (voter_id, election_id, ballot_id) |

### 4.8 Audit across domains

Every privileged mutation must write an audit row, regardless of which domain originates the action. The audit record includes:

- **Actor ID**: who performed the action (user ID or system import)
- **Action**: what was done (e.g. "verification_decided", "membership_suspended", "journal_entry_posted")
- **Resource type**: the domain entity affected (e.g. "verification_case", "membership", "journal_entry")
- **Resource ID**: the specific record's UUID
- **Timestamp**: UTC time of the action
- **Request ID**: correlation ID from the incoming API request
- **Before/after metadata**: where appropriate (e.g. old status → new status)
- **Approval reference**: which policy/permission enabled the action

Audit writer helper:

```go
// audit/record.go
package audit

import "app/models"

func RecordDecision(ctx context.Context, actor models.User, case *models.VerificationCase, decision, reason string) error {
    return db.With(ctx).Create(&models.AuditLog{
        ActorID:      actor.ID,
        Action:       "verification_decided",
        ResourceType: "verification_case",
        ResourceID:   case.ID,
        Timestamp:    date.Now(ctx),
        RequestID:    ctx.Value("request_id").(string),
        Before: map[string]interface{}{
            "status": case.Status,
        },
        After: map[string]interface{}{
            "status": case.Status, // already updated by the case.Decide() call
            "decision": decision,
            "reason": reason,
        },
    }).Error
}
```

### 4.9 Settings / DEC defaults

Provisional policy decisions (`DEC-01` through `DEC-12`) are stored in a `settings/` data table with env fallback. New domains can reference these settings for configurable behavior without code changes.

Example settings schema:

```go
// support/settings.go
package support

type Settings struct {
    MembershipFee          float64 // DEC-01: configurable, initially optional
    LifetimeMembershipType string  // DEC-02: lifetime as a membership type
    AlumniIDFormat         string  // DEC-03: permanent unique ID format
    VerificationAuthority  string  // DEC-04: authorised membership committee
    DepartmentScoping      bool    // DEC-05: scoped department coordinators
    DonationAnonymity      bool    // DEC-06: donor-selectable privacy
    FinancialApprovalLevel int     // DEC-07: configurable multi-level approval
    FiscalYearMonth        int     // DEC-08: association-configurable
    ElectionEligibilityRule string  // DEC-09: constitution-driven
    PlatformLanguage       string  // DEC-10: English initially, Bangla-ready
    PublicAlumniDataRule   string  // DEC-11: explicit member consent
    PaymentProviderCount   int     // DEC-12: pluggable provider adapters
}
```

Settings are loaded at application startup from the `system_settings` database table, with environment variable overrides. Code reads `support.Settings.MembershipFee` etc. rather than hard-coding values.

---