package middleware

import (
	"log"
	"net/http"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		userID := session.Get("user_id")

		if userID == nil {
			log.Printf("⛔ [MIDDLEWARE] Acesso negado a %s. Sessão vazia ou inválida.", c.Request.URL.Path)
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		// Opcional: Logar quem está acessando (pode gerar muito log)
		// username := session.Get("username")
		// log.Printf("🔓 [MIDDLEWARE] Acesso liberado para usuário: %v na rota %s", username, c.Request.URL.Path)

		c.Next()
	}
}