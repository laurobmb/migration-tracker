package integrations

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"migration-tracker/internal/database"
	"migration-tracker/internal/models"
)

func SendTeamsNotification(title, message string) error {
	var urlConf models.AppConfig
	database.DB.First(&urlConf, "key = ?", "teams_webhook_url")

	if urlConf.Value == "" {
		return fmt.Errorf("Teams URL is not configured")
	}

	// Payload básico do Teams (Adaptive Card é melhor, mas MessageCard é mais simples para começar)
	payload := map[string]interface{}{
		"@type":      "MessageCard",
		"@context":   "http://schema.org/extensions",
		"themeColor": "0076D7",
		"summary":    title,
		"sections": []map[string]string{
			{
				"activityTitle": title,
				"activitySubtitle": "Migration Tracker Alert",
				"text": message,
			},
		},
	}
	jsonPayload, _ := json.Marshal(payload)

	resp, err := http.Post(urlConf.Value, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("error sending to Teams: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("teams returned status: %d", resp.StatusCode)
	}
	return nil
}