#!/bin/bash

# ==============================================================================
# SCRIPT DE DIAGNÓSTICO: FORÇAR STATUS 'FAILED' EM MÁQUINAS WINDOWS
# Suporta execução via Container (Docker/Podman) ou Cliente Local (psql)
# ==============================================================================

# Nome do container (usado apenas no modo container)
CONTAINER_NAME="migration-tracker-compose-db"
ENV_FILE=".env"

# 1. Carregar Variáveis de Ambiente
if [ ! -f "$ENV_FILE" ]; then
    if [ -f "../$ENV_FILE" ]; then
        ENV_FILE="../$ENV_FILE"
    else
        echo "❌ Erro: Arquivo .env não encontrado."
        exit 1
    fi
fi

echo "📂 Lendo configurações de: $ENV_FILE"
export $(grep -v '^#' $ENV_FILE | xargs)

# 2. Normalizar Variáveis (Tratar diferentes nomes usados em .env)
DB_USER_FINAL=${DB_USER:-$POSTGRES_USER}
DB_NAME_FINAL=${DB_NAME:-$POSTGRES_DB}
DB_PASS_FINAL=${DB_PASSWORD:-$POSTGRES_PASSWORD}
DB_HOST_FINAL=${DB_HOST:-localhost}
DB_PORT_FINAL=${DB_PORT:-5432}

# 3. Validar
if [ -z "$DB_USER_FINAL" ] || [ -z "$DB_NAME_FINAL" ]; then
    echo "❌ Erro: Credenciais de banco não encontradas no .env"
    exit 1
fi

# 4. Definir a Query SQL
SQL="UPDATE vms SET status = 'FAILED', last_note = 'Simulação de Falha (Script Manual)', updated_at = NOW() WHERE hostname ILIKE '%windows%';"

echo "---------------------------------------------------"
echo "🎯 Alvo: Máquinas com 'windows' no nome"
echo "📝 Query: $SQL"
echo "---------------------------------------------------"

# 5. Seleção de Modo (Local vs Container)
MODE="$1" # Lê o primeiro argumento (ex: ./script.sh local)

if [ "$MODE" == "local" ]; then
    # --- MODO LOCAL (psql direto) ---
    echo "🖥️  Modo: CLIENTE LOCAL (psql)"
    
    if ! command -v psql &> /dev/null; then
        echo "❌ Erro: O comando 'psql' não está instalado nesta máquina."
        exit 1
    fi

    echo "🔌 Conectando em $DB_HOST_FINAL:$DB_PORT_FINAL..."
    
    # Exporta a senha para não pedir no prompt
    export PGPASSWORD=$DB_PASS_FINAL
    
    psql -h "$DB_HOST_FINAL" -p "$DB_PORT_FINAL" -U "$DB_USER_FINAL" -d "$DB_NAME_FINAL" -c "$SQL"
    
    EXIT_CODE=$?
    # Limpa a variável de senha por segurança
    unset PGPASSWORD

else
    # --- MODO CONTAINER (Docker/Podman exec) ---
    echo "🐳 Modo: CONTAINER (Execução interna)"
    
    # Detecta runtime
    CMD_BIN="docker"
    if command -v podman &> /dev/null; then
        CMD_BIN="podman"
    fi

    # Tenta descobrir o container se o nome padrão falhar
    if ! $CMD_BIN ps | grep -q "$CONTAINER_NAME"; then
        echo "⚠️  Container '$CONTAINER_NAME' não encontrado. Tentando encontrar qualquer Postgres..."
        FOUND_NAME=$($CMD_BIN ps --format "{{.Names}}" | grep -i "db\|postgres" | head -n 1)
        if [ ! -z "$FOUND_NAME" ]; then
            echo "👉 Usando container encontrado: $FOUND_NAME"
            CONTAINER_NAME=$FOUND_NAME
        else
            echo "❌ Nenhum container de banco encontrado rodando."
            exit 1
        fi
    fi

    echo "🚀 Executando comando dentro do container: $CONTAINER_NAME"
    $CMD_BIN exec -i "$CONTAINER_NAME" psql -U "$DB_USER_FINAL" -d "$DB_NAME_FINAL" -c "$SQL"
    
    EXIT_CODE=$?
fi

# 6. Resultado
echo "---------------------------------------------------"
if [ $EXIT_CODE -eq 0 ]; then
    echo "✅ Sucesso! O status foi alterado para FAILED."
    echo "👉 Verifique o Dashboard para ver a cor Vinho e o Gráfico de Erros."
else
    echo "❌ Falha na execução do SQL."
fi
echo "---------------------------------------------------"