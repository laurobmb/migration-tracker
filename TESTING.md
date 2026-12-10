# Guia de Testes - Migration Tracker

Este documento descreve como executar os testes da aplicação Migration Tracker.

## Estrutura de Testes

Os testes estão organizados da seguinte forma:

- `internal/database/test_helper.go` - Helper para configurar banco de dados de teste
- `internal/handlers/*_test.go` - Testes dos handlers HTTP
- `internal/middleware/*_test.go` - Testes do middleware

## Executando os Testes

### Executar todos os testes

```bash
go test ./...
```

### Executar testes de um pacote específico

```bash
# Testes dos handlers
go test ./internal/handlers/... -v

# Testes do middleware
go test ./internal/middleware/... -v

# Testes do database
go test ./internal/database/... -v
```

### Executar um teste específico

```bash
go test ./internal/handlers/... -run TestShowLogin -v
```

## Configuração do Banco de Dados de Teste

Por padrão, os testes usam SQLite em memória, que é rápido e não requer configuração adicional.

Para usar PostgreSQL real (útil para testes de integração), defina a variável de ambiente:

```bash
export TEST_DB_DSN="host=localhost user=postgres password=postgres dbname=test_db port=5432 sslmode=disable"
go test ./...
```

## Cobertura de Testes

Para gerar um relatório de cobertura:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## Testes Implementados

### Config (`internal/config`)

- **config_test.go**
  - TestGetEnv - Testa obtenção de variáveis de ambiente
  - TestGetEnvInt - Testa obtenção de variáveis de ambiente como inteiros
  - TestLoadConfig - Testa carregamento completo de configuração
  - TestLoadConfig_WithIntDefaults - Testa valores padrão de inteiros

### Database (`internal/database`)

- **db_test.go**
  - TestSetupTestDB - Testa criação de banco de dados de teste
  - TestSetupTestDB_Migrations - Testa se todas as tabelas foram migradas
  - TestSetTestDB - Testa configuração do DB global para testes
  - TestCleanupTestDB - Testa limpeza do banco de teste
  - TestConnect_RequiresRealDB - Documenta que Connect requer PostgreSQL real

### GDrive (`internal/gdrive`)

- **gdrive_test.go**
  - TestSaveConfig - Testa salvamento de configurações
  - TestUpdateBackupStatus - Testa atualização de status de backup
  - TestIsAuthError - Testa detecção de erros de autenticação OAuth

### Admin CLI (`cmd/admin`)

- **admin_test.go**
  - TestHandleInitDB_RequiresPostgreSQL - Documenta que requer PostgreSQL
  - TestHandleUpsertUser - Documenta que requer PostgreSQL
  - TestHandleSoftDeleteUser_RequiresPostgreSQL - Documenta que requer PostgreSQL
  - TestDropAllTables_RequiresPostgreSQL - Documenta que requer PostgreSQL

**Nota:** Os testes do admin CLI documentam as funções, mas não executam SQL real porque usam sintaxe PostgreSQL específica. Para testes completos, use um container Docker com PostgreSQL.

### API (`cmd/api`)

- **main_test.go**
  - TestSyncMetricsOnStartup - Testa sincronização de métricas do Prometheus
  - TestMainSetup - Verifica estrutura do pacote main

### Handlers

- **auth_handler_test.go**
  - TestShowLogin - Testa exibição da página de login
  - TestPerformLogin_Success - Testa login bem-sucedido
  - TestPerformLogin_InvalidUsername - Testa login com usuário inválido
  - TestPerformLogin_InvalidPassword - Testa login com senha inválida
  - TestLogout - Testa logout

- **vm_handler_test.go**
  - TestShowDashboard - Testa exibição do dashboard
  - TestShowDashboard_WithFilters - Testa dashboard com filtros
  - TestCreateVM - Testa criação de VM
  - TestUpdateVMStatus - Testa atualização de status de VM
  - TestGetVMHistory - Testa obtenção de histórico de VM
  - TestBulkUpdateVMs - Testa atualização em massa de VMs
  - TestExportCSV - Testa exportação CSV

- **incident_handler_test.go**
  - TestCreateIncident - Testa criação de incidente
  - TestCreateIncident_WithKnownProblem - Testa criação de incidente com problema conhecido
  - TestShowIncidentManager - Testa exibição do gerenciador de incidentes
  - TestUpdateIncident - Testa atualização de incidente
  - TestResolveIncident - Testa resolução de incidente

- **config_handler_test.go**
  - TestShowConfig_AsAdmin - Testa exibição de configuração como admin
  - TestShowConfig_AsUser - Testa acesso negado para usuário comum
  - TestCreateUser - Testa criação de usuário
  - TestCreateUser_Duplicate - Testa criação de usuário duplicado
  - TestDeleteUser - Testa exclusão de usuário
  - TestDeleteUser_SelfDelete - Testa tentativa de auto-exclusão
  - TestSaveIntegrationsConfig - Testa salvamento de configurações de integração

### Middleware

- **auth_test.go**
  - TestAuthRequired_WithValidSession - Testa acesso com sessão válida
  - TestAuthRequired_WithoutSession - Testa acesso sem sessão
  - TestAuthRequired_PublicRoute - Testa acesso a rota pública

## Dependências de Teste

As seguintes dependências são necessárias para os testes:

- `gorm.io/driver/sqlite` - Driver SQLite para testes em memória
- `golang.org/x/crypto/bcrypt` - Para hash de senhas nos testes

## Notas

- Os testes usam templates HTML reais, então certifique-se de que os templates existem em `templates/*`
- Os testes criam dados temporários que são limpos após cada teste
- Para testes que dependem de integrações externas (Slack, Teams, Email), considere usar mocks

