# 07 — Frontend

The frontend uses **Server-Side Rendering (SSR)** via Go HTML templates. There is no SPA build step. All pages are rendered by the Go server; JavaScript is used for client-side interactivity only (modals, AJAX calls, chart rendering).

---

## Template Files

Templates are in `templates/`. Loaded via `r.LoadHTMLGlob("templates/*")`.

### `_menu.html`

Shared navigation bar included by all page templates.

**Data required:**
- `.Username` — displayed in nav
- `.Role` — shows "Config" link only if `== "admin"`
- `.ActivePage` — highlights current nav item

**Nav items:** Operations (→ dashboard), KPIs, Incidents, Knowledge Base, About, Config (admin only), Logout

---

### `login.html`

Full-screen login page with OpenShift Virtualization background image.

**Data required:**
- `.Error` — string displayed as error alert (empty string = no alert shown)

**Form:** POST `/login` with `username` and `password` fields.

---

### `dashboard.html`

Main operational interface. Most complex template.

**Data required:**

| Key | Type | Description |
|-----|------|-------------|
| `.VMs` | `[]VM` | Paginated VM list |
| `.Total` | `int64` | Total VMs matching filters |
| `.Page` | `int` | Current page number |
| `.TotalPages` | `int` | Total number of pages |
| `.Clusters` | `[]string` | Distinct cluster values for filter dropdown |
| `.Waves` | `[]string` | Distinct wave values for filter dropdown |
| `.KnownProblems` | `[]KnownProblem` | For incident-create modal KB selection |
| `.Username` | `string` | Session username |
| `.Role` | `string` | Session role |
| `.Stages` | `[]string` | Status values for filter: `["PRE_CHECK", "APPROVED", "MIGRATING", "CUTOVER", "POS_CHECK", "COMPLETED", "ROLLBACK", "FAILED"]` |
| `.FilterHostname` | `string` | Reflected filter |
| `.FilterCluster` | `string` | Reflected filter |
| `.FilterWave` | `string` | Reflected filter |
| `.FilterStatus` | `string` | Reflected filter |
| `.FilterType` | `string` | Reflected filter |

**UI Features:**

| Feature | How |
|---------|-----|
| New VM | Button → inline form POST `/create` |
| Sync Forklift | Button → `triggerSync()` → POST `/sync/forklift` |
| Sync MTV Status | Button → `triggerStatusSync()` → POST `/sync/status` |
| Google Drive Backup | Button → `triggerBackup()` → POST `/backup/trigger` |
| CSV Export | Link GET `/export` |
| Filter bar | hostname, cluster, wave, status, type → `applyFilters()` → GET `/dashboard?...` |
| Pagination | `goToPage(n)` → GET with `page=n` |
| Bulk select | Checkboxes + "Select all"; `updateBulkCounter()` updates badge |
| Bulk update | Select status + note → POST `/bulk-update` |
| VM row update | `openUpdateModal(id)` → modal with status/hours/note → POST `/update/:id` |
| VM history | `loadHistory(id)` → GET `/history/:id` → renders timeline DOM |
| Incident report | `setupIncidentModal(vmId)` → modal with category/KB/severity/description → POST `/incident/create` |
| Success/error toast | `?success=` or `?error=` URL params → auto-shown toast |

**Loads:** `dashboard.js`

---

### `incidents.html`

Incident management center.

**Data required:**

| Key | Type |
|-----|------|
| `.Incidents` | `[]Incident` (with VM, User, KnownProblem preloaded) |
| `.KnownProblems` | `[]KnownProblem` |
| `.Users` | `[]User` |
| `.OpenCount` | `int` |
| `.CriticalCount` | `int` |
| `.ResolvedCount` | `int` |
| `.FilterHostname`, `.FilterCategory`, etc. | reflected filters |

**UI Features:** Filter bar, incident table with edit/view modal, resolve modal. Uses **inline JavaScript** (not the external `incident.js` file).

**Order:** Open first, severity CRITICAL→LOW→MEDIUM→HIGH, created_at DESC

---

### `kpi.html` (English)

KPI analytical dashboard.

**Data required:** `window.kpiData` JSON object injected via Go template using the custom `json` template function.

**KpiData structure:**
```javascript
{
  statusCounts: {PRE_CHECK: N, APPROVED: N, ...},
  waveSummary: [{wave, total, completed, percentage}],
  dailyCounts: [{date, count}],
  leadTimeHist: {lt1h: N, h1to4: N, h4to8: N, h8to24: N, gt24h: N},
  avgMigratingMinutes: N,
  incidentsBySeverity: {CRITICAL: N, HIGH: N, MEDIUM: N, LOW: N},
  incidentsByCategory: [{category, count}],
  incidentDurationHist: {lt1h: N, h1to4: N, h4to24: N, gt24h: N},
  topIncidentStats: [{vm_hostname, problem_title, count}],
  topMigrators: [{username, count}],
  topResolvers: [{username, count}],
  totalVMs: N,
  completedVMs: N,
  rollbackVMs: N,
  failedVMs: N,
  successRate: N.NN,
  plannedHours: [{wave, hours}],
  actualHours: [{wave, hours}],
  preCheckHist: {...},
  cutoverHist: {...},
  posCheckHist: {...},
  coldCount: N,
  warmCount: N,
  openIncidents: N,
  criticalLast24h: N,
  avgResolutionMinutes: N,
  ...
}
```

**Chart canvases (EN version):**

| Canvas ID | Type | Data |
|-----------|------|------|
| `incidentMixChart` | Stacked bar | Incident severity over time |
| `categoryChart` | Doughnut | Incidents by category |
| `typeChart` | Doughnut | Cold vs warm VMs |
| `lineChart` | Line | Daily completed VMs |
| `statusChart` | Doughnut | VM status distribution |
| `waveChart` | Stacked bar | Wave completion progress |
| `bottleneckChart` | Horizontal bar | Avg time per stage |
| `leadTimeHist` | Bar | Lead time histogram |
| `preCheckHist` | Bar | PRE_CHECK duration histogram |
| `cutoverHist` | Bar | CUTOVER duration histogram |
| `posCheckHist` | Bar | POS_CHECK duration histogram |
| `incidentDurHist` | Bar | Incident resolution duration histogram |
| `topMigratorsChart` | Horizontal bar | Top 5 migrators leaderboard |
| `topResolversChart` | Horizontal bar | Top 5 resolvers leaderboard |
| `capacityChart` | Grouped bar | Planned vs actual hours by wave |
| `failureChart` | Doughnut | ROLLBACK vs FAILED breakdown |

**Email report modal:** Collects filter context + captures chart images as base64 → POST `/kpi/send-report`

**Loads:** `kpi.js`

---

### `kpi.ptbr.html` (Portuguese)

PT-BR twin of `kpi.html`. Fewer charts (no `categoryChart`, no `failureChart`, no FAILED card).  
Same `kpi.js` file.

---

### `configuration.html` (English)

Admin settings panel. Organized into tabs.

**Tabs:**

| Tab | `?tab=` value | Content |
|-----|--------------|---------|
| Users | `users` | User list (username/role/email); create user form; soft-delete buttons |
| Backup & Drive | `backup` | Google credentials.json upload; folder ID; OAuth auth code; manual backup trigger |
| Notifications | `notifications` | Slack URL, Teams URL, SMTP config; test buttons for each channel |
| OpenShift / MTV | `ocp` | Forklift URL, OCP API URL, token; oc login guide snippet |

**Access:** Only rendered for `role == "admin"`. Non-admin users are redirected at the handler level.

**Loads:** `dashboard.js` + `configuration.js`

---

### `configuration.ptbr.html` (Portuguese)

PT-BR twin of `configuration.html`.

---

### `kb_list.html`

Knowledge Base article list.

**Features:** Export AsciiDoc; import `.md`/`.adoc` (modal with file upload); New Article button; table with title, severity badge, affected VM, author, updated date.

---

### `kb_form.html`

Create / edit KB article form.

**Fields:** Title (with autocomplete via `GET /api/kb/search`), Severity select, Affected VM, RHEL Case URL, Description (textarea), Workaround (textarea)

**Sidebar:** If editing → shows `KnownProblemHistory` audit trail; if new → shows tips.

**Form:** POST `/kb/save`

---

### `about.html`

Author profile page. Static content: Lauro de Paula Gomes, LinkedIn, email, Red Hat disclaimer, tech stack icons.

---

### `index.html`

Legacy simpler VM dashboard with direct update modal. Superseded by `dashboard.html`. Retained for reference.

---

## JavaScript Modules

All files are in `static/js/`. Served under `/static/js/` path.

---

### `dashboard.js`

Loaded by `dashboard.html` and `configuration.html`.

| Function | Description |
|----------|-------------|
| `showToast(msg, type)` | Display Bootstrap toast notification |
| Auto-run on load | Check `?success=` / `?error=` URL params → show toast |
| `goToPage(n)` | Rebuild current URL with `page=n` and navigate |
| `applyFilters()` | Read filter inputs → navigate to `/dashboard?hostname=&cluster=&wave=&status=&type=` |
| `toggleSelectAll(cb)` | Toggle all VM row checkboxes |
| `updateBulkCounter()` | Update bulk-action badge with selected count |
| `openUpdateModal(id, hostname, status, hours, note)` | Populate and show status-update modal |
| COMPLETED guard | In update modal: if new status == "COMPLETED" and hours == 0 → require hours input |
| `loadHistory(vmId)` | GET `/history/:vmId` → render timeline items into modal DOM |
| `setupIncidentModal(vmId, hostname)` | Populate incident-create modal with VM data |
| `sortTable(col)` | Client-side table sort by clicking column header |
| `triggerBackup()` | POST `/backup/trigger` → show toast with response |
| `triggerSync()` | Submit form to POST `/sync/forklift` |
| `triggerStatusSync()` | POST `/sync/status` (with CSRF via session cookie) → show toast |

---

### `kpi.js`

Loaded by `kpi.html` and `kpi.ptbr.html`.

| Function | Description |
|----------|-------------|
| `createOrUpdateChart(id, config)` | Create new Chart.js instance or destroy + recreate existing |
| Chart initialization | Reads `window.kpiData` and creates all chart instances on page load |
| `prepareEmailReport()` | Iterates all canvases → captures `.toDataURL('image/png')` as base64 |
| `sendReport()` | Collect filter context from URL params + chart images → POST `/kpi/send-report` as JSON → show result toast |

**Chart.js version:** Loaded from CDN (not bundled).

---

### `configuration.js`

Loaded by `configuration.html` and `configuration.ptbr.html`.

| Function | Description |
|----------|-------------|
| Auto-run on load | Read `?tab=` URL param → activate correct Bootstrap tab |
| `testIntegration(channel)` | POST `/config/test?channel={channel}` → show success/error toast (uses `showToast` from `dashboard.js`) |
| `copyToClipboard(text)` | Copy text to clipboard (used for oc login command snippets in MTV tab) |

---

### `incident.js`

Alternate/older incident modal helpers. **NOT loaded by `incidents.html`** (the incidents page uses inline scripts for richer functionality with category support). Retained for reference or future use.

| Function | Description |
|----------|-------------|
| `setupModal(incidentId, vmId, severity, description)` | Basic incident view modal (no category) |
| `setupResolve(incidentId)` | Resolve modal |
| `applyIncidentFilters()` | Filter form submission (references `#filterUser` element) |

---

## Template Custom Functions

Registered in `cmd/api/main.go`:

| Function | Usage | Effect |
|----------|-------|--------|
| `json` | `{{json .Data}}` | Marshals Go value to JSON, returns `template.JS` (safe for inline `<script>`) |

Used primarily to inject `window.kpiData = {{json .KPIData}}` in `kpi.html`.
