package handlers

import (
	"net/http"
	
	"migration-tracker/internal/database" // Importe seu pacote de DB

	"github.com/gin-gonic/gin"
)

// LivenessProbe: O OpenShift chama isso para saber se o container está rodando.
// Se falhar (ex: deadlock), o OpenShift mata e reinicia o pod.
// Rota: /healthz
func LivenessProbe(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "alive",
		"system": "migration-tracker",
	})
}

// ReadinessProbe: O OpenShift chama isso para saber se o pod pode receber tráfego.
// Verifica se o Banco de Dados está acessível. Se falhar, o pod sai do Load Balancer.
// Rota: /readyz
func ReadinessProbe(c *gin.Context) {
	// Obtém a instância genérica do *sql.DB a partir do GORM
	sqlDB, err := database.DB.DB()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not_ready",
			"error":  "falha na conexao gorm",
		})
		return
	}

	// Tenta pingar o banco real
	if err := sqlDB.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not_ready",
			"error":  "banco de dados inacessivel",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}