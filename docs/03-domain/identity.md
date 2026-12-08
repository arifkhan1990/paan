# 03 · Identity & Access Domain

Requirement coverage: **PA-02** (registration, login, recovery, MFA), **PA-22**
(users, roles, permissions, configurations), **PA-24** (security logs), with
supporting duties for **PA-04**, **PA-05**, **PA-07**, **PA-21** and NFR-06,
NFR-14.

This domain owns *who can act*: the user account, the credentials that prove it,
the sessions that carry it, the security evidence around it, and the consents
that bound it. It does **not** own alumni identity verification (see
`membership.md`), academic records (`academic.md`), or role definitions beyond
their assignment and scope (`governance.md` for committee-derived tenure,
`07-security/access-control.md` for the permission matrix).

---

## 1. Purpose and boundary

| In scope | Out of scope |
| --- | --- |
| Account creation, email verification, login, logout, password reset | Deciding that a person is a verified alumnus (`membership.md`) |
| Credential storage and rotation (password, Google OAuth link) | Academic record authoring (`academic.md`) |
| Session registry, device metadata, revocation | Role/permission *content* and committee tenure (`governance.md`, `07-security/access-control.md`) |
| MFA enrolment and challenge for privileged accounts | Notification template content (`notifications.md`) |
| Login throttling, lockout, suspicious-activity recording | Financial or membership retention decisions (`finance.md`, `membership.md`) |
| Consent capture/withdrawal (policy + marketing + directory) | Content of the privacy policy (`07-security/privacy-policy-requirements.md`) |
| Account recovery, session revocation on security events | |
| Data export and account-deletion workflows (orchestration only) | Payload of the export (each owning domain supplies its slice) |

**Boundary rule.** Identity never writes a membership, verification, profile,
or financial row. It publishes `UserRegistered`, `EmailVerified`,
`UserSuspended`, `AccountDeletionRequested` and similar events; the owning
domains react. Other domains never write `users`, `user_credentials`,
`user_sessions`, `user_security_events`, or `user_consents` — they call identity
application services.

---

## 2. Aggregate roots and entities

| Aggregate root | Entities / value objects | Table |
| --- | --- | --- |
| `User` | profile name fields, account status, verification timestamp, locale/timezone | `users` (framework-owned, extended) |
| `Credential` | password hash history, OAuth provider link | `user_credentials` |
| `Session` | device label, IP, user agent, last activity, revocation | `user_sessions` |
| `Consent` | consent type, policy version, grant/withdraw timestamps | `user_consents` |
| `MfaMethod` | TOTP secret (encrypted), recovery codes, confirmation | `user_mfa_methods` |
| `LoginAttempt` | outcome, reason, source | `user_login_attempts` |
| `RecoveryRequest` | channel, token hash, expiry, use | `account_recovery_requests` |
| `DeletionRequest` | status, schedule, retention decision, processor | `account_deletion_requests` |
| `ExportRequest` | status, generated file, expiry | `data_export_requests` |
| `SecurityEvent` | type, severity, request correlation | `user_security_events` |

`users` is scaffold-owned: `id` is `int64` auto-increment and every FK to it is
`table.ForeignID("user_id")`. All other identity tables use UUIDv7 `id`.

### 2.1 `users` extensions (added by forward migration)

The scaffold table has `id`, `name`, `email`, `email_verified_at`, `password`,
`remember_token`, `created_at`, `updated_at`. PAAN adds:

`display_name`, `phone`, `timezone` (default `Asia/Dhaka`), `locale` (default
`en`), `status`, `status_reason`, `last_login_at`, `last_activity_at`,
`password_changed_at`, `mfa_required` (bool, default false), `deleted_at`.

`users.status` is `models.UserStatus` with values `active`, `suspended`,
`deactivated`, `pending_deletion`, `deleted`.

---

## 3. Business rules

Each rule is testable and has a stable ID.

| ID | Rule |
| --- | --- |
| BR-IDN-001 | Registration requires a unique case-insensitive email. Duplicate registration returns the same neutral response as a new registration and sends a "this email is already registered" notice instead of revealing account existence. |
| BR-IDN-002 | Registration never grants membership, verified status, or any alumni-scoped permission. `users.status` starts `active`; the membership remains absent until the membership domain acts. |
| BR-IDN-003 | Email verification tokens are single-use, expire after 60 minutes, and are stored only as a SHA-256 hash. A successful verification sets `email_verified_at` once and is idempotent thereafter. |
| BR-IDN-004 | Passwords are hashed with the framework hasher at the configured cost; plaintext or reversible ciphertext is never stored or logged. Minimum length 12; breached-password screening is applied where a provider is configured (DEC: policy). |
| BR-IDN-005 | Only one *active* password credential exists per user. Creating a new password credential marks the previous one `superseded` and writes `password_changed_at`. |
| BR-IDN-006 | Login throttling keys on the pair (normalised email, IP) and on the email alone. Five failures within 15 minutes require a challenge; ten failures within 60 minutes lock the credential for 30 minutes. Counters are evaluated from `user_login_attempts`, not from process memory. |
| BR-IDN-007 | A locked credential rejects correct passwords until the lock expires. Every rejection writes a `login_blocked` security event. |
| BR-IDN-008 | Every successful login creates a `user_sessions` row bound to the framework session identifier, records IP and user agent, and updates `users.last_login_at`. |
| BR-IDN-009 | A user may revoke any of their own sessions; a support administrator may revoke sessions only with `identity.session.revoke` and the action is audited. Revocation sets `revoked_at` and deletes/flags the framework session so the next request fails. |
| BR-IDN-010 | Suspending a user (`status = suspended`) revokes all active sessions in the same transaction and publishes `UserSuspended`. A suspended user cannot authenticate; existing tokens fail on next request. |
| BR-IDN-011 | Password reset tokens expire after 60 minutes, are single-use, hashed at rest, and reset revokes every other session while preserving the current one if the reset was performed while authenticated. |
| BR-IDN-012 | MFA is mandatory for every account holding a role whose `roles.requires_mfa` is true (platform owner, super administrator, treasurer, finance approver, election board, auditor). Enabling `users.mfa_required` without a confirmed MFA method forces enrolment before the next privileged action. |
| BR-IDN-013 | TOTP secrets are encrypted with the framework encrypter (`crypt.Encrypted`), never logged, and never returned by any API. Recovery codes are stored hashed and consumed one at a time. |
| BR-IDN-014 | Account recovery via support requires out-of-band identity evidence; the request records the operator, the evidence reference, and expires in 14 days if unactioned. Support-initiated recovery never sets a password directly — it issues a one-time reset link. |
| BR-IDN-015 | Consent records are append-only. Withdrawing consent writes `withdrawn_at`; it never deletes the prior grant. Publishing a new policy version requires fresh consent for `privacy_policy` and `terms` before the member can use member-only features. |
| BR-IDN-016 | Directory publication consent (`directory_publication`) is separate from policy consent and defaults to *withheld*. Directory output additionally requires per-field visibility `public` (NFR-14, DEC-11). |
| BR-IDN-017 | Marketing consent (`marketing_email`) is opt-in, never bundled with registration, and honoured by the notification dispatcher at send time. |
| BR-IDN-018 | Data export produces a machine-readable archive (JSON + attachments manifest) within 30 days of request; the archive is stored private, linked to a `media_assets` row with visibility `private`, and auto-deleted after 7 days. |
| BR-IDN-019 | Account deletion is a two-step process: request → scheduled → completed. Completion anonymises personal identifiers (`name`, `display_name`, `email` replaced with a tombstone address, `phone` nulled), removes credentials, sessions, MFA, consents-marketing, and profile contact fields, and retains records the association must keep (financial entries, audit logs, membership history, verification decision) under the retention policy in `04-database/data-dictionary.md`. |
| BR-IDN-020 | A user with an open financial obligation, an open disciplinary case, or an active elected office cannot complete deletion until the blocking condition is resolved; the request records `blocked_reason`. |
| BR-IDN-021 | Every authentication, authorisation-failure at the session layer, MFA, credential, consent, export, and deletion event writes a `user_security_events` row with `request_id`. Security events are append-only. |
| BR-IDN-022 | Security events and login attempts are retained 24 months, then aggregated into counters and purged; deletion requests, consent records, and audit-relevant security events follow the longer audit retention. |
| BR-IDN-023 | Identity never returns "user not found" for recovery, verification resend, or registration; the response is always the generic accepted response. |
| BR-IDN-024 | A user may hold multiple roles; the effective permission set is the union of assignments valid at the current instant (`granted_at <= now < coalesce(expires_at, revoked_at, ∞)`), intersected with scope. |

---

## 4. State machines

### 4.1 User account lifecycle (`users.status`)

```mermaid
stateDiagram-v2
    [*] --> active: UserRegistered
    active --> suspended: UserSuspended (admin)
    suspended --> active: UserReinstated (admin)
    active --> deactivated: SelfDeactivated
    deactivated --> active: UserReactivated (self, re-auth)
    active --> pending_deletion: AccountDeletionRequested
    deactivated --> pending_deletion: AccountDeletionRequested
    suspended --> pending_deletion: AccountDeletionRequested
    pending_deletion --> active: DeletionCancelled
    pending_deletion --> deleted: AccountDeletionCompleted
    deleted --> [*]
```

| # | From → To | Trigger / actor | Permission | Emitted event | Audit |
| --- | --- | --- | --- | --- | --- |
| T1 | ∅ → `active` | Self registration | public | `UserRegistered` | security event, not admin audit |
| T2 | `active` → `suspended` | Administrator | `identity.user.suspend` | `UserSuspended` | required (`audit_logs`) |
| T3 | `suspended` → `active` | Administrator | `identity.user.reinstate` | `UserReinstated` | required |
| T4 | `active` → `deactivated` | Self, re-authenticated | ownership | `UserDeactivated` | security event |
| T5 | `deactivated` → `active` | Self, re-authenticated | ownership | `UserReactivated` | security event |
| T6 | {`active`,`deactivated`,`suspended`} → `pending_deletion` | Self or administrator on behalf | ownership / `identity.user.delete` | `AccountDeletionRequested` | required for admin-initiated |
| T7 | `pending_deletion` → `active` | Self cancels before processing | ownership | `AccountDeletionCancelled` | security event |
| T8 | `pending_deletion` → `deleted` | Scheduled job after retention checks | system | `AccountDeletionCompleted` | required |

Transition guards: T2 requires a non-empty `status_reason`; T8 requires no open
blocking condition (BR-IDN-020) and at least 14 days since request (configurable
via `system_settings.account.deletion_grace_days`).

### 4.2 Credential (password) lifecycle

```mermaid
stateDiagram-v2
    [*] --> active: PasswordSet
    active --> superseded: PasswordChanged
    active --> reset_pending: PasswordResetRequested
    reset_pending --> active: PasswordResetCompleted
    reset_pending --> expired: TokenExpired
    superseded --> [*]
    expired --> [*]
```

Stored as `user_credentials.status` (`active`, `superseded`, `reset_pending`,
`expired`). Only `active` participates in authentication.

### 4.3 MFA method lifecycle (`user_mfa_methods.status`)

`pending` → `active` (code confirmed within 10 minutes) → `disabled`;
`pending` → `expired` after 10 minutes. A user must keep at least one `active`
method while `users.mfa_required` is true; disabling the last method requires
`identity.mfa.reset` and an audit record.

### 4.4 Deletion request lifecycle (`account_deletion_requests.status`)

```mermaid
stateDiagram-v2
    [*] --> requested
    requested --> blocked: blocking condition found
    blocked --> requested: blocker resolved
    requested --> scheduled: grace period accepted
    scheduled --> completed: processor runs
    requested --> cancelled: user cancels
    scheduled --> cancelled: user cancels before run
    completed --> [*]
```

| From → To | Actor | Permission | Emitted event |
| --- | --- | --- | --- |
| ∅ → `requested` | Self / admin | ownership / `identity.user.delete` | `AccountDeletionRequested` |
| `requested` → `blocked` | System | — | `AccountDeletionBlocked` |
| `requested`/`blocked` → `scheduled` | System | — | — |
| `scheduled` → `completed` | System job | — | `AccountDeletionCompleted` |
| any non-terminal → `cancelled` | Self | ownership | `AccountDeletionCancelled` |

### 4.5 Export request lifecycle (`data_export_requests.status`)

`requested` → `processing` → `ready` → `expired`; `requested`/`processing` →
`failed`. `ready` links a private `media_assets` row and sets `expires_at`
(+7 days). Every transition is a system action except the initial request.

---

## 5. Domain events

### Emitted

| Event | Payload (minimum) | Consumers |
| --- | --- | --- |
| `UserRegistered` | `user_id`, `email`, `locale`, `occurred_at` | notifications (welcome + verify), membership (create pending shell), audit |
| `EmailVerified` | `user_id`, `email_verified_at` | membership (allow verification submission), notifications |
| `UserSuspended` | `user_id`, `reason`, `actor_id` | access control (session revocation confirm), community (hide content), notifications |
| `UserReinstated` | `user_id`, `actor_id` | access control, notifications |
| `UserDeactivated` / `UserReactivated` | `user_id` | directory (remove from public listing while deactivated), notifications |
| `PasswordChanged` | `user_id`, `sessions_revoked` | notifications (security notice) |
| `MfaEnabled` / `MfaDisabled` | `user_id`, `method_type` | notifications |
| `ConsentGranted` / `ConsentWithdrawn` | `user_id`, `consent_type`, `policy_version` | directory (listing eligibility), notifications (marketing suppression) |
| `AccountDeletionRequested` | `user_id`, `requested_at`, `scheduled_for` | membership, finance (retention check), notifications |
| `AccountDeletionCompleted` | `user_id`, `anonymised_fields[]` | all domains (retention sweep), audit |
| `DataExportReady` | `user_id`, `export_id`, `expires_at` | notifications |

### Consumed

| Event | Source | Reaction |
| --- | --- | --- |
| `MembershipSuspended` | membership | revoke member-only sessions optionally; never delete account |
| `MembershipVerified` | membership | grant `Verified Alumni` role assignment scope `global` |
| `RoleAssigned` / `RoleRevoked` | governance | recompute `users.mfa_required`; audit |
| `ElectionEligibilityChanged` | governance | no session action; eligibility is evaluated per ballot |

All cross-domain reactions run from the transactional outbox
(`outbox_events`) and must be idempotent (BR-IDN-021 + platform idempotency).

---

## 6. Data ownership

The baseline's eight rules apply; identity's interpretation:

| # | Rule | Identity-specific meaning |
| --- | --- | --- |
| 1 | Academic records only by authorised academic/membership administrators | Identity never reads or writes `academic_*`; it exposes only `user_id` and email to the verification service. |
| 2 | Professional profile information is member-managed | Identity owns *account* fields (email, phone, locale); `alumni_profiles` owns *published* profile fields. Changing email triggers re-verification, not a profile edit. |
| 3 | Verification decision only by authorised membership authority | Identity may suspend an account for security, but must never set membership/verification status. |
| 4 | Financial transaction records are not editable by ordinary administrators | Identity does not expose finance tables; deletion workflow only *requests* retention decisions from finance. |
| 5 | Audit records must be tamper-resistant | `user_security_events` is append-only; no update/delete route exists; writes go through the security-event service. |
| 6 | Deleted accounts handled by retention policy and legal requirements | BR-IDN-019/020; retention map in the data dictionary. |
| 7 | Every important entity has clear lifecycle and ownership | This document's state machines + owner table (`users.owner_domain = identity`). |
| 8 | (Baseline rule 8 is the workflow requirement itself) | Every transition above is implemented as an explicit transition function, never a free-form status update. |

Read/write matrix (abbreviated):

| Data | Self | Membership Officer | Security Admin | Auditor | Others |
| --- | --- | --- | --- | --- | --- |
| Own email/phone/locale | RW | R (verification context) | R | R | — |
| Own password/MFA | RW | — | reset only (`identity.mfa.reset`) | — | — |
| Own sessions | RW (revoke) | — | RW (`identity.session.revoke`) | R | — |
| Other users' account status | R (own) | R | RW | R | — |
| Security events | R (own, limited) | — | R | R | — |
| Consents | RW (own) | R (directory eligibility) | R | R | — |
| Deletion/export requests | RW (own) | — | RW | R | — |

Never exposed to another member: password hashes, MFA secrets, reset tokens,
security event payloads, IP addresses of other users, consent history of other
users.

---

## 7. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| Verification email lost / expired | Resend endpoint issues a new token and invalidates the old one; rate-limited to 3 per hour per email. |
| Two registrations race on the same email | Unique index on `users.email` decides; loser receives the generic accepted response and a "already registered" email. |
| Password reset for a suspended account | Token is issued but redemption is refused with `ACCOUNT_SUSPENDED`; no session is created. |
| Session revoked mid-request | Middleware revalidates `user_sessions.revoked_at` on each request; in-flight request completes, next one gets `SESSION_REVOKED`. |
| MFA device lost | Recovery code path; if exhausted, support performs out-of-band reset (`identity.mfa.reset`) with audit and notification to the account email. |
| Clock skew on TOTP | Accept ±1 time step; log `mfa_skew` when a code from an adjacent step is used. |
| Deletion requested while an election ballot is open and the user is a candidate | Blocked (`blocked_reason = open_election_candidacy`) until results are published. |
| Export job partially fails | Status `failed` with per-domain errors retained in `data_export_requests.error_summary`; user may retry; partial archives are deleted. |
| Email provider outage | Outbox retries with exponential backoff; `notification_deliveries` records `failed`; user can still authenticate if email already verified. |
| Consent withdrawal while directory listing is public | Directory listing is removed within the same transaction; search index refresh is queued and must complete before the API confirms. |
| Account with only OAuth credential loses provider access | User sets a password through the authenticated recovery flow; if no session exists, support-assisted recovery applies. |
| Repeated failed logins from rotating IPs | Per-email counter still locks; a `suspicious_login_pattern` security event is raised for the auditor. |

Error codes introduced here (registered centrally in `05-api/openapi.yaml`):
`AUTH_INVALID_CREDENTIALS`, `AUTH_ACCOUNT_SUSPENDED`, `AUTH_ACCOUNT_LOCKED`,
`AUTH_EMAIL_UNVERIFIED`, `AUTH_MFA_REQUIRED`, `AUTH_MFA_INVALID`,
`SESSION_REVOKED`, `CONSENT_REQUIRED`, `EXPORT_NOT_READY`,
`DELETION_BLOCKED`.

---

## 8. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-02 email registration / verification | BR-IDN-001..003, T1 |
| PA-02 secure login, logout, password reset | BR-IDN-004, 006–011, §4.2 |
| PA-02 optional Google OAuth | `user_credentials` `type = oauth_google`, BR-IDN-005 |
| PA-02 MFA for privileged accounts | BR-IDN-012/013, §4.3 |
| PA-02 session management / revocation | BR-IDN-008/009/010 |
| PA-02 login throttling / lockout | BR-IDN-006/007 |
| PA-02 account recovery / security event history | BR-IDN-014, 021, `user_security_events` |
| PA-22 users & configuration | `users`, `system_settings`, BR-IDN-024 |
| PA-24 security logs | §2, §5, ownership rule 5 |
| Privacy: consent, export, deletion | BR-IDN-015..020, §4.4–4.5 |
| NFR-06, NFR-14 | §3, ownership matrix |
