#!/bin/bash

# Carrega variáveis do .env se existir
ENV_FILE="$(cd "$(dirname "$0")/.." && pwd)/.env"
if [ -f "$ENV_FILE" ]; then
    set -a
    # shellcheck disable=SC1090
    source "$ENV_FILE"
    set +a
fi

# --- CONFIGURAÇÕES ---
API_URL="${API_URL:-http://localhost:8082}"
USERNAME="${ADMIN_USER:-admin}"
PASSWORD="${ADMIN_PASSWORD:?Defina ADMIN_PASSWORD no .env ou no ambiente}"
COOKIE_FILE="/tmp/migration_cookie_jar.txt"

# Dados da VM a ser criada
VM_HOSTNAME="lalabr-proxy-sq-01"
VM_CLUSTER="Cluster-Alpha"
VM_WAVE="Onda-01"
VM_HOURS="2.0"
VM_TYPE="warm"

# Limpa cookie antigo se existir
rm -f "$COOKIE_FILE"

echo "🔐 1. Tentando fazer Login..."

# 1. LOGIN
# -k: Ignora erro de SSL (self-signed)
# -c: Salva os cookies recebidos no arquivo (Cookie Jar)
# -d: Dados do POST
# -s: Silent (não mostra barra de progresso)
# -o /dev/null: Joga o HTML fora, queremos apenas o cookie
curl -k -s -c "$COOKIE_FILE" \
     -d "username=$USERNAME" \
     -d "password=$PASSWORD" \
     "$API_URL/login" > /dev/null

# Verifica se o cookie foi criado
if [ ! -s "$COOKIE_FILE" ]; then
    echo "❌ Erro: Falha no login. Nenhum cookie recebido."
    exit 1
fi

echo "✅ Login realizado. Cookie salvo."
echo "🖥️  2. Criando a VM: $VM_HOSTNAME..."

# 2. CRIAR VM
# -b: Usa os cookies salvos no arquivo para autenticar
# -L: Segue o redirecionamento (o /create redireciona para o /dashboard após sucesso)
# -w: Mostra o código HTTP final
HTTP_STATUS=$(curl -k -s -L -b "$COOKIE_FILE" \
     -d "hostname=$VM_HOSTNAME" \
     -d "cluster=$VM_CLUSTER" \
     -d "wave=$VM_WAVE" \
     -d "estimated_hours=$VM_HOURS" \
     -d "type=$VM_TYPE" \
     -w "%{http_code}" \
     -o /tmp/response_body.html \
     "$API_URL/create")

# Análise do Resultado
if [ "$HTTP_STATUS" == "200" ]; then
    # Verifica se no HTML de retorno tem mensagem de sucesso ou se a VM aparece na lista
    if grep -q "$VM_HOSTNAME" /tmp/response_body.html; then
        echo "🎉 Sucesso! A VM '$VM_HOSTNAME' foi criada e encontrada no Dashboard."
    else
        echo "⚠️  Aviso: O status foi 200, mas não encontrei o nome da VM no HTML de retorno."
        echo "   Pode ser que ela já exista ou houve um erro silencioso."
    fi
else
    echo "❌ Erro ao criar VM. Código HTTP: $HTTP_STATUS"
fi

# Limpeza
rm -f "$COOKIE_FILE" /tmp/response_body.html