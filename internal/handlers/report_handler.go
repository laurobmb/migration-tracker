package handlers

import (
	"fmt"
	"net/http"
	"time"
	
	"migration-tracker/internal/database"
	"migration-tracker/internal/integrations" // <--- Certifique-se de importar isso
	"migration-tracker/internal/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// Estruturas para receber o JSON do Frontend
type ReportContext struct {
    Cluster string `json:"cluster"`
    Wave    string `json:"wave"`
    Range   string `json:"range"`
}

type ReportRequest struct {
    Context ReportContext     `json:"context"`
    Images  map[string]string `json:"images"` // As chaves aqui devem ser "statusChart", "waveChart", etc.
}

func SendKPIReport(c *gin.Context) {
	session := sessions.Default(c)
	userID := session.Get("user_id")

	// 1. Validação de Usuário
	if userID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid session"})
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
		return
	}

	if user.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Your user does not have an email registered."})
		return
	}

	var req ReportRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	// --- 2. CÁLCULOS GERENCIAIS (KPIs) ---
	var totalVMs, completedVMs, rollbackVMs int64
	
	// Query Base com filtros
	query := database.DB.Model(&models.VM{})
	if req.Context.Cluster != "All" && req.Context.Cluster != "" {
		query = query.Where("cluster = ?", req.Context.Cluster)
	}
	if req.Context.Wave != "All" && req.Context.Wave != "" {
		query = query.Where("wave = ?", req.Context.Wave)
	}

	// Contagens
	query.Count(&totalVMs)
	query.Where("status = ?", "COMPLETED").Count(&completedVMs)
	query.Where("status IN ?", []string{"ROLLBACK", "FAILED"}).Count(&rollbackVMs)

	// Taxa de Sucesso
	successRate := 0.0
	processed := completedVMs + rollbackVMs
	if processed > 0 {
		successRate = (float64(completedVMs) / float64(processed)) * 100
	}

	// Tempo Médio (apenas das completadas)
	type AvgResult struct{ AvgTime float64 }
	var avgRes AvgResult
	// (Simplificando query de histórico para o email ser rápido)
	database.DB.Model(&models.VMHistory{}).
		Where("old_status = ?", "MIGRATING").
		Select("AVG(duration_seconds) as avg_time").
		Scan(&avgRes)
	avgTimeMin := int(avgRes.AvgTime / 60)


	// --- 3. MONTAGEM DO RELATÓRIO EXECUTIVO (HTML) ---
	// Layout em Tabela para garantir compatibilidade com Outlook
	
	htmlBody := fmt.Sprintf(`
	<!DOCTYPE html>
	<html>
	<body style="font-family: Arial, sans-serif; background-color: #f4f4f4; margin: 0; padding: 20px;">
		
		<div style="max-width: 900px; margin: 0 auto; background-color: #ffffff; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 10px rgba(0,0,0,0.1);">
			
			<div style="background-color: #b71c1c; color: white; padding: 30px; text-align: center;">
				<h1 style="margin: 0; font-size: 28px; text-transform: uppercase; letter-spacing: 1px;">Migration Executive Report</h1>
				<p style="margin: 10px 0 0 0; opacity: 0.8; font-size: 14px;">Generated on %s</p>
			</div>

			<div style="background-color: #263238; color: #eceff1; padding: 15px; text-align: center; font-size: 14px;">
				<span style="display:inline-block; margin: 0 15px;">🌍 <strong>Cluster:</strong> %s</span>
				<span style="display:inline-block; margin: 0 15px;">🌊 <strong>Wave:</strong> %s</span>
				<span style="display:inline-block; margin: 0 15px;">📅 <strong>Range:</strong> %s</span>
			</div>

			<div style="padding: 30px 20px; background-color: #fff;">
				<h3 style="color: #455a64; border-bottom: 2px solid #eceff1; padding-bottom: 10px; margin-top: 0;">🎯 Operational KPIs</h3>
				
				<table width="100%%" cellspacing="10" cellpadding="0" style="margin-bottom: 20px;">
					<tr>
						<td width="25%%" align="center" style="background-color: #e3f2fd; padding: 20px; border-radius: 8px;">
							<div style="font-size: 12px; color: #1565c0; font-weight: bold; text-transform: uppercase;">Total Scope</div>
							<div style="font-size: 32px; font-weight: bold; color: #0d47a1;">%d</div>
							<div style="font-size: 11px; color: #546e7a;">VMs Selected</div>
						</td>
						<td width="25%%" align="center" style="background-color: #e8f5e9; padding: 20px; border-radius: 8px;">
							<div style="font-size: 12px; color: #2e7d32; font-weight: bold; text-transform: uppercase;">Success Rate</div>
							<div style="font-size: 32px; font-weight: bold; color: #1b5e20;">%.1f%%</div>
							<div style="font-size: 11px; color: #546e7a;">Excluding Pending</div>
						</td>
						<td width="25%%" align="center" style="background-color: #ffebee; padding: 20px; border-radius: 8px;">
							<div style="font-size: 12px; color: #c62828; font-weight: bold; text-transform: uppercase;">Rollbacks</div>
							<div style="font-size: 32px; font-weight: bold; color: #b71c1c;">%d</div>
							<div style="font-size: 11px; color: #546e7a;">Failures/Returns</div>
						</td>
						<td width="25%%" align="center" style="background-color: #fff3e0; padding: 20px; border-radius: 8px;">
							<div style="font-size: 12px; color: #ef6c00; font-weight: bold; text-transform: uppercase;">Avg Time</div>
							<div style="font-size: 32px; font-weight: bold; color: #e65100;">%d<span style="font-size:16px">m</span></div>
							<div style="font-size: 11px; color: #546e7a;">Per Migration</div>
						</td>
					</tr>
				</table>

				<h3 style="color: #455a64; border-bottom: 2px solid #eceff1; padding-bottom: 10px; margin-top: 30px;">📊 Performance & Quality</h3>
				
				<table width="100%%" cellspacing="0" cellpadding="0">
					<tr>
						<td width="50%%" style="padding: 10px; vertical-align: top;">
							<div style="border: 1px solid #e0e0e0; border-radius: 5px; padding: 10px;">
								<h4 style="margin: 0 0 10px 0; color: #37474f; font-size: 14px; text-align: center;">Current Status Distribution</h4>
								<img src="cid:statusChart" style="width: 100%%; max-width: 400px; height: auto; display: block; margin: 0 auto;">
							</div>
						</td>
						<td width="50%%" style="padding: 10px; vertical-align: top;">
							<div style="border: 1px solid #e0e0e0; border-radius: 5px; padding: 10px;">
								<h4 style="margin: 0 0 10px 0; color: #37474f; font-size: 14px; text-align: center;">Progress by Wave</h4>
								<img src="cid:waveChart" style="width: 100%%; max-width: 400px; height: auto; display: block; margin: 0 auto;">
							</div>
						</td>
					</tr>

					<tr>
						<td width="50%%" style="padding: 10px; vertical-align: top;">
							<div style="border: 1px solid #e0e0e0; border-radius: 5px; padding: 10px;">
								<h4 style="margin: 0 0 10px 0; color: #37474f; font-size: 14px; text-align: center;">Issue Categories (Pareto)</h4>
								<img src="cid:categoryChart" style="width: 100%%; max-width: 400px; height: auto; display: block; margin: 0 auto;">
							</div>
						</td>
						<td width="50%%" style="padding: 10px; vertical-align: top;">
							<div style="border: 1px solid #e0e0e0; border-radius: 5px; padding: 10px;">
								<h4 style="margin: 0 0 10px 0; color: #37474f; font-size: 14px; text-align: center;">Top Incidents by VM</h4>
								<img src="cid:incidentMixChart" style="width: 100%%; max-width: 400px; height: auto; display: block; margin: 0 auto;">
							</div>
						</td>
					</tr>

					<tr>
						<td width="50%%" style="padding: 10px; vertical-align: top;">
							<div style="border: 1px solid #e0e0e0; border-radius: 5px; padding: 10px;">
								<h4 style="margin: 0 0 10px 0; color: #37474f; font-size: 14px; text-align: center;">Migration Type (Cold vs Warm)</h4>
								<img src="cid:typeChart" style="width: 100%%; max-width: 400px; height: auto; display: block; margin: 0 auto;">
							</div>
						</td>
						<td width="50%%" style="padding: 10px; vertical-align: top;">
							<div style="border: 1px solid #e0e0e0; border-radius: 5px; padding: 10px;">
								<h4 style="margin: 0 0 10px 0; color: #37474f; font-size: 14px; text-align: center;">Daily Throughput</h4>
								<img src="cid:lineChart" style="width: 100%%; max-width: 400px; height: auto; display: block; margin: 0 auto;">
							</div>
						</td>
					</tr>

                     <tr>
						<td colspan="2" style="padding: 10px; vertical-align: top;">
							<div style="border: 1px solid #e0e0e0; border-radius: 5px; padding: 10px;">
								<h4 style="margin: 0 0 10px 0; color: #37474f; font-size: 14px; text-align: center;">Stage Bottlenecks (Avg Time)</h4>
								<img src="cid:bottleneckChart" style="width: 100%%; max-width: 600px; height: auto; display: block; margin: 0 auto;">
							</div>
						</td>
					</tr>
				</table>
			</div>

			<div style="background-color: #eeeeee; padding: 20px; text-align: center; color: #757575; font-size: 12px; border-top: 1px solid #e0e0e0;">
				<p>Sent by <strong>%s</strong> | Migration Tracker v2.0</p>
				<p>CONFIDENTIAL - For Internal Use Only</p>
			</div>

		</div>
	</body>
	</html>
	`, 
	time.Now().Format("02/01/2006 15:04"),
	req.Context.Cluster, req.Context.Wave, req.Context.Range,
	totalVMs, successRate, rollbackVMs, avgTimeMin, // Variáveis dos Cards
	user.Username,
	)

	// 4. Enviar Email
	err := integrations.SendEmailWithCharts(
		fmt.Sprintf("📊 Management Report [%s]", time.Now().Format("02/01")),
		htmlBody,
		user.Email,
		req.Images,
	)

	if err != nil {
		fmt.Printf("❌ Erro SMTP: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send email: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Report sent successfully!"})
}