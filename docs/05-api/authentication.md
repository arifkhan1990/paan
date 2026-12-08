# PAAN — Authentication Specification

**Status:** normative. Implements PA-02 (authentication and account lifecycle) and NFR-06,
NFR-07, NFR-08. OpenAPI operations live under the `auth` tag in
[`openapi.yaml`](openapi.yaml); error shape in [`api-conventions.md`](api-conventions.md) §3;
authorization (roles, permissions, scopes) in
[`../07-security/access-control.md`](../07-security/access-control.md).

Two client classes authenticate against the same accounts:

| Client | Mechanism | Transport |
| --- | --- | --- |
| Web application (React + Inertia) | Encrypted session cookie issued by the `web` middleware group | First-party cookies, same origin |
| Mobile / external API client | Opaque bearer token, verified by a request guard | `Authorization: Bearer …` |

Registration, verification, and password recovery are identical for both; only the credential
carrier differs.

---

## 1. Identity model

Four separate things share the word "user". Keeping them apart is what makes verification and
authorization auditable.

| Concept | Table / type | Meaning |
| --- | --- | --- |
| **Account** | `users` (`id` int64) | The login identity: email, password hash, MFA state, status |
| **Alumni profile** | `alumni_profiles` (UUIDv7) | The public/professional identity: name, photo, employment, visibility |
| **Membership** | `memberships` (UUIDv7) | Association standing: type, status, alumni ID, expiry |
| **Academic record** | `academic_records` (UUIDv7) | University identity: department, programme, cohort, graduation year |

Rules that follow from the baseline and must not be relaxed:

1. **Registration creates an account and a profile. It never creates a verified membership**
   (PA-02-001, PV-01). Any code path — form, OAuth, invitation, bulk import — that would grant
   `active` membership on creation is a defect.
2. **Email verification is not alumni verification.** `users.email_verified_at` proves control
   of a mailbox. Alumni status requires a PA-04 case decision.
3. **Suspension preserves data.** A suspended account cannot authenticate; its profile,
   membership history, and audit trail remain (PA-05, §13).
4. A user has exactly one account. Duplicate academic identity is *flagged* and reviewed, not
   merged automatically (PA-04-006).

### 1.1 Account status

| Status | Can authenticate | Notes |
| --- | --- | --- |
| `active` | yes | Normal |
| `invited` | only via the invitation link | Staff invitations |
| `suspended` | no | `ACCOUNT_SUSPENDED`; every session revoked on suspension |
| `deactivated` | no | User-initiated closure; data retained per retention policy |

---

## 2. Session authentication (web / Inertia)

### 2.1 Wiring

The session guard is appended to the `web` group in `bootstrap/app.go`, after `StartSession`,
so every page route and every Inertia response has `r.User` available:

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(auth.Session[models.User]{})

	m.Web.Append(inertia.Middleware{
		Share:     share,
		ErrorPage: "Error",
	})
},
```

`auth.Session[models.User]{}` reads the session's user id and hydrates the model through the
configured user provider. Alternative login column (`Username: "username"`) exists but PAAN
uses email, because the baseline's registration and recovery flows are email-based.

The API group has **no** session middleware; it authenticates with the request guard in §8.

### 2.2 Login

```go
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many login attempts. Please try again later."))
		}

		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		_, _ = rate.Hit(r, key, limit)

		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	return auth.RedirectIntendedRoute("dashboard")
}
```

Behavioural requirements on top of the framework call:

| Requirement | Detail |
| --- | --- |
| Case-insensitive email | Email is normalised to lowercase on write and on lookup (`transform:"lowercase"` on the form field) |
| Failure counting | Only failures hit the limiter; success clears it. Key is `login:<email>\|<ip>` so one host cannot lock out a user globally, and one account cannot be brute-forced from many IPs unnoticed |
| Uniform failure message | Wrong password, unknown email, and suspended account all return `INVALID_CREDENTIALS` / `ACCOUNT_SUSPENDED` with no hint about which emails exist |
| Post-login destination | Intended URL, else `/dashboard` for members, `/admin` for staff with no member profile |
| Login event | Success and failure both write a `security_events` row (`login_succeeded` / `login_failed`) with IP and user agent |
| Remember me | Opt-in only; the cookie is rotated on logout |
| MFA pending | A user with MFA enabled gets `TWO_FACTOR_REQUIRED` plus a short-lived signed `challenge_token`, not a session (§5) |

`auth.Attempt` regenerates the session id on success, which prevents session fixation.

### 2.3 Logout

`auth.Logout(r)` clears the session data, regenerates the id and CSRF token, and invalidates
the remember-me cookies. PAAN also:

- revokes the row in `sessions` for the current device (server-side session driver, §2.5),
- clears Inertia history so the browser Back button cannot reveal a cached private page
  (`inertia.ClearHistory`),
- writes no security event by default; logout is not an anomaly.

### 2.4 CSRF

Unsafe requests from the Inertia client carry `X-XSRF-TOKEN`, which `ValidateCSRFToken`
compares with the `XSRF-TOKEN` cookie. Bearer-token clients are exempt because they do not use
cookies; the request guard never reads a cookie, so cross-site request forgery has no
credential to ride on.

Consequences for the contract:

- A `419` (page expired) must be handled by the client by refreshing the page, not by retrying
  the POST.
- No state-changing `GET` exists. Signed download `GET`s are safe reads by design.

### 2.5 Session lifetime and revocation

| Setting | Value | Source |
| --- | --- | --- |
| Driver | `database` (server-side) | required so logout revokes everywhere |
| Cookie | `HttpOnly`, `Secure`, `SameSite=Lax`, `__Host-` prefix in production | NFR-06 |
| Idle lifetime | 120 minutes | DEC-01 (provisional) |
| Absolute lifetime | 30 days | DEC-01 (provisional) |
| Concurrent devices | unlimited, all listed to the user | PA-02 |

A cookie-driver session cannot be revoked server-side, so the `database` driver is mandatory;
`Regenerate`/`Invalidate` then make the old session id unusable immediately.

The user can list sessions (`GET /auth/sessions`), revoke one
(`DELETE /auth/sessions/{session}`), or revoke all others
(`POST /auth/sessions/revoke-others`, which requires the current password). Every revocation
is audited.

### 2.6 Shared props for the frontend

`share` publishes only what the UI needs to render:

```go
return inertia.Props{
	"auth": inertia.Props{
		"user":        sessionUser(r),
		"permissions": permissions(r),      // auth.permissions.*
		"roles":       roles(r),
		"scopes":      scopes(r),           // department / chapter bindings
		"membership":  membershipSummary(r),
	},
	"flash":  r.Session().Get("status"),
	"errors": r.Session().Get("errors"),
}
```

The frontend uses these to hide controls it cannot use. **Hiding is cosmetic**; every endpoint
still authorizes server-side.

---

## 3. Registration and email verification

### 3.1 Registration

1. Validate `RegisterRequest`: name, email (unique, lowercase), password (≥ 12 chars, checked
   against a breached-password list), confirmation, consent block with a policy version.
2. Create the `users` row with the hashed password, then the `alumni_profiles` row.
3. `auth.Login(r, &user, false)` — registration signs the user in.
4. `auth.SendVerificationLink(r, &user)` — queues the verification email.
5. Redirect to `verification.notice` (web) or return `201` with `AuthSession` (API).

A `201`/redirect never implies verified alumni status. The response's
`membership_status` is `none` or `unverified`.

Consent is recorded as an immutable `consents` row (type, policy version, timestamp, IP), not
a boolean on the user. Withdrawing consent later is a separate, audited action.

### 3.2 Routes

| Name | Path | Purpose |
| --- | --- | --- |
| `verification.notice` | `/email/verify` | "Check your inbox" page; offers resend |
| `verification.verify` | `/email/verify/{id}/{hash}` | Signed link target |
| `verification.send` | `POST /email/verification-notification` | Resend |

The link is signed and expires after 60 minutes. Resend is throttled to six per minute per
user (`.WithBucket("verification-resend")`). A resend for an already-verified address is a
no-op returning `202`, so the endpoint does not disclose verification state to a third party.

### 3.3 Verification handler

```go
func Verify(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err) // 403 for an expired or tampered signature
	}

	return web.RedirectRoute("dashboard").WithStatus(http.StatusFound)
}
```

| Condition | Response |
| --- | --- |
| Valid signature, unverified | `200` (API) / redirect to dashboard (web); `email_verified_at` set; `security_events` row |
| Valid signature, already verified | Idempotent success |
| Expired or tampered | `403` with `message` pointing at the resend page (`urls.ErrExpired` / `ErrInvalidSignature`) |
| Wrong user signed in | `403`; never verify another account |

Gate: `auth.RequireVerifiedEmail{}` is attached **after** `auth.Authenticate{}` on member
routes. Verified email is a prerequisite for the member portal, but it is not the alumni gate
(§6).

---

## 4. Passwords

### 4.1 Reset (forgotten password)

| Step | Endpoint | Framework call |
| --- | --- | --- |
| Request link | `POST /auth/password/forgot` | `auth.SendResetLink[models.User](r, email)` |
| Open link | `GET /password/reset/{token}` (web only) | `auth.ValidateResetToken[models.User](r, email, token)` |
| Set password | `POST /auth/password/reset` | `auth.ResetPassword[models.User](r, email, token, password)` |

- The response to a forgot-password request is **always** `202`, whether or not the address
  exists. Rate limit: 5 per hour per email, 20 per hour per IP.
- Tokens are single-use and valid 60 minutes. A used or expired token returns `422` with a
  message telling the user to request a new link.
- `auth.SendResetLink` already suppresses a second mail within one minute; PAAN surfaces that
  as a normal `202` rather than an error.
- Resetting a password changes the hash, which invalidates every other session and remember-me
  cookie; the user is signed in on the current device only.
- Every reset writes `password_reset` to `security_events` and an audit row, and sends a
  "your password changed" notification to the account's email — this is the only reliable
  signal that an attacker completed a takeover.

### 4.2 Change (signed-in)

`PUT /auth/password` takes `current_password`, `password`, `password_confirmation`.

```go
func Update(UpdatePassword) Authorize(r *web.Request) error {
	if !auth.Authenticated(r) {
		return auth.ErrUnauthenticated // 401
	}

	return nil // the form validates current_password itself
}
```

`auth.UpdatePassword(r, form.Password)` hashes and stores the new password, keeps the current
device signed in, and logs out every other session and remember-me cookie. The current
password is required so an unattended laptop cannot be used to seize the account.

Policy: no password history or forced rotation. Rotation without a compromise signal pushes
users toward weaker, reused passwords; the breached-password check on set is the control that
matters (NFR-06).

---

## 5. Multi-factor authentication

MFA is **application code**, not a framework feature. The framework supplies the storage
primitive: an encrypted field, `crypt.Encrypted[T]`, is the documented way to hold a
two-factor secret and recovery-code list so a database leak does not expose working second
factors.

| Aspect | Decision |
| --- | --- |
| Factors supported | TOTP (RFC 6238, 30-second step, 6 digits, ±1 step drift), plus one-time recovery codes |
| Enrolment | `POST /auth/mfa/enroll` returns secret + `otpauth://` URI + recovery codes → `POST /auth/mfa/enroll/confirm` verifies a code before activation |
| Login | `POST /auth/mfa/challenge` exchanges `challenge_token` + code for a session |
| Recovery codes | 10 single-use codes, hashed at rest, regenerated as a set |
| Disable | Requires a current code; refused with `MFA_REQUIRED_FOR_ROLE` while the user holds a role that mandates MFA |
| Replay defence | The last accepted time-step is stored, so a code cannot be reused within its window |
| Rate limit | 5 attempts per minute per challenge; 10 failures trigger a `critical` security event and force re-authentication |

Mandatory MFA: `Platform Owner`, `Super Administrator`, `Treasurer`, `Finance Approver`,
`Finance Reviewer`, `Auditor` (DEC-07 provisional). Enforced at login, not only at enrolment:
a user holding one of those roles without MFA is given an enrolment challenge instead of a
session.

The challenge token is signed and short-lived (5 minutes), bound to the user id and the
pre-authentication session, and single-use. It carries no permissions: it can only complete
the second factor.

---

## 6. Membership gate (verified alumni)

Three distinct gates, applied in this order. Confusing them is the most common way to leak
member-only data to a merely registered account.

| Gate | Middleware / check | Failure |
| --- | --- | --- |
| 1. Authenticated | `auth.Authenticate{}` | `401 UNAUTHENTICATED` (API) / redirect to `login` (web) |
| 2. Email verified | `auth.RequireVerifiedEmail{}` | `403 EMAIL_NOT_VERIFIED` |
| 3. Alumni verified & membership active | membership policy in `policies/` | `403 MEMBERSHIP_VERIFICATION_REQUIRED` or `MEMBERSHIP_NOT_ACTIVE` |

Gate 3 is a policy, not middleware, because the answer depends on the route and the record:

```go
// policies/membership.go
func ActiveMember(user *models.User) auth.Ability[models.User] {
	return func(r *web.Request, _ *models.User) auth.Result {
		m := models.MembershipOf(r, user)

		switch {
		case m == nil:
			return auth.Deny("MEMBERSHIP_VERIFICATION_REQUIRED")
		case m.Status == models.MembershipActive:
			return auth.Allow()
		case m.Status == models.MembershipSuspended:
			return auth.Deny("MEMBERSHIP_NOT_ACTIVE")
		default:
			return auth.Deny("MEMBERSHIP_VERIFICATION_REQUIRED")
		}
	}
}
```

An expired membership still grants read access to the member's own data and to the public
site, but not to member-only features (directory search, messaging, posting). This is
enforced per operation, and the operation's `x-permission` names the permission so the matrix
in [`../07-security/access-control.md`](../07-security/access-control.md) is the single place
to read the rule.

---

## 7. Password and credential storage

| Item | Rule |
| --- | --- |
| Password hash | bcrypt via the framework's `hash` package; cost tuned so a single hash stays under ~250 ms on production hardware |
| Password length | 12…72 bytes (bcrypt truncates beyond 72; the form rejects longer input rather than silently truncating) |
| Token hashes | SHA-256, so lookup by hash is possible (bcrypt cannot be indexed) |
| Session ids | framework-generated, regenerated at login and logout |
| Secrets in logs | never logged: password, token, TOTP secret, recovery code, signed URL, card payload |

Any credential that appears in a request body is excluded from the audit `before`/`after`
snapshot by an explicit redaction list.

---

## 8. Bearer tokens (API clients)

Stateless requests are authenticated by a **request guard** — a function that returns the
matching user or `nil`:

```go
// handlers/apitokens/apitokens.go
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	sum := sha256.Sum256([]byte(token))

	user, err := model.Query[models.User]().
		Where("api_token", "=", hex.EncodeToString(sum[:])).
		First(r)

	return auth.Found(&user, err)
}
```

```go
func API(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
		// v1 resources
	})
}
```

PAAN extends the single-column example above to a `personal_access_tokens` table so that
tokens can be per-device, named, expiring, and revoked individually:

| Column | Purpose |
| --- | --- |
| `id` (UUIDv7) | Token record |
| `user_id` | Owner |
| `name` | Device/client label shown in the UI |
| `token_hash` | SHA-256 of the opaque token; the plaintext is shown once |
| `abilities` | Optional narrowed permission subset (never a superset of the user's roles) |
| `last_used_at`, `expires_at` | Idle and absolute expiry |
| `revoked_at` | Soft revocation, audited |

Rules:

- The guard must reject a token whose `abilities` do not include the operation's permission,
  even if the user's roles would allow it. Effective permission = role permission ∩ token
  ability.
- `expires_at` defaults to 90 days (DEC-02 provisional); a token used within 30 days of expiry
  is extended.
- Suspension, password change, MFA reset, and role removal all revoke every token for that
  user.
- `Attempt`, `Login`, `Logout`, and `UpdatePassword` return an error on session-less routes, so
  the API group never calls them; password change for token clients goes through the same
  `auth.UpdatePassword` **handler** on a session route, or through the reset flow.
- Token endpoints: `GET /auth/sessions` lists tokens and sessions together; revocation uses
  the same `session.revoke` permission.

CSRF does not apply: the guard reads only the `Authorization` header, never a cookie.

---

## 9. Optional social login

Off by default; enabled per provider in platform settings (DEC-12 provisional). Provider
availability is a setting, not a code path, so enabling Google later needs no release.

| Step | Endpoint | Notes |
| --- | --- | --- |
| Start | `GET /auth/oauth/{provider}/redirect` | `state` stored in the session, PKCE where supported |
| Callback | `GET /auth/oauth/{provider}/callback` | Exchange code, verify `state`, then: link to an existing account by verified email, or create an unverified account |

Rules:

- **Never auto-link on an unverified provider email.** A provider's `email_verified` claim is
  required before linking, otherwise an attacker can attach their social identity to a
  victim's account.
- A new social account lands in exactly the same place as a form registration: unverified
  alumni, no membership.
- The callback validates `state` and rejects a mismatch with `401` — an unvalidated `state` is
  a login-CSRF hole.
- A social login for a suspended account is refused (`ACCOUNT_SUSPENDED`), and the provider
  is not told why.

---

## 10. Account recovery (lost access)

For a user who lost both password and email access, `POST /auth/account-recovery` creates a
request in the Membership Officer queue.

| Aspect | Rule |
| --- | --- |
| Response | Always `202`; no account existence disclosure |
| Evidence | Government ID or an academic document, uploaded to private storage, purged after the case closes |
| Verification | Officer verifies identity out-of-band, then triggers a one-time reset link or a verified-email change |
| Separation of duties | The officer who verifies cannot also approve the credential reset (DEC-05 maker-checker) |
| Audit | Every step, including the evidence access, is audited |

Recovery never changes ownership of an academic record; it only restores access to the same
account.

---

## 11. Failure and error mapping

| Situation | Status | `code` |
| --- | --- | --- |
| No session/token | `401` | `UNAUTHENTICATED` |
| Bad email/password | `401` | `INVALID_CREDENTIALS` |
| Session expired server-side | `401` | `SESSION_EXPIRED` |
| Email not verified | `403` | `EMAIL_NOT_VERIFIED` |
| MFA required | `401` / `403` | `TWO_FACTOR_REQUIRED` |
| Account suspended | `403` | `ACCOUNT_SUSPENDED` |
| Alumni verification missing | `403` | `MEMBERSHIP_VERIFICATION_REQUIRED` |
| Membership not active | `403` | `MEMBERSHIP_NOT_ACTIVE` |
| Role requires MFA, cannot disable | `409` | `MFA_REQUIRED_FOR_ROLE` |
| Bad/expired signed verification link | `403` | (see message; `FORBIDDEN`) |
| Bad/expired reset token | `422` | `VALIDATION_FAILED` |
| Too many attempts | `429` | `RATE_LIMITED` |
| Weak/breached password | `422` | `VALIDATION_FAILED` |
| Consent not given | `422` | `CONSENT_REQUIRED` |

`401` always means "authenticate"; `403` means "authenticated, still not allowed". A client
that retries a `403` as if it were a `401` will loop.

---

## 12. Security properties this design must preserve

1. **No enumeration.** Registration, forgot-password, resend, and recovery do not reveal
   whether an address exists. Timing is equalised by doing the same work on both branches
   (hash a dummy password when the user is missing).
2. **No privilege on creation.** Every account-creation path yields an unverified, non-member
   account; a test covers each path (baseline §14).
3. **Revocation is immediate.** Suspension, password change, role removal, and MFA reset all
   invalidate sessions and tokens in the same transaction as the change.
4. **Session fixation impossible.** Id regenerated at login and logout.
5. **Second factor is not bypassable.** A `challenge_token` grants no permissions and cannot
   be replayed.
6. **Sensitive links are single-purpose.** Verification, reset, evidence, and card links are
   signed, scoped, expiring, and never reuse a session credential.
7. **Everything above is audited** where it changes access: login anomalies, password events,
   MFA events, role changes, session revocations.

---

## 13. Verification checklist

| # | Check | How |
| --- | --- | --- |
| A-01 | Guest hitting a member route is redirected (web) / `401` (API) | Feature test per group |
| A-02 | Valid credentials create a session; invalid return `INVALID_CREDENTIALS` | Feature test |
| A-03 | Sixth failed login in a minute returns `429` with `Retry-After` | Feature test with a fixed clock |
| A-04 | Successful login clears the counter | Feature test |
| A-05 | Verification link verifies once, expires after 60 min, rejects tampering | Feature test with a signed URL fixture |
| A-06 | Reset token works once and only for its email | Feature test |
| A-07 | Changing the password revokes other sessions | Feature test asserting revoked session ids |
| A-08 | Suspending an account kills live sessions and tokens | Feature test |
| A-09 | MFA-required role cannot reach a session without a challenge | Feature test |
| A-10 | A registered-but-unverified user cannot enter the member portal | Feature test (baseline §14 mandatory) |
| A-11 | Bearer token with narrowed abilities cannot exceed them | Feature test |
| A-12 | OAuth callback with a mismatched `state` is rejected | Feature test |

Framework behaviour (session mechanics, hashing, signed URLs) is not re-tested; only PAAN's
rules around it are.

---

## 14. Framework reference

All names below are from the installed `go.laravel.com@v0.2.0` documentation; no API is
invented here.

| Need | API | Doc |
| --- | --- | --- |
| Session guard | `auth.Session[models.User]{}` appended to `m.Web` after `StartSession` | `authentication.md` |
| Alternative login column | `auth.Session[models.User]{Username: "username"}` | `authentication.md` |
| Login with password | `auth.Attempt(r, email, password, remember)` | `authentication.md` |
| Login without password | `auth.Login(r, &user, remember)` | `authentication.md` |
| Credential check only | `auth.Validate[models.User](r, email, password)` | `authentication.md` |
| Logout | `auth.Logout(r)` | `authentication.md` |
| Change password | `auth.UpdatePassword(r, password)` — revokes other sessions | `authentication.md` |
| Guest gate | `auth.Authenticate{}` | `authentication.md` |
| Signed-in gate | `auth.RedirectIfAuthenticated{}` | `passwords.md`, `verification.md` |
| Email-verified gate | `auth.RequireVerifiedEmail{}` | `verification.md` |
| Send verification | `auth.SendVerificationLink(r, &user)`, `auth.SendVerificationLinkWith`, `auth.VerificationLink(r, user)` | `verification.md` |
| Consume verification | `auth.VerifyEmail[models.User](r)` | `verification.md` |
| Send reset link | `auth.SendResetLink[models.User](r, email)`, `auth.SendResetLinkWith` | `passwords.md` |
| Consume reset | `auth.ResetPassword[models.User](r, email, token, password)` | `passwords.md` |
| Inspect reset token | `auth.ValidateResetToken[models.User](r, email, token)` | `passwords.md` |
| Failed-attempt counting | `rate.PerMinute(n)`, `rate.Check`, `rate.Hit`, `rate.Clear`, `*rate.TooManyAttemptsError.On(field, msg)` | `rate-limiting.md` |
| Resend throttle | `middleware.ThrottlePerMinute(6).WithBucket("verification-resend")` | `rate-limiting.md` |
| Bearer guard | `auth.Via(guard)` + `r.BearerToken()` | `authentication.md` |
| Guard user lookup | `auth.Found(&user, err)` | `authentication.md` |
| Encrypted MFA secret | `crypt.Encrypted[T]` fields | `encryption.md` |
| Server-side revocation | `database` session driver; `Regenerate` / `Invalidate` | `session.md` |
| CSRF echo | `XSRF-TOKEN` cookie → `X-XSRF-TOKEN` header | `csrf.md` |
| Session cookie settings | `SESSION_COOKIE` and related environment variables | `session.md` |
