package database

import (
	"log"
	"os"
	"testing"

	"migration-tracker/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// SetupTestDB cria um banco de dados de teste
// Se TEST_DB_DSN estiver definido, usa PostgreSQL, senão usa SQLite em memória
func SetupTestDB(t *testing.T) *gorm.DB {
	var db *gorm.DB
	var err error

	dsn := os.Getenv("TEST_DB_DSN")
	if dsn != "" {
		// Usa PostgreSQL real (útil para testes de integração)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
		if err != nil {
			t.Fatalf("Failed to connect to test database: %v", err)
		}
	} else {
		// Usa SQLite em memória (mais rápido para testes unitários)
		db, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
		if err != nil {
			t.Fatalf("Failed to open in-memory database: %v", err)
		}
	}

	// Migra todas as tabelas
	err = db.AutoMigrate(
		&models.User{},
		&models.VM{},
		&models.VMHistory{},
		&models.Incident{},
		&models.IncidentHistory{},
		&models.KnownProblem{},
		&models.KnownProblemHistory{},
		&models.AppConfig{},
	)
	if err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	return db
}

// CleanupTestDB limpa o banco de dados de teste
func CleanupTestDB(t *testing.T, db *gorm.DB) {
	if db == nil {
		return
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Printf("Error getting SQL DB: %v", err)
		return
	}

	// Para SQLite em memória, não precisa fazer nada
	// Para PostgreSQL, podemos dropar as tabelas ou truncar
	if os.Getenv("TEST_DB_DSN") != "" {
		// PostgreSQL: truncar tabelas
		tables := []string{
			"incident_histories",
			"incidents",
			"vm_histories",
			"vms",
			"known_problems",
			"app_configs",
			"users",
		}
		for _, table := range tables {
			db.Exec("TRUNCATE TABLE " + table + " CASCADE")
		}
	}

	sqlDB.Close()
}

// SetTestDB define o DB global para testes
func SetTestDB(db *gorm.DB) {
	DB = db
}

// ResetTestDB reseta o DB global
func ResetTestDB() {
	DB = nil
}
