package handlers

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// ShowKnowledgeBase - Lists known problems
func ShowKnowledgeBase(c *gin.Context) {
	session := sessions.Default(c)

	var problems []models.KnownProblem
	database.DB.Preload("CreatedBy").Order("updated_at desc").Find(&problems)

	c.HTML(http.StatusOK, "kb_list.html", gin.H{
		"ActivePage": "kb",
		"Problems":   problems,
		"Username":   session.Get("username"),
		"Role":       session.Get("role"),
	})
}

// EditKnowledgeBase - Opens the form (New or Edit)
func EditKnowledgeBase(c *gin.Context) {
	session := sessions.Default(c)
	id := c.Param("id")

	var problem models.KnownProblem
	isNew := true

	if id != "new" {
		if err := database.DB.Preload("CreatedBy").First(&problem, id).Error; err == nil {
			isNew = false
		}
	}

	var history []models.KnownProblemHistory
	if !isNew {
		database.DB.Preload("User").Where("known_problem_id = ?", problem.ID).Order("created_at desc").Find(&history)
	}

	c.HTML(http.StatusOK, "kb_form.html", gin.H{
		"ActivePage": "kb",
		"Problem":    problem,
		"IsNew":      isNew,
		"History":    history,
		"Username":   session.Get("username"),
		"Role":       session.Get("role"),
	})
}

// SaveKnowledgeBase - Saves (Create or Update)
func SaveKnowledgeBase(c *gin.Context) {
	session := sessions.Default(c)
	userID := session.Get("user_id").(uint)

	idStr := c.PostForm("id")
	title := c.PostForm("title")
	severity := c.PostForm("severity")
	affectedVM := c.PostForm("affected_vm")
	supportCase := c.PostForm("support_case")
	description := c.PostForm("description")
	workaround := c.PostForm("workaround")

	var problem models.KnownProblem
	var changeType string

	if idStr != "" && idStr != "0" {
		if err := database.DB.First(&problem, idStr).Error; err != nil {
			c.Redirect(http.StatusFound, "/kb")
			return
		}
		changeType = "UPDATE"
	} else {
		problem.CreatedByID = userID
		changeType = "CREATE"
	}

	if problem.CreatedByID == 0 {
		problem.CreatedByID = userID
	}

	problem.Title = title
	problem.Severity = severity
	problem.AffectedVM = affectedVM
	problem.SupportCase = supportCase
	problem.Description = description
	problem.Workaround = workaround
	problem.UpdatedByID = userID

	if err := database.DB.Save(&problem).Error; err != nil {
		fmt.Printf("❌ Error saving KB: %v\n", err)
	}

	database.DB.Create(&models.KnownProblemHistory{
		KnownProblemID: problem.ID,
		UserID:         userID,
		ChangeType:     changeType,
		CreatedAt:      time.Now(),
	})

	c.Redirect(http.StatusFound, "/kb")
}

// ImportKnowledgeBase - Receives file and processes it
func ImportKnowledgeBase(c *gin.Context) {
	session := sessions.Default(c)
	userID := session.Get("user_id").(uint)

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		renderError(c, "Error uploading file. Please try again.")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".md" && ext != ".adoc" {
		renderError(c, "Invalid format! Only .md or .adoc files are accepted.")
		return
	}

	buf := new(strings.Builder)
	_, err = io.Copy(buf, file)
	if err != nil {
		renderError(c, "Error reading file content.")
		return
	}

	// CHAMA O PARSER (que agora tem logs)
	kb, err := parseKBFile(buf.String(), ext)
	if err != nil {
		// Loga o erro no terminal também
		fmt.Printf("❌ [IMPORT ERROR] Validation Failed: %v\n", err)
		renderError(c, fmt.Sprintf("Validation Error: %s", err.Error()))
		return
	}

	problem := models.KnownProblem{
		Title:       limitString(kb.Title, 255),
		Severity:    limitString(strings.ToUpper(kb.Severity), 50),
		AffectedVM:  limitString(kb.AffectedVM, 255),
		SupportCase: limitString(kb.SupportCase, 255),
		Description: kb.Description,
		Workaround:  kb.Solution,
		CreatedByID: userID,
		UpdatedByID: userID,
	}

	if err := database.DB.Create(&problem).Error; err != nil {
		fmt.Printf("❌ [DB ERROR] %v\n", err)
		renderError(c, fmt.Sprintf("Database Error: %v", err))
		return
	}

	database.DB.Create(&models.KnownProblemHistory{
		KnownProblemID: problem.ID,
		UserID:         userID,
		ChangeType:     "IMPORT",
		CreatedAt:      time.Now(),
	})

	fmt.Println("✅ Import Successful!")
	c.Redirect(http.StatusFound, "/kb")
}

// --- DEBUGGING PARSER ---

type parsedKB struct {
	Title       string
	Severity    string
	AffectedVM  string
	SupportCase string
	Description string
	Solution    string
}

func parseKBFile(content, ext string) (*parsedKB, error) {
	// 1. Limpeza Crítica: Remove BOM e Windows Line Endings (\r)
	content = strings.ReplaceAll(content, "\uFEFF", "")
	content = strings.ReplaceAll(content, "\r", "") // Remove CR para evitar falha no TrimSpace

	fmt.Println("\n--- STARTING IMPORT PARSER ---")
	fmt.Printf("File Type: %s\n", ext)
	
	scanner := bufio.NewScanner(strings.NewReader(content))
	result := &parsedKB{}
	var currentSection string

	filled := map[string]bool{
		"TITLE": false, "SEVERITY": false, "AFFECTED": false,
		"SUPPORT_CASE": false, "DESCRIPTION": false, "SOLUTION": false,
	}

	lineCount := 0
	for scanner.Scan() {
		lineCount++
		rawLine := scanner.Text()
		line := strings.TrimSpace(rawLine) // Remove espaços das pontas

		// Debug: Mostra exatamente o que está sendo lido
		// %q coloca aspas e mostra caracteres de escape
		// fmt.Printf("[%03d] Reading: %q\n", lineCount, line)

		if line == "" {
			continue
		}

		isHeader := false

		// Verifica cabeçalhos
		if (ext == ".md" && strings.HasPrefix(line, "#")) || (ext == ".adoc" && strings.HasPrefix(line, "=")) {
			
			// Remove #, = e qualquer espaço ou tabulação extra
			cleanHeader := strings.TrimLeft(line, "#= \t")
			cleanHeader = strings.TrimSpace(cleanHeader)
			cleanHeaderUpper := strings.ToUpper(cleanHeader)

			fmt.Printf("[%03d] Header Candidate detected: %q -> Normalized: %q\n", lineCount, line, cleanHeaderUpper)

			switch cleanHeaderUpper {
			case "ISSUE TITLE":
				currentSection = "TITLE"
				isHeader = true
			case "SEVERITY":
				currentSection = "SEVERITY"
				isHeader = true
			case "AFFECTED":
				currentSection = "AFFECTED"
				isHeader = true
			case "SUPPORT_CASE":
				currentSection = "SUPPORT_CASE"
				isHeader = true
			case "DESCRIPTION":
				currentSection = "DESCRIPTION"
				isHeader = true
			case "SOLUTION":
				currentSection = "SOLUTION"
				isHeader = true
			default:
				fmt.Printf("      ⚠️  Header ignored (Unknown): %q\n", cleanHeaderUpper)
			}
		}

		if isHeader {
			fmt.Printf("      ✅ Switched Section to: %s\n", currentSection)
			continue
		}

		if currentSection == "" {
			fmt.Printf("      ⚠️  Skipping line (No section active): %q\n", line)
			continue
		}

		// Adiciona conteúdo
		switch currentSection {
		case "TITLE":
			if result.Title == "" { result.Title = line } else { result.Title += " " + line }
			filled["TITLE"] = true
		case "SEVERITY":
			result.Severity = line
			filled["SEVERITY"] = true
		case "AFFECTED":
			result.AffectedVM = line
			filled["AFFECTED"] = true
		case "SUPPORT_CASE":
			result.SupportCase = line
			filled["SUPPORT_CASE"] = true
		case "DESCRIPTION":
			result.Description += line + "\n"
			filled["DESCRIPTION"] = true
		case "SOLUTION":
			result.Solution += line + "\n"
			filled["SOLUTION"] = true
		}
	}

	// Validação
	missing := []string{}
	fmt.Println("--- FIELD STATUS ---")
	for k, v := range filled {
		status := "MISSING"
		if v { status = "OK" }
		fmt.Printf("   %s: %s\n", k, status)
		
		// Lógica específica para required
		if !v {
			// AFFECTED aceita vazio, mas precisa do header
			if k == "AFFECTED" {
				if result.AffectedVM == "" { result.AffectedVM = "-" }
			} else {
				missing = append(missing, k)
			}
		} else {
			// Se flag true mas string vazia (exceto affected)
			if k == "TITLE" && result.Title == "" { missing = append(missing, "TITLE (Empty)") }
			if k == "SEVERITY" && result.Severity == "" { missing = append(missing, "SEVERITY (Empty)") }
		}
	}

	// Tratamento especial para AFFECTED se ele não foi encontrado no map (Header faltando)
	if !filled["AFFECTED"] {
		missing = append(missing, "AFFECTED (Header Missing)")
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("Missing required fields: %s", strings.Join(missing, ", "))
	}

	// Clean final strings
	result.Title = strings.TrimSpace(result.Title)
	result.Severity = strings.TrimSpace(result.Severity)
	result.AffectedVM = strings.TrimSpace(result.AffectedVM)
	result.SupportCase = strings.TrimSpace(result.SupportCase)
	result.Description = strings.TrimSpace(result.Description)
	result.Solution = strings.TrimSpace(result.Solution)

	return result, nil
}

func limitString(s string, max int) string {
	if len(s) > max {
		return s[:max]
	}
	return s
}

func renderError(c *gin.Context, msg string) {
	session := sessions.Default(c)
	var problems []models.KnownProblem
	database.DB.Preload("CreatedBy").Order("updated_at desc").Find(&problems)

	c.HTML(http.StatusBadRequest, "kb_list.html", gin.H{
		"ActivePage": "kb",
		"Problems":   problems,
		"Username":   session.Get("username"),
		"Role":       session.Get("role"),
		"Error":      msg,
	})
}

// SearchKnowledgeBase - API JSON para o autocomplete
func SearchKnowledgeBase(c *gin.Context) {
    query := c.Query("q") // Pega o que o usuário digitou (?q=...)

    // Se for muito curto, não busca
    if len(query) < 3 {
        c.JSON(http.StatusOK, []interface{}{})
        return
    }

    var results []models.KnownProblem
    // Busca parcial (ILIKE é case-insensitive no Postgres)
    // Limita a 5 resultados para não poluir a tela
    database.DB.Select("id, title").
        Where("title ILIKE ?", "%"+query+"%").
        Limit(5).
        Find(&results)

    c.JSON(http.StatusOK, results)
}

// ExportKnowledgeBase - Gera um arquivo .adoc com todos os artigos
func ExportKnowledgeBase(c *gin.Context) {
	// Define o nome do arquivo (kb_export_DATA.adoc)
	filename := fmt.Sprintf("kb_export_%s.adoc", time.Now().Format("20060102_1504"))

	// Configura headers para forçar o download como arquivo de texto/adoc
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Type", "text/asciidoc")

	// Busca todos os problemas
	var problems []models.KnownProblem
	database.DB.Preload("CreatedBy").Order("id asc").Find(&problems)

	// Cabeçalho Geral do Documento
	fmt.Fprintf(c.Writer, "= Knowledge Base Export\n")
	fmt.Fprintf(c.Writer, ":toc:\n")
	fmt.Fprintf(c.Writer, ":sectnums:\n")
	fmt.Fprintf(c.Writer, "Generated at: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(c.Writer, "<<<\n\n") // Quebra de página inicial

	// Loop para escrever cada artigo
	for _, p := range problems {
		// Formatação compatível com o Importador e legível
		// O separador "<<<" cria uma quebra de página no AsciiDoc

		fmt.Fprintf(c.Writer, "= ISSUE TITLE\n%s\n\n", p.Title)
		
		fmt.Fprintf(c.Writer, "== SEVERITY\n%s\n\n", p.Severity)
		
		// Trata campo vazio
		affected := p.AffectedVM
		if affected == "" { affected = "-" }
		fmt.Fprintf(c.Writer, "== AFFECTED\n%s\n\n", affected)
		
		// Trata campo vazio
		supportCase := p.SupportCase
		if supportCase == "" { supportCase = "-" }
		fmt.Fprintf(c.Writer, "== SUPPORT_CASE\n%s\n\n", supportCase)
		
		fmt.Fprintf(c.Writer, "== DESCRIPTION\n%s\n\n", p.Description)
		
		fmt.Fprintf(c.Writer, "== SOLUTION\n%s\n\n", p.Workaround)

		fmt.Fprintf(c.Writer, "Created by: %s | Updated: %s\n", 
			p.CreatedBy.Username, 
			p.UpdatedAt.Format("2006-01-02"),
		)
		
		// Adiciona separador/quebra de página entre artigos
		fmt.Fprintf(c.Writer, "\n<<<\n\n") 
	}
}