package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// --- Métricas de Negócio (Exportadas para usar nos Handlers) ---

// Contador de VMs criadas
var VmsCreated = promauto.NewCounter(prometheus.CounterOpts{
	Name: "migration_tracker_vms_created_total",
	Help: "Total de VMs cadastradas no sistema",
})

// Contador de Incidentes reportados (com label de severidade)
var IncidentsReported = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "migration_tracker_incidents_total",
	Help: "Total de incidentes reportados",
}, []string{"severity"})

// Contador de Migrações Concluídas
var MigrationsCompleted = promauto.NewCounter(prometheus.CounterOpts{
	Name: "migration_tracker_migrations_completed_total",
	Help: "Total de VMs que chegaram ao status COMPLETED",
})

var CsvDownloadsTotal = promauto.NewCounter(prometheus.CounterOpts{
    Name: "migration_tracker_csv_downloads_total",
    Help: "Total de vezes que o relatório CSV foi baixado",
})

// --- Métricas HTTP Padrão (Internas do Middleware) ---

var httpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "http_request_duration_seconds",
	Help:    "Duration of HTTP requests.",
	Buckets: prometheus.DefBuckets,
}, []string{"path", "method", "status"})

var httpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "http_requests_total",
	Help: "Total number of HTTP requests",
}, []string{"path", "method", "status"})

// PrometheusMiddleware intercepta todas as requisições para gerar métricas
func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		// Executa a requisição
		c.Next()

		// Coleta dados após a execução
		path := c.FullPath()
		if path == "" {
			path = "unknown" // Evita alta cardinalidade em 404s
		}

		status := strconv.Itoa(c.Writer.Status())
		method := c.Request.Method
		duration := time.Since(start).Seconds()

		// Registra nos coletores do Prometheus
		httpRequestsTotal.WithLabelValues(path, method, status).Inc()
		httpDuration.WithLabelValues(path, method, status).Observe(duration)
	}
}