package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

func handleImportCSV(db *sql.DB, filePath string) {
	fmt.Printf("📂 Lendo arquivo: %s...\n", filePath)
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatalf("❌ Erro ao abrir: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatalf("❌ Erro CSV: %v", err)
	}

	tx, _ := db.Begin()

	// Query de UPSERT com suporte a 'type' e 'status'
	query := `
		INSERT INTO vms (hostname, cluster, wave, estimated_hours, status, type, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
		ON CONFLICT (hostname) 
		DO UPDATE SET 
			cluster = EXCLUDED.cluster,
			wave = EXCLUDED.wave,
			estimated_hours = EXCLUDED.estimated_hours,
			status = EXCLUDED.status,
			type = EXCLUDED.type,
			updated_at = NOW();
	`

	stmt, err := tx.Prepare(query)
	if err != nil {
		log.Fatalf("❌ Erro query (verifique se 'hostname' é UNIQUE): %v", err)
	}
	defer stmt.Close()

	countUpdated := 0
	
	// Ignora o header se existir
	startIndex := 0
	if len(records) > 0 && strings.ToLower(records[0][0]) == "hostname" {
		startIndex = 1
	}

	for i := startIndex; i < len(records); i++ {
		r := records[i]
		
		if len(r) < 4 {
			log.Printf("⚠ Linha %d ignorada: colunas insuficientes.", i+1)
			continue
		}

		hostname := strings.TrimSpace(r[0])
		cluster := strings.TrimSpace(r[1])
		wave := strings.TrimSpace(r[2])
		hours, _ := strconv.ParseFloat(strings.TrimSpace(r[3]), 64)

		// Status (coluna 5) - Padrão: PRE_CHECK
		status := "PRE_CHECK"
		if len(r) >= 5 && strings.TrimSpace(r[4]) != "" {
			status = strings.ToUpper(strings.TrimSpace(r[4]))
		}

		// Type (coluna 6) - Padrão: cold
		vmType := "cold"
		if len(r) >= 6 && strings.TrimSpace(r[5]) != "" {
			vmType = strings.ToLower(strings.TrimSpace(r[5]))
		}

		_, err := stmt.Exec(hostname, cluster, wave, hours, status, vmType, time.Now())
		if err != nil {
			log.Printf("❌ Erro linha %d (%s): %v", i+1, hostname, err)
		} else {
			countUpdated++
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatalf("❌ Erro commit: %v", err)
	}

	fmt.Printf("✅ Sucesso: %d VMs processadas (Upsert).\n", countUpdated)
}