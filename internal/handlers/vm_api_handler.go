package handlers

import (
	"net/http"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

// GetVMByHostname - API para buscar VM por hostname (retorna JSON)
// Útil para automação e scripts
func GetVMByHostname(c *gin.Context) {
	hostname := c.Query("hostname")
	if hostname == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "hostname parameter is required"})
		return
	}

	var vm models.VM
	// Busca exata (case-insensitive)
	if err := database.DB.Where("LOWER(hostname) = LOWER(?)", hostname).First(&vm).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":    "VM not found",
			"hostname": hostname,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":              vm.ID,
		"hostname":        vm.Hostname,
		"cluster":         vm.Cluster,
		"wave":            vm.Wave,
		"status":          vm.Status,
		"type":            vm.Type,
		"estimated_hours": vm.EstimatedHours,
		"actual_hours":    vm.ActualHours,
		"last_note":       vm.LastNote,
		"created_at":      vm.CreatedAt,
		"updated_at":      vm.UpdatedAt,
	})
}

// SearchVMsByHostname - API para buscar VMs por hostname (busca parcial, retorna lista)
func SearchVMsByHostname(c *gin.Context) {
	hostname := c.Query("hostname")
	if hostname == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "hostname parameter is required"})
		return
	}

	var vms []models.VM
	database.DB.Where("hostname ILIKE ?", "%"+hostname+"%").Find(&vms)

	results := make([]gin.H, len(vms))
	for i, vm := range vms {
		results[i] = gin.H{
			"id":              vm.ID,
			"hostname":        vm.Hostname,
			"cluster":         vm.Cluster,
			"wave":            vm.Wave,
			"status":          vm.Status,
			"type":            vm.Type,
			"estimated_hours": vm.EstimatedHours,
			"actual_hours":    vm.ActualHours,
			"last_note":       vm.LastNote,
			"created_at":      vm.CreatedAt,
			"updated_at":      vm.UpdatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"count": len(results),
		"vms":   results,
	})
}
