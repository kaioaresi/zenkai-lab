// Lab 01 — Makefile para Projetos Go
// Objetivo: Documentar e demonstrar um Makefile profissional
// com build, test, lint, cross-compilation e Docker.
//
// Execute: go run lab_01_makefile.go

package main

import "fmt"

func main() {
	fmt.Println("=== Makefile para Projetos Go ===\n")

	// ============================================================
	// 1. POR QUE MAKEFILE?
	// ============================================================
	fmt.Println("--- 1. Por que usar Makefile? ---")
	fmt.Println(`
  - Padroniza comandos: "make build" em vez de lembrar flags
  - Documenta como construir o projeto
  - Automatiza tarefas repetitivas
  - Funciona em qualquer sistema com make instalado
  - Permite cross-compilation facil
  - Injeta versao/commit automaticamente
`)

	// ============================================================
	// 2. MAKEFILE COMPLETO
	// ============================================================
	fmt.Println("--- 2. Makefile Profissional Completo ---")
	fmt.Println(`
# ============================================================
# Variaveis
# ============================================================
APP_NAME := minha-app
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS := -ldflags "-s -w \
	-X main.Version=$(VERSION) \
	-X main.GitCommit=$(GIT_COMMIT) \
	-X main.BuildDate=$(BUILD_DATE)"

.PHONY: all build test lint clean docker help

# Target padrao
all: lint test build

# ============================================================
# Build
# ============================================================
build: ## Compilar para plataforma atual
	@echo "Building $(APP_NAME) $(VERSION)..."
	CGO_ENABLED=0 go build $(LDFLAGS) -o bin/$(APP_NAME) .

build-all: ## Cross-compile para todas as plataformas
	@echo "Cross-compiling..."
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o bin/$(APP_NAME)-linux-amd64 .
	GOOS=linux   GOARCH=arm64 go build $(LDFLAGS) -o bin/$(APP_NAME)-linux-arm64 .
	GOOS=darwin  GOARCH=amd64 go build $(LDFLAGS) -o bin/$(APP_NAME)-darwin-amd64 .
	GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o bin/$(APP_NAME)-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/$(APP_NAME)-windows-amd64.exe .

# ============================================================
# Test
# ============================================================
test: ## Rodar testes com race detector
	go test -v -race -count=1 ./...

test-short: ## Rodar apenas testes rapidos
	go test -v -short -race ./...

test-coverage: ## Gerar relatorio de coverage
	go test -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"
	@go tool cover -func=coverage.out | tail -1

bench: ## Rodar benchmarks
	go test -bench=. -benchmem -run=^$$ ./...

# ============================================================
# Lint
# ============================================================
lint: ## Rodar linter
	golangci-lint run ./...

fmt: ## Formatar codigo
	gofmt -s -w .
	goimports -w .

vet: ## Rodar go vet
	go vet ./...

# ============================================================
# Docker
# ============================================================
docker: ## Build Docker image
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		-t $(APP_NAME):$(VERSION) .

docker-run: docker ## Build e executar container
	docker run -p 8080:8080 $(APP_NAME):$(VERSION)

compose-up: ## Subir com docker compose
	docker compose up -d

compose-down: ## Parar docker compose
	docker compose down

# ============================================================
# Ferramentas
# ============================================================
tools: ## Instalar ferramentas de desenvolvimento
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/go-delve/delve/cmd/dlv@latest

# ============================================================
# Clean
# ============================================================
clean: ## Limpar artefatos
	rm -rf bin/ coverage.out coverage.html

# ============================================================
# Help
# ============================================================
help: ## Mostrar esta ajuda
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'
`)

	// ============================================================
	// 3. COMANDOS MAIS USADOS
	// ============================================================
	fmt.Println("--- 3. Comandos Mais Usados ---")
	fmt.Println(`
  make              # Roda lint + test + build (target "all")
  make build        # Compila para plataforma atual
  make build-all    # Cross-compile todas plataformas
  make test         # Testes com race detector
  make test-coverage # Gera coverage.html
  make lint         # Roda golangci-lint
  make docker       # Build imagem Docker
  make clean        # Remove artefatos
  make help         # Lista todos os targets
`)

	// ============================================================
	// 4. CROSS-COMPILATION
	// ============================================================
	fmt.Println("--- 4. Cross-Compilation ---")
	fmt.Println(`
  Go suporta cross-compilation nativo!
  Basta definir GOOS e GOARCH:

  GOOS=linux   GOARCH=amd64   # Linux x86_64
  GOOS=linux   GOARCH=arm64   # Linux ARM (Raspberry Pi, AWS Graviton)
  GOOS=darwin  GOARCH=arm64   # macOS Apple Silicon (M1/M2/M3)
  GOOS=windows GOARCH=amd64   # Windows x86_64

  Compilando no macOS para Linux:
    GOOS=linux GOARCH=amd64 go build -o app-linux .

  O binario gerado roda no Linux sem nenhuma dependencia!
`)

	fmt.Println("---------------------------------------------")
	fmt.Println("PONTO CHAVE:")
	fmt.Println("  make = interface padrao para qualquer projeto Go")
	fmt.Println("  make help = documentacao viva dos comandos")
	fmt.Println("  Cross-compilation = nativo em Go, sem toolchain extra")
}
