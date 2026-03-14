// Lab 00 — Arquitetura Hexagonal em Go (Ports & Adapters)
// Objetivo: Implementar o pattern usado no infra-vision-analyzer
// em escala reduzida para entender a separação de responsabilidades
//
// Execute: go run lab_00_hexagonal.go

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ============================================================
// CAMADA 1: DOMAIN (Core) — Não depende de NADA externo
// ============================================================

// Task é o modelo de domínio
type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// Domain errors (sentinel errors)
var (
	ErrTaskNotFound = errors.New("task not found")
	ErrInvalidTitle = errors.New("title cannot be empty")
)

// ============================================================
// CAMADA 2: PORTS — Interfaces (contratos)
// ============================================================

// TaskRepository define como o core QUER persistir dados
// (Port de SAÍDA — o core usa, adapters implementam)
type TaskRepository interface {
	Save(ctx context.Context, task *Task) error
	FindByID(ctx context.Context, id string) (*Task, error)
	FindAll(ctx context.Context) ([]*Task, error)
	Delete(ctx context.Context, id string) error
}

// TaskService define como o mundo externo QUER usar o core
// (Port de ENTRADA — handlers usam, core implementa)
type TaskService interface {
	CreateTask(ctx context.Context, title string) (*Task, error)
	CompleteTask(ctx context.Context, id string) (*Task, error)
	ListTasks(ctx context.Context) ([]*Task, error)
}

// ============================================================
// CAMADA 3: CORE SERVICE — Lógica de negócio
// ============================================================

// taskService implementa TaskService usando TaskRepository
type taskService struct {
	repo  TaskRepository // Depende da INTERFACE, não da implementação
	nextID int
	mu     sync.Mutex
}

func NewTaskService(repo TaskRepository) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) CreateTask(ctx context.Context, title string) (*Task, error) {
	if title == "" {
		return nil, ErrInvalidTitle
	}

	s.mu.Lock()
	s.nextID++
	id := fmt.Sprintf("task-%d", s.nextID)
	s.mu.Unlock()

	task := &Task{
		ID:        id,
		Title:     title,
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	if err := s.repo.Save(ctx, task); err != nil {
		return nil, fmt.Errorf("save task: %w", err)
	}

	return task, nil
}

func (s *taskService) CompleteTask(ctx context.Context, id string) (*Task, error) {
	task, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	task.Status = "completed"
	task.CompletedAt = &now

	if err := s.repo.Save(ctx, task); err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}

	return task, nil
}

func (s *taskService) ListTasks(ctx context.Context) ([]*Task, error) {
	return s.repo.FindAll(ctx)
}

// ============================================================
// CAMADA 4: ADAPTER — Implementação In-Memory
// ============================================================

// memoryRepo é um adapter que implementa TaskRepository
type memoryRepo struct {
	mu    sync.RWMutex
	tasks map[string]*Task
}

func NewMemoryRepo() TaskRepository {
	return &memoryRepo{
		tasks: make(map[string]*Task),
	}
}

func (r *memoryRepo) Save(_ context.Context, task *Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks[task.ID] = task
	return nil
}

func (r *memoryRepo) FindByID(_ context.Context, id string) (*Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	task, ok := r.tasks[id]
	if !ok {
		return nil, ErrTaskNotFound
	}
	return task, nil
}

func (r *memoryRepo) FindAll(_ context.Context) ([]*Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*Task, 0, len(r.tasks))
	for _, t := range r.tasks {
		result = append(result, t)
	}
	return result, nil
}

func (r *memoryRepo) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.tasks[id]; !ok {
		return ErrTaskNotFound
	}
	delete(r.tasks, id)
	return nil
}

// ============================================================
// CAMADA 5: ADAPTER — Handler (entrada)
// ============================================================

// CLIHandler é um adapter de entrada que usa TaskService
type CLIHandler struct {
	service TaskService // Depende da interface
}

func NewCLIHandler(service TaskService) *CLIHandler {
	return &CLIHandler{service: service}
}

func (h *CLIHandler) HandleCreate(title string) {
	ctx := context.Background()
	task, err := h.service.CreateTask(ctx, title)
	if err != nil {
		fmt.Printf("  ERRO: %v\n", err)
		return
	}

	data, _ := json.MarshalIndent(task, "  ", "  ")
	fmt.Printf("  Criada: %s\n", data)
}

func (h *CLIHandler) HandleComplete(id string) {
	ctx := context.Background()
	task, err := h.service.CompleteTask(ctx, id)
	if err != nil {
		if errors.Is(err, ErrTaskNotFound) {
			fmt.Printf("  ERRO: Task '%s' não encontrada\n", id)
			return
		}
		fmt.Printf("  ERRO: %v\n", err)
		return
	}

	fmt.Printf("  Completada: %s (%s)\n", task.Title, task.Status)
}

func (h *CLIHandler) HandleList() {
	ctx := context.Background()
	tasks, err := h.service.ListTasks(ctx)
	if err != nil {
		fmt.Printf("  ERRO: %v\n", err)
		return
	}

	if len(tasks) == 0 {
		fmt.Println("  Nenhuma task encontrada")
		return
	}

	for _, t := range tasks {
		status := "⏳"
		if t.Status == "completed" {
			status = "✅"
		}
		fmt.Printf("  %s [%s] %s\n", status, t.ID, t.Title)
	}
}

// ============================================================
// COMPOSIÇÃO (main) — Monta tudo junto
// ============================================================

func main() {
	fmt.Println("=== Arquitetura Hexagonal em Go ===\n")

	// 1. Criar adapter de saída (repository)
	repo := NewMemoryRepo()

	// 2. Criar core service (injetar repository)
	service := NewTaskService(repo)

	// 3. Criar adapter de entrada (handler)
	handler := NewCLIHandler(service)

	// 4. Usar!
	fmt.Println("--- Criar Tasks ---")
	handler.HandleCreate("Aprender Go")
	handler.HandleCreate("Dominar goroutines")
	handler.HandleCreate("Construir API REST")
	handler.HandleCreate("")  // Deve dar erro

	fmt.Println("\n--- Listar Tasks ---")
	handler.HandleList()

	fmt.Println("\n--- Completar Task ---")
	handler.HandleComplete("task-1")
	handler.HandleComplete("task-999")  // Não existe

	fmt.Println("\n--- Listar Novamente ---")
	handler.HandleList()

	fmt.Println("\n" + "─────────────────────────────────────────────────")
	fmt.Println("PONTO CHAVE:")
	fmt.Println("• O service não sabe se usa Memory, PostgreSQL ou Redis")
	fmt.Println("• O handler não sabe como tasks são armazenadas")
	fmt.Println("• Para trocar banco: mude APENAS o adapter, nada mais!")
	fmt.Println("• Para adicionar API HTTP: crie novo handler, reuse o service!")
}
