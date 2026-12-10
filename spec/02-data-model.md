# 02 — Data Model

## Source of Truth

The **authoritative schema** is the raw SQL in `cmd/admin/schema.go` (`handleInitDB`). GORM struct tags exist in `internal/models/models.go` but GORM `AutoMigrate` is **not used in production**. Where the two diverge, the SQL schema takes precedence.

## Entity Relationship Diagram

```
users
  ├── id (PK)
  └── ...

known_problems
  ├── id (PK)
  ├── created_by_id → users.id (SET NULL)
  └── updated_by_id → users.id (SET NULL)

known_problem_histories
  ├── id (PK)
  ├── known_problem_id → known_problems.id (CASCADE)
  └── user_id → users.id (SET NULL)

vms
  ├── id (PK)
  └── hostname (UNIQUE)

vm_histories
  ├── id (PK)
  ├── vm_id → vms.id (CASCADE)
  └── user_id → users.id (SET NULL)

incidents
  ├── id (PK)
  ├── vm_id → vms.id (CASCADE)
  ├── user_id → users.id (SET NULL)
  └── known_problem_id → known_problems.id (SET NULL)

incident_histories
  ├── id (PK)
  ├── incident_id → incidents.id (CASCADE)
  └── user_id → users.id (SET NULL)

app_configs
  └── key (PK)
```

---

## Table: `users`

Stores application users with soft-delete support.

### SQL DDL

```sql
CREATE TABLE IF NOT EXISTS users (
    id           SERIAL PRIMARY KEY,
    username     VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email        VARCHAR(255),
    role         VARCHAR(20) DEFAULT 'user',
    created_at   TIMESTAMPTZ DEFAULT NOW(),
    updated_at   TIMESTAMPTZ DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ DEFAULT NULL
);
-- Post-init migration:
ALTER TABLE users ADD COLUMN IF NOT EXISTS email VARCHAR(255);
```

### GORM Struct (`models.User`)

| Go Field | DB Column | Type | Constraints |
|----------|-----------|------|-------------|
| `ID` | `id` | `uint` | `primaryKey` |
| `Username` | `username` | `string` | `unique;not null` |
| `Password` | `password_hash` | `string` | `column:password_hash;not null` |
| `Email` | `email` | `string` | `size:255` |
| `Role` | `role` | `string` | `default:'user';size:20` |
| `CreatedAt` | `created_at` | `time.Time` | auto |
| `UpdatedAt` | `updated_at` | `time.Time` | auto |
| `DeletedAt` | `deleted_at` | `gorm.DeletedAt` | `index` |

### Role Values

| Value | Meaning |
|-------|---------|
| `"user"` | Standard user — can view and update VMs, incidents, KB |
| `"admin"` | Administrator — additionally can access `/config` |

### Soft Delete

Deleted users have `deleted_at` set to a non-NULL timestamp. GORM automatically filters `WHERE deleted_at IS NULL` for all queries. Soft-deleted users are excluded from login.

---

## Table: `vms`

Core entity. Represents one VMware VM being migrated.

### SQL DDL

```sql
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
```

### GORM Struct (`models.VM`)

| Go Field | DB Column | Type | Constraints |
|----------|-----------|------|-------------|
| `ID` | `id` | `uint` | `primaryKey` |
| `Hostname` | `hostname` | `string` | `size:255;not null;index` |
| `Cluster` | `cluster` | `string` | `size:100;not null;index` |
| `Wave` | `wave` | `string` | `size:50;not null;index` |
| `Status` | `status` | `string` | `default:'PRE_CHECK';index` |
| `Type` | `type` | `string` | `size:10;default:'cold';index` |
| `LastNote` | `last_note` | `string` | `type:text` |
| `EstimatedHours` | `estimated_hours` | `float64` | `default:0` |
| `ActualHours` | `actual_hours` | `float64` | `default:0` |
| `CreatedAt` | `created_at` | `time.Time` | auto |
| `UpdatedAt` | `updated_at` | `time.Time` | auto |

### Divergence: SQL vs GORM

SQL declares `hostname VARCHAR(255) UNIQUE NOT NULL`. GORM struct only has `index`, not `uniqueIndex`. The UNIQUE constraint is enforced at the DB level only.

### Status Values (Lifecycle)

See `spec/04-business-rules.md` for the full state machine.

| Value | Meaning |
|-------|---------|
| `PRE_CHECK` | Initial state — VM awaiting pre-migration validation |
| `APPROVED` | Pre-check passed, approved for migration |
| `MIGRATING` | Active migration job running |
| `CUTOVER` | Data copy complete, performing final cutover |
| `POS_CHECK` | Post-migration validation in progress |
| `COMPLETED` | Migration successfully completed |
| `ROLLBACK` | Migration failed, VM rolled back to source |
| `FAILED` | Migration failed with no rollback |

### Type Values

| Value | Meaning |
|-------|---------|
| `cold` | Cold migration (VM powered off, full copy) |
| `warm` | Warm migration (live migration, minimal downtime) |

---

## Table: `vm_histories`

Audit trail of every VM status transition. Also used for KPI duration calculations.

### SQL DDL

```sql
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
```

### GORM Struct (`models.VMHistory`)

| Go Field | DB Column | Type | Constraints |
|----------|-----------|------|-------------|
| `ID` | `id` | `uint` | `primaryKey` |
| `VMID` | `vm_id` | `uint` | FK → vms |
| `VM` | — | `VM` | `constraint:OnUpdate:CASCADE,OnDelete:SET NULL` |
| `UserID` | `user_id` | `uint` | FK → users |
| `User` | — | `User` | `constraint:OnUpdate:CASCADE,OnDelete:SET NULL` |
| `OldStatus` | `old_status` | `string` | — |
| `NewStatus` | `new_status` | `string` | — |
| `Note` | `note` | `string` | — |
| `DurationSeconds` | `duration_seconds` | `int64` | Time spent in `OldStatus` |
| `CreatedAt` | `created_at` | `time.Time` | auto |

### Divergence: SQL vs GORM

SQL: `vm_id` FK is `ON DELETE CASCADE`.
GORM association: `OnDelete:SET NULL`.
DB-level CASCADE is the effective behavior.

### DurationSeconds Semantics

Calculated as `time.Since(vm.UpdatedAt)` at the moment of the transition. Represents how long the VM stayed in `OldStatus` before moving to `NewStatus`. Used in KPI stage-time calculations.

---

## Table: `incidents`

Incident reports associated with specific VMs.

### SQL DDL

```sql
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
```

### GORM Struct (`models.Incident`)

| Go Field | DB Column | Type | Constraints |
|----------|-----------|------|-------------|
| `ID` | `id` | `uint` | `primaryKey` |
| `VMID` | `vm_id` | `uint` | `not null` |
| `VM` | — | `VM` | `OnUpdate:CASCADE,OnDelete:CASCADE` |
| `UserID` | `user_id` | `uint` | `not null` |
| `User` | — | `User` | `OnUpdate:CASCADE,OnDelete:SET NULL` |
| `Category` | `category` | `string` | `json:"category"` only, no GORM tag |
| `Severity` | `severity` | `string` | `size:20;not null` |
| `Description` | `description` | `string` | `type:text;not null` |
| `IsOpen` | `is_open` | `bool` | `default:true` |
| `CreatedAt` | `created_at` | `time.Time` | auto |
| `ResolvedAt` | `resolved_at` | `*time.Time` | nullable |
| `UpdatedAt` | `updated_at` | `time.Time` | auto |
| `KnownProblemID` | `known_problem_id` | `*uint` | `index`, nullable |
| `KnownProblem` | — | `*KnownProblem` | `OnUpdate:CASCADE,OnDelete:SET NULL` |
| `ResolutionNotes` | `resolution_notes` | `string` | `type:text` |

### Severity Values

| Value | Meaning |
|-------|---------|
| `CRITICAL` | Triggers Slack + Teams + Email notifications |
| `HIGH` | Logged, no auto-notification |
| `MEDIUM` | Logged, no auto-notification |
| `LOW` | Logged, no auto-notification |

---

## Table: `incident_histories`

Audit trail of changes to an incident (edits and resolutions).

### SQL DDL

```sql
CREATE TABLE IF NOT EXISTS incident_histories (
    id          SERIAL PRIMARY KEY,
    incident_id INT REFERENCES incidents(id) ON DELETE CASCADE,
    user_id     INT REFERENCES users(id) ON DELETE SET NULL,
    change_type VARCHAR(50),
    old_value   TEXT,
    new_value   TEXT,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);
```

### Change Type Values

| Value | Trigger |
|-------|---------|
| `RESOLVE` | Incident marked as resolved |
| `EDIT_DESCRIPTION` | Description field changed |
| `EDIT_CATEGORY` | Category field changed |
| `EDIT_SEVERITY` | Severity field changed |
| `EDIT_PROBLEM_TYPE` | Known Problem link changed |

---

## Table: `known_problems`

Reusable knowledge base of known migration problems.

### SQL DDL

```sql
CREATE TABLE IF NOT EXISTS known_problems (
    id           SERIAL PRIMARY KEY,
    title        VARCHAR(255) NOT NULL,
    severity     VARCHAR(50),
    description  TEXT,
    workaround   TEXT,
    affected_vm  VARCHAR(255),
    support_case VARCHAR(255),
    created_by_id INT REFERENCES users(id) ON DELETE SET NULL,
    updated_by_id INT REFERENCES users(id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ DEFAULT NOW(),
    updated_at   TIMESTAMPTZ DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ DEFAULT NULL
);
```

### GORM Struct (`models.KnownProblem`)

| Go Field | DB Column | Type | Notes |
|----------|-----------|------|-------|
| `ID` | `id` | `uint` | `primaryKey` |
| `Title` | `title` | `string` | `not null` |
| `Severity` | `severity` | `string` | no GORM size tag |
| `Description` | `description` | `string` | `type:text` |
| `Workaround` | `workaround` | `string` | `type:text` |
| `AffectedVM` | `affected_vm` | `string` | — |
| `SupportCase` | `support_case` | `string` | URL to Support Case / KB |
| `CreatedByID` | `created_by_id` | `uint` | FK → users |
| `CreatedBy` | — | `User` | `foreignKey:CreatedByID` |
| `UpdatedByID` | `updated_by_id` | `uint` | FK → users |
| `UpdatedBy` | — | `User` | `foreignKey:UpdatedByID` |
| `CreatedAt` | `created_at` | `time.Time` | auto |
| `UpdatedAt` | `updated_at` | `time.Time` | auto |
| `DeletedAt` | `deleted_at` | `gorm.DeletedAt` | `index`, soft delete |

---

## Table: `known_problem_histories`

Audit trail for KB article changes.

### SQL DDL

```sql
CREATE TABLE IF NOT EXISTS known_problem_histories (
    id               SERIAL PRIMARY KEY,
    known_problem_id INT REFERENCES known_problems(id) ON DELETE CASCADE,
    user_id          INT REFERENCES users(id) ON DELETE SET NULL,
    change_type      VARCHAR(50),
    note             TEXT,
    created_at       TIMESTAMPTZ DEFAULT NOW()
);
```

### Change Type Values

| Value | When |
|-------|------|
| `CREATE` | New KB article created |
| `UPDATE` | Existing article edited |
| `IMPORT` | Article created via file import |

---

## Table: `app_configs`

Key-value store for runtime configuration. All integration settings live here.

### SQL DDL

```sql
CREATE TABLE IF NOT EXISTS app_configs (
    key   VARCHAR(100) PRIMARY KEY,
    value TEXT
);
```

### GORM Struct (`models.AppConfig`)

| Go Field | DB Column | Type | Constraints |
|----------|-----------|------|-------------|
| `Key` | `key` | `string` | `primaryKey;size:100` |
| `Value` | `value` | `string` | `type:text` |

### Known Keys

| Key | Content |
|-----|---------|
| `slack_webhook_url` | Slack incoming webhook URL |
| `teams_webhook_url` | Microsoft Teams webhook URL |
| `smtp_host` | SMTP server hostname |
| `smtp_port` | SMTP port (string) |
| `smtp_user` | SMTP username |
| `smtp_pass` | SMTP password |
| `email_from` | Sender address |
| `email_to` | Recipient for incident alerts |
| `forklift_url` | Forklift/MTV REST API URL (VMs endpoint) |
| `forklift_token` | Bearer token for Forklift + OCP API |
| `ocp_api_url` | OpenShift API base URL |
| `gdrive_folder_id` | Google Drive folder ID for backups |
| `gdrive_credentials` | OAuth2 client credentials JSON (full JSON string) |
| `gdrive_token` | OAuth2 token JSON (set after auth code exchange) |
| `backup_last_run` | Timestamp of last backup |
| `backup_status` | `"success"` or `"error"` |
| `backup_message` | Human-readable backup result message |

---

## Non-Persisted DTOs

### `models.TimelineItem`

Used by `GET /history/:id` to merge VM and incident history into a unified timeline.

| Field | Type | Notes |
|-------|------|-------|
| `Type` | `string` | `"STATUS"`, `"INCIDENT_OPEN"`, `"INCIDENT_EDIT"` |
| `Title` | `string` | Display title |
| `Desc` | `string` | Description text |
| `User` | `string` | Username of actor |
| `Date` | `time.Time` | Event timestamp |
| `Color` | `string` | CSS class: `"danger"`, `"success"`, `"warning"`, `"info"` |
| `Icon` | `string` | Bootstrap icon name |
| `Duration` | `string` | Human-readable (e.g., `"2h 30m"`) |

### `models.BackupStatus`

Used by dashboard to show last backup status.

| Field | Type |
|-------|------|
| `LastRun` | `time.Time` |
| `Success` | `bool` |
| `Message` | `string` |

---

## DB Initialization Order (FK-safe)

The following creation order must be respected:

1. `users`
2. `known_problems`
3. `known_problem_histories`
4. `vms`
5. `incidents`
6. `incident_histories`
7. `vm_histories`
8. `app_configs`

---

## Tables Dropped on `-reset`

```
incident_histories → incidents → vm_histories → vms → users → known_problems → app_configs
```

Note: `known_problem_histories` is **not** in the drop list in `dropAllTables()` — this is a gap in the current implementation.
