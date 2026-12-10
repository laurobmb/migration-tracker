package integrations

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"migration-tracker/internal/database"
	"migration-tracker/internal/models"
)

func SendSlackNotification(message string) error {
	var urlConf models.AppConfig
	database.DB.First(&urlConf, "key = ?", "slack_webhook_url")

	if urlConf.Value == "" {
		return fmt.Errorf("Slack URL is not configured")
		}

	payload := map[string]string{"text": message}
	jsonPayload, _ := json.Marshal(payload)

	resp, err := http.Post(urlConf.Value, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("error sending to Slack: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("slack returned status: %d", resp.StatusCode)
	}
	return nil
}