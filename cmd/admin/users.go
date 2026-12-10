package main

import (
	"database/sql"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// handleUpsertUser: Cria um novo OU atualiza a senha se já existir
// ATENÇÃO: Adicionei o parâmetro 'email string' aqui
func handleUpsertUser(db *sql.DB, username, password, role, email string) {
	fmt.Printf("🔒 Processando usuário: %s [%s] (Email: %s)...\n", username, role, email)

	// Gera o hash da senha
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		log.Fatalf("Erro ao gerar hash: %v", err)
	}

	// QUERY DE UPSERT (PostgreSQL)
	// Adicionei o campo 'email' no INSERT e no UPDATE
	query := `
		INSERT INTO users (username, password_hash, role, email, created_at, updated_at, deleted_at) 
		VALUES ($1, $2, $3, $4, NOW(), NOW(), NULL)
		ON CONFLICT (username) 
		DO UPDATE SET 
			password_hash = EXCLUDED.password_hash,
			role = EXCLUDED.role,
			email = EXCLUDED.email,
			updated_at = NOW(),
			deleted_at = NULL -- Ressuscita o usuário se ele estava deletado
	`

	// Passando o 'email' como 4º argumento ($4)
	_, err = db.Exec(query, username, string(hash), role, email)
	if err != nil {
		log.Fatalf("❌ Erro ao criar/atualizar usuário: %v", err)
	}

	fmt.Println("✅ Usuário criado ou atualizado com sucesso (Senha redefinida).")
}

// handleSoftDeleteUser: Marca o usuário como deletado, mas mantem os dados
func handleSoftDeleteUser(db *sql.DB, username string) {
	fmt.Printf("🗑  Iniciando Soft Delete para: %s...\n", username)

	// Apenas atualiza o campo deleted_at
	query := "UPDATE users SET deleted_at = NOW() WHERE username = $1 AND deleted_at IS NULL"

	res, err := db.Exec(query, username)
	if err != nil {
		log.Fatalf("❌ Erro ao deletar usuário: %v", err)
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		fmt.Println("⚠  Usuário não encontrado ou já estava deletado.")
	} else {
		fmt.Println("✅ Usuário desativado com sucesso (Histórico preservado).")
	}
}