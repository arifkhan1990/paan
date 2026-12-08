# PAAN — Functional Requirements (testable)

Every requirement below is a **shall statement** with at least one observable acceptance
condition. Requirement IDs are the traceability key: implementation, tests, API contracts,
and review checklists cite them.

- `PA-01-001` … `PA-01-008` are **verbatim baseline** sub-requirements.
- Other `PA-xx-0nn` IDs are allocated by this specification set from the baseline's bullet
  lists for that module (see [`PRD.md`](PRD.md) §ID conventions).
- Module-level scope and priority: [`PRD.md`](PRD.md) §4.

Verification vocabulary used in acceptance conditions:

| Term | Meaning |
| --- | --- |
| **DB** | Asserted with a database assertion on the named table/column. |
| **HTTP** | Asserted on status code and response body/headers. |
| **Event** | Asserted as a dispatched domain event (faked in tests) and an `outbox_events` row. |
| **Audit** | Asserted as an `audit_logs` row with actor, action, resource, request ID. |
| **Denied** | `403` (or `404` where existence must not leak), no state change, and an audit entry for the refusal where the actor is privileged. |

---

## 1. Cross-cutting rules that apply to every module

These are requirements in their own right; a module requirement that conflicts with one of
these is a defect in the module requirement.

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| FR-X-001 | Deny any action not explicitly permitted by role + scope + ownership | Every protected route has a policy call; removing the call fails an authorization test |
| FR-X-002 | Scope every domain row to its owning domain's tables | No handler or job writes another domain's table except through that domain's application service |
| FR-X-003 | Emit cross-domain effects through the transactional outbox | Mutation and `outbox_events` row commit atomically; a failed listener leaves the mutation intact and the event replayable |
| FR-X-004 | Make every state change go through an explicit transition function | A direct `UPDATE … SET status = …` outside `actions/` fails review and has no code path |
| FR-X-005 | Require an idempotency key on payments, verification decisions, ballot submission, and event registration | Repeat with the same key returns the original result and creates no second record |
| FR-X-006 | Record money as `numeric.Decimal`, never float | Schema assertion; no `float64` money fields in models |
| FR-X-007 | Read time through `date.Now(ctx)` | Time-travel tests can move business deadlines |
| FR-X-008 | Store UTC and render in the configured display timezone (default `Asia/Dhaka`) | API returns RFC 3339 UTC; UI renders local |
| FR-X-009 | Use UUIDv7 domain keys and `int64` framework user keys | Migration assertion: `table.UUID()` on domain tables; `ForeignID("user_id")` for user references |
| FR-X-010 | Apply field-level visibility on every read path that returns personal data | Response payload tests assert absent `private` fields |
| FR-X-011 | Write an audit record for every privileged mutation, in the same transaction | DB assertion on `audit_logs` together with the mutated row |
| FR-X-012 | Reject requests that fail validation with a field-level error list | `422` with per-field messages; no partial writes |
| FR-X-013 | Return the standard error envelope on every API error | `{"error":{"code","message","request_id","details"}}` shape assertion |
| FR-X-014 | Never leak secrets, tokens, or credentials into logs, responses, or docs | Log redaction test on auth and payment paths |

---

## 2. PA-01 — Public Website (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-01-001 | render the homepage from CMS-managed sections | Editing a homepage section through the admin console changes `/` on next request; no deploy required |
| PA-01-002 | emit SEO metadata (title, description, canonical, Open Graph) for every public page | `AssertTitle`/`AssertMeta` pass for `/`, `/about`, `/news/{slug}`, `/events/{slug}`, `/alumni` |
| PA-01-003 | support draft → review → published for news and announcements | Draft is unreachable on public routes (`404`); publish emits `ContentPublished` and writes a revision |
| PA-01-004 | expose only explicitly approved fields on public alumni profiles | Public profile payload test fails if any field's visibility ≠ `public` |
| PA-01-005 | show events as upcoming, completed, or cancelled consistently with the event state machine | Cancelled event shows cancellation notice and no registration CTA; listing filters match DB state |
| PA-01-006 | support gallery albums with per-image metadata | Album page lists images with alt text, caption, and date; missing alt text is a validation error |
| PA-01-007 | be responsive from 360 px and meet WCAG 2.2 AA for public pages | Viewport tests at 360/768/1280; automated axe scan has no serious violations |
| PA-01-008 | expose social sharing metadata (OG/Twitter cards) | `AssertMeta("og:title", …)` and `og:image` present on public content |
| PA-01-009 | server-render public content for crawlers | Raw HTML response for a public URL contains the page's primary text without executing JS |
| PA-01-010 | publish a sitemap and robots policy consistent with indexability | `/sitemap.xml` lists published public URLs only; private routes are disallowed |

## 3. PA-02 — Identity & Authentication (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-02-001 | create accounts through email registration only, in an unverified state | After `POST /register`, DB has user with no active membership; `memberships` row absent or `pending_verification` |
| PA-02-002 | require email ownership proof before verification can start | Starting a case with unverified email is Denied with `EMAIL_VERIFICATION_REQUIRED` |
| PA-02-003 | establish an authenticated session with rotation on privilege change | Login sets a new session ID; `AssertAuthenticatedAs` passes; old session cookie is invalid |
| PA-02-004 | reset passwords with single-use, time-boxed tokens | Reused token denied; expired token denied after time travel; completion revokes other sessions |
| PA-02-005 | support optional Google OAuth without granting verification | OAuth login for a new email creates an unverified account; no membership row |
| PA-02-006 | support TOTP-based MFA for privileged roles and enforce it by policy | Privileged role without MFA is redirected to enrolment; API returns `MFA_REQUIRED` |
| PA-02-007 | throttle login attempts per account and per IP | N failed attempts → `429` with `Retry-After`; correct password during lockout still denied |
| PA-02-008 | revoke sessions individually and in bulk | Revoked session's next request redirects to login / `401` on API |
| PA-02-009 | record security events for authentication and account-security actions | `user_security_events` rows for login, failure, lockout, MFA change, password change, revoke |
| PA-02-010 | recover accounts without restoring privileged status | Recovery flow restores session only; membership state unchanged |
| PA-02-011 | invalidate active sessions of suspended/deleted accounts immediately | Suspension then next request from live session is denied; no wait for token expiry |
| PA-02-012 | never expose password hashes or tokens in any response | `AssertJSONMissingPath`/payload test on user serialization |

## 4. PA-03 — Academic Registry (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-03-001 | store departments as entities with lifecycle state | Creating and deactivating a department is a data operation; no enum value in code |
| PA-03-002 | attach degree programmes to a department with level and duration | Programme without department fails validation |
| PA-03-003 | model academic batch and graduation year as separate attributes | Two records may share graduation year and differ by batch |
| PA-03-004 | create academic records linking user → programme/cohort/batch + student identifier | Duplicate (department, programme, student identifier) is rejected by a unique constraint |
| PA-03-005 | restrict academic record writes to authorised academic/membership administrators | Department coordinator succeeds within scope; unrelated coordinator is Denied |
| PA-03-006 | record the source of every academic record | `academic_record_sources` row referenced; source change is audited |
| PA-03-007 | keep academic documents in private storage with access logging | Direct object URL is not public; access requires authorization and writes an audit row |
| PA-03-008 | allow a new department end-to-end without code changes | Seeded department + programme + batch supports registration, verification, and reporting |
| PA-03-009 | preserve academic history when a department is deactivated | Deactivated department rejects new records but keeps existing records readable |

## 5. PA-04 — Alumni Verification (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-04-001 | create cases only for email-verified accounts | Unverified account is Denied with `EMAIL_VERIFICATION_REQUIRED` |
| PA-04-002 | store evidence as typed, private, access-logged objects | Evidence type ∈ {student_id, transcript, certificate, university_letter, other}; every download is audited |
| PA-04-003 | require a named reviewer and a recorded reason for any decision | Decision without reviewer or reason fails validation; DB rejects null reviewer on decided cases |
| PA-04-004 | restrict decisions to the verification authority | Membership officer decides; content editor is Denied; auditor is read-only |
| PA-04-005 | allow resubmission while preserving prior decisions | Rejected → resubmitted keeps the original review rows; history endpoint returns both |
| PA-04-006 | detect and flag duplicate academic identity | Second case matching (programme, student identifier) or same person heuristic enters `duplicate_flagged`, no auto-merge |
| PA-04-007 | record and decide appeals by a different reviewer | Appellant cannot decide own appeal; original reviewer cannot decide the appeal |
| PA-04-008 | forbid unauthorised academic data acquisition | Only declared sources are accepted; unknown source type is rejected |
| PA-04-009 | emit `VerificationSubmitted` and `AlumniVerified`/`VerificationRejected` | Outbox rows exist; inspection shows the decisions carried reviewer ID |
| PA-04-010 | expose case status and decision reason to the applicant | Applicant sees status, reason, and allowed next action at each state |

## 6. PA-05 — Membership (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-05-001 | activate membership only on an approved verification decision | Direct activation endpoint absent; activation only reachable from the decision action |
| PA-05-002 | configure membership types as data | Adding a lifetime type (DEC-02) is a seed/config change |
| PA-05-003 | allocate a permanent unique Alumni ID exactly once | Re-verification returns the same ID; ID never reused |
| PA-05-004 | issue a digital membership card reflecting current status and term | Card payload includes Alumni ID, name, department, membership type, validity; expired/suspended renders invalid |
| PA-05-005 | implement explicit membership transitions with history | `membership_history` row per transition with actor and reason |
| PA-05-006 | revoke member-only access on suspension at request time | Suspended member hitting a member route is Denied immediately |
| PA-05-007 | flag duplicate accounts at registration and verification | Same normalized name + academic identity raises a duplicate flag |
| PA-05-008 | keep membership status and account status independent | Suspension keeps the account and audit history; account deletion does not erase membership records where retention applies |
| PA-05-009 | record deceased/inactive members with restricted visibility | Record hidden from directory and messaging; visible only to authorised administrators |

## 7. PA-06 — Alumni Profiles (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-06-001 | store a visibility level per profile field group | `profile_visibility_settings` row per field; default applied when absent |
| PA-06-002 | default email, phone, and exact address to `private` | New profile has `private` for those fields; public payload omits them |
| PA-06-003 | let members manage professional data and keep academic data registry-owned | Member edit of academic fields is Denied; professional fields succeed |
| PA-06-004 | compute a profile completion indicator | Indicator matches the documented mandatory/recommended section list |
| PA-06-005 | apply visibility changes immediately across directory and public projections | After changing a field to `private`, a fresh directory request omits it |
| PA-06-006 | keep verification evidence out of the profile domain | No profile API returns a document URL; evidence lives only under verification |
| PA-06-007 | support professional links, skills, certifications, and higher education as structured rows | Editing produces normalised rows, not a text blob |

## 8. PA-07 — Directory (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-07-001 | filter every returned field by the caller's visibility entitlement | Field-level payload tests across viewer classes: public, member, connection, owner, admin |
| PA-07-002 | restrict the public directory to verified members' `public` fields | Unverified and suspended members absent; `private` fields absent |
| PA-07-003 | require an authenticated verified session for member directory search | Guest gets `401`/redirect; unverified member gets `MEMBERSHIP_VERIFICATION_REQUIRED` |
| PA-07-004 | support the baseline filter set with indexed, paginated queries | Filters: name, graduation year, batch, department, degree, country, city, company, industry, job title, skills, expertise, higher education, entrepreneurship |
| PA-07-005 | keep saved alumni private | Saved list visible only to its owner; not exposed through any admin read path without authorization |
| PA-07-006 | honour blocks and privacy withdrawal in search | Blocked member absent from results both ways; withdrawn field omitted |
| PA-07-007 | expose stable sort options and deterministic pagination | Same query + page returns stable order; cursor pagination available for feed-like lists |

## 9. PA-08 — Networking (P1)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-08-001 | model connection requests with explicit states | Invalid transition (e.g. `declined → accepted`) is rejected |
| PA-08-002 | resolve `connections` visibility only for accepted connections | Non-connection sees `private` projection; connection sees field |
| PA-08-003 | let moderators remove content with a recorded reason | Removed post hidden, moderation record written, author notified |
| PA-08-004 | support blocking with mutual invisibility and message prevention | Blocked pair cannot view profiles, message, or appear in feeds |
| PA-08-005 | accept reports into a moderation queue | Report row with reporter, target, reason, state `open`; queue is role-scoped |
| PA-08-006 | sanitise user content and resolve mentions/hashtags to entities | Script payload is escaped; mention links to a real member id |
| PA-08-007 | support community groups by department, batch, and chapter | Group membership derived from registry/chapter data; posting restricted to group | 
| PA-08-008 | enforce posting rate limits and spam controls | Excess posting → `429`; repeated identical content flagged |

## 10. PA-09 — Messaging (P1)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-09-001 | authorize every read/write against conversation membership | Non-participant request is Denied (`404` preferred) |
| PA-09-002 | serve attachments through authorized, time-limited access | Expired link denied; non-participant denied |
| PA-09-003 | process abuse reports to a recorded decision | Report transitions `open → under_review → actioned/dismissed` with reason |
| PA-09-004 | prevent delivery between blocked members | Send attempt rejected with `MESSAGE_BLOCKED` |
| PA-09-005 | apply the configured retention policy to messages | Retention job removes/archives per configuration; audit of deletions retained |
| PA-09-006 | notify participants of new messages per preference | In-app notification created; email only if enabled |

## 11. PA-10 — Careers (P1)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-10-001 | restrict vacancy publishing to verified members or career administrators | Unverified member Denied; first-time poster enters moderation |
| PA-10-002 | implement the vacancy lifecycle | `draft → published → closed/expired → archived`; expired vacancy rejects applications |
| PA-10-003 | scope application visibility to applicant and hiring contact | Unrelated member Denied; career administrator sees aggregate only unless authorized |
| PA-10-004 | implement application transitions with applicant notification | `submitted → under_review → shortlisted/rejected → interview → offered → accepted/declined`; each notifies |
| PA-10-005 | record referrals with outcome | Referral row links referrer, referee, job; outcome recorded |
| PA-10-006 | purge/anonymise applicant data per retention policy | After retention window, personal fields removed while counts remain |

## 12. PA-11 — Mentorship (P1)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-11-001 | let mentors declare expertise, capacity, and availability | Capacity reached blocks new requests |
| PA-11-002 | require approval for mentorship requests | Request states: `submitted → approved/declined → matched → active → completed/cancelled` |
| PA-11-003 | record matching criteria for each match | Match row stores criteria snapshot and matcher |
| PA-11-004 | record sessions with schedule, link, goals, milestones, feedback | Session without date or participants rejected |
| PA-11-005 | record programme outcomes per match | Outcome captured at completion; contributes to reporting |
| PA-11-006 | preserve mentorship history after programme closure | Historical sessions readable by participants and programme managers |
| PA-11-007 | support both student→alumni and alumni→alumni programmes | Programme row declares participant type; validation enforces it |

## 13. PA-12 — Events (P1)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-12-001 | implement the event lifecycle with explicit transitions | `draft → published → registration_open → registration_closed → completed`, plus `cancelled`, `archived`; invalid transitions rejected |
| PA-12-002 | enforce capacity under concurrency | N+1 concurrent registrations for capacity N → exactly N confirmed, remainder waitlisted, no oversell |
| PA-12-003 | manage an ordered waitlist with automatic promotion and notification | Cancellation promotes the earliest waitlisted entry and notifies |
| PA-12-004 | confirm paid registration only on verified provider notification | Browser redirect to success page does not confirm; webhook does; duplicate webhook is a no-op |
| PA-12-005 | issue single-use, revocable QR credentials | Second check-in with same QR rejected; revoked QR rejected |
| PA-12-006 | refund per policy with ledger entries | Refund posts reversal entry; refund state tracked |
| PA-12-007 | accept feedback only from attendees after completion | Non-attendee or pre-completion submission rejected |
| PA-12-008 | generate certificates for attendees | Certificate references event, attendee, and issue date; downloadable by attendee |
| PA-12-009 | support guest registration linked to a registering member | Guest row has no account; counted against capacity |
| PA-12-010 | emit `EventRegistered` and attendance events | Outbox rows present for registration and check-in |

## 14. PA-13 — Chapters (P1)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-13-001 | model chapters with country/city scope and lifecycle | `proposed → active → suspended → archived`; only active chapters are publicly listed |
| PA-13-002 | record chapter leadership with tenure | Committee rows have start/end; expired tenure removes coordinator scope |
| PA-13-003 | allow multi-chapter membership when policy permits | Policy flag false → second join Denied |
| PA-13-004 | scope chapter coordinator authorization | Coordinator of chapter A cannot read or write chapter B restricted data |
| PA-13-005 | derive chapter reporting from events, memberships, and finance | Report values match source-domain aggregates |
| PA-13-006 | process chapter membership requests through approval | Request states `submitted → approved/declined → withdrawn` |

## 15. PA-14 — Finance (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-14-001 | reject posting of any unbalanced journal entry | Σ debit ≠ Σ credit → posting rejected, no rows written |
| PA-14-002 | make posted entries and lines immutable | Update/delete attempts rejected at application and DB level |
| PA-14-003 | maintain a typed chart of accounts with normal balances | Account types: asset, liability, income, expense, equity/fund; report signs derived from type |
| PA-14-004 | track restricted and unrestricted funds separately | Fund report separates balances; restricted fund over-spend flagged |
| PA-14-005 | budget per fiscal period and fund with variance | Budget vs actual computed from ledger; variance report available |
| PA-14-006 | enforce multi-level approval with maker ≠ checker | Preparer's own approval attempt is Denied; approval chain configurable per amount band |
| PA-14-007 | generate statements from the ledger only | Trial balance, income/expenditure, balance sheet, fund statement reconcile to ledger totals |
| PA-14-008 | audit every financial action with approval reference | `audit_logs` row includes `approval_id` where applicable |
| PA-14-009 | close fiscal periods explicitly | Posting into a closed period is Denied |
| PA-14-010 | support expense recording and reimbursement states | `draft → submitted → approved → paid`; paid expense has a posted entry |

## 16. PA-15 — Donations (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-15-001 | record donations only from verified provider notification or authorised manual entry with evidence | Manual entry without evidence rejected; webhook confirmation creates donation + ledger entry atomically |
| PA-15-002 | store original currency, original amount, exchange rate, and BDT equivalent separately | Column-level assertion; recomputation matches stored BDT within rounding rule |
| PA-15-003 | issue a retrievable receipt per confirmed donation | Donor downloads receipt; receipt number unique and sequential per period |
| PA-15-004 | enforce donor-selected anonymity | Anonymous donation shows donor as "Anonymous" in all non-financial views; finance retains the true donor |
| PA-15-005 | handle refunds as reversal + refund record | Refund creates reversing entries and `payment_refunds` row; original donation unchanged |
| PA-15-006 | keep donations distinct from membership records | No membership mutation from a donation event |

## 17. PA-16 — Fundraising (P1)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-16-001 | define campaigns with goal, target amount, currency, deadline, fund | Campaign creation validates fund linkage |
| PA-16-002 | track pledges with explicit states | Invalid pledge transition rejected; overdue computed from `date.Now(ctx)` |
| PA-16-003 | derive campaign progress from confirmed donations and fulfilled pledges | Manual progress edits not available; totals recompute from sources |
| PA-16-004 | reconcile pledges against payments | Reconciliation report lists matched, partial, and unmatched pledges |

## 18. PA-17 — Scholarships (P2)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-17-001 | define programmes with eligibility, award amount, fund, and cycle | Application outside the cycle window rejected |
| PA-17-002 | review applications with recorded scoring by an authorised committee | Reviewer without scholarship permission Denied; scores stored per reviewer |
| PA-17-003 | post awards to the ledger against the restricted fund | Award creates an approval-gated entry against the fund |
| PA-17-004 | show applicants status and decision reason | Applicant sees decision and reason; other applicants' data never exposed |

## 19. PA-18 — Recognition (P2)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-18-001 | record achievements with category, year, evidence, and visibility | Public listing shows only `public` items |
| PA-18-002 | run nominations through a review workflow | Nomination states `submitted → under_review → approved/rejected` with reviewers recorded |
| PA-18-003 | curate featured/distinguished profiles | Only content editors/authorised roles set featured status; audited |

## 20. PA-19 — Governance (P1)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-19-001 | record committees, positions, and tenure | Expired committee membership does not confer privileges |
| PA-19-002 | freeze an eligibility snapshot before nominations close | Snapshot rows are immutable; mid-election membership changes do not alter the roll |
| PA-19-003 | allow at most one valid ballot per eligible voter | Unique constraint; second submission rejected with `BALLOT_ALREADY_SUBMITTED` |
| PA-19-004 | keep ballots unlinkable to voters | `ballots` has no voter column; `ballot_submissions` records only voter + receipt hash |
| PA-19-005 | recalculate and independently verify results before publication | Two-pass count matches; verification record stored with verifier identity |
| PA-19-006 | manage meetings, minutes, resolutions, and policy documents with versioning | Published minute is immutable; new edits create a revision |
| PA-19-007 | classify complaints and disciplinary cases with access logging | Confidential case visible only to authorised roles; every access audited |
| PA-19-008 | implement the election state machine | `draft → configured → nominations_open → nominations_closed → candidate_review → voting_open → voting_closed → results_verified → published → archived` |
| PA-19-009 | audit every election action | Configuration changes, roll freezes, ballot submissions, and result publication all audited |

## 21. PA-20 — CMS (P1)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-20-001 | use structured content models with a sanitised rich-text field only where necessary | Rendered output strips disallowed tags and attributes |
| PA-20-002 | separate editing from publishing permission | Editor can save drafts; publish requires `content.publish` |
| PA-20-003 | create an immutable revision on every publish | Revision list retrievable; rollback creates a new revision |
| PA-20-004 | publish on schedule | Scheduler job promotes scheduled content at the configured time and emits `ContentPublished` |
| PA-20-005 | manage media with alt text and access level | Upload without alt text is rejected for public assets |
| PA-20-006 | manage menus and homepage sections without deploys | Menu ordering change reflected on public site |

## 22. PA-21 — Communication (P1)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-21-001 | produce notifications from domain events or authorised announcements | No handler sends email inline; mail fake shows sends only via listeners/jobs |
| PA-21-002 | honour per-channel, per-category preferences | Disabled category produces no email; in-app respects its own toggle |
| PA-21-003 | template messages as data with validated variables | Unknown variable in template fails validation at save time |
| PA-21-004 | log every delivery attempt with provider reference and terminal state | `notification_deliveries` rows for sent, failed, bounced |
| PA-21-005 | target announcements by department, chapter, batch, type, role | Recipient count preview matches actual enqueued deliveries |
| PA-21-006 | retry failed deliveries per policy and stop on permanent failure | Transient failure retried with backoff; permanent failure recorded as `failed` |
| PA-21-007 | support newsletter issues with subscribe/unsubscribe | Unsubscribed address excluded from subsequent sends |

## 23. PA-22 — Administration (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-22-001 | store roles, permissions, and assignments as seeded data | New permission is a seed + policy change, not a schema change for assignments |
| PA-22-002 | support temporary elevated access with expiry | Expired assignment grants nothing; expiry recorded |
| PA-22-003 | provide every admin page with empty, loading, error, confirmation, and denied states | Screen review checklist per page |
| PA-22-004 | refresh effective permissions after assignment change | Role change takes effect on the next request without logout |
| PA-22-005 | support leadership handover | Ending tenure removes scoped permissions; audit records the handover |
| PA-22-006 | audit every administrative configuration change | Before/after values in `audit_logs` metadata |
| PA-22-007 | manage user lifecycle (suspend, reinstate, delete-request) with retention | Suspension reversible; deletion honours retention policy |

## 24. PA-23 — Analytics (P1)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-23-001 | compute metrics from domain data | Metric values match direct SQL fixtures |
| PA-23-002 | scope reports to the viewer's role and scope | Chapter coordinator sees only chapter figures |
| PA-23-003 | run large reports as background jobs with downloadable output | Export job produces a file link; request returns `202` promptly |
| PA-23-004 | audit exports containing personal data | Export action written to `audit_logs` with row count and filters |
| PA-23-005 | version metric definitions | Definition changes are documented and dated; historical reports state the version |
| PA-23-006 | provide the baseline report set | Registered, verified, graduation-year, department, country, industry, active members, growth, event participation, chapter performance, mentorship, career, communication, donation, custom |

## 25. PA-24 — Audit (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-24-001 | write audit records in the same transaction as the mutation | Rollback removes both; commit keeps both |
| PA-24-002 | make audit records append-only | No update/delete route; DB privileges deny mutation |
| PA-24-003 | support audit search by actor, resource, action, and time | Query returns matching rows within pagination limits |
| PA-24-004 | provide tamper evidence for financial and election records | Hash chain verification passes for intact data and fails after out-of-band edit |
| PA-24-005 | expose audit data only to authorized roles | Auditor read-only; moderator Denied; no member access |
| PA-24-006 | record refusals of privileged actions | Denied privileged request writes an audit entry with actor and target |

## 26. PA-25 — Integration (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-25-001 | isolate providers behind adapter interfaces | Domain packages import the adapter interface only; a fake adapter runs the full flow in tests |
| PA-25-002 | validate webhook signatures and reject unsigned/replayed payloads | Invalid signature → `400`; valid replay → idempotent no-op |
| PA-25-003 | track payment intents, transactions, and refunds with provider references | State transitions recorded; provider ID unique |
| PA-25-004 | abstract email delivery with retries and logging | Provider swap changes configuration only |
| PA-25-005 | store files on an adapter-based, private-by-default disk | Upload lands in private disk; access via authorized link |
| PA-25-006 | integrate academic verification only through an authorised channel with consent | Integration disabled by default; enabling requires configured credentials + consent record |
| PA-25-007 | expose a versioned OpenAPI contract for external consumers | Contract test fails when implementation and `openapi.yaml` diverge |

## 27. PA-26 — Platform operations (P0)

| ID | The system shall … | Acceptance condition |
| --- | --- | --- |
| PA-26-001 | expose a health endpoint and emit logs, metrics, and traces | `/up` returns `200`; spans exported; see [`../09-operations/monitoring.md`](../09-operations/monitoring.md) |
| PA-26-002 | shut down gracefully within the configured timeout | In-flight request completes on `SIGTERM`; new connections refused |
| PA-26-003 | run automated backups meeting RPO ≤ 15 min | Backup job runs; restore drill proves RPO/RTO |
| PA-26-004 | support zero-surprise deploys | Deploy script order: migrate → restart workers → swap binary; rollback documented |
| PA-26-005 | keep the application horizontally scalable | No in-process state required for correctness; sessions in shared store |

---

## 28. Consolidated business rules

Collected so a reviewer can check them without reading every table above.

1. **Registration ≠ verification** (PA-02-001, PA-05-001, PV-01).
2. **Department is an entity, not an enum** (PA-03-001, PV-07).
3. **Academic records are administrator-owned; professional data is member-owned** (PA-03-005, PA-06-003).
4. **Verification decisions need a named reviewer and a reason** (PA-04-003).
5. **Duplicate identity is flagged, never auto-merged** (PA-04-006).
6. **Membership status and account status are independent** (PA-05-008).
7. **Contact data defaults to private; public output is allow-listed** (PA-06-002, PA-07-002).
8. **Connections-only and private visibility are enforced per viewer** (PA-07-001, PA-08-002).
9. **Money is decimal; posted entries are immutable; corrections are reversals** (PA-14-001/002).
10. **Maker ≠ checker on every financial approval** (PA-14-006).
11. **Provider redirect is not payment confirmation; verified notification is** (PA-12-004, PA-15-001).
12. **One voter, one ballot; ballot secrecy is structural** (PA-19-003/004).
13. **Cross-domain effects go through events in an outbox; processing is idempotent** (FR-X-003).
14. **Every privileged mutation is audited in the same transaction** (PA-24-001).
15. **State changes only via transition functions** (FR-X-004).
16. **No card data stored; only provider-hosted checkout or tokenisation** (PA-25-003).
17. **Academic documents and public profile data live in separate access boundaries** (PA-06-006, PA-03-007).
