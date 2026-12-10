package integrations

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"
	"os"
	"strconv"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"
)

// --- Structs ---

type MTVMigrationList struct {
	Items []MTVMigration `json:"items"`
}

type MTVMigration struct {
	Metadata struct {
		Name              string    `json:"name"`
		CreationTimestamp time.Time `json:"creationTimestamp"`
	} `json:"metadata"`
	Status struct {
		Phase string `json:"phase"`
		VMs   []struct {
			Name  string `json:"name"`
			Phase string `json:"phase"`
			// Capture errors to enrich the note
			Error *struct {
				Reasons []string `json:"reasons"`
			} `json:"error,omitempty"`
			// Capture conditions (like Canceled)
			Conditions []struct {
				Type    string `json:"type"`
				Status  string `json:"status"`
				Message string `json:"message"`
			} `json:"conditions,omitempty"`
		} `json:"vms"`
	} `json:"status"`
}

// MonitorMigrations checks status on OpenShift and updates DB
func MonitorMigrations() (int, error) {
	// 1. Read Config
	var apiConf, tokenConf models.AppConfig
	database.DB.First(&apiConf, "key = ?", "ocp_api_url")
	database.DB.First(&tokenConf, "key = ?", "forklift_token")

	if apiConf.Value == "" || tokenConf.Value == "" {
		return 0, fmt.Errorf("OCP API or Token not configured in /config")
	}

	// 2. HTTP Request
	url := fmt.Sprintf("%s/apis/forklift.konveyor.io/v1beta1/namespaces/openshift-mtv/migrations", apiConf.Value)
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	client := &http.Client{Transport: tr, Timeout: 10 * time.Second}

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+tokenConf.Value)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("K8s API error: %d", resp.StatusCode)
	}

	// 3. Parse JSON
	var migrationList MTVMigrationList
	body, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(body, &migrationList); err != nil {
		return 0, err
	}

	// Sort by Date (Newest First) to ensure we process the latest plan
	sort.Slice(migrationList.Items, func(i, j int) bool {
		return migrationList.Items[i].Metadata.CreationTimestamp.After(migrationList.Items[j].Metadata.CreationTimestamp)
	})

	updates := 0
	tx := database.DB.Begin()
	processedVMs := make(map[string]bool)

	// Generic System User for History
	var systemUser models.User
	if err := database.DB.Where("username = ?", "admin").First(&systemUser).Error; err != nil {
		systemUser.ID = 1
	}

	// 4. Update Loop
	for _, mig := range migrationList.Items {
		// Ignore very old migrations (> 30 days)
		if time.Since(mig.Metadata.CreationTimestamp) > 720*time.Hour {
			continue
		}

		for _, vmStatus := range mig.Status.VMs {
			// Deduplication: if VM was processed in a newer plan, skip it here
			if processedVMs[vmStatus.Name] {
				continue
			}

			var vm models.VM
			if err := tx.Where("hostname = ?", vmStatus.Name).First(&vm).Error; err != nil {
				continue // VM not in our DB
			}
			processedVMs[vm.Hostname] = true

			// --- BUSINESS LOGIC (PROCESS ORIENTED) ---

			newStatus := ""
			newNote := ""
			
			// Detect Technical Details (Errors/Cancelations)
			technicalDetail := ""
			
			// Check Error Object
			if vmStatus.Error != nil && len(vmStatus.Error.Reasons) > 0 {
				technicalDetail = vmStatus.Error.Reasons[0]
			}
			
			// Check Conditions (Canceled/Failed) if no specific error found yet
			if technicalDetail == "" {
				for _, c := range vmStatus.Conditions {
					if (c.Type == "Failed" || c.Type == "Canceled" || c.Type == "Cancelled") && c.Status == "True" {
						technicalDetail = fmt.Sprintf("%s: %s", c.Type, c.Message)
						break
					}
				}
			}

			// Fallback to Phase name if it looks like an error
			if technicalDetail == "" && (vmStatus.Phase == "Failed" || vmStatus.Phase == "Error" || vmStatus.Phase == "Canceled" || vmStatus.Phase == "Incomplete") {
				technicalDetail = fmt.Sprintf("Phase: %s", vmStatus.Phase)
			}

			// SCENARIO 1: SUCCESS
			if (vmStatus.Phase == "Completed" || vmStatus.Phase == "Succeeded") && vm.Status != "POS_CHECK" && vm.Status != "COMPLETED" {
				newStatus = "POS_CHECK"
				newNote = "Success: Migration finished in OpenShift."
			} else 
			// SCENARIO 2: START MIGRATION (Even if it fails immediately, it starts the KPI clock)
			// Matches: Running, Started, Copying, ConvertGuest, Failed, Canceled... anything that is not Success.
			if vm.Status != "MIGRATING" && vm.Status != "COMPLETED" && vm.Status != "POS_CHECK" && vm.Status != "ROLLBACK" && vm.Status != "FAILED" {
				newStatus = "MIGRATING"
				if technicalDetail != "" {
					newNote = fmt.Sprintf("⚠️ Started with Alert: %s", technicalDetail)
				} else {
					newNote = fmt.Sprintf("Auto-started by MTV (%s)", vmStatus.Phase)
				}
			} else 
			// SCENARIO 3: ALREADY MIGRATING, BUT A NEW ERROR OCCURRED
			if vm.Status == "MIGRATING" && technicalDetail != "" {
				// We do NOT change status (keep clock ticking), but we update the note to alert the user.
				alertNote := fmt.Sprintf("⚠️ Attention: %s", technicalDetail)
				
				// Only update if the note is different to avoid spamming DB
				if vm.LastNote != alertNote {
					vm.LastNote = alertNote
					tx.Save(&vm)
					log.Printf("⚠️ Updating error note for %s (Status remains MIGRATING)", vm.Hostname)
				}
			}

			// Apply Status Change (if any)
			if newStatus != "" {
				log.Printf("🔄 Status Change %s: %s -> %s", vm.Hostname, vm.Status, newStatus)
				
				history := models.VMHistory{
					VMID:            vm.ID,
					UserID:          systemUser.ID,
					OldStatus:       vm.Status,
					NewStatus:       newStatus,
					Note:            newNote,
					DurationSeconds: 0,
					CreatedAt:       time.Now(),
				}
				tx.Create(&history)

				vm.Status = newStatus
				vm.LastNote = newNote
				vm.UpdatedAt = time.Now()
				tx.Save(&vm)

				updates++
			}
		}
	}

	tx.Commit()
	return updates, nil
}

// --- BACKGROUND LOGIC ---

var (
	watcherMutex     sync.Mutex
	isWatcherRunning bool
)

func StartBackgroundSync() {
	watcherMutex.Lock()
	defer watcherMutex.Unlock()

	if isWatcherRunning {
		log.Println("ℹ️ [MTV Watcher] Routine already running.")
		return
	}

	var tokenConf models.AppConfig
	if err := database.DB.First(&tokenConf, "key = ?", "forklift_token").Error; err != nil || tokenConf.Value == "" {
		log.Println("⚠️ [MTV Watcher] Config not found. Watcher will NOT start.")
		return
	}

	isWatcherRunning = true

	intervalMinutes := 15
	if envVal := os.Getenv("SYNC_INTERVAL"); envVal != "" {
		if val, err := strconv.Atoi(envVal); err == nil && val > 0 {
			intervalMinutes = val
		}
	}

	log.Printf("🚀 [MTV Watcher] Starting automatic monitoring (Interval: %d min)", intervalMinutes)

	go func() {
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()

		runSyncSafe()

		for {
			select {
			case <-ticker.C:
				runSyncSafe()
			}
		}
	}()
}

func runSyncSafe() {
	log.Println("⏰ [MTV Watcher] Executing scheduled check...")
	updates, err := MonitorMigrations()
	if err != nil {
		log.Printf("❌ [MTV Watcher] Execution error: %v", err)
	} else if updates > 0 {
		log.Printf("✅ [MTV Watcher] Success: %d VMs updated.", updates)
	} else {
		log.Println("💤 [MTV Watcher] No changes detected.")
	}
}