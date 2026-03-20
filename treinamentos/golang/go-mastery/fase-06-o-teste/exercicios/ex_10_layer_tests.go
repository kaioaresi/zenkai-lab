// =============================================================================
// Exercício 10 — Testes por Camada: API de Tasks
// =============================================================================
//
// Dificuldade: Desafio
//
// Você tem uma mini API de gerenciamento de tasks com 3 camadas:
// - Repository (persistência)
// - Service (lógica de negócio)
// - Handler (HTTP)
//
// Sua missão: escrever testes para CADA camada usando a estratégia adequada:
// - Repository: usar o InMemoryTaskRepo (fake) para testar operações CRUD
// - Service: usar mock do repository para testar lógica de negócio
// - Handler: usar httptest + mock do service para testar HTTP
//
// Dicas:
// - Repository testes: testar Save, FindByID, List, Update, Delete
// - Service testes: testar CreateTask (validação), CompleteTask (regras), ListTasks (filtros)
// - Handler testes: testar status codes, response body, error responses
// - Use table-driven tests onde fizer sentido
//
// Teste: go test -v ex_10_layer_tests.go ex_10_layer_tests_test.go
// =============================================================================

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// =============================================================================
// Domain
// =============================================================================

type TaskStatus string

const (
	TaskStatusOpen      TaskStatus = "open"
	TaskStatusCompleted TaskStatus = "completed"
)

type Task struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Status      TaskStatus `json:"status"`
	Priority    int        `json:"priority"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// =============================================================================
// Repository Layer
// =============================================================================

type TaskRepository interface {
	Save(ctx context.Context, task *Task) error
	FindByID(ctx context.Context, id string) (*Task, error)
	List(ctx context.Context, status *TaskStatus) ([]Task, error)
	Update(ctx context.Context, task *Task) error
	Delete(ctx context.Context, id string) error
}

// InMemoryTaskRepo — fake para testes de repository
type InMemoryTaskRepo struct {
	mu    sync.RWMutex
	tasks map[string]*Task
}

func NewInMemoryTaskRepo() *InMemoryTaskRepo {
	return &InMemoryTaskRepo{tasks: make(map[string]*Task)}
}

func (r *InMemoryTaskRepo) Save(ctx context.Context, task *Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tasks[task.ID]; exists {
		return fmt.Errorf("task já existe: %s", task.ID)
	}
	r.tasks[task.ID] = task
	return nil
}

func (r *InMemoryTaskRepo) FindByID(ctx context.Context, id string) (*Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	task, ok := r.tasks[id]
	if !ok {
		return nil, fmt.Errorf("task não encontrada: %s", id)
	}
	return task, nil
}

func (r *InMemoryTaskRepo) List(ctx context.Context, status *TaskStatus) ([]Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []Task
	for _, t := range r.tasks {
		if status == nil || t.Status == *status {
			result = append(result, *t)
		}
	}
	return result, nil
}

func (r *InMemoryTaskRepo) Update(ctx context.Context, task *Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tasks[task.ID]; !exists {
		return fmt.Errorf("task não encontrada: %s", task.ID)
	}
	r.tasks[task.ID] = task
	return nil
}

func (r *InMemoryTaskRepo) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.tasks[id]; !exists {
		return fmt.Errorf("task não encontrada: %s", id)
	}
	delete(r.tasks, id)
	return nil
}

// =============================================================================
// Service Layer
// =============================================================================

type TaskService interface {
	CreateTask(ctx context.Context, title, description string, priority int) (*Task, error)
	CompleteTask(ctx context.Context, id string) (*Task, error)
	ListTasks(ctx context.Context, status *TaskStatus) ([]Task, error)
}

type taskService struct {
	repo TaskRepository
}

func NewTaskService(repo TaskRepository) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) CreateTask(ctx context.Context, title, description string, priority int) (*Task, error) {
	if title == "" {
		return nil, fmt.Errorf("título é obrigatório")
	}
	if priority < 1 || priority > 5 {
		return nil, fmt.Errorf("prioridade deve ser entre 1 e 5")
	}

	task := &Task{
		ID:          fmt.Sprintf("task-%d", time.Now().UnixNano()),
		Title:       title,
		Description: description,
		Status:      TaskStatusOpen,
		Priority:    priority,
		CreatedAt:   time.Now(),
	}

	if err := s.repo.Save(ctx, task); err != nil {
		return nil, fmt.Errorf("erro ao criar task: %w", err)
	}

	return task, nil
}

func (s *taskService) CompleteTask(ctx context.Context, id string) (*Task, error) {
	task, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("task não encontrada: %w", err)
	}

	if task.Status == TaskStatusCompleted {
		return nil, fmt.Errorf("task já está completa")
	}

	now := time.Now()
	task.Status = TaskStatusCompleted
	task.CompletedAt = &now

	if err := s.repo.Update(ctx, task); err != nil {
		return nil, fmt.Errorf("erro ao atualizar task: %w", err)
	}

	return task, nil
}

func (s *taskService) ListTasks(ctx context.Context, status *TaskStatus) ([]Task, error) {
	return s.repo.List(ctx, status)
}

// =============================================================================
// Handler Layer
// =============================================================================

type TaskHandler struct {
	svc TaskService
}

func NewTaskHandler(svc TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Priority    int    `json:"priority"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"corpo inválido"}`, http.StatusBadRequest)
		return
	}

	task, err := h.svc.CreateTask(r.Context(), req.Title, req.Description, req.Priority)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusUnprocessableEntity)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	var status *TaskStatus
	if s := r.URL.Query().Get("status"); s != "" {
		st := TaskStatus(s)
		status = &st
	}

	tasks, err := h.svc.ListTasks(r.Context(), status)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	if tasks == nil {
		tasks = []Task{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func (h *TaskHandler) Complete(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, `{"error":"id é obrigatório"}`, http.StatusBadRequest)
		return
	}

	task, err := h.svc.CompleteTask(r.Context(), id)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusUnprocessableEntity)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}
