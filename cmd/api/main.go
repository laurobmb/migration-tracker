package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"

	"migration-tracker/internal/config"
	"migration-tracker/internal/database"
	"migration-tracker/internal/handlers"
	"migration-tracker/internal/middleware"
	"migration-tracker/internal/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// 1. Config & DB
	cfg := config.LoadConfig()
	database.Connect(cfg)

	// database.DB.AutoMigrate(&models.KnownProblem{}, &models.KnownProblemHistory{})
	
	syncMetricsOnStartup()

	// 2. Gin Setup
	r := gin.Default()

	r.Use(middleware.PrometheusMiddleware())

	r.SetFuncMap(template.FuncMap{
		"json": func(v interface{}) template.JS {
			a, _ := json.Marshal(v)
			return template.JS(a)
		},
	})

	store := cookie.NewStore([]byte(cfg.Secret))

	isSecure := false
	if os.Getenv("GIN_MODE") == "release" {
		isSecure = true // Só ative isso se tiver HTTPS (Certificado SSL)
	}

	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 dias
		HttpOnly: true,      // Impede acesso via JS (Segurança contra XSS)
		Secure:   isSecure,  // True = Só envia cookie via HTTPS
		SameSite: http.SameSiteLaxMode,
	})

	r.Use(sessions.Sessions("mysession", store))

	r.Static("/static", "./static")

	// 3. Templates
	r.LoadHTMLGlob("templates/*")

	// 3. Rotas de Monitoramento (OpenShift & Prometheus)
	// Geralmente ficam fora do grupo de autenticação para o cluster acessar fácil
	r.GET("/healthz", handlers.LivenessProbe)
	r.GET("/readyz", handlers.ReadinessProbe)
	// Rota que o Prometheus vai "raspar" (scrape)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// 4. Rotas Públicas
	r.GET("/login", handlers.ShowLogin)
	r.POST("/login", handlers.PerformLogin)
	r.GET("/logout", handlers.Logout)
	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/dashboard")
	})

	// 5. Rotas Privadas
	private := r.Group("/")
	private.Use(middleware.AuthRequired())
	{
		// Dashboard Operacional
		private.GET("/dashboard", handlers.ShowDashboard)
		private.POST("/create", handlers.CreateVM)
		private.POST("/update/:id", handlers.UpdateVMStatus)
		private.GET("/history/:id", handlers.GetVMHistory)
		private.POST("/bulk-update", handlers.BulkUpdateVMs)
		private.GET("/export", handlers.ExportCSV)

		// API Endpoints (JSON) - Úteis para automação
		private.GET("/api/vm", handlers.GetVMByHostname)      // GET /api/vm?hostname=xxx (busca exata)
		private.GET("/api/vms", handlers.SearchVMsByHostname) // GET /api/vms?hostname=xxx (busca parcial)

		// Dashboard Executivo (KPIs)
		private.GET("/kpi", handlers.ShowKPI)
		private.POST("/kpi/send-report", handlers.SendKPIReport)

		// Gestão de Incidentes (Service Desk)
		private.GET("/incidents", handlers.ShowIncidentManager)
		private.POST("/incident/create", handlers.CreateIncident)
		private.POST("/incident/update/:id", handlers.UpdateIncident)
		private.POST("/incident/resolve/:id", handlers.ResolveIncident)

		private.GET("/kb", handlers.ShowKnowledgeBase)
    	private.GET("/kb/:id", handlers.EditKnowledgeBase)
    	private.POST("/kb/save", handlers.SaveKnowledgeBase)
		private.POST("/kb/import", handlers.ImportKnowledgeBase)
		private.GET("/kb/export", handlers.ExportKnowledgeBase)
		private.GET("/api/kb/search", handlers.SearchKnowledgeBase)

		private.GET("/about", handlers.ShowAbout)

		private.GET("/config", handlers.ShowConfig)
		private.POST("/config/save", handlers.SaveGDriveConfig)
		private.POST("/backup/trigger", handlers.TriggerManualBackup)

		private.POST("/config/integrations", handlers.SaveIntegrationsConfig)
		private.POST("/config/test", handlers.TestIntegration)

		private.POST("/config/users/create", handlers.CreateUser)
		private.POST("/config/users/delete/:id", handlers.DeleteUser)

		private.POST("/sync/forklift", handlers.SyncForklift)
		private.POST("/sync/status", handlers.SyncMigrationStatus)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("🚀 Servidor rodando em http://0.0.0.0:" + port)
	r.Run(":" + port)
}

// Sincroniza as métricas da memória com o estado atual do banco de dados
func syncMetricsOnStartup() {
	log.Println("🔄 [METRICS] Sincronizando contadores com o Banco de Dados...")

	// 1. Total de VMs
	var totalVMs int64
	if err := database.DB.Model(&models.VM{}).Count(&totalVMs).Error; err == nil {
		middleware.VmsCreated.Add(float64(totalVMs))
		log.Printf("   ├─ VMs carregadas: %d", totalVMs)
	}

	// 2. Migrações Concluídas
	var completedVMs int64
	if err := database.DB.Model(&models.VM{}).Where("status = ?", "COMPLETED").Count(&completedVMs).Error; err == nil {
		middleware.MigrationsCompleted.Add(float64(completedVMs))
		log.Printf("   ├─ Concluídas: %d", completedVMs)
	}

	// 3. Incidentes (Agrupados por Severity)
	type IncStat struct {
		Severity string
		Total    int64
	}
	var stats []IncStat
	// Select count group by severity
	if err := database.DB.Model(&models.Incident{}).Select("severity, count(*) as total").Group("severity").Scan(&stats).Error; err == nil {
		for _, s := range stats {
			middleware.IncidentsReported.WithLabelValues(s.Severity).Add(float64(s.Total))
			log.Printf("   ├─ Incidentes [%s]: %d", s.Severity, s.Total)
		}
	}

	log.Println("✅ [METRICS] Sincronização concluída.")
}
