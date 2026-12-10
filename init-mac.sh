#!/usr/bin/env bash
# Setup local no macOS (Homebrew + Podman/Docker).
# No Linux/container use: make up && make container-setup-prod
# Uso: ./init-mac.sh [tmp|persistent]

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

MODE="${1:-tmp}"
CONTAINER_NAME="migration-tracker-db"
PG_VOLUME_NAME="migration-tracker-pg-data"

if [[ "$(uname -s)" != "Darwin" ]]; then
  echo "❌ Este script é só para macOS. No Linux use: make up && make container-setup-prod" >&2
  exit 1
fi

# Homebrew (Apple Silicon e Intel) + Go oficial + GOPATH.
for dir in /opt/homebrew/bin /usr/local/bin /usr/local/go/bin "$HOME/go/bin"; do
  [[ -d "$dir" ]] && PATH="$dir:$PATH"
done
export PATH

require_cmd() {
  local missing=()
  local cmd
  for cmd in "$@"; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
      missing+=("$cmd")
    fi
  done
  if ((${#missing[@]} > 0)); then
    echo "❌ Comandos não encontrados: ${missing[*]}" >&2
    echo "   brew install go podman" >&2
    exit 1
  fi
}

detect_engine() {
  if [[ -n "${CONTAINER_TOOL:-}" ]] && command -v "$CONTAINER_TOOL" >/dev/null 2>&1; then
    ENGINE="$CONTAINER_TOOL"
  elif command -v podman >/dev/null 2>&1; then
    ENGINE=podman
  elif command -v docker >/dev/null 2>&1; then
    ENGINE=docker
  else
    echo "❌ Instale Podman ou Docker Desktop." >&2
    echo "   brew install podman" >&2
    exit 1
  fi
}

wait_for_engine() {
  local retries="${1:-90}"
  local i
  for ((i = 1; i <= retries; i++)); do
    if "$ENGINE" info >/dev/null 2>&1; then
      return 0
    fi
    sleep 1
  done
  return 1
}

ensure_runtime() {
  detect_engine

  if [[ "$ENGINE" == "podman" ]]; then
    if ! "$ENGINE" info >/dev/null 2>&1; then
      if ! "$ENGINE" machine list --format '{{.Name}}' 2>/dev/null | grep -q .; then
        echo "==> Criando Podman machine (primeira execução)..."
        "$ENGINE" machine init
      fi
      echo "==> Iniciando Podman machine..."
      "$ENGINE" machine start 2>/dev/null || true  # ignora "already running"
      if ! wait_for_engine 90; then
        echo "❌ Podman machine não respondeu." >&2
        echo "   Tente: podman machine start && podman info" >&2
        exit 1
      fi
    fi
  elif ! "$ENGINE" info >/dev/null 2>&1; then
    echo "❌ $ENGINE não está acessível. Abra o Docker Desktop e tente de novo." >&2
    exit 1
  fi
}

load_env() {
  local env_file="$ROOT/.env"
  if [[ -f "$env_file" ]]; then
    set -a
    # shellcheck disable=SC1090
    source "$env_file"
    set +a
  fi

  # Valores padrão alinhados com compose.yml
  DB_HOST="${DB_HOST:-localhost}"
  DB_PORT="${DB_PORT:-5432}"
  DB_USER="${DB_USER:-migration_user}"
  DB_PASSWORD="${DB_PASSWORD:-1q2w3e}"
  DB_NAME="${DB_NAME:-migration_tracker}"
  SESSION_SECRET="${SESSION_SECRET:-segredo-migration-local}"
  export DB_HOST DB_PORT DB_USER DB_PASSWORD DB_NAME SESSION_SECRET
}

stop_existing() {
  "$ENGINE" stop "$CONTAINER_NAME" >/dev/null 2>&1 || true
  "$ENGINE" rm -f "$CONTAINER_NAME" >/dev/null 2>&1 || true

  # Mata o proxy de porta residual do Podman (rootless port-forwarding no macOS)
  local pids
  pids=$(lsof -ti TCP:"$DB_PORT" -sTCP:LISTEN 2>/dev/null || true)
  if [[ -n "$pids" ]]; then
    echo "  → Encerrando proxy residual na porta ${DB_PORT} (pid: $pids)..."
    # shellcheck disable=SC2086
    kill -9 $pids 2>/dev/null || true
    sleep 1
  fi
}

wait_for_pg() {
  local retries=45
  local i
  echo -n "⏳ Aguardando PostgreSQL ficar pronto"
  for ((i = 1; i <= retries; i++)); do
    if "$ENGINE" exec "$CONTAINER_NAME" pg_isready -U "$DB_USER" -d "$DB_NAME" >/dev/null 2>&1; then
      echo " OK"
      return 0
    fi
    echo -n "."
    sleep 1
  done
  echo " TIMEOUT"
  echo "❌ PostgreSQL não respondeu. Dica: $ENGINE logs $CONTAINER_NAME" >&2
  return 1
}

run_postgres() {
  local -a extra=()
  if [[ $# -gt 0 ]]; then
    extra=("$@")
  fi
  "$ENGINE" run -d --rm \
    --name "$CONTAINER_NAME" \
    -e "POSTGRES_USER=$DB_USER" \
    -e "POSTGRES_PASSWORD=$DB_PASSWORD" \
    -e "POSTGRES_DB=$DB_NAME" \
    -p "${DB_PORT}:5432" \
    ${extra[@]+"${extra[@]}"} \
    postgres:15-alpine
}

start_postgres() {
  local action="$1"

  stop_existing
  case "$action" in
    up)
      echo "🐘 Subindo PostgreSQL (volume persistente $PG_VOLUME_NAME)..."
      run_postgres -v "${PG_VOLUME_NAME}:/var/lib/postgresql/data"
      ;;
    up-tmp)
      echo "🐘 Subindo PostgreSQL (sem persistência — dados perdidos ao parar)..."
      run_postgres
      ;;
    *)
      echo "❌ Ação de banco inválida: $action" >&2
      exit 1
      ;;
  esac
  echo ""
  echo "  Engine:     $ENGINE"
  echo "  Container:  $CONTAINER_NAME"
  echo "  Host:       $DB_HOST:$DB_PORT"
  echo "  Usuário:    $DB_USER"
  echo "  Banco:      $DB_NAME"
  echo ""
  wait_for_pg
}

echo "============================================"
echo "  Migration Tracker — Setup Local (macOS)"
echo "============================================"
echo "  SO: $(uname -s)/$(uname -m)"
echo ""

require_cmd make go
load_env
ensure_runtime

if [[ ! -f "$ROOT/go.mod" ]]; then
  echo "⚠️  go.mod não encontrado — inicializando módulo Go..."
  go mod init migration-tracker
  echo ""
fi

if [[ ! -f "$ROOT/go.sum" ]]; then
  echo "📦 go.sum não encontrado — resolvendo dependências (go mod tidy)..."
  go mod tidy
  echo ""
fi

echo "🔨 [1/4] Compilando binários (API + CLI)..."
make build
echo ""

case "$MODE" in
  tmp)
    echo "🐘 [2/4] Subindo PostgreSQL sem persistência..."
    start_postgres up-tmp
    ;;
  persistent)
    echo "🐘 [2/4] Subindo PostgreSQL com persistência..."
    start_postgres up
    ;;
  *)
    echo "❌ Modo inválido: $MODE"
    echo "Uso: $0 [tmp|persistent]"
    exit 1
    ;;
esac
echo ""

echo "⚡ [3/4] Criando schema, usuários e catálogo de erros..."
make cli-setup
echo ""

echo "🚀 [4/4] Iniciando API..."
echo ""
make run
