package handlers

import (
	"fmt"
	"log"
	"net/http"
	"net/url"

	"migration-tracker/internal/integrations"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func SyncForklift(c *gin.Context) {
	count, err := integrations.SyncFromForklift()

	if err != nil {
		safeErrorMsg := url.QueryEscape("Error synchronizing: " + err.Error())
		c.Redirect(http.StatusFound, "/dashboard?error="+safeErrorMsg)
		return
	}

	msg := fmt.Sprintf("Synchronization completed! %d new VMs found.", count)
	safeSuccessMsg := url.QueryEscape(msg)
	c.Redirect(http.StatusFound, "/dashboard?success="+safeSuccessMsg)
}

func SyncMigrationStatus(c *gin.Context) {
	// 1. Security Check
	session := sessions.Default(c)
	userIDVal := session.Get("user_id")
	if userIDVal == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Login required"})
		return
	}

	// 2. Call REAL integration
	updates, err := integrations.MonitorMigrations()

	if err != nil {
		log.Printf("❌ Erro no Sync de Status (MTV): %v", err)
		c.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("Erro ao conectar no OpenShift: %v", err),
		})
		return
	}

	// 3. Success
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("Sync finalizado. %d VMs tiveram status atualizado via Forklift.", updates),
	})
}