# PAAN — Access Control: Roles, Permissions, Scopes, Policies

**Status:** normative. Source for `x-permission` values in
[`05-api/openapi.yaml`](../05-api/openapi.yaml) (api-conventions §11), for seeding `roles`,
`permissions`, `role_permissions`, `role_assignments`, and for `policies/` in
Laravel Go v0.2.0. Baseline authority: [`requierments.md`](../../requierments.md) §4
(roles §4.1, permissions §4.2/4.3, scope §4.3); **PA-22** (users, roles, permissions,
configuration); **PA-24** (audit); **PA-24-006** (denied privileged actions are audited).

- Roles are seeded data, **not hardcoded checks**; permissions are namespaced strings
  (`membership.verify`, `finance.transaction.approve`, `cms.publish`, …) seeded into
  `permissions`. No code checks `user.IsAdmin`.
- **Authorization = role + scope (global / department / chapter) + resource ownership +
  conditional predicates + maker-checker separation, deny by default, least privilege,
  auditable** (baseline §4; ADR-007; NFR-06; NFR-14).
- One user may hold multiple roles; effective permissions = union of assignments valid at
  `starts_at <= now < coalesce(expires_at, ∞)`, intersected with scope; **expired
  assignments contribute nothing**; revocation removes the grant (BR-IDN-024).
- **Office does not confer data access.** Holding `platform_owner`, `super_administrator`,
  `association_president`, `treasurer`, or any role does not reveal `private` member
  fields, verification documents, message contents, ballots, or confidential records
  (baseline §4; PRD §3; BR-COM-002/003; BR-MEM-008; BR-GOV-035).

Provisional policy items are marked `DEC-xx (provisional)`. Framework claims cite installed
docs `/home/arifkhan/go/pkg/mod/go.laravel.com@v0.2.0/docs/` (notably `authorization.md`,
`authentication.md`, `session.md`, `csrf.md`, `rate-limiting.md`, `encryption.md`,
`urls.md`, `filesystem.md`, `hashing.md`). **No framework API is invented; no permission
string is invented without baseline or sibling-doc support** (`docs/10-ai-development/AGENTS.md`
§4). Conflicts among baseline / sibling docs / checked-in foundation are listed in §10; this
document picks the canonical reconciliation for implementation.

---

## 1. System roles (baseline §4.1, verbatim; PRD `docs/01-product/PRD.md` keys)

Sixteen seeded roles (`roles.is_system = true`, UUIDv7 `id`; `name` unique `role key`;
`display_name`; `description`; `is_system`; `requires_mfa` *(additive; not in checked-in
scaffold)*). `role_assignments` grants `role_id` to `user_id` (`int64`) with scope,
`starts_at`, `expires_at`, `granted_by`. Multiple roles per user.

| # | Role key | Role (baseline name) | Scope dimension | Responsibility | `requires_mfa` |
| --- | --- | --- | --- | --- | --- |
| 1 | `platform_owner` | Platform Owner | Platform | Platform-level configuration; last-owner protection; cannot lose oversight | true |
| 2 | `super_administrator` | Super Administrator | Platform | System administration; role/permission catalogue; security; recovery; no implicit private-data read | true |
| 3 | `association_president` | Association President | Platform (association) | Association-level governance; higher-threshold approvals; leadership tenure; committee oversight | true `DEC-07 (provisional)` |
| 4 | `general_secretary` | General Secretary | Platform (association) | Membership & administration; secretariat; meetings; minutes; announcements; operational support | false |
| 5 | `treasurer` | Treasurer | Platform (association) | Financial administration; chart of accounts; funds; periods; payments; reconciliation; disbursement; refunds | true |
| 6 | `membership_officer` | Membership Officer | Platform (+ optional department, `DEC-05 (provisional)`) | Alumni verification; membership lifecycle; duplicate resolution; academic evidence; recovery referral | `DEC-04 (provisional)` |
| 7 | `department_coordinator` | Department Coordinator | Department | Scoped department administration; scoped academic records; scoped verification; department communities; department reporting | false |
| 8 | `chapter_coordinator` | Chapter Coordinator | Chapter | Assigned chapter administration; membership; events; announcements; chapter reporting; chapter committee | false |
| 9 | `event_manager` | Event Manager | Platform (+ optional chapter) | Event operations; registration; ticketing; attendance; certificates; event media; refunds per policy | false |
| 10 | `finance_reviewer` | Finance Reviewer | Platform (+ optional scope) | Financial review; submission triage; reconciliation support; reporting; budget review; first-level approval per policy | true |
| 11 | `finance_approver` | Finance Approver | Platform (+ optional scope; amount thresholds) | Financial approval; maker-checker countersign; refunds; reversal; period reopen; disbursement | true |
| 12 | `content_editor` | Content Editor | Platform | CMS authoring/review/publishing; media; SEO; announcements; recognition content | false |
| 13 | `community_moderator` | Community Moderator | Platform (+ optional chapter/department) | Community moderation; reports; hiding/removing; sanctions per policy; spam; recusal `SELF_MODERATION_FORBIDDEN` | false |
| 14 | `auditor` | Auditor | Platform (+ optional scope) | Read-only finance + audit; audit export; security event view; verification evidence read (audited); **no mutation anywhere** | true |
| 15 | `verified_alumni` | Verified Alumni | Own + granted membership/chapter/group scopes | Member portal; own profile; networking; messaging; applications; events; chapters; giving; elections per rules; requires `membership.status = active` for member-only | false |
| 16 | `public_visitor` | Public Visitor | Public | Public website; published content; explicitly-public directory fields; guest event registration + donation + contact where policy allows | n/a |

**Aliases reconciled from baseline §5** (legacy names; not new roles): `Super Admin`→
`super_administrator`; `President`→`association_president`; `Membership Administrator`→
`membership_officer`; `Content Administrator`→`content_editor`; `Chapter Administrator`→
`chapter_coordinator`; `Moderator`→`community_moderator`. Baseline §5 names `Career
Administrator`; **not in frozen §4.1**; career administration is `super_administrator` /
`general_secretary` / `content_editor`, or a temporary explicit grant of `career.*` /
`job.*`, never an invented role. **Student mentees** (PA-11; baseline student mentorship)
are not a system role; students are `verified_alumni`-equivalent *mentees* only when
`system_settings.mentorship.student_intake` is enabled with verified academic records
(BR-MEN-002); registration never grants verified alumni status (PA-02, PV-01).

### 1.1 Which `DEC-xx` touch access control

`DEC-01 (provisional)` membership fee configurable/initially optional; `DEC-02
(provisional)` lifetime membership type; `DEC-03 (provisional)` permanent unique alumni ID;
`DEC-04 (provisional)` verification authority = authorised membership committee; `DEC-05
(provisional)` scoped department coordinators; `DEC-06 (provisional)` donor-selectable
anonymity; `DEC-07 (provisional)` configurable multi-level approval; `DEC-08 (provisional)`
fiscal year; `DEC-09 (provisional)` election eligibility constitution-driven; `DEC-10
(provisional)` platform language; `DEC-11 (provisional)` explicit member consent for public
alumni data; `DEC-12 (provisional)` pluggable payment providers. None of these invents
legal/association policy; final configuration requires association approval.

---

## 2. Permission conventions and matrix legend

- Permission form `lowercase.domain.action` (+ `.sub_action`); `permissions.name` UNIQUE;
  `permissions.group` (≤50); `permissions.display_name`. Seeding idempotent by `name`.
  Grants = `role_permissions(role_id, permission_id)`. Revocation removes rows; audit
  `RoleAssigned` / `RoleRevoked`; permission cache invalidated on both; effective-permission
  recompute `users.mfa_required`. Assignment change events `RoleAssigned`, `RoleRevoked`;
  committee `RoleAssignmentGranted`, `RoleAssignmentRevoked`.
- **Aliases** listed per permission are names used in sibling docs / PRD examples; recommended
  implementation maps them to the canonical permission; **no wildcard `domain.*` permission
  strings are seeded**; any `domain.*` in sibling prose means "permissions in this domain".

Cell markers:

| Cell | Meaning |
| --- | --- |
| `G` | granted, global scope |
| `S` | granted, **scope-limited** to matching `department_id` / `chapter_id` / assigned resource (§3); deny outside |
| `O` | **resource ownership / participation only**; policy checks actor is `record.user_id` / `posted_by` / `author` / `requester` / `applicant` / `participant` / `owner`; no extra privilege |
| `C` | **conditional**; extra checks in Notes + §3; neither office nor permission name alone suffices |
| `MC` | granted **with maker-checker separation**: actor may act only if `actor != created_by / prepared_by / submitter / reviewer / original_decision_maker`, per §3.4 |
| `RO` | read-only grant; no mutation |
| `—` | not granted; deny. Denied *privileged* attempts are audited |

Column keys: `PO`=`platform_owner`, `SA`=`super_administrator`, `AP`=`association_president`,
`GS`=`general_secretary`, `TR`=`treasurer`, `MO`=`membership_officer`, `DC`=
`department_coordinator`, `CC`=`chapter_coordinator`, `EM`=`event_manager`, `FR`=
`finance_reviewer`, `FA`=`finance_approver`, `CE`=`content_editor`, `CM`=
`community_moderator`, `AU`=`auditor`, `VA`=`verified_alumni`, `PV`=`public_visitor`.

Every `G`/`S`/`O`/`C`/`MC` cell still requires §3.6 cross-cutting gates: authenticated
account `active`, email verified where required, `membership.status = active` for
member-only operations, `verification`, `consent`, `mfa`, `block`, `visibility`, `rate
limit`, `idempotency`, `scope`, `session` checks. No cell overrides `private`, `confidential`,
`append-only`, `posted-immutable`, `maker-checker`, `ballot-secrecy`, `retention`, or
`suspended/deleted` rules. `AU` is read-only unless a separate mutation permission exists.
`PV` has no session; explicitly-public operations use `auth.GuestAbility`; everything else
framework-denied.

---

## 3. Scope rules

### 3.1 `role_assignments` shape (checked-in foundation + required additive)

Checked-in `database/migrations/0001_01_01_000011_create_rbac_tables.go` +
`models/rbac.go`:

```text
roles(id UUIDv7 PK, name UNIQUE, display_name, description NULL, is_system bool, created_at, updated_at)
permissions(id UUIDv7 PK, name UNIQUE, display_name, group[50], created_at, updated_at)
role_permissions(role_id FK→roles CascadeOnDelete, permission_id FK→permissions CascadeOnDelete, PK(role_id,permission_id))
role_assignments(
  id UUIDv7 PK,
  user_id FK→users(int64) CascadeOnDelete,
  role_id FK→roles CascadeOnDelete,
  scope_type Enum(global,department) DEFAULT global,   // checked-in
  department_id FK→departments NULL ON DELETE NULL,     // checked-in
  starts_at TIMESTAMP NULL,
  expires_at TIMESTAMP NULL,
  granted_by FK→users(int64) NULL ON DELETE NULL,
  created_at, updated_at,
  UNIQUE NULLS NOT DISTINCT (user_id, role_id, scope_type, department_id)
)
user_security_events(id UUIDv7, user_id FK→users, event_type[100], ip_address NULL,
  user_agent NULL, metadata JSONB NULL, created_at USE CURRENT, INDEX(user_id, created_at))
user_consents(id UUIDv7, user_id FK→users, consent_key[100], policy_version[20],
  granted bool DEFAULT false, granted_at NULL, withdrawn_at NULL, created_at, updated_at,
  UNIQUE(user_id, consent_key))   // checked-in; see conflicts §10
```

- **`scope_type = global`** — no `department_id`; grant applies wherever the permission
  itself allows.
- **`scope_type = department`** + `department_id` — grant applies only to records in that
  department. Resources carry `department_id` (e.g. `academic_records`, `academic_cohorts`,
  `degree_programmes`, `memberships`, `verification_cases`, `events`, `community_groups`,
  `journal_entry_lines`, `budgets`) or reach it through joins. **`department_coordinator`
  is scoped to assigned departments; can never touch an unrelated department** (TC-VER-001;
  `OUT_OF_SCOPE`/`NOT_FOUND`, no data returned, audited refusal). Adding a department is a
  data row (ADR-012); CSE & CSIT seeded; no permission name embeds a department; **department
  access = `DEC-05 (provisional)`.**
- **`scope_type = chapter`** *(target; conflicts with checked-in foundation — §10)* +
  `chapter_id`. Baseline §4.3 + PA-13 require chapter-level scope; `chapters.md` BR-CHP-007
  says chapter appointments are `role_assignments` *scoped to the chapter*; testing-strategy
  lists `chapter(CA)`, `chapter(BD)`. Resources carry `chapter_id` (`chapters`,
  `chapter_memberships`, `chapter_committees`, `events`, `announcements`, `community_groups`,
  `journal_entry_lines`, `financial_transactions`, `donation_campaigns`).
  **`chapter_coordinator` can never touch another chapter's restricted operations**
  (TC-CHP-001; `OUT_OF_SCOPE`, `NOT_FOUND`, no data, audited). Implementation paths:
  (a) additive forward migration widening `scope_type` + `chapter_id` (or `scope_id` +
  type widening) + `models.ScopeChapter`, or (b) chapter-appointment checks against
  `chapter_committees` / `chapter_memberships` in policy. **The current scaffold supports
  neither; chapter `S` cells are normative target semantics.** Chapter appointments write
  `expires_at = term_end` (BR-GOV-004; BR-CHP-008).
- **Scope matching.** Scope-limited permission requires `scope_type = global`, or matching
  `department_id`, or matching `chapter_id`. Requested scope (`?department=csit`,
  `?chapter_id=…`, body fields `department_id`, `chapter_id`, `chapter`, `scope`, `role`,
  `user_id`, `actor_id`, `created_by`, `approved_by`, `status`, `amount`, `is_anonymous`,
  `policy_version`, `granted`, `withdrawn_at`) is **input, never authorization**; server
  re-checks against loaded records. No trusting body-supplied scope. **Can't claim scope,
  ownership, or grant by request payload.**
- **What's scoped per resource.** `department_coordinator` `department`; `chapter_coordinator`
  `chapter`; `event_manager`, `content_editor`, `community_moderator`, `membership_officer`,
  `finance_*`, `treasurer`, `association_president`, `general_secretary`, `auditor`,
  `platform_owner`, `super_administrator` normally `global`, with chapter/department
  variants noted. `verified_alumni` uses ownership + active membership + granted
  chapter/group membership + accepted-connection scope; `block` removes visibility in both
  directions; `left_at`, `revoked_at`, `removed_at`, `deleted_at`, `expires_at` cut access;
  `deceased`, `suspended`, `expired`, `rejected`, `resigned`, `archived`, `cancelled`,
  `withdrawn`, `removed`, `hidden`, `quarantined` states restrict per domain rules.

### 3.2 `identity.Can` evaluation order

`identity.Can(ctx, user, permission, scope)` (domain-architecture §2.1); policy functions
return `auth.Ability[models.User]`. `scope` = `{type: global|department|chapter|own,
department_id, chapter_id, resource_type, resource_id}` (ownership evaluated separately on
records).

1. **Authenticated.** No user → deny; `public_visitor` policies use `auth.GuestAbility`
   only for explicitly-public reads / guest-capable mutations listed; framework denies
   guests before `auth.Ability` runs; `auth.Authorize` on guests returns `FORBIDDEN`
   (`UNAUTHENTICATED` `401` at middleware `auth.Authenticate`; web redirect `login`;
   `auth.RequireVerifiedEmail` after authenticate).
2. **Account status.** `users.status = active` (`invited` only invitation redemption;
   `suspended`, `deactivated`, `pending_deletion`, `deleted` cannot authenticate; suspended
   session killed; `ACCOUNT_SUSPENDED`, `SESSION_REVOKED`. `UserSuspended` revokes all
   active sessions in same transaction; password change, `identity.mfa.reset`, `RoleRevoked`,
   `RoleAssigned` scope reduction, logout, `AccountDeletion`, suspension revoke sessions +
   remember-me + tokens; `user_sessions.revoked_at`; session re-validated per request;
   session id + CSRF regenerated at login/logout `auth.Regenerate`, `auth.Invalidate`;
   server-side `database` session driver mandatory; `SESSION_FIXATION` impossible).
3. **Permission presence.** `role_permissions` on held `roles`, valid `role_assignments`
   at `date.Now(ctx)`; `starts_at`, `expires_at`, `granted_by`, `scope`. `granted_by`,
   `user_id`, `role_id`, `id`, `created_at`, `updated_at` server-set. **Role inheritance
   is explicit only**: permissions attach to roles; no implicit parent; baseline "Role
   inheritance explicit"; no `parent_role_id` in checked-in `roles`. **Revocation** = remove
   assignment or shorten `expires_at`; no `revoked_at` in checked-in table (§10); 
   `role.assign` cannot grant permissions caller doesn't hold; cannot self-escalate;
   `LAST_PLATFORM_OWNER`, `MFA_REQUIRED_FOR_ROLE`. **Temporary elevated access** §3.5.
4. **Scope match** §3.1.
5. **Ownership / participation** loaded fresh; inside transaction for mutations:
   - `profile.view.own` / `profile.update.own` `alumni_profiles.user_id`;
   - `membership.view.own`, `membership.renew`(own per policy), `membership.card.issue`
     own `memberships.user_id` + `membership_cards`; `membership.resign` own;
   - `verification.view/submit` `verification_cases` applicant + `user_id`;
     `verification.assign/review` `assigned_reviewer_id`, `submitted`, `under_review`,
     `info_requested`, `SKIP LOCKED`, queue scope; `verification.decide` +
     `membership.verify` assigned/authority + `under_review`/`escalated`;
     `membership` reviewer can't review own; `SELF_REVIEW_FORBIDDEN`.
   - `post.*`,`comment.*`,`reaction.*`,`message.*`,`job.*`,`pledge.*`,`donation.*`,
     `nomination.*`,`report.*`,`complaint.*`,`chapter.*`,`event.*`,`mentorship.*`,
     `scholarship.*`,`achievement.*` per-domain `user_id`, `posted_by`, `author`,
     `requester`, `applicant`, `owner`, `nominator`, `nominee`, `reporter`, `subject`,
     `donor`, `recruiter`, `company`, `poster`, `chapter membership`, `group membership`,
     `conversation_members` `left_at IS NULL`, `event_registration`, `event_attendance`,
     `election_candidates`, `ballot_receipts`, `success_stories` `consent`, `featured_profiles`.
   - `financial_transactions.created_by`, `journal_entries`, `approvals`, `approval_policies`;
     `approvals` `(approvable_type, approvable_id, approval_level)` unique; `created_by` ≠
     `approved_by`; `approval_level` `n` requires `n−1`.
   - `conversation_members`, `messages`, `message_attachments`, `message_reports`.
   - `chapter` `created`, `chapter_committee_members`, `chapter_memberships`.
   - `event` `registration`, `ticket`, `waitlist`, `checkin`, `certificate`.
   - `job` `poster`, `recruiter_profiles` `status=verified`, `company`, `application`.
   - `mentor` can't match self; can't approve own mentee; can't review own request;
     `nomination_reviews.conflict_declared`; `CONFLICT_OF_INTEREST`; `ELECTION_BOARD_CONFLICT`.
   - `cms` `author`, `cms.article.author_user_id`, `cms_pages`, `content_revisions`;
     `content_revisions` `approved` immutable; author `submit`; reviewer ≠ author.
   - `identity` `session` own; `user_consents` own; `data_export_requests` own;
     `account_deletion_requests` own; `user_security_events` own (limited); `session` list own.
6. **Conditional predicates** per-domain `BR-*`, `INV-*`, `BR-FIN`, `BR-MEM`, `BR-COM`,
   `BR-CMS`, `BR-EVT`, `BR-CHP`, `BR-REC`, `BR-MEN`, `BR-CAR`, `BR-ACA`, `BR-IDN`, `BR-GOV`;
   `system_settings`; `approval_policies` amount/currency thresholds; `membership_types`;
   `fiscal_periods` `open`/`closing`/`closed`/`locked`; `fiscal_periods` `closing` needs
   `finance.period.override`; `POSTING` `finance.posting_frozen`; journal `debit=credit`;
   `journal_entry_lines` one-sided; `restricted_fund` balance; `fund_id`; `budget` tolerance;
   `event` `capacity`, `registration_opens_at`, `registration_closes_at`, `waitlist`,
   `ticket_type`, `pricing`, `payment`, `refund` policy; `event` `registration` `block`
   recheck inside transaction; `event` `certificate` `completed`; `chapter` `join_policy`;
   `chapter` `max_per_member`; `group` `visibility`; `group` `join_policy`; `group` `banned`;
   `messaging.require_connection`; `messaging` `retention`; `block`; `rate`; `spam`;
   `verification` `duplicate_flag`, `evidence`, `academic_record`, `identity-bearing`;
   `duplicate_candidates`; `membership` `grace`, `renewal`, `expired`, `suspended`, `active`;
   `membership_cards` `revoked`,`replaced`,`expired`; `alumni_id` permanence; 
   `membership` `fee` `DEC-01`,`DEC-02`,`DEC-03`,`DEC-07`; `membership_fee`;
   `donation` `is_anonymous`, `campaign`, `fund`, `amount`, `currency`, `exchange_rate`,
   `provider`, `webhook`, `reconciliation`, `receipt`, `refund`, `pledge`, `restricted
   fund`, `campaign.raised_amount`, `campaign status`, `fundraising_goals`;
   `scholarship` `restricted_fund`, `fund available`, `application`, `eligibility`,
   `applicant_relative`, `conflict`, `approval chain`, `retention`; `payment_intents`
   server-computed amount + `Idempotency-Key`; `payment_webhook_events`
   `UNIQUE(provider,provider_event_id)`; `idempotency_keys`; `provider`; `exchange_rates`;
   `currency`; `currency conversion`; no `PAN`/CVV; provider-hosted checkout/tokenization;
   `election` `nominations_open`,`nominations_closed`,`voting_open`,`voting_closes_at`,
   `eligibility snapshot`, `candidate`, `position`, `seats`, `conflict`, `withdrawal`,
   `disqualification`, `acceptance`, `nominator`, `seconder`, `self-nomination`, 
   `tie`/`runoff`, `verified`, `results_pending`, `results_verified`, `verifier`,
   `receipt`, `void`, `reissue`, `retention`, `archival`, `addendum`, `ELECTION_BOARD_CONFLICT`;
   `one voter one valid ballot`; `UNIQUE(election_id, voter_user_id)`; ballots contain no
   voter id; `BALLOT_ALREADY_CAST`, `BALLOT_OVER_VOTE`, `BALLOT_INVALID`,
   `NOT_ELIGIBLE_TO_VOTE`, `VOTING_WINDOW_CLOSED`, `ELECTION_NOT_OPEN`; no vote choices
   in logs; `audit`. Re-check concurrency inside DB transaction; state transitions are
   named transition functions; concurrent approvals can't both succeed; `CONFLICT` /
   `INVALID_STATE_TRANSITION`. 
7. **Maker-checker** §3.4 last; no self-approval even when permission held.
8. **Deny + audit** §3.7.

### 3.3 Maker-checker separation (non-negotiable; baseline §4.2; BR-FIN-015; `MC` cells)

1. `created_by ≠ approved_by` at every level. **Preparer, reviewer, adjuster** can't be
   final approver. No one approves own work. Violations → `MAKER_CHECKER_VIOLATION`
   (api-conventions `MAKER_CHECKER_SELF_APPROVAL`; conflict §10); `SELF_REVIEW_FORBIDDEN`;
   `SELF_MODERATION_FORBIDDEN`. `approvals` `approvable_type`, `approvable_id`,
   `approval_level`. Level `n` requires `n−1` `approved`. Rejection `reason`; return-to-
   `draft`; re-submission restarts at level 1 preserving history; rejection at any level
   terminates; expired `role_assignments.expires_at` can't approve (BR-FIN-019); approver
   role per level from `approval_policies`, not hardcoded; `approval_policies` thresholds
   by amount + currency + required levels + role per level.
2. **Multi-level** `DEC-07 (provisional)`. Defaults *not final policy*: ≤ BDT 10,000 one
   approver; BDT 10,001–100,000 two (Finance Reviewer, Treasurer); > BDT 100,000 three
   (Finance Reviewer, Treasurer, Association President). Roles holding `finance.*.approve`
   still can't approve amounts above their `approval_policies`; `event.refund.override`,
   `finance.budget.override`, `finance.period.override`, `finance.period.reopen`,
   `finance.transaction.reverse`, `donation.refund`, `pledge.fulfil`, `scholarship.award`,
   `scholarship.disburse`, `membership.renew`, `report.export`, `audit.export`,
   `community.profile.inspect`, `community.profile.correct`, `event.attendee.export`,
   `identity.mfa.reset`, `membership.record_deceased`, `membership.import_verified`,
   `membership.appeal.decide`, `membership.reassign`, `membership.revoke`, 
   `governance.tenure.backdate`, `governance.election.amend`, `governance.election.reissue`
   *(if implemented)*, `chapter.archive`, `chapter.merge` *(if implemented)* are not
   rendered as blanket member permissions; explicit grant + reason + audit.
3. **Reversal/correction.** Posted `journal_entries` + `journal_entry_lines` immutable
   (append-only, DB triggers); corrections = `reversal` + correcting entry; 
   `financial_transactions` can't edit posted; `reversing_entry_id`,`reversal_of_entry_id`;
   `reversal-of-reversal` forbidden; reversal requires `finance.transaction.reverse` /
   `finance.journal.reverse`, reason, approval chain matched to amount; no partial reversal;
   correcting entry references original; refunds `payment_refunds`, `DonationRefunded`,
   `PaymentPartiallyRefunded`, reversal + correcting; `payment` confirmation webhook not
   maker-checker human flow but idempotent verified provider; donation refund `MC`;
   `donation_receipts` `voided` + reissue `voided` prior, refund itself doesn't issue
   refund receipt; `scholarship` award `restricted_fund`; event refund `event.refund.override`
   doesn't replace finance `approval`; `event` `cancelled` triggers refunds; `membership`
   `renewal` idempotent; `pledge` `overpayment`; `recognition` `story` `subject approval`.
4. **Verification separation** (PA-04): `membership.review` can't decide;
   `membership.verify` (alias `verification.decide`) only verification authority
   (`DEC-04 (provisional)`); `membership_officer`, `department_coordinator` scoped,
   `super_administrator`, `platform_owner`, verification committee members per seeded
   `role_permissions`; reviewer can't decide case they submitted; can't decide case in
   which they are applicant's declared relative; can't decide case they previously
   appealed on; reviewer who escalated can't be one of two committee members; escalated
   committee two members one not escalating reviewer; `quorum`; `membership.reassign`;
   `membership.escalate`; rejection reason; reviewer id + decision timestamp; rejection
   can't auto-approve `duplicate_flag`; resubmission preserves original case + evidence +
   reviews + decision; appeal reviewer can't be original deciding reviewer; appeal 30-day
   window; `membership_appeals` one open; `membership.appeal.decide`; appeal can't mutate
   original; `membership.record_deceased`,`membership.revoke`,`membership.suspend` separate.
5. **Elections** `DEC-09 (provisional)`. `governance.election.manage`, `.amend`, `.board`,
   `.publish`, `.verify`, `.cancel`, `governance.tenure.*`, `election.manage`, `.view`,
   `.vote`, `nomination.create`, `nomination.decide`, `nomination.view`, `elections.manage`
   alias, `election.submit_ballot` alias. Election board + audit committee can't include
   candidates in election they oversee; verifier can't be candidate; verifier can't be
   preparer; independent verification; results can't publish until vote closed + 
   independent verification; results immutable + addendum; `nomination_reviews` (recognition)
   vs election nominations disambiguated; `nomination` conflicts §10. **`nomination.*` in
   §4.14 recognition is separate from election nomination**; don't alias across domains.
6. **CMS** `cms.author`, `cms.review`, `cms.publish`, `cms.page.publish`,
   `cms.article.publish`, `cms.preview`, `cms.page.manage`, `cms.article.manage`,
   `cms.announcement.manage`, `cms.media.manage`, `cms.menu.manage`, `cms.homepage.manage`,
   `cms.seo.*`, `cms.view`, `content.publish` alias, `announcement.author`,
   `announcement.publish`, `chapter.announce`, `newsletter.send`. Author can submit own
   but not approve; reviewer ≠ author; publisher rechecks; `content_revisions` `approved`
   immutable; `content_revisions` `draft`,`in_review`,`approved`,`published`,`superseded`,
   `rejected`; `publish_at`,`unpublish_at`,`scheduled`; `slug` `cms_redirects` `301`;
   `cms_pages` `page_type=legal` `approved_by`,`approved_at`, governance acknowledgement;
   `cms` `legal` preserves historical revision; `cms` `scheduled` rechecks `approved`;
   `cms` `revision conflict`, `CONTENT_VERSION_CONFLICT`; `CONSENT` checks
   (`success_stories` `story_consent` + profile `public`, `featured_profiles` `consent`
   + `membership.active`, `media_album_items.consent_confirmed`, `public` alumni data
   `directory_publication`, marketing `marketing_email`); `cms` `XSS` sanitised HTML;
   `custom_html` allow-list; `SVG` staff-authored sanitised only. 
7. **Recognition** `achievement.*`, `recognition.achievement.*`, `nomination.*`,
   `award.manage`, `success_stories`, `featured_profiles`. Reviewer can't approve own;
   `nomination_reviews.conflict_declared`; `recusal`; panel minimums excluding recusals;
   `nomination` `nominee`,`nominator`,`nominator` can't exceed `at most one per
   (cycle,nominee,nominator)`; `award_nominations` `confidential` until announcement;
   `success_stories` subject/delegate approval; `featured_profiles` `consent`; `membership`
   `active`; `nominee` `not self-nomination` per configuration; `nomination` `withdrawn`,
   `disqualified`; `award_cycle`. 
8. **Administrative approvals** `approvals` `approvable_type` `data_correction`,
   `access_grant`, `policy_exception`, …; maker-checker; separation of duties;
   `role.assign` can't grant caller doesn't hold; `chapter.leadership.manage` can't
   self-appoint; disciplinary `CONFLICT_OF_INTEREST`, `ELECTION_BOARD_CONFLICT`; investigator
   can't be complainant/subject/relative/business associate; appeal panel didn't decide
   original; academic + credential separation for account recovery `DEC-05`; 
   `identity.mfa.reset`, `identity.user.delete`, `identity.user.reinstate`, `session.revoke`;
   verification evidence access separate from verification decision; `audit` can't mutate.

### 3.4 Temporary elevated access with expiry

- `role_assignments.starts_at`, `expires_at`, `granted_by`, `scope_type`, `department_id`
  (+ `chapter_id` §3.1); `role.assign`. `starts_at NULL` = active immediately;
  `expires_at NULL` = no expiry; grant window `starts_at <= now < expires_at`; **expired
  assignments cannot act, approve, read scoped data, or retain cached allow**; cache key
  includes assignment `updated_at`, `expires_at`; revocation invalidation `RoleRevoked`;
  `RoleAssigned`. `expires_at` in past / `starts_at` in future contributes nothing.
  Assignment `UNIQUE NULLS NOT DISTINCT (user_id, role_id, scope_type, department_id)`.
  **Governance tenure** `expires_at = term_end`; term end auto-revokes; `committee_members`
  `appointed→active→completed/resigned/removed`; `chapter_committee_members` `appointed→
  active→completed/resigned/removed`; `chapter.leadership` `starts_on`,`ends_on` max 3y;
  interim `ends_on ≤ 90 days`; `removal` revokes; `governance.tenure.backdate` permission
  + reason; `GS`,`AP`,`PO`,`SA`,`CC`,`EM` scope per policy; renewal = reappointment; 
  `max_per_member`. **Leadership change** re-maps assignments + `users.mfa_required`;
  `CommitteeTenureEnded`,`RoleAssignmentGranted`,`RoleAssignmentRevoked`,`RoleRevoked`.
- **Break-glass / elevated:** short `expires_at`, reason, `granted_by`, audit; can't
  bypass `private` reading without `community.profile.inspect` + `audit`; can't mutate
  `audit_logs`; can't bypass `maker-checker`, `MFA`, `scope`, `consent`, `retention`,
  `verification evidence` boundary, `ballot`, `finance posted`, `verification`, `suspended`.
- **Suspension/revocation:** `user.suspend`, `membership.suspend`, `membership.revoke`,
  `RoleRevoked`, password change, `identity.mfa.reset`, session revoke revoke sessions
  in same transaction where required; `membership.suspended` removes member-only permission
  even if session alive; `membership_officer` etc. lose scoped grant on `expires_at`.

### 3.5 Cross-cutting gates not expressed as permission names but still deny

- **Membership + verification + email + account.** `membership.status = active`,
  `users.email_verified_at`, `users.status`, `membership` `suspended`/`expired`/
  `rejected`/`resigned`/`deceased`/`superseded`, `membership.view.own`, `membership_cards`
  `active`; `MEMBERSHIP_VERIFICATION_REQUIRED`, `MEMBERSHIP_NOT_ACTIVE`,
  `EMAIL_NOT_VERIFIED`, `UNAUTHENTICATED`, `ACCOUNT_SUSPENDED`, `FORBIDDEN`,
  `OUT_OF_SCOPE`, `CONSENT_REQUIRED`. Suspended/expired/rejected/resigned members
  excluded from verified-member directory, messaging, posting; suspended membership card
  `revoked`; expired can read own data + public; registration never grants verified
  (PA-02, PA-05, PA-06, PA-07, PA-08, PA-09, PA-10, PA-11, PA-12, PA-13, PA-15, PA-19,
  PA-22, BR-MEM-025, BR-IDN-002, PA-02-001). Student mentee conditions §1. 
- **Field-level visibility projection** `visibility.Apply(viewer, record)` (ADR-008;
  community §2.1; `profile_visibility_settings`; `public`, `verified_members`,
  `connections`, `private`; `confidential` media; `private` only owner or
  `community.profile.inspect` + audit; `email_contact`, `phone`, `exact_address` can never
  be `public`, can never enter directory payloads, search indexes, member exports, or
  notification bodies; `email`, `phone`, `exact address`, `date_of_birth` default
  `private`; `directory_publication`, `display_name` + per-field `public`, `country`,
  `current_employer`, `job_title`, `headline`, graduation year, department, degree + 
  membership `active` for directory; withdrawal removes listing + reindex + cache purge in
  same transaction; `ProfileVisibilityChanged`, `DirectoryConsentChanged`; no bypass by
  admin without `community.profile.inspect`; `PA-01-004`, `PA-06`, `PA-07`, NFR-14,
  `DEC-11 (provisional)`. Output encoding + sanitised rendering. **Verification evidence
  never in public profile boundary** §11.
- **Consent.** `user_consents` `consent_key`, `policy_version`, `granted`, `granted_at`,
  `withdrawn_at`; checked-in `consent_key`, not `consent_type` (§10). Canonical keys
  *(association policy `DEC-…`; sibling-named; don't invent beyond listed)*:
  `privacy_policy`, `terms`, `directory_publication`, `marketing_email`, `story_consent`
  *(recognition story-level `success_stories.story_consent`, not `user_consents`, per
  sibling; reconcile)*; `media_album_items.consent_confirmed` +
  `media_album_items.consent_reference`; `success_stories.consent_confirmed_at` +
  `success_stories.consent_reference`; `featured_profiles.consent`; 
  `recruiter` sharing consent BR-CAR-009; `membership` terms `DEC-01`,`DEC-04`,`DEC-11`;
  `event` consent `media_album_items.consent_confirmed`; `event` `guest` terms;
  `donation` `is_anonymous`; `verification` evidence consent; `membership` verification
  consent; `community.profile` publication consent `directory_publication`. Consent never
  *grants* permission; it gates exposure. `marketing_email` opt-in never bundled; mandatory
  `security`,`account`,`transactional`,`governance`,`membership`,`event` transactional
  notices can't be disabled (BR-NOT-004/007/019); `email_suppressions` at send time;
  `CONSENT_REQUIRED`, `DIRECTORY_CONSENT_REQUIRED`. `CONSENT_REQUIRED` error. 
  `policy_version` on acceptance + `CmsPage` `page_type=legal`. Re-consent on new
  `policy_version` for `privacy_policy`,`terms` before member-only features (BR-IDN-015).
- **MFA** `roles.requires_mfa`; `users.mfa_required`; `user_mfa_methods`; `identity.md`
  BR-IDN-012; `docs/05-api/authentication.md` §5; **MFA is application code; framework
  supplies `crypt.Encrypted[T]`, not MFA.** TOTP RFC 6238 30s 6-digit ±1; recovery codes
  10 single-use hashed; `challenge_token` 5-min signed single-use no permissions; replay
  `last accepted time-step`; rate limits; `MFA_REQUIRED_FOR_ROLE`, `TWO_FACTOR_REQUIRED`,
  `AUTH_MFA_REQUIRED`, `AUTH_MFA_INVALID`, `MFA_REQUIRED`. `MFA` mandatory roles §8.
  Step-up re-auth for `auth.UpdatePassword`, `session.revoke` revoke-others, 
  `identity.user.delete`, `identity.mfa.reset`, sensitive admin. `identity.mfa.reset`
  separation `MC` `DEC-05`. 
- **Rate limiting.** `middleware.ThrottlePerMinute`, `ThrottlePerSecond`, `ThrottlePerHour`,
  `ThrottlePerDay`, `ThrottlePer`, `.WithBucket`, `.WithLimits`, `.WithKey`, `.Globally`;
  `rate.Attempt`, `rate.PerMinute`, `rate.PerDay`, `rate.Check`, `rate.Hit`, `rate.Clear`;
  api-conventions §8 tiers `auth`,`registration`,`content`,`messaging`,`payments`,
  `exports`,`search`,`public-read`; community BR-COM-026 10 posts/hour, 60 comments/hour,
  200 reactions/hour, 20 connection requests/day; login 5 failed/15m challenge, 10 failed/
  60m lock 30m + `suspicious_login_pattern`, failed-attempts `rate.Check`/`Hit`/`Clear`,
  keys `login:<email>|<ip>` + `login:<email>`, `login:<email>|<ip>`, `verification-resend`
  6/min, `registration` 5/h IP, `password reset` 5/h email + 20/h IP; `RATE_LIMITED`
  `429` `Retry-After`, `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `Retry-After`;
  no enumeration; per provider webhook + IP; doesn't replace authorization.
- **CSRF / transport / headers.** `middleware.ValidateCSRFToken`, `XSRF-TOKEN` →
  `X-XSRF-TOKEN`, `Sec-Fetch-Site`, `SameSite=Lax`, `Secure`, `HttpOnly`, `__Host-`
  production, `Cache-Control: no-store`, `HSTS`, `Content-Security-Policy`,
  `X-Content-Type-Options`, `Referrer-Policy`, `frame-ancestors`, TLS, `X-Request-Id`,
  `request_id`. No state-changing GET; webhooks on API group exempt CSRF but require
  signature; bearer-token API clients no cookies no CSRF; token `personal_access_tokens`
  `SHA-256`, `abilities` ⊆ role permissions, `expires_at`, `revoked_at`, `last_used_at`;
  `session.revoke`. `inertia.ClearHistory`.
- **XSS / SQL injection / output.** Server-sanitized CMS rich text; output encoding;
  allow-list; no raw HTML except sanitized CMS `body`; `custom_html` sanitized; SQL
  injection prevention via framework query builder + bound params; no string-concatenated
  SQL; `VALIDATION_FAILED`, closed enums, `transform`, `rule.*`, `r.Validate`, `r.Query`;
  `mass assignment` protection; server-set fields never accepted from client; no secrets
  in logs/fixtures/audit/repo/docs; `G-12`. `no invented` permissions. 
- **Encryption / secrets / file storage.** `crypt.Encrypted[T]`, `crypt.EncryptString`,
  `crypt.DecryptString`, AES-256 + MAC; `APP_KEY`, `APP_PREVIOUS_KEYS`, `APP_CIPHER`
  (`AES-256-CBC` default; `AES-128-CBC`; `AES-128-GCM`; `AES-256-GCM`); key rotation +
  re-encryption; encryption in transit + at rest; private object storage (S3-compatible,
  non-public disk); `storage.TemporaryURL`, `urls.TemporarySignedRoute`,
  `urls.TemporarySignedRouteUntil`, `urls.SignedRoute`, `middleware.ValidateSignature`,
  `middleware.ValidateSignature{Ignore}`; `urls.ErrExpired`, `urls.ErrInvalidSignature`;
  **signed URL validation doesn't cover request body;** read route/query, not `r.Validate`;
  `APP_SIGNED_URL_IGNORE`; `trusted proxies`; `Cache-Control`. No sensitive file has a
  permanent URL; downloads re-authorize + audit + `302` temporary signed URL 5 min for
  verification + academic; exports longer inside private disk; `no-store`. `APP_KEY` for
  signed URLs; `SHA-256` token hashes; bcrypt passwords `hash.Make`, `BCRYPT_ROUNDS`;
  `crypt` `json:"-"`. Password hashing modern (bcrypt per installed framework; baseline
  says modern algorithm; don't claim argon unless framework verified). **No plaintext
  passwords, tokens, TOTP secrets, recovery codes, API keys, payment card data, bank
  credentials, provider secrets, verification document contents in DB where provider
  storage possible; card data never in PAAN;** `payment_intents.provider_*`; non-sensitive
  metadata; webhook raw event `payment_webhook_events`; `audit` redaction; `BR-FIN-040`.
- **File upload validation.** `media_assets`, `verification_evidence`, `academic_documents`,
  `post_media`, `message_attachments`, `profile_photo`, `media_*`, `job` resume,
  `event` gallery, `account recovery` evidence; `size`, `MIME`, `extension allow-list`,
  `magic bytes`, `checksum` `SHA-256`, `malware scan`, `quarantined`, `deleted`,
  `pending`,`available`, generated object key, sanitized filename; reject executables +
  archives for messages; reject `SVG` user uploads; `SVG` staff-authored sanitised;
  image re-encode + metadata strip + `EXIF` GPS removal; dimensions cap; per-feature
  limits `Verification evidence PDF,JPG,PNG 10MB ×8`; `Academic document PDF,JPG,PNG
  10MB`; `Profile photo JPG,PNG,WebP 5MB`; `Message attachment images,PDF,DOCX,XLSX,
  PPTX 25MB ×5`; `CMS media per setting`; verification evidence `confidential`;
  account recovery evidence private + purge after case; **no verification documents,
  `student_identifier`, `national_id`, `checksum`, transcript, certificate scans, academic
  documents, `verification_evidence`, `media_asset` `confidential`, `report` `confidential`,
  `scholarship` application resume, `application` resume etc. in public profile boundary.**
  `UNSUPPORTED_MEDIA_TYPE`,`PAYLOAD_TOO_LARGE`,`MEDIA_TYPE_REJECTED`,`MEDIA_TOO_LARGE`,
  `MEDIA_QUARANTINED`,`MEDIA_IN_USE`,`ATTACHMENT_REJECTED`,`413`,`415`. `virus` `event`
  `quarantined` `hidden`. 

### 3.6 Audit records

`audit_logs` **append-only**; no UPDATE/DELETE route/job/command; app DB role `INSERT` +
`SELECT` only on `audit_logs`; super admin can't delete, can't disable auditing, can't
edit sealed ranges; `audit` `before`/`after`; `request_id`; `X-Request-Id`; `role`;
`scope`; `action`; `auditable_type`; `auditable_id`; `actor_id` (int64); `occurred_at`;
`ip`; `user_agent`; `approval_reference`; `reason`; `source`; `hash_previous`;
`hash_current = SHA-256(previous_hash || canonical(row))`; `audit_log_seals` daily
`seal_date`,`first_log_id`,`last_log_id`,`record_count`,`digest`, `signed digest`;
`AuditSealCreated`; `audit_chain_broken` `SEV-1` halt; `audit_export_blocked`. `x-audit`
on every mutating operation that changes membership, money, roles, settings, ballots,
moderation, sensitive-document access; `x-audit` `required`. Denied privileged action
`audit_logs` + `user_security_events`, `record refusals` `PA-24-006`. `user_security_events`
append-only; `SecurityEventRecorded`. `membership_history` append-only; `content_revisions`;
`election_results`; `ballot_receipts`,`ballots`,`ballot_receipt_voids`; `finance` audit
`BR-FIN-058`. **No secrets, password hashes, token values, TOTP, recovery codes, card
data, verification document bytes, ballot choices, confidential payloads in `before`/
`after`.** `Audit retention` `BR-GOV-041`, `PA-24-005`; `AU`,`audit.view`,`audit.export`;
`audit.export` itself audited; `audit.view` doesn't imply `community.profile.inspect`;
`Auditor` read-only. 

### 3.7 Denials, status codes, error codes

- `401 UNAUTHENTICATED`, `401 SESSION_EXPIRED`, `403 FORBIDDEN`, `403
  MEMBERSHIP_VERIFICATION_REQUIRED`, `403 MEMBERSHIP_NOT_ACTIVE`, `403 OUT_OF_SCOPE`,
  `403 EMAIL_NOT_VERIFIED`, `403 ACCOUNT_SUSPENDED`, `403 TWO_FACTOR_REQUIRED` /
  `AUTH_MFA_REQUIRED`, `403 CONSENT_REQUIRED`, `404 NOT_FOUND`, `409 CONFLICT`,
  `409 INVALID_STATE_TRANSITION`, `409 MAKER_CHECKER_VIOLATION`, `409
  IDEMPOTENCY_KEY_REUSED`, `429 RATE_LIMITED`. **`403` vs `404`:** `403` states permission
  fact; `404` hides existence (`auth.DenyAsNotFound`, BR-COM-033); conversation
  non-participants `404`; cross-scope record `404`/`403` per leak policy. **No internals
  in `message`.** `error` envelope `code`,`message`,`request_id`,`details`; `request_id`
  UUIDv7; `X-Request-Id`. `details` safe; `details.errors`; `details.retry_after`.
- `SELF_REVIEW_FORBIDDEN`, `SELF_MODERATION_FORBIDDEN`, `SELF` separation;
  `MAKER_CHECKER_VIOLATION`, `APPROVAL_LEVEL_OUT_OF_ORDER`, `MC`; `CONFLICT_OF_INTEREST`;
  `ELECTION_BOARD_CONFLICT`,`BALLOT_ALREADY_CAST`,`NOT_ELIGIBLE_TO_VOTE`,`BALLOT_OVER_VOTE`,
  `BALLOT_INVALID`,`VOTING_WINDOW_CLOSED`,`ELECTION_NOT_OPEN`,`LAST_PLATFORM_OWNER`,
  `MFA_REQUIRED_FOR_ROLE`, `DELETION_BLOCKED`, `EXPORT_NOT_READY`, `CONSENT_REQUIRED`,
  `DIRECTORY_CONSENT_REQUIRED`, `MEDIA_QUARANTINED`, `POSTED_ENTRY_IMMUTABLE`,
  `REVERSAL_OF_REVERSAL_FORBIDDEN`, `REFUND_EXCEEDS_CAPTURED`, `RESTRICTED_FUND_OVERDRAWN`,
  `RESTRICTED_FUND_INSUFFICIENT`, `UNBALANCED_ENTRY`, `LEDGER_UNBALANCED`, `PERIOD_CLOSED`,
  `CAPACITY_EXCEEDED`, `DUPLICATE_PAYMENT_EVENT`, `WEBHOOK_SIGNATURE_INVALID`,
  `VERIFICATION_DECISION_FORBIDDEN`, `VERIFICATION_EVIDENCE_REQUIRED`,
  `VERIFICATION_ALREADY_OPEN`, `DUPLICATE_IDENTITY_REVIEW_REQUIRED`, `SELF_REVIEW_FORBIDDEN`,
  `APPEAL_WINDOW_CLOSED`, `MEMBERSHIP_ALREADY_ACTIVE`, `MEMBERSHIP_RENEWAL_PAYMENT_REQUIRED`,
  `MEMBERSHIP_TERM_OVERLAP`, `MEMBERSHIP_VERIFICATION_REQUIRED`, `CARD_REVOKED`.
- **Idempotency** `Idempotency-Key` required for critical ops (payments, verification
  submit/approve/reject, membership renew/approve, election close, event registration,
  certificate issuance, donation, refund, pledge fulfil, journal posting, expense payment,
  disbursement, ballot); stores `(user_id, key, request_hash, response_status,
  response_body)` 24h; same key + same body replay; same key + different body `409
  IDEMPOTENCY_KEY_REUSED`; per-user keys; `DUPLICATE_PAYMENT_EVENT`; webhooks
  `(provider, provider_event_id)`. 

---

## 4. Permission matrix (roles × permissions, grouped by domain)

### 4.1 Identity & access (PA-02, PA-22, PA-24; NFR-06; foundation `roles`,`permissions`,`role_permissions`,`role_assignments`,`user_security_events`,`user_consents`,`users`; additive `user_mfa_methods`,`user_login_attempts`,`account_recovery_requests`,`personal_access_tokens`,`data_export_requests`,`account_deletion_requests`)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `user.view` | G | G | — | G | — | S | — | — | — | — | — | — | — | G | O | — | platform / verification ctx | `identity.user.view` | `VA` reads own; verification evidence separate; no private profile read implied; list filtered by scope |
| `user.create` | G | G | — | G | C | C | — | — | — | — | — | — | — | — | — | — | platform | `identity.user.create` | staff invitations / recovery-assisted; public registration creates own account but grants no extra permission; `account_recovery` doesn't transfer ownership |
| `user.update` | G | G | — | G | — | — | — | — | — | — | — | — | — | — | O | — | platform / own | `identity.user.update` | own account fields; email change re-verification; `profile.*` separate; no other member's phone/email auto-public; mass assignment blocked |
| `user.suspend` | G | G | — | C | — | — | — | — | — | — | — | — | — | — | — | — | platform | `identity.user.suspend` | mandatory `status_reason`; revoke sessions + tokens in same transaction; `UserSuspended`; `CM` suspends *posting*, not account; `membership.suspend` separate; can't suspend `LAST_PLATFORM_OWNER` |
| `identity.user.reinstate` | G | G | — | — | — | — | — | — | — | — | — | — | — | — | — | — | platform | `user.reinstate` | `suspended→active`; `UserReinstated`; audit; sessions must re-authenticate |
| `identity.user.delete` | G | G | — | — | — | — | — | — | — | — | — | — | — | — | O | — | platform / own | `user.delete`,`account_deletion` | request→blocked→scheduled→completed/cancelled; `system_settings.account.deletion_grace_days`; `DELETION_BLOCKED`,`DELETION_SCHEDULED`; retention §privacy; blocking conditions; admin-initiated requires audit; anonymise not destroy audit/finance/membership history |
| `session.revoke` | G | G | O | O | O | O | O | O | O | O | O | O | O | O | O | — | own / platform | `identity.session.revoke`,`session.md Destroy`,`user_sessions.revoked_at` | any user revokes own; `PO`,`SA` revoke others with `session.revoke` + audit; revoke-all-others needs current password; revocation next request; `SESSION_REVOKED`; password change/suspension/MFA reset/role removal/logout revoke; `personal_access_tokens` revoke |
| `identity.mfa.reset` | G | G | — | — | — | — | — | — | — | — | — | — | — | — | O | — | own / platform | `mfa.reset`,`identity.mfa.reset` | own disable needs current code; admin reset needs permission + out-of-band evidence + audit + email; `MC` `DEC-05`; can't disable last active while `mfa_required`; `MFA_REQUIRED_FOR_ROLE`; `user_mfa_methods` `disabled`; `recovery codes` regenerated as set |
| `role.view` | G | G | — | G | — | — | — | — | — | — | — | — | — | G | — | — | platform | `role.view`,`roles`,`permissions`,`role_permissions`,`role_assignments` | read-only catalogue + assignments; no member data; `role_assignments` list scope checks; can't view secrets |
| `role.manage` | G | G | — | — | — | — | — | — | — | — | — | — | — | — | — | — | platform | `role.manage`,`permissions` | create/edit roles; grant/revoke `role_permissions`; `is_system`; can't grant permissions caller doesn't hold; can't self-grant; `LAST_PLATFORM_OWNER`, `MFA_REQUIRED_FOR_ROLE`; audit |
| `role.assign` | G | G | — | C | — | — | — | — | — | — | — | — | — | — | — | — | platform / scope-limited | `role_assign`,`role.assign` | grant/revoke `role_assignments`; `scope_type` `global`/`department`(+`chapter`); `department_id`,`chapter_id`,`starts_at`,`expires_at`,`granted_by`; temporary elevated access; `role.assign` can't exceed caller; chapter `chapter.leadership.manage` separate; committee `expires_at=term_end`; cache invalidation; `RoleAssigned`,`RoleRevoked`,`RoleAssignmentGranted`,`RoleAssignmentRevoked`; audit |
| `setting.view` | G | G | — | G | — | — | — | — | — | — | — | — | — | G | — | — | platform | `setting.view`,`system_settings` | `cms.*` separate; no secrets (secrets are env); `policy_version`; `system_settings.*` safe keys; `setting.view` read-only |
| `setting.manage` | G | G | C | C | — | — | — | — | — | — | — | — | — | — | — | — | platform | `setting.manage`,`system_settings` | platform config; `GS` only association settings explicitly granted; `PolicyChanged`; secrets in env not `system_settings`; can't set `finance.posting_frozen` unless granted; audit before/after; `DEC-…` policy values |
| `security.event.view` | G | G | — | — | — | — | — | — | — | — | — | — | — | G | O | — | own / platform | `identity` security event history,`user_security_events`,`security_events` | own limited `VA`; no other member's IP/user agent/payload; `request_id`; append-only; `SecurityEventRecorded`; `security` `suspicious_login_pattern`,`mfa_skew`,`login_blocked`,`login_succeeded`,`login_failed`,`password_reset`,`password_changed`,`identity.password_changed`,`identity.email_verified`,`identity.account_suspended`,`identity.deletion_scheduled`,`identity.export_ready`,`identity.mfa.reset`,`identity.welcome_verify`,`identity.session.revoke`,`identity.user.*`,`session.revoke`,`password_reset`,`mfa`; `AUDIT` cross-ref |
| `audit.view` | G | G | — | — | — | — | — | — | — | — | — | — | — | G | — | — | platform | `audit_logs`,`audit_log_seals`,`audit.view` | read-only; no mutation; `AU` read-only; financial `AU`; `audit_chain_broken`; `request_id`; `hash_previous`,`hash_current`; no verification document contents unless `membership.review`/`membership.verify` + audit on download; `private` fields in audit `before`/`after` are redacted unless `community.profile.inspect`? no—secrets never; confidentiality per `BR-GOV-035`,`BR-MEM-008`,`BR-COM-003`. |
| `audit.export` | G | G | — | — | — | — | — | — | — | — | — | — | — | G | — | — | platform | `audit.export` | requires `audit.view`; export itself audited; `AUDIT_EXPORT_BLOCKED`; rate `exports`; `retention`; chain verify `audit_chain_broken` halt; personal-data classification; no secrets |

### 4.2 Academic registry (PA-03; data-ownership rule 1; BR-ACA; `universities`,`faculties`,`departments`,`degree_programmes`,`academic_cohorts`,`academic_records`,`academic_documents`,`academic_record_sources`,`verification_source`; `DEC-04`; `DEC-05`)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `academic.view` | G | G | — | — | — | S | S | — | — | — | — | — | — | G | — | C | department / platform / public registry | `academic`,`academic.registry` | university/faculty/department/programme/cohort reads; `PV` public hierarchy; `private` academic records separate; scope filters re-checked |
| `academic.manage` | G | G | — | — | — | S | S | — | — | — | — | — | — | — | — | — | department / platform | `academic.record.manage` no; `academic_registry` | registry maintenance; `RestrictOnDelete`, only deactivate; `department` entity not enum; CSE/CSIT + future departments; seeds; can't alter `verification_status` here |
| `department.manage` | G | G | — | — | — | — | S | — | — | — | — | — | — | — | — | — | department | `department` | create/rename/deactivate department; `short_name` stable; `faculty_id`; `restrict`; `DC` scope can't touch unrelated departments; `CSE`,`CSIT` seeds; `DEC-05`. |
| `batch.manage` | G | G | — | — | — | — | S | — | — | — | — | — | — | — | — | — | department | `academic_cohorts`,`batch`,`cohort` | admission vs graduation year; `session_label`; `academic_cohorts.name`,`admission_year`,`graduation_year`; scoped; uniqueness per programme; can't merge batches silently; `academic` history preserved |
| `academic_record.view` | G | G | — | — | — | S | S | — | — | — | — | — | — | G | O | — | department / own-request | `academic_record`,`academic.record.view` | own verified summary; request correction only; `private` academic fields projection; `VA` own; `student_identifier`,`national_id`, evidence separate; `academic.record.manage` can't read verification evidence automatically |
| `academic_record.create` | G | G | — | — | — | S | S | — | — | — | — | — | — | — | — | — | department | `academic.record.manage`,`academic.record.create` | `academic.record.manage` canonical; `verification_status` only transition; member can't write; `student_identifier` unique per department; `source`; `AcademicRecordCreated`; `audit`. |
| `academic_record.update` | G | G | — | — | — | S | S | — | — | — | — | — | — | — | — | — | department | `academic.record.manage`,`academic_record.update` | corrections audited; can't silently rewrite verified academic facts; member request correction; `AcademicEvidenceSubmitted`; `AcademicRecordDisputed`; `AcademicRecordInvalidated`; `AcademicRecordReinstated`; separate `academic.record.verify`. |
| `academic.record.manage` | G | G | — | — | — | S | S | — | — | — | — | — | — | — | — | — | department | `academic_record.create`,`academic_record.update`,`academic_record.view` no view separate; `academic` | create/edit; `BR-ACA-009`; `department_id`,`degree_programme_id`,`academic_cohort_id`,`graduation_year`,`student_identifier`; duplicate detection; can't self-verify `academic.record.verify` separate. |
| `academic.record.manage.global` | G | G | — | — | — | G | — | — | — | — | — | — | — | — | — | — | platform | `academic.record.invalidate` global | global academic administrator; cross-department; `verified→unverified`; `AcademicRecordInvalidated`; `AcademicRecordReinstated` no; `reason`. |
| `academic.record.verify` | G | G | — | — | — | S | S | — | — | — | — | — | — | G | — | — | department | `academic`, `academic.record.verify` | academic authority `unverified/pending→verified/rejected`, `disputed→verified`, `disputed→unverified` separate invalidate; `A4` `A3`,`A7`,`A8`; reject `reason`; `AcademicRecordVerified`,`AcademicRecordRejected`,`AcademicRecordReinstated`,`AcademicRecordInvalidated`; doesn't equal `membership.verify`; `AU` read. |
| `academic.record.dispute` | G | G | — | — | — | S | S | — | — | — | — | — | — | — | — | — | department | `academic.record.dispute` | `verified→disputed`; `AcademicRecordDisputed`; `reason`; can't silently edit; `system` duplicate; `academic.record.verify` reinstate; `audit`. |
| `academic.record.invalidate` | G | G | — | — | — | S | S | — | — | — | — | — | — | — | — | — | department / global | `academic.record.invalidate` | `disputed→unverified`, `verified→unverified`; `AcademicRecordInvalidated`; `reason`; `verified→unverified` requires `academic.record.manage.global`; can't delete; `membership` verification separate. |
| `membership.import_verified` | G | G | — | — | — | G | — | — | — | — | — | — | — | — | — | — | platform | `membership.import_verified` | legacy import; `membership` `source=system_import`, `verified` case only when holder + batch + evidence `manual_review`; minimal academic record; `membership_history`; can't bypass `membership.verify` for normal cases; `audit`. |

### 4.3 Verification cases & membership verification (PA-04; `verification_cases`,`verification_evidence`,`verification_reviews`,`membership_appeals`,`membership_history`,`duplicate_candidates`,`academic_records`; `DEC-04 (provisional)`; **canonical conflict `membership.*` vs `verification.*` §10**)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `membership.create` | G | G | — | G | — | G | S | — | — | — | — | — | — | — | O | — | own / department / platform | `verification_cases`, `membership` `M1`, `V1` | `V1` applicant creates `draft`; `V2` submits; `membership.create` `pending_verification` on case submission / admin import; `VERIFICATION_ALREADY_OPEN`; `VerificationSubmitted`; `membership.view.own`. |
| `membership.review` | G | G | — | — | — | G | S | — | — | — | — | — | — | G | — | — | department / platform | `verification.review`,`verification.assign`,`membership.triage` no; `membership` `V3`,`V4`,`V8`,`V9`,`V10`? no | `submitted→under_review` claim; `under_review→info_requested`; `info_requested→under_review` (applicant); `request_info`; `assigned_reviewer_id`; `SKIP LOCKED`; can't decide `membership.verify`; can't review own; `SELF_REVIEW_FORBIDDEN`; reviewer workload; `AU` read. |
| `membership.verify` | G | G | — | — | — | G | S | — | — | — | — | — | — | — | — | — | department / platform | `verification.decide`,`membership.verify`,`membership_verification_approved` event no; `membership.approve` no; `membership_officer`,`department_coordinator`,`super_administrator`,`platform_owner` | **verification authority.** `under_review→verified`, `under_review→rejected`, `pending_verification→active`, `pending_verification→rejected`, `escalated→verified`, `escalated→rejected`; `M2`,`M3`,`V6`,`V7`,`V9`; rejection member-visible reason; reviewer id + timestamp; `SELF_REVIEW_FORBIDDEN`; `VERIFICATION_DECISION_FORBIDDEN`; `duplicate_flag` human; `DUPLICATE_IDENTITY_REVIEW_REQUIRED`; `membership.review` can't; can't verify own submitted case; `membership.verify` permission only this; `DEC-04`. |
| `membership.escalate` | G | G | — | — | — | G | S | — | — | — | — | — | — | — | — | — | department / platform | `membership.escalate`,`verification.escalate` no | `under_review→escalated`; `VerificationEscalated`; `membership` `committee`; `reason`; `membership.reassign`; escalated two-member; audit. |
| `membership.reassign` | G | G | — | G | — | G | S | — | — | — | — | — | — | — | — | — | department / platform | `membership.reassign`,`verification.assign`? | reassign `assigned_reviewer_id`; previous review rows preserved; reviewer left; `membership.reassign`; `MC`? separation; `audit`. |
| `membership.appeal.decide` | G | G | — | — | — | G | S | — | — | — | — | — | — | — | — | — | department / platform | `membership.appeal.decide`,`membership_appeal` | `rejected→appealed` applicant 30d; `membership_appeals`; `appealed→resubmitted`,`appealed→rejected`; `AppealGranted`,`AppealUpheld`,`VerificationAppealed`,`VerificationResubmitted`; original rejection not mutated; appeal reviewer can't be original reviewer; `APPEAL_WINDOW_CLOSED`; one open; resubmission new `verification_cases.previous_case_id`, `resubmitted→submitted`; `M4`. |
| `membership.resign` | G | G | — | G | — | G | — | — | — | — | — | — | — | — | O | — | own / platform | `membership_resign`,`membership.resign`,`membership_resigned` event | `active/suspended→resigned`; member-initiated; irreversible without new verification; financial obligations settled/waived; admin on documented request; `MembershipResigned`; can't reissue `alumni_id`. |
| `membership.approve` | G | G | — | — | — | G | S | — | — | — | — | — | — | — | — | — | department / platform | `membership`,`membership.approve`,`membership_officer` | openapi `membership.approve`; membership approval; requires `membership.verify` case + reviewer + academic record (M2) OR `membership.import_verified`; `pending_verification→active`; `membership` term; `membership_fee` `membership_renewals` `payment` `DEC-01`. **Sibling docs use `membership.verify`,`verification.decide`,`membership.approve`; reconciliation §10.** |
| `verification.view` | G | G | — | — | — | G | S | — | — | — | — | — | — | G | O | — | own / department / platform | `membership.review`,`verification` | `draft`,`submitted`,`under_review`,`info_requested`,`verified`,`rejected`,`resubmitted`,`appealed`,`withdrawn`,`escalated`; `verification_cases`,`verification_evidence`,`verification_reviews`,`membership_appeals`; own case + own evidence; queue; `assigned_reviewer_id`; `404` vs `403`; evidence download separate + audit. |
| `verification.submit` | G | G | — | — | — | G | S | — | — | — | — | — | — | — | O | — | own / department | `membership.create`,`verification.submit`; `V2`,`V5`,`V13`,`V10`? appeal separate; `V4` | `draft→submitted`, `info_requested→under_review`, `draft/submitted→withdrawn`; `rejected→resubmitted` new case; `rejected→appealed` separate `membership.appeal.decide`; `email_verified`; evidence BR-MEM-009; `VerificationSubmitted`,`VerificationInfoProvided`,`VerificationWithdrawn`; `VerificationSubmitted`; `CONSENT` verification; `RATE`; `VERIFICATION_ALREADY_OPEN`,`VERIFICATION_EVIDENCE_REQUIRED`. |
| `verification.assign` | G | G | — | G | — | G | S | — | — | — | — | — | — | — | — | — | department / platform | `membership.reassign`,`verification.assign` | `submitted→under_review`, `info_requested`, `assigned_reviewer_id`; `SKIP LOCKED`; `membership.review` relationship; audit; scope. |
| `verification.review` | G | G | — | — | — | G | S | — | — | — | — | — | — | G | — | — | department / platform | `membership.review` | triage, `info_requested`, `request_info`, `assign`, `escalate` `membership.escalate`; can't decide; `SELF_REVIEW_FORBIDDEN`; `audit`. |
| `verification.decide` | G | G | — | — | — | G | S | — | — | — | — | — | — | — | — | — | department / platform | `membership.verify`,`membership.verify` permission; `membership_officer`,`department_coordinator`,`super_administrator`,`platform_owner` | `under_review→verified/rejected`, `escalated→verified/rejected`; `V6`,`V7`,`V9`; rejection reason; `SELF_REVIEW_FORBIDDEN`; `VERIFICATION_DECISION_FORBIDDEN`; `reviewer`; `duplicate`; `audit`. |

### 4.4 Membership status, cards, renewals, suspension (PA-05; `memberships`,`membership_types`,`membership_cards`,`membership_history`,`membership_renewals`,`alumni_id_sequence`,`system_settings.membership`; `DEC-01`,`DEC-02`,`DEC-03`)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `membership.view.own` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `membership`,`membership.view.own` | member portal; status, card, terms, history own; `membership.view` separate; `card` own; expired members retain own read; no auto profile fields. |
| `membership.view` | G | G | G | G | G | G | S | — | — | C | — | — | — | G | O | — | own / department / platform | `membership`,`membership.view` | admin listing incl. suspended/expired/rejected; `FR` `membership_fee` state; `scope`; `AU` read-only; can't read profile `private` fields. `membership` history read `AU`. |
| `membership.manage` | G | G | — | G | — | G | S | — | — | — | — | — | — | — | — | — | department / platform | `membership`,`membership.manage`,`membership.create`,`membership.review` no verification separate | `membership` admin ops; history append-only; `membership` corrections audited; can't edit verification status w/o `membership.verify`; can't edit finance; `membership.type.manage`,`membership.card.issue`,`membership.suspend`,`membership.reinstate`,`membership.renew`,`membership.revoke`,`membership.approve`,`membership.record_deceased`,`membership.resign`,`membership.import_verified` separate permissions; verified status only verification. |
| `membership.renew` | G | G | — | — | — | G | — | — | — | — | — | — | — | — | C | — | own / platform | `membership.renew`,`membership_renewed` event no | `expired→active`, `active→superseded`, `membership_renewals`, `previous_membership_id`, `term_start`, term no overlap `MEMBERSHIP_TERM_OVERLAP`; payment when `membership_types.fee > 0` (`membership_fee`; `DEC-01`,`DEC-02`,`DEC-03`); `PaymentSucceeded` `membership_fee` completes pending; `membership` `grace_days` `in_grace`; `membership` `lifetime` `expires_at NULL`; `Idempotency`. `VA` own if allowed. |
| `membership.suspend` | G | G | — | G | — | G | S | — | — | — | — | — | — | — | — | — | department / platform | `membership.suspend`,`membership_suspended` event | `active→suspended`, `suspended→expired`, `suspended→resigned`, `suspended→deceased`; mandatory reason; optional end; `card revoked`; member-only off; `MembershipSuspended`,`membership_suspended`; `membership` preserved; can't self-suspend unless policy; `CM` can't; `disciplinary` `SanctionImposed` event not direct write. |
| `membership.reinstate` | G | G | — | G | — | G | S | — | — | — | — | — | — | — | — | — | department / platform | `membership.reinstate`,`membership_reinstated` event | `suspended→active`; `membership` `term_end` unchanged unless explicit extend recorded; `card revoked` requires `membership.card.issue` replacement; `MembershipReinstated`. |
| `membership.revoke` | G | G | — | — | — | G | — | — | — | — | — | — | — | — | — | — | platform | `membership.revoke`,`membership_revoked_for_fraud` event no; `membership.revoke`,`membership_revoke` | revoke + card revoked; `MembershipRevokedForFraud`; `membership` `rejected`,`resigned`,`suspended` separate; `alumni_id` not reissued; session member permission removed; `audit`. |
| `membership.card.issue` | G | G | — | G | — | G | — | — | — | — | — | — | — | — | C | — | own / platform | `membership_card`,`membership.card.issue`,`membership_card_issued` event | `membership_cards` only `active membership`; statuses `active`,`expired`,`revoked`,`replaced`; regeneration revokes old + new QR token; `QR` random 256-bit stored hashed; verification `membership_card` public shows name, `alumni_id`, type, validity; no contact/evidence; `alumni_id` permanent `PAAN-<issue_year>-<6-digit>` (BR-MEM-012, `DEC-03`); `membership_number` per-term; `card` `reprints same ID`. `VA` downloads own. |
| `membership.type.manage` | G | G | — | — | — | C | — | — | — | — | — | — | — | — | — | — | platform | `membership.type.manage`,`membership_types` | seeded `general`,`life`,`student`,`honorary`; `billing_period`,`fee`,`approval_required`,`expires_at`,`lifetime` `DEC-01`,`DEC-02`; `membership` `fee` via finance `membership_fee`, membership can't write ledger; retired type can't accept new; `RestrictOnDelete`; `ForeignKey`. `MO` `C` if granted. |
| `membership.record_deceased` | G | G | — | G | — | G | — | — | — | — | — | — | — | — | — | — | platform | `membership.record_deceased`,`MemberRecordedDeceased` event no | `active→deceased` terminal; `deceased`; card `revoked`; no further notifications except family contact if recorded; profile restricted per association policy; `recognition` memorial per rules; no new nominations except legacy; `membership` `deceased`. |

### 4.5 Profiles, privacy, directory (PA-06, PA-07; NFR-14; `alumni_profiles`,`profile_employments`,`profile_educations`,`profile_skills`,`profile_links`,`profile_visibility_settings`,`saved_members`,`user_blocks`,`user_consents`,`media_assets`; `DEC-11 (provisional)`)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `profile.view.own` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `profile`,`profile.view.own` | own fields; `alumni_profiles`, children; visibility; `profile_completion_percent`; own `private`; own `deceased`,`suspended` restricted; can't read another member. |
| `profile.view` | G | G | G | G | G | G | G | G | G | G | G | G | C | G | O | C | visibility-projected | `profile`,`profile.view`,`alumni_profiles.public_slug`,`member`,`directory` | always `visibility.Apply(viewer, record)`; `public`,`verified_members`,`connections`,`private`; `PV` explicitly-public + `directory_publication` + `active` + `display_name` etc.; `PV` `auth.GuestAbility`; `VA` + connections; `CM` only moderation snapshot; `community.profile.inspect` for private; `404` hides; `profile` `public_slug` `cms_redirects`. |
| `profile.update.own` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own fields | `profile`,`profile.update.own`,`alumni_profiles`; `profile.view.own` | member-managed; professional + personal; photo validation + `EXIF`; no contact public; `achievements`,`mentorship_availability`,`country`,`city`,`employer`,`title`,`industry`,`skills`,`higher_education`,`social_links`,`professional_links`,`current_organization`,`biography`,`headline`,`profile_photo`,`profile` `cover`; `Employment` `is_current`, history; `Skills`; `Links`; can't self-verify academic. |
| `profile.visibility.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own fields | `profile`,`profile_visibility_settings`,`profile.visibility.manage`,`ProfileVisibilityChanged`,`DirectoryConsentChanged` | per-field `public`,`verified_members`,`connections`,`private`; defaults §privacy; `email_contact`,`phone`,`exact_address` can't be `public`; contact default `private`; `email`,`phone`,`exact address` never directory; owner only raises own exposure, can't lower another's; `directory_publication` separate; cache + search invalidation; `directory_publication` consent. `field_key` closed list. |
| `directory.search` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | viewer-projected | `directory`,`directory.search`,`saved_members`,`directory.saved.manage` | `q`; filters `department_id`,`degree_programme_id`,`academic_cohort_id`,`graduation_year`,`country`,`city`,`industry`,`company`,`job_title`,`skills`,`mentorship_availability`,`batch`,`chapter`,`chapter_id`,`current_company`,`expertise`,`higher_education`,`entrepreneurship`,`country`,`city`,`job`,`professional_skills`; sort; pagination; only requester-visible fields; `private` not searchable/filterable; `directory_publication`,`display_name`,`public_slug`; `PV` output restricted `§3.5`; `RATE` `search`; `FEATURE_DISABLED`. `directory.saved.manage` saved. |
| `directory.saved.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `saved_members`,`directory.saved.manage` | `saved_members`; `active` membership; block removes; saved list private; can't save suspended; `RATE`. |
| `community.profile.inspect` | G | G | — | — | — | — | S | S | — | — | — | — | C | G | — | — | scope | `community.profile.inspect`,`community.profile.inspect`,`identity` no | read `private` fields with audit; `CM` only moderation cases; doesn't read password/MFA/session secrets (never inspectable anyway); doesn't imply `community.profile.correct`, `verification` evidence, `message` contents, `finance`, `election`, `report`; `community.profile.inspect` separate grant; `AU`. |
| `community.profile.correct` | G | G | — | — | — | S | S | — | — | — | — | — | — | — | — | — | scope | `community.profile.correct`,`community.profile.correct`, `member correction request` | admin factual correction + mandatory reason; member notified; audited; can't silently rewrite; member correction request ownership separate `profile.update.own` + request; verification evidence separate; `academic.record.manage` for academic; finance + election corrections separate; `MC` `approvals` `data_correction`. |
| `block.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `user_blocks`,`block`,`block.manage`,`UserBlocked`,`CONNECTION_BLOCKED`,`MESSAGING_BLOCKED` | block/unblock; unilateral immediate; hides both parties content in feed/search/messaging; removes connection; cancels pending; `CONNECTION_BLOCKED`,`MESSAGING_BLOCKED`; blocked party not told; `CM` separate; `RATE`. |

### 4.6 Community: connections, feed, posts (PA-08; `connections`,`posts`,`post_media`,`post_hashtags`,`post_mentions`,`comments`,`reactions`,`hashtags`,`saved_members`,`user_blocks`,`community_groups`,`community_members`,`content_reports`,`BR-COM`)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `connection.request` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `community.connect`,`community.connection_request`,`connection` `pending`,`connections` | `community.connect`; active membership; target `active`; no self; at most one open per ordered pair; reciprocal auto-accept; `CONNECTION_ALREADY_EXISTS`,`CONNECTION_BLOCKED`,`MEMBER_NOT_AVAILABLE`; `RATE` 20/day; re-request `connections.retry_days`; `block`. `connection.request`. |
| `connection.respond` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | recipient | `connection`,`connection.respond`,`ConnectionAccepted`,`ConnectionDeclined` | `pending→accepted/declined`; `responded_at`; idempotent; declined no reason; `CONNECTION_BLOCKED`; `connection.view`,`connection.manage`. |
| `connection.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own / accepted | `connection`,`connection.view`,`connections` | `connections`-visibility fields only for accepted; `block` removes; `connection.manage`; `profile.view`; no private. |
| `connection.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `connection`,`connection.manage`,`ConnectionWithdrawn`,`ConnectionRemoved`,`community.connect` | withdraw pending requester; remove accepted; `unfriend`; `pending→withdrawn`, `accepted→removed` via block; `accepted→expired` scheduler; `CONNECTION_*`. |
| `post.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | visibility + scope | `community`,`post`,`post.view`,`posts`,`PA-01` no | `public`,`members`,`connections`,`group`,`hidden`,`removed`,`archived`,`draft`,`published`,`tombstone`. `public` posts on public site only editorial; `block` excluded; `removed` `tombstone`; `group` `visibility`,`join_policy`. |
| `post.create` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `community.post`,`post`,`post.create`,`posts`,`post_media`,`post_hashtags`,`post_mentions`,`hashtags`,`post_type=share`,`shared_post_id` | active membership; body 1–5,000; media 0–10; one link preview; `public`,`members`,`connections`,`group`; `RATE` 10/hour; `SPAM`; `RATE_LIMITED`; `mentions` ≤10; `hashtags` ≤10; `group` membership checks; `chapter` checks; sharing `shared_post_id`, `share_count`. `post.create`. |
| `post.update` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `post`,`post.update`,`edited_at`,`POST_EDIT_WINDOW_CLOSED` | own; within 15 min; `edited_at`; after disabled; author delete or request moderation removal; can't silently rewrite `content_reports` snapshot; `RATE`. |
| `post.delete` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own / moderation | `post`,`post.delete`,`PostRemoved`,`removed`,`deleted_at`,`retained` | own soft `removed`,`deleted_at`; hides immediately; keeps row + reports; comments + media hidden; `removed` visible moderators + auditors; `community.moderate.decide` separate removal; `MESSAGE` no; can't hard-delete while reported; `share_count`, `reaction_count` semantics. `post.delete`. |
| `comment.create` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `comment`,`comment.create`,`comments`,`parent_comment_id`,`COMMENT_DEPTH_EXCEEDED` | active; one level replies; `parent_comment_id` top-level; flattened? reject `COMMENT_DEPTH_EXCEEDED`; `RATE` 60/hour; `RATE_LIMITED`; `block`; `mentions`; `post` published; `group`. |
| `comment.delete` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own / moderation | `comment`,`comment.delete`,`CommentCreated` no | own delete; `removed` not hard-delete while reported; `deleted_at`; `community.moderate.decide` removes; `audit`. |
| `reaction.create` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `reaction`,`reaction.create`,`reactions`,`reaction_count`,`RATE_LIMITED` | one per user per `post`/`comment`; replaceable; transactional `reaction_count`; `RATE` 200/hour; hidden/blocked rejected; `reaction_type`. |
| `report.create` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `report`,`report.create`,`ContentReportFiled`,`MessageReported`,`content_reports`,`message_reports`,`reportable_type`,`message`,`snapshot`,`excerpt`,`hash`,`reason` | report `post`,`comment`,`profile`,`group`,`message`; reason + free text; no self-report; no duplicate open per reporter; `reportable_type=message` + `message_reports` + mirrored `content_reports`, not double-counted; `RATE`; `DISCIPLINARY` escalation; `report` `snapshot` at report time. `report.create`. `complaint.create` separate governance. |
| `report.view` | G | G | — | — | — | — | S | S | — | — | — | — | G | G | O | — | own / scope | `report`,`report.view`,`content_reports`,`message_reports`,`community.moderate`,`community.moderate.decide` | `open`,`triaged`,`actioned`,`dismissed`,`escalated`; `CM`,`AU`; `DC`,`CC`,`EM` scoped where granted; `report` doesn't reveal `reporter` to `subject`; `BR-GOV-035` `COMPLAINT` `report` separate `complaint`; no `report.view` for members; `report.export`. |
| `report.export` | G | G | — | — | — | — | S | S | — | — | — | — | C | G | — | — | scope | `report`,`report.export`,`report_exports`,`RATE`,`PA-23-004` | audited; `RATE` `exports`; projection can't exceed view scope; no `private`,`confidential`,`message` `snapshot`,`reporter`,`national_id`,`evidence`, `ballot`, `card`, `audit secrets`; personal-data classification; retention; `report` `scope`. |
| `community.moderate` | G | G | — | — | — | — | S | S | — | — | — | — | G | G | — | — | scope | `moderate`,`moderate.posts`? `moderate.posts` canonical API separate, `community.moderate`,`community.moderate.decide` `community.moderation`,`mass` no; `community.report_received` event no | triage; hide; `PostHidden`; no actioning own `SELF_MODERATION_FORBIDDEN`; can't change membership; `community.moderate` `mute`,`suspension`,`group` per policy; `CONFLICT`; `audit`. |
| `community.moderate.decide` | G | G | — | — | — | — | S | S | — | — | — | — | G | G | — | — | scope | `community.moderate`,`moderate.reports` canonical API separate, `moderate.posts`,`PostRestored`,`PostRemoved`,`ContentActionTaken` | `triaged→actioned/dismissed/escalated`, `escalated→actioned/dismissed`, `PostRestored`,`PostRemoved`; `hide`,`remove`,`warn`,`mute` `24h`/`7d`/`30d`, `suspend posting`, `ban from group`, `escalate to disciplinary`, `remove`; reason; `MC`; can't self-moderate; `report` reference `audit`; `restore`. `community.moderate.decide`. |
| `moderate.posts` | G | G | — | — | — | — | S | S | — | — | — | — | G | — | — | — | scope | `community.moderate`,`moderate`,`moderate.posts`,`post` `hidden`,`removed` | openapi `x-permission`; post hide/remove; canonical reconciliation `moderate.posts→community.moderate`; can't edit member content, only moderate; `x-audit`; `PA-08`. |
| `moderate.reports` | G | G | — | — | — | — | S | S | — | — | — | — | G | — | — | — | scope | `community.moderate.decide`,`moderate`,`moderate.reports`,`report` | openapi `x-permission`; report action decisions; `moderate.reports→community.moderate.decide`; `AU` read `report.view`; can't self-action. |
| `community.group.create` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `group`,`community_groups`,`community.group.create`,`group.manage`,`group.view`,`group.join`; `interest`,`professional`,`department`,`batch`,`chapter` | member-created `interest`; admin-created `department`,`batch`,`chapter`; `visibility`,`join_policy`; `group_type`; can't create `chapters`/`departments`; `chapter` `community_group`; `GROUP_JOIN_NOT_ALLOWED`. |
| `group.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | visibility + membership | `community_groups`,`community_members`,`group`,`group.view`,`PA-08` | `public`,`members`,`private`; `private` invisible except members; `group` `archived`; `404`. |
| `group.join` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own | `group`,`group.join`,`chapter.join`,`community_members`,`invitation`; `requested`,`active`,`rejected`,`banned`,`left`,`removed`,`expired` | `open` auto-active; `request` approval; `invite` token; chapter `chapter.join` separate; `max_per_member`; `banned` can't rejoin until revoked; `left` can rejoin; `GROUP_JOIN_NOT_ALLOWED`; leaving removes community group + event eligibility restricted to group members. `group.join`. |
| `group.manage` | G | G | G | G | G | G | S | S | — | — | — | — | C | — | C | — | own / scope | `group`,`group.manage`,`community_members`,`group` `moderator`,`admin`,`remove`,`banned`,`restore`,`chapter` no | `member`,`moderator`,`admin`; only group admins add/remove moderators; `CC`,`DC` per BR-COM-031; `chapter` coordinators + department coordinators; `group` `archive`; `banned` `revoked`; can't create chapter/department; `group` `visibility`,`join_policy`. `VA` `C`. |

### 4.7 Messaging (PA-09; `conversations`,`conversation_members`,`messages`,`message_attachments`,`message_reports`,`user_blocks`,`media_assets`,`system_settings.messaging`,`BR-COM-033..039`)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `message.send` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | participant | `messaging`,`message`,`message.send`,`conversation`,`conversations`,`conversation_members`,`message_attachments`,`RATE` `messaging` | `conversation_members` active `left_at IS NULL`; `status`; direct requires verified + accepted connection / shared `mentorship` match / shared `event` registration / `messaging.require_connection`; `MESSAGING_NOT_PERMITTED`,`MESSAGING_BLOCKED`,`ATTACHMENT_REJECTED`,`RATE_LIMITED`,`BLOCK`; `block` recheck inside transaction; `MESSAGE` `CONVERSATION` `404` not `FORBIDDEN`; body 1–10,000; attachments ≤5 ≤25MB; `MIME` sniffing; reject executables + archives; `group` `removed`/`banned`. `message.send`. `conversation.manage` no invented permission; implement ownership + `message.send`. |
| `message.delete.own` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `message`,`message.delete.own`,`deleted_at`,`edited_at`,`tombstone`,`removed` | own; `deleted_at` tombstone; `edited` within 15 min (`edited_at`) under ownership policy; `remove` moderation separate `community.moderate.decide` `removed_by_moderator` + reason; can't read after `left_at`; `retention`. `message.delete.own`. |
| `messaging` attachment access *(not a separate permission; under `message.send` + ownership + `conversation_members`)* | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | participant | `message_attachments`,`media_asset`,`ATTACHMENT_REJECTED`,`MESSAGING` | current membership re-checked at download; `confidential`; `virus` `quarantined`; attachment `≤25MB`; `retention` `24-month inactivity` `cold-storage`; `deleted participant` anonymises display keeps thread. **No invented permission.** |
| `messaging` moderation `community.moderate`,`community.moderate.decide`,`report.create`,`block.manage` *(cross-ref §4.6)* | G | G | — | — | — | — | S | S | — | — | — | — | G | G | O | — | scope + participant | `MessageReport`,`message_reports`,`content_reports`,`reportable_type=message` | `CM` may not read private messages except `reported` evidence; `AU` `metadata` only unless reported; `BR-COM-040..046`. |

### 4.8 Careers (PA-10; `companies`,`recruiter_profiles`,`job_categories`,`jobs`,`job_applications`,`job_application_events`,`referrals`,`recruitment_campaigns`,`career_resources`,`system_settings.career`; retention `BR-CAR-014`; **`career.*` vs `job.*` conflict §10**)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `company.manage` | G | G | — | — | — | — | — | — | — | — | — | C | — | — | C | — | own / platform | `companies`,`recruiter`,`company`,`company.manage`,`is_alumni_owned` | company profile; `recruiter_profiles` verified separate; `is_alumni_owned` admin verification; `company_display_name`, `confidential_employer`; can't inject `private` profile; `RATE`. `VA` `C` per recruiter verification. `CE`. |
| `job.create` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `career.job.manage`,`job`,`job.create`,`jobs`,`job_categories`,`employment_type`,`work_mode`,`location`,`salary`,`application_deadline`,`internship`,`confidential`,`recruitment_campaigns` | active membership; `draft`; `JOB_PUBLISH_LIMIT` ≤10 published; `application_deadline` future at publication; `salary_min≤salary_max`; `currency`; `salary` optional; can't create `job` already `published` w/o `job.publish`. `RATE` `content`. `career.job.manage`. |
| `job.update` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own / admin | `career.job.manage`,`job`,`job.update`,`job_application_events`,`JOB` `revision` no CMS | poster edit + resubmit; rejected→resubmit; `job` `published→closed` `career.job.manage`; can't hide `job_application` history; `JOB_PUBLISH_LIMIT`; can't change terms invisibly to applicants? policy; `audit`. |
| `job.publish` | G | G | — | — | — | — | — | — | — | — | — | — | C | — | O | — | own / moderation | `career.job.moderate`,`job`,`job.publish`,`job`, `JobSubmittedForReview`,`JobPublished`,`JobRejected`,`CONTENT` no; `career.job.manage` `submit`; `career.application` no; `CM` `C` per grant; `GS` no | `pending_review→published`, `pending_review→rejected`, `draft→published` only per policy; reject `reason`; `JOB_PUBLISH_LIMIT`; `application_deadline`; **canonical conflict `job.publish` (openapi) vs `career.job.moderate` (career.md) §10;** recommend `job.publish` API + `career.job.moderate` alias policy; `MC` actor≠poster; `CM`,`CE`,`SA`,`PO`,`GS`,`AP` per policy. `job.publish`. |
| `job.apply` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own | `career.apply`,`job`,`job.apply`,`job_applications`,`JobApplicationSubmitted`,`resume`,`cover_letter`,`expected_salary`,`consent`,`JOB` `internship`,`student`,`RATE` | `career.apply`; active membership; student `career.student_applications` `system_settings`, `verified academic`, final-year; `consent_to_share` name/email/headline/resume w/ employer + verified recruiters of company; **no other profile field shared**; `JOB` `expired`,`closed`,`application_deadline`; `JOB_ALREADY_APPLIED`; `applicant` can `withdraw`,`accept`,`decline` own; `retention`. `job.apply`. |
| `job.application.review` | G | G | — | — | — | — | — | — | — | — | — | — | — | — | O | — | job poster / recruiter | `career.application.review`,`career.application.decide`,`job`,`job.application.review`,`JobApplication*`,`JobInterview*`,`JobOffer*`,`job_application_events` | job's poster or verified recruiter of its `company`; `status` transitions §4.8; `applicant` `accept`,`decline`,`withdrawn`,`accepted`,`declined`,`rejected` per ownership + `career.application.decide`; `recruiter_profiles` `status=verified`, `company_id`, `job.posted_by`, `job.company_id`; application `not withdrawn`; `rejection_reason`,`reason`,`category`,`note`,`applicant_visible`,`employer_private`,`JOB_OFFER`; `audit`. |
| `career.job.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `job.create`,`job.update`,`career`,`career.job`,`job` `closed`,`career.job.manage`,`career.*`; `Career Administrator` conflict §1 | domain `career.job.manage`; `job.create/update/publish→job.*`; `JOB_PUBLISH_LIMIT`. `RATE`. |
| `career.job.moderate` | G | G | — | — | — | — | — | — | — | — | — | — | C | — | — | — | platform | `job.publish`,`career.job`,`career` `reject`,`CM`,`job` `moderation`; `Career Administrator` no separate role; `job.publish` canonical API conflict; `JobRejected`; `JobPublished` | `career.job.moderate`; `JobSubmittedForReview→published/rejected`; `reason`; `MC` actor≠poster; `audit`. `CM` `C`. |
| `career.apply` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own | `job.apply`,`career`,`career.apply`,`application` `resume`,`cover`,`consent`,`JOB_ALREADY_APPLIED`; `student` `mentee` `event` no | alias `job.apply`. |
| `career.application.review` | G | G | — | — | — | — | — | — | — | — | — | — | — | — | O | — | job / recruiter | `job.application.review`,`career`,`career.application`,`career.application.review`,`application` `review`,`shortlisted`,`interview`,`JOB_ALREADY...` no | `submitted→under_review`, `under_review→shortlisted`, `under_review/shortlisted→interview`, `under_review→rejected`, `shortlisted→rejected`, `offered`? `career.application.decide`; `withdrawn` separate; `reason`. |
| `career.application.decide` | G | G | — | — | — | — | — | — | — | — | — | — | — | — | O | — | job / recruiter | `career`,`career.application`,`career.offer`,`job.application.review`,`JOB_OFFER`,`offered`,`accepted`,`declined`,`rejected`,`withdrawn`,`reason`,`note` | `interview→offered`, `offered→rejected`, `offered→rejected` w/ mandatory reason `offered→rejected` `offered→rejected`, `any pre-offer→rejected`, `applicant` `offered→accepted`,`offered→declined` ownership; `career.offer`; `reason_category`,`note`,`employer_private`; `career` `offer` `accepted`,`declined`. `job.application.review`. |
| `career.recruiter.verify` | G | G | — | — | — | — | — | — | — | — | — | — | — | — | — | — | platform | `recruiter`,`recruiter_profiles`,`recruiter_profiles.status`,`career`,`company`,`career.recruiter.verify`,`company_domain`,`association_confirmation` | `recruiter_profiles.status = verified`; company domain email or documented association confirmation; recruiter access scope `job.company_id`; unverified recruiters see nothing; can't self-verify; `audit`. `career.recruiter.verify`. |
| `career.content.manage` | G | G | — | — | — | — | — | — | — | — | — | — | — | C | — | — | platform | `career`,`career_resources`,`career.content`,`career` `resource`,`CMS` separate; `CE` `C` per grant | `career_resources` `draft`,`published`,`archived`,`members`,`public`; `career.content.manage`; `career_resources` `Career Administrator` conflict; can't publish member-only to public; `audit`. `career.content.manage`. |
| `referral.create` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `referral`,`referrals`,`referral.create`,`refer`,`referred person`,`CONSENT`,`no referral fee`,`RATE`,`retention`,`BR-CAR-017` | refer named person to job; referred person must confirm before details shared; unconfirmed referrals visible only to referrer; no referral fee; `block` checks; `job` `published`; `applicant` `referral`. `referral.create`. |
| `career.offer` *(alias, no separate permission)* | | | | | | | | | | | | | | | | | | `career.application.decide`,`job.application.review`,`applicant`,`job.poster`,`recruiter`,`offered`,`accepted`,`declined` | **Not invented.** Maps to `career.application.decide`. |

### 4.9 Chapters (PA-13; `chapters`,`chapter_memberships`,`chapter_committees`,`chapter_committee_members`,`announcements`,`community_groups`,`events`,`journal_entry_lines`,`system_settings.chapters`,`BR-CHP`,`DEC-…`; **`chapter.manage` bundle conflict §10**)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `chapter.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | public + member scope | `chapter`,`chapter.view`,`chapters`,`chapter_membership`,`PA-13` | list/show; member list requires `chapter.view` + chapter membership or `chapter.manage`; public directory; archived read; `RATE` `public-read`. |
| `chapter.join` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `chapter`,`chapter.join`,`ChapterMembershipJoined`,`ChapterMembershipRequested`,`ChapterMembershipExpired`,`ChapterMembershipLeft`,`ChapterMembershipRemoved`,`ChapterMembershipApproved`,`ChapterMembershipRejected`; `requested`,`active`,`rejected`,`left`,`removed`,`expired`; `invite`; `max_per_member`, `chapters.join_policy`, `chapter` `suspended`, `membership.active`. `community` `group`. | `open` auto-active; `request` `chapter.membership.approve`; `invite`; per-member max; `chapter` `suspended` blocks new; `membership.active`. `chapter.request` separate create chapter. `chapter.join`. |
| `chapter.request` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `chapter`,`chapter.request`,`ChapterRequested`,`pending_approval`,`chapter` `founding`,`ChapterApproval` no | propose chapter; name/slug/type/country/city/rationale/≥3 verified founding members; `chapter.approve`; `pending_approval`; can't bypass `chapter.approve`; `chapter.manage` conflict `openapi chapterStore` uses `chapter.manage`, domain `chapter.request`. |
| `chapter.approve` | G | G | — | — | — | — | — | — | — | — | — | — | — | — | — | — | platform | `chapter`,`chapter.approve`,`ChapterCreated`,`ChapterRejected`,`chapter.leadership`,`chapter` `committee`, `chapter` `community_group`,`pending_approval→archived`,`pending_approval→active`; `reason`. `chapter.manage`. | `pending_approval→active`, `pending_approval→archived` reject; `chapter` created + `community_group` + first committee term; `role_assignments`; `governance-level`. Conflict `chapter.manage`. |
| `chapter.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | C | — | chapter scope | `chapter`,`chapters`,`chapter.manage`,`chapter_view`,`chapter.membership`, `openapi` `chapterStore`,`chapterUpdate`,`chapterMembershipApprove`,`chapter` `create`,`update`,`approve`,`membership` `approve`,`chapter.membership.approve`,`chapter.approve`,`chapter.archive`,`chapter.suspend`,`chapter.reinstate`,`chapter.leadership.manage`. | **Openapi canonical `x-permission` `chapter.manage`.** Chapters domain names discrete permissions. Reconciliation §10: seed discrete permissions; `chapter.manage` can serve as *bundle alias* only if `role_permissions` rows explicitly grant every discrete permission; **never evaluate wildcard `chapter.*`.** `CC`,`PO`,`SA`,`GS`,`AP`,`EM`,`DC`,`FR`,`TR`,`CM`,`CE`,`AU`,`VA`,`PV`,`MO`,`TR` scope checks per discrete permission; `CC` can't touch other chapters. |
| `chapter.membership.approve` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | chapter | `chapter`,`chapter.membership`,`ChapterMembershipApproved`,`ChapterMembershipRejected`,`requested→rejected`,`requested→active`,`requested→expired`,`requested→rejected`,`chapter` `join`; `chapter.manage`. `CC`. | `requested→active`, `requested→rejected`, `rejected`, `expired`, `left`, `removed`; `CC` scope; `max_per_member`; can't approve if chapter `suspended`; `audit`. `chapter.membership.approve`. |
| `chapter.membership.remove` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | chapter / own | `chapter`,`chapter.membership`,`ChapterMembershipRemoved`,`ChapterMembershipLeft`,`left`,`removed`,`merged`,`ChapterMembership` `merged_from_chapter_id`,`merged_into_chapter_id`,`reason`. `CC`. | own `left`; admin `removed` + reason; removes `community_members`, event eligibility restricted to chapter members; past registrations valid; `retention`; can't delete `chapter`; merge repoints + history; `audit`. |
| `chapter.leadership.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | chapter | `chapter`,`chapter.leadership`,`ChapterLeadershipAppointed` event no; `chapter.leadership_appointed`,`chapter.leadership_appointed`,`committee`,`chapter_committee`,`chapter_committee_members`,`role_assignments`,`term`,`starts_on`,`ends_on`,`interim`,`max_term`,`positions`. `CC`. | association appoints `coordinator`,`deputy_coordinator`,`secretary`,`treasurer`,`communications`,`member`; `chapter` `committee`; `role_assignments` chapter-scoped `expires_at=term_end`; max 2 positions/person; can't self-declare; `chapter.treasurer` doesn't itself grant ledger; `finance.report.chapter` read separate; `chapter` `leadership` `renewal`. |
| `chapter.announce` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | chapter | `chapter`,`announcement`,`announcements`,`ChapterAnnouncement`,`chapter` `scope`,`communication`, `cms.announcement.manage`,`announcement.publish`,`announcement.author`,`chapter.announce`,`content` `sanitized`. `CC`. | `announcements.chapter_id`; chapter leadership `chapter.announce`, or association communication `cms.announcement.manage`/`announcement.publish`; `chapter` `suspended` stops; `CONTENT` sanitized; `RATE`; `membership`. `chapter.announce`. |
| `chapter.archive` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | chapter | `chapter`,`chapter.archive`,`ChapterArchived`,`merged`,`merged_into_chapter_id`,`events`,`announcements`,`journal`,`merge`,`merged_from_chapter_id`,`membership` `merged`. `CC`. | `active/suspended→archived`, `pending_approval→archived` via `chapter.approve` reject or `chapter.archive`; rejection; `merged`; can't delete; `ChapterArchived` blocks new chapter-tagged postings; `event` `cancelled`, `membership` `repointed`, `ledger` `chapter` lines preserved; `reason`. `CC`. |
| `chapter.suspend` | G | G | — | G | — | — | — | — | — | — | — | — | — | — | — | — | platform / chapter | `chapter`,`chapter.suspend`,`ChapterSuspended`,`chapter` `suspended`,`events`,`membership`,`announcements`,`reason`. | `active→suspended`; `reason`; stops new membership, events, announcements; roster + history + ledger preserved; `event` `cancelled` + refunds per policy; `chapter` `merged` no; `CC` can't self-suspend; audit. |
| `chapter.reinstate` | G | G | — | G | — | — | — | — | — | — | — | — | — | — | — | — | platform / chapter | `chapter`,`chapter.reinstate`,`ChapterReinstated`,`chapter` `reinstated`,`chapter` `merged`,`archived`. | `suspended→active`; `archived` terminal; `merged` can't reinstate absorbed; `audit`. `CC`. |
Chapter-statement reads for `CC` / chapter treasurer / scope: see `finance.report.chapter` in §4.12; `journal_entry_lines.chapter_id`; no chapter-level posting (BR-CHP-015); `RATE` `exports`; `report.export`.

### 4.10 Events (PA-12; `events`,`event_ticket_types`,`event_registrations`,`event_attendance`,`event_payments`,`event_*`, `BR-EVT`, `DEC-…`; `Idempotency-Key`)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `event.create` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | own / chapter / department | `event`,`event.create`,`events`,`E1`,`event.manage`,`event` `chapter_id`,`department_id`. `CC`. | `draft`; `event` `name`,`time`,`location`,`capacity`,`registration`,`ticket`,`pricing`,`visibility`,`chapter`,`department`,`announcement`,`feedback`,`certificates`,`gallery`,`publish`; `event.publish`. `event` `guest`. `RATE`. |
| `event.update` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own / chapter / department | `event`,`event.update`,`event.manage`,`registration`,`capacity`,`ticket`,`waitlist`,`registration_opens_at`,`registration_closes_at`,`starts_at`,`ends_at`,`pricing`,`cancellation`,`refund`. `CC`. `EM`. | edit; `CAPACITY_EXCEEDED` can't drop below confirmed; `registration window`; `event` `chapter_id`,`department_id`; `event` `audit`. `event.cancel` separate. |
| `event.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | chapter / platform | `event`,`event.manage`,`events.manage`,`E3`,`E4`,`event.registration.manage`,`event` `registration`, `event` `checkin`,`event` `attendance`,`event` `chapter`,`events` `merge`,`CC`. `EM`. `event.manage.global`. | `E3`,`E4`,`E6`? `event.cancel` separate; `registration_open→registration_closed`, `draft`,`published`,`registration`,`completed`,`cancelled`,`archived`,`no_show`,`checked_in`,`pending`,`confirmed`,`waitlisted`,`expired`,`cancelled`, `event` `manual`, `event` `registration` `own`, `event` `checkin`, `event` `registration`; `registration` `close`,`open`; `event` `scope`. `E5`,`E7` system. `E1`,`E2` separate. `E6` `event.cancel`. `event` `override`. `RATE`. |
| `event.publish` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | chapter / platform | `event`,`event.publish`,`E2`,`event`,`event` `scheduled`,`event` `publish`, `CC`,`EM`,`event.manage`. | `draft→published`, `scheduled`; `E2`; `event` `requirements`; `event` `public`,`members`,`chapter`,`department`,`registration`,`capacity`,`ticket`,`pricing`,`image`,`description`,`agenda`,`speaker`,`location`,`online`,`chapter` `threshold`; `CC` `event.publish` thresholds need association `event.publish`; `CONSENT`. `event` `audit`. |
| `event.register` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own | `event`,`event.register`,`ticketing.register`,`event_registration`,`event` `guest`,`event` `waitlist`,`event` `payment`,`event` `capacity`,`event` `registration`, `event.registration_confirmed` event; `event` `consent`,`checkin`,`QR`; `RATE`. `Idempotency-Key`. | member + guest per event policy; `registration_opens_at`,`registration_closes_at`; `event` `capacity`, `ticket_type`, `waitlist`, `payment`, `refund`, `pricing`, `guest`, `checkin`, `certificate`, `CONSENT`, `chapter` `membership`, `block`; `event_registration` `pending`,`confirmed`,`waitlisted`,`expired`,`cancelled`,`checked_in`,`no_show`,`cancelled`,`promoted`; `CAPACITY_EXCEEDED`,`CONSENT_REQUIRED`,`DUPLICATE_RESOURCE`,`CONFLICT`,`BALLOT_ALREADY_CAST` no; `event` `RATE`. `event.register`. `PV` `C`. |
| `event.registration.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own / event scope | `event`,`event_registration`,`event.registration`,`event.registration.view`,`event` `confirmation`,`receipt`,`checkin`,`certificate`,`feedback`,`event` `guest`. `CC`.`EM`. | `VA` own; `event` `organiser`; `CC`,`EM` chapter scope; `event.attendee.export` separate; `event.checkin`,`event.attendance` separate; `RATE`. |
| `event.registration.manage` *(alias-style permission referenced in events; canonical discrete `event` `registration` ops; checked-in openapi uses `event.registration.view`, not `event.registration.manage`; seeded only if contract added; currently matrix lists it because events BR uses `event.registration.manage`)* | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own / event scope | `event`,`event.registration`,`event` `cancel`,`event` `register`,`event` `waitlist`,`event` `refund`,`event` `payment`, `event_registration` `cancelled`,`confirmation`,`waitlist`,`expired`,`no_show`,`checked_in`, `event.registration.manage`. `CC`. `EM`. | own cancel; organiser cancel; `event.refund.override`; `event.refund`; `event` `waitlist promotion`; `event` `no_show` `event.attendance.manage`; `event_registration` `retention`. **Conflict note §10; no invented permission beyond sibling-named `event.registration.manage`.** |
| `event.attendance.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | event scope | `event`,`event_attendance`,`event.attendance`,`event` `no_show`,`event` `checked_in`,`event` `offline`,`event.attendance.view`,`event.attendee.export`,`event.checkin`. `CC`. `EM`. | read; `event` `no_show`, `checked_in`, `scanner`, `offline check-in`, `contradiction`, `event` `guest`, `event` `organiser`, `CC`,`EM`,`AU`. `event.attendee.export`. |
| `event.attendance.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | event scope | `event`,`event_attendance`,`event.attendance`,`event` `no_show`,`event` `correction`,`event` `offline`,`event.attendance.manage`, `event` `checkin`. `CC`. `EM`. | `checked_in→no_show`, `confirmed→no_show`, `no_show→checked_in`? `no_show` contradiction correction; `event` `note`; `offline check-in` reconcile; `event.checkin`; `event` `scanner`; `event` `audit`; `event` `guest`. `CC`,`EM`,`PO`,`SA`,`GS`,`TR`,`FR`,`FA`,`CE`,`CM`,`AU`,`VA`,`PV`,`MO`,`DC`,`AP`. |
| `event.checkin` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | event scope | `event`,`event_checkin`,`event.checkin`,`QR`,`event` `scanner`,`event` `checked_in`,`event` `registration`,`event` `note`,`event` `offline`,`event` `attendance`. `CC`. `EM`. | `confirmed→checked_in`, `checked_in`, `no_show`; QR `event` `credential`; `event` `checkin` `note`; `event` `scanner`; `event` `offline`; `event.attendance.manage`,`event.attendance.view`. |
| `event.certificate.issue` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | event scope | `event`,`event_certificate`,`event.certificate`,`event` `certificate`,`event` `certificate_ready`,`event_certificate_ready` event no; `event` `certificate_issue`; `Idempotency-Key`. `CC`. `EM`. | `event_certificate`; `event` `certificate` `completed`; `event` `feedback`,`attendance`,`certificate` `content`,`template`,`issued`,`revoked`; `retention`; `event` `guest`; `RATE`. |
| `event.attendee.export` | G | G | — | — | — | — | — | S | S | — | — | — | — | G | — | — | event scope | `event`,`event_attendee`,`event` `export`,`event.attendee`,`event.attendee.export`,`event` `contact`,`event` `guest`, `event` `purge`,`event` `retention`,`event` `checkin`. `CC`. `EM`. | attendee contact export; `email`,`phone`,`guest`; `event` `manager` `event.manage.global` no; `RATE` `exports`; `audit`. `event` `guest` contact purge event + 90 days; `event` `private` fields can't leak; `CC`+`EM` chapter scope; `AU`. |
| `event.refund.override` | G | G | — | — | G | — | — | — | S | G | G | — | — | G | — | — | event scope | `event`,`event_refund`,`event.refund`,`event.refund.override`,`event` `policy`,`event` `cancelled`,`event` `payment`, `payment_refunds`, `finance.refund.approve`. `TR`. `FA`. `EM`. | override refund schedule + reason; `BR-EVT-013`,`BR-EVT-014`; full/50%/0 schedule unless override; `event` `cancelled` full-refund policy; `MC` finance separately; `approval chain`; can't bypass `posted` reversal; `event` `payment`; `audit`. |
| `event.cancel` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | event scope | `event`,`event.cancel`,`event_cancelled` event no; `E6`,`event` `reason`,`event` `refunds`,`event` `registration`,`event` `guest`, `event` `payment`,`event` `attendance`. `CC`. `EM`. | `E6`; `event` `reason`; triggers refunds per policy; `event` `registration` `cancelled`; `event` `waitlist`; `event` `certificate` handling; `event` `guest`; `event` `audit`. `event.refund.override`. |
| `event.media.manage` | G | G | G | G | G | G | G | G | G | G | G | G | C | G | — | — | event scope | `event`,`event_media`,`event.media`,`event` `gallery`,`media_album`,`media_album_items`,`media_asset`,`CONSENT`,`event` `photo`, `event` `purge`, `event` `takedown`. `CC`. `EM`. `CM`. `CM`. `VA`. `PV`. | `event` `gallery`; `event` `consent`; `event` `public`; `event` `members`; `event` `photo subject objection`; `event` `takedown`; `event` `purge cache`; `EXIF`; `MEDIA_QUARANTINED`; `event` `retention`. `CM` takedown when reported; `CC`,`EM`. |
| `event.manage.global` *(referenced; not in checked-in `x-permission`; implement `event.manage` + `global` scope or separate seeded permission)* | G | G | G | G | G | G | G | G | G | G | G | G | G | G | G | G | platform | `event`,`events`,`events.manage`,`event.manage.global`,`event` `contact`, `event.attendee.export`. `CC`. `EM`. | contact visibility `event` `phone`/`email` restricted; `event.attendee.export`. **Conflict note §10; no invented permission if not seeded.** `VA` not auto-granted. |
| `events.manage` *(alias `events.md` BR-EVT-018/019; canonical `event.manage`; no separate permission)* | | | | | | | | | | | | | | | | | | `event.manage`. | |
| `ticketing.register` *(docs/10 hint alias; canonical `event.register`.)* | | | | | | | | | | | | | | | | | | `event.register`. | |
| `event.view` *(read alias; canonical `event.registration.view`, `event.manage`, or public read; no invented permission.)* | | | | | | | | | | | | | | | | | | `event.registration.view`. | |

### 4.11 Mentorship (PA-11; `mentor_profiles`,`mentee_profiles`,`mentorship_programmes`,`mentorship_requests`,`mentorship_matches`,`mentorship_sessions`,`session_feedback`,`programme_outcome`,`system_settings.mentorship`,`BR-MEN`, `DEC-…`; **student mentee**)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `mentorship.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own / visibility | `mentor`,`mentorship`,`mentorship.view`,`mentor_profile`,`mentee`,`mentorship_request`,`mentorship_match`,`mentorship_session`,`session`,`meeting`, `profile_visibility`. | `mentorship.view`; approved mentors discovery; own `requests`,`matches`,`sessions`,`feedback`,`goals`,`milestones`,`history`,`programme`; `profile` `mentorship_availability` projection; `matching_criteria` private to `mentorship.match`; `conflict_declared` hidden; `block`. `RATE`. |
| `mentor.profile.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `mentor`,`mentor_profile`,`mentor.profile`,`mentor.profile.manage`,`mentorship` `expertise`,`max_mentees`,`mentorship_type`,`mentorship.mentor.approve`,`profile`,`meeting`. `VA`. | `mentor_profiles`; `mentor registration`; expertise; max mentees; `language`,`timezone`,`availability`,`matching`,`consent`; `mentorship.mentor.approve` separate; `meeting_domains`; can't self-fabricate match history; `mentor` `approved`. |
| `mentorship.request` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own | `mentorship`,`mentorship.request`,`mentorship_request`,`mentorship_request_received` event no; `MentorshipRequestSubmitted`,`matching_criteria`,`goals`,`milestones`,`RATE`,`student`. `VA`. | `mentee` `submitted`; `matching`; `goal`; `programme`; `mentorship.request.review`,`mentorship.match`,`mentorship.respond` separate; can't request blocked/unapproved; can't match self; `max_active_matches`,`max_mentees`; `student` `verified academic`. |
| `mentorship.respond` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | mentor / participant | `mentorship`,`mentorship.respond`,`MentorshipRequestApproved`,`MentorshipRequestRejected`,`mentorship_request`,`mentor`,`respond`,`approved`,`rejected`,`reason`. `VA`. | respond own mentorship request (`accept`/`decline`-style where contract); `mentorship.request.review`,`mentorship.match`,`mentorship.mentor.approve` separate; can't respond others'; can't match self; `CONFLICT`. |
| `mentorship.schedule` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | participant | `mentorship`,`mentorship.schedule`,`MentorshipSessionScheduled`,`mentorship.session`,`meeting`,`session`,`meeting_domains`,`scheduling`,`RATE`. `VA`. | `mentorship.schedule`,`mentorship.session.manage`; `scheduled`,`held`,`no_show`,`cancelled`,`completed`,`reschedule`,`meeting_link`,`meeting_domains` allow-list; `goals`,`milestones`; can't read others' sessions; `retention`. |
| `mentorship.feedback` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | participant | `mentorship`,`mentorship.feedback`,`session_feedback`,`feedback`,`ProgrammeOutcome`,`milestones`,`retention`. `VA`. | session feedback; can't feedback on others'; `Mentorship` `history`; `programme` `outcomes`; no scores exposed to others `BR-REC-016` no; `retention`. |
| `mentorship.mentor.approve` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | platform | `mentor`,`mentorship`,`mentorship.mentor`,`MentorshipMatch` no, `approved`,`review`,`RATE`,`conflict`. | `MentorshipMatch` no; mentor approval; `BR-MEN-001` ≥2 years; `mentorship` `conflict`; `mentorship.match` can't match unapproved; can't self-approve; `audit`. |
| `mentorship.match` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | platform | `mentorship`,`mentorship.match`,`matching`,`MentorshipMatchCreated`,`MentorshipMatchPaused`,`MentorshipMatchResumed`,`MentorshipMatchCompleted`,`MentorshipMatchTerminated`,`matching_record`,`match_criteria`,`conflict_declared`,`max_active`,`max_mentees`. | `submitted→under_review→approved→matched`, `active→paused`, `paused→active`, `active/paused→completed`, `active/paused→terminated`, `matching`; suggestions advisory human confirm; `match_criteria` recorded; `language`,`timezone`,`availability`,`expertise`,`industry`,`goal`,`programme`; can't match self; can't match unapproved; `max_active_matches`. |
| `mentorship.request.review` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | platform | `mentorship`,`mentorship.request`,`MentorshipRequestReviewStarted`,`MentorshipRequestApproved`,`MentorshipRequestRejected`,`MentorshipMatchCreated`,`reason`,`approved`,`rejected`. | `submitted→under_review`, `under_review→approved/rejected`, `approved→matched`, `reason`; `MC`; can't approve own mentee request; `audit`. |
| `mentorship.programme.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | — | — | platform | `mentorship`,`mentorship_programme`,`mentorship_programmes`,`MentorshipProgramme*`,`programme`,`matching`,`student_intake`,`retention`. | `mentorship_programmes`; `draft`,`matching`,`active`,`completed`,`cancelled`; `matching`; `student_intake`,`max_active`,`meeting_domains`; `programme` `outcomes`; `cancelled`; `audit`. `DEC`. |
| `mentorship.session.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | participant | `mentorship`,`mentorship_session`,`mentorship.session`,`MentorshipSession*`,`session`,`meeting`,`checkin`,`feedback`. `CC`. `EM`. | `scheduled→held→completed`, `scheduled→no_show`, `scheduled→cancelled`, `cancelled`, `reschedule`; `goals`,`milestones`,`meeting`; `session` `duration`,`location`,`online`,`meeting_link`; `participant-scoped` + admin; `manager/system`. `retention`. |

### 4.12 Finance — ledger (PA-14; `chart_of_accounts`,`financial_funds`,`fiscal_periods`,`budgets`,`budget_lines`,`journal_entries`,`journal_entry_lines`,`financial_transactions`,`expenses`,`approvals`,`approval_policies`,`reconciliations`,`reconciliation_items`,`payment_*`,`exchange_rates`,`report_exports`; `numeric.Decimal`; BDT; **INV-01..INV-10**; `DEC-07`,`DEC-08`; `MAKER_CHECKER`; `finance.posting_frozen`; **`finance.post`,`finance.approve`,`finance.transaction.*`,`finance.journal.*`,`finance.expense.*`,`finance.refund.*` conflict §10**)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `finance.account.view` | G | G | — | — | G | — | S | S | — | G | G | — | — | G | — | — | department / chapter / fund / platform | `finance`,`chart_of_accounts`,`finance.account`,`finance_account`, `finance.account.view`. | read; `inactive`,`posted`,`retired`; codes unique immutable; `AU`; no mutation. |
| `finance.account.manage` | G | G | — | — | G | — | — | — | — | — | — | — | — | — | — | — | platform | `finance`,`finance.account`,`finance_account`,`chart`,`finance.account.manage`,`BR-FIN-001`. `TR`. | create/deactivate; `account_code`,`account_type`,`normal_balance`,`name`,`description`,`is_active`,`fund`; type + balance + code locked after `posted`; `audit`. |
| `finance.fund.view` | G | G | — | — | G | — | S | S | — | G | G | — | — | G | — | — | fund / chapter / department / platform | `finance`,`financial_funds`,`fund`,`finance.fund`,`finance_fund`,`finance.fund.view`, `fund_type`,`restricted`,`unrestricted`,`endowment`. | read; `restriction_notes`; `donor_user_id`,`restriction_expires_on` protected; `donation` `fund`; no secrets. |
| `finance.fund.manage` | G | G | — | — | G | — | — | — | — | — | — | — | — | — | — | — | platform | `finance`,`financial_funds`,`fund`,`finance.fund`,`finance_fund`,`finance.fund.manage`,`finance.fund.transfer`. `TR`. | `fund_type`; `restriction_notes`; `donor_user_id`; `restriction_expires_on`; `fund` `overdrawn`,`restricted`,`release`,`transfer`,`balance`; `scholarship` restricted funds; `audit`. `finance.fund.transfer` separate. |
| `finance.fund.transfer` | G | G | — | — | G | — | — | — | — | G | G | — | — | G | — | — | fund | `finance`,`financial_funds`,`fund`,`finance.fund`,`finance_fund`,`finance.fund.transfer`. `TR`. | balanced; `purpose`; `approval`; `MC`; `restricted` balance; `unrestricted`; `endowment`; can't overdraw; `fund` `release`; `fund` `scholarship`; `audit`. `BR-FIN-004`. |
| `finance.budget.view` | G | G | C | — | G | — | S | S | — | G | G | — | — | G | — | — | department / chapter / fund / platform | `finance`,`budgets`,`budget_lines`,`budget`,`finance.budget`,`finance_budget`,`finance.budget.view`,`actual`,`overrun`. | read; `draft`,`submitted`,`approved`,`rejected`,`closed`; `actual_amount` cache; `budget` `tolerance`; `RATE`. |
| `finance.budget.manage` | G | G | — | — | G | — | S | S | — | G | — | — | — | — | — | — | department / chapter / fund / platform | `finance`,`budgets`,`budget`,`finance.budget`,`finance_budget`,`finance.budget.manage`, `submitted`. `FR`. `DC`. `CC`. | `draft`,`submitted`,`rejected→draft`; lines; `department`,`chapter`,`fund`; `BUDGET_NEGATIVE`; `BUDGET_OVERRUN`; can't self-approve `finance.budget.approve`; `MC`. `CC` `DC` scope can't exceed; can't post entries. `audit`. |
| `finance.budget.approve` | G | G | C | — | G | — | S | S | — | C | G | — | — | G | — | — | department / chapter / fund / platform | `finance`,`budgets`,`budget`,`finance.budget`,`finance_budget`,`finance.budget.approve`,`BR-FIN-009`. `FA`. `AP`. | `submitted→approved`, `submitted→rejected`, `rejected`; approver ≠ creator; `MC`; `approval_policies` `finance.budget.override` `BUDGET_OVERRUN`; `scope`; `audit`. |
| `finance.budget.override` | G | G | — | — | G | — | — | — | — | — | G | — | — | — | — | — | platform / scope | `finance`,`budget`,`finance.budget`,`finance.budget.override`,`overrun`,`BR-FIN-010`. `TR`. `FA`. | `budget_overrun`; expense approval; `tolerance` default 10%; `reason`; `MC`; can't bypass `restricted`,`PERIOD`, `approval`. |
| `finance.transaction.create` | G | G | C | G | G | G | S | S | C | G | — | — | — | — | O | — | own / scope | `finance`,`financial_transactions`,`finance.transaction`,`finance_transaction`,`F1`,`income`,`expense`,`transfer`,`donation`,`event_income`,`membership_fee`,`refund`,`adjustment`,`scholarship_award`,`source_type`,`purpose`,`idempotency`. | originator `created_by`; `draft`; `finance.post` alias baseline; `finance.journal.create`,`finance.expense.create`,`finance.transaction.create`; `finance.transaction.submit` separate; `MC`; can't prepare + approve own; `amount`,`currency`,`exchange_rate`,`base_amount`,`counterparty`,`description`,`fund`,`department`,`chapter`,`fiscal_period`,`journal_entry`,`approvals`,`audit`. `finance.transaction.create`. |
| `finance.transaction.submit` | G | G | G | G | G | G | S | S | C | G | — | — | — | — | O | — | own / scope | `finance`,`F2`,`financial_transactions`,`finance.transaction`,`submitted`,`pending_review`. `CC`. `EM`. | `draft→pending_review`; `ownership + finance.transaction.submit`; `creator`; `MC`; `audit`. `finance.transaction.create`. `RATE`. |
| `finance.transaction.review` | G | G | — | — | G | — | S | S | — | G | — | — | — | G | — | — | scope | `finance`,`F3`,`F4`,`F7`,`financial_transactions`,`finance.transaction`,`review`,`reviewer`,`approvals`, `pending_review`,`pending_approval`. | `pending_review→pending_approval`, `pending_review→draft`, `pending_review→rejected`, `pending_approval→rejected`, `F3`,`F4`,`F7`; `reason`; `MC`; can't review own; can't approve `finance.transaction.approve`; `FR`. `scope`. `AU`. `audit`. |
| `finance.transaction.approve` | G | G | MC | — | MC | — | S | S | — | MC | MC | — | — | G | — | — | scope + amount policy | `finance`,`financial_transactions`,`approvals`,`approval_policies`,`F5`,`F6`,`F7`,`finance.approve`,`MAKER_CHECKER_VIOLATION`,`APPROVAL_LEVEL_OUT_OF_ORDER`. `FA`. `TR`. `AP`. `FR`. | `F5`,`F6`,`F7`; `pending_approval→pending_approval`,`approved`,`rejected`, `rejected`, `draft` `F4` no; `approvals`; `approval_policies` `DEC-07`; `actor != created_by`, `actor` not in reviewer set; `actor != prepared_by`; `reviewed`,`adjusted`; `expired` can't; `approval_level` `n`; `role per level`; `multi-level`; `scope`. `finance.transaction.approve`. |
| `finance.journal.view` | G | G | — | — | G | — | S | S | — | G | G | — | — | G | — | — | scope | `finance`,`journal_entries`,`journal_entry_lines`,`journal`,`finance.journal`,`finance_journal`,`finance.journal.view`,`trial_balance`. | read; `posted`,`reversed`,`approved`,`draft`,`pending_approval`,`rejected`; immutable `posted`; `AU`; `no secrets`; donor `DEC-06`,`BR-FIN-057` `audit.view`. `RATE`. |
| `finance.journal.create` | G | G | C | G | G | G | S | S | C | G | — | — | — | — | O | — | own / scope | `finance`,`journal_entries`,`journal_entry_lines`,`journal`,`finance.journal`,`finance_journal`,`finance.journal.create`,`UNBALANCED_ENTRY`,`LEDGER_UNBALANCED`,`PERIOD_CLOSED`. | manual `draft`; ≥2 `lines`; `debit=credit`; `source_type`,`source_id`,`fiscal_period`; `MC`; `audit`. `finance.transaction.create`. `F1`. `RATE`. |
| `finance.journal.approve` | G | G | MC | — | MC | — | S | S | — | MC | MC | — | — | G | — | — | scope + amount policy | `finance`,`journal_entries`,`approvals`,`approval_policies`,`finance.journal`,`finance_journal`,`finance.journal.approve`,`MAKER_CHECKER`. `FA`. `TR`. `AP`. `FR`. | `draft→pending_approval→approved→posted`? `approved→posted`; `draft→posted` system rule separate; `approved`, `rejected`, `rejected→draft`; `MC`; `approval chain`; `finance.transaction.approve`. `F5`,`F6`. `posted` immutable. |
| `finance.journal.reverse` | G | G | — | — | G | G | — | — | — | G | G | — | — | G | — | — | scope | `finance`,`journal_entries`,`journal`,`finance.journal`,`finance_journal`,`finance.journal.reverse`,`finance.transaction.reverse`, `reversing_entry_id`,`reversal_of_entry_id`,`reversal`. `FA`. `TR`. `AP`. | `posted→reversed`; `reversal`; `reason`; `approval chain`; `MC`; `posted` original unchanged; `reversal-of-reversal` forbidden; `REVERSAL_OF_REVERSAL_FORBIDDEN`,`POSTED_ENTRY_IMMUTABLE`; can't edit; correction `reversal` + correcting; `audit`. `BR-FIN-022`. `F9`. |
| `finance.transaction.reverse` | G | G | — | — | G | G | — | — | — | G | G | — | — | G | — | — | scope | `finance`,`financial_transactions`,`finance.transaction`,`F9`,`reversal`,`approval`,`reason`. `TR`. `FA`. `AP`. | domain name; canonical API `finance.journal.reverse`. `BR-FIN-022`. |
| `finance.refund.approve` | G | G | MC | — | MC | — | — | — | — | G | G | — | — | G | — | — | amount policy | `finance`,`payment_refunds`,`payments`,`finance.refund`,`finance_refund`,`finance.refund.approve`,`donation.refund`,`event.refund.override`,`BR-FIN-033`,`BR-FIN-034`. `FA`. `TR`. `AP`. `FR`. `CM`. no. | refund; `reason`; `amount ≤ captured - prior`; `REFUND_EXCEEDS_CAPTURED`; `approval chain`; `partial` `treasurer`; `donation` `partial`; `event` separate `event.refund.override`; `MC`; `reversal`+correcting; `PaymentRefunded`,`PaymentPartiallyRefunded`,`DonationRefunded`,`PaymentRefunded`, `receipt` `voided`; `audit`. |
| `finance.expense.view` | G | G | — | — | G | — | S | S | — | G | G | — | — | G | — | — | scope | `finance`,`expenses`,`expense`,`financial_transactions`,`finance.expense`,`finance_expense`,`finance.expense.view`. | read; no member; `AU`; `FR`,`TR`,`FA`. `scope`. |
| `finance.expense.create` | G | G | C | G | G | G | S | S | C | G | — | — | — | — | O | — | own / scope | `finance`,`expenses`,`expense`,`financial_transactions`,`finance.expense`,`finance_expense`,`finance.expense.create`, `source_type`. `CC`. `EM`. | `F1` expense; `draft`; `purpose`; `counterparty`; `amount`; `fund`,`chapter`,`department`; `MC`; `finance.transaction.create`. `audit`. `RATE`. |
| `finance.expense.approve` | G | G | MC | — | MC | — | S | S | — | MC | MC | — | — | G | — | — | scope + amount policy | `finance`,`expenses`,`expense`,`approvals`,`approval_policies`,`finance.expense`,`finance_expense`,`finance.expense.approve`, `finance.transaction.approve`. `FA`. `TR`. `AP`. `FR`. | expense approval; `MC`; `approval_policies`; `finance.budget.override` `BUDGET_OVERRUN`; can't approve own; `reason`; `audit`. |
| `finance.expense.pay` | G | G | — | — | G | — | — | — | — | — | G | — | — | — | — | — | platform / scope | `finance`,`expenses`,`expense`,`financial_transactions`,`finance.expense`,`finance_expense`,`finance.expense.pay`, `disbursement`. `TR`. `FA`. | payment release; `approved`,`posted`; `MC`; `approval chain`; can't pay own expense unless separation permits + policy; `audit`. `RATE`. |
| `finance.reconciliation.view` | G | G | — | — | G | — | S | S | — | G | G | — | — | G | — | — | scope | `finance`,`reconciliations`,`reconciliation_items`,`reconciliation`,`finance.reconciliation`,`finance_reconciliation`,`finance.reconciliation.view`. | `open`,`in_progress`,`balanced`,`discrepancy`,`closed`; `provider`; `reconciliation_items` reasons; `AU`. `FR`. `TR`. no secrets. |
| `finance.reconciliation.manage` | G | G | — | — | G | — | S | S | — | G | G | — | — | — | — | — | scope | `finance`,`reconciliations`,`reconciliation_items`,`reconciliation`,`finance.reconciliation`,`finance_reconciliation`,`finance.reconciliation.manage`. `FR`. `TR`. | `open→in_progress`, `discrepancy→in_progress`, `balanced→closed`, `in_progress→balanced`, `in_progress→discrepancy`, `reconciliation_items`, `fee`,`FX`,`clearing`,`provider` `FetchSettlement`,`audit`. can't close `RECONCILIATION_INCOMPLETE`. |
| `finance.reconciliation.approve` | G | G | — | — | G | — | — | — | — | G | G | — | — | G | — | — | platform / scope | `finance`,`reconciliations`,`reconciliation`,`finance.reconciliation`,`finance_reconciliation`,`finance.reconciliation.approve`. `FA`. `TR`. `FR`. | `balanced→closed`, `discrepancy`, `approval`, `MC`; `period.closing` `reconciliation`; `audit`. |
| `finance.period.override` *(referenced finance BR-FIN-006; not in checked-in `x-permission`; seeded if implemented.)* | G | G | — | — | G | — | — | — | — | — | C | — | — | — | — | — | platform | `finance`,`fiscal_periods`,`period`,`finance.period`,`finance_period`,`finance.period.override`, `closing`. `FA`. `TR`. | `fiscal_periods.status=closing`; flagged; `closed/locked` refused; `reason`; `audit`. `FA`. `TR`. |
| `finance.period.reopen` | G | G | MC | — | MC | — | — | — | — | — | G | — | — | G | — | — | platform | `finance`,`fiscal_periods`,`period`,`finance.period`,`finance_period`,`finance.period.reopen`, `closed`,`locked`. `AP`. `FA`. `TR`. | `closed→open`; `locked` never reopened; `reason`; **two approvers**; `MC`; can't reopen `closed` period if overlap; `audit`. `BR-FIN-007`. |
| `finance.report.view` | G | G | G | — | G | — | S | S | C | G | G | — | C | G | — | — | scope | `finance`,`reports`,`report`,`finance.report`,`finance_report`,`finance.report.view`,`report.view`,`finance.report.chapter`,`finance.report.posting`,`audit`. `AU`. `FR`. `TR`. `CC`. `DC`. `EM`. | `trial_balance`,`income_expenditure`,`balance`,`fund`,`budget_vs_actual`,`donation`,`event_profitability`,`chapter`,`pledge_aging`,`reconciliation`,`custom`,`scholarship`,`report_exports`; `posted` only; `scope`; `RATE`; donor identity `DEC-06`,`BR-FIN-057`. `report.export`. |
| `finance.report.chapter` | G | G | C | C | G | — | S | S | — | G | G | — | — | G | — | — | chapter | `finance`,`chapter`,`finance.report`,`finance_report`,`finance.report.chapter`,`BR-CHP-015`. `CC`. `TR`. `FR`. `FA`. `AU`. `AP`. `GS`. `DC`. `EM`. | chapter statement read; `journal_entry_lines.chapter_id`; `CC`,`EM`,`DC`,`FR`,`FA`,`AP`,`GS`,`TR`,`PO`,`SA`,`AU` read per grant; `CC` can't post/approve/edit entries (BR-CHP-015); `RATE` `exports`; `report.export`. |
| `finance.post` *(baseline alias)* | | | | | | | | | | | | | | | | | | `finance.transaction.create`,`finance.journal.create`,`finance.transaction.submit`,`finance.journal.posting`. `finance.approve`. | Baseline §4.2 names `finance.post`; canonical `finance.transaction.create` + `finance.journal.create`. **No invented `finance.post` if not seeded.** `maker-checker`. |
| `finance.approve` *(baseline alias)* | | | | | | | | | | | | | | | | | | `finance.transaction.approve`,`finance.journal.approve`,`finance.expense.approve`,`finance.refund.approve`. `MC`. | Baseline §4.2 names `finance.approve`; canonical per-resource permissions. `maker-checker`. Not automatically all. |

### 4.13 Donations, receipts, campaigns, pledges, fundraising (PA-15, PA-16; `donations`,`donation_campaigns`,`donation_receipts`,`pledges`,`pledge_installments`,`fundraising_goals`,`payment_*`,`reconciliations`,`financial_funds`,`DEC-01`,`DEC-06`,`DEC-07`,`DEC-08`,`DEC-12`; `BR-FIN-041..050`)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `donation.view` | G | G | G | — | G | — | S | S | — | G | G | — | — | G | O | — | own / scope | `donation`,`donations`,`donation_receipt`,`receipt`,`donation.view`,`DonationReceived`,`campaign`,`fund`. `VA`. | list `own`, or all with permission; `paid`,`pending`,`confirmed`,`failed`,`refunded`,`partially_refunded`,`cancelled`,`failed`; `receipt` read; `is_anonymous` `DEC-06`; `is_anonymous` hides name in public + reports + receipts `Anonymous donor`, but **ledger + auditor + true donor retained for compliance**; `donor_user_id` tombstone; `receipt` `verification code`; `receipt` `private` + `signed` `download`; `RATE`. |
| `donation.campaign.manage` | G | G | — | — | G | — | S | S | — | — | — | — | — | — | — | — | scope | `donation`,`campaign`,`donation_campaign`,`donation_campaigns`,`fundraising_goals`,`donation.campaign`,`donation.campaign.manage`, `goal`,`window`,`fund`,`restricted`,`campaign.raised_amount`. `CC`. `TR`. `FR`. `EM`. | `draft`,`pending_approval`,`active`,`paused`,`completed`,`cancelled`; `raised_amount` cache not manual; `goal`,window; `fund`; `is_anonymous`,`DEC-06`; `campaign` `donation`; `fundraising`; `audit`. `RATE`. `CC` `chapter` `fundraising.manage`. `CMS` no. |
| `donation.refund` | G | G | MC | — | MC | — | — | — | — | G | G | — | — | G | — | — | amount policy | `donation`,`donations`,`payment_refunds`,`donation.refund`,`DonationRefunded`,`PaymentRefunded`,`PaymentPartiallyRefunded`,`finance.refund.approve`,`reason`,`amount`,`approval`. `FA`. `TR`. `AP`. `FR`. | `payment_refunds`; `amount ≤ captured - prior`; `REFUND_EXCEEDS_CAPTURED`; `reason`; `approval chain`; `campaign.raised_amount`,`fund` balance; `receipt` `voided`; `MC`; `partial` `treasurer`; can't self-approve; `audit`. |
| `pledge.view` | G | G | G | — | G | — | S | S | — | G | G | — | — | G | O | — | scope | `pledge`,`pledges`,`pledge_installments`,`pledge.view`,`fulfilled_amount`,`pledge_aging`,`donor`. `VA`. | `pledged`,`active`,`fulfilled`,`defaulted`,`cancelled`,`scheduled`,`paid`,`overdue`,`waived`,`overdue`; `donor` own; `is_anonymous`,`DEC-06`; `reminder`; `retention`. |
| `pledge.create` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own | `pledge`,`pledges`,`pledge_installments`,`pledge.create`,`pledged_amount`,`installment_count`,`frequency`,`campaign`,`donor`,`anonymous`,`DEC-06`,`CONSENT`,`RATE`. `VA`. `PV`. | `draft→active`, `installments`; `donor` member/guest per policy; `frequency`,`installment_count`,`due_dates`; `campaign`; `amount`; can't set `fulfilled_amount`; `is_anonymous`,`DEC-06`; `retention`. `RATE`. `payments`. `pledge.create`. |
| `pledge.update` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own / admin | `pledge`,`pledges`,`pledge.update`,`cancel`,`resume`,`defaulted→active`,`fulfilled`,`overpayment`,`note`,`reason`. `VA`. | `pledge` `resume`,`cancel`,`defaulted→active`,`pledge` `fulfilled`, `scheduled→paid`,`overdue→paid`,`waived`,`overdue→paid`,`waived`,`overdue`; can't reverse `fulfilled` without `reversal`+correction; can't set `fulfilled_amount`; `audit`. `RATE`. |
| `pledge.fulfil` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own | `pledge`,`pledge_installments`,`pledge.fulfil`,`donations`,`pledge_installment_id`,`overpayment`,`payment`,`receipt`,`Idempotency-Key`,`RATE`. `VA`. | `scheduled→paid`, `overdue→paid`, `waived`, `pledge_installments`, `donations` linked `pledge_installment_id`; `pledge` `fulfilled`; `overpayment`,`note`; can't double-pay `DUPLICATE_PAYMENT_EVENT`,`IDEMPOTENCY_KEY_REUSED`; `payment` `confirmation` separate `payment_webhook_events`. `pledge.fulfil`. |
| `fundraising.manage` | G | G | C | — | G | — | — | S | — | G | — | — | — | — | — | — | platform / chapter | `fundraising`,`fundraising_goals`,`donation_campaigns`,`pledges`,`fundraising.manage`,`campaign`,`pledge`,`reconciliation`. `CC`. `AP`. `FR`. `TR`. `GS`. | `fundraising`; `PA-16`; `DEC-06`,`DEC-07`,`DEC-08`; `CC` `chapter` `fundraising` read/campaigns per policy; can't post/approve ledger; `finance.reconciliation.*`,`finance.report.view`,`finance.report.chapter`. `RATE`. `audit`. |

### 4.14 Scholarships (PA-17; `scholarship_programmes`,`scholarship_applications`,`financial_funds`,`journal_entries`,`journal_entry_lines`,`approvals`,`approval_policies`,`BR-FIN-051..054`,`retention`; canonical discrete permissions; **shorthand conflicts §10**)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `scholarship.manage` | G | G | C | G | G | — | — | — | — | G | — | — | — | — | — | — | platform | `scholarship`,`scholarship_programme`,`scholarship_programmes`,`scholarship`,`programme`,`fund`,`restricted`. `AP`. | `scholarship_programmes`; `draft→open→closed→awarding→completed→cancelled`; restricted `fund` exactly one; `award_amount`,`slot_count`,`eligibility`,`application_window`,`criteria`,`applicant`, `retention`. `scholarship.review`,`scholarship.award`,`scholarship.disburse` separate; can't self-award; `audit`. `RATE`. `scholarship`. |
| `scholarship.apply` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own | `scholarship`,`scholarship_application`,`scholarship_applications`,`scholarship.apply`,`application`,`eligibility`,`applicant`,`resume`,`evidence`,`CONSENT`,`RATE`. | `application`; active member; `eligibility`; `applicant` can't nominate relative; `application_window`; `applicant` `own`; can't review own; `retention`; `SCHOLARSHIP` `student`. `scholarship.apply`. |
| `scholarship.review` | G | G | C | C | C | — | — | — | — | C | C | — | — | — | C | — | panel | `scholarship`,`scholarship_application`,`scholarship_applications`,`scholarship.review`,`review`,`scholarship` `committee`,`scholarship.award`,`retention`. `VA`. | scholarship committee scoring; `applicant` can't; `applicant's declared relative` can't; `nomination_reviews` no; `conflict`,`recusal`; `MC`; can't review own; `applicant` own `scholarship.application.view`; panel minimum; `AU` read not review; `retention`. `scholarship.review`. |
| `scholarship.award` | G | G | MC | — | MC | — | — | — | — | MC | MC | — | — | — | — | — | platform | `scholarship`,`scholarship_application`,`scholarship_applications`,`scholarship.award`,`5030`,`restricted`,`approval`. `AP`. `FR`. `FA`. `TR`. `panel`. `VA`. no. | `programme` `awarding`, `applicant` `selected`, `scholarship_award`, `restricted_fund`, `restricted_fund_insufficient`, `reason`, `approval chain`, `MC`, `ScholarshipAwarded`,`ScholarshipApplicationDecided`, `applicant` can't decide, `applicant's declared relative` can't, can't exceed available; `audit`. `scholarship.award`. |
| `scholarship.disburse` | G | G | — | — | G | — | — | — | — | C | G | — | — | — | — | — | platform | `scholarship`,`scholarship`,`scholarship.disburse`,`disbursement`,`approval`,`restricted`,`fund`, `scholarship.award`. `FA`. `FR`. `TR`. | `approval chain`; `restricted_fund`; `release`; `MC`; `audit`. `scholarship.award` separate; `applicant` `notified`. `RATE`. `scholarship.disburse`. |
| `scholarship.application.view` | G | G | C | C | G | — | — | — | — | G | G | — | — | G | O | — | own / panel | `scholarship`,`scholarship_application`,`scholarship_applications`,`scholarship.application.view`,`scholarship.application`,`applicant`,`panel`,`retention`. `VA`. | `applicant` own; `panel`; `resume`,`evidence`,`confidential`,`score`,`scoring`,`retention`. can't see `score` unless `scholarship.review` + policy; `scholarship.award.view`. `AP`,`GS`,`CC`,`DC`,`EM`,`CM`,`CE`,`TR`,`FR`,`FA`,`PO`,`SA`,`AU`,`MO`,`VA`,`PV`. `scholarship.application.view`. |
| `scholarship.award.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own / policy | `scholarship`,`scholarship`,`scholarship.award.view`,`scholarship.award`,`scholarship_award`, `announced`,`retention`. `VA`. | `applicant` own; `ScholarshipAwarded`; `transparency`,`finance.report.view`. `nomination` no. `AU`. `PV`. `scholarship.award.view`. |

### 4.15 Recognition (PA-18; `alumni_achievements`,`achievement_categories`,`awards`,`award_cycles`,`award_nominations`,`nomination_reviews`,`success_stories`,`featured_profiles`,`media_asset`,`cms_article`,`CONSENT`,`BR-REC`,`retention`; **`nomination.*` recognition vs election conflict §10**)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `achievement.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | C | own / visibility | `achievement`,`alumni_achievements`,`achievement`,`achievement.view`,`approved`,`profile`,`story`. `VA`. | `approved` + `achievements` profile `visibility` `verified_members`,`public`,`connections`,`private`; `success_stories` separate `cms`; `deceased` memorial; `retention`. `RATE`. |
| `achievement.submit` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `achievement`,`alumni_achievements`,`achievement`,`achievement.submit`,`recognition.achievement.manage`,`evidence`,`source`,`admin`,`member`,`dispute`,`RATE`,`CONSENT`,`retention`. `VA`. | member own; `submitted`; evidence `URL`, `document`, `verifier_note`; `ACHIEVEMENT_EVIDENCE_REQUIRED`; admin `source=admin` + member notified + `dispute`; `recognition.achievement.manage`; can't submit for another w/o `recognition.achievement.manage`. `achievement.submit`. |
| `achievement.approve` | G | G | — | — | — | — | — | — | — | — | — | C | C | G | — | — | platform | `achievement`,`alumni_achievements`,`achievement`,`recognition.achievement.review`,`reviewer`, `ACHIEVEMENT_EVIDENCE_REQUIRED`,`SELF_REVIEW_FORBIDDEN`. `CE`. `CM`. `AU`. | `under_review→approved`, `under_review→rejected`; `submitted→under_review`; reviewer `submitted→under_review`, `under_review→approved/rejected`; can't approve own; `reason`; `audit`. `CE`. `CM`. Conflict §10. Openapi `achievement.approve`; canonical review `recognition.achievement.review`. Conflict §10. |
| `recognition.achievement.manage` | G | G | — | — | — | — | — | — | — | — | — | C | C | — | O | — | own / platform | `recognition`,`achievement`,`recognition`,`recognition.achievement`,`recognition_achievement`,`source`,`withdrawn`,`hidden`,`restore`. `CE`. `CM`. `VA`. | `submitted→withdrawn`, `under_review→withdrawn`, `approved→hidden`, `hidden→approved`, `rejected→submitted`; `source=admin`; `member notified`; `retention`; can't edit approved silently; `community.moderate`,`report`. |
| `recognition.achievement.review` | G | G | — | — | — | — | — | — | — | — | — | C | C | G | — | — | platform | `recognition`,`achievement`,`recognition`,`recognition_achievement`,`recognition.achievement`,`achievement.approve`,`reviewer`,`reason`,`AUDIT`,`RATE`. `CE`. `CM`. `AU`. | `submitted→under_review`, `under_review→approved`, `under_review→rejected`, `rejected→submitted`, `hidden`, `restored`,`withdrawn`; can't review own; `ACHIEVEMENT_EVIDENCE_REQUIRED`. `achievement.approve`. |
| `nomination.view` | G | G | C | — | — | — | — | — | — | — | — | C | — | G | O | — | panel | `nomination`,`award`,`award_nominations`,`nomination_reviews`,`nomination`,`nomination.view`,`nominator`,`nominee`,`panel`,`score`,`retention`. `VA`. `CE`. `AP`. | `nomination.view`; `nominator` own, `nominee` own `status`, panel, `AU`. `nomination_reviews` **scores never exposed to member APIs** `BR-REC-016`; `confidential until announcement`; `election` `nomination` separate. `RATE`. |
| `nomination.create` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `nomination`,`award`,`award_nominations`,`nomination`,`nomination.create`,`nominator`,`nominee`,`category`,`statement`,`supporting`,`RATE`,`retention`. `VA`. | recognition `award` `nomination`; `nomination_window`, `nomination` `nominations_open`; `nominee` active; `nominator`; `nominee` can't self-nominate per configuration `NOMINATION_SELF_FORBIDDEN`; `NOMINATION_ALREADY_EXISTS`,`NOMINATION_WINDOW_CLOSED`; `UNIQUE(cycle,nominee,nominator)`. `nomination` `election` separate. `nomination.create`. |
| `nomination.decide` | G | G | C | — | — | — | — | — | — | — | — | C | — | G | — | — | panel | `nomination`,`award`,`award_nominations`,`nomination_reviews`,`nomination`,`nomination.decide`,`winners`,`score`,`reason`,`panel`,`recusal`,`retention`. `CE`. `AP`. `AU`. | `nomination_reviews` scored; `award_nominations` `selected`,`not_selected`,`disqualified`, `under_review`,`shortlisted`,`submitted`,`withdrawn`,`rejected`; `award_cycle` `reviewing`,`announced`; `nomination_reviews.conflict_declared`, `recusal`; `CONFLICT_OF_INTEREST`,`SELF_REVIEW_FORBIDDEN`,`PANEL_CONFLICT_OF_INTEREST`,`PANEL` minimum; `nomination` `nominee` recusal; `reason`; `audit`. `nomination.decide`. |
| `award.manage` | G | G | C | — | — | — | — | — | — | — | — | C | — | — | — | — | platform | `award`,`awards`,`award_cycles`,`nomination`,`award`,`award.manage`,`criteria`,`retention`. `CE`. `AP`. `AU`. no `G` `AU`. | `awards`,`award_cycles`,`nominations_open`,`nominations_closed`,`reviewing`,`announced`,`archived`,`cancelled`,`draft`; `award` `criteria`,`recipients`,`window`,`panel`,`retention`. `nomination.create`,`nomination.decide`,`nomination.view`,`nomination` separate; `audit`. `RATE`. `award.manage`. |

### 4.16 Content Management — CMS (PA-01, PA-20; `cms_pages`,`cms_articles`,`cms_menus`,`cms_menu_items`,`cms_homepage_sections`,`cms_redirects`,`content_revisions`,`media_assets`,`media_folders`,`media_albums`,`media_album_items`,`media_usages`,`announcements`,`CONSENT`,`BR-CMS`,`BR-MED`, `DEC-…`; **`cms.*` vs `cms.page.*`,`cms.article.*`,`content.publish`,`announcement.*` conflict §10**)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `cms.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | G | C | platform / member / public | `cms`,`cms_view`,`cms`,`page`,`article`,`menu`,`media`,`homepage`,`SITEMAP`,`RSS`,`public`. `PV`. | `published` `public`, `members`,`staff`, `draft`, `scheduled`,`unpublished`,`archived`,`removed`,`tombstone`,`revision`; `cms.preview`,`cms.author`,`cms.review`,`cms.publish`,`cms.*`; `RATE` `public-read`. `SEO`. |
| `cms.author` | G | G | C | G | — | — | — | — | — | — | — | G | C | — | O | — | own drafts | `cms`,`content`,`content_revision`,`cms`,`page`,`article`,`multi`,`RATE`. `CE`. `CM`. `PO`. `SA`. `GS`. `AP`. | `P1`,`P2`,`P4`,`P7`; `content_revisions` `draft`,`in_review`,`approved`,`published`,`superseded`,`rejected`, `submitted`, `returned`,`rejected`,`comment`; `draft`, `scheduled`, `revision`, `author`, `multi-author`, `editor`; can't approve own `MC`; `cms.review`,`cms.publish`. `RATE`. `content`. `audit`. `cms.author`. |
| `cms.review` | G | G | C | G | — | — | — | — | — | — | — | G | C | G | — | — | platform | `cms`,`content`,`content_revision`,`cms`,`review`,`reviewer`,`comment`,`reason`. `CE`. `CM`. `AU`. `PO`. `SA`. `GS`. `AP`. | `in_review→approved`, `in_review→draft`, `in_review→rejected`, `approved`, `rejected`, `comment`; reviewer ≠ author `MC`; `reason`; `cms.publish`. `approved` immutable. `cms.review`. `RATE`. |
| `cms.publish` | G | G | C | G | — | — | — | — | — | — | — | G | C | — | — | — | platform | `cms`,`content`,`page`,`article`,`cms`,`cms_page`,`cms_article`,`content.publish`,`cms.page.publish`,`cms.article.publish`,`scheduled`,`unpublish`,`archived`. `CE`. `CM`. `PO`. `SA`. `GS`. `AP`. | `approved→published`, `published→superseded`, `published→draft`, `scheduled`, `unpublish`, `archived`, `scheduled`,`publish_at`,`unpublish_at`; `slug` `cms_redirects`, `SEO`, `meta`, `og`, `canonical`,`robots`,`sitemap`,`RSS`; `CONTENT_NOT_APPROVED`,`CONTENT_VERSION_CONFLICT`,`CONSENT`,`LEGAL`, `MC`; `page_type=legal`,`approved_by`,`approved_at`,`governance`. `cms.publish`. `content.publish` alias. |
| `cms.page.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | C | — | platform | `cms`,`cms_pages`,`cms`,`page`,`page_type`,`standard`,`landing`,`legal`,`contact`,`homepage`,`menu`,`redirect`. `CE`. `PO`. `SA`. `GS`. `AP`. `CM`. | `cms_pages`; `page_type`; `slug`; `title`,`body`,`meta`,`canonical`,`robots`,`og`,`approved`,`legal`,`menu`,`redirect`,`revision`,`scheduled`,`unpublished`,`archived`. `cms.page.publish`; `cms.publish`. `RATE`. `audit`. `cms.page.manage`. `homepage` separate `cms.homepage`. `CONTENT` `menu`. `SEO`. |
| `cms.page.publish` | G | G | C | G | — | — | — | — | — | — | — | G | C | — | — | — | platform | `cms`,`cms_pages`,`cms`,`page`,`page_type`,`scheduled`,`unpublish`,`archived`,`CONSENT`. `CE`. `CM`. `PO`. `SA`. `GS`. `AP`. | `cms_pages` `published`,`scheduled`,`unpublished`,`archived`; `cms.publish`. `cms.page` `published`; `page_type=legal`, `governance`. `CONTENT_NOT_APPROVED`,`CONTENT_VERSION_CONFLICT`. `MC`. `SITEMAP`. `RATE`. `audit`. `cms.page.publish`. |
| `cms.article.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | C | — | platform | `cms`,`cms_articles`,`article`,`article_type`,`news`,`announcement`,`blog`,`success_story`,`category`,`media`,`multi`,`RATE`,`CONSENT`. `CE`. `PO`. `SA`. `GS`. `CM`. `VA`. | `cms_articles`; `article_type` `news`,`announcement`,`blog`,`success_story`,`page? no`, `category`, `author`, `multi-author`, `media`, `revision`, `retention`, `CONSENT` `story_consent`, `RATE`, `CONTENT`, `audit`. `cms.article.publish`. `cms.author`. `VA` `C`. |
| `cms.article.publish` | G | G | C | G | — | — | — | — | — | — | — | G | C | — | — | — | platform | `cms`,`cms_articles`,`article`,`publish`,`scheduled`,`unpublish`,`archived`,`RSS`,`SITEMAP`,`announcement`. `CE`. `CM`. `PO`. `SA`. `GS`. `AP`. | `cms_articles` `scheduled`,`published`,`unpublished`,`archived`, `publish_at`,`unpublish_at`; `cms.publish`. `CONTENT_NOT_APPROVED`,`CONTENT_VERSION_CONFLICT`,`CONSENT`. `MC`. `RATE`. `audit`. `cms.article.publish`. `announcement` separate `cms.announcement.manage`. |
| `cms.announcement.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | C | — | chapter / platform | `announcement`,`announcements`,`announcement`,`cms`,`announcement`,`chapter`,`event`,`community`,`publish`,`scheduled`,`audience`,`CONSENT`. `CC`. `EM`. `CE`. `GS`. `PO`. `SA`. `AP`. `CM`. `VA`. | `announcements`; `chapter_id`,`event_id`,`content_id`,`audience`,`scheduled`,`published`,`draft`,`reason`,`source`,`target`,`CONSENT` `marketing`, `chapter` `chapter.announce`, `event`, `community`; `RATE`. `CONTENT`. `audit`. `mandatory` notices `BR-NOT`. `cms.announcement.manage`. `announcement.author`,`announcement.publish`. `chapter.announce`. |
| `cms.media.manage` | G | G | G | G | G | G | G | G | G | G | G | G | C | — | O | — | own / library | `media`,`media_assets`,`media_folders`,`media_albums`,`media_album_items`,`media_usages`,`CONSENT`,`EXIF`,`SVG`,`virus`,`quarantine`,`MEDIA`. `CC`. `EM`. `DC`. `CE`. `GS`. `PO`. `SA`. `AP`. `CM`. `VA`. `PV`. `FR`. `TR`. `AU`. | full library + albums + folders; `visibility`,`status`,`pending`,`available`,`quarantined`,`deleted`,`checksum`,`MIME`,`size`,`dimensions`,`derivatives`,`checksum`,`consent`,`takedown`,`retention`,`MEDIA_IN_USE`. `public` requires `consent`. `PV` uploads own `post`,`profile`,`event`,`message`,`evidence`,`resume`,`job`,`report` separate per-domain permissions; `CMS` library full requires `cms.media.manage`. `AU`. `VA` `O`. `PV` `O` own uploads. `MEDIA_*`. `RATE`. `audit`. |
| `cms.menu.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | C | — | platform | `cms`,`cms_menus`,`cms_menu_items`,`menu`,`order`,`visibility`,`public`,`members`,`staff`,`location`,`external`,`CONTENT`. `CE`. `PO`. `SA`. `GS`. `AP`. `CM`. `VA`. | `menu`; `menu_item` `reference` `page`,`article`,`internal`,`external`; `visibility` `public`,`members`,`staff`; `menu` `location`; can't reference `unpublished` unless `staff`; `menu` `slug`,`redirect`; can't leak `members`,`staff`,`unpublished` in public HTML/sitemap; `RATE`. `audit`. `cms.menu.manage`. |
| `cms.homepage.manage` | G | G | C | G | — | — | — | — | — | — | — | G | C | — | — | — | platform | `cms`,`cms_homepage_sections`,`homepage`,`section`,`hero`,`stats`,`news`,`events`,`stories`,`featured_alumni`,`donate_cta`,`chapters`,`custom_html`,`CONSENT`,`PA-01-001`. `CE`. `PO`. `SA`. `GS`. `AP`. `CM`. | `cms_homepage_sections`; `section_type`, `curated`, `scheduled`, `custom_html` sanitised; `featured_alumni`,`story`,`consent`,`membership.active`,`directory_publication`,`profile`; `donate_cta`,`chapter`; `homepage` `page_type` `homepage`, `cms.page` `homepage` conflict; `RATE`. `audit`. `SITEMAP`. `cms.homepage.manage`. |
| `cms.seo.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | C | C | platform / public | `cms`,`SEO`,`meta`,`og`,`canonical`,`robots`,`sitemap`,`RSS`,`structured`. `CE`. `AU`. `PV`. | `cms.seo.view`, `meta_title`,`meta_description`,`canonical_url`,`robots`,`og_image`,`twitter`,`sitemap`,`RSS`,`noindex`,`SEO`,`PA-01-002`,`PA-01-008`. `RATE`. |
| `cms.seo.manage` | G | G | C | G | — | — | — | — | — | — | — | G | C | — | — | — | platform | `cms`,`SEO`,`meta`,`og`,`canonical`,`robots`,`sitemap`,`RSS`,`redirect`,`noindex`. `CE`. `PO`. `SA`. `GS`. `AP`. `CM`. | `cms.seo.manage`, `og_image_asset_id`, `canonical`, `robots`, `sitemap`, `RSS`, `redirect`, `noindex`, `SEO`. can't set unsafe `XSS` `URL`. `RATE`. `audit`. `CONTENT`. `PA-01-002`,`PA-01-008`,`PA-20`. |
| `cms.preview` | G | G | C | G | — | — | — | — | — | — | — | G | C | — | — | — | platform | `cms`,`content`,`page`,`article`,`preview`,`scheduled`,`revision`,`CONSENT`. `CE`. `PO`. `SA`. `GS`. `AP`. `CM`. | `cms.preview`; signed short-lived token; `middleware.ValidateSignature`,`urls.TemporarySignedRoute`; `CONTENT` `revision`,`draft`,`approved`,`scheduled`,`unpublished`; can't preview private member data w/o `community.profile.inspect` + `CONSENT`. `RATE`. `audit`. `CONTENT_NOT_APPROVED`. |

### 4.17 Communication & notifications (PA-21; `notifications`,`notification_deliveries`,`notification_templates`,`notification_preferences`,`announcements`,`newsletter`,`newsletter_subscriptions`,`email_suppressions`,`chapter`,`event`,`community`,`CONSENT`,`BR-NOT`,`DEC-10` conflict `DEC-10` in notifications sibling; baseline `DEC-10` platform language; **conflict §10**)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `notification.view.own` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `notification`,`notifications`,`inbox`,`notification`,`read`,`unread`,`delete`. `VA`. | in-app read/unread; `read_at`; `max unread`; delete own; `notification.payload` no sensitive `BR-NOT-012`; `notification_deliveries` `own` metadata; can't read others; `notification.view.own`. `RATE`. |
| `notification.preference.manage` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `notification`,`notification_preferences`,`preference`,`category`,`channel`,`digest`,`quiet`,`unsubscribe`,`CONSENT`. `VA`. | per `(user_id,category,channel)`; `digest_frequency`; `quiet_hours`; `marketing_email`; can't disable `security`,`account`,`transactional`,`governance`; `CONSENT` `marketing_email`; `email_suppressions`; `opt out all non-mandatory`; `CONSENT_WITHDRAWN`. `RATE`. |
| `notification.template.manage` | G | G | — | G | — | — | — | — | — | — | — | G | — | — | — | — | platform | `notification`,`notification_templates`,`template`,`locale`,`notification_key`,`version`. `CE`. `PO`. `SA`. `GS`. `AP`. `CM`. no `AU`. | `notification_templates`,`active`,`draft`,`archived`,`revision`,`locale`,`version`, `key`, `sanitization`, `rendering`; no undeclared keys `BR-NOT-011`, no sensitive `BR-NOT-012`; `RATE`. `audit`. `notification.template.manage`. `CONTENT`. `notification.delivery.*`. `announcement`. |
| `notification.delivery.view` | G | G | — | G | — | — | — | — | — | — | — | C | — | G | — | — | platform | `notification`,`notification_deliveries`,`delivery`,`failed`,`sent`,`bounce`,`suppression`,`log`,`provider`. `CE`. `AU`. `PO`. `SA`. `GS`. `CM`. no `FR`,`TR`. | `notification_deliveries`, `delivery logs`, `failed`, `retry`, `provider`, `provider_message_id`, `hashed recipient after 90 days`, no body; `notification.view.own` `own`; `RATE`. `retention`. `audit`. `notification.delivery.view`. |
| `notification.delivery.manage` | G | G | — | G | — | — | — | — | — | — | — | — | — | — | — | — | platform | `notification`,`notification_deliveries`,`email_suppressions`,`retry`,`failed`,`suppression`,`admin_block`,`hard_bounce`,`complaint`,`unsubscribe`,`provider`. `PO`. `SA`. `GS`. | retry, `failed`, `suppression`, `provider` `failover`, `email_suppressions`, can't read message body, can't reveal recipient address; `notification.delivery.view`, `notification.template.manage`, `notification.preference.manage`. `RATE`. `audit`. `notification.delivery.manage`. `DEC-10` conflict `notifications` sibling says `DEC-10` secondary provider; baseline `DEC-10`. |
| `announcement.author` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `announcement`,`announcements`,`chapter`,`event`,`community`,`content`,`draft`,`CONSENT`,`sanitization`. `CE`. `CM`. `PO`. `SA`. `AP`. `GS`. `CC`. `EM`. `VA`. | `announcements`; `chapter`,`event`,`community`,`content_id`,`draft`,`scheduled`,`published`,`audience`,`sanitized`. `announcement.publish`. `cms.announcement.manage`. `chapter.announce`. `CONSENT` `marketing`. `RATE`. `audit`. `announcement.author`. |
| `announcement.publish` | G | G | C | G | — | — | — | S | S | — | — | G | C | — | — | — | scope | `announcement`,`announcements`,`chapter`,`event`,`community`,`scheduled`,`unpublish`,`audience`,`CONSENT`,`mandatory`. `CE`. `CM`. `PO`. `SA`. `AP`. `GS`. `CC`. `EM`. `VA`. | `announcement` `audience`,`scheduled`,`unpublish`,`reason`,`source`. `chapter` `chapter.announce`. `cms.announcement.manage`. `CONSENT`. `mandatory` notices don't require `marketing_email`. `event` `event_manager`. `chapter` `chapter_coordinator`. `RATE`. `audit`. `announcement.publish`. **Conflict §10** `announcement.*`,`cms.announcement.manage`,`chapter.announce`,`content.publish`. |
| `newsletter.send` | G | G | — | G | — | — | — | — | — | — | — | G | — | — | — | — | platform | `newsletter`,`newsletter_issues`,`newsletter_subscriptions`,`email_suppressions`,`CONSENT`,`RATE`. `CE`. `PO`. `SA`. `AP`. `GS`. `CM`. `AU`. no `AU`. | `newsletter`; `marketing_email`; `policy_version`; `CONSENT`; `suppression`; `RATE`; `mandatory` can't disable; `CONTENT` `sanitized`; `opt out`; `RATE`. `audit`. `newsletter.send`. `unsubscribe`. `DEC-10`. `AU`. read `notification.delivery.view`. |
| `chapter.announce` *(cross-ref §4.9 `chapter.announce`.)* | | | | | | | | | | | | | | | | | | `cms.announcement.manage`,`announcement.publish`,`chapter` `scope`. | |

### 4.18 Governance (PA-19, PA-24; `association_committees`,`committee_positions`,`committee_members`,`chapter` no,`role_assignments`,`approvals`,`approval_policies`,`meeting_records`,`meeting_attendees`,`meeting_minutes`,`resolutions`,`complaints`,`disciplinary_cases`,`disciplinary_actions`,`BR-GOV`,`DEC-…`; `CONFLICT_OF_INTEREST`,`SELF_REVIEW_FORBIDDEN`,`SELF_MODERATION_FORBIDDEN`,`MAKER_CHECKER`)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `governance.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | C | C | platform / public | `governance`,`committee`,`positions`,`meeting`,`minutes`,`resolution`,`published`,`meeting`. `PV`. `VA`. | `association_committees`,`committee_positions`,`committee_members`,`committee_type`,`executive`,`advisory`,`standing`,`ad_hoc`,`election_board`,`audit`,`term`,`tenure`,`meeting` `published`, `minutes` `published`, `resolutions` `adopted`, `RES-2026-0007`. `confidential` no; `RATE`. |
| `governance.manage` | G | G | C | G | — | — | — | — | — | — | — | — | — | — | — | — | platform | `governance`,`committee`,`position`,`tenure`,`appointment`,`remove`,`term`,`retention`,`meeting`,`resolution`,`policy`,`approval`,`governance`, `meeting`. `AP`. `GS`. `PO`. `SA`. `AU`. no. | `committee`; `position`; `tenure`; `role_assignments` `expires_at`; `appoint`,`remove`,`renew`,`interim`,`max_term`,`max_seats`,`backdate`,`reason`,`appointing`, `Governance` `approvals`, `meeting`,`minutes`,`resolution`,`policy`, `retention`. `governance.tenure.backdate`. `election` separate. `MC`. `audit`. `governance.manage`. **Meetings/minutes/resolutions in sibling require `governance.manage`; no separate meeting permission invented.** |
| `governance.tenure.backdate` *(referenced; not in checked-in `x-permission`.)* | G | G | C | — | — | — | — | — | — | — | — | — | — | — | — | — | platform | `governance`,`tenure`,`backdate`,`appointment`,`reason`. `AP`. `PO`. `SA`. | `backdated`, `reason`, `max_term`, `appointing`, `audit`. `MC`. `expires_at`,`starts_at`. `PO`,`SA`,`AP`. `GS`. no. `RATE`. |
| `governance.electorate.view` *(implementation-rules naming example; canonical `election.view` + eligibility reads; no invented permission.)* | | | | | | | | | | | | | | | | | | `election.view`,`election.manage`,`governance.election.board`,`election_eligibility_snapshots`,`eligibility`. | |
| `elections.manage` *(PRD permission-namespaced example; canonical `election.manage` + `governance.election.*`.)* | | | | | | | | | | | | | | | | | | `election.manage`,`governance.election.*`. | |

**Complaints & discipline** (`BR-GOV-027..036`,`CONFLICT`,`DISCIPLINARY`,`anonymous`,`sanction`,`retention`,`COMPLAINT`):

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `complaint.create` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `complaint`,`complaints`,`report`,`anonymous`,`harassment`,`safety`,`RATE`,`retention`,`SLA`. `VA`. | member file; `anonymous` only `harassment`,`safety`, `anonymous=true`; `report.create` `content` separate; `complaint` `status`, `SLA`; `retention`. `complaint.create`. can't file `report` `content` separate `report.create`. |
| `governance` `panel` access *(under `governance.manage`, `audit.view`, `membership.suspend`, `identity.user.suspend`, `membership.revoke`, `community.moderate`, `report.create` separate; no invented permission).* | | | | | | | | | | | | | | | | | | `governance.manage`. | |
| `complaint` `panel` read + respond *(sibling `BR-GOV` `complaint` confidentiality; permission realized via `governance.manage` + `audit.view`; **no invented `complaint.manage`.**)* | G | G | C | G | G | G | G | G | G | G | G | G | G | G | O | — | panel | `complaint`,`disciplinary`,`case`,`panel`,`subject`,`complainant`,`response`,`sanction`,`retention`,`CONFLICT`. `AU`. `GS`. `AP`. | `subject` own case summary + outcome; `complainant` own; `subject` can't read `anonymous` reporter; `subject` `response`; `charges`,`hearing`,`decision`,`reason`,`sanction`,`appeal`,`retention`. `SUBJECT` can't investigate own; `CONFLICT` `CONFLICT_OF_INTEREST`,`ELECTION_BOARD_CONFLICT`,`SELF_REVIEW_FORBIDDEN`,`SELF_MODERATION_FORBIDDEN`. `SanctionImposed` `membership.suspend` event; can't write `membership` status directly. |
**Disciplinary sanctions cross-ref:** `SanctionImposed` `suspension`,`expulsion` trigger `membership.suspend` / `membership.revoke` through domain events, **never** direct writes; `warning`,`probation`,`none`. `CM` `community.moderate` suspends *posting* only. `identity.user.suspend` + `user.suspend` = account status, `membership.suspend` = membership status, separated. `SanctionImposed`.

### 4.19 Elections (PA-19; baseline §9.4; `DEC-09 (provisional)`; `elections`,`election_positions`,`election_candidates`,`election_eligibility_snapshots`,`ballots`,`ballot_receipts`,`ballot_receipt_voids`,`ballot_selections`,`election_results`,`audit_logs`,`BR-GOV-007..020`,`ELECTION`, `VOTE`, `nomination` conflict §10; **canonical `election.*` vs `governance.election.*`.**)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `election.view` | G | G | G | G | G | G | G | G | G | G | G | G | G | G | C | C | published | `election`,`elections`,`election`,`nomination`,`receipt`,`results`,`published`. `VA`. `PV`. `AU`. | `elections`, `nomination` `nominations_open`, `candidate`, `position`, `published results`, `turnout`, `receipt` `own`, `eligibility` `own`, `election` `archived`, `retention`, `addendum`. no `ballot` choices. `RATE`. `election.view`. |
| `election.manage` | G | G | C | G | — | — | — | — | — | — | — | — | — | — | — | — | platform | `election`,`elections`,`elections.manage`,`election`,`election`,`nomination`,`candidate`,`position`,`window`,`eligibility`,`snapshot`,`retention`. `AP`. `GS`. | `election` `draft`,`configured`,`nominations_open`,`nominations_closed`,`candidate_review`,`voting_open`,`voting_closed`,`results_pending`,`results_verified`,`published`,`archived`,`cancelled`. `election` `title`,`type`,`positions`,`seats`,`window`,`eligibility`,`snapshot`,`tie`,`runoff`, `G1`,`G2`. `election` `amend`,`cancel`,`reissue`,`board`,`publish`,`verify` separate `governance.election.*`. `MC`. `RATE`. `audit`. `election.manage`. `elections.manage`. |
| `election.vote` | G | G | C | G | G | G | G | G | G | G | G | G | G | G | C | — | eligible voter | `election`,`election`,`election`,`election.vote`,`election.submit_ballot`,`BallotCast`,`ballot_receipt`,`Idempotency-Key`. `VA`. | **office doesn't confer;** `election_eligibility_snapshots` `UNIQUE(election_id,voter_user_id)`; `election.vote` + eligible + window `voting_opens_at`,`voting_closes_at`,`election.status=voting_open`. `ballot_receipts` `UNIQUE(election_id,voter_user_id)`; `BALLOT_ALREADY_CAST`,`BALLOT_OVER_VOTE`,`BALLOT_INVALID`,`NOT_ELIGIBLE_TO_VOTE`,`VOTING_WINDOW_CLOSED`,`ELECTION_NOT_OPEN`. `ballots` no voter; `ballot_selections` no voter; `ballot_hash`; `receipt_code`; `salt`. can't correct after submission; `ballot_receipt_voids`,`reissue`,`MC`. `nomination` `candidate` vote per conflict; `ELECTION_BOARD_CONFLICT`. `RATE`. `audit`. `election.vote`. |
| `governance.election.manage` | G | G | C | G | — | — | — | — | — | — | — | — | — | G | — | — | platform | `election`,`governance`,`election`,`governance_election`,`G1`,`G2`,`G12`,`election.manage`. `AP`. `GS`. `AU`. read. | `G1`,`G2`,`G12`; `election` `draft→configured→…→archived`, `cancelled`; canonical conflict with `election.manage`. `PO`,`SA`,`AP`,`GS`. `audit`. `RATE`. |
| `governance.election.amend` | G | G | C | — | — | — | — | — | — | — | — | — | — | — | — | — | platform | `election`,`governance`,`election`,`governance_election`,`election` `amend`,`clerical`,`reason`. `AP`. `PO`. `SA`. | `BR-GOV-007`, `G12`, `nomination`? configuration `immutable once nominations_open` except `governance.election.amend`, `clerical corrections`, `reason`, `audit`. `MC`. `RATE`. |
| `governance.election.board` | G | G | C | — | — | — | — | — | — | — | — | — | — | G | — | — | panel | `election`,`election_board`,`committee`,`G5`,`G6`,`G12`,`nomination` `review`,`candidate`,`disqualified`,`reissue`. `AU`. `AP`. | `nominations_closed→candidate_review`, `candidate_review→voting_open`, `candidate` `nominated→accepted→verified→elected/not_elected`, `nominated→withdrawn`, `accepted→disqualified`, `verified→disqualified`, `disqualified`, `reason`, `ELECTION_BOARD_CONFLICT`. `MC`. election `board` `committee_members` `committee_type=election_board`, can't include candidates in overseen election. `RATE`. `audit`. `governance.election.board`. |
| `governance.election.publish` | G | G | C | G | — | — | — | — | — | — | — | — | — | G | — | — | platform | `election`,`governance`,`election`,`governance_election`,`G10`,`results`,`addendum`,`irregularities`,`retention`. `AU`. `AP`. `GS`. | `results_verified→published`, `published→archived`, `results`, `turnout`, `counts`, `winners`, `irregularities`, `statement`, `addendum`, `ELECTION_BOARD_CONFLICT`, `MC`, `verifier`, `candidate`, `retention`. `RATE`. `audit`. `governance.election.publish`. `GovernanceElectionPublished`. |
| `governance.election.verify` | G | G | C | — | — | — | — | — | — | — | — | — | — | G | — | — | panel | `election`,`governance`,`election`,`governance_election`,`G9`,`results`,`hash`,`verification`,`audit`. `AP`. `AU`. `election_board`. `verifier`. `MC`. | `voting_closed→results_pending`, `results_pending→results_verified`, `election_results`, `verified_by`, `ballot` `hash` verify + `receipts`, `exclusions`, `counts`, `signature`, `record`. `verifier` can't be `candidate`, can't be preparer, `MC`. `audit`. `governance.election.verify`. `GovernanceElectionResultsVerified`. |
| `governance.election.cancel` | G | G | C | — | — | — | — | — | — | — | — | — | — | — | — | — | platform | `election`,`governance`,`election`,`governance_election`,`G12`,`reason`,`retention`,`snapshot`,`ballots`. `AP`. `GS`. `PO`. `SA`. `G12`. | `G12`, pre-voting `cancelled`, `voting_open→cancelled` per constitution `emergency`, `reason`, `retention`, `ballots` `retained`,`sealed`, `snapshot`, `voter` notified, `reissue`, `audit`. `MC`. `RATE`. `governance.election.cancel`. |
| `nomination.create` *(election nomination conflict with recognition `nomination.create`.)* | G | G | G | G | G | G | G | G | G | G | G | G | G | G | O | — | own | `nomination`,`election`,`candidate`,`nomination`,`nomination.create`,`nomination`, `candidate_statement`,`acceptance`,`nominator`,`seconder`,`self`,`RATE`,`retention`. `VA`. | `election` `nomination`; `election_candidates` `nominated`, `candidate_statement`, `acceptance`, `nominator`, `seconder`, `self_nomination`, `one position`, `withdrawal`, `disqualification`, `ELECTION_BOARD_CONFLICT`. **Recognition `nomination.create` separate `award`.** Conflict §10. |
| `nomination.decide` *(election vs recognition conflict.)* | | | | | | | | | | | | | | | | | | `governance.election.board`,`governance.election.verify`,`governance.election.publish`. | **Don't alias recognition `nomination.decide` + election candidate verification without disambiguation.** Recognition `nomination.decide` in §4.15. Election `nomination` `review` uses `governance.election.board`. Conflict. |
| `election.submit_ballot` *(monitoring alias.)* | | | | | | | | | | | | | | | | | | `election.vote`. | |
| `election` `reissue` *(referenced `BR-GOV-015`,`ballot_receipt_voids`,`MC`,`audit`; canonical permission `governance.election.board`, no invented `election.reissue`.)* | | | | | | | | | | | | | | | | | | `governance.election.board`,`ballot_receipt_voids`. | |

### 4.20 Reporting & analytics (PA-23; `report_exports`, `report.view`, `report.export`, `finance.report.view`, `event.attendee.export`, `audit`, `retention`, `RATE`, `PA-23-004`; **no member access;** scope-limited `DC`, `CC`, `EM`, `CM`, `FR`, `TR`, `FA`, `AP`, `GS`, `PO`, `SA`, `AU`.)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `report.view` | G | G | C | G | G | G | S | S | C | G | G | G | C | G | — | — | scope | `report`,`reports`,`report`,`analytics`,`report`,`report.view`,`finance.report.view`,`event`,`chapter`,`community`,`membership`,`career`,`mentorship`,`finance`,`donation`,`pledge`,`scholarship`,`election`,`governance`,`cms`,`event`,`custom`,`RATE`. | `analytics` `authorized roles only`; `membership`,`engagement`,`finance`,`programme`,`event`,`chapter`,`mentorship`,`career`,`communication`,`donation`,`campaign`,`fund`,`scholarship`,`governance`,`election`,`CMS`,`custom`; scope `department`,`chapter`,`event`,`campaign`,`chapter`,`fund`,`restricted`, `PA-23-004`. no `private`. `CM` moderation only. `RATE`. `report.view`. `report.export`. |
| `report.export` | G | G | C | G | G | — | S | S | C | G | G | G | C | G | — | — | scope | `report`,`reports`,`report`,`report_exports`,`report`,`CSV`,`XLSX`,`PDF`,`excel`,`async`,`download`,`RATE`,`retention`. `PA-23`. | `report_exports` `requested`,`processing`,`ready`,`failed`,`expired`,`download`,`RATE` `exports`, `retention` `report_exports` `7 days`, `personal` `masked`, `projection`, `scope`, `reason`. `signed` `download`. no `secrets`, `ballot`, `evidence`, `message`, `private`, `national_id`, `card`, `restricted`, `verification`. `AUDIT`. `report.export`. `RATE`. `audit.export`. |

### 4.21 Administration & platform operations (PA-22, PA-24, PA-26; `system_settings`,`roles`,`permissions`,`role_assignments`,`role_permissions`,`user_security_events`,`audit`,`outbox_events`,`idempotency_keys`,`notifications`,`notification_deliveries`,`payment_webhook_events`,`reconciliations`,`account recovery`,`identity`,`membership`,`academic`,`report`,`monitor`,`backup`,`deployment`. **No human permission invented for system-only flows.**)

| Permission | PO | SA | AP | GS | TR | MO | DC | CC | EM | FR | FA | CE | CM | AU | VA | PV | Scope | Aliases | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `user.view`,`user.create`,`user.update`,`user.suspend`,`identity.user.reinstate`,`identity.user.delete`,`session.revoke`,`identity.mfa.reset`. *(cross-ref §4.1; no wildcard `user.*`.)* | | | | | | | | | | | | | | | | | | §4.1. | |
| `role.view`,`role.manage`,`role.assign`. `setting.view`,`setting.manage`. *(cross-ref; no wildcard `role.*`.)* | | | | | | | | | | | | | | | | | | §4.1. | |
| `report.view`,`report.export`. `audit.view`,`audit.export`. `security.event.view`. *(cross-ref; no wildcard `audit.*`.)* | | | | | | | | | | | | | | | | | | §4.1,§4.20. | |
| `membership.type.manage`,`department.manage`,`batch.manage`,`academic.manage`,`membership.view`,`membership.manage`,`membership.approve`,`membership.verify`,`membership.suspend`,`membership.reinstate`,`membership.renew`,`membership.revoke`,`membership.card.issue`,`membership.record_deceased`. *(cross-ref; canonical per-domain.)* | | | | | | | | | | | | | | | | | | §4.2,§4.3,§4.4. | |
| `webhook.payments.receive`,`payment` `webhook`,`payment` `provider`,`webhook`,`outbox.relay`,`audit_chain`,`monitoring`,`schedule`,`queue`,`worker`,`recovery`,`backup`. *(system-only; no human permission.)* | | | | | | | | | | | | | | | | | | **System flows** §3.7,`docs/09-operations`. | **Webhooks** `POST /donations/webhooks/{provider}`; `X-Signature`; verify **raw body** `X-Signature` signature *before* parsing business fields; `provider_event_id` unique `(provider, provider_event_id)`; replay `200` no duplicate; `payment_webhook_events`,`duplicate`; `PaymentProvider.ParseWebhook` returns `ErrInvalidSignature`; `WEBHOOK_SIGNATURE_INVALID` `401`, `critical` `user_security_events`,`audit`. `payment_intents`,`payment_transactions`,`payment_refunds`,`reconciliations`,`idempotency_keys`,`Idempotency-Key`. `verified provider`, not member permission. `RATE` per provider + IP. `payment` `reconciliation`. `amount` `reconciliation`,`PAYMENT_FAILED`,`mismatch`. **System posting rules** `BR-FIN-020`; `JournalEntryPosted`. `webhook.payments.receive` name appears in agent hints; **not invented as seeded permission**; no `identity.Can` for verified provider callbacks. **Scheduled jobs + workers + scheduler** `outbox_events`,`notifications`,`notification_deliveries`,`audit_logs`,`audit_log_seals`,`user_security_events`,`membership_history`,`role_assignments.expires_at`,`chapter`,`membership`,`event`,`election`,`content`,`report_exports`,`media_assets`,`account`,`deletion`,`export`,`reconciliation`,`pledge`,`scholarship`,`fiscal`,`budget`,`campaign`,`event`,`session`,`mfa`,`consent`,`policy`,`chapter`,`merge`,`event`,`certificate`. `auth.WithUser` only when acting on behalf of recorded user; no logged-in user; **no secrets**; `outbox` `at-least-once`, `idempotency`. |
| `PA-25` integration `academic`,`payment`,`email`,`storage`,`external`,`verification`,`academic.Channel`,`academic.FromConfig`,`PaymentProvider`,`mail`,`S3`,`signed`,`webhook`,`reconciliation`,`exchange_rates`,`provider`,`DEC-12`. `PA-26`. | | | | | | | | | | | | | | | | | | Cross-ref `docs/02-architecture/integration-architecture`. | **No unauthorized scraping** `BR-MEM`,`BR-ACA`; `academic.record` `source`; `verification_source`,`academic_record_sources.source_type`,`academic_record_sources`; `Academic` `Channel` disabled until authorised; `DEC-04`,`DEC-05`,`DEC-12`. Payment **no PAN/CVV**; provider-hosted checkout / tokenization. Secrets in env `I-07`,`I-06`,`I-01`; no secrets in docs. `RATE`. `no invented`. |

---

## 5. Policy mapping — `policies/` + `auth.Ability`

Framework contract (installed `docs/authorization.md`; PAAN `docs/10-ai-development`; never
invent framework APIs):

```go
package policies

import (
    "context"

    "go.laravel.com/auth"

    "app/models"
)

// permission `membership.verify`, scope = case.department_id; deny self-review;
// require membership.verify grant; return auth.Deny / auth.DenyAsNotFound.
func VerifyVerificationCase(vc *models.VerificationCase) auth.Ability[models.User] {
    return func(ctx context.Context, user *models.User) error {
        if user == nil {
            return auth.Deny("Unauthenticated.")
        }
        if !identity.Can(ctx, user, "membership.verify", Scope{
            Type:         "department", // or "global"
            DepartmentID: vc.DepartmentID,
        }) {
            return auth.DenyAsNotFound()
        }
        // BR-MEM-006: SELF_REVIEW_FORBIDDEN
        return nil
    }
}
```

- `auth.Allow`, `auth.Deny`, `auth.DenyAsNotFound`, `auth.DenyWithStatus`, `auth.GuestAbility`;
  `auth.Authorize`, `auth.Can`, `auth.AuthorizeFor`, `auth.Allows`; `auth.Authenticate`;
  `auth.RequireVerifiedEmail`; `models.CurrentUser`; `web.Fail`. Framework denies guests
  before `auth.Ability`; hidden React controls are cosmetic; server rechecks.
- Policy file per resource in `policies/`, **not** `app/policies`. (docs/10 `app/` map vs
  checked-in repo; framework `docs/authorization.md` `policies/` wins; conflict §10.)
- State transitions are named transition functions; re-check permission + scope + conditions
  + maker-checker inside transaction; `date.Now(ctx)`; concurrent checks inside DB
  transaction; idempotent replay returns stored result. Handlers thin.

### 5.1 Permission → policy map

| Domain | Permission(s) | Model(s) | `policies/` file · ability function | Conditions / scope |
| --- | --- | --- | --- | --- |
| Identity | `user.view`, `user.create`, `user.update`, `user.suspend`, `identity.user.reinstate`, `identity.user.delete`, `session.revoke`, `identity.session.revoke`, `identity.mfa.reset`, `role.view`, `role.manage`, `role.assign`, `setting.view`, `setting.manage`, `security.event.view`, `audit.view`, `audit.export`, `identity` `user` `account` `recovery`, `identity.password_changed`,`identity.email_verified`,`identity.welcome_verify`,`identity.account_suspended`,`identity.deletion_scheduled`,`identity.export_ready`,`identity.user.suspend`,`identity.user.delete`,`identity.user.reinstate`,`identity.mfa.reset`,`identity.session.revoke`,`session.revoke`,`verification.notice`,`verification.send`,`verification.verify`,`password.reset`,`session.md` no | `models.User`, `user_credentials`, `user_sessions`, `personal_access_tokens`, `user_mfa_methods`, `models.Role`, `models.Permission`, `models.RolePermission`, `models.RoleAssignment`, `models.UserSecurityEvent`, `user_consents`, `system_settings`, `audit_logs`, `audit_log_seals`, `account_recovery_requests`, `data_export_requests`, `account_deletion_requests`, `outbox_events` | `policies/roles.go`, `policies/user.go`, `policies/session.go`, `policies/settings.go`, `policies/security_events.go`, `policies/audit.go`, `policies/identity.go`, `policies/recovery.go`, `policies/consents.go`, `policies/exports.go`, `policies/deletion.go`. `ViewUser`, `CreateUser`, `UpdateUser`, `SuspendUser`, `ReinstateUser`, `DeleteUser`, `RevokeSession`, `ResetMFA`, `ViewRoles`, `ManageRoles`, `AssignRole`, `ViewSettings`, `ManageSettings`, `ViewSecurityEvents`, `ViewOwnSecurityEvents`, `ViewAuditLogs`, `ExportAuditLogs`. | `users.id` int64; `scope`; `expires_at`; `starts_at`; `granted_by`; `scope_type`; `department_id`,`chapter_id`. `roles.requires_mfa`, `users.mfa_required`. `MFA`. `audit`. |
| Academic | `academic.view`, `academic.manage`, `department.manage`, `batch.manage`, `academic_record.view`, `academic_record.create`, `academic_record.update`, `academic.record.manage`, `academic.record.manage.global`, `academic.record.verify`, `academic.record.dispute`, `academic.record.invalidate`, `membership.import_verified`, `membership.record_deceased`. | `models.University`, `models.Faculty`, `models.Department`, `models.DegreeProgramme`, `models.AcademicCohort`, `models.AcademicRecord`, `models.AcademicDocument`, `academic_record_sources`, `membership`, `verification_cases`. | `policies/academic.go`, `policies/academic_records.go`, `policies/departments.go`, `policies/batches.go`, `policies/membership.go`. `ViewAcademic`, `ManageAcademic`, `ManageDepartment`, `ManageBatch`, `ViewAcademicRecord`, `CreateAcademicRecord`, `UpdateAcademicRecord`, `ManageAcademicRecord`, `ManageAcademicRecordGlobal`, `VerifyAcademicRecord`, `DisputeAcademicRecord`, `InvalidateAcademicRecord`, `ImportVerified`, `RecordDeceased`. | `department_id`, `faculty_id`, `student_identifier`, `degree_programme_id`, `academic_cohort_id`, `graduation_year`, `source`. `verification_status`. Named transitions. `RestrictOnDelete`. `DEC-04`,`DEC-05`. |
| Verification | `membership.create`, `membership.review`, `membership.verify`, `membership.escalate`, `membership.reassign`, `membership.appeal.decide`, `membership.resign`, `membership.approve`, `verification.view`, `verification.submit`, `verification.assign`, `verification.review`, `verification.decide`. Conflicts §10. | `models.VerificationCase`, `models.VerificationEvidence`, `models.VerificationReview`, `models.MembershipAppeal`, `models.Membership`, `models.AcademicRecord`, `models.MediaAsset` `confidential`, `duplicate_candidates`. | `policies/verification.go`, `policies/verification_case.go`, `policies/membership.go`. `CreateVerificationCase`, `ViewVerificationCase`, `SubmitVerification`, `AssignVerification`, `ReviewVerification`, `RequestInformation`, `EscalateVerification`, `DecideVerification`, `VerifyMembership`, `RejectMembership`, `ReassignVerification`, `DecideAppeal`, `ResignMembership`, `ApproveMembership`, `WithdrawVerification`. `membership.verify` → `VerifyVerificationCase(case)`. | `SELF_REVIEW_FORBIDDEN`, `VERIFICATION_DECISION_FORBIDDEN`, `DUPLICATE_IDENTITY_REVIEW_REQUIRED`, `APPEAL_WINDOW_CLOSED`, `VERIFICATION_EVIDENCE_REQUIRED`. `SKIP LOCKED`. `evidence` `confidential`. `BR-MEM`. |
| Membership | `membership.view.own`, `membership.view`, `membership.manage`, `membership.approve`, `membership.renew`, `membership.suspend`, `membership.reinstate`, `membership.revoke`, `membership.card.issue`, `membership.type.manage`, `membership.record_deceased`, `membership.resign`. | `models.Membership`, `models.MembershipType`, `models.MembershipCard`, `models.MembershipHistory`, `models.MembershipRenewal`, `alumni_id_sequence`, `models.User`, `models.PaymentIntent`. | `policies/membership.go`, `policies/membership_card.go`, `policies/membership_type.go`, `policies/membership_history.go`. `ViewOwnMembership`, `ViewMembership`, `ManageMembership`, `ApproveMembership`, `RenewMembership`, `SuspendMembership`, `ReinstateMembership`, `RevokeMembership`, `IssueMembershipCard`, `ManageMembershipType`, `RecordDeceased`, `ResignMembership`, `ActiveMember`, `VerifiedAlumni`. | `membership` `status`, `card`, `renewal`, `alumni_id`, `membership_number`, `membership_types`, `fee`, `lifetime`, `grace`, `suspension`, `retention`. `DEC-01`,`DEC-02`,`DEC-03`. Checked-in scaffold `models.Membership` partial; target per `membership.md`. |
| Profiles | `profile.view`, `profile.view.own`, `profile.update.own`, `profile.visibility.manage`, `directory.search`, `directory.saved.manage`, `community.profile.inspect`, `community.profile.correct`, `block.manage`. | `models.AlumniProfile`, `models.ProfileEmployment`, `models.ProfileEducation`, `models.ProfileSkill`, `models.ProfileLink`, `models.ProfileVisibilitySetting`, `models.SavedMember`, `models.UserBlock`, `models.UserConsent`, `models.MediaAsset`. | `policies/profile.go`, `policies/directory.go`, `policies/profile_visibility.go`, `policies/saved_members.go`, `policies/blocks.go`, `policies/visibility.go`. `ViewProfile`, `ViewOwnProfile`, `UpdateOwnProfile`, `ManageProfileVisibility`, `SearchDirectory`, `ManageSavedMembers`, `InspectPrivateProfile`, `CorrectProfile`, `ManageBlocks`, `VisibilityApply`. | `public`,`verified_members`,`connections`,`private`. Contact can't `public`. `directory_publication`. `public_slug`. `membership` `active`. `BR-COM`. `DEC-11`. |
| Community | `connection.*`, `post.*`, `comment.*`, `reaction.*`, `report.*`, `community.*`, `group.*`, `moderate.posts`, `moderate.reports`, `block.manage`, `community.connect`, `community.post`, `community.moderate`, `community.moderate.decide`, `community.group.create`, `community.profile.*`. Conflict §10. | `models.Connection`, `models.Post`, `models.PostMedia`, `models.Comment`, `models.Reaction`, `models.CommunityGroup`, `models.CommunityMember`, `models.ContentReport`, `models.MessageReport`, `models.Hashtag`, `models.PostMention`, `models.PostHashtag`, `models.UserBlock`. | `policies/connections.go`, `policies/posts.go`, `policies/comments.go`, `policies/reactions.go`, `policies/groups.go`, `policies/moderation.go`, `policies/reports.go`, `policies/profile.go`. `RequestConnection`, `RespondConnection`, `ViewPost`, `CreatePost`, `UpdatePost`, `DeletePost`, `CreateComment`, `DeleteComment`, `CreateReaction`, `CreateReport`, `Moderate`, `ModerateDecide`, `ManageGroup`, `JoinGroup`, `ViewGroup`, `CreateInterestGroup`. | `RATE`, `BLOCK`, `SPAM`, `SNAPSHOT`, `SNAPSHOT`. `SELF_MODERATION_FORBIDDEN`. `PA-08`. |
| Messaging | `message.send`, `message.delete.own`, `report.create`, `community.moderate`, `community.moderate.decide`, `block.manage`. | `models.Conversation`, `models.ConversationMember`, `models.Message`, `models.MessageAttachment`, `models.MessageReport`, `models.UserBlock`, `models.MediaAsset`. | `policies/conversations.go`, `policies/messages.go`, `policies/message_reports.go`, `policies/messages_moderation.go`. `SendMessage`, `DeleteOwnMessage`, `EditOwnMessage`, `ListConversation`, `ViewConversation`, `ReportMessage`, `ModerateMessage`, `AccessMessageAttachment`, `RevokeConversationAccess`. | `conversation_members`; `MESSAGING_NOT_PERMITTED`,`MESSAGING_BLOCKED`,`ATTACHMENT_REJECTED`,`RATE_LIMITED`,`NOT_FOUND`. `BR-COM-033..039`. `retention`. `mass`. |
| Careers | `company.manage`, `job.create`, `job.update`, `job.publish`, `job.apply`, `job.application.review`, `referral.create`, `career.*`, `career.job.manage`, `career.job.moderate`, `career.apply`, `career.application.review`, `career.application.decide`, `career.recruiter.verify`, `career.content.manage`, `career.offer`. Conflict §10. | `models.Company`, `models.RecruiterProfile`, `models.Job`, `models.JobCategory`, `models.JobApplication`, `models.JobApplicationEvent`, `models.Referral`, `models.RecruitmentCampaign`, `models.CareerResource`, `models.MediaAsset`. | `policies/companies.go`, `policies/jobs.go`, `policies/applications.go`, `policies/referrals.go`, `policies/recruiters.go`, `policies/career_resources.go`, `policies/job_categories.go`, `policies/recruitment_campaigns.go`. `ManageCompany`, `CreateJob`, `UpdateJob`, `PublishJob`, `ModerateJob`, `Apply`, `ReviewApplication`, `DecideApplication`, `CreateReferral`, `ConfirmReferral`, `VerifyRecruiter`, `ManageCareerContent`. | `JOB_PUBLISH_LIMIT`, `application_deadline`, `retention`, `CONSENT`. `BR-CAR`. `career` `release`. Conflict `job.publish` vs `career.job.moderate`. `Career Administrator` no role. |
| Mentorship | `mentorship.view`, `mentorship.request`, `mentorship.respond`, `mentorship.schedule`, `mentorship.feedback`, `mentor.profile.manage`, `mentorship.mentor.approve`, `mentorship.match`, `mentorship.request.review`, `mentorship.programme.manage`, `mentorship.session.manage`. | `models.MentorProfile`, `models.MenteeProfile`, `models.MentorshipProgramme`, `models.MentorshipRequest`, `models.MentorshipMatch`, `models.MentorshipSession`, `models.SessionFeedback`, `models.ProgrammeOutcome`. | `policies/mentorship.go`, `policies/mentor_profiles.go`, `policies/mentorship_programmes.go`, `policies/mentorship_requests.go`, `policies/mentorship_matches.go`, `policies/mentorship_sessions.go`. `ViewMentorship`, `ManageMentorProfile`, `ApproveMentor`, `SubmitRequest`, `RespondRequest`, `ReviewRequest`, `CreateMatch`, `TerminateMatch`, `ScheduleSession`, `ManageSession`, `AddFeedback`, `ManageProgramme`. | `BR-MEN`. `matching`,`conflict`,`max`,`meeting_domains`. can't match self; can't approve own; `student`. `retention`. |
| Events | `event.create`, `event.update`, `event.manage`, `event.publish`, `event.cancel`, `event.register`, `event.registration.view`, `event.registration.manage`, `event.attendance.view`, `event.attendance.manage`, `event.checkin`, `event.certificate.issue`, `event.attendee.export`, `event.refund.override`, `event.media.manage`, `event.manage.global`, `events.manage`, `ticketing.register`, `event.view`. Conflict §10. | `models.Event`, `models.EventTicketType`, `models.EventRegistration`, `models.EventAttendance`, `models.EventPayment`, `models.EventCertificate`, `models.MediaAsset`, `models.Chapter`, `models.PaymentIntent`, `models.PaymentRefund`, `models.FinancialTransaction`. | `policies/events.go`, `policies/event_registrations.go`, `policies/event_attendance.go`, `policies/event_certificates.go`, `policies/event_media.go`, `policies/event_ticket_types.go`, `policies/event_payments.go`. | `BR-EVT`. `CAPACITY`, `QR`, `WAITLIST`, `REFUND`, `CONSENT`. `Idempotency`. `event` `chapter`,`department`. `scope`. |
| Chapters | `chapter.view`, `chapter.join`, `chapter.request`, `chapter.approve`, `chapter.manage`, `chapter.membership.approve`, `chapter.membership.remove`, `chapter.leadership.manage`, `chapter.announce`, `chapter.archive`, `chapter.suspend`, `chapter.reinstate`, `finance.report.chapter`. Conflict §10. | `models.Chapter`, `models.ChapterMembership`, `models.ChapterCommittee`, `models.ChapterCommitteeMember`, `models.Announcement`, `models.CommunityGroup`, `models.Event`, `models.JournalEntryLine`. | `policies/chapters.go`, `policies/chapter_memberships.go`, `policies/chapter_committees.go`, `policies/chapter_announcements.go`. | `BR-CHP`. `chapter` `scope`. can't touch other chapters. `finance.report.chapter`. no chapter-level posting. `merge`,`archive`. `retention`. |
| Finance | `finance.account.*`, `finance.fund.*`, `finance.budget.*`, `finance.transaction.*`, `finance.journal.*`, `finance.expense.*`, `finance.reconciliation.*`, `finance.period.*`, `finance.refund.*`, `finance.report.*`, `finance.post`, `finance.approve`, `finance.posting_frozen`, `finance.refund.approve`, `finance.transaction.approve`, `finance.transaction.review`, `finance.transaction.submit`, `finance.transaction.create`, `finance.transaction.reverse`, `finance.journal.approve`, `finance.journal.create`, `finance.journal.reverse`, `finance.expense.approve`, `finance.expense.create`, `finance.expense.pay`, `finance.expense.view`, `finance.account.view`, `finance.account.manage`, `finance.fund.view`, `finance.fund.manage`, `finance.fund.transfer`, `finance.budget.view`, `finance.budget.manage`, `finance.budget.approve`, `finance.budget.override`, `finance.report.chapter`, `finance.report.view`, `finance.reconciliation.view`, `finance.reconciliation.manage`, `finance.reconciliation.approve`, `finance.period.override`, `finance.period.reopen`. Conflicts §10. | `models.ChartOfAccount`, `models.FinancialFund`, `models.FiscalPeriod`, `models.Budget`, `models.BudgetLine`, `models.JournalEntry`, `models.JournalEntryLine`, `models.FinancialTransaction`, `models.Expense`, `models.Approval`, `models.ApprovalPolicy`, `models.Reconciliation`, `models.ReconciliationItem`, `models.PaymentIntent`, `models.PaymentTransaction`, `models.PaymentRefund`, `models.PaymentWebhookEvent`, `models.ExchangeRate`, `models.Donation`, `models.Chapter`, `models.Department`. | `policies/finance.go`, `policies/ledger.go`, `policies/journal_entries.go`, `policies/financial_transactions.go`, `policies/expenses.go`, `policies/budgets.go`, `policies/funds.go`, `policies/periods.go`, `policies/approvals.go`, `policies/reconciliations.go`, `policies/payments.go`, `policies/refunds.go`, `policies/reports.go`. | `numeric.Decimal`; BDT; `INV`. `MC`. `approval`. `idempotency`. `fiscal`. `audit`. **Cannot render `numeric.Decimal` as float.** |
| Donations & fundraising | `donation.view`, `donation.campaign.manage`, `donation.refund`, `pledge.view`, `pledge.create`, `pledge.update`, `pledge.fulfil`, `fundraising.manage`. | `models.Donation`, `models.DonationCampaign`, `models.DonationReceipt`, `models.Pledge`, `models.PledgeInstallment`, `models.FundraisingGoal`, `models.PaymentIntent`, `models.FinancialFund`, `models.JournalEntry`. | `policies/donations.go`, `policies/donation_campaigns.go`, `policies/donation_receipts.go`, `policies/pledges.go`, `policies/pledge_installments.go`, `policies/fundraising.go`, `policies/payments.go`. | `DonationReceived`, `DonationReceiptIssued`, `DonationReceiptVoided`. `DEC-06`. `CONSENT`. `retention`. `BR-FIN`. |
| Scholarships | `scholarship.manage`, `scholarship.apply`, `scholarship.review`, `scholarship.award`, `scholarship.disburse`, `scholarship.application.view`, `scholarship.award.view`. | `models.ScholarshipProgramme`, `models.ScholarshipApplication`, `models.FinancialFund`, `models.JournalEntry`, `models.JournalEntryLine`, `models.Approval`, `models.User`, `models.MediaAsset`. | `policies/scholarships.go`, `policies/scholarship_applications.go`. | `BR-FIN-051..054`. `applicant_relative`. `restricted`. `approval`. `MC`. `retention`. |
| Recognition | `achievement.view`, `achievement.submit`, `achievement.approve`, `recognition.achievement.manage`, `recognition.achievement.review`, `nomination.view`, `nomination.create`, `nomination.decide`, `award.manage`. Conflicts recognition vs election `nomination.*`. | `models.AchievementCategory`, `models.AlumniAchievement`, `models.Award`, `models.AwardCycle`, `models.AwardNomination`, `models.NominationReview`, `models.SuccessStory`, `models.FeaturedProfile`, `models.MediaAsset`, `models.CmsArticle`. | `policies/achievements.go`, `policies/achievement_categories.go`, `policies/awards.go`, `policies/award_cycles.go`, `policies/award_nominations.go`, `policies/nomination_reviews.go`, `policies/success_stories.go`, `policies/featured_profiles.go`. | `BR-REC`. `consent`. `conflict`. `retention`. `nomination` vs `election`. `story`. `featured`. `memorial`. |
| CMS | `cms.view`, `cms.author`, `cms.review`, `cms.publish`, `cms.preview`, `cms.page.manage`, `cms.page.publish`, `cms.article.manage`, `cms.article.publish`, `cms.announcement.manage`, `cms.media.manage`, `cms.menu.manage`, `cms.homepage.manage`, `cms.seo.view`, `cms.seo.manage`, `content.publish`, `announcement.author`, `announcement.publish`, `chapter.announce`, `newsletter.send`. Conflict §10. | `models.CmsPage`, `models.CmsArticle`, `models.CmsMenu`, `models.CmsMenuItem`, `models.CmsHomepageSection`, `models.CmsRedirect`, `models.ContentRevision`, `models.MediaAsset`, `models.MediaFolder`, `models.MediaAlbum`, `models.MediaAlbumItem`, `models.MediaUsage`, `models.Announcement`, `models.UserConsent`. | `policies/cms_pages.go`, `policies/cms_articles.go`, `policies/cms_menus.go`, `policies/cms_homepage.go`, `policies/cms_redirects.go`, `policies/content_revisions.go`, `policies/media_assets.go`, `policies/media_albums.go`, `policies/announcements.go`, `policies/newsletter.go`. | `BR-CMS`, `BR-MED`, `BR-REC`, `BR-NOT`. `sanitization`. `revision`. `SEO`. `scheduled`. `legal`. `consent`. `retention`. `MC`. |
| Communication / notifications | `notification.view.own`, `notification.preference.manage`, `notification.template.manage`, `notification.delivery.view`, `notification.delivery.manage`, `announcement.*`, `cms.announcement.manage`, `newsletter.send`. Conflict `DEC-10` in notifications sibling vs baseline `DEC-10`. | `models.Notification`, `models.NotificationDelivery`, `models.NotificationTemplate`, `models.NotificationPreference`, `models.Announcement`, `models.NewsletterSubscription`, `models.EmailSuppression`, `models.User`, `models.UserConsent`. | `policies/notifications.go`, `policies/notification_preferences.go`, `policies/notification_templates.go`, `policies/notification_deliveries.go`, `policies/announcements.go`, `policies/newsletter.go`. | `BR-NOT`. `CONSENT`. `mandatory`. `retention`. `RATE`. |
| Governance | `governance.view`, `governance.manage`, `governance.tenure.backdate`, `governance.election.manage`, `governance.election.amend`, `governance.election.board`, `governance.election.publish`, `governance.election.verify`, `governance.election.cancel`, `governance.electorate.view`, `complaint.create`, `complaint` `panel`, `membership.suspend`, `identity.user.suspend`, `membership.revoke`, `audit.*`. Conflict `election.*` vs `governance.election.*`. | `models.AssociationCommittee`, `models.CommitteePosition`, `models.CommitteeMember`, `models.RoleAssignment`, `models.Approval`, `models.Meeting`, `models.MeetingAttendee`, `models.MeetingMinutes`, `models.Resolution`, `models.Complaint`, `models.DisciplinaryCase`, `models.DisciplinaryAction`, `models.AuditLog`, `models.AuditLogSeal`. | `policies/governance.go`, `policies/committees.go`, `policies/meetings.go`, `policies/minutes.go`, `policies/resolutions.go`, `policies/complaints.go`, `policies/disciplinary_cases.go`, `policies/approvals.go`, `policies/audit.go`, `policies/roles.go`. | `BR-GOV`. `CONFLICT`. `retention`. `meeting`,`minutes`,`resolution`. `sanction`. `disciplinary`. `retention`. |
| Elections | `election.view`, `election.manage`, `election.vote`, `nomination.create`, `nomination.decide`, `nomination.view`, `election.submit_ballot`, `elections.manage`, `election` `reissue`. Conflicts §10. | `models.Election`, `models.ElectionPosition`, `models.ElectionCandidate`, `models.ElectionEligibilitySnapshot`, `models.Ballot`, `models.BallotReceipt`, `models.BallotReceiptVoid`, `models.BallotSelection`, `models.ElectionResult`. | `policies/elections.go`, `policies/ballots.go`, `policies/election_results.go`, `policies/election_candidates.go`, `policies/election_eligibility.go`. | `DEC-09`. `BR-GOV-007..020`. `ballot secrecy`. `one voter`. `receipt`. `void`. `reissue`. `results`. `conflict`. `retention`. `MC`. |
| Reporting | `report.view`, `report.export`, `finance.report.view`, `finance.report.chapter`, `event.attendee.export`, `audit.export`, `audit.view`. `PA-23`. | `models.ReportExport`, `models.AuditLog`, `models.MediaAsset`, `models.JournalEntry`, `models.EventRegistration`. | `policies/reports.go`, `policies/report_exports.go`, `policies/audit.go`. | `retention`, `masked`, `scope`, `RATE`. `no secrets`. `private`. |
| Platform ops / admin | `user.*`, `role.*`, `setting.*`, `report.*`, `audit.*`, `security.event.view`, `membership.type.manage`, `department.manage`, `batch.manage`, `academic.manage`, `webhook.payments.receive`, `outbox.relay`, `finance.posting_frozen`, `PA-25`, `PA-26`. | `models.User`, `models.Role`, `models.Permission`, `models.RoleAssignment`, `models.AuditLog`, `models.UserSecurityEvent`, `system_settings`, `outbox_events`, `idempotency_keys`, `notification_deliveries`, `payment_webhook_events`, `reconciliations`. | `policies/admin.go`, `policies/roles.go`, `policies/settings.go`, `policies/audit.go`, `policies/monitoring.go`, `policies/webhooks.go`, `policies/outbox.go`, `policies/recovery.go`. | No secrets; `MFA`; `session`; `audit`. `system` `scheduled`. `PaymentProvider`. `outbox`. `backup`. `no invented`. **Note `user.*`,`role.*`,`setting.*`,`report.*`,`audit.*` are shorthand groupings, not seeded wildcard permissions**; canonical individual permissions only. `mass`. |

### 5.2 Audit + policy checklist

1. Deny default; no wildcard `*.*`; no office shortcut; no `IsAdmin`.
2. Scope checks for `S`; `department` / `chapter` match; `NULL` scope means `global` only;
   `scope_type`. **Conflict** checked-in `scope_type` `global|department`; chapter §3.1.
3. Ownership `O`; blocks; `conversation_members`; `event_registration`; `applicant`; `owner`;
   `author`; `nominee`,`nominator`; `reporter`,`subject`,`complainant`; `recruiter`;
   `job` `poster`,`company`; `chapter` `membership`; `group` `membership`; `election`
   voter; `message` `participant`; `mass assignment`. **IDOR** tests on every `{id}` route;
   `404` vs `403`. 
4. Conditional `C`. **Re-check inside transaction.** `membership`,`email`,`mfa`,`consent`,
   `policy_version`,`block`,`rate`,`threshold`,`scope`,`session`,`verification`,`evidence`,
   `academic`,`fund`,`period`,`approval`,`capacity`,`window`,`candidate`,`eligibility`,
   `conflict`,`retention`. 
5. `MC`. **`MC` + separation.** 
6. `MFA`. 
7. **Session revocation.** 
8. **Rate limiting.** 
9. **Audit** per §3.6; `x-audit`. No secrets; `audit` `before`/`after`. 
10. **Validation + output + file + CSRF + XSS + SQLi.** 
11. **Consent + privacy + retention + verification boundary.** 
12. **Encryption + secrets + private storage + key rotation.** 
13. **Framework correctness**: no invented APIs; `auth.Ability`; `auth.Authorize`; 
    `identity.Can`; `policies/`; `date.Now`. 

---

## 6. MFA-required roles

`roles.requires_mfa = true` (additive; checked-in `roles` scaffold doesn't include it yet).
Canonical *normative* list pending association approval; **not invented legal policy**;
association can adjust per-role flag; baseline says "Multi-factor authentication for
privileged roles", PA-02 "MFA for privileged accounts", §13.1.1; checked-in sibling docs
say:

- `identity.md` BR-IDN-012 + `docs/10-ai-development/AGENTS.md` §7.1 name: **`platform_owner`,
  `super_administrator`, `treasurer`, `finance_approver`, `election board`, `auditor`**;
  `docs/05-api/authentication.md` §5 names: **Platform Owner, Super Administrator, Treasurer,
  Finance Approver, Finance Reviewer, Auditor** `DEC-07`.
- **Reconciliation (choose seeded `roles.requires_mfa`, not hardcode):** `platform_owner`,
  `super_administrator`, `treasurer`, `finance_approver`, `finance_reviewer`, `auditor`,
  `association_president` `DEC-07`, `membership_officer` `DEC-04` *(association may require;
  not baseline-mandatory)*, `election` board members holding `governance.election.board` /
  `governance.election.verify`, `election_manager`, `election_board`, `election` `privileged`
  roles. No role named `election_board` in §1; "election board" committee `committee_type =
  election_board`, `governance.election.board` permission. **Do not invent role `election`
  `board` permission;** reuse `governance.election.board`.
- `users.mfa_required` recomputed when `RoleAssigned`/`RoleRevoked`, assignment
  `expires_at`, or committee tenure changes; `MFA_REQUIRED_FOR_ROLE`; `TWO_FACTOR_REQUIRED`;
  `AUTH_MFA_REQUIRED`. 

---

## 7. Provisional `DEC-xx` register (access-control relevant; baseline §18; all provisional)

| ID | Subject | Provisional default |
| --- | --- | --- |
| `DEC-01` | Membership fee | Configurable, initially optional; `membership_fee`; can't invent fee amount |
| `DEC-02` | Lifetime membership | Configurable membership type; `billing_period=lifetime`, `expires_at NULL`; can't claim final |
| `DEC-03` | Alumni ID | Permanent unique `PAAN-<issue_year>-<6-digit>`; never reused; can't invent format beyond sibling |
| `DEC-04` | Verification authority | Authorised membership committee; holders of `membership.verify` per assignment; `membership_officer`. **Also mark `DEC-04 (provisional)`.** |
| `DEC-05` | Department access | Scoped department coordinators; `department` assignments; can't touch unrelated; `DC`; `membership_officer` scope; account recovery separation |
| `DEC-06` | Donation anonymity | Donor-selectable `is_anonymous`; ledger + auditor retains true donor per sibling; `CONSENT`. **Legal review** in privacy doc. |
| `DEC-07` | Financial approval | Configurable multi-level; `approval_policies`; defaults in BR-FIN-016; `MC`; thresholds not final. |
| `DEC-08` | Fiscal year | Association-configurable; `fiscal_year_start_month` default July; `DEC-08 (provisional)`. |
| `DEC-09` | Election eligibility | Constitution-driven; `election_eligibility_snapshots`; declarative rules; `DEC-09 (provisional)`. |
| `DEC-10` | Platform language | English initially, Bangla-ready. **Conflict** notifications sibling uses `DEC-10` for secondary provider. |
| `DEC-11` | Public alumni data | Explicit member consent; per-field `public`,`directory_publication`; verification evidence excluded. |
| `DEC-12` | Payment providers | Pluggable `PaymentProvider`; `payment_intents.provider`; provider-hosted checkout; no PAN; `sandbox`. |

---

## 8. Scenario checklist (mandatory tests mapped to policy)

- Unverified user can't enter member portal / verified-only; can start verification; 
  `MEMBERSHIP_VERIFICATION_REQUIRED`. 
- Member can't read another member's `private`. 
- Department administrator can't manage unrelated departments. 
- Chapter administrator can't touch other chapter's restricted operations. 
- Unauthorized users can't approve donations or expenses; donation **confirm** is verified
  payment webhook, not a `donation.confirm` human permission; `POST /donations/{id}/confirm`
  doesn't exist. 
- Financial `debit=credit`. 
- Duplicate payment webhook can't create duplicate income. 
- Refund `reversal` + correcting; `REFUND_EXCEEDS_CAPTURED`. 
- Event capacity concurrent safe. 
- One voter one valid ballot. 
- Deleted/suspended can't session. 
- Audit can't be modified. 
- Auditor read-only. 
- Moderator can't change membership; `membership_officer` can't post ledger. 
- Financial records not editable by ordinary admin. 
- Academic records only authorised admins. 
- Verification decision only authority. 
- Temporary elevated access `expires_at`. 
- Verification evidence never public. 

---

## 9. Role → permission overview

```mermaid
flowchart TD
  subgraph roles["Roles (16 seeded)"]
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
    VA["Verified Alumni"]
    PV["Public Visitor"]
  end

  subgraph identity["Identity & access"]
    P_ID[[user.* · session.revoke · identity.*]]
    P_ROLE[[role.manage · role.assign · role.view]]
    P_SET[[setting.manage · setting.view]]
    P_AUD[[audit.view · audit.export · security.event.view]]
  end

  subgraph membership["Membership & verification"]
    P_VER[[membership.review · membership.verify · verification.decide]]
    P_MEM[[membership.* · membership.view.own]]
    P_ACA[[academic.record.* · academic.* · department.manage · batch.manage]]
  end

  subgraph community["Community & messaging"]
    P_PRF[[profile.* · directory.* · block.manage]]
    P_POST[[post.* · comment.* · reaction.* · connection.*]]
    P_MSG[[message.send · message.delete.own · report.create]]
    P_MOD[[community.moderate · community.moderate.decide · moderate.posts · moderate.reports]]
    P_GRP[[group.* · community.group.create]]
  end

  subgraph career["Career & mentorship"]
    P_JOB[[job.* · company.manage · referral.create]]
    P_MEN[[mentorship.* · mentor.profile.manage]]
  end

  subgraph events["Events & chapters"]
    P_EVT[[event.*]]
    P_CHP[[chapter.*]]
  end

  subgraph finance["Finance · donations · scholarships"]
    P_LED[[finance.journal.* · finance.transaction.* · finance.expense.*]]
    P_FIN[[finance.account.* · finance.fund.* · finance.budget.* · finance.reconciliation.* · finance.period.*]]
    P_GIVE[[donation.* · pledge.* · fundraising.manage · scholarship.*]]
    P_MC[["maker-checker: created_by != approved_by"]]
  end

  subgraph governance["Governance & elections"]
    P_GOV[[governance.* · committee]]
    P_ELE[[election.* · nomination.*]]
    P_DIS[[complaint.* · disciplinary]]
  end

  subgraph content["CMS · recognition · communication"]
    P_CMS[[cms.* · cms.page.* · cms.article.* · cms.media.*]]
    P_REC[[achievement.* · recognition.* · nomination.* · award.manage]]
    P_NOT[[notification.* · announcement.* · newsletter.send · cms.announcement.manage]]
  end

  PO --> P_ID & P_ROLE & P_SET & P_AUD
  PO --> P_MEM & P_VER & P_ACA & P_PRF & P_POST & P_MSG & P_MOD & P_GRP
  PO --> P_JOB & P_MEN & P_EVT & P_CHP & P_LED & P_FIN & P_GIVE & P_MC
  PO --> P_GOV & P_ELE & P_DIS & P_CMS & P_REC & P_NOT

  SA --> P_ID & P_ROLE & P_SET & P_AUD & P_MEM & P_VER & P_ACA
  SA --> P_PRF & P_POST & P_MSG & P_MOD & P_GRP & P_JOB & P_MEN & P_EVT & P_CHP
  SA --> P_LED & P_FIN & P_GIVE & P_GOV & P_ELE & P_DIS & P_CMS & P_REC & P_NOT & P_MC

  AP --> P_MEM & P_GOV & P_ELE & P_MC & P_FIN & P_AUD & P_CMS & P_REC
  GS --> P_ID & P_MEM & P_ACA & P_GOV & P_NOT & P_CMS & P_MSG & P_POST & P_VER
  TR --> P_LED & P_FIN & P_GIVE & P_MC & P_AUD
  MO --> P_VER & P_MEM & P_ACA & P_ID
  DC --> P_ACA & P_VER & P_PRF & P_MOD & P_GRP & P_MEM
  DC -. scope .-> D_DEP["department_id assignment"]
  CC --> P_CHP & P_EVT & P_MOD & P_GRP
  CC -. scope .-> D_CHP["chapter_id assignment"]
  EM --> P_EVT
  FR --> P_LED & P_FIN & P_GIVE & P_AUD & P_MC
  FA --> P_LED & P_FIN & P_GIVE & P_MC & P_AUD
  CE --> P_CMS & P_REC & P_NOT
  CM --> P_MOD & P_POST & P_MSG & P_REC & P_EVT
  AU --> P_AUD & P_LED & P_FIN & P_GIVE & P_MEM & P_EVT & P_VER & P_GOV & P_ELE
  VA --> P_MEM & P_PRF & P_POST & P_MSG & P_JOB & P_MEN & P_EVT & P_CHP & P_GIVE & P_ELE
  VA --> P_REC & P_NOT & P_GOV & P_ACA
  PV --> D_PUB["public pages · explicitly-public directory · published events/chapters · guest donation/event per policy"]
```

**Diagram is directional; §4 tables are normative.** `user.*`, `membership.*`, `finance.*`,
`cms.*`, `event.*`, `chapter.*`, `election.*`, `nomination.*`, `report.*`, `audit.*` in
Mermaid are shorthand for permissions in §4, not seeded wildcards. Cells `G`,`S`,`O`,`C`,
`MC`,`RO`,`—` per §2.

---

## 10. Cross-document conflicts + reconciliation (baseline / sibling docs / checked-in foundation / framework docs; baseline wins per `docs/README`; nothing silently rewritten)

1. **Roles.** Baseline §4.1 (16 roles) canonical over baseline §5 legacy names + `Career
   Administrator`. PRD keys match §4.1. Checked-in scaffold has no roles seeded; docs/10
   `app/policies` vs repo + framework `policies/`. Baseline names `Content Administrator`,
   `Membership Administrator`, `Chapter Administrator`, `Moderator`, `Super Admin`,
   `President`, `Career Administrator`, `Verified Alumni`, `Public Visitor`. Alias map §1.
   `DEC-05`,`DEC-04`. **No new role invented.**
2. **Verification permission namespace.** `membership.*` (membership.md + AGENTS.md +
   PRD baseline name `membership.verify`) vs `verification.*` (openapi `x-permission`).
   Both listed. Recommended alias `membership.verify = verification.decide`;
   `membership.review = verification.review`; `membership.reassign = verification.assign`;
   `membership.escalate`, `membership.appeal.decide`, `membership.create`, `membership.resign`,
   `membership.approve`. `membership.approve`,`membership.verify`,`membership.review`. 
   No `membership.triage`. `verification.send`,`verification.notice`,`verification.verify`
   in sibling `docs/05-api/authentication.md` are **email-verification route names**, not
   alumni verification permissions; `verification.verify` can't alias `verification.decide`;
   `membership.verified_welcome`,`membership.verification_approved`,`membership.case_received`,
   `membership.info_requested`,`membership.expiry_reminder`,`membership.rejected`,
   `membership.renewed`,`membership.suspended`,`membership_resigned`,`membership_suspended`,
   `membership_activated`,`membership_reinstated`,`membership_reinstated`,`membership_verified`
   are **events / notification keys**, not permissions. `membership` `M1`,`M2`,`M3`,`M4`,
   `M5`,`M6`,`M7`,`M8`,`M9`,`M10`,`M11`,`M12`, `V1`…`V13`. 
3. **`finance.*`.** Baseline `finance.post`,`finance.approve`,`membership.verify`,
   `cms.publish`. Finance domain `finance.transaction.*`,`finance.journal? no domain
   journal`; `finance.refund.approve`, `finance.fund.*`, `finance.period.*`,
   `finance.budget.*`, `finance.account.*`, `finance.report.*`, `finance.posting_frozen`.
   Openapi `finance.journal.*`,`finance.expense.*`,`donation.refund`. Both listed. Alias
   map `finance.post→finance.transaction.create + finance.journal.create`;
   `finance.approve→finance.transaction.approve + finance.journal.approve +
   finance.expense.approve + finance.refund.approve` **(not automatically all; per-resource
   + `approval_policies` + `MC`.)** `finance.transaction.approve` `finance.transaction.review`
   `finance.transaction.submit` `finance.transaction.create`. `MAKER_CHECKER_VIOLATION` vs
   `MAKER_CHECKER_SELF_APPROVAL`. **Conflict** error name; recommend one centrally
   defined code. `UNBALANCED_ENTRY`,`LEDGER_UNBALANCED`. 
4. **CMS.** `cms.publish`,`cms.author`,`cms.review`,`cms.preview`. Openapi
   `cms.page.manage`,`cms.page.publish`,`cms.article.manage`,`cms.article.publish`,
   `cms.media.manage`,`cms.menu.manage`,`cms.homepage.manage`,`cms.seo.*`,`cms.view`,
   `cms.announcement.manage`. `content.publish` `PA-20-002`. Both; alias `content.publish→
   cms.publish`; `cms.page.publish`,`cms.article.publish` resource-specific. `elections.manage`
   in PRD permission examples is elections namespace not CMS. `announcement.*`, 
   `announcement.author`,`announcement.publish`,`cms.announcement.manage`,`chapter.announce`,
   `content.publish`. Conflict. 
5. **Chapters.** `chapter.manage` openapi `x-permission`, `chapter` domain discrete
   permissions `chapter.request`,`chapter.approve`,`chapter.membership.approve`,
   `chapter.membership.remove`,`chapter.leadership.manage`,`chapter.announce`,
   `chapter.archive`,`chapter.suspend`,`chapter.reinstate`,`chapter.join`,`chapter.view`,
   `chapter.request`, `chapter` `merge`. Recommend discrete seeding + `chapter.manage`
   bundle alias **explicitly expanding `role_permissions` rows**; no wildcard eval. 
   Conflict `chapter.manage`. `CC`,`DC`,`EM`,`PO`,`SA`,`GS`,`AP`,`TR`,`FR`,`CM`,`CE`,`AU`,
   `VA`,`PV`,`MO`. `scope`. 
6. **Community + messaging.** `community.*` + `post.*`+`comment.*`+`reaction.*`+
   `connection.*`+`group.*`+`message.*`+`moderate.*` + `report.*`. Conflicts listed;
   canonical API `x-permission`; alias `community.connect`,`community.post`,
   `community.moderate`,`community.moderate.decide`,`community.group.create`,
   `community.profile.inspect`,`community.profile.correct`. `block.manage`. 
7. **Careers.** `career.*` vs `job.*`. `career.job.manage`,`career.job.moderate`,
   `career.apply`,`career.application.review`,`career.application.decide`,
   `career.recruiter.verify`,`career.content.manage`,`career.offer`. `job.create`,
   `job.update`,`job.publish`,`job.apply`,`job.application.review`,`company.manage`,
   `referral.create`. `Career Administrator`. `job.publish` vs `career.job.moderate`. 
   Conflicts. 
8. **Events.** `event.*`. `event.registration.manage`,`event.manage.global`,`event.view`,
   `events.manage`,`ticketing.register`,`event.checkin`,`event.certificate.issue`, 
   `event.attendee.export`,`event.refund.override`,`event.media.manage`,`event.cancel`, 
   `event.create`,`event.update`,`event.publish`,`event.register`,`event.registration.view`. 
   Checked-in openapi doesn't include `event.registration.manage`,`event.manage.global`,
   `event.view`. Conflicts noted; no invented permission unless contract updated. 
9. **Recognition.** `achievement.*` + `recognition.achievement.*`. `nomination.*`
   recognition vs election. `nomination` `award`. `award.manage`. `nomination.decide`. 
   `recognition.achievement_review`,`recognition.achievement_approved`, 
   `recognition.achievement_review` in sibling data-ownership are **shorthand or events**;
   correct canonical `recognition.achievement.review`, event `recognition.achievement_approved`. 
   `recognition.achievement` `recognition.achievement.manage`. Conflicts. 
10. **Elections + governance.** `election.*`,`governance.election.*`,`nomination.*`,
    `elections.manage`,`election.submit_ballot`,`governance.electorate.view`, 
    `governance.tenure.backdate`. Conflicts. `nomination` recognition vs election. 
    `nomination.decide`. `ELECTION`. `ElectionPublished`. `election` `reissue`. 
11. **Notifications.** `notification.*`,`announcement.*`,`cms.announcement.manage`,
    `chapter.announce`,`newsletter.send`, `announcement.author`,`announcement.publish`,
    `content.publish`. `DEC-10` conflict inside notifications sibling vs baseline `DEC-10`;
    `DEC-10` `provisional`. Canonical conflict resolution §4.17. `notification` 
    `template`,`delivery`. `email_suppressions`. `marketing_email`. `mandatory`. 
12. **Scholarships shorthand.** `scholarship.*`. Canonical discrete `scholarship.manage`,
    `scholarship.apply`,`scholarship.review`,`scholarship.award`,`scholarship.disburse`,
    `scholarship.application.view`,`scholarship.award.view`. **No invented
    `scholarship.view`.** 
13. **Consent storage.** Checked-in `user_consents` uses `consent_key`, `policy_version`,
    `granted`, `granted_at`, `withdrawn_at`, `UNIQUE(user_id,consent_key)`; identity
    BR-IDN-015 says `consent_type`, append-only grant+withdraw history; 
    `docs/05-api/authentication.md` §3 says immutable `consents`, type + policy version +
    timestamp + IP; sibling uses `consent_reference`,`story_consent`,`consent_confirmed`,
    `media_album_items.consent_confirmed`. **Conflict.** Privacy doc `privacy-policy-
    requirements.md` reconciles; implement additive `user_consents` event history; don't
    pretend scaffold `UNIQUE(user_id,consent_key)` already satisfies append-only. 
    Consent keys listed §3.5 not complete legal list; `DEC-11`. 
14. **Chapter scope.** Checked-in `role_assignments.scope_type` `global|department`;
    no `chapter_id`; `models.ScopeChapter`. Baseline §4.3 + PA-13 + chapters BR-CHP-007
    + testing-strategy `chapter(CA)`,`chapter(BD)`. **Conflict.** ADR-007 says `chapter`
    but checked-in migration doesn't. `identity` §2 says `role_assignments` scope; 
    chapters say chapter. §3.1 target. 
15. **Role assignment `revoked_at`.** Checked-in has no `revoked_at`; revocation delete
    row / `expires_at=now`. Identity BR-IDN-024 mentions `revoked_at`. Revocation
    auditing + cache invalidation `RoleRevoked`. **Conflict.** 
16. **Audit storage.** ERD `audit_logs` `auditable_type`,`auditable_id`,`before_values`,
    `after_values`,`hash_previous`,`hash_current`,`request_id`,`occurred_at`,`actor_id`
    int64; `auditable_id` UUID vs `users.id` int64 targets; scaffold doesn't create
    `audit_logs` in printed checked-in migrations read; implement. `audit_logs`
    `auditable_id` can't hold user int64 if column UUID; use auditable_type `user` +
    `user_ref` additive or nullable UUID + `actor_id` int64; flag. Schema-spec printed
    excerpts don't render `audit_logs`, but domain + ERD require. `user_security_events`
    separate `user_security_events` checked-in. 
17. **Framework vs baseline.** Framework `auth.Ability`, not invented `auth.Result`;
    `policies/`; `app/` vs top-level; `docs/10-ai-development` `app/domains`,`app/policies`
    vs checked-in `app/app`,`handlers`,`models`,`services`,`bootstrap`; module `app`;
    `go.laravel.com` v0.2.0. Baseline frontend Next.js superseded by React+Inertia
    (baseline §5.2 final); `docs/01` Next mention superseded. Baseline MVP/phase words
    in `requierments.md` intro are baseline-overridden by frozen "no MVP" clause; our
    docs no MVP/phase. Baseline `never invent` honored. **Rate-limiting** framework
    `middleware.Throttle*`, token bucket; no invented middleware names. **Signed URLs**
    `middleware.ValidateSignature`, `urls.*`, `storage.TemporaryURL`. **Session**
    `database` server-side; `Regenerate`,`Invalidate`,`Destroy`; `auth.Logout`; `CSRF`
    `ValidateCSRFToken`. **Encryption** `crypt`; `APP_KEY`,`APP_PREVIOUS_KEYS`;
    `APP_CIPHER`. **MFA** application-level; `crypt.Encrypted`. 
18. **Roles `requires_mfa`, `user_mfa_methods`, `user_login_attempts`, 
    `account_recovery_requests`, `personal_access_tokens`, `data_export_requests`,
    `account_deletion_requests`, `user_consents` history, `role_permissions` seeding,
    `system_settings`.** Checked-in scaffold has only `role_assignments`,`role_permissions`,
    `roles`,`permissions`,`user_security_events`,`user_consents`,`users`. Additive
    migrations needed. Not claimed as currently in repo. 
19. **Checked-in membership stub.** `models.MembershipStatus` `active/suspended/cancelled/
    expired`, `MembershipCard*`, `Verification*`, `MembershipType`, etc. vs full
    membership.md. Target, not currently implemented. 

---

## 11. Security boundaries no permission overrides

- **Verification evidence never in public profile boundary** (baseline §13.2; BR-MEM-008;
  membership §6; `media_assets.visibility=confidential`; `verification_evidence`;
  `academic_documents`; `student_identifier`,`national_id`, `transcript`,`certificate`,
  `student_id`,`photo`,`checksum`,`evidence`, `manual_reference`, `uploaded_at`, `kind`,
  `evidence_type`, `retention`, `signed`, `download`, `source`. `academic_record_sources`.
  Public `profile`,`directory`,`cms`,`search`,`notification`,`report`,`event`,`chapter`,
  `community`,`campaign`,`featured`,`story`,`success_story`, `public_slug`, `headline`,
  `bio`, `avatar`, `employment`, `education`, `skills`, `links`, `achievements`, `claims`
  can't embed. Public profile only explicitly-`public` fields + `directory_publication`
  + `active` + `display_name`. `CONSENT` for `public` fields doesn't include verification
  evidence. `private` member data only owner + `community.profile.inspect` (audited); 
  `verification` evidence only `applicant`, `assigned_reviewer`, `membership.review`,
  `membership.verify`, `auditor`, account recovery evidence purge, verification-authority
  reassignment. `audit`. 
- **`private` + `confidential`.** Contact `email_contact`,`phone`,`exact_address`, 
  `postal_address`,`date_of_birth`, `user.email`,`user.phone`, `academic`,`evidence`, 
  `message`,`complaint`,`disciplinary`,`election`,`finance`, `password`,`MFA`,`session`,
  `token`, `payment`, `card`, `secrets`. 
- **Finance posted.** `posted` immutable; corrections reversal+correcting; `MC`; no
  `finance.*.edit`; no secrets; `POSTED_ENTRY_IMMUTABLE`; `retention`. 
- **Audit.** `append-only`; `hash chain`; `seals`; `retention`; no `audit.mutate`. 
- **Election.** `ballot` `ballot_selections` no voter; `receipt` only voting; no vote
  choices in logs; `results`,`retention`. 
- **Suspended/deleted/deceased/expired/rejected.** session revocation; `revoked_at`;
  `MembershipSuspended`,`MembershipRevoked`,`MembershipResigned`,`MemberRecordedDeceased`,
  `UserSuspended`,`UserDeleted`,`AccountDeletion`, `membership.view.own`. 
- **Scope + grant.** can't claim scope; can't forge `role_assignments`; `granted_by`
  server-set; `expires_at`,`starts_at` server-enforced; `role.assign`,`role.manage` can't
  escalate; `role_permissions`. 
- **Sensitive data exceptions require separate permission + `audit`.** 

---

## 12. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-22 users, roles, permissions, configurations | §1, §4.1, §4.21; `roles`,`permissions`,`role_permissions`,`role_assignments`,`system_settings`; `role.view`,`role.manage`,`role.assign`,`setting.view`,`setting.manage`,`user.*`; `identity`. |
| PA-22 administrative approvals | §3.3.8 `approvals`,`approval_policies`, `approvable_type`, `MC`; `governance.manage`, `finance.*`. |
| PA-24 security logs, administrative logs, audit trails | §3.6 `user_security_events`,`audit_logs`,`audit_log_seals`, `audit.view`,`audit.export`,`security.event.view`, `hash_previous`,`hash_current`, `request_id`, `approval_reference`, `PA-24-005`,`PA-24-006`. |
| PA-24-006 denied privileged | §3.7. `audit` `refusal`. |
| PA-02 identity; `MFA`; session revocation; security event history; recovery; registration never grants verified | §3.5 `MFA`, §3.4 `session`, §4.1, `docs/05-api/authentication`, `BR-IDN-*`. `session.revoke`. `identity.*`. `CONSENT`. `password`,`verification`,`recovery`. |
| PA-03 academic registry; data ownership rule 1; scoped academic admins; department extensibility | §3.1, §4.2, `department`,`batch`,`academic`, `DC`, `MO`, `SA`, `PO`, `DEC-05`. `CSE`,`CSIT`. |
| PA-04 verification evidence, review, approval, rejection, appeals; reviewer identity; no scraping; audit | §4.3 `membership.*`,`verification.*`, `verification_evidence`, `evidence_type`, `checksum`, `confidential`, `SKIP LOCKED`, `DUPLICATE`, `SELF`, `APPEAL`. `DEC-04`. |
| PA-05 membership, cards, renewal, suspension, reinstatement, rejected, expired, suspended, resigned, deceased, revoked; `membership_history`. | §4.4 `membership.*`, `membership_cards`,`membership_types`, `alumni_id`, `membership_number`, `DEC-01`,`DEC-02`,`DEC-03`. |
| PA-06 profiles; field-level visibility; contact private; member-managed; `DEC-11`. | §4.5 `profile.*`, `profile_visibility_settings`, `visibility.Apply`. NFR-14. |
| PA-07 directory search/filter/sort/pagination/saved; privacy; `DEC-11`. | §4.5 `directory.search`, `directory.saved.manage`, `profile`, `BR-COM`. `PV`,`VA`,`C`. |
| PA-08 connections, feed, posts, reactions, comments, sharing, mentions, hashtags, groups, block, reports, spam, moderation. | §4.6 `connection.*`,`post.*`,`comment.*`,`reaction.*`,`report.*`,`community.*`,`group.*`,`moderate.posts`,`moderate.reports`. `RATE`. |
| PA-09 messaging, attachments, conversation authorization, reporting, moderation, retention, block. | §4.7 `message.*`,`report.*`,`conversation_members`. `BR-COM`. |
| PA-10 careers; recruiter; retention `BR-CAR-014`. | §4.8 `job.*`,`career.*`,`company.manage`,`referral.create`,`recruiter`. |
| PA-11 mentorship; matching; sessions; programme; student + alumni-to-alumni. | §4.11 `mentorship.*`,`mentor.profile.manage`. |
| PA-12 events; registration; ticketing; attendance; QR check-in; capacity; waitlist; cancellation; refunds; certificates; feedback; galleries. | §4.10 `event.*`. `Idempotency`. |
| PA-13 chapters; leadership; membership; events; announcements; discussions; financial reporting; scope; `chapter.*`. | §4.9 `chapter.*`, `finance.report.chapter`. `CC`. `scope`. `role_assignments`. `DEC`. |
| PA-14 finance; accounts; budgets; ledger; expenses; reports; `INV`; `MC`. | §4.12 `finance.*`. |
| PA-15 donations; campaigns; contributions; receipts; refunds; `DEC-06`. | §4.13 `donation.*`. `DonationReceipt`. |
| PA-16 fundraising; campaign targets; pledges; reconciliation. | §4.13 `pledge.*`,`fundraising.manage`,`finance.reconciliation.*`,`fundraising_goals`. |
| PA-17 scholarships; eligibility; applications; awards; disburse; restricted funds. | §4.14 `scholarship.*`. |
| PA-18 recognition; achievements; awards; nominations; review; success stories; featured; consent. | §4.15 `achievement.*`,`recognition.*`,`nomination.*`,`award.manage`, `success_stories`,`featured_profiles`. `BR-REC`. |
| PA-19 governance; committees; elections; meetings; resolutions; complaints; disciplinary; administrative approvals. | §4.18, §4.19 `governance.*`,`election.*`,`nomination.*`,`complaint.*`, `meeting`,`minutes`,`resolution`,`disciplinary`. `DEC-09`. |
| PA-20 CMS; pages; articles; menus; revisions; media; scheduled; review; SEO; legal; homepage; announcements. | §4.16 `cms.*`. `BR-CMS`. `BR-MED`. `CONSENT`. |
| PA-21 communication; email; in-app; newsletter; templates; preferences; announcements; delivery logs; retention. | §4.17 `notification.*`,`announcement.*`,`newsletter.send`,`cms.announcement.manage`,`chapter.announce`. `BR-NOT`. `CONSENT`. |
| PA-23 analytics; reports; exports; `report_exports`; scope; personal data. | §4.20 `report.*`, `finance.report.*`, `event.attendee.export`, `audit.*`. `PA-23-004`. `RATE`. |
| PA-25 integration; payment; webhook; provider; reconciliation; academic verification; `PaymentProvider`. | §4.21 webhooks; `payment_webhook_events`,`payment_intents`,`payment_transactions`,`payment_refunds`,`reconciliations`,`idempotency_keys`,`exchange_rates`; `WEBHOOK_SIGNATURE_INVALID`,`DUPLICATE_PAYMENT_EVENT`. `DEC-12`. |
| PA-26 platform ops; monitoring; backup; recovery; deployment; outbox; schedule. | §4.21 `outbox`,`schedule`, `monitoring`, `backup`, `recovery`, `docs/09-operations`. `session`,`retention`. |
| NFR-01..NFR-15 relevant: NFR-06 security (OWASP ASVS; CSRF; XSS; SQLi; rate; upload; session; MFA; secrets; audit; dependency; encryption; private storage); NFR-14 field-level privacy; NFR-07 transactional; NFR-08 backup audit; NFR-11 scaling; NFR-12 maintainability; NFR-13 SEO can't leak; NFR-10; `DEC`. | §3, §4; `threat-model.md`. |
| Baseline §4.2 permission examples `view public profiles`, `edit own profile`, `review verification`, `manage membership`, `view financial reports`, `post financial transactions`, `approve financial transactions`, `manage users`, `membership.verify`, `finance.post`, `finance.approve`, `membership.verify`, `cms.publish`, `chapter.manage`, `moderate.posts`, `elections.manage`. | Shorthand in baseline `4.2`; canonical permissions §4. Conflicts §10. `profile.view`, `profile.update.own`, `verification.review`,`membership.manage`, `finance.report.view`, `finance.transaction.create`, `finance.transaction.approve`, `user.*`. `MC`. |
| Baseline §4.3 + §4.4 + §4.5 `role inheritance`, `department scope`, `chapter scope`, `resource ownership`, `separation of duties`, `administrative audit`, `temporary elevated access with expiry`, `role_assignments`, `scope_type`, `starts_at`,`expires_at`,`granted_by`, `DEC-05`. | §3. `role_permissions`. `RoleAssigned`. |
| Baseline §13 `Security`, `Privacy`, `Compliance`; `NFR-06`. `privacy-policy-requirements.md`, `threat-model.md`. | §3, §11. |
| `DEC-xx (provisional)` all baseline §18 `DEC-01..12`. | §1.1, §7. No invented policy. **Legal review** `privacy-policy-requirements.md`. |
