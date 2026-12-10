package gdrive

import (
	"fmt"
	"testing"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"
)

func TestSaveConfig(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	// Testar salvamento de configuração
	saveConfig("test_key", "test_value")

	var config models.AppConfig
	if err := database.DB.Where("key = ?", "test_key").First(&config).Error; err != nil {
		t.Errorf("Config was not saved: %v", err)
	}

	if config.Value != "test_value" {
		t.Errorf("Expected value 'test_value', got '%s'", config.Value)
	}

	// Testar atualização de configuração existente
	saveConfig("test_key", "updated_value")

	var updatedConfig models.AppConfig
	if err := database.DB.Where("key = ?", "test_key").First(&updatedConfig).Error; err != nil {
		t.Errorf("Config was not found: %v", err)
	}

	if updatedConfig.Value != "updated_value" {
		t.Errorf("Expected value 'updated_value', got '%s'", updatedConfig.Value)
	}
}

func TestUpdateBackupStatus(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	// Testar atualização de status de sucesso
	updateBackupStatus(true, "Backup completed successfully")

	var lastRun models.AppConfig
	if err := database.DB.Where("key = ?", "backup_last_run").First(&lastRun).Error; err != nil {
		t.Errorf("backup_last_run was not saved: %v", err)
	}

	var status models.AppConfig
	if err := database.DB.Where("key = ?", "backup_status").First(&status).Error; err != nil {
		t.Errorf("backup_status was not saved: %v", err)
	}

	if status.Value != "SUCCESS" {
		t.Errorf("Expected status 'SUCCESS', got '%s'", status.Value)
	}

	var message models.AppConfig
	if err := database.DB.Where("key = ?", "backup_message").First(&message).Error; err != nil {
		t.Errorf("backup_message was not saved: %v", err)
	}

	if message.Value != "Backup completed successfully" {
		t.Errorf("Expected message 'Backup completed successfully', got '%s'", message.Value)
	}

	// Testar atualização de status de erro
	updateBackupStatus(false, "Backup failed: connection error")

	var errorStatus models.AppConfig
	if err := database.DB.Where("key = ?", "backup_status").First(&errorStatus).Error; err != nil {
		t.Errorf("backup_status was not saved: %v", err)
	}

	if errorStatus.Value != "ERROR" {
		t.Errorf("Expected status 'ERROR', got '%s'", errorStatus.Value)
	}
}

func TestIsAuthError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "Token expired error",
			err:      fmt.Errorf("oauth2: token expired and refresh token is not set"),
			expected: true,
		},
		{
			name:     "Invalid grant error",
			err:      fmt.Errorf("invalid_grant"),
			expected: true,
		},
		{
			name:     "Other error",
			err:      fmt.Errorf("some other error"),
			expected: false,
		},
		{
			name:     "Nil error",
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isAuthError(tt.err)
			if result != tt.expected {
				t.Errorf("isAuthError() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// Nota: Testes para getDriveService, uploadCSV, uploadFile e PerformBackupRoutine
// requerem configuração real do Google Drive API, então são mais adequados para
// testes de integração. Aqui focamos nas funções que podem ser testadas isoladamente.

