package handlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"fmt"
	"strconv" 

	"migration-tracker/internal/database"
	"migration-tracker/internal/gdrive"
	"migration-tracker/internal/models"
	"migration-tracker/internal/integrations"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
    "golang.org/x/crypto/bcrypt"
)

func ShowConfig(c *gin.Context) {
	session := sessions.Default(c)
	role := session.Get("role")
	if role != "admin" {
		c.Redirect(http.StatusFound, "/dashboard")
		return
	}

	// Carrega configs do banco
	var folderID, creds, tokenConf, lastRun, lastMsg models.AppConfig
	database.DB.First(&folderID, "key = ?", "gdrive_folder_id")
	database.DB.First(&creds, "key = ?", "gdrive_credentials")
	database.DB.First(&tokenConf, "key = ?", "gdrive_token") // Token OAuth
	database.DB.First(&lastRun, "key = ?", "backup_last_run")
	database.DB.First(&lastMsg, "key = ?", "backup_message")

	authURL := ""
	// Se temos credenciais mas não temos token, gera a URL de Auth
	if creds.Value != "" && tokenConf.Value == "" {
		config, err := google.ConfigFromJSON([]byte(creds.Value), "https://www.googleapis.com/auth/drive.file")
		if err == nil {
			authURL = config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
		}
	}

	// --- NOVO: CARREGAR CONFIGS DE INTEGRAÇÃO ---
    keys := []string{
        "slack_webhook_url", 
        "teams_webhook_url", 
        "smtp_host", "smtp_port", "smtp_user", "smtp_pass", "email_from", "email_to",
		"forklift_url",   // Ex: https://inventory.openshift-mtv.svc:8443
    	"forklift_token", // Bearer Token de uma ServiceAccount com permissão de leitura
		"ocp_api_url",
    }

    integrations := make(map[string]string)
    for _, k := range keys {
        var conf models.AppConfig
        database.DB.First(&conf, "key = ?", k)
        integrations[k] = conf.Value
    }

	var users []models.User
    // O GORM por padrão ignora quem tem deleted_at preenchido (Soft Delete)
    database.DB.Order("username asc").Find(&users)

	c.HTML(http.StatusOK, "configuration.html", gin.H{
		"ActivePage": "config",
		"Username":   session.Get("username"),
		"Role":       role,
		"FolderID":   folderID.Value,
		"LastRun":    lastRun.Value,
		"LastMsg":    lastMsg.Value,
		"AuthURL":    authURL, // URL para o usuário clicar
		"Integrations": integrations,
		"Users": users, // <--- Enviando a lista para o HTML
	})
}

func SaveGDriveConfig(c *gin.Context) {
	folderID := c.PostForm("folder_id")
	authCode := c.PostForm("auth_code")
	file, _, err := c.Request.FormFile("credentials_json")

	// 1. Salva Folder ID
	if folderID != "" {
		database.DB.Save(&models.AppConfig{Key: "gdrive_folder_id", Value: folderID})
	}

	// 2. Salva JSON de Credenciais (Se enviado)
	if err == nil {
		bytes, _ := io.ReadAll(file)
		database.DB.Save(&models.AppConfig{Key: "gdrive_credentials", Value: string(bytes)})
		
		// Se trocou a credencial, reseta o token para forçar nova auth
		database.DB.Delete(&models.AppConfig{}, "key = ?", "gdrive_token")
	}

	// 3. Processa Código de Autorização (Se enviado)
	if authCode != "" {
		// Recupera as credenciais recém salvas (ou antigas)
		var creds models.AppConfig
		database.DB.First(&creds, "key = ?", "gdrive_credentials")
		
		if creds.Value != "" {
			config, err := google.ConfigFromJSON([]byte(creds.Value), "https://www.googleapis.com/auth/drive.file")
			if err == nil {
				// Troca o Código pelo Token
				tok, err := config.Exchange(context.TODO(), authCode)
				if err == nil {
					// Serializa o token para JSON e salva no banco
					tokenJSON, _ := json.Marshal(tok)
					database.DB.Save(&models.AppConfig{Key: "gdrive_token", Value: string(tokenJSON)})
				}
			}
		}
	}

	c.Redirect(http.StatusFound, "/config?tab=backup&success=Drive configuration saved")
}

func TriggerManualBackup(c *gin.Context) {
	gdrive.PerformBackupRoutine()
	c.JSON(http.StatusOK, gin.H{"status": "started", "message": "Backup started in background"})
}

func SaveIntegrationsConfig(c *gin.Context) {
    // Lista de campos esperados no formulário
    fields := []string{
        "slack_webhook_url", 
        "teams_webhook_url", 
        "smtp_host", "smtp_port", "smtp_user", "smtp_pass", "email_from", "email_to", 
		"forklift_url", 
		"forklift_token",
		"ocp_api_url",
    }

    for _, key := range fields {
        val := c.PostForm(key)
        // Salva tudo (mesmo vazio, para permitir limpar configuração)
        var conf models.AppConfig
        database.DB.Where("key = ?", key).First(&conf)
        conf.Key = key
        conf.Value = val
        database.DB.Save(&conf)
    }

	c.Redirect(http.StatusFound, "/config?tab=integrations&success=Integrations saved")
}

func TestIntegration(c *gin.Context) {
    channel := c.Query("channel") // slack, teams, email
    var err error

    switch channel {
    case "slack":
        err = integrations.SendSlackNotification("🔔 Teste de integração do Migration Tracker: Sucesso!")
    case "teams":
        err = integrations.SendTeamsNotification("Teste de Integração", "Se você está lendo isso, o Teams está configurado corretamente no Migration Tracker.")
    case "email":
        err = integrations.SendEmailNotification("Teste de Integração - Migration Tracker", "<h1>Teste de Email</h1><p>Configuração SMTP validada com sucesso.</p>")
    default:
        err = fmt.Errorf("unknown channel")
    }

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
    } else {
        c.JSON(http.StatusOK, gin.H{"message": "Test message sent successfully!"})
    }
}

// Criar Novo Usuário
func CreateUser(c *gin.Context) {
    username := c.PostForm("username")
    password := c.PostForm("password")
    role := c.PostForm("role")
	email := c.PostForm("email")

    // 1. Hash da senha (Segurança)
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 10)
    if err != nil {
        c.Redirect(http.StatusFound, "/config?error=Error generating password")
        return
    }

    user := models.User{
        Username: username,
        Password: string(hashedPassword),
        Role:     role,
		Email:    email,
    }

    // 2. Tenta criar (Se já existir, dará erro de Unique)
    if err := database.DB.Create(&user).Error; err != nil {
        // Dica: Em produção, checar se o erro é "duplicate key"
        c.Redirect(http.StatusFound, "/config?error=User already exists")
        return
    }

	c.Redirect(http.StatusFound, "/config?tab=users&success=User created")
}

// Soft Delete (Desativar Usuário)
func DeleteUser(c *gin.Context) {
    idStr := c.Param("id")
    id, _ := strconv.Atoi(idStr)

    // Proteção: Não deixar deletar a si mesmo (opcional, mas recomendado)
    session := sessions.Default(c)
    myID := session.Get("user_id")
    if myID == uint(id) {
         c.Redirect(http.StatusFound, "/config?error=You cannot delete yourself")
         return
    }

    // Isso executa um UPDATE users SET deleted_at = NOW() WHERE id = ?
    // O histórico permanece intacto!
    database.DB.Delete(&models.User{}, id)

	c.Redirect(http.StatusFound, "/config?tab=users&success=User deactivated")
}