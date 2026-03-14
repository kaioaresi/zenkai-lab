// Exercicio 06 — Projeto: Production Deploy Completo
// Dificuldade: Desafio
//
// OBJETIVO:
// Criar toda a infraestrutura de deploy para uma aplicacao Go em producao.
//
// REQUISITOS:
// Voce deve criar os seguintes arquivos alem deste:
//
// 1. Dockerfile (multi-stage):
//    - Builder com golang:1.24-alpine
//    - Runtime com distroless
//    - Version injection via build-args
//    - UPX compression (opcional)
//    - Healthcheck configurado
//
// 2. compose.yml:
//    - Servico app (build local)
//    - Servico postgres (16-alpine)
//    - Servico redis (7-alpine)
//    - Volumes persistentes
//    - Healthchecks em todos os servicos
//    - Network customizada
//
// 3. Makefile:
//    - build, test, lint, docker, compose-up, compose-down, clean, help
//    - Version injection automatica
//    - Cross-compilation
//
// 4. .github/workflows/ci.yml:
//    - Lint, test, build (matrix), docker push
//
// 5. .golangci.yml:
//    - Linters: gofmt, govet, errcheck, staticcheck, gosimple, unused
//
// A APLICACAO (abaixo) ja esta pronta:
// - HTTP server com graceful shutdown
// - Health check endpoint
// - Version endpoint
// - Configuracao via variaveis de ambiente
//
// TESTE:
//   make docker-run    # Deve subir e responder em :8080
//   curl localhost:8080/health
//   curl localhost:8080/version

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

var (
	Version   = "dev"
	GitCommit = "unknown"
	BuildDate = "unknown"
)

func main() {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status":     "healthy",
			"time":       time.Now().UTC().Format(time.RFC3339),
			"goroutines": runtime.NumGoroutine(),
		})
	})

	// Version
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"version":    Version,
			"git_commit": GitCommit,
			"build_date": BuildDate,
			"go_version": runtime.Version(),
		})
	})

	// App
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"service": "production-app",
			"version": Version,
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		fmt.Printf("Server starting on :%s (version: %s)\n", port, Version)
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Esperar sinal de shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	fmt.Printf("\nRecebido sinal %s, iniciando graceful shutdown...\n", sig)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Shutdown error: %v", err)
	}

	fmt.Println("Server encerrado com sucesso")
}
