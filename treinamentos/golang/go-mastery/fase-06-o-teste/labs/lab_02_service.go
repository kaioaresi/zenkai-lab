// Lab 02 — Mocks: Service com Dependência de Repository
// Objetivo: Aprender a usar interfaces e mocks para testes isolados
//
// A chave para testes com mocks em Go: dependa de INTERFACES, não de implementações.
// No teste, injete uma implementação fake (mock) da interface.
//
// Execute os testes: go test -v lab_02_service.go lab_02_service_test.go

package main

import (
	"errors"
	"fmt"
	"time"
)

// ============================================================
// Modelo
// ============================================================

// User representa um usuário do sistema
type User struct {
	ID        int
	Name      string
	Email     string
	Active    bool
	CreatedAt time.Time
}

// ============================================================
// Interface do Repository — a ABSTRAÇÃO que permite mocking
// ============================================================

// UserRepository define as operações de persistência
// Qualquer tipo que implemente estes métodos satisfaz a interface
type UserRepository interface {
	FindByID(id int) (*User, error)
	FindByEmail(email string) (*User, error)
	Save(user *User) error
	Delete(id int) error
}

// ============================================================
// Erros do domínio
// ============================================================

var (
	ErrUserNotFound    = errors.New("usuário não encontrado")
	ErrDuplicateEmail  = errors.New("e-mail já cadastrado")
	ErrInvalidUser     = errors.New("dados do usuário inválidos")
)

// ============================================================
// UserService — a lógica de negócio que vamos testar
// ============================================================

// UserService contém a lógica de negócio.
// Depende da INTERFACE UserRepository (não da implementação concreta).
type UserService struct {
	repo UserRepository
}

// NewUserService cria um novo serviço com o repository injetado
func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

// GetUser busca um usuário por ID
func (s *UserService) GetUser(id int) (*User, error) {
	if id <= 0 {
		return nil, ErrInvalidUser
	}
	return s.repo.FindByID(id)
}

// CreateUser cria um novo usuário após validações
func (s *UserService) CreateUser(name, email string) (*User, error) {
	// Validação
	if name == "" || email == "" {
		return nil, ErrInvalidUser
	}

	// Verifica duplicata
	existing, err := s.repo.FindByEmail(email)
	if err != nil && !errors.Is(err, ErrUserNotFound) {
		return nil, fmt.Errorf("erro ao verificar e-mail: %w", err)
	}
	if existing != nil {
		return nil, ErrDuplicateEmail
	}

	// Cria o usuário
	user := &User{
		Name:      name,
		Email:     email,
		Active:    true,
		CreatedAt: time.Now(),
	}

	if err := s.repo.Save(user); err != nil {
		return nil, fmt.Errorf("erro ao salvar: %w", err)
	}

	return user, nil
}

// DeactivateUser desativa um usuário (soft delete)
func (s *UserService) DeactivateUser(id int) error {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	user.Active = false
	return s.repo.Save(user)
}

// ============================================================
// main — demonstração
// ============================================================
func main() {
	fmt.Println("=== Lab 02 — Mocks ===")
	fmt.Println("Este lab é focado em MOCKS para testes. Use:")
	fmt.Println("  go test -v lab_02_service.go lab_02_service_test.go")
	fmt.Println()
	fmt.Println("Conceito chave:")
	fmt.Println("  Service depende de INTERFACE (UserRepository)")
	fmt.Println("  No teste: injeta MockRepository")
	fmt.Println("  Em produção: injeta PostgresRepository")
	fmt.Println()
	fmt.Println("Isso permite testar a lógica de negócio")
	fmt.Println("SEM precisar de banco de dados real!")
}
