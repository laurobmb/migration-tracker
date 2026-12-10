package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ShowDashboard - Operational Dashboard
func ShowDashboard(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("username")
	role := session.Get("role")

	fCluster := c.Query("cluster")
	fWave := c.Query("wave")
	fStatus := c.Query("status")
	fHostname := c.Query("hostname")
	typeFilter := c.Query("type")

	pageStr := c.DefaultQuery("page", "1")
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := 50
	offset := (page - 1) * limit

	query := database.DB.Model(&models.VM{})

	if fCluster != "" {
		query = query.Where("cluster = ?", fCluster)
	}
	if fWave != "" {
		query = query.Where("wave = ?", fWave)
	}
	if fStatus != "" {
		query = query.Where("status = ?", fStatus)
	}

	if typeFilter != "" && typeFilter != "Todos Tipos" {
		query = query.Where("type = ?", typeFilter)
	}

	if fHostname != "" {
		query = query.Where("hostname ILIKE ?", "%"+fHostname+"%")
	}

	var total int64
	query.Count(&total)

	var vms []models.VM
	query.Order("cluster, wave, hostname").Limit(limit).Offset(offset).Find(&vms)

	var clusters []string
	var waves []string
	database.DB.Model(&models.VM{}).Distinct("cluster").Pluck("cluster", &clusters)
	database.DB.Model(&models.VM{}).Distinct("wave").Pluck("wave", &waves)
	stages := []string{"PRE_CHECK", "APPROVED", "MIGRATING", "CUTOVER", "POS_CHECK", "COMPLETED", "ROLLBACK", "FAILED"}

	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}

	var knownProblems []models.KnownProblem
	database.DB.Order("title asc").Find(&knownProblems)

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"ActivePage":     "dashboard",
		"vms":            vms,
		"stages":         stages,
		"clusters":       clusters,
		"waves":          waves,
		"Username":       username,
		"Role":           role,
		"CurrentPage":    page,
		"TotalPages":     totalPages,
		"NextPage":       page + 1,
		"PrevPage":       page - 1,
		"TotalVMs":       total,
		"FilterCluster":  fCluster,
		"FilterWave":     fWave,
		"FilterStatus":   fStatus,
		"FilterHostname": fHostname,
		"KnownProblems":  knownProblems,
		"FilterType":     typeFilter,
	})
}

// ShowKPI - Executive Dashboard with Filters
func ShowKPI(c *gin.Context) {
	session := sessions.Default(c)

	// --- 1. CAPTURE PARAMETERS ---
	selectedCluster := c.Query("cluster")
	selectedWave := c.Query("wave")
	timeRange := c.Query("range")
	dateStart := c.Query("start")
	dateEnd := c.Query("end")

	var filterStart, filterEnd time.Time
	hasDateFilter := false

	if timeRange == "24h" {
		filterStart = time.Now().Add(-24 * time.Hour)
		hasDateFilter = true
	} else if timeRange == "7d" {
		filterStart = time.Now().Add(-7 * 24 * time.Hour)
		hasDateFilter = true
	} else if timeRange == "30d" {
		filterStart = time.Now().Add(-30 * 24 * time.Hour)
		hasDateFilter = true
	} else if dateStart != "" {
		t, err := time.Parse("2006-01-02", dateStart)
		if err == nil {
			filterStart = t
			hasDateFilter = true
		}
		if dateEnd != "" {
			tEnd, err := time.Parse("2006-01-02", dateEnd)
			if err == nil {
				filterEnd = tEnd.Add(23*time.Hour + 59*time.Minute)
			}
		}
	}

	userID := session.Get("user_id")
	var currentUser models.User
	userEmail := ""
	if userID != nil {
		database.DB.First(&currentUser, userID)
		userEmail = currentUser.Email
	}

	var allClusters []string
	var allWaves []string
	database.DB.Model(&models.VM{}).Distinct("cluster").Pluck("cluster", &allClusters)
	database.DB.Model(&models.VM{}).Distinct("wave").Pluck("wave", &allWaves)

	// --- 2. MAIN VM QUERY ---
	var vms []models.VM
	vmQuery := database.DB.Model(&models.VM{})

	if selectedCluster != "" && selectedCluster != "Todos" {
		vmQuery = vmQuery.Where("cluster = ?", selectedCluster)
	}
	if selectedWave != "" && selectedWave != "Todas" {
		vmQuery = vmQuery.Where("wave = ?", selectedWave)
	}
	if hasDateFilter {
		vmQuery = vmQuery.Where("updated_at >= ?", filterStart)
		if !filterEnd.IsZero() {
			vmQuery = vmQuery.Where("updated_at <= ?", filterEnd)
		}
	}
	vmQuery.Find(&vms)

	statusCount := make(map[string]int)
	waveProgress := make(map[string]map[string]int)
	waveCapacity := make(map[string]struct{ Planned, Actual float64 })
	dailyMigration := make(map[string]int)
	leadTimeHistogram := make(map[string]int)
	typeCount := make(map[string]int) // Cold vs Warm

	var totalConcluido, totalRollback float64

	for _, vm := range vms {
		statusCount[vm.Status]++
		// Ensure empty values are treated as "cold"
		vmType := vm.Type
		if vmType == "" {
			vmType = "cold"
		}
		typeCount[vmType]++

		if waveProgress[vm.Wave] == nil {
			waveProgress[vm.Wave] = make(map[string]int)
		}
		waveProgress[vm.Wave][vm.Status]++

		cap := waveCapacity[vm.Wave]
		cap.Planned += vm.EstimatedHours
		cap.Actual += vm.ActualHours
		waveCapacity[vm.Wave] = cap

		if vm.Status == "COMPLETED" {
			totalConcluido++
			dailyMigration[vm.UpdatedAt.Format("2006-01-02")]++

			hours := vm.UpdatedAt.Sub(vm.CreatedAt).Hours()
			if hours < 0.5 {
				leadTimeHistogram["< 30m"]++
			} else if hours < 1 {
				leadTimeHistogram["30m - 1h"]++
			} else if hours < 2 {
				leadTimeHistogram["1h - 2h"]++
			} else {
				leadTimeHistogram["> 2h"]++
			}
		}
		if vm.Status == "ROLLBACK" || vm.Status == "FAILED" {
			totalRollback++
		}
	}

	successRate := 0.0
	if (totalConcluido + totalRollback) > 0 {
		successRate = (totalConcluido / (totalConcluido + totalRollback)) * 100
	}

	// Helper to apply filters
	applyFilters := func(db *gorm.DB, joinVM bool) *gorm.DB {
		q := db
		if joinVM {
			q = q.Joins("JOIN vms ON vms.id = vm_histories.vm_id")
		}
		if selectedCluster != "" && selectedCluster != "Todos" {
			q = q.Where("vms.cluster = ?", selectedCluster)
		}
		if selectedWave != "" && selectedWave != "Todas" {
			q = q.Where("vms.wave = ?", selectedWave)
		}
		if hasDateFilter {
			q = q.Where("vm_histories.created_at >= ?", filterStart)
			if !filterEnd.IsZero() {
				q = q.Where("vm_histories.created_at <= ?", filterEnd)
			}
		}
		return q
	}

	// 3. Average Time
	type AvgResult struct{ AvgTime float64 }
	var avgRes AvgResult
	baseHistQuery := database.DB.Model(&models.VMHistory{}).Where("vm_histories.old_status = ?", "MIGRATING")
	baseHistQuery = applyFilters(baseHistQuery, true)
	baseHistQuery.Select("AVG(vm_histories.duration_seconds) as avg_time").Scan(&avgRes)
	avgDurationMinutes := int(avgRes.AvgTime / 60)

	// 4. Bottlenecks
	type StageTimeResult struct {
		OldStatus string
		AvgSec    float64
	}
	var stageResults []StageTimeResult
	stageQuery := database.DB.Model(&models.VMHistory{}).Select("vm_histories.old_status, AVG(vm_histories.duration_seconds) as avg_sec").Group("vm_histories.old_status")
	stageQuery = applyFilters(stageQuery, true)
	stageQuery.Scan(&stageResults)

	avgStageTimes := make(map[string]int)
	for _, r := range stageResults {
		if r.OldStatus != "" {
			avgStageTimes[r.OldStatus] = int(r.AvgSec / 60)
		}
	}

	// 5. Histograms Pre/Pos Check
	type DurationRow struct {
		OldStatus string
		Seconds   int64
	}
	var durations []DurationRow
	durQuery := database.DB.Model(&models.VMHistory{}).Select("vm_histories.old_status, vm_histories.duration_seconds as seconds").Where("vm_histories.old_status IN ?", []string{"PRE_CHECK", "CUTOVER", "POS_CHECK"})
	durQuery = applyFilters(durQuery, true)
	durQuery.Find(&durations)

	preCheckHist := map[string]int{"< 1h": 0, "1h - 4h": 0, "4h - 24h": 0, "> 24h": 0}
	cutoverHist := map[string]int{"< 30m": 0, "30m - 1h": 0, "1h - 2h": 0, "> 2h": 0}
	postCheckHist := map[string]int{"< 15m": 0, "15m - 30m": 0, "30m - 1h": 0, "> 1h": 0}

	for _, d := range durations {
		hours := float64(d.Seconds) / 3600.0
		minutes := float64(d.Seconds) / 60.0

		if d.OldStatus == "PRE_CHECK" {
			if hours < 1 {
				preCheckHist["< 1h"]++
			} else if hours < 4 {
				preCheckHist["1h - 4h"]++
			} else if hours < 24 {
				preCheckHist["4h - 24h"]++
			} else {
				preCheckHist["> 24h"]++
			}
		} else if d.OldStatus == "CUTOVER" {
			if minutes < 30 {
				cutoverHist["< 30m"]++
			} else if minutes < 60 {
				cutoverHist["30m - 1h"]++
			} else if hours < 2 {
				cutoverHist["1h - 2h"]++
			} else {
				cutoverHist["> 2h"]++
			}
		} else if d.OldStatus == "POS_CHECK" {
			if minutes < 15 {
				postCheckHist["< 15m"]++
			} else if minutes < 30 {
				postCheckHist["15m - 30m"]++
			} else if minutes < 60 {
				postCheckHist["30m - 1h"]++
			} else {
				postCheckHist["> 1h"]++
			}
		}
	}

	// 6. Incidents - Top Cards and Duration
	var incidents []models.Incident
	incQuery := database.DB.Preload("VM").Preload("User").Joins("JOIN vms ON vms.id = incidents.vm_id").Where("is_open = ?", true)
	if selectedCluster != "" && selectedCluster != "Todos" {
		incQuery = incQuery.Where("vms.cluster = ?", selectedCluster)
	}
	if selectedWave != "" && selectedWave != "Todas" {
		incQuery = incQuery.Where("vms.wave = ?", selectedWave)
	}
	if hasDateFilter {
		incQuery = incQuery.Where("incidents.created_at >= ?", filterStart)
		if !filterEnd.IsZero() {
			incQuery = incQuery.Where("incidents.created_at <= ?", filterEnd)
        }
    }
    incQuery.Find(&incidents)

    critical24h := 0
    limit24h := time.Now().Add(-24 * time.Hour)
    for _, inc := range incidents {
        if inc.Severity == "CRITICAL" && inc.CreatedAt.After(limit24h) {
            critical24h++
        }
    }

    // 6.1. Calculate incident duration (resolved and open)
    var allIncidents []models.Incident
    allIncQuery := database.DB.Preload("VM").Joins("JOIN vms ON vms.id = incidents.vm_id")
    if selectedCluster != "" && selectedCluster != "Todos" {
        allIncQuery = allIncQuery.Where("vms.cluster = ?", selectedCluster)
    }
    if selectedWave != "" && selectedWave != "Todas" {
        allIncQuery = allIncQuery.Where("vms.wave = ?", selectedWave)
    }
    if hasDateFilter {
        allIncQuery = allIncQuery.Where("incidents.created_at >= ?", filterStart)
        if !filterEnd.IsZero() {
            allIncQuery = allIncQuery.Where("incidents.created_at <= ?", filterEnd)
        }
    }
    allIncQuery.Find(&allIncidents)

    // Incident duration histogram
    incidentDurationHist := map[string]int{"< 1h": 0, "1h - 4h": 0, "4h - 24h": 0, "> 24h": 0}
    var totalIncidentSeconds int64
    var resolvedIncidents int

    for _, inc := range allIncidents {
        var durationSeconds int64
        if inc.IsOpen {
            durationSeconds = int64(time.Since(inc.CreatedAt).Seconds())
        } else if inc.ResolvedAt != nil {
            durationSeconds = int64(inc.ResolvedAt.Sub(inc.CreatedAt).Seconds())
            resolvedIncidents++
            totalIncidentSeconds += durationSeconds
        }

        hours := float64(durationSeconds) / 3600.0
        if hours < 1 {
            incidentDurationHist["< 1h"]++
        } else if hours < 4 {
            incidentDurationHist["1h - 4h"]++
        } else if hours < 24 {
            incidentDurationHist["4h - 24h"]++
        } else {
            incidentDurationHist["> 24h"]++
        }
    }

    avgIncidentResolutionMinutes := 0
    if resolvedIncidents > 0 {
        avgIncidentResolutionMinutes = int((totalIncidentSeconds / int64(resolvedIncidents)) / 60)
    }
    var userCount int64
    database.DB.Model(&models.User{}).Count(&userCount)

    // --- 7. NEW: KNOWN PROBLEMS STATISTICS ---
    type IncidentChartData struct {
        VMName  string
        Problem string
        Count   int
    }
    var incStats []IncidentChartData

    statsQuery := database.DB.Table("incidents").
        Select("vms.hostname as vm_name, known_problems.title as problem, count(*) as count").
        Joins("JOIN vms ON vms.id = incidents.vm_id").
        Joins("JOIN known_problems ON known_problems.id = incidents.known_problem_id")

    if selectedCluster != "" && selectedCluster != "Todos" {
        statsQuery = statsQuery.Where("vms.cluster = ?", selectedCluster)
    }
    if selectedWave != "" && selectedWave != "Todas" {
        statsQuery = statsQuery.Where("vms.wave = ?", selectedWave)
    }
    if hasDateFilter {
        statsQuery = statsQuery.Where("incidents.created_at >= ?", filterStart)
        if !filterEnd.IsZero() {
            statsQuery = statsQuery.Where("incidents.created_at <= ?", filterEnd)
        }
    }

    statsQuery.Group("vms.hostname, known_problems.title").
        Order("count DESC").
        Limit(30).
        Scan(&incStats)

    // --- 8. Team Performance ---
    type UserStat struct {
        Username string
        Count    int
    }
    var topMigrators []UserStat

    migQueryBase := `SELECT u.username, COUNT(*) as count FROM vm_histories h JOIN users u ON h.user_id = u.id JOIN vms v ON h.vm_id = v.id WHERE h.new_status = 'COMPLETED'`
    var params []interface{}

    if selectedCluster != "" && selectedCluster != "Todos" {
        migQueryBase += " AND v.cluster = ?"
        params = append(params, selectedCluster)
    }
    if selectedWave != "" && selectedWave != "Todas" {
        migQueryBase += " AND v.wave = ?"
        params = append(params, selectedWave)
    }
    if hasDateFilter {
        migQueryBase += " AND h.created_at >= ?"
        params = append(params, filterStart)
        if !filterEnd.IsZero() {
            migQueryBase += " AND h.created_at <= ?"
            params = append(params, filterEnd)
        }
    }
    migQueryBase += " GROUP BY u.username ORDER BY count DESC LIMIT 5"
    database.DB.Raw(migQueryBase, params...).Scan(&topMigrators)

    var topResolvers []UserStat
    resQueryBase := `SELECT u.username, COUNT(*) as count FROM incident_histories h JOIN users u ON h.user_id = u.id JOIN incidents i ON h.incident_id = i.id JOIN vms v ON i.vm_id = v.id WHERE h.change_type = 'RESOLVE'`
    var resParams []interface{}
    if selectedCluster != "" && selectedCluster != "Todos" {
        resQueryBase += " AND v.cluster = ?"
        resParams = append(resParams, selectedCluster)
    }
    if hasDateFilter {
        resQueryBase += " AND h.created_at >= ?"
        resParams = append(resParams, filterStart)
    }
    resQueryBase += " GROUP BY u.username ORDER BY count DESC LIMIT 5"
    database.DB.Raw(resQueryBase, resParams...).Scan(&topResolvers)

    mapMigrators := make(map[string]int)
    for _, u := range topMigrators {
        mapMigrators[u.Username] = u.Count
    }
    mapResolvers := make(map[string]int)
    for _, u := range topResolvers {
        mapResolvers[u.Username] = u.Count
    }

	// --- 9. NEW: CATEGORY STATISTICS (MTV, OCP, OS...) ---
    type CategoryStat struct {
        Category string
        Count    int
    }
    var catStats []CategoryStat

    // Query agrupada por categoria
    catQuery := database.DB.Table("incidents").
        Select("incidents.category, count(*) as count").
        Joins("JOIN vms ON vms.id = incidents.vm_id")

    // Aplica os mesmos filtros dos outros gráficos
    if selectedCluster != "" && selectedCluster != "Todos" {
        catQuery = catQuery.Where("vms.cluster = ?", selectedCluster)
    }
    if selectedWave != "" && selectedWave != "Todas" {
        catQuery = catQuery.Where("vms.wave = ?", selectedWave)
    }
    if hasDateFilter {
        catQuery = catQuery.Where("incidents.created_at >= ?", filterStart)
        if !filterEnd.IsZero() {
            catQuery = catQuery.Where("incidents.created_at <= ?", filterEnd)
        }
    }

    // Executa e agrupa
    catQuery.Group("incidents.category").Scan(&catStats)

    // Converte para Map para facilitar no JS (JSON)
    mapCategory := make(map[string]int)
    for _, c := range catStats {
        // Se a categoria for vazia (legado), chama de "Uncategorized"
        catName := c.Category
        if catName == "" {
            catName = "Uncategorized"
        }
        mapCategory[catName] = c.Count
    }
	
    c.HTML(http.StatusOK, "kpi.html", gin.H{
        "ActivePage":                "kpi",
        "Username":                  session.Get("username"),
        "Role":                      session.Get("role"),
        "AllClusters":               allClusters,
        "AllWaves":                  allWaves,
        "SelectedCluster":           selectedCluster,
        "SelectedWave":              selectedWave,
        "SelectedRange":             timeRange,
        "DateStart":                 dateStart,
        "DateEnd":                   dateEnd,
        "TotalVMs":                  len(vms),
        "StatusCount":               statusCount,
        "WaveProgress":              waveProgress,
        "DailyMigration":            dailyMigration,
        "SuccessRate":               fmt.Sprintf("%.1f", successRate),
        "AvgMigrationTime":          avgDurationMinutes,
        "WaveCapacity":              waveCapacity,
        "Headcount":                 userCount,
        "OpenIncidents":             incidents,
        "Critical24h":               critical24h,
        "TotalOpen":                 len(incidents),
        "AvgStageTimes":             avgStageTimes,
        "LeadTimeHistogram":         leadTimeHistogram,
        "PreCheckHistogram":         preCheckHist,
        "CutoverHistogram":          cutoverHist,
        "PostCheckHistogram":        postCheckHist,
        "UserMigrations":            mapMigrators,
        "UserResolutions":           mapResolvers,
        "IncidentStats":             incStats,
        "TypeCount":                 typeCount,
        "IncidentDurationHistogram": incidentDurationHist,
        "AvgIncidentResolutionTime": avgIncidentResolutionMinutes,
        "UserEmail":                 userEmail,
		"CategoryStats":             mapCategory,
    })
}