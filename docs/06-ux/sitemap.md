# PAAN · Sitemap

Complete route map for the three PAAN surfaces: public website, member portal,
and administration console, plus authentication and machine endpoints. Public
routes are fixed verbatim by the baseline (§10.2); portal and admin route
paths are derived — see the judgment-calls table at the end.

<!-- Traceability: PA-01, PA-01-010, PA-02, PA-04, PA-05, PA-06, PA-07, PA-08, PA-09, PA-10, PA-11, PA-12, PA-13, PA-14, PA-15, PA-16, PA-17, PA-19, PA-20, PA-21, PA-22, PA-23, PA-24, PA-26-001, NFR-13, NFR-14 -->

**Sources:** `requierments.md` §10.2 (public), §10.3 (portal), §10.4 (admin),
§11.1 (API groups); `docs/05-api/authentication.md` (auth routes, gates);
`docs/05-api/openapi.yaml` (API paths); framework docs `authentication.md`,
`verification.md`, `passwords.md` (`go.laravel.com` v0.2.0) for scaffold paths.

## Conventions

- **Rendering:** public pages are server-rendered Inertia pages with full HTML
  for crawlers (NFR-13, PA-01-009); portal and admin pages are Inertia pages
  with client-side navigation (coding-standards §2.6).
- **Access classes:** `public` (no session) · `auth` (session, email verified)
  · `member` (active membership) · `staff` (admin permission) · `signed`
  (signed link or idempotent webhook).
- API surface lives under `/api/v1` (baseline §11) and mirrors these pages;
  this document maps pages, not JSON endpoints.

```mermaid
flowchart TD
    subgraph PUB [Public website - server rendered]
        HOME["/"] --> ABOUT["/about, /about/mission, /leadership"]
        HOME --> NEWS["/news, /news/{slug}"]
        HOME --> EVENTS_P["/events, /events/{slug}"]
        HOME --> CHAPTERS_P["/chapters, /chapters/{slug}"]
        HOME --> ALUMNI["/alumni"]
        HOME --> DISTINGUISHED["/distinguished-alumni"]
        HOME --> GALLERY["/gallery"]
        HOME --> MEMBERSHIP_P["/membership"]
        HOME --> LEGAL["/contact, /privacy, /terms"]
    end
    subgraph AUTH [Authentication - session]
        LOGIN["/login"] --> REGISTER["/register"]
        LOGIN --> FORGOT["/forgot-password"]
        LOGIN --> MFA["/mfa/challenge"]
        REGISTER --> VERIFY["/email/verify"]
        FORGOT --> RESET["/password/reset/{token}"]
    end
    subgraph VERIF [Verification - authenticated, not yet a member]
        VHUB["/verification"] --> VCASE["/verification/cases/{case}"]
        VCASE --> VEVIDENCE["/verification/cases/{case}/evidence"]
        VCASE --> VSTATUS["/verification/cases/{case}"]
    end
    subgraph PORTAL [Member portal - active membership required]
        DASH["/portal/dashboard"] --> PPROFILE["/portal/profile"]
        DASH --> PDIR["/portal/directory"]
        DASH --> PCONN["/portal/connections"]
        DASH --> PCOMM["/portal/community"]
        DASH --> PMSG["/portal/messaging"]
        DASH --> PCAREER["/portal/careers"]
        DASH --> PMENTOR["/portal/mentorship"]
        DASH --> PEVENT["/portal/events"]
        DASH --> PCHAPTER["/portal/chapters"]
        DASH --> PDONATE["/portal/donations"]
        DASH --> PMEMBER["/portal/membership"]
        DASH --> PNOTIF["/portal/notifications"]
        DASH --> PSETTINGS["/portal/settings"]
    end
    subgraph ADMIN [Administration console - permission scoped]
        AHOME["/admin"] --> AUSERS["/admin/users"]
        AHOME --> AVERIF["/admin/verification"]
        AHOME --> ACONTENT["/admin/content"]
        AHOME --> AFIN["/admin/finance"]
        AHOME --> AGOV["/admin/governance"]
        AHOME --> AREPORTS["/admin/reports"]
        AHOME --> AROLES["/admin/roles"]
        AHOME --> AAUDIT["/admin/audit-logs"]
        AHOME --> ASETTINGS["/admin/settings"]
    end
    LOGIN -->|email verified + membership| DASH
    LOGIN -->|staff| AHOME
    LOGIN -->|membership pending| VHUB
    REGISTER --> VERIFY
    VERIFY --> VHUB
    VHUB -->|decision approved| DASH
    ALUMNI -->|public opt-in profile| PDIR
```

---

## 1. Public website (baseline §10.2 — routes verbatim)

| # | Page | Route | Rendering |
| --- | --- | --- | --- |
| 1 | Homepage | `/` | SSR, CMS-managed sections (PA-01-001) |
| 2 | About | `/about` | SSR |
| 3 | Mission and Vision | `/about/mission` | SSR |
| 4 | Leadership | `/leadership` | SSR |
| 5 | Alumni Directory | `/alumni` | SSR shell + public directory API (`GET /api/v1/directory/alumni`) |
| 6 | Distinguished Alumni | `/distinguished-alumni` | SSR |
| 7 | News | `/news` | SSR |
| 8 | News Detail | `/news/{slug}` | SSR |
| 9 | Events | `/events` | SSR |
| 10 | Event Detail | `/events/{slug}` | SSR |
| 11 | Chapters | `/chapters` | SSR |
| 12 | Chapter Detail | `/chapters/{slug}` | SSR |
| 13 | Gallery | `/gallery` | SSR |
| 14 | Membership | `/membership` | SSR |
| 15 | Contact | `/contact` | SSR |
| 16 | Privacy | `/privacy` | SSR |
| 17 | Terms | `/terms` | SSR |

Draft or unpublished content returns `404` on these routes (PA-01-003). Public
alumni output is an allow-list projection of `public` fields from opted-in
members only (PA-01-004, PA-07-002, NFR-14).

### Machine and operational endpoints

| Route | Purpose | Requirement |
| --- | --- | --- |
| `/sitemap.xml` | Published public URLs only; private routes disallowed | PA-01-010 |
| `/robots.txt` | Crawl policy consistent with indexability | PA-01-010, NFR-13 |
| `/up` | Health check for monitoring | PA-26-001 |

---

## 2. Authentication and account (session)

| Page / action | Route | Source |
| --- | --- | --- |
| Login | `GET/POST /login` (route name `login`) | Framework `authentication.md` scaffold; PAAN behaviour in `docs/05-api/authentication.md` §2.2 |
| Registration | `GET/POST /register` | Framework scaffold; PAAN flow in `authentication.md` §3.1 |
| Logout | `POST /logout` | Framework `inertia.md` scaffold; `authentication.md` §2.3 |
| Forgot password | `GET/POST /forgot-password` | Framework `passwords.md` scaffold; PAAN limits in `authentication.md` §4.1 |
| Reset password (link target) | `GET /password/reset/{token}` | `authentication.md` §4.1 |
| Set new password | `POST /auth/password/reset` | `authentication.md` §4.1 |
| Email verification notice | `/email/verify` (route name `verification.notice`) | `authentication.md` §3.2 |
| Email verification link | `/email/verify/{id}/{hash}` (signed, 60 min) | `authentication.md` §3.2 |
| Resend verification | `POST /email/verification-notification` | `authentication.md` §3.2 |
| MFA challenge | `/mfa/challenge` (after `TWO_FACTOR_REQUIRED`) | `authentication.md` §5 |
| Account recovery | `POST /auth/account-recovery` (API) | `authentication.md` §10 |

Post-login destination: intended URL, else member home `/portal/dashboard`
(route name `dashboard`) or `/admin` for staff with no member profile
(`authentication.md` §2.2).

---

## 3. Verification flow (authenticated, pre-membership)

These pages sit **outside** `/portal`: starting a case is allowed before
membership, portal access is not (`docs/08-testing/test-cases.md` TC-IDN-001).

| Page | Route | Notes |
| --- | --- | --- |
| Verification hub (my cases, start new case, status) | `/verification` | Redirect target when membership is pending (judgment — see §6) |
| Case detail: academic info, evidence, declaration, status, decision, appeal | `/verification/cases/{case}` | Workflow §9.1: academic info → evidence → queue → decision |
| Evidence upload / download | `/verification/cases/{case}/evidence` | Private storage, access-logged (PA-04-002, PA-03-007) |

---

## 4. Member portal (baseline §10.3 — sections verbatim, routes derived)

Access: authenticated + active membership (PA-05-006, `MEMBERSHIP_VERIFICATION_REQUIRED`
otherwise).

| Section (§10.3) | Pages (§10.3) | Route(s) |
| --- | --- | --- |
| Dashboard | Overview, activity, reminders | `/portal/dashboard` |
| Profile | View, edit, privacy | `/portal/profile`, `/portal/profile/edit`, `/portal/profile/privacy` |
| Directory | Search, filters, saved profiles | `/portal/directory`, `/portal/directory/saved` |
| Connections | Requests, connections | `/portal/connections`, `/portal/connections/requests` |
| Community | Feed, posts, groups | `/portal/community`, `/portal/community/groups` |
| Messaging | Inbox, conversations | `/portal/messaging`, `/portal/messaging/{conversation}` |
| Careers | Jobs, applications, referrals | `/portal/careers`, `/portal/careers/jobs/{job}`, `/portal/careers/applications`, `/portal/careers/referrals` |
| Mentorship | Mentor discovery, requests, sessions | `/portal/mentorship`, `/portal/mentorship/requests`, `/portal/mentorship/sessions` |
| Events | Discovery, registration, tickets | `/portal/events`, `/portal/events/{event}`, `/portal/events/tickets` |
| Chapters | My chapters, chapter activities | `/portal/chapters`, `/portal/chapters/{chapter}` |
| Donations | Campaigns, contribution history | `/portal/donations`, `/portal/donations/campaigns/{campaign}`, `/portal/donations/history` |
| Membership | Status, digital ID, documents | `/portal/membership`, `/portal/membership/card`, `/portal/membership/documents` |
| Notifications | All notifications, preferences | `/portal/notifications`, `/portal/notifications/preferences` |
| Settings | Security, privacy, account | `/portal/settings`, `/portal/settings/security`, `/portal/settings/privacy`, `/portal/settings/account` |

Notes:

- Directory search parameters mirror `GET /api/v1/directory/search`
  (`q`, `graduation_year`, `batch`, `department`, `country`, `city`, `industry`,
  `skill`, `mentorship`, `sort`, `page`, `per_page`); saved profiles are
  owner-only (PA-07-005).
- Event registration and donation checkout happen inside
  `/portal/events/{event}` and `/portal/donations/campaigns/{campaign}`
  respectively (screens SS-07 and SS-08 in
  `screen-specifications.md`); both call idempotent API endpoints.
- Unauthenticated or unverified visitors hitting any `/portal/*` route are
  redirected (web) or receive `401`/`403` with the standard envelope (API) —
  `authentication.md` §13 checklist A-01.

---

## 5. Administration console (baseline §10.4 — pages verbatim, routes derived)

Access: staff session + scoped permission (RBAC = role + scope + ownership,
deny by default). Every page implements empty, loading, error, confirmation,
and permission-denied states (PA-22-003, baseline §10.4).

| # | Page (§10.4) | Route | Primary API group |
| --- | --- | --- | --- |
| 1 | Overview dashboard | `/admin` | `/api/v1/reports/overview` |
| 2 | User management | `/admin/users` | `/api/v1/admin/users` |
| 3 | Academic registry | `/admin/academic` | `/api/v1/academic/records` |
| 4 | Department management | `/admin/academic/departments` | `/api/v1/academic/departments` |
| 5 | Batch management | `/admin/academic/batches` | `/api/v1/academic/cohorts` |
| 6 | Verification queue | `/admin/verification` | `/api/v1/verification/queue` |
| 7 | Membership management | `/admin/memberships` | `/api/v1/memberships` |
| 8 | Directory moderation | `/admin/directory` | `/api/v1/directory/*` |
| 9 | Content management | `/admin/content` | `/api/v1/cms/pages`, `/api/v1/cms/articles` |
| 10 | Media library | `/admin/media` | `/api/v1/cms/media` |
| 11 | Events management | `/admin/events` | `/api/v1/events` |
| 12 | Chapter management | `/admin/chapters` | `/api/v1/chapters` |
| 13 | Career management | `/admin/careers` | `/api/v1/careers/*` |
| 14 | Mentorship management | `/admin/mentorship` | `/api/v1/mentorship/*` |
| 15 | Financial dashboard | `/admin/finance` | `/api/v1/reports/finance` |
| 16 | Chart of accounts | `/admin/finance/accounts` | `/api/v1/finance/accounts` |
| 17 | Budgets | `/admin/finance/budgets` | `/api/v1/finance/budgets` |
| 18 | Journal entries | `/admin/finance/journals` | `/api/v1/finance/journals` |
| 19 | Expenses | `/admin/finance/expenses` | `/api/v1/finance/expenses` |
| 20 | Approvals | `/admin/finance/approvals` | `/api/v1/finance/journals/{journal}/approve` |
| 21 | Donations | `/admin/finance/donations` | `/api/v1/donations` |
| 22 | Fundraising campaigns | `/admin/fundraising` | `/api/v1/fundraising/campaigns` |
| 23 | Reconciliation | `/admin/finance/reconciliation` | `/api/v1/finance/reconciliation` |
| 24 | Financial statements | `/admin/finance/statements` | `/api/v1/finance/reports/*` |
| 25 | Scholarships | `/admin/scholarships` | `/api/v1/scholarships/*` |
| 26 | Governance | `/admin/governance` | `/api/v1/governance/*` |
| 27 | Committees | `/admin/governance/committees` | `/api/v1/governance/committees` |
| 28 | Elections | `/admin/governance/elections` | `/api/v1/governance/elections` |
| 29 | Reports | `/admin/reports` | `/api/v1/reports/*` |
| 30 | Roles and permissions | `/admin/roles` | `/api/v1/admin/roles`, `/api/v1/admin/permissions` |
| 31 | Audit logs | `/admin/audit-logs` | `/api/v1/admin/audit-logs` |
| 32 | System settings | `/admin/settings` | `/api/v1/admin/settings` |

Sub-detail routes follow the same pattern (`/admin/users/{user}`,
`/admin/events/{event}`, …) and are specified per screen in
`screen-specifications.md`.

---

## 6. Access gates and redirects

| Condition | Web | API | Requirement |
| --- | --- | --- | --- |
| Guest on any `/portal/*` or `/admin/*` | Redirect to `/login` | `401 UNAUTHENTICATED` | `authentication.md` §13 A-01 |
| Email not verified | Redirect to `/email/verify` | `403 EMAIL_NOT_VERIFIED` | PA-02-002 |
| No active membership on `/portal/*` | Redirect to `/verification` | `403 MEMBERSHIP_VERIFICATION_REQUIRED` | PA-05-006, PA-07-003 |
| Suspended member | Denied at request time | `403 MEMBERSHIP_NOT_ACTIVE` | PA-05-006 |
| Staff without permission on an admin page | Permission-denied state (HTTP 403 page) | `403 FORBIDDEN` | PA-22-003, FR-X-001 |
| Draft content on a public route | `404` | `404 NOT_FOUND` | PA-01-003 |

---

## 7. Judgment calls (baseline silent)

| # | Decision | Basis and flag |
| --- | --- | --- |
| 1 | Member portal routes are prefixed `/portal/*` | Baseline §10.3 lists section names, not URLs. `/portal/dashboard` is used verbatim in `docs/08-testing/test-cases.md` (TC-IDN-001); the prefix also avoids collisions with the fixed public routes `/events` and `/chapters` (§10.2). **Conflict to reconcile:** `docs/05-api/authentication.md` §2.2 names the post-login destination `/dashboard`. Reviewer should align that prose with `/portal/dashboard`. |
| 2 | Admin routes are `/admin/<page>` slugs | Baseline §10.4 lists page names only; `/admin` as the staff home is fixed by `authentication.md` §2.2. Slugs follow the API group names in `openapi.yaml` where one exists (rows 2, 6, 16–24, 30–32). |
| 3 | Verification pages live at `/verification/*`, outside the portal | Baseline §9.1 + `authentication.md` §6: case work happens before membership exists; TC-IDN-001 expects a redirect to a verification notice page for pending members. |
| 4 | `/login`, `/register`, `/logout`, `/forgot-password` web paths | Framework scaffold paths (`go.laravel.com` docs `authentication.md`, `passwords.md`); PAAN overrides only the password-reset link target (`/password/reset/{token}`, `authentication.md` §4.1). |
| 5 | `/mfa/challenge` path | `authentication.md` §5 defines the MFA exchange but no web path; framework-style slug chosen. |
| 6 | No public profile detail route in §10.2 | The API exposes `GET /api/v1/directory/alumni/{profile}` and PA-01-004 implies public profile pages, but the baseline fixes only `/alumni`. If a detail page is wanted, add `/alumni/{slug}` as an approved amendment — not assumed here. |
| 7 | Sub-page slugs under each portal/admin section (`/portal/settings/security`, `/admin/finance/journals`, …) | Derived from the baseline page lists; no source fixes second-level URLs. |
