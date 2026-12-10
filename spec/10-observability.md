# 10 — Observability

## Overview

The application exposes metrics in Prometheus format at `GET /metrics` (public endpoint, no auth). A Prometheus instance scrapes this endpoint and Grafana visualizes the data.

---

## Health Probes

Both endpoints are public (no authentication).

### `GET /healthz` — Liveness Probe

**Handler:** `LivenessProbe`  
**Purpose:** Signals that the process is alive and Gin is responding.  
**Always returns 200** regardless of DB state.

```json
{"status": "alive", "system": "migration-tracker"}
```

### `GET /readyz` — Readiness Probe

**Handler:** `ReadinessProbe`  
**Purpose:** Signals that the application is ready to serve traffic (DB connection verified).

**Success (200):**
```json
{"status": "ready", "db": "connected"}
```

**Failure (503):**
```json
{"status": "not_ready", "error": "<db error message>"}
```

**Logic:** Gets `*sql.DB` from GORM, calls `Ping()`. Kubernetes/OpenShift uses this to gate traffic routing.

**Kubernetes probe config (base):**
```yaml
livenessProbe:
  httpGet:
    path: /healthz
    port: 8080
  initialDelaySeconds: 30
  periodSeconds: 30
  timeoutSeconds: 5

readinessProbe:
  httpGet:
    path: /readyz
    port: 8080
  initialDelaySeconds: 10
  periodSeconds: 10
  timeoutSeconds: 3
```

---

## Prometheus Metrics

**Package:** `internal/middleware/prometheus.go`  
**Registration:** All metrics registered with `prometheus.MustRegister` at package init.

### HTTP Metrics (all requests)

#### `http_requests_total`

| Property | Value |
|----------|-------|
| Type | CounterVec |
| Labels | `path`, `method`, `status` |
| Description | Total HTTP requests |
| `path` note | Uses `gin.FullPath()` — empty paths (e.g., unmatched routes) → label `"unknown"` |

#### `http_request_duration_seconds`

| Property | Value |
|----------|-------|
| Type | HistogramVec |
| Labels | `path`, `method`, `status` |
| Buckets | `prometheus.DefBuckets` (0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10 seconds) |
| Description | HTTP request duration |

### Business Metrics

#### `migration_tracker_vms_created_total`

| Property | Value |
|----------|-------|
| Type | Counter |
| Labels | None |
| Description | Total VMs created via the dashboard |
| Incremented by | `POST /create` → `CreateVM` on success |
| **Bug** | Actually incremented on success path — correct behavior |

#### `migration_tracker_incidents_total`

| Property | Value |
|----------|-------|
| Type | CounterVec |
| Labels | `severity` |
| Description | Total incidents reported, by severity |
| Incremented by | `POST /incident/create` → `CreateIncident` |
| **Bug** | Incremented in the **DB error branch**, not the success branch. Counts failed incident creations instead of successful ones. |

#### `migration_tracker_migrations_completed_total`

| Property | Value |
|----------|-------|
| Type | Counter |
| Labels | None |
| Description | Total VMs reaching COMPLETED status |
| Incremented by | `POST /update/:id` when new status == `"COMPLETED"` |

#### `migration_tracker_csv_downloads_total`

| Property | Value |
|----------|-------|
| Type | Counter |
| Labels | None |
| Description | Total CSV exports |
| Incremented by | `GET /export` |

### Startup Sync

At boot, `syncMetricsOnStartup()` queries the database and sets counters to current DB values:

```go
// Approximate sequence (not atomic)
VmsCreated.Add(float64(totalVMs))
MigrationsCompleted.Add(float64(completedVMs))
for _, row := range severityCounts {
    IncidentsReported.With(severity).Add(float64(row.total))
}
```

This ensures Prometheus counters don't reset to 0 on every restart.

---

## Prometheus Scrape Configuration

**File:** `prometheus.yml`

```yaml
global:
  scrape_interval: 5s

scrape_configs:
  - job_name: 'migration-tracker-app'
    metrics_path: '/metrics'
    static_configs:
      - targets: ['app:8080']
```

**Scrape interval:** 5 seconds (aggressive — suitable for real-time war-room monitoring).

**Known issue:** Target is `app:8080`. In compose, the app container listens on `PORT=8082`. This means Prometheus scraping will fail in compose unless `PORT` is set to `8080` or the scrape config is updated to `app:8082`. In Kubernetes, the base ConfigMap does not set PORT, so Go defaults to `8080` — scraping works correctly in K8s.

---

## Grafana

### Access

- Compose: `http://localhost:3001`
- Default admin credentials: `admin` / `admin`
- Self-signup disabled (`GF_USERS_ALLOW_SIGN_UP=false`)

### Provisioning

Grafana is auto-provisioned on startup:

| Path | Content |
|------|---------|
| `grafana/provisioning/datasources/` | Prometheus datasource pointing to `http://prometheus:9090` |
| `grafana/provisioning/dashboards/` | Dashboard provider — loads from `/var/lib/grafana/dashboards` |
| `grafana/dashboards/` | Dashboard JSON files (version-controlled) |

### Dashboard Content

The Grafana dashboard visualizes the Prometheus metrics:

- HTTP request rate and duration by endpoint
- VM creation rate
- Migration completions over time
- Incident rate by severity
- CSV export rate

---

## Metrics Middleware Flow

```
Request arrives
    │
    ├── PrometheusMiddleware: start := time.Now()
    │
    ├── [handler executes]
    │
    └── PrometheusMiddleware (deferred):
            path := c.FullPath()  // "" → "unknown"
            method := c.Request.Method
            status := strconv.Itoa(c.Writer.Status())
            duration := time.Since(start).Seconds()
            
            http_requests_total.WithLabelValues(path, method, status).Inc()
            http_request_duration_seconds.WithLabelValues(path, method, status).Observe(duration)
```
