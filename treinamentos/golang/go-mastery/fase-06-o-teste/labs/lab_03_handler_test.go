// Lab 03 — HTTP Testing: Testes com httptest
// Objetivo: Testar handlers HTTP sem levantar um servidor real
//
// httptest.NewRequest  → cria uma requisição fake
// httptest.NewRecorder → captura a resposta do handler
// httptest.NewServer   → levanta um servidor HTTP de teste temporário
//
// Execute: go test -v lab_03_handler.go lab_03_handler_test.go

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ============================================================
// 1. Testando HealthHandler com NewRecorder
// ============================================================
func TestHealthHandler(t *testing.T) {
	// Criar requisição fake
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	// Criar recorder que captura a resposta
	rr := httptest.NewRecorder()

	// Chamar o handler diretamente (sem servidor HTTP!)
	HealthHandler(rr, req)

	// Verificar status code
	if rr.Code != http.StatusOK {
		t.Errorf("Status = %d; esperado %d", rr.Code, http.StatusOK)
	}

	// Verificar Content-Type
	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q; esperado %q", contentType, "application/json")
	}

	// Verificar corpo da resposta
	var body map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("Erro ao decodificar JSON: %v", err)
	}

	if body["status"] != "ok" {
		t.Errorf("body.status = %q; esperado %q", body["status"], "ok")
	}

	t.Logf("Resposta: %+v", body)
}

// ============================================================
// 2. Testando ItemHandler — GET lista todos
// ============================================================
func TestItemHandler_ListAll(t *testing.T) {
	store := NewItemStore() // Store com dados iniciais

	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	rr := httptest.NewRecorder()

	handler := ItemHandler(store)
	handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Status = %d; esperado %d", rr.Code, http.StatusOK)
	}

	var items []Item
	if err := json.NewDecoder(rr.Body).Decode(&items); err != nil {
		t.Fatalf("Erro ao decodificar: %v", err)
	}

	if len(items) != 3 {
		t.Errorf("Retornou %d itens; esperado 3", len(items))
	}

	t.Logf("Itens retornados: %d", len(items))
}

// ============================================================
// 3. Testando ItemHandler — GET por ID (encontrado)
// ============================================================
func TestItemHandler_GetByID_Found(t *testing.T) {
	store := NewItemStore()

	req := httptest.NewRequest(http.MethodGet, "/items/1", nil)
	rr := httptest.NewRecorder()

	handler := ItemHandler(store)
	handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Status = %d; esperado %d", rr.Code, http.StatusOK)
	}

	var item Item
	if err := json.NewDecoder(rr.Body).Decode(&item); err != nil {
		t.Fatalf("Erro ao decodificar: %v", err)
	}

	if item.ID != "1" {
		t.Errorf("item.ID = %q; esperado %q", item.ID, "1")
	}

	if item.Name != "Teclado Mecânico" {
		t.Errorf("item.Name = %q; esperado %q", item.Name, "Teclado Mecânico")
	}

	t.Logf("Item encontrado: %+v", item)
}

// ============================================================
// 4. Testando ItemHandler — GET por ID (não encontrado → 404)
// ============================================================
func TestItemHandler_GetByID_NotFound(t *testing.T) {
	store := NewItemStore()

	req := httptest.NewRequest(http.MethodGet, "/items/999", nil)
	rr := httptest.NewRecorder()

	handler := ItemHandler(store)
	handler(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Status = %d; esperado %d", rr.Code, http.StatusNotFound)
	}

	var errResp ErrorResponse
	if err := json.NewDecoder(rr.Body).Decode(&errResp); err != nil {
		t.Fatalf("Erro ao decodificar: %v", err)
	}

	if errResp.Error != "not_found" {
		t.Errorf("error = %q; esperado %q", errResp.Error, "not_found")
	}

	t.Logf("Erro retornado (esperado): %+v", errResp)
}

// ============================================================
// 5. Testando ItemHandler — POST cria item (201)
// ============================================================
func TestItemHandler_CreateItem(t *testing.T) {
	store := NewItemStore()

	body := `{"id":"4","name":"Webcam HD","price":199.90}`
	req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler := ItemHandler(store)
	handler(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Status = %d; esperado %d", rr.Code, http.StatusCreated)
	}

	var item Item
	if err := json.NewDecoder(rr.Body).Decode(&item); err != nil {
		t.Fatalf("Erro ao decodificar: %v", err)
	}

	if item.ID != "4" {
		t.Errorf("item.ID = %q; esperado %q", item.ID, "4")
	}

	// Verificar que o item foi salvo no store
	saved, found := store.Get("4")
	if !found {
		t.Fatal("Item não foi salvo no store")
	}
	t.Logf("Item criado e salvo: %+v", saved)
}

// ============================================================
// 6. Testando ItemHandler — POST com JSON inválido (400)
// ============================================================
func TestItemHandler_CreateItem_InvalidJSON(t *testing.T) {
	store := NewItemStore()

	body := `{json inválido}`
	req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(body))
	rr := httptest.NewRecorder()

	handler := ItemHandler(store)
	handler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Status = %d; esperado %d", rr.Code, http.StatusBadRequest)
	}
}

// ============================================================
// 7. Testando ItemHandler — POST sem campos obrigatórios (400)
// ============================================================
func TestItemHandler_CreateItem_MissingFields(t *testing.T) {
	store := NewItemStore()

	body := `{"price":99.90}`
	req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(body))
	rr := httptest.NewRecorder()

	handler := ItemHandler(store)
	handler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Status = %d; esperado %d", rr.Code, http.StatusBadRequest)
	}

	var errResp ErrorResponse
	json.NewDecoder(rr.Body).Decode(&errResp)

	if errResp.Error != "validation_error" {
		t.Errorf("error = %q; esperado %q", errResp.Error, "validation_error")
	}
}

// ============================================================
// 8. Testando com httptest.NewServer — servidor HTTP temporário
// ============================================================
func TestItemHandler_WithServer(t *testing.T) {
	store := NewItemStore()

	// Cria um servidor HTTP real (em porta aleatória)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", HealthHandler)
	mux.HandleFunc("/items", ItemHandler(store))
	mux.HandleFunc("/items/", ItemHandler(store))

	server := httptest.NewServer(mux)
	defer server.Close() // Desliga o servidor ao final do teste

	t.Logf("Servidor de teste em: %s", server.URL)

	// Fazer requisição HTTP real para o servidor de teste
	resp, err := http.Get(server.URL + "/health")
	if err != nil {
		t.Fatalf("Erro na requisição: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Status = %d; esperado %d", resp.StatusCode, http.StatusOK)
	}

	var body map[string]string
	json.NewDecoder(resp.Body).Decode(&body)
	t.Logf("Resposta do servidor: %+v", body)
}

// ============================================================
// 9. Testando método não permitido (405)
// ============================================================
func TestItemHandler_MethodNotAllowed(t *testing.T) {
	store := NewItemStore()

	req := httptest.NewRequest(http.MethodDelete, "/items", nil)
	rr := httptest.NewRecorder()

	handler := ItemHandler(store)
	handler(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("Status = %d; esperado %d", rr.Code, http.StatusMethodNotAllowed)
	}
}
