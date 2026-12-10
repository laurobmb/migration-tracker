#!/bin/bash

# ==============================================================================
# DEBUGGER DE STATUS DO FORKLIFT (MTV)
# ==============================================================================

# 1. Configurações de Acesso
# Se estiver logado no 'oc', ele pega automático. Senão, preencha abaixo:
API_URL=$(oc whoami --show-server 2>/dev/null)
TOKEN=$(oc whoami -t 2>/dev/null)
NAMESPACE="openshift-mtv"

# Override manual (Descomente se não tiver o 'oc' instalado)
# API_URL="https://api.seu-cluster.com:6443"
# TOKEN="sha256~..."

if [ -z "$API_URL" ] || [ -z "$TOKEN" ]; then
    echo "❌ Erro: Não foi possível obter URL ou Token."
    echo "   Faça login com 'oc login' ou edite este script preenchendo as variáveis."
    exit 1
fi

echo "🔍 Conectando em: $API_URL"
echo "📂 Namespace: $NAMESPACE"
echo "---------------------------------------------------"

# 2. Faz a requisição para a API do Forklift
OUTPUT_FILE="/tmp/mtv_raw_debug.json"

curl -k -s \
    -H "Authorization: Bearer $TOKEN" \
    -H "Accept: application/json" \
    "$API_URL/apis/forklift.konveyor.io/v1beta1/namespaces/$NAMESPACE/migrations" > $OUTPUT_FILE

# Verifica se baixou algo válido
if ! jq -e . >/dev/null 2>&1 < $OUTPUT_FILE; then
    echo "❌ Erro: O retorno não é um JSON válido. Verifique o Token."
    cat $OUTPUT_FILE
    exit 1
fi

echo "✅ JSON bruto salvo em: $OUTPUT_FILE"
echo "---------------------------------------------------"
echo "📊 ANALISANDO LISTA DE MIGRAÇÕES (Ordenado por DATA DESC)"
echo "   Verifique se a VM aparece 'Completed' em um plano antigo"
echo "   e 'Failed' no plano novo."
echo "---------------------------------------------------"

# 3. Processa o JSON com JQ para mostrar apenas o essencial
# Formato: DATA | NOME DO PLANO | STATUS DO PLANO | LISTA DE VMs (Nome: Status)
jq -r '
  .items 
  | sort_by(.metadata.creationTimestamp) 
  | reverse 
  | .[] 
  | "\n📅 DATA: \(.metadata.creationTimestamp)\n📜 PLANO: \(.metadata.name)\n🚦 FASE DO PLANO: \(.status.phase)\n💻 VMS:" 
    + (.status.vms[]? | "   - \(.name): \(.phase // "N/A")")
' $OUTPUT_FILE

echo "---------------------------------------------------"
echo "💡 DICA: Se você ver a mesma VM aparecendo duas vezes,"
echo "   a primeira aparição (topo) é a mais recente."
echo "---------------------------------------------------"