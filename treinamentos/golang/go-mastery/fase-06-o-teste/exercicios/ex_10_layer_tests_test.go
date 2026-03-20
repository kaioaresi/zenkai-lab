// =============================================================================
// Exercício 10 — Testes por Camada (TODO: implemente)
// =============================================================================
//
// Implemente testes para as 3 camadas: Repository, Service e Handler.
//
// Execute: go test -v ex_10_layer_tests.go ex_10_layer_tests_test.go
// =============================================================================

package main

import (
	"testing"
)

// =============================================================================
// CAMADA 1: Testes de Repository (usando InMemoryTaskRepo como fake)
// =============================================================================

func TestRepo_Save_Success(t *testing.T) {
	// TODO: Criar repo, salvar task, verificar que FindByID retorna a task
	t.Skip("TODO: implemente")
}

func TestRepo_Save_Duplicate(t *testing.T) {
	// TODO: Salvar mesma task 2 vezes deve retornar erro na segunda
	t.Skip("TODO: implemente")
}

func TestRepo_List_FilterByStatus(t *testing.T) {
	// TODO: Salvar tasks com status diferentes, listar filtrando por status
	t.Skip("TODO: implemente")
}

func TestRepo_Update_NotFound(t *testing.T) {
	// TODO: Tentar atualizar task que não existe deve retornar erro
	t.Skip("TODO: implemente")
}

func TestRepo_Delete_Success(t *testing.T) {
	// TODO: Salvar, deletar, verificar que FindByID retorna erro
	t.Skip("TODO: implemente")
}

// =============================================================================
// CAMADA 2: Testes de Service (usando mocks do repository)
// =============================================================================

// TODO: Crie um MockTaskRepository para os testes de service
// Dica: implemente TaskRepository com funções configuráveis

func TestService_CreateTask_Success(t *testing.T) {
	// TODO: Criar task válida, verificar campos, verificar que repo.Save foi chamado
	t.Skip("TODO: implemente")
}

func TestService_CreateTask_Validation(t *testing.T) {
	// TODO: Table-driven test para validações:
	// - Título vazio
	// - Prioridade 0
	// - Prioridade 6
	// Verificar que repo.Save NÃO é chamado quando validação falha
	t.Skip("TODO: implemente")
}

func TestService_CompleteTask_Success(t *testing.T) {
	// TODO: Completar task open, verificar status e CompletedAt
	t.Skip("TODO: implemente")
}

func TestService_CompleteTask_AlreadyCompleted(t *testing.T) {
	// TODO: Tentar completar task já completa deve retornar erro
	t.Skip("TODO: implemente")
}

// =============================================================================
// CAMADA 3: Testes de Handler (usando httptest + mocks do service)
// =============================================================================

// TODO: Crie um MockTaskService para os testes de handler
// Dica: implemente TaskService com funções configuráveis

func TestHandler_Create_Success(t *testing.T) {
	// TODO: POST com body JSON válido
	// Verificar: status 201, Content-Type application/json, body contém task
	t.Skip("TODO: implemente")
}

func TestHandler_Create_InvalidBody(t *testing.T) {
	// TODO: POST com body inválido (não JSON)
	// Verificar: status 400
	t.Skip("TODO: implemente")
}

func TestHandler_Create_ValidationError(t *testing.T) {
	// TODO: POST com título vazio
	// Verificar: status 422, body contém mensagem de erro
	t.Skip("TODO: implemente")
}

func TestHandler_List_Success(t *testing.T) {
	// TODO: GET /tasks
	// Verificar: status 200, body contém array de tasks
	t.Skip("TODO: implemente")
}

func TestHandler_List_WithStatusFilter(t *testing.T) {
	// TODO: GET /tasks?status=open
	// Verificar: status 200, service recebeu filtro correto
	t.Skip("TODO: implemente")
}

func TestHandler_Complete_Success(t *testing.T) {
	// TODO: POST /tasks/complete?id=xxx
	// Verificar: status 200, body contém task com status completed
	t.Skip("TODO: implemente")
}

func TestHandler_Complete_MissingID(t *testing.T) {
	// TODO: POST /tasks/complete sem id
	// Verificar: status 400
	t.Skip("TODO: implemente")
}
