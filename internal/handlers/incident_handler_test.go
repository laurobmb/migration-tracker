package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func setupIncidentTestRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	store := cookie.NewStore([]byte("test-secret-key"))
	r.Use(sessions.Sessions("mysession", store))

	// Registrar função json para templates
	r.SetFuncMap(template.FuncMap{
		"json": func(v interface{}) template.JS {
			a, _ := json.Marshal(v)
			return template.JS(a)
		},
	})

	// Carregar templates para testes
	r.LoadHTMLGlob("../../templates/*")

	// Rotas de teste
	r.GET("/incidents", ShowIncidentManager)
	r.POST("/incident/create", CreateIncident)
	r.POST("/incident/update/:id", UpdateIncident)
	r.POST("/incident/resolve/:id", ResolveIncident)

	return r
}

func TestCreateIncident(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	user := createTestUser(db) // Criar usuário para o banco

	vm := models.VM{
		Hostname: "vm1.example.com",
		Cluster:  "cluster1",
		Wave:     "wave1",
		Status:   "MIGRATING",
	}
	db.Create(&vm)

	r := setupIncidentTestRouter(db)

	form := url.Values{}
	form.Add("vm_id", "1")
	form.Add("severity", "CRITICAL")
	form.Add("description", "Test incident description")

	req := httptest.NewRequest("POST", "/incident/create", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	
	// Adicionar cookies de sessão
	cookies := createTestSessionWithCookies(r, user.ID, user.Username, user.Role)
	addSessionCookies(req, cookies)
	
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}

	// Verificar se o incidente foi criado
	var incident models.Incident
	if err := db.Where("vm_id = ?", vm.ID).First(&incident).Error; err != nil {
		t.Errorf("Incident was not created: %v", err)
	}

	if incident.Severity != "CRITICAL" {
		t.Errorf("Expected severity CRITICAL, got %s", incident.Severity)
	}

	if !incident.IsOpen {
		t.Errorf("Expected incident to be open")
	}
}

func TestCreateIncident_WithKnownProblem(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	user := createTestUser(db) // Criar usuário para o banco

	vm := models.VM{
		Hostname: "vm1.example.com",
		Cluster:  "cluster1",
		Wave:     "wave1",
		Status:   "MIGRATING",
	}
	db.Create(&vm)

	knownProblem := models.KnownProblem{
		Title:    "Problema de Rede",
		Severity: "HIGH",
	}
	db.Create(&knownProblem)

	r := setupIncidentTestRouter(db)

	form := url.Values{}
	form.Add("vm_id", "1")
	form.Add("severity", "HIGH")
	form.Add("description", "Test incident with known problem")
	form.Add("known_problem_id", "1")

	req := httptest.NewRequest("POST", "/incident/create", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	
	// Adicionar cookies de sessão
	cookies := createTestSessionWithCookies(r, user.ID, user.Username, user.Role)
	addSessionCookies(req, cookies)
	
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}

	// Verificar se o incidente foi criado com o problema conhecido
	var incident models.Incident
	if err := db.Preload("KnownProblem").Where("vm_id = ?", vm.ID).First(&incident).Error; err != nil {
		t.Errorf("Incident was not created: %v", err)
	}

	if incident.KnownProblemID == nil {
		t.Errorf("Expected KnownProblemID to be set")
	}

	if *incident.KnownProblemID != knownProblem.ID {
		t.Errorf("Expected KnownProblemID %d, got %d", knownProblem.ID, *incident.KnownProblemID)
	}
}

func TestShowIncidentManager(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	user := createTestUser(db)

	vm := models.VM{
		Hostname: "vm1.example.com",
		Cluster:  "cluster1",
		Wave:     "wave1",
		Status:   "MIGRATING",
	}
	db.Create(&vm)

	incident := models.Incident{
		VMID:        vm.ID,
		UserID:      user.ID,
		Severity:    "CRITICAL",
		Description: "Test incident",
		IsOpen:      true,
	}
	db.Create(&incident)

	r := setupIncidentTestRouter(db)

	req := httptest.NewRequest("GET", "/incidents", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}

func TestUpdateIncident(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	user := createTestUser(db)

	vm := models.VM{
		Hostname: "vm1.example.com",
		Cluster:  "cluster1",
		Wave:     "wave1",
		Status:   "MIGRATING",
	}
	db.Create(&vm)

	incident := models.Incident{
		VMID:        vm.ID,
		UserID:      user.ID,
		Severity:    "MEDIUM",
		Description: "Original description",
		IsOpen:      true,
	}
	db.Create(&incident)

	r := setupIncidentTestRouter(db)

	form := url.Values{}
	form.Add("severity", "HIGH")
	form.Add("description", "Updated description")

	req := httptest.NewRequest("POST", "/incident/update/1", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	
	// Adicionar cookies de sessão
	cookies := createTestSessionWithCookies(r, user.ID, user.Username, user.Role)
	addSessionCookies(req, cookies)
	
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}

	// Verificar se o incidente foi atualizado
	var updatedIncident models.Incident
	db.First(&updatedIncident, incident.ID)

	if updatedIncident.Severity != "HIGH" {
		t.Errorf("Expected severity HIGH, got %s", updatedIncident.Severity)
	}

	if updatedIncident.Description != "Updated description" {
		t.Errorf("Expected description 'Updated description', got %s", updatedIncident.Description)
	}

	// Verificar se o histórico foi criado
	var historyCount int64
	db.Model(&models.IncidentHistory{}).Where("incident_id = ?", incident.ID).Count(&historyCount)
	if historyCount < 2 { // Pelo menos 2 mudanças (severity e description)
		t.Errorf("Expected at least 2 history entries, got %d", historyCount)
	}
}

func TestResolveIncident(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	user := createTestUser(db)

	vm := models.VM{
		Hostname: "vm1.example.com",
		Cluster:  "cluster1",
		Wave:     "wave1",
		Status:   "MIGRATING",
	}
	db.Create(&vm)

	incident := models.Incident{
		VMID:        vm.ID,
		UserID:      user.ID,
		Severity:    "CRITICAL",
		Description: "Test incident",
		IsOpen:      true,
	}
	db.Create(&incident)

	r := setupIncidentTestRouter(db)

	form := url.Values{}
	form.Add("resolution_notes", "Issue resolved successfully")

	req := httptest.NewRequest("POST", "/incident/resolve/1", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	
	// Adicionar cookies de sessão
	cookies := createTestSessionWithCookies(r, user.ID, user.Username, user.Role)
	addSessionCookies(req, cookies)
	
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}

	// Verificar se o incidente foi resolvido
	var resolvedIncident models.Incident
	db.First(&resolvedIncident, incident.ID)

	if resolvedIncident.IsOpen {
		t.Errorf("Expected incident to be closed")
	}

	if resolvedIncident.ResolvedAt == nil {
		t.Errorf("Expected ResolvedAt to be set")
	}

	if resolvedIncident.ResolutionNotes != "Issue resolved successfully" {
		t.Errorf("Expected resolution notes 'Issue resolved successfully', got %s", resolvedIncident.ResolutionNotes)
	}

	// Verificar se o histórico foi criado
	var history models.IncidentHistory
	if err := db.Where("incident_id = ? AND change_type = ?", incident.ID, "RESOLVE").First(&history).Error; err != nil {
		t.Errorf("Resolution history was not created: %v", err)
	}
}
