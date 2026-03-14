// Exercício 01 — Stack[T] e Queue[T] Genéricos
// Objetivo: Implementar estruturas de dados genéricas usando slices
//
// Execute: go run ex_01_stack_queue.go
//
// Requisitos:
//   Stack[T]:
//     - Push(item T)         — adiciona no topo
//     - Pop() (T, bool)      — remove do topo, retorna false se vazia
//     - Peek() (T, bool)     — vê o topo sem remover
//     - IsEmpty() bool
//     - Size() int
//
//   Queue[T]:
//     - Enqueue(item T)      — adiciona no final
//     - Dequeue() (T, bool)  — remove do início, retorna false se vazia
//     - Peek() (T, bool)     — vê o primeiro sem remover
//     - IsEmpty() bool
//     - Size() int
//
// Saída esperada:
//   === Stack ===
//   Push: 10, 20, 30
//   Peek: 30
//   Pop: 30, Pop: 20
//   Size: 1, IsEmpty: false
//
//   === Queue ===
//   Enqueue: "alice", "bob", "carol"
//   Peek: "alice"
//   Dequeue: "alice", Dequeue: "bob"
//   Size: 1, IsEmpty: false
//
// Dicas:
//   - Use type Stack[T any] struct { items []T }
//   - Pop de stack: retorne items[len-1] e reslice items[:len-1]
//   - Dequeue de queue: retorne items[0] e reslice items[1:]
//   - Para o zero value de T: var zero T

package main

import "fmt"

// TODO: Implementar Stack[T]
// type Stack[T any] struct { ... }
// func (s *Stack[T]) Push(item T) { ... }
// func (s *Stack[T]) Pop() (T, bool) { ... }
// func (s *Stack[T]) Peek() (T, bool) { ... }
// func (s *Stack[T]) IsEmpty() bool { ... }
// func (s *Stack[T]) Size() int { ... }

// TODO: Implementar Queue[T]
// type Queue[T any] struct { ... }
// func (q *Queue[T]) Enqueue(item T) { ... }
// func (q *Queue[T]) Dequeue() (T, bool) { ... }
// func (q *Queue[T]) Peek() (T, bool) { ... }
// func (q *Queue[T]) IsEmpty() bool { ... }
// func (q *Queue[T]) Size() int { ... }

func main() {
	fmt.Println("=== Stack ===")
	// TODO: Criar Stack[int], Push 10, 20, 30
	// TODO: Peek e imprimir
	// TODO: Pop 2x e imprimir
	// TODO: Imprimir Size e IsEmpty

	fmt.Println("\n=== Queue ===")
	// TODO: Criar Queue[string], Enqueue "alice", "bob", "carol"
	// TODO: Peek e imprimir
	// TODO: Dequeue 2x e imprimir
	// TODO: Imprimir Size e IsEmpty
}
