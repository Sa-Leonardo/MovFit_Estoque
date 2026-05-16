package handlers_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"academia-estoque/backend/database"
	"academia-estoque/backend/handlers"
	"academia-estoque/backend/routes"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"
)

func TestFluxoEstoque(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db, err := sql.Open("sqlite", ":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("erro ao abrir sqlite em memoria: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		t.Fatalf("erro ao migrar banco: %v", err)
	}

	app := gin.New()
	routes.Register(app, handlers.NewAPI(db))

	produto := map[string]any{
		"nome":       "Whey Protein",
		"categoria":  "Suplementos",
		"quantidade": 10,
		"preco":      129.90,
		"fornecedor": "Fornecedor Local",
		"codigo":     "WHEY-001",
	}
	body, _ := json.Marshal(produto)
	response := perform(app, http.MethodPost, "/api/produtos", body)
	if response.Code != http.StatusCreated {
		t.Fatalf("esperava criar produto, status=%d body=%s", response.Code, response.Body.String())
	}

	var created map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatalf("erro ao ler resposta: %v", err)
	}
	produtoID := int64(created["id"].(float64))

	movimentacao := map[string]any{
		"produto_id": produtoID,
		"tipo":       "saida",
		"quantidade": 3,
		"observacao": "Venda no balcao",
	}
	body, _ = json.Marshal(movimentacao)
	response = perform(app, http.MethodPost, "/api/movimentacoes", body)
	if response.Code != http.StatusCreated {
		t.Fatalf("esperava registrar movimentacao, status=%d body=%s", response.Code, response.Body.String())
	}

	response = perform(app, http.MethodGet, "/api/dashboard", nil)
	if response.Code != http.StatusOK {
		t.Fatalf("esperava dashboard, status=%d body=%s", response.Code, response.Body.String())
	}
}

func perform(app http.Handler, method, path string, body []byte) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader([]byte{})
	} else {
		reader = bytes.NewReader(body)
	}

	request := httptest.NewRequest(method, path, reader)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	app.ServeHTTP(response, request)
	return response
}
