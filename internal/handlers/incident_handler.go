package handlers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"
	"migration-tracker/internal/middleware"
	"migration-tracker/internal/integrations"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// 1. Reportar um Incidente
func CreateIncident(c *gin.Context) {
	vmID := c.PostForm("vm_id")
	severity := c.PostForm("severity") // CRITICAL, HIGH, MEDIUM, LOW
	category := c.PostForm("category")
	desc := c.PostForm("description")
	kpIDStr := c.PostForm("known_problem_id") // <--- Novo Campo: ID do Problema Conhecido

	session := sessions.Default(c)
	userID := session.Get("user_id").(uint)
	username := session.Get("username").(string)
	// Validação simples
	if vmID == "" || desc == "" {
		c.Redirect(http.StatusFound, "/dashboard")
		return
	}

	// Tratamento do ID do problema (pode ser nulo/vazio se for "Outros" ou não selecionado)
	var kpID *uint
	if kpIDStr != "" {
		id := stringToUint(kpIDStr)
		if id > 0 {
			kpID = &id
		}
	}

	incident := models.Incident{
		VMID:           stringToUint(vmID),
		UserID:         userID,
		Severity:       severity,
		Category:       category,
		Description:    desc,
		KnownProblemID: kpID, // <--- Vincula o problema conhecido
		IsOpen:         true,
		CreatedAt:      time.Now(),
	}

	if err := database.DB.Create(&incident).Error; err != nil {
		middleware.IncidentsReported.WithLabelValues(severity).Inc()
		log.Printf("❌ Error creating incident: %v", err)
	} else {
		log.Printf("⚠️ Incident %s created for VM %s", severity, vmID)
		// --- 2. GATILHO DE NOTIFICAÇÃO (NOVO CÓDIGO) ---
        // Só dispara se for Critical (ou você pode adicionar HIGH se quiser)
        if severity == "CRITICAL" {
            // Executa em goroutine para não travar a resposta HTTP
            go func() {
                // Busca o hostname da VM para enriquecer a mensagem
                var vm models.VM
                database.DB.First(&vm, incident.VMID)

                // Monta a mensagem
                title := fmt.Sprintf("🚨 CRITICAL INCIDENT: %s", vm.Hostname)
                msg := fmt.Sprintf(
                    "🔴 **New Blocking Occurrence**\n"+
                    "**VM:** %s (Cluster: %s)\n"+
                    "**Reported by:** %s\n"+
                    "**Error:** %s\n"+
                    "👉 _Access the panel to resolve._", 
                    vm.Hostname, vm.Cluster, username, desc,
                )

                // Dispara em paralelo
                integrations.SendSlackNotification(msg)
                integrations.SendTeamsNotification(title, msg)
                integrations.SendEmailNotification(title, "<h3>"+title+"</h3><p>"+desc+"</p>")
            }()
        }
        // ------------------------------------------------
    }

    c.Redirect(http.StatusFound, "/dashboard?alert=created")
}

// Helper rápido para conversão de String para Uint
func stringToUint(s string) uint {
	var i uint
	fmt.Sscanf(s, "%d", &i)
	return i
}

// internal/handlers/incident_handler.go

// ... imports anteriores ...

// ShowIncidentManager - Lista e Filtros
func ShowIncidentManager(c *gin.Context) {
    session := sessions.Default(c)
    username := session.Get("username")
    role := session.Get("role")

    // --- 1. Captura Filtros da URL ---
    fHostname := c.Query("hostname")
	fCategory := c.Query("category")
    fProblemID := c.Query("problem")
    fUserID := c.Query("user")
    fSeverity := c.Query("severity")
    fStatus := c.Query("status") // open, resolved, all

    // --- 2. Construção da Query de Incidentes ---
    query := database.DB.Model(&models.Incident{}).
        Preload("VM").
        Preload("User").
        Preload("KnownProblem").
        Joins("JOIN vms ON vms.id = incidents.vm_id").       // Join para filtrar por Hostname
        Joins("LEFT JOIN users ON users.id = incidents.user_id") // Join para filtrar por User

    // Filtro por Hostname (VM)
    if fHostname != "" {
        query = query.Where("vms.hostname ILIKE ?", "%"+fHostname+"%")
    }

	if fCategory != "" {
        query = query.Where("incidents.category = ?", fCategory)
    }

    // Filtro por Problema Conhecido (Categoria)
    if fProblemID != "" {
        if fProblemID == "0" {
            // Caso especial: "Outros" (sem categoria)
            query = query.Where("incidents.known_problem_id IS NULL")
        } else {
            query = query.Where("incidents.known_problem_id = ?", fProblemID)
        }
    }

    // Filtro por Usuário (Reported By)
    if fUserID != "" {
        query = query.Where("incidents.user_id = ?", fUserID)
    }

    // Filtro por Severidade
    if fSeverity != "" {
        query = query.Where("incidents.severity = ?", fSeverity)
    }

    // Filtro por Status (Aberto/Fechado)
    if fStatus == "resolved" {
        query = query.Where("incidents.is_open = ?", false)
    } else if fStatus == "all" {
        // Não aplica filtro (traz tudo)
    } else {
        // Padrão: Apenas Abertos (se vazio ou "open")
        query = query.Where("incidents.is_open = ?", true)
        // Se forçar visualmente na combo, atualize a variável para refletir no HTML
        if fStatus == "" { fStatus = "open" }
    }

    // Ordenação Padrão
    query = query.Order("incidents.is_open DESC, CASE incidents.severity WHEN 'CRITICAL' THEN 1 WHEN 'HIGH' THEN 2 WHEN 'MEDIUM' THEN 3 ELSE 4 END, incidents.created_at DESC")

    var incidents []models.Incident
    query.Find(&incidents)

    // --- 3. Dados para os Dropdowns ---
    var knownProblems []models.KnownProblem
    database.DB.Order("title asc").Find(&knownProblems)

    var users []models.User
    database.DB.Order("username asc").Find(&users)

    // --- 4. ALTERADO: Estatísticas baseadas no filtro atual ---
    // Em vez de fazer COUNT no banco globalmente, iteramos sobre o resultado filtrado.
    
    totalOpen := 0
    totalCritical := 0
	totalResolved := 0

	for _, inc := range incidents {
        if inc.IsOpen {
            totalOpen++
            if inc.Severity == "CRITICAL" {
                totalCritical++
            }
        } else {
            // Se não está aberto, está resolvido
            totalResolved++ 
        }
    }

	c.HTML(http.StatusOK, "incidents.html", gin.H{
        "ActivePage":     "incidents",
        "Username":       username,
        "Role":           role,
        "Incidents":      incidents,
        "KnownProblems":  knownProblems,
        "AllUsers":       users,
        
        // Agora estas variáveis refletem exatamente o que o usuário vê na tabela
        "TotalOpen":      totalOpen,
        "TotalCritical":  totalCritical,
		"TotalResolved":  totalResolved,

		"FilterCategory": fCategory,

        "FilterHostname": fHostname,
        "FilterProblem":  fProblemID,
        "FilterUser":     fUserID,
        "FilterSeverity": fSeverity,
        "FilterStatus":   fStatus,
    })
}

// UpdateIncident - Edição com Histórico Completo
func UpdateIncident(c *gin.Context) {
	id := c.Param("id")
	newDesc := c.PostForm("description")
	newSev := c.PostForm("severity")
	newCat := c.PostForm("category")
	newKpIDStr := c.PostForm("known_problem_id") // <--- Novo Campo

	session := sessions.Default(c)
	userID := session.Get("user_id").(uint)

	var incident models.Incident
	if err := database.DB.First(&incident, id).Error; err != nil {
		c.Redirect(http.StatusFound, "/incidents")
		return
	}

	tx := database.DB.Begin()

	// 1. Histórico de Descrição
	if incident.Description != newDesc {
		tx.Create(&models.IncidentHistory{
			IncidentID: incident.ID, UserID: userID, ChangeType: "EDIT_DESCRIPTION",
			OldValue: incident.Description, NewValue: newDesc, CreatedAt: time.Now(),
		})
		incident.Description = newDesc
	}

	if incident.Category != newCat {
        tx.Create(&models.IncidentHistory{
            IncidentID: incident.ID, 
            UserID: userID, 
            ChangeType: "EDIT_CATEGORY",
            OldValue: incident.Category, 
            NewValue: newCat, 
            CreatedAt: time.Now(),
        })
        incident.Category = newCat
    }
	
	// 2. Histórico de Severity
	if incident.Severity != newSev {
		tx.Create(&models.IncidentHistory{
			IncidentID: incident.ID, UserID: userID, ChangeType: "EDIT_SEVERITY",
			OldValue: incident.Severity, NewValue: newSev, CreatedAt: time.Now(),
		})
		incident.Severity = newSev
	}

	// 3. Histórico de Classificação (Problema Conhecido)
	var newKpID *uint
	if newKpIDStr != "" && newKpIDStr != "0" {
		val := stringToUint(newKpIDStr)
		newKpID = &val
	}

	// Lógica para comparar Ponteiros (pode ser nil)
	currentID := uint(0)
	if incident.KnownProblemID != nil {
		currentID = *incident.KnownProblemID
	}
	targetID := uint(0)
	if newKpID != nil {
		targetID = *newKpID
	}

	if currentID != targetID {
		tx.Create(&models.IncidentHistory{
			IncidentID: incident.ID, UserID: userID, ChangeType: "EDIT_PROBLEM_TYPE",
			OldValue: fmt.Sprintf("%d", currentID), NewValue: fmt.Sprintf("%d", targetID), CreatedAt: time.Now(),
		})
		incident.KnownProblemID = newKpID
	}

	// Salvar
	if err := tx.Save(&incident).Error; err != nil {
		tx.Rollback()
		log.Printf("Error updating incident: %v", err)
	} else {
		tx.Commit()
	}

	c.Redirect(http.StatusFound, c.Request.Referer())
}

// ATUALIZADO: Resolver Incidente (Com Notas)
func ResolveIncident(c *gin.Context) {
	id := c.Param("id")
	resolutionNote := c.PostForm("resolution_notes") // <--- Captura a nota do modal

	session := sessions.Default(c)
	userID := session.Get("user_id").(uint)

	var incident models.Incident
	if err := database.DB.First(&incident, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Incident not found"})
		return
	}

	// Só faz algo se estiver aberto
	if incident.IsOpen {
		tx := database.DB.Begin()

		// Grava histórico da resolução
		history := models.IncidentHistory{
			IncidentID: incident.ID,
			UserID:     userID,
			ChangeType: "RESOLVE",
			OldValue:   "OPEN",
			NewValue:   "RESOLVED",
			CreatedAt:  time.Now(),
		}
		tx.Create(&history)

		// Atualiza Status e Salva Nota
		now := time.Now()
		incident.IsOpen = false
		incident.ResolvedAt = &now
		incident.ResolutionNotes = resolutionNote // <--- Salva no banco
		tx.Save(&incident)

		tx.Commit()
	}

	// TRUQUE DE UX: Volta para a página anterior (seja Dashboard, KPI ou Incidents)
	c.Redirect(http.StatusFound, c.Request.Referer())
}