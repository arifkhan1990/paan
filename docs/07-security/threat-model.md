# PAAN — Threat Model (STRIDE)

**Status:** normative security specification. Scope: Primeasia Alumni Network (PAAN),
association-owned multi-department alumni platform; **complete agreed scope, no MVP**.
Method: STRIDE per domain (**Spoofing, Tampering, Repudiation, Information Disclosure,
Denial of Service, Elevation of Privilege**); assets at risk; mitigations mapped to
**concrete controls**; residual risks.

Sources of truth:

- Frozen baseline [`requierments.md`](../../requierments.md) **§9, §13** (security &
  privacy architecture; security requirements 1–17; privacy 1–10; audit §13.3; NFR-06
  OWASP ASVS risk-based verification, NFR-14 field-level privacy; PA-01…PA-26 esp.
  PA-02, PA-04, PA-06/07, PA-09, PA-14/15/16/17, PA-19, PA-20, PA-22, PA-24, PA-25,
  PA-26; DEC-04, DEC-05, DEC-07, DEC-09, DEC-11, DEC-12 `DEC-xx (provisional)`).
- [`docs/README.md`](../README.md) conventions; [`access-control.md`](access-control.md)
  roles/permissions/scopes/policies; [`privacy-policy-requirements.md`](privacy-policy-requirements.md).
- Domain specs `docs/03-domain/*.md` business rules `BR-*`; schema
  [`docs/04-database/schema-specification.md`](../04-database/schema-specification.md);
  [`docs/04-database/erd.md`](../04-database/erd.md); API contract
  [`docs/05-api/openapi.yaml`](../05-api/openapi.yaml);
  [`docs/05-api/api-conventions.md`](../05-api/api-conventions.md);
  [`docs/05-api/authentication.md`](../05-api/authentication.md);
  [`docs/02-architecture/integration-architecture.md`](../02-architecture/integration-architecture.md);
  [`docs/02-architecture/deployment-architecture.md`](../02-architecture/deployment-architecture.md);
  [`docs/09-operations/incident-response.md`](../09-operations/incident-response.md);
  [`docs/09-operations/monitoring.md`](../09-operations/monitoring.md);
  [`docs/09-operations/backup-recovery.md`](../09-operations/backup-recovery.md).
- **Installed framework docs** `/home/arifkhan/go/pkg/mod/go.laravel.com@v0.2.0/docs/`
  (Laravel Go v0.2.0; module `app`; Go 1.27): `authentication.md`, `authorization.md`,
  `session.md`, `csrf.md`, `rate-limiting.md`, `encryption.md`, `hashing.md`, `urls.md`,
  `filesystem.md`, `validation.md` *(referenced; verify)*, `requests.md`, `middleware.md`,
  `passwords.md`, `verification.md`, `social-login.md`. Framework API names below are
  only those documented there; **no framework API is invented.**

---

## 1. What we're protecting

### 1.1 Asset inventory

| Asset class | Concrete assets | Sensitivity | Primary domains |
| --- | --- | --- | --- |
| **Credentials & secrets** | `users.password` bcrypt hash, `user_credentials`, password-reset + email-verification tokens (SHA-256 stored; single-use; 60-min expiry), `remember_web`, session ids + `XSRF-TOKEN`, `user_mfa_methods` TOTP secret (`crypt.Encrypted`), MFA recovery codes (SHA-256), `personal_access_tokens` `token_hash`, `APP_KEY`, `APP_PREVIOUS_KEYS`, `APP_CIPHER`, DB credentials, S3 keys, `payment` provider secrets, `email` provider secrets, `X-Signature` webhook secrets, `provider_intent_id`, `provider_transaction_id` (non-sensitive refs; no PAN/CVV) | **Critical**; never in DB where avoidable; never in logs/docs/repo/fixtures (`G-12`; `I-07`); secrets in env; vault rules apply outside repo | identity, admin, finance/payments, integration |
| **Account & session** | `users` `int64 id`, `email`, `phone`, `name`, `display_name`, `status`, `mfa_required`, `locale`, `timezone`, `user_sessions` (IP, user agent, device, `revoked_at`; framework `sessions`; session ids), `user_login_attempts`, `user_security_events` append-only, `account_recovery_requests`, `user_consents`, `data_export_requests`, `account_deletion_requests` | Personal; security | identity, admin |
| **Verification evidence** | `verification_cases`, `verification_evidence` (`student_id`, `national_id`, `transcript`, `certificate`, `photo`, `manual_review`, `other`; `checksum`; `media_asset_id`; `manual_reference`; `uploaded_at`; `evidence_type`), `verification_reviews` (reviewer id, notes, decision, timestamps), `membership_appeals`, `academic_documents`, `academic_records.student_identifier`, `academic_record_sources`, `alumni_id`, `membership` `verified` decision + reviewer, `media_assets` `visibility=confidential`; academic record facts; `duplicate_candidates`. **Verification documents are a separate access-control boundary; never in public profile output** (baseline §13.2; BR-MEM-008; membership §6). | **Highly sensitive**; private; short-lived signed download; audited; retention-bound; no scraping (`BR-ACA`, `BR-MEM`, PA-04, DEC-04) | verification/documents, membership, academic |
| **Member profile data** | `alumni_profiles` (name, photo, biography, contact `email_contact`, `phone`, `postal_address`, `exact_address`, `date_of_birth`, `country`, `city`, `current_employer`, `job_title`, `industry`, `skills`, `higher_education`, `social_links`, `professional_links`, `achievements`, `mentorship_availability`, `public_slug`), `profile_employments`, `profile_educations`, `profile_skills`, `profile_links`, `profile_visibility_settings` (`public`,`verified_members`,`connections`,`private` per field); `membership` (status, card `membership_cards` QR token hash, `membership_number`, `alumni_id`, term, type, fee refs); `membership_history`. Contact `email`, `phone`, `exact address` can never be `public`; default `private`. | Personal/professional; per-field visibility; `directory_publication`; explicit consent `DEC-11 (provisional)`. **Default nothing personal public.** | directory/privacy, profiles, community |
| **Community content & messaging** | `posts`, `post_media`, `comments`, `reactions`, `hashtags`, `post_mentions`, `post_hashtags`, `community_groups`, `community_members`, `connections`, `user_blocks`, `saved_members`, `content_reports`, `content_revisions`, `report` `snapshot`, `report` `excerpt`; `conversations`, `conversation_members`, `messages`, `message_attachments`, `message_reports`, `edited_at`, `deleted_at`, `retention`. Participant authorization; `private` messages; `confidential` attachments; moderation snapshots. | Sensitive; restricted | messaging, community, moderation |
| **Career & mentorship data** | `companies`, `recruiter_profiles`, `jobs`, `job_applications`, `job_application_events`, `referrals`, `resume` (`media_asset` `confidential`; ≤4,000-char cover letter; `expected_salary`; `consent_to_share`), `recruitment_campaigns`, `career_resources`; `mentor_profiles`, `mentee_profiles`, `mentorship_requests`, `mentorship_matches`, `mentorship_sessions`, `session_feedback`, `matching_criteria`, `conflict_declared`, `meeting_link`, `meeting_domains`. No other profile field shared; `applicant` `private`. `retention` `BR-CAR-014`. | Sensitive; minimised sharing | careers, mentorship |
| **Events & chapters** | `events`, `event_ticket_types`, `event_registrations`, `event_payments`, `event_attendance`, `event_certificates`, `QR` credential (hashed token; read-only verification shows no contact), `event` `guest` `email`/`phone`, `guest` contact (purge event + 90 days per BR-EVT-024), `media_albums`, `media_album_items`, `media_usages`, `chapters`, `chapter_memberships`, `chapter_committees`, `announcements`, `journal_entry_lines.chapter_id`. Consent flags `media_album_items.consent_confirmed`, `consent_reference`. | Personal; consent; `retention`; scope | events, chapters, CMS, finance |
| **Financial records** | `chart_of_accounts`, `financial_funds` (`restricted`,`unrestricted`,`endowment`; `restriction_notes`; `donor_user_id`; `restriction_expires_on`), `fiscal_periods`, `budgets`, `budget_lines`, `journal_entries`, `journal_entry_lines` (numeric `debit`/`credit`, `fund_id`, `department_id`, `chapter_id`, BDT + FX `exchange_rate`, `base_amount`, `original_amount`, `currency`, `exchange_rate` + `amount_base`), `financial_transactions`, `expenses`, `approvals`, `approval_policies`, `reconciliations`, `reconciliation_items`, `payment_intents`, `payment_transactions`, `payment_refunds`, `payment_webhook_events`, `exchange_rates`, `donations`, `donation_receipts`, `donation_campaigns`, `pledges`, `pledge_installments`, `fundraising_goals`, `scholarship_programmes`, `scholarship_applications`, `report_exports`, `membership_fee`. **Posted journal entries + lines immutable; corrections reversal + correcting; `numeric.Decimal`, never float; BDT base** (`docs/README`; `INV-01..10`; `BR-FIN`). | **Critical integrity + confidentiality**; permanent retention `BR-FIN-059`; `audit`; `DEC-07`,`DEC-08`,`DEC-12`. `is_anonymous`,`DEC-06`. **No card data.** | finance/payments, donations, fundraising, scholarships |
| **Governance & election** | `association_committees`, `committee_positions`, `committee_members`, `role_assignments`, `role_permissions`, `roles`, `permissions`, `approvals`, `meeting_records`, `meeting_attendees`, `meeting_minutes`, `resolutions`, `complaints`, `disciplinary_cases`, `disciplinary_actions`, `elections`, `election_positions`, `election_candidates`, `election_eligibility_snapshots`, `ballots`, `ballot_selections`, `ballot_receipts`, `ballot_receipt_voids`, `election_results`, `audit_logs`, `audit_log_seals`. **Ballot `ballots` no voter id; `ballot_receipts` voter + `UNIQUE(election_id,voter_user_id)`; receipt can't reveal choices; no vote choices in logs; voter eligibility separate from vote secrecy.** `DEC-09 (provisional)`. | **Critical integrity + confidentiality**; `retention` `BR-GOV-019`, `BR-GOV-041`. Confidential `BR-GOV-035`. | governance/elections, admin, audit |
| **CMS & media** | `cms_pages`, `cms_articles`, `cms_menus`, `cms_menu_items`, `cms_homepage_sections`, `cms_redirects`, `content_revisions`, `media_assets` (`checksum`, `mime`, `size`, `dimensions`, `derivatives`, `visibility`, `status`, `disk`, `path`, `original_name`, `folder_id`, `uploaded_by`, `quarantined`, `deleted`, `pending`, `available`; generated key; sanitised), `media_folders`, `announcements`, `newsletter`, `newsletter_issues`, `newsletter_subscriptions`, `email_suppressions`, `notification_templates`, `notifications`, `notification_deliveries`, `success_stories`, `featured_profiles`, `alumni_achievements`, `awards`, `award_cycles`, `award_nominations`, `nomination_reviews`. **Server-sanitised HTML; no raw untrusted HTML; `custom_html` allow-list; no unsafe URLs; `SVG` rejected for user uploads; `SVG` staff-authored sanitised; no `EXIF GPS`; no secrets in content.** `cms.publish`, `cms.review`, `cms.author`, `CONSENT`. `retention`. | Content integrity; public exposure; consent; XSS | CMS/uploads, recognition, communication, public |
| **Audit & operations** | `audit_logs` append-only (`actor_id`, `action`, `auditable_type`, `auditable_id`, `before_values`, `after_values`, `request_id`, `ip`, `user_agent`, `approval_reference`, `reason`, `scope`, `role`, `source`, `occurred_at`, `hash_previous`, `hash_current`), `audit_log_seals`, `user_security_events`, `membership_history`, `event` logs, `finance` audit, `election` audit, `outbox_events`, `idempotency_keys`, `notification_deliveries`, `request_id`, `X-Request-Id`, logs, metrics, traces, backups, `system_settings`, `account recovery`, `export`, `deletion`. **Append-only; `hash chain`; `audit_chain_broken`; tamper-resistant; no secrets in `before`/`after`.** | Critical; `audit` retention `BR-GOV-041`, `PA-24-005`; `NFR-10`,`NFR-08`,`NFR-09`, PA-24, PA-26. | admin, audit, operations |

### 1.2 Trust boundaries

```mermaid
flowchart TD
  subgraph internet["Untrusted internet"]
    PV["Public visitor"]
    USER["Registered user / verified alumni"]
    RECRUITER["Recruiter"]
    GUEST["Event + donation guest"]
    BOT["Bot / scraper / attacker"]
  end

  subgraph edge["CDN / WAF / TLS"]
    HSTS["HSTS · TLS"]
    CSRF["CSRF · Sec-Fetch-Site · XSRF-TOKEN"]
    RATE["middleware.Throttle* · rate.* · RATE_LIMITED"]
    CSP["CSP · X-Content-Type-Options · Referrer-Policy · frame-ancestors"]
  end

  subgraph app["PAAN Laravel Go modular monolith"]
    WEB["Public + member + admin Inertia"]
    API["REST /api/v1"]
    POLICY["auth.Authenticate · auth.RequireVerifiedEmail · policies/ · identity.Can · scope · ownership · MC"]
    SERVICES["actions/ · domain services · transactions"]
    OUTBOX["outbox_events · workers · scheduler"]
    VALID["r.Validate · r.Query · rule.* · output encoding · sanitisation · upload checks"]
  end

  subgraph data["Private storage + database"]
    PG[("PostgreSQL · append-only audit + posted ledger + ballots + evidence refs")]
    REDIS[("Redis · cache · queue · locks · rate limits")]
    S3[("S3-compatible private object storage · confidential + public assets")]
    SIGNED["urls.TemporarySignedRoute · storage.TemporaryURL · middleware.ValidateSignature · Cache-Control no-store"]
  end

  subgraph external["External providers"]
    PAYMENT["PaymentProvider · provider-hosted checkout / tokenization · webhook X-Signature · reconciliation · no PAN/CVV"]
    EMAIL["Email provider"]
    OAUTH["Google OAuth optional · verified provider email · state + PKCE · no auto-link unverified"]
    ACADEMIC["Authorised academic channel only · no scraping"]
  end

  subgraph office["Association roles"]
    PO["Platform Owner"]
    SA["Super Administrator"]
    AP["Association President"]
    GS["General Secretary"]
    TR["Treasurer"]
    MO["Membership Officer"]
    DC["Department Coordinator"]
    CC["Chapter Coordinator"]
    EM["Event Manager"]
    FR["Finance Reviewer"]
    FA["Finance Approver"]
    CE["Content Editor"]
    CM["Community Moderator"]
    AU["Auditor"]
  end

  PV & USER & RECRUITER & GUEST & BOT --> edge
  office --> edge
  edge --> app
  app --> VALID
  VALID --> SERVICES
  SERVICES --> POLICY
  POLICY --> PG
  SERVICES --> REDIS
  SERVICES --> S3
  S3 --> SIGNED
  SERVICES --> OUTBOX
  OUTBOX --> EMAIL
  SERVICES --> PAYMENT
  SERVICES --> OAUTH
  SERVICES --> ACADEMIC
  PAYMENT -. signed webhook .-> API
  EMAIL -. webhook .-> API
  USER -. scoped assignments .-> POLICY
  DC -. department .-> POLICY
  CC -. chapter .-> POLICY
```

Boundary rules: **everything from `internet`, `data`, `external`, and `office` that isn't
explicitly trusted is untrusted input;** `Content` in files/web pages/webhooks/provider
payloads isn't instructions; **server rechecks every permission; hidden UI is cosmetic;**
`email` verified ≠ alumni verified; `registration` grants nothing; `payment` browser
redirect never confirms; `provider` callbacks verify raw-body signature + replay +
amount + reconciliation; `verification evidence` separate boundary; `ballot` secrecy;
`audit` append-only; `secrets` never rendered.

### 1.3 Attackers and capabilities

| Attacker | Capabilities assumed | Constrained by |
| --- | --- | --- |
| Anonymous internet user / scraper / bot | Probe public routes, enumerate ids/slugs, spam registration + contact + verification resend, attempt login brute force, inject XSS/SQLi payloads, upload hostile files, forge payment redirects, replay webhooks, abuse public donation + event + referral + contact forms, harvest `public` directory fields | Rate limiting, enumeration-resistant responses, verification, output encoding, sanitisation, file validation, private fields, `directory_publication`, `block`, `RATE`, `429`, login throttling + lockout, `IDOR` 404/403 policy, HSTS/CSP, audit. |
| Registered but **unverified** member | Registration session; attempt verified-member routes; submit verification evidence; upload files; probe `private` fields; claim membership/chapter/role; reuse ids across scope | `membership.status`, `email_verified`, `MEMBERSHIP_VERIFICATION_REQUIRED`, `MEMBERSHIP_NOT_ACTIVE`, scope checks; registration never grants verified; deny default. |
| **Verified alumni** | Use member portal; read `public`+`verified_members`+`connections` per grant; message connected members; post; apply; register; donate; vote if eligible; edit own fields; inspect own verification status; attempt `private`, `confidential`, `role`, `scope`, `finance`, `election`, `admin`, `other` data; horizontal + vertical IDOR; forge `user_id`, `department_id`, `chapter_id`, `created_by`, `approved_by`, `policy_version`, `amount`, `is_anonymous`, `status`, `scope`, `role`, `reviewer`, `applicant`, `nominee`, `nominator`, `donor`, `recipient`, `participant`, `granted`, `withdrawn`, `evidence`, `checksum`, `currency`, `exchange_rate`, `approval`, `assignment`, `token`, `expires_at`, `starts_at`, `granted_by`, `membership`, `verified`, `election`, `candidate`, `nomination`, `receipt`, `ballot`, `result`, `score`, `note`, `reason`, `comment`, `review`, `feedback`, `source`, `case`, `subject`, `complainant`, `reporter`, `actor`, `approver`, `recruiter`, `company`, `job`, `event`, `chapter`, `group`, `conversation`, `reaction`, `share`, `hashtag`, `mention`, `attachment`, `link`, `image`, `title`, `body`, `metadata`, `slug`, `public_slug`, `password`, `session`, `mfa`, `remember`, `otp`, `recovery`, `idempotency`, `request_id`, `nonce`, `signature`, `webhook`, `provider`, `settlement`, `reconciliation`, `exchange`, `receipt_code`, `verification`, `student_id`, `national_id`, `card`, `QR`, `email`, `phone`, `address`, `birth`, `IP`, `user_agent`, `location`, `history`, `audit`, `log`, `seal`, `archive`, `export`, `deletion`, `retention`, `consent`, `policy_version`, `accepted`, `withdrawn_at`, `granted_at`, `expires_at`. | Ownership checks; least privilege; separation; `profile.visibility`; `BLOCK`; `MC`; re-check inside transaction. |
| **Scoped administrators** (`membership_officer`, `department_coordinator`, `chapter_coordinator`, `event_manager`, `content_editor`, `community_moderator`, `finance_reviewer`, `finance_approver`, `treasurer`, `general_secretary`, `association_president`, `auditor`) | Everything `verified_alumni` can + domain permissions in assigned scope; attempt cross-department/cross-chapter escalation; attempt scope forging; attempt `private` reading; attempt finance self-approval; attempt verification self-review; attempt audit mutation; attempt `role.assign`, `setting.manage`, `user.suspend`, `identity.user.*`, `identity.mfa.reset`, `session.revoke`, `report.export`, `audit.export`, `community.profile.inspect`, `community.profile.correct`, `event.attendee.export`, `donation.view`, `finance.report.view`, `finance.*`, `election.*`, `cms.*`, `membership.*`, `verification.*`, `chapter.*`, `event.*`, `scholarship.*`, `nomination.*`, `achievement.*`, `recognition.*`, `notification.*`, `announcement.*`, `newsletter.*`. | Scope match, `OUT_OF_SCOPE`, `NOT_FOUND`, `MC`, `separation`, `role_permissions`, `expires_at`, `audit`. Baseline test scenarios TC-VER-001, TC-CHP-001, TC-FIN-001, PA-24; `access-control.md`. |
| **Platform Owner / Super Administrator** | Platform config; role + permission management; user admin; suspension; recovery; security; temporary elevated access; attempt `audit` mutation; attempt `private` reading; attempt maker-checker bypass; attempt scope self-grant; attempt `LAST_PLATFORM_OWNER` removal; attempt `MFA` bypass; attempt disabling audit; attempt secret reading; attempt `session` forgery; attempt `role.assign` privilege escalation; attempt `setting.manage` secret injection. | No implicit data access; `MC`; `MFA` `roles.requires_mfa`; `audit_chain_broken`; `LAST_PLATFORM_OWNER`, `MFA_REQUIRED_FOR_ROLE`; session revocation; no secrets; `G-12`. Baseline: "President or Super Admin হলেই সব ব্যক্তিগত তথ্য" false. |
| **Finance maker + checker collusion attempts** | Prepare + approve own transaction; have reviewer + approver overlap; use expired elevated access; route payment through another account; forge `approvals`; reverse reversal; edit `posted`; refund over captured; overdraw restricted fund; manipulate `exchange_rate`, `amount`, `base_amount`, `purpose`, `fund_id`, `source_id`, `idempotency`, `provider_event_id`, `receipt`, `approval_level`, `threshold`, `approval_policy`, `created_by`, `approved_by`, `reviewer`, `approver`, `prepared_by`, `granted_by`, `submitted_by`, `applicant`, `nominee`, `nominator`, `recipient`, `donor`, `campaign`, `pledge`, `scholarship`, `membership`, `event`, `chapter`, `fund`, `account`, `period`, `currency`, `BDT`, `exchange`, `settlement`, `reconciliation`, `clearing`, `fee`, `FX`, `refund`, `reversal`, `correction`, `void`, `reissue`, `reopen`, `unlock`, `override`, `force`, `admin`, `owner`, `super`. | `MC`, `approvals`, `approval_policies`, `POSTED_ENTRY_IMMUTABLE`, `UNBALANCED_ENTRY`, `REVERSAL_OF_REVERSAL_FORBIDDEN`, `REFUND_EXCEEDS_CAPTURED`, `RESTRICTED_FUND_OVERDRAWN`, `MAKER_CHECKER_VIOLATION`, `DUPLICATE_PAYMENT_EVENT`, `IDEMPOTENCY_KEY_REUSED`, DB triggers + service checks + audit + reconciliation + `finance.posting_frozen`. Baseline §4.2; PA-14; PA-24; test scenarios. |
| **Malicious provider / webhook sender** | Send forged `payment` webhooks, replay old events, alter amount/currency, reorder `provider_event_id`, send `provider` `event` `kind`, send `payment_succeeded` `payment_failed` `refund_succeeded` `dispute_opened`, `payment` `refund` events, `settlement` mismatches, `email` provider webhook `bounce` `complaint` `opened` `clicked`, `OAuth` callback with mismatched `state`, `unsubscribe` forgery, `QR` scanner abuse, `X-Signature` guessing, `provider` outage. | Raw-body `signature` verify `PaymentProvider.ParseWebhook`, `ErrInvalidSignature`, `WEBHOOK_SIGNATURE_INVALID`, provider secret env, unique `(provider, provider_event_id)`, `duplicate`, `DUPLICATE_PAYMENT_EVENT`, `idempotency`, `X-Signature`, `Cache-Control`, `RATE`, `reconciliation`, `PAYMENT_FAILED`, `payment` `mismatch`, `no-store`. `X-Signature` covers raw body; `middleware.ValidateSignature` `X-Signature` `Ignore` not used for payment unless policy; email `unsubscribe` signed expiring `90d`, single-purpose; `OAuth` `state`, `PKCE`, `verified email`; can't auto-link unverified provider email. |
| **Insider / overreach** | Authorized but malicious `membership_officer`, `finance`, `admin`, `community_moderator`, `content_editor`, `chapter`, `department`, `event`, `auditor`, `super_administrator`, `platform_owner`, `association_president`, `treasurer`, `finance_approver`, `finance_reviewer`, `general_secretary`, `membership_officer`, `community_moderator`, `audit` staff; data exfiltration; `export`; `private` reading; evidence reading; `audit` viewing; `report`; `messaging` snooping; `election` peeking; `finance` reading; `member` correction; `session` hijack; `role` grant; `backup` access; `production` access; `secrets`. | Least privilege; separation; scoped + expiring `role_assignments`; `audit` + `audit.export`,`report.export` audited; `community.profile.inspect`, verification evidence download, `event.attendee.export`, `membership`, `finance`, `election`, `audit`, `donation`, `scholarship`, `report`, `message` restrictions; no secrets; incident response; backup chain-of-custody. |
| **Physical / recovery attacker** | Stolen laptop, stolen session cookie, stolen remember-me, stolen token, stolen DB dump, stolen backups, stolen S3 keys, stolen `APP_KEY`, credential leak, session revocation evasion, `XSS` session theft, `CSRF`, `clickjacking`. | `HttpOnly`, `Secure`, `SameSite=Lax`, `__Host-`, session revoke, password change, `auth.Logout`, `Regenerate`, `Invalidate`, `Destroy`, `expires`, idle `120m` + absolute `30d` *(sibling; confirm)*, encryption at rest + TLS, `APP_KEY`, backup encryption + object lock + tested restores `NFR-08`,`NFR-09`, `SEV`. |
| **Automated agents / schedulers / workers** | Run queued jobs + scheduled tasks; process `outbox_events`; send notifications; mutate permitted records only; replay `outbox`; run `membership` `event` `election` `finance` `content` `chapter` `campaign` `report` schedulers; `session` `mfa` `role` `consent` `policy` `retention` `deletion` `export` `reconciliation` `recovery` `backup` `certificate` `merge` `event` `registration` `pledge` `scholarship` `fiscal` `budget`. | No secrets; `idempotency`; per-domain transition functions; audit; `auth.WithUser` only when acting on recorded user; can't invent permissions; can't hide actions. |
| **Supply chain** | Compromised dependency, malicious package, vulnerable transitive library, CI secret leak, unsafe build artifact, unsafe infrastructure drift. | `go vet`, `gofmt`, lockfile `go.sum`, dependency vulnerability scanning `NFR-06` §13.1.16, `dependency checks`, CI `G-…`, pinned `go.laravel.com` v0.2.0, no secrets in repo, sandboxed tests, `go test`, `npm run check`, SBOM *(where infra permits)*; **framework beta risk** ADR-002 + conflicts `access-control` §10.17. |

### 1.4 Security objectives + baseline coverage

Baseline **§13.1** 1–17; **§13.2** 1–10; **§13.3** audit fields; **§9** security table;
**CSRF, XSS, SQL injection, file upload, signed URLs, session revocation, admin action
audit, data export + deletion, two-factor, secure password reset, rate limiting, suspicious
activity, secrets, backup, recovery, monitoring, suspicious login, MFA, separation,
deny-by-default, scope, ownership, temporary expiry**; **NFR-01…NFR-15 relevant
NFR-06, NFR-07, NFR-08, NFR-09, NFR-10, NFR-14**; **PA-24-005** retention; **PA-24-006**
denied privileged; **PA-22** admin approvals + audit. Confidentiality, integrity,
availability, accountability, non-repudiation, privacy, verification integrity, financial
integrity, election integrity, content integrity, availability (DoS), **residual risks** per
domain.

---

## 2. Cross-cutting mitigations (concrete controls referenced per domain)

### 2.1 Authentication + session + revocation (PA-02; `docs/05-api/authentication`; framework `authentication`,`session`; `identity` BR-IDN-*)

- `auth.Session[models.User]{}` after `StartSession`; framework `auth.Attempt`, `auth.Validate`,
  `auth.Login`, `auth.Logout`, `auth.UpdatePassword`, `auth.SendVerificationLink`,
  `auth.VerifyEmail`, `auth.SendResetLink`, `auth.ResetPassword`, `auth.ValidateResetToken`,
  `auth.SendVerificationLinkWith`. Session id + CSRF `Regenerate`, `Invalidate`, `Destroy`.
  **`SESSION_DRIVER=database`** server-side mandatory; **not** `cookie`; remember-me
  `remember_web`, rotated; `__Host-`, `Secure`, `HttpOnly`, `SameSite=Lax`; `Cache-Control:
  no-store`. `auth.Logout` `inertia.ClearHistory`. 
- Uniform `INVALID_CREDENTIALS`; no enumeration; equal timing `hash` dummy; registration +
  forgot-password + resend + recovery always `202` + generic; no account existence;
  case-insensitive unique email; `transform:"lowercase"`. Password `hash.Make` bcrypt
  (`BCRYPT_ROUNDS`, ~250ms); 12…72 bytes `hash.Password`; min length 12 PAAN; breached
  password screening where provider; no plaintext; no `password` in `before`/`after`;
  `user` `json:"-"`. No forced rotation absent compromise. `password reset` `60m` `single
  use`, revokes every other session; reset for suspended refused; password change revokes
  other sessions + remember-me; `PasswordChanged`, `PasswordReset*`, `password_reset`,
  `identity.password_changed`, audit + email notice. 
- **Login throttling + lockout** `user_login_attempts`, `user_security_events`, per
  `(email,ip)`, `(email)`, failures `rate.Check`, `rate.Hit`, `rate.Clear`; `rate.PerMinute(5)`;
  api `auth` tier `5 failed attempts/min`; **BR-IDN-006** five failures in 15m challenge;
  ten in 60m lock 30m; `login_blocked`, `suspicious_login_pattern`, `mfa_skew`,
  `suspicious_login`, `rotating IP`, `suspicious activity`; `429 RATE_LIMITED Retry-After
  X-RateLimit-*`. Success clears. Locked rejects correct passwords until expiry. No
  enumeration. `account recovery` out-of-band evidence; `identity.mfa.reset`, `session`,
  `password reset` `MC` `DEC-05`; support can't set password directly; support reset link
  one-time; `AccountRecovery` `14d`. 
- **Session registry** `user_sessions` `session id`, `ip`, `user_agent`, `device`, `last_
  activity`, `created`, `revoked_at`, `user_id`, `request_id`. `session.revoke`, alias
  `identity.session.revoke`; revoke own; `session.revoke` admin with `identity.session.revoke`
  audit; revoke-all-others requires current password; `GET /auth/sessions`, revoke one,
  `POST /auth/sessions/revoke-others`; `POST /auth/mfa/...`, `session.md`. Checked-in
  scaffold `user_sessions` + framework `sessions`; `user_sessions.revoked_at` required
  additive. Middleware revalidates per request; in-flight request completes, next gets
  `SESSION_REVOKED`; `SESSION_EXPIRED`, `UNAUTHENTICATED`, `ACCOUNT_SUSPENDED`. 
- **Revocation triggers** `user.suspend`, `identity.user.suspend`, `UserSuspended`,
  `UserSuspended` revokes `user_sessions` + `personal_access_tokens` + remember-me in
  same transaction; `membership.suspended` member-only checks fail; `identity.user.delete`,
  `AccountDeletion`, `deleted`, `suspended`, `deactivated`, `pending_deletion`;
  `RoleRevoked`, `RoleAssigned`, scope reduction, `identity.mfa.reset`, `session.revoke`,
  password change, `identity.user.reinstate`, logout; `RoleAssigned` `RoleRevoked` cache
  invalidation; `users.mfa_required` recompute. `Ballot` no. 
- **MFA** *(application code; framework has `crypt.Encrypted`, no MFA per installed
  `authentication.md` §5; conflict note `access-control` §10).* `user_mfa_methods` `pending`
  `active` `disabled` `expired`; `user_mfa_methods` secret `crypt.Encrypted`, never logged
  or returned; `recovery codes` 10 `SHA-256` consumed once; `regenerated as a set`; 
  `challenge_token` `5m`, signed, single-use, bound user + pre-auth session, no permissions;
  TOTP `RFC 6238`, 30s, 6 digit, ±1, `last accepted time-step`, `mfa_skew`, rate `5
  attempts/min`, `10 failures` `critical` + force re-auth; `identity.mfa.reset`, `MC`,
  audit + email; `MFA_REQUIRED_FOR_ROLE`, `TWO_FACTOR_REQUIRED`, `AUTH_MFA_REQUIRED`,
  `AUTH_MFA_INVALID`, `AUTH_MFA_INVALID`, `MFA_REQUIRED`, `MFA_REQUIRED_FOR_ROLE`. 
  `roles.requires_mfa`, `users.mfa_required`. **Mandatory-MFA roles** `access-control` §6
  (`platform_owner`, `super_administrator`, `treasurer`, `finance_approver`,
  `finance_reviewer`, `auditor`, `association_president`, `election_board`, `DEC-07`,
  `DEC-04`, `DEC-05`, `DEC-12`; baseline "privileged"). **PA-02.** 
- **OAuth** optional Google; disabled default; `state`, `PKCE`, verified provider email;
  **never auto-link on unverified provider email**; `state` mismatch `401`; suspended
  refused; no auto membership; `personal_access_tokens` scope `abilities ⊆ role
  permissions`, `expires_at`, `revoked_at`, `SHA-256`, `last_used_at`, revocation triggers;
  `Effective permission = role permission ∩ token ability`. 
- **CSRF** `ValidateCSRFToken`, `XSRF-TOKEN`, `X-XSRF-TOKEN`, `Sec-Fetch-Site`, token
  echo; no state-changing GET; `419`, `CSRF`, `SameSite`, `Secure`, `HttpOnly`. Webhooks
  CSRF-exempt but `X-Signature`; bearer clients no cookies no CSRF. `Signed URL`
  `X-Signature`. 
- **Registration** `email_verified_at` `60m`, `single`, `SHA-256`; `EmailVerified`,
  `UserRegistered`, `VerificationSubmitted` no auto-membership; `auth.RequireVerifiedEmail`;
  `membership` `email_verified`. **Consent at registration** `privacy_policy`, `terms`,
  `policy_version`, `CONSENT_REQUIRED`, `CONSENT`. `user_consents` append-only
  `privacy-policy-requirements.md`. 

### 2.2 Authorization + scope + maker-checker + audit (PA-22, PA-24; `access-control`; framework `authorization`)

- `policies/` `auth.Ability`, `auth.GuestAbility`, `auth.Allow`, `auth.Deny`,
  `auth.DenyAsNotFound`, `auth.DenyWithStatus`, `auth.Authorize`, `auth.Can`,
  `auth.AuthorizeFor`, `auth.Allows`, `models.CurrentUser`, `web.Fail`. `form.Authorize`.
  **No `auth.Result`.** `identity.Can(ctx, user, permission, scope)`; `scope` `{type,
  department_id, chapter_id, resource_id}`. **Deny by default; least privilege; no
  `IsAdmin`; no wildcard `*.*`; server recheck.** `hidden buttons` cosmetic. 
- **Role + scope + ownership** `roles`, `permissions`, `role_permissions`,
  `role_assignments`, `scope_type` `global`,`department`,(`chapter` § conflict),
  `department_id`,(`chapter_id`), `starts_at`, `expires_at`, `granted_by`; `scope_type`
  global vs department; checked-in `models.ScopeGlobal`,`models.ScopeDepartment`. 
  `role_permissions`. `role.assign`, `role.manage`, `role.view`; **role inheritance
  explicit**; can't self-grant; can't grant permission caller lacks; can't escalate scope;
  `granted_by`, `user_id`, `role_id`, `id`, `scope`, `expires_at`, `starts_at` server-set;
  `role_assignments` uniqueness `NULLS NOT DISTINCT`. **Department scope** `department_id`;
  **chapter scope** `chapter_id` (checked-in conflict); **resource ownership**
  `record.user_id`, `posted_by`, `author`, `applicant`, `owner`, `recruiter`, `job.
  posted_by`, `job.company_id`, `nominee`, `nominator`, `reporter`, `subject`, `complainant`,
  `conversation_members`, `event_registration`, `chapter`, `group`, `participant`, 
  `election`, `voter`, `candidate`, `membership`, `card`, `donation`, `pledge`, `receipt`,
  `report`, `content`, `revision`, `menu`, `media`, `session`, `match`, `programme`. 
- **Conditional** `membership`, `verification`, `email`, `mfa`, `consent`, `block`, `rate`,
  `idempotency`, `threshold`, `approval`, `scope`, `session`, `state`, `capacity`, `window`,
  `fund`, `period`, `journal`, `audit`, `retention`, `recency`, `term`, `expiry`. 
- **Maker-checker `MC`.** `created_by != approved_by`; no preparer/reviewer/adjusted
  self-approval; `approvals`, `approval_policies`; `approval_level` `n` requires `n-1`;
  `rejection`, `returned`, `re-submission`, `reason`. Finance BR-FIN-015 + baseline §4.2;
  `MAKER_CHECKER_VIOLATION`, `MAKER_CHECKER_SELF_APPROVAL`, `SELF_REVIEW_FORBIDDEN`,
  `SELF_MODERATION_FORBIDDEN`, `CONFLICT_OF_INTEREST`, `ELECTION_BOARD_CONFLICT`. Verification
  BR-MEM-006 + V9 + BR-MEM-022; `membership.review`,`membership.verify`, `membership.
  escalate`,`membership.reassign`,`membership.appeal.decide`, `membership.approve`,
  `verification.review`,`verification.decide`. CMS `cms.author` `cms.review` `cms.publish`;
  `cms.*.publish`. Recognition `nomination_reviews`. Scholarship `applicant_relative`.
  Election verifier ≠ candidate; election board + audit committee can't include candidates;
  verifier can't be preparer; results verifier + publisher separation. Admin `data_
  correction`, `access_grant`, `policy_exception`. **`identity` recovery separation `DEC-05`;
  `identity.mfa.reset`.** 
- **Temporary elevated access** `starts_at`,`expires_at`,`granted_by`, reason, audit,
  short-lived break-glass; expired can't; scope can't forge; `RoleRevoked`; revocation
  immediate; committee `expires_at=term_end`. **Suspension + revocation.** 
- **Audit** `audit_logs`, `audit_log_seals`, `user_security_events`, `membership_history`,
  `PA-24`, `PA-24-005`, `PA-24-006`, `x-audit`, `audit.view`, `audit.export`, `audit_
  chain_broken`, `AuditSealCreated`, `SEV`. `audit_logs` append-only; app DB `INSERT` +
  `SELECT` only; no UPDATE/DELETE; **no `audit.mutate`**; `hash_previous`; `hash_current
  = SHA-256(previous_hash || canonical(row))`; `audit_log_seals` daily; `request_id` =
  `X-Request-Id`; `before`/`after`; `reason`; `approval_reference`; `source`; `ip`;
  `user_agent`; `actor_id` `int64`; `auditable_type`; `auditable_id`; `occurred_at`. 
  **No secrets** incl. passwords, token values, TOTP, recovery, card, verification bytes,
  ballot choices, confidential payloads, IP addresses *of other users* in output; 
  **denied privileged actions audited**; mutations in same transaction. Super admin can't
  delete, can't disable auditing, can't edit sealed ranges; `audit` `retention`. 
- **`user_security_events`.** `login_*`, `password`, `mfa`, `session`, `consent`, `export`,
  `deletion`, `identity.*`, `suspicious`, `SECURITY`, `SESSION_REVOKED`, `user_agent`, `ip`
  `user_id` own; append-only. 

### 2.3 Validation + output encoding + injection + headers (baseline §13.1.4–6; NFR-06; PA-22; framework `requests`,`middleware`,`validation`,`rendering` references)

- **Typed validation** `r.Validate`, `r.Query`, `r.Bind`, `validation.For`, `rule.*`,
  `rule.Required`, `rule.Email`, `rule.Min`, `rule.Max`, `rule.Confirmed`, `rule.Unique`
  via `model.Unique`, `rule` `transform`, closed enums `snake_case`, `numeric`, `uuid`,
  `money` string + `numeric.Decimal`, `Decimal`, `IDOR` reject, `VALIDATION_FAILED`
  `details.errors`, `UNSUPPORTED_MEDIA_TYPE`, `PAYLOAD_TOO_LARGE`, `422`, `415`, `413`.
  `transform:"lowercase"`. **No mass assignment**; server-set fields not accepted; can't
  trust `user_id`,`role`,`scope`,`status`,`amount`,`currency`,`exchange_rate`,`policy_
  version`,`granted`,`withdrawn`,`created_by`,`approved_by`,`reviewer`,`approver`,`nominee`,
  `nominator`,`reporter`,`subject`,`owner`,`recipient`,`donor`,`actor`,`actor_id`,`provider`,
  `provider_event_id`,`provider_transaction_id`,`receipt`,`checksum`,`evidence`,`academic`,
  `membership`,`election`,`ballot`,`vote`,`score`,`note`,`reason`,`approval`,`approval_
  level`,`threshold`,`approval_policy`,`campaign`,`pledge`,`scholarship`,`event`,`chapter`,
  `department`,`fund`,`account`,`period`,`session`,`mfa`,`consent`,`retention`,`export`,
  `deletion`,`recovery`,`recovery_code`,`remember`,`remember_token`,`otp`,`challenge`,
  `signature`,`nonce`,`idempotency`,`request_id`,`ip`,`user_agent`,`origin`,`referrer`,
  `canonical`,`redirect`,`callback`,`return_url`,`cancel_url`,`webhook`,`metadata`. 
- **SQL injection prevention** framework query builder `db.Query`, `db.Exec`, bound
  parameters; no string-concatenated SQL; no unsafe raw SQL; `model.*`. 
- **XSS prevention + output encoding**; server-sanitized CMS rich text `body`, allow-list;
  no raw HTML except sanitised CMS; `custom_html` sanitised; no unsafe URLs; `URL`
  validation; no `javascript:`; `data:` restrictions; `img` safe; `alt`; `safe` rendering;
  React escaping; `Content-Security-Policy`, `frame-ancestors`, `X-Content-Type-Options`,
  `nosniff`, `Referrer-Policy`, `CSP`, `X-Frame-Options`, `Permissions-Policy`, `SRI`
  where relevant. `MENTION` renders safe; `HASHTAG` normalised; `LINK` preview safe;
  `TITLE`,`SLUG`,`META` escaped; SEO `meta_title` `meta_description` `canonical` `robots`
  `og` safe; `SITEMAP`,`RSS`,`structured data` only `published`. `notification` rendering
  only declared keys `BR-NOT-011`; no sensitive `BR-NOT-012`. 
- **CSRF** §2.1; **CSRF on `web`;** `ValidateCSRFToken`. `Sec-Fetch-Site`. 
- **Security headers + transport** TLS `HSTS` production; `Secure`; `__Host-`; `SameSite`;
  `HttpOnly`; `Cache-Control: no-store` authenticated + signed; `noindex` removed pages;
  `cms_redirects`. `trusted proxies`. `X-Request-Id`. `request_id`. 
- **Rate limiting** `middleware.ThrottlePerMinute`, `ThrottlePerSecond`, `ThrottlePerHour`,
  `ThrottlePerDay`, `ThrottlePer`, `.WithBucket`, `.WithLimits`, `.WithKey`, `.Globally`,
  `middleware.Throttle{}`; `rate.Attempt`, `rate.PerMinute`, `rate.PerDay`, `rate.PerHour`,
  `rate.PerSecond`, `rate.Check`, `rate.Hit`, `rate.Clear`, `*rate.TooManyAttemptsError.
  On`, `RATE_LIMITED`, `429`, `Retry-After`, `X-RateLimit-Limit`, `X-RateLimit-Remaining`;
  api `auth`,`registration`,`content`,`messaging`,`payments`,`exports`,`search`,`public-
  read`, `webhook`; per-user + per-IP + per-bucket; **no enumeration**; **Rate limiting
  isn't authorization.** `429` `details.retry_after`. 
- **Idempotency** `Idempotency-Key`, `idempotency_keys`, `(user_id, key, request_hash,
  response_status, response_body)`, `24h`, `IDEMPOTENCY_KEY_REUSED`, `DUPLICATE_PAYMENT_
  EVENT`, `Idempotent replay`, `provider_event_id`, `payment` `webhook`, event
  registration, verification, membership, election, finance, certificate, disbursement. 

### 2.4 Encryption + private storage + signed URLs + secure files (baseline §13.1.9–12, §9 Documents; `docs/encryption`,`filesystem`,`urls`; `BR-MED`; api-conventions §7)

- **`crypt`** AES-256 + MAC; `crypt.EncryptString`, `crypt.DecryptString`, `crypt.Encrypt`,
  `crypt.Decrypt`, `crypt.Encrypted[T]`, `crypt.NewEncrypted`, `UsesPreviousKey`; failed
  MAC/decrypt rejected. `APP_KEY`, `APP_PREVIOUS_KEYS`, `APP_CIPHER` (`AES-256-CBC`
  default; `AES-128-CBC`,`AES-128-GCM`,`AES-256-GCM`; key generation `laravel key:
  generate`; rotation; re-encrypt columns; can't change cipher w/o incompatibility; no
  querying encrypted columns by value; `json:"-"`. Framework encrypts cookies + sessions;
  `APP_KEY` signs `SignedRoute`, `TemporarySignedRoute`, `TemporarySignedRouteUntil`,
  `middleware.ValidateSignature`, verification + reset links; `APP_SIGNED_URL_IGNORE`;
  `urls.ErrExpired`, `urls.ErrInvalidSignature`. 
- **Encryption in transit + at rest** TLS HSTS; DB + S3 encryption; backups encrypted;
  secrets management env `I-07`; no secrets in code, docs, logs, commits, fixtures, audit,
  CMS, notification, API response; **no secrets in prompts/docs** per knowledge-manager
  rules; `password`, `token`, `card`, `bank`, `national_id`, `student_id`, `verification`
  `evidence`, `medical`, `DoB`, `address`, `phone`, `email`, `IP`, `user_agent` handled per
  visibility + retention; **`encryption` doesn't replace `private` + `authorization`.** 
- **Private object storage.** S3-compatible `storage` disk; private `disk`; generated
  object key; sanitized `original_name`; `checksum`; no permanent URL for sensitive;
  `visibility=public` only allowed `public`; `confidential` `private`; `storage.TemporaryURL`
  (5m verification + academic; `302`; `Cache-Control no-store`); `storage.TemporaryUploadURL`
  not used for sensitive unless policy + scan; `middleware.ValidateSignature`; 
  **API `POST …/download`** `api-conventions` §7; `authorize`; `audit` `confidential`
  downloads; `source` `purpose`. **No sensitive file URL persisted** (BR-MED-004; 
  membership BR-MEM-008; verification `signed` `download`; CMS `cms.preview` `signed`; 
  event `QR` hashed + public read verification; `receipt` verification code public shows
  non-sensitive; `membership_card` QR public shows non-sensitive only). 
- **Secure file upload validation.** `media_assets`, `verification_evidence`,
  `academic_documents`, `post_media`, `message_attachments`, `profile_photo`, `media_*`,
  `event` `gallery`, `job` `resume`, `account recovery` evidence, `cms` media, `event`
  `certificate`, `donation` `receipt`, `scholarship` evidence. Checks: `extension
  allow-list`, `MIME` `Content-Type` check + `magic bytes`, `server-side MIME sniffing`,
  `size` per-feature `Verification evidence PDF/JPG/PNG 10MB ×8`, `Academic document
  PDF/JPG/PNG 10MB`, `Profile photo JPG/PNG/WebP 5MB`, `Message attachment
  images/PDF/DOCX/XLSX/PPTX 25MB ×5`, `CMS per setting`, `Message` `executables + archives
  rejected`, `SVG` rejected user uploads, `SVG` staff sanitised, `quarantined` `virus
  scan`, `malware`, `status`, `checksum` `SHA-256`, `dedupe`, `image re-encoded`, 
  `dimensions`, `EXIF` strip incl `GPS`, `original` immutable + `derivatives`, `retention`
  `30d` `media`, `MEDIA_IN_USE`, `MEDIA_TYPE_REJECTED`, `MEDIA_TOO_LARGE`,
  `MEDIA_QUARANTINED`, `UNSUPPORTED_MEDIA_TYPE`, `PAYLOAD_TOO_LARGE`. **No
  verification evidence in public.** `Filenames sanitized`. 
- **Confidential boundaries** `BR-MEM-008`, `BR-ACA`, `BR-MEM`, baseline §13.2, `BR-COM-
  003`, `BR-COM-012`, `BR-MED`, `BR-NOT-012`. Verification evidence downloads list
  `applicant`, `assigned_reviewer`, `membership.review`, `membership.verify`, `auditor`,
  verification authority, assigned reviewers with `membership.review`, account recovery
  evidence purge; not public/profile/search/CMS/notification/event/finance; `community.
  profile.inspect` doesn't confer `verification` evidence. 

### 2.5 Payments + webhooks + reconciliation + financial controls (PA-14/15/16/17/25; `docs/03-domain/finance`; `integration-architecture`; `BR-FIN`; `DEC-07`,`DEC-12`; baseline §3.4 + §9.2 + §13 + §14)

- **`PaymentProvider`.** Interface `Name`, `CreateIntent`, `Refund`, `ParseWebhook`,
  `FetchSettlement`; `IntentRequest`, `Intent`, `RefundRequest`, `RefundResult`, `Event`
  `ProviderEventID`, `ProviderTxnID`, `Reference`, `AmountMinor`, `Currency`, `OccurredAt`,
  `Raw`, `Kind` `payment_succeeded`,`payment_failed`,`refund_succeeded`,`dispute_opened`.
  Adapters `sandbox`, `sslcommerz`, `stripe`, others; `DEC-12 (provisional)`; provider
  names data `payment_intents.provider`. **Provider not source of truth; PAAN ledger
  authoritative.** **Provider-hosted checkout or compliant tokenization; no PAN/CVV;
  card data never in PAAN;** `provider` refs `provider_intent_id`, `provider_transaction_
  id`, non-sensitive `metadata`. 
- **Payment intent.** Server-computed `amount`, `currency`, `base`, `exchange`, `reference`;
  **client can't supply amounts**; match originating `donation`,`event registration`,
  `membership renewal`,`pledge installment`, `scholarship`, `event`; `CURRENCY_
  UNSUPPORTED`, `PAYMENT_FAILED`; `failed`, `expired`, `cancelled`, `pending`, `succeeded`;
  `payment_intents`, `payment_transactions`, `payment_refunds`; `payment` retries; one
  `succeeded` per purpose; duplicate success returns existing. `exchange_rates`, `currency`
  `ISO-4217`, BDT base `amount_base`, `original`, `exchange_rate`, `base_amount`; no
  `float`; `numeric.Decimal`. `refund` `amount ≤ captured - prior`. `event` `refund
  override` separate; `finance.refund.approve`. `donation` `is_anonymous`, `DEC-06`. 
- **Webhook verification.** `POST /donations/webhooks/{provider}`; `X-Signature`. **Verify
  raw-body `X-Signature` `signature` against provider secret *before* parsing business
  fields.** `PaymentProvider.ParseWebhook`, `ErrInvalidSignature`; `WEBHOOK_SIGNATURE_
  INVALID` `401`; `critical` `user_security_events`, `audit`. **Duplicate webhook
  protection** `payment_webhook_events`, `UNIQUE(provider, provider_event_id)`, 
  `status=duplicate`, `DUPLICATE_PAYMENT_EVENT`, `IDEMPOTENCY_KEY_REUSED`, `Idempotency`;
  replay returns `200` no duplicate income; reorder safe; out-of-order `webhook arrives
  before intent commits` retry lookup `provider_intent_id`; unresolved `failed` + alert;
  `PaymentSucceeded`, `PaymentFailed`, `PaymentExpired`, `PaymentRefunded`, 
  `PaymentPartiallyRefunded`, `DonationReceived`, `DonationRefunded`, `event`; `async`
  `verified webhook` + `reconciliation`, **no payment confirmation from browser success
  redirect** (BR-FIN-031; baseline §9.2; `Payment success page redirect` no). 
- **Ledger integrity.** Every financial effect `journal_entries` + `journal_entry_lines`
  `≥2`, `debit=credit`, `total_debit=total_credit`, `non-negative`, `one-sided`, BDT,
  `FX`, `source`, `source_id`, `source_type`, `purpose`, `membership_fee`, `donation`,
  `event`, `membership`, `refund`, `adjustment`, `scholarship_award`, `event_income`,
  `transfer`, `expense`, `income`, `fiscal_period`, `chapter`, `department`, `fund`. 
  **INV-01..INV-10**; `journal_entries` `draft`,`pending_approval`,`approved`,`posted`,
  `rejected`,`reversed`; only `posted` affects balances; `posted` immutable + lines
  immutable; DB triggers `journal_entries_posted_immutable`, `journal_entry_lines_
  posted_immutable`, `journal_entries_one_sided`; corrections `reversal` + correcting;
  `reversal` mirrors; `reversal-of-reversal` forbidden; `reversing_entry_id`; `reversal_
  of_entry_id`; `JE-2026-000123`, `TX-2026-000123` sequential `gaps none`; `entry` `posted`
  only in `open`/`closing` (with `finance.period.override`,`closed/locked` no); `fiscal_
  period` `open→closing→closed→locked`, `reopen` `two approvers`, `locked` no, `reason`; 
  `nightly` `trial_balance`, `ledger_imbalance`, `audit_chain_broken`; **`finance.
  posting_frozen`.** 
- **Approval workflow.** `finance.transaction.create`, `.submit`, `.review`, `.approve`,
  `.reverse`, `.review`, `.approve`, `finance.journal.*`, `finance.expense.*`, 
  `finance.budget.*`, `finance.account.*`, `finance.fund.*`, `finance.period.*`, 
  `finance.reconciliation.*`, `finance.refund.approve`, `finance.report.*`, `donation.*`,
  `pledge.*`, `fundraising.*`, `scholarship.*`. `F1..F9`, `approvals`, `approval_
  policies`, `MC`, `threshold`, `DEC-07`, `approver`, `approval_level`. **No ordinary
  administrator can edit financial records** (baseline rule 4); **auditors read-only**;
  **membership officer can't post ledger; moderator can't approve; chapter can't post/
  approve; event can create `event_income`, can't approve; `GS` can't; `CE` can't; `VA`
  can't.** `finance` `expense pay`; `disbursement`. `membership` `membership_fee`. 
- **Reconciliation + receipts + retention.** `reconciliations`, `reconciliation_items`
  `missing_in_ledger`,`missing_at_provider`,`amount_mismatch`,`fee_mismatch`,`duplicate`;
  `provider` `FetchSettlement`; `1100` clearing; `settlement` `fee` `FX`; `clearing`
  `Dr/Bank` `Cr`, `5040`, `5050`; `RECONCILIATION_INCOMPLETE`; `reconciliation` `closed`
  requires no unmatched; `donation_receipts` `RCPT-2026-000123` immutable sequential;
  `void` + reissue `voided`; receipt shows donor/Anonymous donor, amount, currency, date,
  campaign, `verification`; `donation_receipts` `retention`; `restricted` `fund`; `fund
  overdrawn`; `campaign.raised_amount` cache; `campaign` states; `pledge` `installments`;
  `pledge.fulfilled`; `overdue`,`waived`,`defaulted`,`overpayment`; `scholarship` 
  `restricted`; `scholarship` `5030`,`5020`,`4030`,`4021`,`4020`,`4000`,`4010`,`1100`,
  `1010`,`1000`,`2100`,`2200`,`1200`,`1300`,`2000`,`3000`,`3010`,`5000`,`5010`,`5040`,
  `5050`. **Retention** posted + receipts permanent; drafts `24m`; anonymised donor only
  where law permits; `donor_user_id` `tombstone`; `no secret`. `report_exports` `7d`. 

### 2.6 Data lifecycle + retention + privacy + consent + export + deletion (baseline §13.2; PA-06, PA-24; `identity`; `community`; `privacy-policy-requirements.md`; `retention`; `DEC-11`,`DEC-06`,`DEC-01`,`DEC-02`,`DEC-03`,`DEC-09`,`DEC-10`,`DEC-12`.)

- **Consent** `user_consents`, keys `privacy_policy`,`terms`,`directory_publication`,
  `marketing_email`, `story_consent`, `media_album_items.consent_confirmed`, 
  `success_stories`, `featured_profiles`, `recruiter`, `event`, `membership`, `verification`,
  `academic`, `policy_version`, `granted`, `granted_at`, `withdrawn_at`. `CONSENT_REQUIRED`.
  `DIRECTORY_CONSENT_REQUIRED`. **Privacy policy + terms acceptance.** `CMS page_type
  legal`. **Consent withdrawal** `withdrawn_at`, no deletion; `directory` removal + reindex
  + cache purge; `marketing_email` `email_suppressions` `unsubscribe`, `opt out`, `send
  time` check; `story_consent` unpublish immediate + cache purge; `media` takedown; 
  `featured_profiles` removed; `recruiter` sharing only per application; `re-policy`
  `policy_version` fresh `privacy_policy`,`terms`. **Member correction** `community.
  profile.correct`, `profile.update.own`, `account recovery`, `academic` request,
  `membership`, `verification`, `report`, `community.profile.inspect`, `dispute`, `appeal`,
  `nomination`, `achievement`, `success story`, `retention`. 
- **Field-level protection** `visibility.Apply`, `profile_visibility_settings`. `public`,
  `verified_members`, `connections`, `private`. Contact can't `public`. `directory_
  publication`. `membership` active. `block`. `suspended`. `deceased`. `removed`. `archived`.
  `hidden`. `quarantined`. `retention`. `cache`. `search`. `CDN`. `no-store`. 
- **Export** `data_export_requests`, `DataExportReady`, `EXPORT_NOT_READY`, `requested`
  `processing` `ready` `expired` `failed`, `30d`, `auto-delete 7d`, `private`, `JSON`
  `attachments manifest`, `machine-readable`, per-domain slices, `retention`, `RATE`
  `exports`, `report_exports`, `report.export`, `audit.export`, `event.attendee.export`,
  `masked`, `scope`. **No secrets**; verification evidence inclusion policy; `payment`
  `card` no; `ballot` no; `messaging` policy; `confidential` policy; `failed` `retry`;
  `partial` `deleted`. 
- **Account deletion** `account_deletion_requests`, `identity.user.delete`, `requested`
  `blocked`, `scheduled`, `completed`, `cancelled`, `blocked_reason`, `scheduled_for`, 
  `retention_decision`, `system_settings.account.deletion_grace_days`, `DELETION_BLOCKED`,
  `AccountDeletionRequested`, `AccountDeletionCompleted`, `AccountDeletionCancelled`. 
  Blocking `open financial obligation`, `open disciplinary`, `active elected office`, 
  `verification`, `membership`, `pledge`, `payment`, `scholarship`, `event`, `chapter`,
  `election`. **Anonymise `name`,`display_name`,`email` tombstone, `phone` null, 
  profile contact, `user`; remove credentials, sessions, MFA, marketing consent; 
  retain finance, audit, membership history, verification decision, alumni id per
  retention**; `membership` `alumni_id` permanent never reissued; `donor`, `receipt`,
  `ledger`, `election`, `audit`, `academic` `retention`. `deceased`. 
- **Retention** per data class in `privacy-policy-requirements.md`; baseline `PA-24-005`;
  `BR-GOV-041`; `BR-CAR-014`; `BR-EVT-024`; `BR-COM-039`; `BR-MEM`, `BR-ACA`, `BR-FIN`,
  `BR-REC`, `BR-GOV`, `BR-NOT`, `identity`. Backups `backup-recovery` + `PA-24`. No
  hard-delete `audit`, `posted`, `receipt`, `membership_history`, `ballot`, `results`
  except constitutional `ballot` purge + count summary + hashes `BR-GOV-019`. 

---

## 3. Domain threat models

### 3.1 Identity (PA-02, PA-22; `identity.md`; `authentication.md`; `access-control`; NFR-06)

**Scope.** Registration, email verification, login, logout, password reset, account
recovery, MFA, sessions, OAuth, account status, role assignment interaction, consent
capture, session revocation, security events. **Registration never grants verified alumni
status.**

**Assets at risk.** §1.1 credentials; `users`, `user_credentials`, `user_mfa_methods`, 
`user_sessions`, framework `sessions`, `user_security_events`, `user_consents`, `roles`,
`permissions`, `role_assignments`, `password reset`, `email verification`, `OAuth` links,
`personal_access_tokens`, `remember`, `session id`, `XSRF`, `MFA recovery`, `email`,
`phone`, `IP`, `user_agent`, `retention`. 

| STRIDE | Threat scenario | Concrete mitigations |
| --- | --- | --- |
| **Spoofing** | Credential stuffing; phishing reset link; session fixation; session hijack; `XSS` session theft; MFA bypass; recovery code reuse; `challenge_token` replay; OAuth `state`/CSRF confusion; `provider email` unverified auto-link; forged session id; remember-me theft; `X-XSRF-TOKEN` mismatch. | Strong bcrypt + `BCRYPT_ROUNDS`, min password 12, breached-password screening, no enumeration, uniform failures + equal timing; `auth.Regenerate`,`Invalidate`,`Destroy`; `httpOnly`,`Secure`,`SameSite=Lax`,`__Host-`; session revocation checks per request; `remember` rotation + revocation; `auth.SendResetLink` + `ResetPassword` `60m` single-use `SHA-256` + `APP_KEY`; `session revocation` `revoked_at`; `password change` revoke; MFA mandatory roles; `challenge_token`, replay `last accepted time-step`, recovery `SHA-256`, rate `5/min`, `10 failures` critical; `CSRF`, `Sec-Fetch-Site`, `XSRF`, `SameSite`, `frame-ancestors`, XSS controls §2.3; `HSTS`; `OAuth` `state`,`PKCE`, verified email; **no auto-link unverified**; `MC` recovery. **Login throttling** BR-IDN-006 + api `auth`. |
| **Tampering** | Forging `users.status`, `membership`, `roles`, `scope`, `policy_version`, `consent`, `granted`, `withdrawn`, `mfa`, `session`, `email_verified_at`, `user_id`, `actor_id`, `created_by`, `approved_by`, `request_id`, `ip`, `user_agent`, `reason`, `role`, `scope`, `expires_at`, `starts_at`, `granted_by`; `XSS`; `SQLi`; `CSRF`. | `mass assignment`, `r.Validate`, `uuid`, `int64`, server-set fields; `policies.UpdateUser`, `policies.ManageRoles`, `policies.AssignRole`, `policies.UpdatePassword`, `policies.ResetMFA`, `policies.ManageSettings`; `identity.Can`, `role_permissions`; `audit_logs`; `user_consents` append-only `ConsentGranted`,`ConsentWithdrawn`; `user_security_events` append-only; session + `CSRF` + `XSS` + `SQLi`. `verification` separate `membership.verify`. `X-Request-Id`. |
| **Repudiation** | User denies reset/password change/MFA/session revocation/consent/export/deletion/role change; admin denies suspension; login claims. | `user_security_events`, `audit_logs`, `request_id`, `ip`, `user_agent`, `password_reset`, `password_changed`, `identity.password_changed`, `identity.email_verified`, `identity.account_suspended`, `identity.user.suspend`, `identity.user.reinstate`, `identity.user.delete`, `identity.mfa.reset`, `identity.session.revoke`, `session.revoke`, `ConsentGranted`, `ConsentWithdrawn`, `RoleAssigned`, `RoleRevoked`, `UserSuspended`, `UserReinstated`, `AccountDeletion*`, `DataExportReady`, `security event` append-only; email notice on `PasswordChanged`, password reset complete, MFA change, session revocation where policy; `audit` `before`/`after`. **No secrets.** |
| **Information disclosure** | Account enumeration; `private` profile leak; `IP` of other users; `user_security_events` payload; token/hash/secret leakage; `password`, `MFA`, `session`, `recovery`, `API token`, `provider`, `APP_KEY` in logs/docs/fixtures/audit/response; `email` `phone` `address`, verification status reveal; `user_consents` history; `role` `scope`, `setting`, `secrets`. | `404`, `202`, generic responses; `profile.view.own`, `profile` projection; `private`, `confidential`; no `user` fields serialized `json:"-"`; no `password`, `remember`, `token`, `TOTP`, `recovery`, `IP`, `user_agent` output; `no secrets in audit`; `setting.manage` can't read env secrets; `MFA` can't disable `mfa_required`. `session` own only. `membership` status not `private`. `CSP`. `no-store`. `TLS`. |
| **Denial of service** | Login brute force + lockout abuse; reset spam; verification resend spam; registration spam; MFA spam; session spam; `XSS`/`SQLi` DoS; outbox `messaging`; remember-me churn; huge payloads; `DoS` `RATE`. | `rate` tiers `auth`,`registration`,`verification-resend`, `login`, `password reset`, `messaging` no; `RATE_LIMITED`, `429`, `Retry-After`, lockout; `payload`, `validation`, `pagination`, `session` `idle`, `absolute`, `revocation`, queue retry `BR-NOT`, `RPO`, monitoring; `no enumeration` doesn't reveal. `middleware.Throttle*`. Lockout can't permanently lock user; `suspicious` `audit`. `RATE`. **Availability** NFR-01 + incident. |
| **Elevation of privilege** | `role.assign`, `role.manage` self-grant; `user.suspend`, `identity.user.reinstate`, `identity.user.delete`, `identity.mfa.reset`, `session.revoke`, `setting.manage`, `setting.view`, `role.view`, `audit`, `report`, `membership`, `verification`, `finance`, `election`, `cms`, `chapter`, `event`, `community`, `job`, `scholarship`, `nomination`, `achievement`, `notification`, `announcement`, `newsletter`, `payment`, `webhook`, `outbox`, `schedule`, `backup`, `recovery`, `retention`, `export`, `deletion`, `consent`, `policy_version`, `scope`, `department`, `chapter`, `resource`, `owner`, `recruiter`, `applicant`, `nominator`, `nominee`, `reporter`, `subject`, `reviewer`, `approver`, `preparer`, `creator`, `admin`, `owner`. `membership_verify`. | Deny default; `role_permissions`; no wildcard; `role.assign` can't grant permission caller doesn't hold; can't self-escalate; can't exceed scope; `role` `expires_at`,`starts_at`,`granted_by`; `LAST_PLATFORM_OWNER`, `MFA_REQUIRED_FOR_ROLE`, `MFA`; `session revocation`; `membership` can't grant; registration no privilege; `OAuth` no `role` claim trusted; `suspended`,`deleted`; audit denied + `user_security_events`. `identity.Can`. **Office doesn't confer.** |

**Residual risks.** Phishing + social engineering; user device compromise; shared
remember-me; session id theft pre-revocation; lockout `DoS`; MFA recovery process human
error; unprotected `APP_KEY`; OAuth provider compromise; breached-password provider
availability; email provider compromise `PasswordChanged` notice not delivered; 
**framework beta** `auth` behaviour verification required (ADR-002); **consent storage
checked-in** `user_consents` `UNIQUE` + `consent_key` conflicts (`access-control` §10);
**scaffold** `user_mfa_methods`, `user_login_attempts`, `user_sessions` `revoked_at`,
`roles.requires_mfa`, `personal_access_tokens`, `account_recovery_requests`,
`data_export_requests`, `account_deletion_requests` not yet in checked-in migration. 
**Account recovery** `DEC-05`,`DEC-04`. **Policy version** `policy_version[20]` conflict
with policy version scheme; legal review. 

### 3.2 Verification + documents (PA-03, PA-04; `membership.md`,`academic.md`,`access-control`; baseline §13.2; BR-MEM, BR-ACA; `DEC-04`,`DEC-05`)

**Scope.** Academic registry, verification cases, evidence upload/download, academic
records + sources + documents, review + escalation + appeal + duplicate + resubmission,
academic verification channel. 

**Assets at risk.** §1.1 verification evidence; `student_identifier`, `national_id`,
`student_id`, `transcript`, `certificate`, `photo`, `checksum`, `evidence_type`, 
`manual_reference`, `academic`, `department`, `degree`, `cohort`, `graduation_year`, 
`academic_record`, `academic_document`, `source`, `source_type`, `review`, `reviewer`, 
`decision`, `reason`, `appeal`, `membership`, `alumni_id`, `card`. 

| STRIDE | Threat scenario | Concrete mitigations |
| --- | --- | --- |
| **Spoofing** | Applicant claims another's `student_identifier`, `national_id`, name, academic record; forged evidence; forged `manual_reference`; impersonation; duplicate identity; alumni ID forgery; fake `verified`; `reviewer` forgery; `granted_by`, `created_by`, `submitted_by`, `applicant`, `user_id`, `department_id`, `scope`. | `identity` separation; `verification` requires evidence + identity-bearing `student ID`,`national ID`,`equivalent`, linked `academic_record`, verified email + membership checks; `membership` `duplicate detection` on `(department_id,student_identifier)`, normalised name + graduation, name + email/phone; `duplicate_candidates`, `duplicate_flag`, `SELF`, `fraud`, no auto-merge, human `duplicate resolution` `distinct_person`,`merged`,`fraud_confirmed`; `membership.import_verified` `MC`, batch; `alumni_id` server `alumni_id_sequence` `UNIQUE`, permanent never reissued `DEC-03`; verification source `academic_record_sources` `source_type`, verified `academic`; **no unauthorized scraping / no unofficial academic database access** `BR-ACA`, `BR-MEM`. `scope`. |
| **Tampering** | Tamper evidence bytes, `checksum`, `evidence_type`, `manual_reference`, `uploaded_at`, `assigned_reviewer`, `review` `note`, `decision`, `reason`, `rejection`, `appeal`, `rejected→resubmitted`, `case` `history`, `membership` `verified`, `academic` `verified`, `department`, `graduation`, `student_id`, `name`. | `checksum` `SHA-256`; private immutable `media_asset`; `confidential`; `evidence` checksummed; named transitions `draft→submitted→under_review→verified/rejected`, `info_requested`, `escalated`, `appealed`, `resubmitted`, `withdrawn`, `rejected`; `membership` `M`,`V`, `M1`,`M2`,`M3`,`M4`, `V1..V13`, `M5..M12`. **Resubmission creates new case `previous_case_id`; original case + evidence + reviews + decision intact.** Rejection `reason`. `academic` verification named `A1..A9`, verified `disputed`, `invalidated`, `rejected`, reason. `academic.record.manage`, `academic.record.verify`, `academic.record.dispute`, `academic.record.invalidate`, `academic.record.manage.global`. `audit`. `membership_history`. `MC`. Can't silently edit `verified`. `verification` `reviewer` `note`. `review` `assigned`. `reviewer` `reviewer_id`. `membership` `reviewer`. `timestamp`. |
| **Repudiation** | Applicant denies submission; reviewer denies claim + info request + escalation + rejection + approval + `reviewer id`, `timestamp`, `reason`; admin denies `academic` `invalidate`; `appeal`. | `verification_reviews`, `reviewer`, `decision`, `decision_timestamp`, `reason`, `audit`, `VerificationSubmitted`, `VerificationUnderReview`, `VerificationInfoRequested`, `VerificationInfoProvided`, `VerificationEscalated`, `AlumniVerified`, `VerificationRejected`, `VerificationAppealed`, `AppealGranted`, `AppealUpheld`, `VerificationResubmitted`, `VerificationWithdrawn`, `AcademicRecord*`, `membership_activated`, `membership_suspended`, `membership_verified`, event + `request_id`. Reviewer id + timestamp per decision `BR-MEM-005`. `membership_appeals`. **Never mutate original.** `audit`. |
| **Information disclosure** | **Verification evidence leaks into public profile / directory / search / CMS / messaging / notifications / exports / logs / audit;** `student_identifier`,`national_id`,`student_id`, `checksum`, `evidence`, `transcript`, `certificate`, `scan`, `document`, `photo`, `manual`, `source`, `academic`, `review` `note`, `reason`, `duplicate`, `email`, `phone`, `address`, `DoB`, `national`, `IP`. | **Verification evidence separate access boundary** baseline §13.2; `media_assets.visibility=confidential`; private storage; `evidence` only `applicant`, `assigned_reviewer`, `membership.review`, `membership.verify`, `auditor`, `verification` authority; audit on every download; `storage.TemporaryURL`, `middleware.ValidateSignature`, `Cache-Control`, `expires`, `5m`, `no persisted signed URL`; `CONSENT` public fields can't include evidence; `profile` `private`,`confidential`; `search` `BR-COM-005`,`BR-MEM`; `BR-NOT-012`; `no secrets in logs`. `retention`. `community.profile.inspect`. `public profile` output `PA-01-004`. `public directory`. |
| **Denial of service** | Evidence upload spam; oversized files; hostile file; 8 per case; repeated resubmission; verification queue flooding; repeated reassign; escalation flooding; appeal; `RATE`, `queue` `SKIP LOCKED`; reviewer `workload`. | Per-feature `size`,`MIME`,`count`, `VERIFICATION_EVIDENCE_REQUIRED`,`VERIFICATION_ALREADY_OPEN`, `RATE` `content`, `payload`, `quarantine`, `malware`; `SKIP LOCKED`, `assigned`, `queue`, `reviewer`, `reassign`, `scope`, `department`, `retention`; `rate`. `membership` `duplicate`. `retention`. `monitor`. `audit`. `no auto-reject`. |
| **Elevation of privilege** | `membership.review`,`membership.verify`,`membership.escalate`,`membership.reassign`,`membership.appeal.decide`,`membership.approve`,`membership.create`, `membership.import_verified`, `membership.record_deceased`, `membership.revoke`, `membership.suspend`, `membership.reinstate`, `membership.renew`, `membership.card.issue`, `membership.type.manage`, `membership.manage`, `membership.resign`, `academic.record.*`, `verification.*`. `DEC-04`. `department` `chapter` `scope`. | Only `membership.verify` (= `verification.decide`) may decide; `membership.review` can't; `SELF_REVIEW_FORBIDDEN`; can't review own; can't review if previously `appealed`; can't review `applicant relative`; escalated committee two members one not escalator; verifier quorum; `membership.reassign`; `membership` `department` scope `DEC-05`; `DC`,`MO`,`SA`,`PO`,`AU`,`GS`. `membership.verify`. `membership` `fraud` `MC`. **Only verification authority.** `academic` `scope`. `role` `expires`. `audit`. |

**Residual risks.** Wrong-but-plausible documents; authorized reviewer error; social
engineering a member officer; `duplicate` false positive/negative; retention conflicts;
**no authorized university academic record access** falls back `manual_review`, `manual
document review`, `BR-MEM-009`, baseline PA-04 `DEC-04`, `DEC-05`; **checked-in scaffold**
`verification_evidence` `media_asset_id` `manual_reference`, `academic_documents`,
`academic_records`, `alumni_profiles`, `membership` `stub` not full; legal review of
verification retention + data-sharing `DEC`; `UNIQUE` evidence `checksum`. 

### 3.3 Directory + profile privacy (PA-06, PA-07; community; NFR-14; `DEC-11`,`DEC-06`; baseline §13.2 + PA-01-004)

**Scope.** `alumni_profiles`, per-field visibility, directory listing + search + filters,
connections, blocks, saved, consent, public output, admin inspect/correct, cache + search
index, `community` groups. 

**Assets at risk.** §1.1 member profile; `email_contact`, `phone`, `postal_address`, 
`exact_address`, `date_of_birth`, `country`, `city`, `current_employer`, `job_title`, 
`industry`, `skills`, `higher_education`, `social_links`, `professional_links`, 
`achievements`, `mentorship_availability`, `profile_photo`, `biography`, `headline`, 
`display_name`, `public_slug`, `academic`, `membership`, `consent`. 

| STRIDE | Threat scenario | Concrete mitigations |
| --- | --- | --- |
| **Spoofing** | Fake profile; impersonation; false employment; claimed achievements; `public_slug`; `display_name`; `profile_photo`; `malicious links`; `XSS`; `HTML`; `social` `URL`; `recruiter` confusion. | `membership` verification `DEC-04`; member-managed own; `community.profile.correct` admin w/ reason + member notified + audit; `profile_photo` validation + re-encode + `EXIF`; `social_links` validated URL; `safe` rendering; `public_slug` unique + `cms_redirects`, can't hijack; `XSS`. `CONSENT`. `report.create`. `CM`. No impersonation checks invented beyond `DUPLICATE`. |
| **Tampering** | Edit others' profile; change `visibility`, `consent`, `directory_publication`, `policy_version`, `field_key`, `granted`, `withdrawn`, `status`, `membership`, `scope`, `user_id`, `actor`, `created`, `updated`, `public_slug`, `display_name`, `phone`, `email`, `address`, `employment`, `education`, `skills`, `links`, `achievements`, `mentorship`, `country`, `city`, `industry`, `company`, `job`. | `profile.update.own`, `profile.visibility.manage` ownership; can't lower another member; can't raise another member; `field_key` closed; contact `email`,`phone`,`exact address`,`email_contact`,`postal_address`,`exact_address`,`date_of_birth` can't `public`; `mass assignment`; `community.profile.correct` separate `MC` + reason; `audit`. `membership` `deceased`. `retention`. `directory_publication`. `ProfileVisibilityChanged`. |
| **Repudiation** | Member denies `public`; member denies contact; admin denies `community.profile.correct`; withdrawal; `retention`. | `profile_visibility_settings`, `user_consents`, `ConsentGranted`, `ConsentWithdrawn`, `ProfileUpdated`, `ProfileVisibilityChanged`, `DirectoryConsentChanged`, `ContentReport`, `community.profile.inspect`, `community.profile.correct`, `reason`, `audit`, `request_id`, `actor`, `timestamp`. Consent append-only `withdrawn_at`, never delete. |
| **Information disclosure** | **Private/confidential field leakage; contact in directory; `email`,`phone`,`exact address`, `date_of_birth`, `national`, `student`, `evidence`, `card`, `finance`, `message`, `ballot`, `report`, `audit`, `IP`, `user_agent`, `secrets`.** `private` reads; `verified_members` to `PV`; `connections` to non-connections; `public` without `directory_publication`; `display_name`; `membership` not active; `suspended`,`expired`,`rejected`,`resigned`,`deceased`,`superseded`,`removed`,`hidden`,`archived`,`blocked`,`revoked`. Cache `CDN`, `Inertia`, `API`, `search`, `notification`, `export`, `report`, `sitemap`, `RSS`, `SEO`, `social`, `event`, `chapter`, `community`, `campaign`, `story`, `featured`, `nomination`, `achievement`, `success`, `claims`, `headline`, `employer`, `title`, `country`, `city`, `industry`, `skills`, `links`, `education`, `employment`, `avatar`, `photo`, `bio`. | **`visibility.Apply(viewer, record)`** single read path; allow-list; `public` output = `display_name`,`public_slug`, graduation year, dept short name, degree, + per-field `public`, `directory_publication`, `membership` `active`. `PV`,`VA`,`C`,`O`. `connection` `accepted`. `block`. `scope`. `membership`. `community.profile.inspect`, audited. Contact can never be `public`, never directory, never searchable/filterable, never notification, never export to member. `BR-COM-002`,`BR-COM-003`,`BR-COM-004`,`BR-COM-005`,`BR-COM-008`,`BR-COM-011`,`BR-COM-012`,`BR-COM-016`,`BR-IDN`, PA-01-004. **Public output requires explicit member `public`. `DEC-11`.** `no-store`, cache purge + reindex in same transaction. `retention`. `no secret`. |
| **Denial of service** | Search scraping; filter side-channels; `total` counts leak; cache poisoning; `DoS` `search`,`public-read`, `pagination`, `sort`, `filter`, `facet`, `wildcard`, `operator`, `injection`, `snapshot`. | `RATE` `search`,`public-read`; `q` length `2..200`, allow-listed filter/sort keys, no operators/wildcards; `pagination` totals scope; **private can't filter**; `CDN`, cache; `RATE`; `block`. `FEATURE_DISABLED`. `no enumeration`. **`404` vs `403`.** Scraping deterrence server. `retention`. `RATE`. |
| **Elevation of privilege** | `community.profile.inspect`, `community.profile.correct`, `user.view`, `report`, `audit`, `session`, `role`, `setting`, `membership`, `academic`, `finance`, `election`, `verification`, `payment`, `admin`, `owner`, `super`, `chapter`, `department`. `OFFICE`. `ADMIN`. | No office shortcut; `community.profile.inspect` + `community.profile.correct`, `audit`, `scope`, `reason`, `membership`, `email`. `user.view`. `role`. `MC`. `session`. `scope`. `RATE`. `audit`. **Super admin can't read private unless permission + `community.profile.inspect`.** |

**Residual risks.** Over-sharing `public`; `XSS` sanitizer weakness; stale `CDN` cache;
`search` projection bug; `consent` confusion; `DEC-11` legal scope; **visibility
checks missed on a listing** `architecture test`, `visibility` tests, `TC-PRF-001`,
`TC-VER-001`, `TC-CHP-001`. **Checked-in scaffold** `profile_visibility_settings`, 
`user_consents` name `consent_key`, `membership` `private` contact, `alumni_profiles` 
fields not yet fully created. Legal review. 

### 3.4 Messaging (PA-09; community BR-COM-033..039 + 040..046; `message.*`,`report.*`,`community.moderate*`; retention)

**Scope.** Direct + group conversations, members, messages, attachments, edits, deletes,
reports, moderation, blocks, retention, notification `message` safe. 

**Assets at risk.** §1.1 messaging; `message` `body`, `message_attachments`, `edited_at`,
`deleted_at`, `last_read_at`, `conversation_members`, `left_at`, `removed`, `banned`, 
`message_reports`, `content_reports`, `snapshot`, `excerpt`, `hash`, `reason`, `evidence`. 

| STRIDE | Threat scenario | Concrete mitigations |
| --- | --- | --- |
| **Spoofing** | Fake sender; send as other member; `conversation_members` injection; `user_id`,`conversation`,`sender`,`recipient`,`group`,`chapter`,`event`,`match`,`connection`,`invite`,`owner`,`admin`,`moderator`,`blocked`,`removed`,`left`. | `message.send`, `conversation_members`, `user_id`, `session`, `CSRF`, `actor`, `XSS`; `conversation` create rules `direct`, `group`, `chapter`, `event`, `match`, `membership`, `block`; `SENDER`. server `user`. `DenyAsNotFound`. `MESSAGING`. `RATE`. |
| **Tampering** | Edit others' message; `edited_at`, `deleted_at`, `removed`, `reason`, `snapshot`, `hash`, `excerpt`, `report`, `mute`, `suspension`, `ban`, `retention`, `attachment`, `checksum`, `mime`, `size`. | `message.delete.own`, `edit` within 15m own + `edited_at`; `remove` `community.moderate.decide` w/ `reason`, `removed_by_moderator`; `report` snapshot at report time, `snapshot` `hash`, `excerpt`, can't rewrite; `attachments`, `checksum`, `MIME`, scan, reject; `conversation_members` can't inject; `mass assignment`. `audit`. `messaging` transitions named. `RATE`. |
| **Repudiation** | Sender denies message/edit/delete/attachment; reporter denies report; moderator denies `remove`,`mute`,`suspension`,`ban`,`warn`,`escalate`, `reason`. | `messages`, `message_attachments`, `edited_at`, `deleted_at`, `tombstone`, `created_at`, `request_id`, `audit`, `message_reports`, `content_reports`, `reportable_type=message`, `reason`, `report` `reporter`, `moderation` `action`, `mute`, `warn`, `suspend`, `ban`, `escalate`, `Sanction`. **Message `deleted_at` + moderator `removed`, not hard-delete while reported.** `membership` `history`. |
| **Information disclosure** | Reading others' messages; `private` `confidential`; `conversation_members` bypass; `left_at`,`revoked`,`removed`,`banned`,`blocked`, `404`, `403`, `existence` leak; `report` `reporter` reveal; `subject` reading `anonymous`; `message` contents in `notification`; `IP`, `user_agent`, `metadata`, `recipient` `email`, `phone`, `name`, `address`, `consent`, `audit`; `attachment` access after `left`. | **Participant authorization** `conversation_members` `left_at IS NULL`; `DenyAsNotFound` `404`, not `403`, `MESSAGING`; `block` `CONNECTION`,`MESSAGING`, removes; `report` `reporter` hidden from `subject`, no self-report; `subject` can't read `anonymous`; `CM` can only read **reported** evidence + `report.view` scope + `audit`; `AU` `metadata` + reported; no `message` body in `notification`,`log`,`audit`,`secrets`,`retention`. `ATTACHMENT` checked per download re `membership`. `CACHE`. **No permission overrides.** `PA-09`. `CONSENT`. `RETENTION`. |
| **Denial of service** | Spam `10k`, attachment spam, link spam, `@mention`? no; repeated conversation; `RATE` `messaging`; huge `message`; `DoS`. `report` spam. `mute`,`suspension`,`ban`, `block`. | `message` `1..10,000`, `attachments ≤5 ≤25MB`, `MIME`, `RATE` `messaging`, `middleware.ThrottlePerMinute`, per-user + per-conversation; `block`; `spam`; `report` `duplicate`,`self`, `RATE`, `moderation`. `retention` `24m`. `pagination`. `RATE`. `CONTENT`. `community` `spam`. `queue`. `backpressure`. `no-store`. |
| **Elevation of privilege** | `community.moderate`, `community.moderate.decide`, `report.view`, `report.export`, `report.create`, `message.send`, `message.delete.own`, `block.manage`, `membership`, `role`, `scope`, `admin`, `owner`, `recipient`, `participant`, `reporter`, `subject`, `nominee`, `conversation` `removed`, `group` `admin`, `group` `moderator`. | `CM`, `PO`,`SA`, `DC`,`CC` scope per grant; can't read private except reported; `SELF_MODERATION_FORBIDDEN`; can't self-report; can't self-moderate; can't add/remove moderators w/o `group.manage`; `block`; `scope`. `MC`. `audit`. `retention`. |

**Residual risks.** `XSS` in message rendering; `attachment` scanner gaps; `retention`
legal conflict; `E2EE` not promised (don't claim); `screenshots` out-of-band; 
`scam` in messaging social engineering; `report` snapshot preservation; `retention`
`cold-storage`; `private` groups leaking `metadata`; **checked-in scaffold** `conversations`
etc. not yet; legal review. 

### 3.5 Finance + payments (PA-14, PA-15, PA-16, PA-17, PA-25; `finance.md`; baseline §3,§9.2,§13; BR-FIN; `DEC-01`,`DEC-06`,`DEC-07`,`DEC-08`,`DEC-12`; **highest financial integrity**)

**Scope.** Chart of accounts, funds, periods, budgets, ledger, expenses, income, 
transfers, payments, donations, pledges, fundraising, scholarships, receipts, refunds, 
reconciliation, reports, approvals, `audit`, `PaymentProvider`, `webhook`, `event`, 
`membership`, `chapter`, `department`, `fund`. 

**Assets at risk.** §1.1 financial; `numeric.Decimal`, BDT, FX, `amount`, `currency`, 
`exchange_rate`, `base_amount`, `original_amount`, `account`, `fund`, `period`, `budget`,
`line`, `entry`, `transaction`, `approval`, `policy`, `refund`, `reversal`, `correction`,
`receipt`, `donation`, `campaign`, `pledge`, `scholarship`, `provider`, `settlement`, 
`reconciliation`, `clearing`, `fee`, `FX`, `restricted`, `donor`, `recipient`, `applicant`,
`nominator`, `nominee`, `relative`, `conflict`, `retention`, `report`. 

| STRIDE | Threat scenario | Concrete mitigations |
| --- | --- | --- |
| **Spoofing** | Forge donor/payee/recipient; `user_id`,`donor_user_id`,`company`,`recipient`,`counterparty`,`reviewer`,`approver`,`creator`,`preparer`,`submitter`,`applicant`,`nominee`,`relative`,`granted_by`; fake `provider`,`provider_event_id`,`provider_transaction_id`,`provider_intent_id`,`reference`,`settlement`,`receipt`,`receipt_code`,`verification`. | `PaymentProvider` verified; `payment_intents` server refs; `X-Signature`, `signature`, `provider` secret; `provider_event_id` unique; `reconciliation`, `PaymentProvider.FetchSettlement`, `provider` `event`; `user` `session`,`MC`. `CONSENT` `donation`,`receipt`,`success`; `recruiter`. `applicant`. `RATE`. **No provider name injection.** `provider` `name`. |
| **Tampering** | **Edit posted `journal_entries`,`journal_entry_lines`,`payment`,`receipt`,`reversal`,`approval`,`budget`,`fund`,`account`,`period`,`exchange_rate`,`amount`,`currency`,`purpose`,`source`,`campaign`,`pledge`,`scholarship`,`event`,`membership`,`chapter`,`department`,`fund`.** `amount`,`credit`,`debit`,`balance`,`base`,`original`,`total`. Fraud `MC`, `role` `scope`, `expires`, `status`, `approval`, `review`, `adjust`, `override`, `unlock`, `reopen`, `reverse`, `refund`, `disburse`, `reconciliation`, `clearing`, `FX`, `fee`, `settlement`. | `INV-01..10`, `journal` immutable + DB triggers; `append-only`, `reversal` + correcting; `posted` can't `UPDATE`,`DELETE`; `corrections`, `reversing_entry_id`,`reversal_of_entry_id`, `REVERSAL_OF_REVERSAL_FORBIDDEN`, `POSTED_ENTRY_IMMUTABLE`, `UNBALANCED_ENTRY`, `LEDGER_UNBALANCED`; `reason`; `approval`, `approval_policy`, `MC`, `audit`. `numeric.Decimal`. `idempotency`. **No float.** `mass`. `scope`. `role`. `expires`. `fiscal`. `period`. `restricted`. `fund`. |
| **Repudiation** | Maker/approver deny `created`,`submitted`,`reviewed`,`approved`,`rejected`,`posted`,`reversed`,`paid`,`refunded`,`reconciliation`,`period`,`budget`,`fund`,`scholarship`,`event`,`donation`,`pledge`, `reason`, `approval_reference`, `approval_level`, `threshold`, `policy`. | `audit_logs`, `approvals`, `approval_policy`, `created_by`, `approved_by`, `reviewer`, `approver`, `prepared_by`, `submitted_by`, `reviewed`, `approval_level`, `reason`, `approval_reference`, `source`, `request_id`, `ip`, `user_agent`, `actor`, `role`, `scope`, `timestamp`. `FinancialTransaction*`, `JournalEntryPosted`, `JournalEntryReversed`, `Payment*`, `Donation*`, `Pledge*`, `Scholarship*`, `Budget*`, `Reconciliation*`, `FiscalPeriod*`, `hash` `audit chain`. `immutable`. `membership`. `finance.posting`. `audit`. |
| **Information disclosure** | Finance `private`, `donor` `is_anonymous`, `restriction`, `fund`, `report`, `scope`, `chapter`, `department`, `audit`, `member`, `note`, `reason`, `provider`, `card`, `PAN`, `CVV`, `bank`, `secret`, `APP_KEY`, `provider secret`, `settlement`, `exchange`, `receipt`, `DoB`, `address`, `email`, `phone`, `name`, `IP`. **Donor anonymity** `is_anonymous`,`DEC-06` hides name in `public`, `report`, `receipt`, `campaign`, `transparency`, **but ledger + audit + compliance retain true donor** per sibling `BR-FIN-043`,`BR-FIN-057`,`DEC-06`. | Scope-limited `finance.*`,`donation.view`,`pledge.view`,`finance.report.view`,`finance.report.chapter`,`event`,`chapter`,`department`,`fund`; `AU` read incl. `anonymous`,`donor`,`restricted`, `finance.report`, `audit`. **No member access**; no `private` profile. `report` `masked`. `retention`. `no secrets`. **No card data** `BR-FIN-040`. `provider`. `no-store`. `retention`. **Receipt** `verification` non-sensitive. |
| **Denial of service** | Payment spam; duplicate checkout; `RATE` `payments`; `DoS`; provider outage; webhook replay flood; reconciliation `DoS`; budget `DoS`; `fund`; `report` `exports`. | `Idempotency-Key`, `UNIQUE(provider,provider_event_id)`, `DUPLICATE_PAYMENT_EVENT`, `IDEMPOTENCY_KEY_REUSED`, `payment` `retry` `failed` `expired`, `cancelled`, `waitlisted`, `provider` `outage`, `retry`, `dead-letter`, `rate`, `reconciliation`, `backpressure`, `middleware.Throttle*`, `RATE`. `pagination`. `monitoring`. **Duplicate payment webhook can't create duplicate income.** `DoS`. `retention`. `backup`. `recovery`. |
| **Elevation of privilege** | `finance.transaction.approve`,`finance.journal.approve`,`finance.expense.approve`,`finance.refund.approve`,`donation.refund`,`pledge.fulfil`,`scholarship.award`,`scholarship.disburse`,`finance.budget.approve`,`finance.budget.override`,`finance.period.override`,`finance.period.reopen`,`finance.transaction.reverse`,`finance.journal.reverse`,`finance.account.manage`,`finance.fund.manage`,`finance.fund.transfer`,`finance.reconciliation.approve`,`finance.reconciliation.manage`,`finance.transaction.create`,`finance.journal.create`,`finance.expense.create`,`finance.expense.pay`,`finance.transaction.submit`,`finance.transaction.review`, `role`,`scope`,`session`,`mfa`,`setting`,`owner`,`admin`,`super`. | `MC`, `approvals`, `approval_policies`, `threshold`, `DEC-07`, `FR`,`FA`,`TR`,`AP`,`PO`,`SA`, separation `created!=approved`, preparer/reviewer can't final, `reviewer`, `approver`, `preparer`, `creator`, `submitter`, `original`, `applicant`, `nominee`, `nominator`, `relative`, `conflict`, `recusal`, `expired`, `role`, `scope`, `session`, `mfa`. `MFA`. `LAST`. `finance.posting`. `finance` `no ordinary admin`. `event.refund.override`. `membership`. `scholarship`. `nomination`. `chapter`. `event`. `donation`. `pledge`. `reconciliation`. `fund`. `period`. **No `finance.*` for `CM`,`MO`,`DC`,`CC`,`EM`,`CE`,`GS`,`VA`,`PV`,`AU` mutation;** `AU` read. |

**Residual risks.** Human fraudulent approvals; insider collusion; provider settlement
mismatch; `FX` `rate`; accounting error in `correcting`; `restricted` `fund` restriction
interpretation; `donation` `anonymity` legal nuance `DEC-06`, legal review; `DEC-07`
thresholds provisional; `DEC-08` fiscal year; `DEC-12` provider; `DEC-01` fee; `DEC-02`
lifetime; `DEC-03`. **Framework** no accounting; app-level. **Scaffold** `audit`, `ledger`,
`membership` not implemented. **Conflicts** `MAKER_CHECKER_VIOLATION` vs `MAKER_CHECKER_
SELF_APPROVAL`; permission `finance.post`,`finance.approve` vs `finance.*`; `finance.*`
naming conflicts `access-control`. 

### 3.6 Governance + elections (PA-19, PA-24; `governance.md`; baseline §4 L + §9.4 + §13; BR-GOV; `DEC-04`,`DEC-05`,`DEC-07`,`DEC-09`; `elections`,`nomination`,`committees`,`discipline`,`meetings`,`resolutions`,`audit`)

**Scope.** Committees + positions + tenure; `role_assignments`; meetings + minutes +
resolutions; complaints + disciplinary; administrative approvals; elections + nominations +
eligibility + voting + verification + publication + archive; `audit`. 

**Assets at risk.** §1.1; `committee`, `position`, `tenure`, `term`, `appointment`, 
`remove`, `renew`, `interim`, `role_assignments`, `expires_at`, `starts_at`, `granted_by`,
`scope`, `department`, `chapter`, `election`, `nomination`, `candidate`, `nominator`, 
`nominee`, `seconder`, `voter`, `eligibility`, `snapshot`, `ballot`, `receipt`, `selection`,
`hash`, `salt`, `result`, `score`, `winner`, `tie`, `runoff`, `verification`, `publication`,
`addendum`, `retention`, `void`, `reissue`, `disqualify`, `withdrawn`, `conflict`, `reason`,
`complaint`, `subject`, `complainant`, `reporter`, `panel`, `anonymous`, `sanction`, 
`case`, `disciplinary`, `meeting`, `minutes`, `resolution`, `quorum`, `vote`, `approval`. 

| STRIDE | Threat scenario | Concrete mitigations |
| --- | --- | --- |
| **Spoofing** | Non-eligible voter votes; voter claims another's `receipt`; `ballot_receipts` `UNIQUE`; fake candidate; `nomination` `acceptance`; fake `nominator`/`seconder`; `committee` self-appoint; `role_assignments` forge; `scope`,`expires`,`granted_by`,`term`,`appointment`,`removal`. | `election.vote` + `election_eligibility_snapshot` + recheck; `membership` `active`; `DEC-09` `eligibility` `minimum tenure`,`dues`,`chapter`,`no sanctions`,`membership`,`status`; `ballot_receipts` `UNIQUE(election_id,voter_user_id)`; `BALLOT_ALREADY_CAST`; receipt `re-download` proves voting not choices; `nomination` `acceptance`,`nominator`,`seconder`,`nominee`,`candidate`,`verified`,`one position`; `chapter.leadership.manage`, `governance.manage`, `committee`, can't self-declare; `MC`. `audit`. `session`. `mfa`. |
| **Tampering** | **Vote choice alteration; `ballots`,`ballot_selections`,`ballot_hash`,`salt`, `receipt`, `void`, `reissue`, `result`, `count`, `winner`, `score`, `verification`, `publication`.** `ELECTION`. `nomination` `review`, `score`, `note`, `conflict`, `recusal`, `reason`. `role_assignments`. `audit`. `meeting`, `resolution`, `minutes`, `policy`. `COMPLAINT`. | `ballots` immutable; no correct after submit; `BALLOT_ALREADY_CAST`; `ballot_receipt_voids`,`reissue` board `MC`, original `ballot` excluded not modified; `ballot_hash` canonical + salt re-verify no deanonymise; `UNIQUE`, `results` named; `results_pending→results_verified→published`, `addendum`, `published` immutable; `results` `verifier`, `signed`, `record`, `count`, `turnout`, `exclusions`, `irregularities`, `hash`, `receipt`; `election` `config` `immutable` + `governance.election.amend`,`cancel`,`reissue`; `nomination_reviews.conflict_declared`, `recusal`, `CONFLICT_OF_INTEREST`, `SELF_REVIEW_FORBIDDEN`, `PANEL_CONFLICT_OF_INTEREST`, `ELECTION_BOARD_CONFLICT`, `DISQUALIFIED`, `WITHDRAWN`. `meeting`,`minutes`,`resolution`,`addendum`. `audit`. `role`. `scope`. `expiry`. |
| **Repudiation** | Voter denies voting; `receipt` lost; `receipt` proves voting not choice; voter denies `void`; candidate denies `nomination`,`acceptance`,`withdrawn`,`disqualified`, `response`, `reason`; verifier denies `verification`, `publish`, `result`, `addendum`, `correction`. | `ballot_receipts`, `receipt_code`, `submitted_at`, `receipt`, `re-download`, `BallotCast`, `ballot` `no choices`; `ballot_receipt_voids`, `audit`. `election` `nomination`, `candidate`, `statement`, `acceptance`, `nominator`, `nominee`, `response`, `reason`, `disqualified`, `withdrawn`, `nomination_reviews`. `meeting`, `minutes`, `resolution`, `vote record`, `for/against/abstain`, `mover`, `seconder`. `governance` `Sanction`, `case`, `response`, `appeal`. `audit`. `request_id`. `approval_reference`. |
| **Information disclosure** | **Vote choice leak; voter→choice mapping; `ballot` id `receipt` link; `ballots`,`ballot_receipts`, `logs`, `audit`, `monitor`, `trace`, `DB`, `backup`, `query`, `snapshot`, `cache`, `notification`, `report`, `screenshot`.** `nomination` `review`, `score`, `note`, `conflict`, `recusal`, `nominee`, `nominator`, `reporter`, `subject`, `complainant`, `disciplinary`, `anonymous`, `sanction`, `reason`, `case`, `meeting`, `minutes`, `private`, `retention`. | `ballot_receipts` only `voter`; `ballots` no `voter`, no link after commit; `ballot` `salt` + `hash`; **no vote choices in application logs** `BR-GOV-020`, `BallotCast` `no choices`; `monitoring` `election.submit_ballot` `outcome` no choices; `notification` no choices `BR-NOT-012`; `report` `ballot` no; `audit` no choices; `election` `published` output `counts`,`turnout`,`winners`, `irregularities`; `nomination` `confidential until announcement`; `nomination_reviews` `score` not member; `nominator`,`nominee`,`panel`,`auditor`,`subject`,`complainant`,`retention`,`CONFLICT`, `anonymous`. `DISCIPLINARY`. **Ballot secrecy + eligibility separate.** `retention`. `report`. |
| **Denial of service** | `DoS` voting window; `DoS` `BALLOT`; `RATE`; `DoS` `nomination`,`report`,`complaint`,`disciplinary`,`meeting`,`election`,`render`,`audit`,`seal`,`restore`. | `window` `voting_opens_at`,`voting_closes_at`, server time; `BALLOT_ALREADY_CAST`, `BALLOT_OVER_VOTE`, `BALLOT_INVALID`, `VOTING_WINDOW_CLOSED`, `ELECTION_NOT_OPEN`; `UNIQUE`, transaction, `RATE`; `nomination` window; `report`. `monitor`. `backpressure`. `pagination`. `backup`. `recovery`. `audit` `chain`. `queue`. `capacity`. `RATE`. `NFR`. `incident`. `SEV`. |
| **Elevation of privilege** | `governance.manage`, `governance.tenure.backdate`, `governance.election.*`, `election.manage`, `election.view`, `election.vote`, `nomination.*`, `committee`, `role.assign`, `role.manage`, `audit`, `membership`, `disciplinary`, `sanction`, `identity`, `user`, `session`, `mfa`, `scope`, `department`, `chapter`. | `G1..G12`, `V1`, `MC`. `role_permissions`. `scope`. `expires`. `starts`. `granted`. `MFA`. `roles.requires_mfa`. `LAST_PLATFORM_OWNER`. `CONFLICT`, `SELF`. `ELECTION_BOARD_CONFLICT`. `DISCIPLINARY`. `retention`. `audit`. `user`. `membership`. `identity`. can't write membership/finance/profile directly. **Conflicts recorded `access-control`.** |

**Residual risks.** Constitution-driven details unknown `DEC-09 (provisional)`; election
board composition; legal review; `nomination` `recognition` namespace conflict; `election`
`nomination` `nomination.*` conflict `access-control`; **checked-in `role_assignments`
scope `global|department`, no chapter**; `revoked_at`; `ballot_receipt_voids`; scaffold. 
Coercion + voter receipt handling operational; `meeting` quorum; `disciplinary`
confidentiality; `audit` `sealing`. 

### 3.7 Content Management + uploads (PA-01, PA-18, PA-20, PA-21; recognition + CMS; `BR-CMS`,`BR-MED`,`BR-REC`,`BR-NOT`; `XSS`,`CSRF`,`SQLi`,`CONSENT`,`MC`,`RETENTION`,`MALWARE`)

**Scope.** `cms_pages`, `cms_articles`, `cms_menus`, `cms_homepage_sections`, 
`cms_redirects`, `content_revisions`, `media_assets`, `media_*`, `announcements`, 
`newsletter`, `notification` templates, `recognition`, `success stories`, `featured`, 
`event` `gallery`, `public website`, `SEO`. 

**Assets at risk.** §1.1 CMS; `title`,`body`,`meta`,`slug`,`canonical`,`og`,`robots`,
`menu`,`homepage`,`scheduled`,`unpublished`,`archived`,`revision`,`author`,`reviewer`,
`publisher`,`approved_by`,`approved_at`,`policy`,`legal`,`consent`,`story`,`nomination`,
`award`,`score`,`evidence`, `image`,`video`,`audio`,`document`,`file`,`original`,`derivative`. 

| STRIDE | Threat scenario | Concrete mitigations |
| --- | --- | --- |
| **Spoofing** | Fake `author`,`reviewer`,`publisher`,`source`,`attribution`,`subject`,`nominee`,`nominator`,`consent_reference`,`policy_version`,`approved_by`,`approved_at`,`menu`,`homepage`,`announcement`,`newsletter`,`sender`,`recipient`. | `cms.author`,`cms.review`,`cms.publish`,`cms.*`; `MC`, `reviewer!=author`, `author!=publisher`; `user`,`session`,`scope`,`role`,`audit`. `SUCCESS` `subject` `consent`. `media` `attribution`. `SITE`. `newsletter`. `mandatory`. `email`. `unsubscribe`. `CONSENT`. |
| **Tampering** | Edit published revision; `CONTENT_VERSION_CONFLICT`; `scheduled` `published` `unpublished` `archived`, `revision`, `slug`, `canonical`, `redirect`, `menu`, `homepage`, `meta`, `og`, `robots`, `sitemap`, `RSS`, `structured`, `custom_html`, `URL`, `scheduled_at`. `XSS`. `CSRF`. `SQLi`. | `content_revisions`; `draft`,`in_review`,`approved`,`published`,`superseded`,`rejected`, `submitted`,`returned`,`rejected`; `approved` immutable; `revision`; `compare-and-set`, `CONTENT_VERSION_CONFLICT`; `scheduler` recheck; `slug`,`cms_redirects`,`301`,`noindex`,`tombstone`; `menu`,`homepage`,`SEO`,`og`,`canonical`,`robots`,`sitemap`,`RSS`,`meta`,`meta_title`,`meta_description`,`og_image`,`twitter`. `cms.*`. `mass`. `XSS`, `SQLi`, `CSRF`, `output`, `sanitize`. `custom_html` allow-list. `RATE`. `audit`. `retention`. `CONSENT`. `LEGAL`. |
| **Repudiation** | `ContentSubmittedForReview`, `ContentApproved`, `ContentReturned`, `ContentRejected`, `ContentPublished`, `ContentSuperseded`, `ContentUnpublished`, `Achievement*`, `Award*`, `Story*`, `Featured*`, `MenuUpdated`, `MediaUploaded`, `AlbumPublished`, `reason`, `comment`, `scheduled`, `revision`. | `audit`, `revision`, `author`, `reviewer`, `publisher`, `approved_by`, `approved_at`, `reason`, `comment`, `request_id`, `role`, `scope`, `timestamp`, `source`, `retention`. `cms.*`. `LEGAL`. `PolicyChanged`. `retention`. |
| **Information disclosure** | **Draft `unpublished` `scheduled`, `removed`, `archived`, `restricted`, `confidential`, `private`, `member`, `staff`, `signed`, `preview`, `revision` leaked; public `menu` `members`,`staff`; `CONSENT`, `public` alumni data, `story`, `featured`, `achievement`, `nomination`, `score`, `note`, `evidence`, `EXIF`, `GPS`, `XSS`, `SEO`, `sitemap`, `RSS`.** | `BR-CMS-007`, `draft`,`scheduled`,`unpublished`, `cms.preview` `signed`, `cms` `menu_item` `visibility`, `menu` `public`,`members`,`staff`, `menu` `unpublished` only `staff`, `menu` `sitemap` filter, `menu` `members` not in public. `SITEMAP`,`RSS`,`SEO`,`og`,`canonical`,`robots`,`noindex`. `profile`,`directory`,`CONSENT`,`membership`,`public`,`private`,`confidential`,`verification`, `BR-REC`, `media_album_items.consent_confirmed`, `EXIF`. `private`. `no-store`. `retention`. `XSS`. |
| **Denial of service** | Upload spam; `DoS` `media`, `revision`, `scheduled`, `menu`, `homepage`, `RATE`. `malware`. `oversized`. | `RATE` `content`, `media` `size`,`MIME`,`magic`, `extension`, `scan`, `checksum`, `dedupe`, `derivatives`, `cap`, `storage`, `retention` `30d`, `MEDIA`, `pagination`. `RATE`. `monitoring`. `backup`. `cache`. `CDN`. `retention`. `cleanup`. |
| **Elevation of privilege** | `cms.*`, `cms.page.*`, `cms.article.*`, `cms.media.*`, `cms.menu.*`, `cms.homepage.*`, `cms.seo.*`, `cms.announcement.*`, `announcement.*`, `newsletter.*`, `community.moderate`, `report`, `membership`, `profile`, `academic`, `election`, `finance`, `chapter`, `event`, `school`, `story`, `nomination`, `achievement`, `role`, `setting`, `scope`, `admin`. `content.publish`. | `CM`,`CE`,`PO`,`SA`,`GS`,`AP`, `CC`,`EM`,`DC`,`FR`,`TR`, `scope`, `MC`, `CONSENT`, `LEGAL`, `audit`. can't `cms.publish` without `cms.review` + `cms.author` + `approved`. `MC`. `can't` `cms.media` expose `confidential`. `XSS`. `SANITIZE`. `no invented`. `CONTENT`. |

**Residual risks.** `XSS` sanitizer regressions; `CMS` `SVG`; `EXIF`; `malware` scanner
gaps; `retention`; `story` `subject` consent revocation; `featured` `membership` `suspended`
recheck; `legal` `approved` + governance; `scheduled` `revision` `rejected` recheck;
`published URL` `redirect`; `cache` `CDN`; `report`; `retention`. **Checked-in** `docs`
`BR-REC`, `BR-CMS`, schema `cms_*`, `media_*`; `content_revisions`; `DEC` provisional;
legal review. 

### 3.8 Administration (PA-22, PA-24, PA-26; `access-control`; `identity`; `governance`; `system_settings`,`roles`,`permissions`,`role_assignments`,`audit`,`backup`,`recovery`,`monitoring`,`deployment`,`account recovery`,`export`,`deletion`,`retention`,`session`,`MFA`)

**Scope.** Platform Owner / Super Administrator / scoped admins; `role`, `permission`,
`setting`, `user`, `scope`, `assignment`, `expiry`, `revocation`, `granted_by`, `session`,
`MFA`, `audit`, `report`, `backup`, `recovery`, `deployment`, `monitoring`, `secrets`, 
`account recovery`, `incident`. 

**Assets at risk.** §1.1 account + audit + secrets + backups + `role_assignments`, 
`role_permissions`, `system_settings`, `user`, `session`, `mfa`, `report`, `export`, 
`deletion`, `retention`, `production`. 

| STRIDE | Threat scenario | Concrete mitigations |
| --- | --- | --- |
| **Spoofing** | Admin session hijack; `MFA` bypass; `user` `email`,`password`,`session`,`remember`, `OAuth`, `challenge`, `recovery`; admin account takeover; forged `granted_by`,`actor`,`request_id`,`ip`,`user_agent`,`X-Request-Id`. | `MFA`, `roles.requires_mfa`, `session`, `CSRF`, `XSS`, `HSTS`, `CSP`, `revocation`, `password`, `reset`, `remember`, `session revoke`, `audit`, `account recovery`, `MC`. `RATE`. `incident`. `secrets`. `X-Request-Id`. **No auto-link.** `X-Signature`. |
| **Tampering** | `role.manage`, `role.assign`, `setting.manage`, `user.update`, `user.suspend`, `identity.user.reinstate`, `identity.user.delete`, `identity.mfa.reset`, `session.revoke`, `user.create`, `user.view`, `membership`, `academic`, `finance`, `election`, `cms`, `report`, `audit`, `backup`, `retention`, `system`, `scope`, `department`, `chapter`, `resource`, `owner`. | `role` `seeded`, `is_system`, `role_permissions`, `role_assignments`, `granted_by`, `expires_at`,`starts_at`, `scope`, `MC`, `audit`. `LAST_PLATFORM_OWNER`. `MFA`. can't grant permission caller doesn't hold. can't self. can't `audit`. `posted`. `membership`. `verification`. `consent`. `policy`. `retention`. `backup`. `restore`. `lock`. `monitor`. **No hiding.** |
| **Repudiation** | Admin denies `RoleAssigned`, `RoleRevoked`, `RoleAssignment*`, `setting`, `user`, `suspension`, `reinstate`, `mfa`, `session`, `recovery`, `export`, `deletion`, `retention`, `backup`, `restore`, `incident`, `reason`, `approval`. | `audit_logs`, `user_security_events`, `request_id`, `actor`, `role`, `scope`, `before`,`after`, `reason`, `approval_reference`, `source`, `ip`, `user_agent`, `timestamp`, `audit_chain`, `audit_log_seals`. `x-audit`. `PA-24`. `PA-24-006`. denied. append-only. `SEV`. |
| **Information disclosure** | Reading `private`, `confidential`, `verification`, `academic`, `message`, `election`, `finance`, `report`, `audit`, `secret`, `env`, `APP_KEY`, `provider`, `payment`, `card`, `PAN`, `CVV`, `password`, `token`, `MFA`, `session`, `backup`, `S3`, `DB`, `IP`, `user_agent`, `email`, `phone`, `address`, `DoB`, `national`, `student`. | Scope; `private`,`confidential`. `community.profile.inspect`, verification `membership.review` + `membership.verify`, `audit`, `report`, `event`, `finance`, `election`, `donation`, `scholarship`, `nomination`, `message`, `messaging`, `claim`, `case`, `subject`, `complainant`, `reporter`, `panel`, `retention`, `masked`, `no-store`. **Secrets in env `I-07`; `G-12`; no secrets in docs/audit/logs/repo.** `no` `credential vault` content in prompts. `backup`. `MFA`. `encryption`. `key`. `retention`. **No reading without permission + `audit`.** `DEC`. |
| **Denial of service** | `DoS` `admin`, `queue`, `outbox`, `notification`, `session`, `role`, `report`, `audit`, `backup`, `restore`, `production`, `migration`, `deploy`, `recovery`, `monitoring`, `schedule`. `DoS`. | `RATE`, `middleware`, `queue`, `retry`, `dead-letter`, `backpressure`, `monitoring`, `alert`, `incident`, `backup`, `recovery`, `rollback`, `migration`, `safe` `destructive` `approval`, `RPO`,`RTO`, `NFR`. `LAST`. `audit`. `session`. `cache`. `outbox`. `schedule`. `rate`. `retention`. **No destructive without approval + backup.** `backup`. `recovery`. `retention`. **`docs/README`.** `production`. |
| **Elevation of privilege** | Full `role`; `PO`/`SA`; `role.assign`; `role.manage`; `setting`; `session`; `MFA`; `user`; `scope`; `expiry`; `granted`; `revoke`; `audit` `disable`; `production`. `MC`. `conflict`. | Least privilege, deny, scope, `expires`, `starts`, `granted`, `revoke`, revocation, `LAST_PLATFORM_OWNER`, `MFA`, `MC`, `session revocation`, audit + `audit_chain_broken`, `role` cache, `setting`, `secrets`, no `wildcard`. can't tamper. can't disable auditing. can't edit sealed. can't delete. can't hide. can't reach oversight. can't reach maker + checker. **Hard lines** `append-only`, `maker-checker`, `verification` `evidence`, `ballot`, `finance`, `audit`. |

**Residual risks.** Compromised `APP_KEY`, `provider` secrets, `S3`, `DB`, backups, CI,
deployment, insider `PO`, `SA`, `Platform Owner`, `Super Administrator`, `Association
President`, `Treasurer`, `Finance`, `Membership`, `Community`, `Content`, `Audit`, 
`Election`, `Chapter`, `Department`, `Event`, `Verification`, `Career`, `Mentorship`; 
**account recovery** `DEC-05`, `DEC-04`, `MC`; **legal review**; **checked-in scaffold**
`user_sessions`, `audit_logs`, `role_*`, `mfa`, `settings`, `recovery`, `monitoring`, 
`backup`, `deploy`, `secrets`, `retention`, `role_assignments` `chapter`, `revoked`. 
**Operations** `docs/09-operations`, `SEV`, `RPO`,`RTO`. 

---

## 4. Security requirements traceability + residual risk register

### 4.1 Baseline §13.1 coverage

| # | Requirement | Mitigations | Residual |
| --- | --- | --- | --- |
| 1 | Secure authentication + session management | §2.1 `auth.*`, session `database`, `Regenerate`,`Invalidate`, session registry `revoked_at`, `CSRF`, `remember`, `idle`,`absolute`, `Cache-Control`. | Device + phishing; framework verification. |
| 2 | Multi-factor for privileged roles | §2.1 `roles.requires_mfa`, `user_mfa_methods`, `MFA`, `challenge`, `recovery`, `MC`. | MFA provisioning + recovery operations. |
| 3 | Appropriate modern password hashing | bcrypt `hash`, `BCRYPT_ROUNDS`, `hash.Password`, no plaintext; baseline `DEC`. | Bcrypt vs stronger `argon` not in installed framework; legal no. |
| 4 | Strict authorization on every protected endpoint | `policies.*`, `identity.Can`, `auth.Authorize`, `x-permission`, `x-audit`, `matrix`, `scope`, `ownership`. | Missed check; tests. |
| 5 | Input validation + output encoding | §2.3 `r.Validate`, `rule`, `closed`, `transform`, output `XSS`, sanitised. | Sanitizer regressions. |
| 6 | CSRF + XSS | §2.1/§2.3 `ValidateCSRFToken`, `XSRF`, `X-XSRF`, `SameSite`, `Secure`, `HttpOnly`, `CSP`, no `GET` mutation, sanitised. | XSS in sanitised CMS + client rendering. |
| 7 | SQL injection prevention | query builder + bound; no raw concat. | Raw SQL carefulness. |
| 8 | API rate limiting | §2.3 `middleware.Throttle*`, `rate`, `RATE`, api `tiers`, domain `RATE`. | Distributed `rate` cache; `DoS`. |
| 9 | Secure document upload | §2.4 size/MIME/magic/extension, `quarantine`, `EXIF`, `SVG`, scan, private. | Scanner gaps. |
| 10 | Private object storage | §2.4 `S3`, `confidential`, `private`, `no permanent`, `checksum`. | Bucket policy verification. |
| 11 | Encryption in transit | TLS `HSTS`. | Infra verification. |
| 12 | Encryption at rest | `crypt`, `APP_KEY`, DB + `S3` + backup encryption; `no` secrets. | Key custody. |
| 13 | Secrets management | env `I-07`, `APP_KEY`, `APP_PREVIOUS_KEYS`, provider secrets env; no `G-12`; `key` rotation. | Operational key hygiene. |
| 14 | Administrative audit logging | §2.2 `audit_logs`, `PA-24`, `x-audit`, `request_id`, `before/after`, no secrets. | Audit integrity + retention. |
| 15 | Suspicious activity monitoring | `user_security_events`, `suspicious_*`, `monitoring`, `alert`, `login`, `mfa`, `IDOR`, `audit_chain`. | Alert tuning + response. |
| 16 | Dependency vulnerability scanning | `go vet`, `go.sum`, `dependency checks`, `CI`, `npm`, lock, pinned `go.laravel.com` v0.2.0. | Framework beta `ADR-002`, supply chain. |
| 17 | Regular security testing | testing `security`, `authorization`, `OWASP`, `NFR-06`, `penetration` *(where infra permits)*, `backup`, `recovery`, `audit`, test scenarios; **no claim run**. | Evidence required. |

Baseline extras: `two-factor`, `secure password reset`, `session revocation`, `admin action
audit`, `CSRF`, `XSS`, `SQLi`, `file upload`, `signed file URLs`, `data export`, `account
deletion`, **CSRF/XSS output**; **`Signed file URLs`.** 

### 4.2 Baseline §13.2 coverage + verification evidence boundary

`user_consents`, `privacy_policy`, `terms`, `policy_version`, `profile_visibility_settings`
`public`,`verified_members`,`connections`,`private`, `directory`, `public` output, 
`export`, `deletion`, `retention`, `confidential`, `membership`, `verification`, 
`student`, `national`, `transcript`, `certificate`, `photo`, `checksum`, `evidence`, 
`review`, `reviewer`, `note`, `reason`, `academic`, `source`, `scope`, `audit`. **Data
correction** `community.profile.correct`, `profile.update.own`, `membership`, `academic`,
`report`, `community`, `story`, `achievement`, `nomination`, `disciplinary`, `appeal`;
**Consent withdrawal** `withdrawn`, `directory`, `story`, `media`, `featured`, `marketing`,
`newsletter`, `recruiter`, `notification`, `cache`, `search`. **Privacy-aware search
indexing** `BR-COM-005`, `BR-COM-003`, `BR-COM-004`, `BR-COM-016`, `BR-COM-026`, 
`BR-MEM`, `projection`, `cache`, `reindex`, `block`, `suspended`. **Sensitive document
access restrictions** §3.2; **Verification evidence never in public profile boundary**
baseline §13.2. `privacy-policy-requirements.md`. 

### 4.3 Baseline §13.3 audit fields + extra integrity

`actor_id`, `action`, `resource type`, `resource id`, `auditable_*`, `timestamp`, 
`occurred_at`, `request_id`, `before`/`after`, `source`, `approval_reference`, `reason`, 
`ip`, `user_agent`, `role`, `scope`. `auditable_id`, `auditable_type`. **Financial
journal + election stronger:** `hash_previous`, `hash_current`, `audit_log_seals`, 
`retention`, `audit_chain_broken`, `immutable`. **Conflict** ERD `auditable_id` UUID vs
`users.id` `int64`. 

### 4.4 Security test scenarios (baseline §14 mandatory + PA-24; testing-strategy)

- Unverified can't enter verified member portal. 
- Member can't read another member's `private`. 
- Department coordinator can't manage unrelated department. 
- Chapter coordinator can't touch other chapter. 
- Unauthorized can't approve donations/expenses. `MC`. 
- `debit=credit`. 
- Duplicate webhook no duplicate income. 
- Refund `reversal`+correcting. 
- Event `capacity`. 
- One voter. 
- `deleted`,`suspended`. 
- `audit` no modify. 
- Auditor read-only. 
- `community` can't membership; `membership` can't ledger. 
- Ordinary admin no finance. 
- `academic`. 
- verification. 
- `CSRF`,`XSS`,`SQLi`,`IDOR`, `mass`, `rate`, `MFA`, `session`, `evidence`, `private`, 
  `scope`, `consent`, `audit`, `election`, `finance`. 

### 4.5 Residual risks (overall)

1. **Framework beta** `go.laravel.com` v0.2.0 capability verification (ADR-002 checklist:
   `db.Transaction`, session, `auth`, `queue`, `workflow`, `Inertia`, `storage`, `migration`,
   `testing`, `build`, `rate`, `encryption`, `signed`, `session`, `CSRF`, `mfa`, 
   `webhook`, `outbox`, `schedule`, `reconciliation`). Business logic kept framework-
   independent; no invented APIs; **nothing claimed run.** 
2. **Scale + `DoS`** NFR-01 `99.9%`, NFR-02 `p95`, `RATE`, `capacity`, `event`, `donation`,
   `queue`, `search`, `report`, `backup`, `recovery`. 
3. **Human factors** phishing, social engineering, shared credentials, insider,
   accidental `public`, over-sharing, `consent`, `retention`, `recovery`, `legal`. 
4. **Verification accuracy + identity** `duplicate`, `forged`, `mistaken`, `authorized
   reviewer error`, `DEC-04`, `DEC-05`, no auto-scraping, `retention`. 
5. **Finance operational + technical** reconciliation, `FX`, `settlement`, `fee`, 
   `refund`, `restricted`, `approval`, `MC`, `audit`, `legal`, `DEC-07`, `DEC-08`, 
   `DEC-12`, `DEC-01`, `DEC-02`, `DEC-03`. **No invented law.** 
6. **Election + governance** `DEC-09`, constitution, `eligibility`, `conflict`, `ballot`,
   `legal`, `retention`, `operational`, `scaffold`. 
7. **Privacy + retention + compliance** `DEC-11`, `DEC-06`, `DEC-10`, `privacy-policy`,
   `retention`, `legal`, `regulatory conclusions require legal review`; checked-in 
   `user_consents`, `retention`, `audit`, `backup`, `deletion`, `export`, `masked`. 
8. **Checked-in scaffold incomplete**; `access-control` §10 list; `audit`, `membership`, 
   `mfa`, `role`, `session`, `chapter`, `evidence`, `consent`, `outbox`, `retention`. 
9. **Operations** `docs/09-operations`, `backup`, `recovery`, `incident`, `monitoring`, 
   `deployment`, `key`, `secret`, `CDN`, `S3`, `DB`, `RPO`,`RTO`, `SEV`. 

### 4.6 Incident + containment + evidence

**Incident response** `docs/09-operations/incident-response.md`; `SEV-1..4`; roles `IC`,
operations, communications, scribe, `security`, `subject`; `detect→triage→declare→
contain→eradicate→recover→verify→postmortem`; containment `session revocation`, `role
revocation`, `Rate`, `maintenance`, `freeze`, `finance.posting_frozen`, `audit_chain`,
`block`, `quarantine`, `retention`, `legal`, `evidence`; evidence preservation; no
destructive restore without chain-of-custody; `audit`; no hidden actions. Security events
in `user_security_events`, `audit_logs`, `monitoring`, `alert`. **Never** include secrets
or confidential evidence in communications. 

**Requirement traceability:** baseline §13 + §9 + PA-02/04/06/07/09/14/15/16/17/19/20/22/
24/25/26 + NFR-06 + NFR-14 + PA-24-005 + PA-24-006; `access-control`, `privacy-policy-
requirements`, `docs/03-domain/*`, `docs/04`, `docs/05`, `docs/09`. **`DEC-xx (provisional)`
not treated as final policy.**
