# 03 · Notifications & Communication Domain

Requirement coverage: **PA-21** (announcements, email, in-app notifications,
reminders, newsletters, audience targeting, preferences, templates, delivery
logs, failed-delivery tracking), supporting **PA-01** (public announcements),
**PA-12**/**PA-13**/**PA-10**/**PA-11** (their reminders and alerts) and
**PA-23** (communication performance). Provisional decisions referenced:
**DEC-10** (email provider is pluggable), **DEC-05** (quiet hours and digest
defaults).

---

## 1. Purpose and boundary

Everything the platform says to a person passes through this domain. Its job is
to convert a domain event into the right message, on the right channel, to the
right people, at a time they will accept — and to prove what was sent, to whom,
and what happened to it.

| In scope | Out of scope |
| --- | --- |
| Notification templates, versioning, localisation | The business decision to notify (`membership.md`, `finance.md`, … emit events) |
| In-app notification inbox | Message threads between members (`community.md`) |
| Email transport, provider adapters, retries | Editorial content of an announcement (`recognition-and-content.md`) |
| Notification preferences, quiet hours, digest batching | Marketing consent *record* (`identity.md` owns `user_consents`) |
| Announcements and their audience targeting | Public page rendering of an announcement (content domain) |
| Newsletter issues, subscriptions, unsubscribe | Role/permission definitions (`07-security/access-control.md`) |
| Delivery logs, bounce/complaint suppression, failure analysis | Event reminder schedule generation (`events.md` decides *when*) |

**Boundary rule.** Domains do not send. They emit an event or call
`notifications.Dispatch(request)` with a `notification_key`, recipients, and a
typed payload. The dispatcher resolves the template, checks preference and
consent, renders, and hands off to a channel adapter. No domain writes
`notifications`, `notification_deliveries`, `announcements`, `newsletters`, or
`notification_templates`.

---

## 2. Aggregate roots and entities

| Aggregate root | Entities | Tables |
| --- | --- | --- |
| `NotificationTemplate` | versions | `notification_templates` |
| `Notification` | deliveries | `notifications`, `notification_deliveries` |
| `NotificationPreference` | — | `notification_preferences` |
| `Announcement` | audiences | `announcements`, `announcement_audiences` |
| `Newsletter` | issues, subscriptions | `newsletters`, `newsletter_issues`, `newsletter_subscriptions`, `newsletter_issue_items` |
| `EmailSuppression` | — | `email_suppressions` |

```mermaid
erDiagram
    notification_templates ||--o{ notifications : renders
    notifications ||--o{ notification_deliveries : attempts
    users ||--o{ notification_preferences : sets
    users ||--o{ notifications : receives
    announcements ||--o{ announcement_audiences : targets
    announcements }o--o| chapters : scoped_to
    announcements }o--o| events : scoped_to
    newsletters ||--o{ newsletter_issues : publishes
    newsletter_issues ||--o{ newsletter_issue_items : contains
    newsletters ||--o{ newsletter_subscriptions : gathered_by
    users ||--o{ newsletter_subscriptions : subscribes
    email_suppressions }o--|| notification_deliveries : blocks
```

### 2.1 Template model

`notification_templates` keys are stable, namespaced strings such as
`membership.verification_approved`, `finance.donation_receipt`,
`event.registration_confirmed`, `career.job_published_alert`,
`governance.election_opened`. Each row carries `channel`
(`email`, `in_app`, `sms_future`), `locale` (`en`, `bn`), `subject`, `body_md`,
`body_html`, `variables` (JSONB schema of required keys), and `status`
(`draft`, `active`, `retired`). Uniqueness: `(notification_key, channel, locale,
version)`. Exactly one `active` version per key/channel/locale.

Template rules: variables are declared and type-checked; rendering with a
missing variable fails the send (never sends a broken message); HTML is
sanitised against an allow-list; no template may reference a document URL,
card number, password, ballot choice, or another member's private field.

### 2.2 Channel and category matrix

| Category | Email | In-app | Opt-out | Notes |
| --- | --- | --- | --- | --- |
| `security` (password changed, new device, MFA) | mandatory | yes | never | Cannot be disabled |
| `account` (verification, deletion scheduled) | mandatory | yes | never | |
| `transactional` (payment receipt, event ticket, application update) | yes | yes | never | Required to complete the action |
| `membership` (expiry, renewal, appeal outcome) | yes | yes | never | |
| `governance` (election notice, AGM notice) | mandatory | yes | never | Constitutionally required |
| `programme` (mentorship, career digest, chapter news) | yes | yes | yes | Default on |
| `marketing` (newsletter, fundraising appeal) | yes | no (default) | yes | Requires `marketing_email` consent |
| `digest` (weekly roundup) | yes | no | yes | Default weekly |

Sending precedence: consent (`identity.md`) → suppression list → category
preference → quiet hours → channel availability. A blocked email never blocks a
mandatory in-app row.

---

## 3. Business rules

### Dispatch and preferences

| ID | Rule |
| --- | --- |
| BR-NOT-001 | Every notification is requested with a `notification_key` that exists as an `active` template in the recipient's locale (falling back to `en`). An unknown key is a programming error: the request fails loudly in non-production and is dead-lettered with an alert in production; nothing is sent. |
| BR-NOT-002 | One `notifications` row is the logical message (recipient, key, category, payload, `created_at`); one `notification_deliveries` row is one channel attempt (channel, provider, status, attempts, `provider_message_id`, error). A message with email + in-app has two delivery rows. |
| BR-NOT-003 | Dispatch is idempotent on `(notification_key, recipient_user_id, dedupe_key)`; a domain that re-emits an event does not produce a duplicate message. `dedupe_key` defaults to `<entity_type>:<entity_id>:<transition>`. |
| BR-NOT-004 | Mandatory categories (§2.2) ignore preferences and quiet hours. Marketing and digest categories honour user consent, category preference, and quiet hours. |
| BR-NOT-005 | Quiet hours come from `notification_preferences.quiet_hours_start`/`end` in the recipient's `users.timezone`; queued non-mandatory email is released at the end of the window. In-app rows are always written immediately, even during quiet hours. |
| BR-NOT-006 | Digests batch non-urgent programme/career/chapter items into one email per window (`digest_frequency` ∈ {`immediate`, `daily`, `weekly`, `off`}); items older than the window are dropped, not sent late. |
| BR-NOT-007 | Preferences are per `(user_id, category, channel)` with an explicit `enabled` flag; absence means the category default (§2.2). A user cannot disable `security`, `account`, `transactional`, or `governance`. |
| BR-NOT-008 | Addresses on `email_suppressions` (`hard_bounce`, `complaint`, `unsubscribe`, `admin_block`) are never emailed, regardless of preference or category, except a mandatory security notice to a *complaint* address (allowed once, with a notice). Suppression is checked at send time, not at enqueue time. |
| BR-NOT-009 | Unsubscribe links are signed, single-purpose, expire in 90 days, and unsubscribe from the specific category (and offer "all marketing"). They never require login. One-click unsubscribe is honoured within 2 seconds and writes both a preference row and a suppression row for marketing. |
| BR-NOT-010 | Every email includes the sender identity, physical association address, and an unsubscribe link for non-mandatory categories (anti-spam compliance). |
| BR-NOT-011 | Rendering resolves only declared variables; a payload containing an undeclared key is dropped with a warning (defence against accidental PII leakage), and a payload missing a required key fails the send. |
| BR-NOT-012 | Message bodies never contain: verification evidence, financial account numbers, card data, ballot choices, private message content, or another member's contact data. Notifications carry a reference and a link, not the sensitive payload. |
| BR-NOT-013 | Delivery retries use exponential backoff (1m, 5m, 30m, 2h, 6h) capped at 5 attempts for transient failures; permanent failures (invalid address, hard bounce, suppression) are not retried. |
| BR-NOT-014 | A provider outage triggers failover to the secondary provider (DEC-10) when configured; if none, deliveries stay `queued` and are retried within the retry window. Provider selection is recorded per delivery. |
| BR-NOT-015 | Rate limits: 20 emails per recipient per 24 hours (excluding mandatory), 3 verification emails per hour per address, and a global provider send-rate cap. Exceeding a recipient limit defers to the next window rather than dropping. |
| BR-NOT-016 | Provider webhooks (delivered, bounced, complained, opened, clicked) update `notification_deliveries` idempotently on `(provider, provider_message_id, event_type)`. Opens/clicks are recorded only when tracking is enabled and consent allows analytics. |
| BR-NOT-017 | Delivery logs are retained 24 months (metadata) with recipient address hashed after 90 days; aggregated counters are retained indefinitely. Message bodies are not stored in the delivery log. |
| BR-NOT-018 | In-app notifications support read/unread (`read_at`), a maximum of 100 unread per user (oldest auto-archived), and deletion by the owner. Client delivery is push-over-websocket with polling fallback. |
| BR-NOT-019 | A user may opt out of all non-mandatory communication in one action; the platform still sends mandatory and transactional messages. |
| BR-NOT-020 | Every dispatch, suppression decision, and provider failure is observable: counters per key/channel/status, an alert when the failure rate for a key exceeds 5% in 15 minutes, and a dead-letter queue with replay. |

### Announcements

| ID | Rule |
| --- | --- |
| BR-NOT-021 | An announcement is authored as content (`recognition-and-content.md`, `cms_articles.article_type = announcement`) and has a delivery record (`announcements`) that controls audience, channels, and schedule. The two are linked by `announcements.content_id`. |
| BR-NOT-022 | Audience targeting (`announcement_audiences`) supports: all members, verified members only, by membership type, by department, by graduation year, by chapter, by role, by event registrants, and explicit user list. Audience resolution happens at send time; it never stores an expanded recipient list beyond the delivery batch. |
| BR-NOT-023 | An announcement must have a non-empty audience; an empty resolved audience at send time is reported to the author rather than silently sending to nobody. |
| BR-NOT-024 | Publishing an announcement requires `announcement.publish`; chapter-scoped announcements require the scoped permission and are restricted to the chapter audience (BR-CHP-012). |
| BR-NOT-025 | Announcements support `pinned` (in-app banner), `publish_at`, `expires_at`, and `priority` (`normal`, `important`, `critical`). Critical announcements may send outside quiet hours and are audited. |
| BR-NOT-026 | Announcement delivery is batched (default 500 recipients per job) with per-batch delivery rows, a progress counter, and a cancel action that stops unsent batches. Cancel never unsends delivered messages. |
| BR-NOT-027 | `announcements.status` ∈ {`draft`, `scheduled`, `sending`, `sent`, `partially_failed`, `cancelled`, `expired`}. A send is `sent` only when every batch completed; otherwise `partially_failed` with a failure report. |
| BR-NOT-028 | Public announcements (visible on the website) still respect member targeting for the email/in-app copy; targeting data is never published. |

### Newsletters

| ID | Rule |
| --- | --- |
| BR-NOT-029 | A newsletter (`newsletters`) has a name, sending domain/from address, default audience, and cadence. An issue (`newsletter_issues`) is a dated edition assembled from `newsletter_issue_items` (content references, event highlights, featured alumni, donation appeal). |
| BR-NOT-030 | Issue status ∈ {`draft`, `in_review`, `approved`, `scheduled`, `sending`, `sent`, `cancelled`}. Sending requires `newsletter.send` and an approval by someone other than the author (maker-checker). |
| BR-NOT-031 | Newsletter subscriptions are confirmed (double opt-in) for external addresses; members subscribe with an explicit preference row. Only `confirmed` subscriptions receive issues. |
| BR-NOT-032 | External subscribers are stored on `newsletter_subscriptions` with a hashed confirmation token, `confirmed_at`, `unsubscribed_at`, and no link to a member account unless they later register with the same address (then linked, never merged automatically). |
| BR-NOT-033 | A newsletter issue is sent only to recipients who have `marketing_email` consent or an explicit newsletter subscription; members who opted out of marketing are excluded even if they are in the default audience. |
| BR-NOT-034 | Copy of a sent issue is immutable; corrections are a follow-up issue. The public archive page (if enabled) renders published issues only. |
| BR-NOT-035 | Open/click statistics are aggregate per issue and never used to infer individual behaviour beyond the delivery recipient record; no profiling of non-members. |

---

## 4. State machines

### 4.1 Notification delivery (`notification_deliveries.status`)

```mermaid
stateDiagram-v2
    [*] --> queued: dispatch accepted
    queued --> sending: worker picks up
    sending --> delivered: provider accepted
    sending --> failed_transient: temporary error
    failed_transient --> queued: backoff elapsed
    sending --> failed_permanent: hard bounce / invalid
    delivered --> bounced: async bounce webhook
    delivered --> complained: complaint webhook
    queued --> suppressed: suppression list / preference
    queued --> cancelled: recipient deleted before send
    failed_permanent --> [*]
    bounced --> [*]
    complained --> [*]
    suppressed --> [*]
    cancelled --> [*]
```

| From → To | Actor | Effect |
| --- | --- | --- |
| ∅ → `queued` | dispatcher | delivery row written, attempt = 0 |
| `queued` → `sending` | worker | attempt + 1, provider chosen |
| `sending` → `delivered` | provider | `provider_message_id` stored |
| `sending` → `failed_transient` | provider/network | backoff scheduled, alerting counter incremented |
| `failed_transient` → `queued` | scheduler | retry while attempts < 5 |
| `sending` → `failed_permanent` | provider | address added to suppression on bounce code |
| `delivered` → `bounced`/`complained` | provider webhook | suppression row written, idempotent |
| `queued` → `suppressed` | dispatcher | preference/consent/suppression check failed |

### 4.2 Announcement (`announcements.status`)

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> scheduled: publish_at set
    draft --> sending: send now
    scheduled --> sending: time reached
    sending --> sent: all batches done
    sending --> partially_failed: some batches failed
    sending --> cancelled: author cancels
    draft --> cancelled
    scheduled --> cancelled
    sent --> expired: expires_at reached
    partially_failed --> expired
```

| # | From → To | Actor | Permission | Event | Audit |
| --- | --- | --- | --- | --- | --- |
| N1 | ∅ → `draft` | Author | `announcement.author` | — | no |
| N2 | `draft` → `scheduled` | Author | `announcement.publish` | `AnnouncementScheduled` | yes |
| N3 | `draft`/`scheduled` → `sending` | Author/scheduler | `announcement.publish` | `AnnouncementSending` | yes |
| N4 | `sending` → `sent` | Worker | system | `AnnouncementPublished` | automatic |
| N5 | `sending` → `partially_failed` | Worker | system | `AnnouncementPartiallyFailed` | automatic + alert |
| N6 | `draft`/`scheduled`/`sending` → `cancelled` | Author/admin | `announcement.publish` | `AnnouncementCancelled` | yes |
| N7 | `sent` → `expired` | Scheduler | system | — | automatic |

### 4.3 Newsletter issue (`newsletter_issues.status`)

`draft` → `in_review` → `approved` → `scheduled` → `sending` → `sent`;
`in_review` → `draft` (returned); any pre-send → `cancelled`. Guards:
approver ≠ author; every included item must be published or explicitly
scheduled before send.

### 4.4 Template (`notification_templates.status`)

`draft` → `active` → `retired`. Activating a new version moves the previous
`active` row to `retired` in the same transaction; sends in flight keep the
version they rendered. A retired version is never reactivated — a new version is
created.

---

## 5. Domain events

### Emitted

| Event | Consumers |
| --- | --- |
| `NotificationQueued` | analytics, monitoring |
| `NotificationSent` / `NotificationFailed` | domain that requested it (delivery status surface), monitoring |
| `NotificationBounced` / `NotificationComplained` | identity (flag unreachable email → prompt to update), suppression service |
| `NotificationSuppressed` | audit, analytics (why a message was not sent) |
| `AnnouncementScheduled` / `AnnouncementPublished` / `AnnouncementCancelled` / `AnnouncementPartiallyFailed` | content (public visibility), analytics, audit |
| `NewsletterIssueSent` | analytics, content archive |
| `NewsletterSubscriptionConfirmed` / `NewsletterUnsubscribed` | analytics, identity (preference sync) |
| `TemplateActivated` / `TemplateRetired` | audit |

### Consumed

This domain consumes most platform events. The mapping table is the dispatch
contract and must stay in sync with §3 BR-NOT-001 keys.

| Source event | `notification_key` | Category | Channels |
| --- | --- | --- | --- |
| `UserRegistered` | `identity.welcome_verify` | account | email |
| `EmailVerified` | `identity.email_verified` | account | email, in_app |
| `PasswordChanged` | `identity.password_changed` | security | email |
| `UserSuspended` | `identity.account_suspended` | security | email |
| `DataExportReady` | `identity.export_ready` | account | email |
| `AccountDeletionScheduled` | `identity.deletion_scheduled` | account | email |
| `VerificationSubmitted` | `membership.case_received` | membership | email, in_app |
| `VerificationInfoRequested` | `membership.info_requested` | membership | email, in_app |
| `AlumniVerified` | `membership.verified_welcome` | membership | email, in_app |
| `VerificationRejected` | `membership.rejected` | membership | email, in_app |
| `MembershipExpiringSoon` | `membership.expiry_reminder` | membership | email |
| `MembershipSuspended` | `membership.suspended` | membership | email, in_app |
| `MembershipRenewed` | `membership.renewed` | transactional | email |
| `ConnectionRequested` / `ConnectionAccepted` | `community.connection_request` / `_accepted` | programme | email, in_app |
| `MentionCreated` | `community.mention` | programme | in_app |
| `MessageReported` | `community.report_received` | transactional | in_app |
| `JobPublished` | `career.job_alert` | programme | email (digest), in_app |
| `JobApplicationSubmitted` / `JobOfferMade` | `career.application_update` / `career.offer` | transactional | email, in_app |
| `MentorshipRequestSubmitted` / `MentorshipMatchCreated` | `mentorship.request_received` / `_matched` | programme | email, in_app |
| `MentorshipSessionScheduled` / `_Cancelled` | `mentorship.session_scheduled` / `_cancelled` | transactional | email |
| `MentorshipSessionReminder` | `mentorship.session_reminder_24h` / `_1h` | transactional | email, in_app |
| `EventRegistered` | `event.registration_confirmed` | transactional | email, in_app |
| `EventWaitlistPromoted` | `event.waitlist_offer` | transactional | email |
| `EventReminder` (T-7, T-1, day-of) | `event.reminder_7d` / `_1d` / `_today` | transactional | email, in_app |
| `EventCancelled` | `event.cancelled` | transactional | email, in_app |
| `EventCertificateIssued` | `event.certificate_ready` | transactional | email |
| `ChapterMembershipApproved` | `chapter.membership_approved` | programme | email, in_app |
| `ChapterLeadershipAppointed` | `chapter.leadership_appointed` | programme | email |
| `DonationReceived` | `finance.donation_thank_you` | transactional | email |
| `DonationReceiptIssued` | `finance.receipt` | transactional | email |
| `PledgeInstallmentDue` / `PledgeDefaulted` | `finance.pledge_reminder` / `_defaulted` | transactional | email |
| `ScholarshipAwarded` | `finance.scholarship_award` | transactional | email, in_app |
| `FinancialTransactionPendingApproval` | `finance.approval_required` | transactional | email, in_app |
| `ElectionPublished` | `governance.election_opened` | governance | email, in_app |
| `MeetingScheduled` (AGM) | `governance.meeting_notice` | governance | email |
| `ResolutionAdopted` | `governance.resolution_published` | governance | email |
| `ComplaintResolved` | `governance.case_outcome` | transactional | email |
| `AchievementApproved` | `recognition.achievement_approved` | programme | in_app |
| `AwardWinnersAnnounced` | `recognition.award_announcement` | programme | email, in_app |
| `ContentPublished` (news) | `content.news_published` | digest | email (digest) |
| `UserDeleted` | suppresses queued non-delivered messages | — | — |

Every consumer reaction must be idempotent on the source event id (BR-NOT-003).

---

## 6. Data ownership

| Data | Member | Author (`announcement.author`) | Admin | Auditor | Other domains |
| --- | --- | --- | --- | --- | --- |
| Own in-app notifications | RW (read, delete) | — | R | — | — |
| Own preferences | RW | — | R | — | R (read for compliance) |
| Own delivery log | R (own, metadata) | — | R | R | — |
| Templates | — | — | RW | R | request only via dispatch |
| Announcements | R (audience) | RW own drafts | RW publish | R | request only |
| Newsletter subscriptions | R own | R aggregate | RW | R | identity reads preference |
| Suppression list | — | — | RW | R | checked by dispatcher only |

Baseline rules: rule 2 (member-managed preferences, never edited by an admin
without consent); rule 5 (audit for announcement/newsletter publication); rule 6
(delivery logs follow the retention policy and are purged/anonymised, while
mandatory-notice records are retained as metadata).

**Sensitive-data rule.** Delivery logs store the recipient address hashed after
90 days, never the message body, never attachment content, never a password
reset token value (only the message id).

---

## 7. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| Domain emits an event for a template that does not exist | Production: dead-letter + alert, nothing sent; test: hard failure. Detected in CI by a contract test that every `notification_key` in the dispatch table has an active template. |
| Recipient changes email between enqueue and send | Address is resolved at send time from `users.email`; the message goes to the current address. If the account is deleted, delivery is `cancelled`. |
| Duplicate event from outbox replay | `dedupe_key` uniqueness returns the existing notification; no second email. |
| Provider returns 250 but the mailbox bounces later | Async bounce webhook sets `bounced`, adds a hard-bounce suppression, and notifies identity to prompt the member for a new address (never auto-changes it). |
| Member complains (spam) | Address suppressed for all non-mandatory mail; mandatory security mail still allowed once; complaint rate per provider monitored with a hard threshold that pauses marketing sends. |
| Quiet hours and a critical announcement | Critical priority bypasses quiet hours (BR-NOT-025), is audited, and requires `announcement.publish` plus a confirmation step in the UI. |
| Newsletter sent to a member who unsubscribed during the send | Batch resolver re-checks preference per batch; already-sent messages cannot be recalled, and the unsubscribe is honoured for the remaining batches. |
| Audience resolves to zero recipients | Send is refused with `EMPTY_AUDIENCE` and the author is shown the filter reasons (no silent no-op). |
| External subscriber registers as a member | `newsletter_subscriptions.user_id` is linked when the email matches exactly (after verification); preferences are then governed by the member preference row. |
| Template variable renamed | Old payload key is dropped with a warning and the new key missing fails the send; template changes require a contract test against every caller's payload type. |
| Provider outage > 2 hours | Failover provider used; if both down, deliveries stay queued, an incident is declared, and the queue backlog alert fires. On recovery, sends respect the per-recipient daily cap so recipients are not flooded. |
| Member deletes account with queued notifications | Queued deliveries for that user become `cancelled`; already-delivered rows keep the hashed address for the audit window. |
| Locale not available | Falls back to `en`; the delivery records `template_locale` so quality can be measured. |
| Timezone change after scheduling | Non-mandatory sends are rescheduled against the new timezone; already-sent messages are unaffected. |
| SMS channel added later | `channel` is an extensible string with a registry; adding SMS means adding templates and an adapter, not changing the dispatch contract. |

Error codes: `TEMPLATE_NOT_FOUND`, `TEMPLATE_RENDER_FAILED`,
`RECIPIENT_SUPPRESSED`, `RECIPIENT_OPTED_OUT`, `EMPTY_AUDIENCE`,
`PROVIDER_UNAVAILABLE`, `PROVIDER_RATE_LIMITED`, `NEWSLETTER_NOT_APPROVED`,
`ANNOUNCEMENT_SEND_IN_PROGRESS`, `ANNOUNCEMENT_CANCEL_TOO_LATE`,
`SUBSCRIPTION_NOT_CONFIRMED`.

---

## 8. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-21 official announcements | `announcements`, BR-NOT-021..028 |
| PA-21 email notifications | templates + email channel, §2.1/2.2 |
| PA-21 in-app notifications | `notifications`, BR-NOT-018 |
| PA-21 event / membership / mentorship / career / chapter notifications | dispatch table §5 |
| PA-21 newsletter | `newsletters`, `newsletter_issues`, BR-NOT-029..035 |
| PA-21 announcement targeting | `announcement_audiences`, BR-NOT-022/023 |
| PA-21 notification preferences | `notification_preferences`, BR-NOT-005..007, 019 |
| PA-21 email templates | `notification_templates`, §2.1, BR-NOT-011..013 |
| PA-21 delivery logs and failed delivery tracking | `notification_deliveries`, BR-NOT-013..017, §4.1 |
| PA-01 news/announcement publishing | content domain + `announcements.content_id` |
| PA-23 communication performance | delivery counters + provider events |
| Security: no sensitive data in messages | BR-NOT-012, §6 |
| Compliance: unsubscribe, sender identity | BR-NOT-009/010, 019 |
