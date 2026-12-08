# 03 · Recognition & Content Domain

Requirement coverage: **PA-18** (achievements, awards, nominations, success
stories, featured profiles), **PA-20** (pages, articles, menus, revisions,
media library), supporting **PA-01** (public website homepage, news, gallery,
SEO) and **PA-23** (content performance reporting). Provisional decision
referenced: **DEC-11** (a member's data appears publicly only with explicit
consent).

---

## 1. Purpose and boundary

This domain owns two related things: the **editorial surface** of the
association (public pages, news, articles, menus, media) and the **recognition
programme** that celebrates alumni (achievements, awards, nominations, success
stories, featured profiles). Both are publishing systems with the same
non-negotiable rule: nothing about a member goes public without that member's
explicit consent and an editorial approval trail.

| In scope | Out of scope |
| --- | --- |
| `cms_pages`, `cms_articles`, `cms_menus`, `cms_homepage_sections`, `cms_redirects` | Member profile data (`community.md`) — recognition *references* a profile, never copies it |
| `content_revisions`, review/publish workflow, scheduled publishing | Public directory listing rules (`community.md`) |
| `media_assets`, `media_folders`, `media_albums`, `media_album_items`, `media_usages` | Event registration and attendance (`events.md`) |
| Public gallery albums and image metadata | Financial receipts and statements (`finance.md`) |
| `achievement_categories`, `alumni_achievements` | Membership verification (`membership.md`) |
| `awards`, `award_cycles`, `award_nominations`, `nomination_reviews` | Election results and committee appointments (`governance.md`) |
| `success_stories`, `featured_profiles` | Announcement delivery mechanics (`notifications.md`) |
| SEO metadata, social-sharing metadata, sitemap inputs | Notification template content (`notifications.md`) |

**Boundary rule.** Content publishes *presentation*. It reads a member's
published profile through the visibility resolver (`community.md`, BR-COM-002)
and stores only the **approved snapshot** it intends to publish plus a
`consent_reference`. It never writes `alumni_profiles`, never changes
visibility settings, and never makes a private field public by embedding it in
an article.

Gallery reconciliation: `event_galleries` (defined in `events.md`) is realised
in the physical schema as a `media_albums` row with `owner_type = 'event'` and
`owner_id = event_id`; there is **no separate `event_galleries` table**. Site
albums use `owner_type = 'site'`, chapter albums `owner_type = 'chapter'`,
campaign albums `owner_type = 'campaign'`.

---

## 2. Aggregate roots and entities

| Aggregate root | Entities | Tables |
| --- | --- | --- |
| `CmsPage` | revisions | `cms_pages`, `content_revisions` |
| `CmsArticle` | revisions, categories, media usages | `cms_articles`, `cms_article_categories`, `content_revisions`, `media_usages` |
| `CmsMenu` | items | `cms_menus`, `cms_menu_items` |
| `HomepageSection` | — | `cms_homepage_sections` |
| `Redirect` | — | `cms_redirects` |
| `MediaFolder` | assets | `media_folders`, `media_assets` |
| `MediaAlbum` | items | `media_albums`, `media_album_items` |
| `AchievementCategory` | achievements | `achievement_categories`, `alumni_achievements` |
| `Award` | cycles, nominations, reviews | `awards`, `award_cycles`, `award_nominations`, `nomination_reviews` |
| `SuccessStory` | — | `success_stories` |
| `FeaturedProfile` | — | `featured_profiles` |

```mermaid
erDiagram
    cms_pages ||--o{ content_revisions : versioned_by
    cms_articles ||--o{ content_revisions : versioned_by
    cms_articles }o--o{ cms_article_categories : categorised
    cms_menus ||--o{ cms_menu_items : contains
    media_folders ||--o{ media_assets : groups
    media_albums ||--o{ media_album_items : contains
    media_assets ||--o{ media_album_items : used_in
    media_assets ||--o{ media_usages : referenced_by
    achievement_categories ||--o{ alumni_achievements : classifies
    users ||--o{ alumni_achievements : earns
    awards ||--o{ award_cycles : runs
    award_cycles ||--o{ award_nominations : receives
    award_nominations ||--o{ nomination_reviews : reviewed_by
    users ||--o{ award_nominations : nominated
    users ||--o{ award_nominations : nominates
    users ||--o| success_stories : subject_of
    cms_articles ||--o| success_stories : published_as
    users ||--o{ featured_profiles : featured
```

### 2.1 Content types and their routes

| `cms_articles.article_type` | Public path | Notes |
| --- | --- | --- |
| `news` | `/news/{slug}` | dated, listable, RSS |
| `announcement` | `/news/{slug}` | uses `announcements` for targeting (see `notifications.md`) |
| `blog` | `/blog/{slug}` | author byline, comments disabled by default |
| `success_story` | `/stories/{slug}` | requires the subject's consent (BR-REC-011) |
| `page` (via `cms_pages`) | `/{slug}` | structured editorial page, not an article |

`cms_pages.page_type` ∈ {`standard`, `landing`, `legal`, `contact`,
`homepage`}. Exactly one page may have `page_type = homepage`.

### 2.2 Media model

- `media_assets` is the single file registry for the whole platform: every
  upload (verification evidence, post image, event certificate, CMS image)
  creates one row here and domain tables reference `media_asset_id`. It stores
  object-storage keys, MIME type, size, checksum, dimensions, visibility, and
  status (`pending`, `available`, `quarantined`, `deleted`).
- `visibility` uses the platform levels plus `confidential` (evidence,
  documents) — see `docs/README.md`. Only `public` assets may be served without
  a signed URL.
- A `media_usages` row records every reference (`usable_type`, `usable_id`) so
  deleting an asset is blocked while references exist and the media library can
  show "used by".
- Variants (thumbnail, social card) are generated derivatives recorded in
  `media_assets.derivatives` (JSONB) rather than separate rows; the original is
  immutable.

---

## 3. Business rules

### CMS, publishing, SEO

| ID | Rule |
| --- | --- |
| BR-CMS-001 | Content is authored in a revision (`content_revisions`), never directly in the published row. Every save creates or updates a `draft` revision; publishing promotes a revision and copies its content into the live row. |
| BR-CMS-002 | Publication requires `cms.publish`; review requires `cms.review`; authoring requires `cms.author`. An author may submit their own content for review but may not approve it (maker-checker). |
| BR-CMS-003 | `content_revisions.status` ∈ {`draft`, `in_review`, `approved`, `published`, `superseded`, `rejected`}. Publishing sets the previous published revision to `superseded`. Revisions are immutable once `approved`; further edits create a new revision. |
| BR-CMS-004 | Scheduled publishing stores `publish_at`; a scheduler publishes at that instant if the revision is `approved`. Unpublishing stores `unpublish_at` and the scheduler hides it, preserving the revision. |
| BR-CMS-005 | A published page/article must have a unique `slug`, non-empty `title` and `body`, and a `meta_title` ≤ 60 chars and `meta_description` ≤ 160 chars (SEO fields are required for public pages, warnings only for member-only content). |
| BR-CMS-006 | Canonical URL is stored per content row (`canonical_url` nullable). Slug changes create a `cms_redirects` row (`301`) from the old path to the new one, automatically. |
| BR-CMS-007 | Public routes are rendered from published content only; draft revisions are never served to anonymous requests, and preview access requires `cms.preview` with a signed short-lived token. |
| BR-CMS-008 | Menus are data: `cms_menus` (location ∈ {`header`, `footer_primary`, `footer_secondary`, `member_portal`, `mobile`}) with ordered `cms_menu_items` referencing a page, article, internal route, or external URL. A menu item cannot reference unpublished content unless `visible_to` includes `staff`. |
| BR-CMS-009 | `cms_menu_items.visibility` ∈ {`public`, `members`, `staff`}; the resolver filters items by the viewer's session, so a members-only item never appears in the public HTML or sitemap. |
| BR-CMS-010 | Homepage sections are ordered rows (`cms_homepage_sections`) whose `section_type` ∈ {`hero`, `stats`, `news`, `events`, `stories`, `featured_alumni`, `donate_cta`, `chapters`, `custom_html`}. Content comes from a linked content id or a curated item list; `custom_html` is sanitised against an allow-list. |
| BR-CMS-011 | Every public page exposes Open Graph and Twitter card metadata derived from the content row (title, description, image from `og_image_asset_id`), and canonical + `robots` directives. Sitemap and RSS are generated from published rows and never include member-only or draft items. |
| BR-CMS-012 | Legal pages (`page_type = legal`) require `cms.publish` plus a governance acknowledgement recorded in `cms_pages.approved_by` and `approved_at`; changing one preserves the prior revision as the historical policy text. |
| BR-CMS-013 | Content deletion is soft (`status = archived`); a published URL never 404s without a redirect. Hard deletion is allowed only for drafts with no revisions referencing them. |

### Media

| ID | Rule |
| --- | --- |
| BR-MED-001 | Uploads are validated by magic-byte MIME sniffing, extension allow-list, and size limit (images ≤ 10 MB, documents ≤ 25 MB). Mismatched content is rejected and recorded. |
| BR-MED-002 | Images are re-encoded server-side (stripping EXIF including GPS), with dimensions capped; SVG is rejected for user uploads and allowed only for staff-authored assets after sanitisation. |
| BR-MED-003 | Every asset has a SHA-256 checksum; an identical upload within the same owner returns the existing asset instead of duplicating storage. |
| BR-MED-004 | Access to a non-public asset requires a signed URL valid ≤ 5 minutes; the signed URL is generated per request and never persisted. Downloads of `confidential` assets are audited. |
| BR-MED-005 | An asset may not be deleted while `media_usages` rows exist; the delete action reports each usage. Soft delete sets `status = deleted` and removes the object after a 30-day grace period. |
| BR-MED-006 | Public albums (`media_albums.visibility = public`) may contain only assets whose `visibility = public` and whose identifiable subjects consented (`media_album_items.consent_confirmed`). A takedown request by a subject removes the item and purges the public cache within one request cycle. |
| BR-MED-007 | Gallery image metadata (caption, credit, taken_at, location_text, tags) is stored on `media_album_items`; EXIF GPS is never published. |

### Recognition

| ID | Rule |
| --- | --- |
| BR-REC-001 | `achievement_categories` is seeded data (`career_milestone`, `academic`, `research_publication`, `entrepreneurship`, `award`, `community_service`, `other`) and is administrable; never an enum in code. |
| BR-REC-002 | A member may submit their own achievement (status `submitted`); an administrator may record one on a member's behalf (`source = admin`) with evidence and the member is notified and may dispute it. |
| BR-REC-003 | `alumni_achievements.status` ∈ {`submitted`, `under_review`, `approved`, `rejected`, `hidden`, `withdrawn`}. Only `approved` achievements appear on a profile or public story. |
| BR-REC-004 | Approval requires `recognition.achievement.review` and an evidence reference (URL, document asset, or verifier note). A reviewer may not approve their own submission. |
| BR-REC-005 | An approved achievement is displayed on the member's profile only if the member's `achievements` visibility allows it (default `verified_members`); the achievement itself never overrides profile visibility. |
| BR-REC-006 | Awards are definitions (`awards`) run per cycle (`award_cycles`): name, category, criteria, nomination window, review window, number of recipients. A cycle's status ∈ {`draft`, `nominations_open`, `nominations_closed`, `reviewing`, `announced`, `archived`}. |
| BR-REC-007 | Nominations (`award_nominations`) require a nominee who is an `active` member (or an approved posthumous/legacy flag), a nominator, a category, a statement, and optional supporting assets. A member may not nominate themselves in a self-nomination-forbidden cycle (configuration flag, default forbidden). |
| BR-REC-008 | At most one nomination per `(award_cycle_id, nominee_user_id, nominator_user_id)`; a nominee may be nominated by several people in the same cycle, each nomination scored separately and the nominee evaluated once. |
| BR-REC-009 | Review is scored and recorded: `nomination_reviews` with reviewer, criterion scores, weighted `total_score`, recommendation, and note. The award panel must have at least three reviewers per cycle, and a reviewer with a declared conflict (`nomination_reviews.conflict_declared`) is recused. |
| BR-REC-010 | Winners are recorded on `award_nominations.status = 'selected'` with `award_cycles.winners_announced_at`; the decision is audited with the panel composition. Non-selected nominations end `not_selected` (nominee is not told their score). |
| BR-REC-011 | A success story about a named alumnus requires that member's explicit `story_consent` captured at the story level (`success_stories.consent_confirmed_at`, `consent_reference`), plus profile visibility permitting `public` display. Consent withdrawal unpublishes the story immediately and records the reason. |
| BR-REC-012 | Story content is factual and approved by the subject or the subject's delegate; quotes are attributed only with consent, and the member may request a correction through the standard content correction path. |
| BR-REC-013 | `featured_profiles` is a curated homepage slot with `starts_at`/`ends_at`, ordering, and a required consent flag; a profile is never featured while the member's membership is not `active` or while the member has withdrawn consent. |
| BR-REC-014 | Recognition records reference `user_id` (never a copied name) and display the *current* approved display name at render time, so a name change is reflected without editing history. |
| BR-REC-015 | A member recorded `deceased` keeps approved achievements and awards as a memorial record; no new nomination may be created for them except the configured legacy category. |
| BR-REC-016 | Nominations, reviews, and award decisions are confidential until announcement: visible only to the nominator (own), nominees (own status only), the panel, and auditors. Scores are never exposed through any member API. |
| BR-REC-017 | Retention: nomination and review records are retained 5 years after the cycle closes, then personal statements are purged and the award outcome retained as an association record. |
| BR-REC-018 | Content and recognition actions (publish, unpublish, approve achievement, select winner) are all written to `audit_logs` with the acting user and the revision/cycle reference. |

---

## 4. State machines

### 4.1 Content revision (`content_revisions.status`)

```mermaid
stateDiagram-v2
    [*] --> draft: saved
    draft --> in_review: submitted for review
    in_review --> approved: reviewer approves
    in_review --> draft: returned with comments
    approved --> published: published (now or scheduled)
    published --> superseded: newer revision published
    approved --> rejected: rejected
    published --> draft: unpublished for major edit (new revision)
    superseded --> [*]
    rejected --> [*]
```

| # | From → To | Actor | Permission | Event | Audit |
| --- | --- | --- | --- | --- | --- |
| P1 | ∅ → `draft` | Author | `cms.author` | — | no |
| P2 | `draft` → `in_review` | Author | `cms.author` | `ContentSubmittedForReview` | yes |
| P3 | `in_review` → `approved` | Reviewer (≠ author) | `cms.review` | `ContentApproved` | yes |
| P4 | `in_review` → `draft` | Reviewer | `cms.review` | `ContentReturned` | yes, comment |
| P5 | `approved` → `published` | Publisher / scheduler | `cms.publish` | `ContentPublished` | yes |
| P6 | `published` → `superseded` | System on next publish | system | `ContentSuperseded` | automatic |
| P7 | `in_review` → `rejected` | Reviewer | `cms.review` | `ContentRejected` | yes, reason |

### 4.2 Article/page publication (`cms_articles.status` / `cms_pages.status`)

`draft` → `scheduled` → `published` → `unpublished` → `archived`. Only
`published` (and `scheduled` at its instant) is served. `unpublished` content
keeps its URL redirect target to a parent index, never a bare 404.

### 4.3 Achievement (`alumni_achievements.status`)

```mermaid
stateDiagram-v2
    [*] --> submitted: member submits / admin records
    submitted --> under_review: reviewer claims
    under_review --> approved: verified
    under_review --> rejected: not verifiable
    approved --> hidden: visibility/moderation issue
    hidden --> approved: restored
    submitted --> withdrawn: member withdraws
    under_review --> withdrawn: member withdraws
    rejected --> submitted: new evidence (new revision)
    approved --> [*]
    withdrawn --> [*]
```

| From → To | Actor | Permission | Event |
| --- | --- | --- | --- |
| ∅ → `submitted` | Member / admin | ownership / `recognition.achievement.manage` | `AchievementSubmitted` |
| `submitted` → `under_review` | Reviewer | `recognition.achievement.review` | `AchievementUnderReview` |
| `under_review` → `approved` | Reviewer (not the submitter) | `recognition.achievement.review` | `AchievementApproved` |
| `under_review` → `rejected` | Reviewer | same | `AchievementRejected` |
| `approved` → `hidden` | Moderator/admin | `recognition.achievement.manage` | `AchievementHidden` |
| any non-terminal → `withdrawn` | Owner member | ownership | `AchievementWithdrawn` |

### 4.4 Award cycle (`award_cycles.status`)

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> nominations_open: window opens
    nominations_open --> nominations_closed: window closes
    nominations_closed --> reviewing: panel assigned
    reviewing --> announced: winners published
    announced --> archived: after 90 days
    draft --> cancelled
    nominations_open --> cancelled
    reviewing --> cancelled
    announced --> [*]
    archived --> [*]
    cancelled --> [*]
```

`award_nominations.status`: `submitted`, `under_review`, `shortlisted`,
`selected`, `not_selected`, `withdrawn`, `disqualified`. Withdrawal is allowed
until `reviewing` closes; disqualification requires a panel reason.

---

## 5. Domain events

Emitted: `ContentSubmittedForReview`, `ContentApproved`, `ContentReturned`,
`ContentRejected`, `ContentPublished`, `ContentSuperseded`, `ContentUnpublished`,
`PagePublished`, `MenuUpdated`, `MediaUploaded`, `MediaQuarantined`,
`AlbumPublished`, `AchievementSubmitted`, `AchievementApproved`,
`AchievementRejected`, `AchievementWithdrawn`, `AwardCycleOpened`,
`AwardNominationSubmitted`, `AwardWinnersAnnounced`, `StoryPublished`,
`StoryConsentWithdrawn`, `FeaturedProfileUpdated`.

Consumers: notifications (`ContentPublished` → newsletter/announcement
candidates; `AwardWinnersAnnounced` → winner and nominator notices;
`AchievementApproved` → member notice), community (achievement badge on
profile), SEO/sitemap regeneration (`ContentPublished`,
`ContentUnpublished`), analytics (content views, story engagement),
governance (legal page approval reference), audit.

Consumed: `AlumniVerified` (eligibility to submit achievements and be
nominated), `MembershipSuspended` (featured profile removed, story consent
re-checked), `UserDeactivated` (featured/hero references hidden), `UserDeleted`
(recognition records anonymised per retention), `EventCompleted` (album
creation prompt for event managers), `DonationReceived` (donor story opt-in
prompt, never automatic).

---

## 6. Data ownership

| Data | Member | Author (`cms.author`) | Reviewer (`cms.review`) | Content admin | Auditor | Public |
| --- | --- | --- | --- | --- | --- | --- |
| Own achievement | RW until approved; R after | — | RW review | RW manage | R | R if approved + profile visibility |
| Award nomination (as nominee) | R own status | — | R panel | R | R | announced only |
| Award nomination (as nominator) | RW own until review closes | — | R panel | R | R | — |
| Success story (subject) | consent grant/withdraw | RW draft | R | RW publish | R | R if published + consent |
| Pages/articles | — | RW draft | RW review | RW publish | R | R if published |
| Media asset | owner of own uploads | RW own uploads | R | RW library | R | R if `public` |
| Albums | — | RW | R | RW publish | R | R if public |
| Award scores | — | — | RW | R aggregate | R | — |

Baseline rules: rule 2 (member-managed professional info) — content uses the
member's approved snapshot and never edits the profile; rule 5 (tamper-resistant
audit) — revisions and audit rows are immutable once approved; rule 6 (deleted
accounts) — stories/achievements keep the award fact with an anonymised subject
per BR-REC-017.

---

## 7. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| Author leaves the association | Revisions remain; a content admin reassigns `author_user_id`; published content is unaffected. |
| Two editors publish different revisions concurrently | Publish is a compare-and-set on the latest approved revision; the loser gets `CONTENT_VERSION_CONFLICT` and must reload. |
| Scheduled publish fires while the revision was rejected | Scheduler re-checks status; nothing publishes and the schedule is cleared with a notice to the publisher. |
| Slug collision on creation | Slug is auto-suffixed (`-2`) and the author may edit it before publishing; uniqueness is enforced by the database. |
| Slug change on a page linked from a menu | Redirect created automatically; menu items reference the content id, so the link keeps working. |
| Image reused by many pages | `media_usages` prevents deletion; replacing the image creates a new asset and updates usages, the old asset remains until unused. |
| Album photo subject objects | Item removed, cache purged, album audit note added; if the same subject objects twice, the album is unpublished pending review. |
| Achievement submitted with a personal document as evidence | Evidence asset is `confidential`; only reviewers see it, and it never appears on the profile. |
| Nominee is also a panel member | Recusal enforced (`SELF_REVIEW_FORBIDDEN` / `CONFLICT_OF_INTEREST`); the cycle requires the configured minimum reviewers excluding recusals. |
| Nominee's membership lapses during the cycle | Nomination stays for panel review if it was valid at submission; selection is blocked until membership is `active` or the constitution allows honorary selection. |
| Consent withdrawn after a story is published | Story is unpublished immediately, the public cache purged, and the withdrawal recorded on the story; the printed/archived edition is not recalled but the site copy is removed. |
| Legal page edited without approval | Blocked; the last approved legal revision remains live. |
| Search engines cached a removed page | `cms_redirects` 301 to the parent section plus `noindex` on the tombstone page. |
| Media asset fails virus scan after upload | `status = quarantined`, all usages hidden, uploader and security team notified, asset cannot be attached to new content. |

Error codes: `CONTENT_VERSION_CONFLICT`, `CONTENT_NOT_APPROVED`,
`CONTENT_SLUG_TAKEN`, `MEDIA_TYPE_REJECTED`, `MEDIA_TOO_LARGE`,
`MEDIA_IN_USE`, `MEDIA_QUARANTINED`, `CONSENT_REQUIRED`,
`NOMINATION_WINDOW_CLOSED`, `NOMINATION_ALREADY_EXISTS`,
`NOMINATION_SELF_FORBIDDEN`, `PANEL_CONFLICT_OF_INTEREST`,
`ACHIEVEMENT_EVIDENCE_REQUIRED`.

---

## 8. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-18 distinguished alumni awards | BR-REC-006..010, §4.4 |
| PA-18 career milestones / academic achievements / research publications / entrepreneurship | `achievement_categories`, BR-REC-001..005 |
| PA-18 awards and recognitions, nomination and review | `award_nominations`, `nomination_reviews`, BR-REC-007..010, 016 |
| PA-18 alumni success stories | `success_stories`, BR-REC-011/012 |
| PA-18 featured profiles | `featured_profiles`, BR-REC-013 |
| PA-20 page builder / structured page editor | `cms_pages`, `cms_homepage_sections`, BR-CMS-010 |
| PA-20 blog / news / announcement management | `cms_articles`, BR-CMS-001..005 |
| PA-20 menus | `cms_menus`, `cms_menu_items`, BR-CMS-008/009 |
| PA-20 SEO settings | BR-CMS-011, SEO columns on content rows |
| PA-20 image management / media library | BR-MED-001..007, §2.2 |
| PA-20 draft, publish, scheduled publishing, revision history, content approval, multi-author | BR-CMS-001..004, §4.1/4.2 |
| PA-01 homepage editable via CMS, SEO, news review, gallery albums, social metadata | §2.1, BR-CMS-010/011, BR-MED-006/007 |
| PA-01-004 public profiles show only approved fields | BR-REC-005, BR-REC-011, `community.md` BR-COM-004 |
| PA-23 content performance | events + view counters |
