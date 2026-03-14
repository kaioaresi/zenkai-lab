// Lab 04 — Graceful Shutdown
// Objetivo: Servidor que encerra graciosamente, drenando requests em andamento
//
// Execute: go run lab_04_shutdown.go
// Teste:
//   1. Em outro terminal: curl http://localhost:8084/slow (leva 5s)
//   2. Enquanto o request está em andamento, pressione Ctrl+C
//   3. Observe que o servidor espera o request terminar antes de encerrar

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

// ============================================================
// 1. Contador de requests em andamento
// ============================================================

var activeRequests int64

// ============================================================
// 2. Handlers
// ============================================================

func homeHandler(w http.ResponseWriter, r *http.Request) {
	atomic.AddInt64(&activeRequests, 1)
	defer atomic.AddInt64(&activeRequests, -1)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":         "Servidor com graceful shutdown",
		"active_requests": atomic.LoadInt64(&activeRequests),
		"time":            time.Now().Format(time.RFC3339),
	})
}

// slowHandler simula um request demorado para testar graceful shutdown
func slowHandler(w http.ResponseWriter, r *http.Request) {
	atomic.AddInt64(&activeRequests, 1)
	defer atomic.AddInt64(&activeRequests, -1)

	duration := 5 * time.Second
	log.Printf("[SLOW] Iniciando request lento (%v)...", duration)

	// Simula trabalho demorado, mas respeita o context do request
	select {
	case <-time.After(duration):
		log.Printf("[SLOW] Request lento concluído")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message": "request lento concluído com sucesso!",
		})
	case <-r.Context().Done():
		// O contexto foi cancelado (client desconectou ou shutdown)
		log.Printf("[SLOW] Request cancelado: %v", r.Context().Err())
		return
	}
}

// healthHandler retorna status do servidor
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":          "healthy",
		"active_requests": atomic.LoadInt64(&activeRequests),
	})
}

// ============================================================
// 3. Main — Graceful Shutdown
// ============================================================

func main() {
	fmt.Println("=== Graceful Shutdown ===")
	fmt.Println()

	// Configurando rotas
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/slow", slowHandler)
	mux.HandleFunc("/health", healthHandler)

	// Configurando o servidor com timeouts
	srv := &http.Server{
		Addr:         ":8084",
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ---- Passo 1: Iniciar servidor em goroutine ----
	// O servidor roda em uma goroutine separada para que o main()
	// possa ficar aguardando sinais de shutdown
	go func() {
		fmt.Printf("Servidor rodando em http://localhost%s\n", srv.Addr)
		fmt.Println("Rotas: / , /slow (5s), /health")
		fmt.Println()
		fmt.Println("Pressione Ctrl+C para iniciar graceful shutdown")
		fmt.Println()

		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("Erro no servidor: %v", err)
		}
	}()

	// ---- Passo 2: Escutar sinais de shutdown ----
	// signal.Notify redireciona sinais do SO para o channel
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Bloqueia até receber SIGINT (Ctrl+C) ou SIGTERM
	sig := <-quit
	log.Printf("Sinal recebido: %v", sig)
	log.Println("Iniciando graceful shutdown...")

	// ---- Passo 3: Shutdown com timeout ----
	// context.WithTimeout define o tempo máximo para drenar requests
	shutdownTimeout := 30 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	log.Printf("Aguardando até %v para requests em andamento terminarem...", shutdownTimeout)
	log.Printf("Requests ativos: %d", atomic.LoadInt64(&activeRequests))

	// srv.Shutdown:
	// 1. Para de aceitar novas conexões
	// 2. Aguarda requests em andamento terminarem
	// 3. Retorna nil se tudo terminou, ou ctx.Err() se excedeu timeout
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Shutdown forçado (timeout): %v", err)
	} else {
		log.Println("Todos os requests em andamento foram finalizados")
	}

	log.Println("Servidor encerrado com sucesso!")
}
