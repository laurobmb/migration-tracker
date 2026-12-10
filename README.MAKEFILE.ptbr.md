# 📖 Guia do Makefile - Migration Tracker

Este projeto utiliza `make` para automatizar tarefas de compilação, gestão de banco de dados, execução de containers e instalação.

## ⚙️ Configuração Inicial

* **Variáveis de Ambiente:** O Makefile carrega automaticamente o arquivo `.env` se ele existir.
* **Senha de Admin:** A variável `ADMIN_PASSWORD` define a senha dos usuários criados. Se não definida no `.env`, o padrão é `1q2w3e`.
* **Container Tool:** Padrão é `podman`, mas pode ser alterado para `docker` editando o Makefile.

---

## 🚀 1. Desenvolvimento Local (API)

Comandos para rodar e testar a aplicação na sua máquina host.

| Comando | Descrição |
| --- | --- |
| `make build` | Compila o binário da API (`migration-tracker`) para o seu SO atual. |
| `make build-cli` | Compila apenas a ferramenta administrativa (`admin-cli`). |
| `make run` | Compila e executa a API localmente. |
| `make test` | Executa todos os testes unitários do projeto. |
| `make clean` | Remove os binários compilados e a pasta `bin/`. |

---

## 📦 2. Compilação Multi-Plataforma (Release)

Gera binários para distribuição em diferentes sistemas operacionais na pasta `bin/`.

| Comando | Descrição |
| --- | --- |
| `make release` | Limpa, compila para todas as plataformas e gera os pacotes. |
| `make build-all` | Compila para Linux, Windows e Mac (Intel/ARM). |
| `make build-linux` | Gera `.tar.gz` para Linux (amd64). |
| `make build-windows` | Gera `.zip` para Windows (amd64). |
| `make checksums` | Gera hashes SHA256 dos arquivos gerados (para validação de segurança). |

---

## 🖥️ 3. Admin CLI (Execução Local)

Estes comandos rodam a ferramenta `admin-cli` na sua máquina.

> **Atenção:** Requer que o banco de dados esteja acessível via `localhost` ou configuração do `.env`.

| Comando | Descrição |
| --- | --- |
| `make cli-setup` | **Setup Completo:** Inicializa tabelas, popula catálogo de erros e cria usuários. |
| `make cli-init` | Apenas cria as tabelas do banco de dados. |
| `make cli-users` | Cria os usuários padrão (`admin`, `lagomes`, `liz`) usando a senha configurada. |
| `make cli-seed` | **Reset:** Apaga tudo, recria tabelas e popula com dados falsos (demo). |
| `make cli-backup` | Gera um backup `.tar.gz` do banco na raiz do projeto. |

**Comandos com Argumentos:**

* **Backup em pasta específica:**
```bash
make cli-backup-custom PATH_BKP=/tmp/meus_backups

```


* **Restaurar Backup:**
```bash
make cli-restore FILE=/tmp/backup_2025.tar.gz

```



---

## 🐙 4. Containers (Podman/Docker) & Produção

Comandos para gerenciar o ambiente rodando via containers.

| Comando | Descrição |
| --- | --- |
| `make up` | Sobe o ambiente (Banco + API) em background (`compose up -d`). |
| `make down` | Para e remove os containers. |
| `make clean-data` | **Reset Total:** Para containers e apaga os volumes (perda de dados). |
| `make logs` | Exibe os logs do container da API em tempo real. |

---

## ⚙️ 5. Setup Automatizado (Intra-Container)

Estes comandos são úteis quando você acabou de subir o `make up` e precisa configurar o banco que está **dentro** do Docker/Podman.

| Comando | Descrição |
| --- | --- |
| `make setup-prod` | Aguarda o banco subir e executa o init, seed de catálogo e criação de usuários automaticamente dentro do container. |
| `make seed-fake` | Executa o script de população de dados falsos dentro do container. |

---

## 💻 6. Instalação no Sistema

Move os binários para `/usr/local/bin` para que fiquem acessíveis globalmente no terminal.

| Comando | Descrição |
| --- | --- |
| `make install` | Compila e move os binários para o PATH do sistema. |
| `make clean_all` | Remove os binários instalados do sistema. |

---

### 💡 Dica: Adicione um `make help` dinâmico

Você pode adicionar o seguinte código ao final do seu Makefile. Isso fará com que, ao digitar apenas `make` ou `make help`, ele liste todos os comandos disponíveis automaticamente:

```makefile
# ==========================================
# ❓ AJUDA
# ==========================================
.PHONY: help
help: ## Mostra esta mensagem de ajuda
	@echo 'Uso: make [comando]'
	@echo ''
	@echo 'Comandos disponíveis:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

```

**Para funcionar**, você precisa adicionar comentários com `##` na frente dos seus targets existentes. Exemplo:

```makefile
build: ## Compila a API localmente
    @echo "🔨 Compilando API..."
    go build -o $(BINARY_NAME) ./cmd/api

```