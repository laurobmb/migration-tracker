package integrations

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/smtp"
	"net/textproto"
	"strings"
	"encoding/base64"
	"mime"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"
)

// SendEmailNotification envia e-mail simples (texto/html)
func SendEmailNotification(subject, body string) error {
	configs := []string{"smtp_host", "smtp_port", "smtp_user", "smtp_pass", "email_from", "email_to"}
	confMap := make(map[string]string)
	for _, key := range configs {
		var c models.AppConfig
		database.DB.First(&c, "key = ?", key)
		confMap[key] = c.Value
	}

	if confMap["smtp_host"] == "" || confMap["email_to"] == "" {
		return fmt.Errorf("SMTP not configured")
	}

	auth := smtp.PlainAuth("", confMap["smtp_user"], confMap["smtp_pass"], confMap["smtp_host"])
	addr := fmt.Sprintf("%s:%s", confMap["smtp_host"], confMap["smtp_port"])

	// Header MIME simples
	headers := "MIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=\"UTF-8\"\r\n" +
		fmt.Sprintf("To: %s\r\nSubject: %s\r\n\r\n%s", confMap["email_to"], subject, body)

	return smtp.SendMail(addr, auth, confMap["email_from"], []string{confMap["email_to"]}, []byte(headers))
}

// SendEmailNotificationWithRecipient envia e-mail simples para um destinatário específico
func SendEmailNotificationWithRecipient(subject, body, toEmail string) error {
	return SendEmailWithCharts(subject, body, toEmail, nil)
}


func SendEmailWithCharts(subject, bodyHTML, toEmail string, images map[string]string) error {
	// 1. Configurações
	configs := []string{"smtp_host", "smtp_port", "smtp_user", "smtp_pass", "email_from"}
	confMap := make(map[string]string)
	
	for _, key := range configs {
		var c models.AppConfig
		database.DB.Where("key = ?", key).First(&c)
		confMap[key] = c.Value
	}

	if confMap["smtp_host"] == "" {
		return fmt.Errorf("SMTP Host not configured")
	}

	// 2. Buffer e Writer
	buf := new(bytes.Buffer)
	writer := multipart.NewWriter(buf)

	// 3. Cabeçalhos Principais
	headers := make(map[string]string)
	headers["From"] = confMap["email_from"]
	headers["To"] = toEmail
	
	// CORREÇÃO 1: Codifica o Assunto para aceitar Emojis (RFC 2047)
	headers["Subject"] = mime.QEncoding.Encode("utf-8", subject)
	
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = fmt.Sprintf("multipart/related; boundary=\"%s\"", writer.Boundary())

	for k, v := range headers {
		fmt.Fprintf(buf, "%s: %s\r\n", k, v)
	}
	fmt.Fprintf(buf, "\r\n")

	// 4. Parte HTML (CORREÇÃO 2: Enviar como Base64)
	// Isso evita qualquer problema de codificação de caracteres estranhos.
	htmlHeader := textproto.MIMEHeader{}
	htmlHeader.Set("Content-Type", "text/html; charset=UTF-8")
	htmlHeader.Set("Content-Transfer-Encoding", "base64")
	
	htmlPart, _ := writer.CreatePart(htmlHeader)
	
	// Codifica o HTML inteiro para Base64 e quebra as linhas
	htmlBase64 := base64.StdEncoding.EncodeToString([]byte(bodyHTML))
	htmlPart.Write([]byte(wrapBase64(htmlBase64)))

	// 5. Parte Imagens (Base64)
	if images != nil {
		for cid, b64Data := range images {
			cleanData := b64Data
			if idx := strings.Index(b64Data, ","); idx != -1 {
				cleanData = b64Data[idx+1:]
			}
			
			// Remove sujeira
			cleanData = strings.ReplaceAll(cleanData, "\n", "")
			cleanData = strings.ReplaceAll(cleanData, "\r", "")

			imgHeader := textproto.MIMEHeader{
				"Content-Type":              {"image/png"},
				"Content-Transfer-Encoding": {"base64"},
				"Content-ID":                {fmt.Sprintf("<%s>", cid)},
				"Content-Disposition":       {"inline; filename=\"" + cid + ".png\""},
			}
			
			imgPart, _ := writer.CreatePart(imgHeader)
			imgPart.Write([]byte(wrapBase64(cleanData)))
		}
	}

	writer.Close()

	// 6. Envio
	auth := smtp.PlainAuth("", confMap["smtp_user"], confMap["smtp_pass"], confMap["smtp_host"])
	addr := fmt.Sprintf("%s:%s", confMap["smtp_host"], confMap["smtp_port"])

	return smtp.SendMail(addr, auth, confMap["email_from"], []string{toEmail}, buf.Bytes())
}

// Helper: Quebra o Base64 em linhas de 76 caracteres
func wrapBase64(s string) string {
	const lineLimit = 76
	if len(s) <= lineLimit {
		return s
	}
	var result strings.Builder
	for len(s) > 0 {
		if len(s) > lineLimit {
			result.WriteString(s[:lineLimit])
			result.WriteString("\r\n")
			s = s[lineLimit:]
		} else {
			result.WriteString(s)
			s = ""
		}
	}
	return result.String()
}