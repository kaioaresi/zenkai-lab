// Lab 01 — Chi Router
// Objetivo: Demonstrar roteamento com chi, groups, params e middleware
//
// SETUP: go get github.com/go-chi/chi/v5
// Execute: go run lab_01_chi.go
// Teste:
//   curl http://localhost:8081/
//   curl http://localhost:8081/api/v1/products
//   curl http://localhost:8081/api/v1/products/42
//   curl -X POST http://localhost:8081/api/v1/products -d '{"name":"Teclado"}'
//
// NOTA: Este lab requer o pacote chi. Instale com:
//   go get github.com/go-chi/chi/v5
//   go get github.com/go-chi/chi/v5/middleware
//
// Se estiver executando fora de um módulo Go, primeiro execute:
//   go mod init lab_chi && go get github.com/go-chi/chi/v5

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// ============================================================
// 1. Tipos
// ============================================================

// Product representa um produto na API
type Product struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
}

// store simula banco de dados em memória
var (
	products = map[int]Product{
		1: {ID: 1, Name: "Mouse Gamer", Price: 149.90, CreatedAt: time.Now()},
		2: {ID: 2, Name: "Teclado Mecânico", Price: 299.90, CreatedAt: time.Now()},
		3: {ID: 3, Name: "Monitor 27\"", Price: 1899.90, CreatedAt: time.Now()},
	}
	nextID = 4
	mu     sync.Mutex
)

// ============================================================
// 2. Helpers
// ============================================================

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// ============================================================
// 3. Handlers
// ============================================================

func listProducts(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	list := make([]Product, 0, len(products))
	for _, p := range products {
		list = append(list, p)
	}
	writeJSON(w, http.StatusOK, list)
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	// chi.URLParam extrai parâmetros da URL definidos na rota
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	mu.Lock()
	defer mu.Unlock()

	p, ok := products[id]
	if !ok {
		writeError(w, http.StatusNotFound, "produto não encontrado")
		return
	}

	writeJSON(w, http.StatusOK, p)
}

func createProduct(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return
	}

	if input.Name == "" {
		writeError(w, http.StatusBadRequest, "nome é obrigatório")
		return
	}

	mu.Lock()
	defer mu.Unlock()

	p := Product{
		ID:        nextID,
		Name:      input.Name,
		Price:     input.Price,
		CreatedAt: time.Now(),
	}
	products[nextID] = p
	nextID++

	writeJSON(w, http.StatusCreated, p)
}

func deleteProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if _, ok := products[id]; !ok {
		writeError(w, http.StatusNotFound, "produto não encontrado")
		return
	}

	delete(products, id)
	w.WriteHeader(http.StatusNoContent)
}

// ============================================================
// 4. Main — chi router com groups e middleware
// ============================================================

func main() {
	fmt.Println("=== Chi Router ===")
	fmt.Println()

	// Criando o router chi
	r := chi.NewRouter()

	// ---- Middleware global ----
	// middleware.Logger loga cada request (método, path, status, duração)
	r.Use(middleware.Logger)
	// middleware.Recoverer captura panics e retorna 500
	r.Use(middleware.Recoverer)
	// middleware.RequestID adiciona um ID único a cada request
	r.Use(middleware.RequestID)
	// middleware.Timeout define timeout máximo para requests
	r.Use(middleware.Timeout(30 * time.Second))

	// ---- Rota raiz ----
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"message": "API Chi — use /api/v1/products",
		})
	})

	// ---- Route Group: /api/v1 ----
	// r.Route cria um sub-router com prefixo de URL
	r.Route("/api/v1", func(r chi.Router) {

		// Grupo de produtos: /api/v1/products
		r.Route("/products", func(r chi.Router) {
			r.Get("/", listProducts)       // GET /api/v1/products
			r.Post("/", createProduct)     // POST /api/v1/products
			r.Get("/{id}", getProduct)     // GET /api/v1/products/42
			r.Delete("/{id}", deleteProduct) // DELETE /api/v1/products/42
		})

		// Rota de health check no grupo /api/v1
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, map[string]string{
				"status": "healthy",
				"time":   time.Now().Format(time.RFC3339),
			})
		})
	})

	// ---- Info das rotas ----
	fmt.Println("Rotas disponíveis:")
	fmt.Println("  GET    /                    → Página inicial")
	fmt.Println("  GET    /api/v1/health       → Health check")
	fmt.Println("  GET    /api/v1/products     → Lista produtos")
	fmt.Println("  POST   /api/v1/products     → Cria produto")
	fmt.Println("  GET    /api/v1/products/{id} → Busca produto")
	fmt.Println("  DELETE /api/v1/products/{id} → Remove produto")
	fmt.Println()

	addr := ":8081"
	fmt.Printf("Servidor rodando em http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
