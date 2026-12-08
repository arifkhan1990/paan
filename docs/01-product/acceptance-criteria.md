# PAAN — Acceptance Criteria (release gate)

The platform is accepted only when **every** item below is verified with evidence. This is
the baseline's final acceptance checklist (baseline §17) expanded into verifiable criteria.

Rules for using this document:

1. An item is *met* only with the evidence named in its row. "It works on my machine" is not
   evidence.
2. Any item may be waived only by a written decision from the association recorded against
   the item ID with an expiry date. Silent omission is not a waiver.
3. Items cite requirement IDs (`PA-…`, `NFR-…`, `DEC-…`); a criterion without traceability is
   itself a defect.
4. No criterion is satisfied by an unverified subagent report — the reviewer reproduces the
   evidence (`go test ./...`, a restore drill, an axe scan, a manual screen review).

Status legend: `[ ]` not verified · `[x]` verified with evidence recorded in the release record.

---

## A. Product

| # | Criterion | Traceability | Evidence required |
| --- | --- | --- | --- |
| A-01 | [ ] All approved functional requirements (PA‑01…PA‑26) are implemented, with no requirement marked "deferred" | PA-01…PA-26 | Requirement-to-test map in [`../08-testing/testing-strategy.md`](../08-testing/testing-strategy.md) §3 shows a passing test or a documented manual check per requirement |
| A-02 | [ ] Public website is fully operational on all baseline routes | PA-01-001…010 | Route list matches baseline §10.2; crawler test returns server-rendered content for each page |
| A-03 | [ ] Member portal is fully operational on all baseline sections | PA-06…PA-13, PA-15, PA-02 | Section-by-section manual walkthrough with screenshots per role |
| A-04 | [ ] Administrative console is fully operational on all baseline pages | PA-22, baseline §10.4 | Every admin page reviewed for empty/loading/error/confirmation/denied states |
| A-05 | [ ] Interface is responsive from 360 px and meets WCAG 2.2 AA | NFR-04, NFR-05, PA-01-007 | Viewport captures at 360/768/1280; axe scan with zero serious violations on public and member pages; keyboard-only walkthrough of the top 10 flows |
| A-06 | [ ] Public content is indexable and carries correct metadata | NFR-13, PA-01-002, PA-01-008 | Crawl of `/sitemap.xml`; metadata assertions pass; canonical/robots verified per template |
| A-07 | [ ] Notification preferences, targeting, and delivery logs work end to end | PA-21-001…007 | Fake-driven test run plus a staging send to a real mailbox; delivery log rows present |
| A-08 | [ ] Reports and exports produce the baseline report set | PA-23-001…006 | Each report generated from seeded data and reconciled to SQL fixtures |
| A-09 | [ ] CMS allows content operations without developer involvement | PA-20-001…006, PA-01-001 | A non-developer creates, reviews, schedules, and publishes a page and a news item |
| A-10 | [ ] Documentation set is complete and current | baseline §19 | Every file in [`../README.md`](../README.md) exists and matches the shipped system |
| A-11 | [ ] Language is English and the UI is Bangla-ready | DEC-10 (provisional), NFR-15 | No string concatenation that blocks translation; locale switch demonstrated on one page |

## B. Academic & Membership

| # | Criterion | Traceability | Evidence required |
| --- | --- | --- | --- |
| B-01 | [ ] CSE and CSIT are configured as departments with programmes, cohorts, and batches | PA-03-001…004 | Seeder output dump; public membership page lists both |
| B-02 | [ ] A new department can be added without application redesign | PA-03-008, ADR-012 | Add "EEE" through the admin console only; register, verify, and report an EEE alumnus with zero code changes |
| B-03 | [ ] Verification runs end to end with evidence, reviewer, reason, decision, and appeal | PA-04-001…010 | Approve one case and reject+appeal another in staging; audit trail shows reviewer identities |
| B-04 | [ ] Duplicate academic identity is detected and flagged, never merged | PA-04-006 | Submit two cases with the same student identifier; both remain, one flagged |
| B-05 | [ ] Registration never grants verified status by any path | PA-02-001, PA-05-001, PV-01 | Automated test over every account-creation path (form, OAuth, invite, import) |
| B-06 | [ ] Membership lifecycle is operational, including suspension and reinstatement | PA-05-005…009 | Execute each transition; `membership_history` rows present; access changes immediately |
| B-07 | [ ] Alumni ID and digital membership card are issued and verifiable | PA-05-003/004, DEC-03 | Card renders; ID is permanent across re-verification; expired card renders invalid |
| B-08 | [ ] Directory privacy controls work per field and per viewer class | PA-06-001…005, PA-07-001/002, NFR-14 | Payload tests for public, member, connection, owner, and admin viewers; manual spot check |
| B-09 | [ ] Profile completion indicator is accurate and explainable | PA-06-004 | Compare indicator to the documented section list for three profiles |
| B-10 | [ ] Academic documents are private and access-logged | PA-03-007, PA-06-006 | Direct object URL denied; authorised download writes an audit row |
| B-11 | [ ] Registration with a closed/deactivated department is rejected cleanly | PA-03-009 | Validation error, no partial record |

## C. Community & Career

| # | Criterion | Traceability | Evidence required |
| --- | --- | --- | --- |
| C-01 | [ ] Connections, feed, posts, comments, reactions, sharing, mentions, hashtags work | PA-08-001…008 | End-to-end walkthrough by two members; moderation removal leaves a record |
| C-02 | [ ] Messaging is participant-scoped with attachments and abuse reporting | PA-09-001…006 | Non-participant access denied; report reaches the moderation queue and is resolved |
| C-03 | [ ] Blocking is mutual and effective | PA-08-004, PA-09-004 | Blocked pair cannot view, message, or appear in each other's feeds |
| C-04 | [ ] Careers: vacancy publish, apply, status transitions, referrals, retention purge | PA-10-001…006 | One vacancy through every state; applicant notified per transition; retention job verified with time travel |
| C-05 | [ ] Mentorship: two programme types, matching, sessions, feedback, outcomes | PA-11-001…007 | One student→alumni match and one alumni→alumni match completed end to end |
| C-06 | [ ] Events: full lifecycle, capacity, waitlist, payment, QR check-in, feedback, certificates | PA-12-001…010 | Concurrency test proves no oversell; paid event confirmed by webhook only; QR single-use verified |
| C-07 | [ ] Chapters: creation, leadership tenure, membership requests, scoped administration, reporting | PA-13-001…006 | Coordinator of chapter A denied on chapter B; chapter report reconciles to source data |
| C-08 | [ ] Moderation and reporting are operational for posts, messages, and jobs | PA-08-003/005, PA-09-003, PA-10-001 | Report queue reviewed by moderator role; decisions recorded with reasons |
| C-09 | [ ] Community content is XSS-safe | PA-08-006, PA-20-001, NFR-06 | Stored-XSS payloads neutralised in posts, comments, bios, and CMS rich text |

## D. Finance & Governance

| # | Criterion | Traceability | Evidence required |
| --- | --- | --- | --- |
| D-01 | [ ] Double-entry accounting is operational and enforced | PA-14-001…003, ADR-006 | Unbalanced entry rejected; trial balance balances after the full test scenario set |
| D-02 | [ ] Posted financial records are immutable | PA-14-002 | Update/delete attempts rejected at application and database level |
| D-03 | [ ] Funds, budgets, and period close work | PA-14-004/005/009, DEC-08 | Restricted fund report separates balances; posting into a closed period denied |
| D-04 | [ ] Maker-checker separation is enforced everywhere | PA-14-006, DEC-07 | Preparer cannot approve own entry; all approval bands exercised |
| D-05 | [ ] Donations record currency, rate, and BDT equivalent correctly | PA-15-002, ADR-011 | One BDT and one foreign-currency donation reconciled to provider settlement |
| D-06 | [ ] Receipts and refunds are correct | PA-15-003/005 | Receipt number sequence unbroken; refund produces reversal entries and no edited original |
| D-07 | [ ] Donor anonymity is enforced where selected | PA-15-004, DEC-06 (provisional) | Anonymous donor absent from public/report views but present for finance |
| D-08 | [ ] Fundraising campaigns and pledges reconcile | PA-16-001…004 | Progress derived, not entered; pledge reconciliation report matches payments |
| D-09 | [ ] Scholarships award against restricted funds with approval | PA-17-001…004 | Award posts an approved ledger entry against the fund |
| D-10 | [ ] Payment reconciliation is operational | PA-14, PA-25-003 | Settlement import matches provider transactions; unmatched items listed and aged |
| D-11 | [ ] Duplicate webhooks cannot duplicate income | PA-25-002, PA-15-001 | Replayed webhook leaves ledger and donations unchanged |
| D-12 | [ ] Financial reports are verified | PA-14-007, PA-23-006 | Income/expenditure, balance sheet, fund statement, budget variance reconcile to ledger |
| D-13 | [ ] Committee, tenure, meeting, resolution, and policy workflows are operational | PA-19-001/006 | Leadership handover removes permissions; published minute immutable |
| D-14 | [ ] Elections run end to end with eligibility snapshot, secret ballots, verified results | PA-19-002…005/008/009 | Rehearsal election: roll frozen, one ballot per voter enforced, recount matches, publication audited |
| D-15 | [ ] Complaints and disciplinary cases respect confidentiality | PA-19-007 | Unauthorised role denied; access logged |
| D-16 | [ ] Audit trail is complete and tamper-evident | PA-24-001…006 | Hash-chain verification passes; out-of-band edit detected |
| D-17 | [ ] Every baseline critical finance scenario passes | baseline §14 | See [`../08-testing/test-cases.md`](../08-testing/test-cases.md) §Finance |

## E. Engineering

| # | Criterion | Traceability | Evidence required |
| --- | --- | --- | --- |
| E-01 | [ ] API contracts are documented and match the implementation | PA-25-007, ADR-010 | `05-api/openapi.yaml` validates; contract tests pass; every endpoint in the contract exists and vice versa |
| E-02 | [ ] Automated tests pass at every layer | NFR-12, baseline §14 | `go test ./...` green with `-race`; feature, contract, authorization, and workflow suites present |
| E-03 | [ ] Security assessment is completed with no open Critical/High | NFR-06 | Threat model reviewed; ASVS checklist evidence; dependency scan clean of Critical/High; pen-test findings triaged |
| E-04 | [ ] Authorization is verified per role and scope | FR-X-001, ADR-007 | Matrix-driven tests: every role × protected route, including cross-department and cross-chapter denial |
| E-05 | [ ] Performance acceptance tests pass | NFR-02, baseline §12 | 1,000 concurrent sessions, 100 req/s sustained, 300 req/s burst; p95 ≤ 500 ms for standard API; directory and registration hot paths included |
| E-06 | [ ] Backup restoration is verified | NFR-08/09 | Documented drill: restore to a point ≤ 15 min old, service restored within 4 h, data reconciled |
| E-07 | [ ] Monitoring is operational | NFR-10 | `/up` monitored; dashboards for latency/error/queue/DB; alerts fire in a drill |
| E-08 | [ ] Deployment and recovery documentation is complete and followed | PA-26-003/004 | A second operator deploys and rolls back from the runbooks without assistance |
| E-09 | [ ] Graceful shutdown and zero-downtime deploy verified | PA-26-002 | Deploy under synthetic load: no 5xx during swap; in-flight requests complete |
| E-10 | [ ] Migrations are forward-only and production-safe | ADR-004, deployment §6 | No down migrations; destructive changes gated by backup + approval; deployed migration verified on a restored copy |
| E-11 | [ ] Observability covers critical flows | NFR-10 | Traces exist for donation webhook, verification decision, ballot submission, event registration |
| E-12 | [ ] Data retention and deletion workflows honour policy | PA-09-005, PA-10-006, PA-22-007, baseline §13.2 | Export and deletion requests executed; retained records justified |
| E-13 | [ ] Framework risk is controlled | ADR-002 | Framework capability validation record exists (PostgreSQL driver, transactions, queue retry, Inertia SSR, storage adapters, testing); pinned version documented |
| E-14 | [ ] Code quality gates pass | NFR-12 | `go vet ./...`, `gofmt -l .` clean, `npm run types:check` and `npm run check` clean |
| E-15 | [ ] Disaster recovery is rehearsed | NFR-09 | Incident simulation: database loss, provider outage, queue backlog; recovery steps executed |

---

## F. Exit rule

The release record is a single file signed off by the association's authorised
representative and the technical lead, listing:

1. Every criterion ID above with status and the evidence location.
2. Every waiver with decision reference and expiry.
3. The exact versions shipped (application commit, migration set, `go.laravel.com` version,
   frontend build hash, OpenAPI contract hash).
4. The restore-drill date and measured RPO/RTO.
5. Open risks with owners.

Acceptance is invalidated by any change to the shipped artifacts after sign-off; re-verify
the affected criteria and re-sign.
