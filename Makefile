# ==========================================
# 🛠️ VARIÁVEIS DO PROJETO
# ==========================================
BINARY_NAME=migration-tracker
CLI_NAME=admin-cli
BUILD_DIR=bin
VERSION=v1.4.0
CONTAINER_TOOL=podman

# Carrega variáveis do .env se existir
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# Define uma senha padrão CASO não exista no .env (Fallback)
ADMIN_PASSWORD ?= 1q2w3e

# ==========================================
# ❓ AJUDA (MENU PRINCIPAL)
# ==========================================
.PHONY: help
help:
	@echo "========================================================================"
	@echo "                  MIGRATION TRACKER - MAKEFILE                          "
	@echo "========================================================================"
	@echo "Uso: make [comando]"
	@echo ""
	@echo "🌐 DESENVOLVIMENTO LOCAL"
	@echo "  build            - Compila o binário da API"
	@echo "  build-cli        - Compila a CLI de administração"
	@echo "  run              - Compila e executa a API localmente"
	@echo "  test             - Executa a suíte de testes unitários"
	@echo "  clean            - Remove binários e diretórios de build"
	@echo "  release          - Gera release completa (limpa, compila tudo)"
	@echo ""
	@echo "📦 RELEASE (CROSS-PLATFORM)"
	@echo "  build-linux      - Gera release tar.gz para Linux (amd64)"
	@echo "  build-windows    - Gera release .zip para Windows (amd64)"
	@echo "  build-mac-intel  - Gera release tar.gz para Mac (Intel)"
	@echo "  build-mac-arm    - Gera release tar.gz para Mac (M1/M2)"
	@echo "  checksums        - Gera hashes SHA256 dos arquivos gerados"
	@echo ""
	@echo "🛠️  ADMINISTRAÇÃO (CLI LOCAL)"
	@echo "  cli-init         - Inicializa as tabelas do banco de dados (Schema)"
	@echo "  cli-users        - Cria usuários padrão (admin/lagomes/liz)"
	@echo "  cli-catalog      - Popula catálogo de erros conhecidos"
	@echo "  cli-seed         - Reset total: Apaga, recria e insere dados fake"
	@echo "  cli-setup        - Fluxo completo: Init + Users + Catalog"
	@echo "  cli-backup       - Gera backup completo (.tar.gz) na raiz"
	@echo "  cli-restore      - Restaura backup (Uso: make cli-restore FILE=...)"
	@echo ""
	@echo "🐳 OPERAÇÃO VIA CONTAINER ($(CONTAINER_TOOL))"
	@echo "  up               - Sobe a stack (API + DB) em background"
	@echo "  down             - Para e remove os containers"
	@echo "  logs             - Segue os logs da aplicação"
	@echo "  clean-data       - Para a stack e APAGA todos os volumes (CUIDADO)"
	@echo "  container-setup-prod - Configura banco DENTRO do container (Init/Users)"
	@echo "  container-seed-fake  - Gera dados fake DENTRO do container"
	@echo ""
	@echo "💻 INSTALAÇÃO NO SISTEMA"
	@echo "  install          - Compila e move binários para /usr/local/bin"
	@echo "  clean_all        - Remove binários instalados do sistema"
	@echo ""
	@echo "========================================================================"

# ==========================================
# 💻 DESENVOLVIMENTO LOCAL (API)
# ==========================================

release: clean build-all build
	@echo "✅ Release $(VERSION) gerada com sucesso em $(BUILD_DIR)/"

build:
	@echo "🔨 Compilando API..."
	go build -o $(BINARY_NAME) ./cmd/api

build-cli:
	@echo "🔨 Compilando Admin CLI..."
	go build -o $(CLI_NAME) ./cmd/admin

run:
	@echo "🚀 Rodando API localmente..."
	./$(BINARY_NAME)

test:
	@echo "🧪 Executando testes unitários..."
	go test -v ./...

clean:
	@echo "🧹 Limpando binários..."
	rm -f $(BINARY_NAME) $(CLI_NAME)
	rm -rf $(BUILD_DIR)

build-all: build-linux build-windows build-mac-intel build-mac-arm build build-cli

# Linux (amd64) -> tar.gz
build-linux:
	@echo "🐧 Compilando Linux (amd64)..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/api
	@echo "📦 Empacotando Linux..."
	tar -czvf $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64.tar.gz -C $(BUILD_DIR) $(BINARY_NAME)-linux-amd64

# Windows (amd64) -> zip
build-windows:
	@echo "🪟 Compilando Windows (amd64)..."
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/api
	@echo "📦 Empacotando Windows..."
	cd $(BUILD_DIR) && zip $(BINARY_NAME)-windows-amd64.zip $(BINARY_NAME)-windows-amd64.exe

# Mac Intel -> tar.gz
build-mac-intel:
	@echo "🍎 Compilando Mac (Intel)..."
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/api
	@echo "📦 Empacotando Mac Intel..."
	tar -czvf $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64.tar.gz -C $(BUILD_DIR) $(BINARY_NAME)-darwin-amd64

# Mac ARM (M1/M2) -> tar.gz
build-mac-arm:
	@echo "🍎 Compilando Mac (M1/M2)..."
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/api
	@echo "📦 Empacotando Mac ARM..."
	tar -czvf $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64.tar.gz -C $(BUILD_DIR) $(BINARY_NAME)-darwin-arm64

checksums:
	@echo "🔒 Gerando checksums..."
	cd $(BUILD_DIR) && sha256sum *.tar.gz *.zip > checksums.txt

# ==========================================
# 🖥️ ADMIN CLI - COMANDOS LOCAIS
# ==========================================

cli-init: build-cli
	./$(CLI_NAME) -init_db

cli-catalog: build-cli
	./$(CLI_NAME) -seed-catalog

cli-seed: build-cli
	./$(CLI_NAME) -populate -reset

cli-users: build-cli
	@echo "👤 Criando usuários locais..."
	./$(CLI_NAME) -new-user -username="admin" -password="$(ADMIN_PASSWORD)" -perfil="admin" -email="admin@example.com"
	./$(CLI_NAME) -new-user -username="lagomes" -password="$(ADMIN_PASSWORD)" -perfil="admin" -email="laurobmb@gmail.com"
	./$(CLI_NAME) -new-user -username="liz" -password="$(ADMIN_PASSWORD)" -perfil="user" -email="liz@example.com"

# --- CORREÇÃO AQUI: Mudamos a ordem para Users virem antes do Catalog ---
cli-setup: cli-init cli-users cli-catalog
	@echo "✅ Setup local completo finalizado!"

cli-backup: build-cli
	./$(CLI_NAME) -backup

cli-backup-custom: build-cli
	@if [ -z "$(PATH_BKP)" ]; then \
		echo "❌ Erro: Defina o caminho. Ex: make cli-backup-custom PATH_BKP=/tmp/meus_backups"; \
	else \
		./$(CLI_NAME) -backup -path $(PATH_BKP); \
	fi

cli-restore: build-cli
	@if [ -z "$(FILE)" ]; then \
		echo "❌ Erro: Defina o arquivo. Ex: make cli-restore FILE=/tmp/backup.tar.gz"; \
	else \
		./$(CLI_NAME) -restore $(FILE); \
	fi

# ==========================================
# 🐙 PODMAN / DOCKER & PRODUÇÃO
# ==========================================

up:
	@echo "🐙 Subindo containers com $(CONTAINER_TOOL)..."
	$(CONTAINER_TOOL) compose up -d --build
	@echo "✅ Ambiente rodando! Acesse https://app.migrationtracker.com.br:8443"

down:
	@echo "🛑 Parando containers..."
	$(CONTAINER_TOOL) compose down

clean-data:
	@echo "🔥 Apagando tudo (Volumes)..."
	$(CONTAINER_TOOL) compose down -v

logs:
	$(CONTAINER_TOOL) compose logs -f app

# ==========================================
# ⚙️ SETUP AUTOMATIZADO (DENTRO DO CONTAINER)
# ==========================================

container-setup-prod:
	@echo "⏳ Aguardando containers estabilizarem (5s)..."
	@sleep 5
	@echo "🛠️  [1/3] Inicializando Tabelas do Banco..."
	$(CONTAINER_TOOL) compose exec app ./admin-cli -init_db
	@echo "👤 [2/3] Criando Usuários Padrão..."
	$(CONTAINER_TOOL) compose exec app ./admin-cli -new-user -username="admin" -password="$(ADMIN_PASSWORD)" -perfil="admin" -email="admin@example.com"
	$(CONTAINER_TOOL) compose exec app ./admin-cli -new-user -username="lagomes" -password="$(ADMIN_PASSWORD)" -perfil="admin" -email="laurobmb@gmail.com"
	$(CONTAINER_TOOL) compose exec app ./admin-cli -new-user -username="liz" -password="$(ADMIN_PASSWORD)" -perfil="user" -email="liz@example.com"
	@echo "🌱 [3/3] Populando Catálogo de Erros Conhecidos..."
	$(CONTAINER_TOOL) compose exec app ./admin-cli -seed-catalog
	@echo "✅ Setup concluído com sucesso!"

container-seed-fake:
	@echo "🎲 Gerando dados aleatórios (Container)..."
	$(CONTAINER_TOOL) compose exec app ./admin-cli -populate -reset

# ==========================================
# 💻 Install
# ==========================================

copy:
	@echo "⏳ Copiando binario migration-tracker-api para o PATH"
	mv $(BINARY_NAME) /usr/local/bin/migration-tracker-api
	chmod +x /usr/local/bin/migration-tracker-api
	@echo "⏳ Copiando binario admin-cli para o PATH"
	mv $(CLI_NAME) /usr/local/bin/migration-tracker-admin-cli
	chmod +x /usr/local/bin/migration-tracker-admin-cli

clean_all:
	@echo "🧹 Limpando binários instalados..."
	rm -f /usr/local/bin/migration-tracker-admin-cli
	rm -f /usr/local/bin/migration-tracker-api

install: build copy