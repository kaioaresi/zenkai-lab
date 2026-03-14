// Lab 02 — Mocks: Testes com Mock Repository
// Objetivo: Testar UserService usando um mock de UserRepository
//
// O MockUserRepository implementa a interface UserRepository
// e permite controlar exatamente o que cada método retorna.
//
// Execute: go test -v lab_02_service.go lab_02_service_test.go

package main

import (
	"errors"
	"testing"
)

// ============================================================
// MockUserRepository — implementação fake para testes
// ============================================================
type MockUserRepository struct {
	// Dados internos do mock
	users map[int]*User

	// Controles para simular comportamento
	findByIDError    error
	findByEmailError error
	saveError        error
	deleteError      error

	// Contadores de chamadas (para verificar interações)
	findByIDCalls    int
	findByEmailCalls int
	saveCalls        int
	deleteCalls      int
}

// NewMockUserRepository cria um mock com dados iniciais opcionais
func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[int]*User),
	}
}

// AddUser adiciona um usuário ao mock (setup de teste)
func (m *MockUserRepository) AddUser(user *User) {
	m.users[user.ID] = user
}

// FindByID implementa UserRepository.FindByID
func (m *MockUserRepository) FindByID(id int) (*User, error) {
	m.findByIDCalls++

	if m.findByIDError != nil {
		return nil, m.findByIDError
	}

	user, ok := m.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}

	return user, nil
}

// FindByEmail implementa UserRepository.FindByEmail
func (m *MockUserRepository) FindByEmail(email string) (*User, error) {
	m.findByEmailCalls++

	if m.findByEmailError != nil {
		return nil, m.findByEmailError
	}

	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}

	return nil, ErrUserNotFound
}

// Save implementa UserRepository.Save
func (m *MockUserRepository) Save(user *User) error {
	m.saveCalls++

	if m.saveError != nil {
		return m.saveError
	}

	// Simula auto-increment de ID
	if user.ID == 0 {
		user.ID = len(m.users) + 1
	}

	m.users[user.ID] = user
	return nil
}

// Delete implementa UserRepository.Delete
func (m *MockUserRepository) Delete(id int) error {
	m.deleteCalls++

	if m.deleteError != nil {
		return m.deleteError
	}

	if _, ok := m.users[id]; !ok {
		return ErrUserNotFound
	}

	delete(m.users, id)
	return nil
}

// ============================================================
// Testes do UserService usando o Mock
// ============================================================

// --- GetUser ---

func TestGetUser_Success(t *testing.T) {
	// Arrange: preparar o mock com dados
	mock := NewMockUserRepository()
	mock.AddUser(&User{ID: 1, Name: "Alice", Email: "alice@test.com", Active: true})

	service := NewUserService(mock)

	// Act: executar a operação
	user, err := service.GetUser(1)

	// Assert: verificar o resultado
	if err != nil {
		t.Fatalf("GetUser(1) retornou erro: %v", err)
	}

	if user.Name != "Alice" {
		t.Errorf("GetUser(1).Name = %q; esperado %q", user.Name, "Alice")
	}

	// Verificar que o repository foi chamado
	if mock.findByIDCalls != 1 {
		t.Errorf("FindByID chamado %d vezes; esperado 1", mock.findByIDCalls)
	}
}

func TestGetUser_NotFound(t *testing.T) {
	mock := NewMockUserRepository()
	service := NewUserService(mock)

	_, err := service.GetUser(999)

	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("GetUser(999) erro = %v; esperado ErrUserNotFound", err)
	}
}

func TestGetUser_InvalidID(t *testing.T) {
	mock := NewMockUserRepository()
	service := NewUserService(mock)

	_, err := service.GetUser(0)

	if !errors.Is(err, ErrInvalidUser) {
		t.Errorf("GetUser(0) erro = %v; esperado ErrInvalidUser", err)
	}

	// Repository NÃO deve ser chamado para ID inválido
	if mock.findByIDCalls != 0 {
		t.Errorf("FindByID chamado %d vezes; esperado 0 (validação deve barrar antes)", mock.findByIDCalls)
	}
}

// --- CreateUser ---

func TestCreateUser_Success(t *testing.T) {
	mock := NewMockUserRepository()
	service := NewUserService(mock)

	user, err := service.CreateUser("Bob", "bob@test.com")

	if err != nil {
		t.Fatalf("CreateUser retornou erro: %v", err)
	}

	if user.Name != "Bob" {
		t.Errorf("user.Name = %q; esperado %q", user.Name, "Bob")
	}

	if !user.Active {
		t.Error("Novo usuário deveria estar ativo")
	}

	// Verificar interações com o mock
	if mock.findByEmailCalls != 1 {
		t.Errorf("FindByEmail chamado %d vezes; esperado 1", mock.findByEmailCalls)
	}
	if mock.saveCalls != 1 {
		t.Errorf("Save chamado %d vezes; esperado 1", mock.saveCalls)
	}
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
	mock := NewMockUserRepository()
	mock.AddUser(&User{ID: 1, Name: "Alice", Email: "alice@test.com"})

	service := NewUserService(mock)

	_, err := service.CreateUser("Alice 2", "alice@test.com")

	if !errors.Is(err, ErrDuplicateEmail) {
		t.Errorf("CreateUser com e-mail duplicado: erro = %v; esperado ErrDuplicateEmail", err)
	}

	// Save NÃO deve ser chamado
	if mock.saveCalls != 0 {
		t.Errorf("Save chamado %d vezes; esperado 0 (duplicata deve barrar antes)", mock.saveCalls)
	}
}

func TestCreateUser_EmptyFields(t *testing.T) {
	mock := NewMockUserRepository()
	service := NewUserService(mock)

	tests := []struct {
		name  string
		uname string
		email string
	}{
		{"nome vazio", "", "test@test.com"},
		{"email vazio", "Test", ""},
		{"ambos vazios", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateUser(tt.uname, tt.email)
			if !errors.Is(err, ErrInvalidUser) {
				t.Errorf("CreateUser(%q, %q) erro = %v; esperado ErrInvalidUser",
					tt.uname, tt.email, err)
			}
		})
	}
}

func TestCreateUser_SaveError(t *testing.T) {
	mock := NewMockUserRepository()
	mock.saveError = errors.New("connection refused") // Simula erro de banco

	service := NewUserService(mock)

	_, err := service.CreateUser("Bob", "bob@test.com")

	if err == nil {
		t.Fatal("CreateUser deveria retornar erro quando Save falha")
	}

	t.Logf("Erro retornado (esperado): %v", err)
}

// --- DeactivateUser ---

func TestDeactivateUser_Success(t *testing.T) {
	mock := NewMockUserRepository()
	mock.AddUser(&User{ID: 1, Name: "Alice", Email: "alice@test.com", Active: true})

	service := NewUserService(mock)

	err := service.DeactivateUser(1)

	if err != nil {
		t.Fatalf("DeactivateUser(1) retornou erro: %v", err)
	}

	// Verifica que o usuário foi desativado
	user := mock.users[1]
	if user.Active {
		t.Error("Usuário deveria estar inativo após DeactivateUser")
	}
}

func TestDeactivateUser_NotFound(t *testing.T) {
	mock := NewMockUserRepository()
	service := NewUserService(mock)

	err := service.DeactivateUser(999)

	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("DeactivateUser(999) erro = %v; esperado ErrUserNotFound", err)
	}
}
