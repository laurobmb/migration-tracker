# 08 — Admin CLI

The admin CLI is a standalone Go binary (`admin-cli`) in `cmd/admin/`. It is completely independent of the HTTP API binary. Both binaries connect to the same PostgreSQL database.

## Build

```bash
go build -o admin-cli ./cmd/admin
```

In Docker image: built in `builder` stage as `./admin-cli` and copied to final image.

## Startup

1. Loads `.env` via `godotenv.Load()` (silent if missing)
2. Connects to DB using `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`
3. Parses flags
4. Executes commands in priority order (see below)

---

## Flags Reference

| Flag | Type | Description |
|------|------|-------------|
| `-init_db` | bool | Create schema (tables + seed KB) if not exists |
| `-seed-catalog` | bool | TRUNCATE known_problems + reseed 8 full articles |
| `-populate` | bool | Full war-room demo data (also runs init + catalog) |
| `-reset` | bool | DROP all tables CASCADE |
| `-backup` | bool | pg_dump → .tar.gz |
| `-path` | string | Optional backup destination directory |
| `-restore` | string | Path to .tar.gz backup to restore |
| `-import` | string | CSV file path for VM bulk upsert |
| `-new-user` | bool | Create or update a user |
| `-username` | string | Username for -new-user / -delete-user |
| `-password` | string | Password for -new-user |
| `-email` | string | Email for -new-user |
| `-perfil` | string | Role for -new-user: `"admin"` or `"user"` |
| `-delete-user` | bool | Soft-delete user by username |

---

## Execution Order

When multiple flags are combined, operations execute in this order:

1. **`-backup`** → execute and exit
2. **`-restore`** → execute and exit
3. **`-reset`** → drop all tables
4. **`-init_db`** or **`-populate`** → run `handleInitDB` (creates tables if not exist + seeds base KB)
5. **`-seed-catalog`** → run `handleSeedCatalog` (truncate + full KB reseed)
6. **`-populate`** → run `handlePopulate` (demo users + demo VMs)
7. **`-new-user`** → create/update user
8. **`-delete-user`** → soft-delete user
9. **`-import`** → CSV import

---

## `-init_db` — Database Initialization

**Source:** `cmd/admin/schema.go` → `handleInitDB(db)`

Creates all tables in FK-safe order using `CREATE TABLE IF NOT EXISTS`:

### SQL Executed (verbatim)

```sql
-- 1. users
CREATE TABLE IF NOT EXISTS users (
    id            SERIAL PRIMARY KEY,
    username      VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email         VARCHAR(255),
    role          VARCHAR(20) DEFAULT 'user',
    created_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at    TIMESTAMPTZ DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ DEFAULT NULL
);

-- 2. known_problems
CREATE TABLE IF NOT EXISTS known_problems (
    id            SERIAL PRIMARY KEY,
    title         VARCHAR(255) NOT NULL,
    severity      VARCHAR(50),
    description   TEXT,
    workaround    TEXT,
    affected_vm   VARCHAR(255),
    support_case  VARCHAR(255),
    created_by_id INT REFERENCES users(id) ON DELETE SET NULL,
    updated_by_id INT REFERENCES users(id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at    TIMESTAMPTZ DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ DEFAULT NULL
);

-- 3. known_problem_histories
CREATE TABLE IF NOT EXISTS known_problem_histories (
    id               SERIAL PRIMARY KEY,
    known_problem_id INT REFERENCES known_problems(id) ON DELETE CASCADE,
    user_id          INT REFERENCES users(id) ON DELETE SET NULL,
    change_type      VARCHAR(50),
    note             TEXT,
    created_at       TIMESTAMPTZ DEFAULT NOW()
);

-- 4. vms
CREATE TABLE IF NOT EXISTS vms (
    id              SERIAL PRIMARY KEY,
    hostname        VARCHAR(255) UNIQUE NOT NULL,
    cluster         VARCHAR(100) NOT NULL,
    wave            VARCHAR(50) NOT NULL,
    status          VARCHAR(50) DEFAULT 'PRE_CHECK',
    type            VARCHAR(10) DEFAULT 'cold',
    last_note       TEXT,
    estimated_hours NUMERIC(5,2) DEFAULT 0,
    actual_hours    NUMERIC(5,2) DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 5. incidents
CREATE TABLE IF NOT EXISTS incidents (
    id               SERIAL PRIMARY KEY,
    vm_id            INT NOT NULL REFERENCES vms(id) ON DELETE CASCADE,
    user_id          INT REFERENCES users(id) ON DELETE SET NULL,
    severity         VARCHAR(20) NOT NULL,
    category         VARCHAR(100),
    description      TEXT NOT NULL,
    known_problem_id INT REFERENCES known_problems(id) ON DELETE SET NULL,
    resolution_notes TEXT,
    is_open          BOOLEAN DEFAULT TRUE,
    created_at       TIMESTAMPTZ DEFAULT NOW(),
    resolved_at      TIMESTAMPTZ,
    updated_at       TIMESTAMPTZ DEFAULT NOW()
);

-- 6. incident_histories
CREATE TABLE IF NOT EXISTS incident_histories (
    id          SERIAL PRIMARY KEY,
    incident_id INT REFERENCES incidents(id) ON DELETE CASCADE,
    user_id     INT REFERENCES users(id) ON DELETE SET NULL,
    change_type VARCHAR(50),
    old_value   TEXT,
    new_value   TEXT,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- 7. vm_histories
CREATE TABLE IF NOT EXISTS vm_histories (
    id               SERIAL PRIMARY KEY,
    vm_id            INT REFERENCES vms(id) ON DELETE CASCADE,
    user_id          INT REFERENCES users(id) ON DELETE SET NULL,
    old_status       VARCHAR(50),
    new_status       VARCHAR(50),
    note             TEXT,
    duration_seconds BIGINT,
    created_at       TIMESTAMPTZ DEFAULT NOW()
);

-- 8. app_configs
CREATE TABLE IF NOT EXISTS app_configs (
    key   VARCHAR(100) PRIMARY KEY,
    value TEXT
);

-- Migration (run after table creation)
ALTER TABLE users ADD COLUMN IF NOT EXISTS email VARCHAR(255);
```

After schema creation, automatically calls `handleSeedIncidents` (seeds 8 base KB titles).

---

## `-seed-catalog` — Full KB Seed

**Source:** `cmd/admin/populate.go` → `handleSeedCatalog(db)`

Steps:
1. `TRUNCATE TABLE known_problems RESTART IDENTITY CASCADE`
2. Look up `admin` user ID (or first user ID; null if no users)
3. Insert 8 full KB articles attributed to admin

### 8 KB Articles (complete data)

| Title | Severity | AffectedVM | SupportCase |
|-------|----------|-----------|---------|
| Connectivity Failure (Network) | HIGH | All Linux VMs | https://support.example.com/solutions/12345 |
| Disk Full / I/O Wait | MEDIUM | Databases/Log Servers | — |
| Kernel Panic / Boot Loop | CRITICAL | RHEL 7.9 Legacy | https://support.example.com/solutions/67890 |
| Application Service Down | HIGH | App Servers | — |
| Backup Agent Failure | LOW | All | — |
| Permission / Access Denied | MEDIUM | RHEL 8/9 | — |
| Other / Not Listed | LOW | - | — |
| Startup Failure | HIGH | All | — |

### Article Descriptions and Workarounds

**Connectivity Failure (Network)**
- Description: "Migrated VM cannot ping default gateway. Logs show 'Network unreachable'. ARP table incomplete."
- Workaround: "1. Access VM Console.\n2. Check /etc/sysconfig/network-scripts.\n3. Run 'nmcli networking off && nmcli networking on'.\n4. Check VLAN ID."

**Disk Full / I/O Wait**
- Description: "Filesystem is 100% full causing application crash or high I/O wait times post-migration."
- Workaround: "1. Check disk usage: 'df -h'.\n2. Identify large files in /var/log or /tmp.\n3. Expand PVC or clean up files."

**Kernel Panic / Boot Loop**
- Description: "VM enters infinite reboot loop. Error: 'Dracut: fatal error'. Missing virtio drivers."
- Workaround: "1. Boot into Rescue Mode.\n2. Run 'dracut -f --add-drivers virtio_scsi'.\n3. Reinstall GRUB.\n4. Reboot."

**Application Service Down**
- Description: "Systemd service fails to start or times out. Logs indicate missing dependencies or wrong IP binding."
- Workaround: "1. Check 'systemctl status <service>'.\n2. Verify application config files for hardcoded IPs.\n3. Update configs and restart service."

**Backup Agent Failure**
- Description: "Legacy backup agent fails to connect to master server due to network changes."
- Workaround: "1. Uninstall legacy agent.\n2. Install new OADP/Velero agent or reconfigure target IP."

**Permission / Access Denied**
- Description: "Application cannot write to mounted volumes. SELinux denials logged."
- Workaround: "1. Check 'ausearch -m avc -ts recent'.\n2. Apply correct context: 'chcon -Rt svirt_sandbox_file_t /path'.\n3. Check FS permissions (chmod/chown)."

**Other / Not Listed**
- Description: "Uncategorized issues or cosmetic errors."
- Workaround: "1. Check system logs (/var/log/messages).\n2. Create a new specific Incident if critical."

**Startup Failure**
- Description: "VM hangs during boot process. Console shows timeout waiting for device."
- Workaround: "1. Check /etc/fstab for UUID mismatches.\n2. Remove mounts for missing disks.\n3. Reboot."

---

## `-populate` — War-Room Demo Data

**Source:** `cmd/admin/populate.go` → `handlePopulate(db)`

### Step 1: Demo Users

6 users created via upsert (`ON CONFLICT (username) DO UPDATE`):

| Username | Role | Email |
|----------|------|-------|
| `admin` | admin | admin@example.com |
| `lauro.admin` | admin | lauro.admin@example.com |
| `alice.ops` | user | alice.ops@example.com |
| `bob.sre` | user | bob.sre@example.com |
| `carlos.dev` | user | carlos.dev@example.com |
| `diana.qa` | user | diana.qa@example.com |

All passwords: `1q2w3e` (bcrypt cost 10). Role = `admin` if username contains `"admin"`.

### Step 2: Seed KB

Calls `handleSeedCatalog(db)` (see above).

### Step 3: VM Generation

**Scale:** 4 clusters × 10 waves × 200 VMs = **8,000 VMs** total  
**Clusters:** `Cluster-Alpha`, `Cluster-Bravo`, `Cluster-Charlie`, `Cluster-Delta`  
**Waves:** `wave1` through `wave10`  
**Hostname format:** `br-{cluster_initial}-{wave}-vm{NNN}` (e.g., `br-a-wave1-vm001`)

**Scenario distribution (random `r := rand.Float64()`):**

| Range | Probability | Scenario | Final Status |
|-------|-------------|----------|--------------|
| `r < 0.60` | 60% | Full success path with complete history | `COMPLETED` |
| `r < 0.75` | 15% | Stuck in pre-check | `PRE_CHECK` |
| `r < 0.85` | 10% | Currently migrating | `MIGRATING` |
| `r < 0.95` | 10% | Rollback + incident (70% chance of resolution) | `ROLLBACK` |
| `r >= 0.95` | 5% | Stuck at POS_CHECK + incident (50% chance of resolution) | `POS_CHECK` |

**Type distribution:** 40% warm, 60% cold.

**Base time:** `NOW() - rand(0..30 days)` for each VM.

**COMPLETED path history:**
1. PRE_CHECK → APPROVED (30–4330 min)
2. APPROVED → MIGRATING (10–120 min)
3. MIGRATING → CUTOVER (20–320 min)
4. CUTOVER → POS_CHECK (10–60 min)
5. POS_CHECK → COMPLETED (5–90 min)

All committed in a single transaction.

---

## `-reset` — Drop All Tables

**Source:** `cmd/admin/schema.go` → `dropAllTables(db)`

```sql
DROP TABLE IF EXISTS incident_histories CASCADE;
DROP TABLE IF EXISTS incidents CASCADE;
DROP TABLE IF EXISTS vm_histories CASCADE;
DROP TABLE IF EXISTS vms CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS known_problems CASCADE;
DROP TABLE IF EXISTS app_configs CASCADE;
```

**Note:** `known_problem_histories` is NOT dropped. See GAP-3 in `spec/04-business-rules.md`.

---

## `-new-user` / `-delete-user` — User Management

**Source:** `cmd/admin/users.go`

### Create / Upsert

```sql
INSERT INTO users (username, password_hash, role, email)
VALUES ($1, $2, $3, $4)
ON CONFLICT (username)
DO UPDATE SET
    password_hash = EXCLUDED.password_hash,
    role = EXCLUDED.role,
    email = EXCLUDED.email,
    updated_at = NOW(),
    deleted_at = NULL;   -- Un-deletes if soft-deleted
```

Password: `bcrypt.GenerateFromPassword([]byte(password), 10)`

### Soft Delete

```sql
UPDATE users
SET deleted_at = NOW()
WHERE username = $1 AND deleted_at IS NULL;
```

---

## `-import` — CSV VM Upsert

**Source:** `cmd/admin/import.go`

**CSV format:**

| Column | Required | Default |
|--------|----------|---------|
| `hostname` | yes | — |
| `cluster` | yes | — |
| `wave` | yes | — |
| `estimated_hours` | no | `0` |
| `status` | no | `PRE_CHECK` |
| `type` | no | `cold` |

**Header row detection:** If first row, col 0 == `"hostname"` (case-insensitive) → skip as header.

**Upsert logic:** `ON CONFLICT (hostname) DO UPDATE SET cluster, wave, estimated_hours, status, type, updated_at`

---

## `-backup` — Database Backup

**Source:** `cmd/admin/backup.go`

**Steps:**
1. Determine destination directory (`-path` flag or current directory)
2. Filename: `backup_{dbname}_{YYYYMMDD_HHMMSS}.tar.gz`
3. Temp SQL file: `/tmp/backup_{timestamp}.sql`
4. Run: `pg_dump -h {host} -p {port} -U {user} -F p -f {tempSQL} {dbname}`
5. Compress: `tar -czf {destFile} {tempSQL}`
6. Remove temp SQL
7. Print success path

**Requirements:** `pg_dump` in PATH. In Docker image: provided by `postgresql-client` Alpine package.

---

## `-restore` — Database Restore

**Source:** `cmd/admin/restore.go`

**Steps:**
1. Read `.tar.gz` file
2. Extract first `.sql` file found → `/tmp/restore_temp.sql`
3. Set env: `PGPASSWORD={DB_PASSWORD}`
4. Run: `psql -h {host} -p {port} -U {user} -d {dbname} -f /tmp/restore_temp.sql`
5. Remove temp SQL

**Requirements:** `psql` in PATH.

---

## Default Users (Makefile targets)

`make cli-users` and `make container-setup-prod` create these users:

| Username | Role | Email |
|----------|------|-------|
| `admin` | admin | admin@example.com |
| `lagomes` | admin | laurobmb@gmail.com |
| `liz` | user | liz@example.com |

Password: value of `ADMIN_PASSWORD` env var (Makefile default: `1q2w3e`).
