// =============================================================================
// Lab 05 — Google Wire: DI com Code Generation
// =============================================================================
//
// Neste lab você vai entender como Wire funciona.
// Wire gera código em compile-time — sem reflection, sem magic.
//
// Instalação:
//   go install github.com/google/wire/cmd/wire@latest
//
// Nota: Este lab demonstra o PADRÃO. Para executar wire de verdade,
// você precisa criar um módulo Go separado com go.mod.
//
// Execute: go run lab_05_wire.go
// =============================================================================

package main

import "fmt"

// =============================================================================
// Camada 1: Dependências base
// =============================================================================

type DatabaseConfig struct {
	DSN string
}

type Database struct {
	config DatabaseConfig
}

// Provider: cria Database a partir de Config
func NewDatabase(cfg DatabaseConfig) (*Database, error) {
	fmt.Printf("  [Wire] Criando Database com DSN: %s\n", cfg.DSN)
	return &Database{config: cfg}, nil
}

// =============================================================================
// Camada 2: Repository (depende de Database)
// =============================================================================

type UserRepository struct {
	db *Database
}

// Provider: cria UserRepository a partir de Database
func NewUserRepository(db *Database) *UserRepository {
	fmt.Println("  [Wire] Criando UserRepository")
	return &UserRepository{db: db}
}

func (r *UserRepository) FindAll() []string {
	return []string{"alice", "bob", "charlie"}
}

// =============================================================================
// Camada 3: Service (depende de Repository)
// =============================================================================

type UserService struct {
	repo *UserRepository
}

// Provider: cria UserService a partir de UserRepository
func NewUserService(repo *UserRepository) *UserService {
	fmt.Println("  [Wire] Criando UserService")
	return &UserService{repo: repo}
}

func (s *UserService) ListUsers() []string {
	return s.repo.FindAll()
}

// =============================================================================
// Camada 4: Handler (depende de Service)
// =============================================================================

type UserHandler struct {
	svc *UserService
}

// Provider: cria UserHandler a partir de UserService
func NewUserHandler(svc *UserService) *UserHandler {
	fmt.Println("  [Wire] Criando UserHandler")
	return &UserHandler{svc: svc}
}

func (h *UserHandler) HandleList() {
	users := h.svc.ListUsers()
	fmt.Printf("  Usuários: %v\n", users)
}

// =============================================================================
// App (tudo junto)
// =============================================================================

type App struct {
	handler *UserHandler
}

func NewApp(handler *UserHandler) *App {
	fmt.Println("  [Wire] Criando App")
	return &App{handler: handler}
}

func (a *App) Run() {
	a.handler.HandleList()
}

// =============================================================================
// O que Wire geraria (wire_gen.go)
// =============================================================================

// Em um projeto real, você criaria wire.go com:
//
//   //go:build wireinject
//
//   func InitializeApp(cfg DatabaseConfig) (*App, error) {
//       wire.Build(NewDatabase, NewUserRepository, NewUserService, NewUserHandler, NewApp)
//       return nil, nil
//   }
//
// E rodaria: wire ./...
//
// Wire geraria automaticamente a função abaixo:

func InitializeApp(cfg DatabaseConfig) (*App, error) {
	// Wire resolve o grafo de dependências automaticamente:
	// Config → Database → UserRepository → UserService → UserHandler → App
	db, err := NewDatabase(cfg)
	if err != nil {
		return nil, err
	}
	repo := NewUserRepository(db)
	svc := NewUserService(repo)
	handler := NewUserHandler(svc)
	app := NewApp(handler)
	return app, nil
}

// =============================================================================
// Demonstração
// =============================================================================

func main() {
	fmt.Println("=== Google Wire: DI com Code Generation ===")
	fmt.Println()
	fmt.Println("Wire resolve o grafo de dependências em compile-time:")
	fmt.Println()

	cfg := DatabaseConfig{DSN: "postgres://localhost:5432/myapp"}
	app, err := InitializeApp(cfg)
	if err != nil {
		fmt.Printf("Erro: %v\n", err)
		return
	}

	fmt.Println()
	fmt.Println("App rodando:")
	app.Run()

	fmt.Println()
	fmt.Println("Vantagens do Wire:")
	fmt.Println("  - Erro de dependência circular detectado em compile-time")
	fmt.Println("  - Sem reflection — código gerado é Go puro")
	fmt.Println("  - Fácil de debugar — é só ler wire_gen.go")
}
