# PAAN — Product Vision

Primeasia Alumni Network (PAAN) · Primeasia University CSE & CSIT Alumni Association
Tagline: **Connect. Collaborate. Contribute.**

Status: baseline-derived. Product scope is frozen in [`PRD.md`](PRD.md); traceability and
non-negotiable conventions live in [`../README.md`](../README.md).

---

## 1. Vision statement

Build a **trusted, secure, global professional alumni ecosystem** for Primeasia University
graduates that unifies academic identity, professional networking, career development,
community engagement, and association governance into one institution-owned platform.

PAAN is not a website with a login form. It is a **digital alumni institution**: the
authoritative registry of who the alumni are, the professional graph they form, the
programmes the association runs, and the money it handles — all auditable, all governed by
the association itself.

## 2. Positioning

| Dimension | Ordinary alumni website | PAAN |
| --- | --- | --- |
| Identity | Self-declared profile | Association-verified alumnus record with academic source |
| Directory | Public contact list | Privacy-scoped professional directory (field-level visibility) |
| Community | News page + photo gallery | Members-only professional network: feed, messaging, groups, chapters |
| Careers | Job links | Structured job board, applications, referrals, mentorship pipeline |
| Finance | "Donate" button | Double-entry ledger, funds, budgets, maker-checker approvals, reconciliation |
| Governance | Committee page | Committees, elections with secret ballots, resolutions, audit trail |
| Data ownership | Vendor | Association-owned: source, database, domain, hosting decisions |
| Scope | One-off site | Multi-department-capable institutional platform |

The platform is **association-owned and independent**. It must never be presented as a
university-operated official system unless the university has authorised that
representation in writing (baseline §12). The university's name, logo, and academic
records are used only under documented permission; the academic registry exists to record
verified graduation facts supplied or confirmed by authorised sources, not to mirror the
university's own student information system.

## 3. Strategic objectives

1. **Authoritative registry.** Every verified alumnus has exactly one canonical record tied
   to a department, degree programme, cohort, batch, and graduation year.
2. **Verified identity.** Alumni status is granted by an authorised membership authority
   after evidence review — never by self-registration (see §5, principle 1).
3. **Global professional network.** Alumni find each other by geography, cohort, employer,
   industry, expertise, and shared chapter.
4. **Career continuity.** Students and early-career alumni reach mentors, referrals, and
   opportunities through structured programmes, not ad-hoc inboxes.
5. **Digital governance.** Committees, tenure, meetings, resolutions, and elections run on
   the platform with eligibility rules and immutable records.
6. **Financial transparency.** Every taka is traceable from payment provider notification to
   ledger line to published report; corrections are reversals, never silent edits.
7. **Long-term institutional relationship.** Engagement history survives executive
   committee changes, staff turnover, and account churn.
8. **Extensibility without redesign.** Adding a new academic department is a data operation,
   not a code change (DEC-05, ADR-012).

## 4. Target users and personas

Personas are the canonical set used across all specs. Every requirement, screen, and
permission trace back to one or more of these.

| Persona | Who | Primary needs | Cannot |
| --- | --- | --- | --- |
| **Public visitor** | Prospective student, journalist, partner, curious alumnus | Understand the association, browse approved alumni, read news, see events, contact the association | See private profiles, member content, financial detail |
| **Verified alumnus** | Graduate whose record has been verified | Maintain profile, control visibility, connect, message, apply to jobs, join chapters, register for events, donate | Verify themselves, approve others, post financial entries |
| **Student mentee** | Final-year student or recent graduate in a mentorship programme | Find mentors, request mentorship, book sessions, track goals | Access alumni-only directory fields marked `verified_members` before verification, see another member's private data |
| **Association leadership** | President, General Secretary, Treasurer | Govern membership, finances, committees, elections; see aggregate reporting | See every member's private field by virtue of office (baseline §5) |
| **Chapter coordinator** | Runs a country or city chapter | Manage chapter membership, events, announcements, local reporting | Touch another chapter's records or another department's members |
| **Department coordinator** | Scoped to CSE or CSIT (or a future department) | Manage academic registry and verification within the department | Manage unrelated departments (DEC-05) |
| **Moderator** | Community moderation | Review reports, remove content, suspend posting rights | Read financial records, change membership status |
| **Auditor** | Internal or external reviewer | Read-only access to audit logs, financial statements, election records | Modify anything; see more personal data than the audit requires |
| **Verification authority** | Membership committee member | Review evidence, decide, record reasons, handle appeals (DEC-04) | Final-approve a financial transaction; edit academic source data without authorisation |
| **Finance reviewer / approver** | Treasurer's team | Prepare, review, approve, post, reconcile | Approve their own prepared entry (maker-checker) |
| **System operator** | Platform owner / super administrator | Configure platform, manage roles, run operations | Bypass audit; read private profile fields without an authorised, logged reason |

## 5. Product principles

These principles are binding on every specification and every implementation decision.
They are referenced by ID so tests and reviews can cite them.

**PV-01 — Registration is not verification.**
Creating an account grants an authenticated session, nothing more. Verified alumnus status
requires a completed verification case with a named reviewer, evidence, and a recorded
decision (PA-04, PA-05). No code path may set `memberships.status = active` as a side effect
of registration, email verification, or payment.

**PV-02 — Privacy is per field, not per page.**
Every personal profile field carries a visibility level — `public`, `verified_members`,
`connections`, `private` — and personal contact data defaults to `private` (ADR-008). The
public directory is an allow-list projection, never a redaction of a full record.

**PV-03 — Money is bookkeeping, not arithmetic.**
Financial state lives in a double-entry ledger with immutable posted entries (ADR-006).
No feature computes a "balance" by summing donations in application code, and no
administrator edits a posted entry. Corrections are reversal + correcting entry.

**PV-04 — Nothing crosses a domain boundary by writing another domain's tables.**
Cross-domain effects travel as application-service calls or domain events through the
transactional outbox (ADR-009). A listener that needs to change another domain's state calls
that domain's application service.

**PV-05 — Every privileged action is attributable.**
Audit records carry actor, action, resource, timestamp, request ID, and approval reference.
Election ballots are secret, but ballot *submission* is attributable and single-use.

**PV-06 — One record per alumnus.**
Duplicate academic identity is detected and flagged, never silently merged (PA-04). Identity
resolution is an auditable decision.

**PV-07 — Department is data.**
Departments, degree programmes, cohorts, and batches are rows with lifecycles. No enum, no
hardcoded switch, no per-department code branch (ADR-012).

**PV-08 — Extensible by data, not by tenant.**
Multi-department inside one university is supported. Multi-university SaaS tenancy is out of
scope; introducing it later must not require re-architecting existing departments.

**PV-09 — The public site is a first-class product surface.**
Server-rendered, indexable, accessible content is a requirement (NFR-13, NFR-05), not a
by-product of the member portal.

**PV-10 — Reversibility and recoverability are designed, not hoped for.**
Backups, restoration drills, idempotent webhooks, outbox replay, and graceful shutdown are
part of done (NFR-08, NFR-09).

## 6. Success criteria

Registration counts are an input metric, not proof of success. PAAN is successful when the
following hold, measured on a rolling twelve-month window against association-agreed
targets.

### 6.1 Identity and data quality

| # | Criterion | Evidence |
| --- | --- | --- |
| S-01 | Verified members exceed unverified accounts by a wide margin | `memberships.status = active` count vs `users` count without active membership |
| S-02 | Duplicate identity rate stays below the association's threshold | Verification queue duplicate flags per 100 cases |
| S-03 | Profile completeness is high among active members | Median filled mandatory profile sections per active member |
| S-04 | Verification turnaround meets the committee's service target | Median and p95 hours from `VerificationSubmitted` to decision |
| S-05 | Contact data is not leaked | Zero `private`/`connections` fields present in public directory payloads (asserted in tests and by periodic audit) |

### 6.2 Engagement

| # | Criterion | Evidence |
| --- | --- | --- |
| S-06 | Members return | 30-day and 90-day active member ratio (session + meaningful action, not page load) |
| S-07 | Network forms | Accepted connections per active member; share of members with ≥1 connection |
| S-08 | Chapters are alive | Chapters with ≥1 event or announcement in the last 90 days |
| S-09 | Programmes deliver | Mentorship matches completed with sessions logged; job applications per published vacancy; event attendance vs registration |

### 6.3 Finance and governance

| # | Criterion | Evidence |
| --- | --- | --- |
| S-10 | Ledger integrity | Trial balance balances after every posting batch; zero unbalanced entries |
| S-11 | Reconciliation is current | Share of provider settlements reconciled within the agreed window; unmatched items aged and explained |
| S-12 | Donor trust | Receipts issued for 100% of confirmed donations; published transparency report generated from the ledger, not a spreadsheet |
| S-13 | Governance is real | Elections run end-to-end on the platform with verified eligibility snapshots and independently verified results |
| S-14 | Separation of duties holds | Zero self-approved financial transactions |

### 6.4 Operations

| # | Criterion | Evidence |
| --- | --- | --- |
| S-15 | Availability meets NFR-01 | Monthly uptime ≥ 99.9% measured at the load balancer |
| S-16 | Recovery is proven | Restore drill executed on schedule, RPO ≤ 15 min and RTO ≤ 4 h demonstrated (NFR-09) |
| S-17 | Change is safe | Every deployed change passed CI gates; no migration applied without a verified backup |

### 6.5 Anti-metrics (explicitly not success)

- Raw signup count with no verification.
- Page views without a session or programme outcome.
- Feature count shipped.
- Social-media follower counts.

## 7. Non-goals

Stated so scope cannot drift:

- Multi-university tenancy or white-label SaaS.
- Acting as the university's official student information system or issuing academic
  credentials/transcripts.
- Storing card data; PAAN uses provider-hosted checkout or provider tokenisation only.
- Automated scraping of university systems. Any academic verification integration must be
  an authorised channel (PA-04, PA-25).
- Replacing legal identity verification (NID/passport) — evidence review is
  association-scoped and documented in the privacy policy requirements.

## 8. Relationship to the specification set

- Scope and requirement IDs: [`PRD.md`](PRD.md)
- Testable requirements: [`functional-requirements.md`](functional-requirements.md)
- Release gate: [`acceptance-criteria.md`](acceptance-criteria.md)
- Architecture rationale: [`../02-architecture/architecture-decisions.md`](../02-architecture/architecture-decisions.md)
- Operational commitments (NFR-01, NFR-08, NFR-09): [`../09-operations/backup-recovery.md`](../09-operations/backup-recovery.md)
