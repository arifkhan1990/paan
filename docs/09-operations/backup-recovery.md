# PAAN — Backup and Recovery Runbook

**Purpose:** how PAAN's data is protected, how to restore it, and how the team proves the restore
works. Targets: **RPO ≤ 15 minutes**, **RTO ≤ 4 hours** (NFR-08, NFR-09, PA-26-003).

**Design context:** MySQL/Postgres backups, object storage, and the outbox replay model are
described in [`../02-architecture/deployment-architecture.md`](../02-architecture/deployment-architecture.md)
§2 and [`../02-architecture/domain-architecture.md`](../02-architecture/domain-architecture.md) §6.

---

## 1. What is backed up, and why

| Data | Mechanism | Frequency | RPO contribution | Restore path |
| --- | --- | --- | --- | --- |
| PostgreSQL — all business data | Continuous WAL archiving + daily base backup (PITR) | WAL continuous, base daily | ≤ 15 min | §5.1, §5.2 |
| PostgreSQL — logical safety net | Nightly `pg_dump` (custom format), encrypted | Daily | 24 h (secondary) | §5.5 |
| Object storage — private documents, receipts, media | Bucket versioning + cross-region replication (or provider backup) | Continuous | ≈ 0 (versioned) | §5.4 |
| Application configuration | Secret manager version history + infrastructure-as-code repo | On change | n/a | §5.6 |
| Audit chain verification baseline | Daily `audit:verify-chain` result stored with backup metadata | Daily | n/a | §6 |
| Deployment artifacts | Release directory retention (last 3) + CI artifact store | Per release | n/a | [`deployment.md`](deployment.md) §6 |

**Not backed up, deliberately:**

| Data | Why | Consequence of loss |
| --- | --- | --- |
| Cache | Derived; rebuilt on demand | Slower first requests |
| Queue | Transient transport; `outbox_events` is the durable record | Jobs re-dispatched by the outbox relay / retry sweep |
| Sessions | Derived; users log in again | One re-login |
| Search projections | Rebuilt from source tables | Rebuild job |
| Generated report files | Reproducible from data (`report_exports` row is re-runnable) | Re-export |

The correctness argument: **anything that must not be lost is written to PostgreSQL inside a
transaction before any queue or cache is involved.** That is what makes "queue is not backed up"
safe rather than reckless.

## 2. Backup architecture

```mermaid
flowchart LR
  subgraph prod["Production"]
    PG[("PostgreSQL<br/>primary")]
    OBJ[("Object storage<br/>versioned")]
  end

  subgraph bkp["Backup plane (separate account / credentials)"]
    WAL[("WAL archive<br/>object storage")]
    BASE[("Daily base backups<br/>encrypted")]
    DUMP[("Nightly logical dumps<br/>encrypted")]
    META[("Backup catalog<br/>+ verification results")]
  end

  subgraph dr["Recovery target"]
    RST[("Restored instance<br/>(staging / DR)")]
  end

  PG -- "continuous WAL" --> WAL
  PG -- "daily base" --> BASE
  PG -- "nightly dump" --> DUMP
  OBJ -- "versioning + replication" --> BASE
  WAL --> META
  BASE --> META
  DUMP --> META
  WAL --> RST
  BASE --> RST
  DUMP --> RST
  OBJ --> RST
```

Rules:

1. **Separate failure domain.** Backup storage lives in a different account/project and a
   different region than production. A compromised production credential must not be able to
   delete backups (immutable/object-lock retention on the backup bucket).
2. **Encrypted at rest and in transit**, with keys held outside the backup bucket.
3. **Backups are code-adjacent, not manual.** The base backup and dump jobs are scheduled
   commands in `commands/schedule.go`; the WAL archive is a database-server setting.
4. **A backup is not "done" until verified** (§3). The catalog records size, checksum, start/end
   time, and the verification outcome.
5. **Retention:** daily base backups 35 days; weekly 12 months; nightly dumps 14 days; WAL 35
   days (must cover the oldest base backup you intend to restore from). Retention is configurable
   but never shorter than the audit retention requirement (PA-24-005) for financial data.

## 3. Verification (the part that is usually skipped)

| Check | Frequency | Mechanism | Failure action |
| --- | --- | --- | --- |
| Backup completed and catalogued | Every run | Job exit status + catalog row | AL-14 |
| Backup readable (checksum, header) | Every run | `backup:verify --latest` | Re-run; escalate if repeated |
| **Restore into a scratch instance** | Weekly (automated) | Restore latest base + WAL to a disposable instance; run `migrate:status`, row counts on key tables, ledger trial balance | SEV-2; investigate before next backup cycle |
| **Full recovery drill** | Quarterly | Restore, run smoke suite, measure RPO/RTO, record signed evidence | SEV-2; acceptance E-06 not satisfied |
| Object restore | Quarterly | Restore a deleted object version | Fix IAM/versioning |
| Restore from the *nightly dump* | Monthly | Prove the secondary path works | Fix the dump pipeline |

Weekly automated restore is not optional: an unrestorable backup is indistinguishable from no
backup, and the only way to know is to restore.

## 4. What a restore must reconcile

Restoring bytes is half the job. After any restore, confirm:

1. `./app migrate:status` — schema matches the application release being run.
2. Key row counts: `users`, `memberships`, `donations`, `journal_entries`, `journal_entry_lines`,
   `audit_logs`, `outbox_events` — within the expected range for the restore point.
3. **Ledger balance:** Σ debits = Σ credits for every open period.
4. **Audit chain:** `audit:verify-chain` passes up to the restore point.
5. **Outbox:** events after the restore point are missing; the relay replays what exists and the
   reconciliation in §5.7 fills the gap with providers.
6. Application smoke: log in, load the directory, load one profile, confirm `/up`.

## 5. Restore procedures

> PAAN-specific commands (`backup:*`, `outbox:replay`, `audit:verify-chain`,
> `reconciliations:run`) are console commands that must exist in `commands/`. They are not
> framework features; if a command is missing, this runbook cannot be executed and that is a
> release-blocking defect.

### 5.1 Point-in-time restore (PITR) — the normal recovery path

Use when data was corrupted or deleted and you know a safe timestamp.

1. **Declare the incident** ([`incident-response.md`](incident-response.md)) and get commander
   approval for the target timestamp and the accepted data-loss window.
2. Put the application in maintenance mode at the edge (static page) so no writes occur.
3. Provision a new PostgreSQL instance (same major version) from the latest base backup:
   ```shell
   # provider-native example; exact flags depend on the backup tool in use
   pgbackrest --stanza=paan --type=time \
     --target="<timestamp UTC>" --target-action=promote restore
   ```
4. Start the instance and let WAL recovery run to the target time.
5. Verify §4 checks against the restored instance **before** pointing traffic at it.
6. Switch the application's `DATABASE_URL` (or promote the instance, provider-dependent), restart
   app instances, exit maintenance mode.
7. Reconcile the gap window with payment providers (§5.7).
8. Record: target timestamp, actual recovered time, measured RPO (`target − last WAL`), measured
   RTO (incident start → service restored), and the reconciliation result.

### 5.2 Restore to a scratch instance (drill)

Same as §5.1 but never promoted: use a disposable instance, a separate database name, and no
traffic. Always destroy the instance after the drill; a restored copy of production data is
production data and must not linger unencrypted.

### 5.3 Restore after total loss (disaster)

1. Provision PostgreSQL, Redis-compatible cache, object storage, and the application hosts.
2. Restore the database (§5.1) to the latest available point.
3. Restore object storage from versioning/replication.
4. Redeploy the recorded release artifact ([`deployment.md`](deployment.md) §4).
5. Restore configuration/secrets from the secret manager (never from a file in git).
6. Run the §4 reconciliation and a full smoke test.
7. Reconcile all providers for the outage window; replay the outbox; rebuild projections.
8. Record the drill-grade evidence; RTO ≤ 4 h is measured from declaration, not from the first
   successful command.

### 5.4 Single object restore

Object storage versioning makes this a metadata operation: restore the specific version to the
current bucket, verify by opening the document as an authorised user, and confirm the audit log
records the access. Do not "restore the whole bucket" for one file.

### 5.5 Logical dump restore (secondary path)

Used for a single table, for a cross-version migration, or when PITR is unavailable.

```shell
pg_restore --clean --if-exists --no-owner --dbname="$DATABASE_URL" paan-<date>.dump
```

Restoring a partial table is a data-merging problem, not a restore: after it, run the §4 checks
plus a targeted reconciliation of the affected domain (e.g. membership counts vs. history rows).

### 5.6 Configuration and secrets

Configuration is in the secret manager (versioned) and the infrastructure-as-code repo; both must
be recoverable without the production hosts. `APP_KEY` restoration is critical: without it,
encrypted columns and session payloads are unreadable. The `APP_KEY` is stored in the secret
manager with the same retention as the database backups.

### 5.7 Reconciling the gap window

After any restore, provider-side money may exist that PAAN does not have:

1. Export provider settlements for `[restore_point − 1 h, now]`.
2. Run reconciliation: unmatched provider transactions are listed, not silently booked.
3. For each unmatched donation: create it through the authorised manual path with the provider
   reference as evidence (PA-15-001) — never by inserting rows.
4. Re-issue receipts that were lost; confirm no duplicate receipt numbers.
5. Check events and memberships for actions taken in the gap (registrations, suspensions) and
   re-apply them from the audit/outbox evidence where possible; otherwise record them as
   "lost in recovery" in the incident report.

## 6. Integrity evidence

| Evidence | Where | Why |
| --- | --- | --- |
| Backup catalog | Backup metadata store | Proves what existed and when |
| Verification results | Catalog + monitoring | Proves restorability |
| Weekly automated restore log | CI/ops job output | Continuous proof |
| Quarterly drill report | Operations records, signed | Acceptance E-06 |
| Audit chain baseline | Stored with each backup | Detects tampering that predates the backup |
| Restore reconciliation | Incident record | Proves the business state is correct, not just the bytes |

## 7. Roles

| Role | Responsibility |
| --- | --- |
| Backup job owner (operations) | Schedule, monitor, verify, escalate failures |
| Restore operator | Executes §5; must be a different person from the one who requested a destructive restore where possible |
| Incident commander | Authorises target timestamp and data-loss window |
| Finance reviewer | Confirms the post-restore ledger reconciliation |
| Association representative | Informed of any member-visible data loss |

## 8. Failure modes and what to do

| Failure | Detection | Response |
| --- | --- | --- |
| WAL archive gap | `archive_command` failures, AL-14 | Fix archiving now; a gap shortens the achievable RPO — record it |
| Base backup failed | Job error | Re-run; if storage is the cause, escalate; do not rely on WAL alone |
| Backup bucket inaccessible | Restore drill fails | Restore credentials from secret manager; check object-lock policy |
| Restored DB fails migrations | `migrate:status` mismatch | Deploy the binary matching the backup's schema version first, then migrate |
| Restore takes longer than RTO | Drill measurement | Pre-warm the instance, parallelise download, document the real RTO and improve |
| Data loss exceeds RPO | Measured recovery point | Incident record; member/provider reconciliation; disclose per policy |
| Backup contains production data in staging | Access review | Delete, re-anonymise, record the privacy incident |

## 9. Drill script (quarterly, ~2 hours)

1. Announce the drill; it touches production only by *reading* backups.
2. Record `T0`.
3. Provision a scratch instance from the latest base backup; restore to `T0 − 10 min`.
4. Record `T1` (database available).
5. Deploy the current release artifact against it; record `T2` (application healthy).
6. Run §4 checks and the smoke suite; record results.
7. Measure RPO = `T0 − recovered_timestamp`; RTO = `T2 − T0`.
8. Destroy the instance; confirm deletion.
9. Write the drill report: dates, durations, RPO/RTO, surprises, actions with owners and due
   dates. Attachment goes to the release record (E-06/E-15).
