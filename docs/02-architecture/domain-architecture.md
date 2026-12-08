# PAAN — Domain Architecture

Scope: domain boundaries, data ownership, cross-domain interaction rules, the domain event
catalog, and the transactional outbox. Physical layering and package layout:
[`system-architecture.md`](system-architecture.md). Column-level schema: `../04-database/`.

Rule zero (baseline §8): **a module never writes another module's database table.** Cross-domain
interaction happens through application services (`actions/`) and domain events.

---

## 1. Domain map

21 domains. Modules (PA‑xx) map onto them; a domain may serve several modules.

```mermaid
flowchart TB
  subgraph foundation["Foundation"]
    IDN["Identity &amp; Access<br/>PA-02, PA-22"]
    REG["Academic Registry<br/>PA-03"]
    PLT["Platform<br/>PA-25, PA-26"]
  end

  subgraph membership["Membership"]
    VER["Verification<br/>PA-04"]
    MEM["Membership<br/>PA-05"]
    PRF["Profiles<br/>PA-06"]
    DIR["Directory<br/>PA-07"]
  end

  subgraph engagement["Engagement"]
    NET["Networking<br/>PA-08"]
    MSG["Messaging<br/>PA-09"]
    CHP["Chapters<br/>PA-13"]
    EVT["Events &amp; Ticketing<br/>PA-12"]
  end

  subgraph growth["Programmes"]
    CAR["Careers<br/>PA-10"]
    MEN["Mentorship<br/>PA-11"]
    REC["Recognition<br/>PA-18"]
  end

  subgraph money["Money"]
    FIN["Finance &amp; Ledger<br/>PA-14"]
    GIV["Giving<br/>PA-15, PA-16, PA-17"]
  end

  subgraph institution["Institution"]
    GOV["Governance<br/>PA-19"]
    CMS["CMS<br/>PA-20"]
    COM["Communication<br/>PA-21"]
    REP["Reporting<br/>PA-23"]
    AUD["Audit<br/>PA-24"]
  end

  IDN --> MEM
  REG --> VER --> MEM
  MEM --> PRF --> DIR
  MEM --> NET
  MEM --> MSG
  MEM --> CHP
  MEM --> EVT
  MEM --> CAR
  MEM --> MEN
  MEM --> GOV
  NET --> COM
  MSG --> COM
  EVT --> FIN
  GIV --> FIN
  CHP --> EVT
  CAR --> COM
  MEN --> COM
  GOV --> COM
  CMS --> COM
  PLT --> AUD
  NET --> AUD
  FIN --> AUD
  GOV --> AUD
  PRF --> DIR
  REP --> AUD
```

## 2. Domains: boundaries, ownership, interactions

Legend: **Owns** = tables this domain writes. **Reads** = data obtained through another
domain's application service or event payload (never by querying its tables).
**†** = table not named in the baseline's table list; added by this specification (see §3).

### 2.1 Identity & Access — PA-02, PA-22

- **Purpose:** accounts, credentials, sessions, MFA, security events, consents, roles,
  permissions, role assignments.
- **Owns:** `users` (framework, `int64` key), `user_credentials`, `user_sessions`,
  `user_security_events`, `user_consents`, `roles`, `permissions`, `role_assignments`.
- **Provides:** `identity.Can(ctx, user, permission, scope)`, `identity.EffectiveRoles`,
  `identity.RevokeSessions(ctx, userID)`, `identity.RequireMFA`.
- **Emits:** `UserRegistered`, `EmailVerified`, `UserSuspended`, `UserReinstated`,
  `RoleAssigned`, `RoleRevoked`, `SecurityEventRecorded`.
- **Key rules:** registration grants no membership (PV-01); role assignments are time-bounded;
  session revocation takes effect on the next request, not the next login; password hashes and
  tokens never serialize.
- **Packages:** `handlers/accounts`, `handlers/users`, `handlers/roles`, `policies/roles.go`,
  `actions/identity.go`, `models/User` + credential/session models.

**Session model note:** the framework owns a `sessions` store (cookie payloads). PAAN also
keeps `user_sessions` as the application-level device registry (session ID, IP, user agent,
last seen, revoked_at) so members can see and revoke devices and suspension can kill sessions
immediately. The registry is authoritative for revocation; the store is authoritative for
session payload.

### 2.2 Academic Registry — PA-03

- **Purpose:** the institutional truth about departments, programmes, cohorts, batches, and
  who graduated from what.
- **Owns:** `universities`, `faculties`, `departments`, `degree_programmes`,
  `academic_cohorts`, `academic_batches`†, `academic_records`, `academic_documents`,
  `academic_record_sources`.
- **Provides:** `academic.ResolveCohort`, `academic.DuplicateCandidates(record)`,
  `academic.ProgrammeOptions(departmentID)`, `academic.IsActive(departmentID)`.
- **Emits:** `AcademicRecordCreated`, `AcademicRecordAmended`, `DepartmentActivated`,
  `DepartmentDeactivated`.
- **Key rules:** department is an entity (PV-07); batch ≠ graduation year; records are
  administrator-owned; documents are private and access-logged; no hardcoded department.
- **Packages:** `handlers/academic`, `academic/`, `actions/academic.go`.

### 2.3 Verification — PA-04

- **Purpose:** evidence-based decisions about alumni identity.
- **Owns:** `verification_cases`, `verification_evidence`, `verification_reviews`,
  `verification_appeals`†.
- **Provides:** `verification.OpenCase`, `verification.Decide`, `verification.FlagDuplicate`.
- **Emits:** `VerificationSubmitted`, `VerificationApproved` (published as `AlumniVerified`),
  `VerificationRejected`, `VerificationAppealed`, `VerificationDuplicateFlagged`.
- **Consumes:** `EmailVerified`, `AcademicRecordCreated` (evidence completeness), and
  `MembershipSuspended` (blocks new cases).
- **Key rules:** named reviewer + reason on every decision; append-only reviews; appeals go to
  a different reviewer; duplicate identity is flagged, never merged.
- **Packages:** `handlers/verification`, `verification/`, `actions/verification.go`.

### 2.4 Membership — PA-05

- **Purpose:** the member's standing in the association, independent of account status.
- **Owns:** `memberships`, `membership_types`, `membership_cards`, `membership_history`.
- **Provides:** `membership.IsActive(userID, scope)`, `membership.Activate`, `membership.Suspend`,
  `membership.Reinstate`, `membership.CardPayload`.
- **Emits:** `MembershipActivated`, `MembershipRenewed`, `MembershipSuspended`,
  `MembershipReinstated`, `MembershipLapsed`, `MembershipMarkedDeceased`.
- **Consumes:** `AlumniVerified`, `DonationReceived` (fee payment, if DEC-01 enables fees).
- **Key rules:** activation only from an approved verification; Alumni ID permanent and unique;
  suspension never deletes history; deceased records are restricted.
- **Packages:** `handlers/memberships`, `membership/`, `actions/membership.go`.

### 2.5 Profiles — PA-06

- **Purpose:** member-controlled professional identity with per-field visibility.
- **Owns:** `alumni_profiles`, `profile_employments`, `profile_educations`, `profile_skills`,
  `profile_links`, `profile_visibility_settings`.
- **Provides:** `profiles.Project(viewer, memberID)` (visibility-applied), `profiles.Completeness`.
- **Emits:** `ProfileUpdated`.
- **Consumes:** `AcademicRecordCreated/Amended` (academic section is a projection).
- **Key rules:** professional data member-owned; academic data registry-owned; contact data
  private by default; evidence never a profile field.
- **Packages:** `handlers/profiles`, `handlers/profile-privacy`, `visibility/`.

### 2.6 Directory & Discovery — PA-07

- **Purpose:** privacy-aware findability.
- **Owns:** `saved_alumni`† (private bookmarks).
- **Provides:** `directory.Search(viewer, filters)`, `directory.PublicListing()`.
- **Reads:** profiles, academic, membership, chapters via their projection services at query
  time (or a maintained projection table in `04-database/` if query cost demands it).
- **Consumes:** `ProfileUpdated`, `MembershipSuspended`, `AlumniVerified`, `ConnectionAccepted`,
  `MemberBlocked` — all invalidate the relevant projections.
- **Key rules:** public listing = `public` fields of verified members only; member search
  requires a verified session; blocks and withdrawals are honoured on the next request.
- **Packages:** `handlers/directory`, `directory/`.

### 2.7 Networking — PA-08

- **Purpose:** connections, feed, posts, comments, reactions, groups, moderation.
- **Owns:** `connections`, `posts`, `post_media`, `comments`, `reactions`, `community_groups`,
  `community_members`, `content_reports`†.
- **Emits:** `ConnectionRequested`, `ConnectionAccepted`, `PostPublished`, `CommentCreated`,
  `ContentReported`, `ContentRemoved`, `MemberBlocked`.
- **Consumes:** `MembershipSuspended` (author loses posting rights), `AlumniVerified`
  (group eligibility), `ChapterMembershipApproved`.
- **Key rules:** `connections` visibility resolves only for accepted connections; blocking is
  mutual and removes feed visibility; removal requires a recorded reason.
- **Packages:** `handlers/connections`, `handlers/posts`, `handlers/comments`,
  `handlers/reports`, `community/`.

### 2.8 Messaging — PA-09

- **Purpose:** private conversations between members.
- **Owns:** `conversations`, `conversation_members`, `messages`, `message_attachments`,
  `message_reports`.
- **Emits:** `MessageSent`, `MessageReported`, `MessageModerated`.
- **Consumes:** `MemberBlocked` (delivery denied), `MembershipSuspended` (read-only/locked per
  policy), `UserSuspended`.
- **Key rules:** participant authorization on every access; attachments private and
  time-limited; retention policy applied by a scheduled job.
- **Packages:** `handlers/messages`, `messaging/`.

### 2.9 Careers — PA-10

- **Purpose:** vacancies, applications, referrals, internships, recruitment campaigns.
- **Owns:** `companies`, `job_categories`†, `jobs`, `job_applications`, `referrals`.
- **Emits:** `JobPublished`, `JobClosed`, `ApplicationSubmitted`, `ApplicationStatusChanged`,
  `ReferralRecorded`.
- **Consumes:** `MembershipSuspended` (posting rights), `AlumniVerified` (posting eligibility).
- **Key rules:** separate permissions and retention for posting vs. applying; application data
  visible only to applicant and hiring contact; retention purge.
- **Packages:** `handlers/vacancies`, `handlers/applications`, `handlers/companies`,
  `careers/`.

### 2.10 Mentorship — PA-11

- **Purpose:** structured mentor–mentee relationships for students and alumni.
- **Owns:** `mentor_profiles`, `mentorship_programmes`, `mentorship_requests`,
  `mentorship_matches`†, `mentorship_sessions`, `mentorship_session_feedback`†.
- **Emits:** `MentorshipRequested`, `MentorshipMatched`, `MentorshipSessionScheduled`,
  `MentorshipCompleted`, `MentorshipCancelled`.
- **Consumes:** `AlumniVerified`, `MembershipSuspended`.
- **Key rules:** capacity enforced; matching criteria recorded; outcomes recorded at completion;
  history preserved after programme closure.
- **Packages:** `handlers/mentors`, `handlers/mentorship`, `handlers/mentorship-sessions`,
  `mentorship/`.

### 2.11 Events & Ticketing — PA-12

- **Purpose:** events, ticket types, registrations, capacity, waitlist, QR attendance,
  feedback, certificates.
- **Owns:** `events`, `event_ticket_types`, `event_registrations`, `event_payments`,
  `event_attendance`, `event_feedback`†, `event_certificates`†.
- **Provides:** `ticketing.Reserve(registration)`, `ticketing.PromoteWaitlist(eventID)`,
  `ticketing.CheckIn(qrToken)`, `ticketing.ConfirmPayment(registrationID)`.
- **Emits:** `EventPublished`, `EventRegistered`, `EventWaitlisted`, `EventRegistrationConfirmed`,
  `EventCheckedIn`, `EventCancelled`, `EventCompleted`, `EventFeedbackSubmitted`.
- **Consumes:** `PaymentConfirmed` (payment-linked registration), `PaymentRefunded`,
  `ChapterCreated` (chapter events), `MembershipSuspended`.
- **Key rules:** capacity is enforced atomically; payment redirect is not confirmation; QR is
  single-use and revocable; `event_payments` is the event-side claim on a payment, money lives
  in Finance.

**Ownership note on `event_payments`:** the row records *which payment intent/transaction*
belongs to a registration. The financial truth (amount, currency, ledger entries) remains in
Finance; `event_payments` stores `payment_intent_id`, `status`, and reconciliation state only.

### 2.12 Chapters — PA-13

- **Purpose:** geographic communities with their own leadership and activity.
- **Owns:** `chapters`, `chapter_memberships`, `chapter_committees`.
- **Emits:** `ChapterCreated`, `ChapterActivated`, `ChapterMembershipRequested`,
  `ChapterMembershipApproved`, `ChapterLeadershipAssigned`, `ChapterSuspended`.
- **Consumes:** `MembershipSuspended`, `MembershipMarkedDeceased`.
- **Key rules:** coordinator scope is per chapter; multi-chapter membership is policy-gated;
  chapter reporting derives from source domains.
- **Packages:** `handlers/chapters`, `handlers/chapter-members`, `chapters/`.

### 2.13 Finance & Ledger — PA-14

- **Purpose:** the association's books: chart of accounts, funds, budgets, periods, journal
  entries, expenses, approvals, reconciliation, payment records.
- **Owns:** `chart_of_accounts`, `financial_funds`, `fiscal_periods`, `budgets`,
  `journal_entries`, `journal_entry_lines`, `financial_transactions`, `expenses`, `approvals`,
  `reconciliations`, `payment_intents`, `payment_transactions`, `payment_refunds`.
- **Provides:** `ledger.Post(entry)`, `ledger.Reverse(entryID, reason)`,
  `ledger.TrialBalance(period)`, `ledger.ClosePeriod(periodID)`.
- **Emits:** `JournalEntryPosted`, `JournalEntryReversed`, `ExpenseApproved`, `PeriodClosed`,
  `PaymentConfirmed`, `PaymentFailed`, `PaymentRefunded`, `ReconciliationCompleted`.
- **Consumes:** `DonationReceived`, `EventRegistrationPaid`, `PledgeFulfilled`,
  `ScholarshipAwarded`, `MembershipFeePaid` — each produces a balanced entry via the ledger API,
  never by writing journal tables directly.
- **Key rules:** Σ debit = Σ credit; posted rows immutable; maker ≠ checker; closed periods
  reject postings; BDT base with original currency retained (ADR-011).
- **Packages:** `handlers/ledger-accounts`, `handlers/journal-entries`, `handlers/expenses`,
  `handlers/approvals`, `handlers/reconciliations`, `ledger/`, `money/`.

### 2.14 Giving — PA-15, PA-16, PA-17

- **Purpose:** campaigns, donations, receipts, pledges, fundraising goals, scholarship
  programmes and awards.
- **Owns:** `donation_campaigns`, `donations`, `pledges`, `donation_receipts`,
  `fundraising_goals`, `scholarship_programmes`†, `scholarship_applications`†,
  `scholarship_awards`†.
- **Emits:** `DonationReceived`, `DonationRefunded`, `ReceiptIssued`, `PledgeCreated`,
  `PledgeFulfilled`, `CampaignGoalReached`, `ScholarshipApplicationSubmitted`,
  `ScholarshipAwarded`.
- **Consumes:** `PaymentConfirmed`, `PaymentRefunded`, `JournalEntryPosted` (to mark a gift as
  booked), `MembershipSuspended` (applicant eligibility).
- **Key rules:** no donation without verified notification (or authorised manual entry with
  evidence); currency trio stored; anonymity enforced; progress derived, not entered.
- **Packages:** `handlers/donations`, `handlers/campaigns`, `handlers/pledges`,
  `handlers/scholarships`, `giving/`, `scholarships/`.

### 2.15 Recognition — PA-18

- **Owns:** `alumni_achievements`†, `award_nominations`†.
- **Emits:** `AchievementPublished`, `NominationSubmitted`, `NominationApproved`,
  `NominationRejected`.
- **Key rules:** public visibility per item; curators decide featuring.
- **Packages:** `handlers/achievements`, `handlers/nominations`, `recognition/`.

### 2.16 Governance — PA-19

- **Purpose:** committees, tenure, elections, meetings, resolutions, policies, complaints.
- **Owns:** `association_committees`, `committee_members`, `elections`, `election_candidates`,
  `election_voter_roll`†, `ballots`, `ballot_submissions`†, `meeting_records`, `resolutions`,
  `governance_cases`† (complaints and disciplinary).
- **Provides:** `governance.FreezeRoll(electionID)`, `elections.SubmitBallot(electionID, voterID, choices)`,
  `elections.Tally(electionID)`.
- **Emits:** `ElectionPublished`, `ElectionNominationsOpened`, `ElectionVotingOpened`,
  `ElectionVotingClosed`, `BallotSubmitted`, `ElectionResultsVerified`,
  `ElectionResultsPublished`, `ResolutionAdopted`, `GovernanceCaseOpened`.
- **Consumes:** `MembershipActivated/Suspended/Lapsed` (eligibility), `RoleAssigned` (committee
  tenure effects).
- **Key rules:** roll frozen before nominations close; one ballot per voter; ballot rows carry no
  voter identity; tally recomputed and verified; confidentiality classes on cases.
- **Packages:** `handlers/committees`, `handlers/elections`, `handlers/ballots`,
  `handlers/meetings`, `handlers/resolutions`, `governance/`, `elections/`.

### 2.17 CMS — PA-20

- **Owns:** `cms_pages`, `cms_articles`, `cms_menus`†, `media_assets`, `content_revisions`,
  `gallery_albums`†.
- **Emits:** `ContentPublished`, `ContentUnpublished`, `ContentScheduled`.
- **Consumes:** `MediaUploaded` (internal), `ChapterCreated` (chapter announcements use CMS
  articles with chapter scope).
- **Key rules:** structural content models; sanitised rich text only; publish permission is
  separate from edit; revisions immutable; scheduled publish via scheduler.
- **Packages:** `handlers/pages`, `handlers/articles`, `handlers/menus`, `handlers/media`,
  `content/`.

### 2.18 Communication — PA-21

- **Owns:** `notifications`, `notification_templates`†, `notification_deliveries`†,
  `notification_preferences`†, `notification_campaigns`†.
- **Provides:** `notify.Send(ctx, recipient, category, payload)`,
  `notify.Campaign(ctx, campaignID)`.
- **Consumes:** every business event that has a notification mapping (see §4), plus
  `ContentPublished` for announcement fan-out.
- **Emits:** `NotificationQueued`, `NotificationDelivered`, `NotificationFailed`.
- **Key rules:** preferences honoured per channel/category; templates validated; every attempt
  logged; permanent failures stop retrying.
- **Packages:** `handlers/notifications`, `handlers/announcements`, `handlers/notification-templates`,
  `notify/`, `mails/`, `notifications/`.

### 2.19 Reporting — PA-23

- **Owns:** `report_exports`†.
- **Reads:** aggregates from domain tables via read-only query functions owned by each domain
  (e.g. `membership.CountByStatus`, `ledger.FundBalances`). Reporting never mutates domain data.
- **Emits:** `ReportExported`.
- **Key rules:** metric definitions versioned; scope filtering by role; large exports are queued.
- **Packages:** `handlers/reports`, `reporting/`.

### 2.20 Audit — PA-24

- **Owns:** `audit_logs`.
- **Provides:** `audit.Record(ctx, entry)` — called inside the caller's transaction;
  `audit.VerifyChain(from, to)`.
- **Consumes:** nothing (it is called, not subscribed) — deliberately, so an audit record cannot
  be lost to a queue.
- **Key rules:** append-only; actor/action/resource/request/approval fields mandatory; hash chain
  for finance and election actions.
- **Packages:** `handlers/audits`, `audit/`.

### 2.21 Platform — PA-25, PA-26

- **Owns:** `outbox_events`, `outbox_consumptions`†, `idempotency_keys`, `platform_settings`†,
  `webhook_events`†.
- **Provides:** `outbox.Record`, `outbox.Consume`, `settings.Get`, `payments.Provider`.
- **Emits:** `OutboxDispatchFailed`, `WebhookReceived`.
- **Key rules:** events written in the caller's transaction; relay is at-least-once; consumers
  idempotent; settings override env defaults for DEC values.
- **Packages:** `outbox/`, `settings/`, `payments/`, `handlers/webhooks`, `jobs/`.

## 3. Tables added beyond the baseline list

Every one is justified by a baseline capability that names no table. They are owned by exactly
one domain and must appear in `04-database/schema-specification.md`.

| Table | Domain | Baseline capability that requires it |
| --- | --- | --- |
| `verification_appeals` | Verification | PA-04 "appeal history" |
| `academic_batches` | Academic | PA-03 "batch" distinct from graduation year |
| `saved_alumni` | Directory | PA-07 "saved alumni" |
| `content_reports` | Networking | PA-08 "reporting and moderation" for posts/comments |
| `job_categories` | Careers | PA-10 "job category" |
| `mentorship_matches`, `mentorship_session_feedback` | Mentorship | PA-11 "matching record", "session feedback" |
| `event_feedback`, `event_certificates` | Events | PA-12 "feedback", "certificates" |
| `scholarship_programmes`, `scholarship_applications`, `scholarship_awards` | Giving | PA-17 (no tables listed) |
| `alumni_achievements`, `award_nominations` | Recognition | PA-18 (no tables listed) |
| `election_voter_roll`, `ballot_submissions` | Governance | PA-19 eligibility snapshot + one-ballot rule with secrecy |
| `governance_cases` | Governance | PA-19 "member complaints", "disciplinary case management" |
| `cms_menus`, `gallery_albums` | CMS | PA-20 "menu management"; PA-01-006 "albums" |
| `notification_templates`, `notification_deliveries`, `notification_preferences`, `notification_campaigns` | Communication | PA-21 "templates", "delivery logs", "preferences", "targeting" |
| `report_exports` | Reporting | PA-23 "CSV/Excel exports" as tracked artifacts |
| `outbox_consumptions` | Platform | idempotent event consumption (ADR-009) |
| `platform_settings` | Platform | PA-22 configuration; DEC values must be data |
| `webhook_events` | Platform | duplicate-webhook protection and replay evidence |

## 4. Domain event catalog

Events are Go structs in `events/`, carrying IDs and the values consumers need — never a
`*web.Request`. Each is recorded in `outbox_events` in the producer's transaction.

### 4.1 Event flow

A producer never calls a consumer. It commits its own state plus an outbox row; the relay delivers
to whichever domains subscribe. The diagram shows one representative chain; every row of the
catalog below follows the same shape.

```mermaid
flowchart LR
  subgraph producers["Producers (write + outbox in one transaction)"]
    GIV["Giving<br/>DonationReceived"]
    VER["Verification<br/>AlumniVerified"]
    GOV["Governance<br/>BallotSubmitted"]
    EVT["Events<br/>EventRegistered"]
  end

  OB[("outbox_events<br/>pending → dispatched")]

  subgraph relay["Relay (at-least-once)"]
    R["outbox:relay<br/>SKIP LOCKED batches"]
  end

  subgraph consumers["Consumers (idempotent)"]
    FIN["Finance<br/>post balanced entry"]
    REC["Giving<br/>issue receipt"]
    MEM["Membership<br/>activate / renew"]
    DIR["Directory<br/>refresh projection"]
    COM["Communication<br/>notify + deliver"]
    REP["Reporting<br/>update aggregates"]
    AUD["Audit<br/>record outcome"]
  end

  C1[("outbox_consumptions<br/>event_id + consumer")]
  IK[("idempotency_keys<br/>external calls")]

  GIV --> OB
  VER --> OB
  GOV --> OB
  EVT --> OB
  OB --> R
  R --> FIN
  R --> REC
  R --> MEM
  R --> DIR
  R --> COM
  R --> REP
  R --> AUD
  FIN --> C1
  REC --> C1
  DIR --> C1
  COM --> C1
  COM -.provider call.-> IK
  REP --> C1
  AUD --> C1
```

Reading the diagram: `DonationReceived` causes Finance to post, Giving to issue a receipt,
Communication to notify, Reporting to aggregate, and Audit to record — all from one committed
fact, each independently retryable. `AlumniVerified` additionally causes Membership activation,
which itself emits `MembershipActivated` and feeds Directory.

| Event | Producer | Trigger | Consumers | Delivery |
| --- | --- | --- | --- | --- |
| `UserRegistered` | Identity | Account created | Communication, Audit | outbox |
| `EmailVerified` | Identity | Email ownership proven | Verification, Communication | outbox |
| `UserSuspended` / `UserReinstated` | Identity | Account status change | Networking, Messaging, Communication, Audit | outbox |
| `RoleAssigned` / `RoleRevoked` | Identity | Role assignment change | Governance, Audit | outbox |
| `AcademicRecordCreated` / `AcademicRecordAmended` | Academic | Registry write | Profiles, Verification, Directory, Audit | outbox |
| `DepartmentActivated` / `DepartmentDeactivated` | Academic | Department lifecycle | CMS (public listing), Reporting | outbox |
| `VerificationSubmitted` | Verification | Evidence submitted | Membership, Communication | outbox |
| `AlumniVerified` | Verification | Case approved | Membership, Profiles, Directory, Communication, Audit | outbox |
| `VerificationRejected` | Verification | Case rejected | Communication, Audit | outbox |
| `VerificationAppealed` | Verification | Appeal opened | Communication, Audit | outbox |
| `MembershipActivated` | Membership | Activation from approval | Networking, Directory, Chapters, Governance, Communication | outbox |
| `MembershipRenewed` | Membership | Renewal posted | Finance, Communication | outbox |
| `MembershipSuspended` | Membership | Suspension | Identity (session policy), Networking, Messaging, Careers, Chapters, Communication, Audit | outbox |
| `MembershipReinstated` | Membership | Reinstatement | Directory, Communication | outbox |
| `MembershipLapsed` / `MembershipMarkedDeceased` | Membership | Lapse / deceased record | Directory, Messaging, Chapters, Communication | outbox |
| `ProfileUpdated` | Profiles | Profile or visibility change | Directory, Networking (author card), Reporting | outbox |
| `ConnectionRequested` / `ConnectionAccepted` | Networking | Connection lifecycle | Communication, Directory (visibility), Reporting | outbox |
| `MemberBlocked` | Networking | Block created | Messaging, Directory, Feed | outbox |
| `PostPublished` / `CommentCreated` | Networking | Content created | Communication (mentions), Reporting | outbox |
| `ContentReported` / `ContentRemoved` | Networking | Moderation | Communication, Audit | outbox |
| `MessageSent` / `MessageReported` | Messaging | Messaging actions | Communication, Audit | outbox |
| `JobPublished` / `JobClosed` | Careers | Vacancy lifecycle | Communication, Reporting, CMS | outbox |
| `ApplicationSubmitted` / `ApplicationStatusChanged` | Careers | Application lifecycle | Communication, Reporting | outbox |
| `MentorshipRequested` / `MentorshipMatched` / `MentorshipCompleted` | Mentorship | Programme lifecycle | Communication, Reporting | outbox |
| `EventPublished` / `EventCancelled` | Events | Event lifecycle | CMS (public listing), Communication, Reporting | outbox |
| `EventRegistered` | Events | Registration created | Events, Communication, Reporting | outbox |
| `EventWaitlisted` / `EventRegistrationConfirmed` | Events | Capacity and payment outcomes | Communication | outbox |
| `EventCheckedIn` | Events | QR validated | Communication (certificate), Reporting | outbox |
| `EventCompleted` | Events | Event closed | Communication, Reporting, CMS (gallery) | outbox |
| `ChapterCreated` / `ChapterActivated` | Chapters | Chapter approval | CMS, Reporting, Communication | outbox |
| `ChapterMembershipApproved` | Chapters | Chapter join approved | Networking (group), Communication | outbox |
| `ChapterLeadershipAssigned` | Chapters | Tenure created | Identity (scope), Audit | outbox |
| `DonationReceived` | Giving | Verified provider notification | Finance, Communication (receipt), Reporting, Audit | outbox |
| `DonationRefunded` | Giving | Refund completed | Finance, Communication, Reporting | outbox |
| `PledgeCreated` / `PledgeFulfilled` | Giving | Pledge lifecycle | Finance, Reporting | outbox |
| `ScholarshipAwarded` | Giving | Award approved | Finance, Communication, Reporting | outbox |
| `JournalEntryPosted` / `JournalEntryReversed` | Finance | Ledger posting | Reporting, Audit, Giving (booking state) | outbox |
| `ExpenseApproved` | Finance | Expense approval | Communication, Reporting | outbox |
| `PaymentConfirmed` / `PaymentFailed` / `PaymentRefunded` | Finance | Provider outcome recorded | Events, Giving, Communication | outbox |
| `ReconciliationCompleted` | Finance | Settlement matched | Reporting, Audit | outbox |
| `ElectionPublished` / `ElectionVotingOpened` / `ElectionVotingClosed` | Governance | Election lifecycle | Communication, Reporting | outbox |
| `BallotSubmitted` | Governance | Ballot accepted | Audit (receipt), Reporting (turnout) | outbox |
| `ElectionResultsVerified` / `ElectionResultsPublished` | Governance | Tally verification / publication | Communication, CMS, Audit | outbox |
| `ResolutionAdopted` | Governance | Resolution recorded | Communication, Audit | outbox |
| `ContentPublished` / `ContentUnpublished` | CMS | Publish action or scheduler | Public site cache, Communication, Audit | outbox |
| `AchievementPublished` / `NominationApproved` | Recognition | Recognition workflow | CMS (featured), Communication | outbox |
| `NotificationDelivered` / `NotificationFailed` | Communication | Delivery outcome | Reporting, Audit (failures) | outbox |
| `ReportExported` | Reporting | Export generated | Audit | outbox |

**Payload contract:** every event carries `event_id` (UUIDv7), `event_name`, `occurred_at`,
`aggregate_type`, `aggregate_id`, `actor_id` (nullable for system), `request_id`, and the
domain fields. Consumers may rely on the ID fields and the documented fields only — never on
a snapshot of the whole row.

## 5. Cross-domain interaction rules

1. **Read across domains through a providing function, not a table.** `actions/` calls
   `membership.IsActive(...)`, not `db.Table("memberships")`.
2. **Write across domains through the owning domain's API.** A donation confirmation calls
   `ledger.Post(...)`; it never inserts `journal_entries`.
3. **React to facts asynchronously.** Anything that is a consequence rather than part of the
   decision (notification, projection refresh, report counter) is an event consumer.
4. **Part of the decision stays synchronous.** If the outcome changes the response, it belongs
   in the same transaction — e.g. membership activation during a verification decision.
5. **No event may be the only record of money.** Financial state is written synchronously by
   the ledger; events only announce it.
6. **Idempotency is the consumer's duty.** Every consumer must be safe to run twice (§6.3).
7. **A consumer never blocks a producer.** A failing listener leaves the event pending; it never
   rolls back the committed decision (framework behaviour: events dispatched in a transaction
   run after commit).
8. **No cyclic synchronous dependency between domains.** If A needs B and B needs A, one
   direction becomes an event.

## 6. Transactional outbox and idempotent processing

### 6.1 Why

Without an outbox, a committed business fact can exist with no notification, no projection
update, and no audit trail — or a notification can fire for a rolled-back transaction. PAAN's
critical flows (donation confirmation, verification decision, ballot submission) cannot accept
either failure mode.

### 6.2 Write path

```
handler → actions.X
  db.Transaction(ctx, func(ctx) error {
      … domain writes …
      audit.Record(ctx, …)                  // same transaction
      outbox.Record(ctx, events.DonationReceived{…})  // same transaction
  })
```

`outbox_events` columns (authoritative definition in `04-database/schema-specification.md`):

| Column | Type | Notes |
| --- | --- | --- |
| `id` | UUIDv7 PK | Also the event ID used for dedupe |
| `event_name` | text | e.g. `DonationReceived`; matches the Go type name |
| `aggregate_type`, `aggregate_id` | text, UUID | Ordering and debugging |
| `payload` | jsonb | Consumer contract |
| `request_id`, `actor_id` | text, int64 nullable | Traceability |
| `status` | text enum | `pending`, `dispatching`, `dispatched`, `failed`, `dead` |
| `attempts`, `last_error` | int, text | Retry bookkeeping |
| `available_at` | timestamptz | Backoff |
| `created_at`, `dispatched_at` | timestamptz | UTC |

### 6.3 Delivery path

```mermaid
sequenceDiagram
  participant H as Handler / action
  participant DB as PostgreSQL
  participant R as Outbox relay (job)
  participant L as Listener / job
  participant C as outbox_consumptions

  H->>DB: BEGIN
  H->>DB: domain writes + audit_logs + outbox_events(pending)
  H->>DB: COMMIT
  R->>DB: SELECT … FOR UPDATE SKIP LOCKED WHERE status=pending AND available_at<=now()
  R->>DB: status = dispatching
  R->>L: event.Dispatch(event)
  L->>C: INSERT (event_id, consumer) ON CONFLICT DO NOTHING
  alt first delivery
    C-->>L: inserted
    L->>DB: consumer side effects (own transaction)
    L-->>R: ok
    R->>DB: status = dispatched, dispatched_at = now()
  else duplicate delivery
    C-->>L: conflict → skip
    L-->>R: ok (no-op)
    R->>DB: status = dispatched
  end
  Note over R,L: failure → attempts+1, last_error, available_at = now()+backoff<br/>attempts > limit → status = dead + alert
```

Implementation notes:

- Relay is a scheduled job (`commands/schedule.go`, e.g. every 10 seconds, `OnOneRunner` where
  multiple instances exist) or a queue-driven worker; either way it is safe to run twice.
- Batch size and backoff are configuration (`platform_settings`), not constants.
- `status=dispatching` older than a lease window is reclaimed — a crashed relay must not strand
  events.
- `event.Dispatch` is called **outside** the producer transaction so listeners never open a
  second connection inside a held transaction.

### 6.4 Idempotency of consumers

Three layers, in order of preference:

1. **Natural key** — the effect has a unique constraint: `journal_entries.source_type/source_id`,
   `donation_receipts.donation_id`, `event_attendance.registration_id`, `election_voter_roll`
   `(election_id, member_id)`. A duplicate insert fails and is treated as success.
2. **Consumption ledger** — `outbox_consumptions (event_id, consumer)` unique; consumers that
   cannot be made natural-key-idempotent (sending a notification, calling a provider) check this
   first, inside their own transaction.
3. **Idempotency keys for external calls** — `idempotency_keys` stores
   `(key, actor_id, endpoint, request_hash, response_ref)`; payment intents and provider
   mutations pass a deterministic key derived from the domain fact.

At-least-once is therefore safe: a duplicate delivery either hits a unique constraint or is
skipped by the consumption ledger.

### 6.5 Webhook intake (the inbound mirror)

Provider callbacks are not trusted until verified:

1. `handlers/webhooks` verifies the signature using the raw body (`r.Body`) and the adapter's
   secret; failure → `400`, recorded in `webhook_events` as rejected.
2. The raw payload is stored in `webhook_events` with provider event ID; a unique constraint on
   `(provider, provider_event_id)` makes the second delivery a no-op.
3. The payload is translated by the adapter into a domain fact (`PaymentConfirmed`,
   `PaymentRefunded`) and recorded in the outbox **in the same transaction** as the payment
   state change.
4. The endpoint responds `200` quickly; all consequential work is asynchronous.

## 7. State machines

Every state machine is implemented as an explicit transition function with allowed-from states,
actor permission, emitted event, and audit requirement. `03-domain/*.md` carries the full
transition tables; the shapes are fixed here.

### 7.1 Verification case

```mermaid
stateDiagram-v2
  [*] --> pending: case opened (email verified)
  pending --> under_review: reviewer assigned
  under_review --> verified: approved (reviewer + reason)
  under_review --> rejected: rejected (reason required)
  under_review --> duplicate_flagged: identity conflict detected
  duplicate_flagged --> under_review: conflict resolved by authorised reviewer
  rejected --> resubmitted: applicant resubmits (history preserved)
  resubmitted --> under_review: reviewer assigned
  verified --> suspended: later integrity finding (audited)
  suspended --> verified: reinstated
  rejected --> [*]: abandoned / appeal window closed
```

Emitted: `VerificationSubmitted`, `VerificationApproved` (as `AlumniVerified`),
`VerificationRejected`, `VerificationDuplicateFlagged`, `VerificationAppealed`.

### 7.2 Membership

```mermaid
stateDiagram-v2
  [*] --> pending_verification: registration (no access)
  pending_verification --> active: AlumniVerified
  active --> suspended: suspension (reason + actor)
  suspended --> active: reinstated
  active --> lapsed: term ended / renewal unpaid (DEC-01/02)
  lapsed --> active: renewal confirmed
  active --> deceased: recorded deceased (restricted)
  lapsed --> deceased: recorded deceased (restricted)
  deceased --> [*]
```

Account status (`users`) is a separate machine: `active → suspended → active`, `active →
pending_deletion → deleted`. Suspending a membership does not delete an account.

### 7.3 Event

```mermaid
stateDiagram-v2
  [*] --> draft
  draft --> published: publish (event.manage)
  published --> registration_open: open registration
  registration_open --> registration_closed: close / window end
  registration_closed --> completed: event held and closed
  registration_open --> cancelled: cancel (reason, refunds)
  published --> cancelled: cancel before opening
  completed --> archived
  cancelled --> archived
```

### 7.4 Job application

```mermaid
stateDiagram-v2
  [*] --> submitted
  submitted --> under_review
  under_review --> shortlisted
  under_review --> rejected
  shortlisted --> interview
  shortlisted --> rejected
  interview --> offered
  interview --> rejected
  offered --> accepted
  offered --> declined
  accepted --> [*]
  declined --> [*]
  rejected --> [*]
```

### 7.5 Financial approval (maker-checker)

```mermaid
stateDiagram-v2
  [*] --> draft: prepared by maker
  draft --> submitted: submit for approval
  submitted --> under_review: reviewer picks up
  under_review --> returned: changes required
  returned --> draft: maker revises
  under_review --> approved: approver (≠ maker) approves
  under_review --> rejected: approver rejects (reason)
  approved --> posted: ledger posting (balanced entries)
  posted --> reversed: reversal + correcting entry (reason)
  rejected --> [*]
  reversed --> [*]
```

### 7.6 Election

```mermaid
stateDiagram-v2
  [*] --> draft
  draft --> configured: positions, rules, dates set
  configured --> nominations_open
  nominations_open --> nominations_closed
  nominations_closed --> candidate_review
  candidate_review --> voting_open: candidates confirmed + roll frozen
  voting_open --> voting_closed
  voting_closed --> results_verified: recount matches, verifier recorded
  results_verified --> published
  published --> archived
  draft --> cancelled
  configured --> cancelled
```

Roll freeze happens at `nominations_closed` (before candidate review) so eligibility cannot
shift mid-election; `ballot_submissions` enforces one ballot per voter; `ballots` stores
choices only.
