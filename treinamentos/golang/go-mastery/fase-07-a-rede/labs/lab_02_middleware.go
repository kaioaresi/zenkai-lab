// Lab 02 — Middleware Pattern
// Objetivo: Implementar middleware de logging, recovery, requestID e chain
//
// Execute: go run lab_02_middleware.go
// Teste:
//   curl http://localhost:8082/
//   curl http://localhost:8082/hello
//   curl http://localhost:8082/panic   (testa recovery)

package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"time"
)

// ============================================================
// 1. ResponseWriter Wrapper — captura status code e bytes
// ============================================================

// statusWriter envolve http.ResponseWriter para capturar o status code
// O ResponseWriter padrão não expõe o status code depois de escrito,
// então precisamos deste wrapper para logging
type statusWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
	written      bool
}

// newStatusWriter cria um wrapper com status padrão 200
func newStatusWriter(w http.ResponseWriter) *statusWriter {
	return &statusWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK, // padrão se WriteHeader não for chamado
	}
}

// WriteHeader captura o status code antes de delegar
func (sw *statusWriter) WriteHeader(code int) {
	if !sw.written {
		sw.statusCode = code
		sw.written = true
	}
	sw.ResponseWriter.WriteHeader(code)
}

// Write captura os bytes escritos
func (sw *statusWriter) Write(b []byte) (int, error) {
	if !sw.written {
		sw.written = true
	}
	n, err := sw.ResponseWriter.Write(b)
	sw.bytesWritten += n
	return n, err
}

// ============================================================
// 2. Logging Middleware — registra método, path, status, duração
// ============================================================

// loggingMiddleware loga informações de cada request
// Padrão: func(next http.Handler) http.Handler
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrapper para capturar status code
		sw := newStatusWriter(w)

		// Chama o próximo handler na cadeia
		next.ServeHTTP(sw, r)

		// Log após o handler executar
		duration := time.Since(start)
		log.Printf("[LOG] %s %s → %d (%v, %d bytes)",
			r.Method,
			r.URL.Path,
			sw.statusCode,
			duration,
			sw.bytesWritten,
		)
	})
}

// ============================================================
// 3. Recovery Middleware — captura panics
// ============================================================

// recoveryMiddleware captura panics e retorna 500 em vez de crashar
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[RECOVERY] Panic capturado: %v", err)
				http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// ============================================================
// 4. RequestID Middleware — adiciona UUID a cada request
// ============================================================

// generateID gera um ID simples usando crypto/rand
func generateID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// requestIDMiddleware adiciona um X-Request-ID único a cada request
func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verifica se o client já enviou um request ID
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = generateID()
		}

		// Adiciona o ID ao header de resposta
		w.Header().Set("X-Request-ID", requestID)

		log.Printf("[REQUEST-ID] %s", requestID)

		next.ServeHTTP(w, r)
	})
}

// ============================================================
// 5. Security Headers Middleware
// ============================================================

// securityHeadersMiddleware adiciona headers de segurança
func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		next.ServeHTTP(w, r)
	})
}

// ============================================================
// 6. Middleware Chain — combina múltiplos middleware
// ============================================================

// Middleware é o tipo padrão de middleware em Go
type Middleware func(http.Handler) http.Handler

// chain aplica middleware na ordem especificada
// O primeiro middleware da lista é o mais externo (executa primeiro)
func chain(handler http.Handler, middlewares ...Middleware) http.Handler {
	// Aplica de trás para frente para que a ordem faça sentido
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

// ============================================================
// 7. Handlers
// ============================================================

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message":"Middleware Lab","request_id":"%s"}`, w.Header().Get("X-Request-ID"))
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Gopher"
	}
	fmt.Fprintf(w, `{"hello":"%s"}`, name)
}

func panicHandler(w http.ResponseWriter, r *http.Request) {
	// Este panic será capturado pelo recoveryMiddleware
	panic("algo deu muito errado!")
}

// ============================================================
// 8. Main — demonstra middleware chain
// ============================================================

func main() {
	fmt.Println("=== Middleware Pattern ===")
	fmt.Println()
	fmt.Println("Stack de middleware (execução de fora para dentro):")
	fmt.Println("  1. Recovery     — captura panics")
	fmt.Println("  2. RequestID    — gera ID único")
	fmt.Println("  3. Logging      — loga request/response")
	fmt.Println("  4. Security     — headers de segurança")
	fmt.Println("  5. Handler      — lógica da rota")
	fmt.Println()

	// Criando mux para rotas
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/hello", helloHandler)
	mux.HandleFunc("/panic", panicHandler)

	// Montando a chain de middleware
	// Ordem: recovery → requestID → logging → security → handler
	app := chain(
		mux,
		recoveryMiddleware,
		requestIDMiddleware,
		loggingMiddleware,
		securityHeadersMiddleware,
	)

	addr := ":8082"
	fmt.Printf("Servidor rodando em http://localhost%s\n", addr)
	fmt.Println("Rotas: / , /hello?name=Go , /panic")
	fmt.Println()

	log.Fatal(http.ListenAndServe(addr, app))
}
