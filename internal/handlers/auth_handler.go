package handlers

import (
	"log"
	"net/http"
	"migration-tracker/internal/database"
	"migration-tracker/internal/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func ShowLogin(c *gin.Context) {
	log.Println("🔍 [HTTP] Acessando página de login (GET /login)")
	c.HTML(http.StatusOK, "login.html", gin.H{})
}

func PerformLogin(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password") // Não logue a senha real em produção!

	log.Printf("🔐 [AUTH] Tentativa de login para usuário: '%s'", username)

	var user models.User
	// O Log do GORM vai mostrar o SELECT aqui automaticamente
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		log.Printf("❌ [AUTH] Failure: User '%s' not found in database. Error: %v", username, err)
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{"Error": "User not found"})
		return
	}

	log.Printf("✅ [AUTH] Usuário '%s' encontrado (ID: %d, Role: %s). Verificando senha...", user.Username, user.ID, user.Role)

	// Verifica Hash
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		log.Printf("❌ [AUTH] Failure: Incorrect password for '%s'.", username)
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{"Error": "Incorrect password"})
		return
	}

	log.Println("✅ [AUTH] Senha válida. Criando sessão...")

	// Sessão
	session := sessions.Default(c)
	session.Set("user_id", user.ID)
	session.Set("username", user.Username)
	session.Set("role", user.Role)
	
	if err := session.Save(); err != nil {
		log.Printf("❌ [SESSION] Critical error saving cookie: %v", err)
		c.HTML(http.StatusInternalServerError, "login.html", gin.H{"Error": "Internal session error"})
		return
	}

	log.Println("🚀 [AUTH] Login concluído. Redirecionando para /dashboard.")
	c.Redirect(http.StatusFound, "/dashboard")
}

func Logout(c *gin.Context) {
	log.Println("🚪 [AUTH] Efetuando Logout...")
	session := sessions.Default(c)
	session.Clear()
	session.Save()
	c.Redirect(http.StatusFound, "/login")
}