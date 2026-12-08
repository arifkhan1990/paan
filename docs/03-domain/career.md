# 03 · Career & Opportunities Domain

Requirement coverage: **PA-10** (companies, vacancies, applications,
referrals), supporting **PA-23** (career statistics) and PA-25 (external
integration seams). Related: internships, recruitment campaigns, recruiter
access, career resources (baseline PA-10 scope).

---

## 1. Purpose and boundary

The career domain lets alumni publish real opportunities from their employers,
lets other alumni and graduating students apply with a controlled amount of
personal data, and gives the association aggregate visibility into placement
activity. It is a **closed-loop posting system**, not a scraped job board: every
job has an accountable poster, a moderation state, and an expiry.

| In scope | Out of scope |
| --- | --- |
| Companies and recruiter verification | Member profile editing (`community.md`) |
| Job categories, jobs, internships, recruitment campaigns | Application notification delivery (`notifications.md`, consumed as events) |
| Applications, status history, retention | Payment for job postings (`finance.md` if fees are later enabled) |
| Referrals | Events where careers fairs happen (`events.md`) |
| Career resources (articles, guides) | Mentorship pairing (`mentorship.md`) |
| Employer/recruiter access scoping | Academic credentials (`academic.md`) |

**Boundary rule.** A job belongs to a company and a poster. A recruiter sees
only applications to jobs of companies they are verified for, and only the
fields the applicant released. Application data is never visible to the poster's
colleagues by default.

---

## 2. Aggregate roots and entities

| Aggregate root | Entities | Tables |
| --- | --- | --- |
| `Company` | recruiters | `companies`, `recruiter_profiles` |
| `JobCategory` | — | `job_categories` |
| `Job` | applications, referrals | `jobs` |
| `JobApplication` | status events | `job_applications`, `job_application_events` |
| `RecruitmentCampaign` | — | `recruitment_campaigns` |
| `Referral` | — | `referrals` |
| `CareerResource` | — | `career_resources` |

```mermaid
erDiagram
    companies ||--o{ jobs : posts
    companies ||--o{ recruiter_profiles : authorises
    job_categories ||--o{ jobs : classifies
    recruitment_campaigns ||--o{ jobs : groups
    jobs ||--o{ job_applications : receives
    jobs ||--o{ referrals : offers
    job_applications ||--o{ job_application_events : history
    users ||--o{ job_applications : submits
    users ||--o{ referrals : refers
    users ||--o{ career_resources : authors
```

`jobs.posted_by` is a `user_id` (the alumnus who published it);
`jobs.company_id` may be null for "confidential employer" postings, in which
case `company_display_name` is used and recruiter access is limited to the
poster plus career administrators.

---

## 3. Business rules

| ID | Rule |
| --- | --- |
| BR-CAR-001 | Only users with an `active` membership may post a job, refer a candidate, or apply. Students in their final year may apply when the association enables `career.student_applications` (default enabled) and they hold a verified academic record. |
| BR-CAR-002 | A job has exactly one category from `job_categories`; categories are seeded and administrable, never an enum in code. |
| BR-CAR-003 | Every job passes moderation before publication: `draft` → `pending_review` → `published`. Administrators with `career.job.moderate` approve or reject with a reason; the poster with `career.job.manage` may edit and resubmit. |
| BR-CAR-004 | A job must state `employment_type` (`full_time`, `part_time`, `contract`, `internship`, `volunteer`), `work_mode` (`onsite`, `remote`, `hybrid`), location, and a description. Salary fields are optional; when present, `salary_min ≤ salary_max` and currency is ISO-4217. |
| BR-CAR-005 | `application_deadline` must be in the future at publication; a job auto-expires at 23:59 Asia/Dhaka on the deadline (`jobs.status = expired`) and stops accepting applications. |
| BR-CAR-006 | A poster may have at most 10 `published` jobs at once; exceeding returns `JOB_PUBLISH_LIMIT`. |
| BR-CAR-007 | Jobs must not require payment from applicants, request sensitive data (bank details, national ID numbers, passwords), or promise guaranteed placement. Such content is rejected by moderation with `JOB_POLICY_VIOLATION`. |
| BR-CAR-008 | An applicant may apply once per job (`UNIQUE (job_id, applicant_id)`). Re-application after withdrawal is allowed only if the employer reopens the job. |
| BR-CAR-009 | Applying requires an explicit release selection: resume (`media_assets` private), cover letter (≤ 4,000 chars), expected salary (optional), and consent to share the applicant's name, email, headline, and resume with the employer and verified recruiters of that company. No other profile field is shared. |
| BR-CAR-010 | The employer/recruiter can read an application only when it is not `withdrawn`; the applicant can read their own at any time and withdraw while the status is `submitted`, `under_review`, or `shortlisted`. |
| BR-CAR-011 | Application status transitions follow §4.2. Only the job's poster or a verified recruiter of its company may change status; the applicant may only `withdraw` and `accept`/`decline` an offer. |
| BR-CAR-012 | Every status change writes a `job_application_events` row with actor, from/to, note, and notification reference. The applicant is notified of every change except internal `under_review` → `shortlisted` re-ranking. |
| BR-CAR-013 | Rejection requires a reason category (`not_selected`, `position_filled`, `qualification_mismatch`, `withdrawn_by_employer`, `other`) and is visible to the applicant; free-text notes remain employer-private. |
| BR-CAR-014 | Retention: applications and resumes are retained for 12 months after the job closes, then the resume attachment is purged and the application is anonymised to counts (status + dates). Withdrawal anonymises immediately except for the audit trail. |
| BR-CAR-015 | Recruiters are verified: `recruiter_profiles.status` must be `verified` by `career.recruiter.verify`, with the company's domain email or a documented association confirmation. Unverified recruiters see nothing. |
| BR-CAR-016 | Recruiter access is scoped to their company. Access to another company's applications returns 404 and raises a security event if repeated. |
| BR-CAR-017 | Referrals: a member may refer a named person to a job (`referrals`). The referred person must confirm before their details are shared; unconfirmed referrals are visible only to the referrer. No referral fee may be charged through the platform. |
| BR-CAR-018 | Internships are `jobs` with `employment_type = internship` and `is_internship = true`; they may be posted by companies or by the association's career programme, and follow the same moderation and retention rules. |
| BR-CAR-019 | Recruitment campaigns group jobs under one company initiative with a window; a campaign's jobs inherit its start/end window and are archived together. |
| BR-CAR-020 | Career resources are editorial (`career_resources.status` draft/published/archived) and authored by `career.content.manage` holders; they are public content, not member-only, unless marked `members`. |
| BR-CAR-021 | Job view counts increment at most once per user per 24 hours (deduplicated in cache); application counts are exact and transactional. |
| BR-CAR-022 | A company may be marked `is_alumni_owned` only by an administrator after verification; the flag drives the "Alumni-founded" badge and analytics. |

---

## 4. State machines

### 4.1 Job lifecycle (`jobs.status`)

```mermaid
stateDiagram-v2
    [*] --> draft: created
    draft --> pending_review: submitted
    pending_review --> published: approved
    pending_review --> rejected: rejected
    rejected --> pending_review: edited and resubmitted
    published --> closed: poster closes
    published --> expired: deadline passed
    closed --> archived: 30 days later
    expired --> archived: 30 days later
    published --> archived: removed by moderator
    rejected --> [*]
    archived --> [*]
```

| From → To | Actor | Permission | Event | Audit |
| --- | --- | --- | --- | --- |
| ∅ → `draft` | Member | `career.job.manage` | `JobDrafted` | no |
| `draft` → `pending_review` | Poster | ownership | `JobSubmittedForReview` | no |
| `pending_review` → `published` | Moderator | `career.job.moderate` | `JobPublished` | yes |
| `pending_review` → `rejected` | Moderator | `career.job.moderate` | `JobRejected` | yes, reason |
| `published` → `closed` | Poster/admin | `career.job.manage` | `JobClosed` | yes |
| `published` → `expired` | Scheduler | system | `JobExpired` | automatic |
| `closed`/`expired` → `archived` | Scheduler | system | `JobArchived` | automatic |

Guard: publishing requires a non-empty description, a valid category, and a
future deadline (BR-CAR-005).

### 4.2 Job application (baseline PA-10 diagram)

```mermaid
stateDiagram-v2
    [*] --> submitted: applied
    submitted --> under_review: employer opens
    under_review --> shortlisted: shortlisted
    under_review --> rejected: rejected
    shortlisted --> interview: interview scheduled
    shortlisted --> rejected: rejected
    interview --> offered: offer made
    interview --> rejected: rejected
    offered --> accepted: candidate accepts
    offered --> declined: candidate declines
    offered --> rejected: employer withdraws offer
    submitted --> withdrawn: candidate withdraws
    under_review --> withdrawn: candidate withdraws
    shortlisted --> withdrawn: candidate withdraws
    accepted --> [*]
    declined --> [*]
    rejected --> [*]
    withdrawn --> [*]
```

| From → To | Actor | Permission | Event | Notification |
| --- | --- | --- | --- | --- |
| ∅ → `submitted` | Applicant | `career.apply` | `JobApplicationSubmitted` | employer + applicant |
| `submitted` → `under_review` | Poster/recruiter | `career.application.review` | `JobApplicationReviewed` | no |
| `under_review` → `shortlisted` | Poster/recruiter | `career.application.review` | `JobApplicationShortlisted` | applicant |
| `under_review`/`shortlisted` → `interview` | Poster/recruiter | `career.application.review` | `JobInterviewScheduled` | applicant (with details) |
| `interview` → `offered` | Poster/recruiter | `career.application.decide` | `JobOfferMade` | applicant |
| `offered` → `accepted`/`declined` | Applicant | ownership | `JobOfferAccepted` / `JobOfferDeclined` | employer |
| any pre-offer → `rejected` | Poster/recruiter | `career.application.decide` | `JobApplicationRejected` | applicant, reason category |
| `offered` → `rejected` | Poster/recruiter | `career.application.decide` | `JobOfferWithdrawn` | applicant, mandatory reason |
| `submitted`/`under_review`/`shortlisted` → `withdrawn` | Applicant | ownership | `JobApplicationWithdrawn` | employer |

`accepted` and `declined` are terminal for the platform; the employer may later
mark the hire confirmed through `jobs` metrics (no new application status).

---

## 5. Domain events

Emitted: `CompanyCreated`, `CompanyVerified`, `RecruiterVerified`,
`JobDrafted`, `JobSubmittedForReview`, `JobPublished`, `JobRejected`,
`JobClosed`, `JobExpired`, `JobArchived`, `JobApplicationSubmitted`,
`JobApplicationReviewed`, `JobApplicationShortlisted`, `JobInterviewScheduled`,
`JobOfferMade`, `JobOfferAccepted`, `JobOfferDeclined`, `JobApplicationRejected`,
`JobApplicationWithdrawn`, `ReferralCreated`, `ReferralConfirmed`.

Consumers of `JobPublished`: notifications (career alerts by category/industry/
country), community feed (editorial item), analytics. Consumers of application
events: notifications, analytics. `JobOfferAccepted` feeds alumni employment
suggestions (a prompt to update `profile_employments`, never an automatic
write).

Consumed: `AlumniVerified` (enables posting/applying), `MembershipSuspended`
(disables posting; existing applications remain but are not actionable),
`CompanyMerged` (administrative, re-points jobs), `EventCompleted` (careers fair
follow-up, optional).

---

## 6. Data ownership

| Data | Applicant | Poster | Recruiter (verified, same company) | Career admin | Auditor |
| --- | --- | --- | --- | --- | --- |
| Job content | — | RW own jobs | R | RW/moderate | R |
| Company profile | — | R | R | RW | R |
| Application (own) | RW (withdraw, accept/decline) | R if their job | R if same company job | R | R |
| Resume file | RW | signed URL read | signed URL read | R | R metadata |
| Status history | R own | R own job | R same company | R | R |
| Referral | R own (referrer/referred) | R if their job | R same company | R | R |
| Career resources | R | R | R | RW | R |

Baseline rules: rule 2 (professional info member-managed) governs the applicant's
shared snapshot; rule 4 (financial records immutable) applies if paid postings
are introduced — ledger entries are written by finance, never by careers; rule 6
retention/deletion — BR-CAR-014 and anonymisation on account deletion.

---

## 7. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| Poster leaves the company | Career admin reassigns `posted_by` or closes the job; recruiter verification is re-checked when the company changes. |
| Job edited after applications exist | Material edits (title, location, employment type, salary range downward) require re-moderation; applicants are notified of the change summary. |
| Deadline passes while an application is mid-submit | Submission checks deadline inside the transaction; late submissions get `JOB_CLOSED`. |
| Employer tries to read a withdrawn application | Returns 404; data is anonymised per BR-CAR-014 but status history retained for audit. |
| Applicant deletes their account | Application is anonymised to "Former applicant"; status history retained for employer audit; resume purged. |
| Two recruiters from the same company act on one application | Last write wins is forbidden: status transition is compare-and-set on the current status; conflicting change gets `APPLICATION_STATE_CONFLICT` and a reload prompt. |
| Referral to a person without an account | Referral holds name/email; an invitation is sent; the referral stays `pending` until the person registers and confirms, then expires after 30 days. |
| Company marked fraudulent | All its jobs are unpublished, applications frozen, company status `blocked`, affected applicants notified, security/audit record created. |
| Job posted with a salary in a foreign currency | Currency stored with the amount; no conversion is performed or displayed, avoiding stale FX. |
| Duplicate job posting | Similarity check on (company, title, location) within 30 days warns the poster; admin may merge by closing the duplicate and linking `replaced_by_job_id`. |

Error codes: `JOB_PUBLISH_LIMIT`, `JOB_CLOSED`, `JOB_POLICY_VIOLATION`,
`APPLICATION_ALREADY_EXISTS`, `APPLICATION_STATE_CONFLICT`,
`APPLICATION_WITHDRAW_NOT_ALLOWED`, `RECRUITER_NOT_VERIFIED`,
`REFERRAL_CONSENT_REQUIRED`, `COMPANY_BLOCKED`.

---

## 8. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-10 job board, alumni-posted opportunities, company profiles | BR-CAR-001..007, §2 |
| PA-10 job descriptions, applications, tracking | BR-CAR-008..014, §4.2 |
| PA-10 referral opportunities | BR-CAR-017, `referrals` |
| PA-10 internships | BR-CAR-018 |
| PA-10 career announcements / recruitment campaigns | BR-CAR-019, `recruitment_campaigns`, `announcements` |
| PA-10 recruiter access | BR-CAR-015/016 |
| PA-10 career resources, professional achievements, entrepreneurship showcase | `career_resources`, `companies.is_alumni_owned`, recognition achievements |
| PA-10 separate permissions and retention | §6, BR-CAR-014 |
| PA-23 career statistics | application events, job counts |
| PA-25 integration seam | `external_apply_url` for ATS redirects |
