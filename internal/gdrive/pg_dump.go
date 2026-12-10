package gdrive

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"migration-tracker/internal/config"
)

// GenerateLocalDump executa o pg_dump e comprime em .tar.gz no /tmp
func GenerateLocalDump() (string, error) {
	// Carrega configurações de ambiente
	cfg := config.LoadConfig()

	timestamp := time.Now().Format("2006-01-02_150405")
	dumpFileName := fmt.Sprintf("temp_dump_%s.sql", timestamp)
	tarName := fmt.Sprintf("full_backup_%s_%s.tar.gz", cfg.DBName, timestamp)
	
	// Caminhos no /tmp (pasta temporária do Linux/Container)
	tempSqlPath := filepath.Join("/tmp", dumpFileName)
	finalTarPath := filepath.Join("/tmp", tarName)

	log.Printf("🐘 [PG_DUMP] Iniciando dump para %s...", tempSqlPath)

	// 1. Executa pg_dump
	cmd := exec.Command("pg_dump",
		"-h", cfg.DBHost,
		"-p", cfg.DBPort,
		"-U", cfg.DBUser,
		"-F", "p", // Plain text
		"-f", tempSqlPath,
		cfg.DBName,
	)

	// Injeta a senha no ambiente do comando
	cmd.Env = append(os.Environ(), fmt.Sprintf("PGPASSWORD=%s", cfg.DBPassword))
	
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("pg_dump error: %v | Output: %s", err, string(output))
	}

	// 2. Compacta para .tar.gz
	if err := createTarGz(finalTarPath, tempSqlPath); err != nil {
		return "", fmt.Errorf("compression error: %v", err)
	}

	// 3. Remove o SQL bruto para economizar espaço
	os.Remove(tempSqlPath)

	return finalTarPath, nil
}

// createTarGz (Reutilizado da lógica do admin-cli, mas adaptado para pacote interno)
func createTarGz(tarName, sourceFile string) error {
	file, err := os.Create(tarName)
	if err != nil {
		return err
	}
	defer file.Close()

	gw := gzip.NewWriter(file)
	defer gw.Close()

	tw := tar.NewWriter(gw)
	defer tw.Close()

	src, err := os.Open(sourceFile)
	if err != nil {
		return err
	}
	defer src.Close()

	info, err := src.Stat()
	if err != nil {
		return err
	}

	header, err := tar.FileInfoHeader(info, info.Name())
	if err != nil {
		return err
	}
	header.Name = filepath.Base(sourceFile)

	if err := tw.WriteHeader(header); err != nil {
		return err
	}

	if _, err := io.Copy(tw, src); err != nil {
		return err
	}

	return nil
}