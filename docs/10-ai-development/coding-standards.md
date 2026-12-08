# 10 · Coding Standards — PAAN

Go style + frontend TypeScript/React/Inertia conventions. Every file you write must match the project's existing tone and structure. When in doubt, re-read the conventions in `docs/README.md`, `docs/02-architecture/system-architecture.md`, and the installed framework docs at `/home/arifkhan/go/pkg/mod/go.laravel.com@v0.2.0/docs/`.

---

## 1. Go language conventions

### 1.1 Resource-oriented thin handlers

- **Handlers** (`handlers/<resource>/`) are lean CRUD verbs only. They validate the request, authorize, delegate to an action, and return the response. They do **not** contain business rules.
- **Actions** (`actions/<domain>.go`) contain multi-step domain operations, state transitions, and orchestration. Import path: `app/actions`.
- **Never** put domain logic in handlers. If an operation spans multiple steps or involves cross-domain work, it belongs in `actions/`.
- **Handler naming**: package `ledgeraccounts` for `/finance/accounts` route; package `verification` for `/api/v1/verification-cases`. Invalid Go style (`financeaccounts`) is rejected.

Example handler pattern:

```go
// handlers/verification/decide/decide.go
package verification // imported as "verification"

import (
    "net/http"
    "github.com/cursor/laravel-go/laravel"
    "github.com/cursor/laravel-go/support"
    "app/actions"
    "app/policies"
    "app/models"
)

type DecideInput struct {
    VerificationCaseID uuid.UUID `json:"verification_case_id" valid:"required without=QueryMode"`
    Decision           string    `json:"decision" valid:"oneof=verified rejected"`
    Reason             string    `json:"reason" valid:"required with=Decision"`
}

func Decide(r *http.Request) laravel.Response {
    // 1. Validate input
    var input DecideInput
    if err := r.Validate(input); err != nil {
        return support.ValidationErrorResponse(err)
    }

    // 2. Load case
    vc, err := models.VerificationCaseByID(input.VerificationCaseID)
    if err != nil {
        return support.NotFoundError("verification case")
    }

    // 3. Authorize
    if !auth.Authorize(r, policies.DecideVerification(vc)) {
        return auth.DeniedResponse() // 403
    }

    // 4. Execute action
    result, err := actions.DecideVerification(r.Context(), vc, input.Decision, input.Reason)
    if err != nil {
        return support.WrapError(err)
    }

    // 5. Return response
    return supporting.JSONResult(http.StatusOK, result)
}
```

### 1.2 Actions for reusable domain operations

- Actions are **functions** (not structs) grouped by domain file in `actions/`. Each action function has a clear signature and doc comment.
- Actions receive `context.Context` as the first argument, then the domain data they need.
- Actions return explicit error values (wrapped with `%w` for wrapping, or bare for domain errors).
- Actions are goroutine-safe: no per-request state, pass all values as arguments.

Example action pattern:

```go
// actions/verification.go
package actions

import (
    "context"
    "fmt"
    "app/models"
    "app/policies"
    "app/events"
    "app/audit"
    "app/support"
)

// DecideVerification handles the full verification decision workflow.
// Preconditions: actor has `membership.verify` permission + scope.
// Postconditions: case status updated, alumni ID generated if first verification,
//   AlumniVerified event emitted, membership activated if first approval.
func DecideVerification(ctx context.Context, vc *models.VerificationCase, decision, reason string) (result models.VerificationCase, err error) {
    // Begin transaction — all side effects in one tx
    tx := db.MustBegin(ctx)

    // Authorization check inside action (redundant with handler, but defense-in-depth)
    if !policies.CanVerify(vc, ctx.Value("user")) {
        tx.Rollback()
        return vc, models.ErrSelfReviewForbidden
    }

    // State transition — explicit function on the model
    if err := vc.Decide(decision, reason); err != nil {
        tx.Rollback()
        return vc, fmt.Errorf("%.w: verification decision failed: %w", models.ErrInvalidTransition, err)
    }

    // Write case + review audit
    if err := models.SaveVerificationCase(tx, vc); err != nil {
        tx.Rollback()
        return vc, err
    }

    // Emit domain event via outbox
    event := events.AlumniVerified{
        CaseID:    vc.ID,
        UserID:    vc.UserID,
        MembershipID: vc.MembershipID,
        AlumniID:  vc.AlumniID,
        VerifiedAt: vc.DecidedAt,
    }
    if err := outbox.Record(tx, event); err != nil {
        tx.Rollback()
        return vc, err
    }

    // If first verification, activate membership
    if vc.IsFirstVerification {
        if err := membership.Activate(tx, vc.MembershipID); err != nil {
            tx.Rollback()
            return vc, err
        }
    }

    // Audit record
    if err := audit.RecordDecision(tx, ctx.Value("user").(models.User), vc, decision, reason); err != nil {
        tx.Rollback()
        return vc, err
    }

    if err := tx.Commit(ctx); err != nil {
        return vc, fmt.Errorf("%.w: commit failed: %w", models.ErrCommitFailed, err)
    }

    return vc, nil
}
```

### 1.3 Models with status string types + constants

- Each model file declares a **status constant type** beside the model (e.g. `models.VerificationStatus`, `models.MembershipStatus`, `models.UserStatus`).
- Status values are `text` in the database, constrained with `table.Enum` or a `check`.
- Constants are exported and used in handlers, actions, and policies for consistency.
- Status transitions are implemented as **explicit transition functions** on the model, never free-form updates.

Example model pattern:

```go
// models/verification_case.go
package models

import "gorm.io/gorm"

// VerificationCase represents a single verification application.
type VerificationCase struct {
    gorm.Model // id (UUIDv7), created_at, updated_at
    
    // Core fields
    UserID      uuid.UUID
    Status      status `gorm:"type:text;not null"` // draft, submitted, under_review, verified, rejected, resubmitted, appealed, withdrawn, escalated
    DecidedAt   *time.Time
    DecisionBy  uuid.UUID
    DecisionReason string `gorm:"type:text"`
    ReviewerID  uuid.UUID
    
    // Foreign keys
    MembershipID uuid.UUID
    AssignedReviewerID uuid.UUID `gorm:"index"`
    PreviousCaseID uuid.UUID
    
    // Academic and evidence links
    AcademicRecordID uuid.UUID
    DuplicateFlag    bool
    
    // Audit
    RequestID string `gorm:"size:36"`
}

// Status constants — exported for use across the codebase.
const (
    VerificationStatusDraft        = "draft"
    VerificationStatusSubmitted   = "submitted"
    VerificationStatusUnderReview = "under_review"
    VerificationStatusVerified  = "verified"
    VerificationStatusRejected   = "rejected"
    VerificationStatusResubmitted = "resubmitted"
    VerificationStatusAppealed   = "appealed"
    VerificationStatusWithdrawn  = "withdrawn"
    VerificationStatusEscalated  = "escalated"
)

// Transition functions — explicit, permission-checked, emit events.

// Decide moves the case to a new status. Preconditions: actor permission checked by caller.
// Postconditions: status updated, decided_at set, reviewer set if transitioning to verified/rejected.
func (vc *VerificationCase) Decide(decision, reason string) error {
    switch vc.Status {
    case VerificationStatusUnderReview:
        if decision == "verified" {
            vc.Status = VerificationStatusVerified
            vc.DecidedAt = &now
            // reviewer already set by claim action
        } else if decision == "rejected" {
            vc.Status = VerificationStatusRejected
            vc.DecidedAt = &now
        } else {
            return fmt.Errorf("invalid decision %s from under_review", decision)
        }
    case VerificationStatusSubmitted:
        // cannot decide directly from submitted
        return fmt.Errorf("case must be under review before decision")
    default:
        return fmt.Errorf("cannot decide from status %s", vc.Status)
    }
    vc.DecisionReason = reason
    return nil
}
```

### 1.4 Explicit errors wrapped with `%w`

- **Wrapping errors**: use `fmt.Errorf("%.w: %w", domainErr, sysErr)` to preserve the domain error type while wrapping the system error.
- **Domain errors** are defined as `var ErrX = fmt.Errorf("...")` at the package level.
- **Never use `%w` at the top level of a return** without a domain error base — always have a domain error to wrap into.
- Error types are checked in tests via `errors.As`.

Example error pattern:

```go
package verification

import "fmt"

var (
    ErrInvalidTransition = fmt.Errorf("invalid transition from %s", status)
    ErrSelfReviewForbidden = fmt.Errorf("reviewer cannot decide own case")
    ErrCaseNotFound = fmt.Errorf("verification case not found")
    ErrCommitFailed = fmt.Errorf("database commit failed")
)

// Is helper for test assertions:
func Is(err error, target error) bool {
    return errors.As(err, &target)
}
```

### 1.5 `date.Now(ctx)` for all timestamps

- Application code never uses `time.Now()` directly. Always use `date.Now(ctx)` from the framework's clock utility, which returns UTC and is testable via `client.Travel`.
- Migration timestamps (`created_at`, `updated_at`) are set by the framework/GORM; application code only sets explicit timestamps via `date.Now(ctx)`.
- Tests use `client.Travel(25*time.Hour)` to move the framework clock.

Example:

```go
// app/actions/verification.go
import "app/support/date" // framework clock package

now := date.Now(ctx)

// Set timestamps on a model
vc.DecidedAt = &now
vc.UpdatedAt = now
```

### 1.6 `context.Context` first in actions and services

- All action functions receive `context.Context` as the **first** argument.
- Service methods follow the same convention.
- Context is used for: request ID, cancellation, timeout, database context, and value passing (user, actor info).

Example:

```go
func DoSomething(ctx context.Context, arg ArgType) (ResultType, error) {
    // Extract user from context (set by middleware)
    user := ctx.Value("user").(models.User)
    
    // Context-derived values
    requestID := ctx.Value("request_id").(string)
    
    // Database operations with context
    result, err := db.Query(ctx, "SELECT ...")
    ...
}
```

### 1.7 JSON tags on all struct fields exposed via API

- Every struct field that appears in an API response must have a `json` tag.
- Field names in JSON use **camelCase** (matching the frontend/Inertia convention).
- Private/internal fields use `-` tag omitempty or are excluded from the JSON tag entirely.

Example:

```go
type VerificationCaseResponse struct {
    ID           uuid.UUID `json:"id"`
    Status       string    `json:"status"`
    DecidedAt    *string   `json:"decided_at,omitempty"`
    DecisionReason string   `json:"reason,omitempty"`
    Reviewer     *models.User `json:"reviewer,omitempty"`
    CreatedAt    string    `json:"created_at"`
    UpdatedAt    string    `json:"updated_at"`
}
```

### 1.8 Validation form structs with `Rules()`

- Request validation uses Go structs with `r.Validate()` or form query binding with `r.Query()`.
- Rules are expressed via the framework's `Rules()` struct tag or the `support.Rules` helper.
- Never raw SQL in validation.
- Validation errors return `422` with the standard error envelope, including field-specific messages.

Example:

```go
type DecisionInput struct {
    VerificationCaseID uuid.UUID `json:"verification_case_id" valid:"required"`
    Decision           string    `json:"decision" valid:"oneof=verified rejected"`
    Reason             string    `json:"reason" valid:"required_with=Decision"`
}

// Framework auto-validates via r.Validate(input)
// If validation fails, support.ValidationErrorResponse returns 422 + structured errors
```

### 1.9 No speculative abstractions

- **No speculative repositories**: if you need persistence, use the GORM query builder directly in `models/` or in an `actions/` function. Create a repository interface + only one implementation only when you have a real second implementation (e.g. `payments.Provider`).
- **No abstract wrappers** around framework features. If you need a feature the framework provides (validation, sessions, queue), use it directly.
- **Keep it concrete**: a concrete function call is better than an interface you haven't needed yet.

### 1.10 Money handling

- All monetary amounts use `numeric.Decimal` (or `table.Decimal(total, places)` in migrations).
- Money value type in `support/money/` provides: parse, sum, round, convert, BDT base conversion.
- Never use `float64` for monetary amounts in structs, database values, or API responses.
- Currency fields store original currency, original amount, exchange rate, and BDT equivalent as separate fields.

Example:

```go
type JournalEntry struct {
    ID          uuid.UUID
    Purpose     string    // membership_fee, donation, refund, etc.
    DebitAmount numeric.Decimal `json:"debit_amount"`
    CreditAmount numeric.Decimal `json:"credit_amount"`
    Currency    string    // original currency (e.g. USD, BDT)
    OriginalAmount numeric.Decimal `json:"original_amount"`
    ExchangeRate numeric.Decimal `json:"exchange_rate"`
    BDTAmount   numeric.Decimal `json:"bdt_amount"` // computed: original_amount * exchange_rate
}
```

### 1.11 Forward-only migrations, no editing shipped migrations

- **Never edit an existing migration file** that has already been applied to a database. If a change is needed, create a **new migration** that adds/moves data or alters the schema forward.
- Migrations are version-controlled via `migrations.go All` slice.
- Migration naming convention: `YYYYMMDDHHMMSS_description.go` (chronological order).
- If a migration must be reversed, write a `Down()` that is safe and idempotent, but assume `Down()` will not be called in production — treat migrations as forward-only.
- Database schema changes that risk data loss require explicit approval and a backup strategy (per `requierments.md §1186`).

Example migration pattern:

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
            "id": {Type: "uuid", Default: "gen_random_uuid()", IsPrimary: true},
            "user_id": {Type: "uuid"},
            "status": {Type: "text", Enum: []string{"draft", "submitted", "under_review", "verified", "rejected"}},
            "decided_at": {Type: "timestamptz"},
            "decision_reason": {Type: "text"},
            "reviewer_id": {Type: "uuid"},
            "membership_id": {Type: "uuid"},
            "academic_record_id": {Type: "uuid"},
            "duplicate_flag": {Type: "boolean"},
            "request_id": {Type: "varchar(36)"},
        },
        ForeignKeys: []migration.ForeignKey{
            {Column: "user_id", References: "users", RefColumn: "id", OnDelete: "Cascade"},
            {Column: "membership_id", References: "memberships", RefColumn: "id", OnDelete: "SetNull"},
            {Column: "academic_record_id", References: "academic_records", RefColumn: "id", OnDelete: "Restrict"},
            {Column: "reviewer_id", References: "users", RefColumn: "id", OnDelete: "Restrict"},
        },
    })
}

func Down() error {
    // Forward-only: do not drop tables that may have data
    // In production, assume Down is not called
    return migration.Table("verification_cases").Drop()
}
```

### 1.12 Go vet + gofmt compliance

- `go vet ./...` must be clean — no shadowing, no unused imports, no structtags misspellings, etc.
- `gofmt -l .` must return empty (no files need formatting).
- Run both before every commit; CI will block on failures.

---

## 2. Frontend TypeScript / React / Inertia conventions

### 2.1 Page components under `resources/js/pages`

- Each screen has **one** Inertia page component under `resources/js/pages/`.
- Page component name matches the route/page name (e.g. `Dashboard.tsx`, `Profile.tsx`, `Directory.tsx`).
- Page components render Inertia props and do not contain raw DOM logic — that belongs in components.

Example page component:

```tsx
// resources/js/pages/Dashboard.tsx
import { Page } from "@inertiajs/react";
import DashboardLayout from "../layouts/DashboardLayout";
import { useInertia } from "@inertiajs/react";

export default function Dashboard() {
    return (
        <Page
            url={window.location.href}
            legacy={false}
            Component={DashboardLayout}
        >
            {/* Inertia will fetch props from the server and render the component */}
            <h1>Dashboard</h1>
        </Page>
    );
}
```

### 2.2 Form handling

- Forms use **react-hook-form** with Inertia integration.
- Input validation schema via **zod** (or yup) — shared between frontend and backend.
- Form values are sent to the backend via `Inertia.post()` or `Inertia.get()`.
- On success, reload or redirect; on error, display validation messages.

Example form:

```tsx
// resources/js/components/Shared/EditProfileForm.tsx
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useNavigate } from "react-router-dom";

const schema = z.object({
    displayName: z.string().min(2).max(100),
    biography: z.string().max(500).optional(),
    visibility: z.enum(["public", "verified_members", "connections", "private"]),
});

type FormValues = z.infer<typeof schema>;

export function EditProfileForm({ onSuccess }: { onSuccess: (values: FormValues) => void }) {
    const navigate = useNavigate();
    const { register, handleSubmit, formState: { errors } } = useForm<FormValues>({
        resolver: zodResolver(schema),
    });

    const onSubmit = async (values: FormValues) => {
        try {
            await Inertia.post("/api/v1/profiles/me", values);
            onSuccess(values);
            navigate("/profile");
        } catch (e) {
            // handle error — backend validation or auth error
        }
    };

    return (
        <form onSubmit={handleSubmit(onSubmit)}>
            <div>
                <label>Display name</label>
                <input {...register("displayName")} />
                {errors.displayName && <span>{errors.displayName.message}</span>}
            </div>
            
            <div>
                <label>Biography</label>
                <textarea {...register("biography")} />
                {errors.biography && <span>{errors.biography.message}</span>}
            </div>
            
            <div>
                <label>Visibility</label>
                <select {...register("visibility")}>
                    <option value="public">Public</option>
                    <option value="verified_members">Verified members</option>
                    <option value="connections">Connections</option>
                    <option value="private">Private</option>
                </select>
                {errors.visibility && <span>{errors.visibility.message}</span>}
            </div>
            
            <button type="submit">Save changes</button>
        </form>
    );
}
```

### 2.3 Shared props interface

- Every Inertia page component receives a **typed props interface** from the server.
- The props interface is defined in `resources/js/Types/` and matches the Go handler's response struct.
- Props are **read-only** in the component — never mutate props directly; use state for local changes.

Example props interface and page:

```tsx
// resources/js/Types/page.d.ts
declare namespace App.InertiaProps {
    interface Dashboard {
        user: {
            id: string;
            name: string;
            email: string;
            role: string;
        };
        stats: {
            totalAlumni: number;
            verifiedMembers: number;
            pendingVerification: number;
        };
    }
}

// resources/js/pages/Dashboard.tsx
import type { App } from "@inertiajs/react";
import DashboardLayout from "../layouts/DashboardLayout";

export default function Dashboard({ props }: Page<App.InertiaProps.Dashboard>) {
    const { user, stats } = props;
    
    return (
        <DashboardLayout>
            <h1>Welcome back, {user.name}</h1>
            <div className="stats-grid">
                <div><h2>{stats.totalAlumni}</h2><span>Total alumni</span></div>
                <div><h2>{stats.verifiedMembers}</h2><span>Verified members</span></div>
                <div><h2>{stats.pendingVerification}</h2><span>Pending verification</span></div>
            </div>
        </DashboardLayout>
    );
}
```

### 2.4 Tailwind CSS v4 tokens

- The project uses **Tailwind CSS v4** with a design system of reusable tokens.
- **Primary color**: Deep navy (`#06192f` or equivalent).
- **Secondary color**: Academic blue (`#082F6B`).
- **Accent color**: Warm gold (`#D4A853` or equivalent).
- **Background**: White (`#FFFFFF`) / soft neutral (`#F8F9FA`).
- **Text**: Professional typeface, typically `Inter` or similar.
- **Spacing scale**: `spacing[0]` → `spacing[4]` (0, 4, 8, 16, 24, 32, 40, 48, 64 pixels).
- **Typography scale**: `text-xs`, `text-sm`, `text-base`, `text-lg`, `text-xl`, `2xl`, `3xl`, `4xl`, `5xl`.
- **Border radius**: `rounded-sm` (`0.125rem`), `rounded` (`0.25rem`), `rounded-lg` (`0.5rem`), `rounded-full` (`1rem`).
- **Shadows**: `shadow-sm`, `shadow`, `shadow-lg`, `shadow-2xl`.
- **Never hard-code colors, spacings, or font-sizes** in component code — always use Tailwind utility classes or the design token references.

Example component using tokens:

```tsx
// resources/js/components/Button.tsx
import cn from "class-variance-authority";

const variants = cn(
    "inline-flex items-center justify-center font-medium rounded-lg transition-colors focus-visible outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2",
    "data-[state=default]:hover:bg-primary/90[data-state=default]:active:bg-primary/80",
    "data-[state=destructive]:hover:bg-destructive/90[data-state=destructive]:active:bg-destructive/80",
    "data-[state=outline]:border border-input bg-background hover:bg-accent data-[state=outline]:hover[data-state=default]:bg-accent/20",
    "data-[state=link]:underline-offset-4 hover:underline data-[state=active]:outline-none"
);

export const Button = cn(
    variants(
        "px-4 py-2 text-sm",
        // Primary variant
        "bg-primary text-primary-foreground hover:bg-primary/90",
        // Destructive variant
        "bg-destructive text-destructive-foreground hover:bg-destructive/90",
        // Outline variant
        "border border-input bg-background hover:bg-accent"
    )
);

export interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: "default" | "primary" | "destructive" | "outline";
    asChild?: boolean;
}
```

### 2.5 Notification preferences

- Every notification component checks the user's preference before rendering or dispatching.
- Preferences are stored per-user and per-notification-type (`announcements`, `events`, `mentorship`, `careers`, `donations`, `chapters`, `moderation`).
- Preference changes are made via the settings page, which sends an API patch to update the user's preference record.

Example:

```tsx
// resources/js/components/Notifications/NotificationBell.tsx
import { useUserPreferences } from "@hooks/useUserPreferences";

export function NotificationBell() {
    const { preferences, isLoading } = useUserPreferences();
    
    if (isLoading) return <Spinner />;
    
    // Only show event notifications if the user has enabled them
    const hasEventPermission = preferences.eventNotifications;
    
    return (
        <button
            aria-label="Notifications"
            className="relative p-2 rounded-full hover:bg-accent"
            onClick={() => /* open notification center */}
        >
            {hasEventPermission && <EventIcon className="h-5 w-5" />}
            <span className="absolute -top -right bg-red-500 text-xs text-white rounded-full h-3 w-3">
                {unreadCount}
            </span>
        </button>
    );
}
```

### 2.6 Inertia SSR for public website

- The public website uses **Inertia SSR** (server-side rendering) for SEO-friendly pages.
- Routes that render public pages (`/`, `/about`, `/events`, `/news`, etc.) return fully-rendered HTML with Inertia hydration data.
- SEO metadata (`title`, `description`, `og:title`, `og:description`, `twitter:card`, etc.) is rendered on the server and included in the `<head>`.
- Client-side navigation between member-portal pages uses Inertia's AJAX-powered navigation; public page navigations do full page loads for SEO.

Example SSR route handler:

```go
// handlers/pages/home/home.go
func Home(r *http.Request) laravel.Response {
    // Inertia SSR: render the page with full HTML + hydration props
    return inertia.Render("Public/Home", inertia.Props{
        "stats": map[string]interface{}{
            "totalAlumni":   1247,
            "verifiedMembers": 892,
            "pendingVerification": 34,
        },
        "notices": []string{},
    })
}
```

### 2.7 TypeScript strict mode

- `tsconfig.json` has `strict: true`, `noImplicitAny: true`, `strictNullChecks: true`, `alwaysStrict: true`.
- No `any` type used unless absolutely necessary — use specific types or `unknown`.
- Interfaces match the Go response structs via the Inertia props namespace.
- Types are defined in `resources/js/Types/` and imported across components.

### 2.8 No inline styles for layout

- All layout, spacing, colors, and typography use Tailwind utility classes.
- Inline `style=` attributes are only allowed for dynamic values that cannot be expressed as utilities (e.g., `--custom-property` or runtime-computed values).
- Never use `!important` unless the design system explicitly requires it for a specific override.

---

## 3. Directory and file organization

### 3.1 Package naming

- Go packages use **lowercase**, single-word names where possible.
- Multi-word packages use **lowercase with hyphens avoided** — use the directory name as the package name.
- Package name must match the directory name (Go requirement).

### 3.2 File suffixes

- Go test files: `*_test.go` (table-driven unit tests beside the code) or `tests/feature/*_test.go` (feature/integration tests).
- Migration files: `YYYYMMDDHHMMSS_description.go`.
- Seed files: `seeders/*_seed.go`.
- Factory files: `factories/*_factory.go`.

### 3.3 Comments

- **Comments are sparse** — only for a non-obvious `why`, never to narrate what the code does.
- Every exported function has a doc comment (`//` or `///`).
- State machine transition functions document: preconditions, postconditions, emitted events, and audit requirements.
- Error variables have a brief description comment if the error message isn't self-explanatory.

Example comment:

```go
// Decide moves the verification case to a new status. Preconditions: actor has
// membership.verify permission + appropriate scope. Postconditions: status updated,
// decided_at set, alumni ID generated on first verification, AlumniVerified event
// emitted, membership activated if first approval. Audit row written in the same tx.
func (vc *VerificationCase) Decide(decision, reason string) error {
    ...
}
```

---

## 4. Quick checklist before submitting any Go or frontend change

### Go checklist:
- [ ] `go vet ./...` clean
- [ ] `gofmt -l .` empty (no files need formatting)
- [ ] All struct fields exposed via API have `json` tags
- [ ] Money amounts use `numeric.Decimal`, never `float64`
- [ ] Timestamps use `date.Now(ctx)`, not `time.Now()`
- [ ] Status constants are exported and used (no string literals in handler/action code)
- [ ] Policies in `policies/` returning `auth.Ability`; `auth.Authorize(r, …)` in handler
- [ ] Errors wrapped with `%w` where appropriate; domain errors are checkable with `errors.As`
- [ ] Validation uses `Rules()` or `support.Rules`; no raw SQL
- [ ] No speculative abstractions (no repo interfaces with one implementation)
- [ ] JSON API responses match the standard error envelope format
- [ ] Traceability: requirement IDs referenced in comments or table

### Frontend checklist:
- [ ] `npm run types:check` clean
- [ ] `npm run check` (ESLint) clean
- [ ] Page component under `resources/js/pages/` matching the route
- [ ] Form handling uses react-hook-form + zod resolver
- [ ] Tailwind v4 utilities only — no inline styles, no hard-coded colors/spacings
- [ ] Notification preferences checked before dispatch
- [ ] Inertia props typed via the `App.InertiaProps` namespace
- [ ] Responsive design using Tailwind breakpoints
- [ ] Accessibility: aria-labels, focus states, color contrast via Tailwind
- [ ] No `any` type unless strictly necessary; `strictNullChecks` respected
- [ ] Traceability: requirement IDs referenced where the UI implements a feature

---