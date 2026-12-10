# 📖 Makefile Guide - Migration Tracker

This project uses `make` to automate compilation, database management, container execution, and installation tasks.

## ⚙️ Initial Configuration

* **Environment Variables:** The Makefile automatically loads the `.env` file if it exists.
* **Admin Password:** The `ADMIN_PASSWORD` variable defines the password for created users. If not defined in `.env`, the default is `1q2w3e`.
* **Container Tool:** The default is `podman`, but it can be changed to `docker` by editing the Makefile.

---

## 🚀 1. Local Development (API)

Commands to run and test the application on your host machine.

| Command | Description |
| --- | --- |
| `make build` | Compiles the API binary (`migration-tracker`) for your current OS. |
| `make build-cli` | Compiles only the administrative tool (`admin-cli`). |
| `make run` | Compiles and runs the API locally. |
| `make test` | Executes all unit tests for the project. |
| `make clean` | Removes compiled binaries and the `bin/` folder. |

---

## 📦 2. Multi-Platform Compilation (Release)

Generates binaries for distribution across different operating systems in the `bin/` folder.

| Command | Description |
| --- | --- |
| `make release` | Cleans, compiles for all platforms, and generates packages. |
| `make build-all` | Compiles for Linux, Windows, and Mac (Intel/ARM). |
| `make build-linux` | Generates `.tar.gz` for Linux (amd64). |
| `make build-windows` | Generates `.zip` for Windows (amd64). |
| `make checksums` | Generates SHA256 hashes of generated files (for security validation). |

---

## 🖥️ 3. Admin CLI (Local Execution)

These commands run the `admin-cli` tool on your machine.

> **Attention:** Requires the database to be accessible via `localhost` or through `.env` configuration.

| Command | Description |
| --- | --- |
| `make cli-setup` | **Full Setup:** Initializes tables, seeds the error catalog, and creates users. |
| `make cli-init` | Only creates the database tables. |
| `make cli-users` | Creates default users (`admin`, `lagomes`, `liz`) using the configured password. |
| `make cli-seed` | **Reset:** Wipes everything, recreates tables, and populates with fake data (demo). |
| `make cli-backup` | Generates a `.tar.gz` database backup in the project root. |

**Commands with Arguments:**

* **Backup to specific folder:**
```bash
make cli-backup-custom PATH_BKP=/tmp/my_backups

```


* **Restore Backup:**
```bash
make cli-restore FILE=/tmp/backup_2025.tar.gz

```



---

## 🐙 4. Containers (Podman/Docker) & Production

Commands to manage the environment running via containers.

| Command | Description |
| --- | --- |
| `make up` | Starts the environment (DB + API) in the background (`compose up -d`). |
| `make down` | Stops and removes containers. |
| `make clean-data` | **Total Reset:** Stops containers and deletes volumes (data loss). |
| `make logs` | Displays API container logs in real-time. |

---

## ⚙️ 5. Automated Setup (Intra-Container)

These commands are useful when you have just started `make up` and need to configure the database running **inside** Docker/Podman.

| Command | Description |
| --- | --- |
| `make setup-prod` | Waits for the DB to start and executes init, catalog seed, and user creation automatically inside the container. |
| `make seed-fake` | Executes the fake data population script inside the container. |

---

## 💻 6. System Installation

Moves binaries to `/usr/local/bin` so they are globally accessible in the terminal.

| Command | Description |
| --- | --- |
| `make install` | Compiles and moves binaries to the system PATH. |
| `make clean_all` | Removes installed binaries from the system. |

---

### 💡 Tip: Add a dynamic `make help`

You can add the following code to the end of your Makefile. This allows you to type just `make` or `make help` to list all available commands automatically:

```makefile
# ==========================================
# ❓ HELP
# ==========================================
.PHONY: help
help: ## Show this help message
    @echo 'Usage: make [command]'
    @echo ''
    @echo 'Available commands:'
    @grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

```

**For this to work**, you need to add comments with `##` in front of your existing targets. Example:

```makefile
build: ## Compiles the API locally
    @echo "🔨 Compiling API..."
    go build -o $(BINARY_NAME) ./cmd/api

```