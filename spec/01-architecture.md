# 01 — Architecture

## Style

**Fullstack Go monolith** — Server-Side Rendering (SSR). There is no separate SPA build step; the Go binary serves HTML templates, static assets, and a minimal JSON API for frontend interactions.

## Component Diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│                          External Clients                           │
│  Browser  ──────────────────────────────────────────────────────────┤
│  Ansible / Scripts  ─────────────────────────────────────────────── ┤
└──────────────────────────────┬──────────────────────────────────────┘
                               │ HTTPS :8443 / HTTP :8181
                     ┌─────────▼──────────┐
                     │     Caddy Proxy     │
                     │   (caddy:alpine)    │
                     │  TLS termination    │
                     └─────────┬───────────┘
                               │ HTTP :8082 (internal)
           ┌───────────────────▼────────────────────────┐
           │              Go Application                  │
           │            (migration-tracker)               │
           │                                              │
           │  ┌─────────────────────────────────────┐    │
           │  │         Gin HTTP Engine              │    │
           │  │  ┌─────────────┬─────────────────┐  │    │
           │  │  │ Prometheus  │  Session Cookie  │  │    │
           │  │  │ Middleware  │   Middleware      │  │    │
           │  │  └──────┬──────┴────────┬─────────┘  │    │
           │  │         │               │             │    │
           │  │  ┌──────▼───────────────▼──────────┐  │    │
           │  │  │        AuthRequired MW           │  │    │
           │  │  │  (all /dashboard, /kb, etc.)     │  │    │
           │  │  └──────────────┬───────────────────┘  │    │
           │  │                 │                      │    │
           │  │  ┌──────────────▼───────────────────┐  │    │
           │  │  │           Handlers                │  │    │
           │  │  │  auth / vm / incidents / kb /     │  │    │
           │  │  │  config / kpi / sync / report     │  │    │
           │  │  └──┬─────────────┬────────────┬─────┘  │    │
           │  │     │             │            │         │    │
           │  │  GORM ORM   Integrations   GDrive        │    │
           │  └─────┼─────────────┼────────────┼─────────┘    │
           │        │             │            │               │
           └────────┼─────────────┼────────────┼───────────────┘
                    │             │            │
          ┌─────────▼────┐   External APIs   ┌──▼──────────────┐
          │  PostgreSQL  │   ┌────────────┐  │  Google Drive   │
          │  15-alpine   │   │  Forklift  │  │  (OAuth2 REST)  │
          │  (GORM DSN)  │   │  MTV/OCP   │  └─────────────────┘
          └──────────────┘   │  Slack     │
                             │  Teams     │
                             │  SMTP      │
                             └────────────┘

          ┌──────────────────────────────────┐
          │      Observability Stack         │
          │  Prometheus ──scrape──► App:8080 │
          │  Grafana ──query──► Prometheus   │
          └──────────────────────────────────┘
```

## Request → Response Data Flow

```
Browser GET /dashboard
    │
    ▼
Caddy (TLS termination) → HTTP proxy_pass to app:8082
    │
    ▼
Gin router: GET /dashboard
    │
    ├── PrometheusMiddleware: start timer, record request on return
    ├── sessions.Sessions: parse cookie "mysession"
    └── AuthRequired: read session["user_id"]
            │
            ├─ nil → 302 /login  (abort)
            └─ set → c.Next()
                        │
                        ▼
                 ShowDashboard handler
                        │
                 ┌──────┴──────┐
                 │   GORM DB   │
                 │  queries:   │
                 │  - VMs      │
                 │  - clusters │
                 │  - waves    │
                 │  - KB list  │
                 └──────┬──────┘
                        │
                 gin.HTML("dashboard.html", data)
                        │
                        ▼
                 200 OK — HTML page
```

## Layers

| Layer | Package(s) | Responsibility |
|-------|-----------|----------------|
| Entrypoint | `cmd/api/main.go` | Bootstrap: config → DB → metrics sync → Gin → routes → listen |
| Config | `internal/config/` | Load `.env` + OS env vars into `Config` struct |
| Database | `internal/database/` | GORM connection with retry, pool config; test helpers |
| Models | `internal/models/` | GORM struct definitions, DTOs; no business logic |
| Handlers | `internal/handlers/` | All HTTP logic: validation, DB queries, response |
| Middleware | `internal/middleware/` | Auth gate, Prometheus HTTP instrumentation |
| Integrations | `internal/integrations/` | External API clients: Forklift, MTV, Slack, Teams, Email |
| GDrive | `internal/gdrive/` | Google Drive OAuth2 flow + pg_dump upload |
| Templates | `templates/` | Go HTML templates rendered server-side |
| Static | `static/` | JS modules, images served under `/static` |
| Admin CLI | `cmd/admin/` | Standalone binary: DB init, seed, users, backup/restore |

## Key Architectural Decisions

### 1. Schema managed by Admin CLI, not GORM AutoMigrate

Production schema is created/migrated via raw SQL in `cmd/admin/schema.go` (`handleInitDB`). GORM `AutoMigrate` is **commented out** in `cmd/api/main.go` (exists only in test helpers).

**Implication:** GORM struct tags and actual SQL DDL can diverge (documented in `spec/02-data-model.md`). The SQL in `cmd/admin/schema.go` is the source of truth for the database schema.

### 2. No background MTV sync wired in production

`integrations.StartBackgroundSync()` is implemented in `mtv_watcher.go` but is **never called** from `main.go`. MTV status sync is triggered exclusively via `POST /sync/status` (manual button in dashboard UI).

### 3. Session-based auth, no JWT

Authentication uses cookie-backed sessions via `gin-contrib/sessions`. Session data stored in the cookie (encrypted with `SESSION_SECRET`). No JWT, no refresh tokens.

### 4. Config stored in database (AppConfig table)

Runtime configuration (webhook URLs, SMTP credentials, GDrive credentials, Forklift URL/token, OCP API URL) is stored in the `app_configs` key-value table, not in env vars. Only DB connection params and the session secret come from env vars.

### 5. Sync Interval bug

`StartBackgroundSync()` reads `SYNC_INTERVAL` from env and assigns to `intervalMinutes`, but the ticker is hardcoded to `15 * time.Minute` regardless. The env var has no effect even if the watcher were wired.

### 6. Prometheus port mismatch (compose)

`prometheus.yml` scrapes `app:8080`. The compose service sets `PORT=8082`. If the app listens on 8082, Prometheus will receive 404/connection refused on 8080. In the Kubernetes base ConfigMap, no PORT override is set (default `8080`), so Prometheus scraping works correctly in K8s but may fail in compose.

## Port Map (compose)

| Service | Internal port | External port | Purpose |
|---------|--------------|---------------|---------|
| app | 8082 | — (no host port exposed) | HTTP API |
| db | 5432 | 5440 | PostgreSQL |
| prometheus | 9090 | 9191 | Prometheus UI |
| grafana | 3000 | 3001 | Grafana UI |
| caddy | 80 | 8181 | HTTP redirect |
| caddy | 443 | 8443 | HTTPS main entry |
