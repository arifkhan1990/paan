# 03 · Community, Profiles & Messaging Domain

Requirement coverage: **PA-06** (profiles), **PA-07** (directory), **PA-08**
(networking, feed, posts, comments, reactions), **PA-09** (messaging),
supporting **PA-23** (engagement analytics) and NFR-14 (field-level privacy).
Provisional decision referenced: **DEC-11** (public alumni data requires
explicit consent).

---

## 1. Purpose and boundary

This domain gives verified alumni a professional identity (profile), a way to be
found (directory), a way to interact (connections, feed, groups), and a way to
talk privately (messaging). Its defining constraint is that **nothing personal is
public by default**: visibility is explicit per field, per member, and every
read path must go through the visibility resolver, never a raw profile row.

| In scope | Out of scope |
| --- | --- |
| `alumni_profiles` and its child records (employment, education, skills, links) | Account email/password/sessions (`identity.md`) |
| Per-field visibility, directory consent surface, directory search | Academic facts (`academic.md`) — profiles *display* a verified academic summary, they do not own it |
| Connections, blocks, saved members | Membership status (`membership.md`) |
| Posts, media, comments, reactions, sharing, mentions, hashtags | Job posting (`career.md`) |
| Community groups (department/batch/chapter/interest) | Chapter record and leadership (`chapters.md`) |
| Conversations, messages, attachments, message reports | Notification delivery and templates (`notifications.md`) |
| Moderation queue, content reports, spam controls | Role/permission definitions (`07-security/access-control.md`) |

**Boundary rule.** Chapter groups reference `chapters.id` and department groups
reference `departments.id`; the community domain never creates chapters or
departments. A post inside a chapter group is still a `posts` row; chapter
moderators receive moderation rights through chapter-scoped role assignments,
not through a separate table.

---

## 2. Aggregate roots and entities

| Aggregate root | Entities | Tables |
| --- | --- | --- |
| `AlumniProfile` | employments, educations, skills, links, visibility settings | `alumni_profiles`, `profile_employments`, `profile_educations`, `profile_skills`, `profile_links`, `profile_visibility_settings` |
| `SavedMember` | — | `saved_members` |
| `Connection` | — | `connections` |
| `Block` | — | `user_blocks` |
| `Post` | media, hashtags, mentions | `posts`, `post_media`, `post_hashtags`, `post_mentions` |
| `Comment` | — | `comments` |
| `Reaction` | — | `reactions` |
| `CommunityGroup` | members | `community_groups`, `community_members` |
| `Conversation` | members, messages, attachments | `conversations`, `conversation_members`, `messages`, `message_attachments` |
| `ContentReport` | — | `content_reports` |
| `MessageReport` | — | `message_reports` |
| `Hashtag` | — | `hashtags` |

### 2.1 Profile field catalogue and default visibility

`profile_visibility_settings.field_key` accepts exactly these keys; the default
is applied when no row exists, and a member may only *raise* exposure for their
own fields, never lower another member's.

| `field_key` | Default visibility | Public directory | Notes |
| --- | --- | --- | --- |
| `display_name` | `public` | yes | Name shown publicly; may be a preferred name |
| `profile_photo` | `verified_members` | no | Public site uses only editorial imagery |
| `headline` | `verified_members` | no | |
| `biography` | `verified_members` | no | |
| `country` | `verified_members` | no | Country filter is available to verified members |
| `city` | `connections` | no | |
| `email_contact` | `private` | no | Never public; contact via platform relay only |
| `phone` | `private` | no | |
| `exact_address` | `private` | no | Stored as `postal_address`; never returned by search |
| `date_of_birth` | `private` | no | Birthday greetings require opt-in `birthday_visible` setting |
| `current_employer` | `verified_members` | no | Public "featured alumni" is a separate editorial record |
| `job_title` | `verified_members` | no | |
| `industry` | `verified_members` | no | |
| `skills` | `verified_members` | no | |
| `higher_education` | `verified_members` | no | |
| `social_links` | `connections` | no | |
| `mentorship_availability` | `verified_members` | no | Mirror of `mentor_profiles` |

Public directory output (unauthenticated `/alumni`) is restricted to members who
granted `directory_publication` consent **and** have `display_name` visibility
`public`; it returns `display_name`, `public_slug`, graduation year, department
short name, degree programme, country, current employer, job title, and
`headline` only if each field is explicitly `public`.

### 2.2 Relationship map

```mermaid
erDiagram
    users ||--o| alumni_profiles : has
    alumni_profiles ||--o{ profile_employments : lists
    alumni_profiles ||--o{ profile_educations : lists
    alumni_profiles ||--o{ profile_skills : lists
    alumni_profiles ||--o{ profile_links : links
    alumni_profiles ||--o{ profile_visibility_settings : controls
    users ||--o{ connections : requests
    users ||--o{ user_blocks : blocks
    users ||--o{ posts : authors
    posts ||--o{ post_media : contains
    posts ||--o{ comments : receives
    posts ||--o{ reactions : receives
    comments ||--o{ reactions : receives
    community_groups ||--o{ community_members : has
    community_groups ||--o{ posts : scopes
    conversations ||--o{ conversation_members : includes
    conversations ||--o{ messages : contains
    messages ||--o{ message_attachments : carries
    users ||--o{ content_reports : files
    users ||--o{ message_reports : files
```

---

## 3. Business rules

### Profiles and directory

| ID | Rule |
| --- | --- |
| BR-COM-001 | Only users with `email_verified_at` may create or edit a profile; only members with an `active` membership appear in member-facing directory results. |
| BR-COM-002 | Every personal profile field resolves through `profile_visibility_settings`. Missing row = documented default (§2.1). A field with `private` is returned only to the owner and to administrators with `community.profile.inspect`. |
| BR-COM-003 | `email_contact`, `phone`, and `exact_address` default `private`, may never be set to `public`, and are never included in directory payloads, search indexes, exports visible to other members, or notification bodies. |
| BR-COM-004 | Public directory output requires `user_consents.consent_type = directory_publication` with `withdrawn_at IS NULL` and at least one `public` display field. Withdrawing consent removes the listing on the next request (cache purged in the same transaction). |
| BR-COM-005 | Search returns only fields the requester is entitled to see: public fields to anonymous visitors; `public` + `verified_members` to verified members; plus `connections` fields for accepted connections. `private` fields are never searchable or filterable. |
| BR-COM-006 | A member's profile may be filtered by department, degree programme, cohort, graduation year, country, city, industry, company, job title, skills, and mentorship availability. Filter values come from the academic registry (`department_id`, `cohort_id`) and profile child tables, never from free-text duplicates. |
| BR-COM-007 | `alumni_profiles.public_slug` is unique, lowercase, and stable; changing it leaves a redirect alias so public links do not break. |
| BR-COM-008 | `profile_completion_percent` is computed (weighted fields) and cached; it never gates access, only nudges. Contact fields count toward completion but contribute nothing to public exposure. |
| BR-COM-009 | A member edits only their own profile. Administrators may correct factual data only with `community.profile.correct` and a reason; the correction is audited and the member is notified. |
| BR-COM-010 | Employment history allows one `is_current = true` row; setting a new current employer closes the previous row (`end_date = today`) instead of deleting it. |
| BR-COM-011 | Skills are normalised (trim, collapse whitespace, case-insensitive uniqueness per profile) and limited to 50 per profile. |
| BR-COM-012 | Profile photo and cover images must pass image validation (dimensions, MIME, size ≤ 5 MB); EXIF GPS metadata is stripped before storage. |

### Connections, feed, posts

| ID | Rule |
| --- | --- |
| BR-COM-013 | A connection request targets an existing user with an `active` membership. Requester ≠ addressee. At most one open request per ordered pair; a reciprocal request from the addressee auto-accepts the existing one. |
| BR-COM-014 | Accepting a connection sets `status = accepted`, `responded_at`, and publishes `ConnectionAccepted`; it is idempotent. Declining does not notify the requester with a reason beyond "declined". |
| BR-COM-015 | Withdrawing a request is allowed only by the requester while `pending`. A declined/withdrawn pair may re-request after 7 days (`system_settings.connections.retry_days`). |
| BR-COM-016 | Blocking (`user_blocks`) is unilateral and immediate: it removes any connection, hides both parties' content from each other in feed/search/messaging, cancels pending requests in both directions, and prevents new requests. The blocked party is not told. |
| BR-COM-017 | Feed composition includes: posts by accepted connections, posts in joined groups, chapter announcements, and editorial/announcement items — ranked by recency with engagement weighting. Posts from blocked users, hidden posts, and non-published posts are excluded at query time, not by client filtering. |
| BR-COM-018 | Posting requires `active` membership. Post body length 1–5,000 characters; media 0–10 items; one optional link preview. Posts may be `public`, `members`, `connections`, or `group` visibility; `public` posts are also visible on the public website only through an editorial selection, never automatically. |
| BR-COM-019 | Editing a post is allowed within 15 minutes of publication and records `edited_at`; after that, editing is disabled and the author may delete (soft) or request moderation removal. |
| BR-COM-020 | Deleting a post sets `status = removed`, `deleted_at`, hides it from all feeds immediately, and keeps the row plus `content_reports` for audit and abuse handling. Comments and media remain linked but hidden. |
| BR-COM-021 | Comments support one level of replies (`parent_comment_id` must reference a top-level comment); deeper nesting is flattened at write time with `COMMENT_DEPTH_EXCEEDED`. |
| BR-COM-022 | Reactions are one per user per target (`post` or `comment`), replaceable; `reaction_count` is maintained transactionally with the reaction write. |
| BR-COM-023 | Sharing creates a new post with `shared_post_id` and `post_type = share`; the original's `share_count` increments; a share of a deleted/removed post renders a tombstone. |
| BR-COM-024 | Mentions are resolved at write time against `@slug`; an unresolvable mention is left as plain text and produces no notification. Max 10 mentions per post/comment. |
| BR-COM-025 | Hashtags are normalised (`#` stripped, lowercased, whitespace removed), max 10 per post, and counted in `hashtags.post_count` transactionally. |
| BR-COM-026 | Rate limits: 10 posts/hour, 60 comments/hour, 200 reactions/hour, 20 connection requests/day per user. Exceeding returns `RATE_LIMITED` with `Retry-After`. |
| BR-COM-027 | Accounts younger than 7 days or without `active` membership may not post links in the first 24 hours after joining a group (spam control); attempts are recorded as `spam_signal`. |

### Groups

| ID | Rule |
| --- | --- |
| BR-COM-028 | `community_groups.group_type` ∈ {`department`, `batch`, `chapter`, `interest`, `professional`}. Department/batch/chapter groups are created by administrators and linked to their `department_id` / `academic_cohort_id` / `chapter_id`; interest groups may be member-created with `community.group.create`. |
| BR-COM-029 | Group `visibility` ∈ {`public`, `members`, `private`} and `join_policy` ∈ {`open`, `request`, `invite`}. `private` groups are invisible in listings except to members. |
| BR-COM-030 | A member may join a chapter group only if they hold an `active` chapter membership; leaving the chapter removes the group membership. |
| BR-COM-031 | Group roles: `member`, `moderator`, `admin`. Only group admins add/remove moderators. Group admins are chapter coordinators for chapter groups and department coordinators for department groups. |
| BR-COM-032 | `community_members.status` ∈ {`pending`, `active`, `banned`, `left`}. A ban prevents re-joining until revoked by a moderator. |

### Messaging

| ID | Rule |
| --- | --- |
| BR-COM-033 | Every conversation access is authorised by a `conversation_members` row with `left_at IS NULL`. Non-participants receive 404, never 403, to avoid existence leaks. |
| BR-COM-034 | Direct conversations require two verified members and at least one of: an accepted connection, a shared mentorship match, a shared event registration, or the association's configured policy allowing open DMs (`system_settings.messaging.require_connection`, default `true`). |
| BR-COM-035 | A block in either direction makes an existing direct conversation read-only (no new messages) and prevents new conversations. |
| BR-COM-036 | Message body 1–10,000 characters; attachments ≤ 5 per message, ≤ 25 MB each; server-side MIME sniffing; executables and archives are rejected. Attachment access requires current conversation membership. |
| BR-COM-037 | Messages may be edited within 15 minutes (`edited_at`) and deleted by the sender (`deleted_at`, body replaced with a tombstone); moderators may remove (`status = removed_by_moderator`) with a reason. |
| BR-COM-038 | Read state is tracked per participant (`last_read_at`); unread counts derive from it. |
| BR-COM-039 | Retention: messages are retained while the conversation exists; after 24 months of inactivity a conversation is archived and its attachments become cold-storage only; deletion of a participant anonymises their display while keeping the message thread for the other participant. |

### Moderation

| ID | Rule |
| --- | --- |
| BR-COM-040 | Any member may report a post, comment, profile, group, or message. A report records `reporter_id`, target, reason code, and free text; self-reports and duplicate open reports by the same reporter are rejected. |
| BR-COM-041 | `content_reports.status` ∈ {`open`, `triaged`, `actioned`, `dismissed`, `escalated`}. Moderators with `community.moderate` triage; only `community.moderate.decide` decides. |
| BR-COM-042 | Actions available to moderation: hide content, remove content, warn author, mute (24h/7d/30d), suspend posting, ban from group, escalate to disciplinary case. Every action is audited with the report reference. |
| BR-COM-043 | A report about a message is stored in `message_reports` (message-specific evidence) and mirrored into the moderation queue as a `content_reports` row with `reportable_type = message`; the two must not be double-counted in analytics. |
| BR-COM-044 | Moderators may not action reports involving themselves or their own content (`SELF_MODERATION_FORBIDDEN`). |
| BR-COM-045 | Repeated valid reports against one author within 30 days trigger an automatic `moderation_flag` and notify the moderation lead; three upheld reports in 90 days require escalation to a disciplinary case. |
| BR-COM-046 | Removed content stays visible to moderators and auditors; it is never hard-deleted while a report or case references it. |

---

## 4. State machines

### 4.1 Connection (`connections.status`)

```mermaid
stateDiagram-v2
    [*] --> pending: request sent
    pending --> accepted: addressee accepts
    pending --> declined: addressee declines
    pending --> withdrawn: requester withdraws
    pending --> expired: 30 days without response
    accepted --> [*]: ended by block or unfriend
```

| From → To | Actor | Permission | Event | Audit |
| --- | --- | --- | --- | --- |
| ∅ → `pending` | Requester | `community.connect` | `ConnectionRequested` | no |
| `pending` → `accepted` | Addressee | ownership | `ConnectionAccepted` | no |
| `pending` → `declined` | Addressee | ownership | `ConnectionDeclined` | no |
| `pending` → `withdrawn` | Requester | ownership | `ConnectionWithdrawn` | no |
| `pending` → `expired` | Scheduler | system | `ConnectionExpired` | no |
| `accepted` → removed row | Either party via block | ownership | `ConnectionRemoved` | yes (block only) |

### 4.2 Post (`posts.status`)

`draft` → `published` → `hidden` (moderator) → `published` (restored) or
`removed` (author/mod). `published` → `archived` after 24 months for feed
performance. Only `published` rows appear in feeds.

| Transition | Actor | Permission | Event |
| --- | --- | --- | --- |
| → `published` | Author | `community.post` | `PostPublished` |
| `published` → `hidden` | Moderator | `community.moderate` | `PostHidden` |
| `hidden` → `published` | Moderator | `community.moderate.decide` | `PostRestored` |
| → `removed` | Author or moderator | ownership / `community.moderate.decide` | `PostRemoved` |

### 4.3 Content report (`content_reports.status`)

```mermaid
stateDiagram-v2
    [*] --> open: reported
    open --> triaged: moderator takes it
    triaged --> actioned: violation upheld
    triaged --> dismissed: no violation
    triaged --> escalated: serious or repeat
    escalated --> actioned: case decision
    escalated --> dismissed: case closed without action
    actioned --> [*]
    dismissed --> [*]
```

### 4.4 Conversation membership (`conversation_members.status` implicit)

`active` → `left` (self) → `removed` (admin) or `banned`. A conversation with no
`active` members becomes `archived`.

---

## 5. Domain events

| Event | Consumers |
| --- | --- |
| `ProfileCreated` / `ProfileUpdated` | directory (reindex), analytics, audit |
| `ProfileVisibilityChanged` | directory (invalidate cache), audit |
| `DirectoryConsentChanged` | directory listing service |
| `ConnectionRequested` / `ConnectionAccepted` / `ConnectionDeclined` | notifications, feed ranking, analytics |
| `UserBlocked` | feed, messaging, search (all filter immediately) |
| `PostPublished` / `PostRemoved` / `PostHidden` | feed, notifications (mentions), moderation metrics |
| `CommentCreated` / `MentionCreated` / `ReactionAdded` | notifications, analytics |
| `GroupCreated` / `GroupMemberJoined` / `GroupMemberBanned` | notifications, chapter analytics |
| `ConversationCreated` / `MessageSent` / `MessageReported` | notifications, realtime broadcaster, moderation |
| `ContentReportFiled` / `ContentActionTaken` | moderation queue, audit, notifications |

Consumed: `AlumniVerified` (enable posting/directory), `MembershipSuspended`
(hide author content and disable posting), `UserDeactivated` (hide profile),
`ChapterMembershipApproved` (auto-join chapter group), `JobPublished` (feed
injection as an editorial item).

---

## 6. Data ownership

| Data | Owner | Other verified members | Connections | Public | Moderator | Auditor |
| --- | --- | --- | --- | --- | --- | --- |
| `public` field | Member RW | R | R | R | R | R |
| `verified_members` field | Member RW | R | R | — | R | R |
| `connections` field | Member RW | — | R | — | — | R |
| `private` field | Member RW | — | — | — | — (inspect permission only, audited) | R |
| Contact data (email/phone/address) | Member RW | — | — | — | — | R |
| Posts (published) | Author RW | R per visibility | R per visibility | R only if public + editorial | RW moderation | R |
| Messages | Participants | — | — | — | R only when reported | R metadata only |
| Reports | Reporter + moderation | — | — | — | RW | R |

Baseline rules: rule 2 (professional information is member-managed) is the core
of this domain; rule 4 (administrators cannot edit financial records) has no
overlap; rule 5 (audit tamper-resistance) covers moderation actions; rule 6
(deleted accounts) means profile content is anonymised but posts/messages that
others depend on remain as "Deleted member" tombstones.

---

## 7. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| Member lowers visibility while a cached directory page exists | Cache key includes a visibility version per profile; write bumps version and purges CDN tag. API responses never served from a stale personalised cache. |
| Two users accept each other's reciprocal requests simultaneously | Transaction locks both rows; second acceptance becomes idempotent success. |
| Block while a message is in flight | Message write re-checks block state inside the transaction; rejected with `MESSAGING_BLOCKED`. |
| Deleted post with comments | Post becomes `removed`; comments remain but are not rendered; direct links show tombstone. |
| Reported content is edited before review | Report stores a snapshot hash and excerpt at report time; moderators see the snapshot, not the edited body. |
| Group deleted | Soft-deactivate the group; posts remain readable to former members for 30 days, then archived. |
| Member changes display name | Mentions and hashtags are not rewritten; old mention text remains plain text; notifications already sent are immutable. |
| Attachment virus detected | `media_assets.status = quarantined`, message attachment hidden, sender notified, security event raised. |
| Search index unavailable | Directory falls back to database query with the same visibility predicate; feature flag `community.directory.db_fallback`; no data exposure change. |
| Profile with no visibility rows | Defaults apply; the resolver must be the only read path (enforced by code review and an architecture test that forbids direct `alumni_profiles` selects in listing handlers). |
| Connection request to a suspended member | Rejected with `MEMBER_NOT_AVAILABLE`; the request is not stored. |
| Message to a user who left a group conversation | Removed participant cannot read new messages; their historical access is cut at `left_at`. |

Error codes: `PROFILE_VISIBILITY_INVALID`, `DIRECTORY_CONSENT_REQUIRED`,
`CONNECTION_ALREADY_EXISTS`, `CONNECTION_BLOCKED`, `POST_EDIT_WINDOW_CLOSED`,
`COMMENT_DEPTH_EXCEEDED`, `RATE_LIMITED`, `GROUP_JOIN_NOT_ALLOWED`,
`MESSAGING_NOT_PERMITTED`, `MESSAGING_BLOCKED`, `ATTACHMENT_REJECTED`,
`SELF_MODERATION_FORBIDDEN`.

---

## 8. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-06 profile sections | §2.1, `alumni_profiles` + children |
| PA-06 per-field visibility; contact private by default | BR-COM-002/003, §2.1 |
| PA-07 directory search/filter/sort/pagination/saved | BR-COM-005/006, `saved_members` |
| PA-07 privacy-aware visibility | BR-COM-002..005 |
| PA-08 connections, feed, posts, comments, reactions, sharing, mentions, hashtags | BR-COM-013..027 |
| PA-08 groups (department/batch/chapter) | BR-COM-028..032 |
| PA-09 messaging, participant authorization, attachments, moderation | BR-COM-033..039 |
| PA-08/09 block, report, spam controls | BR-COM-016, 026/027, 040..046 |
| PA-23 engagement analytics | events, `posts`/`reactions`/`messages` counts |
| NFR-14 | §2.1, §6 |
