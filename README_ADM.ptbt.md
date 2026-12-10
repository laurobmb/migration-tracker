# 🛠️ Migration Tracker - Admin CLI

O **Admin CLI** é uma ferramenta de linha de comando desenvolvida para gerenciar o ciclo de vida do banco de dados, backups, usuários e importação de dados do **Migration Tracker**.

Ele permite realizar operações administrativas sem a necessidade de acessar o banco de dados via SQL manualmente.

## 📋 Pré-requisitos

Para utilizar todas as funcionalidades (especialmente Backup e Restore), certifique-se de ter o seguinte instalado no ambiente onde o CLI será executado:

1. **Acesso ao Banco:** O arquivo `.env` deve estar configurado na raiz ou no mesmo diretório do executável.
2. **Client PostgreSQL:** Os binários `pg_dump` e `psql` devem estar instalados e acessíveis no `$PATH` do sistema (necessário para backup/restore).

## 🚀 Compilação

Para gerar o binário executável a partir da raiz do projeto:

```bash
# Compilar
go build -o admin-cli ./cmd/admin

# Dar permissão de execução (Linux/Mac)
chmod +x admin-cli

```

## 📖 Guia de Comandos

O CLI funciona através de **flags**. Você pode combinar algumas flags para executar ações sequenciais.

### 1. Gestão do Banco de Dados

| Flag | Descrição |
| --- | --- |
| `-init_db` | Cria a estrutura de tabelas (Schema) se não existirem. Não apaga dados existentes. |
| `-seed-catalog` | Popula a tabela de *Problemas Conhecidos* (utilizado para incidentes). |
| `-populate` | Gera um cenário de demonstração completo (VMs, Histórico, Logs, Incidentes). Ideal para testes. |
| `-reset` | **⚠️ PERIGO:** Apaga todas as tabelas do banco de dados (DROP CASCADE). |

**Exemplos de Fluxo:**

* **Limpar tudo e recriar o cenário de Demo:**
```bash
./admin-cli -reset -populate

```


* **Apenas limpar o banco (Deixar vazio):**
```bash
./admin-cli -reset

```


* **Configurar ambiente de Produção limpo:**
```bash
./admin-cli -init_db -seed-catalog

```



---

### 2. Backup e Restore

O CLI gerencia backups completos, incluindo estrutura e dados, compactados em `.tar.gz`.

| Flag | Argumento | Descrição |
| --- | --- | --- |
| `-backup` | (Sem arg) | Inicia o processo de dump do banco. |
| `-path` | `<caminho>` | (Opcional) Define a pasta onde o backup será salvo. Padrão: diretório atual. |
| `-restore` | `<arquivo>` | Restaura o banco a partir de um arquivo `.tar.gz` gerado pelo CLI. |

**Exemplos:**

* **Gerar Backup:**
```bash
./admin-cli -backup -path ./backups

```


* **Restaurar Backup:**
```bash
./admin-cli -restore ./backups/backup_migration_tracker_2025-01-01.tar.gz

```



---

### 3. Gestão de Usuários

Crie ou remova usuários do sistema. Se o usuário já existir, a senha e o perfil serão atualizados.

| Flag | Descrição |
| --- | --- |
| `-new-user` | Indica que você quer criar/atualizar um usuário. |
| `-delete-user` | Indica que você quer remover (soft delete) um usuário. |

**Parâmetros Obrigatórios para `-new-user`:**

* `-username="nome"`
* `-password="senha"`
* `-perfil="admin"` ou `-perfil="user"`
* `-email="email@exemplo.com"`

**Exemplo:**

```bash
./admin-cli -new-user -username="admin" -password="123" -perfil="admin" -email="admin@corp.com"

```

**Para deletar:**

```bash
./admin-cli -delete-user -username="usuario_antigo"

```

---

### 4. Importação de Dados (CSV)

Permite carregar uma lista de VMs em massa.

| Flag | Argumento | Descrição |
| --- | --- | --- |
| `-import` | `<arquivo.csv>` | Caminho do arquivo CSV para processamento. |

**Formato Esperado do CSV:**
O arquivo **não** precisa de cabeçalho, mas se a primeira linha for "hostname...", ela será ignorada.

As colunas devem seguir a ordem:

1. **Hostname** (Obrigatório, Único)
2. **Cluster** (Obrigatório)
3. **Wave** (Obrigatório)
4. **Estimated Hours** (Numérico)
5. **Status** (Opcional, padrão: PRE_CHECK)
6. **Type** (Opcional: cold/warm, padrão: cold)

**Exemplo de CSV:**

```csv
br-srv-01, Cluster-A, Onda-1, 4.5, PRE_CHECK, cold
br-srv-02, Cluster-A, Onda-1, 2.0, MIGRATING, warm

```

**Comando:**

```bash
./admin-cli -import ./carga_inicial.csv

```

---

## ⚙️ Configuração (.env)

O CLI depende das seguintes variáveis de ambiente para conectar no banco:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=migration_user
DB_PASSWORD=migration_pass
DB_NAME=migration_tracker

```

Se o arquivo `.env` não for encontrado, ele tentará ler as variáveis do sistema operacional.