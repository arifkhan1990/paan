# PAAN — Product Requirements Document (Master)

Primeasia Alumni Network (PAAN) · Primeasia University CSE & CSIT Alumni Association
Product scope: **complete agreed scope, single delivery scope**. No MVP, no phase-based
delivery.

Sources of truth, in order:

1. [`../../requierments.md`](../../requierments.md) — frozen product/architecture baseline.
2. [`../README.md`](../README.md) — document index, traceability rules, non-negotiable
   technical conventions.
3. This document — consolidated requirements.
4. [`functional-requirements.md`](functional-requirements.md) — testable shall statements.

### ID conventions used in this document

| ID form | Meaning |
| --- | --- |
| `PA-01` … `PA-26` | Functional module (baseline §2.1, verbatim). |
| `PA-01-001` … `PA-01-008` | Sub-requirement, **verbatim from the baseline**. |
| `PA-xx-0nn` (other modules) | Sub-requirement **allocated by this specification set**, derived from the baseline's bullet lists for that module. Numbering is stable once published; new numbers are appended, never reused. |
| `NFR-01` … `NFR-15` | Non-functional requirement (baseline §12, verbatim). |
| `DEC-01` … `DEC-12` | Provisional association policy decision (baseline §18, verbatim). Always rendered as `DEC-xx (provisional)`. |
| `PV-01` … `PV-10` | Product principle ([`product-vision.md`](product-vision.md)). |
| `ADR-001` … `ADR-012` | Architecture decision ([`../02-architecture/architecture-decisions.md`](../02-architecture/architecture-decisions.md)). |

---

## 1. Product summary

PAAN is an association-owned, multi-department-capable alumni management and engagement
platform for Primeasia University's CSE and CSIT alumni, built to expand to further
departments by data, not by redesign.

Three experiences, one backend:

| Experience | Audience | Purpose |
| --- | --- | --- |
| **Public website** | Anyone | Institutional presence, approved alumni discovery, news, events, chapters, membership information, policy documents |
| **Member portal** | Verified alumni, student mentees | Profile and privacy control, directory, networking, messaging, careers, mentorship, events, chapters, giving, membership card |
| **Administration console** | Association leadership, coordinators, moderators, auditors, operators | Verification, academic registry, membership, CMS, events, chapters, careers, mentorship, finance, governance, reporting, RBAC, audit |

## 2. Foundation decisions (confirmed, not open)

| Foundation | Final decision |
| --- | --- |
| Platform ownership | Independent Alumni Association |
| Initial academic scope | CSE & CSIT |
| Future expansion | Multiple departments (same university) |
| Verification | Association manual verification + authorised academic records |
| Public access | Public website |
| Private access | Verified alumni portal |
| Finance | Full finance, donations and fundraising |
| Delivery | Complete platform, single delivery scope |
| Backend | Laravel Go (`go.laravel.com` v0.2.0), Go 1.27, module `app` |
| Frontend | React 19 + Inertia v3 + TypeScript + Tailwind CSS v4 |
| Architecture | Modular monolith + DDD boundaries + API-first integration (ADR-001) |
| Tenancy | Multi-department capable, **not** multi-university SaaS |

Two foundation decisions refuse certain shapes outright:

- **No MVP, no phases.** The requirement priorities below are importance, not a delivery
  sequence. The only internal sequencing artifact is the development order in
  [`../02-architecture/system-architecture.md`](../02-architecture/system-architecture.md) §8.
- **Registration never grants verified status** (PV-01, PA-02).

## 3. Actors and roles

Sixteen system roles are seeded data, not code (ADR-007). Authorization = role + scope
(department / chapter) + resource ownership, deny by default.

| Role key | Role | Scope dimension |
| --- | --- | --- |
| `platform_owner` | Platform Owner | Platform configuration |
| `super_administrator` | Super Administrator | System administration |
| `association_president` | Association President | Association governance |
| `general_secretary` | General Secretary | Membership and administration |
| `treasurer` | Treasurer | Financial administration |
| `membership_officer` | Membership Officer | Alumni verification |
| `department_coordinator` | Department Coordinator | Assigned department(s) |
| `chapter_coordinator` | Chapter Coordinator | Assigned chapter(s) |
| `event_manager` | Event Manager | Event operations |
| `finance_reviewer` | Finance Reviewer | Financial review |
| `finance_approver` | Finance Approver | Financial approval |
| `content_editor` | Content Editor | CMS |
| `community_moderator` | Community Moderator | Community |
| `auditor` | Auditor | Read-only finance and audit |
| `verified_alumni` | Verified Alumni | Own record, member portal |
| `public_visitor` | Public Visitor | Public website |

Permission strings are namespaced (`membership.verify`, `finance.post`, `finance.approve`,
`elections.manage`, …) and seeded into the `permissions` table. The full matrix lives in
[`../07-security/access-control.md`](../07-security/access-control.md). Two rules are
non-negotiable here:

1. **Maker-checker.** A user who prepared a financial transaction cannot be the approver of
   that same transaction (baseline §4.2).
2. **Office does not confer data access.** President or Super Administrator status does not
   grant sight of every member's private fields.

## 4. Module registry and priorities

Priority convention (baseline §2): **P0** = mandatory for core operation; **P1** = important
capability of the complete product; **P2** = advanced capability that remains in approved
scope. Priorities are requirement importance only.

| ID | Domain | Functional scope | Priority |
| --- | --- | --- | --- |
| PA-01 | Public website | Homepage, pages, news, gallery, SEO | P0 |
| PA-02 | Identity | Registration, login, recovery, MFA | P0 |
| PA-03 | Academic registry | University, department, degree, batch, academic records | P0 |
| PA-04 | Verification | Evidence, review, approval, rejection, appeals | P0 |
| PA-05 | Membership | Membership status, cards, renewals, suspension | P0 |
| PA-06 | Alumni profiles | Personal, academic and professional profiles | P0 |
| PA-07 | Directory | Search, filtering, privacy and discovery | P0 |
| PA-08 | Networking | Connections, feeds, posts, reactions, comments | P1 |
| PA-09 | Messaging | Conversations, messages, attachments, moderation | P1 |
| PA-10 | Careers | Companies, vacancies, applications, referrals | P1 |
| PA-11 | Mentorship | Mentors, matching, sessions and programmes | P1 |
| PA-12 | Events | Events, tickets, registrations, attendance | P1 |
| PA-13 | Chapters | Country/city chapters, leadership, membership | P1 |
| PA-14 | Finance | Accounts, budgets, ledgers, expenses and reports | P0 |
| PA-15 | Donations | Campaigns, contributions, receipts and refunds | P0 |
| PA-16 | Fundraising | Campaign targets, pledges and reconciliation | P1 |
| PA-17 | Scholarships | Programmes, eligibility, applications and awards | P2 |
| PA-18 | Recognition | Alumni achievements, awards and nominations | P2 |
| PA-19 | Governance | Committees, elections, meetings and resolutions | P1 |
| PA-20 | CMS | Pages, articles, menus, revisions and media | P1 |
| PA-21 | Communication | Email, notifications, newsletters and templates | P1 |
| PA-22 | Administration | Users, roles, permissions and configurations | P0 |
| PA-23 | Analytics | Membership, engagement, finance and programme reports | P1 |
| PA-24 | Audit | Security logs, administrative logs and audit trails | P0 |
| PA-25 | Integration | Payment, email, academic verification and external APIs | P0 |
| PA-26 | Platform operations | Monitoring, backup, recovery and deployment | P0 |

Priority rationale (allocated by this specification; the baseline does not assign
priorities):

- **P0:** the platform is either untrustworthy or non-functional without it — public
  presence, identity, academic registry, verification, membership, profiles, directory,
  full finance, donations, administration, audit, integrations, operations.
- **P1:** the complete product's engagement and governance value — community, messaging,
  careers, mentorship, events, chapters, fundraising, governance, CMS, communication,
  analytics.
- **P2:** advanced capability that depends on association policy and richer data —
  scholarships, recognition/awards.

## 5. Requirements by domain

The requirement body below is the module-level inventory with the business rules that must
not be lost. Full testable statements, acceptance conditions, and per-requirement error
behaviour are in [`functional-requirements.md`](functional-requirements.md).

### PA-01 — Public Website (P0)

| ID | Requirement |
| --- | --- |
| PA-01-001 | Homepage must be editable through CMS. |
| PA-01-002 | Public pages must support SEO metadata. |
| PA-01-003 | News and announcements must support draft, review and publishing. |
| PA-01-004 | Public alumni profiles must only show explicitly approved fields. |
| PA-01-005 | Events must support upcoming, completed and cancelled states. |
| PA-01-006 | Gallery must support albums and image metadata. |
| PA-01-007 | Website must be responsive and accessible. |
| PA-01-008 | Public content must support social sharing metadata. |

Routes are fixed by the baseline (§10.2): `/`, `/about`, `/about/mission`, `/leadership`,
`/alumni`, `/distinguished-alumni`, `/news`, `/news/{slug}`, `/events`, `/events/{slug}`,
`/chapters`, `/chapters/{slug}`, `/gallery`, `/membership`, `/contact`, `/privacy`,
`/terms`. Server-rendered for crawlers (NFR-13). Public alumni output is an allow-list
projection (PV-02).

### PA-02 — Identity & Authentication (P0)

Scope: email-based registration; email verification; secure login/logout; password reset;
optional Google OAuth; MFA for privileged accounts; session management; login throttling;
account lockout policy; account recovery; active session revocation; security event history.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-02-001 | Account creation is email-based and always produces an unverified account | Registration must not automatically grant verified alumni access |
| PA-02-002 | Email ownership must be proven before the account can start a verification case | Token single-use, time-boxed |
| PA-02-003 | Authentication must use secure session handling with rotation on privilege change | Session ID and CSRF token rotate on login/logout |
| PA-02-004 | Password reset must use a single-use, time-boxed token and revoke other sessions on completion | — |
| PA-02-005 | Google OAuth, when enabled, must still require PAAN verification | DEC-xx-dependent; baseline lists it as optional |
| PA-02-006 | Privileged roles must be able to enrol a second factor | MFA mandatory for administrative roles by policy |
| PA-02-007 | Login attempts must be throttled per account and per IP | Framework rate limiter; `429` with `Retry-After` |
| PA-02-008 | Sessions must be revocable individually and in bulk | "Sign out everywhere" |
| PA-02-009 | Security events (login, failed login, lockout, MFA change, password change, session revoke) must be recorded | `user_security_events`, visible to the member, retained per policy |
| PA-02-010 | Account recovery must not bypass verification | Recovering an account restores access, not status |
| PA-02-011 | Suspended or deleted accounts must lose active sessions immediately | Middleware rejects at request time, not at next login |

### PA-03 — Academic Registry (P0)

Central registry hierarchy: **University → Faculty → Department → Degree programme →
Academic session → Admission cohort → Batch → Graduation year → Academic record →
Student identifier → Verification source**.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-03-001 | Department must be a database entity with an active/inactive lifecycle | Department-কে hardcoded enum হিসেবে তৈরি করা যাবে না |
| PA-03-002 | Degree programmes belong to a department and carry a level and duration | — |
| PA-03-003 | Academic batches and graduation years must be separate attributes | একই graduation year-এ একাধিক admission batch থাকতে পারে |
| PA-03-004 | An academic record links one user to one programme/cohort/batch with a student identifier | Unique per (department, programme, student identifier) |
| PA-03-005 | Academic records may only be created or amended by authorised academic/membership administrators | Data ownership rule 1 |
| PA-03-006 | Every academic record carries its source (`academic_record_sources`) | `self_declared`, `document`, `university_authorised`, `association_archive` |
| PA-03-007 | Supporting academic documents are private objects with controlled access | Separate access boundary from the public profile |
| PA-03-008 | Adding a new department must require data changes only | No code branch per department (PV-07) |

### PA-04 — Alumni Verification (P0)

Each verification case holds: applicant identity, academic information, submitted evidence,
verification source, assigned reviewer, review notes, decision, decision timestamp, appeal
history, audit history. Reviewer identity is stored for **every** decision.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-04-001 | A case is created only for an email-verified account | — |
| PA-04-002 | Evidence must be typed, stored privately, and access-logged | — |
| PA-04-003 | A decision requires a named reviewer and a recorded reason | Rejection must contain a reason |
| PA-04-004 | Only an authorised verification authority may decide | DEC-04 (provisional) |
| PA-04-005 | Rejection must allow resubmission without losing prior history | `verification_reviews` append-only |
| PA-04-006 | Duplicate academic identity must be detected and flagged, never auto-merged | Identity conflict is a reviewable state |
| PA-04-007 | Appeals must be recorded and decidable by a reviewer who did not take the original decision | — |
| PA-04-008 | No unauthorised scraping or unofficial academic database access | Evidence sources are declared and auditable |

### PA-05 — Membership (P0)

Membership status and user account status are **separate**. Suspending a membership must not
delete the account, its audit history, or association records.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-05-001 | Membership becomes `active` only on an approved verification decision | PV-01 |
| PA-05-002 | Membership types are configurable data (`membership_types`) | DEC-01, DEC-02 (provisional) |
| PA-05-003 | Each active member receives a permanent, unique Alumni ID | DEC-03 (provisional) |
| PA-05-004 | A digital membership card is generated from verified data and the current membership term | Verifiable (QR/opaque token) |
| PA-05-005 | Renewal, lapse, suspension, reinstatement, and deceased/inactive recording are explicit transitions | Each emits an event and writes `membership_history` |
| PA-05-006 | Suspension revokes member-only access at request time | Access control reads membership state |
| PA-05-007 | Duplicate account detection runs at registration and at verification | Flagged, not merged |
| PA-05-008 | Membership history is append-only | Who, when, why |

### PA-06 — Alumni Profiles (P0)

Sections: basic identity, profile photo, biography, academic background, professional
experience, current organisation, industry, skills, certifications, higher education,
professional links, country and city, achievements, mentorship availability.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-06-001 | Every profile field carries one visibility level | `public` \| `verified_members` \| `connections` \| `private` |
| PA-06-002 | Email, phone, and exact residential address default to `private` and are never published by the directory | Baseline §2.2 PA-06 |
| PA-06-003 | Professional information is managed by the member; academic information is registry-owned | Data ownership rules 1–2 |
| PA-06-004 | Profile completion indicator must be computed from mandatory + recommended sections | Explainable to the member |
| PA-06-005 | Visibility changes must take effect in directory and public projections immediately | Cache invalidation on `ProfileUpdated` |
| PA-06-006 | A verification document is never a profile field and is never exposed through profile APIs | Baseline §13.2 |

### PA-07 — Directory (P0)

Search and filter on: name, graduation year, batch, department, degree, country, city,
current company, industry, job title, skills, expertise, higher education, entrepreneurship;
plus advanced filtering, sorting, pagination, saved alumni, connection requests, and
privacy-aware visibility.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-07-001 | Directory results must contain only fields whose visibility permits the caller | Computed server-side per viewer |
| PA-07-002 | The public directory (`/alumni`) shows only `public` fields of verified members | PA-01-004 |
| PA-07-003 | Member directory search requires an authenticated verified session | — |
| PA-07-004 | Filters must be index-backed; deep pagination uses cursor pagination where needed | NFR-02 |
| PA-07-005 | Saved alumni are private to the saving member | — |
| PA-07-006 | Search must respect blocked members and privacy withdrawals | `ProfileUpdated` invalidates projections |

### PA-08 — Networking (P1)

Connections and connection lifecycle, activity feed, posts (text/image), comments,
reactions, sharing, mentions, hashtags, community groups (department, batch, chapter),
moderation, blocking, spam controls, reporting.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-08-001 | Connection requests have explicit states (`pending`, `accepted`, `declined`, `withdrawn`, `blocked`) | No silent accept |
| PA-08-002 | `connections` visibility only resolves for accepted connections | — |
| PA-08-003 | Posts and comments must be moderatable with a recorded reason | — |
| PA-08-004 | Members can block another member; blocking removes mutual visibility and messaging | — |
| PA-08-005 | Reporting must feed the moderation queue with reporter, target, reason, and state | — |
| PA-08-006 | Mentions and hashtags must resolve to real entities, never to raw HTML | Output encoding |

### PA-09 — Messaging (P1)

Conversations, participants, messages, attachments, reports.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-09-001 | Only conversation participants may read or write a conversation | Participant authorization per request |
| PA-09-002 | Attachments are private objects served via authorised, time-limited access | Signed/temporary URLs |
| PA-09-003 | Abuse reports have a workflow ending in a recorded moderation decision | — |
| PA-09-004 | Blocking prevents new conversations and delivery | — |
| PA-09-005 | Message retention follows the association's retention policy | Policy value, not hardcoded |

### PA-10 — Careers (P1)

Entities: company, organisation, job, job category, application, referral, internship,
recruitment campaign. Separate permissions and retention policies for job posting and
applications.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-10-001 | Only verified members (or authorised career administrators) may publish a vacancy | Moderation gate on first post |
| PA-10-002 | A vacancy has a lifecycle: `draft → published → closed/expired → archived` | Expiry driven by `date.Now(ctx)` |
| PA-10-003 | Applications are visible to the applicant and the posting organisation's authorised contact | Never to unrelated members |
| PA-10-004 | Application status transitions are explicit and notify the applicant | — |
| PA-10-005 | Referrals must record referrer, referee, vacancy, and outcome | — |
| PA-10-006 | Applicant data is purged or anonymised per the retention policy after closure | — |

### PA-11 — Mentorship (P1)

Entities: mentor profile, mentee profile, mentorship programme, mentorship request, matching
record, session, session feedback, programme outcome. Supports **student→alumni** and
**alumni→alumni** mentorship.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-11-001 | Mentors declare expertise, capacity, and availability | Capacity enforced |
| PA-11-002 | Requests have states and require mentor (or programme manager) approval | — |
| PA-11-003 | A match records the matching criteria used | Explainable pairing |
| PA-11-004 | Sessions record schedule, meeting link, goals, milestones, and feedback | — |
| PA-11-005 | Programme outcomes are recorded per match | Reporting input |
| PA-11-006 | Mentorship history survives programme closure | — |

### PA-12 — Events (P1)

Draft/publish, registration window, ticket types, capacity, guest registration, waitlist,
payment status, QR attendance, cancellation, refund, feedback, certificates, reports,
announcements, galleries.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-12-001 | Event lifecycle: `draft → published → registration_open → registration_closed → completed`, plus `cancelled`, `archived` | Explicit transitions |
| PA-12-002 | Capacity must hold under concurrent registration | Database-level enforcement, not read-then-write |
| PA-12-003 | Waitlist promotion is ordered, automatic, and notified | — |
| PA-12-004 | Paid registration confirms only on verified provider notification | Payment success redirect is not confirmation |
| PA-12-005 | QR credentials are unique per registration, single-use, and revocable | Check-in validates signature + state |
| PA-12-006 | Cancellation refunds according to the event's policy and posts ledger entries | — |
| PA-12-007 | Feedback is accepted only from attendees after completion | — |
| PA-12-008 | Certificates are generated from attendance records | — |

### PA-13 — Chapters (P1)

Country/city chapters, chapter executive committee, membership, announcements, events,
financial reporting, performance analytics, management, membership requests.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-13-001 | A chapter is scoped to country and optionally city, with a lifecycle (`proposed`, `active`, `suspended`, `archived`) | Creation requires approval |
| PA-13-002 | Chapter leadership is time-bounded (tenure) and auditable | — |
| PA-13-003 | A member may join multiple chapters if association policy allows | DEC-xx-dependent |
| PA-13-004 | Chapter coordinators manage only their assigned chapters | Scoped authorization |
| PA-13-005 | Chapter reporting is derived from events, memberships, and finance — never re-keyed | — |

### PA-14 — Finance (P0)

Dedicated subsystem: chart of accounts, general ledger (double-entry), fund management
(restricted/unrestricted), budgeting, income, expenses, payments, reconciliation, receipts,
financial reports, multi-level approvals, immutable audit.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-14-001 | Every posted journal entry must balance: Σ debit = Σ credit | Enforced at posting, tested always |
| PA-14-002 | Posted entries and lines are immutable | Correction = reversal + correcting entry |
| PA-14-003 | Accounts form a chart of accounts with type (asset, liability, income, expense, equity/fund) and normal balance | Seeded, configurable |
| PA-14-004 | Funds carry restriction status and are reported separately | — |
| PA-14-005 | Budgets are per fiscal period and per fund, with variance reporting | DEC-08 (provisional) |
| PA-14-006 | Financial approvals are multi-level and configurable, with maker ≠ checker | DEC-07 (provisional) |
| PA-14-007 | Reports (income/expenditure, balance, fund, budget variance) are generated from the ledger | No spreadsheet sources |
| PA-14-008 | Every financial action writes an audit record with an approval reference | PA-24 |

### PA-15 — Donations (P0)

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-15-001 | A donation is recorded only from a verified provider notification or an authorised manual entry with evidence | — |
| PA-15-002 | Foreign-currency donations store original currency, original amount, exchange rate, and BDT equivalent as separate fields | ADR-011 |
| PA-15-003 | Receipts are generated and retrievable by the donor | — |
| PA-15-004 | Donor anonymity is donor-selectable and enforced in public reporting | DEC-06 (provisional) |
| PA-15-005 | Refunds create a reversal entry plus a refund record; no in-place edit | — |
| PA-15-006 | Donation records and membership records stay separate domains | Baseline §2.2 I |

### PA-16 — Fundraising (P1)

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-16-001 | Campaigns carry goals, target amounts, currency, and deadline | — |
| PA-16-002 | Pledges have states (`pledged`, `fulfilled`, `partially_fulfilled`, `cancelled`, `overdue`) | — |
| PA-16-003 | Campaign progress is derived from confirmed donations + fulfilled pledges | Never manually maintained |
| PA-16-004 | Pledge reconciliation reconciles provider settlements and manual receipts | — |

### PA-17 — Scholarships (P2)

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-17-001 | Scholarship programmes define eligibility rules, award amount, fund, and cycle | Fund-linked accounting |
| PA-17-002 | Applications are reviewed by an authorised committee with recorded scoring | — |
| PA-17-003 | Awards post to the ledger against the scholarship's restricted fund | — |
| PA-17-004 | Applicants see status and decision reason | — |

### PA-18 — Recognition (P2)

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-18-001 | Achievements and awards are recorded with category, year, evidence, and public visibility | — |
| PA-18-002 | Nominations follow a review workflow with recorded reviewers | — |
| PA-18-003 | Featured/distinguished profiles are curated, not self-assigned | Public projection allow-list |

### PA-19 — Governance (P1)

Committees, committee members and tenure, elections, candidate nomination, voting
eligibility, secure voting, results, meetings, minutes, resolutions, policies and documents,
complaints, disciplinary cases, administrative approvals, audit history.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-19-001 | Committee positions and tenure are recorded with start/end dates | Tenure drives role assignment |
| PA-19-002 | An election freezes an eligibility snapshot before nominations close | Eligibility cannot change mid-election |
| PA-19-003 | A voter may submit at most one valid ballot | Enforced by unique constraint on voter roll |
| PA-19-004 | Vote secrecy and voter eligibility are stored separately | Ballots carry no voter identifier |
| PA-19-005 | Results are calculated from ballots and independently verified before publication | Recompute + audit record |
| PA-19-006 | Meetings, minutes, resolutions, and policies are versioned documents | Immutable published revisions |
| PA-19-007 | Complaints and disciplinary cases have confidentiality classes and access logs | — |

Election and voting rules depend on the association constitution, eligibility rules, and
applicable legal requirements (DEC-09, provisional).

### PA-20 — CMS (P1)

Page builder / structured page editor, blog/news, announcements, menus, homepage sections,
SEO settings, media library, draft/publish, scheduled publishing, revision history, content
approval, multi-author.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-20-001 | Content types are structured, not free-form HTML blobs, except an explicitly sanitised rich-text field | XSS-safe rendering |
| PA-20-002 | Publishing requires authorisation; approval is a separate permission from editing | Separation of duties |
| PA-20-003 | Every publish creates an immutable revision | Restorable |
| PA-20-004 | Scheduled publishing executes via the scheduler and emits `ContentPublished` | — |
| PA-20-005 | Media assets carry alt text, dimensions, MIME, and access level | Accessibility (NFR-05) |

### PA-21 — Communication (P1)

Official announcements, email, in-app notifications, event reminders, membership
notifications, mentorship notifications, career alerts, chapter notifications, newsletter,
targeting, preferences, templates, delivery logs, failed-delivery tracking.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-21-001 | Every notification is produced from a domain event or an authorised announcement, never ad-hoc inline sends in handlers | — |
| PA-21-002 | Member notification preferences are respected per channel and category | Transactional messages may be exempt where policy allows |
| PA-21-003 | Templates are data with variables validated against a schema | No arbitrary code |
| PA-21-004 | Delivery attempts are logged with provider reference and terminal state | Failed delivery is tracked and retried per policy |
| PA-21-005 | Announcement targeting supports department, chapter, batch, membership type, and role | — |

### PA-22 — Administration (P0)

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-22-001 | Roles and permissions are seeded data; assignments are time-bounded and auditable | Temporary elevated access with expiry |
| PA-22-002 | Administrative configuration is data, not code edits | Change is audited |
| PA-22-003 | Every admin page designs empty, loading, error, confirmation, and permission-denied states | Baseline §10.4 |
| PA-22-004 | Role assignment changes trigger session/permission refresh without requiring logout | — |
| PA-22-005 | Handover: when leadership changes, role tenure ends and permissions update | Baseline §4.3 |

### PA-23 — Analytics (P1)

Registered alumni, verified alumni, graduation-year distribution, department statistics,
country distribution, industry distribution, active members, membership growth, event
participation, chapter performance, mentorship statistics, career statistics, communication
performance, donation reporting, custom reports, CSV/Excel export — authorized roles only.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-23-001 | Aggregate reporting reads from domain data, never from a second hand-maintained dataset | — |
| PA-23-002 | Reports respect the viewer's scope (department/chapter) and role | — |
| PA-23-003 | Large reports run as background jobs with downloadable output | NFR-03 |
| PA-23-004 | Exports are audited and access-controlled | Containing personal data implies classification |
| PA-23-005 | Metric definitions are single-sourced and versioned | See `../08-testing/testing-strategy.md` §7 |

### PA-24 — Audit (P0)

Records carry actor ID, action, resource type, resource ID, timestamp, request ID,
before/after metadata where appropriate, source context, approval reference. Financial
journal entries and election records carry stronger integrity controls.

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-24-001 | Every privileged mutation writes an audit record in the same transaction as the mutation | Outbox/transactional write |
| PA-24-002 | Audit records are append-only; no administrative API may update or delete them | Tested |
| PA-24-003 | Audit records are queryable by actor, resource, action, and time range for authorised roles | — |
| PA-24-004 | Financial and election integrity controls include hash chaining or equivalent tamper evidence | — |
| PA-24-005 | Audit retention follows the association's retention policy | DEC-dependent |

### PA-25 — Integration (P0)

| ID | Requirement | Rule |
| --- | --- | --- |
| PA-25-001 | Payment providers are behind an adapter interface; no domain code imports a provider SDK | [`integration-architecture.md`](../02-architecture/integration-architecture.md) §2 |
| PA-25-002 | Webhooks are signature-validated, idempotent, and replay-safe | Duplicate protection |
| PA-25-003 | Refunds and reconciliation are explicit flows with provider references | — |
| PA-25-004 | Email delivery is provider-abstracted with logs and retries | — |
| PA-25-005 | Storage is adapter-based (S3-compatible), with private-by-default buckets | — |
| PA-25-006 | A future academic verification API must be an authorised channel with recorded consent | PA-04 |
| PA-25-007 | External API consumers integrate only through the versioned OpenAPI contract | ADR-010 |

### PA-26 — Platform operations (P0)

Monitoring, backup, recovery, deployment. Requirements: NFR-08, NFR-09, NFR-10 and
[`../09-operations/`](../09-operations/).

## 6. Non-functional requirements

Carried verbatim from baseline §12. These are acceptance criteria, not aspirations.

| ID | Requirement | Target |
| --- | --- | --- |
| NFR-01 | Availability | 99.9% monthly target |
| NFR-02 | Standard API latency | p95 ≤ 500 ms under defined load |
| NFR-03 | Complex reporting | Background processing where needed |
| NFR-04 | Responsive UI | 360 px and above |
| NFR-05 | Accessibility | WCAG 2.2 AA target |
| NFR-06 | Security | OWASP ASVS risk-based verification |
| NFR-07 | Database | Transactional integrity |
| NFR-08 | Backup | Automated and monitored |
| NFR-09 | Recovery | Documented and tested RPO/RTO |
| NFR-10 | Observability | Logs, metrics, traces |
| NFR-11 | Scalability | Horizontal application scaling |
| NFR-12 | Maintainability | Domain isolation and automated tests |
| NFR-13 | SEO | Server-rendered public content |
| NFR-14 | Data privacy | Field-level visibility |
| NFR-15 | Localization | English initially; Bangla-ready |

### 6.1 Performance test baseline (engineering targets, not traffic promises)

1,000 concurrent authenticated sessions · 100 req/s sustained · 300 req/s short burst ·
large directory queries · simultaneous event registration · concurrent donation webhooks.

### 6.2 Reliability objectives

- **RPO:** ≤ 15 minutes.
- **RTO:** ≤ 4 hours.
- Must be demonstrated with the selected database backup, replication, and hosting
  infrastructure, not asserted on paper.

## 7. Provisional association decisions

Every row is a **default pending approval**, not final policy. Implementation must read the
value from configuration/seed data so approval changes a setting, not code.

| ID | Subject | Proposed default |
| --- | --- | --- |
| DEC-01 | Membership fee | Configurable, initially optional |
| DEC-02 | Lifetime membership | Configurable membership type |
| DEC-03 | Alumni ID | Permanent unique ID |
| DEC-04 | Verification authority | Authorized membership committee |
| DEC-05 | Department access | Scoped department coordinators |
| DEC-06 | Donation anonymity | Donor-selectable privacy |
| DEC-07 | Financial approval | Configurable multi-level approval |
| DEC-08 | Fiscal year | Association-configurable |
| DEC-09 | Election eligibility | Constitution-driven |
| DEC-10 | Platform language | English initially, Bangla-ready |
| DEC-11 | Public alumni data | Explicit member consent |
| DEC-12 | Payment providers | Pluggable provider adapters |

Related governance prerequisites that are **not** engineering decisions: legal ownership,
authorised representatives, data-collection authority, university academic-data permission,
administration handover, domain/hosting/source/database ownership, privacy-policy and
membership-terms approval (baseline §12).

## 8. Constraints and assumptions

1. Single PostgreSQL database with strong transactional guarantees; no cross-service saga.
2. All domain keys are UUIDv7; framework-owned keys (`users.id`) stay `int64` (ADR-005).
3. Money is `numeric.Decimal`, never float; BDT is base reporting currency (ADR-011).
4. Time is stored UTC, displayed `Asia/Dhaka` by default, read through `date.Now(ctx)`.
5. Laravel Go is beta software: framework-dependent capability is validated at the
   foundation step, and business logic stays framework-independent where feasible
   (ADR-002).
6. One developer with AI assistance; no deadline; quality and completeness over speed.
7. Hosting is provider-independent: standard PostgreSQL, Redis-compatible cache/queue, and
   S3-compatible storage only.

## 9. Traceability and links

| Concern | Document |
| --- | --- |
| Vision, personas, success criteria | [`product-vision.md`](product-vision.md) |
| Testable shall statements | [`functional-requirements.md`](functional-requirements.md) |
| Release gate | [`acceptance-criteria.md`](acceptance-criteria.md) |
| System layering, package layout, build order | [`../02-architecture/system-architecture.md`](../02-architecture/system-architecture.md) |
| Domain boundaries, tables, events, outbox | [`../02-architecture/domain-architecture.md`](../02-architecture/domain-architecture.md) |
| Decision rationale | [`../02-architecture/architecture-decisions.md`](../02-architecture/architecture-decisions.md) |
| Provider adapters, webhooks | [`../02-architecture/integration-architecture.md`](../02-architecture/integration-architecture.md) |
| Environments, CI, rollback | [`../02-architecture/deployment-architecture.md`](../02-architecture/deployment-architecture.md) |
| Schemas, columns, constraints | `../04-database/` |
| Endpoints, error codes | `../05-api/` |
| Screens, design system | `../06-ux/` |
| Threats, access control matrix, privacy | `../07-security/` |
| Test layers, cases, gates | [`../08-testing/testing-strategy.md`](../08-testing/testing-strategy.md) |
| Deploy, monitor, restore, incident | `../09-operations/` |
| Agent rules, standards, DoD | `../10-ai-development/` |
