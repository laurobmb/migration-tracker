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
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func setupConfigTestRouter(db *gorm.DB) *gin.Engine {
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
	r.GET("/config", ShowConfig)
	r.POST("/config/save", SaveGDriveConfig)
	r.POST("/config/integrations", SaveIntegrationsConfig)
	r.POST("/config/test", TestIntegration)
	r.POST("/config/users/create", CreateUser)
	r.POST("/config/users/delete/:id", DeleteUser)

	return r
}

func TestShowConfig_AsAdmin(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	user := models.User{
		Username: "admin",
		Password: "hashed",
		Role:     "admin",
	}
	db.Create(&user)

	r := setupConfigTestRouter(db)

	req := httptest.NewRequest("GET", "/config", nil)
	
	// Adicionar cookies de sessão com role admin
	cookies := createTestSessionWithCookies(r, user.ID, user.Username, "admin")
	addSessionCookies(req, cookies)
	
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}

func TestShowConfig_AsUser(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	user := models.User{
		Username: "user",
		Password: "hashed",
		Role:     "user",
	}
	db.Create(&user)

	r := setupConfigTestRouter(db)

	req := httptest.NewRequest("GET", "/config", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}

	if w.Header().Get("Location") != "/dashboard" {
		t.Errorf("Expected redirect to /dashboard, got %s", w.Header().Get("Location"))
	}
}

func TestCreateUser(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	admin := models.User{
		Username: "admin",
		Password: "hashed",
		Role:     "admin",
	}
	db.Create(&admin)

	r := setupConfigTestRouter(db)

	form := url.Values{}
	form.Add("username", "newuser")
	form.Add("password", "password123")
	form.Add("role", "user")

	req := httptest.NewRequest("POST", "/config/users/create", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}

	// Verificar se o usuário foi criado
	var user models.User
	if err := db.Where("username = ?", "newuser").First(&user).Error; err != nil {
		t.Errorf("User was not created: %v", err)
	}

	if user.Role != "user" {
		t.Errorf("Expected role user, got %s", user.Role)
	}

	// Verificar se a senha foi hasheada
	if user.Password == "password123" {
		t.Errorf("Password was not hashed")
	}

	// Verificar se a senha pode ser verificada
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("password123"))
	if err != nil {
		t.Errorf("Password hash verification failed: %v", err)
	}
}

func TestCreateUser_Duplicate(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	admin := models.User{
		Username: "admin",
		Password: "hashed",
		Role:     "admin",
	}
	db.Create(&admin)

	existingUser := models.User{
		Username: "existing",
		Password: "hashed",
		Role:     "user",
	}
	db.Create(&existingUser)

	r := setupConfigTestRouter(db)

	form := url.Values{}
	form.Add("username", "existing")
	form.Add("password", "password123")
	form.Add("role", "user")

	req := httptest.NewRequest("POST", "/config/users/create", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// Deve redirecionar com erro
	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}
}

func TestDeleteUser(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	admin := models.User{
		Username: "admin",
		Password: "hashed",
		Role:     "admin",
	}
	db.Create(&admin)

	userToDelete := models.User{
		Username: "todelete",
		Password: "hashed",
		Role:     "user",
	}
	db.Create(&userToDelete)

	r := setupConfigTestRouter(db)

	req := httptest.NewRequest("POST", "/config/users/delete/2", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}

	// Verificar se o usuário foi deletado (soft delete)
	var deletedUser models.User
	if err := db.Where("username = ?", "todelete").First(&deletedUser).Error; err == nil {
		// Se encontrou, verificar se tem deleted_at
		if deletedUser.DeletedAt.Valid == false {
			t.Errorf("User was not soft deleted")
		}
	}
}

func TestDeleteUser_SelfDelete(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	admin := models.User{
		Username: "admin",
		Password: "hashed",
		Role:     "admin",
	}
	db.Create(&admin)

	r := setupConfigTestRouter(db)

	req := httptest.NewRequest("POST", "/config/users/delete/1", nil)
	
	// Adicionar cookies de sessão
	cookies := createTestSessionWithCookies(r, admin.ID, admin.Username, admin.Role)
	addSessionCookies(req, cookies)
	
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}

	// Verificar se o usuário ainda existe (não foi deletado)
	var user models.User
	if err := db.Where("id = ?", admin.ID).First(&user).Error; err != nil {
		t.Errorf("User should not be deleted: %v", err)
	}
}

func TestSaveIntegrationsConfig(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	admin := models.User{
		Username: "admin",
		Password: "hashed",
		Role:     "admin",
	}
	db.Create(&admin)

	r := setupConfigTestRouter(db)

	form := url.Values{}
	form.Add("slack_webhook_url", "https://hooks.slack.com/test")
	form.Add("teams_webhook_url", "https://outlook.office.com/webhook/test")
	form.Add("smtp_host", "smtp.example.com")
	form.Add("smtp_port", "587")

	req := httptest.NewRequest("POST", "/config/integrations", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}

	// Verificar se as configurações foram salvas
	var slackConfig models.AppConfig
	if err := db.Where("key = ?", "slack_webhook_url").First(&slackConfig).Error; err != nil {
		t.Errorf("Slack config was not saved: %v", err)
	}

	if slackConfig.Value != "https://hooks.slack.com/test" {
		t.Errorf("Expected slack webhook URL 'https://hooks.slack.com/test', got %s", slackConfig.Value)
	}
}
