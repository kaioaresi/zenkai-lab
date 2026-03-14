// Exercicio 01 — CRUD Completo para Tabela User
// Dificuldade: Facil
//
// OBJETIVO:
// Implementar CRUD completo (Create, Read, Update, Delete) usando database/sql.
//
// SETUP: go get github.com/mattn/go-sqlite3
//
// REQUISITOS:
// 1. Criar tabela "users" com campos: id, name, email, age
// 2. Implementar funções:
//    - createUser(db, name, email, age) (int64, error)
//    - getUserByID(db, id) (*User, error)
//    - getAllUsers(db) ([]User, error)
//    - updateUser(db, id, name, email, age) error
//    - deleteUser(db, id) error
// 3. Tratar sql.ErrNoRows ao buscar usuário inexistente
// 4. Usar defer rows.Close() em getAllUsers
// 5. Demonstrar todas as operações no main()
//
// DICA:
// - Use ? como placeholder para parâmetros (SQLite)
// - result.LastInsertId() retorna o ID gerado
// - result.RowsAffected() retorna quantas linhas foram afetadas

package main

import "fmt"

// User representa um usuario
type User struct {
	ID    int64
	Name  string
	Email string
	Age   int
}

// TODO: Implemente createUser

// TODO: Implemente getUserByID (trate sql.ErrNoRows)

// TODO: Implemente getAllUsers (use defer rows.Close())

// TODO: Implemente updateUser

// TODO: Implemente deleteUser

func main() {
	fmt.Println("Exercicio 01 — CRUD Completo")
	fmt.Println("Implemente as funções CRUD e teste no main()")
	// TODO: Abrir banco SQLite in-memory
	// TODO: Criar tabela
	// TODO: Testar todas as operações
}
