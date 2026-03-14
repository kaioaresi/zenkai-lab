// Exercício 05 — HTTP Testing com httptest
// Dificuldade: Médio
//
// OBJETIVO:
// Testar um CRUD handler HTTP usando httptest.
// O handler está implementado abaixo. Você deve escrever os TESTES.
//
// REQUISITOS:
// 1. Criar ex_05_httptest_test.go
// 2. Testar todos os status codes: 200, 201, 400, 404, 500
// 3. Usar httptest.NewRequest e httptest.NewRecorder
// 4. Verificar corpo da resposta (JSON)
//
// Execute: go test -v ex_05_httptest.go ex_05_httptest_test.go

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// ============================================================
// Modelo e Store
// ============================================================

type Task struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Done   bool   `json:"done"`
}

type TaskStore struct {
	mu    sync.RWMutex
	tasks map[string]Task
	// simulateError se true, métodos retornam erro (para testar 500)
	simulateError bool
}

func NewTaskStore() *TaskStore {
	return &TaskStore{tasks: make(map[string]Task)}
}

// ============================================================
// Handler CRUD
// ============================================================

// TaskHandler lida com operações CRUD de Task
// GET    /tasks      → lista todas (200)
// GET    /tasks/{id} → busca por ID (200 ou 404)
// POST   /tasks      → cria (201 ou 400)
// DELETE /tasks/{id} → remove (200 ou 404)
func TaskHandler(store *TaskStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// Simular erro interno
		if store.simulateError {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": "internal_error"})
			return
		}

		path := strings.TrimPrefix(r.URL.Path, "/tasks")
		path = strings.TrimPrefix(path, "/")

		switch r.Method {
		case http.MethodGet:
			if path == "" {
				store.mu.RLock()
				tasks := make([]Task, 0, len(store.tasks))
				for _, t := range store.tasks {
					tasks = append(tasks, t)
				}
				store.mu.RUnlock()
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(tasks)
				return
			}
			store.mu.RLock()
			task, ok := store.tasks[path]
			store.mu.RUnlock()
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(map[string]string{"error": "not_found"})
				return
			}
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(task)

		case http.MethodPost:
			var task Task
			if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "invalid_json"})
				return
			}
			if task.ID == "" || task.Title == "" {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "missing_fields"})
				return
			}
			store.mu.Lock()
			store.tasks[task.ID] = task
			store.mu.Unlock()
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(task)

		case http.MethodDelete:
			if path == "" {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "missing_id"})
				return
			}
			store.mu.Lock()
			_, ok := store.tasks[path]
			if !ok {
				store.mu.Unlock()
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(map[string]string{"error": "not_found"})
				return
			}
			delete(store.tasks, path)
			store.mu.Unlock()
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}

func main() {
	fmt.Println("=== Exercício 05 — HTTP Testing ===")
	fmt.Println("O handler CRUD está implementado acima.")
	fmt.Println("Crie ex_05_httptest_test.go com testes para todos os status codes.")
	fmt.Println()
	fmt.Println("Execute: go test -v ex_05_httptest.go ex_05_httptest_test.go")
}
