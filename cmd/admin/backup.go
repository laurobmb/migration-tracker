package main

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
)

// handleBackup agora aceita um diretório de destino opcional
func handleBackup(destDir string) {
	fmt.Println("📦 Iniciando processo de Backup do Banco de Dados...")

	// 1. Carregar Configurações
	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbName := os.Getenv("DB_NAME")
	dbPass := os.Getenv("DB_PASSWORD")
	dbPort := os.Getenv("DB_PORT")

	if dbHost == "" || dbUser == "" {
		log.Fatal("❌ Erro: Variáveis de ambiente DB_HOST/DB_USER não definidas.")
	}

	// 2. Preparar Diretório de Destino
	// Se o usuário não informou nada, destDir será vazio e o arquivo será salvo na pasta atual.
	if destDir != "" {
		// Tenta criar o diretório se não existir (ex: ./backups/2025)
		if err := os.MkdirAll(destDir, 0755); err != nil {
			log.Fatalf("❌ Erro ao criar diretório de destino '%s': %v", destDir, err)
		}
		fmt.Printf("   📂 Diretório de destino definido: %s\n", destDir)
	}

	// 3. Definir nomes de arquivo
	timestamp := time.Now().Format("2006-01-02_150405")
	
	// O dump SQL temporário continua na pasta onde o comando roda (para evitar permissões)
	dumpFileName := fmt.Sprintf("temp_dump_%s.sql", timestamp) 
	
	// O arquivo final .tar.gz vai para o diretório escolhido
	tarName := fmt.Sprintf("backup_%s_%s.tar.gz", dbName, timestamp)
	finalTarPath := filepath.Join(destDir, tarName)

	fmt.Printf("   ├─ Gerando dump SQL temporário: %s\n", dumpFileName)

	// 4. Executar pg_dump
	cmd := exec.Command("pg_dump",
		"-h", dbHost,
		"-p", dbPort,
		"-U", dbUser,
		"-F", "p", // Plain text
		"-f", dumpFileName,
		dbName,
	)

	cmd.Env = append(os.Environ(), fmt.Sprintf("PGPASSWORD=%s", dbPass))
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		// Remove o arquivo vazio se falhar
		os.Remove(dumpFileName) 
		log.Fatalf("❌ Erro ao executar pg_dump: %v", err)
	}

	// 5. Compactar para .tar.gz no destino final
	fmt.Printf("   ├─ Compactando para: %s\n", finalTarPath)
	if err := createTarGz(finalTarPath, dumpFileName); err != nil {
		log.Fatalf("❌ Erro na compactação: %v", err)
	}

	// 6. Limpeza do SQL temporário
	fmt.Println("   └─ Removendo arquivo temporário SQL...")
	if err := os.Remove(dumpFileName); err != nil {
		log.Printf("⚠️  Aviso: Não foi possível remover %s: %v", dumpFileName, err)
	}

	fmt.Printf("✅ Backup concluído com sucesso em:\n   👉 %s\n", finalTarPath)
}

// createTarGz (Permanece igual, apenas o tarName agora pode conter caminhos completos)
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