package config

import (
	"os"
	"testing"
)

func TestGetEnv(t *testing.T) {
	// Teste com variável de ambiente definida
	os.Setenv("TEST_VAR", "test_value")
	defer os.Unsetenv("TEST_VAR")

	result := getEnv("TEST_VAR", "default")
	if result != "test_value" {
		t.Errorf("Expected 'test_value', got '%s'", result)
	}

	// Teste com variável não definida (deve usar fallback)
	result = getEnv("NONEXISTENT_VAR", "default_value")
	if result != "default_value" {
		t.Errorf("Expected 'default_value', got '%s'", result)
	}
}

func TestGetEnvInt(t *testing.T) {
	// Teste com variável de ambiente definida como número válido
	os.Setenv("TEST_INT", "42")
	defer os.Unsetenv("TEST_INT")

	result := getEnvInt("TEST_INT", 10)
	if result != 42 {
		t.Errorf("Expected 42, got %d", result)
	}

	// Teste com variável não definida (deve usar fallback)
	result = getEnvInt("NONEXISTENT_INT", 99)
	if result != 99 {
		t.Errorf("Expected 99, got %d", result)
	}

	// Teste com valor inválido (deve usar fallback)
	os.Setenv("INVALID_INT", "not_a_number")
	defer os.Unsetenv("INVALID_INT")

	result = getEnvInt("INVALID_INT", 50)
	if result != 50 {
		t.Errorf("Expected 50 (fallback), got %d", result)
	}
}

func TestLoadConfig(t *testing.T) {
	// Salvar valores originais
	originalDBHost := os.Getenv("DB_HOST")
	originalDBPort := os.Getenv("DB_PORT")
	originalSecret := os.Getenv("SESSION_SECRET")

	// Definir variáveis de teste
	os.Setenv("DB_HOST", "test_host")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("SESSION_SECRET", "test_secret")
	defer func() {
		// Restaurar valores originais
		if originalDBHost != "" {
			os.Setenv("DB_HOST", originalDBHost)
		} else {
			os.Unsetenv("DB_HOST")
		}
		if originalDBPort != "" {
			os.Setenv("DB_PORT", originalDBPort)
		} else {
			os.Unsetenv("DB_PORT")
		}
		if originalSecret != "" {
			os.Setenv("SESSION_SECRET", originalSecret)
		} else {
			os.Unsetenv("SESSION_SECRET")
		}
	}()

	cfg := LoadConfig()

	if cfg.DBHost != "test_host" {
		t.Errorf("Expected DBHost 'test_host', got '%s'", cfg.DBHost)
	}

	if cfg.DBPort != "5433" {
		t.Errorf("Expected DBPort '5433', got '%s'", cfg.DBPort)
	}

	if cfg.Secret != "test_secret" {
		t.Errorf("Expected Secret 'test_secret', got '%s'", cfg.Secret)
	}

	// Testar valores padrão quando variáveis não estão definidas
	os.Unsetenv("DB_HOST")
	os.Unsetenv("DB_PORT")
	os.Unsetenv("SESSION_SECRET")

	cfg = LoadConfig()

	if cfg.DBHost != "localhost" {
		t.Errorf("Expected default DBHost 'localhost', got '%s'", cfg.DBHost)
	}

	if cfg.DBPort != "5432" {
		t.Errorf("Expected default DBPort '5432', got '%s'", cfg.DBPort)
	}

	if cfg.Secret != "super-secret-key" {
		t.Errorf("Expected default Secret 'super-secret-key', got '%s'", cfg.Secret)
	}
}

func TestLoadConfig_WithIntDefaults(t *testing.T) {
	// Testar valores padrão de inteiros
	os.Unsetenv("DB_MAX_OPEN_CONNS")
	os.Unsetenv("DB_MAX_IDLE_CONNS")

	cfg := LoadConfig()

	if cfg.DBMaxOpenConns != 25 {
		t.Errorf("Expected default DBMaxOpenConns 25, got %d", cfg.DBMaxOpenConns)
	}

	if cfg.DBMaxIdleConns != 5 {
		t.Errorf("Expected default DBMaxIdleConns 5, got %d", cfg.DBMaxIdleConns)
	}

	// Testar com valores definidos
	os.Setenv("DB_MAX_OPEN_CONNS", "100")
	os.Setenv("DB_MAX_IDLE_CONNS", "10")
	defer func() {
		os.Unsetenv("DB_MAX_OPEN_CONNS")
		os.Unsetenv("DB_MAX_IDLE_CONNS")
	}()

	cfg = LoadConfig()

	if cfg.DBMaxOpenConns != 100 {
		t.Errorf("Expected DBMaxOpenConns 100, got %d", cfg.DBMaxOpenConns)
	}

	if cfg.DBMaxIdleConns != 10 {
		t.Errorf("Expected DBMaxIdleConns 10, got %d", cfg.DBMaxIdleConns)
	}
}

