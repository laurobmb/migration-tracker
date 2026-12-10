# 04 — Business Rules

## 1. VM Lifecycle (State Machine)

Every VM has a `status` field that progresses through a defined lifecycle. The application enforces no programmatic state machine (no guard clauses that reject illegal transitions) — any status string can be set via the UI or bulk update. The lifecycle is a **convention**, not a constraint.

### States

| State | Meaning | Terminal? |
|-------|---------|-----------|
| `PRE_CHECK` | Initial state. VM awaiting pre-migration validation. | No |
| `APPROVED` | Pre-check passed. Approved for migration scheduling. | No |
| `MIGRATING` | Active migration job running in MTV/OpenShift. | No |
| `CUTOVER` | Data copy complete. Final cutover operation in progress. | No |
| `POS_CHECK` | Post-migration validation (services, connectivity, app health). | No |
| `COMPLETED` | Migration successfully completed and validated. | Yes (logically) |
| `ROLLBACK` | Migration aborted. VM rolled back to source VMware. | No |
| `FAILED` | Migration failed with no rollback performed. | No |

### Transition Diagram

```
                    ┌─────────────┐
                    │  PRE_CHECK  │◄──────────────────────┐
                    └──────┬──────┘                       │
                           │ manual update / Forklift sync│
                           ▼                              │
                    ┌─────────────┐                       │
                    │  APPROVED   │                       │
                    └──────┬──────┘                       │
                           │ manual / MTV sync            │
                           ▼                              │
                    ┌─────────────┐                       │
              ┌─────│  MIGRATING  │─────────────────┐     │
              │     └──────┬──────┘                 │     │
              │            │ manual                 │     │
              │            ▼                        │     │
              │     ┌─────────────┐                 │     │
              │     │   CUTOVER   │                 │     │
              │     └──────┬──────┘                 │     │
              │            │ manual / MTV sync       │     │
              │            ▼                        │     │
              │     ┌─────────────┐                 │     │
              │     │  POS_CHECK  │                 │     │
              │     └──────┬──────┘                 │     │
              │            │ manual                 │     │
              │            ▼                        │     │
              │     ┌─────────────┐                 │     │
              │     │  COMPLETED  │                 │     │
              │     └─────────────┘                 │     │
              │                                     │     │
              │ manual                    manual    │     │
              ▼                              ▼      │     │
       ┌─────────────┐              ┌─────────────┐│     │
       │  ROLLBACK   │──────────────►  PRE_CHECK  ││     │
       └─────────────┘              └─────────────┘│     │
                                                   │     │
       ┌─────────────┐                             │     │
       │   FAILED    │◄────────────────────────────┘     │
       └──────┬──────┘                                   │
              └───────────────────────────────────────────┘
                             manual
```

### Automated Transitions (MTV Sync)

When `POST /sync/status` is called, `MonitorMigrations()` applies these rules:

| MTV Phase | Current DB Status | Action |
|-----------|------------------|--------|
| `Completed` or `Succeeded` | not `POS_CHECK`, not `COMPLETED` | Set `POS_CHECK` |
| Any other phase | not MIGRATING, not COMPLETED, not POS_CHECK, not ROLLBACK, not FAILED | Set `MIGRATING` |
| Any other phase with error/cancel | already `MIGRATING` | Update `LastNote` only, keep `MIGRATING` |
| Already in terminal/handled state | — | No change |

**MTV does NOT automatically set:** FAILED, ROLLBACK, COMPLETED. These are always manual.

### Forklift Sync Transitions

When `POST /sync/forklift` is called, only **new** VMs (not yet in DB by hostname) are created with `status = "PRE_CHECK"`. Existing VMs are never updated by Forklift sync.

---

## 2. VM Type Classification

### Manual Creation

`type` form field must be `"cold"` or `"warm"`. Any other value is forced to `"cold"`.

### Forklift Import

Type is determined by `guestName` field from MTV inventory:

```
guestName (lowercase) contains "linux"                → warm
guestName (lowercase) contains "windows server 2019"  → warm
guestName (lowercase) contains "windows server 2022"  → warm
all other guest OS                                    → cold
```

---

## 3. Estimated Hours Calculation (Forklift Import)

```
EstimatedHours = 2.0 + (memoryMB / 4096.0) × 0.5
```

Examples:
- 4 GB RAM (4096 MB) → 2.0 + 0.5 = **2.5h**
- 8 GB RAM (8192 MB) → 2.0 + 1.0 = **3.0h**
- 16 GB RAM (16384 MB) → 2.0 + 2.0 = **4.0h**
- 64 GB RAM → 2.0 + 8.0 = **10.0h**

---

## 4. Wave Detection (Forklift Import)

VM path format from MTV: `/Datacenter/vm/<wave_folder>/<nested_path>`

Rule:
1. Strip prefix `/Datacenter/vm/`
2. Split remaining path by `/`
3. If more than 1 part → first part is the wave name
4. If only 1 part (VM in root folder) or empty → wave = `"Backlog"`

Examples:
- `/Datacenter/vm/wave1/br-a-vm001` → wave = `"wave1"`
- `/Datacenter/vm/br-a-vm001` → wave = `"Backlog"`
- `/Datacenter/vm/` → wave = `"Backlog"`

---

## 5. Cluster Detection (Forklift Import)

1. Get VM's `host` field (ESXi host ID)
2. Look up in hosts map (built from `{forklift_url}/hosts` endpoint): `hostID → hostName`
3. If found → cluster = host name
4. If not found in map but host ID is non-empty → cluster = host ID
5. If host ID is empty → cluster = `"Cluster-Indefinido"`

---

## 6. DurationSeconds (VMHistory)

Recorded on every status transition:

```
DurationSeconds = time.Since(vm.UpdatedAt).Seconds()
```

This measures how long the VM was in its **previous** status before transitioning. Used in KPI stage-time calculations.

---

## 7. KPI Calculations

All KPI data is computed in `ShowKPI` handler at request time (no pre-aggregation).

### Filters Applied

| Filter | How |
|--------|-----|
| `cluster` | WHERE `cluster = ?` |
| `wave` | WHERE `wave = ?` |
| `range=24h` | WHERE `updated_at >= NOW() - 24h` |
| `range=7d` | WHERE `updated_at >= NOW() - 7d` |
| `range=30d` | WHERE `updated_at >= NOW() - 30d` |
| `start`/`end` | WHERE `updated_at BETWEEN start AND end 23:59:59` |

### Core Metrics

**Total VMs:** COUNT(*) with filters applied

**Status counts:** COUNT(*) GROUP BY status

**Success Rate:**
```
successRate = (COMPLETED / (COMPLETED + ROLLBACK + FAILED)) × 100
```
Returns 0 if denominator is 0.

**Wave Progress:** For each wave: `{total, completed, percentage}`

### Capacity Planning

**Planned Hours:** SUM(estimated_hours) by wave  
**Actual Hours:** SUM(actual_hours) by wave  
**VM Type:** `type` empty → treated as `"cold"` for grouping  

### Lead Time

Lead time = VM's `updated_at - created_at` for COMPLETED VMs.

Bucketed into histogram:
- `< 1h`
- `1-4h`
- `4-8h`
- `8-24h`
- `> 24h`

### Stage Time Averages

Computed from `vm_histories.duration_seconds`:

| Stage | Filter |
|-------|--------|
| Average MIGRATING time | WHERE `old_status = 'MIGRATING'` |
| PRE_CHECK histogram | WHERE `old_status = 'PRE_CHECK'` |
| CUTOVER histogram | WHERE `old_status = 'CUTOVER'` |
| POS_CHECK histogram | WHERE `old_status = 'POS_CHECK'` |

Histogram buckets: `< 30m`, `30m-2h`, `2-8h`, `8-24h`, `> 24h`

### Daily Throughput

COUNT of VMs that reached `COMPLETED` status grouped by `DATE(updated_at)`.

### Incident KPIs

**Open incidents:** COUNT WHERE `is_open = true` (filtered by cluster/wave)

**Critical in last 24h:** COUNT WHERE `severity = 'CRITICAL' AND created_at >= NOW() - 24h`

**Incident duration histogram:**
- Open: `time.Since(created_at)`
- Resolved: `resolved_at - created_at`
- Buckets: `< 1h`, `1-4h`, `4-24h`, `> 24h`

**Average resolution time:** Mean of `(resolved_at - created_at).Minutes()` for resolved incidents

**Top 30 incident stats:** GROUP BY `vm.hostname, known_problem.title` WHERE incident created in range

**Category stats:** GROUP BY `category`; empty category → label `"Uncategorized"`

### Team Leaderboard

**Top 5 migrators:** Users with most `new_status = 'COMPLETED'` entries in `vm_histories`

**Top 5 resolvers:** Users with most `change_type = 'RESOLVE'` entries in `incident_histories`

---

## 8. Incident Rules

### Creation

- `vm_id` or `description` empty → 302 redirect (no error shown)
- `known_problem_id` empty string → stored as NULL FK
- Any severity → incident created
- **CRITICAL severity** → triggers async notifications (Slack + Teams + Email)

### Notification Trigger (CRITICAL only)

```go
if severity == "CRITICAL" {
    go sendSlackNotification(...)
    go sendTeamsNotification(...)
    go sendEmailNotification(...)
}
```

Each notification is a separate goroutine — failures are logged but do not affect the HTTP response.

### Resolution

- Sets `is_open = false`
- Sets `resolved_at = time.Now()`
- Saves `resolution_notes`
- Creates IncidentHistory with `change_type = "RESOLVE"`

### Edit

Diff-driven history. Only changed fields generate a history record:
- `description` changed → `EDIT_DESCRIPTION`
- `category` changed → `EDIT_CATEGORY`
- `severity` changed → `EDIT_SEVERITY`
- `known_problem_id` changed → `EDIT_PROBLEM_TYPE`

---

## 9. KB Import Parser

Accepts `.md` or `.adoc` files. Parses the following section markers:

| Marker | Mapped field |
|--------|-------------|
| `## ISSUE TITLE` | `title` |
| `## SEVERITY` | `severity` |
| `## AFFECTED` | `affected_vm` |
| `## SUPPORT_CASE` | `support_case` |
| `## DESCRIPTION` | `description` |
| `## SOLUTION` | `workaround` |

**Parsing rules:**
- Content for a section is everything between its header and the next `##` header
- Empty body section → stored as `"-"`
- `ISSUE TITLE` empty after trim → error
- `SEVERITY` empty after trim → error
- Long strings truncated: `Title` 254 chars, `Severity` 49 chars, `AffectedVM` 254 chars, `SupportCase` 254 chars

---

## 10. Authentication Business Rules

### Login

1. Look up user by exact username match (case-sensitive), GORM soft-delete filter applies
2. `bcrypt.CompareHashAndPassword(storedHash, inputPassword)` — cost determined at creation time (CLI uses cost 10)
3. Success → set session keys: `user_id` (uint), `username` (string), `role` (string)

### Role-Based Access

| Role | Access |
|------|--------|
| `user` | All routes except `/config` GET |
| `admin` | All routes including `/config` GET |

**Note:** Only `GET /config` has a role check. All mutation routes under `/config/*` check only session (AuthRequired), not role. A non-admin with a valid session can call `POST /config/users/create`, etc. directly.

### Self-Delete Protection

`DELETE /config/users/delete/:id` compares `id` param with `session["user_id"]`. If equal, request is rejected with a redirect.

---

## 11. Validation Rules Summary

| Action | Rule | Behavior on failure |
|--------|------|---------------------|
| Create VM | `hostname` or `cluster` empty | 302 `/dashboard` (silent) |
| Create VM | `type` not cold/warm | Force to `"cold"` |
| Create Incident | `vm_id` or `description` empty | 302 `/dashboard` (silent) |
| Login | User not found | 401 HTML with error |
| Login | Wrong password | 401 HTML with error |
| KB Import | Extension not .md/.adoc | 400 HTML with error |
| KB Import | Missing required sections | 400 HTML with error |
| KB Import | Empty ISSUE TITLE or SEVERITY | 400 HTML with error |
| KB Search | `q` length < 3 | Return `[]` (not an error) |
| Update VM | VM ID not found | 404 JSON |
| Resolve Incident | Incident not found | 404 JSON |
| Delete User | Self-delete | Redirect (no error message) |
| Send KPI Report | User email empty | 400 JSON |
| Sync Status | `user_id` session nil | 401 JSON |

---

## 12. Known Bugs / Gaps

| ID | Description |
|----|-------------|
| BUG-1 | `IncidentsReported` Prometheus metric is incremented in the DB error branch in `CreateIncident`, not the success branch. |
| BUG-2 | `StartBackgroundSync()` reads `SYNC_INTERVAL` env var into `intervalMinutes` variable, but the ticker is hardcoded to `15 * time.Minute`. `SYNC_INTERVAL` has no effect. |
| BUG-3 | `StartBackgroundSync()` is never called from `main.go`. MTV sync is manual only. |
| GAP-1 | No status whitelist validation on `POST /update/:id` or `POST /bulk-update`. Any string can be set as status. |
| GAP-2 | Config mutation routes (`/config/save`, `/config/integrations`, `/config/users/create`, etc.) check authentication but not `admin` role. |
| GAP-3 | `known_problem_histories` table is missing from `dropAllTables()` in `cmd/admin/schema.go`. |
| GAP-4 | Prometheus scrape target in `prometheus.yml` is `app:8080`, but the compose service runs on `PORT=8082`. Metrics scraping may fail in compose deployments. |
