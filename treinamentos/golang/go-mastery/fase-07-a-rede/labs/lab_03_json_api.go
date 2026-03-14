// Lab 03 — JSON CRUD API Completa
// Objetivo: API RESTful com CRUD, mutex, status codes corretos
//
// Execute: go run lab_03_json_api.go
// Teste:
//   curl http://localhost:8083/api/tasks
//   curl -X POST http://localhost:8083/api/tasks -d '{"title":"Estudar Go","priority":"alta"}'
//   curl http://localhost:8083/api/tasks/1
//   curl -X PUT http://localhost:8083/api/tasks/1 -d '{"title":"Estudar Go Avançado","done":true}'
//   curl -X DELETE http://localhost:8083/api/tasks/1

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ============================================================
// 1. Modelos
// ============================================================

// Task representa uma tarefa no sistema
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Priority  string    `json:"priority"` // alta, media, baixa
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ErrorResponse formato padrão de erro
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}

// ============================================================
// 2. Store — armazenamento em memória com mutex
// ============================================================

// TaskStore gerencia tarefas em memória de forma thread-safe
type TaskStore struct {
	mu     sync.RWMutex
	tasks  map[int]Task
	nextID int
}

// NewTaskStore cria uma store com dados iniciais
func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks: map[int]Task{
			1: {ID: 1, Title: "Aprender HTTP em Go", Priority: "alta", Done: false,
				CreatedAt: time.Now(), UpdatedAt: time.Now()},
			2: {ID: 2, Title: "Configurar ambiente", Priority: "media", Done: true,
				CreatedAt: time.Now(), UpdatedAt: time.Now()},
		},
		nextID: 3,
	}
}

// List retorna todas as tarefas
func (s *TaskStore) List() []Task {
	s.mu.RLock() // RLock permite múltiplas leituras simultâneas
	defer s.mu.RUnlock()

	tasks := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}
	return tasks
}

// Get retorna uma tarefa por ID
func (s *TaskStore) Get(id int) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.tasks[id]
	return t, ok
}

// Create adiciona uma nova tarefa
func (s *TaskStore) Create(title, priority string) Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	task := Task{
		ID:        s.nextID,
		Title:     title,
		Priority:  priority,
		Done:      false,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.tasks[s.nextID] = task
	s.nextID++
	return task
}

// Update atualiza uma tarefa existente
func (s *TaskStore) Update(id int, title, priority string, done bool) (Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[id]
	if !ok {
		return Task{}, false
	}

	if title != "" {
		task.Title = title
	}
	if priority != "" {
		task.Priority = priority
	}
	task.Done = done
	task.UpdatedAt = time.Now()

	s.tasks[id] = task
	return task, true
}

// Delete remove uma tarefa
func (s *TaskStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return false
	}
	delete(s.tasks, id)
	return true
}

// ============================================================
// 3. Helpers de resposta
// ============================================================

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, ErrorResponse{
		Error: msg,
		Code:  status,
	})
}

// ============================================================
// 4. Handler principal — roteamento manual por método
// ============================================================

var store *TaskStore

// tasksHandler roteia /api/tasks e /api/tasks/{id}
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	// Extrair ID do path se existir
	path := strings.TrimPrefix(r.URL.Path, "/api/tasks")
	path = strings.TrimPrefix(path, "/")

	if path == "" {
		// /api/tasks — operações na coleção
		switch r.Method {
		case http.MethodGet:
			handleListTasks(w, r)
		case http.MethodPost:
			handleCreateTask(w, r)
		default:
			w.Header().Set("Allow", "GET, POST")
			respondError(w, http.StatusMethodNotAllowed, "método não permitido")
		}
		return
	}

	// /api/tasks/{id} — operações em recurso específico
	id, err := strconv.Atoi(path)
	if err != nil {
		respondError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	switch r.Method {
	case http.MethodGet:
		handleGetTask(w, r, id)
	case http.MethodPut:
		handleUpdateTask(w, r, id)
	case http.MethodDelete:
		handleDeleteTask(w, r, id)
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		respondError(w, http.StatusMethodNotAllowed, "método não permitido")
	}
}

// ============================================================
// 5. CRUD Handlers
// ============================================================

// handleListTasks — GET /api/tasks → 200
func handleListTasks(w http.ResponseWriter, r *http.Request) {
	tasks := store.List()
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"tasks": tasks,
		"total": len(tasks),
	})
}

// handleCreateTask — POST /api/tasks → 201
func handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title    string `json:"title"`
		Priority string `json:"priority"`
	}

	// Decodificando JSON do body
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}

	// Validação
	if input.Title == "" {
		respondError(w, http.StatusBadRequest, "campo 'title' é obrigatório")
		return
	}

	if input.Priority == "" {
		input.Priority = "media" // default
	}

	// Validar valores de priority
	validPriorities := map[string]bool{"alta": true, "media": true, "baixa": true}
	if !validPriorities[input.Priority] {
		respondError(w, http.StatusBadRequest, "priority deve ser: alta, media ou baixa")
		return
	}

	task := store.Create(input.Title, input.Priority)

	// 201 Created — recurso criado com sucesso
	respondJSON(w, http.StatusCreated, task)
}

// handleGetTask — GET /api/tasks/{id} → 200 ou 404
func handleGetTask(w http.ResponseWriter, r *http.Request, id int) {
	task, ok := store.Get(id)
	if !ok {
		respondError(w, http.StatusNotFound, fmt.Sprintf("tarefa %d não encontrada", id))
		return
	}
	respondJSON(w, http.StatusOK, task)
}

// handleUpdateTask — PUT /api/tasks/{id} → 200 ou 404
func handleUpdateTask(w http.ResponseWriter, r *http.Request, id int) {
	var input struct {
		Title    string `json:"title"`
		Priority string `json:"priority"`
		Done     bool   `json:"done"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}

	task, ok := store.Update(id, input.Title, input.Priority, input.Done)
	if !ok {
		respondError(w, http.StatusNotFound, fmt.Sprintf("tarefa %d não encontrada", id))
		return
	}

	respondJSON(w, http.StatusOK, task)
}

// handleDeleteTask — DELETE /api/tasks/{id} → 204 ou 404
func handleDeleteTask(w http.ResponseWriter, r *http.Request, id int) {
	if !store.Delete(id) {
		respondError(w, http.StatusNotFound, fmt.Sprintf("tarefa %d não encontrada", id))
		return
	}

	// 204 No Content — recurso deletado, sem body na resposta
	w.WriteHeader(http.StatusNoContent)
}

// ============================================================
// 6. Main
// ============================================================

func main() {
	fmt.Println("=== JSON CRUD API ===")
	fmt.Println()

	store = NewTaskStore()

	http.HandleFunc("/api/tasks", tasksHandler)
	http.HandleFunc("/api/tasks/", tasksHandler)

	fmt.Println("Endpoints:")
	fmt.Println("  GET    /api/tasks       → Lista tarefas (200)")
	fmt.Println("  POST   /api/tasks       → Cria tarefa (201)")
	fmt.Println("  GET    /api/tasks/{id}  → Busca tarefa (200/404)")
	fmt.Println("  PUT    /api/tasks/{id}  → Atualiza tarefa (200/404)")
	fmt.Println("  DELETE /api/tasks/{id}  → Remove tarefa (204/404)")
	fmt.Println()

	addr := ":8083"
	fmt.Printf("Servidor rodando em http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
