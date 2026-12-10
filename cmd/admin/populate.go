package main

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func handlePopulate(db *sql.DB) {
	fmt.Println("🔄 Starting 'War Room' Scenario Generation...")

	// ====================================================================
	// 1. USUÁRIOS (CRIA PRIMEIRO PARA EVITAR ERRO DE FK NA KB)
	// ====================================================================
	fmt.Println("👥 Creating team accounts...")
	mockUsers := []string{"admin", "lauro.admin", "alice.ops", "bob.sre", "carlos.dev", "diana.qa"}
	var userIDs []int
	// Senha padrão para todos
	hash, _ := bcrypt.GenerateFromPassword([]byte("1q2w3e"), 10)

	for _, username := range mockUsers {
		var uid int
		role := "user"
		if strings.Contains(username, "admin") || username == "admin" {
			role = "admin"
		}

		// Gera email automático
		email := fmt.Sprintf("%s@example.com", username)

		// Upsert de usuário
		query := `
            INSERT INTO users (username, password_hash, role, email) 
            VALUES ($1, $2, $3, $4) 
            ON CONFLICT (username) 
            DO UPDATE SET updated_at=NOW(), email=EXCLUDED.email 
            RETURNING id`

		err := db.QueryRow(query, username, string(hash), role, email).Scan(&uid)

		if err != nil {
			db.QueryRow("SELECT id FROM users WHERE username=$1", username).Scan(&uid)
		}

		if uid > 0 {
			userIDs = append(userIDs, uid)
			fmt.Printf("   -> %s created (%s)\n", username, email)
		}
	}

	getRandomUser := func() int {
		if len(userIDs) == 0 {
			return 1
		}
		return userIDs[rand.Intn(len(userIDs))]
	}

	// ====================================================================
	// 2. KNOWLEDGE BASE (LISTA COMPLETA - AGORA É SEGURO RODAR)
	// ====================================================================
	handleSeedCatalog(db)

	// ====================================================================
	// 3. GERAÇÃO DE VMs e INCIDENTES (SUA LÓGICA ORIGINAL RESTAURADA)
	// ====================================================================
	clusters := []string{"Cluster-Alpha", "Cluster-Bravo", "Cluster-Charlie", "Cluster-Delta"}
	ondas := []string{"wave1", "wave2", "wave3", "wave4", "wave5", "wave6", "wave7", "wave8", "wave9", "wave10"}
	vmsPerWave := 10

	tx, _ := db.Begin()

	stmtVM, _ := tx.Prepare("INSERT INTO vms (hostname, cluster, wave, status, type, estimated_hours, actual_hours, last_note, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id")
	stmtHist, _ := tx.Prepare("INSERT INTO vm_histories (vm_id, user_id, old_status, new_status, note, duration_seconds, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)")

	stmtInc, _ := tx.Prepare("INSERT INTO incidents (vm_id, user_id, severity, description, is_open, created_at, known_problem_id) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id")
	stmtIncUpdate, _ := tx.Prepare("UPDATE incidents SET is_open = false, resolved_at = $1, resolution_notes = 'Resolvido automaticamente na simulação' WHERE id = $2")
	stmtIncHist, _ := tx.Prepare("INSERT INTO incident_histories (incident_id, user_id, change_type, old_value, new_value, created_at) VALUES ($1, $2, 'RESOLVE', 'OPEN', 'RESOLVED', $3)")

	totalVMs := 0
	fmt.Print("Generating VMs & History: ")

	for _, cluster := range clusters {
		for _, onda := range ondas {
			for i := 1; i <= vmsPerWave; i++ {
				hostname := fmt.Sprintf("br-%s-%s-vm%03d", strings.ToLower(cluster[8:9]), onda, i)
				baseTime := time.Now().AddDate(0, 0, -rand.Intn(30))
				estHours := 2.0 + rand.Float64()*6.0

				vmType := "cold"
				if rand.Float64() < 0.4 {
					vmType = "warm"
				}
				var vmID int
				r := rand.Float64()

				// --- LÓGICA DE CENÁRIOS ORIGINAL ---
				if r < 0.60 {
					// SUCESSO
					preCheckDur := time.Duration(30+rand.Intn(4300)) * time.Minute
					t1 := baseTime.Add(preCheckDur)
					libDur := time.Duration(10+rand.Intn(110)) * time.Minute
					t2 := t1.Add(libDur)
					migDur := time.Duration(20+rand.Intn(300)) * time.Minute
					t3 := t2.Add(migDur)
					cutoverDur := time.Duration(10+rand.Intn(50)) * time.Minute
					t4 := t3.Add(cutoverDur)
					posDur := time.Duration(5+rand.Intn(85)) * time.Minute
					t5 := t4.Add(posDur)

					actualHours := migDur.Hours() + cutoverDur.Hours() + posDur.Hours()

					stmtVM.QueryRow(hostname, cluster, onda, "COMPLETED", vmType, estHours, actualHours, "Migração OK", baseTime, t5).Scan(&vmID)
					stmtHist.Exec(vmID, getRandomUser(), "PRE_CHECK", "APPROVED", "Aprovado", int64(preCheckDur.Seconds()), t1)
					stmtHist.Exec(vmID, getRandomUser(), "APPROVED", "MIGRATING", "Start Job", int64(libDur.Seconds()), t2)
					stmtHist.Exec(vmID, getRandomUser(), "MIGRATING", "CUTOVER", "Copy Done", int64(migDur.Seconds()), t3)
					stmtHist.Exec(vmID, getRandomUser(), "CUTOVER", "POS_CHECK", "Cutover OK", int64(cutoverDur.Seconds()), t4)
					stmtHist.Exec(vmID, getRandomUser(), "POS_CHECK", "COMPLETED", "Validado", int64(posDur.Seconds()), t5)

				} else if r < 0.75 {
					// TRAVADO PRE-CHECK
					stmtVM.QueryRow(hostname, cluster, onda, "PRE_CHECK", vmType, estHours, 0, "Aguardando", baseTime, baseTime).Scan(&vmID)

				} else if r < 0.85 {
					// MIGRATING AGORA
					stmtVM.QueryRow(hostname, cluster, onda, "MIGRATING", vmType, estHours, 0, "Syncing...", baseTime, time.Now()).Scan(&vmID)
					preDur := time.Duration(60+rand.Intn(2000)) * time.Minute
					stmtHist.Exec(vmID, getRandomUser(), "PRE_CHECK", "APPROVED", "Ok", int64(preDur.Seconds()), baseTime.Add(preDur))

				} else if r < 0.95 {
					// ROLLBACK + INCIDENTE
					t1 := baseTime.Add(2 * time.Hour)
					t2 := t1.Add(4 * time.Hour)
					stmtVM.QueryRow(hostname, cluster, onda, "ROLLBACK", vmType, estHours, 4.5, "Erro rede", baseTime, t2).Scan(&vmID)
					stmtHist.Exec(vmID, getRandomUser(), "PRE_CHECK", "APPROVED", "Ok", 7200, t1)
					stmtHist.Exec(vmID, getRandomUser(), "MIGRATING", "ROLLBACK", "Fail", 14400, t2)

					var incID int
					var kpID int
					// Atualizado para buscar pelo título em Inglês (Connectivity)
					db.QueryRow("SELECT id FROM known_problems WHERE title ILIKE '%Connectivity%' LIMIT 1").Scan(&kpID)
					if kpID == 0 {
						kpID = 1
					}

					stmtInc.QueryRow(vmID, getRandomUser(), "CRITICAL", "Massive network failure during sync", true, t2, kpID).Scan(&incID)

					if rand.Float64() < 0.7 {
						resolveTime := t2.Add(2 * time.Hour)
						stmtIncUpdate.Exec(resolveTime, incID)
						stmtIncHist.Exec(incID, getRandomUser(), resolveTime)
					}

				} else {
					// TRAVADO POS-CHECK + INCIDENTE
					t1 := baseTime.Add(24 * time.Hour)
					t2 := t1.Add(1 * time.Hour)
					t3 := t2.Add(2 * time.Hour)
					t4 := t3.Add(30 * time.Minute)
					stmtVM.QueryRow(hostname, cluster, onda, "POS_CHECK", vmType, estHours, 2.0, "Validando...", baseTime, t4).Scan(&vmID)
					stmtHist.Exec(vmID, getRandomUser(), "PRE_CHECK", "APPROVED", "Ok", 86400, t1)
					stmtHist.Exec(vmID, getRandomUser(), "APPROVED", "MIGRATING", "Go", 3600, t2)
					stmtHist.Exec(vmID, getRandomUser(), "MIGRATING", "CUTOVER", "Migrated", 7200, t3)
					stmtHist.Exec(vmID, getRandomUser(), "CUTOVER", "POS_CHECK", "Cutover done", 1800, t4)

					var incID int
					var kpID int
					// Atualizado para buscar pelo título em Inglês (Application)
					db.QueryRow("SELECT id FROM known_problems WHERE title ILIKE '%Application%' LIMIT 1").Scan(&kpID)
					if kpID == 0 {
						kpID = 4
					}

					stmtInc.QueryRow(vmID, getRandomUser(), "HIGH", "Application failed to start", true, time.Now(), kpID).Scan(&incID)

					if rand.Float64() < 0.5 {
						resolveTime := time.Now().Add(30 * time.Minute)
						stmtIncUpdate.Exec(resolveTime, incID)
						stmtIncHist.Exec(incID, getRandomUser(), resolveTime)
					}
				}
				totalVMs++
				if totalVMs%100 == 0 {
					fmt.Print("▒")
				}
			}
		}
	}
	tx.Commit()
	fmt.Printf("\n✅ Done! %d VMs generated.\n", totalVMs)
}

// handleSeedCatalog - Popula a KB com a lista completa e dados ricos
func handleSeedCatalog(db *sql.DB) {
	fmt.Println("📋 Seeding Knowledge Base (Full List)...")

	// 1. Limpeza para garantir que a lista fique exata (sem duplicatas antigas)
	_, err := db.Exec("TRUNCATE TABLE known_problems RESTART IDENTITY CASCADE")
	if err != nil {
		fmt.Printf("⚠ Warning cleaning KB: %v\n", err)
	} else {
		fmt.Println("🧹 Old KB cleared.")
	}

	type KBItem struct {
		Title       string
		Severity    string
		Description string
		Workaround  string
		AffectedVM  string
		SupportCase string
	}

	// Lista completa solicitada (com descrições adicionadas para não ficarem vazias)
	problems := []KBItem{
		{
			Title:       "Connectivity Failure (Network)",
			Severity:    "HIGH",
			Description: "Migrated VM cannot ping default gateway. Logs show 'Network unreachable'. ARP table incomplete.",
			Workaround:  "1. Access VM Console.\n2. Check /etc/sysconfig/network-scripts.\n3. Run 'nmcli networking off && nmcli networking on'.\n4. Check VLAN ID.",
			AffectedVM:  "All Linux VMs",
			SupportCase: "https://support.example.com/solutions/12345",
		},
		{
			Title:       "Disk Full / I/O Wait",
			Severity:    "MEDIUM",
			Description: "Filesystem is 100% full causing application crash or high I/O wait times post-migration.",
			Workaround:  "1. Check disk usage: 'df -h'.\n2. Identify large files in /var/log or /tmp.\n3. Expand PVC or clean up files.",
			AffectedVM:  "Databases/Log Servers",
			SupportCase: "",
		},
		{
			Title:       "Kernel Panic / Boot Loop",
			Severity:    "CRITICAL",
			Description: "VM enters infinite reboot loop. Error: 'Dracut: fatal error'. Missing virtio drivers.",
			Workaround:  "1. Boot into Rescue Mode.\n2. Run 'dracut -f --add-drivers virtio_scsi'.\n3. Reinstall GRUB.\n4. Reboot.",
			AffectedVM:  "RHEL 7.9 Legacy",
			SupportCase: "https://support.example.com/solutions/67890",
		},
		{
			Title:       "Application Service Down",
			Severity:    "HIGH",
			Description: "Systemd service fails to start or times out. Logs indicate missing dependencies or wrong IP binding.",
			Workaround:  "1. Check 'systemctl status <service>'.\n2. Verify application config files for hardcoded IPs.\n3. Update configs and restart service.",
			AffectedVM:  "App Servers",
			SupportCase: "",
		},
		{
			Title:       "Backup Agent Failure",
			Severity:    "LOW",
			Description: "Legacy backup agent fails to connect to master server due to network changes.",
			Workaround:  "1. Uninstall legacy agent.\n2. Install new OADP/Velero agent or reconfigure target IP.",
			AffectedVM:  "All",
			SupportCase: "",
		},
		{
			Title:       "Permission / Access Denied",
			Severity:    "MEDIUM",
			Description: "Application cannot write to mounted volumes. SELinux denials logged.",
			Workaround:  "1. Check 'ausearch -m avc -ts recent'.\n2. Apply correct context: 'chcon -Rt svirt_sandbox_file_t /path'.\n3. Check FS permissions (chmod/chown).",
			AffectedVM:  "RHEL 8/9",
			SupportCase: "",
		},
		{
			Title:       "Other / Not Listed",
			Severity:    "LOW",
			Description: "Uncategorized issues or cosmetic errors.",
			Workaround:  "1. Check system logs (/var/log/messages).\n2. Create a new specific Incident if critical.",
			AffectedVM:  "-",
			SupportCase: "",
		},
		{
			Title:       "Startup Failure",
			Severity:    "HIGH",
			Description: "VM hangs during boot process. Console shows timeout waiting for device.",
			Workaround:  "1. Check /etc/fstab for UUID mismatches.\n2. Remove mounts for missing disks.\n3. Reboot.",
			AffectedVM:  "All",
			SupportCase: "",
		},
	}

	inserted := 0

	// Busca o ID do Admin para atribuir a autoria
	var adminID int
	db.QueryRow("SELECT id FROM users WHERE username='admin' LIMIT 1").Scan(&adminID)
	if adminID == 0 {
		// Se ainda não achou (estranho, pois acabamos de criar), tenta o primeiro ID disponível
		db.QueryRow("SELECT id FROM users LIMIT 1").Scan(&adminID)
		if adminID == 0 {
			log.Println("⚠ Admin user not found. Using NULL for KB author.")
		}
	}

	for _, p := range problems {
		query := `
            INSERT INTO known_problems 
            (title, severity, description, workaround, affected_vm, support_case, created_at, updated_at, created_by_id, updated_by_id) 
            VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW(), $7, $7)`

		// Se adminID for 0, usa NULL (interface{} nil) para evitar erro de FK
		var authorID interface{}
		if adminID > 0 {
			authorID = adminID
		} else {
			authorID = nil
		}

		_, err = db.Exec(query, p.Title, p.Severity, p.Description, p.Workaround, p.AffectedVM, p.SupportCase, authorID)
		if err != nil {
			log.Printf("❌ Error inserting '%s': %v", p.Title, err)
		} else {
			fmt.Printf("   ➕ KB Added: %s\n", p.Title)
			inserted++
		}
	}

	fmt.Printf("✅ KB Seed complete: %d items.\n", inserted)
}