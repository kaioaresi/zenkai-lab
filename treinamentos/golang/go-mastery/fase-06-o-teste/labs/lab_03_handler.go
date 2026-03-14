// Lab 03 — HTTP Testing: Handlers HTTP
// Objetivo: Criar handlers HTTP testáveis com httptest
//
// Execute os testes: go test -v lab_03_handler.go lab_03_handler_test.go

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// ============================================================
// Modelos
// ============================================================

// Item representa um item no sistema
type Item struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price float64 `json:"price"`
}

// ErrorResponse representa uma resposta de erro padronizada
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// ============================================================
// Store in-memory (para simplificar — sem banco de dados)
// ============================================================

type ItemStore struct {
	mu    sync.RWMutex
	items map[string]Item
}

func NewItemStore() *ItemStore {
	return &ItemStore{
		items: map[string]Item{
			"1": {ID: "1", Name: "Teclado Mecânico", Price: 350.00},
			"2": {ID: "2", Name: "Mouse Gamer", Price: 150.00},
			"3": {ID: "3", Name: "Monitor 4K", Price: 2500.00},
		},
	}
}

func (s *ItemStore) Get(id string) (Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	return item, ok
}

func (s *ItemStore) Create(item Item) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[item.ID] = item
}

func (s *ItemStore) List() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Item, 0, len(s.items))
	for _, item := range s.items {
		result = append(result, item)
	}
	return result
}

// ============================================================
// Handlers HTTP
// ============================================================

// HealthHandler retorna o status do serviço
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"service": "lab-03",
	})
}

// ItemHandler lida com operações de Item
// GET /items      → lista todos
// GET /items/{id} → busca por ID
// POST /items     → cria novo item
func ItemHandler(store *ItemStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.Method {
		case http.MethodGet:
			// Extrair ID do path: /items/123 → "123"
			path := strings.TrimPrefix(r.URL.Path, "/items")
			path = strings.TrimPrefix(path, "/")

			if path == "" {
				// GET /items → listar todos
				items := store.List()
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(items)
				return
			}

			// GET /items/{id} → buscar por ID
			item, found := store.Get(path)
			if !found {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(ErrorResponse{
					Error:   "not_found",
					Message: fmt.Sprintf("item %q não encontrado", path),
				})
				return
			}

			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(item)

		case http.MethodPost:
			// POST /items → criar novo item
			var newItem Item
			if err := json.NewDecoder(r.Body).Decode(&newItem); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(ErrorResponse{
					Error:   "invalid_json",
					Message: "corpo da requisição inválido",
				})
				return
			}

			if newItem.ID == "" || newItem.Name == "" {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(ErrorResponse{
					Error:   "validation_error",
					Message: "id e name são obrigatórios",
				})
				return
			}

			store.Create(newItem)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(newItem)

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(ErrorResponse{
				Error:   "method_not_allowed",
				Message: fmt.Sprintf("método %s não suportado", r.Method),
			})
		}
	}
}

// ============================================================
// main — roda o servidor para demonstração
// ============================================================
func main() {
	fmt.Println("=== Lab 03 — HTTP Testing ===")
	fmt.Println("Este lab é focado em HTTPTEST. Use:")
	fmt.Println("  go test -v lab_03_handler.go lab_03_handler_test.go")
	fmt.Println()

	store := NewItemStore()

	http.HandleFunc("/health", HealthHandler)
	http.HandleFunc("/items", ItemHandler(store))
	http.HandleFunc("/items/", ItemHandler(store))

	fmt.Println("Servidor rodaria em :8080 (mas use os testes!)")
	fmt.Println("Endpoints:")
	fmt.Println("  GET  /health")
	fmt.Println("  GET  /items")
	fmt.Println("  GET  /items/{id}")
	fmt.Println("  POST /items")
}
