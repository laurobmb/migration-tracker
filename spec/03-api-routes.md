# 03 — API Routes

## Route Table

| # | Method | Path | Handler | Auth | Response Format |
|---|--------|------|---------|------|-----------------|
| 1 | GET | `/healthz` | `LivenessProbe` | Public | JSON |
| 2 | GET | `/readyz` | `ReadinessProbe` | Public | JSON |
| 3 | GET | `/metrics` | Prometheus `promhttp.Handler` | Public | Prometheus text |
| 4 | GET | `/login` | `ShowLogin` | Public | HTML |
| 5 | POST | `/login` | `PerformLogin` | Public | HTML (error) or 302 |
| 6 | GET | `/logout` | `Logout` | Public | 302 `/login` |
| 7 | GET | `/` | inline redirect | Public | 302 `/dashboard` |
| 8 | GET | `/dashboard` | `ShowDashboard` | AuthRequired | HTML |
| 9 | POST | `/create` | `CreateVM` | AuthRequired | 302 `/dashboard` |
| 10 | POST | `/update/:id` | `UpdateVMStatus` | AuthRequired | 302 or JSON error |
| 11 | GET | `/history/:id` | `GetVMHistory` | AuthRequired | JSON |
| 12 | POST | `/bulk-update` | `BulkUpdateVMs` | AuthRequired | 302 `/dashboard` |
| 13 | GET | `/export` | `ExportCSV` | AuthRequired | CSV download |
| 14 | GET | `/api/vm` | `GetVMByHostname` | AuthRequired | JSON |
| 15 | GET | `/api/vms` | `SearchVMsByHostname` | AuthRequired | JSON |
| 16 | GET | `/kpi` | `ShowKPI` | AuthRequired | HTML |
| 17 | POST | `/kpi/send-report` | `SendKPIReport` | AuthRequired | JSON |
| 18 | GET | `/incidents` | `ShowIncidentManager` | AuthRequired | HTML |
| 19 | POST | `/incident/create` | `CreateIncident` | AuthRequired | 302 `/dashboard` |
| 20 | POST | `/incident/update/:id` | `UpdateIncident` | AuthRequired | 302 Referer |
| 21 | POST | `/incident/resolve/:id` | `ResolveIncident` | AuthRequired | 302 Referer or JSON 404 |
| 22 | GET | `/kb` | `ShowKnowledgeBase` | AuthRequired | HTML |
| 23 | GET | `/kb/:id` | `EditKnowledgeBase` | AuthRequired | HTML |
| 24 | POST | `/kb/save` | `SaveKnowledgeBase` | AuthRequired | 302 `/kb` |
| 25 | POST | `/kb/import` | `ImportKnowledgeBase` | AuthRequired | HTML 400 or 302 `/kb` |
| 26 | GET | `/kb/export` | `ExportKnowledgeBase` | AuthRequired | AsciiDoc file |
| 27 | GET | `/api/kb/search` | `SearchKnowledgeBase` | AuthRequired | JSON |
| 28 | GET | `/about` | `ShowAbout` | AuthRequired | HTML |
| 29 | GET | `/config` | `ShowConfig` | AuthRequired + role=admin | HTML or 302 |
| 30 | POST | `/config/save` | `SaveGDriveConfig` | AuthRequired | 302 `/config?tab=backup` |
| 31 | POST | `/backup/trigger` | `TriggerManualBackup` | AuthRequired | JSON |
| 32 | POST | `/config/integrations` | `SaveIntegrationsConfig` | AuthRequired | 302 `/config?tab=notifications` |
| 33 | POST | `/config/test` | `TestIntegration` | AuthRequired | JSON |
| 34 | POST | `/config/users/create` | `CreateUser` | AuthRequired | 302 `/config` |
| 35 | POST | `/config/users/delete/:id` | `DeleteUser` | AuthRequired | 302 `/config` |
| 36 | POST | `/sync/forklift` | `SyncForklift` | AuthRequired | 302 `/dashboard` |
| 37 | POST | `/sync/status` | `SyncMigrationStatus` | AuthRequired + session check | JSON |

---

## Route Details

### GET `/healthz` — Liveness Probe

**Auth:** Public

**Response 200:**
```json
{"status": "alive", "system": "migration-tracker"}
```

---

### GET `/readyz` — Readiness Probe

**Auth:** Public

**Response 200:**
```json
{"status": "ready", "db": "connected"}
```

**Response 503 (DB unreachable):**
```json
{"status": "not_ready", "error": "<gorm/db error message>"}
```

---

### GET `/login` — Show Login

**Auth:** Public  
**Response:** HTML `login.html`  
**Template data:**

| Key | Type | Description |
|-----|------|-------------|
| `Error` | `string` | Error message to display (empty on first load) |

---

### POST `/login` — Perform Login

**Auth:** Public  
**Content-Type:** `application/x-www-form-urlencoded`

**Form fields:**

| Field | Required |
|-------|----------|
| `username` | yes |
| `password` | yes |

**Logic:**
1. Look up user by `username` (GORM WHERE, includes deleted_at IS NULL)
2. If not found → render `login.html` with `Error: "User not found"`, status 401
3. `bcrypt.CompareHashAndPassword(user.Password, password)`
4. If mismatch → render `login.html` with `Error: "Incorrect password"`, status 401
5. Set session: `user_id`, `username`, `role`; save session
6. If session save fails → render `login.html` with `Error: "Session error"`, status 500
7. → 302 `/dashboard`

---

### GET `/logout`

**Response:** 302 `/login`  
**Side effect:** `session.Clear()` + `session.Save()`

---

### GET `/dashboard` — Main Dashboard

**Auth:** AuthRequired  
**Response:** HTML `dashboard.html`

**Query parameters (all optional):**

| Param | Type | Effect |
|-------|------|--------|
| `hostname` | string | ILIKE `%hostname%` filter |
| `cluster` | string | Exact match filter |
| `wave` | string | Exact match filter |
| `status` | string | Exact match filter |
| `type` | string | Exact match (ignored if empty or `"Todos Tipos"`) |
| `page` | int | Pagination, default 1, 50 VMs per page |
| `success` | any | Shows success toast if present |
| `error` | any | Shows error toast if present |

**Template data:**

| Key | Type |
|-----|------|
| `VMs` | `[]VM` |
| `Total` | `int64` |
| `Page` | `int` |
| `TotalPages` | `int` |
| `Clusters` | `[]string` |
| `Waves` | `[]string` |
| `KnownProblems` | `[]KnownProblem` |
| `Username` | `string` |
| `Role` | `string` |
| `Stages` | `[]string` (hardcoded 8 statuses) |
| `Filter*` | reflected query params |

---

### POST `/create` — Create VM

**Auth:** AuthRequired  
**Content-Type:** `application/x-www-form-urlencoded`

**Form fields:**

| Field | Required | Default |
|-------|----------|---------|
| `hostname` | yes | — |
| `cluster` | yes | — |
| `wave` | no | `""` |
| `estimated_hours` | no | `0` |
| `type` | no | `"cold"` |

**Validation:**
- If `hostname` or `cluster` empty → 302 `/dashboard` (silent, no error message)
- `type` must be `"cold"` or `"warm"`; otherwise forced to `"cold"`

**Side effects:**
- Creates VM with `status = "PRE_CHECK"`, `LastNote = "Created manually via dashboard"`
- Creates VMHistory record: `old_status = "-"`, `new_status = "PRE_CHECK"`
- Increments Prometheus `migration_tracker_vms_created_total`

**Response:** 302 `/dashboard?success=true`

---

### POST `/update/:id` — Update VM Status

**Auth:** AuthRequired  
**Content-Type:** `application/x-www-form-urlencoded`

**URL param:** `id` — VM ID

**Form fields:**

| Field | Required | Notes |
|-------|----------|-------|
| `status` | yes | New status value |
| `note` | no | Appended to VM LastNote |
| `hours` | no | float, added to VM ActualHours |
| `current_query` | no | Query string to preserve dashboard filters on redirect |

**Logic:**
- VM not found → **404 JSON** `{"error": "VM not found"}`
- Creates VMHistory: `DurationSeconds = time.Since(vm.UpdatedAt)`
- If `hours > 0`: note appended with `" (+Xh)"`
- History create fail → **500 JSON** `{"error": "..."}`
- VM save fail → **500 JSON** `{"error": "..."}`

**Response:** 302 `/dashboard` (± `?current_query` preserved)

---

### GET `/history/:id` — VM Timeline

**Auth:** AuthRequired  
**Response:** JSON array of `TimelineItem`

**Logic:**
Merges three sources sorted newest-first:
1. `vm_histories` → `Type: "STATUS"`; color: `danger` for FAILED/ROLLBACK, `success` for COMPLETED/POS_CHECK, `info` otherwise
2. `incidents` → `Type: "INCIDENT_OPEN"`; color `warning` (open) or `secondary` (resolved)
3. `incident_histories` → `Type: "INCIDENT_EDIT"`; color based on change_type

**Response:** Always 200; empty array `[]` if no history.

---

### POST `/bulk-update` — Bulk Update VMs

**Auth:** AuthRequired  
**Content-Type:** `application/x-www-form-urlencoded`

**Form fields:**

| Field | Notes |
|-------|-------|
| `ids[]` | Array of VM IDs |
| `status` | Target status |
| `note` | Note appended with `" (Bulk Update)"` |
| `current_query` | Preserve dashboard filters |

**Logic:**
- Empty `ids[]` → redirect dashboard
- Per VM (transaction per ID): loads VM, creates history with `DurationSeconds`, appends `" (Bulk Update)"` to note, saves status + LastNote
- No status whitelist validation

---

### GET `/export` — CSV Export

**Auth:** AuthRequired  
**Response:** `text/csv` download, filename `migration_report_<timestamp>.csv`

**Columns:** ID, Cluster, Wave, Hostname, Status, Last Note, Updated At  
**Side effect:** Increments `migration_tracker_csv_downloads_total`

---

### GET `/api/vm?hostname=` — Get VM by Hostname

**Auth:** AuthRequired

| Status | Condition | Body |
|--------|-----------|------|
| 400 | `hostname` param missing | `{"error": "hostname parameter required"}` |
| 404 | No match | `{"error": "VM not found"}` |
| 200 | Found | VM object JSON |

Match is case-insensitive exact (`ILIKE` without wildcards).

---

### GET `/api/vms?hostname=` — Search VMs by Hostname

**Auth:** AuthRequired

| Status | Condition | Body |
|--------|-----------|------|
| 400 | `hostname` param missing | `{"error": "hostname parameter required"}` |
| 200 | Always | `{"count": N, "vms": [...]}` |

Match is `ILIKE %hostname%` (partial).

---

### GET `/kpi` — KPI Dashboard

**Auth:** AuthRequired  
**Response:** HTML `kpi.html` (EN) or `kpi.ptbr.html` — template selected by `Accept-Language` header (implementation detail)

**Query parameters:**

| Param | Values |
|-------|--------|
| `cluster` | cluster name or empty |
| `wave` | wave name or empty |
| `range` | `24h`, `7d`, `30d` |
| `start` | `YYYY-MM-DD` (custom range start) |
| `end` | `YYYY-MM-DD` (custom range end, interpreted as end of day 23:59:59) |

See `spec/04-business-rules.md` for all KPI calculation formulas.

---

### POST `/kpi/send-report` — Send KPI Email Report

**Auth:** AuthRequired + session `user_id` check  
**Content-Type:** `application/json`

**Request body:**
```json
{
  "context": {
    "cluster": "string",
    "wave": "string",
    "range": "string"
  },
  "images": {
    "statusChart": "<base64 PNG>",
    "waveChart": "<base64 PNG>",
    "categoryChart": "<base64 PNG>",
    "incidentMixChart": "<base64 PNG>",
    "typeChart": "<base64 PNG>",
    "lineChart": "<base64 PNG>",
    "bottleneckChart": "<base64 PNG>"
  }
}
```

**Response 200:** `{"status": "success", "message": "Report sent to <email>"}`  
**Response 400:** `{"status": "error", "message": "User email not configured"}`  
**Response 401:** `{"status": "error", "message": "Not authenticated"}`  
**Response 500:** `{"status": "error", "message": "<smtp error>"}`

**Note:** Report is sent to the **logged-in user's email**, not to the `email_to` config key.

---

### GET `/incidents` — Incident Manager

**Auth:** AuthRequired  
**Response:** HTML `incidents.html`

**Query parameters:**

| Param | Notes |
|-------|-------|
| `hostname` | ILIKE `%hostname%` |
| `category` | Exact match |
| `problem` | KnownProblem ID; `"0"` = NULL known_problem_id |
| `user` | User ID |
| `severity` | CRITICAL/HIGH/MEDIUM/LOW |
| `status` | `open` (default), `resolved`, `all` |

**Order:** open first, severity CRITICAL→LOW→MEDIUM→HIGH, created_at DESC  
**Stats injected:** open count, critical count, resolved count (from filtered set)

---

### POST `/incident/create` — Create Incident

**Auth:** AuthRequired  
**Content-Type:** `application/x-www-form-urlencoded`

**Form fields:**

| Field | Required | Notes |
|-------|----------|-------|
| `vm_id` | yes | VM ID |
| `severity` | yes | CRITICAL/HIGH/MEDIUM/LOW |
| `category` | no | Free text |
| `description` | yes | Incident description |
| `known_problem_id` | no | KP ID (empty = nil) |

**Validation:** empty `vm_id` or `description` → 302 `/dashboard` (silent)

**Side effects on CRITICAL severity:**
- Async goroutine: Slack notification
- Async goroutine: Teams notification
- Async goroutine: Email notification to `email_to`

**Known bug:** `IncidentsReported` Prometheus counter is incremented in the **DB error** branch, not the success branch.

**Response:** 302 `/dashboard?alert=created`

---

### POST `/incident/update/:id` — Edit Incident

**Auth:** AuthRequired  
**Content-Type:** `application/x-www-form-urlencoded`

**Form fields:** `description`, `severity`, `category`, `known_problem_id` (empty or `"0"` → nil)

**Logic:** Diff-driven — only fields that changed generate a history record.  
**Response:** 302 to `Referer` header

---

### POST `/incident/resolve/:id` — Resolve Incident

**Auth:** AuthRequired

**Form fields:** `resolution_notes`

**Logic:**
- Incident not found → **404 JSON** `{"error": "Incident not found"}`
- Sets `IsOpen = false`, `ResolvedAt = now()`, saves `ResolutionNotes`
- Creates IncidentHistory: `change_type = "RESOLVE"`, `old_value = "OPEN"`, `new_value = "RESOLVED"`

**Response:** 302 to `Referer`

---

### GET `/kb` — Knowledge Base List

**Auth:** AuthRequired  
**Response:** HTML `kb_list.html`  
Loads all non-deleted KnownProblems ordered by `updated_at DESC`, preloads `CreatedBy` and `UpdatedBy` users.

---

### GET `/kb/:id` — Edit / Create KB Article

**Auth:** AuthRequired  
**Response:** HTML `kb_form.html`

- `id = "new"` → empty form for creating
- Numeric `id` → load existing article

---

### POST `/kb/save` — Save KB Article

**Auth:** AuthRequired  
**Content-Type:** `application/x-www-form-urlencoded`

**Form fields:** `id`, `title`, `severity`, `affected_vm`, `support_case`, `description`, `workaround`

**Logic:**
- `id == ""` or `id == "new"` → CREATE + history `change_type = "CREATE"`
- Else → UPDATE + history `change_type = "UPDATE"`
- No empty-title server-side validation

**Response:** 302 `/kb`

---

### POST `/kb/import` — Import KB from File

**Auth:** AuthRequired  
**Content-Type:** `multipart/form-data`

**File field:** `file`

**Validation rules:**
- File required — else 400 HTML error
- Extension must be `.md` or `.adoc` — else 400
- Parser requires exact section headers: `ISSUE TITLE`, `SEVERITY`, `AFFECTED`, `SUPPORT_CASE`, `DESCRIPTION`, `SOLUTION`
- `ISSUE TITLE` and `SEVERITY` cannot be empty

**Side effect:** Creates KnownProblem + `KnownProblemHistory` with `change_type = "IMPORT"`

**Response:** 302 `/kb` on success; HTML 400 on validation errors

---

### GET `/kb/export` — Export KB

**Auth:** AuthRequired  
**Response:** AsciiDoc file download (`Content-Disposition: attachment; filename=knowledge_base_*.adoc`)

---

### GET `/api/kb/search?q=` — KB Autocomplete Search

**Auth:** AuthRequired

| Condition | Response |
|-----------|----------|
| `len(q) < 3` | `[]` (empty JSON array) |
| Match | `[{"id": N, "title": "..."}]` max 5 results |

Match: ILIKE `%q%` on `title`.

---

### GET `/about` — About Page

**Auth:** AuthRequired  
**Response:** HTML `about.html`

---

### GET `/config` — Configuration Panel

**Auth:** AuthRequired + role check  
**Role check:** `session["role"] != "admin"` → 302 `/dashboard`  
**Response:** HTML `configuration.html`

**Template data includes:** GDrive folder ID, integration URLs/credentials (redacted), user list, OAuth authorization URL (if credentials present and no token yet).

---

### POST `/config/save` — Save GDrive Config

**Auth:** AuthRequired (no admin role check in handler)  
**Content-Type:** `application/x-www-form-urlencoded`

**Form fields:**

| Field | Effect |
|-------|--------|
| `folder_id` | Saves `gdrive_folder_id` |
| `credentials` | Saves `gdrive_credentials`; clears `gdrive_token` |
| `auth_code` | Exchanges OAuth code; saves `gdrive_token` |

**Response:** 302 `/config?tab=backup&success=true` (or `&error=...`)

---

### POST `/backup/trigger` — Trigger Backup

**Auth:** AuthRequired  
**Response 200:** `{"status": "started", "message": "Backup started in background"}`

**Side effect:** Launches `gdrive.PerformBackupRoutine()` in a goroutine. Updates `backup_last_run`, `backup_status`, `backup_message` on completion.

---

### POST `/config/integrations` — Save Integration Settings

**Auth:** AuthRequired  
**Content-Type:** `application/x-www-form-urlencoded`

Saves (and clears if empty): `slack_webhook_url`, `teams_webhook_url`, `smtp_host`, `smtp_port`, `smtp_user`, `smtp_pass`, `email_from`, `email_to`, `forklift_url`, `forklift_token`, `ocp_api_url`.

**Response:** 302 `/config?tab=notifications&saved=true`

---

### POST `/config/test?channel=` — Test Integration

**Auth:** AuthRequired

| `channel` param | Action | Response |
|-----------------|--------|----------|
| `slack` | Send test Slack message | 200 `{"message": "Slack test sent"}` or 500 |
| `teams` | Send test Teams card | 200 or 500 |
| `email` | Send test email | 200 or 500 |
| other | — | 500 `{"error": "Unknown channel"}` |

---

### POST `/config/users/create` — Create User

**Auth:** AuthRequired (no admin role check)  
**Content-Type:** `application/x-www-form-urlencoded`

**Form fields:** `username`, `password`, `role`, `email`

**Logic:** bcrypt(cost=10), INSERT; unique constraint violation → redirect with error message.

---

### POST `/config/users/delete/:id` — Delete User

**Auth:** AuthRequired  
**Logic:** Cannot delete self (`session["user_id"] == id`). Soft-delete: sets `deleted_at`.  
**Response:** 302 `/config?tab=users`

---

### POST `/sync/forklift` — Sync Forklift Inventory

**Auth:** AuthRequired  
**Response:** 302 `/dashboard?success=Synced+N+new+VMs` or `?error=...`

---

### POST `/sync/status` — Sync MTV Migration Status

**Auth:** AuthRequired + explicit session check (`user_id == nil` → 401 JSON)

**Response 200 (success):** `{"status": "success", "message": "Updated N VMs"}`  
**Response 200 (error):** `{"status": "error", "message": "<error text>"}` (errors return HTTP 200, not 4xx/5xx)  
**Response 401:** `{"error": "Unauthorized"}`
