package config

import (
	"os"
	"strconv"
	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	Secret     string
	DBMaxOpenConns int // Novo
    DBMaxIdleConns int // Novo
}

func LoadConfig() Config {
	_ = godotenv.Load() // Tenta ler .env, ignora se não existir

	return Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "postgres"),
		Secret:     getEnv("SESSION_SECRET", "super-secret-key"),
		DBMaxOpenConns: getEnvInt("DB_MAX_OPEN_CONNS", 25), 
        DBMaxIdleConns: getEnvInt("DB_MAX_IDLE_CONNS", 5),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, exists := os.LookupEnv(key); exists {
		// Tenta converter string para int (ex: "100" -> 100)
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
		// Se der erro na conversão (ex: valor "abc"), retorna o fallback
	}
	return fallback
}