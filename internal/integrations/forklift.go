package integrations

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"
)

// --- ESTRUTURAS DE DADOS ---

type ForkliftHost struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Cluster string `json:"cluster"`
}

type ForkliftVM struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	Host       string `json:"host"`
	CpuCount   int    `json:"cpuCount"`
	MemoryMB   int    `json:"memoryMB"`
	GuestName  string `json:"guestName"` // Ex: "Microsoft Windows Server 2019 (64-bit)"
	PowerState string `json:"powerState"`
}

type InventoryList[T any] struct {
	Items []T `json:"items"`
}

var client *http.Client

func init() {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client = &http.Client{Transport: tr, Timeout: 30 * time.Second}
}

// SyncFromForklift é a função principal
func SyncFromForklift() (int, error) {
	// 1. Carregar Configuração
	var urlConf, tokenConf models.AppConfig
	database.DB.First(&urlConf, "key = ?", "forklift_url")
	database.DB.First(&tokenConf, "key = ?", "forklift_token")

	if urlConf.Value == "" || tokenConf.Value == "" {
		return 0, fmt.Errorf("Forklift URL or Token not configured")
	}

	urlVMs := urlConf.Value
	urlHosts := strings.Replace(urlVMs, "/vms", "/hosts", 1)
	token := tokenConf.Value

	// 2. Criar Mapa de Hosts
	hostMap, err := getHostsMap(urlHosts, token)
	if err != nil {
		fmt.Printf("Warning: Host mapping failed (%v). Clusters will be generic.\n", err)
		hostMap = make(map[string]string)
	}

	// 3. Buscar VMs
	vmList, err := getVMs(urlVMs, token)
	if err != nil {
		return 0, err
	}

	// 4. Inserir no Banco
	countNew := 0
	tx := database.DB.Begin()

	for _, fVM := range vmList {
		if fVM.Name == "" { continue }

		// --- LÓGICA DE WAVE ---
		waveName := parseFolderFromPath(fVM.Path)
		if waveName == "" { waveName = "Backlog" }

		// --- LÓGICA DE CLUSTER ---
		clusterName := "Cluster-Indefinido"
		if hostID := fVM.Host; hostID != "" {
			if name, ok := hostMap[hostID]; ok {
				clusterName = name 
			} else {
				clusterName = hostID
			}
		}

		// --- MUDANÇA AQUI: NOVA LÓGICA WARM vs COLD ---
		guestName := strings.ToLower(fVM.GuestName)
		migrationType := "cold" // Começa como Cold por segurança

		// Regra: Linux e Windows Server recentes (2019/2022) vão como Warm
		if strings.Contains(guestName, "linux") || 
		   strings.Contains(guestName, "windows server 2019") || 
		   strings.Contains(guestName, "windows server 2022") {
			migrationType = "warm"
		}
		// ------------------------------------------------

		var vm models.VM
		if err := tx.Where("hostname = ?", fVM.Name).First(&vm).Error; err != nil {
			
			newVM := models.VM{
				Hostname:       fVM.Name,
				Cluster:        clusterName,
				Wave:           waveName,
				Status:         "PRE_CHECK",
				Type:           migrationType, // Usa a variável calculada acima
				EstimatedHours: calculateEstimation(fVM.MemoryMB), 
				LastNote:       fmt.Sprintf("Imported from MTV. CPU: %d, RAM: %dMB, OS: %s. (ID: %s)", fVM.CpuCount, fVM.MemoryMB, fVM.GuestName, fVM.ID),
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			}
			
			if err := tx.Create(&newVM).Error; err == nil {
				countNew++
			}
		}
	}

	tx.Commit()
	return countNew, nil
}

// --- FUNÇÕES AUXILIARES (IGUAIS AO ANTERIOR) ---

func getVMs(url, token string) ([]ForkliftVM, error) {
	body, err := doRequest(url, token)
	if err != nil { return nil, err }
	
	var list []ForkliftVM
	if err := json.Unmarshal(body, &list); err == nil && len(list) > 0 {
		return list, nil
	}
	var wrapper InventoryList[ForkliftVM]
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("VMs JSON error")
	}
	return wrapper.Items, nil
}

func getHostsMap(url, token string) (map[string]string, error) {
	body, err := doRequest(url, token)
	if err != nil { return nil, err }

	var wrapper InventoryList[ForkliftHost]
	var list []ForkliftHost
	finalList := []ForkliftHost{}

	if err := json.Unmarshal(body, &wrapper); err == nil && len(wrapper.Items) > 0 {
		finalList = wrapper.Items
	} else {
		json.Unmarshal(body, &list)
		finalList = list
	}

	result := make(map[string]string)
	for _, h := range finalList {
		result[h.ID] = h.Name
	}
	return result, nil
}

func doRequest(url, token string) ([]byte, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil { return nil, err }
	defer resp.Body.Close()
	if resp.StatusCode != 200 { return nil, fmt.Errorf("status %d", resp.StatusCode) }
	return io.ReadAll(resp.Body)
}

func parseFolderFromPath(path string) string {
	clean := strings.TrimPrefix(path, "/Datacenter/vm/")
	parts := strings.Split(clean, "/")
	if len(parts) > 1 { return parts[0] }
	return ""
}

func calculateEstimation(memMB int) float64 {
	base := 2.0
	extra := float64(memMB) / 4096.0 * 0.5
	return base + extra
}