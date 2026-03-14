// Exercicio 01 — Dockerfile Multi-Stage
// Dificuldade: Medio
//
// OBJETIVO:
// Criar um Dockerfile multi-stage para a aplicacao Go abaixo.
//
// REQUISITOS DO DOCKERFILE:
// 1. Stage "builder":
//    - Base: golang:1.24-alpine
//    - Instalar: git
//    - Cache de dependencias: copiar go.mod/go.sum antes do codigo
//    - Compilar com CGO_ENABLED=0, GOOS=linux
//    - Usar -ldflags "-s -w" para reduzir tamanho
//    - Aceitar build-args: VERSION, GIT_COMMIT
//
// 2. Stage "runtime":
//    - Base: gcr.io/distroless/static-debian12:nonroot
//    - Copiar APENAS o binario do stage builder
//    - USER nonroot:nonroot
//    - EXPOSE 8080
//    - HEALTHCHECK usando o endpoint /health
//
// 3. A imagem final deve ter MENOS de 20MB
//
// ENTREGA:
// Crie um arquivo Dockerfile no mesmo diretorio com o conteudo.
// Teste com: docker build -t ex01-app . && docker run -p 8080:8080 ex01-app
//
// DICA:
// Revise o lab_00_dockerfile.go para os conceitos.

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

var (
	Version   = "dev"
	GitCommit = "unknown"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Hello from Go container!",
			"version": Version,
			"commit":  GitCommit,
		})
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"time":   time.Now().UTC().Format(time.RFC3339),
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server starting on :%s (version: %s)\n", port, Version)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
