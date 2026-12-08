# PAAN — Deployment Runbook

**Purpose:** the exact steps an operator performs to release PAAN, roll it back, and recover
from a failed release. Design rationale: [`../02-architecture/deployment-architecture.md`](../02-architecture/deployment-architecture.md).

**Audience:** anyone on the operations rotation. Every step is written so a second operator can
execute it without asking the author.

**Framework basis:** `docs/deployment.md`, `docs/migrations.md`, `docs/queues.md`,
`docs/scheduling.md`, `docs/console.md` of `go.laravel.com` v0.2.0.

---

## 1. Preconditions

| Requirement | Check |
| --- | --- |
| Artifact built by CI and signed | Release record lists commit SHA, build number, checksum |
| Database backup completed within the last hour | `backup:verify` output attached to the release record |
| Migrations reviewed against the "can the old binary still serve?" test | Reviewer sign-off on the migration diff |
| Staging deployed with the same artifact and smoke-tested | Staging run ID recorded |
| On-call operator available for 60 minutes after deploy | Named in the release record |
| Change window agreed (only if a blocking migration or maintenance is required) | User notice sent ≥ 24 h ahead |

If any row is missing, the release stops. There is no "deploy anyway" path outside an incident
declared by the incident commander.

### 1.1 Commands used in this runbook

Framework commands exist in `go.laravel.com` v0.2.0 (`migrate`, `migrate:status`, `db:seed`,
`queue:restart`, `queue:failed`, `queue:retry`, `queue:clear`, `schedule:run`,
`schedule:interrupt`, `key:generate`). The following are **PAAN console commands that must be
implemented in `commands/`**; if one is missing, this runbook cannot be executed and that is a
release-blocking defect, not a documentation problem.

| Command | Purpose | Owner |
| --- | --- | --- |
| `backup:verify` | Verify the newest backup is recent and readable | Operations |
| `outbox:status` | Oldest pending age, dead-letter count | Platform |
| `outbox:relay` | Deliver pending events (scheduled) | Platform |
| `outbox:replay` | Re-dispatch events for a window | Platform |
| `audit:verify-chain` | Verify hash-chain integrity | Audit |
| `paan:bootstrap-owner` | Create the first platform owner safely | Identity |
| `reconciliations:run` | Match provider settlements | Finance |

## 2. Artifact layout on the server

```
/srv/paan/
├── app                 # binary: code, migrations, seeders, embedded views
├── public/             # built assets (immutable, hashed filenames)
├── bootstrap/ssr/      # SSR bundle when INERTIA_SSR=true
├── storage/            # writable: logs only; uploads live in object storage
├── releases/<sha>/     # previous artifacts, kept for rollback (last 3)
└── .env                # not in the artifact; injected by the process manager
```

The release symlink (`current` → `releases/<sha>`) is swapped only after the migration step. A
release that has not passed post-deploy checks is never promoted.

## 3. Standard release procedure

### 3.1 Pre-flight (5 min)

```shell
# 1. Confirm the artifact identity
sha256sum releases/<sha>/app
# must match the checksum in the release record

# 2. Confirm the backup is current
./app backup:verify --max-age=60m     # PAAN command; exits non-zero if the newest backup is older

# 3. Record the starting state
./app migrate:status
./app queue:failed                    # framework command: expect an empty or understood list
curl -fsS https://<host>/up
```

Record the output in the release record. If `/up` is already failing, stop — you are debugging,
not deploying.

### 3.2 Migrate (single runner only)

```shell
cd /srv/paan/releases/<sha>
./app migrate --force
./app migrate:status
```

Rules:

- Run from **one** host. Laravel takes a database lock, so a second concurrent runner cannot
  double-apply, but a second runner adds no value and confuses the log.
- `--force` is required because `APP_ENV=production` (framework `migrations.md`).
- A migration failure leaves the previous binary serving traffic. Do **not** swap the symlink;
  go to §6 (rollback).
- Long `ALTER TABLE` / `CREATE INDEX CONCURRENTLY` work: expect the step to take minutes. Run it
  outside the traffic swap window and watch `pg_stat_activity` for lock waits.

### 3.3 Restart workers

```shell
./app queue:restart
```

Running workers finish their current job and exit; the supervisor starts them on the new binary.
Confirm the worker log shows the new commit before continuing.

### 3.4 Swap application instances (one at a time)

For each instance:

1. Start the new binary (new port or new container).
2. Wait for `/up` to return `200` (poll for up to 60 s).
3. Remove the old instance from the load balancer.
4. Send `SIGTERM`; the process drains for `SERVER_SHUTDOWN_TIMEOUT` (default 20 s, set below the
   orchestrator's kill timeout).
5. Confirm the process exited with status 0.

Repeat for every instance. Never restart them simultaneously; the platform must keep serving.

### 3.5 Scheduler

```shell
./app schedule:interrupt
```

Stops any in-flight `schedule:run` from repeating tasks, so the next minute's run uses the new
binary (framework `scheduling.md`). If sub-minute tasks are configured, this step is mandatory.

### 3.6 Post-deploy verification (10 min)

| Check | Command / action | Pass condition |
| --- | --- | --- |
| Liveness | `curl -fsS https://<host>/up` | `200` |
| Public page renders | `curl -fsS https://<host>/ \| grep -c '<title>'` | ≥ 1, content present without JS |
| Auth smoke | Log in as a staging test member | Portal loads; `X-Request-Id` present |
| Write smoke | Submit a profile edit on the smoke account | `200`, audit row created |
| Migration state | `./app migrate:status` | All applied, none pending |
| Queue draining | Queue depth metric | Decreasing to baseline within 5 min |
| Outbox draining | `outbox:status` (oldest pending age) | Age < 60 s |
| Error rate | Dashboard | ≤ baseline for 10 min |
| Traces | OTLP collector | Spans arriving with the new version tag |
| Worker version | Worker log first line | New commit SHA |

Any failure → §6 rollback. Do not "watch it for a while and hope".

### 3.7 Close the release

Record in the release record: artifact identity, migration list applied, deploy start/end times,
post-deploy check results, operator name, and any incident reference. Promote `current` to the
new release and keep the previous two artifacts for rollback.

## 4. First deployment (empty environment)

1. Provision PostgreSQL (with PITR), Redis-compatible cache/queue, object storage bucket
   (private), and the OTLP collector.
2. Create the database, role, and extensions (`pgcrypto` where used).
3. Populate secrets (§7) — `APP_KEY` generated per environment with
   `./app key:generate --show`.
4. Deploy the artifact, then:
   ```shell
   ./app migrate --force
   ./app db:seed roles --force
   ./app db:seed permissions --force
   ./app db:seed chart-of-accounts --force
   ./app db:seed academic-registry --force
   ```
   `db:seed <name>` runs one seeder by its `Name`; `--force` skips the production confirmation
   prompt (framework `seeding.md`). Reference data that the application needs before it can serve
   a request (roles, permissions, the chart of accounts) is safer written in a migration, per the
   framework's own guidance — choose one mechanism per dataset and do not duplicate it in both.
5. Create the first `platform_owner` account through the bootstrap command
   (`./app paan:bootstrap-owner`, a PAAN command) — never by inserting a row by hand.
6. Verify: `/up`, login as the owner, create a department, invite a membership officer.
7. Schedule the operational jobs (§5) and confirm the first successful run of each.

Seeding is idempotent; re-running a seeder must not duplicate roles, permissions, accounts, or
departments. A seeder that is not idempotent is a defect.

## 5. Recurring operational schedule (must exist after first deploy)

| Task | Frequency | Why it must be scheduled |
| --- | --- | --- |
| `outbox:relay` | every 10 s (or queue-driven) | Deliver domain events; without it, no notifications, projections, or receipts |
| `queue:work` supervisor | always running | Jobs, notifications, exports |
| `schedule:run` | every minute (one cron entry) | Entry point for everything below |
| `donations:expire-intents` | every 5 min | Abandoned payment intents must expire, not linger |
| `memberships:lapse` | daily | Term expiry drives access and reporting |
| `events:close-registration` | every 5 min | Registration windows close on time |
| `events:promote-waitlist` | on cancellation + every 5 min safety run | Ordered promotion |
| `content:publish-scheduled` | every minute | Scheduled publishing promised to editors |
| `notifications:retry-failed` | every 15 min | Transient delivery failures |
| `careers:purge-expired-applications` | daily | Retention obligation (PA-10-006) |
| `messaging:apply-retention` | daily | Retention policy (PA-09-005) |
| `elections:open` / `elections:close` | every minute | Election windows must not depend on a human |
| `backup:base` + WAL archiving | continuous / daily | RPO ≤ 15 min |
| `backup:verify` | daily | A backup nobody verified is not a backup |
| `audit:verify-chain` | daily | Tamper evidence must be checked, not assumed |
| `reports:precompute` (if used) | nightly | Dashboard latency (NFR-02) |

Add the same list to the runbook checklist whenever a new scheduled task is introduced; an
unscheduled task is invisible until someone notices the missing data.

## 6. Rollback

### 6.1 Decide

| Symptom | Action |
| --- | --- |
| New release errors, schema change is backward compatible | **Rollback artifact** (§6.2) |
| New release misbehaves and the schema change is incompatible | **Roll forward** with a hotfix; if impossible, **restore snapshot** (§6.3) as an incident decision |
| Bad data written by the release | **Correct at the application level** — ledger reversal, state correction, re-run of an idempotent job. Never `UPDATE` financial or audit rows |
| Workers running old code | `queue:restart`, verify worker commit |

### 6.2 Rollback artifact (preferred)

```shell
# 1. Point the release symlink back
ln -sfn /srv/paan/releases/<previous-sha> /srv/paan/current

# 2. Restart workers on the previous binary
./app queue:restart

# 3. Drain instances one at a time, same procedure as §3.4

# 4. Verify
curl -fsS https://<host>/up
./app migrate:status        # migrations stay applied; the old binary must tolerate them
```

The old binary stays compatible because of the expand/contract rule
([deployment-architecture.md](../02-architecture/deployment-architecture.md) §6.1): release N's
schema is always readable by release N-1. If that is not true, this rollback is not available —
which is why the rule exists.

### 6.3 Restore snapshot (last resort)

Only the incident commander may authorise. Data written after the snapshot is lost; the amount is
stated in the incident record before the restore starts.

1. Follow [`backup-recovery.md`](backup-recovery.md) §5 (point-in-time restore).
2. Re-point the application at the restored database.
3. Rebuild projections and replay the outbox (`outbox:replay --since=<timestamp>`), because
   side effects after the restore point were lost.
4. Reconcile with payment providers for the gap window — donations may exist provider-side that
   PAAN does not have.

### 6.4 Rehearsal

Rollback is rehearsed in staging at least once per release train, using the same artifact
pipeline. The rehearsal result (date, operator, duration, surprises) is recorded. Acceptance
criterion E-08/E-09 requires a second operator to execute it from this document alone.

## 7. Secrets and configuration changes

1. Update the value in the secret manager first, then in the running environment.
2. For a rotation with overlap (payment webhook secret, DB password), deploy the accepting change
   before removing the old value.
3. `APP_KEY` rotation invalidates sessions and encrypted values: treat it as a planned event with
   a user-visible logout, not a routine task.
4. After any configuration change, verify `/up`, one authenticated request, and the affected
   integration (send a test webhook / test mail from staging first).
5. Record the change (what changed, why, who) in the operations log. Secrets are never written
   into that log.

## 8. Maintenance windows

Use only for genuinely blocking changes (long table rewrites, major version upgrade of
PostgreSQL, provider migration).

1. Announce ≥ 24 h ahead with the expected duration.
2. Enable a maintenance page at the edge (static response), not an application flag, so it works
   even when the app is down.
3. Stop workers and scheduler first: `./app queue:restart` does not stop a supervisor; stop the
   supervisor, then the scheduler cron.
4. Perform the change. Verify with `migrate:status`, a read query, and a write transaction.
5. Start scheduler, then workers, then app instances.
6. Run the §3.6 verification table.
7. Announce completion; record the actual duration.

## 9. Troubleshooting quick reference

| Symptom | Likely cause | First action |
| --- | --- | --- |
| `/up` fails on one instance | Process crashed at start | Read the startup log; check `APP_KEY`, DB URL, port binding |
| All instances fail after deploy | Bad config or incompatible migration | Roll back the artifact immediately |
| `migrate --force` hangs | Lock wait on a table | `pg_stat_activity`; identify blocking query; stop the migration, do not kill the DB |
| Queue depth climbing | Worker crash loop or a slow job | Check `failed_jobs`, worker log, job timeout; scale workers |
| Outbox age climbing | Relay not scheduled or failing | Run `outbox:relay` manually, read the failure, fix, replay |
| 502 from LB | No instance ready | Check health path, process state, port |
| Emails not sending | Provider credentials or suppression | Check `notification_deliveries` terminal states |
| Webhooks not arriving | Provider config or WAF blocking | Check provider dashboard, WAF logs, `webhook_events` |
| Slow queries | Missing index or bloat | `pg_stat_statements`; see monitoring §5 |

## 10. Release record template

```
Release:        <semver / build>
Commit:         <sha>
Artifact:       sha256:<checksum>
Migrations:     <n> applied — <list or "none">
Deploy window:  <start> → <end> (<timezone>)
Operator:       <name>
Backup ref:     <backup id, timestamp>
Staging run:    <run id>
Post-deploy:    /up ok · auth ok · write ok · queue ok · outbox ok · errors baseline
Rollback used:  no | yes — reason, duration, data impact
Incident:       <id or none>
Notes:          <anything the next operator must know>
```

Store one record per release; it is the evidence for PA-26-004 and acceptance criteria E-08.
