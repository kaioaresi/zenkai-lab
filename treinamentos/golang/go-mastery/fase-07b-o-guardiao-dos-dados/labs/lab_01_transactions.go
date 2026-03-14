// Lab 01 — Transações com database/sql
// Objetivo: Demonstrar transações (Begin, Commit, Rollback),
// o pattern defer Rollback, e transações context-aware.
//
// SETUP: go get github.com/mattn/go-sqlite3
// Execute: go run lab_01_transactions.go

package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Account representa uma conta bancária
type Account struct {
	ID      int64
	Name    string
	Balance float64
}

// setupDB cria o banco e tabelas para o demo
func setupDB() *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(`
		CREATE TABLE accounts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			balance REAL NOT NULL DEFAULT 0 CHECK(balance >= 0)
		);
		INSERT INTO accounts (name, balance) VALUES ('Alice', 1000.00);
		INSERT INTO accounts (name, balance) VALUES ('Bob', 500.00);
		INSERT INTO accounts (name, balance) VALUES ('Carol', 250.00);
	`)
	if err != nil {
		log.Fatal(err)
	}

	return db
}

// printBalances mostra o saldo de todas as contas
func printBalances(db *sql.DB, label string) {
	fmt.Printf("  [%s]\n", label)
	rows, err := db.Query("SELECT id, name, balance FROM accounts ORDER BY id")
	if err != nil {
		log.Printf("Erro: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var a Account
		rows.Scan(&a.ID, &a.Name, &a.Balance)
		fmt.Printf("    %s: R$ %.2f\n", a.Name, a.Balance)
	}
}

// ============================================================
// 1. TRANSAÇÃO BÁSICA — Commit
// ============================================================

func transferBasic(db *sql.DB, fromID, toID int64, amount float64) error {
	// Iniciar transação
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	// Pattern: defer Rollback — se Commit() já foi chamado, Rollback é no-op
	defer tx.Rollback()

	// Debitar da conta origem
	result, err := tx.Exec("UPDATE accounts SET balance = balance - ? WHERE id = ?", amount, fromID)
	if err != nil {
		return fmt.Errorf("debit: %w", err)
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("conta origem %d não encontrada", fromID)
	}

	// Creditar na conta destino
	result, err = tx.Exec("UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, toID)
	if err != nil {
		return fmt.Errorf("credit: %w", err)
	}
	affected, _ = result.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("conta destino %d não encontrada", toID)
	}

	// Tudo OK — commit!
	return tx.Commit()
}

// ============================================================
// 2. TRANSAÇÃO COM ROLLBACK — Erro durante operação
// ============================================================

func transferWithValidation(db *sql.DB, fromID, toID int64, amount float64) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()

	// Verificar saldo antes de debitar
	var balance float64
	err = tx.QueryRow("SELECT balance FROM accounts WHERE id = ?", fromID).Scan(&balance)
	if err != nil {
		return fmt.Errorf("check balance: %w", err)
	}

	if balance < amount {
		return fmt.Errorf("saldo insuficiente: tem R$ %.2f, precisa R$ %.2f", balance, amount)
	}

	// Debitar
	_, err = tx.Exec("UPDATE accounts SET balance = balance - ? WHERE id = ?", amount, fromID)
	if err != nil {
		return fmt.Errorf("debit: %w", err)
	}

	// Creditar
	_, err = tx.Exec("UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, toID)
	if err != nil {
		return fmt.Errorf("credit: %w", err)
	}

	return tx.Commit()
}

// ============================================================
// 3. TRANSAÇÃO COM CONTEXT — Timeout e cancelamento
// ============================================================

func transferWithContext(ctx context.Context, db *sql.DB, fromID, toID int64, amount float64) error {
	// BeginTx aceita context — a transação será cancelada se ctx expirar
	tx, err := db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelSerializable, // Nível de isolamento
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()

	// Usar ExecContext e QueryRowContext para propagar o context
	var balance float64
	err = tx.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE id = ?", fromID).Scan(&balance)
	if err != nil {
		return fmt.Errorf("check balance: %w", err)
	}

	if balance < amount {
		return fmt.Errorf("saldo insuficiente")
	}

	_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance - ? WHERE id = ?", amount, fromID)
	if err != nil {
		return fmt.Errorf("debit: %w", err)
	}

	_, err = tx.ExecContext(ctx, "UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, toID)
	if err != nil {
		return fmt.Errorf("credit: %w", err)
	}

	return tx.Commit()
}

// ============================================================
// 4. TRANSAÇÃO COM MÚLTIPLAS OPERAÇÕES
// ============================================================

func batchInsert(db *sql.DB, names []string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Prepared statement dentro da transação — mais eficiente
	stmt, err := tx.Prepare("INSERT INTO accounts (name, balance) VALUES (?, ?)")
	if err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	defer stmt.Close()

	for _, name := range names {
		_, err := stmt.Exec(name, 100.00)
		if err != nil {
			return fmt.Errorf("insert %s: %w", name, err)
		}
	}

	return tx.Commit()
}

// ============================================================
// DEMONSTRAÇÃO
// ============================================================

func main() {
	fmt.Println("=== Lab 01 — Transações com database/sql ===\n")

	db := setupDB()
	defer db.Close()

	printBalances(db, "Estado Inicial")

	// Demo 1: Transferência básica (sucesso)
	fmt.Println("\n--- 1. Transferência Básica (Alice -> Bob: R$ 200) ---")
	err := transferBasic(db, 1, 2, 200.00)
	if err != nil {
		fmt.Printf("  ERRO: %v\n", err)
	} else {
		fmt.Println("  Transferência realizada com sucesso!")
	}
	printBalances(db, "Após transferência")

	// Demo 2: Transferência com saldo insuficiente (rollback)
	fmt.Println("\n--- 2. Saldo Insuficiente (Carol -> Alice: R$ 999) ---")
	err = transferWithValidation(db, 3, 1, 999.00)
	if err != nil {
		fmt.Printf("  ERRO (esperado): %v\n", err)
	}
	printBalances(db, "Saldos inalterados")

	// Demo 3: Transferência com context e timeout
	fmt.Println("\n--- 3. Transferência com Context (Bob -> Carol: R$ 100) ---")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = transferWithContext(ctx, db, 2, 3, 100.00)
	if err != nil {
		fmt.Printf("  ERRO: %v\n", err)
	} else {
		fmt.Println("  Transferência com context realizada!")
	}
	printBalances(db, "Após transferência com context")

	// Demo 4: Batch insert com transação
	fmt.Println("\n--- 4. Batch Insert (transação com prepared statement) ---")
	err = batchInsert(db, []string{"Eve", "Frank", "Grace"})
	if err != nil {
		fmt.Printf("  ERRO: %v\n", err)
	} else {
		fmt.Println("  3 contas criadas em uma única transação!")
	}
	printBalances(db, "Estado Final")

	fmt.Println("\n" + "─────────────────────────────────────────────────")
	fmt.Println("PONTOS CHAVE:")
	fmt.Println("  SEMPRE use defer tx.Rollback() logo após Begin()")
	fmt.Println("  Se Commit() já foi chamado, Rollback() é no-op")
	fmt.Println("  BeginTx() aceita context para timeout/cancelamento")
	fmt.Println("  Prepared statements dentro de tx são mais eficientes")
	fmt.Println("  Transação garante atomicidade — tudo ou nada!")
}
