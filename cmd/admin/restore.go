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
//	"strings"
)

// RunRestore executa o processo de restauração a partir de um .tar.gz
func RunRestore(backupPath string) {
	fmt.Printf("📦 Iniciando restauração do arquivo: %s\n", backupPath)

	// 1. Verifica se o arquivo existe
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		log.Fatalf("❌ Erro: O arquivo '%s' não foi encontrado.", backupPath)
	}

	// 2. Abre o arquivo .tar.gz
	file, err := os.Open(backupPath)
	if err != nil {
		log.Fatalf("❌ Erro ao abrir arquivo: %v", err)
	}
	defer file.Close()

	// 3. Cria o leitor GZIP
	gzr, err := gzip.NewReader(file)
	if err != nil {
		log.Fatalf("❌ Erro ao descompactar GZIP: %v", err)
	}
	defer gzr.Close()

	// 4. Cria o leitor TAR
	tr := tar.NewReader(gzr)

	// Arquivo temporário para armazenar o SQL extraído
	tempSqlFile := "/tmp/restore_temp.sql"
	foundSql := false

	// 5. Itera sobre os arquivos dentro do TAR
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break // Fim do arquivo
		}
		if err != nil {
			log.Fatalf("❌ Erro ao ler TAR: %v", err)
		}

		// Procura por arquivo .sql
		if filepath.Ext(header.Name) == ".sql" {
			fmt.Printf("📄 Encontrado arquivo SQL no backup: %s\n", header.Name)
			
			// Cria o arquivo temporário
			outFile, err := os.Create(tempSqlFile)
			if err != nil {
				log.Fatalf("❌ Erro ao criar arquivo temporário: %v", err)
			}
			
			// Copia o conteúdo do TAR para o arquivo temporário
			if _, err := io.Copy(outFile, tr); err != nil {
				outFile.Close()
				log.Fatalf("❌ Erro ao extrair SQL: %v", err)
			}
			outFile.Close()
			foundSql = true
			break // Achamos o SQL, podemos parar
		}
	}

	if !foundSql {
		log.Fatal("❌ Erro: Nenhum arquivo .sql encontrado dentro do backup.")
	}

	// 6. Executa o comando psql para restaurar
	fmt.Println("♻️  Executando script no Banco de Dados...")
	restoreCmd := exec.Command("psql", "-f", tempSqlFile)

	// Configura as variáveis de ambiente para o psql pegar a senha/host
	restoreCmd.Env = append(os.Environ(),
		fmt.Sprintf("PGHOST=%s", os.Getenv("DB_HOST")),
		fmt.Sprintf("PGPORT=%s", os.Getenv("DB_PORT")),
		fmt.Sprintf("PGUSER=%s", os.Getenv("DB_USER")),
		fmt.Sprintf("PGPASSWORD=%s", os.Getenv("DB_PASSWORD")),
		fmt.Sprintf("PGDATABASE=%s", os.Getenv("DB_NAME")),
	)

	// Captura output para debug se der erro
	output, err := restoreCmd.CombinedOutput()
	if err != nil {
		// Limpa o arquivo temporário antes de sair
		os.Remove(tempSqlFile)
		log.Fatalf("❌ Erro ao executar psql:\n%s\nErro: %v", string(output), err)
	}

	// 7. Limpeza
	os.Remove(tempSqlFile)
	fmt.Println("✅ Restauração concluída com sucesso!")
}