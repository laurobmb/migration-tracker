package gdrive

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

func PerformBackupRoutine() {
	go func() {
		log.Println("☁ [GDRIVE] Iniciando rotina de backup completa...")

		// 1. Recuperar Configurações e Preparar Serviço Drive
		srv, folderID, err := getDriveService()
		if err != nil {
			updateBackupStatus(false, err.Error())
			return
		}

		// --- ARQUIVO 1: Relatório CSV (KPIs) ---
		csvName := fmt.Sprintf("report_kpi_%s.csv", time.Now().Format("2006-01-02_15-04"))
		if err := uploadCSV(srv, folderID, csvName); err != nil {
			log.Printf("❌ [GDRIVE] Error uploading CSV: %v", err)
			// Não retorna, tenta subir o dump mesmo assim
		} else {
			log.Println("✅ [GDRIVE] CSV sent successfully.")
		}

		// --- ARQUIVO 2: Dump do Banco (Full Backup) ---
		dumpPath, err := GenerateLocalDump()
		if err != nil {
			log.Printf("❌ [GDRIVE] Error generating local dump: %v", err)
			updateBackupStatus(false, "Failed to generate pg_dump: "+err.Error())
			return
		}
		// Garante que o arquivo temporário será deletado ao final
		defer os.Remove(dumpPath)

		// Faz o upload do arquivo .tar.gz
		if err := uploadFile(srv, folderID, dumpPath, "application/gzip"); err != nil {
			log.Printf("❌ [GDRIVE] Error uploading Dump: %v", err)
			updateBackupStatus(false, "Dump upload error: "+err.Error())
			return
		}

		log.Println("✅ [GDRIVE] Full Backup (.tar.gz) sent successfully!")
		updateBackupStatus(true, "Complete Backup (CSV + DB) completed.")
	}()
}

// --- Funções Auxiliares ---

func getDriveService() (*drive.Service, string, error) {
	var credsConfig, folderConfig, tokenConfig models.AppConfig
	database.DB.First(&credsConfig, "key = ?", "gdrive_credentials")
	database.DB.First(&folderConfig, "key = ?", "gdrive_folder_id")
	database.DB.First(&tokenConfig, "key = ?", "gdrive_token")

	if credsConfig.Value == "" || tokenConfig.Value == "" {
		return nil, "", fmt.Errorf("Missing credentials. Go to /config")
	}

	ctx := context.Background()
	config, err := google.ConfigFromJSON([]byte(credsConfig.Value), drive.DriveFileScope)
	if err != nil {
		return nil, "", fmt.Errorf("Invalid credentials JSON")
	}

	var tok oauth2.Token
	if err := json.Unmarshal([]byte(tokenConfig.Value), &tok); err != nil {
		return nil, "", fmt.Errorf("Invalid token in database")
	}

	client := config.Client(ctx, &tok)
	srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, "", fmt.Errorf("Drive client error: %v", err)
	}

	return srv, folderConfig.Value, nil
}

func uploadCSV(srv *drive.Service, folderID, filename string) error {
	csvBuffer := &bytes.Buffer{}
	writer := csv.NewWriter(csvBuffer)
	writer.Write([]string{"ID", "Hostname", "Cluster", "Wave", "Status", "Type", "UpdatedAt"})
	
	var vms []models.VM
	database.DB.Find(&vms)
	for _, vm := range vms {
		writer.Write([]string{
			fmt.Sprintf("%d", vm.ID),
			vm.Hostname,
			vm.Cluster,
			vm.Wave,
			vm.Status,
			vm.Type,
			vm.UpdatedAt.Format(time.RFC3339),
		})
	}
	writer.Flush()

	f := &drive.File{
		Name:     filename,
		Parents:  []string{folderID},
		MimeType: "text/csv",
	}

	_, err := srv.Files.Create(f).Media(bytes.NewReader(csvBuffer.Bytes())).Do()
	return err
}

func uploadFile(srv *drive.Service, folderID, filePath, mimeType string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Pega apenas o nome do arquivo (sem o caminho /tmp/)
	stat, _ := file.Stat()
	filename := stat.Name()

	f := &drive.File{
		Name:     filename,
		Parents:  []string{folderID},
		MimeType: mimeType,
	}

	_, err = srv.Files.Create(f).Media(file).Do()
	return err
}

func updateBackupStatus(success bool, msg string) {
	saveConfig("backup_last_run", time.Now().Format(time.RFC3339))
	status := "ERROR"
	if success {
		status = "SUCCESS"
	}
	saveConfig("backup_status", status)
	saveConfig("backup_message", msg)
}

func saveConfig(key, value string) {
	var conf models.AppConfig
	if err := database.DB.Where("key = ?", key).First(&conf).Error; err != nil {
		conf = models.AppConfig{Key: key, Value: value}
		database.DB.Create(&conf)
	} else {
		conf.Value = value
		database.DB.Save(&conf)
	}
}

func isAuthError(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	return errMsg == "oauth2: token expired and refresh token is not set" || 
	       errMsg == "invalid_grant"
}