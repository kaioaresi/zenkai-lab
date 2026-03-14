// Exercicio 03 — Repository com Interface Segregation
// Dificuldade: Dificil
//
// OBJETIVO:
// Implementar Repository pattern com ISP para um sistema de Tasks.
//
// REQUISITOS:
// 1. Definir modelo Task:
//    - ID, Title, Description string
//    - Priority int (1-5)
//    - Done bool
//    - CreatedAt, UpdatedAt time.Time
//
// 2. Definir interfaces segregadas:
//    - TaskReader: FindByID(ctx, id) (*Task, error)
//                  FindAll(ctx) ([]*Task, error)
//                  FindByPriority(ctx, priority int) ([]*Task, error)
//
//    - TaskWriter: Save(ctx, task *Task) error
//                  Update(ctx, task *Task) error
//
//    - TaskDeleter: Delete(ctx, id string) error
//                   DeleteCompleted(ctx) (int, error)
//
//    - TaskRepository: TaskReader + TaskWriter + TaskDeleter
//
// 3. Implementar InMemoryTaskRepository com sync.RWMutex
//    que satisfaz TaskRepository.
//
// 4. Criar handlers que dependem APENAS da interface minima:
//    - DashboardHandler usa TaskReader
//    - CreateHandler usa TaskWriter
//    - CleanupHandler usa TaskReader + TaskDeleter
//
// 5. No main():
//    - Criar o repository
//    - Criar 5+ tasks com prioridades variadas
//    - Listar todas, filtrar por prioridade
//    - Marcar algumas como done
//    - Executar cleanup (deletar completadas)
//    - Listar novamente
//
// DESAFIO EXTRA:
// - Adicionar metodo Count(ctx) (int, error) ao TaskReader
// - Adicionar FindByStatus(ctx, done bool) ([]*Task, error)

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 03 — Implemente o Repository com ISP!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")
}
