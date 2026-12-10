package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"migration-tracker/internal/database"
	"migration-tracker/internal/middleware"
	"migration-tracker/internal/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// CreateVM - New VM
func CreateVM(c *gin.Context) {
	hostname := c.PostForm("hostname")
	cluster := c.PostForm("cluster")
	wave := c.PostForm("wave")
	estHours := c.PostForm("estimated_hours")

	session := sessions.Default(c)
	userID := session.Get("user_id").(uint)

	if hostname == "" || cluster == "" {
		c.Redirect(http.StatusFound, "/dashboard")
		return
	}

	hours, _ := strconv.ParseFloat(estHours, 64)

	vmType := c.DefaultPostForm("type", "cold")
	if vmType != "cold" && vmType != "warm" {
		vmType = "cold"
	}

	vm := models.VM{
		Hostname:       hostname,
		Cluster:        cluster,
		Wave:           wave,
		Type:           vmType,
		EstimatedHours: hours,
		Status:         "PRE_CHECK",
		LastNote:       "Created manually via Dashboard",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := database.DB.Create(&vm).Error; err != nil {
		log.Printf("❌ Error creating VM: %v", err)
	} else {
		middleware.VmsCreated.Inc()
		database.DB.Create(&models.VMHistory{
			VMID:      vm.ID,
			UserID:    userID,
			OldStatus: "-",
			NewStatus: "PRE_CHECK",
			Note:      "VM Registered in system",
		})
	}

	c.Redirect(http.StatusFound, "/dashboard?success=true")
}

// BulkUpdateVMs - Mass Action
func BulkUpdateVMs(c *gin.Context) {
	ids := c.PostFormArray("ids[]")
	newStatus := c.PostForm("status")
	note := c.PostForm("note")

	session := sessions.Default(c)
	userID := session.Get("user_id").(uint)

	if len(ids) == 0 {
		redirectURL := "/dashboard"
		currentQuery := c.PostForm("current_query")
		if currentQuery != "" {
			redirectURL = "/dashboard?" + currentQuery
		}
		c.Redirect(http.StatusFound, redirectURL)
		return
	}

	tx := database.DB.Begin()

	for _, id := range ids {
		var vm models.VM
		if err := tx.First(&vm, id).Error; err != nil {
			continue
		}

		durationSeconds := int64(time.Since(vm.UpdatedAt).Seconds())

		history := models.VMHistory{
			VMID:            vm.ID,
			UserID:          userID,
			OldStatus:       vm.Status,
			NewStatus:       newStatus,
			Note:            note + " (Bulk Update)",
			DurationSeconds: durationSeconds,
		}
		tx.Create(&history)

		vm.Status = newStatus
		vm.LastNote = note
		tx.Save(&vm)
	}

	tx.Commit()
	log.Printf("✅ [BULK] %d VMs updated to %s", len(ids), newStatus)

	redirectURL := "/dashboard"
	currentQuery := c.PostForm("current_query")
	if currentQuery != "" {
		redirectURL = "/dashboard?" + currentQuery
	}
	c.Redirect(http.StatusFound, redirectURL)
}

// UpdateVMStatus - Individual Action
func UpdateVMStatus(c *gin.Context) {
	id := c.Param("id")
	newStatus := c.PostForm("status")
	note := c.PostForm("note")
	hoursInput := c.PostForm("hours")

	session := sessions.Default(c)
	userID := session.Get("user_id").(uint)
	username := session.Get("username")

	log.Printf("📝 [UPDATE] User '%v' attempting to update VM ID %s to '%s'", username, id, newStatus)

	var vm models.VM
	if err := database.DB.First(&vm, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "VM not found"})
		return
	}

	addedHours, _ := strconv.ParseFloat(hoursInput, 64)
	vm.ActualHours += addedHours

	duration := time.Since(vm.UpdatedAt)
	durationSeconds := int64(duration.Seconds())

	tx := database.DB.Begin()

	historyNote := note
	if addedHours > 0 {
		historyNote = fmt.Sprintf("%s (+%.1fh)", note, addedHours)
	}

	history := models.VMHistory{
		VMID:            vm.ID,
		UserID:          userID,
		OldStatus:       vm.Status,
		NewStatus:       newStatus,
		Note:            historyNote,
		DurationSeconds: durationSeconds,
	}
	if err := tx.Create(&history).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "History error"})
		return
	}

	vm.Status = newStatus
	vm.LastNote = note
	if err := tx.Save(&vm).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Update error"})
		return
	}

	tx.Commit()

	redirectURL := "/dashboard"
	currentQuery := c.PostForm("current_query")
	if currentQuery != "" {
		redirectURL = "/dashboard?" + currentQuery
	}
	c.Redirect(http.StatusFound, redirectURL)
}