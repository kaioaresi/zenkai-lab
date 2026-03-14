// Lab 00 — database/sql com SQLite (in-memory)
// Objetivo: Demonstrar todas as operações básicas do database/sql —
// Create Table, Insert, Query, QueryRow, Update, Delete, e tratamento de erros.
//
// SETUP: go get github.com/mattn/go-sqlite3
// Execute: go run lab_00_database.go

package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3" // Driver SQLite — registra via init()
)

// User representa um usuário no banco de dados
type User struct {
	ID    int64
	Name  string
	Email string
	Age   int
}

func main() {
	fmt.Println("=== Lab 00 — database/sql com SQLite ===\n")

	// ============================================================
	// 1. ABRIR CONEXÃO
	// ============================================================
	// sql.Open NÃO conecta — apenas configura. É lazy!
	// ":memory:" cria banco em memória (perfeito para testes)
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		log.Fatalf("Erro ao abrir banco: %v", err)
	}
	defer db.Close()

	// Ping verifica se a conexão realmente funciona
	if err := db.Ping(); err != nil {
		log.Fatalf("Erro ao conectar: %v", err)
	}
	fmt.Println("  Conectado ao SQLite in-memory!")

	// ============================================================
	// 2. CREATE TABLE
	// ============================================================
	fmt.Println("\n--- 1. Criar Tabela ---")

	createTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		age INTEGER DEFAULT 0
	);`

	_, err = db.Exec(createTable)
	if err != nil {
		log.Fatalf("Erro ao criar tabela: %v", err)
	}
	fmt.Println("  Tabela 'users' criada com sucesso")

	// ============================================================
	// 3. INSERT — db.Exec retorna Result
	// ============================================================
	fmt.Println("\n--- 2. Insert ---")

	users := []User{
		{Name: "Alice", Email: "alice@go.dev", Age: 30},
		{Name: "Bob", Email: "bob@go.dev", Age: 25},
		{Name: "Carol", Email: "carol@go.dev", Age: 35},
		{Name: "Dave", Email: "dave@go.dev", Age: 28},
	}

	for _, u := range users {
		result, err := db.Exec(
			"INSERT INTO users (name, email, age) VALUES (?, ?, ?)",
			u.Name, u.Email, u.Age,
		)
		if err != nil {
			log.Printf("Erro ao inserir %s: %v", u.Name, err)
			continue
		}

		id, _ := result.LastInsertId()
		affected, _ := result.RowsAffected()
		fmt.Printf("  Inserido: %s (id=%d, affected=%d)\n", u.Name, id, affected)
	}

	// Tentar inserir duplicata — deve falhar
	_, err = db.Exec("INSERT INTO users (name, email, age) VALUES (?, ?, ?)",
		"Alice Clone", "alice@go.dev", 99)
	if err != nil {
		fmt.Printf("  Duplicata detectada (esperado): %v\n", err)
	}

	// ============================================================
	// 4. QUERY ROW — db.QueryRow retorna UMA linha
	// ============================================================
	fmt.Println("\n--- 3. QueryRow (uma linha) ---")

	var user User
	err = db.QueryRow("SELECT id, name, email, age FROM users WHERE id = ?", 1).
		Scan(&user.ID, &user.Name, &user.Email, &user.Age)
	if err != nil {
		log.Printf("Erro: %v", err)
	} else {
		fmt.Printf("  Encontrado: ID=%d, Nome=%s, Email=%s, Idade=%d\n",
			user.ID, user.Name, user.Email, user.Age)
	}

	// QueryRow com ID inexistente — sql.ErrNoRows
	err = db.QueryRow("SELECT id, name FROM users WHERE id = ?", 999).
		Scan(&user.ID, &user.Name)
	if err == sql.ErrNoRows {
		fmt.Println("  ID 999 não encontrado (sql.ErrNoRows) — correto!")
	} else if err != nil {
		fmt.Printf("  Erro inesperado: %v\n", err)
	}

	// ============================================================
	// 5. QUERY — db.Query retorna MÚLTIPLAS linhas
	// ============================================================
	fmt.Println("\n--- 4. Query (múltiplas linhas) ---")

	rows, err := db.Query("SELECT id, name, email, age FROM users WHERE age >= ? ORDER BY age", 28)
	if err != nil {
		log.Fatalf("Erro no query: %v", err)
	}
	defer rows.Close() // SEMPRE defer Close para liberar conexão!

	fmt.Println("  Usuários com idade >= 28:")
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Age); err != nil {
			log.Printf("Erro ao escanear: %v", err)
			continue
		}
		fmt.Printf("    [%d] %s (%s) — %d anos\n", u.ID, u.Name, u.Email, u.Age)
	}
	// Verificar erros APÓS o loop — pode ter falhado no meio
	if err := rows.Err(); err != nil {
		log.Printf("Erro durante iteração: %v", err)
	}

	// ============================================================
	// 6. UPDATE — db.Exec com RowsAffected
	// ============================================================
	fmt.Println("\n--- 5. Update ---")

	result, err := db.Exec("UPDATE users SET age = ? WHERE name = ?", 31, "Alice")
	if err != nil {
		log.Printf("Erro no update: %v", err)
	} else {
		affected, _ := result.RowsAffected()
		fmt.Printf("  Alice atualizada para 31 anos (affected=%d)\n", affected)
	}

	// Update sem match
	result, err = db.Exec("UPDATE users SET age = ? WHERE name = ?", 99, "Fantasma")
	if err != nil {
		log.Printf("Erro: %v", err)
	} else {
		affected, _ := result.RowsAffected()
		fmt.Printf("  Update 'Fantasma': affected=%d (nenhuma linha afetada)\n", affected)
	}

	// ============================================================
	// 7. DELETE — db.Exec
	// ============================================================
	fmt.Println("\n--- 6. Delete ---")

	result, err = db.Exec("DELETE FROM users WHERE name = ?", "Dave")
	if err != nil {
		log.Printf("Erro no delete: %v", err)
	} else {
		affected, _ := result.RowsAffected()
		fmt.Printf("  Dave removido (affected=%d)\n", affected)
	}

	// ============================================================
	// 8. VERIFICAR ESTADO FINAL
	// ============================================================
	fmt.Println("\n--- 7. Estado Final ---")

	rows2, err := db.Query("SELECT id, name, email, age FROM users ORDER BY id")
	if err != nil {
		log.Fatalf("Erro: %v", err)
	}
	defer rows2.Close()

	for rows2.Next() {
		var u User
		if err := rows2.Scan(&u.ID, &u.Name, &u.Email, &u.Age); err != nil {
			log.Printf("Erro: %v", err)
			continue
		}
		fmt.Printf("  [%d] %s (%s) — %d anos\n", u.ID, u.Name, u.Email, u.Age)
	}

	// Contar total
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	fmt.Printf("\n  Total de usuários: %d\n", count)

	// ============================================================
	// 9. PREPARED STATEMENTS
	// ============================================================
	fmt.Println("\n--- 8. Prepared Statements ---")

	stmt, err := db.Prepare("SELECT name, age FROM users WHERE age > ?")
	if err != nil {
		log.Fatalf("Erro ao preparar: %v", err)
	}
	defer stmt.Close()

	// Reutilizar o statement com diferentes parâmetros
	for _, minAge := range []int{25, 30, 35} {
		rows3, err := stmt.Query(minAge)
		if err != nil {
			log.Printf("Erro: %v", err)
			continue
		}

		fmt.Printf("  Idade > %d: ", minAge)
		var names []string
		for rows3.Next() {
			var name string
			var age int
			rows3.Scan(&name, &age)
			names = append(names, fmt.Sprintf("%s(%d)", name, age))
		}
		rows3.Close()

		if len(names) == 0 {
			fmt.Println("nenhum")
		} else {
			fmt.Println(names)
		}
	}

	fmt.Println("\n" + "─────────────────────────────────────────────────")
	fmt.Println("PONTOS CHAVE:")
	fmt.Println("  sql.Open() NÃO conecta — use db.Ping() para verificar")
	fmt.Println("  SEMPRE defer rows.Close() após db.Query()")
	fmt.Println("  Use sql.ErrNoRows para 'não encontrado' em QueryRow")
	fmt.Println("  NUNCA concatene strings em SQL — use ? placeholders")
	fmt.Println("  rows.Err() verifica erros após o loop de iteração")
	fmt.Println("  Prepared statements são reutilizáveis e seguros")
}
