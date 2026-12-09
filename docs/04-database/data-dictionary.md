# PAAN · Data Dictionary

This document is the human-readable, column-by-column dictionary for every **domain table** defined in [`schema-specification.md`](schema-specification.md). It is written to match the frozen conventions in [`../README.md`](../README.md) and the authoritative schema in [`schema-specification.md`](schema-specification.md). When this file and `schema-specification.md` disagree, `schema-specification.md` wins; discrepancies should be reported, not silently reconciled.

**Scope (as specified):** every domain table specified in `schema-specification.md` §§1–17 (Identity, Academic, Membership, Community, Career, Mentorship, Events, Chapters, Finance & ledger, Donations, Fundraising, Scholarships, Recognition, Governance & elections, CMS, Notifications, and Admin/audit/platform cross-cutting), plus the `users` extension summary. This file does **not** invent tables, columns, types, constraints, or lifecycles that do not appear in `schema-specification.md`. Framework-owned tables are summarized only where `schema-specification.md` calls them out (e.g. `users` extension); their full scaffold definitions live in framework migrations and `erd.md` section 14.

**Cross-references:**
- Exact DDL intent and builder calls: [`schema-specification.md`](schema-specification.md)
- Entity relationships and grouping: [`erd.md`](erd.md)
- Product and domain rules: [`../03-domain/*.md`](../03-domain/), [`../01-product/functional-requirements.md`](../01-product/functional-requirements.md)
- Access, privacy, and sensitivity language: [`../07-security/access-control.md`](../07-security/access-control.md), [`../07-security/privacy-policy-requirements.md`](../07-security/privacy-policy-requirements.md)

---

## 1. Conventions and how to read this dictionary

### 1.1 Keys and identifiers

- **Domain primary keys:** every domain table uses a UUIDv7 primary key column named `id` (`table.UUID("id").Primary()` in the schema spec). The application model assigns the value on insert (`uuid.UUID`); values are time-ordered. Unless stated otherwise, `id` is the internal identifier.
- **Framework user key:** `users.id` is `bigint` auto-increment (framework-owned). All references to a platform user use `user_id` as `bigint` (via `ForeignID`) unless explicitly noted.
- **Domain-to-domain references:** foreign keys between domain tables use `ForeignUUID` columns named `<entity>_id` (e.g. `academic_record_id`) referencing the related table’s `id`.
- **Public identifiers:** only where called out (e.g. `alumni_profiles.public_slug`, `memberships.alumni_id`, `memberships.membership_number`) are separate public-facing identifiers exposed; otherwise the UUID `id` is used in URLs/APIs per project convention.
- **Polymorphic references:** where `reactable_type` + `reactable_id` appear (see `reactions`), `reactable_id` is a UUID with **no database foreign key**; referential integrity is enforced in application/service logic.

### 1.2 Referential actions (from `schema-specification.md` §0.2)

- **Cascade on delete:** child rows with no meaning without the parent (evidence, lines, members, media items, deliveries, selections, join rows in many cases) use `ON DELETE CASCADE`.
- **Restrict on delete:** rows that must survive their parent for audit/legal reasons (journal/history/audit-style rows, ballot receipts context in finance/governance specs, and many membership/verification history or financial references) use `ON DELETE RESTRICT`. Several user-linked records in this set also use `RESTRICT` to prevent silent deletion of users who must be anonymized instead (see table notes).
- **Null on delete:** optional attribution (reviewer, approver, operator, actor) uses nullable FKs with `ON DELETE SET NULL` unless a table states otherwise.
- **User references in sensitive financial/membership contexts:** many FKs to `users` use `RESTRICT` so users are anonymized, not deleted (per spec). Each table states the effective action as written.

### 1.3 SQL types and application mapping (summary)

The schema spec uses Laravel Go schema builder terms; this dictionary records the **intended SQL/PostgreSQL-facing meaning** in common terms:

| Concept (schema spec) | Typical SQL meaning in this project | Notes |
| --- | --- | --- |
| `UUID("…")` / `ForeignUUID("…")` | `uuid` | UUIDv7 for domain PKs; FKs to domain tables are `uuid`. |
| `ForeignID("user_id")` | `bigint` | References `users.id` (`int64`). |
| `String("…").Length(n)` | `varchar(n)` (or `character varying(n)`) | Lengths are as specified. |
| `Text("…")` | `text` | Long/unbounded text in practice. |
| `Integer("…")` | `integer` | |
| `BigInteger("…")` | `bigint` | Counters that may grow large (e.g. view counts in some tables). |
| `Decimal("…", total, places)` | `numeric(total, places)` | **Money** uses `numeric(18,4)` in most monetary columns in this spec; display rounding to 2 decimal places is handled in application code (`numeric.Decimal`). Exchange rates use `numeric(18,8)` where stated. Percent/score use `numeric(6,2)` where stated. |
| `Boolean("…")` | `boolean` | |
| `Date("…")` | `date` | Calendar date. |
| `Timestamp("…")` | `timestamptz` / timestamp with time zone semantics in practice | Stored in **UTC**; display in `Asia/Dhaka` by default unless viewer timezone applies (per `README.md`). |
| `JSONB("…")` | `jsonb` | Structured payloads; GIN indexing called out only where spec mentions it. |

### 1.4 Nullability, defaults, and timestamps

- “Null?” means whether the column allows `NULL` at the database level as implied by the schema spec (`Nullable()` => yes; otherwise typically `NOT NULL` unless a default implies behavior). Defaults shown are those stated in `schema-specification.md` (e.g. `.Default("active")`, `.Default(0)`, `.Default(false)`).
- **Standard trailers:** most domain tables end with `table.Timestamps()` (adds nullable `created_at`, `updated_at` in practice per framework convention in this repo’s style) and, where stated, `table.SoftDeletes()` (adds nullable `deleted_at`). Tables that are append-only or explicitly omit soft deletes do so per spec (noted per table).
- **`updated_at`:** present when `Timestamps()` is used; meaning is “last modification time” (UTC). 

### 1.5 Encrypted, JSON, checks, and indexes (notation)

- **Encrypted fields:** where the schema spec or domain notes indicate encryption at rest by the framework (e.g. TOTP secrets, recovery code material stored encrypted/hashed as specified), this dictionary calls out **“Encrypted (application/framework encryption)”** or **“Hashed/encrypted per spec”** and names the sensitivity. Do not store plaintext equivalents.
- **JSON/JSONB:** listed as **JSONB** with a short note on expected shape only when the spec implies purpose; detailed payload contracts live in domain/API docs.
- **Check constraints:** listed by name and expression intent when shown in `schema-specification.md`.
- **Indexes/uniques:** notable uniques and composite indexes mentioned when they affect meaning (e.g. partial unique behavior described in prose in the spec). Full index inventory is in `schema-specification.md`.

### 1.6 Field visibility levels (profiles and personal data)

Per `README.md` and domain docs, profile-related personal fields use visibility levels: **`public`**, **`verified_members`**, **`connections`**, **`private`**. **Default for personal contact data** (email, phone, exact address) is **`private`**. Public directory output must include only fields explicitly set to `public` by the member (subject to product rules). 

In this dictionary, the column **Visibility (default/notes)** indicates:
- **Private (default)** for sensitive/contact PII unless stated otherwise.
- **Profile-controlled** when visibility is governed per-field by `profile_visibility_settings` (and/or product rules) for `alumni_profiles`-related display fields.
- **Internal/system** for operational/security fields not exposed as profile attributes.
- **Public-safe only if published** is used sparingly when a field may appear in public contexts only by explicit publish rules (rare); otherwise prefer the levels above.

This dictionary does **not** restate the full privacy policy; it flags sensitivity to guide implementation and reviews.

### 1.7 Sensitive / PII classification (guide)

Common categories used below:
- **PII (direct):** email, phone, real name/display name in identity context, postal address, date of birth, government/national IDs only if ever stored (not modeled here except through evidence references), IP addresses in security logs (sensitive operational PII), device/user agent strings.
- **Sensitive operational:** tokens/hashes, MFA secrets, payment identifiers, ballot/receipt linkage details, moderation snapshots.
- **Confidential business:** financial amounts in some contexts are business-sensitive but not “PII”; treated as **confidential** where noted.

Handling expectations (implementation): minimize exposure, enforce authorization and visibility rules, never log secrets, and follow `07-security/*` and `data-dictionary.md` intent. 

---

## 2. Identity (`schema-specification.md` §1)

The identity domain owns authentication, sessions, MFA, security evidence, consents, recovery, export, and deletion orchestration records. `users` is framework-owned and extended here; other tables use UUIDv7 `id` except FKs to `users` (`bigint`).

### 2.1 `users` (framework-owned, extended)

**Purpose:** Core platform account (scaffold). PAAN extends the scaffold with profile/display fields, account lifecycle status, login/MFA flags, and soft delete. Email remains unique (scaffold).  
**Primary key:** `id` (`bigint`, auto-increment, framework-owned).  
**Soft delete:** yes (`deleted_at`, added by extension).  
**Timestamps:** present per scaffold/framework behavior plus extension fields noted below.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | bigint | No | auto | Framework user identifier; referenced by all `user_id` FKs. | Internal/system. |
| `email` | varchar(…)(scaffold) | No (scaffold) | — | Login/contact email (unique). | **PII (direct), Private (default)**; used for auth and notifications per policy. |
| `name` | varchar(…)(scaffold) | No/varies (scaffold) | — | Scaffold name field (legacy/display in some flows). | **PII**, typically private unless mirrored to public profile rules say otherwise. |
| `email_verified_at` | timestamp (scaffold) | Yes | null | When email was verified (scaffold). | Internal/system. |
| `password` | varchar(…)(scaffold) | Yes/no per scaffold | — | Framework password column context; PAAN credentials may also be represented in `user_credentials`. | **Sensitive** (hashed); never expose. |
| `remember_token` | varchar(…)(scaffold) | Yes | null | Remember-me token (scaffold). | **Sensitive**. |
| `display_name` | varchar(120) | Yes | null | Preferred display name for the account. | **PII**; profile visibility may apply when surfaced publicly via profile, but column itself is account-level. |
| `phone` | varchar(32) | Yes | null | Phone number (optional). | **PII (direct), Private (default)**. |
| `timezone` | varchar(64) | No | `'Asia/Dhaka'` | User timezone for display/preferences. | Internal/preference, low sensitivity. |
| `locale` | varchar(8) | No | `'en'` | UI/communication locale preference. | Internal/preference. |
| `status` | varchar(32) | No | `'active'` | Account lifecycle state (`models.UserStatus`). Allowed by check: `active`, `suspended`, `deactivated`, `pending_deletion`, `deleted`. | Internal/system. |
| `status_reason` | varchar(500) | Yes | null | Human-readable reason for status changes (admin/support context). | Internal; may be sensitive depending on content. |
| `last_login_at` | timestamptz/timestamp | Yes | null | Last successful login time (UTC). | Internal/security-adjacent. |
| `last_activity_at` | timestamptz/timestamp | Yes | null | Last observed activity time (UTC). | Internal. |
| `password_changed_at` | timestamptz/timestamp | Yes | null | When password was last changed (per credential policy). | Internal/security. |
| `mfa_required` | boolean | No | `false` | Whether MFA is required before privileged/member actions per policy. | Internal/security. |
| `created_at` | timestamp | Yes (per Timestamps) | null/set by framework | Record creation time. | Internal. |
| `updated_at` | timestamp | Yes (per Timestamps) | null/set by framework | Last update time. | Internal. |
| `deleted_at` | timestamptz/timestamp (soft delete) | Yes | null | Soft-delete marker. | Internal/system. |

**Constraints/checks (notable):** check `users_status_check` on `status`.

### 2.2 `user_credentials`

**Purpose:** Credential records per user (password, Google OAuth link, etc.), allowing one active password at a time (enforced partially in practice).  
**Primary key:** `id` (uuid).  
**Foreign keys:** `user_id` → `users.id` (cascade on delete per spec).  
**Soft delete:** yes (`deleted_at`).  
**Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Credential record id. | Internal/system. |
| `user_id` | bigint | No | — | Owning user. | Internal/system. |
| `type` | varchar(32) | No | — | Credential type: `password` \| `oauth_google` (per spec comment). | Internal/system. |
| `password_hash` | varchar(255) | Yes | null | Password hash (framework hasher). Present when type is password. | **Highly sensitive**; never expose or log. |
| `provider` | varchar(32) | Yes | null | OAuth provider identifier (e.g. Google). | Internal/system. |
| `provider_subject` | varchar(191) | Yes | null | Provider subject/user id from OAuth. | **Sensitive** (identifier linkage); treat as confidential. |
| `status` | varchar(32) | No | `'active'` | `active`, `superseded`, `reset_pending`, `expired` (check). | Internal/system. |
| `password_changed_at` | timestamptz/timestamp | Yes | null | When password changed for this credential context (if applicable). | Internal/security. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints/checks:** `user_credentials_status_check`; `user_credentials_password_or_oauth_check` (`password_hash IS NOT NULL OR provider_subject IS NOT NULL`). Unique on (`type`, `provider`, `provider_subject`) named `user_credentials_provider_subject_unique`. Partial unique index ensures one active password row per user where `type='password' AND status='active' AND deleted_at IS NULL` (applied as raw SQL in practice per spec). 

### 2.3 `user_sessions`

**Purpose:** Registry of authenticated sessions bound to framework session id, with device/IP/user agent and revocation.  
**Primary key:** `id` (uuid).  
**FK:** `user_id` → `users.id` (cascade).  
**Timestamps:** yes. No soft delete.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Session registry id. | Internal/system. |
| `user_id` | bigint | No | — | Owner user. | Internal/system. |
| `session_id` | varchar(191) | No | — | Framework/session identifier (unique). | **Sensitive**; do not expose. |
| `device_label` | varchar(120) | Yes | null | Human-friendly device label if set. | Internal; may reveal device info. |
| `ip_address` | varchar(45) | Yes | null | Client IP at creation/last seen context (as stored). | **PII/operational sensitive** (network identifier). |
| `user_agent` | varchar(500) | Yes | null | User-Agent string. | Operational; can be sensitive in investigations. |
| `last_activity_at` | timestamptz/timestamp | Yes | null | Last activity timestamp. | Internal. |
| `revoked_at` | timestamptz/timestamp | Yes | null | When session was revoked. | Internal/security. |
| `expires_at` | timestamptz/timestamp | Yes | null | Expiry time. | Internal. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Indexes:** (`user_id`,`revoked_at`), (`revoked_at`).

### 2.4 `user_mfa_methods`

**Purpose:** Enrolled second factors (TOTP now, WebAuthn later) per user; secrets encrypted by framework encrypter.  
**Primary key:** `id` (uuid).  
**FK:** `user_id` → `users.id` (cascade).  
**Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | MFA method id. | Internal/system. |
| `user_id` | bigint | No | — | Owner user. | Internal/system. |
| `method_type` | varchar(32) | No | `'totp'` | MFA method type (e.g. `totp`). | Internal/system. |
| `secret_encrypted` | text | Yes | null | TOTP/shared secret material **encrypted** by framework encrypter. | **Highly sensitive**; never log or return via API. |
| `recovery_codes_hash` | text | Yes | null | Hashed recovery codes (structure per spec). | **Highly sensitive**. |
| `label` | varchar(120) | Yes | null | User-facing label for the method. | Internal. |
| `status` | varchar(32) | No | `'pending'` | `pending`, `active`, `disabled`, `expired` (check). | Internal/security. |
| `confirmed_at` | timestamptz/timestamp | Yes | null | When confirmed/enrolled. | Internal/security. |
| `last_used_at` | timestamptz/timestamp | Yes | null | Last successful use. | Internal/security. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Check:** `user_mfa_methods_status_check`.

### 2.5 `user_login_attempts`

**Purpose:** Append-only throttle and security evidence (source for lockout counters). No UPDATE/DELETE application path implied.  
**Primary key:** `id` (uuid).  
**FK:** `user_id` → `users.id` (nullable, null on delete) — may be unknown for failed lookups.  
**Timestamps:** yes. No soft delete. (`occurred_at`/`attempted_at` semantics per spec.)

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Attempt record id. | Internal/system. |
| `user_id` | bigint | Yes | null | User if resolved; null if email not found. | Internal/security. |
| `email` | varchar(191) | No | — | Submitted/normalized email attempt key. | **PII**; sensitive in security context. |
| `ip_address` | varchar(45) | Yes | null | Client IP. | **Operational sensitive / PII-adjacent**. |
| `user_agent` | varchar(500) | Yes | null | User-Agent. | Operational sensitive. |
| `outcome` | varchar(32) | No | — | `success`, `invalid`, `locked`, `blocked`, `mfa_failed` (check). | Internal/security. |
| `reason` | varchar(120) | Yes | null | Machine/human reason code or short reason. | Internal/security. |
| `attempted_at` | timestamptz/timestamp | No | — | When attempt occurred (UTC). | Internal/security. |
| `created_at` | timestamp | Yes | null | Row creation time. | Internal. |
| `updated_at` | timestamp | Yes | null | Row update time. | Internal. |

**Checks/indexes:** `user_login_attempts_outcome_check`; indexes on (`email`,`attempted_at`), (`ip_address`,`attempted_at`), (`user_id`,`attempted_at`).

### 2.6 `user_security_events`

**Purpose:** Append-only security evidence (login, revocation, MFA, consent, credential, export, deletion). No application UPDATE/DELETE path.  
**Primary key:** `id` (uuid).  
**FK:** `user_id` → `users.id` (nullable, null on delete).  
**Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Event id. | Internal/system. |
| `user_id` | bigint | Yes | null | Related user when applicable. | Internal/security. |
| `event_type` | varchar(64) | No | — | Event type identifier (e.g. login, mfa, consent changes). | Internal/security. |
| `severity` | varchar(16) | No | `'info'` | `info`, `notice`, `warning`, `critical` (check). | Internal/security. |
| `ip_address` | varchar(45) | Yes | null | Client IP. | **Operational sensitive / PII-adjacent**. |
| `user_agent` | varchar(500) | Yes | null | User-Agent. | Operational sensitive. |
| `request_id` | varchar(64) | Yes | null | Correlation/request id. | Internal/system. |
| `context` | jsonb | Yes | null | Structured event context (redacted as required). | **Sensitive**; must not contain secrets. |
| `occurred_at` | timestamptz/timestamp | No | — | When event occurred (UTC). | Internal/security. |
| `created_at` | timestamp | Yes | null | Row creation time. | Internal. |
| `updated_at` | timestamp | Yes | null | Row update time. | Internal. |

**Check:** `user_security_events_severity_check`. Indexes on (`user_id`,`occurred_at`), (`event_type`,`occurred_at`). 

### 2.7 `user_consents`

**Purpose:** Append-only consent ledger; withdrawal sets `withdrawn_at` (never deletes the grant).  
**Primary key:** `id` (uuid).  
**FK:** `user_id` → `users.id` (cascade).  
**Timestamps:** yes. No soft delete.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Consent record id. | Internal/system. |
| `user_id` | bigint | No | — | Consenting user. | Internal/system. |
| `consent_type` | varchar(64) | No | — | e.g. `privacy_policy`, `terms`, `directory_publication`, `marketing_email` (per spec). | Internal/legal. |
| `policy_version` | varchar(32) | No | — | Version identifier of policy/terms accepted. | Internal/legal. |
| `granted_at` | timestamptz/timestamp | No | — | When consent granted (UTC). | Internal/legal. |
| `withdrawn_at` | timestamptz/timestamp | Yes | null | When withdrawn; null if active. | Internal/legal. |
| `source` | varchar(32) | No | `'web'` | Origin of consent capture (e.g. `web`). | Internal/system. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Indexes:** (`user_id`,`consent_type`), (`consent_type`,`withdrawn_at`). 

### 2.8 `password_reset_tokens`

**Purpose:** Single-use, hashed reset tokens.  
**Primary key:** `id` (uuid).  
**FK:** `user_id` → `users.id` (cascade).  
**Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Token record id. | Internal/system. |
| `user_id` | bigint | No | — | User for whom reset requested. | Internal/system. |
| `token_hash` | varchar(64) | No | — | SHA-256 (or equivalent per spec) hash of token; **unique**. | **Highly sensitive**; never store plaintext token. |
| `expires_at` | timestamptz/timestamp | No | — | Expiry (UTC). | Internal/security. |
| `used_at` | timestamptz/timestamp | Yes | null | When consumed. | Internal/security. |
| `requested_ip` | varchar(45) | Yes | null | Requesting IP. | **Operational sensitive / PII-adjacent**. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Index:** (`user_id`,`expires_at`). 

### 2.9 `email_verification_tokens`

**Purpose:** Single-use, hashed email verification tokens.  
**Primary key:** `id` (uuid).  
**FK:** `user_id` → `users.id` (cascade).  
**Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Token id. | Internal/system. |
| `user_id` | bigint | No | — | User. | Internal/system. |
| `email` | varchar(191) | No | — | Email address this token verifies (may match current email). | **PII**. |
| `token_hash` | varchar(64) | No | — | Hashed token (unique). | **Highly sensitive**. |
| `expires_at` | timestamptz/timestamp | No | — | Expiry (UTC). | Internal/security. |
| `used_at` | timestamptz/timestamp | Yes | null | When used. | Internal/security. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Index:** (`user_id`,`expires_at`). 

### 2.10 `account_recovery_requests`

**Purpose:** Support-assisted recovery with out-of-band evidence reference.  
**Primary key:** `id` (uuid).  
**FKs:** `user_id` → `users.id` (cascade); `operator_id` → `users.id` (nullable, null on delete).  
**Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Request id. | Internal/system. |
| `user_id` | bigint | No | — | Account in recovery. | Internal/system. |
| `operator_id` | bigint | Yes | null | Support/operator user handling the case. | Internal/system. |
| `channel` | varchar(32) | No | — | `email`, `phone`, or `support` (per check/comment). | Internal/process. |
| `status` | varchar(32) | No | `'requested'` | `requested`, `verified`, `issued`, `expired`, `rejected` (check). | Internal/process. |
| `evidence_reference` | varchar(255) | No | — | Reference to out-of-band evidence (opaque identifier/location note). | **Sensitive**; may point to confidential case files. |
| `resolved_at` | timestamptz/timestamp | Yes | null | Resolution time. | Internal/process. |
| `expires_at` | timestamptz/timestamp | No | — | Expiry of request window. | Internal/process. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Checks/indexes:** `account_recovery_requests_status_check`; indexes (`user_id`,`status`), (`status`,`expires_at`).

### 2.11 `account_deletion_requests`

**Purpose:** Two-step deletion with grace period and blocking conditions.  
**Primary key:** `id` (uuid).  
**FKs:** `user_id` → `users.id` (cascade); `initiated_by` → `users.id` (nullable, null on delete).  
**Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Request id. | Internal/system. |
| `user_id` | bigint | No | — | User requesting/completing deletion flow. | Internal/system. |
| `initiated_by` | bigint | Yes | null | User or actor id who initiated (if different). | Internal/system. |
| `status` | varchar(32) | No | `'requested'` | `requested`, `blocked`, `scheduled`, `completed`, `cancelled`, `failed` (check). | Internal/process. |
| `blocked_reason` | varchar(120) | Yes | null | Short code/reason when blocked (e.g. open obligations). | Internal/process; may be sensitive. |
| `requested_at` | timestamptz/timestamp | No | — | When requested (UTC). | Internal/process. |
| `scheduled_for` | timestamptz/timestamp | Yes | null | Scheduled completion time. | Internal/process. |
| `completed_at` | timestamptz/timestamp | Yes | null | When completed. | Internal/process. |
| `retention_decision` | varchar(64) | Yes | null | Summary/decision tag for retained records. | Internal/legal/compliance. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Checks/indexes:** `account_deletion_requests_status_check`; index (`status`,`scheduled_for`). A partial unique constraint applies to open requests per spec (`user_id` unique among statuses requested/blocked/scheduled) — see schema spec note. 

### 2.12 `data_export_requests`

**Purpose:** Machine-readable export job with private archive and expiry.  
**Primary key:** `id` (uuid).  
**FKs:** `user_id` → `users.id` (cascade); `media_asset_id` → `media_assets.id` (nullable, null on delete; added via `ForeignUUID` in spec).  
**Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Export request id. | Internal/system. |
| `user_id` | bigint | No | — | Requesting user. | Internal/system. |
| `status` | varchar(32) | No | `'requested'` | `requested`, `processing`, `ready`, `failed`, `expired` (check). | Internal/process. |
| `media_asset_id` | uuid | Yes | null | Private archive asset when ready (references `media_assets`). | Internal; archive is **sensitive PII bundle**. |
| `error_summary` | text | Yes | null | Redacted error summary if failed. | Internal; avoid sensitive leakage. |
| `requested_at` | timestamptz/timestamp | No | — | Request time (UTC). | Internal/process. |
| `completed_at` | timestamptz/timestamp | Yes | null | Completion time. | Internal/process. |
| `expires_at` | timestamptz/timestamp | Yes | null | Archive expiry time. | Internal/process. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Check:** `data_export_requests_status_check`; index (`user_id`,`status`).

--- 

## 3. Academic registry (`schema-specification.md` §2)

Academic structure (university → faculty → department → programme → cohort) and member academic records with evidence and provenance. Department is the stable dimension for scoping (BR-ACA-001).

### 3.1 `universities`

**Purpose:** Root of academic hierarchy; PAAN typically ships Primeasia University plus others added by data.  
**Primary key:** `id` (uuid). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | University id. | Internal/public reference as needed. |
| `name` | varchar(200) | No | — | Full name (unique). | Public/institutional. |
| `short_name` | varchar(40) | No | — | Short display name/code. | Public/institutional. |
| `country_code` | varchar(2) | No | `'BD'` | ISO 3166-1 alpha-2 country code. | Public/institutional. |
| `website` | varchar(255) | Yes | null | Official website URL. | Public/institutional. |
| `is_active` | boolean | No | `true` | Whether the university is active in selection/lists. | Internal/config. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Indexes:** (`is_active`).

### 3.2 `faculties`

**Purpose:** Faculty within a university.  
**Primary key:** `id` (uuid). **FK:** `university_id` → `universities.id` (restrict on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Faculty id. | Internal/public reference. |
| `university_id` | uuid | No | — | Parent university. | Internal. |
| `name` | varchar(200) | No | — | Faculty name. | Public/institutional. |
| `short_name` | varchar(40) | No | — | Short name/code. | Public/institutional. |
| `is_active` | boolean | No | `true` | Active flag. | Internal/config. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`university_id`, `short_name`); index (`is_active`).

### 3.3 `departments`

**Purpose:** The enumeration of departments (BR-ACA-001); new departments are rows, not code.  
**Primary key:** `id` (uuid). **FK:** `faculty_id` → `faculties.id` (restrict on delete). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Department id. | Internal/public reference (slug may be public). |
| `faculty_id` | uuid | No | — | Parent faculty. | Internal. |
| `name` | varchar(200) | No | — | Department name. | Public/institutional. |
| `short_name` | varchar(20) | No | — | Short code (unique per faculty). | Public/institutional. |
| `slug` | varchar(160) | No | — | URL/lookup slug (unique). | Public-facing identifier in some contexts. |
| `description` | text | Yes | null | Optional description. | Public/institutional when published. |
| `is_active` | boolean | No | `true` | Active flag. | Internal/config. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** unique (`faculty_id`,`short_name`), unique (`slug`); index (`is_active`).

### 3.4 `degree_programmes`

**Purpose:** Programme offered by a department (level in {bachelor, master, diploma, phd, other}).  
**Primary key:** `id` (uuid). **FK:** `department_id` → `departments.id` (restrict on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Programme id. | Internal/public reference. |
| `department_id` | uuid | No | — | Owning department. | Internal. |
| `name` | varchar(200) | No | — | Programme name. | Public/institutional. |
| `short_name` | varchar(40) | No | — | Short name (unique per department). | Public/institutional. |
| `level` | varchar(32) | No | — | `bachelor`, `master`, `diploma`, `phd`, `other` (check). | Public/institutional. |
| `duration_years` | integer | Yes | null | Planned duration in years. | Public/institutional. |
| `is_active` | boolean | No | `true` | Active flag. | Internal/config. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`department_id`,`short_name`); check `degree_programmes_level_check`.

### 3.5 `academic_cohorts`

**Purpose:** Admission cohort/batch with planned graduation year; `graduation_year` is never a substitute for cohort identity.  
**Primary key:** `id` (uuid). **FK:** `degree_programme_id` → `degree_programmes.id` (restrict on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Cohort id. | Internal/reference. |
| `degree_programme_id` | uuid | No | — | Programme for this cohort. | Internal. |
| `name` | varchar(64) | No | — | Cohort name/label (unique per programme). | Public/institutional context. |
| `session_label` | varchar(32) | No | — | Session/term label. | Public/institutional context. |
| `admission_year` | integer | No | — | Admission year (constrained 1950–2100). | Institutional. |
| `graduation_year` | integer | Yes | null | Planned graduation year if known (≥ admission_year when set). | Institutional. |
| `is_active` | boolean | No | `true` | Active flag. | Internal/config. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`degree_programme_id`,`name`); index (`graduation_year`); checks on year ranges/order.

### 3.6 `academic_records`

**Purpose:** Authoritative record of what a user studied (owned/written per policy by authorized academics context).  
**Primary key:** `id` (uuid). **FKs:** `user_id` → `users.id` (restrict on delete); `cohort_id` → `academic_cohorts.id` (restrict); `degree_programme_id` → `degree_programmes.id` (restrict); `department_id` → `departments.id` (restrict). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Academic record id. | Internal/system. |
| `user_id` | bigint | No | — | Owning user (alumnus/member subject). | Internal/system. |
| `cohort_id` | uuid | No | — | Cohort. | Institutional; may be shown on verified profile per rules. |
| `degree_programme_id` | uuid | No | — | Programme. | Institutional. |
| `department_id` | uuid | No | — | Department (scoping). | Institutional. |
| `student_identifier` | varchar(64) | Yes | null | Student ID/identifier within department scope (unique per department when set). | **Sensitive/PII-adjacent** (institutional ID); treat as confidential/internal unless policy allows display. |
| `graduation_year` | integer | Yes | null | Graduation year if recorded (1950–2100 when set). | Institutional; may appear on verified academic display. |
| `verification_status` | varchar(32) | No | `'unverified'` | `unverified`, `pending`, `verified`, `rejected`, `disputed` (check). | Internal/governance of academic verification state. |
| `is_primary` | boolean | No | `false` | Whether this is the primary academic record for the user (partial unique when true and not soft-deleted). | Internal/profile logic. |
| `verified_at` | timestamptz/timestamp | Yes | null | When verified. | Internal/audit. |
| `disputed_at` | timestamptz/timestamp | Yes | null | When disputed. | Internal/audit. |
| `dispute_reason` | varchar(500) | Yes | null | Dispute reason text. | Internal/sensitive depending on content. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** unique (`department_id`,`student_identifier`) named `academic_records_department_student_unique`; indexes on (`user_id`,`is_primary`), (`cohort_id`), (`department_id`,`graduation_year`), (`verification_status`); partial unique `academic_records_one_primary` on (`user_id`) where `is_primary` and not deleted (per spec note). Checks on status and graduation year range.

### 3.7 `academic_documents`

**Purpose:** Evidence metadata for academic records; private by default.  
**Primary key:** `id` (uuid). **FKs:** `academic_record_id` → `academic_records.id` (cascade); `media_asset_id` → `media_assets.id` (restrict). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Document record id. | Internal/system. |
| `academic_record_id` | uuid | No | — | Parent academic record. | Internal. |
| `media_asset_id` | uuid | No | — | Underlying media asset (private evidence). | **Sensitive evidence**; access restricted. |
| `document_type` | varchar(40) | No | — | `transcript`, `provisional_certificate`, `convocation_certificate`, `student_id`, `registration_card`, `university_letter`, `other` (check). | Internal/classification. |
| `review_status` | varchar(32) | No | `'pending'` | `pending`, `accepted`, `rejected` (check). | Internal/review. |
| `reviewer_note` | varchar(500) | Yes | null | Reviewer note. | Internal; may be sensitive. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** unique (`academic_record_id`,`media_asset_id`); checks on type and review status.

### 3.8 `academic_record_sources`

**Purpose:** Provenance for a record (university registry, archive, manual review, import); never scraping results.  
**Primary key:** `id` (uuid). **FKs:** `academic_record_id` → `academic_records.id` (cascade); `verified_by` → `users.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Source record id. | Internal/audit. |
| `academic_record_id` | uuid | No | — | Related academic record. | Internal. |
| `source_type` | varchar(40) | No | — | `university_registry`, `association_archive`, `manual_review`, `import` (check). | Internal/audit. |
| `reference` | varchar(255) | Yes | null | External/internal reference string. | Internal; may be sensitive. |
| `note` | text | Yes | null | Freeform note. | Internal. |
| `verified_by` | bigint | Yes | null | User who verified/attributed (if any). | Internal/audit. |
| `verified_at` | timestamptz/timestamp | Yes | null | Verification timestamp. | Internal/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Index:** (`academic_record_id`); check `academic_record_sources_type_check`.

---

## 4. Membership and verification (`schema-specification.md` §3)

Membership products, member lifecycle, cards, history, renewals, verification cases/evidence/reviews/appeals, duplicate candidates, and alumni ID sequencing.

### 4.1 `membership_types`

**Purpose:** Seeded/administrable membership products (fee, billing period, approval rules).  
**Primary key:** `id` (uuid). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Membership type id. | Internal/public catalog as published. |
| `code` | varchar(32) | No | — | Stable code (unique). | Public/catalog identifier. |
| `name` | varchar(120) | No | — | Display name. | Public/catalog. |
| `description` | text | Yes | null | Description. | Public/catalog when shown. |
| `billing_period` | varchar(32) | No | `'annual'` | `monthly`, `annual`, `biennial`, `lifetime`, `one_off` (check). | Public/catalog. |
| `fee_amount` | numeric(18,4) | No | `0` | Fee amount in configured currency context (see `currency`). | Business/confidential in some admin views; often shown publicly as price. |
| `currency` | varchar(3) | No | `'BDT'` | ISO currency code. | Public/catalog. |
| `requires_approval` | boolean | No | `true` | Whether issuance requires approval workflow. | Internal/policy. |
| `is_active` | boolean | No | `true` | Active for purchase/application. | Internal/config. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** index (`is_active`); checks on billing period and `fee_amount >= 0`.

### 4.2 `memberships`

**Purpose:** One non-terminal membership per user in effect per rules; includes membership/alumni identifiers, term, grace, suspension/resignation/deceased markers.  
**Primary key:** `id` (uuid). **FKs:** `user_id` → `users.id` (restrict); `membership_type_id` → `membership_types.id` (restrict); `previous_membership_id` → `memberships.id` (nullable, null on delete). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Membership id. | Internal/system. |
| `user_id` | bigint | No | — | Member user (restrict on delete; anonymize flow per policy). | Internal/system. |
| `membership_type_id` | uuid | No | — | Type of membership. | Internal; type may be public in some contexts. |
| `previous_membership_id` | uuid | Yes | null | Superseded/previous membership link if any. | Internal/audit. |
| `membership_number` | varchar(40) | No | — | Human/business membership number (unique). | **Confidential/member identifier** in general; exposure controlled by product rules. |
| `alumni_id` | varchar(32) | Yes | null | Permanent alumni ID (unique when set). | Member identifier; visibility depends on profile/directory rules (often limited). |
| `status` | varchar(32) | No | `'pending_verification'` | `pending_verification`, `active`, `suspended`, `expired`, `rejected`, `resigned`, `deceased`, `superseded` (check). | Internal/state; some states may be visible to member. |
| `starts_on` | date | Yes | null | Term start date. | Internal/member-facing as appropriate. |
| `expires_at` | date | Yes | null | Term expiry date (null semantics per lifetime rules in check/comments). | Internal/member-facing as appropriate. |
| `in_grace` | boolean | No | `false` | Grace period flag. | Internal/member-facing as appropriate. |
| `suspension_reason` | varchar(500) | Yes | null | Reason if suspended. | **Sensitive** (administrative); limited visibility. |
| `suspended_at` | timestamptz/timestamp | Yes | null | Suspension time. | Internal/audit. |
| `resigned_at` | timestamptz/timestamp | Yes | null | Resignation time. | Internal/audit. |
| `deceased_recorded_at` | timestamptz/timestamp | Yes | null | When deceased status recorded. | **Sensitive**; highly restricted. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** indexes on (`user_id`,`status`), (`status`,`expires_at`), (`alumni_id`); checks on status, term ordering, and lifetime/expiry logic. Partial unique `memberships_user_open_unique` on `user_id` for open statuses while not deleted (per spec). 

### 4.3 `membership_cards`

**Purpose:** Issued digital cards; QR token stored hashed and resolvable only to a public verification page context per spec.  
**Primary key:** `id` (uuid). **FKs:** `membership_id` → `memberships.id` (cascade); `replaced_by_card_id` → `membership_cards.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Card id. | Internal/system. |
| `membership_id` | uuid | No | — | Owning membership. | Internal/system. |
| `card_number` | varchar(40) | No | — | Public/card number (unique). | **Sensitive identifier** in some contexts; treat carefully. |
| `qr_token_hash` | varchar(64) | No | — | Hash of QR token (unique). | **Highly sensitive**; never store raw token. |
| `status` | varchar(32) | No | `'active'` | `active`, `expired`, `revoked`, `replaced` (check). | Member-facing status as appropriate. |
| `valid_from` | date | No | — | Validity start. | Member-facing. |
| `valid_to` | date | Yes | null | Validity end if any. | Member-facing. |
| `revoked_at` | timestamptz/timestamp | Yes | null | Revocation time. | Internal/audit. |
| `revoked_reason` | varchar(255) | Yes | null | Revocation reason. | Internal/audit; may be sensitive. |
| `replaced_by_card_id` | uuid | Yes | null | Successor card if replaced. | Internal/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Index:** (`membership_id`,`status`); check `membership_cards_status_check`.

### 4.4 `membership_history`

**Purpose:** Append-only status transition log for memberships.  
**Primary key:** `id` (uuid). **FKs:** `membership_id` → `memberships.id` (restrict); `actor_id` → `users.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes (with `occurred_at` as event time).

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | History row id. | Internal/audit. |
| `membership_id` | uuid | No | — | Related membership. | Internal/audit. |
| `from_status` | varchar(32) | Yes | null | Previous status. | Internal/audit. |
| `to_status` | varchar(32) | No | — | New status. | Internal/audit. |
| `actor_id` | bigint | Yes | null | Acting user if any. | Internal/audit. |
| `actor_type` | varchar(32) | No | `'user'` | `user`, `system`, `import` (per spec). | Internal/audit. |
| `reason` | varchar(500) | Yes | null | Reason for transition. | Internal/audit; may be sensitive. |
| `occurred_at` | timestamptz/timestamp | No | — | When transition occurred (UTC). | Internal/audit. |
| `created_at` | timestamp | Yes | null | Row creation time. | Internal. |
| `updated_at` | timestamp | Yes | null | Row update time. | Internal. |

**Index:** (`membership_id`,`occurred_at`).

### 4.5 `membership_renewals`

**Purpose:** Renewal request linking previous term/membership context, new membership, amount, and payment intent.  
**Primary key:** `id` (uuid). **FKs:** `previous_membership_id` → `memberships.id` (restrict); `new_membership_id` → `memberships.id` (nullable, null on delete); `payment_intent_id` → `payment_intents.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Renewal record id. | Internal/system. |
| `previous_membership_id` | uuid | No | — | Membership being renewed. | Internal/system. |
| `new_membership_id` | uuid | Yes | null | Resulting membership after completion. | Internal/system. |
| `term_start` | date | No | — | New term start. | Internal/financial context. |
| `term_end` | date | Yes | null | New term end (nullable for lifetime-like cases per model rules). | Internal/financial context. |
| `amount` | numeric(18,4) | No | `0` | Amount due/charged context (BDT/base rules per finance docs). | **Confidential/financial**. |
| `currency` | varchar(3) | No | `'BDT'` | Currency code. | Financial. |
| `payment_intent_id` | uuid | Yes | null | Linked payment intent. | Internal/financial. |
| `status` | varchar(32) | No | `'pending'` | `pending`, `awaiting_payment`, `completed`, `cancelled`, `expired` (check). | Internal/process. |
| `completed_at` | timestamptz/timestamp | Yes | null | Completion time. | Internal/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`previous_membership_id`,`term_start`); checks on status and `amount >= 0`.

### 4.6 `verification_cases`

**Purpose:** PA-04 verification case: applicant, evidence linkage, reviewer/decision fields, appeal/duplicate flags, lifecycle status.  
**Primary key:** `id` (uuid). **FKs:** `user_id` → `users.id` (restrict); `academic_record_id` → `academic_records.id` (nullable, null on delete); `previous_case_id` → `verification_cases.id` (nullable, null on delete); `assigned_reviewer_id` → `users.id` (nullable, null on delete); `decided_by` → `users.id` (nullable, null on delete). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Verification case id. | Internal/system. |
| `user_id` | bigint | No | — | Applicant user. | Internal/system. |
| `academic_record_id` | uuid | Yes | null | Linked academic record under review. | Internal. |
| `previous_case_id` | uuid | Yes | null | Prior case if resubmission chain. | Internal/audit. |
| `status` | varchar(32) | No | `'draft'` | `draft`, `submitted`, `under_review`, `info_requested`, `verified`, `rejected`, `resubmitted`, `appealed`, `withdrawn`, `escalated` (check). | Internal/process; member may see high-level state per product rules. |
| `duplicate_flag` | boolean | No | `false` | Whether flagged as potential duplicate. | Internal/risk. |
| `duplicate_resolution` | varchar(32) | Yes | null | Resolution marker if any (per domain rules). | Internal/risk. |
| `assigned_reviewer_id` | bigint | Yes | null | Assigned reviewer user. | Internal/governance. |
| `decided_by` | bigint | Yes | null | Decider user (required for verified/rejected by check). | Internal/audit. |
| `decision_reason_code` | varchar(40) | Yes | null | Coded reason for decision. | Internal/audit. |
| `decision_reason` | text/varchar(500) per spec text in table shows `Text("decision_reason")`? Wait: in spec: `table.Text("decision_reason").Nullable()` in some forms? Let us check spec: in verification_cases block: `table.Text("decision_reason").Nullable()` (line ~706 in first chunk showed: `table.Text("decision_reason").Nullable()`? Yes: `table.Text("decision_reason").Nullable()` and also `table.String("decision_reason_code").Length(40).Nullable()`). Yes. | **Sensitive** decision rationale; limited access. |
| `submitted_at` | timestamptz/timestamp | Yes | null | Submission time. | Internal/process. |
| `decided_at` | timestamptz/timestamp | Yes | null | Decision time. | Internal/audit. |
| `info_requested_at` | timestamptz/timestamp | Yes | null | When more info requested. | Internal/process. |
| `withdrawn_at` | timestamptz/timestamp | Yes | null | Withdrawal time. | Internal/process. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** indexes (`user_id`,`status`), (`status`,`submitted_at`), (`assigned_reviewer_id`,`status`); checks enforce decision fields when verified/rejected; partial unique `verification_cases_user_open_unique` on `user_id` for non-terminal open statuses while not deleted (per spec).

### 4.7 `verification_evidence`

**Purpose:** Private evidence documents/checksums for a verification case.  
**Primary key:** `id` (uuid). **FKs:** `verification_case_id` → `verification_cases.id` (cascade); `media_asset_id` → `media_assets.id` (restrict, nullable in column form but check requires source). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Evidence row id. | Internal/system. |
| `verification_case_id` | uuid | No | — | Parent case. | Internal/system. |
| `media_asset_id` | uuid | Yes | null | Media asset for uploaded evidence (if file-based). | **Highly sensitive** (identity documents); strict access. |
| `evidence_type` | varchar(40) | No | — | `student_id`, `national_id`, `transcript`, `certificate`, `photo`, `manual_review`, `other` (check). | Internal/classification. |
| `checksum` | varchar(64) | Yes | null | Integrity checksum. | Internal/integrity. |
| `manual_reference` | varchar(255) | Yes | null | Reference when not a file asset. | Internal; may be sensitive. |
| `uploaded_at` | timestamptz/timestamp | No | — | Upload/record time. | Internal/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`verification_case_id`); checks require either `media_asset_id` or `manual_reference`; evidence type check.

### 4.8 `verification_reviews`

**Purpose:** Reviewer actions on a case (audit of decisions/actions).  
**Primary key:** `id` (uuid). **FKs:** `verification_case_id` → `verification_cases.id` (cascade); `reviewer_id` → `users.id` (restrict). **Soft delete:** no. **Timestamps:** `created_at` only as specified (no `updated_at`/`Timestamps()` in the block shown? Let us check spec: “table.Timestamp("created_at")” and then `table.Index...` — no `table.Timestamps()` call shown in that block in the spec text I read; wait: looking back at spec excerpt: under `verification_reviews` it shows `table.Timestamp("created_at")` and ends with indexes/checks, no `Timestamps()` line. So only `created_at`.) 

But be careful: I must follow schema-spec literally. In the spec: the block ends with `table.Check(... ) })` and no `table.Timestamps()`. So only `created_at`.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Review record id. | Internal/audit. |
| `verification_case_id` | uuid | No | — | Case reviewed. | Internal/audit. |
| `reviewer_id` | bigint | No | — | Reviewer user. | Internal/audit (accountability). |
| `action` | varchar(32) | No | — | `claim`, `request_info`, `escalate`, `approve`, `reject`, `note`, `reassign`, `withdraw` (check). | Internal/audit. |
| `from_status` | varchar(32) | Yes | null | Status before action. | Internal/audit. |
| `to_status` | varchar(32) | Yes | null | Status after action. | Internal/audit. |
| `note` | text | Yes | null | Reviewer note. | **Sensitive**; limited access. |
| `request_id` | varchar(64) | Yes | null | Request correlation id. | Internal/system. |
| `created_at` | timestamp/timestamptz as per spec style | No | — | When action recorded. | Internal/audit. |

**Constraints:** indexes (`verification_case_id`,`created_at`), (`reviewer_id`); action check. (No `updated_at`, no soft deletes per spec.)

### 4.9 `membership_appeals`

**Purpose:** Appeal for a rejected verification case with restricted decider rules (per domain).  
**Primary key:** `id` (uuid). **FKs:** `verification_case_id` → `verification_cases.id` (restrict); `appellant_id` → `users.id` (restrict); `decided_by` → `users.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes (and `filed_at`, `decided_at`).

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Appeal id. | Internal/process. |
| `verification_case_id` | uuid | No | — | Related case. | Internal/process. |
| `appellant_id` | bigint | No | — | User filing appeal. | Internal/process. |
| `statement` | text | No | — | Appeal statement. | **Sensitive** (personal statement); limited access. |
| `status` | varchar(32) | No | `'filed'` | `filed`, `under_review`, `granted`, `upheld`, `withdrawn` (check). | Internal/member-facing summary as appropriate. |
| `decided_by` | bigint | Yes | null | Decider user. | Internal/audit. |
| `decision_reason` | varchar(500) | Yes | null | Decision reason. | Internal/audit; may be sensitive. |
| `filed_at` | timestamptz/timestamp | No | — | Filing time. | Internal/process. |
| `decided_at` | timestamptz/timestamp | Yes | null | Decision time. | Internal/process. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Index:** (`verification_case_id`,`status`); check `membership_appeals_status_check`. 

### 4.10 `duplicate_candidates`

**Purpose:** Duplicate identity detection output; human-resolved, never auto-reject.  
**Primary key:** `id` (uuid). **FKs:** `primary_user_id`, `candidate_user_id` → `users.id` (restrict); `resolved_by` → `users.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Candidate record id. | Internal/risk. |
| `primary_user_id` | bigint | No | — | Primary account in comparison. | Internal/risk. |
| `candidate_user_id` | bigint | No | — | Candidate account compared. | Internal/risk. |
| `match_type` | varchar(32) | No | — | `student_identifier`, `name_year`, `name_contact`, `fuzzy` (check). | Internal/risk. |
| `match_score` | numeric(6,2) | Yes | null | Similarity score if computed. | Internal/risk. |
| `resolution` | varchar(32) | Yes | null | `distinct_person`, `merged`, `fraud_confirmed` (check when set). | Internal/risk/audit. |
| `resolved_by` | bigint | Yes | null | Resolver user. | Internal/audit. |
| `resolved_at` | timestamptz/timestamp | Yes | null | Resolution time. | Internal/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`primary_user_id`,`candidate_user_id`); index (`candidate_user_id`,`resolution`); checks on match type/resolution.

### 4.11 `alumni_id_sequence`

**Purpose:** Row-locked counter per issuance year for permanent alumni IDs.  
**Primary key:** `id` (uuid). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Sequence row id. | Internal/system. |
| `issue_year` | integer | No | — | Year bucket (unique). | Internal/system. |
| `last_value` | bigint | No | `0` | Last issued sequence value (≥ 0). | Internal/system. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Check:** `alumni_id_sequence_last_value_check`. (Used only by issuance logic under lock.)

---

## 5. Community (`schema-specification.md` §4)

Profiles, networking, groups, posts/comments/reactions, messaging, and content reports (community moderation queue entries shown here). Many profile display fields are **profile-controlled** for visibility via `profile_visibility_settings`; personal contact/address fields default to **private**.

### 5.1 `alumni_profiles`

**Purpose:** One profile per user; public face and directory source, always filtered through visibility settings.  
**Primary key:** `id` (uuid). **FK:** `user_id` → `users.id` (cascade, unique per user). **Soft delete:** yes. **Timestamps:** yes (plus `last_updated_at`).

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Profile id. | Internal/system. |
| `user_id` | bigint | No | — | Owning user (unique). | Internal/system. |
| `public_slug` | varchar(120) | No | — | Public URL slug (unique). | Public identifier when profile is public/listed per rules. |
| `display_name` | varchar(120) | No | — | Display name shown on profile. | **PII**; public only if profile/fields published per visibility rules. |
| `headline` | varchar(160) | Yes | null | Short headline. | Profile-controlled visibility. |
| `biography` | text | Yes | null | About/biography text. | Profile-controlled visibility. |
| `profile_photo_asset_id` | varchar/uuid per note | Yes | null | Reference to media asset (profile photo). In spec noted as `uuid` column with FK added to `media_assets` null on delete in practice. | Profile-controlled display; asset access governed by media visibility. |
| `cover_photo_asset_id` | uuid (as noted) | Yes | null | Cover photo media asset reference (FK to `media_assets`, null on delete). | Profile-controlled display. |
| `country_code` | varchar(2) | Yes | null | Country code. | Profile-controlled visibility (often broader). |
| `city` | varchar(120) | Yes | null | City. | Profile-controlled visibility. |
| `postal_address` | varchar(255) | Yes | null | Postal/mailing address text. | **PII (direct), Private (default)** unless explicitly published—treat as sensitive. |
| `date_of_birth` | date | Yes | null | Date of birth. | **PII (sensitive), Private (default)** unless explicitly allowed. |
| `industry` | varchar(120) | Yes | null | Industry label. | Profile-controlled visibility. |
| `current_employer` | varchar(200) | Yes | null | Current employer name. | Profile-controlled visibility. |
| `job_title` | varchar(160) | Yes | null | Job title. | Profile-controlled visibility. |
| `profile_completion_percent` | integer | No | `0` | Completion score 0–100 (check). | Internal/product metric. |
| `status` | varchar(32) | No | `'active'` | `active`, `hidden`, `deactivated`, `memorial` (check). | Internal/state; affects visibility. |
| `last_updated_at` | timestamptz/timestamp | Yes | null | Last profile update time. | Internal. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** indexes on (`country_code`), (`industry`), (`status`); checks on completion range and status. Photo FK columns reference `media_assets` with null on delete as noted in spec.

### 5.2 `profile_employments`

**Purpose:** Employment history entries for a profile; at most one current row per profile (partial unique in spec).  
**Primary key:** `id` (uuid). **FKs:** `alumni_profile_id` → `alumni_profiles.id` (cascade); `company_id` → `companies.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Employment record id. | Profile-controlled visibility when shown. |
| `alumni_profile_id` | uuid | No | — | Parent profile. | Internal. |
| `company_id` | uuid | Yes | null | Linked company record if matched. | Profile-controlled. |
| `employer_name` | varchar(200) | Yes | null | Free-text employer name (if not linked). | Profile-controlled. |
| `title` | varchar(160) | No | — | Job title/role. | Profile-controlled. |
| `industry` | varchar(120) | Yes | null | Industry for this role. | Profile-controlled. |
| `location` | varchar(160) | Yes | null | Location. | Profile-controlled. |
| `employment_type` | varchar(32) | Yes | null | Employment type label (free string in schema). | Profile-controlled. |
| `description` | text | Yes | null | Role description. | Profile-controlled. |
| `is_current` | boolean | No | `false` | Current role flag (one current per profile). | Profile-controlled. |
| `started_on` | date | Yes | null | Start date. | Profile-controlled. |
| `ended_on` | date | Yes | null | End date (null if current/open). | Profile-controlled. |
| `position` | integer | No | `0` | Display ordering. | Internal/display. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`alumni_profile_id`,`position`), (`company_id`); check `profile_employments_dates_check`; partial unique `profile_employments_one_current` on (`alumni_profile_id`) where `is_current`.

### 5.3 `profile_educations`

**Purpose:** Non-registry education entries (other institutions/certs); PAAN degree shown from academic records.  
**Primary key:** `id` (uuid). **FK:** `alumni_profile_id` → `alumni_profiles.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Education entry id. | Profile-controlled. |
| `alumni_profile_id` | uuid | No | — | Parent profile. | Internal. |
| `institution` | varchar(200) | No | — | Institution name. | Profile-controlled. |
| `qualification` | varchar(160) | No | — | Qualification/credential name. | Profile-controlled. |
| `field_of_study` | varchar(160) | Yes | null | Field of study. | Profile-controlled. |
| `graduation_year` | integer | Yes | null | Year (1950–2100 when set). | Profile-controlled. |
| `description` | text | Yes | null | Notes. | Profile-controlled. |
| `position` | integer | No | `0` | Display order. | Internal/display. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Index:** (`alumni_profile_id`,`position`); check on graduation year range.

### 5.4 `profile_skills`

**Purpose:** Normalized skills on a profile with endorsement count (service enforces caps).  
**Primary key:** `id` (uuid). **FK:** `alumni_profile_id` → `alumni_profiles.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Skill entry id. | Profile-controlled. |
| `alumni_profile_id` | uuid | No | — | Parent profile. | Internal. |
| `skill` | varchar(80) | No | — | Display skill text. | Profile-controlled. |
| `normalised_skill` | varchar(80) | No | — | Normalized key for uniqueness. | Internal. |
| `endorsement_count` | integer | No | `0` | Endorsement count (≥ 0). | Profile-controlled (count visible per product rules). |
| `position` | integer | No | `0` | Display order. | Internal/display. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`alumni_profile_id`,`normalised_skill`); index (`normalised_skill`); check `profile_skills_endorsement_check`.

### 5.5 `profile_links`

**Purpose:** Social/personal links with allow-listed types.  
**Primary key:** `id` (uuid). **FK:** `alumni_profile_id` → `alumni_profiles.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Link id. | Profile-controlled (link visibility follows field/profile rules). |
| `alumni_profile_id` | uuid | No | — | Parent profile. | Internal. |
| `link_type` | varchar(32) | No | — | `linkedin`, `github`, `website`, `portfolio`, `scholar`, `x`, `facebook`, `other` (check). | Profile-controlled. |
| `label` | varchar(80) | Yes | null | Optional label. | Profile-controlled. |
| `url` | varchar(500) | No | — | URL. | Profile-controlled; may lead off-platform. |
| `position` | integer | No | `0` | Display order. | Internal/display. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Index:** (`alumni_profile_id`,`position`); check `profile_links_type_check`.

### 5.6 `profile_visibility_settings`

**Purpose:** Per-field visibility overrides for a profile; absence means documented default.  
**Primary key:** `id` (uuid). **FK:** `alumni_profile_id` → `alumni_profiles.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Setting row id. | Internal/system. |
| `alumni_profile_id` | uuid | No | — | Parent profile. | Internal/system. |
| `field_key` | varchar(64) | No | — | Field identifier (application-defined). | Internal/system. |
| `visibility` | varchar(32) | No | — | `public`, `verified_members`, `connections`, `private` (check). | Controls exposure of the referenced field. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraint:** unique (`alumni_profile_id`,`field_key`); check `profile_visibility_settings_visibility_check`.

### 5.7 `saved_members`

**Purpose:** A user’s private shortlist of other users (directory).  
**Primary key:** `id` (uuid). **FKs:** `user_id` → `users.id` (cascade, the saver); `saved_user_id` → `users.id` (cascade, the saved). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Saved row id. | **Private to saver** (not a public social signal by default). |
| `user_id` | bigint | No | — | User who saved. | Private. |
| `saved_user_id` | bigint | No | — | User who was saved. | Private relationship data. |
| `note` | varchar(255) | Yes | null | Optional private note. | **Private**. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`user_id`,`saved_user_id`); index (`saved_user_id`); check prevents self-save.

### 5.8 `connections`

**Purpose:** Connection requests between users (pending/accepted/declined/withdrawn/expired).  
**Primary key:** `id` (uuid). **FKs:** `requester_id`, `addressee_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Connection record id. | Internal/social graph; visibility of “connections” scope is product-defined. |
| `requester_id` | bigint | No | — | User who sent request. | Internal/social. |
| `addressee_id` | bigint | No | — | User who received request. | Internal/social. |
| `status` | varchar(32) | No | `'pending'` | `pending`, `accepted`, `declined`, `withdrawn`, `expired` (check). | Internal/social state. |
| `responded_at` | timestamptz/timestamp | Yes | null | When responded. | Internal/social. |
| `expires_at` | timestamptz/timestamp | Yes | null | Expiry for pending if applicable. | Internal/social. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`requester_id`,`addressee_id`); indexes (`addressee_id`,`status`), (`requester_id`,`status`); no self-connection check.

### 5.9 `user_blocks`

**Purpose:** Unilateral block hiding both parties from each other.  
**Primary key:** `id` (uuid). **FKs:** `blocker_id`, `blocked_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Block record id. | **Highly sensitive** (safety/moderation); restrict access. |
| `blocker_id` | bigint | No | — | User who blocked. | Sensitive. |
| `blocked_id` | bigint | No | — | User who is blocked. | Sensitive. |
| `reason` | varchar(255) | Yes | null | Optional reason (often private). | Sensitive. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`blocker_id`,`blocked_id`); index (`blocked_id`); no self-block.

### 5.10 `posts`

**Purpose:** Feed/community content with visibility, moderation status, and denormalized counters.  
**Primary key:** `id` (uuid). **FKs:** `author_id` → `users.id` (cascade); `community_group_id` → `community_groups.id` (cascade, nullable); `shared_post_id` → `posts.id` (nullable, null on delete); `chapter_id` → `chapters.id` (nullable, null on delete). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Post id. | Visibility governed by `visibility`, group, status, and blocks. |
| `author_id` | bigint | No | — | Author user. | May be shown publicly depending on post visibility. |
| `community_group_id` | uuid | Yes | null | Scoped group if posted into a group. | Internal/scoping. |
| `shared_post_id` | uuid | Yes | null | Original post if this is a share. | Per share rules. |
| `chapter_id` | uuid | Yes | null | Optional chapter scope. | Per scope rules. |
| `post_type` | varchar(32) | No | `'standard'` | `standard`, `share`, `announcement`, `poll` (check). | Content classification. |
| `visibility` | varchar(32) | No | `'members'` | `public`, `members`, `connections`, `group` (check). | Governs audience. |
| `body` | text | Yes | null | Post body (nullable in some types like media-only per product rules). | User-generated content; may be moderated. |
| `link_url` | varchar(500) | Yes | null | Optional link. | User-provided URL. |
| `status` | varchar(32) | No | `'published'` | `draft`, `published`, `hidden`, `removed`, `archived` (check). | Moderation/state. |
| `reaction_count` | integer | No | `0` | Denormalized reaction count (≥ 0). | Derived/cached. |
| `comment_count` | integer | No | `0` | Denormalized comment count (≥ 0). | Derived/cached. |
| `share_count` | integer | No | `0` | Denormalized share count (≥ 0). | Derived/cached. |
| `edited_at` | timestamptz/timestamp | Yes | null | Last edit time. | Display/audit context. |
| `published_at` | timestamptz/timestamp | Yes | null | Publication time. | Display. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** indexes on (`author_id`,`created_at`), (`community_group_id`,`status`,`created_at`), (`status`,`created_at`); checks on type, visibility, status, counters.

### 5.11 `post_media`

**Purpose:** Ordered media attachments for a post.  
**Primary key:** `id` (uuid). **FKs:** `post_id` → `posts.id` (cascade); `media_asset_id` → `media_assets.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Row id. | Follows post visibility. |
| `post_id` | uuid | No | — | Parent post. | Internal. |
| `media_asset_id` | uuid | No | — | Media asset. | Media permissions apply. |
| `position` | integer | No | `0` | Display order (unique per post). | Internal/display. |
| `alt_text` | varchar(255) | Yes | null | Alt text for accessibility. | User-provided; may be public if post public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`post_id`,`position`); index (`media_asset_id`).

### 5.12 `hashtags`

**Purpose:** Normalized hashtag registry with maintained post count.  
**Primary key:** `id` (uuid). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Hashtag id. | Public when used in public posts. |
| `tag` | varchar(80) | No | — | Normalized tag (unique). | Public. |
| `post_count` | integer | No | `0` | Maintained count (≥ 0). | Derived. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Check:** `hashtags_post_count_check`.

### 5.13 `post_hashtags`

**Purpose:** Link between posts and hashtags.  
**Primary key:** `id` (uuid). **FKs:** `post_id` → `posts.id` (cascade); `hashtag_id` → `hashtags.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Link id. | Follows post visibility. |
| `post_id` | uuid | No | — | Post. | Internal. |
| `hashtag_id` | uuid | No | — | Hashtag. | Internal. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`post_id`,`hashtag_id`); index (`hashtag_id`,`post_id`).

### 5.14 `post_mentions`

**Purpose:** Resolved mentions in posts (capped per post by policy).  
**Primary key:** `id` (uuid). **FKs:** `post_id` → `posts.id` (cascade); `mentioned_user_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Mention id. | May notify user; follows post visibility context. |
| `post_id` | uuid | No | — | Post. | Internal. |
| `mentioned_user_id` | bigint | No | — | Mentioned user. | **PII-adjacent** (identity reference); notification/privacy rules apply. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`post_id`,`mentioned_user_id`); index (`mentioned_user_id`).

### 5.15 `comments`

**Purpose:** One-level threaded comments on posts (parent_comment_id for replies).  
**Primary key:** `id` (uuid). **FKs:** `post_id` → `posts.id` (cascade); `author_id` → `users.id` (cascade); `parent_comment_id` → `comments.id` (cascade, nullable). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Comment id. | Follows post/group visibility and moderation. |
| `post_id` | uuid | No | — | Parent post. | Internal. |
| `author_id` | bigint | No | — | Author user. | Shown per visibility rules. |
| `parent_comment_id` | uuid | Yes | null | Parent comment for one-level threading. | Internal/threading. |
| `body` | text | No | — | Comment text. | User content; moderated. |
| `status` | varchar(32) | No | `'published'` | `published`, `hidden`, `removed` (check). | Moderation/state. |
| `reaction_count` | integer | No | `0` | Denormalized reactions. | Derived. |
| `edited_at` | timestamptz/timestamp | Yes | null | Edit time. | Display/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** index (`post_id`,`created_at`), (`author_id`); check `comments_status_check`.

### 5.16 `reactions`

**Purpose:** One replaceable reaction per user per reactable target (post or comment).  
**Primary key:** `id` (uuid). **FK:** `user_id` → `users.id` (cascade). **No FK on `reactable_id`** (polymorphic). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Reaction id. | Internal/social signal. |
| `user_id` | bigint | No | — | Reacting user. | May be aggregated; identity exposure depends on UI. |
| `reactable_type` | varchar(32) | No | — | `post` or `comment` (check). | Polymorphic type. |
| `reactable_id` | uuid | No | — | Target id (no DB FK). | Integrity enforced by service. |
| `reaction_type` | varchar(16) | No | `'like'` | `like`, `celebrate`, `support`, `insightful`, `curious` (check). | Reaction kind. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`user_id`,`reactable_type`,`reactable_id`); index (`reactable_type`,`reactable_id`); checks on type and reactable.

### 5.17 `community_groups`

**Purpose:** Groups (department/batch/chapter/interest/professional) with visibility and join policy.  
**Primary key:** `id` (uuid). **FKs:** `department_id` → `departments.id` (nullable, null on delete); `cohort_id` → `academic_cohorts.id` (nullable, null on delete); `chapter_id` → `chapters.id` (cascade on delete per spec for chapter-owned groups). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Group id. | Public listing depends on visibility/status. |
| `name` | varchar(160) | No | — | Group name. | Public or restricted per visibility. |
| `slug` | varchar(160) | No | — | Unique slug. | Public identifier when exposed. |
| `description` | text | Yes | null | Description. | Per visibility. |
| `group_type` | varchar(32) | No | — | `department`, `batch`, `chapter`, `interest`, `professional` (check). | Classification. |
| `department_id` | uuid | Yes | null | Linked department (if applicable). | Internal/scoping. |
| `cohort_id` | uuid | Yes | null | Linked cohort (if applicable). | Internal/scoping. |
| `chapter_id` | uuid | Yes | null | Linked chapter (required when type is `chapter` by check). | Internal/scoping. |
| `visibility` | varchar(32) | No | `'members'` | `public`, `members`, `private` (check). | Access control. |
| `join_policy` | varchar(32) | No | `'request'` | `open`, `request`, `invite` (check). | Join workflow. |
| `status` | varchar(32) | No | `'active'` | `active`, `suspended`, `archived` (check). | Moderation/state. |
| `cover_asset_id` | varchar | Yes | null | Cover image asset reference (string in spec; treated as media asset id reference by convention). | Media permissions. |
| `member_count` | integer | No | `0` | Denormalized member count. | Derived. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** index (`group_type`,`status`), (`chapter_id`); checks on type, visibility, join policy, status, and chapter ownership rule.

### 5.18 `community_members`

**Purpose:** Group roster with role and ban/leave state.  
**Primary key:** `id` (uuid). **FKs:** `community_group_id` → `community_groups.id` (cascade); `user_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Membership row id. | Internal/group admin context. |
| `community_group_id` | uuid | No | — | Group. | Internal. |
| `user_id` | bigint | No | — | Member user. | Internal; roster visibility depends on group rules. |
| `role` | varchar(32) | No | `'member'` | `member`, `moderator`, `admin` (check). | Group role. |
| `status` | varchar(32) | No | `'active'` | `pending`, `active`, `banned`, `left` (check). | Membership state. |
| `joined_at` | timestamptz/timestamp | Yes | null | Join time. | Internal/group context. |
| `banned_at` | timestamptz/timestamp | Yes | null | Ban time. | Internal/moderation. |
| `ban_reason` | varchar(255) | Yes | null | Ban reason. | **Sensitive** (moderation); limited access. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`community_group_id`,`user_id`); index (`user_id`,`status`); checks on role/status.

### 5.19 `conversations`

**Purpose:** Direct or group conversation container.  
**Primary key:** `id` (uuid). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Conversation id. | Access limited to members. |
| `conversation_type` | varchar(32) | No | `'direct'` | `direct`, `group` (check). | Type. |
| `subject` | varchar(200) | Yes | null | Optional subject (often for group chats). | **Confidential** to participants. |
| `status` | varchar(32) | No | `'active'` | `active`, `archived` (check). | State. |
| `last_message_at` | timestamptz/timestamp | Yes | null | Last message timestamp. | Metadata. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete (thread-level). | Internal. |

**Constraints:** index (`status`,`last_message_at`); checks on type/status.

### 5.20 `conversation_members`

**Purpose:** Participant list; membership is the only authorization to read a conversation.  
**Primary key:** `id` (uuid). **FKs:** `conversation_id` → `conversations.id` (cascade); `user_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Row id. | Internal. |
| `conversation_id` | uuid | No | — | Conversation. | Internal. |
| `user_id` | bigint | No | — | Participant user. | Internal. |
| `role` | varchar(32) | No | `'member'` | Role in conversation (string in spec). | Internal. |
| `status` | varchar(32) | No | `'active'` | `active`, `left`, `removed`, `banned` (check). | Participation state. |
| `last_read_at` | timestamptz/timestamp | Yes | null | Last read time. | Privacy-sensitive metadata (read receipts context) handled per policy. |
| `joined_at` | timestamptz/timestamp | Yes | null | Join time. | Internal. |
| `left_at` | timestamptz/timestamp | Yes | null | Leave/removal time. | Internal. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`conversation_id`,`user_id`); index (`user_id`,`status`); check on status.

### 5.21 `messages`

**Purpose:** Message body with edit/delete tombstones and moderation status.  
**Primary key:** `id` (uuid). **FKs:** `conversation_id` → `conversations.id` (cascade); `sender_id` → `users.id` (restrict). **Soft delete:** no (uses `deleted_at` column per spec? Let us check: in spec: `table.Timestamp("deleted_at").Nullable();` and also `Timestamps()` then check `messages_body_check` mentions status deleted/removed_by_moderator). So `deleted_at` is a regular nullable timestamp column in this table (not `SoftDeletes()` helper in the same way? The spec shows `table.Timestamp("deleted_at").Nullable()` explicitly). Also no `table.SoftDeletes()` call shown—so soft-delete helper not used; `deleted_at` is modeled as a status/time field. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Message id. | **Confidential** to conversation members (and moderators per policy). |
| `conversation_id` | uuid | No | — | Conversation. | Internal. |
| `sender_id` | bigint | No | — | Sender user (restrict). | Confidential to participants. |
| `body` | text | Yes | null | Message text; may be null when deleted/removed per check. | **Confidential** user content. |
| `status` | varchar(32) | No | `'sent'` | `sent`, `edited`, `deleted`, `removed_by_moderator` (check). | Moderation/state. |
| `edited_at` | timestamptz/timestamp | Yes | null | Edit time. | Metadata. |
| `deleted_at` | timestamptz/timestamp | Yes | null | Deletion tombstone time. | Metadata. |
| `removed_reason` | varchar(255) | Yes | null | Moderator removal reason. | **Sensitive** moderation note; limited access. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`conversation_id`,`created_at`), (`sender_id`,`created_at`); checks on status and body presence rules.

### 5.22 `message_attachments`

**Purpose:** Message attachments with scan state.  
**Primary key:** `id` (uuid). **FKs:** `message_id` → `messages.id` (cascade); `media_asset_id` → `media_assets.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Attachment row id. | Confidential to conversation; file access controlled. |
| `message_id` | uuid | No | — | Parent message. | Internal. |
| `media_asset_id` | uuid | No | — | Media asset. | May be quarantined; treat as untrusted until clean. |
| `scan_status` | varchar(32) | No | `'pending'` | `pending`, `clean`, `quarantined` (check). | Security scanning state. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Index:** (`message_id`); check `message_attachments_scan_check`.

### 5.23 `content_reports`

**Purpose:** Moderation queue for posts, comments, profiles, groups, messages, achievements.  
**Primary key:** `id` (uuid). **FKs:** `reporter_id` → `users.id` (cascade); `assigned_to` → `users.id` (nullable, null on delete); `decided_by` → `users.id` (nullable, null on delete). **No FK on `reportable_id`** (polymorphic). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Report id. | **Sensitive** moderation record. |
| `reporter_id` | bigint | No | — | Reporting user. | Sensitive; may be anonymous in UX but stored with identity per policy—handle carefully. |
| `reportable_type` | varchar(32) | No | — | `post`, `comment`, `profile`, `group`, `message`, `achievement` (check). | Target type. |
| `reportable_id` | uuid | No | — | Target id (no DB FK). | Integrity by service. |
| `reason_code` | varchar(40) | No | — | Reason code (check list in spec). | Moderation taxonomy. |
| `details` | text | Yes | null | Reporter details. | Sensitive user report text. |
| `snapshot_hash` | varchar(64) | Yes | null | Hash of captured snapshot. | Integrity/audit. |
| `snapshot_excerpt` | text | Yes | null | Redacted excerpt snapshot. | Sensitive; handle carefully. |
| `status` | varchar(32) | No | `'open'` | `open`, `triaged`, `actioned`, `dismissed`, `escalated` (check). | Workflow state. |
| `assigned_to` | bigint | Yes | null | Assigned moderator/reviewer. | Internal moderation. |
| `decided_by` | bigint | Yes | null | Decider user. | Internal moderation. |
| `decision` | varchar(40) | Yes | null | Decision code/outcome. | Internal moderation. |
| `decision_note` | varchar(500) | Yes | null | Decision note. | Internal; may be sensitive. |
| `decided_at` | timestamptz/timestamp | Yes | null | Decision time. | Internal/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`status`,`created_at`), (`reportable_type`,`reportable_id`), (`reporter_id`); checks on type, status, reason code (per spec tail shown earlier).

### 5.24 `message_reports`

**Purpose:** Message-specific report evidence mirrored into moderation queue.  
**Primary key:** `id` (uuid). **FKs:** `message_id` → `messages.id` (cascade); `reporter_id` → `users.id` (cascade); `content_report_id` → `content_reports.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Report row id. | Sensitive moderation. |
| `message_id` | uuid | No | — | Reported message. | Sensitive. |
| `reporter_id` | bigint | No | — | Reporter user. | Sensitive. |
| `reason_code` | varchar(40) | No | — | Reason code. | Moderation taxonomy. |
| `details` | text | Yes | null | Details. | Sensitive. |
| `status` | varchar(32) | No | `'open'` | Status (per spec usage). | Workflow. |
| `content_report_id` | uuid | Yes | null | Linked queue entry if mirrored. | Internal link. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Indexes:** (`message_id`), (`status`).

## 6. Career (`schema-specification.md` §5)

Companies, recruiter verification, job taxonomy/campaigns/jobs, applications and application events, referrals, and career resources.

### 6.1 `companies`

**Purpose:** Employer record; alumni-owned flag verified by admin context.  
**Primary key:** `id` (uuid). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Company id. | Public catalog when published. |
| `name` | varchar(200) | No | — | Company name. | Public. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `industry` | varchar(120) | Yes | null | Industry. | Public. |
| `website` | varchar(255) | Yes | null | Website URL. | Public. |
| `logo_asset_id` | uuid (per spec note) | Yes | null | Logo media asset (FK to `media_assets`, null on delete). | Public asset when published. |
| `description` | text/varchar per spec (`String("description").Nullable()`) | Yes | null | Description text. | Public when published. |
| `country_code` | varchar(2) | Yes | null | Country code. | Public. |
| `city` | varchar(120) | Yes | null | City. | Public. |
| `is_alumni_owned` | boolean | No | `false` | Alumni-owned flag (admin-verified context). | Public/marketing as displayed. |
| `status` | varchar(32) | No | `'active'` | `active`, `blocked`, `archived` (check). | Controls listing. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** indexes (`status`), (`industry`); check `companies_status_check`.

### 6.2 `recruiter_profiles`

**Purpose:** Verified employer representative scoped to one company.  
**Primary key:** `id` (uuid). **FKs:** `company_id` → `companies.id` (cascade); `user_id` → `users.id` (cascade); `verified_by` → `users.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Recruiter profile id. | Internal/admin. |
| `company_id` | uuid | No | — | Employer company. | Internal/admin. |
| `user_id` | bigint | No | — | User account of recruiter. | **PII/internal**. |
| `work_email` | varchar(191) | No | — | Work email (unique). | **PII (business contact)**; restricted visibility. |
| `job_title` | varchar(160) | Yes | null | Job title. | Internal/admin or limited display. |
| `status` | varchar(32) | No | `'pending'` | `pending`, `verified`, `rejected`, `revoked` (check). | Internal/workflow. |
| `verification_reference` | varchar(255) | Yes | null | External/reference note for verification. | Internal/sensitive process. |
| `verified_by` | bigint | Yes | null | Verifier user. | Internal/audit. |
| `verified_at` | timestamptz/timestamp | Yes | null | Verification time. | Internal/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`company_id`,`user_id`), unique (`work_email`); index (`status`); check `recruiter_profiles_status_check`.

### 6.3 `job_categories`

**Purpose:** Administrable job taxonomy.  
**Primary key:** `id` (uuid). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Category id. | Public taxonomy. |
| `name` | varchar(120) | No | — | Name. | Public. |
| `slug` | varchar(120) | No | — | Unique slug. | Public. |
| `position` | integer | No | `0` | Ordering. | Public display order. |
| `is_active` | boolean | No | `true` | Active flag. | Public filtering. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

### 6.4 `recruitment_campaigns`

**Purpose:** Grouping initiative with a time window inherited by jobs.  
**Primary key:** `id` (uuid). **FK:** `company_id` → `companies.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Campaign id. | Public/internal depending on job visibility. |
| `company_id` | uuid | No | — | Owning company. | Internal/link. |
| `name` | varchar(200) | No | — | Name. | Public when associated jobs public. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `description` | text | Yes | null | Description. | Public when published. |
| `starts_on` | date | No | — | Start date. | Public context. |
| `ends_on` | date | Yes | null | End date (≥ starts_on if set). | Public context. |
| `status` | varchar(32) | No | `'draft'` | `draft`, `active`, `closed`, `archived` (check). | Workflow/state. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`status`,`starts_on`); checks on status and dates.

### 6.5 `jobs`

**Purpose:** Vacancy with moderation, expiry, counters, and employer display rules.  
**Primary key:** `id` (uuid). **FKs:** `company_id` → `companies.id` (nullable, null on delete); `category_id` → `job_categories.id` (restrict); `campaign_id` → `recruitment_campaigns.id` (nullable, null on delete); `posted_by` → `users.id` (restrict); `replaced_by_job_id` → `jobs.id` (nullable, null on delete). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Job id. | Public when published (per status). |
| `company_id` | uuid | Yes | null | Linked company (required if no display name by check). | Public. |
| `category_id` | uuid | No | — | Job category. | Public. |
| `campaign_id` | uuid | Yes | null | Optional campaign. | Public context. |
| `posted_by` | bigint | No | — | User who posted (restrict). | **Internal/admin** identity; not always shown publicly. |
| `title` | varchar(200) | No | — | Job title. | Public. |
| `slug` | varchar(180) | No | — | Unique slug. | Public. |
| `company_display_name` | varchar(200) | Yes | null | Display name if no company row. | Public. |
| `employment_type` | varchar(32) | No | — | `full_time`, `part_time`, `contract`, `internship`, `volunteer` (check). | Public. |
| `work_mode` | varchar(16) | No | — | `onsite`, `remote`, `hybrid` (check). | Public. |
| `location` | varchar(160) | Yes | null | Location text. | Public. |
| `country_code` | varchar(2) | Yes | null | Country code. | Public. |
| `description` | text | No | — | Job description. | Public when published. |
| `requirements` | text | Yes | null | Requirements text. | Public when published. |
| `salary_min` | numeric(18,4) | Yes | null | Minimum salary (optional). | **Confidential/business** if shown; policy-dependent. |
| `salary_max` | numeric(18,4) | Yes | null | Maximum salary (optional, ≥ min if both set). | As above. |
| `currency` | varchar(3) | Yes | null | Currency for salary fields. | As above. |
| `is_internship` | boolean | No | `false` | Internship flag. | Public. |
| `external_apply_url` | varchar(500) | Yes | null | External application URL. | Public when published. |
| `application_deadline` | date | No | — | Deadline. | Public. |
| `status` | varchar(32) | No | `'draft'` | `draft`, `pending_review`, `published`, `rejected`, `closed`, `expired`, `archived` (check). | Moderation/state. |
| `moderation_note` | varchar(500) | Yes | null | Moderator note. | Internal. |
| `view_count` | bigint | No | `0` | View counter. | Analytics (may be public aggregate in some UIs). |
| `application_count` | integer | No | `0` | Application counter. | Internal/limited display. |
| `published_at` | timestamptz/timestamp | Yes | null | Publish time. | Public context. |
| `closed_at` | timestamptz/timestamp | Yes | null | Close time. | Public context. |
| `replaced_by_job_id` | uuid | Yes | null | Replacement job if superseded. | Internal/public redirect context. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** indexes (`status`,`published_at`), (`posted_by`,`status`), (`category_id`,`status`); checks on status, employment/work mode, salary order, and employer presence.

### 6.6 `job_applications`

**Purpose:** One application per applicant per job; stores submitted snapshot fields and consent.  
**Primary key:** `id` (uuid). **FKs:** `job_id` → `jobs.id` (cascade); `applicant_id` → `users.id` (restrict); `resume_asset_id` → `media_assets.id` (nullable, null on delete). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Application id. | **Confidential** between applicant and employer/reviewers per policy. |
| `job_id` | uuid | No | — | Job applied to. | Confidential context. |
| `applicant_id` | bigint | No | — | Applicant user (restrict). | **PII**. |
| `status` | varchar(32) | No | `'submitted'` | `submitted`, `under_review`, `shortlisted`, `interview`, `offered`, `accepted`, `declined`, `rejected`, `withdrawn` (check). | Confidential/workflow. |
| `resume_asset_id` | uuid | Yes | null | Resume media asset. | **Sensitive document**. |
| `cover_letter` | text | Yes | null | Cover letter text. | **Sensitive/PII** content. |
| `expected_salary` | numeric(18,4) | Yes | null | Expected salary. | **Confidential**. |
| `currency` | varchar(3) | Yes | null | Currency. | Confidential. |
| `consent_share` | boolean | No | `false` | Consent to share data with employer (required in non-draft states by check). | Consent record (legal). |
| `rejection_reason_code` | varchar(40) | Yes | null | Required when rejected. | Confidential/internal. |
| `employer_private_note` | text | Yes | null | Private employer note. | **Confidential**. |
| `submitted_at` | timestamptz/timestamp | No | — | Submission time. | Confidential. |
| `decided_at` | timestamptz/timestamp | Yes | null | Decision/final step time. | Confidential. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** unique (`job_id`,`applicant_id`); indexes (`applicant_id`,`status`), (`status`,`submitted_at`); checks on status, rejection reason, consent.

### 6.7 `job_application_events`

**Purpose:** Append-only status history for applications.  
**Primary key:** `id` (uuid). **FKs:** `job_application_id` → `job_applications.id` (cascade); `actor_id` → `users.id` (nullable, null on delete); `notification_id` → `notifications.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Event id. | Confidential/audit. |
| `job_application_id` | uuid | No | — | Application. | Confidential. |
| `actor_id` | bigint | Yes | null | Actor user if any. | Confidential/audit. |
| `actor_type` | varchar(16) | No | `'user'` | Actor type (e.g. user/system). | Confidential/audit. |
| `from_status` | varchar(32) | Yes | null | Previous status. | Confidential/audit. |
| `to_status` | varchar(32) | No | — | New status. | Confidential/audit. |
| `note` | varchar(500) | Yes | null | Optional note. | Confidential. |
| `notification_id` | uuid | Yes | null | Linked notification if sent. | Internal link. |
| `occurred_at` | timestamptz/timestamp | No | — | Event time. | Confidential/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Index:** (`job_application_id`,`occurred_at`).

### 6.8 `referrals`

**Purpose:** Member referral of a named person for a job; referred person must confirm before sharing.  
**Primary key:** `id` (uuid). **FKs:** `job_id` → `jobs.id` (cascade); `referrer_id` → `users.id` (restrict); `referred_user_id` → `users.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Referral id. | Confidential. |
| `job_id` | uuid | No | — | Job. | Confidential. |
| `referrer_id` | bigint | No | — | Referring user. | Confidential. |
| `referred_user_id` | bigint | Yes | null | Referred user if linked. | **PII**. |
| `referred_name` | varchar(200) | No | — | Referred person name. | **PII**. |
| `referred_email` | varchar(191) | No | — | Referred email. | **PII**. |
| `note` | text | Yes | null | Referrer note. | Confidential. |
| `status` | varchar(32) | No | `'pending'` | `pending`, `confirmed`, `declined`, `expired`, `hired` (check). | Confidential/workflow. |
| `confirmed_at` | timestamptz/timestamp | Yes | null | Confirmation time. | Confidential. |
| `expires_at` | timestamptz/timestamp | Yes | null | Expiry time. | Confidential. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`job_id`,`referred_email`); index (`referrer_id`,`status`); check `referrals_status_check`.

### 6.9 `career_resources`

**Purpose:** Editorial career content, public or members-only.  
**Primary key:** `id` (uuid). **FK:** `author_id` → `users.id` (restrict). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Resource id. | Public if audience public and published. |
| `title` | varchar(200) | No | — | Title. | Public/member audience. |
| `slug` | varchar(180) | No | — | Unique slug. | Public URL when accessible. |
| `summary` | text | Yes | null | Summary. | Audience-dependent. |
| `body` | text | No | — | Body content. | Audience-dependent. |
| `audience` | varchar(16) | No | `'public'` | `public`, `members` (check). | Access audience. |
| `status` | varchar(32) | No | `'draft'` | `draft`, `published`, `archived` (check). | Publication state. |
| `author_id` | bigint | No | — | Author user. | Internal/attribution as published. |
| `cover_asset_id` | varchar | Yes | null | Cover media asset reference (string in spec). | Media permissions. |
| `published_at` | timestamptz/timestamp | Yes | null | Publish time. | Audience-dependent. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** index (`status`,`published_at`); checks on audience/status.

## 7. Mentorship (`schema-specification.md` §6)

Mentor/mentee profiles, programmes, requests, matches, sessions, feedback, goals, milestones, and outcomes.

### 7.1 `mentor_profiles`

**Purpose:** Approved mentor profile with capacity, expertise, and type compatibility.  
**Primary key:** `id` (uuid). **FKs:** `user_id` → `users.id` (cascade, unique); `approved_by` → `users.id` (nullable, null on delete). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Mentor profile id. | Internal until approved/published per rules. |
| `user_id` | bigint | No | — | User (unique). | **PII/internal**. |
| `mentorship_type` | varchar(16) | No | `'both'` | `student`, `alumni`, `both` (check). | Program matching. |
| `expertise` | varchar(500) | Yes | null | Expertise summary. | May be shown publicly if approved. |
| `industries` | varchar(255) | Yes | null | Industries tags/text. | May be shown publicly if approved. |
| `languages` | varchar(120) | Yes | null | Languages. | May be shown publicly if approved. |
| `timezone` | varchar(64) | No | `'Asia/Dhaka'` | Timezone. | Scheduling. |
| `max_mentees` | integer | No | `3` | Capacity (1–10). | Internal/planning. |
| `years_experience` | integer | Yes | null | Years of experience. | May be shown if approved. |
| `bio` | text | Yes | null | Bio. | May be shown if approved. |
| `status` | varchar(32) | No | `'pending'` | `pending`, `approved`, `rejected`, `suspended` (check). | Approval state. |
| `approved_by` | bigint | Yes | null | Approver user. | Internal/audit. |
| `approved_at` | timestamptz/timestamp | Yes | null | Approval time. | Internal/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** unique (`user_id`); index (`status`); checks on type/status/capacity.

### 7.2 `mentee_profiles`

**Purpose:** Mentee registration profile.  
**Primary key:** `id` (uuid). **FK:** `user_id` → `users.id` (cascade, unique). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Mentee profile id. | Internal/program context. |
| `user_id` | bigint | No | — | User (unique). | **PII/internal**. |
| `mentee_type` | varchar(16) | No | `'alumni'` | `student`, `alumni`, `both` (check). | Eligibility/type. |
| `goal_category` | varchar(64) | Yes | null | Goal category. | Program context. |
| `goal_summary` | text | Yes | null | Goal summary. | **Sensitive/personal** in context; limited access. |
| `timezone` | varchar(64) | No | `'Asia/Dhaka'` | Timezone. | Scheduling. |
| `status` | varchar(32) | No | `'active'` | `active`, `inactive`, `suspended` (check). | State. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** unique (`user_id`); checks on type/status.

### 7.3 `mentorship_programmes`

**Purpose:** Time-boxed mentorship programme with capacity and type.  
**Primary key:** `id` (uuid). **FK:** `manager_id` → `users.id` (nullable, null on delete). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Programme id. | Public when published/open as per product. |
| `name` | varchar(200) | No | — | Name. | Public context. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `programme_type` | varchar(16) | No | `'mixed'` | `student`, `alumni`, `mixed` (check). | Type. |
| `description` | text | Yes | null | Description. | Public when published. |
| `starts_at` | timestamptz/timestamp | No | — | Start time. | Public context. |
| `ends_at` | timestamptz/timestamp | No | — | End time (> starts_at). | Public context. |
| `max_pairs` | integer | Yes | null | Max pairs if limited (> 0 when set). | Internal/planning (may be public). |
| `status` | varchar(32) | No | `'draft'` | `draft`, `open`, `matching`, `active`, `completed`, `cancelled` (check). | Lifecycle. |
| `manager_id` | bigint | Yes | null | Programme manager user. | Internal/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** index (`status`,`starts_at`); checks on type/status/window/pairs.

### 7.4 `mentorship_requests`

**Purpose:** Mentee request into a programme with review state.  
**Primary key:** `id` (uuid). **FKs:** `programme_id` → `mentorship_programmes.id` (cascade); `mentee_profile_id` → `mentee_profiles.id` (cascade); `preferred_mentor_profile_id` → `mentor_profiles.id` (nullable, null on delete); `reviewed_by` → `users.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Request id. | Internal/program confidential. |
| `programme_id` | uuid | No | — | Programme. | Internal. |
| `mentee_profile_id` | uuid | No | — | Mentee profile. | Internal. |
| `preferred_mentor_profile_id` | uuid | Yes | null | Preferred mentor if any. | Internal. |
| `goal_summary` | text | No | — | Goal summary. | **Sensitive/personal**. |
| `goal_category` | varchar(64) | Yes | null | Goal category. | Internal. |
| `availability` | varchar(255) | Yes | null | Availability text. | Internal/scheduling. |
| `status` | varchar(32) | No | `'submitted'` | `submitted`, `under_review`, `approved`, `rejected`, `matched`, `withdrawn` (check). | Workflow. |
| `reviewed_by` | bigint | Yes | null | Reviewer user. | Internal/audit. |
| `review_note` | varchar(500) | Yes | null | Review note. | Internal; may be sensitive. |
| `reviewed_at` | timestamptz/timestamp | Yes | null | Review time. | Internal/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`programme_id`,`status`), (`mentee_profile_id`); check `mentorship_requests_status_check`; partial unique `mentorship_requests_one_open` on (`programme_id`,`mentee_profile_id`) where status in (`submitted`,`under_review`,`approved`) per spec.

### 7.5 `mentorship_matches`

**Purpose:** Confirmed mentor–mentee pairing with criteria, score, conflict flag, and term.  
**Primary key:** `id` (uuid). **FKs:** `programme_id` → `mentorship_programmes.id` (cascade); `request_id` → `mentorship_requests.id` (restrict, unique); `mentor_profile_id` → `mentor_profiles.id` (restrict); `mentee_profile_id` → `mentee_profiles.id` (restrict); `created_by` → `users.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Match id. | Confidential to pair/admins. |
| `programme_id` | uuid | No | — | Programme. | Internal. |
| `request_id` | uuid | No | — | Source request (unique). | Internal. |
| `mentor_profile_id` | uuid | No | — | Mentor. | Confidential pairing context. |
| `mentee_profile_id` | uuid | No | — | Mentee. | Confidential pairing context. |
| `status` | varchar(32) | No | `'active'` | `active`, `paused`, `completed`, `terminated` (check). | Lifecycle. |
| `match_score` | numeric(6,2) | Yes | null | Computed score if any. | Internal. |
| `match_criteria` | varchar(500) | Yes | null | Criteria summary. | Internal. |
| `override_reason` | varchar(500) | Yes | null | Reason for manual override. | Internal/audit. |
| `conflict_declared` | boolean | No | `false` | Conflict of interest declared. | Internal/compliance. |
| `starts_on` | date | No | — | Match start date. | Confidential. |
| `ends_on` | date | Yes | null | Match end date (≥ starts_on if set). | Confidential. |
| `termination_reason` | varchar(32) | Yes | null | Required when terminated. | Confidential/audit. |
| `created_by` | bigint | Yes | null | Creator user. | Internal/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`programme_id`,`status`), (`mentor_profile_id`,`status`), (`mentee_profile_id`,`status`); checks on status, term, termination reason.

### 7.6 `mentorship_sessions`

**Purpose:** Scheduled session for a match with meeting details and attendance/outcome state.  
**Primary key:** `id` (uuid). **FKs:** `match_id` → `mentorship_matches.id` (cascade); `rescheduled_from_id` → `mentorship_sessions.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Session id. | Confidential to pair. |
| `match_id` | uuid | No | — | Match. | Confidential. |
| `scheduled_at` | timestamptz/timestamp | No | — | Scheduled time (UTC). | Confidential. |
| `duration_minutes` | integer | No | `60` | Duration (15–180). | Confidential. |
| `meeting_url` | varchar(500) | Yes | null | Online meeting URL (required if no location by check). | **Sensitive** (access link). |
| `location` | varchar(255) | Yes | null | Physical location (required if no URL by check). | Confidential. |
| `status` | varchar(32) | No | `'scheduled'` | `scheduled`, `completed`, `cancelled`, `no_show`, `rescheduled` (check). | Lifecycle. |
| `cancelled_reason` | varchar(32) | Yes | null | Cancellation reason code. | Confidential. |
| `mentor_confirmed` | boolean | No | `false` | Mentor confirmation flag. | Confidential. |
| `mentee_confirmed` | boolean | No | `false` | Mentee confirmation flag. | Confidential. |
| `rescheduled_from_id` | uuid | Yes | null | Prior session if rescheduled. | Confidential/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`match_id`,`scheduled_at`), (`status`,`scheduled_at`); checks on status, duration, venue presence.

### 7.7 `mentorship_session_feedback`

**Purpose:** Private feedback from a participant after a session.  
**Primary key:** `id` (uuid). **FKs:** `session_id` → `mentorship_sessions.id` (cascade); `author_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Feedback id. | **Private/confidential** (aggregated reporting rules apply). |
| `session_id` | uuid | No | — | Session. | Confidential. |
| `author_id` | bigint | No | — | Author user (one per session per author). | Confidential. |
| `rating` | integer | No | — | Rating 1–5 (check). | Confidential/aggregated. |
| `comment` | text | Yes | null | Comment text. | **Sensitive** personal feedback. |
| `escalation_requested` | boolean | No | `false` | Whether escalation requested. | Confidential/safety. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`session_id`,`author_id`); check on rating.

### 7.8 `mentorship_goals`

**Purpose:** Pair goals for a match with target dates inside the programme window context.  
**Primary key:** `id` (uuid). **FK:** `match_id` → `mentorship_matches.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Goal id. | Confidential to pair. |
| `match_id` | uuid | No | — | Match. | Confidential. |
| `title` | varchar(200) | No | — | Goal title. | Confidential. |
| `description` | text | Yes | null | Description. | Confidential. |
| `target_date` | date | No | — | Target date. | Confidential. |
| `status` | varchar(32) | No | `'active'` | `active`, `completed`, `missed`, `cancelled` (check). | Lifecycle. |
| `completed_at` | timestamptz/timestamp | Yes | null | Completion time. | Confidential. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`match_id`,`status`); check `mentorship_goals_status_check`.

### 7.9 `mentorship_milestones`

**Purpose:** Milestones under a goal with completion tracking.  
**Primary key:** `id` (uuid). **FKs:** `goal_id` → `mentorship_goals.id` (cascade); `completed_by` → `users.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Milestone id. | Confidential to pair. |
| `goal_id` | uuid | No | — | Parent goal. | Confidential. |
| `title` | varchar(200) | No | — | Title. | Confidential. |
| `status` | varchar(32) | No | `'pending'` | `pending`, `completed`, `missed` (check). | Lifecycle. |
| `completed_at` | timestamptz/timestamp | Yes | null | Completion time. | Confidential. |
| `completed_by` | bigint | Yes | null | User who completed/recorded. | Confidential/audit. |
| `position` | integer | No | `0` | Display order. | Internal. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`goal_id`,`position`); check `mentorship_milestones_status_check`.

### 7.10 `mentorship_outcomes`

**Purpose:** Programme-level outcome recorded per match (single row per match).  
**Primary key:** `id` (uuid). **FKs:** `match_id` → `mentorship_matches.id` (cascade, unique); `recorded_by` → `users.id` (nullable, null on delete). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Outcome id. | Confidential; used for aggregated statistics. |
| `match_id` | uuid | No | — | Match (unique). | Confidential. |
| `goal_met` | boolean | No | `false` | Whether goals met overall. | Confidential/aggregated. |
| `rating` | integer | Yes | null | Overall rating 1–5 if set. | Confidential/aggregated. |
| `summary` | text | Yes | null | Summary text. | Confidential. |
| `next_step` | text | Yes | null | Next step notes. | Confidential. |
| `recorded_by` | bigint | Yes | null | Recorder user. | Confidential/audit. |
| `recorded_at` | timestamptz/timestamp | No | — | Recording time. | Confidential. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraint:** check `mentorship_outcomes_rating_check` (null or 1–5).

---

## 8. Naming, types, and cross-references

### 8.1 Naming and structural conventions (summary)

- **Table names:** snake_case, plural for entity sets (e.g. `user_credentials`, `mentorship_sessions`), matching `schema-specification.md`.
- **Primary keys:** domain tables use `id uuid` (UUIDv7) generated by the application on insert; `users.id` remains `bigint` auto-increment (framework-owned). Foreign keys to users are `user_id bigint`; foreign keys between domain tables are `<entity>_id uuid` (`ForeignUUID`).
- **Timestamps:** `created_at`/`updated_at` via `Timestamps()` where present; `deleted_at` via `SoftDeletes()` only on tables marked soft-deleted in the spec. Some tables include explicit timestamp columns (e.g. `occurred_at`, `submitted_at`) in addition to or instead of the standard pair as defined in the spec.
- **Status/lifecycle fields:** string columns with named application types and database checks/enums in the schema spec (e.g. membership, verification, jobs). Transitions are enforced by application state machines documented in `docs/03-domain/*.md`, not by ad-hoc updates.
- **Indexes:** notable unique and composite indexes are called out in table notes above when they affect meaning (including partial uniques described in `schema-specification.md`). Full index definitions are authoritative in `schema-specification.md`.
- **Money:** `numeric(18,4)` for amounts in this dictionary’s scope unless a table states otherwise (e.g. exchange rates use `numeric(18,8)`, scores/percent-like values use `numeric(6,2)` where specified). Currency is stored alongside amounts where applicable; base reporting currency is BDT per `README.md`.

### 8.2 Type mapping notes (reminder)

This dictionary uses human-readable SQL types aligned with PostgreSQL intent: `uuid`, `bigint`, `varchar(n)`, `text`, `integer`, `boolean`, `date`, `timestamptz`/timestamp (UTC storage), `jsonb`, `numeric(p,s)`. Builder-level names (`table.String`, `table.ForeignUUID`, etc.) are defined in `schema-specification.md`; if any wording here differs, follow `schema-specification.md`.

### 8.3 Cross-references

- **Authoritative schema (DDL intent, builder calls, full constraints/index notes):** [`schema-specification.md`](schema-specification.md)
- **Entity relationships and domain grouping:** [`erd.md`](erd.md)
- **Global conventions (keys, money, time, visibility, API/error/authorization rules):** [`../README.md`](../README.md)
- **Domain behavior and state machines:** [`../03-domain/`](../03-domain/) (identity, academic, membership, community, career, mentorship, etc.)
- **Security, access control, privacy language:** [`../07-security/access-control.md`](../07-security/access-control.md), [`../07-security/privacy-policy-requirements.md`](../07-security/privacy-policy-requirements.md)

### 8.4 Coverage note (important)

This data dictionary covers **every domain table documented in `schema-specification.md` sections 1–17** as read from that file: Identity (12 tables including the `users` extension summary), Academic (8), Membership & verification (11), Community (24), Career (9), Mentorship (10), Events & ticketing (7, plus the shared `media_albums` gallery aggregate specified under CMS), Chapters (4), Finance & ledger (19), Donations (2), Fundraising (4), Scholarships (2), Recognition (8), Governance & elections (18), CMS (13), Notifications (11), and Admin/audit/platform cross-cutting (10). No table listed in `erd.md` for these domains is omitted, and no table or column is invented; framework-owned scaffold tables are not repeated here (see `erd.md` section 14). `contact_inquiries` is included because migration `000026` creates it even though the ERD inventory does not list it yet.

---

## 9. Events and ticketing (`schema-specification.md` §7)

Public event calendar, ticket inventory, registrations and waitlist, attendance,
payment projections, feedback, certificates, and event galleries (galleries
reuse `media_albums`, documented in §17.11). PA-12, supporting PA-23 and PA-25.

### 9.1 `events`

**Purpose:** Public event with lifecycle, registration window, capacity, and optional chapter/department ownership.  
**Primary key:** `id` (uuid). **FKs:** `chapter_id` → `chapters.id` (nullable, set null); `department_id` → `departments.id` (nullable, set null); `created_by` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Event id. | Public identifier. |
| `chapter_id` | uuid | Yes | null | Hosting chapter. | Public when published. |
| `department_id` | uuid | Yes | null | Owning department. | Public when published. |
| `created_by` | bigint | No | — | Creator user. | Internal/audit. |
| `title` | varchar(200) | No | — | Event title. | Public. |
| `slug` | varchar(180) | No | — | Unique URL slug. | Public. |
| `description` | text | Yes | null | Long description. | Public when published. |
| `event_type` | varchar(32) | No | `'meetup'` | reunion, meetup, seminar, workshop, webinar, networking, sports, cultural, agm, other (check). | Public. |
| `format` | varchar(16) | No | `'in_person'` | in_person, online, hybrid (check). | Public. |
| `timezone` | varchar(64) | No | `'Asia/Dhaka'` | Display timezone. | Public. |
| `starts_at` | timestamptz/timestamp | No | — | Start (UTC). | Public. |
| `ends_at` | timestamptz/timestamp | Yes | null | End, if known. | Public. |
| `registration_opens_at` | timestamptz/timestamp | Yes | null | Registration opening. | Public. |
| `registration_closes_at` | timestamptz/timestamp | Yes | null | Registration closing. | Public. |
| `venue` | varchar(255) | Yes | null | Venue name/address. | Public when published. |
| `capacity` | integer | Yes | null | Total seats. | Public. |
| `requires_payment` | boolean | No | `false` | Paid event flag. | Public. |
| `waitlist_enabled` | boolean | No | `false` | Waitlist flag. | Public. |
| `status` | varchar(32) | No | `'draft'` | draft, published, registration_open, registration_closed, completed, cancelled, archived (check). | Lifecycle; draft not public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`status`,`starts_at`), (`chapter_id`,`starts_at`), (`department_id`,`starts_at`); unique `slug`; checks on type, format, status, time window, registration window, capacity. **Implementation note:** current migration uses `type`/`is_online` and lacks several columns (see schema spec).

### 9.2 `event_ticket_types`

**Purpose:** Ticket product for an event with price, inventory counters, and per-registration limit.  
**Primary key:** `id` (uuid). **FK:** `event_id` → `events.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Ticket type id. | Public. |
| `event_id` | uuid | No | — | Event. | Public. |
| `name` | varchar(120) | No | — | Ticket name. | Public. |
| `price_amount` | numeric(18,4) | No | `0` | Price (BDT base unless currency differs). | Public; money. |
| `currency` | varchar(3) | No | `'BDT'` | ISO currency. | Public. |
| `quantity_total` | integer | Yes | null | Total inventory (null = unlimited). | Internal; remaining may be public. |
| `quantity_reserved` | integer | No | `0` | Held for pending payments. | Internal. |
| `quantity_sold` | integer | No | `0` | Sold count. | Internal; remaining may be public. |
| `max_per_registration` | integer | No | `1` | Per-registration limit (1–10). | Public. |
| `is_active` | boolean | No | `true` | On sale flag. | Public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`event_id`,`is_active`); checks on price, counters, capacity (`reserved + sold <= total`), limit.

### 9.3 `event_registrations`

**Purpose:** Registration or waitlist entry for a member or guest, with seats, payment state, and hashed check-in token.  
**Primary key:** `id` (uuid). **FKs:** `event_id` → `events.id` (cascade); `ticket_type_id` → `event_ticket_types.id` (nullable, set null); `user_id` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Registration id. | Owner/admin; booking reference may be public. |
| `event_id` | uuid | No | — | Event. | Owner/admin. |
| `ticket_type_id` | uuid | Yes | null | Ticket type. | Owner/admin. |
| `user_id` | bigint | Yes | null | Registered member (null for guest). | **PII/internal**. |
| `guest_name` | varchar(200) | Yes | null | Guest name. | **PII**; owner/admin only. |
| `guest_email` | varchar(254) | Yes | null | Guest email. | **PII/private**. |
| `seat_count` | integer | No | `1` | Seats (1–10). | Owner/admin. |
| `status` | varchar(32) | No | `'confirmed'` | pending_payment, confirmed, waitlisted, cancelled, checked_in, attended, no_show (check). | Owner/admin. |
| `payment_status` | varchar(32) | No | `'not_required'` | not_required, pending, paid, refunded, failed (check). | Owner/admin. |
| `qr_token_hash` | varchar(64) | Yes | null | Hashed check-in token (unique). | **Sensitive**; never expose raw token. |
| `registered_at` | timestamptz/timestamp | No | — | Registration time. | Owner/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`event_id`,`status`), `user_id`, `ticket_type_id`; unique `qr_token_hash`; checks on status, payment status, attendee presence, seats.

### 9.4 `event_attendance`

**Purpose:** Attendance record for a registration (one check-in per registration).  
**Primary key:** `id` (uuid). **FKs:** `registration_id` → `event_registrations.id` (cascade, unique); `checked_in_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Attendance id. | Internal. |
| `registration_id` | uuid | No | — | Registration (unique). | Internal. |
| `checked_in_at` | timestamptz/timestamp | No | — | Check-in time. | Owner/admin. |
| `checked_in_by` | bigint | Yes | null | Staff user who checked in. | Internal/audit. |
| `method` | varchar(16) | No | `'qr_scan'` | qr_scan, manual, self (check). | Internal. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `registration_id`; check on method.

### 9.5 `event_payments`

**Purpose:** Payment projection for a paid registration, linked to the finance payment records.  
**Primary key:** `id` (uuid). **FKs:** `registration_id` → `event_registrations.id` (cascade); `payment_intent_id` → `payment_intents.id` (restrict); `payment_transaction_id` → `payment_transactions.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Projection id. | Internal. |
| `registration_id` | uuid | No | — | Registration. | Internal. |
| `payment_intent_id` | uuid | No | — | Finance payment intent. | **Confidential**. |
| `payment_transaction_id` | uuid | Yes | null | Settled transaction. | **Confidential**. |
| `amount` | numeric(18,4) | No | — | Amount. | Owner/admin; confidential. |
| `currency` | varchar(3) | No | `'BDT'` | Currency. | Owner/admin. |
| `status` | varchar(32) | No | `'pending'` | pending, succeeded, failed, refunded, cancelled (check). | Owner/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes on each FK; checks on status and non-negative amount.

### 9.6 `event_feedback`

**Purpose:** Post-event feedback, one per registration, private unless published by the author.  
**Primary key:** `id` (uuid). **FKs:** `event_id` → `events.id` (cascade); `registration_id` → `event_registrations.id` (cascade, unique); `user_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Feedback id. | Author/admin. |
| `event_id` | uuid | No | — | Event. | Author/admin. |
| `registration_id` | uuid | No | — | Registration (unique). | Author/admin. |
| `user_id` | bigint | No | — | Author. | Author/admin. |
| `rating` | integer | No | — | Rating 1–5 (check). | Aggregated; comment private by default. |
| `comment` | text | Yes | null | Free-text comment. | **Sensitive/personal**; private unless `is_public`. |
| `is_public` | boolean | No | `false` | Author allows publication. | Public only when true. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `registration_id` and (`event_id`,`user_id`); index (`event_id`,`rating`); check on rating.

### 9.7 `event_certificates`

**Purpose:** Issued participation certificate with public verification code and optional rendered file.  
**Primary key:** `id` (uuid). **FKs:** `registration_id` → `event_registrations.id` (cascade); `media_asset_id` → `media_assets.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Certificate id. | Internal. |
| `registration_id` | uuid | No | — | Registration. | Owner/admin. |
| `certificate_number` | varchar(40) | No | — | Unique certificate number. | Public verifiable. |
| `verification_code` | varchar(64) | No | — | Unique verification code. | Public verifiable. |
| `media_asset_id` | uuid | Yes | null | Rendered PDF asset. | Owner/admin; private storage. |
| `issued_at` | timestamptz/timestamp | No | — | Issue time. | Public verifiable. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `certificate_number`, `verification_code`; index `registration_id`.

---

## 10. Chapters (`schema-specification.md` §8)

Geographic and interest chapters, membership requests, and chapter committees.
PA-13, supporting PA-12, PA-14, and PA-23. A member may belong to more than one
chapter.

### 10.1 `chapters`

**Purpose:** Chapter aggregate root: type, geography, join policy, lifecycle, and merge pointer.  
**Primary key:** `id` (uuid). **FKs:** `merged_into_chapter_id` → `chapters.id` (nullable, set null); `created_by` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Chapter id. | Public. |
| `name` | varchar(160) | No | — | Chapter name. | Public. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `chapter_type` | varchar(16) | No | `'country'` | country, city, interest (check). | Public. |
| `country_code` | varchar(2) | No | — | ISO country. | Public. |
| `city` | varchar(120) | Yes | null | City for city chapters. | Public. |
| `description` | text | Yes | null | Description. | Public when active. |
| `join_policy` | varchar(16) | No | `'request'` | open, request, invite (check). | Public. |
| `status` | varchar(32) | No | `'pending'` | pending, forming, active, suspended, archived, merged (check). | Lifecycle. |
| `merged_into_chapter_id` | uuid | Yes | null | Successor chapter if merged. | Admin/audit. |
| `created_by` | bigint | No | — | Creator user. | Internal/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `slug`; indexes `country_code`, `status`; checks on type, join policy, status, merge consistency.

### 10.2 `chapter_memberships`

**Purpose:** Chapter membership request or active membership, unique per user and chapter.  
**Primary key:** `id` (uuid). **FKs:** `chapter_id` → `chapters.id` (cascade); `user_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Membership id. | Member/admin. |
| `chapter_id` | uuid | No | — | Chapter. | Member/admin. |
| `user_id` | bigint | No | — | Member. | **PII/internal**. |
| `role` | varchar(32) | No | `'member'` | Participation label (member, lead, coordinator, president, secretary, treasurer). | Chapter/admin. |
| `status` | varchar(32) | No | `'pending'` | pending, active, rejected, left, removed (check). | Member/admin. |
| `requested_at` | timestamptz/timestamp | Yes | null | Request time. | Member/admin. |
| `joined_at` | timestamptz/timestamp | Yes | null | Join time. | Member/admin. |
| `removed_reason` | varchar(255) | Yes | null | Removal reason. | Admin/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`chapter_id`,`user_id`); index (`user_id`,`status`); checks on status and joined consistency.

### 10.3 `chapter_committees`

**Purpose:** Term-based chapter committee (executive body).  
**Primary key:** `id` (uuid). **FK:** `chapter_id` → `chapters.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Committee id. | Chapter/admin. |
| `chapter_id` | uuid | No | — | Chapter. | Chapter/admin. |
| `term_start` | date | No | — | Term start. | Chapter/admin. |
| `term_end` | date | Yes | null | Term end. | Chapter/admin. |
| `status` | varchar(32) | No | `'active'` | planned, active, completed, dissolved (check). | Chapter/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`chapter_id`,`term_start`); checks on status and term order.

### 10.4 `chapter_committee_members`

**Purpose:** Position held by a user on a chapter committee, with term dates.  
**Primary key:** `id` (uuid). **FKs:** `chapter_committee_id` → `chapter_committees.id` (cascade); `user_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Appointment id. | Chapter/admin. |
| `chapter_committee_id` | uuid | No | — | Committee. | Chapter/admin. |
| `user_id` | bigint | No | — | Member. | **PII**; leadership may be public. |
| `position` | varchar(64) | No | — | president, vice_president, general_secretary, treasurer, coordinator, member (check). | Public when active. |
| `status` | varchar(32) | No | `'active'` | appointed, active, ended, resigned (check). | Chapter/admin. |
| `starts_on` | date | No | — | Start. | Public when active. |
| `ends_on` | date | Yes | null | End. | Chapter/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`chapter_committee_id`,`user_id`,`position`); index (`user_id`,`status`); checks on position, status, term order.

---

## 11. Finance and ledger (`schema-specification.md` §9)

Chart of accounts, funds, fiscal periods, budgets, the double-entry journal,
financial transactions, expenses, approval policies and approvals,
reconciliations, exchange rates, payment records, and report exports. PA-14,
PA-24, PA-25. Posted journals and lines are immutable.

### 11.1 `chart_of_accounts`

**Purpose:** Account in the general ledger, classified by type and normal balance.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Account id. | Internal. |
| `account_code` | varchar(20) | No | — | Unique account code. | Internal/finance. |
| `name` | varchar(160) | No | — | Account name. | Internal/finance. |
| `account_type` | varchar(32) | No | — | asset, liability, equity, income, expense (check). | Internal/finance. |
| `normal_balance` | varchar(8) | No | `'debit'` | debit or credit (check). | Internal/finance. |
| `currency` | varchar(3) | No | `'BDT'` | Account currency. | Internal/finance. |
| `is_active` | boolean | No | `true` | Accepts new postings. | Internal/finance. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `account_code`; index (`account_type`,`is_active`); checks on type, normal balance, and type/balance consistency.

### 11.2 `financial_funds`

**Purpose:** Fund dimension with donor restriction terms.  
**Primary key:** `id` (uuid). **FK:** `donor_user_id` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Fund id. | Internal/finance. |
| `code` | varchar(32) | No | — | Unique fund code. | Internal/finance. |
| `name` | varchar(160) | No | — | Fund name. | Internal/finance. |
| `fund_type` | varchar(32) | No | `'unrestricted'` | unrestricted, restricted, endowment, scholarship (check). | Internal/finance. |
| `donor_user_id` | bigint | Yes | null | Donor, where identifiable. | **PII**; finance/audit only. |
| `restriction_notes` | text | Yes | null | Restriction terms. | Internal/legal. |
| `restriction_expires_on` | date | Yes | null | Restriction expiry. | Internal/legal. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `code`; indexes `fund_type`, `donor_user_id`; checks on type and restriction notes.

### 11.3 `fiscal_periods`

**Purpose:** Accounting period with journal number sequence.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Period id. | Internal/finance. |
| `name` | varchar(64) | No | — | Period label. | Internal/finance. |
| `starts_on` | date | No | — | Start date. | Internal/finance. |
| `ends_on` | date | No | — | End date (> start). | Internal/finance. |
| `status` | varchar(32) | No | `'open'` | planned, open, closing, closed, locked (check). | Internal/finance. |
| `journal_sequence` | bigint | No | `0` | Last used journal number. | Internal/finance. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`starts_on`,`ends_on`); index `status`; checks on status, window, and non-negative sequence.

### 11.4 `budgets`

**Purpose:** Approved plan for a fiscal period, optionally scoped by department, chapter, or fund.  
**Primary key:** `id` (uuid). **FKs:** `fiscal_period_id` → `fiscal_periods.id` (restrict); `department_id` → `departments.id` (nullable, set null); `chapter_id` → `chapters.id` (nullable, set null); `fund_id` → `financial_funds.id` (restrict); `approved_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Budget id. | Finance/admin. |
| `fiscal_period_id` | uuid | No | — | Period. | Finance/admin. |
| `department_id` | uuid | Yes | null | Department scope. | Finance/admin. |
| `chapter_id` | uuid | Yes | null | Chapter scope. | Finance/admin. |
| `fund_id` | uuid | No | — | Fund. | Finance/admin. |
| `name` | varchar(160) | No | — | Budget name. | Finance/admin. |
| `status` | varchar(32) | No | `'draft'` | draft, submitted, approved, rejected, closed (check). | Finance/admin. |
| `approved_by` | bigint | Yes | null | Approver. | Audit. |
| `total_amount` | numeric(18,4) | No | `0` | Planned total. | **Confidential** business. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`fiscal_period_id`,`status`), `fund_id`, `department_id`, `chapter_id`; checks on status and non-negative total.

### 11.5 `budget_lines`

**Purpose:** Per-account allocation and actuals inside a budget.  
**Primary key:** `id` (uuid). **FKs:** `budget_id` → `budgets.id` (cascade); `account_id` → `chart_of_accounts.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Line id. | Finance/admin. |
| `budget_id` | uuid | No | — | Budget. | Finance/admin. |
| `account_id` | uuid | No | — | Account. | Finance/admin. |
| `planned_amount` | numeric(18,4) | No | `0` | Planned. | **Confidential** business. |
| `actual_amount` | numeric(18,4) | No | `0` | Actual to date. | **Confidential** business. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`budget_id`,`account_id`); index `account_id`; checks on non-negative amounts.

### 11.6 `journal_entries`

**Purpose:** Double-entry journal header with period, totals, posting state, and reversal links.  
**Primary key:** `id` (uuid). **FKs:** `fiscal_period_id` → `fiscal_periods.id` (restrict); `reversal_of_entry_id` → `journal_entries.id` (nullable, restrict); `reversing_entry_id` → `journal_entries.id` (nullable, restrict); `financial_transaction_id` → `financial_transactions.id` (nullable, restrict); `posted_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Journal id. | Finance/audit. |
| `fiscal_period_id` | uuid | No | — | Period. | Finance/audit. |
| `reversal_of_entry_id` | uuid | Yes | null | Original entry reversed by this one. | Audit. |
| `reversing_entry_id` | uuid | Yes | null | Entry that reverses this one. | Audit. |
| `financial_transaction_id` | uuid | Yes | null | Source transaction. | Finance/audit. |
| `entry_number` | varchar(32) | No | — | Unique entry number. | Finance/audit. |
| `entry_date` | date | No | — | Accounting date. | Finance/audit. |
| `description` | text | No | — | Description. | Finance/audit. |
| `total_debit` | numeric(18,4) | No | `0` | Total debit. | **Confidential** business. |
| `total_credit` | numeric(18,4) | No | `0` | Total credit. | **Confidential** business. |
| `currency` | varchar(3) | No | `'BDT'` | Currency. | Finance/audit. |
| `exchange_rate` | numeric(18,8) | No | `1` | Rate to BDT. | Finance/audit. |
| `status` | varchar(32) | No | `'draft'` | draft, submitted, approved, rejected, posted, reversed (check). | Finance/audit. |
| `source_type` | varchar(64) | Yes | null | Originating record type. | Audit. |
| `posted_by` | bigint | Yes | null | Posting user. | Audit. |
| `posted_at` | timestamptz/timestamp | Yes | null | Posting time. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `entry_number`; indexes (`fiscal_period_id`,`entry_date`), `status`, `financial_transaction_id`, `posted_by`; checks on status, balanced posted entries, non-negative totals, positive rate, and no self-reversal.

### 11.7 `journal_entry_lines`

**Purpose:** Debit/credit line tagged by fund, department, and chapter, in transaction and base currency.  
**Primary key:** `id` (uuid). **FKs:** `journal_entry_id` → `journal_entries.id` (cascade); `account_id` → `chart_of_accounts.id` (restrict); `fund_id` → `financial_funds.id` (nullable, restrict); `department_id` → `departments.id` (nullable, set null); `chapter_id` → `chapters.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Line id. | Finance/audit. |
| `journal_entry_id` | uuid | No | — | Journal header. | Finance/audit. |
| `account_id` | uuid | No | — | Account. | Finance/audit. |
| `fund_id` | uuid | Yes | null | Fund dimension. | Finance/audit. |
| `department_id` | uuid | Yes | null | Department dimension. | Finance/audit. |
| `chapter_id` | uuid | Yes | null | Chapter dimension. | Finance/audit. |
| `debit_amount` | numeric(18,4) | No | `0` | Debit. | **Confidential** business. |
| `credit_amount` | numeric(18,4) | No | `0` | Credit. | **Confidential** business. |
| `base_debit_amount` | numeric(18,4) | No | `0` | Debit in BDT. | **Confidential** business. |
| `base_credit_amount` | numeric(18,4) | No | `0` | Credit in BDT. | **Confidential** business. |
| `description` | text | Yes | null | Line memo. | Finance/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes on header, account, fund, department, chapter; checks on non-negative amounts and one-sided lines.

### 11.8 `financial_transactions`

**Purpose:** Business transaction producing a journal entry (and optionally an expense), with maker-checker approval.  
**Primary key:** `id` (uuid). **FKs:** `fund_id` → `financial_funds.id` (restrict); `department_id` → `departments.id` (nullable, set null); `chapter_id` → `chapters.id` (nullable, set null); `created_by` → `users.id` (restrict); `approved_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Transaction id. | Finance/audit. |
| `transaction_number` | varchar(40) | No | — | Unique number. | Finance/audit. |
| `transaction_type` | varchar(32) | No | — | income, expense, transfer, adjustment, refund (check). | Finance/audit. |
| `source_type` | varchar(64) | No | — | Originating record type. | Finance/audit. |
| `source_id` | uuid | No | — | Originating record id (polymorphic, no FK). | Finance/audit. |
| `amount` | numeric(18,4) | No | — | Amount. | **Confidential** business. |
| `currency` | varchar(3) | No | `'BDT'` | Currency. | Finance/audit. |
| `base_amount` | numeric(18,4) | No | — | BDT equivalent. | **Confidential** business. |
| `fund_id` | uuid | No | — | Fund. | Finance/audit. |
| `department_id` | uuid | Yes | null | Department. | Finance/audit. |
| `chapter_id` | uuid | Yes | null | Chapter. | Finance/audit. |
| `status` | varchar(32) | No | `'draft'` | draft, pending_approval, approved, rejected, posted, void (check). | Finance/audit. |
| `created_by` | bigint | No | — | Maker. | Audit. |
| `approved_by` | bigint | Yes | null | Checker. | Audit. |
| `approved_at` | timestamptz/timestamp | Yes | null | Approval time. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `transaction_number`; index (`source_type`,`source_id`), `status`, `fund_id`; checks on type, status, non-negative amounts, and approver presence for approved rows.

### 11.9 `expenses`

**Purpose:** Expense detail attached to a financial transaction: vendor, category, receipt, incurred date.  
**Primary key:** `id` (uuid). **FKs:** `financial_transaction_id` → `financial_transactions.id` (restrict, unique); `receipt_asset_id` → `media_assets.id` (nullable, set null). `vendor_id` has no referenced vendor table in the ERD, so it is a plain UUID. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Expense id. | Finance/audit. |
| `financial_transaction_id` | uuid | No | — | Parent transaction (unique). | Finance/audit. |
| `vendor_id` | uuid | Yes | null | Vendor reference (no FK target yet). | Finance/audit. |
| `vendor_name` | varchar(200) | Yes | null | Vendor display name. | Finance/audit. |
| `category` | varchar(64) | No | — | Expense category. | Finance/audit. |
| `receipt_asset_id` | uuid | Yes | null | Receipt file. | Finance/audit; private storage. |
| `incurred_on` | date | No | — | Expense date. | Finance/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `financial_transaction_id`; indexes `category`, `incurred_on`.

### 11.10 `approval_policies`

**Purpose:** Amount-banded, multi-level approval rule per approvable type and permission.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Policy id. | Admin. |
| `approvable_type` | varchar(64) | No | — | Record type governed. | Admin. |
| `min_amount` | numeric(18,4) | No | `0` | Band lower bound. | Admin. |
| `max_amount` | numeric(18,4) | Yes | null | Band upper bound (null = unbounded). | Admin. |
| `currency` | varchar(3) | No | `'BDT'` | Currency. | Admin. |
| `level` | integer | No | — | Approval level (≥ 1). | Admin. |
| `required_permission` | varchar(64) | No | — | Permission the approver needs. | Admin/security. |
| `is_active` | boolean | No | `true` | Active flag. | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`approvable_type`,`level`,`currency`); checks on amount band and level.

### 11.11 `approvals`

**Purpose:** One approval decision per level for an approvable record (maker-checker trail).  
**Primary key:** `id` (uuid). **FK:** `approver_id` → `users.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Approval id. | Audit. |
| `approvable_type` | varchar(64) | No | — | Record type. | Audit. |
| `approvable_id` | uuid | No | — | Record id (polymorphic, no FK). | Audit. |
| `approval_level` | integer | No | — | Level. | Audit. |
| `approver_id` | bigint | No | — | Approver. | Audit. |
| `status` | varchar(32) | No | `'pending'` | pending, approved, rejected, skipped (check). | Audit. |
| `note` | text | Yes | null | Decision note. | Audit; may be sensitive. |
| `decided_at` | timestamptz/timestamp | Yes | null | Decision time. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`approvable_type`,`approvable_id`,`approval_level`); index (`approver_id`,`status`); checks on status and decision timestamp.

### 11.12 `reconciliations`

**Purpose:** Settlement reconciliation for a provider, date, and currency.  
**Primary key:** `id` (uuid). **FK:** `reconciled_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Reconciliation id. | Finance/admin. |
| `provider` | varchar(32) | No | — | Payment provider. | Finance/admin. |
| `settlement_date` | date | No | — | Settlement date. | Finance/admin. |
| `currency` | varchar(3) | No | `'BDT'` | Currency. | Finance/admin. |
| `provider_total` | numeric(18,4) | No | `0` | Provider-reported total. | **Confidential**. |
| `ledger_total` | numeric(18,4) | No | `0` | Ledger total. | **Confidential**. |
| `status` | varchar(32) | No | `'pending'` | pending, in_progress, matched, discrepancy, closed (check). | Finance/admin. |
| `reconciled_by` | bigint | Yes | null | Operator. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`provider`,`settlement_date`,`currency`); index `status`; checks on status and non-negative totals.

### 11.13 `reconciliation_items`

**Purpose:** Line-level match between a settlement line and a payment transaction.  
**Primary key:** `id` (uuid). **FKs:** `reconciliation_id` → `reconciliations.id` (cascade); `payment_transaction_id` → `payment_transactions.id` (nullable, restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Item id. | Finance/admin. |
| `reconciliation_id` | uuid | No | — | Parent reconciliation. | Finance/admin. |
| `payment_transaction_id` | uuid | Yes | null | Matched transaction. | Finance/admin. |
| `item_type` | varchar(32) | No | — | matched, provider_only, ledger_only, amount_mismatch (check). | Finance/admin. |
| `provider_amount` | numeric(18,4) | No | `0` | Provider amount. | **Confidential**. |
| `ledger_amount` | numeric(18,4) | No | `0` | Ledger amount. | **Confidential**. |
| `resolution` | varchar(32) | Yes | null | pending, accepted, adjusted, ignored (check). | Finance/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`reconciliation_id`,`item_type`), `payment_transaction_id`; checks on type, resolution, and non-negative amounts.

### 11.14 `exchange_rates`

**Purpose:** Effective-dated FX rate used to compute BDT equivalents.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Rate id. | Finance. |
| `base_currency` | varchar(3) | No | — | Base currency. | Finance. |
| `quote_currency` | varchar(3) | No | — | Quote currency. | Finance. |
| `effective_on` | date | No | — | Effective date. | Finance. |
| `rate` | numeric(18,8) | No | — | Rate (> 0). | Finance. |
| `source` | varchar(64) | No | — | Rate source. | Finance. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`base_currency`,`quote_currency`,`effective_on`); checks on positive rate and distinct pair.

### 11.15 `payment_intents`

**Purpose:** Provider-agnostic payment intent for a purpose and source record, with idempotency key and expiry.  
**Primary key:** `id` (uuid). **FK:** `payer_user_id` → `users.id` (nullable, restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Intent id. | Owner/finance. |
| `purpose` | varchar(32) | No | — | membership, event, donation, pledge, scholarship, other (check). | Owner/finance. |
| `source_id` | uuid | No | — | Source record (polymorphic, no FK). | Owner/finance. |
| `payer_user_id` | bigint | Yes | null | Payer. | **PII**; owner/finance. |
| `amount` | numeric(18,4) | No | — | Amount. | **Confidential**; owner/finance. |
| `currency` | varchar(3) | No | `'BDT'` | Currency. | Owner/finance. |
| `provider` | varchar(32) | No | — | Provider. | Finance. |
| `provider_intent_id` | varchar(191) | No | — | Provider id (unique). | **Sensitive**; finance only. |
| `idempotency_key` | varchar(191) | No | — | Idempotency key (unique). | **Sensitive**; finance only. |
| `status` | varchar(32) | No | `'requires_payment'` | requires_payment, processing, succeeded, failed, cancelled, expired (check). | Owner/finance. |
| `expires_at` | timestamptz/timestamp | Yes | null | Expiry. | Finance. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `provider_intent_id`, `idempotency_key`; indexes (`purpose`,`source_id`), `payer_user_id`, `status`; checks on purpose, status, positive amount.

### 11.16 `payment_transactions`

**Purpose:** Settled provider transaction for an intent, with exchange rate and BDT base amount.  
**Primary key:** `id` (uuid). **FK:** `payment_intent_id` → `payment_intents.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Transaction id. | Finance. |
| `payment_intent_id` | uuid | No | — | Intent. | Finance. |
| `provider_transaction_id` | varchar(191) | No | — | Provider id (unique). | **Sensitive**; finance only. |
| `amount` | numeric(18,4) | No | — | Amount. | **Confidential**. |
| `currency` | varchar(3) | No | `'BDT'` | Currency. | Finance. |
| `exchange_rate` | numeric(18,8) | No | `1` | Rate to BDT. | Finance. |
| `base_amount` | numeric(18,4) | No | — | BDT equivalent. | **Confidential**. |
| `status` | varchar(32) | No | `'pending'` | pending, succeeded, failed, refunded, partially_refunded (check). | Finance. |
| `failure_reason` | varchar(255) | Yes | null | Failure detail. | Finance. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `provider_transaction_id`; indexes `payment_intent_id`, `status`; checks on status, non-negative amounts, positive rate.

### 11.17 `payment_refunds`

**Purpose:** Refund against a payment transaction with reason, state, and approver.  
**Primary key:** `id` (uuid). **FKs:** `payment_transaction_id` → `payment_transactions.id` (restrict); `approved_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Refund id. | Finance. |
| `payment_transaction_id` | uuid | No | — | Refunded transaction. | Finance. |
| `amount` | numeric(18,4) | No | — | Refund amount (> 0). | **Confidential**. |
| `currency` | varchar(3) | No | `'BDT'` | Currency. | Finance. |
| `reason` | varchar(32) | No | — | duplicate, fraudulent, requested_by_customer, event_cancelled, other (check). | Finance. |
| `status` | varchar(32) | No | `'pending'` | pending, approved, processed, failed, rejected (check). | Finance. |
| `approved_by` | bigint | Yes | null | Approver. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`payment_transaction_id`,`status`); checks on status, reason, positive amount.

### 11.18 `payment_webhook_events`

**Purpose:** Idempotent record of provider webhook events and processing state.  
**Primary key:** `id` (uuid). **FK:** `payment_transaction_id` → `payment_transactions.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Webhook id. | Finance/ops. |
| `provider` | varchar(32) | No | — | Provider. | Finance/ops. |
| `provider_event_id` | varchar(191) | No | — | Provider event id (unique). | **Sensitive**; ops only. |
| `event_type` | varchar(64) | No | — | Event type. | Finance/ops. |
| `status` | varchar(32) | No | `'received'` | received, processed, ignored, failed (check). | Finance/ops. |
| `payment_transaction_id` | uuid | Yes | null | Related transaction. | Finance/ops. |
| `received_at` | timestamptz/timestamp | No | — | Received time. | Finance/ops. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `provider_event_id`; indexes (`provider`,`event_type`), `status`, `payment_transaction_id`; check on status.

### 11.19 `report_exports`

**Purpose:** Asynchronous financial report export with parameters, stored file, and expiry.  
**Primary key:** `id` (uuid). **FKs:** `requested_by` → `users.id` (cascade); `media_asset_id` → `media_assets.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Export id. | Requester/admin. |
| `requested_by` | bigint | No | — | Requester. | Audit. |
| `report_key` | varchar(100) | No | — | Report identifier. | Requester/admin. |
| `parameters` | jsonb | Yes | null | Report filters. | Requester/admin. |
| `media_asset_id` | uuid | Yes | null | Generated file. | Requester/admin; private storage. |
| `status` | varchar(32) | No | `'queued'` | queued, processing, ready, failed, expired (check). | Requester/admin. |
| `expires_at` | timestamptz/timestamp | Yes | null | File expiry. | Requester/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`requested_by`,`status`), `status`; check on status.

---

## 12. Donations (`schema-specification.md` §10)

Individual gifts, their payment link, and official receipts. PA-15, supporting
PA-16 and PA-25.

### 12.1 `donations`

**Purpose:** A single donation with donor/anonymity, campaign and fund attribution, optional pledge installment, payment intent, and original/BDT amounts.  
**Primary key:** `id` (uuid). **FKs:** `donor_user_id` → `users.id` (nullable, set null); `campaign_id` → `donation_campaigns.id` (nullable, set null); `fund_id` → `financial_funds.id` (nullable, restrict); `pledge_installment_id` → `pledge_installments.id` (nullable, set null); `payment_intent_id` → `payment_intents.id` (restrict, unique). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Donation id. | Donor/admin. |
| `donor_user_id` | bigint | Yes | null | Donor if known. | **PII**; donor/admin; hidden when anonymous. |
| `campaign_id` | uuid | Yes | null | Campaign. | Donor/admin. |
| `fund_id` | uuid | Yes | null | Fund. | Finance. |
| `pledge_installment_id` | uuid | Yes | null | Installment paid. | Donor/admin. |
| `payment_intent_id` | uuid | No | — | Payment intent (unique). | Finance. |
| `amount` | numeric(18,4) | No | — | Original amount (> 0). | **Confidential**; donor/admin. |
| `currency` | varchar(3) | No | `'BDT'` | Original currency. | Donor/admin. |
| `exchange_rate` | numeric(18,8) | No | `1` | Rate to BDT. | Finance. |
| `base_amount` | numeric(18,4) | No | — | BDT equivalent. | **Confidential**; finance. |
| `is_anonymous` | boolean | No | `false` | Hide donor publicly. | Public display rule. |
| `status` | varchar(32) | No | `'pending'` | pending, succeeded, failed, refunded, partially_refunded (check). | Donor/admin. |
| `confirmed_at` | timestamptz/timestamp | Yes | null | Confirmation time. | Donor/admin. |
| `provider` | varchar(32) | Yes | null | Payment provider. | Finance. |
| `provider_reference` | varchar(191) | Yes | null | Provider reference (unique). | **Sensitive**; finance only. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `payment_intent_id`, `provider_reference`; indexes (`campaign_id`,`status`), `donor_user_id`, `fund_id`, `pledge_installment_id`; checks on status, positive amount, positive rate, and confirmation timestamp.

### 12.2 `donation_receipts`

**Purpose:** Official receipt for a confirmed donation with verification code and optional rendered PDF.  
**Primary key:** `id` (uuid). **FKs:** `donation_id` → `donations.id` (restrict); `media_asset_id` → `media_assets.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Receipt id. | Donor/admin. |
| `donation_id` | uuid | No | — | Donation. | Donor/admin. |
| `receipt_number` | varchar(40) | No | — | Unique receipt number. | Donor/admin; verifiable. |
| `verification_code` | varchar(64) | No | — | Unique verification code. | Public verifiable. |
| `media_asset_id` | uuid | Yes | null | Rendered PDF. | Donor/admin; private storage. |
| `status` | varchar(32) | No | `'issued'` | issued, void, reissued (check). | Donor/admin. |
| `issued_at` | timestamptz/timestamp | No | — | Issue time. | Donor/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `receipt_number`, `verification_code`; index (`donation_id`,`status`); check on status.

---

## 13. Fundraising (`schema-specification.md` §11)

Campaigns, campaign goals, and pledges/installments. PA-15, PA-16, supporting
PA-14 and PA-25.

### 13.1 `donation_campaigns`

**Purpose:** Fundraising campaign with target, running total, window, and lifecycle.  
**Primary key:** `id` (uuid). **FKs:** `fund_id` → `financial_funds.id` (nullable, restrict); `created_by` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Campaign id. | Public when active. |
| `title` | varchar(160) | No | — | Title. | Public. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `description` | text | Yes | null | Description. | Public when active. |
| `fund_id` | uuid | Yes | null | Benefiting fund. | Finance. |
| `goal_amount` | numeric(18,4) | No | — | Target. | Public. |
| `raised_amount` | numeric(18,4) | No | `0` | Raised to date. | Public. |
| `currency` | varchar(3) | No | `'BDT'` | Currency. | Public. |
| `starts_at` | timestamptz/timestamp | Yes | null | Start. | Public. |
| `ends_at` | timestamptz/timestamp | Yes | null | End. | Public. |
| `status` | varchar(32) | No | `'draft'` | draft, active, paused, completed, cancelled (check). | Lifecycle. |
| `created_by` | bigint | No | — | Creator. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `slug`; indexes (`status`,`starts_at`), `fund_id`; checks on status, non-negative amounts, window.

### 13.2 `fundraising_goals`

**Purpose:** Milestone target inside a campaign.  
**Primary key:** `id` (uuid). **FK:** `campaign_id` → `donation_campaigns.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Goal id. | Public when campaign active. |
| `campaign_id` | uuid | No | — | Campaign. | Public. |
| `label` | varchar(160) | No | — | Goal label. | Public. |
| `target_amount` | numeric(18,4) | No | — | Target (> 0). | Public. |
| `target_date` | date | Yes | null | Target date. | Public. |
| `status` | varchar(32) | No | `'active'` | active, achieved, missed, cancelled (check). | Public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`campaign_id`,`status`); checks on status and positive target.

### 13.3 `pledges`

**Purpose:** Donor commitment to give a total amount over a number of installments.  
**Primary key:** `id` (uuid). **FKs:** `donor_user_id` → `users.id` (restrict); `campaign_id` → `donation_campaigns.id` (nullable, set null); `fund_id` → `financial_funds.id` (nullable, restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Pledge id. | Donor/admin. |
| `donor_user_id` | bigint | No | — | Donor. | **PII**; donor/admin. |
| `campaign_id` | uuid | Yes | null | Campaign. | Donor/admin. |
| `fund_id` | uuid | Yes | null | Fund. | Finance. |
| `pledged_amount` | numeric(18,4) | No | — | Total pledged (> 0). | **Confidential**. |
| `installment_count` | integer | No | — | Number of installments (≥ 1). | Donor/admin. |
| `frequency` | varchar(32) | No | `'monthly'` | monthly, quarterly, annual, one_off (check). | Donor/admin. |
| `status` | varchar(32) | No | `'active'` | active, completed, cancelled, defaulted (check). | Donor/admin. |
| `next_due_on` | date | Yes | null | Next due date. | Donor/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`donor_user_id`,`status`), `campaign_id`, `next_due_on`; checks on frequency, status, amount, installments.

### 13.4 `pledge_installments`

**Purpose:** Scheduled installment of a pledge, paid by at most one donation.  
**Primary key:** `id` (uuid). **FKs:** `pledge_id` → `pledges.id` (cascade); `donation_id` → `donations.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Installment id. | Donor/admin. |
| `pledge_id` | uuid | No | — | Pledge. | Donor/admin. |
| `sequence` | integer | No | — | Sequence (≥ 1). | Donor/admin. |
| `amount` | numeric(18,4) | No | — | Amount (> 0). | **Confidential**. |
| `due_on` | date | No | — | Due date. | Donor/admin. |
| `status` | varchar(32) | No | `'pending'` | pending, paid, overdue, waived, cancelled (check). | Donor/admin. |
| `donation_id` | uuid | Yes | null | Paying donation. | Donor/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`pledge_id`,`sequence`); indexes (`due_on`,`status`), `donation_id`; checks on status, positive amount, sequence, paid consistency.

---

## 14. Scholarships (`schema-specification.md` §12)

Scholarship programmes funded from the ledger and applications against them.
PA-17, supporting PA-14, PA-03, PA-23.

### 14.1 `scholarship_programmes`

**Purpose:** Scholarship offering with fund, award amount, slots, application window, and lifecycle.  
**Primary key:** `id` (uuid). **FKs:** `fund_id` → `financial_funds.id` (restrict); `created_by` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Programme id. | Public when open. |
| `name` | varchar(160) | No | — | Name. | Public. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `description` | text | Yes | null | Description. | Public. |
| `fund_id` | uuid | No | — | Funding source. | Finance. |
| `award_amount` | numeric(18,4) | No | — | Award per recipient (> 0). | Public when open. |
| `slots` | integer | No | — | Recipient slots (> 0). | Public. |
| `status` | varchar(32) | No | `'draft'` | draft, open, closed, awarded (check). | Lifecycle. |
| `opens_at` | timestamptz/timestamp | Yes | null | Application opening. | Public. |
| `closes_at` | timestamptz/timestamp | Yes | null | Application closing. | Public. |
| `created_by` | bigint | No | — | Creator. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `slug`; indexes (`status`,`closes_at`), `fund_id`; checks on status, amount/slots, window.

### 14.2 `scholarship_applications`

**Purpose:** Application for a programme with academic evidence, decision state, and awarded amount.  
**Primary key:** `id` (uuid). **FKs:** `programme_id` → `scholarship_programmes.id` (cascade); `applicant_id` → `users.id` (cascade); `academic_record_id` → `academic_records.id` (nullable, set null); `decided_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Application id. | Applicant/admin. |
| `programme_id` | uuid | No | — | Programme. | Applicant/admin. |
| `applicant_id` | bigint | No | — | Applicant. | **PII**; applicant/admin. |
| `academic_record_id` | uuid | Yes | null | Verifying academic record. | Applicant/admin. |
| `statement` | text | No | — | Personal statement. | **Sensitive/personal**; applicant/admin. |
| `status` | varchar(32) | No | `'submitted'` | submitted, reviewing, awarded, rejected, withdrawn (check). | Applicant/admin. |
| `awarded_amount` | numeric(18,4) | Yes | null | Awarded amount if any (> 0). | Applicant/admin; confidential. |
| `decided_by` | bigint | Yes | null | Decider. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`programme_id`,`applicant_id`); indexes `status`, `academic_record_id`; checks on status, positive award, and decision completeness.

---

## 15. Recognition (`schema-specification.md` §13)

Achievement categories and achievements, awards and cycles, nominations and
reviews, success stories, and featured profiles. PA-18, supporting PA-01 and
PA-23. CMS/media tables from the same ERD grouping are in §17.

### 15.1 `achievement_categories`

**Purpose:** Administrable category for alumni achievements.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Category id. | Public. |
| `code` | varchar(32) | No | — | Unique code. | Public/admin. |
| `name` | varchar(120) | No | — | Display name. | Public. |
| `is_active` | boolean | No | `true` | Active flag. | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `code`; index `is_active`.

### 15.2 `alumni_achievements`

**Purpose:** Achievement submitted by or for an alumnus, classified, evidenced, and reviewed.  
**Primary key:** `id` (uuid). **FKs:** `user_id` → `users.id` (cascade); `category_id` → `achievement_categories.id` (nullable, restrict); `reviewed_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Achievement id. | Owner/admin; public when approved. |
| `user_id` | bigint | No | — | Achieving alumnus. | **PII**; owner/admin. |
| `category_id` | uuid | Yes | null | Category. | Admin. |
| `title` | varchar(200) | No | — | Title. | Public when approved. |
| `achievement_type` | varchar(64) | No | — | Type label. | Public when approved. |
| `description` | text | Yes | null | Description. | Public when approved. |
| `achieved_on` | date | Yes | null | Achievement date. | Public when approved. |
| `source` | varchar(64) | Yes | null | Source of the claim. | Admin/audit. |
| `evidence_reference` | varchar(255) | Yes | null | Evidence pointer. | Admin/audit; may be sensitive. |
| `status` | varchar(32) | No | `'pending'` | pending, approved, rejected, withdrawn (check). | Workflow. |
| `reviewed_by` | bigint | Yes | null | Reviewer. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`user_id`,`status`), `category_id`, `status`; check on status.

### 15.3 `awards`

**Purpose:** Award definition with category, criteria, and self-nomination rule.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Award id. | Public. |
| `name` | varchar(160) | No | — | Award name. | Public. |
| `category` | varchar(64) | No | — | Category. | Public. |
| `criteria` | text | No | — | Eligibility criteria. | Public. |
| `self_nomination_allowed` | boolean | No | `false` | Self-nomination rule. | Public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index `category`.

### 15.4 `award_cycles`

**Purpose:** One nomination and judging cycle for an award, with slots and announcement.  
**Primary key:** `id` (uuid). **FK:** `award_id` → `awards.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Cycle id. | Public. |
| `award_id` | uuid | No | — | Award. | Public. |
| `name` | varchar(120) | No | — | Cycle name. | Public. |
| `nominations_open_at` | timestamptz/timestamp | No | — | Nominations open. | Public. |
| `nominations_close_at` | timestamptz/timestamp | No | — | Nominations close. | Public. |
| `recipient_slots` | integer | No | `1` | Number of recipients (> 0). | Public. |
| `status` | varchar(32) | No | `'planned'` | planned, nominations, review, announced, closed (check). | Lifecycle. |
| `winners_announced_at` | timestamptz/timestamp | Yes | null | Announcement time. | Public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`award_id`,`status`); checks on status, window, slots.

### 15.5 `award_nominations`

**Purpose:** Nomination of an alumnus for an award cycle with statement, score, and posthumous flag.  
**Primary key:** `id` (uuid). **FKs:** `cycle_id` → `award_cycles.id` (cascade); `nominee_user_id` → `users.id` (restrict); `nominator_user_id` → `users.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Nomination id. | Admin; nominee may see status. |
| `cycle_id` | uuid | No | — | Award cycle. | Admin. |
| `nominee_user_id` | bigint | No | — | Nominee. | **PII**; admin. |
| `nominator_user_id` | bigint | No | — | Nominator. | **PII**; admin. |
| `statement` | text | No | — | Nomination statement. | Admin; may be sensitive. |
| `status` | varchar(32) | No | `'submitted'` | submitted, under_review, shortlisted, awarded, rejected, withdrawn (check). | Workflow. |
| `total_score` | numeric(6,2) | No | `0` | Aggregated score. | Admin. |
| `is_posthumous` | boolean | No | `false` | Posthumous nomination. | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`cycle_id`,`nominee_user_id`); indexes (`cycle_id`,`status`), `nominee_user_id`; checks on status and non-negative score.

### 15.6 `nomination_reviews`

**Purpose:** Independent reviewer scoring of a nomination with conflict declaration.  
**Primary key:** `id` (uuid). **FKs:** `nomination_id` → `award_nominations.id` (cascade); `reviewer_id` → `users.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Review id. | Admin. |
| `nomination_id` | uuid | No | — | Nomination. | Admin. |
| `reviewer_id` | bigint | No | — | Reviewer. | Admin/audit. |
| `criterion_scores` | jsonb | No | — | Per-criterion scores. | Admin. |
| `total_score` | numeric(6,2) | No | — | Total score. | Admin. |
| `recommendation` | varchar(32) | No | — | award, shortlist, reject, abstain (check). | Admin. |
| `conflict_declared` | boolean | No | `false` | Conflict declared. | Compliance. |
| `note` | text | Yes | null | Reviewer note. | Admin; may be sensitive. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`nomination_id`,`reviewer_id`); index `reviewer_id`; checks on recommendation and non-negative score.

### 15.7 `success_stories`

**Purpose:** Consented success story linked one-to-one to a published article.  
**Primary key:** `id` (uuid). **FKs:** `subject_user_id` → `users.id` (restrict); `article_id` → `cms_articles.id` (restrict, unique). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Story id. | Public when published. |
| `subject_user_id` | bigint | No | — | Subject alumnus. | **PII**; consent required. |
| `article_id` | uuid | No | — | Published article (unique). | Public. |
| `title` | varchar(200) | No | — | Title. | Public. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `summary` | text | No | — | Summary. | Public. |
| `consent_confirmed` | boolean | No | `false` | Consent confirmed. | Compliance. |
| `consent_confirmed_at` | timestamptz/timestamp | Yes | null | Consent time. | Compliance. |
| `consent_reference` | varchar(255) | Yes | null | Consent record reference. | Compliance. |
| `status` | varchar(32) | No | `'draft'` | draft, review, published, archived, withdrawn (check). | Lifecycle. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `article_id`, `slug`; index `status`; checks on status, consent timestamp, publish consent.

### 15.8 `featured_profiles`

**Purpose:** Time-boxed, consented placement of a member on a public surface.  
**Primary key:** `id` (uuid). **FK:** `user_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Feature id. | Public. |
| `user_id` | bigint | No | — | Featured member. | **PII**; consent required. |
| `placement` | varchar(64) | No | — | Placement key. | Public. |
| `position` | integer | No | `0` | Order (≥ 0). | Public. |
| `starts_at` | timestamptz/timestamp | No | — | Start. | Public. |
| `ends_at` | timestamptz/timestamp | Yes | null | End. | Public. |
| `consent_confirmed` | boolean | No | `false` | Consent confirmed (must be true). | Compliance. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`placement`,`position`), `user_id`; checks on window, position, consent.

---

## 16. Governance and elections (`schema-specification.md` §14)

Committees and positions, elections and integrity artefacts, meetings, minutes,
resolutions, complaints, and disciplinary records. PA-19, PA-24, supporting
PA-22 and PA-02. Ballots are anonymous; receipts attest a vote without
revealing it. Audit log tables grouped with governance in `erd.md` are in §19.

### 16.1 `association_committees`

**Purpose:** Term-based association committee, optionally succeeding a previous one.  
**Primary key:** `id` (uuid). **FK:** `previous_committee_id` → `association_committees.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Committee id. | Public. |
| `name` | varchar(160) | No | — | Name. | Public. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `committee_type` | varchar(32) | No | — | executive, standing, advisory, electoral, audit, disciplinary (check). | Public. |
| `description` | text | Yes | null | Description. | Public. |
| `previous_committee_id` | uuid | Yes | null | Predecessor. | Admin/audit. |
| `term_start` | date | Yes | null | Term start. | Public. |
| `term_end` | date | Yes | null | Term end. | Public. |
| `status` | varchar(32) | No | `'planned'` | planned, active, dissolved (check). | Public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `slug`; index (`committee_type`,`status`); checks on type, status, term order, no self-succession.

### 16.2 `committee_positions`

**Purpose:** Named, seat-counted position on a committee, elected or appointed.  
**Primary key:** `id` (uuid). **FK:** `committee_id` → `association_committees.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Position id. | Public. |
| `committee_id` | uuid | No | — | Committee. | Public. |
| `title` | varchar(120) | No | — | Position title. | Public. |
| `seats` | integer | No | `1` | Seats (> 0). | Public. |
| `is_elected` | boolean | No | `false` | Elected vs appointed. | Public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`committee_id`,`title`); check seats > 0.

### 16.3 `committee_members`

**Purpose:** User serving in a committee position for a term.  
**Primary key:** `id` (uuid). **FKs:** `committee_id` → `association_committees.id` (cascade); `position_id` → `committee_positions.id` (cascade); `user_id` → `users.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Appointment id. | Public for committee roles. |
| `committee_id` | uuid | No | — | Committee. | Public. |
| `position_id` | uuid | No | — | Position. | Public. |
| `user_id` | bigint | No | — | Member. | **PII**; public when serving in a public role. |
| `starts_on` | date | No | — | Start. | Public. |
| `ends_on` | date | Yes | null | End. | Public. |
| `status` | varchar(32) | No | `'active'` | appointed, active, ended, resigned, removed (check). | Lifecycle. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`committee_id`,`status`); indexes `user_id`, `position_id`; checks on status and term order.

### 16.4 `elections`

**Purpose:** Election with nomination, voting, snapshot, and eligibility rules.  
**Primary key:** `id` (uuid). **FK:** `created_by` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Election id. | Public. |
| `title` | varchar(160) | No | — | Title. | Public. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `election_type` | varchar(32) | No | — | Election type. | Public. |
| `description` | text | Yes | null | Description. | Public. |
| `nominations_open_at` | timestamptz/timestamp | Yes | null | Nominations open. | Public. |
| `nominations_close_at` | timestamptz/timestamp | Yes | null | Nominations close. | Public. |
| `voting_opens_at` | timestamptz/timestamp | Yes | null | Voting opens. | Public. |
| `voting_closes_at` | timestamptz/timestamp | Yes | null | Voting closes. | Public. |
| `snapshot_at` | timestamptz/timestamp | Yes | null | Voter-roll snapshot time (≤ voting opens). | Admin/audit. |
| `eligibility_rules` | jsonb | Yes | null | Rule definition. | Admin. |
| `status` | varchar(32) | No | `'draft'` | draft, nominations, voting, tallied, published, cancelled (check). | Lifecycle. |
| `created_by` | bigint | No | — | Creator. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `slug`; index (`status`,`voting_opens_at`); checks on status, both windows, snapshot ordering.

### 16.5 `election_positions`

**Purpose:** Contested position within an election with seat count.  
**Primary key:** `id` (uuid). **FK:** `election_id` → `elections.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Position id. | Public. |
| `election_id` | uuid | No | — | Election. | Public. |
| `title` | varchar(120) | No | — | Title. | Public. |
| `seats` | integer | No | `1` | Seats (> 0). | Public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`election_id`,`title`); check seats > 0.

### 16.6 `election_candidates`

**Purpose:** Candidate standing for one election position, with statement and eligibility outcome.  
**Primary key:** `id` (uuid). **FKs:** `election_id` → `elections.id` (cascade); `position_id` → `election_positions.id` (cascade); `user_id` → `users.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Candidate id. | Public. |
| `election_id` | uuid | No | — | Election. | Public. |
| `position_id` | uuid | No | — | Position. | Public. |
| `user_id` | bigint | No | — | Candidate. | **PII**; public as candidate. |
| `statement` | text | No | — | Candidate statement. | Public. |
| `status` | varchar(32) | No | `'nominated'` | nominated, approved, disqualified, withdrawn (check). | Public/audit. |
| `disqualification_reason` | text | Yes | null | Reason if disqualified. | Admin/audit; may be sensitive. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`election_id`,`position_id`,`user_id`); index `user_id`; checks on status and disqualification reason.

### 16.7 `election_eligibility_snapshots`

**Purpose:** Immutable, versioned eligibility decision per user at snapshot time (voter roll).  
**Primary key:** `id` (uuid). **FKs:** `election_id` → `elections.id` (cascade); `user_id` → `users.id` (restrict); `membership_id` → `memberships.id` (nullable, restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Snapshot row id. | Admin/audit. |
| `election_id` | uuid | No | — | Election. | Admin/audit. |
| `version` | integer | No | — | Snapshot version (≥ 1). | Admin/audit. |
| `user_id` | bigint | No | — | Voter. | **PII**; admin/audit. |
| `membership_id` | uuid | Yes | null | Membership relied on. | Admin/audit. |
| `is_eligible` | boolean | No | — | Eligibility decision. | Admin/audit. |
| `reason` | varchar(255) | Yes | null | Reason (required when ineligible). | Admin/audit. |
| `taken_at` | timestamptz/timestamp | No | — | Snapshot time. | Admin/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`election_id`,`version`,`user_id`); indexes (`election_id`,`is_eligible`), `user_id`; checks on version and reason.

### 16.8 `ballots`

**Purpose:** Anonymous submitted ballot; the hash allows tally verification without identifying the voter.  
**Primary key:** `id` (uuid). **FK:** `election_id` → `elections.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Ballot id. | **Secret**; tally officers only. |
| `election_id` | uuid | No | — | Election. | Tally officers. |
| `ballot_hash` | varchar(64) | No | — | Unique content hash. | Tally/audit. |
| `submitted_at` | timestamptz/timestamp | No | — | Submission time. | Tally/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `ballot_hash`; index (`election_id`,`submitted_at`).

### 16.9 `ballot_receipts`

**Purpose:** Voter-facing receipt proving a ballot was accepted without exposing its contents.  
**Primary key:** `id` (uuid). **FKs:** `election_id` → `elections.id` (restrict); `voter_user_id` → `users.id` (restrict); `ballot_id` → `ballots.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Receipt id. | Voter/audit. |
| `election_id` | uuid | No | — | Election. | Voter/audit. |
| `voter_user_id` | bigint | No | — | Voter (one per election). | **PII**; voter/audit. |
| `ballot_id` | uuid | No | — | Attested ballot. | **Sensitive linkage**; restricted. |
| `receipt_code` | varchar(64) | No | — | Unique receipt code. | Voter. |
| `status` | varchar(32) | No | `'issued'` | issued, submitted, verified, void (check). | Voter/audit. |
| `submitted_at` | timestamptz/timestamp | Yes | null | Submission time. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`election_id`,`voter_user_id`), `receipt_code`; index `voter_user_id`; check on status.

### 16.10 `ballot_selections`

**Purpose:** Ranked selection on a ballot; no voter link.  
**Primary key:** `id` (uuid). **FKs:** `ballot_id` → `ballots.id` (cascade); `election_position_id` → `election_positions.id` (restrict); `candidate_id` → `election_candidates.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Selection id. | **Secret**. |
| `ballot_id` | uuid | No | — | Ballot. | Secret. |
| `election_position_id` | uuid | No | — | Position. | Secret. |
| `candidate_id` | uuid | No | — | Candidate. | Secret. |
| `preference_rank` | integer | No | — | Rank (≥ 1). | Secret. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`ballot_id`,`election_position_id`,`preference_rank`), (`ballot_id`,`candidate_id`); index `candidate_id`; check rank ≥ 1.

### 16.11 `election_results`

**Purpose:** Published count per position and candidate with winner/runoff flags and verification.  
**Primary key:** `id` (uuid). **FKs:** `election_id` → `elections.id` (restrict); `position_id` → `election_positions.id` (restrict); `candidate_id` → `election_candidates.id` (restrict); `verified_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Result id. | Public when published. |
| `election_id` | uuid | No | — | Election. | Public. |
| `position_id` | uuid | No | — | Position. | Public. |
| `candidate_id` | uuid | No | — | Candidate. | Public. |
| `vote_count` | integer | No | `0` | Votes (≥ 0). | Public when published. |
| `is_winner` | boolean | No | `false` | Winner flag. | Public when published. |
| `is_runoff` | boolean | No | `false` | Runoff flag. | Public when published. |
| `verified_by` | bigint | Yes | null | Verifier. | Audit. |
| `published_at` | timestamptz/timestamp | Yes | null | Publication time. | Public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`election_id`,`position_id`,`candidate_id`); checks on non-negative votes and verifier presence before publication.

### 16.12 `meeting_records`

**Purpose:** Meeting of a governance body with time, place, chair, and lifecycle.  
**Primary key:** `id` (uuid). **FKs:** `chair_id` → `users.id` (nullable, set null); `created_by` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Meeting id. | Members/admin. |
| `meeting_type` | varchar(32) | No | — | agm, executive, committee, emergency (check). | Members/admin. |
| `title` | varchar(200) | No | — | Title. | Members/admin. |
| `scheduled_at` | timestamptz/timestamp | No | — | Scheduled time. | Members/admin. |
| `location` | varchar(255) | Yes | null | Place or link. | Members/admin. |
| `status` | varchar(32) | No | `'scheduled'` | scheduled, completed, cancelled (check). | Members/admin. |
| `chair_id` | bigint | Yes | null | Chair. | Members/admin. |
| `created_by` | bigint | No | — | Creator. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes `scheduled_at`, `status`; checks on type and status.

### 16.13 `meeting_attendees`

**Purpose:** Attendance outcome per invited user.  
**Primary key:** `id` (uuid). **FKs:** `meeting_id` → `meeting_records.id` (cascade); `user_id` → `users.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Attendee id. | Members/admin. |
| `meeting_id` | uuid | No | — | Meeting. | Members/admin. |
| `user_id` | bigint | No | — | User. | **PII**; members/admin. |
| `attendance` | varchar(32) | No | `'invited'` | invited, present, absent, excused, late, proxy (check). | Members/admin. |
| `recorded_at` | timestamptz/timestamp | Yes | null | Recorded time. | Members/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`meeting_id`,`user_id`); index `user_id`; check on attendance.

### 16.14 `meeting_minutes`

**Purpose:** Approved and published minutes for a meeting (one per meeting).  
**Primary key:** `id` (uuid). **FKs:** `meeting_id` → `meeting_records.id` (cascade, unique); `approved_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Minutes id. | Members/admin. |
| `meeting_id` | uuid | No | — | Meeting (unique). | Members/admin. |
| `body` | text | No | — | Minutes body. | Members/admin; may be confidential. |
| `status` | varchar(32) | No | `'draft'` | draft, approved, published (check). | Members/admin. |
| `approved_by` | bigint | Yes | null | Approver. | Audit. |
| `published_at` | timestamptz/timestamp | Yes | null | Publication time. | Members/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `meeting_id`; check on status and publication timestamp.

### 16.15 `resolutions`

**Purpose:** Formal resolution with number, mover/seconder, vote counts, status, and effective date.  
**Primary key:** `id` (uuid). **FKs:** `meeting_id` → `meeting_records.id` (nullable, set null); `mover_id` → `users.id` (restrict); `seconder_id` → `users.id` (restrict); `created_by` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Resolution id. | Members/admin. |
| `meeting_id` | uuid | Yes | null | Meeting if adopted in one. | Members/admin. |
| `resolution_number` | varchar(32) | No | — | Unique number. | Members/admin. |
| `title` | varchar(200) | No | — | Title. | Members/admin. |
| `body` | text | No | — | Resolution text. | Members/admin. |
| `mover_id` | bigint | No | — | Mover. | Members/admin. |
| `seconder_id` | bigint | No | — | Seconder. | Members/admin. |
| `votes_for` | integer | No | `0` | Votes for (≥ 0). | Members/admin. |
| `votes_against` | integer | No | `0` | Votes against (≥ 0). | Members/admin. |
| `abstentions` | integer | No | `0` | Abstentions (≥ 0). | Members/admin. |
| `status` | varchar(32) | No | `'proposed'` | proposed, passed, rejected, withdrawn (check). | Members/admin. |
| `effective_on` | date | Yes | null | Effective date. | Members/admin. |
| `created_by` | bigint | No | — | Creator. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `resolution_number`; indexes `meeting_id`, `status`; checks on status, non-negative counts, effective date when passed.

### 16.16 `complaints`

**Purpose:** Complaint or concern intake, optionally anonymous, with assignment and resolution.  
**Primary key:** `id` (uuid). **FKs:** `complainant_id` → `users.id` (nullable, set null); `assigned_to` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Complaint id. | Complainant/admin. |
| `complainant_id` | bigint | Yes | null | Complainant (null when anonymous). | **PII**; restricted. |
| `category` | varchar(64) | No | — | Category. | Admin. |
| `subject` | varchar(200) | No | — | Subject. | Admin; may be sensitive. |
| `body` | text | No | — | Complaint text. | **Sensitive/confidential**. |
| `is_anonymous` | boolean | No | `false` | Anonymous flag. | Admin. |
| `status` | varchar(32) | No | `'open'` | open, investigating, resolved, dismissed (check). | Admin. |
| `resolution` | text | Yes | null | Resolution. | Admin/confidential. |
| `assigned_to` | bigint | Yes | null | Handler. | Admin/audit. |
| `resolved_at` | timestamptz/timestamp | Yes | null | Resolution time. | Admin/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes `status`, (`assigned_to`,`status`); checks on status, complainant presence, resolution timestamp.

### 16.17 `disciplinary_cases`

**Purpose:** Case opened from a complaint against a member with charges, decision, and timestamp.  
**Primary key:** `id` (uuid). **FKs:** `complaint_id` → `complaints.id` (nullable, set null); `subject_user_id` → `users.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Case id. | Admin/subject (limited). |
| `complaint_id` | uuid | Yes | null | Source complaint. | Admin. |
| `subject_user_id` | bigint | No | — | Accused member. | **PII**; admin/subject. |
| `charges` | text | No | — | Charges. | Admin/subject. |
| `status` | varchar(32) | No | `'open'` | open, investigating, hearing, decided, dismissed, appealed (check). | Admin. |
| `decision` | text | Yes | null | Decision. | Admin/subject when decided. |
| `decided_at` | timestamptz/timestamp | Yes | null | Decision time. | Admin/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`subject_user_id`,`status`), `status`; check on status and decision completeness.

### 16.18 `disciplinary_actions`

**Purpose:** Sanction imposed by a decided case with term and imposer.  
**Primary key:** `id` (uuid). **FKs:** `case_id` → `disciplinary_cases.id` (cascade); `imposed_by` → `users.id` (restrict). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Action id. | Admin/subject. |
| `case_id` | uuid | No | — | Case. | Admin/subject. |
| `action_type` | varchar(32) | No | — | warning, suspension, expulsion, restriction, community_service (check). | Admin/subject. |
| `description` | text | No | — | Description. | Admin/subject. |
| `starts_on` | date | No | — | Start. | Admin/subject. |
| `ends_on` | date | Yes | null | End. | Admin/subject. |
| `imposed_by` | bigint | No | — | Imposer. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index `case_id`; checks on type and term order.

---

## 17. CMS (`schema-specification.md` §15)

Public pages, articles and categories, menus, homepage sections, redirects,
revision history, and the media library (including the shared `media_albums`
aggregate used by event galleries). PA-01, supporting PA-18 and PA-21.

### 17.1 `cms_pages`

**Purpose:** Static public page with publish window, SEO metadata, and approval.  
**Primary key:** `id` (uuid). **FKs:** `author_id` → `users.id` (restrict); `approved_by` → `users.id` (nullable, set null). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Page id. | Public when published. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `title` | varchar(200) | No | — | Title. | Public. |
| `page_type` | varchar(32) | No | `'standard'` | Page template type. | Admin. |
| `body` | text | No | — | Rendered body. | Public when published. |
| `status` | varchar(32) | No | `'draft'` | draft, review, scheduled, published, archived (check). | Lifecycle. |
| `author_id` | bigint | No | — | Author. | Audit. |
| `approved_by` | bigint | Yes | null | Approver. | Audit. |
| `publish_at` | timestamptz/timestamp | Yes | null | Publish time. | Admin. |
| `unpublish_at` | timestamptz/timestamp | Yes | null | Unpublish time. | Admin. |
| `meta_title` | varchar(200) | Yes | null | SEO title. | Public. |
| `meta_description` | text | Yes | null | SEO description. | Public. |
| `canonical_url` | varchar(500) | Yes | null | Canonical URL. | Public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** unique `slug`; indexes (`status`,`publish_at`), `author_id`; checks on status and publish window.

### 17.2 `cms_articles`

**Purpose:** News or article content with type, excerpt, publish window, Open Graph image, and view counter.  
**Primary key:** `id` (uuid). **FKs:** `author_id` → `users.id` (restrict); `approved_by` → `users.id` (nullable, set null); `og_image_asset_id` → `media_assets.id` (nullable, set null). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Article id. | Public when published. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `title` | varchar(200) | No | — | Title. | Public. |
| `article_type` | varchar(32) | No | `'news'` | Article type. | Public. |
| `excerpt` | text | Yes | null | Short excerpt. | Public. |
| `body` | text | No | — | Body. | Public when published. |
| `status` | varchar(32) | No | `'draft'` | draft, review, scheduled, published, archived (check). | Lifecycle. |
| `author_id` | bigint | No | — | Author. | Audit. |
| `approved_by` | bigint | Yes | null | Approver. | Audit. |
| `published_at` | timestamptz/timestamp | Yes | null | First publication. | Public. |
| `publish_at` | timestamptz/timestamp | Yes | null | Scheduled publication. | Admin. |
| `og_image_asset_id` | uuid | Yes | null | Social image. | Public. |
| `view_count` | bigint | No | `0` | View counter (≥ 0). | Internal analytics. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** unique `slug`; indexes (`status`,`publish_at`), (`article_type`,`published_at`), `author_id`; check on status and non-negative view count.

### 17.3 `cms_article_categories`

**Purpose:** Category taxonomy for articles.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Category id. | Public. |
| `name` | varchar(120) | No | — | Name. | Public. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `slug`.

### 17.4 `cms_menus`

**Purpose:** Named navigation menu keyed by display location.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Menu id. | Public/admin. |
| `location` | varchar(32) | No | — | Unique location key. | Admin. |
| `name` | varchar(120) | No | — | Display name. | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `location`.

### 17.5 `cms_menu_items`

**Purpose:** Ordered, optionally nested menu entry pointing at internal content or an external URL.  
**Primary key:** `id` (uuid). **FKs:** `menu_id` → `cms_menus.id` (cascade); `parent_item_id` → `cms_menu_items.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Item id. | Public/admin. |
| `menu_id` | uuid | No | — | Menu. | Admin. |
| `parent_item_id` | uuid | Yes | null | Parent item. | Admin. |
| `label` | varchar(120) | No | — | Label. | Public. |
| `link_type` | varchar(32) | No | `'external'` | page, article, event, album, external, none (check). | Admin. |
| `target_id` | uuid | Yes | null | Internal target (polymorphic, no FK). | Admin. |
| `url` | varchar(500) | Yes | null | External URL. | Public. |
| `position` | integer | No | `0` | Order (≥ 0). | Public. |
| `visibility` | varchar(16) | No | `'public'` | public, members, admin (check). | Access rule. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`menu_id`,`position`), `parent_item_id`; checks on link type, target presence, visibility, position, no self-parent.

### 17.6 `cms_homepage_sections`

**Purpose:** Ordered, configurable homepage section rendered from CMS data.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Section id. | Public/admin. |
| `section_type` | varchar(64) | No | — | Section renderer key. | Public/admin. |
| `title` | varchar(200) | Yes | null | Optional heading. | Public. |
| `position` | integer | No | `0` | Order (≥ 0). | Public. |
| `config` | jsonb | No | — | Renderer configuration. | Admin. |
| `is_active` | boolean | No | `true` | Active flag. | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index `position`; check position ≥ 0.

### 17.7 `cms_redirects`

**Purpose:** Managed HTTP redirect for moved content.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Redirect id. | Admin. |
| `from_path` | varchar(500) | No | — | Unique source path. | Admin/public behavior. |
| `to_path` | varchar(500) | No | — | Destination path. | Admin/public behavior. |
| `status_code` | integer | No | `301` | 301, 302, 307, 308 (check). | Admin. |
| `is_active` | boolean | No | `true` | Active flag. | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `from_path`; checks on status code and no self-redirect.

### 17.8 `content_revisions`

**Purpose:** Immutable version history for any revisable content with review state.  
**Primary key:** `id` (uuid). **FKs:** `author_id` → `users.id` (restrict); `reviewed_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Revision id. | Admin/audit. |
| `revisable_type` | varchar(64) | No | — | Content type. | Admin/audit. |
| `revisable_id` | uuid | No | — | Content id (polymorphic, no FK). | Admin/audit. |
| `version` | integer | No | — | Version (≥ 1). | Admin/audit. |
| `content` | jsonb | No | — | Snapshot payload. | Admin/audit. |
| `status` | varchar(32) | No | `'draft'` | draft, pending_review, approved, rejected, published (check). | Admin/audit. |
| `author_id` | bigint | No | — | Author. | Audit. |
| `reviewed_by` | bigint | Yes | null | Reviewer. | Audit. |
| `review_note` | text | Yes | null | Review note. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`revisable_type`,`revisable_id`,`version`); indexes `status`, `author_id`; checks on version and status.

### 17.9 `media_folders`

**Purpose:** Nested folder for the media library.  
**Primary key:** `id` (uuid). **FK:** `parent_folder_id` → `media_folders.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Folder id. | Admin. |
| `name` | varchar(120) | No | — | Folder name. | Admin. |
| `parent_folder_id` | uuid | Yes | null | Parent folder. | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index `parent_folder_id`; check no self-parent.

### 17.10 `media_assets`

**Purpose:** Stored file with disk, path, checksum, visibility, processing status, and derivatives.  
**Primary key:** `id` (uuid). **FKs:** `folder_id` → `media_folders.id` (nullable, set null); `uploaded_by` → `users.id` (restrict). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Asset id. | Admin/content. |
| `folder_id` | uuid | Yes | null | Folder. | Admin. |
| `disk` | varchar(32) | No | `'local'` | Storage disk. | Admin. |
| `path` | varchar(500) | No | — | Unique storage path. | Admin; not public. |
| `original_name` | varchar(255) | No | — | Original filename. | Admin. |
| `mime_type` | varchar(100) | No | — | MIME type. | Admin. |
| `size_bytes` | bigint | No | — | Size (≥ 0). | Admin. |
| `checksum` | varchar(64) | Yes | null | Content checksum. | Admin/audit. |
| `visibility` | varchar(16) | No | `'private'` | public, members, private (check). | Access rule. |
| `status` | varchar(32) | No | `'ready'` | processing, ready, failed, quarantined (check). | Admin. |
| `derivatives` | jsonb | Yes | null | Generated variants. | Admin. |
| `uploaded_by` | bigint | No | — | Uploader. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** unique `path`; indexes `folder_id`, (`visibility`,`status`), `uploaded_by`; checks on visibility, status, non-negative size.

### 17.11 `media_albums`

**Purpose:** Gallery album for an owning entity (event, chapter, …) or standalone album; event galleries are `owner_type = 'event'`.  
**Primary key:** `id` (uuid). **FKs:** none (`owner_type` + `owner_id` is polymorphic). **Soft delete:** yes. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Album id. | Public when published. |
| `owner_type` | varchar(64) | No | — | Owner type discriminator. | Admin. |
| `owner_id` | uuid | No | — | Owner id (no FK). | Admin. |
| `title` | varchar(200) | No | — | Title. | Public. |
| `slug` | varchar(160) | No | — | Unique slug. | Public. |
| `visibility` | varchar(16) | No | `'public'` | public, members, private (check). | Access rule. |
| `status` | varchar(32) | No | `'draft'` | draft, published, archived (check). | Lifecycle. |
| `published_at` | timestamptz/timestamp | Yes | null | Publication time. | Public. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |
| `deleted_at` | timestamp | Yes | null | Soft delete. | Internal. |

**Constraints:** unique `slug`; indexes (`owner_type`,`owner_id`), (`status`,`published_at`); checks on visibility and status.

### 17.12 `media_album_items`

**Purpose:** Ordered image in an album with caption, credit, capture date, and consent flag.  
**Primary key:** `id` (uuid). **FKs:** `album_id` → `media_albums.id` (cascade); `media_asset_id` → `media_assets.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Item id. | Public when album published. |
| `album_id` | uuid | No | — | Album. | Public when published. |
| `media_asset_id` | uuid | No | — | Asset. | Public when published. |
| `caption` | varchar(500) | Yes | null | Caption/alt text. | Public. |
| `credit` | varchar(200) | Yes | null | Photographer credit. | Public. |
| `taken_on` | date | Yes | null | Capture date. | Public. |
| `position` | integer | No | `0` | Order (≥ 0). | Public. |
| `consent_confirmed` | boolean | No | `false` | Consent flag. | Compliance. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`album_id`,`media_asset_id`); index (`album_id`,`position`), `media_asset_id`; check position ≥ 0.

### 17.13 `media_usages`

**Purpose:** Reference from a media asset to the content record that uses it.  
**Primary key:** `id` (uuid). **FK:** `media_asset_id` → `media_assets.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Usage id. | Admin. |
| `media_asset_id` | uuid | No | — | Asset. | Admin. |
| `usable_type` | varchar(64) | No | — | Content type. | Admin. |
| `usable_id` | uuid | No | — | Content id (polymorphic, no FK). | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`media_asset_id`,`usable_type`,`usable_id`); index (`usable_type`,`usable_id`).

---

## 18. Notifications (`schema-specification.md` §16)

Templates, in-app notifications and deliveries, preferences, announcements,
newsletters, subscriptions, and email suppressions. PA-21, supporting PA-01 and
PA-12. Delivery is asynchronous through the outbox; no provider credential is
stored in these tables.

### 18.1 `notification_templates`

**Purpose:** Versioned, localised template per notification key and channel.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Template id. | Admin. |
| `notification_key` | varchar(100) | No | — | Event key. | Admin. |
| `channel` | varchar(32) | No | — | email, in_app, sms, push (check). | Admin. |
| `locale` | varchar(8) | No | `'en'` | Locale. | Admin. |
| `version` | integer | No | `1` | Version (≥ 1). | Admin. |
| `subject` | varchar(255) | No | — | Subject line. | Admin. |
| `body_md` | text | No | — | Markdown body. | Admin. |
| `variables` | jsonb | Yes | null | Declared variables. | Admin. |
| `status` | varchar(32) | No | `'active'` | active, inactive (check). | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`notification_key`,`channel`,`locale`,`version`); index (`notification_key`,`status`); checks on channel, status, version.

### 18.2 `notifications`

**Purpose:** In-app notification for a user with dedupe key and read state.  
**Primary key:** `id` (uuid). **FK:** `user_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** explicit `created_at` only (append-only).

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Notification id. | Recipient/admin. |
| `user_id` | bigint | No | — | Recipient. | **PII**; recipient/admin. |
| `notification_key` | varchar(100) | No | — | Event key. | Recipient. |
| `category` | varchar(64) | No | — | Category. | Recipient. |
| `title` | varchar(200) | No | — | Title. | Recipient. |
| `body` | text | Yes | null | Body. | Recipient. |
| `url` | varchar(500) | Yes | null | Deep link. | Recipient. |
| `payload` | jsonb | Yes | null | Render payload. | Recipient. |
| `dedupe_key` | varchar(191) | Yes | null | Dedupe key. | Internal. |
| `read_at` | timestamptz/timestamp | Yes | null | Read time. | Recipient. |
| `created_at` | timestamptz/timestamp | No | now | Created at. | Internal. |

**Constraints:** index (`user_id`,`read_at`), `category`, `dedupe_key`.

### 18.3 `notification_deliveries`

**Purpose:** One delivery attempt per notification and channel with provider message id and error code.  
**Primary key:** `id` (uuid). **FK:** `notification_id` → `notifications.id` (cascade). **Soft delete:** no. **Timestamps:** explicit `created_at` only.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Delivery id. | Ops/admin. |
| `notification_id` | uuid | No | — | Notification. | Ops/admin. |
| `channel` | varchar(32) | No | — | Channel. | Ops/admin. |
| `provider` | varchar(32) | Yes | null | Provider. | Ops/admin. |
| `status` | varchar(32) | No | `'queued'` | queued, sent, failed, bounced, suppressed (check). | Ops/admin. |
| `attempts` | integer | No | `0` | Attempt count (≥ 0). | Ops/admin. |
| `provider_message_id` | varchar(191) | Yes | null | Provider id. | Ops/admin; sensitive. |
| `error_code` | varchar(64) | Yes | null | Failure code. | Ops/admin. |
| `sent_at` | timestamptz/timestamp | Yes | null | Sent time. | Ops/admin. |
| `created_at` | timestamptz/timestamp | No | now | Created at. | Internal. |

**Constraints:** index (`notification_id`,`channel`), `status`; checks on status and non-negative attempts.

### 18.4 `notification_preferences`

**Purpose:** Per-user opt-in/out by category and channel, with quiet hours and digest frequency.  
**Primary key:** `id` (uuid). **FK:** `user_id` → `users.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Preference id. | Owner. |
| `user_id` | bigint | No | — | User. | **PII**; owner/admin. |
| `category` | varchar(64) | No | — | Category. | Owner. |
| `channel` | varchar(32) | No | — | Channel. | Owner. |
| `enabled` | boolean | No | `true` | Opt-in. | Owner. |
| `quiet_hours_start` | varchar(5) | Yes | null | HH:MM start. | Owner. |
| `quiet_hours_end` | varchar(5) | Yes | null | HH:MM end. | Owner. |
| `digest_frequency` | varchar(16) | No | `'immediate'` | immediate, daily, weekly, off (check). | Owner. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`user_id`,`category`,`channel`); checks on digest frequency and quiet-hours pair.

### 18.5 `announcements`

**Purpose:** Targeted announcement with priority, audience filters, publish/expiry window, pin flag, and recipient count.  
**Primary key:** `id` (uuid). **FK:** `created_by` → `users.id` (cascade). `content_id` is a polymorphic content pointer with no named target table in the ERD, so no FK. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Announcement id. | Audience/admin. |
| `content_id` | uuid | Yes | null | Backing CMS content. | Admin. |
| `title` | varchar(200) | No | — | Title. | Audience. |
| `body` | text | No | — | Body. | Audience. |
| `priority` | varchar(16) | No | `'normal'` | low, normal, high, urgent (check). | Audience. |
| `audience_type` | varchar(32) | No | `'all'` | all, members, department, chapter, role, custom (check). | Admin. |
| `audience_filters` | jsonb | Yes | null | Filter payload. | Admin. |
| `status` | varchar(32) | No | `'draft'` | draft, scheduled, published, archived (check). | Admin. |
| `publish_at` | timestamptz/timestamp | Yes | null | Publish time. | Admin. |
| `expires_at` | timestamptz/timestamp | Yes | null | Expiry. | Admin. |
| `pinned` | boolean | No | `false` | Pinned flag. | Audience. |
| `created_by` | bigint | No | — | Creator. | Audit. |
| `recipient_count` | bigint | No | `0` | Recipients (≥ 0). | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`status`,`publish_at`), `pinned`; checks on priority, audience type, status, window, non-negative recipients.

### 18.6 `announcement_audiences`

**Purpose:** Explicit audience rows for an announcement (department, chapter, role, group, custom).  
**Primary key:** `id` (uuid). **FK:** `announcement_id` → `announcements.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Audience row id. | Admin. |
| `announcement_id` | uuid | No | — | Announcement. | Admin. |
| `audience_type` | varchar(32) | No | — | department, chapter, role, group, custom (check). | Admin. |
| `reference_id` | uuid | Yes | null | Referenced entity id. | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes `announcement_id`, (`audience_type`,`reference_id`); checks on type and reference presence.

### 18.7 `newsletters`

**Purpose:** Newsletter product with sender identity, cadence, and lifecycle.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Newsletter id. | Admin. |
| `name` | varchar(160) | No | — | Unique name. | Admin/public. |
| `from_email` | varchar(254) | No | — | Sender address. | Admin. |
| `cadence` | varchar(32) | No | `'monthly'` | weekly, monthly, quarterly, occasional (check). | Admin. |
| `status` | varchar(32) | No | `'active'` | active, paused, archived (check). | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `name`; checks on cadence and status.

### 18.8 `newsletter_issues`

**Purpose:** One prepared or sent issue of a newsletter with author, approver, send time, and recipient count.  
**Primary key:** `id` (uuid). **FKs:** `newsletter_id` → `newsletters.id` (cascade); `author_id` → `users.id` (restrict); `approved_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Issue id. | Admin. |
| `newsletter_id` | uuid | No | — | Newsletter. | Admin. |
| `title` | varchar(200) | No | — | Internal title. | Admin. |
| `subject` | varchar(255) | No | — | Email subject. | Admin. |
| `scheduled_for` | timestamptz/timestamp | Yes | null | Scheduled send. | Admin. |
| `status` | varchar(32) | No | `'draft'` | draft, review, scheduled, sent, cancelled (check). | Admin. |
| `author_id` | bigint | No | — | Author. | Audit. |
| `approved_by` | bigint | Yes | null | Approver. | Audit. |
| `sent_at` | timestamptz/timestamp | Yes | null | Send time. | Admin. |
| `recipient_count` | bigint | No | `0` | Recipients (≥ 0). | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`newsletter_id`,`status`); checks on status, non-negative recipients, sent timestamp.

### 18.9 `newsletter_issue_items`

**Purpose:** Ordered content item inside a newsletter issue.  
**Primary key:** `id` (uuid). **FK:** `issue_id` → `newsletter_issues.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Item id. | Admin. |
| `issue_id` | uuid | No | — | Issue. | Admin. |
| `item_type` | varchar(32) | No | — | article, event, story, custom (check). | Admin. |
| `reference_id` | uuid | Yes | null | Referenced content. | Admin. |
| `headline` | varchar(255) | No | — | Headline. | Admin. |
| `position` | integer | No | `0` | Order (≥ 0). | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index (`issue_id`,`position`); checks on type and position.

### 18.10 `newsletter_subscriptions`

**Purpose:** Subscription of a member or email address to a newsletter with double opt-in and unsubscribe state.  
**Primary key:** `id` (uuid). **FKs:** `newsletter_id` → `newsletters.id` (cascade); `user_id` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Subscription id. | Owner/admin. |
| `newsletter_id` | uuid | No | — | Newsletter. | Owner/admin. |
| `user_id` | bigint | Yes | null | Member if any. | **PII**; owner/admin. |
| `email` | varchar(254) | No | — | Subscriber email. | **PII**; owner/admin. |
| `confirmation_token_hash` | varchar(64) | Yes | null | Hashed opt-in token. | **Sensitive**; internal. |
| `confirmed_at` | timestamptz/timestamp | Yes | null | Confirmation time. | Owner/admin. |
| `unsubscribed_at` | timestamptz/timestamp | Yes | null | Unsubscribe time. | Owner/admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`newsletter_id`,`email`); index `user_id`; check non-empty email.

### 18.11 `email_suppressions`

**Purpose:** Addresses that must not receive email, with reason and source; checked before every delivery.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** explicit `created_at` only.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Suppression id. | Ops. |
| `email` | varchar(254) | No | — | Original address. | **PII**; ops. |
| `normalised_email` | varchar(254) | No | — | Normalised address (unique). | **PII**; ops. |
| `reason` | varchar(32) | No | — | hard_bounce, complaint, unsubscribe, manual (check). | Ops. |
| `source` | varchar(32) | No | — | provider, user, admin, system (check). | Ops. |
| `created_at` | timestamptz/timestamp | No | now | Created at. | Ops. |

**Constraints:** unique `normalised_email`; checks on reason and source.

---

## 19. Admin, audit, and platform cross-cutting (`schema-specification.md` §17)

RBAC, system settings, outbox, idempotency, the audit log and seals, and
contact inquiries. PA-22, PA-24, PA-02, supporting NFR-06 and NFR-14. The audit
tables are grouped under Governance in `erd.md` but are cross-cutting and are
specified here.

### 19.1 `roles`

**Purpose:** Seeded role with a stable code, display name, and MFA requirement.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Role id. | Admin. |
| `code` | varchar(64) | No | — | Unique code. | Admin. |
| `name` | varchar(120) | No | — | Display name. | Admin. |
| `description` | text | Yes | null | Description. | Admin. |
| `is_system` | boolean | No | `false` | System role flag. | Admin. |
| `requires_mfa` | boolean | No | `false` | MFA required. | Admin/security. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `code`; check non-empty code.

### 19.2 `permissions`

**Purpose:** Named permission string, grouped for administration UI.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Permission id. | Admin. |
| `code` | varchar(100) | No | — | Unique code (e.g. `finance.post`). | Admin. |
| `group` | varchar(50) | No | — | Grouping. | Admin. |
| `description` | text | Yes | null | Description. | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `code`; index `group`.

### 19.3 `role_permissions`

**Purpose:** Grant of one permission to one role.  
**Primary key:** `id` (uuid). **FKs:** `role_id` → `roles.id` (cascade); `permission_id` → `permissions.id` (cascade). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Grant id. | Admin. |
| `role_id` | uuid | No | — | Role. | Admin. |
| `permission_id` | uuid | No | — | Permission. | Admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique (`role_id`,`permission_id`); index `permission_id`.

### 19.4 `role_assignments`

**Purpose:** Scoped grant of a role to a user with validity window, revocation, and grantor.  
**Primary key:** `id` (uuid). **FKs:** `user_id` → `users.id` (cascade); `role_id` → `roles.id` (cascade); `granted_by` → `users.id` (nullable, set null). `scope_id` is polymorphic (department or chapter) and has no single FK. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Assignment id. | Admin. |
| `user_id` | bigint | No | — | User. | **PII**; admin. |
| `role_id` | uuid | No | — | Role. | Admin. |
| `scope_type` | varchar(32) | No | `'global'` | global, department, chapter (check). | Admin. |
| `scope_id` | uuid | Yes | null | Scoped entity (required when not global). | Admin. |
| `granted_at` | timestamptz/timestamp | No | now | Grant time. | Admin/audit. |
| `expires_at` | timestamptz/timestamp | Yes | null | Expiry. | Admin/audit. |
| `revoked_at` | timestamptz/timestamp | Yes | null | Revocation. | Admin/audit. |
| `granted_by` | bigint | Yes | null | Grantor. | Admin/audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** indexes (`user_id`,`role_id`), (`scope_type`,`scope_id`); checks on scope type, scope presence, window; partial unique `role_assignments_user_role_scope_unique` on (`user_id`,`role_id`,`scope_type`,`scope_id`) where not revoked, `NULLS NOT DISTINCT`.

### 19.5 `system_settings`

**Purpose:** Key/value platform configuration with a typed value and last editor.  
**Primary key:** `id` (uuid). **FK:** `updated_by` → `users.id` (nullable, set null). **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Setting id. | Admin. |
| `key` | varchar(160) | No | — | Unique key. | Admin. |
| `value` | jsonb | No | — | Stored value. | Admin; may hold sensitive config (never secrets). |
| `value_type` | varchar(32) | No | `'json'` | string, integer, boolean, json (check). | Admin. |
| `updated_by` | bigint | Yes | null | Last editor. | Audit. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `key`; check on value type.

### 19.6 `outbox_events`

**Purpose:** Transactional outbox record for reliable asynchronous side effects.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Outbox id. | Ops. |
| `event_type` | varchar(100) | No | — | Event type. | Ops. |
| `aggregate_type` | varchar(100) | No | — | Aggregate type. | Ops. |
| `aggregate_id` | uuid | No | — | Aggregate id (polymorphic). | Ops. |
| `payload` | jsonb | No | — | Event payload. | Ops; may contain PII snapshots. |
| `dedupe_key` | varchar(191) | No | — | Unique dedupe key. | Ops. |
| `status` | varchar(32) | No | `'pending'` | pending, processing, processed, failed (check). | Ops. |
| `attempts` | integer | No | `0` | Attempts (≥ 0). | Ops. |
| `available_at` | timestamptz/timestamp | No | — | Next attempt time. | Ops. |
| `processed_at` | timestamptz/timestamp | Yes | null | Processed time. | Ops. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `dedupe_key`; indexes (`status`,`available_at`), (`aggregate_type`,`aggregate_id`); checks on status and non-negative attempts.

### 19.7 `idempotency_keys`

**Purpose:** Stored idempotency key with request hash and cached response for critical operations.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Record id. | Internal. |
| `key` | varchar(191) | No | — | Unique client key. | **Sensitive**; internal. |
| `scope` | varchar(64) | No | — | Operation scope. | Internal. |
| `request_hash` | varchar(64) | No | — | Request fingerprint. | Internal. |
| `response_status` | integer | Yes | null | Cached status. | Internal. |
| `response_body` | jsonb | Yes | null | Cached response. | Internal; may contain PII. |
| `expires_at` | timestamptz/timestamp | No | — | Expiry. | Internal. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** unique `key`; index `expires_at`; check expiry after creation.

### 19.8 `audit_logs`

**Purpose:** Append-only, hash-chained record of privileged actions with actor, target, snapshots, request id, and chain hashes.  
**Primary key:** `id` (uuid). **FK:** `actor_id` → `users.id` (nullable, set null). `auditable_type` + `auditable_id` is polymorphic with no FK. **Soft delete:** no. **Timestamps:** explicit `occurred_at` only.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Audit id. | Auditor/admin. |
| `actor_id` | bigint | Yes | null | Acting user (null for system). | Audit. |
| `action` | varchar(100) | No | — | Action code. | Audit. |
| `auditable_type` | varchar(100) | No | — | Target type. | Audit. |
| `auditable_id` | uuid | Yes | null | Target id. | Audit. |
| `before_values` | jsonb | Yes | null | Before snapshot. | Audit; may contain PII. |
| `after_values` | jsonb | Yes | null | After snapshot. | Audit; may contain PII. |
| `request_id` | varchar(64) | Yes | null | Request correlation id. | Audit. |
| `hash_previous` | varchar(64) | Yes | null | Previous chain hash. | Audit. |
| `hash_current` | varchar(64) | No | — | This record hash. | Audit. |
| `occurred_at` | timestamptz/timestamp | No | now | Event time. | Audit. |

**Constraints:** indexes (`auditable_type`,`auditable_id`), (`actor_id`,`occurred_at`), `request_id`.

### 19.9 `audit_log_seals`

**Purpose:** Periodic seal over a contiguous audit range (first/last row, count, digest) for tamper evidence.  
**Primary key:** `id` (uuid). **FKs:** `first_log_id` → `audit_logs.id` (restrict); `last_log_id` → `audit_logs.id` (restrict). **Soft delete:** no. **Timestamps:** explicit `created_at` only.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Seal id. | Auditor/admin. |
| `seal_date` | date | No | — | Seal date. | Auditor/admin. |
| `first_log_id` | uuid | No | — | First covered log. | Auditor/admin. |
| `last_log_id` | uuid | No | — | Last covered log. | Auditor/admin. |
| `record_count` | bigint | No | — | Covered rows (> 0). | Auditor/admin. |
| `digest` | varchar(128) | No | — | Chain digest. | Auditor/admin. |
| `created_at` | timestamptz/timestamp | No | now | Created at. | Auditor/admin. |

**Constraints:** index `seal_date`; checks on positive count and non-empty digest.

### 19.10 `contact_inquiries`

**Purpose:** Public contact-form submission with sender details, message, processing status, and source IP.  
**Primary key:** `id` (uuid). **FKs:** none. **Soft delete:** no. **Timestamps:** yes.

| Column | SQL type | Null? | Default | Meaning | Visibility / sensitivity notes |
| --- | --- | --- | --- | --- | --- |
| `id` | uuid | No | — | Inquiry id. | Admin. |
| `name` | varchar(120) | No | — | Sender name. | **PII**; admin. |
| `email` | varchar(254) | No | — | Sender email. | **PII**; admin. |
| `subject` | varchar(200) | No | — | Subject. | Admin. |
| `message` | text | No | — | Message. | Admin; may be sensitive. |
| `status` | varchar(16) | No | `'new'` | new, read, closed (check). | Admin. |
| `ip_address` | varchar(45) | Yes | null | Source address. | **PII/operational**; admin. |
| `created_at` | timestamp | Yes | null | Created at. | Internal. |
| `updated_at` | timestamp | Yes | null | Updated at. | Internal. |

**Constraints:** index `status`; check on status. **Provenance:** created by migration `000026`; not yet listed in `erd.md`.

---