package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	errEnv := godotenv.Load()
	if errEnv != nil {
		fmt.Println("Nenhum arquivo .env encontrado (ou erro ao ler). Usando variáveis do sistema.")
	} else {
		fmt.Println("✅ Arquivo .env carregado com sucesso!")
	}

	rand.Seed(time.Now().UnixNano())

	// --- FLAGS ---
	initDbCmd := flag.Bool("init_db", false, "Cria a estrutura do banco (Tabelas) para Produção")
	catalogCmd := flag.Bool("seed-catalog", false, "Popula APENAS o catálogo de problemas (Produção)")

	backupCmd := flag.Bool("backup", false, "Gera um backup completo do banco em .tar.gz")
	backupPath := flag.String("path", "", "Diretório opcional para salvar o backup (Use com -backup)")
	restoreFile := flag.String("restore", "", "Caminho do arquivo .tar.gz para restaurar")

	populateCmd := flag.Bool("populate", false, "Popula dados de teste realistas")
	resetCmd := flag.Bool("reset", false, "⚠  [PERIGO] Apaga todas as tabelas")
	importCmd := flag.String("import", "", "Caminho do CSV para importar")

	newUserCmd := flag.Bool("new-user", false, "Ativa modo de criação de usuário")
	userFlag := flag.String("username", "", "Nome do usuário")
	passFlag := flag.String("password", "", "Senha do usuário")
	emailFlag := flag.String("email", "", "Email do usuário")
	perfilFlag := flag.String("perfil", "", "Perfil do usuário (admin/user)")
	delUserCmd := flag.Bool("delete-user", false, "Remove um usuário (Soft Delete)")

	flag.Parse()

	// --- 1. LÓGICA PRIORITÁRIA (Backup e Restore) ---
	if *backupCmd {
		handleBackup(*backupPath)
		return
	}

	if *restoreFile != "" {
		if os.Getenv("DB_HOST") == "" {
			fmt.Println("⚠  ERRO: Variáveis de ambiente de banco de dados não encontradas.")
			os.Exit(1)
		}
		RunRestore(*restoreFile)
		return
	}

	// --- 2. VALIDAÇÃO DE COMANDOS RESTANTES ---
	if !*initDbCmd && !*populateCmd && !*newUserCmd && *importCmd == "" && !*delUserCmd && !*catalogCmd && !*resetCmd {
		printHelp()
		os.Exit(1)
	}

	// --- 3. CONEXÃO COM O BANCO ---
	db := connectDB()
	defer db.Close()

	// --- 4. ROTEAMENTO DE COMANDOS SQL ---

	// Passo 1: Reset (Apagar tudo)
	if *resetCmd {
		dropAllTables(db)
		// Se rodar APENAS -reset, o programa para aqui (banco fica vazio)
	}

	// Passo 2: Criar Estrutura (Schema)
	// Só roda se foi pedido explicitamente OU se vamos popular (que exige tabelas)
	// REMOVIDO: || *resetCmd (Isso permite rodar reset sem recriar tabelas)
	if *initDbCmd || *populateCmd {
		handleInitDB(db)
	}

	// Passo 3: Popular Catálogo (Se solicitado isoladamente)
	if *catalogCmd {
		handleSeedCatalog(db)
	}

	// Passo 4: Popular Dados (Demo)
	if *populateCmd {
		handlePopulate(db)
	}

	// Gestão de Usuários
	if *newUserCmd {
		if *userFlag == "" || *passFlag == "" || *perfilFlag == "" {
			log.Fatal("❌ Erro: Use: -new-user -username='...' -password='...' -perfil='...'")
		}
		handleUpsertUser(db, *userFlag, *passFlag, *perfilFlag, *emailFlag)
	}

	if *delUserCmd {
		if *userFlag == "" {
			log.Fatal("❌ Erro: Para deletar, informe: -delete-user -username='...'")
		}
		handleSoftDeleteUser(db, *userFlag)
	}

	// Importação
	if *importCmd != "" {
		handleImportCSV(db, *importCmd)
	}
}

func printHelp() {
	fmt.Println("\n🛠  Migration CLI (Gerenciador Admin)")
	fmt.Println("  -backup            : Gera backup do banco")
	fmt.Println("  -path <dir>        : Define pasta de destino do backup (Opcional)")
	fmt.Println("  -restore <file>    : Restaura o banco a partir de um arquivo .tar.gz")
	fmt.Println("  -init_db           : Cria tabelas do banco (Schema) se não existirem")
	fmt.Println("  -seed-catalog      : Popula catálogo de problemas conhecidos")
	fmt.Println("  -populate          : Gera cenário de demonstração (VMs, Logs, Histórico)")
	fmt.Println("  -reset             : [PERIGO] Apaga todas as tabelas (sem recriar)")
	fmt.Println("  -import <arquivo>  : Importa VMs via CSV")
	fmt.Println("\n👩‍💻  Gestão de Usuários:")
	fmt.Println("  -new-user -username=\"admin\" -password=\"123\" -perfil=\"admin\"")
}

func connectDB() *sql.DB {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	return db
}