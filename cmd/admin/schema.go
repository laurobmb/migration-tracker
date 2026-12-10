package main

import (
	"database/sql"
	"fmt"
	"log"
)

// handleInitDB cria a estrutura do banco de dados (Produção e Dev)
func handleInitDB(db *sql.DB) {
	fmt.Println("🏗️  Verificando/Criando estrutura do Banco de Dados...")

	// A ordem é crucial por causa das Foreign Keys
	queries := []string{
		// 1. Users (Com deleted_at para Soft Delete)
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY, 
			username VARCHAR(255) UNIQUE NOT NULL, 
			password_hash VARCHAR(255) NOT NULL,
			email VARCHAR(255),
			role VARCHAR(20) DEFAULT 'user', 
			created_at TIMESTAMPTZ DEFAULT NOW(), 
			updated_at TIMESTAMPTZ DEFAULT NOW(),
			deleted_at TIMESTAMPTZ DEFAULT NULL
		);`,

		// 2. Known Problems (KB) - Atualizado
		`CREATE TABLE IF NOT EXISTS known_problems (
			id SERIAL PRIMARY KEY,
			title VARCHAR(255) NOT NULL,
			severity VARCHAR(50),
			description TEXT,
			workaround TEXT,
			affected_vm VARCHAR(255),
			support_case VARCHAR(255),
			created_by_id INT REFERENCES users(id) ON DELETE SET NULL,
			updated_by_id INT REFERENCES users(id) ON DELETE SET NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW(),
			deleted_at TIMESTAMPTZ DEFAULT NULL
		);`,

		`CREATE TABLE IF NOT EXISTS known_problem_histories (
			id SERIAL PRIMARY KEY,
			known_problem_id INT REFERENCES known_problems(id) ON DELETE CASCADE,
			user_id INT REFERENCES users(id) ON DELETE SET NULL,
			change_type VARCHAR(50),
			note TEXT,
			created_at TIMESTAMPTZ DEFAULT NOW()
		);`,

		// 3. VMs
		`CREATE TABLE IF NOT EXISTS vms (
			id SERIAL PRIMARY KEY, 
			hostname VARCHAR(255) UNIQUE NOT NULL, 
			cluster VARCHAR(100) NOT NULL, 
			wave VARCHAR(50) NOT NULL, 
			status VARCHAR(50) DEFAULT 'PRE_CHECK', 
			type VARCHAR(10) DEFAULT 'cold', 
			last_note TEXT, 
			estimated_hours NUMERIC(5,2) DEFAULT 0, 
			actual_hours NUMERIC(5,2) DEFAULT 0, 
			created_at TIMESTAMPTZ DEFAULT NOW(), 
			updated_at TIMESTAMPTZ DEFAULT NOW()
		);`,

		// 4. Incidents
		`CREATE TABLE IF NOT EXISTS incidents (
			id SERIAL PRIMARY KEY, 
			vm_id INT NOT NULL REFERENCES vms(id) ON DELETE CASCADE, 
			user_id INT REFERENCES users(id) ON DELETE SET NULL, 
			severity VARCHAR(20) NOT NULL,
			category VARCHAR(100),
			description TEXT NOT NULL, 
			known_problem_id INT REFERENCES known_problems(id) ON DELETE SET NULL, 
			resolution_notes TEXT, 
			is_open BOOLEAN DEFAULT TRUE, 
			created_at TIMESTAMPTZ DEFAULT NOW(), 
			resolved_at TIMESTAMPTZ, 
			updated_at TIMESTAMPTZ DEFAULT NOW()
		);`,

		// 5. Históricos
		`CREATE TABLE IF NOT EXISTS incident_histories (
			id SERIAL PRIMARY KEY, 
			incident_id INT REFERENCES incidents(id) ON DELETE CASCADE, 
			user_id INT REFERENCES users(id) ON DELETE SET NULL, 
			change_type VARCHAR(50), 
			old_value TEXT, 
			new_value TEXT, 
			created_at TIMESTAMPTZ DEFAULT NOW()
		);`,

		`CREATE TABLE IF NOT EXISTS vm_histories (
			id SERIAL PRIMARY KEY, 
			vm_id INT REFERENCES vms(id) ON DELETE CASCADE, 
			user_id INT REFERENCES users(id) ON DELETE SET NULL, 
			old_status VARCHAR(50), 
			new_status VARCHAR(50), 
			note TEXT, 
			duration_seconds BIGINT, 
			created_at TIMESTAMPTZ DEFAULT NOW()
		);`,

		`CREATE TABLE IF NOT EXISTS app_configs (
			key VARCHAR(100) PRIMARY KEY,
			value TEXT
		);`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			log.Fatalf("❌ Erro ao criar tabela: %v\nQuery: %s", err, q)
		}
	}

	migrations := []string{
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS email VARCHAR(255);`,
		// Futuras alterações de colunas você adiciona aqui...
	}

	fmt.Println("🔄 Aplicando migrações de esquema...")
	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			// Não use Fatalf aqui, pois pode falhar se a coluna já existir em versões antigas do Postgres
			log.Printf("⚠️ Aviso na migração: %v", err) 
		}
	}

	handleSeedIncidents(db)

	fmt.Println("✅ Estrutura do DB (Schema) garantida com sucesso.")
}


func handleSeedIncidents(db *sql.DB) {
	fmt.Println("📋 Verificando Catálogo de Problemas Conhecidos...")

	problems := []struct {
		Title    string
		Severity string
	}{
		{Title: "Connectivity Failure (Network)", Severity: "HIGH"},
		{Title: "Disk Full / I/O Wait", Severity: "MEDIUM"},
		{Title: "Kernel Panic / Boot Loop", Severity: "CRITICAL"},
		{Title: "Application Service Down", Severity: "HIGH"},
		{Title: "Backup Agent Failure", Severity: "LOW"},
		{Title: "Permission / Access Denied", Severity: "MEDIUM"},
		{Title: "Other / Not Listed", Severity: "LOW"},
		{Title: "Startup Failure", Severity: "HIGH"},
	}

	inserted := 0
	skipped := 0

	for _, p := range problems {
		var exists int
		// Verifica se já existe pelo Título para evitar duplicatas
		err := db.QueryRow("SELECT COUNT(*) FROM known_problems WHERE title = $1", p.Title).Scan(&exists)
		if err != nil {
			log.Printf("Aviso ao verificar '%s' (tabela existe?): %v", p.Title, err)
			continue
		}

		if exists > 0 {
			skipped++
			continue
		}

		_, err = db.Exec("INSERT INTO known_problems (title, severity, created_at) VALUES ($1, $2, NOW())", p.Title, p.Severity)
		if err != nil {
			log.Printf("❌ Erro ao inserir '%s': %v", p.Title, err)
		} else {
			fmt.Printf("   ➕ Adicionado: %s [%s]\n", p.Title, p.Severity)
			inserted++
		}
	}
	
	fmt.Printf("✅ Concluído: %d novos itens adicionados, %d já existiam.\n", inserted, skipped)
}

func dropAllTables(db *sql.DB) {
	fmt.Println("🔥 [RESET] Apagando todas as tabelas...")
	// Nota: Adicionei app_configs que estava faltando na lista de limpeza
	tables := []string{
		"incident_histories", 
		"incidents", 
		"vm_histories", 
		"vms", 
		"users", 
		"known_problems", 
		"app_configs",
	}
	for _, t := range tables {
		db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE", t))
	}
}