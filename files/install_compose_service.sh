#!/bin/bash

# ==============================================================================
# INSTALADOR DE SERVIÇO SYSTEMD PARA O COMPOSE (STACK COMPLETO)
# Executar como ROOT na pasta do projeto: /var/opt/projectos/migration-tracker
# ==============================================================================

SERVICE_NAME="migration-tracker-stack"
PROJECT_DIR=$(pwd)

# 1. Verifica Root
if [ "$EUID" -ne 0 ]; then
  echo "❌ Este script precisa ser executado como root (sudo)."
  exit 1
fi

# 2. Definição da TAG da Imagem
# Se a variável TAG não estiver definida no shell, usa 'latest' como padrão
#APP_TAG="${TAG:-latest}"
APP_TAG="developer-v2.0"

echo "--- Configurando Systemd para o arquivo Compose ---"
echo "📂 Diretório Base: $PROJECT_DIR"
echo "🏷️  Versão da Imagem (TAG): $APP_TAG"

# 3. Detectar qual comando de compose usar
COMPOSE_BIN=""
if command -v podman-compose &> /dev/null; then
    COMPOSE_BIN=$(command -v podman-compose)
    echo "🐳 Ferramenta detectada: podman-compose"
elif command -v docker &> /dev/null; then
    # Verifica plugin docker compose
    COMPOSE_BIN="$(command -v docker) compose"
    echo "🐳 Ferramenta detectada: docker compose"
elif command -v docker-compose &> /dev/null; then
    COMPOSE_BIN=$(command -v docker-compose)
    echo "🐳 Ferramenta detectada: docker-compose"
else
    echo "❌ Erro: Nenhuma ferramenta de compose (podman-compose ou docker compose) encontrada."
    exit 1
fi

# 4. Criar o arquivo de unidade do Systemd
cat > /etc/systemd/system/${SERVICE_NAME}.service <<EOF
[Unit]
Description=Migration Tracker Full Stack (App, DB, Monitoring)
Documentation=https://github.com/seu-repo/migration-tracker
Requires=network-online.target
After=network-online.target

[Service]
Type=simple
User=root
Group=root

# Define o diretório de trabalho
WorkingDirectory=$PROJECT_DIR

# --- VARIÁVEIS DE AMBIENTE ---
# Passa a TAG para o compose.yml (substitui \${TAG:-latest})
Environment="TAG=${APP_TAG}"
# Environment="GIN_MODE=release" # Opcional: pode adicionar outras aqui

# Timeout longo para permitir o build/pull das imagens no boot
TimeoutStartSec=300

# Comandos de Ciclo de Vida
# Antes de iniciar, tenta fazer build/pull usando a TAG definida
ExecStartPre=$COMPOSE_BIN pull
ExecStartPre=$COMPOSE_BIN build

# Sobe o stack e acopla ao log do systemd
ExecStart=$COMPOSE_BIN up 

# Ao parar o serviço, derruba os containers graciosamente
ExecStop=$COMPOSE_BIN down

# Reinicia se o processo do compose morrer
Restart=always
RestartSec=10s

# Logs
StandardOutput=journal
StandardError=journal
SyslogIdentifier=migration-stack

[Install]
WantedBy=multi-user.target
EOF

echo "✅ Arquivo criado: /etc/systemd/system/${SERVICE_NAME}.service com TAG=${APP_TAG}"

# 5. Ajustes de SELinux (Importante para Podman no Fedora/RHEL)
if command -v sestatus &> /dev/null; then
    echo "🛡️  Aplicando contexto SELinux aos volumes do projeto..."
    chcon -Rt svirt_sandbox_file_t "$PROJECT_DIR" 2>/dev/null || true
fi

# 6. Ativação
echo "🔄 Recarregando Systemd..."
systemctl daemon-reload

echo "🔌 Habilitando no boot..."
systemctl enable ${SERVICE_NAME}.service

echo "🚀 Iniciando o stack agora..."
systemctl restart ${SERVICE_NAME}.service

echo "========================================================"
# Verifica se subiu
sleep 5
if systemctl is-active --quiet ${SERVICE_NAME}.service; then
    echo "🎉 SUCESSO: O stack está rodando via Systemd na versão ${APP_TAG}!"
    echo "👉 Verifique os logs: journalctl -fu ${SERVICE_NAME}"
    echo "👉 Status detalhado:  systemctl status ${SERVICE_NAME}"
else
    echo "⚠️  ERRO: O serviço falhou ao iniciar."
    systemctl status ${SERVICE_NAME} --no-pager
fi
echo "========================================================"