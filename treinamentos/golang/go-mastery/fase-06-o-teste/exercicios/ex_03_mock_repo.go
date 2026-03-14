// Exercício 03 — Mock Repository
// Dificuldade: Médio
//
// OBJETIVO:
// Criar um service + mock repository e testar 3 cenários:
// 1. Happy path: produto encontrado
// 2. Not found: produto não existe
// 3. Error: erro de banco de dados
//
// REQUISITOS:
// 1. Implementar ProductRepository interface
// 2. Implementar ProductService com lógica de negócio
// 3. Criar ex_03_mock_repo_test.go com MockProductRepository
// 4. Testar os 3 cenários acima
//
// Execute: go test -v ex_03_mock_repo.go ex_03_mock_repo_test.go

package main

import (
	"errors"
	"fmt"
)

// ============================================================
// Erros de domínio
// ============================================================
var (
	ErrProductNotFound = errors.New("produto não encontrado")
	ErrInvalidProduct  = errors.New("produto inválido")
)

// ============================================================
// Modelo
// ============================================================

type Product struct {
	ID       int
	Name     string
	Price    float64
	Quantity int
}

// ============================================================
// Interface do Repository — IMPLEMENTE ESTA INTERFACE
// ============================================================

type ProductRepository interface {
	// TODO: Defina os métodos da interface:
	// FindByID(id int) (*Product, error)
	// Save(product *Product) error
	// Delete(id int) error
}

// ============================================================
// ProductService — IMPLEMENTE ESTE SERVICE
// ============================================================

type ProductService struct {
	// TODO: Adicione o campo repo ProductRepository
}

// TODO: Implemente NewProductService(repo ProductRepository) *ProductService

// TODO: Implemente GetProduct(id int) (*Product, error)
// - Validar ID > 0
// - Chamar repo.FindByID
// - Retornar produto ou erro

// TODO: Implemente CreateProduct(name string, price float64) (*Product, error)
// - Validar name não vazio e price > 0
// - Criar produto e salvar via repo.Save
// - Retornar produto criado

// TODO: Implemente UpdatePrice(id int, newPrice float64) error
// - Buscar produto via repo.FindByID
// - Atualizar preço
// - Salvar via repo.Save

func main() {
	fmt.Println("=== Exercício 03 — Mock Repository ===")
	fmt.Println("1. Implemente a interface, service e seus métodos neste arquivo")
	fmt.Println("2. Crie ex_03_mock_repo_test.go com o MockProductRepository")
	fmt.Println("3. Teste happy path, not found e error scenarios")
	fmt.Println()
	fmt.Println("Execute: go test -v ex_03_mock_repo.go ex_03_mock_repo_test.go")
}
