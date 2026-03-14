// Lab 01 — Repository Pattern com Interface Segregation Principle (ISP)
// Objetivo: Criar interfaces pequenas e focadas, compor em interface maior,
// e mostrar como handlers dependem apenas das interfaces que precisam.
//
// Execute: go run lab_01_repository.go

package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ============================================================
// 1. DOMAIN — Modelo de domínio
// ============================================================

// Product é o modelo de domínio
type Product struct {
	ID        string
	Name      string
	Price     float64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Domain errors
var (
	ErrProductNotFound = errors.New("product not found")
	ErrInvalidProduct  = errors.New("invalid product data")
)

// ============================================================
// 2. INTERFACES SEGREGADAS (ISP) — Cada uma com responsabilidade mínima
// ============================================================

// Reader define operações de leitura
// Um handler de listagem só precisa disso
type Reader interface {
	FindByID(ctx context.Context, id string) (*Product, error)
	FindAll(ctx context.Context) ([]*Product, error)
}

// Writer define operações de escrita
// Um handler de criação/atualização só precisa disso
type Writer interface {
	Save(ctx context.Context, product *Product) error
	Update(ctx context.Context, product *Product) error
}

// Deleter define operações de exclusão
// Um handler de admin pode precisar disso
type Deleter interface {
	Delete(ctx context.Context, id string) error
}

// Repository é a interface COMPOSTA — para quem precisa de tudo
// Segue o padrão do infra-vision-analyzer: ScanStore = ScanRepository + ResourceRepository + FindingRepository
type Repository interface {
	Reader
	Writer
	Deleter
}

// ============================================================
// 3. IMPLEMENTAÇÃO IN-MEMORY com sync.RWMutex
// ============================================================

// memoryStore implementa Repository (e portanto Reader, Writer, Deleter)
type memoryStore struct {
	mu       sync.RWMutex
	products map[string]*Product
}

func NewMemoryStore() Repository {
	return &memoryStore{
		products: make(map[string]*Product),
	}
}

func (s *memoryStore) FindByID(_ context.Context, id string) (*Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.products[id]
	if !ok {
		return nil, ErrProductNotFound
	}
	// Retorna cópia para evitar data race
	copy := *p
	return &copy, nil
}

func (s *memoryStore) FindAll(_ context.Context) ([]*Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Product, 0, len(s.products))
	for _, p := range s.products {
		copy := *p
		result = append(result, &copy)
	}
	return result, nil
}

func (s *memoryStore) Save(_ context.Context, product *Product) error {
	if product.ID == "" || product.Name == "" {
		return ErrInvalidProduct
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	product.CreatedAt = time.Now()
	product.UpdatedAt = product.CreatedAt
	s.products[product.ID] = product
	return nil
}

func (s *memoryStore) Update(_ context.Context, product *Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.products[product.ID]; !ok {
		return ErrProductNotFound
	}

	product.UpdatedAt = time.Now()
	s.products[product.ID] = product
	return nil
}

func (s *memoryStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.products[id]; !ok {
		return ErrProductNotFound
	}
	delete(s.products, id)
	return nil
}

// ============================================================
// 4. HANDLERS — Cada um depende apenas da interface que precisa
// ============================================================

// ListHandler depende APENAS de Reader (não sabe deletar, não sabe salvar)
type ListHandler struct {
	reader Reader
}

func NewListHandler(r Reader) *ListHandler {
	return &ListHandler{reader: r}
}

func (h *ListHandler) HandleList() {
	ctx := context.Background()
	products, err := h.reader.FindAll(ctx)
	if err != nil {
		fmt.Printf("  ERRO ao listar: %v\n", err)
		return
	}

	if len(products) == 0 {
		fmt.Println("  Nenhum produto encontrado")
		return
	}

	for _, p := range products {
		fmt.Printf("  [%s] %s — R$ %.2f\n", p.ID, p.Name, p.Price)
	}
}

func (h *ListHandler) HandleGet(id string) {
	ctx := context.Background()
	p, err := h.reader.FindByID(ctx, id)
	if err != nil {
		fmt.Printf("  ERRO: %v\n", err)
		return
	}
	fmt.Printf("  Encontrado: [%s] %s — R$ %.2f\n", p.ID, p.Name, p.Price)
}

// CreateHandler depende APENAS de Writer
type CreateHandler struct {
	writer Writer
}

func NewCreateHandler(w Writer) *CreateHandler {
	return &CreateHandler{writer: w}
}

func (h *CreateHandler) HandleCreate(id, name string, price float64) {
	ctx := context.Background()
	product := &Product{ID: id, Name: name, Price: price}

	if err := h.writer.Save(ctx, product); err != nil {
		fmt.Printf("  ERRO ao criar: %v\n", err)
		return
	}
	fmt.Printf("  Criado: [%s] %s — R$ %.2f\n", id, name, price)
}

// AdminHandler depende de Deleter (e poderia depender de Reader + Deleter)
type AdminHandler struct {
	deleter Deleter
}

func NewAdminHandler(d Deleter) *AdminHandler {
	return &AdminHandler{deleter: d}
}

func (h *AdminHandler) HandleDelete(id string) {
	ctx := context.Background()
	if err := h.deleter.Delete(ctx, id); err != nil {
		fmt.Printf("  ERRO ao deletar: %v\n", err)
		return
	}
	fmt.Printf("  Deletado: %s\n", id)
}

// ============================================================
// 5. COMPOSIÇÃO — Tudo junto
// ============================================================

func main() {
	fmt.Println("=== Repository Pattern com ISP ===\n")

	// Uma única implementação satisfaz TODAS as interfaces
	store := NewMemoryStore()

	// Cada handler recebe APENAS o que precisa
	// O compilador garante que ListHandler não pode deletar!
	listHandler := NewListHandler(store)     // Recebe como Reader
	createHandler := NewCreateHandler(store) // Recebe como Writer
	adminHandler := NewAdminHandler(store)   // Recebe como Deleter

	fmt.Println("--- Criando Produtos ---")
	createHandler.HandleCreate("p1", "Go Programming Language", 159.90)
	createHandler.HandleCreate("p2", "Domain-Driven Design", 189.90)
	createHandler.HandleCreate("p3", "Clean Architecture", 129.90)
	createHandler.HandleCreate("", "", 0) // Deve dar erro

	fmt.Println("\n--- Listando Produtos ---")
	listHandler.HandleList()

	fmt.Println("\n--- Buscando Produto ---")
	listHandler.HandleGet("p2")
	listHandler.HandleGet("p99") // Nao existe

	fmt.Println("\n--- Deletando Produto ---")
	adminHandler.HandleDelete("p2")
	adminHandler.HandleDelete("p99") // Nao existe

	fmt.Println("\n--- Listando Novamente ---")
	listHandler.HandleList()

	fmt.Println("\n" + "---------------------------------------------")
	fmt.Println("PONTO CHAVE — Interface Segregation Principle:")
	fmt.Println("  Reader      — FindByID, FindAll")
	fmt.Println("  Writer      — Save, Update")
	fmt.Println("  Deleter     — Delete")
	fmt.Println("  Repository  — Reader + Writer + Deleter (composta)")
	fmt.Println("")
	fmt.Println("  ListHandler   depende de Reader  (nao pode deletar)")
	fmt.Println("  CreateHandler depende de Writer  (nao pode ler)")
	fmt.Println("  AdminHandler  depende de Deleter (nao pode criar)")
	fmt.Println("  O compilador GARANTE essas restricoes!")
}
