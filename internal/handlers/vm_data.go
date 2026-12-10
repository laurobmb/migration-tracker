package handlers

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"sort"
	"time"

	"migration-tracker/internal/database"
	"migration-tracker/internal/middleware"
	"migration-tracker/internal/models"

	"github.com/gin-gonic/gin"
)

// GetVMHistory - Unified History API (JSON)
func GetVMHistory(c *gin.Context) {
	id := c.Param("id")

	var timeline []models.TimelineItem

	// 1. FETCH MIGRATION HISTORY (Status Changes)
	var vmHistories []models.VMHistory
	database.DB.Preload("User").Where("vm_id = ?", id).Find(&vmHistories)

	for _, h := range vmHistories {

		color := "primary"
		icon := "bi-arrow-right-circle-fill"

		// 🎨 VISUAL TWEAK: If status is FAILED or ROLLBACK, make it Red
		if h.NewStatus == "FAILED" || h.NewStatus == "ROLLBACK" {
			color = "danger"
			icon = "bi-x-circle-fill"
		} else if h.NewStatus == "COMPLETED" || h.NewStatus == "POS_CHECK" {
			color = "success"
			icon = "bi-check-circle-fill"
		}

		durationStr := ""
		if h.DurationSeconds > 0 {
			hours := h.DurationSeconds / 3600
			mins := (h.DurationSeconds % 3600) / 60
			durationStr = fmt.Sprintf("%dh %dm", hours, mins)
		}

		timeline = append(timeline, models.TimelineItem{
			Type:     "STATUS",
			Title:    fmt.Sprintf("%s → %s", h.OldStatus, h.NewStatus),
			Desc:     h.Note,
			User:     h.User.Username,
			Date:     h.CreatedAt,
			Color:    color,
			Icon:     icon,
			Duration: durationStr,
		})
	}

	// 2. FETCH INCIDENT CREATION
	var incidents []models.Incident
	database.DB.Preload("User").Preload("KnownProblem").Where("vm_id = ?", id).Find(&incidents)

	for _, inc := range incidents {
		problemTitle := "General Incident"
		if inc.KnownProblemID != nil {
			problemTitle = inc.KnownProblem.Title
		}

		timeline = append(timeline, models.TimelineItem{
			Type:  "INCIDENT_OPEN",
			Title: fmt.Sprintf("🚨 Incident Opened: %s", problemTitle),
			Desc:  fmt.Sprintf("<strong>Severity:</strong> %s<br>%s", inc.Severity, inc.Description),
			User:  inc.User.Username,
			Date:  inc.CreatedAt,
			Color: "danger",
			Icon:  "bi-exclamation-diamond-fill",
		})
	}

	// 3. FETCH INCIDENT UPDATES
	var incHistories []models.IncidentHistory
	database.DB.Preload("User").
		Joins("JOIN incidents ON incidents.id = incident_histories.incident_id").
		Where("incidents.vm_id = ?", id).
		Find(&incHistories)

	for _, ih := range incHistories {
		title := "Incident Updated"
		desc := ""
		color := "warning"
		icon := "bi-pencil-fill"

		switch ih.ChangeType {
		case "RESOLVE":
			title = "✅ Incident Resolved"
			desc = "Incident marked as closed."
			color = "success"
			icon = "bi-check-circle-fill"
		case "EDIT_SEVERITY":
			title = "Severity Changed"
			desc = fmt.Sprintf("From <strong>%s</strong> to <strong>%s</strong>", ih.OldValue, ih.NewValue)
			color = "info"
		case "EDIT_DESCRIPTION":
			title = "Description Updated"
			desc = "Error details were edited."
		case "EDIT_PROBLEM_TYPE":
			title = "Reclassification"
			desc = "Problem type changed."
		}

		timeline = append(timeline, models.TimelineItem{
			Type:  "INCIDENT_EDIT",
			Title: title,
			Desc:  desc,
			User:  ih.User.Username,
			Date:  ih.CreatedAt,
			Color: color,
			Icon:  icon,
		})
	}

	// Sort timeline by date
	sort.Slice(timeline, func(i, j int) bool {
		return timeline[i].Date.After(timeline[j].Date)
	})

	c.JSON(http.StatusOK, timeline)
}

// ExportCSV - Download
func ExportCSV(c *gin.Context) {
	filename := fmt.Sprintf("migration_report_%s.csv", time.Now().Format("2006-01-02_1504"))
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment; filename="+filename)

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	writer.Write([]string{"ID", "Cluster", "Wave", "Hostname", "Status", "Last Note", "Updated At"})

	var vms []models.VM
	database.DB.Order("cluster, wave, hostname").Find(&vms)

	middleware.CsvDownloadsTotal.Inc()

	for _, vm := range vms {
		writer.Write([]string{
			fmt.Sprintf("%d", vm.ID),
			vm.Cluster,
			vm.Wave,
			vm.Hostname,
			vm.Status,
			vm.LastNote,
			vm.UpdatedAt.Format("02/01/2006 15:04:05"),
		})
	}
}