package handlers

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// ShowAbout renderiza a página Sobre
func ShowAbout(c *gin.Context) {
	session := sessions.Default(c)

	c.HTML(http.StatusOK, "about.html", gin.H{
		"ActivePage": "about", // Define o botão ativo no menu
		"Username":   session.Get("username"),
		"Role":       session.Get("role"),
	})
}

// DICA: No futuro, se quiser criar uma página de "Ajuda" ou "Contato",
// você adiciona as funções aqui (ex: ShowHelp, ShowContact).