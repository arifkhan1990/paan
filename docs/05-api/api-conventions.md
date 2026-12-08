# PAAN — API Conventions

**Status:** normative. Where this file and [`openapi.yaml`](openapi.yaml) disagree, the
OpenAPI document is wrong and must be fixed. Where this file and
[`requierments.md`](../../requierments.md) disagree, the baseline wins and this file must be
changed.

| Item | Value |
| --- | --- |
| Base path | `/api/v1` |
| Contract format | OpenAPI 3.1, [`openapi.yaml`](openapi.yaml) |
| Auth model | Web session cookie **or** bearer token — see [`authentication.md`](authentication.md) |
| Transport | HTTPS only; HSTS in production |
| Request/response media type | `application/json` (uploads: `multipart/form-data`) |
| Character encoding | UTF-8 |
| Default currency | the association's configured currency (seed: `BDT`) |
| Date format | `YYYY-MM-DD` (`format: date`) |
| Date-time format | RFC 3339 with offset, UTC preferred (`format: date-time`) |

Traceability: every operation carries `x-permission` (a permission string from
[`../07-security/access-control.md`](../07-security/access-control.md)), and mutating
operations carry `x-audit: required`. Rate-limited operations carry
`x-rate-limit-tier`.

---

## 1. Resource model

### 1.1 Identifiers

| Kind | Type | Where | Example |
| --- | --- | --- | --- |
| Domain record | UUIDv7 string, `format: uuid` | `memberships`, `posts`, `events`, … | `0193f2c4-8f1e-7c3a-9d21-5b0c7a4e8f10` |
| User account | `int64`, `format: int64` | `users.id`, audit `actor_id`, `profile.user_id` | `1042` |

- UUIDv7 is time-ordered, so primary keys stay index-friendly while remaining
  unguessable. Domain keys are declared with the framework's `table.UUID()` schema helper and
  carried as `uuid.UUID` on models; `users.id` stays `int64`.
- Clients must treat both as **opaque**. Never parse an id to derive ordering, ownership, or
  type.
- Ids are never reused. A deleted record's id is retired.
- Path parameters are named after the resource (`{post}`, `{membership}`) and use the record
  id, never a slug, except where the baseline publishes a slug-only public route.

### 1.2 Naming

- Paths are lowercase kebab-case, plural nouns: `/memberships`, `/event-registrations`,
  `/conversations/{conversation}/messages`.
- A collection lives at `/things`; one record at `/things/{thing}`.
- A **sub-resource** is a real owned collection: `/posts/{post}/comments`.
- A **state transition** that has no natural CRUD shape is a `POST` on a verb sub-path:
  `/memberships/{membership}/approve`, `/governance/elections/{election}/close`. It returns
  the updated resource (or `202` when the work is asynchronous).
- JSON fields are `snake_case`. Go struct tags are `snake_case` too, so encoding needs no
  translation layer.
- Enum values are `snake_case` and closed: unknown values are a contract break, not a hint.

### 1.3 Representation rules

- **Null vs omitted.** `null` means "the field exists and has no value". A field is
  *omitted* only when the caller may not see it (visibility filtering) or when the client
  asked for a partial projection. Clients must not treat "absent" as "empty".
- **Money** is `{"amount": "1250.00", "currency": "BDT"}` — a decimal **string**, never a
  float. Rounding is `half-up` to 2 decimal places at the boundary; arithmetic happens in
  minor units on the server.
- **Timestamps** are always UTC in the body; the UI localizes. `created_at`/`updated_at` are
  server-set and never accepted from a client.
- **Booleans** are JSON booleans; `"true"`/`1` are rejected by validation.
- **Enumerations over free text** wherever the baseline names the states (membership status,
  application status, journal status). Free-text `reason` fields accompany, never replace,
  a status.
- **HTML is never returned raw** except in explicit CMS rich-text fields (`body` on
  `CmsPage`/`CmsArticle`), which are server-sanitized on write.

---

## 2. HTTP semantics

### 2.1 Methods

| Method | Use | Safe | Idempotent |
| --- | --- | --- | --- |
| `GET` | Read a resource or collection | yes | yes |
| `POST` | Create, or perform a named transition | no | only with `Idempotency-Key` |
| `PUT` | Replace a whole sub-document (visibility map, menu, homepage, preferences) | no | yes |
| `PATCH` | Partial update | no | no (last write wins within a transaction) |
| `DELETE` | Remove or retire | no | yes |

`PUT` is used only where the client owns the whole document. Everything else that mutates
uses `PATCH`, so unrelated fields never overwrite each other by accident.

### 2.2 Status codes

| Code | Meaning in PAAN | Notes |
| --- | --- | --- |
| `200` | Read, update, or completed synchronous transition | Body is the resource |
| `201` | Record created, or a transition that produced a new record (renewal, reversal, ballot) | `Location` header where a canonical URL exists |
| `202` | Accepted for asynchronous work (verification submit, export, certificate batch) | Body is a job/status resource |
| `204` | Deleted, revoked, or marked read | No body |
| `302` | Signed-URL or OAuth redirect | `Location` header |
| `400` | Malformed request (bad JSON, bad header) | Should be unreachable for well-behaved clients |
| `401` | No valid session/token, or invalid webhook signature | `UNAUTHENTICATED` / `WEBHOOK_SIGNATURE_INVALID` |
| `403` | Authenticated but not allowed | Includes `MEMBERSHIP_VERIFICATION_REQUIRED`, `OUT_OF_SCOPE` |
| `404` | Absent **or** outside the caller's visibility | Deliberately indistinguishable |
| `409` | State conflict: bad transition, duplicate, reused idempotency key, ballot already cast | |
| `413` | Upload too large | |
| `415` | Unsupported upload media type | |
| `422` | Validation failed, or an unsupported filter/sort key | |
| `429` | Rate limited | `Retry-After`, `X-RateLimit-*` |
| `500` | Unhandled failure | `INTERNAL_ERROR`, no internals in body |
| `503` | Dependency unavailable | `Retry-After` |

`403` and `404` are distinguished deliberately: **404 hides existence, 403 states a
permission fact.** A private profile returns `404` to a stranger; a member who lacks
`finance.journal.approve` gets `403`. Route-level visibility rules are in
[`../07-security/access-control.md`](../07-security/access-control.md).

### 2.3 Headers

| Header | Direction | Purpose |
| --- | --- | --- |
| `X-Request-Id` | response | Correlation id; also inside the error envelope as `request_id` |
| `Idempotency-Key` | request | Exactly-once semantics for unsafe operations (§4) |
| `X-RateLimit-Limit` / `X-RateLimit-Remaining` | response | Remaining budget in the current window |
| `Retry-After` | response on `429`/`503` | Seconds |
| `Location` | response on `201`/`302` | Canonical URL |
| `Cache-Control` | response | `no-store` on every authenticated response |
| `X-XSRF-TOKEN` | request | CSRF echo for cookie-authenticated unsafe requests |

---

## 3. Errors

### 3.1 Envelope

Every non-2xx response has exactly this shape:

```json
{
  "error": {
    "code": "MEMBERSHIP_VERIFICATION_REQUIRED",
    "message": "Your alumni verification must be approved before you can use this feature.",
    "request_id": "0193f2c4-8f1e-7c3a-9d21-5b0c7a4e8f10",
    "details": { "required_status": "verified" }
  }
}
```

| Field | Rules |
| --- | --- |
| `code` | A value from the closed `ErrorCode` enum in [`openapi.yaml`](openapi.yaml). Stable forever. |
| `message` | Human-readable and safe to show. Localized server-side in a later pass (DEC-10 provisional). Never contains SQL, paths, stack traces, or another member's data. |
| `request_id` | UUIDv7, equals the `X-Request-Id` response header. Logged with the failure. |
| `details` | Code-specific. `null` when there is nothing structured to say. |

Clients branch on `code`. Branching on `message` is a defect, because `message` may be
translated or reworded.

### 3.2 Validation errors

`VALIDATION_FAILED` puts the field map in `details.errors`:

```json
{
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "The given data was invalid.",
    "request_id": "0193f2c4-8f1e-7c3a-9d21-5b0c7a4e8f10",
    "details": {
      "errors": {
        "email": ["The email has already been taken."],
        "employments.0.start_date": ["The start date must be before the end date."]
      }
    }
  }
}
```

Nested keys use dots, matching the framework's own error map. Field keys are the JSON names
the client sent, not Go field names.

### 3.3 Error code catalogue

The full enum lives in the OpenAPI document (`components.schemas.ErrorCode`). The grouping
below is the contract's intent; new codes are additive.

| Group | Codes |
| --- | --- |
| Authentication | `UNAUTHENTICATED`, `INVALID_CREDENTIALS`, `SESSION_EXPIRED`, `EMAIL_NOT_VERIFIED`, `TWO_FACTOR_REQUIRED`, `ACCOUNT_SUSPENDED` |
| Authorization | `FORBIDDEN`, `MEMBERSHIP_VERIFICATION_REQUIRED`, `MEMBERSHIP_NOT_ACTIVE`, `OUT_OF_SCOPE`, `FEATURE_DISABLED` |
| Addressing | `NOT_FOUND`, `METHOD_NOT_ALLOWED` |
| State | `CONFLICT`, `INVALID_STATE_TRANSITION`, `DUPLICATE_RESOURCE`, `IDEMPOTENCY_KEY_REUSED`, `CAPACITY_EXCEEDED`, `BALLOT_ALREADY_CAST` |
| Finance integrity | `LEDGER_UNBALANCED`, `MAKER_CHECKER_SELF_APPROVAL` |
| Governance integrity | `LAST_PLATFORM_OWNER`, `MFA_REQUIRED_FOR_ROLE` |
| Input | `VALIDATION_FAILED`, `UNSUPPORTED_MEDIA_TYPE`, `PAYLOAD_TOO_LARGE` |
| Traffic and payments | `RATE_LIMITED`, `PAYMENT_FAILED`, `WEBHOOK_SIGNATURE_INVALID`, `CONSENT_REQUIRED` |
| Platform | `INTERNAL_ERROR`, `SERVICE_UNAVAILABLE` |

Codes that encode an integrity rule (finance, governance, election) exist so the UI can
explain *why* an action is refused without guessing from a status code.

### 3.4 How the envelope is produced

The framework's default JSON error body is `{"message": …, "errors": …}`. PAAN overrides
rendering for API routes in `bootstrap/app.go` through `laravel.Options.Errors`
(`web.Errors{Render, Respond}`), so every error — including a `404` for an unmatched path,
`web.Abort`, `web.Abortf`, `web.Errorf`, `web.Fail` with a `*validation.Error`, and a
`*rate.TooManyAttemptsError` — passes through one function that emits the envelope and stamps
`request_id`.

Domain code returns typed errors, not ad-hoc strings:

```go
// domain errors carry their HTTP status and their public code
var ErrVerificationRequired = verificationRequired{}

type verificationRequired struct{}

func (verificationRequired) Error() string             { return "Alumni verification is required." }
func (verificationRequired) StatusCode() int           { return http.StatusForbidden }
func (verificationRequired) PublicCode() string        { return "MEMBERSHIP_VERIFICATION_REQUIRED" }
```

Handlers return those with `web.Fail(err)`; the renderer maps `PublicCode()` (default
`INTERNAL_ERROR`) and adds nothing from the Go error text unless it is a message the domain
explicitly marked public.

---

## 4. Idempotency

Operations that move money, allocate capacity, or advance an irreversible state require an
`Idempotency-Key` (UUIDv7) and are marked `x-idempotent` in the contract:

| Area | Operations |
| --- | --- |
| Money | donations, donation refunds, pledge fulfilment, journal posting, expense payment, disbursement |
| Capacity | event registration |
| Ballots | casting a ballot |
| Irreversible transitions | verification submit/approve/reject, membership renew/approve, election close, certificate issuance |

Rules:

1. The server stores `(user_id, key, request_hash, response_status, response_body)` for 24
   hours.
2. Same key + same body → the original response is replayed (same status, same body).
3. Same key + different body → `409 IDEMPOTENCY_KEY_REUSED`.
4. The key is scoped per user; two users may use the same key value.
5. Missing key on an operation marked required → `422` with `details.errors.idempotency_key`.
6. Provider webhooks are idempotent on `(provider, provider_event_id)` and acknowledge a
   replay with `200` without creating a second ledger entry (baseline §14).

This is the framework-independent half of the guarantee; the storage and transaction work is
specified in [`../03-domain/finance.md`](../03-domain/finance.md) and
[`../03-domain/events.md`](../03-domain/events.md).

---

## 5. Collections: pagination, filtering, sorting

### 5.1 Pagination

PAAN returns the framework's paginator JSON, because a handler that returns a paginator from
`web.JSON` already produces this shape:

```json
{
  "current_page": 2,
  "data": [ { "id": "…" } ],
  "first_page_url": "https://paan.example.org/api/v1/memberships?page=1",
  "from": 16,
  "last_page": 3,
  "last_page_url": "https://paan.example.org/api/v1/memberships?page=3",
  "links": [ { "url": "…", "label": "1", "page": 1, "active": false } ],
  "next_page_url": "https://paan.example.org/api/v1/memberships?page=3",
  "path": "https://paan.example.org/api/v1/memberships",
  "per_page": 15,
  "prev_page_url": "…",
  "to": 30,
  "total": 42
}
```

| Parameter | Default | Bounds | Notes |
| --- | --- | --- | --- |
| `page` | 1 | ≥ 1 | Page beyond `last_page` returns an empty `data` array, not `404` |
| `per_page` | 15 | 1…100 | Above 100 is clamped, not rejected |
| `cursor` | — | opaque | Used for the activity feed and message history, where offsets drift |

Cursor-paginated collections add `next_cursor` next to `data` and ignore `page`/`per_page`
beyond `per_page`. A response never mixes both styles.

### 5.2 Filtering

- Filters are querystring parameters named for the field (`status`, `department`,
  `graduation_year`, `from`, `to`).
- Repeatable filters accept a comma-separated list (`status=active,expired`).
- An **unknown** parameter is ignored. An unknown value for a **known** enum filter is
  `422 VALIDATION_FAILED` — silently returning everything would hide a client bug.
- `q` is the only free-text parameter. It searches an allowlisted column set per resource.
  It is length-bounded (2…200) and never accepts operators or wildcards.
- Date ranges are inclusive on both ends and interpreted in UTC.

### 5.3 Sorting

`sort=field` ascending, `sort=-field` descending, comma-separated for tie-breaks
(`sort=-created_at,name`). Only allowlisted keys are accepted; anything else is `422`. Every
collection has a deterministic default sort (usually `-created_at` plus the primary key) so
pagination never repeats or skips rows.

### 5.4 Visibility filtering is not a filter

Filtering by status is a client choice. Filtering by **visibility** is a server obligation:
the query is scoped before pagination, so `total` never counts rows the caller cannot see.
Leaking a count is a data leak. Profile field visibility is applied to the projection, so a
hidden field is absent from the body rather than blank.

---

## 6. Writes, concurrency, and audit

- Every mutating request runs in a database transaction. Related writes (status change +
  history row + audit row + event row) commit together or not at all.
- State transitions are validated against the current status under a row lock; two concurrent
  approvals cannot both succeed. A second one gets `409 INVALID_STATE_TRANSITION`.
- Capacity is enforced with a locked counter, so an event cannot oversell under concurrency
  (baseline §14).
- There is no public `PUT`-the-whole-resource endpoint, so a stale client cannot resurrect
  deleted children. Where a client needs to detect a stale read, the response's `updated_at`
  is the version marker; a conflicting write is surfaced as `409 CONFLICT` rather than
  silently merged.
- **Audit.** Operations marked `x-audit: required` write an `audit_logs` row in the same
  transaction: actor, role, scope, action, target type/id, before/after, reason, IP, user
  agent, request id. Audit rows are append-only: no endpoint updates or deletes them
  (NFR-08).

---

## 7. Files

### 7.1 Upload

- `multipart/form-data` with a single `file` part (plus metadata parts named in the schema).
- Size and type limits are per feature and stated in the operation description:

| Feature | Types | Limit |
| --- | --- | --- |
| Verification evidence | PDF, JPG, PNG | 10 MB per file, 8 files per case |
| Academic document | PDF, JPG, PNG | 10 MB |
| Profile photo | JPG, PNG, WebP | 5 MB, re-encoded, EXIF stripped |
| Message attachment | images, PDF, DOCX, XLSX, PPTX | 25 MB |
| CMS media | images, documents, video, audio | per platform setting |

- The server sniffs the content type from bytes; a mismatched declared type is `415`.
- Images are re-encoded and metadata-stripped before storage, so a photo cannot carry GPS
  coordinates.
- Filenames are sanitized; the stored object key is generated and unrelated to the client's
  filename.

### 7.2 Download

No sensitive file has a permanent URL. Access is `POST …/download` (or a `GET` redirect for
non-evidence documents) that

1. authorizes the caller against the record,
2. writes an audit/security-event row with the stated purpose where the contract requires it,
3. returns `302` to a **temporary signed URL** on the private disk (5 minutes for
   verification evidence and academic documents; export downloads use a longer window inside
   the same private disk), and
4. marks the response `Cache-Control: no-store`.

A direct object-store URL must fail for private buckets; that failure is an acceptance test
(baseline §14).

---

## 8. Rate limiting

Limits use the framework's throttle middleware (`ThrottlePerMinute`, `.WithBucket`,
`.WithLimits`, `.WithKey`) and `rate` primitives. Buckets:

| Tier | Limit | Keyed by | Applies to |
| --- | --- | --- | --- |
| `auth` | 5 failed attempts / minute | `login:<email>\|<ip>` | login, password reset request, MFA challenge, verification resend (6/min as configured) |
| `registration` | 5 / hour | IP | register, account recovery |
| `content` | 30 / minute | user | post, comment, job posting |
| `messaging` | 60 / minute | user | send message |
| `payments` | 10 / minute | user or IP | donation creation, pledge fulfilment |
| `exports` | 3 / hour | user | report exports |
| `search` | 120 / minute | user or IP | directory search, facets |
| `public-read` | 300 / minute | IP | unauthenticated GETs |

- A successful login clears the `login:` counter; a failure increments it.
- Responses carry `X-RateLimit-Limit`, `X-RateLimit-Remaining`, and, on `429`,
  `Retry-After`.
- A `429` uses `RATE_LIMITED` with `details.retry_after`.
- Rate limiting never reveals whether an account exists: forgot-password is limited by IP and
  always answers `202`.
- Webhooks are limited per provider by signature validity first, then by a generous IP bucket.

---

## 9. Webhooks

- `POST /donations/webhooks/{provider}` with `X-Signature`.
- Signature verification happens before any parsing of business fields. Failure is `401`
  `WEBHOOK_SIGNATURE_INVALID` and writes a `critical` security event.
- The provider event id is unique-constrained. A replay returns `200` and does nothing.
- Handlers are fast: verify, persist the raw event, enqueue processing, acknowledge. Ledger
  posting happens in the queued job, still inside one transaction per event.
- Amounts in the payload are reconciled against the local intent; a mismatch is a
  `PAYMENT_FAILED`-class reconciliation exception surfaced to finance, never silently
  accepted.

---

## 10. Versioning and change policy

- The path version is `/v1`. Breaking changes require `/v2`; additive changes do not bump the
  version.
- **Additive** (allowed in v1): new endpoint, new optional request field, new response field,
  new enum *value* only where the client is documented to tolerate unknowns, new error code.
- **Breaking** (needs `/v2`): removing or renaming a field, changing a type, making an
  optional field required, changing a status code's meaning, removing an enum value.
- Deprecation: announce in the changelog, keep the old behaviour for one full release cycle,
  emit `Deprecation` and `Sunset` headers on the affected operations.
- The OpenAPI document is the source of truth for shape; this file is the source of truth for
  behaviour. A pull request that changes one without the other is incomplete.
- Every operation must keep `operationId`, `summary`, `tags`, request schema reference, and
  the error responses `401/403/404/422/429` (plus `409` when state can conflict). CI checks
  this shape on the YAML, not by eye.

---

## 11. Contract hygiene checklist

Before an operation is considered done:

1. `x-permission` names a permission that exists in
   [`../07-security/access-control.md`](../07-security/access-control.md).
2. `x-audit: required` is set if the operation changes membership, money, roles, settings,
   ballots, moderation state, or sensitive-document access.
3. Every error path the handler can produce appears in `responses`.
4. Visibility rules are stated in the operation `description` when the endpoint can return
   another member's data.
5. Any destructive or irreversible action documents its `409` conditions.
6. The endpoint is covered by a contract test that asserts the envelope, the status codes,
   and the permission denial (`go test ./tests/feature`).
