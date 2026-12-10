package handlers

import (
	"migration-tracker/internal/models"
	"net/http"
	"net/http/httptest"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// createTestUser cria um usuário de teste no banco de dados
func createTestUser(db *gorm.DB) models.User {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), 10)
	user := models.User{
		Username: "testuser",
		Password: string(hashedPassword),
		Role:     "user",
	}
	db.Create(&user)
	return user
}

// createTestSessionWithCookies cria uma sessão válida e retorna os cookies
// Esta função cria um router temporário, faz login, e retorna os cookies da sessão
func createTestSessionWithCookies(r *gin.Engine, userID uint, username string, role string) []*http.Cookie {
	// Criar um router temporário para fazer login e obter cookies
	tempRouter := gin.New()
	store := cookie.NewStore([]byte("test-secret-key"))
	tempRouter.Use(sessions.Sessions("mysession", store))

	// Rota temporária para criar sessão
	tempRouter.GET("/test-session", func(c *gin.Context) {
		session := sessions.Default(c)
		session.Set("user_id", userID)
		session.Set("username", username)
		session.Set("role", role)
		session.Save()
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	// Fazer requisição para criar sessão
	req := httptest.NewRequest("GET", "/test-session", nil)
	w := httptest.NewRecorder()
	tempRouter.ServeHTTP(w, req)

	// Retornar os cookies
	return w.Result().Cookies()
}

// addSessionCookies adiciona cookies de sessão a uma requisição
func addSessionCookies(req *http.Request, cookies []*http.Cookie) {
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
}
