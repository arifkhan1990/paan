# PAAN — Incident Response Runbook

**Purpose:** how the team detects, declares, contains, communicates, and learns from incidents.
Covers availability, data integrity, security, and privacy events.

Related: [`monitoring.md`](monitoring.md) (alerts), [`deployment.md`](deployment.md) (rollback),
[`backup-recovery.md`](backup-recovery.md) (restore), `../07-security/` (threat model).

---

## 1. Severity levels

| SEV | Definition | Examples | Response time | Update cadence |
| --- | --- | --- | --- | --- |
| **SEV-1** | The platform is unusable, data integrity is in doubt, or personal/financial data is exposed | Site down; payments double-posted; ledger imbalance; audit chain broken; database loss; credential leak; ballots exposed | Immediate, 24/7 | Every 30 min |
| **SEV-2** | A major function is degraded or a compliance obligation is at risk, but the platform is usable | Verification queue unusable; event registration failing; queue backlog > 1 h; email delivery down; single-region dependency down with failover available | 30 min (business hours), 1 h otherwise | Every 2 h |
| **SEV-3** | Minor degradation or a contained issue with a workaround | One report export failing; non-critical integration slow; cosmetic data issue | Next business day | Daily |
| **SEV-4** | No user impact; a defect or near miss worth recording | Alert misfire; backup verification warning; a bug found before release | Backlog | n/a |

Severity is set by impact, not by cause. A one-line config change that breaks login is SEV-1.
A dramatic-looking crash on a staging box is not an incident.

**When in doubt, declare one level higher.** Downgrading is cheap; a late declaration is not.

## 2. Roles

| Role | Holds | Responsibilities |
| --- | --- | --- |
| **Incident commander (IC)** | Authority to authorise restores, rollbacks, and maintenance mode | Sets severity, assigns roles, makes the data-loss decision, owns the timeline, decides when it is over |
| **Operations lead** | Hands on keyboard | Executes runbooks; reports facts, not guesses |
| **Communications lead** | Member/association messaging | Owns the status page, member notices, association updates; never speculates |
| **Scribe** | Timeline | Records every action, timestamp, decision, and who made it |
| **Subject expert** | Domain knowledge (finance, elections, identity) | Advises on business correctness (e.g. whether a ledger correction is valid) |
| **Security lead** (SEV-1 security/privacy) | Investigation authority | Containment, evidence preservation, breach assessment |

One person may hold several roles in a small team, but **the IC is never also the person typing
the risky commands** when a second person is available. On a one-person rotation, the IC role is
still named explicitly — the discipline is in the decisions, not the headcount.

## 3. Lifecycle

```mermaid
flowchart LR
  D["Detect<br/>alert · member report · review"] --> T["Triage<br/>impact? severity? owner"]
  T --> DEC{"SEV-1/2?"}
  DEC -- no --> L["Log as SEV-3/4<br/>fix in normal flow"]
  DEC -- yes --> DECL["Declare<br/>IC + scribe + channel"]
  DECL --> CON["Contain<br/>stop the bleeding"]
  CON --> ERAD["Eradicate<br/>remove the cause"]
  ERAD --> REC["Recover<br/>restore service + reconcile data"]
  REC --> VER["Verify<br/>checks + business reconciliation"]
  VER --> CLOSE["Close<br/>postmortem scheduled"]
  CLOSE --> PM["Postmortem<br/>actions with owners"]
```

### 3.1 Detect

Sources: monitoring alerts ([`monitoring.md`](monitoring.md) §6), member reports (support inbox),
association officers, provider notifications, dependency status pages, security scanners, and
routine checks (backup verification, audit chain).

### 3.2 Triage (first 10 minutes)

Answer, in writing:

1. What is broken, from whose perspective?
2. Since when? (First bad log/trace/metric timestamp — not the time someone noticed.)
3. How many people/records are affected?
4. Is data being written incorrectly right now? (This decides containment urgency.)
5. Is personal or financial data exposed?
6. What changed recently? (Deploy markers, config changes, provider incidents, traffic pattern.)

### 3.3 Declare

Create the incident channel and record:

```
Incident:   INC-<yyyy-mm-dd>-<n>
Severity:   SEV-x
IC:         <name>
Started:    <timestamp UTC>   (first bad event, if known)
Declared:   <timestamp UTC>
Impact:     <one sentence, user-facing>
Status:     investigating | identified | monitoring | resolved
```

### 3.4 Contain

Containment is chosen for **stopping harm**, not for elegance. Options, cheapest first:

| Situation | Containment |
| --- | --- |
| Bad release | Roll back the artifact ([deployment.md](deployment.md) §6.2) |
| Data being corrupted | Disable the write path (feature flag / route disabled / maintenance page); reads stay up if safe |
| Credential leak | Rotate the secret, revoke sessions/tokens, then investigate |
| Provider compromise / fraud | Disable that provider adapter; switch to the alternate; notify the provider |
| Queue poison message | Move the message to the dead-letter path, stop the consumer, fix, replay |
| Financial miscount | Stop new postings in the affected period; do **not** edit ledger rows |
| Election integrity doubt | Freeze the election (`voting_closed`), preserve evidence, notify the election committee |
| Privacy exposure | Revoke the access path, preserve logs, assess scope before any public statement |

### 3.5 Eradicate, recover, verify

- Eradicate: fix the actual cause (code, config, data, provider), not the symptom.
- Recover: restore service using the relevant runbook.
- Verify: the monitoring checks **and** the business checks — ledger balances, membership counts,
  audit chain, no duplicate donations, ballots consistent. Service "up" with wrong money is not
  recovered.

### 3.6 Close

The IC declares resolution only when: service is healthy for 60 minutes, data reconciliation is
complete or scheduled with an owner, member-visible impact is communicated, and the postmortem is
scheduled. The incident record is immutable after closure; corrections are appended.

## 4. Communication rules

1. **Internal channel only** for technical detail. Never debug in a public channel.
2. **Facts and next update time**, no speculation, no blame, no unverified root cause.
3. **Member-facing messages** are approved by the communications lead and, for anything touching
   money, privacy, or elections, by the association's authorised representative.
4. **Status page** is updated within 30 minutes of a SEV-1 declaration, then every 30 minutes,
   even if the update is "still investigating, no change".
5. **Provider contact** is opened early for payment/email/storage incidents; their status page is
   not a substitute for a ticket with a reference.
6. **No screenshots of personal data** in incident channels.

### 4.1 Message templates

```
[SEV-2][INVESTIGATING] Event registration failing for some members
Since 14:05 UTC, some members receive an error when registering for events.
Browsing and payments already completed are unaffected.
Next update by 14:45 UTC. — IC <name>
```

```
[SEV-1][RESOLVED] Login unavailable 13:40–14:12 UTC
Members could not sign in for 32 minutes. The cause was a configuration change
rolled out at 13:38; it was rolled back at 14:08. No data was lost or exposed.
A postmortem will be published within 5 business days. — IC <name>
```

## 5. Playbooks

### 5.1 Site down / total outage

1. Confirm it is real (external synthetic check, not one laptop).
2. Check `/up` per instance, LB health, DNS, TLS, provider status.
3. If it started with a deploy → roll back artifact.
4. If the database is unreachable → database playbook (§5.2).
5. If all instances are down → start a fresh instance from the artifact; the app is stateless.
6. Communicate per §4; verify per §3.5.

### 5.2 Database unavailable or corrupted

1. Stop writes (maintenance page at the edge).
2. Determine: unreachable (network/failover) vs. corrupted (integrity errors, bad data).
3. Unreachable: promote the standby / follow the provider's failover; verify connection and
   replication, then resume.
4. Corrupted: [`backup-recovery.md`](backup-recovery.md) §5.1. IC sets the target timestamp and
   the accepted data-loss window **before** the restore begins.
5. After recovery: full reconciliation (ledger, membership, donations, audit chain), provider gap
   reconciliation, and a member-visible notice if records were lost.

### 5.3 Payment incident (duplicate charge, missed confirmation, provider outage)

1. Stop the bleeding: disable the affected provider adapter if it is producing bad state;
   registrations/donations fall back to `pending` rather than failing inconsistently.
2. Pull `webhook_events` and `payment_transactions` for the window; identify duplicates and
   orphans by provider transaction ID.
3. Duplicate ledger entries are corrected by **reversal entries**, never deletion (PA-14-002).
4. Missed confirmations are replayed from stored webhook payloads through the normal consumer
   (idempotent by design).
5. Reconcile with the provider's settlement export; produce an itemised bridge.
6. Member-facing: anyone charged incorrectly gets a direct message and a refund path; the
   finance approver signs off.

### 5.4 Security incident / suspected breach

1. **Preserve evidence first:** snapshot logs, `audit_logs`, `webhook_events`, access logs, and
   the affected hosts before changing anything. Copy, then contain.
2. Contain: revoke sessions and API tokens for affected accounts, rotate exposed secrets, disable
   the exploited path.
3. Assess: what data, whose, how many records, over what window. Use audit and access logs, not
   guesses.
4. Escalate to the association's authorised representative and follow the applicable privacy
   notification obligations (jurisdiction and policy-dependent; the legal owner is the
   association, not the developer).
5. Do not destroy the attacker's foothold evidence while patching; patch the vector, keep the
   record.
6. Post-incident: forced credential rotation, review of role assignments, and a control added to
   prevent recurrence.

### 5.5 Audit chain or ledger imbalance (integrity incident)

1. Treat as SEV-1. Stop financial postings.
2. `audit:verify-chain` identifies the first divergent record; compare against the backup
   baseline.
3. Determine origin: application bug, manual DB access, or malicious change. Database access logs
   and the provider-independent evidence (backups) are the source of truth.
4. Correct financial state with reversals and correcting entries under maker-checker; never by
   rewriting history.
5. Report to the treasurer, the auditor role, and the association's authorised representative.

### 5.6 Election incident

1. Freeze the election per its state machine; no further ballots accepted.
2. Preserve `ballots`, `ballot_submissions`, `election_voter_roll`, audit rows, and access logs.
3. Notify the election committee; the committee, not engineering, decides whether to void, pause,
   or re-run.
4. Publish the technical facts (what happened, what was protected, what was not) without
   revealing ballot contents.
5. Any code or process change is recorded before the next election.

### 5.7 Data-loss / accidental mass mutation

1. Stop the source of the mutation (job, handler, manual action).
2. Identify scope from audit rows (`actor`, `action`, time window) and affected ID lists.
3. Prefer targeted correction from evidence (audit before/after metadata, provider records, the
   outbox) over a full restore.
4. Restore only if the loss is broad and unreconstructable; then reconcile the gap (§5.2).
5. Record exactly what could not be reconstructed.

### 5.8 Third-party provider outage

1. Confirm from the provider's status page and your own error metrics.
2. Degrade gracefully: queue the work, keep the user-facing state honest ("pending", not "failed"
   or "done").
3. Do not retry storm — respect backoff and the outbox relay's schedule.
4. When the provider returns, replay from `outbox_events` and reconcile; confirm no duplicates.

## 6. Evidence and records

Preserved for every SEV-1/SEV-2:

| Item | Retention |
| --- | --- |
| Incident record + timeline (append-only) | 3 years |
| Relevant logs (exported window) | 1 year |
| Metrics snapshots and traces | 90 days |
| `audit_logs` rows in scope | Per audit retention |
| Provider correspondence and references | 3 years |
| Communications sent to members | 3 years |
| Postmortem and action items | 3 years |

Evidence is stored encrypted, access-restricted, and never in the incident chat.

## 7. Postmortem

Blameless: the goal is a system and process fix, not a person. Required for every SEV-1 and any
SEV-2 the IC selects. Published within 5 business days.

```markdown
# Postmortem — INC-<id> — <title>

## Summary
One paragraph a non-engineer can understand: what happened, for whom, for how long.

## Impact
- Users affected: <count / segment>
- Duration: <start> → <end> UTC (<minutes>)
- Data: <none | records affected | money affected, with amounts>
- Compliance: <privacy/finance/election implications>

## Timeline (UTC)
| Time | Event |
| --- | --- |
| ... | first bad event |
| ... | detection (and detection lag) |
| ... | declaration |
| ... | containment |
| ... | recovery |
| ... | resolution |

## Root cause
The technical cause. Distinguish trigger (what set it off) from cause
(why the system allowed it).

## Detection
How it was found, and how long that took. Would an existing alert have caught it?
If not, which one should exist now?

## Response
What went well, what was slow, what was improvised. Quote the runbook steps
that were missing.

## Data and business reconciliation
What was corrected, how, and who signed off. Outstanding reconciliation items.

## Action items
| # | Action | Type (prevent/detect/mitigate) | Owner | Due | Status |
| --- | --- | --- | --- | --- | --- |

## Lessons
One or two sentences that change how the next feature is built.
```

Action items are entered in the normal backlog with owners and due dates. A postmortem with no
completed actions is a draft, not a postmortem.

## 8. Readiness checklist

- [ ] Every alert in [`monitoring.md`](monitoring.md) §6 has a named owner.
- [ ] Rollback rehearsed this release train (§deployment 6.4).
- [ ] Restore drill performed in the last 90 days, RPO/RTO measured.
- [ ] On-call rotation and escalation contacts current.
- [ ] Provider support contracts and status page URLs recorded.
- [ ] Secret rotation procedure tested for database, payment, and mail providers.
- [ ] Incident record template and channel convention agreed.
- [ ] Association's authorised representative and privacy contact known.
- [ ] Last postmortem's action items closed or explicitly deferred with a reason.
