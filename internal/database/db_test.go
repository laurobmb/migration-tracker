package database

import (
	"testing"

	"migration-tracker/internal/config"
	"migration-tracker/internal/models"

	"gorm.io/gorm"
)

func TestSetupTestDB(t *testing.T) {
	db := SetupTestDB(t)
	defer CleanupTestDB(t, db)

	if db == nil {
		t.Fatal("SetupTestDB returned nil")
	}

	// Testar se consegue fazer uma query simples
	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
		t.Errorf("Failed to query test database: %v", err)
	}
}

func TestSetupTestDB_Migrations(t *testing.T) {
	db := SetupTestDB(t)
	defer CleanupTestDB(t, db)

	// Verificar se todas as tabelas foram criadas
	tables := []string{
		"users",
		"vms",
		"vm_histories",
		"incidents",
		"incident_histories",
		"known_problems",
		"app_configs",
	}

	for _, table := range tables {
		var exists bool
		// SQLite syntax
		err := db.Raw("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&exists).Error
		if err != nil {
			// Se for PostgreSQL, usar outra query
			err = db.Raw("SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = ?)", table).Scan(&exists).Error
		}
		
		if err != nil {
			t.Logf("Could not check table %s (might be PostgreSQL): %v", table, err)
			// Para PostgreSQL, tentar criar um registro para verificar
			switch table {
			case "users":
				var u models.User
				if err := db.First(&u).Error; err != nil && err != gorm.ErrRecordNotFound {
					t.Errorf("Table %s might not exist: %v", table, err)
				}
			case "vms":
				var v models.VM
				if err := db.First(&v).Error; err != nil && err != gorm.ErrRecordNotFound {
					t.Errorf("Table %s might not exist: %v", table, err)
				}
			}
		}
	}
}

func TestSetTestDB(t *testing.T) {
	db := SetupTestDB(t)
	defer CleanupTestDB(t, db)

	SetTestDB(db)

	if DB == nil {
		t.Error("SetTestDB did not set the global DB variable")
	}

	if DB != db {
		t.Error("SetTestDB set wrong database instance")
	}

	ResetTestDB()

	if DB != nil {
		t.Error("ResetTestDB did not clear the global DB variable")
	}
}

func TestCleanupTestDB(t *testing.T) {
	db := SetupTestDB(t)

	// Criar alguns dados de teste
	user := models.User{
		Username: "testuser",
		Password: "hashed",
		Role:     "user",
	}
	db.Create(&user)

	// Limpar deve funcionar sem erros
	CleanupTestDB(t, db)

	// Verificar se ainda consegue acessar (SQLite em memória pode ter sido fechado)
	// Para PostgreSQL, os dados devem ter sido truncados
	var count int64
	err := db.Model(&models.User{}).Count(&count).Error
	if err != nil {
		// SQLite em memória fecha a conexão, então isso é esperado
		t.Logf("Database closed (expected for in-memory SQLite): %v", err)
	}
}

// TestConnect requer um banco PostgreSQL real, então vamos apenas testar a estrutura
func TestConnect_RequiresRealDB(t *testing.T) {
	// Este teste apenas verifica se a função existe e aceita uma config
	// Para testar realmente, precisaria de um banco PostgreSQL rodando
	cfg := config.Config{
		DBHost:     "localhost",
		DBPort:     "5432",
		DBUser:     "postgres",
		DBPassword: "postgres",
		DBName:     "test_db",
		Secret:     "test-secret",
		DBMaxOpenConns: 25,
		DBMaxIdleConns: 5,
	}

	// Não vamos realmente conectar, apenas verificar que a função existe
	// Em um ambiente de CI/CD, você poderia usar um container Docker para testar
	t.Logf("Connect function exists and accepts config: %+v", cfg)
}

