# PAAN — Privacy Policy Requirements: Personal Data, Lawful Basis, Retention, Rights, Transfers, Breach

**Status:** normative engineering specification. It derives from the frozen baseline
[`requierments.md`](../../requierments.md) §9, §12, §13.1 (security 1–17), §13.2 (privacy 1–10),
§13.3 (audit), §18 (`DEC-01`…`DEC-12`), and the PA/NFR registries in
[`docs/01-product/functional-requirements.md`](../01-product/functional-requirements.md) and
[`docs/01-product/PRD.md`](../01-product/PRD.md) §NFR. Where the baseline is silent, the
judgment call is labelled **`JUDGMENT (baseline silent)`** and remains subject to association
and legal approval; it is never presented as settled policy.

Companion documents, aligned but not rewritten here:
[`access-control.md`](access-control.md) (roles, `visibility.Apply`, consent gates, `audit_logs`
append-only, canonical reconciliation in §10) and
[`threat-model.md`](threat-model.md) (asset inventory §1.1, privacy lifecycle §2.6, domain
threats §3). Table/column names come from
[`docs/04-database/schema-specification.md`](../04-database/schema-specification.md); business
rules from [`docs/03-domain/identity.md`](../03-domain/identity.md),
[`academic.md`](../03-domain/academic.md), [`membership.md`](../03-domain/membership.md),
[`community.md`](../03-domain/community.md), [`career.md`](../03-domain/career.md),
[`mentorship.md`](../03-domain/mentorship.md), [`events.md`](../03-domain/events.md),
[`chapters.md`](../03-domain/chapters.md), [`finance.md`](../03-domain/finance.md),
[`governance.md`](../03-domain/governance.md),
[`recognition-and-content.md`](../03-domain/recognition-and-content.md), and
[`notifications.md`](../03-domain/notifications.md). Breach steps follow
[`docs/09-operations/incident-response.md`](../09-operations/incident-response.md) §3–§6.
Framework claims cite installed docs `/home/arifkhan/go/pkg/mod/go.laravel.com@v0.2.0/docs/`
(`encryption.md`, `filesystem.md`, `urls.md`, `session.md`, `authentication.md`). No framework
API and no `DEC-xx` ID is invented.

**One rule governs every row below:** the Alumni Association is the legal/organisational owner
and data controller; the platform is association-owned and is not presented as a
university-operated website without written authorisation (baseline §12). Office does not
confer data access — `platform_owner`, `super_administrator`, `association_president`,
`treasurer`, or any role does not reveal `private` fields, verification evidence, message bodies,
ballots, or confidential records ([`access-control.md`](access-control.md) §1, §3.5).

---

## 1. Processing map and boundary

Personal data enters PAAN at registration, academic/verification submission, member profile
editing, community use, event/donation/checkout, career/mentorship participation, governance,
and administrative action. Every read path that returns personal data applies
`visibility.Apply(viewer, record)` (ADR-008; NFR-14) and every privileged mutation writes an
`audit_logs` row in the same transaction (PA-24-001; FR-X-011).

```mermaid
flowchart LR
  subgraph subjects["Data subjects"]
    MEM["Member / applicant"]
    GUEST["Event + donation guest"]
    RECR["Recruiter"]
    STUD["Student mentee (PA-11)"]
  end
  subgraph ctrl["Controller"]
    ASSOC["Alumni Association<br/>owner + authorised representatives (baseline §12)"]
    OPS["Association roles / platform operators<br/>processors under role + scope"]
    PLAT["PAAN modular monolith<br/>PostgreSQL · private S3 disk · Redis"]
  end
  subgraph proc["Processing purposes"]
    IDN["Identity + verification (PA-02/03/04)"]
    MEMB["Membership + profiles + directory (PA-05/06/07)"]
    COM["Community + messaging (PA-08/09)"]
    PROG["Career · mentorship · events (PA-10/11/12)"]
    FIN["Finance · donations · elections (PA-14/15/16/17/19)"]
    OPS2["Audit · security · notifications (PA-21/23/24)"]
  end
  subgraph ext["Processors / third parties (DEC-12)"]
    PAY["Payment provider · no PAN/CVV (PA-25-003)"]
    MAIL["Email provider"]
    OBJ["S3-compatible private object storage"]
    ACAD["Authorised academic channel only (PA-25-006)"]
    OAUTH["Optional Google OAuth (PA-02-005)"]
  end
  MEM --> IDN & MEMB & COM & PROG & FIN
  GUEST --> PROG & FIN
  RECR --> PROG
  STUD --> PROG
  ASSOC --> OPS --> PLAT
  PLAT --> IDN & MEMB & COM & PROG & FIN & OPS2
  PLAT --> PAY & MAIL & OBJ
  PLAT -. consent + authorised channel only .-> ACAD
  PLAT -. optional, verified email only .-> OAUTH
```

**Data minimisation rules** (traceability inline): contact `email`, `phone`, `exact_address`
and `date_of_birth` default `private` (PA-06-002) and can never be `public`, searchable,
filterable, exported to members, or placed in notification bodies
([`access-control.md`](access-control.md) §3.5); verification evidence is a separate access
boundary from public profile data (baseline §13.2, PA-04-002, PA-06-006, PA-03-007);
`ballots` carry no voter id and no vote choices appear in logs (PA-19-003/004); no card data is
stored (PA-25-003, FR-X-014).

---

## 2. Personal-data inventory (per table / module)

Sensitivity classes: **P** personal, **S** sensitive, **C** confidential/restricted, **A**
administrative/security, **F** financial-integrity, **E** election-integrity, **B** business
configuration (not personal by itself). Table names are exact; section numbers refer to
[`schema-specification.md`](../04-database/schema-specification.md).

### 2.1 Identity, consent and security (schema §1)

| Tables | Personal data held | Class | Access boundary | Baseline trace |
| --- | --- | --- | --- | --- |
| `users` (framework-owned, extended) | `email`, `name`, `display_name`, `phone`, `timezone`, `locale`, `status`, `status_reason`, `last_login_at`, `last_activity_at`, `password_changed_at`, `mfa_required` | P/A | own record; staff by `user.view` in scope; no private profile read implied | PA-02, PA-22, BR-IDN-008 |
| `user_credentials` | `password_hash` (bcrypt), `provider`, `provider_subject` | S | never serialized; `json:"-"`; no log/audit/export value | PA-02, BR-IDN-004/005, NFR-06 |
| `password_reset_tokens`, `email_verification_tokens` | `token_hash` (SHA-256), `email`, `expires_at`, `used_at` | S | single-use, 60-minute expiry; hashed at rest | PA-02-004, BR-IDN-003/011 |
| `user_sessions`, framework `sessions` | `session_id`, `ip_address`, `user_agent`, `device_label`, `revoked_at`, `expires_at` | P/A | own sessions only; `session.revoke` for staff with audit | PA-02-008/011, BR-IDN-008/009 |
| `user_mfa_methods` | TOTP `secret_encrypted` (`crypt.Encrypted`), `recovery_codes_hash` (SHA-256), `last_used_at` | S | never returned by any API or log | PA-02-006, BR-IDN-012/013 |
| `user_login_attempts` | `email`, `ip_address`, `user_agent`, `outcome`, `attempted_at` | A | append-only; 24-month retention then aggregate | PA-02-007, BR-IDN-006/022 |
| `user_security_events` | `event_type`, `severity`, `ip_address`, `user_agent`, `request_id`, `context` | A | append-only; own limited view; no other user's IP in output | PA-02-009, PA-24, BR-IDN-021/022 |
| `user_consents` | `consent_key` (canonical checked-in name; schema §1 shows `consent_type` — reconcile per [`access-control.md`](access-control.md) §10), `policy_version`, `granted_at`, `withdrawn_at`, `source` | P/A | append-only; withdrawal never deletes the prior grant | baseline §13.2, BR-IDN-015/016/017, DEC-11 |
| `account_recovery_requests` | `channel`, `evidence_reference`, `operator_id`, `expires_at` (14 days) | S | support-assisted, `MC` `DEC-05 (provisional)`; purge after case | PA-02-010, BR-IDN-014 |
| `account_deletion_requests` | `status`, `blocked_reason`, `scheduled_for`, `completed_at`, `retention_decision` | P/A | own request; two-step with blocking conditions | PA-22-007, BR-IDN-019/020 |
| `data_export_requests` | `status`, `media_asset_id`, `error_summary`, `expires_at` | P | own request; private archive, short expiry | baseline §13.2, BR-IDN-018 |
| `personal_access_tokens` *(additive; [`access-control.md`](access-control.md) §3.1)* | `token_hash` (SHA-256), `abilities`, `expires_at`, `last_used_at` | S | revoke with sessions; effective permission = role ∩ ability | PA-02, PA-22 |

### 2.2 Academic registry (schema §2)

| Tables | Personal data held | Class | Access boundary | Baseline trace |
| --- | --- | --- | --- | --- |
| `universities`, `faculties`, `departments`, `degree_programmes`, `academic_cohorts` | institutional names, codes, years — no individual data | B | data rows; department scope (`DEC-05 (provisional)`) | PA-03-001/002/003/008 |
| `academic_records` | `user_id`, `student_identifier`, `graduation_year`, `verification_status`, `verified_at`, `disputed_at`, `dispute_reason` | S | administrator-owned; scoped writes; never member-editable | PA-03-004/005, PA-06-003, BR-ACA-009 |
| `academic_documents`, `academic_record_sources` | document type, private `media_asset_id`, `reviewer_note`, source `reference`, `verified_by` | C | private disk, access-logged; only authorised academic/membership roles | PA-03-006/007, PA-04-008, BR-ACA-011/013 |
| `duplicate_candidates` | `primary_user_id`, `candidate_user_id`, `match_type`, `match_score`, `resolution` | S | human resolution only; never auto-merge, never public | PA-04-006, PA-05-007, BR-MEM-010/011 |

### 2.3 Membership and verification (schema §3)

| Tables | Personal data held | Class | Access boundary | Baseline trace |
| --- | --- | --- | --- | --- |
| `membership_types`, `alumni_id_sequence` | fee/term configuration, sequence counter | B | seeded/config; not personal | PA-05-002, DEC-01, DEC-02, DEC-03 |
| `memberships` | `membership_number`, `alumni_id`, `status`, term, `suspension_reason`, `deceased_recorded_at` | P | membership status independent of account status; `membership_history` append-only | PA-05-001/003/008/009, BR-MEM-024 |
| `membership_cards` | `card_number`, `qr_token_hash`, validity, `revoked_reason` | P | QR resolves only to public verification page showing non-sensitive facts | PA-05-004, BR-MEM-015/016 |
| `membership_history`, `membership_renewals` | transition actor/reason, term, `amount`, `currency`, payment ref | A/F | append-only history; renewals idempotent | PA-05-005, BR-MEM-024 |
| `verification_cases` | applicant, `duplicate_flag`, `assigned_reviewer_id`, `decided_by`, `decision_reason`, timestamps | S | applicant sees own status + reason (PA-04-010); reviewers per `DEC-04 (provisional)` | PA-04-003/004/007/010 |
| `verification_evidence` | `evidence_type`, `checksum`, private `media_asset_id`, `manual_reference` | C | separate boundary: applicant, assigned reviewer, `membership.review`/`verify`, auditor — each download audited | PA-04-002, baseline §13.2, BR-MEM-008 |
| `verification_reviews`, `membership_appeals` | reviewer id, `action`, `note`, appellant statement, decision reason | S | named reviewer + reason mandatory; appeal decided by different reviewer | PA-04-003/005/007 |

### 2.4 Profiles and directory (schema §4)

| Tables | Personal data held | Class | Access boundary | Baseline trace |
| --- | --- | --- | --- | --- |
| `alumni_profiles` | `public_slug`, `display_name`, `headline`, `biography`, `profile_photo_asset_id`, `country_code`, `city`, `postal_address`, `date_of_birth`, `industry`, `current_employer`, `job_title` | P | per-field projection via `profile_visibility_settings`; contact/DoB can never be `public` | PA-06-001/002, PA-07-001/002, NFR-14 |
| `profile_employments`, `profile_educations`, `profile_skills`, `profile_links` | employer/title/dates, other institution, skills, URLs | P | member-owned professional data; normalised rows; validated URLs | PA-06-003/007, FR-X-010 |
| `profile_visibility_settings` | `field_key`, `visibility` ∈ `public`/`verified_members`/`connections`/`private` | P | single read path; change takes effect on next request + cache purge | PA-06-005, BR-COM-002 |
| `saved_members`, `user_blocks`, `connections` | saved shortlist notes, block reason, request status | P | owner-only shortlist; block gives mutual invisibility; `connections` only when accepted | PA-07-005/006, PA-08-002/004 |
| `media_assets` | `path`, `original_name`, `checksum`, `mime`, `size`, `visibility`, `quarantined`, `deleted` | P/C | private by default; `confidential` for evidence/resumes; signed 5-minute download | PA-25-005, BR-MED, NFR-06 |

### 2.5 Community and messaging (schema §4, continued)

| Tables | Personal data held | Class | Access boundary | Baseline trace |
| --- | --- | --- | --- | --- |
| `posts`, `post_media`, `comments`, `reactions`, `hashtags`, `post_hashtags`, `post_mentions` | author id, `body`, media, mentions, reaction type | P | visibility ∈ `public`/`members`/`connections`/`group`; sanitised rendering; rate limits | PA-08-006/008, NFR-06 |
| `community_groups`, `community_members` | group roster, role, `ban_reason`, joined/left/banned timestamps | P | department/batch/chapter-derived membership; group visibility + join policy | PA-08-007, PA-13 |
| `conversations`, `conversation_members`, `messages`, `message_attachments` | `subject`, message `body`, `edited_at`, `deleted_at`, `removed_reason`, attachment scan state | C | **participant authorization** (`left_at IS NULL`); non-participant `404`; no message body in notification/audit/log | PA-09-001/002/005/006, BR-COM-033..039 |
| `content_reports` | `reporter_id`, `snapshot_hash`, `snapshot_excerpt`, `decision_note` | S | reporter hidden from subject; moderator reads only reported evidence with audit | PA-08-005, PA-09-003, BR-COM-040..046 |

### 2.6 Career, mentorship, events and chapters (schema §5–§8)

| Tables | Personal data held | Class | Access boundary | Baseline trace |
| --- | --- | --- | --- | --- |
| `companies`, `recruiter_profiles`, `jobs`, `job_applications`, `job_application_events`, `referrals`, `resume` media | applicant identity, cover letter (≤4,000 chars), `expected_salary`, `consent_to_share`, resume | S | applicant + hiring contact only; recruiter sharing gated by consent; anonymised after retention | PA-10-001/003/006, BR-CAR-009/014 |
| `mentor_profiles`, `mentee_profiles`, `mentorship_requests`, `mentorship_matches`, `mentorship_sessions`, `session_feedback` | expertise, availability, `meeting_link`, goals, milestones, feedback | P/S | participants + programme managers; no other profile field shared; student intake gated | PA-11-001..007, BR-MEN-002/022 |
| `events`, `event_ticket_types`, `event_registrations`, `event_payments`, `event_attendance`, `event_certificates` | attendee identity, guest `email`/`phone`, QR hash, registration state | P | guest contact purged at event + 90 days; QR read shows no contact | PA-12-002/004/005/009, BR-EVT-024 |
| `media_albums`, `media_album_items`, `media_usages` | identifiable image subjects, `consent_confirmed`, `consent_reference` | P | public album only with `public` asset + subject consent; takedown within one request cycle | PA-01-006, BR-MED-006 |
| `chapters`, `chapter_memberships`, `chapter_committees`, `announcements` | chapter membership, leadership tenure, announcements | P/B | chapter scope; coordinator cannot touch another chapter | PA-13-001..006 |

### 2.7 Finance, donations, fundraising, scholarships (schema §9–§11)

| Tables | Personal data held | Class | Access boundary | Baseline trace |
| --- | --- | --- | --- | --- |
| `chart_of_accounts`, `financial_funds`, `fiscal_periods`, `budgets`, `budget_lines`, `journal_entries`, `journal_entry_lines`, `financial_transactions`, `expenses`, `approvals`, `approval_policies`, `reconciliations`, `payment_intents`, `payment_transactions`, `payment_refunds`, `payment_webhook_events`, `exchange_rates` | `donor_user_id` tombstone, amounts, `currency`, `exchange_rate`, `created_by`, `approved_by`, provider refs | F | scope-limited finance roles; maker-checker; posted entries + lines immutable; **no PAN/CVV, no bank credentials** | PA-14-001/002/006, PA-15-002/005, PA-25-003, BR-FIN-040/043/059 |
| `donations`, `donation_receipts`, `donation_campaigns`, `pledges`, `pledge_installments`, `fundraising_goals`, `scholarship_programmes`, `scholarship_applications` | donor identity, `is_anonymous`, receipt number, applicant data, award decision | F/S | anonymity hides donor in public/report/receipt but ledger + auditor retain true donor; applicant sees only own status/reason | PA-15-003/004, PA-16-002, PA-17-002/004, DEC-06 (provisional) |
| `report_exports` | exported filters, row counts, file reference | S | `report.export`/`audit.export` audited; masked and scoped | PA-23-003/004, PA-24-005 |

### 2.8 Governance, elections and audit (schema §12–§13)

| Tables | Personal data held | Class | Access boundary | Baseline trace |
| --- | --- | --- | --- | --- |
| `association_committees`, `committee_positions`, `committee_members`, `meeting_records`, `meeting_attendees`, `meeting_minutes`, `resolutions` | appointments, tenure, attendance, minutes | P/S | tenure expiry removes privilege; confidential records restricted | PA-19-001/006 |
| `complaints`, `disciplinary_cases`, `disciplinary_actions` | `complainant_id`, `subject_id`, case details, sanctions | C | confidential, access-logged; investigator cannot be complainant/subject/relative | PA-19-007, BR-GOV-036 |
| `elections`, `election_positions`, `election_candidates`, `election_eligibility_snapshots`, `ballots`, `ballot_selections`, `ballot_receipts`, `ballot_receipt_voids`, `election_results` | candidate identity, voter receipt, `ballot_hash`/`salt`, counts | E | `ballots` has no voter column; receipt proves participation, never choice; no choices in logs/audit/monitoring | PA-19-002/003/004/005/008/009, DEC-09 (provisional) |
| `roles`, `permissions`, `role_permissions`, `role_assignments`, `system_settings` | grants, scope, `starts_at`, `expires_at`, `granted_by` | A/B | seeded, expiring, auditable; no secrets in `system_settings` | PA-22-001/002/004/005/006 |
| `audit_logs`, `audit_log_seals`, `user_security_events` | `actor_id`, `action`, `before_values`, `after_values`, `request_id`, `ip`, `user_agent`, hash chain | A | append-only; app DB role `INSERT`+`SELECT` only; no secret/password/token/ballot choice in `before`/`after` | PA-24-001..006, BR-GOV-041, NFR-06 |

### 2.9 CMS, recognition and communication (schema §14–§15)

| Tables | Personal data held | Class | Access boundary | Baseline trace |
| --- | --- | --- | --- | --- |
| `cms_pages` (`page_type=legal`), `cms_articles`, `cms_menus`, `cms_menu_items`, `cms_homepage_sections`, `cms_redirects`, `content_revisions` | author id, legal-text versions, revision history | P/B | legal pages approved + versioned; historical revision preserved; sanitised HTML only | PA-20-001/002/003, PA-01-003, NFR-13 |
| `media_assets`, `media_folders`, `newsletter_subscriptions`, `email_suppressions` | uploader, consent reference, subscriber address, suppression reason | P | public assets require consent + alt text; unsubscribe honoured at send time | PA-20-005, PA-21-007, BR-MED-006 |
| `success_stories`, `featured_profiles`, `alumni_achievements`, `awards`, `award_cycles`, `award_nominations`, `nomination_reviews` | subject identity, `story_consent`, `consent_confirmed_at`, nominator/nominee, scores | P/S | story/feature publication requires subject consent + `public` + active membership; nominations confidential until announcement | PA-18-001/002/003, BR-REC-017 |
| `notifications`, `notification_templates`, `notification_deliveries`, `announcements`, `newsletter`, `newsletter_issues` | recipient, channel, terminal delivery state, provider reference | P | preferences per channel/category; mandatory transactional/governance notices cannot be disabled; no message body in delivery log | PA-21-001/002/003/004/005/006/007, BR-NOT-004/017 |

---

## 3. Lawful basis per processing activity

Basis codes used in the table:

- **B1 — Contract / membership terms.** Necessary to create and operate the account,
  verification, membership, and member-requested services (PA-02, PA-04, PA-05, PA-10, PA-11,
  PA-12, PA-15, PA-16, PA-17).
- **B2 — Legal / constitutional obligation.** Financial records, receipts, audit, election
  process and governance records (PA-14, PA-15, PA-19, PA-24, DEC-08/DEC-09 provisional).
- **B3 — Legitimate interests**, balanced and documented: platform security, abuse prevention,
  duplicate-identity detection, moderation, aggregate analytics, and defect investigation
  (PA-02-007/009, PA-04-006, PA-08-008, PA-23, PA-24-006, NFR-06). Subject to objection §6.4.
- **B4 — Consent**, granular, versioned, withdrawable (baseline §13.2; BR-IDN-015/016/017;
  DEC-11 provisional).

> **`JUDGMENT (baseline silent)`** — The baseline requires "Compliance: applicable privacy and
> data protection requirements" (§9) and "Applicable legal requirements" (§18) but names no
> statute and no lawful basis. B1–B4 are an engineering mapping of baseline activities to
> commonly recognised bases, not a claim that a specific regime applies. The association's
> authorised representative and legal counsel decide applicability and confirm or replace each
> basis before the privacy notice is published. Consent is never used as a blanket basis and
> consent never *grants* a permission ([`access-control.md`](access-control.md) §3.5).

| # | Processing activity | Data classes / tables | Basis | Conditions and trace |
| --- | --- | --- | --- | --- |
| 1 | Registration, email verification, login, logout, password reset, recovery | `users`, `user_credentials`, `password_reset_tokens`, `email_verification_tokens`, `user_sessions` | B1 + B3 | Registration creates no membership and no verified status (PA-02-001, BR-IDN-002); 60-minute single-use hashed tokens (BR-IDN-003/011); recovery restores session only (PA-02-010). |
| 2 | MFA, login throttling, suspicious-activity detection, session revocation | `user_mfa_methods`, `user_login_attempts`, `user_security_events` | B3 + B2 | Mandatory for privileged roles (PA-02-006, BR-IDN-012); five failures/15 m challenge, ten/60 m lock 30 m (BR-IDN-006); append-only evidence (PA-02-009). |
| 3 | Academic registry upkeep and source recording | `departments`, `degree_programmes`, `academic_cohorts`, `academic_records`, `academic_record_sources` | B1 + B2 | Administrator-owned (PA-03-005); only declared sources, no scraping (PA-04-008, PA-25-006); deactivation preserves history (PA-03-009). |
| 4 | Alumni verification, evidence review, duplicate detection, appeals | `verification_cases`, `verification_evidence`, `verification_reviews`, `duplicate_candidates`, `membership_appeals` | B1 + B3 | Typed private evidence, every download audited (PA-04-002); named reviewer + reason (PA-04-003); duplicate flagged never auto-merged (PA-04-006); authority `DEC-04 (provisional)`. |
| 5 | Membership lifecycle, cards, renewals, deceased/inactive records | `memberships`, `membership_cards`, `membership_history`, `membership_renewals` | B1 + B2 | Permanent alumni ID `DEC-03 (provisional)`; status independent of account status (PA-05-008); restricted visibility for deceased (PA-05-009). |
| 6 | Profile creation and member-managed professional data | `alumni_profiles`, `profile_*`, `profile_visibility_settings` | B1 + B4 | Contact/DoB `private` by default (PA-06-002); academic data stays registry-owned (PA-06-003); no evidence in profile (PA-06-006). |
| 7 | Directory publication and search | `alumni_profiles`, `user_consents`, search index, CDN cache | B4 | Requires `directory_publication` consent **and** per-field `public` **and** active membership (PA-01-004, PA-07-001/002, BR-COM-004, DEC-11 provisional). `directory_publication` defaults to withheld (BR-IDN-016). |
| 8 | Networking, posts, groups, blocking, reports/moderation | `posts`, `comments`, `reactions`, `community_groups`, `user_blocks`, `content_reports` | B1 + B3 | Sanitised content (PA-08-006); mutual invisibility on block (PA-08-004); rate limits and spam controls (PA-08-008); reporter identity not revealed (BR-COM-040..046). |
| 9 | Direct/group messaging and attachments | `conversations`, `conversation_members`, `messages`, `message_attachments` | B1 + B3 | Participant-only access, `404` for non-participants (PA-09-001); signed limited attachment access (PA-09-002); no E2EE claim; no body in logs/notifications. |
| 10 | Job postings, applications, referrals, recruiter sharing | `jobs`, `job_applications`, `recruiter_profiles`, `resume` media | B1 + B4 | Verified poster or career administrator (PA-10-001); applicant-only visibility (PA-10-003); sharing only with application-level consent (BR-CAR-009). |
| 11 | Mentorship matching, sessions, feedback, student intake | `mentor_profiles`, `mentorship_*`, `session_feedback` | B1 + B4 (`DEC-05`-adjacent student checks) | Student intake requires verified academic records and feature enablement (BR-MEN-002); no cross-profile field sharing; history retained (PA-11-006). |
| 12 | Event registration, guest handling, ticketing, attendance, QR, certificates | `event_registrations`, `event_attendance`, `event_certificates`, `event_ticket_types` | B1 + B2 | Guest is not an account holder; contact purged at event + 90 days (BR-EVT-024); QR token hashed, verification shows no contact (PA-12-005). |
| 13 | Chapter membership and leadership | `chapters`, `chapter_memberships`, `chapter_committees` | B1 + B2 | Chapter scope enforced; tenure expiry removes coordinator scope (PA-13-002/004). |
| 14 | Donations, receipts, refunds, campaigns, pledges, scholarships | `donations`, `donation_receipts`, `pledges`, `scholarship_applications` | B2 + B1 | Donor anonymity is a presentation preference, not a basis: hidden publicly, retained in ledger/audit (PA-15-004, DEC-06 provisional, BR-FIN-043); applicant sees own decision only (PA-17-004). |
| 15 | General ledger, approvals, reconciliation, financial reporting | `journal_entries`, `journal_entry_lines`, `approvals`, `reconciliations`, `report_exports` | B2 | Posted entries immutable (PA-14-002); maker ≠ checker (PA-14-006); permanent retention (BR-FIN-059); no card data (PA-25-003). |
| 16 | Elections, nominations, ballots, results | `elections`, `election_candidates`, `ballots`, `ballot_receipts`, `election_results` | B2 | Eligibility constitution-driven (DEC-09 provisional); one valid ballot per voter; ballot unlinkable (PA-19-003/004); no choices in logs. |
| 17 | Complaints, disciplinary cases, meeting minutes, resolutions | `complaints`, `disciplinary_cases`, `meeting_minutes`, `resolutions` | B2 + B3 | Confidential and access-logged (PA-19-007); minutes immutable once published (PA-19-006). |
| 18 | CMS, public pages, legal policies, media, recognition, success stories | `cms_pages`, `content_revisions`, `media_assets`, `success_stories`, `featured_profiles`, `award_nominations` | B1 + B4 | Legal pages versioned and approved; story/feature/media publication requires subject consent (BR-MED-006, BR-REC-017); public pages server-rendered (NFR-13). |
| 19 | Notifications, newsletters, announcements | `notifications`, `notification_deliveries`, `newsletter_subscriptions`, `email_suppressions` | B1 (transactional) + B4 (marketing) | `marketing_email` opt-in never bundled (BR-IDN-017); suppression checked at send time; mandatory security/account/transactional/governance notices cannot be disabled (BR-NOT-004). |
| 20 | Audit, security events, denied-privileged refusals | `audit_logs`, `audit_log_seals`, `user_security_events` | B2 + B3 | Same-transaction writes (PA-24-001); append-only with hash chain (PA-24-002/004); refusals recorded (PA-24-006); no secrets in `before`/`after`. |
| 21 | Analytics and scoped reports | `report_exports`, domain aggregates | B3 | Scoped to viewer role/scope (PA-23-002); exports audited with row count + filters (PA-23-004); large reports backgrounded (PA-23-003). |
| 22 | Consent capture, withdrawal, re-consent | `user_consents` | B2 + B4 | Append-only grant/withdrawal (BR-IDN-015); new `policy_version` requires fresh `privacy_policy`/`terms` consent before member features; `CONSENT_REQUIRED`. |
| 23 | Data export, account deletion | `data_export_requests`, `account_deletion_requests` | B2 + B1 | Export 30 days / private 7-day archive (BR-IDN-018); two-step deletion with blocking conditions (BR-IDN-019/020). |

---

## 4. Retention schedule

Retention is trigger-based: the clock starts at the event in the "Trigger" column, not at the
time a job happens to run. Disposition is **purge**, **anonymise**, **archive**, or **retain**.
Anonymisation replaces personal identifiers while preserving the record needed for audit,
finance, membership history, or reporting (baseline §7 rule 6, PA-22-007).
**No hard-delete path exists for `audit_logs`, posted journal entries, receipts,
`membership_history`, ballots (except the constitutional purge below), or election results**
([`threat-model.md`](threat-model.md) §2.6).

| Data class / tables | Period | Trigger | Disposition | Authority |
| --- | --- | --- | --- | --- |
| Email verification tokens, password reset tokens | 60 minutes | issue | purge (single-use, `used_at`) | BR-IDN-003/011, PA-02-004 |
| Account recovery requests + evidence reference | 14 days | request | purge case evidence | BR-IDN-014 |
| `user_login_attempts`, ordinary `user_security_events` | 24 months | event timestamp | aggregate into counters, then purge | BR-IDN-022 |
| Audit-relevant security events, consent records, deletion requests | longer audit retention (below) | closure | retain under audit schedule | BR-IDN-022, BR-GOV-041 |
| Audit records — financial, election, membership-decision, disciplinary | permanent | record creation | retain; hash chain + daily seals | BR-GOV-041, PA-24-002/004 |
| Other administrative audit records | ≥ 7 years | record creation | retain | BR-GOV-041 |
| `data_export_requests` archive | request fulfilled within 30 days; archive auto-deleted after 7 days | request / ready | purge private media asset | BR-IDN-018 |
| Account deletion grace | `system_settings.account.deletion_grace_days` | `AccountDeletionRequested` | scheduled → completed | BR-IDN-019, PA-22-007 |
| Consent grants and withdrawals | life of account + audit retention | withdrawal / closure | retain append-only, never delete grant | BR-IDN-015/022 |
| Academic records | while referenced by membership/verification; on user deletion identifiers anonymised, academic fact kept | reference released / deletion | anonymise | BR-ACA-015 |
| Verification evidence (documents) | bounded by the verification/membership retention decision; **exact window not fixed by the baseline** | case closure + approved window | purge documents; retain decision + reviewer + reason + alumni ID | PA-04-003/005, PA-05-003, BR-MEM; see §10 open items |
| Messages / conversations | while conversation exists; after 24 months inactivity archived, attachments cold-storage | last activity | archive; on participant deletion anonymise display, keep thread for other participant | BR-COM-039, PA-09-005 |
| Job applications and resumes | 12 months after job closes | job close | purge resume, anonymise application to counts; withdrawal anonymises immediately except audit | BR-CAR-014, PA-10-006 |
| Mentorship programme history | permanent; personal free-text may be purged after 5 years on request | programme close / request | retain history, purge free-text | BR-MEN-022, PA-11-006 |
| Event guest contact | event + 90 days | event completion | purge contact, replace with hashed reference; counts/attendance remain | BR-EVT-024, PA-12-009 |
| Notification delivery logs | 24 months metadata; recipient address hashed after 90 days | delivery | hash then purge at 24 months; no message bodies stored | BR-NOT-017, PA-21-004 |
| Public media assets | while published; takedown removes item and purges cache within one request cycle | takedown / withdrawal | remove public exposure | BR-MED-006, PA-20-005 |
| Recognition nominations and reviews | 5 years after cycle closes; then personal statements purged, award outcome retained | cycle close | purge statements, retain award fact | BR-REC-017, PA-18-002 |
| Complaints and disciplinary cases | 7 years after closure; then personal details purged, aggregate summary retained | case closure | anonymise | BR-GOV-036, PA-19-007 |
| Ballots and ballot receipts | default 5 years after the appeal window (default 30 days), then ballots purged; count summary + hashes retained | election archival | purge ballots, retain summary/hashes | BR-GOV-019, PA-19-003/004, DEC-09 (provisional) |
| Posted journal entries, lines, donation receipts | permanent | posting / issue | retain; corrections by reversal + correcting entry | BR-FIN-059, PA-14-002, PA-15-003 |
| Draft financial records | may be purged after 24 months | draft age | purge | BR-FIN-059 |
| `report_exports` files | 7 days | generation | purge | [`threat-model.md`](threat-model.md) §2.5 |
| Incident record + timeline | 3 years | incident close | retain encrypted, access-restricted | [`incident-response.md`](../../09-operations/incident-response.md) §6 |
| Incident-relevant exported logs | 1 year | incident close | retain | same §6 |
| Metrics snapshots and traces | 90 days | collection | purge | same §6 |
| Backups | per `../09-operations/backup-recovery.md`; RPO ≤ 15 min, RTO ≤ 4 h | backup schedule | encrypted, access-restricted, restore-tested | NFR-08, NFR-09, PA-26-003 |

```mermaid
flowchart TD
  A["Processing need ends<br/>or data subject requests"] --> B{"Legal / constitutional<br/>hold? (BR-FIN-059,<br/>BR-GOV-019/041,<br/>PA-14/19/24)"}
  B -- yes --> C["Retain record<br/>audit · ledger · receipt<br/>membership history · result"]
  C --> C1["Restrict access + scope<br/>no routine read path"]
  B -- no --> D{"Needed for audit,<br/>dispute or aggregate<br/>reporting?"}
  D -- yes --> E["Anonymise identifiers<br/>keep facts + counts"]
  D -- no --> F["Purge<br/>private disk object + DB row<br/>+ cache/search reindex"]
  E --> G["Audit the disposition<br/>(actor, reason, request_id)"]
  F --> G
  C1 --> G
```

**Deceased/inactive members** (PA-05-009): record moves to restricted visibility, is removed
from directory and messaging, and remains visible only to authorised administrators.
**`JUDGMENT (baseline silent)`** — the baseline does not decide whether privacy rights extend
to deceased members; treat memorial handling as an association policy item with legal review,
and never expose contact data to family or third parties without an authorised process.

---

## 5. Data-subject rights: implementation, not prose

Requests are served from a single authenticated flow; identity is re-verified before disclosure,
responses are generic for unknown accounts (BR-IDN-023), and every request/fulfilment writes
`audit_logs` + `user_security_events`. No secret, third-party personal data, verification
document, ballot choice, or private message body is ever included in a response
(PA-02-012, PA-24-005, `access-control.md` §3.6).

```mermaid
sequenceDiagram
  participant S as Data subject
  participant A as Auth + identity re-check
  participant P as PAAN handlers/jobs
  participant AU as audit_logs / user_security_events
  participant ST as Private object storage
  S->>A: Sign in / verify out-of-band identity
  A->>P: Scoped request (own record only)
  P->>AU: Record request (actor, type, request_id)
  alt Access / portability
    P->>ST: Build private JSON + attachments manifest
    P-->>S: Download via signed, expiring URL (BR-IDN-018)
  else Correction
    P->>P: profile.update.own / community.profile.correct / appeal
  else Erasure
    P->>P: Blocking check (BR-IDN-020) → scheduled → anonymise
  else Objection / withdrawal
    P->>P: withdrawn_at + suppression + directory reindex
  end
  P->>AU: Record fulfilment + disposition
```

### 5.1 Right of access

- Own profile, membership status/card, exports, consent history, security events (limited),
  and verification status with decision reason are available to the subject
  (PA-04-010, PA-05-004, PA-06, PA-07, BR-IDN-018/021).
- `user.view` for staff does **not** read private profile fields or evidence;
  `community.profile.inspect` + audit is required ([`access-control.md`](access-control.md) §3.5).
- Third-party requests: verify authority and scope; respond with the minimum necessary;
  no account-existence disclosure (BR-IDN-023).

### 5.2 Right to erasure

- Two-step flow `requested → blocked → scheduled → completed` in `account_deletion_requests`;
  blocking conditions are open financial obligation, open disciplinary case, and active elected
  office (BR-IDN-019/020, PA-22-007).
- Completion anonymises `name`, `display_name`, email tombstone, `phone`, profile contact fields;
  removes credentials, sessions, MFA, marketing consent; **retains** ledger entries, receipts,
  audit logs, `membership_history`, verification decision, academic fact, and the permanent
  alumni ID (BR-IDN-019, BR-ACA-015, BR-FIN-059, DEC-03 provisional).
- Suspension and membership status are independent of account status; audit history survives
  (PA-05-008). Erasure is never achieved by mutating audit, posted finance, ballots, or results.

### 5.3 Right to portability

- `data_export_requests` produces a machine-readable archive (JSON + attachments manifest)
  within 30 days, stored on a private disk as `media_assets` with `visibility=private`,
  auto-deleted after 7 days (BR-IDN-018).
- Includes member-owned profile and professional data, consent history, and the subject's own
  application/registration records. **Excludes** verification document bytes, other members'
  data, private message threads, ballot choices, secrets/tokens, and internal audit state
  except the subject's own event entries. Failed/partial exports are deleted, not left readable.

### 5.4 Right to object / withdraw consent

- Withdrawal writes `withdrawn_at` and never deletes the grant (BR-IDN-015). Effects:
  directory listing removed + cache purged + search reindexed in the same transaction
  (BR-COM-004); `story_consent` unpublishes immediately; media takedown within one request
  cycle (BR-MED-006); `featured_profiles` removed; `marketing_email` sets an
  `email_suppressions` entry checked at send time (BR-IDN-017, BR-NOT-004).
- `marketing_email` is opt-in and never bundled with registration; `directory_publication`
  defaults to withheld (BR-IDN-016, DEC-11 provisional).
- **`JUDGMENT (baseline silent)`** — the baseline has no general "object to legitimate-interest
  processing" workflow. Working rule: accept and record the objection, stop the optional
  processing (analytics profiling, non-essential communications) while the association reviews
  it, and continue only processing required by contract, legal obligation, security, or audit
  (B1/B2/B3 with documented balancing). An objection never overrides B2 records. Legal review
  determines whether a formal objection right applies and its response deadline.

### 5.5 Right to rectification

- Member-owned professional fields: `profile.update.own`; academic fields remain
  administrator-owned (PA-06-003, PA-03-005). Admin corrections require
  `community.profile.correct`, reason, member notice, and audit; no office-only shortcut.
- Verification decisions can be challenged through `membership_appeals` decided by a different
  reviewer (PA-04-007); academic disputes through `academic.record.dispute` with recorded reason.

### 5.6 Right to restriction (working equivalent)

**`JUDGMENT (baseline silent)`** — no explicit restriction right is specified. The platform's
working equivalents are: self-deactivation, membership suspension (access revoked at request
time, PA-05-006), profile `hidden`/`memorial` status, directory consent withdrawal, and block.
These limit processing exposure without mutating retained records; the association decides
whether a formal restriction state is required.

---

## 6. Cross-border transfer rules

**`JUDGMENT (baseline silent)`** — the baseline does not name a hosting jurisdiction, a
transfer mechanism, or a regulator. PAAN serves alumni worldwide, so these are engineering
controls that apply regardless of country; the legal mechanism (adequacy decision, standard
contractual clauses, or other lawful transfer tool) is an association/legal decision.
Deployment topology is described in
[`docs/02-architecture/deployment-architecture.md`](../02-architecture/deployment-architecture.md);
this document does not fix a country.

| Flow | What may cross | Rule | Trace |
| --- | --- | --- | --- |
| Member in country A → PAAN in country B (remote access) | Only the viewer's entitled projection | This is remote access, not a disclosure to a new controller; enforce `visibility.Apply`, membership status, block, scope, MFA; no bulk export without `report.export`/`audit.export` | PA-07-001, PA-23-004, NFR-14 |
| Public website / CDN / sitemap / RSS | Only explicitly `public` fields of active verified members with `directory_publication` consent | Allow-list projection; `email`, `phone`, `exact_address`, DoB, evidence, finance, ballots never reach a public cache or search index | PA-01-004, PA-07-002, NFR-13 |
| Payment provider (DEC-12 provisional) | Amount, currency, purpose ref, provider-hosted token, receipt ref | **No PAN/CVV or bank credentials in PAAN**; provider-hosted checkout or compliant tokenization; webhook raw-body signature verified before business fields; replay-safe by `(provider, provider_event_id)` | PA-15-002, PA-25-002/003, DEC-12, BR-FIN-040 |
| Email / notification provider | Recipient address, template id, declared variables | Processor contract required; delivery metadata retained per BR-NOT-017; **no message body or personal data in logs**; suppression honoured at send time | PA-21-002/004, BR-NOT-012/017 |
| S3-compatible object storage | Private objects only | Private disk by default; generated object keys; signed expiring download (`storage.TemporaryURL`, `urls.TemporarySignedRoute`, `middleware.ValidateSignature`), `Cache-Control: no-store`; no permanent URL for `confidential` evidence/resumes | PA-25-005, PA-03-007, PA-04-002, BR-MED |
| Optional academic verification channel | Declared academic facts only, with consent | Integration disabled by default; enable only with configured credentials **and** a consent record; no scraping or unofficial database access | PA-25-006, PA-04-008, BR-ACA-011 |
| Optional Google OAuth | Verified provider email + subject | `state` + PKCE; never auto-link an unverified provider email; no membership or role claim trusted from provider | PA-02-005, `authentication.md` |
| Analytics / observability | Aggregates and request IDs only | No personal data, secrets, tokens, ballot choices, card data, or verification bytes in logs/metrics/traces; `request_id` is a correlation key, not a profile | PA-26-001, NFR-10, FR-X-014 |
| Support / staff access | Least-privileged projection | Role + scope + ownership + expiry; privileged reads audited; private data needs explicit permission; no standing access to production data | PA-22-002, PA-24-005, `access-control.md` §3 |

Additional transfer controls: TLS in transit and encryption at rest (baseline §13.1.11/12,
NFR-06); `crypt.Encrypted[T]` for fields that must be reversible (MFA secret, `encryption.md`);
processor/sub-processor register and data-processing terms before enabling any adapter
(`DEC-12 (provisional)`); data minimisation before sending; and the right to withdraw
marketing/directory consent applies to downstream processors too (send-time suppression).

---

## 7. Personal-data breach: notification steps

A **personal-data breach** is any confirmed or reasonably suspected exposure, loss,
unauthorised access, or disclosure of personal data. It is declared at least **SEV-1** when
personal or financial data is exposed (incident-response §1); election-integrity doubts and
audit-chain breaks are also SEV-1. Severity follows impact, not cause. The runbook in
[`incident-response.md`](../../09-operations/incident-response.md) §3–§6 remains authoritative
for the incident lifecycle; this section adds the privacy-specific decision points.

```mermaid
sequenceDiagram
  participant D as Detection<br/>alert · report · audit review
  participant IC as Incident commander
  participant SL as Security lead
  participant AR as Association representative
  participant M as Communications lead
  D->>IC: Triage (first 10 min): what, since when,<br/>whose records, being written now?
  IC->>SL: Declare SEV-1, name scribe, preserve evidence first
  SL->>SL: Snapshot logs + audit_logs + webhook_events<br/>before any change (IR §5.4)
  SL->>SL: Contain: revoke sessions/tokens, rotate secrets,<br/>disable exploited path
  SL->>AR: Assess: data categories, subjects, record count,<br/>window, likely consequences
  AR->>SL: Decide notification duty (association is controller)
  M->>M: Draft factual notice; approve with AR<br/>(money/privacy/election)
  M->>D: Publish status + direct member notices<br/>(no personal data, no speculation)
  IC->>IC: Verify + close; postmortem ≤5 business days
```

1. **Detect and triage (first 10 minutes).** Record what is broken, first bad timestamp (not
   discovery time), affected people/record count, whether wrong data is still being written,
   whether personal or financial data is exposed, and what changed recently
   (incident-response §3.2). A privacy exposure uses containment option "revoke the access
   path, preserve logs, assess scope before any public statement" (§3.4).
2. **Declare and staff.** Create `INC-<yyyy-mm-dd>-<n>`, set SEV-1, name incident commander,
   scribe, operations lead, communications lead, and security lead (§3.3, §2). The IC is never
   the person typing the risky commands when a second person is available.
3. **Preserve evidence before changing anything.** Snapshot `audit_logs`, `user_security_events`,
   `payment_webhook_events`, access logs, and affected hosts; copy, then contain (§5.4).
   Never edit audit, posted finance, ballots, or results to "clean up" after a breach
   (PA-24-002, PA-14-002, PA-19-004).
4. **Contain.** Revoke affected sessions and `personal_access_tokens`, rotate exposed secrets,
   disable the exploited path. For a compromised provider adapter, disable it and fall back;
   for election integrity, freeze the election and preserve ballots (§3.4, §5.6).
5. **Assess from evidence, not guesses.** Use audit/access logs to establish data categories
   (identity, contact, verification evidence, message body, finance, ballot), whose data, how
   many records, and the time window. Include third-party processors in scope. Do not place
   screenshots of personal data in incident channels (§4.6).
6. **Escalate to the controller.** Notify the association's authorised representative and
   privacy contact immediately; the association, not the developer, owns the legal decision
   (baseline §12, incident-response §5.4). Record the decision and its basis in the incident
   timeline.
7. **Notify affected members when risk is high.** Facts and next update time only: what
   happened, categories of data involved, approximate count/segment, likely consequences, what
   is being done, and a contact path (§4). Approved by the communications lead and the
   association representative for anything touching money, privacy, or elections.
8. **External/regulator notification.** **`JUDGMENT (baseline silent)`** — the baseline fixes no
   statutory clock or regulator. Working engineering targets: assess within 24 hours of
   declaration; if a notifiable breach is confirmed, prepare the regulator/authority notice
   within **72 hours** of awareness and notify affected individuals **without undue delay**
   where the risk is high. These numbers are planning targets aligned to common statutory
   windows; they are **not** baseline requirements. The association's legal adviser confirms
   applicability, recipient, content, and deadline before anything is sent.
9. **Recover, verify, close.** Restore service per runbook; verify monitoring **and** business
   checks — ledger balances, membership counts, audit chain, no duplicate donations, ballots
   consistent (§3.5). Close only after 60 minutes healthy, reconciliation complete or owned,
   and member-visible impact communicated (§3.6).
10. **Post-incident.** Blameless postmortem within 5 business days (§7); forced credential
    rotation, review of role assignments, and a new preventive/detective control. Preserve the
    incident record + timeline 3 years, logs 1 year, metrics 90 days, provider correspondence
    and member communications 3 years (§6). Notify the auditor role for finance/audit-chain
    incidents (§5.5).

**Notification content must never include:** passwords/hashes, tokens, TOTP/recovery codes,
verification document bytes, `student_identifier`/`national_id`, card data, ballot choices,
private message bodies, or another member's contact details. Public status updates use
categories, not identities ([`threat-model.md`](threat-model.md) §2.6, FR-X-014).

---

## 8. Consent and privacy-notice lifecycle

- `user_consents` is append-only: `consent_key`, `policy_version`, `granted_at`, `withdrawn_at`,
  `source` (BR-IDN-015). The canonical field name follows
  [`access-control.md`](access-control.md) §10 reconciliation; this document does not re-decide
  schema conflicts.
- Privacy notice and membership terms are CMS `cms_pages` with `page_type=legal`; publishing
  requires approval and an immutable revision, and the historical revision is preserved
  (PA-20-003, [`access-control.md`](access-control.md) §3.3.6).
- A new `policy_version` requires fresh `privacy_policy` and `terms` consent before member-only
  features are available (BR-IDN-015); the notice states purposes, B1–B4 bases, retention
  table §4, rights §5, transfer categories §6, and the association contact for breaches §7.
- Consent never grants a permission; it gates exposure ([`access-control.md`](access-control.md)
  §3.5). Marketing opt-in is separate from policy acceptance and from `directory_publication`
  (BR-IDN-016/017).
- **Language** (DEC-10 provisional, NFR-15): the notice ships in English initially and must be
  Bangla-ready; translation is an association decision, not a code-path assumption.

---

## 9. Traceability matrix

| Baseline / sibling requirement | Where satisfied in this document |
| --- | --- |
| Baseline §9 security table; §13.1 security 1–17; NFR-06 | §1, §2, §6, §7; controls detailed in [`threat-model.md`](threat-model.md) §2 and [`access-control.md`](access-control.md) §3 |
| Baseline §12 ownership, authorised representatives, approval of privacy policy/terms | §1, §7 step 6, §8 |
| Baseline §13.2 privacy 1–10 (consent, acceptance, visibility, export, deletion, retention, sensitive documents, privacy-aware indexing, correction, withdrawal) | §2, §3, §4, §5, §8 |
| Baseline §13.3 audit fields; PA-24-001…006 | §2.8, §3 activity 20, §4, §5, §7 step 3 |
| PA-01-004, PA-06, PA-07, NFR-14, DEC-11 (provisional) | §2.4, §3 activities 6/7, §5.1, §6 public/CDN row |
| PA-02, PA-03-005/007, PA-04-002/003/004/008/010, PA-05-003/008/009 | §2.1–§2.3, §3 activities 1–5, §4 |
| PA-08, PA-09, PA-10-006, PA-11-006, PA-12, PA-13 | §2.5–§2.6, §3 activities 8–13, §4 |
| PA-14-002, PA-15-003/004, PA-16, PA-17-004, PA-19-003/004, PA-23-004 | §2.7–§2.8, §3 activities 14–17/21, §4 |
| PA-18, PA-20, PA-21, PA-22-007, PA-25-003/005/006, PA-26-003 | §2.9, §3 activities 18–19/22–23, §4, §6 |
| NFR-07 transactional, NFR-08 backup, NFR-09 recovery, NFR-10 observability, NFR-13 SEO | §4 audit/backup rows, §5.1, §6 analytics/CDN rows |
| DEC-01/02/03 membership fee, lifetime, permanent alumni ID | §2.3, §3 activity 5, §4, §5.2 |
| DEC-04/05 verification authority, scoped department access | §2.2–§2.3, §3 activities 3/4 |
| DEC-06 donor anonymity; DEC-07/08 multi-level approval, fiscal year | §2.7, §3 activities 14/15 |
| DEC-09 election eligibility; DEC-10 language | §2.8, §3 activity 16, §4 ballots, §8 |
| DEC-11 public alumni data consent; DEC-12 payment providers | §3 activity 7, §5.4, §6 |
| FR-X-010 visibility on every personal read; FR-X-011 same-transaction audit; FR-X-014 no secrets in logs | §1, §2, §5, §6 |
| [`incident-response.md`](../../09-operations/incident-response.md) §1–§7 | §7 steps 1–10 |

---

## 10. Residual risk, open decisions and verification

**Open items requiring association/legal approval (none are treated as final policy):**

1. **`JUDGMENT (baseline silent)`** — lawful bases B1–B4 and the applicability of any specific
   data-protection regime (§3). Legal counsel confirms or replaces them.
2. **`JUDGMENT (baseline silent)`** — transfer mechanism (adequacy, standard contractual
   clauses, other) and hosting jurisdiction (§6). All `DEC-xx` items remain provisional.
3. **`JUDGMENT (baseline silent)`** — regulator clock and individual-notice deadline (§7 step 8:
   24 h / 72 h are engineering planning targets, not baseline requirements).
4. **`JUDGMENT (baseline silent)`** — exact verification-evidence retention window (§4). The
   baseline fixes the disposition (purge documents, retain decision/alumni ID) but not the
   number of years; `privacy-policy-requirements.md` must not publish an invented duration.
5. **`JUDGMENT (baseline silent)`** — general objection workflow, restriction equivalent, and
   deceased-member rights (§5.4/§5.6/§4). These are working mappings to existing states only.
6. A consolidated retention/data-dictionary artifact referenced by `identity.md` BR-IDN-019 is
   not present in this workspace; the domain BR rules in §4 are the working source until it is
   added. The `user_consents` field-name conflict between the checked-in scaffold and
   [`schema-specification.md`](../04-database/schema-specification.md) §1 is resolved by
   [`access-control.md`](access-control.md) §10 and is not re-decided here.
7. Framework beta risk: Laravel Go v0.2.0 behaviour for encryption, signed URLs, session
   revocation and file storage must be verified against the installed docs; no claim of
   "compliant" is made from framework presence alone (ADR-002; [`threat-model.md`](threat-model.md) §3.1).

**Verification of this specification in code/tests** (no production testing):

- Payload tests assert `private` and `confidential` fields absent for each viewer class —
  PA-06-001/002, PA-07-001/002, FR-X-010; see TC-PRF-001 and TC-VER-001 in
  [`docs/08-testing/test-cases.md`](../08-testing/test-cases.md).
- Schema/migration assertions: UUIDv7 domain keys, `ForeignID("user_id")`, explicit referential
  actions, append-only `audit_logs` with DB privileges `INSERT`+`SELECT` — FR-X-009, PA-24-002.
- Retention job tests with clock travel for every row in §4: 24 m security events, 12 m
  applications, 90 d guest contact, 5 y ballots, permanent finance/audit.
- Rights tests: export produced within 30 d and purged after 7 d; deletion blocked by open
  obligation and tombstoned on completion; withdrawal removes directory listing and reindexes
  in the same transaction; marketing suppression at send time.
- Breach readiness: restore drill and audit-chain verification per
  [`docs/08-testing/testing-strategy.md`](../08-testing/testing-strategy.md) and
  [`incident-response.md`](../../09-operations/incident-response.md) §8; no live personal data
  is used in tests or fixtures.

**Residual risk after these controls:** over-sharing by members who mark fields `public`;
third-party processor incidents; stale CDN cache after a visibility change; legal scope of
consent for directory and student mentees; donor-anonymity nuance; cross-border legal
interpretation; and the human elements of breach assessment and notification. These are
tracked in [`threat-model.md`](threat-model.md) §3 residual risks and require the association's
governance decisions, not a code-only fix.
