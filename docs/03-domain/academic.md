# 03 · Academic Registry Domain

Requirement coverage: **PA-03** (university, faculty, department, degree
programme, cohort, academic record), supporting **PA-04** (verification
evidence), **PA-05** (membership eligibility), **PA-23** (department/batch
reporting). Platform decisions: multi-department capability, department as a
database entity, batch ≠ graduation year.

---

## 1. Purpose and boundary

The academic registry is the association's authoritative map of *who studied
what, where, in which cohort, and when they graduated*. It is the only source of
truth for department, degree programme, admission cohort, graduation year, and
student identifier. Membership verification and directory facets read from it;
they never store a duplicate copy of department or graduation year as free text.

| In scope | Out of scope |
| --- | --- |
| University → faculty → department → degree programme hierarchy | Deciding that a person is a verified alumnus (`membership.md`) |
| Admission cohorts/batches, sessions, graduation years | Employment history (`alumni_profiles` / `profile_employments`) |
| Per-alumnus academic records and student identifiers | Document storage mechanics (`media_assets`) |
| Verification source provenance for academic data | Fee/dues calculation (`membership.md`, `finance.md`) |
| Academic document metadata and review state | Reviewing membership evidence (`membership.md`) |

**Boundary rule.** A new department is a row, never a code change: no enum, no
switch statement, no hard-coded `CSE`/`CSIT` list outside seed data. Any query
that filters "our departments" must join `departments`, not compare strings.

---

## 2. Aggregate roots and entities

| Aggregate root | Entities | Table |
| --- | --- | --- |
| `University` | faculties | `universities` |
| `Faculty` | — | `faculties` |
| `Department` | degree programmes | `departments` |
| `DegreeProgramme` | academic cohorts | `degree_programmes` |
| `AcademicCohort` | — | `academic_cohorts` |
| `AcademicRecord` | documents, sources | `academic_records`, `academic_documents`, `academic_record_sources` |

Cardinality: one university has many faculties; one faculty has many
departments; one department offers many degree programmes; one degree programme
has many admission cohorts; one cohort has many academic records; one user may
have one *current* academic record per department/programme and any number of
historical records (second degree, department transfer).

### 2.1 Hierarchy (multi-department by design)

```mermaid
erDiagram
    universities ||--o{ faculties : contains
    faculties ||--o{ departments : contains
    departments ||--o{ degree_programmes : offers
    degree_programmes ||--o{ academic_cohorts : groups
    academic_cohorts ||--o{ academic_records : holds
    users ||--o{ academic_records : owns
    departments ||--o{ academic_records : scopes
    degree_programmes ||--o{ academic_records : defines
    academic_records ||--o{ academic_documents : evidences
    academic_records ||--o{ academic_record_sources : verified_by
```

### 2.2 Field semantics that must not be conflated

| Concept | Column | Meaning |
| --- | --- | --- |
| Academic session | `academic_cohorts.session_label` | University session label, e.g. `2017-2018`. Free text with a uniqueness constraint per programme. |
| Admission cohort / batch | `academic_cohorts.name`, `admission_year` | The group that entered together. `batch` in UI copy = this row. |
| Graduation year | `academic_records.graduation_year` **and** `academic_cohorts.graduation_year` | Year of graduation. A cohort carries a *planned* graduation year; the record carries the *actual* one, which may differ afterdelay. |
| Student identifier | `academic_records.student_identifier` | University registration/student ID. Unique per department (not globally; two departments may reuse a numbering scheme). |

Because one graduation year may contain several admission cohorts (e.g. 2016 and
2017 cohorts both graduating in 2021 after a delayed semester), `graduation_year`
is **never** used as a substitute for cohort identity and never made unique.

---

## 3. Business rules

| ID | Rule |
| --- | --- |
| BR-ACA-001 | `departments` is the only enumeration of academic departments. Adding a department requires inserting one row plus its programmes/cohorts; no migration or deploy. |
| BR-ACA-002 | `departments.faculty_id` is mandatory and restricts deletion (`RestrictOnDelete`). A department with academic records or memberships cannot be deleted, only deactivated. |
| BR-ACA-003 | `degree_programmes.department_id` is mandatory; `(department_id, short_name)` is unique. Programme level ∈ {`bachelor`, `master`, `diploma`, `phd`, `other`}. |
| BR-ACA-004 | `academic_cohorts` belongs to exactly one degree programme. `(degree_programme_id, name)` is unique. `admission_year` is required; `graduation_year` is nullable until known. |
| BR-ACA-005 | A cohort's `graduation_year`, when set, must be ≥ `admission_year`. Enforced by a check constraint. |
| BR-ACA-006 | An academic record belongs to exactly one user, one cohort, one degree programme, and one department. Department and programme on the record must match the cohort's programme/department; the database enforces it through a check trigger/service rule, and the service validates before insert. |
| BR-ACA-007 | `(department_id, student_identifier)` is unique among non-null identifiers. A duplicate attempt raises `ACADEMIC_IDENTIFIER_DUPLICATE` and creates a `duplicate_candidates` row for membership review. |
| BR-ACA-008 | `academic_records.graduation_year` must be ≥ `academic_cohorts.admission_year`. If the record is the member's primary record, it drives directory facets and membership eligibility. |
| BR-ACA-009 | Only holders of `academic.record.manage` (department-scoped) or `academic.record.manage.global` may create or edit academic records. The member may *request* a correction; they never write the row. |
| BR-ACA-010 | Department coordinators are scoped: a coordinator assigned to CSE cannot read or edit CSIT records. Global academic administrators can. Requests outside scope return `FORBIDDEN_SCOPE` (404-style, not 403, to avoid enumeration of other departments' records). |
| BR-ACA-011 | Every academic record edit writes `academic_record_sources` provenance when the source is external (university registry extract, association archive) and an `audit_logs` entry with before/after values for changed fields. |
| BR-ACA-012 | `academic_records.verification_status` changes only through the transition function (see §4), never by direct update. |
| BR-ACA-013 | Academic documents are private by default: `media_assets.visibility = confidential`; signed URLs expire ≤ 5 minutes; download is audited with actor, document id, and purpose. |
| BR-ACA-014 | Accepted document types: transcript, provisional certificate, convocation certificate, student ID, registration card, university letter, other. Max 10 MB per file; PDF/JPEG/PNG only; MIME sniffed against magic bytes. |
| BR-ACA-015 | An academic record cannot be deleted while a membership or verification case references it. Deleting a user anonymises the record's personal identifiers but keeps the academic fact for aggregate reporting. |
| BR-ACA-016 | A member may hold multiple academic records (e.g. bachelor + master). Exactly one may be flagged `is_primary` per user; changing the primary record republishes directory facets. |
| BR-ACA-017 | Graduation year and department reported in analytics are derived from `academic_records` (actual) not `academic_cohorts` (planned). |
| BR-ACA-018 | Seed data creates Primeasia University, its faculty/faculties, CSE and CSIT departments, their programmes and known cohorts. Seeds are idempotent by natural key (`universities.name`, `departments.short_name` within faculty). |

---

## 4. State machines

### 4.1 Academic record verification (`academic_records.verification_status`)

```mermaid
stateDiagram-v2
    [*] --> unverified: record created
    unverified --> pending: evidence submitted
    pending --> verified: academic authority approves
    pending --> rejected: academic authority rejects
    rejected --> pending: correction + resubmission
    verified --> disputed: discrepancy reported
    disputed --> verified: discrepancy dismissed
    disputed --> unverified: record invalidated
    verified --> unverified: authorised correction of identity
```

| # | From → To | Actor | Permission | Event | Audit |
| --- | --- | --- | --- | --- | --- |
| A1 | ∅ → `unverified` | Academic administrator, membership officer during verification | `academic.record.manage` (scoped) | `AcademicRecordCreated` | required |
| A2 | `unverified` → `pending` | Member (attaches evidence) or officer | ownership / `academic.record.manage` | `AcademicEvidenceSubmitted` | required for officer |
| A3 | `pending` → `verified` | Academic authority | `academic.record.verify` | `AcademicRecordVerified` | required |
| A4 | `pending` → `rejected` | Academic authority | `academic.record.verify` | `AcademicRecordRejected` | required, reason mandatory |
| A5 | `rejected` → `pending` | Member/officer with new evidence | ownership / scoped manage | `AcademicEvidenceSubmitted` | required |
| A6 | `verified` → `disputed` | Any authorised officer, or system duplicate detection | `academic.record.dispute` | `AcademicRecordDisputed` | required |
| A7 | `disputed` → `verified` | Academic authority | `academic.record.verify` | `AcademicRecordReinstated` | required |
| A8 | `disputed` → `unverified` | Academic authority | `academic.record.invalidate` | `AcademicRecordInvalidated` | required, reason mandatory |
| A9 | `verified` → `unverified` | Global academic administrator only | `academic.record.invalidate` | `AcademicRecordInvalidated` | required |

Guard: A3/A9 must not leave a verified membership without any verified primary
record; membership is notified and reviews the case.

---

## 5. Domain events

### Emitted

| Event | Consumers |
| --- | --- |
| `AcademicRecordCreated` | membership (link record to verification case), analytics |
| `AcademicEvidenceSubmitted` | membership verification queue |
| `AcademicRecordVerified` | membership (eligibility), directory (facets) |
| `AcademicRecordRejected` | membership, notifications |
| `AcademicRecordDisputed` / `AcademicRecordInvalidated` | membership (re-open review), directory (hide facets), notifications |
| `DepartmentCreated` / `DegreeProgrammeCreated` / `AcademicCohortCreated` | CMS (public programme pages), analytics, notifications (admin digest) |
| `AcademicRecordCorrected` | audit, directory reindex |

### Consumed

| Event | Source | Reaction |
| --- | --- | --- |
| `AlumniVerified` | membership | Mark linked academic record `verified` if verification used the same evidence; never overwrite a human decision with an automatic one. |
| `MembershipSuspended` | membership | No academic change; directory facets for the member are hidden by membership state. |
| `UserRegistered` | identity | Does not create an academic record; the member must submit academic information. |

---

## 6. Data ownership

| Data | Member | Department coordinator (scoped) | Membership officer | Academic authority | Auditor |
| --- | --- | --- | --- | --- | --- |
| University/faculty | R | R | R | R | R |
| Department/programme/cohort definitions | R | R | R | RW (global) | R |
| Own academic record | R + request correction | RW in own department | R | RW | R |
| Other members' academic records | — | RW in own department | R (verification need) | RW | R |
| Academic documents | Upload own (evidence) | R in own department | R (case evidence) | R | R metadata only |
| Verification sources | — | R | R | RW | R |

Baseline rules applied: (1) academic records only by authorised academic or
membership administrators; (3) verification decisions only by the authorised
membership authority — academic verification here is a *data-quality* decision
and does not itself grant membership; (5) audit records tamper-resistant;
(7) lifecycle and ownership explicit per entity.

Academic documents and public profile fields live in separate access boundaries
(identity-level requirement): no directory or public endpoint can read
`academic_documents` or `media_assets` with `visibility = confidential`.

---

## 7. Edge cases and failure handling

| Case | Handling |
| --- | --- |
| Department renamed (e.g. "CSE" → "Computer Science & Engineering") | Update `departments.name`; keep `short_name`/`slug` stable or add a redirect alias; records untouched. Historical reports keep the current name plus the audit trail of the rename. |
| Department merged/split | Deactivate old row (`is_active = false`), create new rows, and re-point records only through an audited migration command; never delete the old row. |
| Two programmes share an abbreviation | Uniqueness is per department, not global. UI must always show `department.short_name` + programme. |
| Cohort created with graduation year before admission year | Rejected by `academic_cohorts_graduation_after_admission_check`. |
| Record points to a cohort of another department | Service rejects with `ACADEMIC_COHORT_MISMATCH`; API resolves department/programme from the cohort to avoid client drift. |
| Duplicate student identifier across departments | Allowed by design; duplicate *within* a department raises `duplicate_candidates`. |
| Student identifier unknown (older graduates) | `student_identifier` is nullable; verification can proceed on documents alone. |
| Transcript uploaded twice | Checksum match returns the existing `media_assets` row and links it; duplicate `academic_documents` rows are avoided by `(academic_record_id, media_asset_id)` uniqueness. |
| Member changes department claim after verification | Requires a new verification case; the old academic record is marked `disputed`, and membership re-evaluates. |
| University requests data removal | Records are anonymised (`user_id` retained for referential integrity, personal fields nulled) rather than deleted, preserving financial and governance history. |
| New department added before any programme exists | Allowed; department is inactive for membership selection until at least one active programme and cohort exist. |

---

## 8. Requirement traceability

| Requirement | Where satisfied |
| --- | --- |
| PA-03 university/faculty/department hierarchy | §2, BR-ACA-001..002 |
| PA-03 department as entity, future departments | BR-ACA-001, §2.1, seed rule BR-ACA-018 |
| PA-03 degree programme / academic session / cohort / batch | BR-ACA-003..006, §2.2 |
| PA-03 graduation year distinct from batch | §2.2, BR-ACA-004/005/008 |
| PA-03 academic record + student identifier | BR-ACA-006..008 |
| PA-03 verification source | BR-ACA-011, `academic_record_sources` |
| PA-04 evidence linkage | `academic_documents`, A2 |
| PA-05 eligibility input | BR-ACA-008, `AcademicRecordVerified` |
| PA-23 department/graduation-year reporting | BR-ACA-017 |
| NFR-14 privacy | BR-ACA-013/014, §6 |
