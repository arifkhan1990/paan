# PAAN — Test Cases

Concrete cases for the scenarios that would be expensive to get wrong. Strategy and layers:
[`testing-strategy.md`](testing-strategy.md). Requirement IDs trace to
[`../01-product/functional-requirements.md`](../01-product/functional-requirements.md).

Each case records: **ID · layer · requirements · preconditions · steps · expected result**.
Cases are written to be implementable directly as a Go test (`tests.New(t)` + named client
calls) unless marked *manual* or *script*.

Prefixes: `TC-IDN` identity · `TC-VER` verification · `TC-MEM` membership · `TC-PRF` profiles ·
`TC-DIR` directory · `TC-NET` networking · `TC-MSG` messaging · `TC-CAR` careers ·
`TC-MEN` mentorship · `TC-EVT` events · `TC-CHP` chapters · `TC-FIN` finance ·
`TC-GIV` giving · `TC-GOV` governance · `TC-CMS` CMS · `TC-COM` communication ·
`TC-REP` reporting · `TC-AUD` audit · `TC-PLT` platform · `TC-OPS` operations.

---

## 1. Baseline critical scenarios (mandatory)

These twelve come from the baseline's "Critical test scenarios" list and must exist before
release.

### TC-IDN-001 — Unverified user cannot enter the verified member portal

- **Layer:** feature/HTTP + authorization.
- **Requirements:** PA-01-004, PA-05-006, PA-07-003, FR-X-001.
- **Preconditions:** user registered and email-verified, no `memberships` row (or
  `pending_verification`).
- **Steps:**
  1. `client.ActingAs(&user).Get("/portal/dashboard")`.
  2. `client.ActingAs(&user).GetJSON("/api/v1/directory/search?q=a")`.
  3. `client.ActingAs(&user).Post("/api/v1/verification-cases", …)`.
- **Expected:** (1) redirect to the verification notice page, never the portal; (2) `403` with
  `MEMBERSHIP_VERIFICATION_REQUIRED`; (3) `201` — starting a case is allowed, portal access is
  not. No membership row is created by any of the three calls.

### TC-PRF-001 — Member cannot read another member's private field

- **Layer:** feature/HTTP.
- **Requirements:** PA-06-001/002, PA-07-001, FR-X-010, NFR-14.
- **Preconditions:** two verified members A and B; B's `phone` visibility `private`, `city`
  visibility `verified_members`.
- **Steps:**
  1. A requests B's profile via `GET /api/v1/members/{B}`.
  2. A requests B's profile via the Inertia directory page.
  3. A requests B's profile as a *connection* after accepting a connection request.
- **Expected:** (1) payload has no `phone` key at all (`AssertJSONMissingPath`), `city` present;
  (2) Inertia props contain no `phone`; (3) `phone` still absent (connections do not gain
  `private`), `city` present. Repeated for each visibility level in a table-driven test.

### TC-VER-001 — Department coordinator cannot manage another department

- **Layer:** authorization.
- **Requirements:** PA-03-005, PA-22-001, ADR-007, FR-X-001.
- **Preconditions:** coordinator with `department_coordinator` scoped to CSE; a CSIT academic
  record and a CSE academic record exist.
- **Steps:**
  1. Coordinator `PATCH /api/v1/academic-records/{cseRecord}`.
  2. Coordinator `PATCH /api/v1/academic-records/{csitRecord}`.
  3. Coordinator opens the CSIT verification queue (`GET /api/v1/verification-cases?department=csit`).
- **Expected:** (1) `200`; (2) `403`/`404` with no change and an audited refusal; (3) empty
  result set or `403` — never CSIT cases. A global `membership_officer` succeeds on both, proving
  the denial is scope, not role, based.

### TC-CHP-001 — Chapter coordinator cannot touch another chapter's operations

- **Layer:** authorization.
- **Requirements:** PA-13-004, ADR-007.
- **Preconditions:** coordinator of chapter "Canada"; chapters "Canada" and "Bangladesh" both
  active with events.
- **Steps:**
  1. Create an event under Canada.
  2. Create an event under Bangladesh.
  3. Edit Bangladesh's chapter announcement; view Bangladesh's member list; export its report.
- **Expected:** (1) `201`; (2) `403`; (3) all `403`/`404`, no data in the response, audited
  refusals.

### TC-FIN-001 — Unauthorised users cannot approve donations or expenses

- **Layer:** authorization + state machine.
- **Requirements:** PA-14-006, PA-22-001, baseline §4.2 (maker-checker).
- **Preconditions:** expense in `submitted`; donation pending confirmation; users with roles
  `verified_alumni`, `community_moderator`, `finance_reviewer`, `finance_approver`, `treasurer`.
- **Steps:** each role attempts `POST /api/v1/expenses/{id}/approve` and
  `POST /api/v1/donations/{id}/confirm`.
- **Expected:** member/moderator `403`; reviewer may review but not approve (`403` on approve);
  approver and treasurer approve. No approval changes state for a denied actor; each denial by a
  privileged actor is audited.

### TC-FIN-002 — Financial debit and credit always balance

- **Layer:** integration + unit.
- **Requirements:** PA-14-001, ADR-006.
- **Preconditions:** seeded chart of accounts and one open fiscal period.
- **Steps:**
  1. Attempt to post an entry with debits 10,000 / credits 9,999.99.
  2. Post a balanced donation entry (debit bank 10,000 / credit donation income 10,000).
  3. Attempt to post into a closed period.
  4. Sum all `journal_entry_lines` debit and credit columns for the period.
- **Expected:** (1) rejected with `LEDGER_UNBALANCED`, zero rows written; (2) posted, entry
  `status = posted`; (3) rejected with `PERIOD_CLOSED`; (4) totals equal exactly. A property-style
  test generates 100 random valid entries and asserts the invariant after each.

### TC-FIN-003 — Duplicate payment webhook cannot create duplicate income

- **Layer:** feature/HTTP + integration.
- **Requirements:** PA-25-002, PA-15-001, FR-X-005, ADR-009.
- **Preconditions:** donation in `pending` with a payment intent; sandbox provider secret.
- **Steps:**
  1. Send a correctly signed `payment_succeeded` webhook with provider event ID `evt_1`.
  2. Send the identical payload again.
  3. Send a payload with the same reference but a different signature.
  4. Run the outbox relay; assert ledger state.
- **Expected:** (1) `200`, donation `confirmed`, one `payment_transactions` row, one
  `journal_entries` row; (2) `200` (idempotent no-op), still exactly one of each; (3) `400`, no
  state change; (4) one posted entry, trial balance unchanged by the replay.

### TC-FIN-004 — Refund creates proper accounting adjustments

- **Layer:** feature + integration.
- **Requirements:** PA-15-005, PA-14-002, PA-25-003.
- **Preconditions:** confirmed donation of 10,000 BDT with a posted entry; approver different
  from preparer.
- **Steps:**
  1. Preparer requests a full refund; preparer attempts to approve it.
  2. Approver approves; sandbox sends `refund_succeeded`.
  3. Request a second refund for the same donation.
  4. Inspect ledger.
- **Expected:** (1) approval denied for the preparer; (2) refund completes, a reversal entry is
  posted against the original (original unchanged), donation marked `refunded`; (3) rejected with
  `REFUND_EXCEEDS_CAPTURED`; (4) debits still equal credits; net income for the donation = 0.

### TC-EVT-001 — Event capacity cannot be exceeded by concurrent registrations

- **Layer:** integration (concurrency).
- **Requirements:** PA-12-002, NFR-07.
- **Preconditions:** event with capacity 10, registration open, 25 verified members.
- **Steps:** fire 25 simultaneous registration requests (goroutines or parallel browser clients).
- **Expected:** exactly 10 registrations `confirmed`, 15 `waitlisted`, zero oversell; the
  capacity column never exceeds 10 at any observation; ordering of the waitlist is stable and
  deterministic; no deadlock or `500`.

### TC-GOV-001 — One voter cannot submit multiple valid ballots

- **Layer:** integration + concurrency.
- **Requirements:** PA-19-003/004, ADR-007.
- **Preconditions:** election in `voting_open`; voter V on the frozen roll; voter W not on the
  roll.
- **Steps:**
  1. V submits a ballot.
  2. V submits again (different choices, same and different idempotency keys).
  3. W submits a ballot.
  4. Two parallel submissions for V.
- **Expected:** (1) `201` with a receipt hash; (2) `409 BALLOT_ALREADY_SUBMITTED` both times, no
  second `ballots` row; (3) `403 NOT_ELIGIBLE`; (4) exactly one succeeds. `ballots` contains no
  voter identifier; `ballot_submissions` contains one row for V.

### TC-IDN-002 — Suspended or deleted users cannot continue unauthorised sessions

- **Layer:** feature/HTTP.
- **Requirements:** PA-02-011, PA-05-006.
- **Preconditions:** member logged in on two browsers (`client.NewBrowser()`); admin who can
  suspend.
- **Steps:**
  1. Confirm both browsers can reach the portal.
  2. Admin suspends the account (identity) / membership (membership).
  3. Both browsers request the portal and an API resource.
  4. Reinstate and confirm access returns.
- **Expected:** (3) both are denied on the **next** request (no waiting for expiry): web redirects
  to login or a suspension page, API `403`/`401`; session rows marked revoked; (4) access works
  again without re-registration, and history is intact.

### TC-AUD-001 — Audit history cannot be modified through administrative APIs

- **Layer:** feature/HTTP + integration.
- **Requirements:** PA-24-002, PA-24-004.
- **Preconditions:** existing audit rows including a financial action.
- **Steps:**
  1. Search every registered route for a write verb targeting `audit_logs` (route-table test).
  2. Attempt `PATCH`/`DELETE` on `/api/v1/audit-logs/{id}` as super administrator and auditor.
  3. Attempt a direct `UPDATE audit_logs` through the model layer in a test.
  4. Verify the hash chain after a successful action; tamper with a row out-of-band in the test
     fixture; verify again.
- **Expected:** (1) no such route exists — test fails if one is added; (2) `405`/`404`; (3) the
  model blocks updates or the database privilege rejects it; (4) chain verifies for intact data
  and fails after tampering.

---

## 2. One case per state machine

### TC-VER-002 — Verification state machine, allowed and denied transitions

- **Layer:** feature + unit (table-driven).
- **Requirements:** PA-04-001…010.
- **Preconditions:** cases prepared in each source state; reviewer R1 (CSE), reviewer R2 (CSIT).
- **Steps:** for each (from, to, actor) triple in the transition table: attempt the transition.
- **Expected:**

| From | To | Actor | Result | Event | Audit |
| --- | --- | --- | --- | --- | --- |
| — | `pending` | member with verified email | created | `VerificationSubmitted` | yes |
| — | `pending` | member without verified email | `403 EMAIL_VERIFICATION_REQUIRED` | none | refusal |
| `pending` | `under_review` | R1 | allowed | none | yes |
| `under_review` | `verified` | R1 + reason | allowed | `AlumniVerified` | yes |
| `under_review` | `rejected` | R1 without reason | `422` | none | none |
| `under_review` | `rejected` | R1 + reason | allowed | `VerificationRejected` | yes |
| `under_review` | `duplicate_flagged` | R1 | allowed | `VerificationDuplicateFlagged` | yes |
| `rejected` | `resubmitted` | applicant | allowed, history kept | `VerificationSubmitted` | yes |
| `verified` | `rejected` | anyone | `409` invalid transition | none | — |
| `resubmitted` | `under_review` | R2 (different dept, unauthorised) | `403` | none | refusal |

### TC-MEM-001 — Membership state machine

- **Layer:** feature + unit.
- **Requirements:** PA-05-001…009.
- **Preconditions:** verified member (active), lapsed member, suspended member, deceased record.
- **Steps / expected:**

| From | Action | Actor | Result |
| --- | --- | --- | --- |
| *(none)* | registration completed | system | **no** membership row; portal denied |
| `pending_verification` | verification approved | verification action | `active`, Alumni ID issued once, card valid |
| `active` | suspend (reason) | membership officer | `suspended`, member routes denied immediately, `membership_history` row |
| `suspended` | reinstate | membership officer | `active`, same Alumni ID |
| `active` | renew | treasurer / officer | `active`, new term, finance event emitted |
| `active` | lapse (time travel past term end) | scheduler | `lapsed`, member-only routes denied |
| `active` | mark deceased | authorised admin | `deceased`, hidden from directory/messaging |
| any | direct `UPDATE memberships SET status` | — | no code path; test asserts the transition functions are the only writers |

### TC-EVT-002 — Event state machine

- **Layer:** feature.
- **Requirements:** PA-12-001…004.
- **Steps / expected:**

| From | To | Guard | Result |
| --- | --- | --- | --- |
| `draft` | `published` | `events.manage` | allowed; public page appears; `EventPublished` |
| `draft` | `registration_open` | — | `409` invalid transition |
| `published` | `registration_open` | start ≤ now < end | allowed |
| `registration_open` | `registration_open` | capacity full | registration goes to `waitlisted`, event unchanged |
| `registration_open` | `registration_closed` | — | allowed; new registrations rejected |
| `registration_closed` | `completed` | after end time | allowed; feedback opens; certificates generate |
| `registration_open` | `cancelled` | reason + refund policy | allowed; confirmed registrations refunded; `EventCancelled` |
| `completed` | `registration_open` | — | `409` |

### TC-CAR-001 — Job application state machine

- **Layer:** feature.
- **Requirements:** PA-10-002/003/004.
- **Steps / expected:**

| From | To | Actor | Result |
| --- | --- | --- | --- |
| — | `submitted` | member | created; `ApplicationSubmitted`; hiring contact notified |
| `submitted` | `under_review` | hiring contact | allowed |
| `under_review` | `shortlisted` | hiring contact | allowed; applicant notified |
| `under_review` | `rejected` | hiring contact | allowed with reason; applicant notified |
| `shortlisted` | `interview` | hiring contact | allowed; interview metadata stored |
| `interview` | `offered` | hiring contact | allowed |
| `offered` | `accepted` | applicant | allowed; vacancy headcount decremented |
| `rejected` | `shortlisted` | hiring contact | `409` (terminal state) |
| any | any | unrelated member | `403`, no data leak |

### TC-FIN-005 — Financial approval state machine (maker-checker)

- **Layer:** feature + unit.
- **Requirements:** PA-14-006, DEC-07 (provisional).
- **Steps / expected:**

| From | Action | Actor | Result |
| --- | --- | --- | --- |
| — | create expense | finance reviewer (maker) | `draft` |
| `draft` | submit | maker | `submitted` |
| `submitted` | review | reviewer | `under_review` |
| `under_review` | approve | **same** maker | `403 MAKER_CHECKER_VIOLATION` |
| `under_review` | return | reviewer | `returned`, maker may revise |
| `returned` | submit | maker | `submitted` |
| `under_review` | approve | approver (≠ maker) | `approved` |
| `approved` | post | approver | `posted`, balanced entry, `JournalEntryPosted` |
| `posted` | edit | anyone | rejected (immutable) |
| `posted` | reverse | approver + reason | reversal + correcting entry, original intact |
| any | approve | `verified_alumni` | `403` |

### TC-GOV-002 — Election state machine and roll freeze

- **Layer:** feature + integration.
- **Requirements:** PA-19-002…005/008/009, DEC-09 (provisional).
- **Steps / expected:**

| From | Action | Result |
| --- | --- | --- |
| `draft` | configure positions/rules/dates | `configured` |
| `configured` | open nominations | `nominations_open` |
| `nominations_open` | close nominations | `nominations_closed`, **roll frozen** (snapshot rows committed) |
| `nominations_closed` | add a member to roll | rejected — snapshot immutable |
| `candidate_review` | open voting | `voting_open` |
| `voting_open` | submit ballot (eligible) | accepted once |
| `voting_open` | submit ballot (ineligible) | `403 NOT_ELIGIBLE` |
| `voting_open` | close voting | `voting_closed`, ballots sealed |
| `voting_closed` | verify results | recount equals first tally; verifier recorded |
| `results_verified` | publish | `published`, `ElectionResultsPublished`, public page live |
| `voting_open` | publish results | `409` |

Also assert: changing a member's membership status after the freeze does not change the roll;
`ballots` contains no `user_id`/`member_id` column.

---

## 3. Additional high-value cases

| ID | Layer | Requirements | Scenario and expected result |
| --- | --- | --- | --- |
| TC-IDN-003 | feature | PA-02-001, PA-05-001, PV-01 | Every account-creation path (form, OAuth, admin invite, import) leaves the user unverified with no active membership |
| TC-IDN-004 | feature | PA-02-007 | Nine failed logins → `429` with `Retry-After`; correct password during lockout still denied; lockout recorded in `user_security_events` |
| TC-IDN-005 | feature | PA-02-004 | Password-reset token is single-use; expired token denied after `client.Travel`; completion revokes other browsers |
| TC-VER-003 | feature | PA-04-006 | Two cases with the same programme + student identifier → second flagged `duplicate_flagged`, neither merged, both reviewable |
| TC-VER-004 | feature | PA-04-007 | Appellant may not decide their own appeal; original reviewer may not decide it; a third reviewer can |
| TC-PRF-002 | feature | PA-06-005 | Setting `city` to `private` removes it from the public directory on the very next request (projection invalidation) |
| TC-DIR-001 | feature | PA-07-001/002 | Public directory payload for an unverified and a suspended member is absent; private fields absent for every viewer class |
| TC-NET-001 | feature | PA-08-001/002/004 | Connection lifecycle; `connections` visibility resolves only after accept; blocking removes mutual visibility and messaging |
| TC-MSG-001 | feature | PA-09-001/002 | Non-participant gets `404` on conversation and attachment; expired attachment link denied; participant succeeds |
| TC-CAR-002 | feature | PA-10-001 | Unverified member cannot publish a vacancy; verified member's first post enters moderation; administrator can publish directly |
| TC-MEN-001 | feature | PA-11-001/002/003 | Mentor capacity reached blocks new requests; approval required; match records criteria snapshot |
| TC-EVT-003 | feature | PA-12-003/005 | Cancelling a confirmed registration promotes the earliest waitlisted member and notifies; QR replay rejected |
| TC-CHP-002 | feature | PA-13-003 | Second chapter join allowed when policy flag is on and denied with `CHAPTER_MEMBERSHIP_LIMIT` when off |
| TC-GIV-001 | feature | PA-15-002/004, DEC-06 | Foreign-currency donation stores original amount, rate, and BDT equivalent that recomputes exactly; anonymous donor hidden in public/report views but visible to finance |
| TC-GIV-002 | feature | PA-16-003 | Campaign progress cannot be edited; it changes only when a donation confirms or a pledge is fulfilled |
| TC-GOV-003 | feature | PA-19-005 | Tally is recomputed from sealed ballots; an injected difference fails verification and blocks publication |
| TC-CMS-001 | feature | PA-20-002/003/004 | Editor cannot publish; publish creates an immutable revision; scheduled item publishes at the configured time and emits `ContentPublished` |
| TC-COM-001 | feature | PA-21-001/002/005 | Notification is produced by the event, not inline; preference off → no mail; announcement targeting produces exactly the previewed recipient count |
| TC-REP-001 | integration | PA-23-001/002 | Report totals reconcile to ledger and membership fixtures; chapter coordinator sees only chapter scope |
| TC-PLT-001 | integration | FR-X-003, ADR-009 | A listener failure leaves the mutation committed and the event `pending`; relay retries and the effect lands exactly once |
| TC-PLT-002 | feature | FR-X-005, PA-25-002 | Replaying a write request with the same `Idempotency-Key` returns the stored response and creates no second record; a different body with the same key is rejected |
| TC-SEC-001 | feature | PA-08-006, PA-20-001, NFR-06 | Stored-XSS payloads in post, comment, bio, CMS rich text, and message are neutralised when rendered |
| TC-SEC-002 | feature | PA-03-007, PA-25-005 | Upload with spoofed MIME, oversized payload, or double extension is rejected; valid upload lands on the private disk |
| TC-SEC-003 | feature | NFR-06 | SQL-injection probes in search filters and sort parameters are rejected by allow-listing; no error detail leaks |
| TC-CON-001 | contract | PA-25-007, ADR-010 | Every route has a matching OpenAPI operation; response shape and error codes match; a removed field fails the test |
| TC-OPS-001 | script | NFR-09, PA-26-003 | Restore the latest base backup + WAL to a staging instance; measured RPO ≤ 15 min, RTO ≤ 4 h; row counts and ledger totals match the pre-drill snapshot |

---

## 4. Manual and visual checks

Non-automatable items are still evidence-bearing. Record screenshot/recording plus reviewer.

| ID | Check | Requirements |
| --- | --- | --- |
| MC-01 | Responsive layout at 360/768/1280 px for every public page and the top ten portal screens | NFR-04 |
| MC-02 | Keyboard-only traversal of registration, verification submission, event registration, donation | NFR-05 |
| MC-03 | Screen-reader pass on the directory, profile, and membership card | NFR-05 |
| MC-04 | Every admin page has empty, loading, error, confirmation, and permission-denied states | PA-22-003 |
| MC-05 | Public pages render meaningful HTML without JavaScript (crawler view) | NFR-13 |
| MC-06 | Membership card and receipt print/PDF look correct and contain the right identifiers | PA-05-004, PA-15-003 |
| MC-07 | Email templates render in a real client (desktop + mobile) with correct links | PA-21-003 |
| MC-08 | Deploy and rollback rehearsed by a second operator from the runbook only | PA-26-004 |
| MC-09 | Election rehearsal observed by two association members, results verified independently | PA-19-005 |

## 5. Coverage traceability checklist

Before release, confirm:

- [ ] All twelve baseline critical scenarios have a green automated test (§1).
- [ ] All six state machines have allowed/denied/actor/idempotency/concurrency tests (§2).
- [ ] Every requirement in `functional-requirements.md` appears in at least one test or manual
      check (row-level traceability table generated in CI).
- [ ] Every protected route appears in the authorization matrix (generated check).
- [ ] Every money-producing flow has a ledger-balance assertion.
- [ ] Every consumer has a duplicate-delivery test.
- [ ] Every export and document download has an access-control test.
- [ ] Recovery drill executed and signed (§TC-OPS-001).
