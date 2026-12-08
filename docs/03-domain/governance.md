# 03 · Governance, Elections & Audit Domain

Requirement coverage: **PA-19** (committees, elections, meetings, resolutions),
**PA-24** (audit trails), supporting **PA-22** (administrative approvals) and
**PA-05**/**PA-13** (tenure-driven permissions). Provisional decisions
referenced: **DEC-09** (election eligibility is constitution-driven), **DEC-04**
(verification authority is a committee).

---

## 1. Purpose and boundary

Governance is the association's constitutional machinery: who holds office, for
how long, how decisions are made, how leaders are elected, how complaints are
handled, and how every administrative act is proven. Two invariants dominate:
**one eligible voter, one valid ballot** — with ballot secrecy preserved — and
**the audit trail cannot be rewritten**, not even by a super administrator.

| In scope | Out of scope |
| --- | --- |
| Association committees, positions, tenures | Scoped role assignments used by other domains (`role_assignments` is written here, consumed everywhere) |
| Elections: configuration, eligibility snapshot, nominations, voting, results | Membership verification decisions (`membership.md`) |
| Meetings, attendance, minutes, resolutions | Financial approvals (`finance.md`) — the same `approvals` table is used, with finance owning its rows' lifecycle |
| Complaints, disciplinary cases and actions | Content moderation (`community.md`) |
| Administrative approvals (non-financial) | Audit *content* of other domains (they write; governance provides integrity) |
| Audit log integrity, sealing, and access | Privacy policy text (`07-security/privacy-policy-requirements.md`) |

**Boundary rule.** Governance never changes a membership status, a financial
entry, or a member's profile. It writes `role_assignments` (scoped, expiring)
and reads the permission catalogue. Elections read membership eligibility but
never write it; an ineligible member is excluded by snapshot, not by mutation.

---

## 2. Aggregate roots and entities

| Aggregate root | Entities | Tables |
| --- | --- | --- |
| `AssociationCommittee` | positions, members | `association_committees`, `committee_positions`, `committee_members` |
| `Election` | positions, candidates, eligibility, ballots, results | `elections`, `election_positions`, `election_candidates`, `election_eligibility_snapshots`, `ballots`, `ballot_receipts`, `ballot_selections`, `election_results` |
| `Meeting` | attendees, minutes | `meeting_records`, `meeting_attendees`, `meeting_minutes` |
| `Resolution` | — | `resolutions` |
| `Complaint` | disciplinary case | `complaints`, `disciplinary_cases`, `disciplinary_actions` |
| `AuditLog` | seals | `audit_logs`, `audit_log_seals` |
| `Approval` | — | `approvals`, `approval_policies` (shared with finance) |

```mermaid
erDiagram
    association_committees ||--o{ committee_positions : defines
    association_committees ||--o{ committee_members : seats
    committee_positions ||--o{ committee_members : fills
    users ||--o{ committee_members : serves
    elections ||--o{ election_positions : contests
    elections ||--o{ election_candidates : nominates
    elections ||--o{ election_eligibility_snapshots : snapshots
    election_positions ||--o{ election_candidates : stands_for
    elections ||--o{ ballots : collects
    ballots ||--o{ ballot_selections : contains
    elections ||--o{ ballot_receipts : proves
    elections ||--o{ election_results : declares
    meeting_records ||--o{ meeting_attendees : records
    meeting_records ||--o| meeting_minutes : minuted_by
    meeting_records ||--o{ resolutions : adopts
    complaints ||--o| disciplinary_cases : escalates_to
    disciplinary_cases ||--o{ disciplinary_actions : imposes
    audit_logs ||--o{ audit_log_seals : sealed_by
```

### 2.1 Ballot secrecy model (explicit)

| Table | Contains | Contains voter identity? |
| --- | --- | --- |
| `ballot_receipts` | `election_id`, `voter_user_id`, `submitted_at`, `receipt_code` | **Yes** — proves eligibility and one-vote; unique `(election_id, voter_user_id)` |
| `ballots` | `election_id`, `ballot_hash`, `submitted_at` | **No** — deliberately anonymous |
| `ballot_selections` | `ballot_id`, `election_position_id`, `candidate_id`, `preference_rank` | **No** |

The receipt and the ballot are created in one transaction; the ballot id is
random and not derived from the voter. No column, index, or log links them after
commit. The ballot hash is over canonicalised selections plus a random salt, so
a ballot can be re-verified without de-anonymising it. Election officials can
verify *that* a voter voted (receipt) and *that* a ballot is valid (hash), but
cannot produce a voter→choice mapping from the database.

---

## 3. Business rules

### Committees, positions, tenure

| ID | Rule |
| --- | --- |
| BR-GOV-001 | `association_committees.committee_type` ∈ {`executive`, `advisory`, `standing`, `ad_hoc`, `election_board`, `audit`}. Each active committee has one term (`term_start`, `term_end`); a new term is a new row with `previous_committee_id`. |
| BR-GOV-002 | `committee_positions` defines title, seat count, and whether the seat is elected (`is_elected`). Positions are data; adding a position never requires code. |
| BR-GOV-003 | A person may hold at most one seat per position and at most three committee seats in total at any time. |
| BR-GOV-004 | Appointment writes a `committee_members` row and a matching `role_assignments` row scoped to the committee with `expires_at = term_end`. Removal or term end revokes the assignment in the same transaction. |
| BR-GOV-005 | Tenure changes are audited with before/after and the appointing authority. Backdated appointments require `governance.tenure.backdate` and a reason. |
| BR-GOV-006 | The election board and audit committee may not include candidates in the election they oversee (`ELECTION_BOARD_CONFLICT`). |

### Elections (baseline workflow 9.4, DEC-09)

| ID | Rule |
| --- | --- |
| BR-GOV-007 | An election is configured with title, type, positions and seats, nomination window, voting window, eligibility rule reference, and the verification board. Configuration is immutable once nominations open except for clerical corrections (`governance.election.amend`) which are audited. |
| BR-GOV-008 | Eligibility snapshot is taken exactly once at `nominations_open` (or at a configured `snapshot_at`): every user with an `active` membership at that instant is written to `election_eligibility_snapshots` with the membership id used and the reason. Later joins do not become eligible; later suspensions do not remove eligibility unless the constitution requires it, in which case a *new* snapshot version is recorded and the election enters `results_pending` review. |
| BR-GOV-009 | Eligibility rules are declarative configuration (membership status, minimum tenure in months, dues paid, chapter membership, no open disciplinary sanction), evaluated by one service used for both snapshot and ballot-time recheck. |
| BR-GOV-010 | Nominations require a candidate statement, acceptance by the nominee, and (where configured) a nominator and seconder who are eligible voters. Self-nomination is allowed unless the constitution forbids it (configuration flag). |
| BR-GOV-011 | A candidate may stand for one position only in the same election. Withdrawal is allowed until nominations close; after that, only disqualification by the board is possible, with written reason. |
| BR-GOV-012 | Voting is open only inside the configured window (`voting_opens_at` ≤ now < `voting_closes_at`, election status `voting_open`). Ballots submitted outside are refused (`VOTING_WINDOW_CLOSED`). |
| BR-GOV-013 | One valid ballot per eligible voter: `ballot_receipts` has `UNIQUE (election_id, voter_user_id)`. Submission is transactional: re-check eligibility → insert receipt → insert ballot + selections → commit. A duplicate attempt gets `BALLOT_ALREADY_CAST` and changes nothing. |
| BR-GOV-014 | A ballot is valid only if it selects no more candidates per position than seats available, and at least one position is filled. Over-voting a position invalidates that position's selections for the ballot (`BALLOT_OVER_VOTE` at submission; the voter may correct before submitting). |
| BR-GOV-015 | Ballots are immutable. Corrections are not allowed after submission; the receipt is the voter's proof and the only recovery path is a board-authorised re-issue, which requires voiding the receipt and recording a `ballot_receipt_voids` audit entry — the original ballot remains and is excluded from the count. |
| BR-GOV-016 | Counting is deterministic: for each position, valid ballots are counted per candidate; ties are broken by the constitution's configured rule (default: runoff between tied candidates). Results are written to `election_results` with counts and `is_winner`. |
| BR-GOV-017 | Independent verification: the election board reviews counts against ballot hashes and signs off (`governance.election.verify`). The verifier must not be a candidate. Verification produces a signed verification record (audit + `election_results.verified_by`). |
| BR-GOV-018 | Publication requires verification. Published results include turnout (receipts / eligible voters), counts, winners, and a statement of any irregularities. Results are immutable after publication; corrections are published as an addendum. |
| BR-GOV-019 | Archival happens after any appeal window (default 30 days) and closes the election. Ballots and receipts are retained for the constitutionally required period (default 5 years), then ballots are purged and a count summary plus hashes are retained. |
| BR-GOV-020 | Election audit trail: every configuration change, nomination decision, eligibility snapshot, ballot issuance/void, verification, and publication is audited. Vote choices are never logged in application logs. |

### Meetings, minutes, resolutions

| ID | Rule |
| --- | --- |
| BR-GOV-021 | A meeting record has type (`agm`, `executive`, `committee`, `emergency`), scheduled time, location or link, agenda, and chair. Status: `scheduled`, `held`, `cancelled`, `adjourned`. |
| BR-GOV-022 | Quorum is defined per meeting type in configuration; the record computes attendance from `meeting_attendees` and refuses to mark `held` without quorum (`QUORUM_NOT_MET`) unless adjourned. |
| BR-GOV-023 | Minutes are prepared by the secretary, approved by the chair or committee, then published to the membership where policy requires. `meeting_minutes.status`: `draft`, `pending_approval`, `approved`, `published`. Published minutes are immutable; corrections are addenda. |
| BR-GOV-024 | Resolutions require a mover and seconder, a vote record (for/against/abstain), and a status (`draft`, `tabled`, `adopted`, `rejected`, `withdrawn`, `superseded`). Adopted resolutions get a sequential number per year (`RES-2026-0007`) and an effective date. |
| BR-GOV-025 | A resolution may reference a meeting but does not require one (circular resolutions are allowed with a documented approval trail). |
| BR-GOV-026 | Adopted constitutional or policy resolutions trigger a `PolicyChanged` event; affected modules read their configuration from `system_settings` and the policy document store, never from hard-coded text. |

### Complaints and discipline

| ID | Rule |
| --- | --- |
| BR-GOV-027 | Any member may file a complaint; anonymous complaints are accepted only for harassment/safety categories and are flagged `anonymous = true`. |
| BR-GOV-028 | Complaint status: `submitted`, `acknowledged`, `under_review`, `investigation`, `resolved`, `dismissed`, `escalated`. Acknowledgement within 3 working days is tracked; SLA breaches are reported to governance. |
| BR-GOV-029 | Conflicts of interest: an investigator or decision-maker cannot be the complainant, the subject, a relative, or a direct business associate. Declarations are recorded; violation ends the assignment. |
| BR-GOV-030 | A complaint involving a committee member is handled by the audit committee or an ad-hoc panel that excludes the subject's committee. |
| BR-GOV-031 | Disciplinary cases are separate records linked to a complaint (`disciplinary_cases.complaint_id`), with charges, hearing dates, decision, sanction, and appeal. Status: `opened`, `investigating`, `hearing`, `decided`, `appealed`, `closed`. |
| BR-GOV-032 | Sanctions (`disciplinary_actions.action_type`) ∈ {`warning`, `probation`, `suspension`, `expulsion`, `none`}. A suspension or expulsion triggers membership suspension through an event, never by direct write. |
| BR-GOV-033 | The subject is informed of the charges and given an opportunity to respond before a decision; the response is stored on the case. Decisions require a written reason. |
| BR-GOV-034 | Appeal window: 30 days from decision. Appeals are decided by a panel that did not decide the original case. |
| BR-GOV-035 | Complaint and case data are confidential: visible to the complainant (their own), the subject (their own case summary and outcome), the handling panel, and auditors. Never visible to other members or in exports. |
| BR-GOV-036 | Retention: complaints and cases are retained 7 years after closure, then personal details are purged and an aggregate summary retained. |

### Administrative approvals and audit integrity

| ID | Rule |
| --- | --- |
| BR-GOV-037 | Non-financial administrative approvals (policy exceptions, data corrections, access grants) use the same `approvals` table with `approvable_type` values such as `data_correction`, `access_grant`, `policy_exception`. Maker-checker applies. |
| BR-GOV-038 | `audit_logs` is append-only. No application route, job, or command exposes UPDATE or DELETE; the database role used by the application has INSERT and SELECT only on the table. |
| BR-GOV-039 | Each audit row includes `hash_previous` and `hash_current`, where `hash_current = SHA-256(previous_hash || canonical(row))`. Any mutation breaks the chain and is detectable. |
| BR-GOV-040 | A scheduled sealing job writes `audit_log_seals` per day with the first/last log id, record count, and a signed digest; seals are written to append-only storage and referenced in monitoring. |
| BR-GOV-041 | Audit retention is permanent for financial, election, membership-decision, and disciplinary events; access/security events follow identity's 24-month rule; all other administrative events are retained 7 years minimum. |
| BR-GOV-042 | Viewing audit logs requires `audit.view`; exports require `audit.export` and are themselves audited. Auditors are read-only everywhere else. |
| BR-GOV-043 | A super administrator cannot delete audit rows, cannot disable auditing, and cannot edit sealed ranges; any attempt raises a critical security alert. |

---

## 4. State machines

### 4.1 Election (baseline 9.4)

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> configured: configuration locked
    configured --> nominations_open: nomination window opens
    nominations_open --> nominations_closed: window closes
    nominations_closed --> candidate_review: eligibility/acceptance review
    candidate_review --> voting_open: ballot ready
    voting_open --> voting_closed: window closes
    voting_closed --> results_pending: counting
    results_pending --> results_verified: board verification
    results_verified --> published: publication
    published --> archived: appeal window ends
    draft --> cancelled
    configured --> cancelled
    nominations_open --> cancelled
    candidate_review --> cancelled
    voting_open --> cancelled: emergency (constitution)
    archived --> [*]
    cancelled --> [*]
```

| # | From → To | Actor | Permission | Event | Audit |
| --- | --- | --- | --- | --- | --- |
| G1 | ∅ → `draft` | Election officer | `governance.election.manage` | `ElectionDrafted` | yes |
| G2 | `draft` → `configured` | Election officer | same | `ElectionConfigured` | yes |
| G3 | `configured` → `nominations_open` | Scheduler/officer | system / same | `ElectionNominationsOpened` + eligibility snapshot | yes |
| G4 | `nominations_open` → `nominations_closed` | Scheduler | system | `ElectionNominationsClosed` | automatic |
| G5 | `nominations_closed` → `candidate_review` | Election board | `governance.election.board` | `ElectionCandidateReviewStarted` | yes |
| G6 | `candidate_review` → `voting_open` | Board | `governance.election.board` | `ElectionPublished` (ballot open) | yes |
| G7 | `voting_open` → `voting_closed` | Scheduler | system | `ElectionVotingClosed` | automatic |
| G8 | `voting_closed` → `results_pending` | System count | system | `ElectionResultsComputed` | yes |
| G9 | `results_pending` → `results_verified` | Board | `governance.election.verify` | `ElectionResultsVerified` | yes |
| G10 | `results_verified` → `published` | Board/secretary | `governance.election.publish` | `ElectionResultsPublished` | yes |
| G11 | `published` → `archived` | Scheduler after appeal window | system | `ElectionArchived` | automatic |
| G12 | any pre-voting state → `cancelled` | Board/governance | `governance.election.cancel` | `ElectionCancelled` | yes, reason |

### 4.2 Candidate (`election_candidates.status`)

`nominated` → `accepted` (nominee accepts) → `verified` (board clears) →
`elected` | `not_elected`; `nominated`/`accepted` → `withdrawn`;
`accepted`/`verified` → `disqualified` (board, reason). A candidate cannot be
verified if the eligibility snapshot shows ineligible.

### 4.3 Ballot validity and receipt

`ballot_receipts.status`: `valid`, `voided`. Ballots have no status column; they
are counted if their hash matches a stored canonical hash and their receipt was
valid at submission. Counting excludes ballots whose receipts were later voided
(BR-GOV-015) and records the exclusion count.

### 4.4 Complaint / case

```mermaid
stateDiagram-v2
    [*] --> submitted
    submitted --> acknowledged
    acknowledged --> under_review
    under_review --> investigation
    investigation --> resolved
    investigation --> escalated
    under_review --> dismissed
    resolved --> [*]
    dismissed --> [*]
    escalated --> investigation
```

Disciplinary case: `opened` → `investigating` → `hearing` → `decided` →
(`appealed` → `decided` again) → `closed`.

### 4.5 Audit seal

Not a workflow; a daily job computes a seal over unsealed rows. A failed seal
(missing rows, hash mismatch) raises `audit_chain_broken` (critical) and blocks
audit exports until investigated.

---

## 5. Domain events

Emitted: `CommitteeCreated`, `CommitteeTermEnded`, `PositionAssigned`,
`PositionVacated`, `ElectionDrafted`, `ElectionConfigured`,
`ElectionNominationsOpened`, `ElectionNominationsClosed`,
`ElectionCandidateVerified`, `ElectionPublished`, `ElectionVotingClosed`,
`ElectionResultsComputed`, `ElectionResultsVerified`,
`ElectionResultsPublished`, `ElectionArchived`, `ElectionCancelled`,
`BallotCast` (no choices, only receipt id + election), `BallotVoided`,
`MeetingScheduled`, `MeetingHeld`, `MinutesPublished`, `ResolutionAdopted`,
`ComplaintFiled`, `ComplaintResolved`, `DisciplinaryDecisionIssued`,
`SanctionImposed`, `RoleAssignmentGranted`, `RoleAssignmentRevoked`,
`AuditSealCreated`.

Consumers: identity/access control (role assignment changes, MFA requirement for
elected finance roles), notifications (election notices, meeting notices,
case outcomes), membership (sanction → suspension request), community
(candidate/election announcements as editorial content), audit.

Consumed: `MembershipSuspended`/`MembershipActivated` (eligibility
re-evaluation only where the constitution requires live eligibility),
`UserDeactivated` (candidate withdrawal handling), `FinancialTransactionApproved`
(not relevant), `MemberRecordedDeceased` (seat vacancy, election eligibility).

---

## 6. Data ownership

| Data | Member | Election board | Committee secretary | Auditor | Super admin |
| --- | --- | --- | --- | --- | --- |
| Committee & positions | R | R | RW | R | R |
| Own committee seat | R | R | RW | R | R |
| Election configuration | R (published parts) | RW | R | R | R |
| Candidate profile/statement | RW own | R | R | R | R |
| Eligibility snapshot | R own status | R | R | R | R |
| Ballot (choices) | — | count only | — | aggregate only | — |
| Ballot receipt | R own | R | R | R | R |
| Results | R published | RW verify | R | R | R |
| Meeting/minutes/resolutions | R published | R | RW | R | R |
| Complaint (own) | RW own statement | R if panel | R if secretary | R | — |
| Disciplinary case | R own outcome | R if panel | R | R | — |
| Audit logs | — | — | — | R | R (no delete) |

Baseline rules: rule 3 (only authorised authority decides verification) is
mirrored here for election verification; rule 5 (audit tamper-resistant) is
§3 BR-GOV-038..043; rule 7 (explicit lifecycle/ownership) is §4.

---

## 7. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| Voter loses their receipt | They can re-download it while authenticated; the receipt proves participation, not choices. |
| Voter claims they voted but no receipt exists | Board checks `ballot_receipts`; if absent, the voter may vote if the window is open; no ballot is fabricated. |
| Ballot submitted in the last second before close | Server time governs; client time is ignored. A submission is accepted only if the transaction commits before `voting_closes_at`. |
| Candidate disqualified after voting opens | Ballot selections for that candidate remain but are excluded from the count; voters cannot re-vote; results note the exclusion. |
| Election board member becomes a candidate | Must resign from the board first; otherwise `ELECTION_BOARD_CONFLICT` blocks candidate verification. |
| Tie for the last seat | Runoff election is created automatically with only tied candidates and a new window; if the constitution forbids runoffs, the seat is declared vacant. |
| Quorum lost mid-meeting | Meeting can continue if the constitution allows; otherwise it is `adjourned` and decisions taken after loss are marked `tabled`. |
| Minutes disputed | Addendum process; published minutes remain immutable with a link to the correction. |
| Complaint against an auditor | Handled by an external/ad-hoc panel; auditors recuse from audit access during the case. |
| Audit hash chain break detected | Posting, elections, and audit exports freeze; incident response engaged; restore from backup only with a documented chain-of-custody record. |
| Database restore rolls back audit rows | Seals detect the gap; the restore event itself is recorded out-of-band and reconciled. |
| Election cancelled after ballots cast | Ballots are retained and sealed; voters are notified; a new election requires a fresh snapshot. |
| Member suspended during voting after the snapshot | Eligibility follows BR-GOV-008: snapshot governs unless the constitution mandates live checks, in which case a versioned re-snapshot and documented result review occur. |

Error codes: `ELECTION_NOT_OPEN`, `NOT_ELIGIBLE_TO_VOTE`, `BALLOT_ALREADY_CAST`,
`BALLOT_OVER_VOTE`, `BALLOT_INVALID`, `VOTING_WINDOW_CLOSED`,
`ELECTION_BOARD_CONFLICT`, `CANDIDATE_DISQUALIFIED`, `QUORUM_NOT_MET`,
`SELF_MODERATION_FORBIDDEN`, `CONFLICT_OF_INTEREST`,
`MAKER_CHECKER_VIOLATION`, `AUDIT_EXPORT_BLOCKED`.

---

## 8. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-19 committees, positions, tenure | BR-GOV-001..006, §2 |
| PA-19 elections: configuration, eligibility snapshot, nominations, voting, results, verification, publication, archive | BR-GOV-007..020, §4.1 |
| One valid ballot per voter | BR-GOV-013, `ballot_receipts` unique key |
| Vote secrecy vs eligibility | §2.1, BR-GOV-013, 020 |
| PA-19 meetings, minutes, resolutions | BR-GOV-021..026 |
| PA-19 complaints, disciplinary cases | BR-GOV-027..036 |
| PA-19 administrative approvals | BR-GOV-037 |
| PA-24 audit history integrity | BR-GOV-038..043, §4.5 |
| PA-22 role assignment from tenure | BR-GOV-004 |
| DEC-09 eligibility | BR-GOV-008/009 |
