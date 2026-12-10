package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"migration-tracker/internal/database"
	"migration-tracker/internal/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// Helper para configurar o roteador apenas para os testes de KB
func setupKBTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Configuração de Sessão (Mock)
	store := cookie.NewStore([]byte("test-secret-key"))
	r.Use(sessions.Sessions("mysession", store))

	// Registrar função json para templates (necessário para alguns templates)
	r.SetFuncMap(template.FuncMap{
		"json": func(v interface{}) template.JS {
			a, _ := json.Marshal(v)
			return template.JS(a)
		},
	})

	// Registra as rotas que vamos testar
	r.POST("/kb/save", SaveKnowledgeBase)
	r.GET("/kb", ShowKnowledgeBase)

	return r
}

// Teste 1: Criar um Novo Artigo na KB
func TestSaveKnowledgeBase_Create(t *testing.T) {
	// 1. Setup do Banco de Teste (SQLite em memória)
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	// 2. Criar um usuário para ser o autor
	user := createTestUser(db)

	// 3. Preparar o Router e a Requisição
	r := setupKBTestRouter()

	// Dados do formulário (simulando o submit do kb_form.html)
	form := url.Values{}
	form.Add("id", "0") // 0 ou vazio indica criação
	form.Add("title", "Erro de Teste Unitário")
	form.Add("severity", "HIGH")
	form.Add("description", "Descrição do erro para teste")
	form.Add("workaround", "Reiniciar o teste")
	form.Add("affected_vm", "vm-test-01")
	form.Add("support_case", "CASE-12345")

	req := httptest.NewRequest("POST", "/kb/save", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 4. Injetar Sessão (Login)
	cookies := createTestSessionWithCookies(r, user.ID, user.Username, user.Role)
	addSessionCookies(req, cookies)

	// 5. Executar
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// 6. Asserções (Verificações)

	// A) Deve redirecionar para a lista (/kb) após sucesso
	if w.Code != http.StatusFound {
		t.Errorf("Esperava status 302 (Redirect), recebeu %d", w.Code)
	}

	// B) Verificar se gravou no Banco de Dados
	var kb models.KnownProblem
	err := db.First(&kb).Error
	if err != nil {
		t.Fatalf("Falha ao buscar KB no banco: %v", err)
	}

	if kb.Title != "Erro de Teste Unitário" {
		t.Errorf("Título incorreto. Esperado: 'Erro de Teste Unitário', Recebido: '%s'", kb.Title)
	}
	if kb.CreatedByID != user.ID {
		t.Errorf("CreatedByID incorreto. Esperado: %d, Recebido: %d", user.ID, kb.CreatedByID)
	}

	// C) Verificar se gerou Histórico (Auditoria)
	var history models.KnownProblemHistory
	err = db.Where("known_problem_id = ?", kb.ID).First(&history).Error
	if err != nil {
		t.Fatalf("Histórico não foi criado: %v", err)
	}
	if history.ChangeType != "CREATE" {
		t.Errorf("Tipo de mudança incorreto. Esperado: CREATE, Recebido: %s", history.ChangeType)
	}
}

// Teste 2: Editar um Artigo Existente
func TestSaveKnowledgeBase_Update(t *testing.T) {
	// 1. Setup DB
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	user := createTestUser(db)
	r := setupKBTestRouter()

	// 2. Inserir um registro prévio manualmente
	existingKB := models.KnownProblem{
		Title:       "Erro Antigo",
		Severity:    "LOW",
		Description: "Desc antiga",
		CreatedByID: user.ID,
	}
	db.Create(&existingKB)

	// 3. Preparar requisição de Edição
	form := url.Values{}
	form.Add("id", fmt.Sprintf("%d", existingKB.ID)) // ID do registro existente
	form.Add("title", "Erro Atualizado via Teste")
	form.Add("severity", "CRITICAL") // Mudando severidade
	form.Add("description", "Desc antiga")

	req := httptest.NewRequest("POST", "/kb/save", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	cookies := createTestSessionWithCookies(r, user.ID, user.Username, user.Role)
	addSessionCookies(req, cookies)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// 4. Asserções
	if w.Code != http.StatusFound {
		t.Errorf("Esperava 302, recebeu %d", w.Code)
	}

	// Verificar atualização no banco
	var updatedKB models.KnownProblem
	db.First(&updatedKB, existingKB.ID)

	if updatedKB.Title != "Erro Atualizado via Teste" {
		t.Errorf("Título não foi atualizado no banco")
	}
	if updatedKB.Severity != "CRITICAL" {
		t.Errorf("Severidade não foi atualizada")
	}
	if updatedKB.UpdatedByID != user.ID {
		t.Errorf("UpdatedByID não foi registrado corretamente")
	}

	// Verificar Histórico (Deve ter um registro de UPDATE agora)
	var history models.KnownProblemHistory
	err := db.Where("known_problem_id = ? AND change_type = ?", existingKB.ID, "UPDATE").First(&history).Error
	if err != nil {
		t.Errorf("Registro de histórico UPDATE não encontrado: %v", err)
	}
}

// Teste 3: Listar (Apenas verifica se a página carrega sem erro 500)
func TestShowKnowledgeBase_Render(t *testing.T) {
	db := database.SetupTestDB(t)
	defer database.CleanupTestDB(t, db)
	database.SetTestDB(db)

	// Inserir dado para renderizar
	db.Create(&models.KnownProblem{Title: "Render Test", Severity: "LOW"})

	r := setupKBTestRouter()

	// Carregar templates reais é necessário para testar o handler ShowKnowledgeBase
	// Nota: Em testes unitários puros, costuma-se mockar o render, mas aqui estamos usando o gin engine real.
	// Assumindo que os templates estão em ../../templates/
	r.LoadHTMLGlob("../../templates/*")

	req := httptest.NewRequest("GET", "/kb", nil)
	// Sessão
	user := createTestUser(db)
	cookies := createTestSessionWithCookies(r, user.ID, user.Username, user.Role)
	addSessionCookies(req, cookies)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Esperava status 200 ao carregar a lista, recebeu %d", w.Code)
	}

	// Verifica se o título aparece no HTML retornado
	if !strings.Contains(w.Body.String(), "Render Test") {
		t.Errorf("O HTML retornado não contém o título do problema inserido")
	}
}
