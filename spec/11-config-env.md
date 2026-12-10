# 11 — Configuration & Environment Variables

## Loading Mechanism

Environment variables are loaded using `github.com/joho/godotenv`:

```go
godotenv.Load()  // silent if .env not found
```

Called in two places:
1. `internal/config/LoadConfig()` — for the HTTP API server
2. `cmd/admin/main.go` — for the admin CLI

If `.env` does not exist, the OS environment variables are used directly. Both binaries fall back to hardcoded defaults for most values.

---

## `internal/config/Config` Struct

Loaded by `config.LoadConfig()`. Used by the API server startup and database connection.

| Field | Env Var | Default | Type | Consumer |
|-------|---------|---------|------|---------|
| `DBHost` | `DB_HOST` | `"localhost"` | string | GORM DSN |
| `DBPort` | `DB_PORT` | `"5432"` | string | GORM DSN |
| `DBUser` | `DB_USER` | `"postgres"` | string | GORM DSN |
| `DBPassword` | `DB_PASSWORD` | `"postgres"` | string | GORM DSN |
| `DBName` | `DB_NAME` | `"postgres"` | string | GORM DSN |
| `Secret` | `SESSION_SECRET` | `"super-secret-key"` | string | Cookie store |
| `DBMaxOpenConns` | `DB_MAX_OPEN_CONNS` | `25` | int | Connection pool |
| `DBMaxIdleConns` | `DB_MAX_IDLE_CONNS` | `5` | int | Connection pool |

---

## Additional Env Vars (read outside Config struct)

These variables are read directly via `os.Getenv()` in various parts of the codebase:

| Env Var | Where read | Default | Purpose |
|---------|-----------|---------|---------|
| `PORT` | `cmd/api/main.go` | `"8080"` | HTTP listen port |
| `GIN_MODE` | `cmd/api/main.go` | `""` (debug) | Gin mode; `"release"` for production |
| `SYNC_INTERVAL` | `internal/integrations/mtv_watcher.go` | `15` (min) | MTV background sync interval (bug: ticker hardcoded to 15m regardless) |
| `ADMIN_PASSWORD` | `Makefile` | `1q2w3e` | Used by Makefile `cli-users` / `container-setup-prod` targets |
| `TEST_DB_DSN` | `internal/database/db_test.go` | SQLite `:memory:` | Override DB for tests; if set, uses PostgreSQL |
| `CONTAINER_TOOL` | `Makefile` | `podman` | Container runtime for `make up/down/logs` |
| `TAG` | `compose.yml` | `latest` | Docker image tag |

---

## Database DSN Construction

```
host={DBHost} user={DBUser} password={DBPassword} dbname={DBName} port={DBPort} sslmode=disable TimeZone=America/Sao_Paulo
```

Connection retry: up to 16 attempts, 2-second sleep between attempts.

Pool configuration:
```go
sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)    // default 25
sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)    // default 5
sqlDB.SetConnMaxLifetime(1 * time.Hour)
```

---

## Runtime Configuration (stored in database)

These are NOT environment variables. They are stored in the `app_configs` table and managed via `GET /config` admin panel:

| Key | Description | Set via |
|-----|-------------|---------|
| `slack_webhook_url` | Slack Incoming Webhook URL | Admin panel → Notifications tab |
| `teams_webhook_url` | Teams Incoming Webhook URL | Admin panel → Notifications tab |
| `smtp_host` | SMTP server hostname | Admin panel → Notifications tab |
| `smtp_port` | SMTP port | Admin panel → Notifications tab |
| `smtp_user` | SMTP username | Admin panel → Notifications tab |
| `smtp_pass` | SMTP password | Admin panel → Notifications tab |
| `email_from` | Sender email address | Admin panel → Notifications tab |
| `email_to` | Recipient for incident alerts | Admin panel → Notifications tab |
| `forklift_url` | Forklift REST API URL | Admin panel → OpenShift/MTV tab |
| `forklift_token` | Bearer token (Forklift + OCP API) | Admin panel → OpenShift/MTV tab |
| `ocp_api_url` | OpenShift API base URL | Admin panel → OpenShift/MTV tab |
| `gdrive_folder_id` | Google Drive folder ID for backups | Admin panel → Backup tab |
| `gdrive_credentials` | OAuth2 client JSON (full string) | Admin panel → Backup tab |
| `gdrive_token` | OAuth2 token JSON (after auth code exchange) | Admin panel → Backup tab (auto-set) |
| `backup_last_run` | ISO timestamp of last backup | Set automatically by backup routine |
| `backup_status` | `"success"` or `"error"` | Set automatically by backup routine |
| `backup_message` | Human-readable backup result | Set automatically by backup routine |

---

## `.env` File Reference

The `.env` file is loaded by both the API server and the admin CLI. It is **gitignored** and must be created manually.

### Minimal `.env` for local development

```bash
# Database connection
DB_HOST=localhost
DB_PORT=5432
DB_USER=migration_user
DB_PASSWORD=your_db_password_here
DB_NAME=migration_tracker

# API server
PORT=8082
SESSION_SECRET=your-session-secret-here

# Admin CLI
ADMIN_PASSWORD=your_admin_password_here

# MTV sync interval (minutes) — currently has no effect due to bug
SYNC_INTERVAL=10
```

### `.env` for Docker Compose (overrides Dockerfile baked values)

In compose mode, env vars are defined directly in `compose.yml` under the `app` service. The `.env` file in the project root is baked into the Docker image at build time (`COPY .env .env`). This is a security concern for production — use K8s Secrets instead.

### `.env` for Kubernetes

Do not use a `.env` file. Provide configuration via:
- `ConfigMap` (`migration-tracker-config`): non-sensitive values
- `Secret` (`migration-tracker-secrets`): `SESSION_SECRET`, `DB_PASSWORD`

---

## Environment Variable Priority (runtime)

1. OS environment variables (highest priority)
2. `.env` file (loaded by godotenv, only if file exists)
3. `Config` struct defaults (lowest priority)

---

## Security Checklist

| Item | Status | Notes |
|------|--------|-------|
| `.env` in `.gitignore` | Yes | Never commit `.env` |
| DB password default | Weak (`"postgres"`) | Must override in production |
| SESSION_SECRET default | Weak (`"super-secret-key"`) | Must override — cookie forgery risk |
| Compose hardcodes DB password | Yes (`1q2w3e`) | Not for production use |
| `.env` baked into Docker image | Yes | Security risk; use K8s Secrets |
| SMTP password in DB | Yes | Stored as plaintext in `app_configs` |
| GDrive credentials in DB | Yes | Stored as plaintext JSON in `app_configs` |
| Forklift token in DB | Yes | Stored as plaintext in `app_configs` |
