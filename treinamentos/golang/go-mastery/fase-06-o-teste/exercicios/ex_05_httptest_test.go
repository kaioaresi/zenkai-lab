// Exercício 05 — HTTP Testing (ESQUELETO DE TESTES)
//
// TODO: Implemente os testes para o TaskHandler.
// Teste todos os status codes: 200, 201, 400, 404, 500
//
// Execute: go test -v ex_05_httptest.go ex_05_httptest_test.go

package main

import "testing"

// TODO: import "net/http", "net/http/httptest", "strings", "encoding/json"

func TestTaskHandler_ListEmpty(t *testing.T) {
	// TODO: GET /tasks em store vazio → 200, lista vazia
}

func TestTaskHandler_CreateTask(t *testing.T) {
	// TODO: POST /tasks com JSON válido → 201
	// Verificar que a resposta contém o task criado
}

func TestTaskHandler_CreateTask_InvalidJSON(t *testing.T) {
	// TODO: POST /tasks com JSON inválido → 400
}

func TestTaskHandler_CreateTask_MissingFields(t *testing.T) {
	// TODO: POST /tasks sem campos obrigatórios → 400
}

func TestTaskHandler_GetByID_Found(t *testing.T) {
	// TODO: Adicionar task no store, GET /tasks/{id} → 200
}

func TestTaskHandler_GetByID_NotFound(t *testing.T) {
	// TODO: GET /tasks/inexistente → 404
}

func TestTaskHandler_DeleteTask(t *testing.T) {
	// TODO: Adicionar task, DELETE /tasks/{id} → 200
	// Verificar que foi removido do store
}

func TestTaskHandler_DeleteTask_NotFound(t *testing.T) {
	// TODO: DELETE /tasks/inexistente → 404
}

func TestTaskHandler_InternalError(t *testing.T) {
	// TODO: Configurar store.simulateError = true
	// Qualquer request → 500
}

func TestTaskHandler_MethodNotAllowed(t *testing.T) {
	// TODO: PUT /tasks → 405
}
