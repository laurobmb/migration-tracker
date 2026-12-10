# 06 — Integrations

All integration settings are stored in the `app_configs` database table (key-value), configured via `GET /config` → admin panel. See `spec/02-data-model.md` for the full list of keys.

---

## 1. Forklift / MTV Inventory Sync

**Trigger:** `POST /sync/forklift` → `SyncFromForklift()`  
**Package:** `internal/integrations/forklift.go`

### Purpose

Imports the VMware VM inventory from the Forklift (MTV) REST API into the local database. Only creates new VMs — never updates existing ones.

### Configuration Keys

| Key | Description |
|-----|-------------|
| `forklift_url` | Full URL to the Forklift VMs endpoint (e.g., `https://forklift.example.com/api/v1/vms`) |
| `forklift_token` | Bearer token for Forklift API authentication |

### HTTP Request

```
GET {forklift_url}
Authorization: Bearer {forklift_token}
Accept: application/json
TLS: InsecureSkipVerify (self-signed certs accepted)
Timeout: 30s
```

Hosts endpoint: derived by replacing `/vms` with `/hosts` in the `forklift_url`.

### Response Formats Accepted

Both bare array and wrapped object are supported:

```json
// Format 1: array
[{"id": "...", "name": "...", ...}]

// Format 2: wrapped
{"items": [{"id": "...", "name": "...", ...}]}
```

### VM Object Fields Used

| Field | Type | Usage |
|-------|------|-------|
| `id` | string | Included in `LastNote` for reference |
| `name` | string | → `Hostname` (must be non-empty to import) |
| `path` | string | → Wave extraction |
| `host` | string | → Cluster lookup |
| `cpuCount` | int | Included in `LastNote` |
| `memoryMB` | int | → EstimatedHours formula + LastNote |
| `guestName` | string | → Type classification (warm/cold) + LastNote |
| `powerState` | string | Stored in LastNote only |

### Host Object Fields Used

| Field | Type | Usage |
|-------|------|-------|
| `id` | string | Map key for cluster lookup |
| `name` | string | → `Cluster` name |

### Business Rules Applied on Import

See `spec/04-business-rules.md` for detailed rules. Summary:

1. **Wave** → extracted from VM path (`/Datacenter/vm/<wave>/...`); fallback: `"Backlog"`
2. **Cluster** → looked up via hosts map by host ID; fallback: host ID; fallback: `"Cluster-Indefinido"`
3. **Type** → `warm` if guestName (lowercase) contains `"linux"`, `"windows server 2019"`, or `"windows server 2022"`; else `"cold"`
4. **EstimatedHours** → `2.0 + (memoryMB / 4096.0) × 0.5`
5. **Status** → always `"PRE_CHECK"` for new VMs
6. Hostname duplicate check: `WHERE hostname = ?` — existing VMs skipped entirely

### Last Note Format

```
Imported from MTV. CPU: {cpuCount}, RAM: {memoryMB}MB, OS: {guestName}. (ID: {id})
```

### Return Value

`(int, error)` — count of new VMs created.

---

## 2. MTV Migration Status Watcher

**Trigger:** `POST /sync/status` → `MonitorMigrations()` (manual only; background watcher never started)  
**Package:** `internal/integrations/mtv_watcher.go`

### Purpose

Polls the OpenShift MTV Migrations CRD and updates VM statuses in the local database based on migration phases.

### Configuration Keys

| Key | Description |
|-----|-------------|
| `ocp_api_url` | OpenShift API base URL (e.g., `https://api.cluster.example.com:6443`) |
| `forklift_token` | Reused — Bearer token for OpenShift API (service account token or user token) |

### HTTP Request

```
GET {ocp_api_url}/apis/forklift.konveyor.io/v1beta1/namespaces/openshift-mtv/migrations
Authorization: Bearer {forklift_token}
Accept: application/json
TLS: InsecureSkipVerify
Timeout: 10s
```

### MTV Migration Object Structure (relevant fields)

```json
{
  "metadata": {
    "name": "migration-plan-name",
    "creationTimestamp": "2024-01-15T10:00:00Z"
  },
  "status": {
    "phase": "Completed",
    "vms": [
      {
        "name": "hostname",
        "phase": "Completed",
        "error": {
          "reasons": ["error message"]
        },
        "conditions": [
          {
            "type": "Failed",
            "status": "True",
            "message": "reason"
          }
        ]
      }
    ]
  }
}
```

### Processing Logic

1. Sort migrations by `creationTimestamp` newest-first
2. Skip migrations older than 30 days
3. Deduplicate VMs: each hostname processed only once (from newest plan)
4. Look up VM by exact `hostname` match
5. Extract technical detail from `error.reasons[0]` or `conditions[type=Failed/Canceled]`

### Status Mapping Rules

| Condition | Action |
|-----------|--------|
| Phase `Completed` or `Succeeded` AND current status is not `POS_CHECK`/`COMPLETED` | Set status → `POS_CHECK`, note → `"Success: Migration finished in OpenShift."` |
| Any other phase AND status is not MIGRATING/COMPLETED/POS_CHECK/ROLLBACK/FAILED | Set status → `MIGRATING`, note → `"Auto-started by MTV ({phase})"` or `"⚠️ Started with Alert: {detail}"` |
| Any other phase AND status is already `MIGRATING` AND technicalDetail != "" AND note changed | Update `LastNote` only → `"⚠️ Attention: {detail}"`, keep status MIGRATING |
| VM already in COMPLETED/POS_CHECK/ROLLBACK/FAILED | No action |

### History Record (on status change)

```go
VMHistory{
    VMID:            vm.ID,
    UserID:          systemUser.ID,  // admin user ID (fallback: 1)
    OldStatus:       vm.Status,
    NewStatus:       newStatus,
    Note:            newNote,
    DurationSeconds: 0,  // not calculated for automated transitions
    CreatedAt:       time.Now(),
}
```

### Background Watcher (NOT WIRED)

`StartBackgroundSync()` is implemented but never called from `main.go`.

If activated, behavior would be:
- Checks if already running (mutex guard, single instance)
- Reads `forklift_token` from DB — if not found, aborts
- Reads `SYNC_INTERVAL` env var → `intervalMinutes` (but ticker is hardcoded to 15 min regardless)
- Goroutine with `time.NewTicker(15 * time.Minute)`
- Calls `runSyncSafe()` → `MonitorMigrations()` on each tick

---

## 3. Slack Integration

**Trigger:** CRITICAL incident creation; `POST /config/test?channel=slack`  
**Package:** `internal/integrations/integracao-slack.go`

### Configuration Key

| Key | Description |
|-----|-------------|
| `slack_webhook_url` | Slack Incoming Webhook URL |

### HTTP Request

```
POST {slack_webhook_url}
Content-Type: application/json

{"text": "{message}"}
```

### Failure Conditions

- `slack_webhook_url` is empty → error returned
- HTTP status >= 400 → error returned

### Message Format (CRITICAL incident)

```
🚨 [CRITICAL INCIDENT] VM: {hostname} | {description}
```

---

## 4. Microsoft Teams Integration

**Trigger:** CRITICAL incident creation; `POST /config/test?channel=teams`  
**Package:** `internal/integrations/integracao-teams.go`

### Configuration Key

| Key | Description |
|-----|-------------|
| `teams_webhook_url` | Microsoft Teams Incoming Webhook URL |

### HTTP Request

```
POST {teams_webhook_url}
Content-Type: application/json

{
  "@type": "MessageCard",
  "@context": "http://schema.org/extensions",
  "themeColor": "FF0000",
  "summary": "Critical Incident — Migration Tracker",
  "sections": [{
    "activityTitle": "🚨 Critical Incident",
    "activitySubtitle": "VM: {hostname}",
    "activityText": "{description}"
  }]
}
```

### Failure Conditions

- `teams_webhook_url` is empty → error
- HTTP status >= 400 → error

---

## 5. Email Integration (SMTP)

**Package:** `internal/integrations/integracao-email.go`  
Two functions: `SendEmailNotification` and `SendEmailWithCharts`.

### Configuration Keys

| Key | Description |
|-----|-------------|
| `smtp_host` | SMTP server hostname |
| `smtp_port` | SMTP port (stored as string) |
| `smtp_user` | SMTP username |
| `smtp_pass` | SMTP password |
| `email_from` | Sender address |
| `email_to` | Recipient for incident alerts (NOT for KPI reports) |

### Simple Notification (`SendEmailNotification`)

**Trigger:** CRITICAL incident; `POST /config/test?channel=email`  
**Recipient:** `email_to` config key  
**Auth:** `smtp.PlainAuth`  
**Format:** `text/html` MIME message

### KPI Report (`SendEmailWithCharts`)

**Trigger:** `POST /kpi/send-report`  
**Recipient:** **logged-in user's email** (from `users.email` column)  
**Format:** `multipart/related` with:
- HTML body with `<img src="cid:chartName">` references
- Inline parts for each chart: `Content-Type: image/png`, `Content-ID: <chartName>`, base64-encoded PNG

**Chart CIDs expected:**

| CID | Chart |
|-----|-------|
| `statusChart` | VM status distribution doughnut |
| `waveChart` | Wave progress stacked bar |
| `categoryChart` | Incident category doughnut |
| `incidentMixChart` | Open/resolved incident mix |
| `typeChart` | Cold/warm VM ratio |
| `lineChart` | Daily COMPLETED throughput line |
| `bottleneckChart` | Stage bottleneck horizontal bar |

**Report content:** Executive HTML with:
- Total VMs, Completed, Success Rate, Rollbacks
- Avg MIGRATING duration (global, not filtered by report context)
- All 7 charts embedded inline
- Filter context (cluster, wave, range) in header

---

## 6. Google Drive Backup

**Trigger:** `POST /backup/trigger` → `gdrive.PerformBackupRoutine()` (goroutine)  
**Package:** `internal/gdrive/`

### OAuth2 Flow

1. **Configure credentials:** Admin uploads `credentials.json` (Google Cloud OAuth2 client) via `POST /config/save` → stored in `app_configs.gdrive_credentials`
2. **Authorize:** `GET /config` shows authorization URL with scope `https://www.googleapis.com/auth/drive.file`; user opens URL, authorizes, gets auth code
3. **Exchange:** Admin submits auth code via `POST /config/save` (`auth_code` field) → server exchanges for token → stored in `app_configs.gdrive_token`
4. **Use:** Subsequent backup calls use stored token; token refresh handled by `golang.org/x/oauth2`

### Backup Process

Runs in a goroutine (non-blocking). Steps:

1. **CSV upload:** Queries all VMs → generates CSV with columns: `ID, Hostname, Cluster, Wave, Status, Type, UpdatedAt` → uploads to Google Drive folder `gdrive_folder_id` as `report_kpi_<timestamp>.csv`

2. **Database dump:** Runs `pg_dump -F p` (plain SQL) → `/tmp/migration_tracker_backup_<timestamp>.sql` → compresses to `/tmp/migration_tracker_backup_<timestamp>.tar.gz` → uploads to Drive as `application/gzip` → removes temp files

3. **Status update:** Updates `app_configs` keys: `backup_last_run`, `backup_status` (`"success"` or `"error"`), `backup_message`

### Requirements

- `pg_dump` must be in PATH (included in Docker image via `postgresql-client`)
- Drive API: `files.create` with `multipart` upload
- Folder ID must exist in Drive and be accessible to the OAuth2 account
