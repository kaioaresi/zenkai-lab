// Exercicio 03 — TaskRepository com database/sql
// Dificuldade: Medio
//
// OBJETIVO:
// Implementar o pattern Repository para gerenciar Tasks,
// separando interface (port) da implementação (adapter).
//
// SETUP: go get github.com/mattn/go-sqlite3
//
// REQUISITOS:
// 1. Definir interface TaskRepository com métodos:
//    - Create(ctx, task) error
//    - FindByID(ctx, id) (*Task, error)
//    - FindAll(ctx) ([]*Task, error)
//    - FindByStatus(ctx, status) ([]*Task, error)
//    - Update(ctx, task) error
//    - Delete(ctx, id) error
//
// 2. Implementar sqliteTaskRepo que satisfaz a interface
//
// 3. Implementar TaskService com lógica de negócio:
//    - CreateTask(ctx, title) — validar título não vazio
//    - CompleteTask(ctx, id) — atualizar status para "done"
//    - ListPending(ctx) — listar apenas tasks pendentes
//
// 4. Usar Context em todas as operações
// 5. Traduzir sql.ErrNoRows para ErrTaskNotFound
//
// DICA:
// - O Service depende da INTERFACE, não da implementação
// - Erros de domínio (ErrTaskNotFound) abstraem o banco

package main

import (
	"context"
	"fmt"
)

// Task representa uma tarefa
type Task struct {
	ID     int64
	Title  string
	Status string // "pending" ou "done"
}

// TODO: Defina os erros de domínio (ErrTaskNotFound, ErrInvalidTitle)

// TODO: Defina a interface TaskRepository

// TODO: Implemente sqliteTaskRepo

// TODO: Implemente TaskService com os métodos de negócio

func main() {
	fmt.Println("Exercicio 03 — TaskRepository")
	fmt.Println("Implemente o repository pattern com database/sql")
	_ = context.Background() // remova quando implementar
	// TODO: Setup banco, criar repo, service
	// TODO: Criar tasks, completar, listar
}
