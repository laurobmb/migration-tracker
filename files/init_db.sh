#!/bin/bash

# Carrega variáveis do .env se existir
ENV_FILE="$(cd "$(dirname "$0")/.." && pwd)/.env"
if [ -f "$ENV_FILE" ]; then
  set -a
  # shellcheck disable=SC1090
  source "$ENV_FILE"
  set +a
fi

TAG="${TAG:-v1.8}"
DB_USER="${DB_USER:-migration_user}"
DB_PASSWORD="${DB_PASSWORD:?Defina DB_PASSWORD no .env ou no ambiente}"
DB_NAME="${DB_NAME:-migration_tracker}"
DB_PORT="${DB_PORT:-5433}"
SESSION_SECRET="${SESSION_SECRET:-change_me_local_session_secret}"
diretorio_database="${DB_DATA_DIR:-./data/postgres}"

function reset(){
  echo "🐘 Deletando diretorio de dados do PostgreSQL..."
  rm -rf "$diretorio_database"
  mkdir -p "$diretorio_database"
}

case $1 in
  dev_local_start) 
    echo "🔨 Construindo imagem..."
    podman build -t quay.io/lagomes/migration_tracker-api:${TAG} .

    # Cria rede se não existir
    podman network exists nutri-net || podman network create nutri-net

    # Limpa banco antigo (CUIDADO: Isso apaga tudo sempre que reinicia)
    echo "🧹 Limpando banco de dados temporário..."
    rm -rf $diretorio_database
    mkdir -p $diretorio_database

    echo "🐘 Subindo PostgreSQL..."
    podman run -d --rm \
      --name migration_tracker_db \
      --network nutri-net \
      -e POSTGRES_USER="$DB_USER" \
      -e POSTGRES_PASSWORD="$DB_PASSWORD" \
      -e POSTGRES_DB="$DB_NAME" \
      -v $diretorio_database:/var/lib/postgresql/data:Z \
      postgres:15-alpine

    echo "⏳ Aguardando 5 segundos para o Banco iniciar..."
    sleep 5

    echo "🚀 Subindo API (Produção)..."
    podman run -d --rm \
      --name migration_tracker-api \
      --network nutri-net \
      -p 8080:8080 \
      -e APP_MODE=production \
      -e GIN_MODE=release \
      -e PORT=8080 \
      -e DB_HOST=migration_tracker_db \
      -e DB_USER="$DB_USER" \
      -e DB_PASSWORD="$DB_PASSWORD" \
      -e DB_NAME="$DB_NAME" \
      -e DB_PORT=5432 \
      -e SESSION_SECRET="$SESSION_SECRET" \
      quay.io/lagomes/migration_tracker-api:${TAG}

    echo "🌱 Populando Banco de Dados (Seed)..."
    sleep 4 # Espera a API conectar no banco
    podman exec migration_tracker-api ./init_system
    podman exec migration_tracker-api ./seed_personal
    
    echo "✅ Tudo pronto! Acesse: http://localhost:8080"
    ;;

  dev_local_stop)
    echo "🛑 Parando serviços..."
    podman stop migration_tracker-api
    podman stop migration_tracker_db
    ;;

  logs)
    podman logs -f migration_tracker-api
    ;;

  postgres_local)
    echo "🐘 Subindo PostgreSQL..."
    podman stop migration_tracker_db
    podman rm migration_tracker_db
    reset
    podman run -d --rm \
      --name migration_tracker_db \
      -e POSTGRES_USER="$DB_USER" \
      -e POSTGRES_PASSWORD="$DB_PASSWORD" \
      -e POSTGRES_DB="$DB_NAME" \
      -p 5433:5432 \
      -v $diretorio_database:/var/lib/postgresql/data:Z \
      postgres:15-alpine
    ;;

  postgres_local_sem_persistenhcia)
    echo "🐘 Subindo PostgreSQL..."
    podman stop migration_tracker_db
    podman rm migration_tracker_db
    podman run -d --rm \
      --name migration_tracker_db \
      -e POSTGRES_USER="$DB_USER" \
      -e POSTGRES_PASSWORD="$DB_PASSWORD" \
      -e POSTGRES_DB="$DB_NAME" \
      -p 5433:5432 \
      postgres:15-alpine
    ;;

  *)
    echo "Uso: ./script.sh {start | stop | logs | postgres_local | postgres_local_sem_persistenhcia}"
    ;;

esac