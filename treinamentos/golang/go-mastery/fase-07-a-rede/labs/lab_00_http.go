// Lab 00 — HTTP Server Básico
// Objetivo: Criar um servidor HTTP com múltiplas rotas, JSON, query/path params
//
// Execute: go run lab_00_http.go
// Teste:
//   curl http://localhost:8080/
//   curl http://localhost:8080/api/status
//   curl http://localhost:8080/api/users?page=2&limit=5
//   curl http://localhost:8080/api/users/42

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

// ============================================================
// 1. Tipos para respostas JSON
// ============================================================

// Response é a estrutura padrão de resposta da API
type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// UserInfo representa um usuário na resposta
type UserInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ============================================================
// 2. Helpers para respostas JSON
// ============================================================

// writeJSON escreve uma resposta JSON com status code
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("Erro ao encodar JSON: %v", err)
	}
}

// ============================================================
// 3. Handlers
// ============================================================

// handleHome — rota raiz com boas-vindas
func handleHome(w http.ResponseWriter, r *http.Request) {
	// http.HandleFunc("/") captura TUDO que não tem rota específica
	// Precisamos verificar se é realmente "/"
	if r.URL.Path != "/" {
		writeJSON(w, http.StatusNotFound, Response{
			Status:  "error",
			Message: "rota não encontrada: " + r.URL.Path,
		})
		return
	}

	writeJSON(w, http.StatusOK, Response{
		Status:  "ok",
		Message: "Bem-vindo à API Go! Use /api/status para verificar o servidor.",
	})
}

// handleStatus — retorna status do servidor com headers customizados
func handleStatus(w http.ResponseWriter, r *http.Request) {
	// Configurando headers customizados
	w.Header().Set("X-API-Version", "1.0.0")
	w.Header().Set("X-Server", "Go-Lab-HTTP")
	w.Header().Set("Cache-Control", "no-cache")

	status := map[string]interface{}{
		"server":  "go-lab-http",
		"version": "1.0.0",
		"uptime":  time.Since(startTime).String(),
		"time":    time.Now().Format(time.RFC3339),
	}

	writeJSON(w, http.StatusOK, Response{
		Status: "ok",
		Data:   status,
	})
}

// handleUsers — lista usuários com query parameters (page, limit)
func handleUsers(w http.ResponseWriter, r *http.Request) {
	// Lendo query parameters
	query := r.URL.Query()
	page := query.Get("page")   // retorna "" se não existir
	limit := query.Get("limit") // retorna "" se não existir

	if page == "" {
		page = "1"
	}
	if limit == "" {
		limit = "10"
	}

	// Simulando dados
	users := []UserInfo{
		{ID: "1", Name: "Alice Silva", Email: "alice@example.com"},
		{ID: "2", Name: "Bob Santos", Email: "bob@example.com"},
		{ID: "3", Name: "Carol Lima", Email: "carol@example.com"},
	}

	data := map[string]interface{}{
		"users": users,
		"page":  page,
		"limit": limit,
		"total": len(users),
	}

	writeJSON(w, http.StatusOK, Response{
		Status: "ok",
		Data:   data,
	})
}

// handleUserByID — lê path parameter manualmente (sem router externo)
func handleUserByID(w http.ResponseWriter, r *http.Request) {
	// Extraindo ID do path manualmente
	// /api/users/42 → extraímos "42"
	path := strings.TrimPrefix(r.URL.Path, "/api/users/")
	if path == "" || strings.Contains(path, "/") {
		writeJSON(w, http.StatusBadRequest, Response{
			Status:  "error",
			Message: "ID de usuário inválido",
		})
		return
	}

	userID := path

	// Simulando busca por ID
	user := UserInfo{
		ID:    userID,
		Name:  fmt.Sprintf("Usuário %s", userID),
		Email: fmt.Sprintf("user%s@example.com", userID),
	}

	writeJSON(w, http.StatusOK, Response{
		Status: "ok",
		Data:   user,
	})
}

// handleMethodCheck — rota que aceita apenas POST
func handleMethodCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		// 405 Method Not Allowed com header Allow
		w.Header().Set("Allow", "POST")
		writeJSON(w, http.StatusMethodNotAllowed, Response{
			Status:  "error",
			Message: "método não permitido, use POST",
		})
		return
	}

	writeJSON(w, http.StatusOK, Response{
		Status:  "ok",
		Message: "POST recebido com sucesso!",
	})
}

// ============================================================
// 4. Multiplexer manual para path parameters
// ============================================================

// usersRouter decide entre /api/users e /api/users/{id}
func usersRouter(w http.ResponseWriter, r *http.Request) {
	// Se o path é exatamente /api/users ou /api/users/
	if r.URL.Path == "/api/users" || r.URL.Path == "/api/users/" {
		handleUsers(w, r)
		return
	}
	// Caso contrário, trata como /api/users/{id}
	handleUserByID(w, r)
}

// ============================================================
// 5. Main — registra rotas e inicia servidor
// ============================================================

var startTime time.Time

func main() {
	startTime = time.Now()

	fmt.Println("=== HTTP Server Básico ===")
	fmt.Println()

	// Registrando handlers
	// http.HandleFunc registra uma função para um padrão de URL
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/api/status", handleStatus)
	http.HandleFunc("/api/users/", usersRouter) // Nota: trailing slash para capturar sub-paths
	http.HandleFunc("/api/echo", handleMethodCheck)

	// Listando rotas disponíveis
	fmt.Println("Rotas disponíveis:")
	fmt.Println("  GET  /                    → Página inicial")
	fmt.Println("  GET  /api/status          → Status do servidor")
	fmt.Println("  GET  /api/users?page=&limit= → Lista usuários")
	fmt.Println("  GET  /api/users/{id}      → Busca usuário por ID")
	fmt.Println("  POST /api/echo            → Aceita apenas POST")
	fmt.Println()

	addr := ":8080"
	fmt.Printf("Servidor rodando em http://localhost%s\n", addr)
	fmt.Println("Pressione Ctrl+C para parar")

	// log.Fatal encerra o programa se ListenAndServe retornar erro
	// ListenAndServe bloqueia — só retorna se der erro
	log.Fatal(http.ListenAndServe(addr, nil))
}
