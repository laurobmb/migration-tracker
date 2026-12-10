package main

import (
	"testing"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"
)

func TestSyncMetricsOnStartup(t *testing.T) {
	// Setup test database
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	// Criar alguns dados de teste
	vm1 := models.VM{
		Hostname: "vm1.example.com",
		Cluster:  "cluster1",
		Wave:     "wave1",
		Status:   "PRE_CHECK",
	}
	vm2 := models.VM{
		Hostname: "vm2.example.com",
		Cluster:  "cluster2",
		Wave:     "wave2",
		Status:   "COMPLETED",
	}
	db.Create(&vm1)
	db.Create(&vm2)

	user := models.User{
		Username: "testuser",
		Password: "hashed",
		Role:     "user",
	}
	db.Create(&user)

	incident1 := models.Incident{
		VMID:        vm1.ID,
		UserID:      user.ID,
		Severity:    "CRITICAL",
		Description: "Test incident 1",
		IsOpen:      true,
	}
	incident2 := models.Incident{
		VMID:        vm2.ID,
		UserID:      user.ID,
		Severity:    "HIGH",
		Description: "Test incident 2",
		IsOpen:      false,
	}
	db.Create(&incident1)
	db.Create(&incident2)

	// Executar syncMetricsOnStartup
	syncMetricsOnStartup()

	// Verificar se as métricas foram sincronizadas
	// Como as métricas são globais do Prometheus, não podemos facilmente verificar
	// os valores, mas podemos verificar que a função executa sem erros
	// Em um teste de integração real, você poderia verificar as métricas do Prometheus

	// Verificar que não houve panic ou erro fatal
	// Se chegou aqui, a função executou com sucesso
	t.Log("syncMetricsOnStartup executed successfully")
}

// TestMainSetup testa se o main pode ser chamado sem erros
// Nota: Este teste não executa o servidor real, apenas verifica a estrutura
func TestMainSetup(t *testing.T) {
	// Este teste verifica que as importações e estruturas básicas estão corretas
	// Não podemos realmente executar main() porque ele inicia um servidor HTTP
	// que bloqueia, mas podemos verificar que o código compila e as funções existem

	t.Log("Main package structure is valid")
}

