package database

import (
	"fmt"
	"log"
	"time"

	"migration-tracker/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB é a instância global do GORM
var DB *gorm.DB

func Connect(cfg config.Config) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=America/Sao_Paulo",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)

	var err error
	var database *gorm.DB

	// Configuração opcional de Log do GORM (ajuda a debugar)
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	// --- LÓGICA DE RETRY (GORM VERSION) ---
	counts := 0
	for {
		// Tenta abrir a conexão usando o driver do Postgres para GORM
		database, err = gorm.Open(postgres.Open(dsn), gormConfig)
		
		if err != nil {
			log.Printf("⚠️  [GORM] Erro ao abrir conexão (tentativa %d): %v", counts+1, err)
		} else {
			// Se abriu, precisamos pegar a instância SQL genérica para dar o Ping
			sqlDB, errPing := database.DB()
			if errPing == nil && sqlDB.Ping() == nil {
				log.Println("✅ [GORM] Conectado ao Banco de Dados com sucesso!")
				DB = database // Atribui à variável global
				
				// Configurações de Pool de Conexão (Opcional, mas recomendado)
				sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
				sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
				sqlDB.SetConnMaxLifetime(time.Hour)
				
				break // Sai do loop (Sucesso)
			}
			log.Printf("⚠️  [GORM] Banco ainda não responde ao Ping (tentativa %d)", counts+1)
		}

		if counts >= 15 { // 15 tentativas * 2 segundos = 30 segundos
			log.Fatal("❌ Desistindo: Não foi possível conectar ao banco após várias tentativas.")
		}

		log.Println("⏳ Aguardando 2 segundos antes de tentar novamente...")
		time.Sleep(2 * time.Second)
		counts++
	}
}