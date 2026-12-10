# 12 — Development Setup

## Prerequisites

| Tool | Version | Purpose |
|------|---------|---------|
| Go | 1.26+ | Build binaries |
| Podman | any | Container runtime (or Docker) |
| Make | any | Build/task automation |
| PostgreSQL client | 15+ | `pg_dump` / `psql` (for backup/restore only) |
| `xcode-select` | — | macOS only — not required (CGO_ENABLED=0) |

**Note:** `CGO_ENABLED=0` means no C compiler (clang/gcc) is needed. The build is fully static.

---

## First-Time Setup: `go.mod` and `go.sum`

`go.mod` and `go.sum` are **gitignored** and absent from a fresh clone. They must be created before any build:

```bash
go mod init migration-tracker
go mod tidy
```

`go mod tidy` will download all dependencies and populate `go.sum`. Requires internet access (or a configured Go module proxy).

**Module name:** `migration-tracker` (must match exactly — used in import paths like `migration-tracker/internal/config`).

---

## macOS Local Setup Script

**File:** `init-mac.sh`  
**Usage:**

```bash
./init-mac.sh            # tmp mode (default) — PostgreSQL without volume
./init-mac.sh tmp        # same as above
./init-mac.sh persistent # PostgreSQL with named volume migration-tracker-pg-data
```

### What it does (4 steps)

1. **Check `go.mod`** — if missing, run `go mod init migration-tracker`
2. **Check `go.sum`** — if missing, run `go mod tidy`
3. **Compile API** — `make build` → `./migration-tracker`
4. **Start PostgreSQL** container (Podman or Docker):
   - `tmp` mode: `podman run -d --rm --name migration-tracker-db ...` (no volume mount)
   - `persistent` mode: adds `-v migration-tracker-pg-data:/var/lib/postgresql/data`
5. **Wait for PostgreSQL** to be ready (`pg_isready` polling, up to 45s)
6. **Initialize DB** — `make cli-setup` (builds CLI → init schema → create users → seed KB catalog)
7. **Start API** — `make run` → `./migration-tracker` (blocking, in foreground)

### Environment Variables Used

The script loads `.env` if present, then applies defaults:

| Variable | Default |
|----------|---------|
| `DB_HOST` | `localhost` |
| `DB_PORT` | `5432` (or your `.env` value) |
| `DB_USER` | `migration_user` |
| `DB_PASSWORD` | `1q2w3e` |
| `DB_NAME` | `migration_tracker` |
| `SESSION_SECRET` | `segredo-migration-local` |

**Tip:** Create a `.env` file with your values before running the script. The script respects existing `.env` values.

### Container Engine Detection

The script auto-detects the container runtime:

1. `$CONTAINER_TOOL` env var (if set and executable)
2. `podman` (if in PATH)
3. `docker` (if in PATH)
4. Exits with error if neither found

### Podman Machine (macOS)

If Podman machine is not running, the script:
1. Checks if a machine exists (`podman machine list`)
2. If not → `podman machine init`
3. Starts machine: `podman machine start` (ignores "already running" error)
4. Waits up to 90s for `podman info` to respond

**Known issue:** After a crash or unclean stop, `podman machine start` may return "already running" but fail to respond. Fix:
```bash
podman machine stop --force 2>/dev/null || true
sleep 3
podman machine start
```

---

## Manual Setup (without init-mac.sh)

### Step 1: Initialize Go module

```bash
go mod init migration-tracker
go mod tidy
```

### Step 2: Create `.env`

```bash
cat > .env << 'EOF'
DB_HOST=localhost
DB_PORT=5432
DB_USER=migration_user
DB_PASSWORD=1q2w3e
DB_NAME=migration_tracker
PORT=8082
ADMIN_PASSWORD=1q2w3e
SESSION_SECRET=dev-secret
SYNC_INTERVAL=10
EOF
```

### Step 3: Start PostgreSQL

**Temporary (data lost on stop):**
```bash
podman run -d --rm \
  --name migration-tracker-db \
  -e POSTGRES_USER=migration_user \
  -e POSTGRES_PASSWORD=1q2w3e \
  -e POSTGRES_DB=migration_tracker \
  -p 5432:5432 \
  postgres:15-alpine
```

**Persistent:**
```bash
podman run -d --rm \
  --name migration-tracker-db \
  -e POSTGRES_USER=migration_user \
  -e POSTGRES_PASSWORD=1q2w3e \
  -e POSTGRES_DB=migration_tracker \
  -p 5432:5432 \
  -v migration-tracker-pg-data:/var/lib/postgresql/data \
  postgres:15-alpine
```

### Step 4: Initialize Database

```bash
make cli-setup
# Equivalent to:
# make cli-init   → ./admin-cli -init_db
# make cli-users  → create admin/lagomes/liz
# make cli-catalog → ./admin-cli -seed-catalog
```

### Step 5: Run API

```bash
make run
# Equivalent to: ./migration-tracker
# API available at: http://localhost:8082
```

---

## Makefile Quick Reference

### Build

| Target | Command | Output |
|--------|---------|--------|
| `make build` | `go build -o migration-tracker ./cmd/api` | `./migration-tracker` |
| `make build-cli` | `go build -o admin-cli ./cmd/admin` | `./admin-cli` |
| `make run` | `./migration-tracker` | API on `$PORT` |
| `make test` | `go test -v ./...` | Test results |
| `make clean` | Remove binaries | — |

### Cross-Platform Release

| Target | Output |
|--------|--------|
| `make build-linux` | `bin/migration-tracker-linux-amd64.tar.gz` |
| `make build-windows` | `bin/migration-tracker-windows-amd64.zip` |
| `make build-mac-intel` | `bin/migration-tracker-darwin-amd64.tar.gz` |
| `make build-mac-arm` | `bin/migration-tracker-darwin-arm64.tar.gz` |
| `make checksums` | `bin/checksums.txt` (SHA256) |

### DB Lifecycle

| Target | What it runs |
|--------|-------------|
| `make cli-init` | `./admin-cli -init_db` |
| `make cli-catalog` | `./admin-cli -seed-catalog` |
| `make cli-seed` | `./admin-cli -populate -reset` |
| `make cli-users` | Create admin/lagomes/liz |
| `make cli-setup` | init → users → catalog (first-time setup) |
| `make cli-backup` | `./admin-cli -backup` |
| `make cli-restore FILE=path.tar.gz` | `./admin-cli -restore path.tar.gz` |

---

## Default Users After `make cli-setup`

| Username | Role | Password |
|----------|------|----------|
| `admin` | admin | value of `ADMIN_PASSWORD` (default `1q2w3e`) |
| `lagomes` | admin | same |
| `liz` | user | same |

**Login URL:** `http://localhost:8082/login` (local) or `https://localhost:8443/login` (compose with Caddy)

---

## Running Tests

```bash
make test
# or
go test -v ./...
```

**Test database:** By default, tests use SQLite in-memory (`:memory:`). To test against PostgreSQL, set `TEST_DB_DSN`:

```bash
TEST_DB_DSN="host=localhost port=5432 user=migration_user password=1q2w3e dbname=migration_tracker sslmode=disable" go test -v ./...
```

---

## Full Stack (compose)

To run the complete stack including Caddy, Prometheus, Grafana:

```bash
make up                     # start all services
make container-setup-prod   # init DB (first run only)
make container-seed-fake    # optional: load demo data
```

Access:
- App: `https://localhost:8443`
- Grafana: `http://localhost:3001`
- Prometheus: `http://localhost:9191`
- PostgreSQL: `localhost:5440`
