// Exercício 03 — Mock Repository (ESQUELETO DE TESTES)
//
// TODO: Implemente o MockProductRepository e os testes abaixo.
//
// Execute: go test -v ex_03_mock_repo.go ex_03_mock_repo_test.go

package main

import "testing"

// ============================================================
// MockProductRepository — implementação fake para testes
// ============================================================

// TODO: Implemente o mock
// type MockProductRepository struct {
//     products    map[int]*Product
//     findError   error
//     saveError   error
//     deleteError error
// }

// TODO: Implemente os métodos da interface ProductRepository

// ============================================================
// Testes
// ============================================================

func TestGetProduct_HappyPath(t *testing.T) {
	// TODO: Criar mock com produto, criar service, testar GetProduct
	// Verificar que retorna o produto correto sem erro
}

func TestGetProduct_NotFound(t *testing.T) {
	// TODO: Criar mock vazio, testar GetProduct com ID inexistente
	// Verificar que retorna ErrProductNotFound
}

func TestGetProduct_DatabaseError(t *testing.T) {
	// TODO: Criar mock com findError configurado
	// Verificar que o erro é propagado corretamente
}

func TestCreateProduct_Success(t *testing.T) {
	// TODO: Criar mock, testar CreateProduct com dados válidos
	// Verificar que o produto foi criado e salvo
}

func TestCreateProduct_InvalidData(t *testing.T) {
	// TODO: Testar CreateProduct com name vazio e price negativo
	// Verificar que retorna ErrInvalidProduct
}

func TestUpdatePrice_Success(t *testing.T) {
	// TODO: Criar mock com produto, testar UpdatePrice
	// Verificar que o preço foi atualizado
}
