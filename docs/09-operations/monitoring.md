# PAAN — Monitoring and Observability Runbook

**Purpose:** what PAAN emits, what the team watches, the thresholds that page a human, and what
to do when an alert fires. Targets: NFR-01 (99.9%), NFR-02 (p95 ≤ 500 ms), NFR-10
(logs, metrics, traces), PA-26-001.

**Framework basis:** `docs/logging.md`, `docs/tracing.md`, `docs/errors.md`,
`docs/queues.md` ("failed jobs"), `docs/deployment.md` ("health check") of
`go.laravel.com` v0.2.0.

---

## 1. Signals in one table

| Signal | Source | Retention | Used for |
| --- | --- | --- | --- |
| Structured logs (JSON to stderr) | `slog` via framework logger; `LOG_FORMAT=json`, `LOG_CHANNEL=stderr` | 30 days hot, 90 days cold | Debugging, audit-adjacent forensics |
| Traces (OTLP) | Framework auto-instrumentation + PAAN spans on critical flows | 14 days | Latency attribution, cross-service debugging |
| Metrics | HTTP middleware counters/histograms, queue, outbox, DB, business counters | 13 months (rolled up) | Alerting, capacity, reporting on operations |
| Audit log (`audit_logs` table) | `audit.Record` inside transactions | Per retention policy (PA-24-005) | Compliance, incident reconstruction |
| Domain event log (`outbox_events`) | Outbox writer | 90 days after `dispatched` | Replay, "did the event fire?" |
| Delivery log (`notification_deliveries`) | Notification sender | 90 days | "Did the member get the email?" |
| Webhook log (`webhook_events`) | Webhook intake | 90 days | Provider disputes, replay proof |
| Failed jobs (`failed_jobs`) | Framework queue | Until resolved | Job failure triage |

Logs, metrics, and traces share `request_id`; logs and traces additionally share `trace_id` and
`span_id` when tracing is active (framework `logging.md`). This is what makes "customer reports
error X at time T" answerable.

## 2. Logs

### 2.1 Configuration

```ini
LOG_CHANNEL=stderr
LOG_FORMAT=json
LOG_LEVEL=info
LOG_LEVEL=info,app/outbox=debug        # per-package override when diagnosing
```

- Containers write to stderr; the platform ships lines to the log store. No local files in
  production (the `daily` channel is a development convenience).
- Every line written with a request, command, job, task, or workflow context carries the
  corresponding tag automatically: `request_id`, `command`, `job`/`job_id`, `task`, `workflow`,
  plus `trace_id`/`span_id`.
- `5xx` responses are logged once by the error handler with `method`, `path`, `location`,
  `type`, and `request_id`; panics include `stack` (framework `logging.md`).

### 2.2 What PAAN logs (and never logs)

| Event | Level | Required fields |
| --- | --- | --- |
| Request completed (framework) | info | `method`, `path`, `status`, `duration`, `request_id` |
| Authentication failure / lockout | warning | `user_ref` (opaque), `ip`, `reason` |
| Authorization refusal by a privileged actor | warning | `actor`, `permission`, `resource_type`, `resource_id`, `request_id` |
| Payment webhook received | info | `provider`, `provider_event_id`, `kind`, `outcome` |
| Payment signature rejected | warning | `provider`, `ip`, `reason` |
| Ledger posting | info | `entry_id`, `source_type`, `source_id`, `amount_base` |
| Outbox relay failure | error | `event_id`, `event_name`, `attempt`, `error` |
| Job permanently failed | error | `job`, `job_id`, `queue`, `error` |
| Integration timeout | warning | `provider`, `operation`, `timeout`, `attempt` |
| Backup started/completed/failed | info/error | `backup_id`, `size`, `duration`, `destination` |
| Restore drill result | info | `backup_id`, `rpo_seconds`, `rto_seconds` |

Never logged: passwords, password hashes, session IDs, CSRF tokens, API tokens, MFA secrets,
full card data, verification document contents, private profile fields beyond an opaque ID,
`Authorization` headers, provider secret keys. Redaction is applied at the logging boundary, not
trusted to every call site; a test scans log output for token-shaped strings on auth and payment
paths (FR-X-014).

### 2.3 Log queries the team uses

| Question | Query |
| --- | --- |
| What happened in this request? | `request_id:"<id>"` |
| Which requests are slow? | `duration > 2s and path:/api/v1/*` |
| Any auth abuse? | `level:warning and (reason:lockout or reason:"invalid_credentials")` |
| Are webhooks being rejected? | `message:"signature" and level:warning` |
| Is the outbox stuck? | `message:"outbox" and level:error` |
| Did the member get the mail? | `job:"SendNotification" and recipient_ref:"<member>"` |

## 3. Metrics

### 3.1 HTTP

| Metric | Type | Labels | Notes |
| --- | --- | --- | --- |
| `http_requests_total` | counter | `route`, `method`, `status_class` | Route label is the route pattern, never the raw path (cardinality) |
| `http_request_duration_seconds` | histogram | `route`, `method` | Buckets 50/100/200/300/500/1000/2000/5000 ms |
| `http_in_flight` | gauge | — | Saturation signal |
| `http_panics_total` | counter | `route` | Any increase is a bug |
| `http_5xx_total` | counter | `route` | Primary symptom metric |
| `http_429_total` | counter | `route`, `limiter` | Rate-limit pressure |

### 3.2 Database and data

| Metric | Type | Alert basis |
| --- | --- | --- |
| `db_query_duration_seconds` | histogram | p95 regression |
| `db_pool_in_use` / `db_pool_waiting` | gauge | Saturation |
| `db_connections` | gauge | Near max |
| `db_deadlocks_total` | counter | Any sustained increase |
| `replication_lag_seconds` | gauge | Read-replica staleness |
| `table_bloat_ratio` | gauge (daily job) | Vacuum planning |
| `slow_queries_total` | counter | > 1 s statements |

### 3.3 Queue, scheduler, outbox

| Metric | Type | Alert basis |
| --- | --- | --- |
| `queue_depth{queue}` | gauge | `high` > 100, `default` > 500, `low` > 2,000 |
| `queue_oldest_job_age_seconds{queue}` | gauge | `high` > 60 s |
| `jobs_processed_total{queue,outcome}` | counter | Failure-ratio alert |
| `jobs_failed_total{queue}` | counter | Any permanent failure in `high` |
| `job_duration_seconds{job}` | histogram | Slow-job detection |
| `failed_jobs_size` | gauge | > 0 sustained |
| `schedule_last_success_timestamp{task}` | gauge | Missing run detection |
| `schedule_duration_seconds{task}` | histogram | Task hanging |
| `outbox_pending` / `outbox_oldest_age_seconds` | gauge | Age > 60 s |
| `outbox_dead_total` | counter | > 0 |
| `outbox_relay_lag_seconds` | gauge | > 120 s |
| `webhook_rejected_total{provider}` | counter | Any |
| `idempotent_replay_total` | counter | Visibility into duplicate deliveries (not an error) |

### 3.4 Business counters (dashboards, not paging)

`members_verified_total`, `membership_suspended_total`, `donations_confirmed_total{currency}`,
`donation_amount_base_total`, `event_registrations_total{event,state}`,
`event_checkins_total`, `ballots_submitted_total{election}`, `subscription_active_total`,
`audit_entries_total`, `report_exports_total`.

These exist so the association can answer product questions from real data (PA-23) without
exporting personal records. They must agree with the ledger and membership tables; a mismatch is
a defect in the counter, not a data problem to hide.

### 3.5 Runtime

`process_resident_memory_bytes`, `process_cpu_seconds_total`, `go_goroutines`,
`go_gc_duration_seconds`, `process_open_fds`, `server_active_connections`.
Goroutine growth that never falls is the earliest sign of a leak in a long-running worker.

## 4. Traces

Tracing is configured purely by environment (framework `tracing.md`):

```ini
OTEL_EXPORTER_OTLP_ENDPOINT=https://otlp.<provider>
OTEL_SERVICE_NAME=paan
OTEL_RESOURCE_ATTRIBUTES=deployment.environment.name=production,service.version=<sha>
# OTEL_SDK_DISABLED=true in tests (already set in tests/tests.go)
```

Required spans (acceptance E-11):

| Flow | Span name | Attributes |
| --- | --- | --- |
| Donation webhook | `webhook.payments.receive` | `provider`, `event_kind`, `outcome` |
| Ledger posting | `ledger.post` | `entry_id`, `source_type`, `line_count` |
| Verification decision | `verification.decide` | `case_id`, `decision`, `reviewer_ref` |
| Ballot submission | `election.submit_ballot` | `election_id`, `outcome` |
| Event registration | `ticketing.register` | `event_id`, `state` |
| Outbox relay batch | `outbox.relay` | `batch_size`, `dispatched`, `failed` |
| External provider call | `http.client` (framework) | `provider`, `operation`, `status` |

Trace attributes never contain personal data beyond opaque references. A trace is for latency and
causality, not for reading someone's profile.

## 5. Dashboards

| Dashboard | Panels |
| --- | --- |
| **Service health** | Request rate, 5xx ratio, p50/p95/p99 latency, in-flight, panic count |
| **Data & dependencies** | DB latency, pool saturation, replication lag, deadlocks, slow queries |
| **Queues & outbox** | Depth and oldest age per queue, failure ratio, outbox pending/age/dead, relay lag |
| **Business** | Verified members, donations by currency and BDT total, event registrations and check-ins, ballot turnout |
| **Finance integrity** | Daily trial-balance check result, unreconciled items, refund count, ledger post failures |
| **Operations** | Last successful backup age, last restore drill, last audit-chain verification, deploy markers |

Every dashboard carries deploy markers so a change in a graph can be attributed to a release.

## 6. Alerts

Symptom-based first, cause-based only where the cause is unambiguous. Every alert has an owner
and a runbook link.

| ID | Alert | Condition | Severity | First action |
| --- | --- | --- | --- | --- |
| AL-01 | Availability | `/up` failing on ≥ 50% of instances for 2 min, or synthetic check failing from 2 regions | SEV-1 | [deployment.md](deployment.md) §9 |
| AL-02 | Error rate | 5xx ratio > 2% for 5 min (or > 5% for 2 min) | SEV-1/2 | Read top error by route; check last deploy |
| AL-03 | Latency | p95 > 500 ms for 10 min on standard API routes | SEV-2 | Identify slow route; DB slow-query panel |
| AL-04 | Database down | Connection failures > 0 sustained 1 min | SEV-1 | Failover / provider status |
| AL-05 | DB saturation | Pool waiting > 0 for 5 min, or connections > 80% max | SEV-2 | Kill long queries; scale pool carefully |
| AL-06 | Replication lag | > 30 s for 5 min | SEV-2 | Reporting reads affected; check replica |
| AL-07 | Queue depth | `high` > 100 or oldest age > 60 s | SEV-2 | Check worker health, job errors |
| AL-08 | Job failures | Any permanent failure on `high`, or failure ratio > 1% on `default` | SEV-2 | Inspect `failed_jobs`, fix, retry |
| AL-09 | Outbox stalled | Oldest pending > 60 s or relay lag > 120 s | SEV-1 | Relay schedule/worker; replay after fix |
| AL-10 | Outbox dead letters | `outbox_dead_total` increases | SEV-2 | Inspect payload/consumer; fix then replay |
| AL-11 | Scheduler missed | No successful run for 2× expected interval | SEV-2 | Cron, `schedule:run`, cache lock stuck (`schedule:clear-cache` only after confirming no run is in flight) |
| AL-12 | Payment webhook rejection | Rejections > 0 for 5 min | SEV-1 | Signature/secret mismatch or attack; check provider config |
| AL-13 | Payment confirmation stalls | Intents in `awaiting_provider` older than 30 min > baseline | SEV-2 | Provider status; reconciliation run |
| AL-14 | Backup stale | Newest verified backup older than 60 min | SEV-1 | Run backup; check storage; see backup-recovery.md |
| AL-15 | Restore drill overdue | Last drill > 90 days | SEV-3 | Schedule the drill |
| AL-16 | Audit chain failure | `audit:verify-chain` returns non-zero | SEV-1 | Incident: possible tampering |
| AL-17 | Ledger imbalance | Daily balance check ≠ 0 | SEV-1 | Halt financial postings; incident |
| AL-18 | Disk / storage | > 85% used, or object storage errors | SEV-2 | Grow volume, prune logs |
| AL-19 | TLS certificate expiring | < 14 days | SEV-3 | Renew |
| AL-20 | Dependency vulnerability | New Critical in `govulncheck`/npm audit | SEV-2 | Patch or document mitigation |

Alert hygiene: no alert without an owner, runbook, and a documented action. An alert that fires
and is always ignored is deleted or its threshold fixed — noise destroys the on-call response.

## 7. Health endpoints

| Endpoint | Audience | Contract |
| --- | --- | --- |
| `/up` | Load balancer | `200` when the process is serving. No DB check — a DB blip must not drain every instance |
| `/api/v1/status` | Monitoring only, token-protected | JSON: `db`, `cache`, `queue_depth`, `outbox_lag`, `storage`, `version`, `commit`; `200` healthy, `503` degraded |

The status endpoint is deliberately not the LB health check: it is slower, it touches
dependencies, and using it for routing turns a dependency hiccup into an outage.

## 8. Verification that monitoring works

Monitoring is a feature and is tested like one:

1. **Alert drill, quarterly:** stop a worker, watch AL-07 fire, follow the runbook, restore.
2. **Trace check per release:** confirm each critical flow in §4 appears in the trace store with
   the new `service.version`.
3. **Log redaction test:** auth and payment paths run with a scanner asserting no token/hash
   patterns (CI, G-12).
4. **Dashboard reconciliation:** monthly, spot-check two business counters against SQL.
5. **Silence review:** every silence has an expiry and a reason; expired silences are removed.

## 9. Data handling in observability systems

- Observability stores are **not** systems of record. Losing them loses evidence, not data.
- Logs and traces may contain personal data incidentally (a member ID, an email in an error
  message). Access is restricted to the operations role; retention is bounded; the log store is
  included in the privacy assessment and in the retention policy.
- No verification documents, no message bodies, no ballot contents are ever logged or traced.
- Exported logs for debugging leave the environment only with personal fields removed.
