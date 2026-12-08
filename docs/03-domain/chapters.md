# 03 · Chapters Domain

Requirement coverage: **PA-13** (country/city chapters, leadership, membership),
supporting **PA-12** (chapter events), **PA-14** (chapter financial reporting),
**PA-23** (chapter performance). Baseline: a member may belong to more than one
chapter where association policy allows.

---

## 1. Purpose and boundary

Chapters are the association's geographic and regional organs. A chapter has a
defined territory (country, or city within a country), an approved charter, a
leadership committee with terms, a membership roster, its own announcements,
discussions, and events, and a chapter-scoped view of finances. Chapters do not
own money themselves — they are *dimensions* on the association's ledger.

| In scope | Out of scope |
| --- | --- |
| Chapter records, territory, charter status | Member membership/verification (`membership.md`) |
| Chapter membership requests and roster | Chapter leadership role definitions in RBAC (`07-security/access-control.md`) |
| Chapter committees and appointed positions | Association-level committees and elections (`governance.md`) |
| Chapter announcements/discussions pointers | Post and comment storage (`community.md`) |
| Chapter event scoping | Event ticket/registration logic (`events.md`) |
| Chapter financial dimension and performance reports | Ledger mechanics (`finance.md`) |
| Chapter suspension/merger/archival | Payment processing (`finance.md`) |

**Boundary rule.** Chapters own only `chapters`, `chapter_memberships`,
`chapter_committees`, `chapter_committee_members`. Discussion content lives in
`community_groups` (`group_type = chapter`), events in `events.chapter_id`,
announcements in `announcements.chapter_id`, and financial tagging in
`journal_entry_lines.chapter_id`. Chapter coordinators receive scoped role
assignments (`role_assignments.scope_type = chapter`).

---

## 2. Aggregate roots and entities

| Aggregate root | Entities | Tables |
| --- | --- | --- |
| `Chapter` | memberships, committees | `chapters`, `chapter_memberships`, `chapter_committees` |
| `ChapterCommittee` | positions/members | `chapter_committee_members` |

```mermaid
erDiagram
    chapters ||--o{ chapter_memberships : has
    chapters ||--o{ chapter_committees : governs
    chapter_committees ||--o{ chapter_committee_members : appoints
    users ||--o{ chapter_memberships : joins
    users ||--o{ chapter_committee_members : serves
    chapters ||--o{ events : hosts
    chapters ||--o| community_groups : discusses_in
    chapters ||--o{ announcements : announces
    chapters ||--o{ journal_entry_lines : reports_on
```

Territory uniqueness:
`UNIQUE (chapter_type, country_code, lower(coalesce(city, '')))` where
`chapter_type ∈ {country, city, regional, interest}`. A country chapter and a
city chapter in the same country coexist by design (e.g. `Bangladesh` country
chapter and `Dhaka` city chapter).

---

## 3. Business rules

| ID | Rule |
| --- | --- |
| BR-CHP-001 | A chapter is created in `pending_approval` by a member or administrator, with name, slug, type, country, city (for city chapters), rationale, and at least three proposed founding members who are verified. |
| BR-CHP-002 | Approval requires `chapter.approve` (governance-level) and creates the chapter in `active`, its default `community_group`, and its first committee term. Rejection requires a reason and moves the record to `archived`. |
| BR-CHP-003 | Territory uniqueness (§2) prevents two chapters of the same type covering the same territory. A conflicting request returns `CHAPTER_TERRITORY_CONFLICT` and suggests the existing chapter. |
| BR-CHP-004 | Chapter membership requires an `active` association membership. A member may join multiple chapters (`UNIQUE (chapter_id, user_id)` is per chapter, not global), subject to `system_settings.chapters.max_per_member` (default 3). |
| BR-CHP-005 | Joining is `open` (auto-active) or `request` (needs approval by a chapter coordinator with `chapter.membership.approve`) per `chapters.join_policy`. Invitation-only chapters require an invite token. |
| BR-CHP-006 | A chapter membership request expires after 60 days if unactioned. Approval notifies the member and adds them to the chapter's community group; rejection includes a reason. |
| BR-CHP-007 | Chapter coordinators are appointed by the association (`chapter.leadership.manage`), not self-declared. Each appointment is a `role_assignments` row scoped to the chapter plus a `chapter_committee_members` row with position and term. |
| BR-CHP-008 | Leadership terms have explicit `starts_on`/`ends_on` (max 3 years, renewable by reappointment). At `ends_on`, the position becomes vacant automatically and the scoped permissions expire; an interim appointment is allowed with `ends_on` ≤ 90 days. |
| BR-CHP-009 | A chapter must have at least a Coordinator and a Treasurer recorded while `active`; the system warns (does not block) when a position is vacant for more than 30 days. |
| BR-CHP-010 | Chapter committee positions: `coordinator`, `deputy_coordinator`, `secretary`, `treasurer`, `communications`, `member`. One person may hold at most two positions in the same chapter. |
| BR-CHP-011 | Chapter-scoped permissions apply only within the chapter: a Dhaka coordinator cannot read or act on Chittagong membership, events, announcements, or financial lines. Cross-chapter access returns 404. |
| BR-CHP-012 | Chapter announcements are `announcements` rows with `chapter_id`; only chapter leadership with `chapter.announce` or association communication staff may publish them. Members of the chapter are the default audience. |
| BR-CHP-013 | Chapter discussions use the chapter's `community_group`; only chapter members may post; chapter moderators are the group moderators. |
| BR-CHP-014 | Chapter events are `events` with `chapter_id`; only chapter leadership with `event.manage` scoped to the chapter may draft them; association-level `event.publish` is required for events above a configured attendee or budget threshold. |
| BR-CHP-015 | Chapter finances are dimension-tagged: every income/expense line the chapter owns carries `journal_entry_lines.chapter_id`. Chapter leadership may view a chapter statement (`finance.report.chapter` scoped) but may not post, approve, or edit entries. |
| BR-CHP-016 | A chapter's opening balance, income, expense, and closing balance for a period equal the sum of tagged lines; the chapter report reconciles to the association ledger and shows untagged-chapter totals separately. |
| BR-CHP-017 | Suspension (`chapter.suspend`) stops new memberships, new events, and announcements but preserves the roster, history, and financial lines. Reinstatement restores operations; archives are read-only. |
| BR-CHP-018 | Merger: the surviving chapter absorbs members (`chapter_memberships` re-pointed with history rows), committees are ended, pending requests are transferred, and the absorbed chapter becomes `archived` with `merged_into_chapter_id`. |
| BR-CHP-019 | Deleting a chapter is not permitted; only `archived`. Historical events, posts, and ledger lines keep the chapter reference. |
| BR-CHP-020 | Chapter analytics (members, growth, events held, attendance, mentorship participants, funds raised, expenses) are computed from other domains and cached; chapter leaders see their own chapter, association leadership sees all. |
| BR-CHP-021 | Leaving a chapter is self-service (`left`) or administrative (`removed` with reason). Leaving removes community group membership and event eligibility restricted to chapter members; past event registrations remain valid. |
| BR-CHP-022 | Chapter membership does not grant association membership and vice versa; the two states are independent (a suspended association member loses chapter access until reinstated). |

Statuses — `chapters.status`: `draft`, `pending_approval`, `active`,
`suspended`, `archived`.
`chapter_memberships.status`: `requested`, `active`, `rejected`, `left`,
`removed`.

---

## 4. State machines

### 4.1 Chapter (`chapters.status`)

```mermaid
stateDiagram-v2
    [*] --> pending_approval: request submitted
    pending_approval --> active: approved
    pending_approval --> archived: rejected
    active --> suspended: suspended
    suspended --> active: reinstated
    active --> archived: merged or dissolved
    suspended --> archived: dissolved
    archived --> [*]
```

| # | From → To | Actor | Permission | Event | Audit |
| --- | --- | --- | --- | --- | --- |
| C1 | ∅ → `pending_approval` | Member/administrator | `chapter.request` | `ChapterRequested` | yes |
| C2 | `pending_approval` → `active` | Governance approver | `chapter.approve` | `ChapterCreated` | yes |
| C3 | `pending_approval` → `archived` | Governance approver | `chapter.approve` | `ChapterRejected` | yes, reason |
| C4 | `active` → `suspended` | Association leadership | `chapter.suspend` | `ChapterSuspended` | yes, reason |
| C5 | `suspended` → `active` | Association leadership | `chapter.reinstate` | `ChapterReinstated` | yes |
| C6 | `active`/`suspended` → `archived` | Association leadership | `chapter.archive` | `ChapterArchived` | yes, reason, merger reference |

### 4.2 Chapter membership (`chapter_memberships.status`)

```mermaid
stateDiagram-v2
    [*] --> active: open join
    [*] --> requested: request join
    requested --> active: approved
    requested --> rejected: rejected
    requested --> expired: 60 days
    active --> left: member leaves
    active --> removed: removed by leadership
    rejected --> [*]
    expired --> [*]
    left --> [*]
    removed --> [*]
```

| From → To | Actor | Permission | Event |
| --- | --- | --- | --- |
| ∅ → `active` | Member (open chapter) | `chapter.join` | `ChapterMembershipJoined` |
| ∅ → `requested` | Member (request chapter) / invite | `chapter.join` | `ChapterMembershipRequested` |
| `requested` → `active` | Chapter coordinator | `chapter.membership.approve` | `ChapterMembershipApproved` |
| `requested` → `rejected` | Chapter coordinator | `chapter.membership.approve` | `ChapterMembershipRejected` |
| `requested` → `expired` | Scheduler | system | `ChapterMembershipRequestExpired` |
| `active` → `left` | Member | ownership | `ChapterMembershipLeft` |
| `active` → `removed` | Chapter coordinator | `chapter.membership.remove` | `ChapterMembershipRemoved` |

### 4.3 Chapter committee member (`chapter_committee_members.status`)

`appointed` → `active` (term start) → `completed` (term end) or `resigned` or
`removed`. Term end is enforced by scheduler; the scoped role assignment is
revoked in the same transaction.

---

## 5. Domain events

Emitted: `ChapterRequested`, `ChapterCreated`, `ChapterRejected`,
`ChapterSuspended`, `ChapterReinstated`, `ChapterArchived`,
`ChapterMembershipRequested`, `ChapterMembershipApproved`,
`ChapterMembershipRejected`, `ChapterMembershipLeft`, `ChapterMembershipRemoved`,
`ChapterLeadershipAppointed`, `ChapterLeadershipEnded`, `ChapterMerged`.

Consumers: community (create/deactivate chapter group, add/remove group
members), events (chapter event eligibility), notifications (chapter
announcements, membership decisions), finance (chapter dimension reporting),
analytics (chapter performance), identity/role assignments (scoped permissions),
governance (chapter charter records).

Consumed: `MembershipSuspended` → chapter access suspended (no roster write;
authorization checks membership state), `AlumniVerified` → allowed to request
chapter membership, `UserDeactivated` → removed from chapter group but roster
retained, `EventCompleted` with `chapter_id` → chapter analytics.

---

## 6. Data ownership

| Data | Member | Chapter coordinator (own chapter) | Association leadership | Finance | Auditor |
| --- | --- | --- | --- | --- | --- |
| Chapter record | R | R (own) | RW | R | R |
| Chapter roster | R own membership | RW own chapter | R all | — | R |
| Leadership positions | R | R (own) | RW | — | R |
| Chapter announcements | R (audience) | RW own chapter | RW | — | R |
| Chapter events | R | RW own chapter | R all | R | R |
| Chapter financial report | — | R own chapter | R all | RW | R |
| Chapter discussions | R (own chapter) | RW moderation | R | — | R |

Baseline rules: rule 1 (academic records restricted) does not apply here;
rule 4 (financial records not editable by administrators) is why chapter
treasurers are read-only on the ledger; rule 5 (audit) covers leadership and
roster changes; rule 7 (lifecycle/ownership) is the state machine above.

---

## 7. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| Two city chapters claim the same city | Unique territory key rejects the second with a link to the existing chapter; a merger request path is offered. |
| Member in 3 chapters requests a 4th | Rejected with `CHAPTER_LIMIT_REACHED`; the limit is configurable. |
| Coordinator's term ends while they have pending approvals | Permissions expire immediately; pending items are reassigned to the new coordinator or association staff; a notification lists the handover items. |
| Chapter suspended with upcoming events | Events are moved to `cancelled` with chapter reason (refunds per `events.md`), announcements stop, membership requests freeze. |
| Chapter merger with overlapping members | Membership rows merge into one active row per user; duplicates become history entries with `merged_from_chapter_id`. |
| Chapter treasurer leaves | Position vacant; finance reports remain visible to the coordinator; a warning is raised until a new treasurer is appointed. |
| Member's association membership expires | Chapter membership stays `active` in the roster but every chapter-scoped action is blocked by the membership check; the roster shows "inactive association membership". |
| Chapter event needs association approval above threshold | Event stays `draft` with `approval_required = true` until an association event manager publishes. |
| Chapter archived while it has funds | Finance requires a closing transfer entry before archival; archival is blocked with `CHAPTER_HAS_BALANCE` until the treasurer posts the transfer. |
| Country renamed / ISO code change | Country stored as ISO-3166 alpha-2 plus display name; only the display name changes. |
| Duplicate chapter request filed within 30 days | Returns the existing pending request instead of creating a new one. |

Error codes: `CHAPTER_TERRITORY_CONFLICT`, `CHAPTER_LIMIT_REACHED`,
`CHAPTER_NOT_ACCEPTING_MEMBERS`, `CHAPTER_MEMBERSHIP_EXISTS`,
`CHAPTER_LEADERSHIP_TERM_INVALID`, `CHAPTER_HAS_BALANCE`,
`CHAPTER_PERMISSION_OUT_OF_SCOPE`.

---

## 8. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-13 country/city chapters | BR-CHP-001..003, §2 |
| PA-13 chapter leadership | BR-CHP-007..010, §4.3 |
| PA-13 chapter members and requests | BR-CHP-004..006, §4.2 |
| PA-13 chapter announcements/events/discussions | BR-CHP-012..014 |
| PA-13 chapter financial reporting | BR-CHP-015/016 |
| PA-13 chapter analytics and management | BR-CHP-020, §4.1 |
| PA-13 multi-chapter membership | BR-CHP-004 |
| Chapter-scoped permissions | BR-CHP-011, §6 |
| PA-14/PA-23 chapter finance and performance | BR-CHP-016, 020 |
