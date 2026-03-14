// Exercicio 02 — Transferencia Bancaria com Transacao
// Dificuldade: Medio
//
// OBJETIVO:
// Implementar transferência de dinheiro entre contas usando transações.
// A operação deve ser atômica — ou transfere tudo ou nada.
//
// SETUP: go get github.com/mattn/go-sqlite3
//
// REQUISITOS:
// 1. Criar tabela "accounts" com: id, name, balance (CHECK >= 0)
// 2. Implementar transfer(db, fromID, toID, amount) error
//    - Iniciar transação com db.Begin()
//    - Verificar saldo suficiente na conta origem
//    - Debitar da origem, creditar no destino
//    - Usar defer tx.Rollback() pattern
//    - Commit apenas se tudo der certo
// 3. Testar cenários:
//    - Transferência com sucesso
//    - Saldo insuficiente (deve fazer rollback)
//    - Conta inexistente (deve fazer rollback)
// 4. Mostrar saldos antes e depois de cada operação
//
// DICA:
// - defer tx.Rollback() é seguro — se Commit() já foi chamado, é no-op
// - Verifique RowsAffected() para detectar conta inexistente
// - O CHECK(balance >= 0) no SQLite previne saldos negativos

package main

import "fmt"

// Account representa uma conta bancaria
type Account struct {
	ID      int64
	Name    string
	Balance float64
}

// TODO: Implemente transfer(db, fromID, toID, amount) error
// - Begin transaction
// - Check balance
// - Debit from source
// - Credit to destination
// - Commit (ou Rollback via defer)

// TODO: Implemente printBalances(db) para mostrar todos os saldos

func main() {
	fmt.Println("Exercicio 02 — Transferencia Bancaria")
	fmt.Println("Implemente a transferência com transações")
	// TODO: Setup banco com contas iniciais
	// TODO: Testar transferência válida
	// TODO: Testar saldo insuficiente
	// TODO: Testar conta inexistente
}
