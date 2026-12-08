# 03 · Membership & Verification Domain

Requirement coverage: **PA-04** (verification evidence, review, approval,
rejection, appeals), **PA-05** (membership status, cards, renewals,
suspension), supporting **PA-02**, **PA-06**, **PA-07**, **PA-23**.
Provisional decisions referenced: **DEC-01** (fee optional/configurable),
**DEC-02** (lifetime membership as a type), **DEC-03** (permanent alumni ID),
**DEC-04** (authorised membership committee is the verification authority).

---

## 1. Purpose and boundary

Membership answers one question with legal and social weight: *is this person a
verified alumnus of this association?* Registration is not membership. A
verified email is not membership. Membership is a decision made by an authorised
human (or an authorised academic-record match), recorded with evidence, a
reviewer, a reason, and an appeal path.

| In scope | Out of scope |
| --- | --- |
| Verification cases, evidence, reviews, decisions, appeals | Academic hierarchy and record authoring (`academic.md`) |
| Membership types, terms, status, history | Account credentials and sessions (`identity.md`) |
| Alumni ID issuance (DEC-03) and permanence | Profile content and visibility (`community.md`) |
| Digital membership cards | Fee collection mechanics and ledger (`finance.md`) |
| Renewals, expiry, suspension, reinstatement, resignation | Chapter membership (`chapters.md`) |
| Duplicate identity detection and flagging | Role/permission definitions (`07-security/access-control.md`) |
| Membership-scoped notifications triggers | Public directory rendering rules (`community.md`) |

**Boundary rule.** Only this domain writes `memberships`, `membership_cards`,
`verification_cases`, `verification_evidence`, `verification_reviews`,
`membership_history`, `membership_appeals`, `membership_renewals`,
`duplicate_candidates`. Other domains read membership *state* through a
read model and react to events; they never flip a status. Identity's
`users.status` and membership's `memberships.status` are independent columns
with independent lifecycles.

---

## 2. Aggregate roots and entities

| Aggregate root | Entities | Table |
| --- | --- | --- |
| `MembershipType` | — | `membership_types` |
| `Membership` | history, card, renewals | `memberships`, `membership_history`, `membership_cards`, `membership_renewals` |
| `VerificationCase` | evidence, reviews, appeal | `verification_cases`, `verification_evidence`, `verification_reviews`, `membership_appeals` |
| `DuplicateCandidate` | — | `duplicate_candidates` |
| `AlumniIdSequence` | — | `alumni_id_sequence` |

A user has at most **one** membership row in a non-terminal state
(`pending_verification`, `active`, `suspended`, `expired`); renewals and
reinstatements create a new row in the chain via `previous_membership_id`, and
old rows move to a terminal historical status (`expired`, `resigned`,
`superseded`). Historical rows are never deleted.

```mermaid
erDiagram
    users ||--o{ memberships : holds
    membership_types ||--o{ memberships : classifies
    memberships ||--o{ membership_cards : issues
    memberships ||--o{ membership_history : records
    memberships ||--o{ membership_renewals : renews
    users ||--o{ verification_cases : submits
    verification_cases ||--o{ verification_evidence : contains
    verification_cases ||--o{ verification_reviews : reviewed_by
    verification_cases ||--o{ membership_appeals : appealed_by
    academic_records ||--o{ verification_cases : substantiates
    verification_cases ||--o| memberships : produces
    duplicate_candidates }o--|| users : primary_user
    duplicate_candidates }o--|| users : candidate_user
```

---

## 3. Business rules

| ID | Rule |
| --- | --- |
| BR-MEM-001 | Registration creates no membership. The first membership row is created (`pending_verification`) only when the member submits a verification case, or by an administrator when importing an existing alumnus. |
| BR-MEM-002 | A user may have at most one membership in `pending_verification`, `active`, `suspended`, or `expired` status at any time. Enforced by a partial unique index on `memberships(user_id)` for those statuses. |
| BR-MEM-003 | `membership_types` is seeded data (e.g. `general`, `life`, `student`, `honorary`). Fee, billing period, and approval requirement are configuration, not code. Lifetime memberships (DEC-02) have `billing_period = lifetime` and `expires_at = NULL`. |
| BR-MEM-004 | Only holders of `membership.verify` may move a case to `verified` or `rejected`. `membership.review` may triage, request information, assign reviewers, and escalate but may not decide. |
| BR-MEM-005 | A decision requires a non-empty reviewer, a decision reason, and a decision timestamp. Rejection additionally requires a member-visible reason (BR from baseline acceptance: "Rejection must contain a reason"). |
| BR-MEM-006 | A reviewer may not decide a case they submitted, a case in which they are the applicant's declared relative, or a case they previously appealed on. Self-review attempt returns `SELF_REVIEW_FORBIDDEN` and writes a security event. |
| BR-MEM-007 | Resubmission creates a **new** `verification_cases` row linked by `previous_case_id` and keeps the prior case, its evidence, its reviews, and its decision intact. Nothing is overwritten. |
| BR-MEM-008 | Evidence files are private (`media_assets.visibility = confidential`), checksummed, and downloadable only by the applicant, assigned reviewers with `membership.review`, the verification authority, and auditors. Every download is audited. |
| BR-MEM-009 | Verification requires at least one evidence item and at least one linked academic record. An academic record already `verified` by the academic authority satisfies the academic-information requirement but not the identity requirement: at least one identity-bearing document (student ID, national ID, or equivalent) is required. |
| BR-MEM-010 | Duplicate detection runs on submission and nightly: exact match on `(department_id, student_identifier)`, exact match on normalised name + graduation year, and fuzzy match on name + email/phone. A hit creates `duplicate_candidates` and sets `verification_cases.duplicate_flag = true`; it never auto-rejects. |
| BR-MEM-011 | Members with `duplicate_flag = true` cannot be auto-approved; a human decision is mandatory and the duplicate resolution outcome is recorded (`distinct_person`, `merged`, `fraud_confirmed`). |
| BR-MEM-012 | Alumni ID (DEC-03) is generated exactly once per person, at first `verified` decision, from `alumni_id_sequence` under row lock. Format: `PAAN-<issue_year>-<6-digit zero-padded sequence>`; the year is the issuance year and never changes. |
| BR-MEM-013 | Alumni ID is permanent and immutable. It is never reused, never reissued after deletion, and never derived from mutable data (not from department, batch, or email). A lost card reprints the same ID. |
| BR-MEM-014 | `memberships.membership_number` is a per-term human-readable reference; `memberships.alumni_id` is the permanent association identity. Both appear on the card; only `alumni_id` survives renewal. |
| BR-MEM-015 | A membership card exists only for `active` memberships. Card status is `active`, `expired`, `revoked`, or `replaced`. Regenerating a card revokes the previous row and issues a new one with a new QR token. |
| BR-MEM-016 | Card QR tokens are random 256-bit values, stored hashed, and resolve to a signed verification endpoint that shows name, alumni ID, membership type, and validity — never contact data or documents. |
| BR-MEM-017 | Renewal creates a new membership row with `previous_membership_id` set, copies type and card entitlements, and requires a payment when the type's fee > 0 (DEC-01). The old row becomes `expired` when the new term starts; overlap is not allowed. |
| BR-MEM-018 | Expiry is a scheduled transition evaluated daily from `expires_at`. Lifetime memberships never expire. A 30-day grace period is configurable (`system_settings.membership.grace_days`); during grace the membership stays `active` with `in_grace = true`. |
| BR-MEM-019 | Suspension (`suspended`) is an administrative action with a mandatory reason, optional end date, and immediate effect on member-only access. It preserves the membership row, history, card (card becomes `revoked`), and all association records. |
| BR-MEM-020 | Reinstatement returns `suspended` → `active` without changing the term end date unless the administrator explicitly extends it (recorded in history). |
| BR-MEM-021 | Resignation is member-initiated (`active`/`suspended` → `resigned`) and irreversible without a new verification case. Financial obligations must be settled or explicitly waived before resignation completes. |
| BR-MEM-022 | An appeal may be filed within 30 days of a rejection decision (`membership_appeals`). One open appeal per case. The appeal reviewer must not be the original deciding reviewer. |
| BR-MEM-023 | Appeals decide `upheld` (rejection stands) or `granted` (case reopens as `resubmitted` with the appeal reference). The original decision is never mutated. |
| BR-MEM-024 | `membership_history` receives one row per status transition with `from_status`, `to_status`, actor, reason, and timestamp. It is append-only. |
| BR-MEM-025 | Suspended, expired, resigned, and rejected members remain visible to administrators and auditors but are excluded from verified-member directory output, messaging, and posting. |
| BR-MEM-026 | Deceased members: membership moves to `deceased` (terminal) via `membership.record_deceased`; the profile is restricted per association policy, cards are revoked, and no further notifications are sent except to the family contact if recorded. |
| BR-MEM-027 | Membership fees, when applicable, are posted through finance as `membership_fee` transactions and linked to the membership row; membership never writes ledger rows directly. |

Statuses — `memberships.status`: `pending_verification`, `active`, `suspended`,
`expired`, `rejected`, `resigned`, `deceased`, `superseded`.

`verification_cases.status`: `draft`, `submitted`, `under_review`,
`info_requested`, `verified`, `rejected`, `resubmitted`, `appealed`,
`withdrawn`, `escalated`.

---

## 4. State machines

### 4.1 Membership lifecycle (baseline PA-05 diagram, made explicit)

```mermaid
stateDiagram-v2
    [*] --> pending_verification: verification case submitted
    pending_verification --> active: verification approved
    pending_verification --> rejected: verification rejected
    rejected --> pending_verification: resubmission accepted
    active --> suspended: administrative suspension
    suspended --> active: reinstated
    active --> expired: term end
    suspended --> expired: term end while suspended
    expired --> active: renewal approved
    active --> resigned: member resigns
    suspended --> resigned: member resigns
    active --> superseded: renewal replaces term
    expired --> superseded: renewal replaces term
    active --> deceased: recorded deceased
    rejected --> [*]
    resigned --> [*]
    deceased --> [*]
    superseded --> [*]
```

| # | From → To | Actor | Permission | Emitted event | Audit |
| --- | --- | --- | --- | --- | --- |
| M1 | ∅ → `pending_verification` | Applicant (case submission) or admin import | ownership / `membership.create` | `VerificationSubmitted` | required for admin import |
| M2 | `pending_verification` → `active` | Verification authority | `membership.verify` | `AlumniVerified`, `MembershipActivated` | required |
| M3 | `pending_verification` → `rejected` | Verification authority | `membership.verify` | `VerificationRejected` | required, reason |
| M4 | `rejected` → `pending_verification` | Applicant resubmits / appeal granted | ownership / `membership.appeal.decide` | `VerificationResubmitted` | required |
| M5 | `active` → `suspended` | Administrator | `membership.suspend` | `MembershipSuspended` | required |
| M6 | `suspended` → `active` | Administrator | `membership.reinstate` | `MembershipReinstated` | required |
| M7 | `active` → `expired` | Scheduler (term end) | system | `MembershipExpired` | automatic history row |
| M8 | `expired` → `active` | Administrator after renewal payment | `membership.renew` | `MembershipRenewed` | required |
| M9 | `active`/`suspended` → `resigned` | Member (or admin on documented request) | ownership / `membership.resign` | `MembershipResigned` | required |
| M10 | `active`/`expired` → `superseded` | System during renewal | system | `MembershipSuperseded` | automatic |
| M11 | `active` → `deceased` | Administrator | `membership.record_deceased` | `MemberRecordedDeceased` | required |
| M12 | `active` → `expired` (grace) | Scheduler | system | `MembershipEnteredGrace` | automatic |

Guards: M2 requires a `verified` case with a reviewer and a linked academic
record (BR-MEM-009) and issues the alumni ID once (BR-MEM-012). M5 requires a
reason and revokes cards. M8 requires settlement when fee > 0.

### 4.2 Verification case (PA-04)

```mermaid
stateDiagram-v2
    [*] --> draft: case created
    draft --> submitted: applicant submits evidence
    submitted --> under_review: reviewer claims case
    under_review --> info_requested: more evidence needed
    info_requested --> under_review: applicant responds
    under_review --> verified: decision approve
    under_review --> rejected: decision reject
    under_review --> escalated: escalate to committee
    escalated --> verified: committee approves
    escalated --> rejected: committee rejects
    rejected --> appealed: appeal filed
    appealed --> resubmitted: appeal granted
    appealed --> rejected: appeal upheld
    resubmitted --> submitted: new case supersedes
    draft --> withdrawn: applicant withdraws
    submitted --> withdrawn: applicant withdraws
    verified --> [*]
    rejected --> [*]
```

| # | From → To | Actor | Permission | Event | Audit |
| --- | --- | --- | --- | --- | --- |
| V1 | ∅ → `draft` | Applicant | ownership | `VerificationDraftCreated` | no |
| V2 | `draft` → `submitted` | Applicant | ownership, email verified | `VerificationSubmitted` | yes (submission snapshot) |
| V3 | `submitted` → `under_review` | Reviewer claims | `membership.review` | `VerificationUnderReview` | required |
| V4 | `under_review` → `info_requested` | Reviewer | `membership.review` | `VerificationInfoRequested` | required |
| V5 | `info_requested` → `under_review` | Applicant response moves it back automatically | ownership | `VerificationInfoProvided` | required |
| V6 | `under_review` → `verified` | Verification authority | `membership.verify` | `AlumniVerified` | required |
| V7 | `under_review` → `rejected` | Verification authority | `membership.verify` | `VerificationRejected` | required, reason |
| V8 | `under_review` → `escalated` | Reviewer | `membership.escalate` | `VerificationEscalated` | required |
| V9 | `escalated` → `verified`/`rejected` | Committee (two members, one must not be the escalating reviewer) | `membership.verify` | same as V6/V7 | required, quorum recorded |
| V10 | `rejected` → `appealed` | Applicant within 30 days | ownership | `VerificationAppealed` | required |
| V11 | `appealed` → `resubmitted` | Appeal reviewer | `membership.appeal.decide` | `AppealGranted` | required |
| V12 | `appealed` → `rejected` | Appeal reviewer | `membership.appeal.decide` | `AppealUpheld` | required |
| V13 | `draft`/`submitted` → `withdrawn` | Applicant | ownership | `VerificationWithdrawn` | required |

Assignment: a case in `submitted` has `assigned_reviewer_id` nullable. Claiming
uses `SELECT … FOR UPDATE SKIP LOCKED` so two reviewers cannot claim the same
case. Reviewer workload is visible to `membership.review`.

### 4.3 Membership card (`membership_cards.status`)

`active` → `revoked` (suspension, regeneration, fraud) or `expired` (term end);
`active` → `replaced` when a new card is issued. A card in `revoked`/`replaced`
never returns to `active`.

---

## 5. Domain events

### Emitted

| Event | Payload (minimum) | Consumers |
| --- | --- | --- |
| `VerificationSubmitted` | `case_id`, `user_id`, `submitted_at` | notifications, admin queue, audit |
| `VerificationUnderReview` | `case_id`, `reviewer_id` | notifications (applicant) |
| `VerificationInfoRequested` | `case_id`, `items[]`, `due_at` | notifications |
| `VerificationEscalated` | `case_id`, `reason` | governance committee notifications |
| `AlumniVerified` | `user_id`, `membership_id`, `alumni_id`, `verified_at` | identity (role assignment), directory (listing eligibility), notifications, analytics |
| `VerificationRejected` | `case_id`, `reason_code`, `reason_text` | notifications, audit |
| `VerificationAppealed` / `AppealGranted` / `AppealUpheld` | `case_id`, `appeal_id` | notifications, audit |
| `MembershipActivated` / `MembershipRenewed` / `MembershipExpired` | `membership_id`, `valid_from`, `valid_to` | finance (dues), notifications, chapters |
| `MembershipSuspended` / `MembershipReinstated` | `membership_id`, `reason`, `until` | identity (access), community (hide), notifications |
| `MembershipResigned` | `membership_id` | access control, notifications, analytics |
| `MemberRecordedDeceased` | `membership_id` | notifications suppression, directory removal |
| `MembershipCardIssued` / `MembershipCardRevoked` | `card_id`, `membership_id` | notifications, audit |
| `DuplicateIdentityDetected` | `candidate_id`, `primary_user_id`, `score` | admin queue |

### Consumed

| Event | Source | Reaction |
| --- | --- | --- |
| `EmailVerified` | identity | Enables case submission (no auto-verification). |
| `AcademicRecordVerified` | academic | Sets the academic prerequisite flag on the open case. |
| `UserSuspended` | identity | Membership is **not** auto-suspended; administrators decide. A notice is queued for the membership team. |
| `PaymentSucceeded` (purpose `membership_fee`) | finance | Completes a pending renewal (M8). |
| `DonationReceived` | finance | No membership change; honorary types are configured manually. |
| `CommitteeTenureEnded` | governance | Re-evaluate reviewer eligibility for open cases. |

---

## 6. Data ownership

| Data | Member | Reviewer (`membership.review`) | Verification authority (`membership.verify`) | Finance | Auditor |
| --- | --- | --- | --- | --- | --- |
| Own case, own evidence | RW until decision | R | R | — | R |
| Other members' cases | — | R (assigned or queue) | R | — | R |
| Decision + reason | R (own) | R | W | — | R |
| Membership status | R (own) | R | RW | R (fee state) | R |
| Alumni ID | R (own) | R | system-generated | R | R |
| Card | R (own, download) | R | RW issue/revoke | — | R |
| Fee linkage | R (own) | R | R | RW | R |

Baseline rule mapping: (1) academic records only by authorised staff — respected;
(2) professional info member-managed — not touched here; (3) verification
decisions only by the authorised authority — BR-MEM-004/005/006; (4) financial
records not editable by administrators — membership only references payment ids;
(5) tamper-resistant audit — `membership_history` + `audit_logs`; (6) deleted
accounts follow retention — alumni ID and verified decision are retained,
personal evidence documents are purged after the retention window; (7) each
entity has an explicit lifecycle — §4; (8) transitions implemented as named
functions with permission checks.

---

## 7. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| Two accounts claim the same student identifier | Second submission is accepted (evidence may differ) but flagged; both cases freeze on `duplicate_flag` until a human resolves `duplicate_candidates`. No automatic merge. |
| Merge approved | The losing account's membership is `superseded` with a link, its evidence is re-parented to the surviving case, and identity anonymises the duplicate account. Audit records both IDs. |
| Reviewer leaves the committee mid-case | Case is reassigned (`membership.reassign`), previous review rows preserved; decision authority follows the new assignment. |
| Decision made, then fraud discovered | New case `rejected` + existing membership `suspended` → `resigned`; alumni ID is **not** reissued. `MembershipRevokedForFraud` event and audit. |
| Expiry falls during an open appeal | Membership stays `expired`; appeal continues; renewal is allowed independently only after verification stands. |
| Renewal paid twice | Finance idempotency key blocks the duplicate charge; membership renewal is idempotent on `(previous_membership_id, term_start)`. |
| Membership type retired | Existing memberships keep the old type (FK restrict); new memberships cannot select an inactive type. |
| Card QR photographed and shared | Token resolves to a read-only public verification page with no sensitive data; revocation invalidates the token immediately. |
| Member requests membership data export | Identity export includes membership terms, status history, and card metadata; evidence documents are included as private file links only if the association's policy permits. |
| Association imports legacy alumni | Admin import creates membership + minimal academic record + `membership_history` row with `actor = system_import`; case is created in `verified` state only with `membership.import_verified` and a batch reference. |
| Applicant dies during verification | Case `withdrawn` with reason, membership recorded `deceased` if previously verified. |
| No evidence upload (offline verification) | A reviewer may attach a `manual_review` evidence row recording the physical document reference; BR-MEM-009 evidence requirement is satisfied by that row. |

Error codes: `VERIFICATION_ALREADY_OPEN`, `VERIFICATION_EVIDENCE_REQUIRED`,
`VERIFICATION_DECISION_FORBIDDEN`, `SELF_REVIEW_FORBIDDEN`,
`DUPLICATE_IDENTITY_REVIEW_REQUIRED`, `MEMBERSHIP_ALREADY_ACTIVE`,
`MEMBERSHIP_RENEWAL_PAYMENT_REQUIRED`, `MEMBERSHIP_TERM_OVERLAP`,
`APPEAL_WINDOW_CLOSED`, `CARD_REVOKED`.

---

## 8. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-04 applicant identity/academic/evidence/reviewer/notes/decision/appeal/audit | §2, §4.2, M/V tables |
| PA-04 reviewer identity stored per decision | BR-MEM-005, `verification_reviews.reviewer_id` |
| PA-04 manual document review only, no scraping | BR-MEM-009, `academic_record_sources.source_type` |
| PA-05 membership lifecycle diagram | §4.1 |
| PA-05 membership status separate from account status | §1, BR-MEM-025, identity cross-reference |
| PA-05 cards, renewals, suspension, reinstatement | BR-MEM-015..022 |
| PA-05 alumni ID generation (DEC-03) | BR-MEM-012/013 |
| PA-05 duplicate detection | BR-MEM-010/011, `duplicate_candidates` |
| PA-02 registration must not grant access | BR-MEM-001 |
| PA-23 membership growth reporting | `membership_history`, `memberships.status` |
| Data ownership baseline rules 1–8 | §6 |
