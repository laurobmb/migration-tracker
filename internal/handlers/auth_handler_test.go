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

func setupTestRouter(db *gorm.DB) *gin.Engine {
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
	r.GET("/login", ShowLogin)
	r.POST("/login", PerformLogin)
	r.GET("/logout", Logout)

	return r
}

func TestShowLogin(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	r := setupTestRouter(db)
	req := httptest.NewRequest("GET", "/login", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}

func TestPerformLogin_Success(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	// Criar usuário de teste
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), 10)
	user := models.User{
		Username: "testuser",
		Password: string(hashedPassword),
		Role:     "user",
	}
	db.Create(&user)

	r := setupTestRouter(db)

	form := url.Values{}
	form.Add("username", "testuser")
	form.Add("password", "password123")

	req := httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}

	if w.Header().Get("Location") != "/dashboard" {
		t.Errorf("Expected redirect to /dashboard, got %s", w.Header().Get("Location"))
	}
}

func TestPerformLogin_InvalidUsername(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	r := setupTestRouter(db)

	form := url.Values{}
	form.Add("username", "nonexistent")
	form.Add("password", "password123")

	req := httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestPerformLogin_InvalidPassword(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	// Criar usuário de teste
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), 10)
	user := models.User{
		Username: "testuser",
		Password: string(hashedPassword),
		Role:     "user",
	}
	db.Create(&user)

	r := setupTestRouter(db)

	form := url.Values{}
	form.Add("username", "testuser")
	form.Add("password", "wrongpassword")

	req := httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestLogout(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	r := setupTestRouter(db)

	req := httptest.NewRequest("GET", "/logout", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, w.Code)
	}

	if w.Header().Get("Location") != "/login" {
		t.Errorf("Expected redirect to /login, got %s", w.Header().Get("Location"))
	}
}
