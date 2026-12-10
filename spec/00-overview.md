# 00 — Project Overview

## Purpose

**Migration Tracker** is a self-hosted web application for monitoring VMware → OpenShift Virtualization (OpenShift Virt / MTV) migration projects. It provides a real-time operational dashboard where teams can track hundreds of VMs across migration waves, register incidents, analyze KPIs, and coordinate the war-room during a migration sprint.

This is a personal/community project by **Lauro de Paula Gomes**. It is not an official Red Hat product.

## Context

A VMware → OpenShift Virtualization migration project typically involves:

- Organizing VMs into **waves** (sequential migration batches)
- Moving VMs through a defined lifecycle (PRE_CHECK → APPROVED → MIGRATING → CUTOVER → POS_CHECK → COMPLETED)
- Using **MTV (Migration Toolkit for Virtualization / Forklift)** as the engine that performs the actual VM copy in OpenShift
- A war-room team monitoring progress, resolving incidents, and reporting KPIs to management

Migration Tracker fills the visibility gap: MTV itself provides no aggregated progress dashboard, incident tracking, or KPI reporting.

## Core Features

| Feature | Description |
|---------|-------------|
| Dashboard | Paginated VM table with status, wave, cluster, last note; bulk status update; filters |
| VM Lifecycle | Manual status transitions + automated via MTV/Forklift API sync |
| Incident Management | Log, categorize, link to known problems KB, severity levels, resolution tracking |
| Knowledge Base (KB) | Reusable known-problem catalog; import/export AsciiDoc/.md |
| KPI Dashboard | Success rate, lead time, bottleneck analysis, wave progress, team leaderboard; Chart.js visualizations |
| KPI Report | Email executive PDF-like HTML report with embedded Chart.js chart images |
| Forklift Inventory Sync | Pull VM inventory from MTV/Forklift REST API, auto-classify wave/cluster/type |
| MTV Status Sync | Poll OpenShift MTV migrations CRD to auto-advance VM status |
| Notifications | Slack/Teams webhooks + SMTP email on CRITICAL incidents |
| Google Drive Backup | Automated CSV + pg_dump → Google Drive via OAuth2 |
| Admin CLI | Headless binary for DB lifecycle: init, seed, users, backup, restore, CSV import |
| Observability | Prometheus metrics + Grafana dashboards |

## Version

`v1.4.0` (defined in `Makefile`)

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.26 (module: `migration-tracker`) |
| Web Framework | Gin (`github.com/gin-gonic/gin v1.12.0`) |
| ORM | GORM (`gorm.io/gorm v1.31.2`) with `gorm.io/driver/postgres v1.6.2` |
| Database | PostgreSQL 15 Alpine |
| Sessions | Cookie store (`github.com/gin-contrib/sessions v1.1.0`) |
| Password hashing | bcrypt (`golang.org/x/crypto v0.55.0`) |
| Env loading | godotenv (`github.com/joho/godotenv v1.5.1`) |
| Metrics | Prometheus (`github.com/prometheus/client_golang v1.24.1`) |
| Google APIs | `google.golang.org/api v0.296.0` + `golang.org/x/oauth2 v0.36.0` |
| Frontend | Go HTML templates + Bootstrap 5 + Chart.js + vanilla JS |
| Reverse Proxy | Caddy Alpine |
| Observability | Prometheus + Grafana |
| Container Runtime | Podman (default) or Docker |
| Orchestration | Docker Compose (dev/prod) + Kubernetes/OpenShift (Kustomize) |
| CI/CD target | quay.io/lagomes/migration-tracker-api |

## Repository Layout

```
migration-tracker/
├── cmd/
│   ├── api/          # main.go — HTTP server entrypoint
│   └── admin/        # main.go — headless admin CLI binary
├── internal/
│   ├── config/       # env loading, Config struct
│   ├── database/     # GORM connection, test helpers
│   ├── gdrive/       # Google Drive OAuth2 + backup
│   ├── handlers/     # all HTTP handlers (business logic)
│   ├── integrations/ # Forklift, MTV, Slack, Teams, Email
│   ├── middleware/   # AuthRequired, PrometheusMiddleware
│   └── models/       # GORM structs (models.go)
├── templates/        # 12 Go HTML templates
├── static/
│   ├── js/           # dashboard.js, kpi.js, configuration.js, incident.js
│   └── images/
├── files/            # shell operation scripts, legacy Go snippets
├── playbooks/        # Ansible helpers
├── grafana/          # Grafana dashboard JSON + provisioning
├── kubernetes/
│   ├── base/         # Kustomize base resources
│   └── overlay/      # prod and uat overlays
├── spec/             # THIS DIRECTORY — Spec-Driven documentation
├── compose.yml
├── Dockerfile
├── Caddyfile
├── Makefile
├── prometheus.yml
└── init-mac.sh       # macOS local setup script
```

## Authors & License

- Author: Lauro de Paula Gomes — laurobmb@gmail.com
- License: MIT
- Disclaimer: Community project; not affiliated with or endorsed by Red Hat

## Related Documentation

| File | Content |
|------|---------|
| `README.md` | Product overview, quickstart, default users |
| `README_ADM.md` | Admin CLI reference |
| `README.MAKEFILE.md` | Makefile target reference |
| `TESTING.md` | Test suite guide |
| `kubernetes/base/README.md` | OpenShift/K8s deploy guide |
| `logbook.md` | Feature backlog / dev notes |
| `spec/` | This spec-driven documentation set |
