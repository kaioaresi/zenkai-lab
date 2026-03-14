// Exercicio 04 — Migration Runner Simples
// Dificuldade: Dificil
//
// OBJETIVO:
// Criar um sistema de migrações simples que execute scripts SQL
// em ordem e rastreie quais já foram aplicadas.
//
// SETUP: go get github.com/mattn/go-sqlite3
//
// REQUISITOS:
// 1. Criar tabela de controle "schema_migrations" com:
//    - version INTEGER PRIMARY KEY
//    - name TEXT
//    - applied_at DATETIME
//
// 2. Definir struct Migration com: Version, Name, Up (SQL), Down (SQL)
//
// 3. Implementar MigrationRunner com métodos:
//    - Up(db) error — executa migrações pendentes em ordem
//    - Down(db) error — reverte a última migração aplicada
//    - Status(db) — mostra quais migrações foram aplicadas
//
// 4. Cada migração deve executar dentro de uma transação
//
// 5. Definir pelo menos 3 migrações:
//    - v1: CREATE TABLE users
//    - v2: ADD COLUMN email TO users
//    - v3: CREATE TABLE tasks
//
// DICA:
// - Verifique a tabela schema_migrations para saber o que já rodou
// - Execute cada migração em uma transação separada
// - Se uma migração falhar, as anteriores já commitadas permanecem

package main

import "fmt"

// Migration representa uma migração de schema
type Migration struct {
	Version int
	Name    string
	Up      string
	Down    string
}

// TODO: Defina as migrações (v1, v2, v3)

// TODO: Implemente MigrationRunner struct

// TODO: Implemente Up() — executar migrações pendentes

// TODO: Implemente Down() — reverter última migração

// TODO: Implemente Status() — mostrar estado das migrações

func main() {
	fmt.Println("Exercicio 04 — Migration Runner")
	fmt.Println("Implemente o sistema de migrações")
	// TODO: Setup banco
	// TODO: Executar migrações
	// TODO: Mostrar status
	// TODO: Reverter última
	// TODO: Mostrar status novamente
}
