# PAAN — Deployment Architecture

Scope: environments, runtime topology, build and release procedure, migrations, rollback,
health, secrets, and infrastructure independence. Operational procedures live in
[`../09-operations/deployment.md`](../09-operations/deployment.md); this document is the design
those procedures execute.

Framework basis: `docs/deployment.md`, `docs/configuration.md`, `docs/queues.md`,
`docs/scheduling.md`, `docs/migrations.md` of `go.laravel.com` v0.2.0.

---

## 1. Environments

| Environment | Purpose | Data | External integrations | Access |
| --- | --- | --- | --- | --- |
| **Local** | Development | Seeded fixtures + factories | Sandbox adapters; mail to log; local disk | Developer machine |
| **Test (CI)** | Automated verification | Ephemeral PostgreSQL per package (`RefreshDatabase`) | All faked (`mailtest`, `queuetest`, `payments/sandbox`, `FakeDisk`) | CI runner only |
| **Staging** | Pre-production rehearsal, acceptance evidence, restore drills | Anonymised copy or synthetic dataset; **never** production personal data | Provider sandboxes; real object storage bucket | Team + association reviewers |
| **Production** | Live platform | Real data, encrypted at rest, backed up | Real providers | Least-privilege operators |

Environment parity rules:

- Same binary, same migrations, same container image; only configuration differs.
- Staging must run the same PostgreSQL major version and the same queue driver family as
  production, or the migration and queue behaviours being rehearsed are not the ones shipped.
- `APP_DEBUG=false` in staging and production. `APP_ENV=production` in production so destructive
  commands require `--force` (`docs/migrations.md`).

## 2. Runtime topology

```mermaid
flowchart TB
  subgraph internet["Internet"]
    U["Browsers · mobile · partners"]
  end

  subgraph edge["Edge"]
    DNS["DNS"]
    WAF["CDN + WAF + TLS termination"]
    LB["Load balancer<br/>health check → /up"]
  end

  subgraph app["Application plane (stateless, N instances)"]
    A1["app instance 1<br/>./app"]
    A2["app instance 2<br/>./app"]
    W1["queue worker<br/>./app queue:work"]
    W2["queue worker<br/>./app queue:work --queue=low"]
    SCH["scheduler runner<br/>cron: ./app schedule:run"]
  end

  subgraph data["Data plane"]
    PG[("PostgreSQL primary<br/>+ standby / PITR")]
    RD[("Redis-compatible<br/>cache · queue · locks")]
    S3[("Object storage<br/>private bucket + versioning")]
  end

  subgraph obs["Observability"]
    OTEL["OTLP collector"]
    LOGS["Log store"]
    ALERTS["Alerting"]
  end

  U --> DNS --> WAF --> LB
  LB --> A1
  LB --> A2
  A1 --> PG
  A2 --> PG
  A1 --> RD
  A2 --> RD
  W1 --> PG
  W2 --> PG
  W1 --> RD
  W2 --> RD
  SCH --> PG
  SCH --> RD
  A1 --> S3
  A2 --> S3
  W1 --> S3
  A1 -.OTLP.-> OTEL
  W1 -.OTLP.-> OTEL
  SCH -.OTLP.-> OTEL
  OTEL --> LOGS --> ALERTS
  PG -.backups.-> S3
```

Rules the topology encodes:

1. **App instances are disposable and stateless.** Sessions, cache, queue, and files live in
   shared stores, so any instance can serve any request (NFR-11).
2. **Workers are the same binary.** No separate worker image, no divergent code.
3. **One scheduler runs per environment.** Multiple instances would double-fire tasks.
   Where several scheduler runners exist, tasks that must run once set `OnOneRunner` and the
   cache store is shared (`docs/scheduling.md`).
4. **The load balancer health check hits `/up`**, which reports that the process started. It must
   not depend on the database, or a database blip would remove every instance from rotation.
5. **CDN/WAF in front of public content** (static assets, public pages) absorbs traffic and
   blocks abusive patterns; the app still serves authenticated routes directly.
6. **PostgreSQL backups and WAL archive go to object storage**, separate from application
   uploads (see `09-operations/backup-recovery.md`).

## 3. Build and artifacts

```shell
npm ci
npm run build            # assets → public/build/
npm run build:ssr        # SSR bundle → bootstrap/ssr/ (INERTIA_SSR=true in production)
go build -o app .        # single binary with migrations, seeders, views embedded
```

Artifact contents (per `docs/deployment.md`, "What goes on the server"):

| Path | Why it ships |
| --- | --- |
| `app` binary | Application code, migrations, seeders, embedded views |
| `public/` | Built assets referenced by pages |
| `storage/` | Writable directory (logs); **uploads go to object storage in production** |
| `bootstrap/ssr/` | Required when SSR is enabled |

Cross-compilation: `GOOS=linux GOARCH=amd64 go build -o app .` (or the container's platform).
Container image: multi-stage build (Node build stage → Go build stage → minimal runtime with
`app`, `public/`, `bootstrap/ssr/`, `storage/`), non-root user, no build toolchain in the final
image, no `.env` baked in.

Image/artifact identity: git commit SHA + build number + artifact checksum. The same artifact
goes to staging and production.

## 4. Configuration

All configuration is environment variables (framework `configuration.md`); no per-environment
code. Minimum set:

| Variable | Purpose | Notes |
| --- | --- | --- |
| `APP_NAME`, `APP_ENV`, `APP_DEBUG`, `APP_URL`, `APP_KEY` | Framework identity | `APP_KEY` unique per environment; generated with `./app key:generate --show` |
| `APP_BASE_PATH` | Set when the process manager starts the binary outside the app directory | `docs/configuration.md` |
| `DATABASE_URL`, `DB_READ_HOSTS`, `DB_STICKY` | PostgreSQL | Read replicas optional; sticky reads after write |
| `REDIS_URL`, `CACHE_STORE` | Cache, locks, rate limits | Shared across instances |
| `QUEUE_CONNECTION`, `REDIS_QUEUE` / `DB_QUEUE` | Queue | Database for small deployments, Redis/SQS at scale |
| `SESSION_DRIVER`, `SESSION_ENCRYPT`, `SESSION_LIFETIME` | Sessions | Shared store; encryption on |
| `FILESYSTEM_DISK`, `AWS_*` | Storage | Private bucket by default |
| `MAIL_MAILER`, provider credentials | Email | Log in tests/local |
| `PAYMENT_DEFAULT_PROVIDER`, provider secrets | Payments | Sandbox outside production |
| `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_SERVICE_NAME`, `OTEL_RESOURCE_ATTRIBUTES` | Tracing | `deployment.environment.name` set per environment |
| `SERVER_HOST`, `SERVER_PORT` | Listen address | `0.0.0.0` in containers |
| `SERVER_SHUTDOWN_TIMEOUT` | Graceful drain window (seconds) | Set below the orchestrator's kill timeout |
| `SERVER_MAX_CONNECTIONS` | Connection ceiling | Lower on small containers |
| `TRUSTED_PROXIES` | Proxy CIDRs for correct client IP and `https://` URLs | Required behind a load balancer |
| `LOG_CHANNEL`, `LOG_LEVEL` | Logging | JSON to stdout in containers |

## 5. CI pipeline

Stages run in order; later stages never start on a failed earlier stage.

| # | Stage | Commands / checks | Gate |
| --- | --- | --- | --- |
| 1 | **Static checks** | `gofmt -l .` (empty), `go vet ./...`, `npm run check`, `npm run types:check` | Any finding fails |
| 2 | **Unit tests** | `go test ./...` (pure logic packages), fast | Must pass |
| 3 | **Feature/integration tests** | `go test ./tests/feature/... -race` with a PostgreSQL service | Must pass; `-race` mandatory |
| 4 | **Contract check** | Validate `05-api/openapi.yaml`; diff routes vs contract; schema lint | Divergence fails |
| 5 | **Security scan** | `govulncheck ./...`, dependency audit (npm), secret scan, license check | No unapproved Critical/High |
| 6 | **Frontend build** | `npm ci && npm run build` (+ `build:ssr`) | Build succeeds; bundle budget respected |
| 7 | **Artifact build** | `go build -o app .`; container image build; SBOM; sign | Reproducible, signed |
| 8 | **Migration check** | Apply all migrations to a **restored production-shaped** database copy; run `migrate:status` | Never run against production directly |
| 9 | **Staging deploy + smoke** | Deploy artifact, `./app migrate --force`, health check, smoke suite, restore-drill subset | Smoke green |
| 10 | **Production deploy** | Manual approval, then deploy procedure §6 | Post-deploy checks green |

CI never uses real provider credentials. Integration tests use `payments/sandbox`,
`mailtest`, `queuetest`, and memory cache/session stores (the defaults in `tests/tests.go`).

## 6. Release and migration strategy

### 6.1 Migrations are forward-only

The framework has no `down` migrations and no rollback command (`docs/migrations.md`). PAAN
therefore uses **expand → migrate → contract** across releases:

| Release | Schema action | Application behaviour |
| --- | --- | --- |
| **N (expand)** | Add nullable columns, new tables, new indexes `CONCURRENTLY`, backfill in batches | Writes both old and new shapes; reads new if present |
| **N+1 (migrate)** | Enforce constraints (`NOT NULL`, FKs, unique) after backfill verification | Reads/writes new shape only |
| **N+2 (contract)** | Drop the old column/table — **only** with a verified backup and an explicit approval | — |

Rules:

- No destructive change ships in the same release as the code that stops using the data.
- Index creation on large tables uses `CONCURRENTLY` in a migration without a wrapping
  transaction (`docs/migrations.md`, "Running a migration without a transaction").
- Backfills run as resumable jobs, not inside a migration that holds locks for minutes.
- Every migration is reviewed against the question "can the currently deployed binary still
  serve traffic while this runs?" If not, it is split.
- A pre-deploy snapshot is mandatory for any release containing a schema change (see
  `09-operations/deployment.md` §3).

### 6.2 Deploy order

1. Pre-flight: verify artifact identity, confirm backup completion, announce the window if the
   change needs one.
2. `./app migrate --force` from a single runner. Laravel takes a database lock, so a second
   runner cannot double-apply (`docs/deployment.md`).
3. `./app queue:restart` — running workers finish their current job and exit; the supervisor
   restarts them on the new artifact.
4. Roll app instances one at a time behind the load balancer: start new → wait for `/up` →
   remove old from rotation → `SIGTERM` → drain (`SERVER_SHUTDOWN_TIMEOUT`) → stop.
5. `./app schedule:interrupt` if sub-minute tasks exist, so an in-flight `schedule:run` stops
   repeating the previous build.
6. Post-deploy checks: `/up`, a read smoke test, a write smoke test on a staging-only path, queue
   depth normal, error rate normal, traces arriving, outbox draining.

Downtime-free is the default; a maintenance window is used only for genuinely blocking changes
(e.g. a long `ALTER TABLE`), scheduled with user notice.

### 6.3 Rollback

| Situation | Action |
| --- | --- |
| New release misbehaves, schema change is backward compatible | Redeploy artifact N-1 (same migrations remain applied), `queue:restart`, verify health. No schema rollback |
| New release misbehaves and the schema change is **not** compatible | Roll forward with a hotfix; if impossible, restore the pre-deploy snapshot (data loss equal to elapsed time) — a decision by incident commander only |
| Bad data written by the release | Correct with an application-level fix (ledger reversal, state correction), not by editing tables |
| Queue workers stuck on old code | `queue:restart`, confirm worker version in logs |

Rollback is rehearsed in staging at least once per release train, with the same artifact
pipeline. "Rollback procedure exists" is not acceptance evidence; a rehearsal is.

## 7. Health, readiness, and graceful shutdown

| Endpoint | Purpose | Checks |
| --- | --- | --- |
| `/up` | Liveness / LB health | Process started and serving. No database dependency |
| `/api/v1/status` (optional, authorised) | Operational readiness | DB connectivity, queue depth, outbox lag, storage reachability; for monitoring, not for LB |

Graceful shutdown (framework behaviour, `docs/deployment.md`):

- On `SIGTERM` the server stops accepting connections and drains in-flight requests.
- Default drain is 20s; set `SERVER_SHUTDOWN_TIMEOUT` slightly below the orchestrator's kill
  timeout so the process exits on its own.
- Requests still running at the limit receive `503`; clients retry.
- Event streams close immediately so browsers reconnect to a live instance.
- `RunOnShutdown` ticks run once after in-flight work completes — used for final outbox flush and
  trace export.

Workers: a worker receiving shutdown finishes its current job and exits; long jobs must be
idempotent and resumable, with `--max-time` recycling to prevent memory creep.

## 8. Secrets management

| Secret | Storage | Rotation |
| --- | --- | --- |
| `APP_KEY` | Secret manager / environment, unique per environment | Rotating invalidates sessions and encrypted values — treat as a planned change, not routine |
| Database credentials | Secret manager, injected at runtime | Rotate on schedule and on suspicion; support dual credentials during rotation |
| Redis credentials | Secret manager | Same |
| Object storage keys | Secret manager, least-privilege bucket policy | Same |
| Payment provider secrets + webhook signing secrets | Secret manager, separate per environment | Rotate per provider guidance; old secret accepted briefly during overlap |
| Mail provider keys | Secret manager | Same |
| API tokens issued to clients | DB (hash only) | Client-managed; revocable per token |

Rules:

- No secret in git, images, seeds, docs, logs, error envelopes, traces, or fixtures.
- Least privilege: the app's DB user is not superuser; migrations may use a separate role with
  DDL rights, granted only during deploy.
- Access to secret values is audited by the secret manager, not by PAAN.
- A leaked credential is an incident (`09-operations/incident-response.md` SEV-1/SEV-2).

## 9. Infrastructure independence

PAAN depends only on standard interfaces:

- **PostgreSQL** — any managed or self-hosted provider with PITR support.
- **Redis-compatible** cache/queue, or database-backed cache/queue with reduced throughput.
- **S3-compatible** object storage (AWS S3, Cloudflare R2, MinIO, etc.).
- **OTLP** for traces; the collector is swappable (Sentry, Grafana, Jaeger).
- **Container runtime** or a plain process supervisor (systemd) — the binary is the deployable.

Consequences: no vendor SDK in the domain, no proprietary queue or database feature required for
correctness, and a migration between hosts is a DNS + configuration change with a data restore
drill — not a rewrite. Deliberate non-goals: serverless-only runtimes that break long-running
workers, and managed platforms whose queue/storage APIs cannot be replaced.

## 10. Scaling and capacity

| Dimension | Approach |
| --- | --- |
| Web | Add app instances behind the LB; sessions/cache shared |
| Queue | Add workers; separate queues for `high` (payments, notifications) and `low` (exports, projections) |
| Database | Vertical first; read replicas for reporting; partitioning for very large event/donation tables if measured |
| Storage | Object storage scales independently; CDN for public assets |
| Hot spots | Event capacity uses row locks and short transactions; outbox relay uses `SKIP LOCKED` batches |
| Limits | `SERVER_MAX_CONNECTIONS` tuned to memory; connection pool sized per instance, not per core blindly |

Performance targets and the test plan are in [`../08-testing/testing-strategy.md`](../08-testing/testing-strategy.md) §8.
