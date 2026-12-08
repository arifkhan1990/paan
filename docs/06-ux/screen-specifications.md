# PAAN · Screen Specifications

Per-screen specifications for the twelve major screens: purpose, route, page
component, data, actions, states (empty / loading / error / confirmation /
permission-denied), validation messages, and accessibility. Compact and
precise — implementation pulls exact tokens from
[`design-system.md`](design-system.md), exact routes from
[`sitemap.md`](sitemap.md), exact endpoints from
`../05-api/openapi.yaml`.

<!-- Traceability: PA-01-001..010, PA-02, PA-04-001..010, PA-05-001..009, PA-06-001..007, PA-07-001..007, PA-08, PA-09-001..006, PA-12-001..010, PA-15-001..006, PA-20-001..006, PA-22-001..007, PA-23-002, NFR-04, NFR-05, NFR-13, NFR-14, NFR-15, DEC-06, DEC-11 -->

**Shared rules for every screen**

- States: every screen that renders remote data implements **loading**,
  **error**, and **empty**; every destructive or financially consequential
  action implements **confirmation**; every permission-gated screen implements
  **permission-denied** (PA-22-003 for admin pages; the same components are
  reused in the portal).
- Errors render from the standard envelope (`code`, `message`,
  `request_id`); clients branch on `code`, never on `message`
  (`docs/README.md` §API).
- Forms: react-hook-form + zod on the client, server `VALIDATION_FAILED`
  `details.errors` merged onto the same fields (coding-standards §2.2).
  Message copy in this document is UI copy (judgment call J-4).
- Accessibility: WCAG 2.2 AA; each screen lists its screen-specific checks on
  top of the global checklist in `design-system.md` §5.
- Page components: public `resources/js/pages/Public/*`, portal
  `resources/js/pages/*` (`Dashboard.tsx`, `Profile.tsx`, … per
  coding-standards §2.1), admin `resources/js/pages/Admin/*` (judgment J-2).

---

## SS-01 · Public homepage

| | |
| --- | --- |
| **Purpose** | Institutional first impression; CMS-managed sections; entry point to directory, events, news, membership (PA-01-001) |
| **Route** | `/` — server-rendered (NFR-13, PA-01-009) |
| **Component** | `Public/Home.tsx` (pattern from coding-standards §2.6) |
| **Data** | `GET /api/v1/cms/homepage` (unauthenticated) → section layout; `GET /api/v1/cms/articles?status=published` for the news strip; `GET /api/v1/events` (public sees `published`+ only, PA-01-005); server props for aggregate stats |
| **Actions** | Navigate to section CTAs (gold `default` button); share (OG/Twitter cards render server-side, PA-01-008) |
| **States** | *Loading:* SSR ships HTML — no spinner; client hydration keeps layout. *Empty:* a section with no content is omitted from layout, not rendered blank. *Error:* page-level error state with Retry; `request_id` collapsed. *Confirmation:* none. *Permission-denied:* n/a (public) |
| **A11y** | One `h1`; landmarks `header/nav/main/footer`; skip link; hero steps down type at base; carousels expose controls and pause on focus |
| **Notes** | Editing a section in the admin console changes `/` on next request, no deploy (PA-01-001); axe scan must be clean (PA-01-007) |

---

## SS-02 · Alumni directory (public preview + member search)

Two surfaces, one visual pattern, different entitlements.

### SS-02a · Public directory preview

| | |
| --- | --- |
| **Purpose** | Public, opt-in preview of alumni; recruitment and SEO surface (PA-01-004, PA-07-002, DEC-11) |
| **Route** | `/alumni` — SSR shell + client list |
| **Component** | `Public/AlumniDirectory.tsx` |
| **Data** | `GET /api/v1/directory/alumni` (unauthenticated; params `q`, `graduation_year`, `department`, `country`, `sort`, `page`, `per_page`) → only profiles with `public_directory_opt_in`, fields set to `public` only; never email, phone, exact address |
| **Actions** | Filter (name/graduation year/department/country), sort, paginate, open entry (`GET /directory/alumni/{profile}`) |
| **States** | *Empty:* "No alumni match these filters" + Clear filters. *Loading:* skeleton cards. *Error:* inline error + Retry. *Confirmation:* none. *Permission-denied:* n/a |
| **Validation** | Search `q` ≤ 100 chars; invalid page → `422 VALIDATION_FAILED` → error state, filters preserved in the query string |
| **A11y** | Filter form has a `label`; results count announced via `aria-live="polite"`; pagination nav labelled |

### SS-02b · Member directory search

| | |
| --- | --- |
| **Purpose** | Verified members search the full directory with the baseline filter set (PA-07-003, PA-07-004) |
| **Route** | `/portal/directory`, saved list `/portal/directory/saved` |
| **Component** | `Directory.tsx`, `Directory/Saved.tsx` |
| **Data** | `GET /api/v1/directory/search` (permission `directory.search`) with `q`, `graduation_year`, `batch`, `department`, `country`, `city`, `industry`, `skill`, `mentorship`, `sort`, cursor/page; facets from `GET /api/v1/directory/facets`; saved via `GET/POST /api/v1/directory/saved`, `DELETE /directory/saved/{profile}` |
| **Actions** | Combine filters (chips, URL-synced), sort, save/unsave (owner-only, PA-07-005), open profile, send connection request (SS-03 cross-link), block-aware (PA-07-006) |
| **States** | *Empty:* "No members match these filters" + Clear all. *Loading:* skeleton rows. *Error:* Retry. *Permission-denied:* `403 MEMBERSHIP_VERIFICATION_REQUIRED` → gate copy linking to `/verification` (PA-07-003). *Confirmation:* removing a saved profile asks once |
| **Validation** | Unknown facet value → `422`; sort limited to stable documented options (PA-07-007) |
| **A11y** | Active filters as removable chips with labels; result count live region; no search history that could expose private filters is stored |

---

## SS-03 · Profile view / edit with per-field visibility

| | |
| --- | --- |
| **Purpose** | Members own their public and professional data; academic data stays registry-owned (PA-06-001..007) |
| **Routes** | View `/portal/profile`, edit `/portal/profile/edit`, privacy `/portal/profile/privacy` |
| **Components** | `Profile.tsx`, `Profile/Edit.tsx`, `Profile/Privacy.tsx` |
| **Data** | `GET /api/v1/profiles/me` (full own profile, `profile.view.own`); public view `GET /api/v1/profiles/{profile}` filtered by viewer entitlement (PA-07-001); completeness `GET /profiles/me/completeness` (PA-06-004); visibility map `GET /profiles/me/visibility`; sub-resources `POST/PATCH/DELETE` on `/profiles/me/employments`, `/educations`, `/skills`, `/links`; photo `POST /profiles/me/photo` |
| **Actions** | Edit personal/professional fields; add/remove structured rows (employments, educations, skills, links, PA-06-007); upload photo; set per-field visibility (`PUT /profiles/me/visibility` bulk, `PATCH /profiles/me/visibility/{field}` single); toggle `public_directory_opt_in` (DEC-11); preview how each viewer class sees the profile |
| **States** | *Empty:* profile with completion prompt — "Add your current role to reach 60%" + CTA. *Loading:* skeleton. *Error:* field-level or page-level with Retry. *Confirmation:* removing an employment/education row; switching a field to `private` when it is currently public. *Permission-denied:* editing academic fields renders read-only with "Managed by the association registry" (PA-06-003) |
| **Validation** | `displayName` 2–120 chars; `biography` ≤ 500; `headline` ≤ 160; `visibility ∈ {public, verified_members, connections, private}`; contact fields (`email`, `phone`, `exact_address`) **cannot be `public`** — UI disables the option and explains why (PA-06-002). Server `422` maps to the same messages |
| **A11y** | Visibility select has helper text naming who can see each level; completion indicator announced politely; every structured row's remove button labelled with the row name |
| **Notes** | Visibility changes apply immediately across directory and public projections (PA-06-005); no profile surface ever returns a verification document URL (PA-06-006) |

---

## SS-04 · Verification submission flow

Workflow §9.1: registration → email verification → academic information →
evidence → reviewer queue → decision (approved → member portal; rejected →
reason → appeal/resubmit).

| | |
| --- | --- |
| **Purpose** | An applicant creates and tracks an alumni verification case (PA-04) |
| **Routes** | Hub `/verification`; case `/verification/cases/{case}` (multi-step) |
| **Components** | `Verification/Index.tsx`, `Verification/Case.tsx` (steps: academic → evidence → declaration → status) |
| **Data** | `GET/POST /api/v1/verification/cases`; step 1 body per `VerificationCaseRequest`: `academic {university_id, faculty_id, department_id*, programme_id*, cohort_id, student_id, admission_year, graduation_year}`; step 2 evidence `POST /verification/cases/{case}/evidence` (types `student_id`, `transcript`, `certificate`, `university_letter`, `other` — PA-04-002); step 3 declaration `{truthful: true, consent_to_check: true}`; status `GET /verification/cases/{case}`; history `GET /verification/cases/{case}/timeline`; submit `POST /verification/cases/{case}/submit`; withdraw `POST …/withdraw`; appeal `POST …/appeal`; resubmit `POST …/resubmit` |
| **Actions** | Start case, save draft, upload/download evidence, submit, withdraw, appeal a rejection (within 30 days, BR-MEM-022), resubmit with prior history preserved (PA-04-005) |
| **States** | *Loading:* step skeleton. *Empty:* "No verification case yet" + Start. *Error:* `422` field errors; upload failure shows per-file error with Retry; `409 CONFLICT` on duplicate in-flight case. *Confirmation:* submit ("Your case will be sent to a reviewer"); withdraw; appeal. *Permission-denied:* `403 EMAIL_VERIFICATION_REQUIRED` → link to `/email/verify` (PA-02-002, PA-04-001); self-decision attempt by a reviewer returns `SELF_REVIEW_FORBIDDEN` (BR-MEM-006) |
| **Validation** | Declaration checkboxes must be exactly `true`; evidence file type/size limits per private-storage rules; `student_id` ≤ 60 chars; years 1950–2100; duplicate identity raises `duplicate_flag` — UI shows "We found a possible duplicate" and routes to review, never auto-merges (PA-04-006) |
| **A11y** | Wizard announces step "2 of 3" via live region; errors summarized at step top; file upload announces progress; status timeline is a semantic list |
| **Notes** | Statuses: `draft → submitted → under_review → verified / rejected / escalated`; rejection always shows the reviewer's reason (PA-04-010); decision requires named reviewer + reason (PA-04-003); approval allocates the Alumni ID once (PA-05-003, DEC-03) |

---

## SS-05 · Member dashboard

| | |
| --- | --- |
| **Purpose** | Post-login home: overview, activity, reminders (baseline §10.3) |
| **Route** | `/portal/dashboard` (route name `dashboard`) |
| **Component** | `Dashboard.tsx` |
| **Data** | Membership `GET /api/v1/memberships/me` (status, Alumni ID, expiry); completeness `GET /profiles/me/completeness`; unread count `GET /notifications`; pending requests `GET /connections/requests`; upcoming registrations `GET /events` (own registrations); case status `GET /verification/cases` (own) |
| **Actions** | Resume incomplete tasks (renew membership, complete profile, submit evidence); open reminders; deep-link to sections |
| **States** | *Empty:* first-run welcome — "Your profile is 40% complete" + primary CTA; no activity yet. *Loading:* stat-tile skeletons. *Error:* per-widget error + Retry (one failing widget never blanks the page). *Confirmation:* none. *Permission-denied:* membership gate — never rendered; visitors are redirected to `/verification` (PA-05-006) |
| **A11y** | Stat tiles are a labelled list; reminder order is DOM order; every widget heading is a real heading |

---

## SS-06 · Messaging

| | |
| --- | --- |
| **Purpose** | Member conversations with moderation, blocking, and retention (PA-09) |
| **Routes** | Inbox `/portal/messaging`, conversation `/portal/messaging/{conversation}` |
| **Components** | `Messaging.tsx` (list + thread, two-pane ≥ `lg`, stacked below) |
| **Data** | `GET /api/v1/messages/conversations` (page, archived filter); `GET /messages/conversations/{conversation}` (participants); `POST /messages/conversations` (start); `POST /messages/conversations/{conversation}/messages` (send); `POST …/read`; attachments `POST …/attachments` (authorized, time-limited URLs, PA-09-002); report `POST /messages/{message}/report` |
| **Actions** | Start conversation, send message, attach file, mark read, archive, report abuse, block participant (PA-09-004) |
| **States** | *Empty:* "No conversations yet" + Find members CTA. *Loading:* thread skeleton. *Error:* send failure keeps the draft and offers Retry; `403 MESSAGE_BLOCKED` shows "You can't message this member". *Confirmation:* report submit; block member. *Permission-denied:* suspended member denied at request time (PA-05-006) |
| **Validation** | Message 1–5000 chars; attachment types/size per upload policy; `409 CONFLICT` when the conversation was archived mid-send |
| **A11y** | Thread is a list with sender names in text (not color alone); new messages announced `polite`; Enter sends but Shift+Enter inserts a newline and the shortcut is documented in help text |
| **Notes** | Non-participants get `404`-preferred denial (PA-09-001); retention job applies the configured policy (PA-09-005); notifications honour per-category preferences (PA-09-006) |

---

## SS-07 · Event registration

Workflow §9.3: published → registration open → capacity checked → ticket
reserved → payment if required → confirmed → QR → check-in.

| | |
| --- | --- |
| **Purpose** | Discover events and register with capacity-safe, idempotent confirmation (PA-12) |
| **Routes** | Discovery `/portal/events` (public list `/events`), detail+registration `/portal/events/{event}`, tickets `/portal/events/tickets` |
| **Components** | `Events.tsx`, `Events/Show.tsx`, `Events/Tickets.tsx` |
| **Data** | `GET /api/v1/events` (public callers see `published`+ only, PA-01-005); `GET /events/{event}` (ticket types, capacity, window); register `POST /api/v1/events/{event}/registrations` with `Idempotency-Key`, body `{ticket_type_id, quantity (1–10), guests[] (≤ 9, name/dietary), payment_reference}`; own registration `GET /event-registrations/{registration}`; list `GET /events/{event}/registrations` (`event.registration.view`) |
| **Actions** | Filter events, choose ticket type and quantity, add guests, pay if `requires_payment`, view QR ticket, cancel (promotes waitlist, PA-12-003), download certificate after completion (PA-12-008) |
| **States** | *Empty:* "No upcoming events" + calendar CTA. *Loading:* card skeletons. *Error:* `409 CAPACITY_EXCEEDED` → "This ticket type is full — join the waitlist?"; `422` field errors; payment failure `PAYMENT_FAILED` with Retry. *Confirmation:* registration summary before submit; cancellation confirm dialog. *Permission-denied:* guest on the register CTA → `/login` with intended URL |
| **Validation** | `quantity ≥ 1` and ≤ `max_per_registration`; guests ≤ quantity − 1; registration window open (closes at `registration_closes_at` or event start, BR-EVT-003); free tickets still create a `confirmed` registration |
| **A11y** | Ticket choice is a radio group with prices in text; capacity shown as text ("12 seats left"); QR ticket has an equivalent human-readable code; result announced politely |
| **Notes** | Paid flow: `pending_payment` → provider webhook confirms → `confirmed`; **browser redirect to the success page is not confirmation** (PA-12-004, §9.2 rule); QR is single-use and revocable (PA-12-005); capacity holds under concurrency (PA-12-002) |

---

## SS-08 · Donation checkout

Workflow §9.2: campaign → payment intent → provider checkout → signed webhook
→ verify + idempotency → balanced journal entry → receipt. Success-page
redirect ≠ confirmation (§9.2).

| | |
| --- | --- |
| **Purpose** | Take a donation with donor-selectable anonymity and a retrievable receipt (PA-15) |
| **Routes** | Campaign list `/portal/donations`, checkout `/portal/donations/campaigns/{campaign}`, history `/portal/donations/history` (public campaign pages may link here) |
| **Components** | `Donations.tsx`, `Donations/Checkout.tsx`, `Donations/History.tsx` |
| **Data** | Campaigns `GET /api/v1/donations/campaigns`; create `POST /api/v1/donations` with `Idempotency-Key`, body `{amount, fund_id?, donor_name?, donor_email?, anonymous?, message?, method, return_url}` → `201` donation in `pending` + payment intent; status `GET /donations/{donation}`; receipt `GET /donations/{donation}/receipt` (PA-15-003); own history `GET /donations` (own rows) |
| **Actions** | Choose amount and fund, enter donor details, toggle anonymity (DEC-06), submit → provider checkout → return; download receipt; view history |
| **States** | *Empty:* "You haven't made a contribution yet" + campaign CTA. *Loading:* campaign cards; checkout button shows spinner. *Error:* `422` field errors; `409 IDEMPOTENCY_KEY_REUSED` → show existing pending donation instead of double-charging; `PAYMENT_FAILED` → Retry; webhook-pending state "Confirming your payment…" polls status. *Confirmation:* amount/fund summary before redirect; refund requests confirm. *Permission-denied:* n/a for giving (public allowed); history requires session |
| **Validation** | `amount > 0`, currency rules per fund; `donor_email` format when not anonymous; receipt number unique per period (PA-15-003) |
| **A11y** | Amount input inputmode decimal with visible label; provider redirect announced ("Leaving to complete payment"); status updates polite live region |
| **Notes** | Anonymous donations render donor as "Anonymous" everywhere except finance views (PA-15-004, DEC-06); confirmation arrives only via verified provider notification + reconciliation (PA-15-001, §9.2); BDT equivalent stored alongside original currency, amount, exchange rate (PA-15-002); donations never mutate membership (PA-15-006) |

---

## SS-09 · Admin verification queue

| | |
| --- | --- |
| **Purpose** | Reviewers triage and decide verification cases; department coordinators see in-scope cases only (PA-04, DEC-05) |
| **Route** | `/admin/verification` |
| **Component** | `Admin/Verification/Queue.tsx` |
| **Data** | `GET /api/v1/verification/queue` (permission `verification.view`) or `GET /verification/cases` with `status`, `department`, `assigned`, `sort`, `page`, `per_page`; case detail `GET /verification/cases/{case}`; timeline `GET …/timeline`; assign `POST …/assign`; review `POST …/review`; decide `POST …/approve` / `…/reject` |
| **Actions** | Filter queue, open case, view evidence (download is access-logged, PA-03-007), request info, assign, approve (allocates Alumni ID, PA-05-003), reject with reason code + text (PA-04-003), escalate |
| **States** | *Empty:* "No cases match this filter". *Loading:* table skeleton. *Error:* Retry with `request_id`. *Confirmation:* approve and reject dialogs — reject requires a reason before submit; approval states the membership side-effect. *Permission-denied:* content editor opening the queue gets `403 FORBIDDEN` → permission-denied state naming `verification.view` (PA-04-004); auditor read-only; self-decision blocked (`MAKER_CHECKER_SELF_APPROVAL` / `SELF_REVIEW_FORBIDDEN`, BR-MEM-006) |
| **Validation** | Decision requires reviewer identity and non-empty reason (`422` otherwise, PA-04-003); `403` on out-of-scope department (DEC-05); `INVALID_STATE_TRANSITION` on deciding an already-decided case |
| **A11y** | Table headers with `aria-sort`; status badges carry text; evidence viewer is a dialog with focus trap; confirmations move focus to the reason field |
| **Notes** | Queue statuses `draft/submitted/under_review/escalated/verified/rejected`; appeal review must be a different reviewer (PA-04-007); every decision writes an audit row (PA-24) |

---

## SS-10 · Admin finance dashboard

| | |
| --- | --- |
| **Purpose** | Data-rich operational view of ledger health, approvals, budgets, and funds (baseline §10.4; PA-14) |
| **Route** | `/admin/finance` (statements `/admin/finance/statements`, approvals `/admin/finance/approvals`, … per `sitemap.md` §5) |
| **Component** | `Admin/Finance/Dashboard.tsx` |
| **Data** | `GET /api/v1/reports/finance` (permission `finance.report.view`; params `date_from`, `date_to`, `fund`); `GET /finance/reports/trial-balance`, `/income-statement`, `/balance-sheet`; pending approvals `GET /finance/journals` (status filter) + `GET /finance/expenses`; budgets `GET /finance/budgets`; reconciliation `GET /finance/reconciliation` |
| **Actions** | Change period/fund filters, drill into journals/expenses, submit/approve/reject journal (`POST /finance/journals/{journal}/submit|approve|reject`), reverse a posted entry (`…/reverse`), approve budgets, match/close reconciliation, export report (`POST /reports/exports` → `202` background job, PA-23-003) |
| **States** | *Empty:* "No postings in this period" + Post journal CTA. *Loading:* stat-tile + chart skeletons. *Error:* report error + Retry; `422 LEDGER_UNBALANCED` shown on the journal form, not the dashboard. *Confirmation:* approve, reject, reverse, close period — each names the entry and amount. *Permission-denied:* member without `finance.report.view` → permission-denied state; chapter coordinator sees chapter-scoped figures only (PA-23-002) |
| **Validation** | Σ debit = Σ credit before submit (PA-14-001); maker ≠ checker — preparer's own approval attempt is denied (`MAKER_CHECKER_SELF_APPROVAL`, PA-14-006); posting into a closed fiscal period denied (PA-14-009, DEC-08) |
| **A11y** | Charts have data-table equivalents; amounts use tabular numerals and text, never color-only variance; approval buttons state the amount in the label |
| **Notes** | Posted entries immutable — corrections via reversal + correcting entry (`docs/README.md`); every financial action audit-logged with approval reference (PA-14-008, PA-24-006) |

---

## SS-11 · Admin content editor

| | |
| --- | --- |
| **Purpose** | Draft → review → publish for pages, articles, announcements, menus, homepage, SEO (PA-01-003, PA-20) |
| **Route** | `/admin/content` (list), `/admin/content/pages/{page}`, `/admin/content/articles/{article}`, `/admin/media`, plus `/admin` homepage/SEO editors |
| **Component** | `Admin/Content/Editor.tsx` (shared by pages, articles, announcements) |
| **Data** | `GET/POST /api/v1/cms/pages`, `GET/PATCH /cms/pages/{page}`, `POST /cms/pages/{page}/publish`; same pattern for `/cms/articles` and `/cms/announcements`; media `GET/POST /cms/media`; menus `GET/POST /cms/menus`; homepage `GET/PUT /cms/homepage` (permission `cms.homepage.manage`); SEO `GET/PUT /cms/seo` |
| **Actions** | Create/edit with sanitised rich text (PA-20-001), save draft, submit for review, publish (requires `content.publish`, PA-20-002), schedule publish (PA-20-004), view revisions and roll back (PA-20-003), upload media with mandatory alt text for public assets (PA-20-005), edit menus/homepage/SEO without deploys (PA-20-006) |
| **States** | *Empty:* "No pages yet" + Create. *Loading:* editor skeleton (never a half-rendered form). *Error:* `422` field errors; `409 CONFLICT` on concurrent edit → "This page changed since you opened it" with Reload. *Confirmation:* publish, schedule, unpublish, delete, rollback. *Permission-denied:* editor without `content.publish` sees Save disabled with "Publishing requires the content.publish permission" (PA-20-002) |
| **Validation** | Title required, slug unique (`404` on draft public URL is expected, PA-01-003); sanitised body rejects disallowed tags at render (PA-20-001); scheduled time must be future; SEO description ≤ 160 chars |
| **A11y** | Rich-text toolbar is keyboard-operable with `aria-pressed` states; revision list is a table; unsaved-changes warning on navigation |
| **Notes** | Every publish creates an immutable revision (PA-20-003); scheduled promotion emits `ContentPublished` (PA-20-004) |

---

## SS-12 · Admin role management

| | |
| --- | --- |
| **Purpose** | Seeded roles and permissions as data; assignment, temporary elevation, handover (PA-22) |
| **Route** | `/admin/roles` (list/detail), assignment dialog on `/admin/users/{user}` |
| **Components** | `Admin/Roles/Index.tsx`, `Admin/Roles/Show.tsx`, `Admin/Users/AssignRoleDialog.tsx` |
| **Data** | `GET /api/v1/admin/roles` (permission `role.view`), `POST /admin/roles`, `PATCH /admin/roles/{role}` (`role.manage`, `x-audit: required`); permission catalogue `GET /admin/permissions`; assignment `GET/PUT /admin/users/{user}/roles`; user lifecycle `POST /admin/users/{user}/suspend|reinstate` |
| **Actions** | Create/edit custom role, attach permission set, assign/revoke role on a user, set expiry on temporary elevation (PA-22-002), suspend/reinstate users (PA-22-007) |
| **States** | *Empty:* "No custom roles" + seeded-roles explanation. *Loading:* table skeleton. *Error:* `409 CONFLICT` on duplicate role name; `422` on empty permission set. *Confirmation:* delete/modify a role ("N users will lose these permissions"); suspend user (requires reason). *Permission-denied:* non-`role.manage` viewer gets read-only with `403 FORBIDDEN` naming `role.manage` |
| **Validation** | Role name unique, 2–60 chars; at least one permission; assignment cannot exceed the actor's own permission set; MFA-required roles (`owner`, `super admin`, `treasurer`, `finance approver`, `election board`, `auditor`) reject assignment to a user without MFA (`MFA_REQUIRED_FOR_ROLE`, PA-02-006); last platform owner cannot be removed (`LAST_PLATFORM_OWNER`) |
| **A11y** | Permission matrix is a real table with grouped checkboxes and per-group "select all"; expiry date input has helper text; assignment result announced politely |
| **Notes** | Effective permissions refresh on the next request without logout (PA-22-004); every change writes before/after audit metadata (PA-22-006); tenured handover removes scoped permissions and audits the handover (PA-22-005) |

---

## Judgment calls (baseline silent)

| # | Decision | Basis |
| --- | --- | --- |
| J-1 | Verification screens live outside `/portal` at `/verification/*` | §9.1 workflow runs before membership exists; TC-IDN-001 expects pending members to be redirected to a verification page, never the portal |
| J-2 | Admin page components under `resources/js/pages/Admin/*` | coding-standards §2.1 fixes "one page component per screen" but not a folder for admin; `docs/10-ai-development/AGENTS.md` §1 lists portal pages at the top level with lowercase names (`dashboard.tsx`), while coding-standards §2.1 shows capitalized names (`Dashboard.tsx`) — this document follows coding-standards; reviewer should reconcile the two lists |
| J-3 | Two-pane messaging ≥ `lg`, stacked below | No baseline guidance; follows `design-system.md` §6 breakpoints |
| J-4 | Quoted UI copy ("No cases match this filter", …) | Baseline fixes behaviour, not strings; copy follows the empty/error patterns in `design-system.md` §4.10 and must be externalised as i18n keys (NFR-15) |
| J-5 | Donation/event checkout pages sit under `/portal/…` while public `/events` and campaign pages link into them | §10.3 places Donations and Events sections in the portal; payment initiation requires an Idempotency-Key and session context per `openapi.yaml` |
| J-6 | Dashboard widget composition (membership, completeness, notifications, requests, registrations) | §10.3 says "Overview, activity, reminders" without naming widgets; each widget maps to a documented endpoint listed in SS-05 |
