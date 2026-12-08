# 03 · Events & Reunions Domain

Requirement coverage: **PA-12** (events, tickets, registrations, attendance),
supporting **PA-23** (event participation reporting) and **PA-25** (payment
provider integration). Baseline decisions applied: registration and payment are
policy-configurable; capacity must hold under concurrency; QR attendance;
waitlist; guest management; cancellation; feedback; certificates; galleries.

---

## 1. Purpose and boundary

The events domain runs every gathering the association organises — reunions,
annual meets, seminars, workshops, webinars, networking evenings — from draft to
archived, including ticket inventory, money, attendance, and the artefacts that
outlive the event (feedback, certificates, galleries). It is built around one
hard invariant: **ticket inventory can never be oversold**, no matter how many
registrations arrive at once.

| In scope | Out of scope |
| --- | --- |
| Event records, lifecycle, publication | Chapter record and leadership (`chapters.md`) |
| Ticket types, pricing, inventory, waitlist | Ledger postings and refunds execution (`finance.md`) |
| Registrations (member + guest), confirmations | Notification delivery (`notifications.md`) |
| Payment linkage and payment status projection | Conversation threads (`community.md`) |
| QR credentials and check-in | Certificate file generation mechanics (media pipeline) |
| Feedback, certificates, galleries, reports | CMS editorial pages (`recognition-and-content.md`) |

**Boundary rule.** Events owns registrations and ticket inventory; finance owns
money movement. `event_payments` is a read-optimised projection of
`payment_intents`/`payment_transactions` scoped to a registration — it never
holds provider credentials and never posts to the ledger. A registration is
confirmed only on a verified provider outcome, never on a browser redirect.

---

## 2. Aggregate roots and entities

| Aggregate root | Entities | Tables |
| --- | --- | --- |
| `Event` | ticket types, galleries | `events`, `event_ticket_types`, `event_galleries`, `event_gallery_media` |
| `EventRegistration` | attendance, payment projection, certificate | `event_registrations`, `event_attendance`, `event_payments`, `event_certificates` |
| `EventFeedback` | — | `event_feedback` |

```mermaid
erDiagram
    events ||--o{ event_ticket_types : offers
    events ||--o{ event_registrations : receives
    event_ticket_types ||--o{ event_registrations : sells
    users ||--o{ event_registrations : registers
    event_registrations ||--o| event_attendance : checked_in
    event_registrations ||--o{ event_payments : paid_by
    events ||--o{ event_feedback : receives
    event_registrations ||--o| event_certificates : earns
    events ||--o{ event_galleries : publishes
    event_galleries ||--o{ event_gallery_media : contains
```

Registration holds a nullable `user_id` (member) **or** guest fields
(`guest_name`, `guest_email`, `guest_phone`), never both empty. A guest may be
converted to a member registration by an administrator when the person
registers on the platform (link `user_id`, keep the guest record fields for
audit).

---

## 3. Business rules

| ID | Rule |
| --- | --- |
| BR-EVT-001 | Event status follows §4.1. Only `published`, `registration_open`, and `registration_closed` events are publicly visible; `draft` is visible to organisers only. |
| BR-EVT-002 | Publication requires: title, summary, start/end, timezone, format (`in_person`, `online`, `hybrid`), venue or meeting URL, at least one active ticket type (including free types), and a registration window that closes before the event starts. |
| BR-EVT-003 | Registration opens automatically at `registration_opens_at` and closes at `registration_closes_at` or when the event starts, whichever is earlier. Schedulers drive the status transitions; manual override requires `event.manage`. |
| BR-EVT-004 | Ticket inventory: `event_ticket_types.quantity_total` is the hard cap. Allocation is `SELECT … FOR UPDATE` on the ticket row followed by `quantity_reserved = quantity_reserved + n` guarded by `quantity_reserved + n <= quantity_total`. The database carries a check constraint `quantity_reserved <= quantity_total`; the service returns `EVENT_SOLD_OUT` when the guard fails. |
| BR-EVT-005 | `quantity_sold` increments only on confirmation (payment success or free registration confirmation); `quantity_reserved` increments on registration creation and decrements on expiry/cancellation. Expired unpaid reservations release inventory after `reservation_ttl` (default 30 minutes) via a scheduled job. |
| BR-EVT-006 | A registration request is idempotent on `(event_id, user_id)` for members and on `(event_id, lower(guest_email))` for guests: a duplicate POST returns the existing registration, never a second seat. |
| BR-EVT-007 | `max_per_registration` (per ticket type) caps seats in one order; default 4, hard cap 10. Each seat beyond the first belongs to a named guest and uses a guest detail record. |
| BR-EVT-008 | Capacity includes member and guest seats equally. A waitlist is used only when `events.waitlist_enabled = true`; entries are ordered by `waitlisted_at` then `id` (FIFO, deterministic). |
| BR-EVT-009 | When a confirmed seat is released (cancellation, refund, reservation expiry), the first waitlisted registration is promoted transactionally, its payment window starts, and it receives a notification. If it fails to pay in `waitlist_offer_ttl` (default 24h), it is moved to the back of the waitlist and the next entry is promoted. |
| BR-EVT-010 | Registration status and payment status are independent columns. `status = confirmed` requires `payment_status ∈ {paid, not_required}`; a paid registration cannot be `cancelled` without a refund decision. |
| BR-EVT-011 | Paid events: creating a registration creates a `payment_intents` row (purpose `event_ticket`) through finance; `event_payments` mirrors intent/transaction state. The registration stays `pending` until a verified webhook or reconciliation confirms payment. |
| BR-EVT-012 | Free events (`events.requires_payment = false` and ticket price 0) confirm immediately and set `payment_status = not_required`. |
| BR-EVT-013 | Cancellation by a registrant is allowed until `registration_closes_at`. Refund eligibility is policy-driven: full refund ≥ 7 days before start, 50% between 7 and 2 days, none inside 48 hours, unless the organiser overrides with a reason (`event.refund.override`). |
| BR-EVT-014 | If the association cancels the event, every confirmed paid registration is refunded in full automatically (finance refund workflow), free registrations are cancelled with notice, and the event becomes `cancelled` with a mandatory public reason. |
| BR-EVT-015 | Check-in uses a QR credential: a random 256-bit `qr_token` stored hashed on the registration, encoded in a signed QR payload. Scanning resolves the registration only for the event's check-in window (start − 2h to end + 2h). |
| BR-EVT-016 | Check-in is idempotent per registration; the first successful scan sets `event_attendance.checked_in_at` and `checked_in_by`; repeat scans return "already checked in" without error. A registration must be `confirmed` to check in; waitlisted/pending entries are rejected. |
| BR-EVT-017 | Manual check-in by staff requires `event.checkin` and a note; the actor is recorded. Offline check-in batches are reconciled later and flagged if they conflict with an existing attendance row. |
| BR-EVT-018 | Feedback is accepted only from attendees (`status = checked_in` or `confirmed` with attendance closed) within 30 days after the event; one response per registration. Aggregate results are public only if the organiser opts in; free text is never attributed publicly. |
| BR-EVT-019 | Certificates are issued only for `completed` events, only to `checked_in` registrations, and carry a unique `certificate_number` plus a public verification code. Reissuing after a name correction creates a new certificate and voids the old one. |
| BR-EVT-020 | Galleries are published after the event by `event.media.manage`; images require consent flags for identifiable attendees; public visibility is a separate switch from member visibility. |
| BR-EVT-021 | Event reports (registrations, attendance rate, revenue, refunds, feedback average, certificate count) are generated from this domain and reconciled against finance totals; a mismatch raises `event_finance_mismatch` for the treasurer. |
| BR-EVT-022 | Chapter events are `events` with `chapter_id` set; chapter coordinators with `event.manage` scoped to the chapter manage them. Department events set `department_id`. |
| BR-EVT-023 | Deleting an event is not permitted once registrations exist; cancel and archive instead. Draft events with no registrations may be deleted. |
| BR-EVT-024 | Guest data is retained only as long as needed: after the event + 90 days, guest contact fields are purged and replaced by a hashed reference, while counts and attendance remain. |

---

## 4. State machines

### 4.1 Event lifecycle (baseline PA-12 diagram)

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> published: publish
    published --> registration_open: window opens
    registration_open --> registration_closed: window closes / capacity / manual
    registration_closed --> completed: event ends
    published --> cancelled
    registration_open --> cancelled
    registration_closed --> cancelled
    completed --> archived: retention point
    cancelled --> archived
    archived --> [*]
```

| # | From → To | Actor | Permission | Event | Audit |
| --- | --- | --- | --- | --- | --- |
| E1 | ∅ → `draft` | Event manager | `event.manage` | `EventDrafted` | no |
| E2 | `draft` → `published` | Event manager | `event.publish` | `EventPublished` | yes |
| E3 | `published` → `registration_open` | Scheduler at `registration_opens_at` | system | `EventRegistrationOpened` | automatic |
| E4 | `registration_open` → `registration_closed` | Scheduler/manual | system / `event.manage` | `EventRegistrationClosed` | manual only |
| E5 | `registration_closed` → `completed` | Scheduler at `ends_at` | system | `EventCompleted` | automatic |
| E6 | any open state → `cancelled` | Event manager / governance | `event.cancel` | `EventCancelled` | yes, reason |
| E7 | `completed`/`cancelled` → `archived` | Scheduler (90 days) | system | `EventArchived` | automatic |

Guards: E2 requires BR-EVT-002 fields; E6 requires a reason and triggers refunds
(BR-EVT-014); E3/E5 never fire for cancelled events.

### 4.2 Registration (`event_registrations.status`)

```mermaid
stateDiagram-v2
    [*] --> pending: created (paid)
    [*] --> confirmed: created (free)
    pending --> confirmed: payment confirmed
    pending --> expired: reservation TTL
    pending --> cancelled: user cancels / payment failed final
    confirmed --> waitlisted: seat released? no — waitlist is separate
    [*] --> waitlisted: capacity full + waitlist on
    waitlisted --> pending: promoted (offer)
    waitlisted --> cancelled: offer expired / user withdraws
    confirmed --> checked_in: QR/manual check-in
    confirmed --> cancelled: cancellation before close
    checked_in --> no_show: contradiction at close (manual correction)
    confirmed --> no_show: event closed without check-in
    checked_in --> [*]
    no_show --> [*]
    cancelled --> [*]
    expired --> [*]
```

Note: a waitlisted entry never becomes `confirmed` directly; promotion creates a
`pending` payment window (BR-EVT-009).

| From → To | Actor | Permission | Event |
| --- | --- | --- | --- |
| ∅ → `pending` | Member/guest | public or `event.register` | `EventRegistrationStarted` |
| ∅ → `confirmed` | Member/guest (free) | public / `event.register` | `EventRegistered` |
| ∅ → `waitlisted` | Member/guest | public / `event.register` | `EventWaitlisted` |
| `pending` → `confirmed` | Finance webhook/reconciliation | system | `EventRegistered` |
| `pending` → `expired` | Scheduler | system | `EventReservationExpired` |
| `pending`/`confirmed` → `cancelled` | Registrant/organiser | ownership / `event.registration.manage` | `EventRegistrationCancelled` |
| `waitlisted` → `pending` | Scheduler promotion | system | `EventWaitlistPromoted` |
| `confirmed` → `checked_in` | Staff/scanner | `event.checkin` | `EventCheckedIn` |
| `confirmed` → `no_show` | Scheduler at close | system | `EventNoShow` |

### 4.3 Ticket inventory (`event_ticket_types` counters)

No status column; the invariant is `quantity_reserved + quantity_sold <=
quantity_total` and `quantity_sold <= quantity_total`. Inventory events:
`TicketReserved`, `TicketReservationReleased`, `TicketSold`, `TicketRefunded`.

### 4.4 Payment projection (`event_payments.status`)

`pending` → `paid` → `refunded` / `partially_refunded`; `pending` → `failed`;
`failed` → `pending` on retry. Mirrors `payment_intents.status`
(BR-EVT-011); finance is the writer, events reads.

---

## 5. Domain events

Emitted: `EventDrafted`, `EventPublished`, `EventRegistrationOpened`,
`EventRegistrationClosed`, `EventCompleted`, `EventCancelled`, `EventArchived`,
`EventRegistrationStarted`, `EventRegistered`, `EventWaitlisted`,
`EventWaitlistPromoted`, `EventRegistrationCancelled`, `EventReservationExpired`,
`EventCheckedIn`, `EventNoShow`, `EventFeedbackSubmitted`,
`EventCertificateIssued`, `EventGalleryPublished`.

Consumers: notifications (confirmation, reminder T-7/T-1/day-of, waitlist,
cancellation, certificate), finance (`EventRegistered` with amount → invoice/
receipt; refund requests), analytics (participation, chapter performance),
community (feed editorial item), chapters (chapter event stats).

Consumed: `PaymentSucceeded`/`PaymentFailed`/`PaymentRefunded` (finance) →
registration and payment projection updates; `ChapterArchived` → chapter events
remain but cannot be edited; `UserSuspended` → registration remains, check-in
blocked with notice.

---

## 6. Data ownership

| Data | Registrant | Event manager (scoped) | Finance | Chapter coordinator (scoped) | Auditor |
| --- | --- | --- | --- | --- | --- |
| Event content | R | RW | R | RW own chapter events | R |
| Ticket types | R | RW | R | RW own chapter events | R |
| Own registration | RW (cancel) | R | R payment state | R own chapter event | R |
| Other registrations (attendee list) | — | R (operational need) | — | R own chapter event | R |
| Payment projection | R own | R amount/status | RW | R own chapter event | R |
| Attendance | R own | RW check-in | — | RW own chapter event | R |
| Feedback | R own submission | R aggregate + free text | — | R own chapter event | R |
| Certificates | R own | RW issue | — | R own chapter event | R |

Attendee lists expose name, ticket type, and check-in status only — never email
or phone — to event managers below `event.manage.global`. Export of attendee
contact data requires `event.attendee.export` and is audited.

Baseline rules: rule 4 (finance records immutable) — events never edits a
payment; rule 6 (retention) — BR-EVT-024; rule 5 (audit) — every manual
cancellation/refund/check-in override is logged.

---

## 7. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| 200 simultaneous registrations for the last 10 seats | Row lock + guarded update admits exactly 10; the rest receive `EVENT_SOLD_OUT` and, if enabled, a waitlist entry. |
| Payment succeeds after reservation expiry | Finance webhook re-checks the registration; if the seat was reallocated, the payment is refunded automatically and the registrant notified (`SEAT_UNAVAILABLE_REFUNDED`). |
| Duplicate webhook for one registration | Idempotency at `payment_webhooks`; registration confirmation is idempotent on `payment_intent_id`. |
| User cancels after check-in | Not allowed; staff must reverse attendance first with an audit note. |
| Refund approved after event completed | Allowed through finance; `event_payments.status` becomes `refunded`; certificate (if issued) is not revoked by a refund alone. |
| Event capacity reduced below sold count | Reduction is rejected (`CAPACITY_BELOW_SOLD`); organiser must cancel registrations first. |
| Guest registers with a member's email | Treated as a distinct guest registration; the platform sends the member a notice that a guest registration used their email, with a one-click claim. |
| QR screenshot shared | Token is bound to the registration; the first scan wins; repeated scans from a different device are logged with device metadata and flagged for review. |
| Check-in device offline | Offline scan queue stores signed payloads; sync replays idempotently and flags duplicates. |
| Event cancelled after some refunds processed | Cancellation continues; already-refunded registrations are skipped; report shows partial state until all complete. |
| Timezone change of venue | Event stores its own `timezone`; display uses event timezone for the event and viewer timezone for reminders. |
| Certificate requested by a no-show | Rejected; only checked-in attendees qualify (BR-EVT-019). |
| Gallery photo shows a person who objects | `event.media.manage` removes the image and records the request; public cache purged. |

Error codes: `EVENT_SOLD_OUT`, `EVENT_REGISTRATION_CLOSED`,
`EVENT_ALREADY_REGISTERED`, `EVENT_CAPACITY_BELOW_SOLD`,
`EVENT_PAYMENT_REQUIRED`, `EVENT_REFUND_NOT_ELIGIBLE`,
`EVENT_CHECKIN_NOT_ALLOWED`, `EVENT_QR_INVALID`, `EVENT_CERTIFICATE_NOT_ELIGIBLE`,
`WAITLIST_OFFER_EXPIRED`.

---

## 8. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-12 event types and lifecycle | BR-EVT-001..003, §4.1 |
| PA-12 ticket categories, capacity, waitlist | BR-EVT-004..009 |
| PA-12 registration, guest management | BR-EVT-006/007, §2 |
| PA-12 payment status, cancellation, refund | BR-EVT-010..014 |
| PA-12 QR attendance | BR-EVT-015..017 |
| PA-12 feedback, certificates, galleries | BR-EVT-018..020 |
| PA-12 event announcements | `announcements.event_id`, notifications |
| PA-12 reports | BR-EVT-021 |
| PA-13 chapter events | BR-EVT-022 |
| PA-23 event participation analytics | events + `event_attendance` |
| PA-25 payment integration | BR-EVT-011, `event_payments` projection |
