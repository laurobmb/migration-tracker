# 09 — Infrastructure & Deployment

## Binaries Produced

Two Go binaries are built from this repository:

| Binary | Source | Purpose |
|--------|--------|---------|
| `migration-tracker` | `cmd/api/` | HTTP server — the main application |
| `admin-cli` | `cmd/admin/` | Headless CLI for DB lifecycle operations |

---

## Dockerfile

**File:** `Dockerfile`  
**Multi-stage build.**

### Stage 1: `builder` (`golang:1.25-alpine`)

```dockerfile
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o migration-tracker ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o admin-cli ./cmd/admin
```

Both binaries are built with `CGO_ENABLED=0` for fully static binaries.

### Stage 2: Final (`alpine:latest`)

```dockerfile
FROM alpine:latest
RUN apk add --no-cache ca-certificates tzdata postgresql-client
WORKDIR /app
COPY --from=builder /app/migration-tracker .
COPY --from=builder /app/admin-cli .
COPY templates/ templates/
COPY static/ static/
COPY .env .env
EXPOSE 8080
CMD ["./migration-tracker"]
```

**Key points:**
- `postgresql-client` provides `pg_dump` and `psql` for backup/restore functionality
- `.env` file is baked into the image (not a secret-safe practice for production; override via env vars or K8s secrets)
- Default `EXPOSE 8080` but compose overrides `PORT=8082` via environment variable
- Image published to: `quay.io/lagomes/migration-tracker-api:{TAG}`

---

## Docker Compose

**File:** `compose.yml`

### Services

#### `app` — Migration Tracker API

```yaml
build: .
container_name: migration-tracker-api
image: quay.io/lagomes/migration-tracker-api:${TAG:-latest}
restart: unless-stopped
environment:
  - GIN_MODE=release
  - PORT=8082
  - DB_HOST=db
  - DB_USER=migration_user
  - DB_PASSWORD=1q2w3e
  - DB_NAME=migration_tracker
  - DB_PORT=5432
  - SESSION_SECRET=segredo-migration-local
  - TZ=America/Sao_Paulo
depends_on:
  - db
# No host port exposed — Caddy proxies internally
```

#### `db` — PostgreSQL 15

```yaml
image: postgres:15-alpine
container_name: migration-tracker-compose-db
restart: unless-stopped
environment:
  - POSTGRES_USER=migration_user
  - POSTGRES_PASSWORD=1q2w3e
  - POSTGRES_DB=migration_tracker
  - TZ=America/Sao_Paulo
volumes:
  - postgres_data:/var/lib/postgresql/data
ports:
  - "5440:5432"   # host 5440 → container 5432
```

#### `prometheus` — Prometheus

```yaml
image: prom/prometheus:latest
container_name: migration-tracker-prometheus
restart: unless-stopped
volumes:
  - ./prometheus.yml:/etc/prometheus/prometheus.yml:Z
  - prometheus_data:/prometheus
command:
  - '--config.file=/etc/prometheus/prometheus.yml'
  - '--storage.tsdb.path=/prometheus'
  - '--storage.tsdb.retention.time=15d'
ports:
  - "9191:9090"   # host 9191 → container 9090
depends_on:
  - app
```

#### `grafana` — Grafana

```yaml
image: grafana/grafana:latest
container_name: migration-tracker-grafana
restart: unless-stopped
environment:
  - GF_SECURITY_ADMIN_PASSWORD=admin
  - GF_USERS_ALLOW_SIGN_UP=false
volumes:
  - grafana_data:/var/lib/grafana
  - ./grafana/provisioning:/etc/grafana/provisioning:Z
  - ./grafana/dashboards:/var/lib/grafana/dashboards:Z
ports:
  - "3001:3000"   # host 3001 → container 3000
depends_on:
  - prometheus
```

#### `caddy` — Reverse Proxy

```yaml
image: caddy:alpine
restart: unless-stopped
ports:
  - "8181:80"    # host 8181 → HTTP
  - "8443:443"   # host 8443 → HTTPS
volumes:
  - caddy_data:/data
  - caddy_config:/config
  - ./Caddyfile:/etc/caddy/Caddyfile:Z
depends_on:
  - app
```

**Caddyfile:** Configures reverse proxy from `{$HOST:app.migrationtracker.com.br}` → `migration-tracker-api:8082`.

### Named Volumes

| Volume | Used by |
|--------|---------|
| `postgres_data` | db — persists PostgreSQL data |
| `prometheus_data` | prometheus — persists metrics |
| `grafana_data` | grafana — persists dashboards/config |
| `caddy_data` | caddy — persists TLS certificates |
| `caddy_config` | caddy — persists Caddy config |

### Port Summary (compose)

| Host Port | Container Port | Service | Purpose |
|-----------|---------------|---------|---------|
| 5440 | 5432 | db | PostgreSQL direct access |
| 9191 | 9090 | prometheus | Prometheus UI |
| 3001 | 3000 | grafana | Grafana UI |
| 8181 | 80 | caddy | HTTP (redirect) |
| 8443 | 443 | caddy | HTTPS main entry |

### Compose Quickstart

```bash
# Start all services
make up                          # podman compose up -d --build

# Initialize DB (first time only)
make container-setup-prod        # init + users + catalog inside container

# Seed demo data (optional)
make container-seed-fake         # -populate -reset inside container

# Tear down
make down                        # podman compose down
make clean-data                  # podman compose down -v  (removes volumes!)
```

---

## Kubernetes / OpenShift

**Manifests:** `kubernetes/` directory, using **Kustomize**.

### Base (`kubernetes/base/`)

Namespace: `migration-tracker`

| Resource | Kind | Name | Notes |
|----------|------|------|-------|
| ConfigMap | ConfigMap | `migration-tracker-config` | GIN_MODE=release, DB_HOST=postgres-service, DB_PORT=5432, DB_USER=migration_user, DB_NAME=migration_tracker, DB_MAX_OPEN_CONNS=25, DB_MAX_IDLE_CONNS=5 |
| Secret | Secret | `migration-tracker-secrets` | SESSION_SECRET, DB_PASSWORD (base64) |
| ServiceAccount | ServiceAccount | `migration-tracker` | App service account |
| PVC | PersistentVolumeClaim | `migration-tracker-postgres-pvc` | 10Gi ReadWriteOnce |
| Deployment | Deployment | `migration-tracker-postgres` | postgres:15-alpine, probes, PVC mount |
| Service | Service | `postgres-service` | ClusterIP :5432 |
| Deployment | Deployment | `migration-tracker-api` | 2 replicas, image quay.io/lagomes/migration-tracker-api:latest, port 8080, envFrom ConfigMap+Secret |
| Service | Service | `migration-tracker-api` | ClusterIP :8080 |
| Route | Route | `migration-tracker-api` | OpenShift edge TLS termination → service |
| Job | Job | `migration-tracker-init-db` | `./admin-cli -init_db` |
| Job | Job | `migration-tracker-users-db` | `./admin-cli -new-user -username=admin ...` |
| Job | Job | `migration-tracker-seed-catalog` | `./admin-cli -seed-catalog` |
| Job (optional) | Job | `migration-tracker-seed-fake` | `./admin-cli -populate -reset` (in `jobs/seed-fake/`) |

**Health probes:**
- Liveness: `GET /healthz` every 30s, timeout 5s
- Readiness: `GET /readyz` every 10s, timeout 3s

### Overlay: UAT (`kubernetes/overlay/uat/`)

| Setting | Value |
|---------|-------|
| Namespace | `migration-tracker-uat` |
| Resource prefix | `uat-` |
| Image tag | `v1.4` |
| API replicas | 2 |
| Route hostname | `migration-tracker-uat.apps.example.com` |
| Seed fake job | Included |

### Overlay: Production (`kubernetes/overlay/prod/`)

| Setting | Value |
|---------|-------|
| Namespace | `migration-tracker-prod` |
| Resource prefix | `prod-` |
| Image tag | `v1.4` |
| API replicas | 3 |
| API requests | 256Mi / 200m |
| API limits | 1Gi / 1000m |
| Route hostname | `migration-tracker.apps.example.com` |
| Seed fake job | Not included |

### Kustomize Deploy

```bash
# UAT
kubectl apply -k kubernetes/overlay/uat/

# Production
kubectl apply -k kubernetes/overlay/prod/
```

---

## Grafana Provisioning

Grafana is configured via file-based provisioning:

| Path (in container) | Content |
|---------------------|---------|
| `/etc/grafana/provisioning/datasources/` | Prometheus datasource |
| `/etc/grafana/provisioning/dashboards/` | Dashboard provider config |
| `/var/lib/grafana/dashboards/` | Dashboard JSON files |

Dashboard JSON files are in `grafana/dashboards/` in the repository.

---

## Makefile Reference (Infra Targets)

| Target | Command | Effect |
|--------|---------|--------|
| `up` | `podman compose up -d --build` | Start all services in background, rebuild app image |
| `down` | `podman compose down` | Stop and remove containers |
| `clean-data` | `podman compose down -v` | Stop, remove containers AND volumes |
| `logs` | `podman compose logs -f app` | Tail app container logs |
| `container-setup-prod` | exec init_db + users + catalog | First-time DB setup inside running container |
| `container-seed-fake` | exec -populate -reset | Populate demo data inside running container |
| `install` | `make build && make copy` | Build binaries + install to `/usr/local/bin` |

**Default CONTAINER_TOOL:** `podman`. Override with `CONTAINER_TOOL=docker make up`.
