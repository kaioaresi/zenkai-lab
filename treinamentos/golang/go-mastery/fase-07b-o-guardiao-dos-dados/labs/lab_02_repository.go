// Lab 02 — Repository Pattern com database/sql
// Objetivo: Implementar o pattern Repository com banco real,
// separando a interface (port) da implementação (adapter).
//
// SETUP: go get github.com/mattn/go-sqlite3
// Execute: go run lab_02_repository.go

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// ============================================================
// DOMAIN — Modelo e erros
// ============================================================

// User representa o modelo de domínio
type User struct {
	ID        int64
	Name      string
	Email     string
	CreatedAt time.Time
}

// Erros de domínio (sentinel errors)
var (
	ErrUserNotFound   = errors.New("user not found")
	ErrDuplicateEmail = errors.New("email already exists")
)

// ============================================================
// PORT — Interface do Repository
// ============================================================

// UserRepository define o contrato para persistência de usuários.
// Qualquer implementação (SQL, NoSQL, in-memory) deve satisfazer esta interface.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByID(ctx context.Context, id int64) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindAll(ctx context.Context) ([]*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int64) error
}

// ============================================================
// ADAPTER — Implementação com database/sql (SQLite)
// ============================================================

// sqliteUserRepo implementa UserRepository usando SQLite
type sqliteUserRepo struct {
	db *sql.DB
}

// NewSQLiteUserRepo cria uma nova instância do repository
func NewSQLiteUserRepo(db *sql.DB) UserRepository {
	return &sqliteUserRepo{db: db}
}

func (r *sqliteUserRepo) Create(ctx context.Context, user *User) error {
	user.CreatedAt = time.Now()

	result, err := r.db.ExecContext(ctx,
		"INSERT INTO users (name, email, created_at) VALUES (?, ?, ?)",
		user.Name, user.Email, user.CreatedAt,
	)
	if err != nil {
		// Detectar erro de email duplicado
		if isUniqueConstraintError(err) {
			return ErrDuplicateEmail
		}
		return fmt.Errorf("insert user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}
	user.ID = id

	return nil
}

func (r *sqliteUserRepo) FindByID(ctx context.Context, id int64) (*User, error) {
	var u User
	err := r.db.QueryRowContext(ctx,
		"SELECT id, name, email, created_at FROM users WHERE id = ?", id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query user by id: %w", err)
	}

	return &u, nil
}

func (r *sqliteUserRepo) FindByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := r.db.QueryRowContext(ctx,
		"SELECT id, name, email, created_at FROM users WHERE email = ?", email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query user by email: %w", err)
	}

	return &u, nil
}

func (r *sqliteUserRepo) FindAll(ctx context.Context) ([]*User, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, name, email, created_at FROM users ORDER BY id",
	)
	if err != nil {
		return nil, fmt.Errorf("query all users: %w", err)
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, &u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return users, nil
}

func (r *sqliteUserRepo) Update(ctx context.Context, user *User) error {
	result, err := r.db.ExecContext(ctx,
		"UPDATE users SET name = ?, email = ? WHERE id = ?",
		user.Name, user.Email, user.ID,
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return ErrDuplicateEmail
		}
		return fmt.Errorf("update user: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *sqliteUserRepo) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx,
		"DELETE FROM users WHERE id = ?", id,
	)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return ErrUserNotFound
	}

	return nil
}

// isUniqueConstraintError verifica se é erro de constraint UNIQUE
func isUniqueConstraintError(err error) bool {
	return err != nil && (errors.Is(err, sql.ErrNoRows) == false) &&
		(fmt.Sprintf("%v", err) == "UNIQUE constraint failed: users.email" ||
			containsString(err.Error(), "UNIQUE constraint"))
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ============================================================
// SERVICE — Lógica de negócio que usa o Repository
// ============================================================

// UserService contém a lógica de negócio
type UserService struct {
	repo UserRepository
}

// NewUserService cria o service com repository injetado
func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(ctx context.Context, name, email string) (*User, error) {
	if name == "" || email == "" {
		return nil, fmt.Errorf("name and email are required")
	}

	user := &User{Name: name, Email: email}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetUser(ctx context.Context, id int64) (*User, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *UserService) ListUsers(ctx context.Context) ([]*User, error) {
	return s.repo.FindAll(ctx)
}

// ============================================================
// DEMONSTRAÇÃO
// ============================================================

func main() {
	fmt.Println("=== Lab 02 — Repository Pattern com database/sql ===\n")

	// Setup database
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL,
			created_at DATETIME NOT NULL
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	// Montar as camadas (Dependency Injection)
	repo := NewSQLiteUserRepo(db)       // Adapter
	service := NewUserService(repo)       // Service usa interface
	ctx := context.Background()

	// 1. Registrar usuários
	fmt.Println("--- 1. Registrar Usuários ---")
	users := []struct{ name, email string }{
		{"Alice", "alice@go.dev"},
		{"Bob", "bob@go.dev"},
		{"Carol", "carol@go.dev"},
	}
	for _, u := range users {
		user, err := service.Register(ctx, u.name, u.email)
		if err != nil {
			fmt.Printf("  ERRO: %v\n", err)
			continue
		}
		fmt.Printf("  Registrado: ID=%d, %s (%s)\n", user.ID, user.Name, user.Email)
	}

	// 2. Tentar email duplicado
	fmt.Println("\n--- 2. Email Duplicado ---")
	_, err = service.Register(ctx, "Alice2", "alice@go.dev")
	if errors.Is(err, ErrDuplicateEmail) {
		fmt.Println("  Email duplicado detectado (esperado)")
	}

	// 3. Buscar por ID
	fmt.Println("\n--- 3. Buscar por ID ---")
	user, err := service.GetUser(ctx, 1)
	if err != nil {
		fmt.Printf("  ERRO: %v\n", err)
	} else {
		fmt.Printf("  Encontrado: %s (%s) criado em %s\n",
			user.Name, user.Email, user.CreatedAt.Format("15:04:05"))
	}

	// 4. Buscar inexistente
	fmt.Println("\n--- 4. ID Inexistente ---")
	_, err = service.GetUser(ctx, 999)
	if errors.Is(err, ErrUserNotFound) {
		fmt.Println("  Usuário 999 não encontrado (esperado)")
	}

	// 5. Listar todos
	fmt.Println("\n--- 5. Listar Todos ---")
	allUsers, _ := service.ListUsers(ctx)
	for _, u := range allUsers {
		fmt.Printf("  [%d] %s — %s\n", u.ID, u.Name, u.Email)
	}

	// 6. Update
	fmt.Println("\n--- 6. Update ---")
	user.Name = "Alice Gopher"
	err = repo.Update(ctx, user)
	if err != nil {
		fmt.Printf("  ERRO: %v\n", err)
	} else {
		fmt.Println("  Alice atualizada para 'Alice Gopher'")
	}

	// 7. Delete
	fmt.Println("\n--- 7. Delete ---")
	err = repo.Delete(ctx, 2)
	if err != nil {
		fmt.Printf("  ERRO: %v\n", err)
	} else {
		fmt.Println("  Bob removido")
	}

	// 8. Estado final
	fmt.Println("\n--- 8. Estado Final ---")
	allUsers, _ = service.ListUsers(ctx)
	for _, u := range allUsers {
		fmt.Printf("  [%d] %s — %s\n", u.ID, u.Name, u.Email)
	}

	fmt.Println("\n" + "─────────────────────────────────────────────────")
	fmt.Println("PONTOS CHAVE:")
	fmt.Println("  Interface UserRepository = PORT (contrato)")
	fmt.Println("  sqliteUserRepo = ADAPTER (implementação)")
	fmt.Println("  Service depende da INTERFACE, não da implementação")
	fmt.Println("  Para trocar banco: crie novo adapter, mantenha a interface!")
	fmt.Println("  Erros de domínio (ErrUserNotFound) traduzem erros SQL")
}
