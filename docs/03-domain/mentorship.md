# 03 · Mentorship Domain

Requirement coverage: **PA-11** (mentors, matching, sessions, programmes),
supporting **PA-23** (mentorship statistics). Scope includes both **student
mentorship** (current students / fresh graduates mentored by alumni) and
**alumni-to-alumni mentorship**, as required by the baseline.

---

## 1. Purpose and boundary

The mentorship domain runs structured, time-boxed mentoring programmes. It is
deliberately not a chat feature: every pairing belongs to a programme, has a
match record, goals, sessions, and an outcome. Ad-hoc help-seeking happens in
messaging (`community.md`); this domain records the association's programme
obligations.

| In scope | Out of scope |
| --- | --- |
| Mentor and mentee registrations and profiles | General member profile (`community.md`) |
| Programme definitions, windows, capacity | Messaging content between mentor and mentee (`community.md`) |
| Requests, review, matching, approvals | Academic record verification (`academic.md`) |
| Matches, sessions, scheduling, meeting links | Event scheduling and attendance (`events.md`) |
| Goals, milestones, feedback, outcomes | Career applications (`career.md`) |
| Programme reporting and history | Notifications delivery (`notifications.md`) |

**Boundary rule.** A mentorship session is a calendar record with attendance
and feedback, not a conversation thread. The meeting link is stored on the
session; the actual meeting happens on an external provider. Messages exchanged
between participants are ordinary direct messages and follow BR-COM-033..039.

---

## 2. Aggregate roots and entities

| Aggregate root | Entities | Tables |
| --- | --- | --- |
| `MentorProfile` | — | `mentor_profiles` |
| `MenteeProfile` | — | `mentee_profiles` |
| `MentorshipProgramme` | requests, matches, outcomes | `mentorship_programmes` |
| `MentorshipRequest` | — | `mentorship_requests` |
| `MentorshipMatch` | sessions, goals, outcome | `mentorship_matches`, `mentorship_sessions`, `mentorship_goals`, `mentorship_outcomes` |
| `MentorshipSession` | feedback | `mentorship_session_feedback` |
| `MentorshipGoal` | milestones | `mentorship_milestones` |

```mermaid
erDiagram
    users ||--o| mentor_profiles : registers
    users ||--o| mentee_profiles : registers
    mentorship_programmes ||--o{ mentorship_requests : receives
    mentorship_requests }o--|| mentee_profiles : from
    mentorship_requests }o--o| mentor_profiles : prefers
    mentorship_programmes ||--o{ mentorship_matches : produces
    mentorship_matches }o--|| mentor_profiles : mentor
    mentorship_matches }o--|| mentee_profiles : mentee
    mentorship_matches ||--o{ mentorship_sessions : schedules
    mentorship_sessions ||--o{ mentorship_session_feedback : receives
    mentorship_matches ||--o{ mentorship_goals : sets
    mentorship_goals ||--o{ mentorship_milestones : breaks_into
    mentorship_matches ||--o| mentorship_outcomes : concludes
```

---

## 3. Business rules

| ID | Rule |
| --- | --- |
| BR-MEN-001 | A mentor must hold an `active` membership with at least 2 years of documented professional experience (from `profile_employments`) and be approved by `mentorship.mentor.approve` before appearing in discovery. |
| BR-MEN-002 | A mentee is either (a) a verified member, or (b) a student with a verified academic record in an active programme, registered through the student intake enabled by `system_settings.mentorship.student_intake`. |
| BR-MEN-003 | `mentor_profiles.mentorship_type` and `mentee_profiles.mentee_type` ∈ {`student`, `alumni`, `both`}. A match requires compatible types: `student` mentors may be matched to student *and* alumni mentees only if their type is `both`. |
| BR-MEN-004 | Every match belongs to exactly one programme. A programme defines `programme_type` (`student`, `alumni`, `mixed`), a window, and a maximum pair count. |
| BR-MEN-005 | Programme status follows §4.1. Requests are accepted only while `open`; matching only while `matching`; sessions only while `active`. |
| BR-MEN-006 | A mentee may have at most one `active` match per programme and at most two `active` matches overall (`system_settings.mentorship.max_active_matches`). |
| BR-MEN-007 | A mentor's active matches may not exceed `mentor_profiles.max_mentees` (default 3, hard cap 10). |
| BR-MEN-008 | Matching criteria are explicit and stored: expertise overlap (skills/industry), language overlap, timezone delta (≤ 8 hours preferred; hard cap 12), availability overlap, mentee goal category, and programme-specific rules. Automatic suggestions are advisory — a human with `mentorship.match` confirms every match. |
| BR-MEN-009 | A request may name a preferred mentor; the matcher may override with a recorded reason (`override_reason`). The mentee is informed of the final match before it becomes active. |
| BR-MEN-010 | Only `mentorship.request.review` holders approve or reject requests; only `mentorship.match` holders create or terminate matches. A mentor cannot approve their own mentee's request nor match themselves. |
| BR-MEN-011 | A match has a defined `starts_on` and `ends_on` (default programme end). It moves to `completed` automatically at `ends_on` unless terminated earlier; both parties may request early termination, which a matcher must confirm. |
| BR-MEN-012 | Sessions are scheduled by either participant within the match window, at least 24 hours ahead, with a duration of 15–180 minutes. `scheduled_at` is stored UTC; display uses the viewer's timezone (default `Asia/Dhaka`). |
| BR-MEN-013 | A meeting link must be HTTPS on an allow-listed provider domain (Google Meet, Zoom, Microsoft Teams, or association-configured); arbitrary links are rejected (`MEETING_LINK_INVALID`). Physical meetings record `location` instead. |
| BR-MEN-014 | A session is `completed` only when both participants confirm attendance or 24 hours pass after the scheduled end with at least one confirmation. `no_show` is recorded per party. |
| BR-MEN-015 | Feedback is collected from both parties within 14 days of session completion; it is visible to the programme manager and, in aggregate only, to the mentor/mentee. Free-text feedback is never shown to the other party verbatim without consent. |
| BR-MEN-016 | Goals are created by the pair (either party), limited to 5 active goals per match, each with a target date inside the match window. Milestones belong to a goal and are completed by either party; completion records who and when. |
| BR-MEN-017 | A goal cannot be deleted after it has a completed milestone; it may be marked `missed` or `cancelled` with a note. |
| BR-MEN-018 | Mentorship content is confidential: session notes, feedback, and goals are visible to the two participants, the programme manager, and auditors. They are never public, never in the directory, and never included in another member's export. |
| BR-MEN-019 | Student mentees' contact data is protected as in `community.md` (default `private`); the mentor receives only the fields the mentee releases at request time, and the release is revocable. |
| BR-MEN-020 | Safeguarding: a mentor may not be matched with a mentee who is an immediate family member or with whom they share a declared conflict; the declaration is captured on `mentorship_matches.conflict_declared`. |
| BR-MEN-021 | At programme completion, the manager records `mentorship_outcomes` (outcome summary, rating, whether the mentee's goal was met, optional next-step recommendation). Programme statistics derive only from outcomes and session counts, never from message content. |
| BR-MEN-022 | Programme history is permanent. Matches, sessions, and feedback are retained after the programme closes for reporting and dispute resolution; personal free-text may be purged after 5 years on request. |
| BR-MEN-023 | Notifications are strictly transactional: request received, decision, match confirmed, session scheduled/rescheduled/cancelled, reminder 24h and 1h before, feedback request, programme closing. Marketing is not sent through this domain. |

---

## 4. State machines

### 4.1 Programme (`mentorship_programmes.status`)

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> open: applications open
    open --> matching: application window closes
    matching --> active: matches confirmed
    active --> completed: programme end
    draft --> cancelled
    open --> cancelled
    matching --> cancelled
    active --> cancelled: emergency stop
    open --> draft: reopened after correction
    completed --> [*]
    cancelled --> [*]
```

| From → To | Actor | Permission | Event |
| --- | --- | --- | --- |
| ∅ → `draft` | Programme manager | `mentorship.programme.manage` | `MentorshipProgrammeDrafted` |
| `draft` → `open` | Manager | same | `MentorshipProgrammeOpened` |
| `open` → `matching` | Manager / scheduler | same | `MentorshipMatchingStarted` |
| `matching` → `active` | Manager | `mentorship.match` | `MentorshipProgrammeActivated` |
| `active` → `completed` | Scheduler at `ends_at` | system | `MentorshipProgrammeCompleted` |
| any non-terminal → `cancelled` | Manager / governance | `mentorship.programme.manage` | `MentorshipProgrammeCancelled` |

### 4.2 Request (`mentorship_requests.status`)

`submitted` → `under_review` → `approved` → `matched`; `under_review` →
`rejected`; `submitted`/`under_review` → `withdrawn`. Guards: programme `open`
for submission, capacity check at approval, compatible types.

| From → To | Actor | Permission | Event |
| --- | --- | --- | --- |
| ∅ → `submitted` | Mentee | `mentorship.request` | `MentorshipRequestSubmitted` |
| `submitted` → `under_review` | Reviewer | `mentorship.request.review` | `MentorshipRequestReviewStarted` |
| `under_review` → `approved` | Reviewer | `mentorship.request.review` | `MentorshipRequestApproved` |
| `under_review` → `rejected` | Reviewer | `mentorship.request.review` | `MentorshipRequestRejected` |
| `approved` → `matched` | Matcher | `mentorship.match` | `MentorshipMatchCreated` |
| `submitted`/`under_review` → `withdrawn` | Mentee | ownership | `MentorshipRequestWithdrawn` |

### 4.3 Match (`mentorship_matches.status`)

```mermaid
stateDiagram-v2
    [*] --> active: match confirmed
    active --> paused: temporary pause
    paused --> active: resumed
    active --> completed: programme/session end
    paused --> completed: ends while paused
    active --> terminated: confirmed termination
    paused --> terminated: confirmed termination
    completed --> [*]
    terminated --> [*]
```

| From → To | Actor | Permission | Event |
| --- | --- | --- | --- |
| ∅ → `active` | Matcher | `mentorship.match` | `MentorshipMatchCreated` |
| `active` → `paused` | Matcher on request | `mentorship.match` | `MentorshipMatchPaused` |
| `paused` → `active` | Matcher | `mentorship.match` | `MentorshipMatchResumed` |
| `active`/`paused` → `completed` | Scheduler/Matcher | system / `mentorship.match` | `MentorshipMatchCompleted` |
| `active`/`paused` → `terminated` | Matcher | `mentorship.match` | `MentorshipMatchTerminated` |

Termination requires a reason code (`participant_request`, `no_engagement`,
`conduct`, `scheduling_failure`, `other`) and notifies both parties.

### 4.4 Session (`mentorship_sessions.status`)

`scheduled` → `completed` | `cancelled` | `no_show` | `rescheduled` (which
creates a replacement session row and marks the old one `rescheduled`).
Cancellation requires ≥ 4 hours notice by a participant, or a manager reason.

| From → To | Actor | Permission | Event |
| --- | --- | --- | --- |
| ∅ → `scheduled` | Participant | `mentorship.session.manage` (participant-scoped) | `MentorshipSessionScheduled` |
| `scheduled` → `rescheduled` | Participant | same | `MentorshipSessionRescheduled` |
| `scheduled` → `cancelled` | Participant/manager | same + manager override | `MentorshipSessionCancelled` |
| `scheduled` → `completed` | Participant confirmation/system | same | `MentorshipSessionCompleted` |
| `scheduled` → `no_show` | Manager/system | `mentorship.session.manage` | `MentorshipSessionNoShow` |

---

## 5. Domain events

Emitted: `MentorshipProgrammeDrafted/Opened/Activated/Completed/Cancelled`,
`MentorApplicationSubmitted`, `MentorApproved`, `MentorshipRequestSubmitted/
Approved/Rejected/Withdrawn`, `MentorshipMatchCreated/Paused/Resumed/Completed/
Terminated`, `MentorshipSessionScheduled/Rescheduled/Cancelled/Completed/
NoShow`, `MentorshipFeedbackSubmitted`, `MentorshipGoalCompleted`,
`MentorshipOutcomeRecorded`.

Consumers: notifications (all transactional messages), analytics (programme
participation, session completion rate, goal achievement), community (optional
prompt to connect mentor/mentee), governance (conduct escalation from
terminations with reason `conduct`).

Consumed: `AlumniVerified` (mentor eligibility), `MembershipSuspended`
(participant disabled — sessions cancelled by manager), `AcademicRecordVerified`
(student mentee eligibility), `UserDeactivated` (pause matches).

---

## 6. Data ownership

| Data | Mentor | Mentee | Programme manager | Other members | Auditor |
| --- | --- | --- | --- | --- | --- |
| Mentor profile visibility fields | RW | R (matching) | RW verify | R per profile visibility | R |
| Mentee profile | — | RW | R | — | R |
| Request | R (preferred mentor sees only after approval) | RW | RW | — | R |
| Match | R | R | RW | — | R |
| Session notes/link | RW own sessions | RW own sessions | R | — | R |
| Feedback (free text) | R own submission | R own submission | R | — | R |
| Goals/milestones | RW | RW | R | — | R |
| Outcome | R aggregate | R aggregate | RW | — | R |

Baseline rules: rule 2 (member manages professional info) applies to mentor
profile fields; rule 5 (tamper-resistant audit) covers match decisions and
terminations; rule 6 (retention) is BR-MEN-022.

---

## 7. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| Mentor withdraws mid-programme | Matching team reassigns the mentee from the approved pool; the match is `terminated` with `participant_request`, and the mentee's request reopens to `approved`. |
| Mentor over capacity at approval time | Approval re-checks capacity inside the transaction; if exceeded, request stays `approved` and is queued with `capacity_wait`. |
| Two matchers create different matches for one request | `UNIQUE (request_id)` on `mentorship_matches` (active only) and a compare-and-set on request status prevent duplication. |
| Session rescheduled into the past | Rejected (`SESSION_TIME_INVALID`). |
| Meeting link provider changed by IT policy | Allow-list updated via `system_settings.mentorship.meeting_domains`; existing links remain readable but new validation applies. |
| Participant deletes their account | Match is terminated; the other participant is notified; outcome records "participant left". Free-text feedback authored by the deleted account is anonymised. |
| Student mentee turns out not to be enrolled | Academic office flags the record; match is paused pending confirmation, then terminated if invalid. |
| Feedback contains a conduct allegation | Manager can escalate to `complaints` (governance) from the feedback screen; the escalation is linked and the free text is copied only with the reporter's confirmation. |
| Programme ends with sessions still scheduled | Sessions after `ends_at` are auto-cancelled and participants notified; match completes. |
| Timezone mismatch discovered after matching | Display uses each viewer's timezone; scheduling shows both zones; if the delta exceeds the hard cap, matcher must re-match. |

Error codes: `MENTOR_NOT_APPROVED`, `MENTOR_CAPACITY_REACHED`,
`MENTORSHIP_TYPE_MISMATCH`, `PROGRAMME_NOT_OPEN`, `REQUEST_ALREADY_OPEN`,
`MATCH_ALREADY_ACTIVE`, `SESSION_TIME_INVALID`, `MEETING_LINK_INVALID`,
`SESSION_CANCEL_WINDOW_PASSED`, `FEEDBACK_WINDOW_CLOSED`.

---

## 8. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-11 mentor/mentee registration and profiles | BR-MEN-001..003 |
| PA-11 mentorship request and mentor approval | §4.2, BR-MEN-010 |
| PA-11 matching criteria | BR-MEN-008, `mentorship_matches.match_criteria`/`match_score` |
| PA-11 sessions, scheduling, meeting links | BR-MEN-012/013, §4.4 |
| PA-11 goals and milestones | BR-MEN-015..017 |
| PA-11 feedback | BR-MEN-015, `mentorship_session_feedback` |
| PA-11 programme management and history | §4.1, BR-MEN-021/022 |
| PA-11 student + alumni-to-alumni | BR-MEN-002/003 |
| PA-23 mentorship statistics | events + `mentorship_outcomes` |
