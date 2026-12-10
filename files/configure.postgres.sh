#!/bin/bash

# Carrega variáveis do .env se existir
ENV_FILE="$(cd "$(dirname "$0")/.." && pwd)/.env"
if [ -f "$ENV_FILE" ]; then
    set -a
    # shellcheck disable=SC1090
    source "$ENV_FILE"
    set +a
fi

# Configurações
SERVICE_NAME="container-migration-tracker-db"
DB_DIR="/var/lib/migration-tracker/db" # Atenção: /tmp é limpo no boot em muitas distros.
CONTAINER_NAME="migration-tracker-db"
DB_USER="${DB_USER:-migration_user}"
DB_PASSWORD="${DB_PASSWORD:?Defina DB_PASSWORD no .env ou no ambiente}"
DB_NAME="${DB_NAME:-migration_tracker}"
DB_PORT="${DB_PORT:-5433}"

echo "--- Iniciando configuração do serviço Systemd para Postgres (Root) ---"

# 1. Criar diretório de dados se não existir
if [ ! -d "$DB_DIR" ]; then
    echo "Criando diretório em $DB_DIR"
    mkdir -p "$DB_DIR"
    # Ajusta o label do SELinux para o Podman (importante em RHEL/Fedora/CentOS)
    chcon -Rt svirt_sandbox_file_t "$DB_DIR" 2>/dev/null || true
fi

# 2. Garantir que containers antigos com o mesmo nome sejam removidos
podman rm -f $CONTAINER_NAME 2>/dev/null

# 3. Rodar o container manualmente uma primeira vez para validar e baixar imagem
echo "Subindo container base..."
podman run -d \
  --name $CONTAINER_NAME \
  --restart always \
  -e POSTGRES_USER="$DB_USER" \
  -e POSTGRES_PASSWORD="$DB_PASSWORD" \
  -e POSTGRES_DB="$DB_NAME" \
  -p "${DB_PORT}:5432" \
  -v "$DB_DIR:/var/lib/postgresql/data:Z" \
  postgres:15-alpine

# 4. Gerar o arquivo de unit do Systemd via Podman
echo "Gerando unit do Systemd..."
podman generate systemd --name $CONTAINER_NAME --new --files --name

# 5. Mover para o diretório do Systemd e configurar permissões
mv ${SERVICE_NAME}.service /etc/systemd/system/
chmod 644 /etc/systemd/system/${SERVICE_NAME}.service

# 6. Recarregar e habilitar
echo "Habilitando serviço no boot..."
systemctl daemon-reload
systemctl enable ${SERVICE_NAME}.service

# 7. Limpar o container atual (o systemd passará a gerenciá-lo)
podman stop $CONTAINER_NAME
podman rm $CONTAINER_NAME

# 8. Start via Systemd
systemctl start ${SERVICE_NAME}.service

echo "--- Configuração concluída ---"
systemctl status ${SERVICE_NAME}.service --no-pager