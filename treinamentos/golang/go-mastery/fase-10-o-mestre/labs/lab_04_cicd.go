// Lab 04 — CI/CD com GitHub Actions
// Objetivo: Documentar e demonstrar uma pipeline CI/CD completa
// para projetos Go usando GitHub Actions.
//
// Execute: go run lab_04_cicd.go

package main

import "fmt"

func main() {
	fmt.Println("=== CI/CD com GitHub Actions para Go ===\n")

	// ============================================================
	// 1. PIPELINE COMPLETA
	// ============================================================
	fmt.Println("--- 1. GitHub Actions Workflow Completo ---")
	fmt.Println(`
  # .github/workflows/ci.yml
  name: CI/CD

  on:
    push:
      branches: [main, develop]
    pull_request:
      branches: [main]
    release:
      types: [created]

  env:
    GO_VERSION: '1.24'
    APP_NAME: minha-app

  jobs:
    # ============================================
    # Job 1: Lint — Verifica qualidade do codigo
    # ============================================
    lint:
      name: Lint
      runs-on: ubuntu-latest
      steps:
        - name: Checkout
          uses: actions/checkout@v4

        - name: Setup Go
          uses: actions/setup-go@v5
          with:
            go-version: ${{ env.GO_VERSION }}

        - name: golangci-lint
          uses: golangci/golangci-lint-action@v6
          with:
            version: latest
            args: --timeout=5m

    # ============================================
    # Job 2: Test — Testes com race detector
    # ============================================
    test:
      name: Test
      runs-on: ubuntu-latest
      steps:
        - uses: actions/checkout@v4

        - uses: actions/setup-go@v5
          with:
            go-version: ${{ env.GO_VERSION }}

        - name: Run tests
          run: go test -v -race -coverprofile=coverage.out -covermode=atomic ./...

        - name: Upload coverage
          uses: codecov/codecov-action@v4
          with:
            file: coverage.out
            token: ${{ secrets.CODECOV_TOKEN }}

    # ============================================
    # Job 3: Build — Compila binarios
    # ============================================
    build:
      name: Build
      needs: [lint, test]
      runs-on: ubuntu-latest
      strategy:
        matrix:
          goos: [linux, darwin, windows]
          goarch: [amd64, arm64]
          exclude:
            - goos: windows
              goarch: arm64
      steps:
        - uses: actions/checkout@v4

        - uses: actions/setup-go@v5
          with:
            go-version: ${{ env.GO_VERSION }}

        - name: Build
          env:
            GOOS: ${{ matrix.goos }}
            GOARCH: ${{ matrix.goarch }}
          run: |
            BINARY=${{ env.APP_NAME }}-${{ matrix.goos }}-${{ matrix.goarch }}
            if [ "${{ matrix.goos }}" = "windows" ]; then
              BINARY="${BINARY}.exe"
            fi
            CGO_ENABLED=0 go build \
              -ldflags "-s -w \
                -X main.Version=${{ github.ref_name }} \
                -X main.GitCommit=${{ github.sha }} \
                -X main.BuildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
              -o bin/${BINARY} .

        - uses: actions/upload-artifact@v4
          with:
            name: binary-${{ matrix.goos }}-${{ matrix.goarch }}
            path: bin/

    # ============================================
    # Job 4: Docker — Build e push da imagem
    # ============================================
    docker:
      name: Docker
      needs: [build]
      runs-on: ubuntu-latest
      if: github.ref == 'refs/heads/main' || startsWith(github.ref, 'refs/tags/')
      steps:
        - uses: actions/checkout@v4

        - name: Docker meta
          id: meta
          uses: docker/metadata-action@v5
          with:
            images: ghcr.io/${{ github.repository }}
            tags: |
              type=sha
              type=ref,event=tag
              type=raw,value=latest,enable={{is_default_branch}}

        - name: Login to GHCR
          uses: docker/login-action@v3
          with:
            registry: ghcr.io
            username: ${{ github.actor }}
            password: ${{ secrets.GITHUB_TOKEN }}

        - name: Build and push
          uses: docker/build-push-action@v5
          with:
            context: .
            push: true
            tags: ${{ steps.meta.outputs.tags }}
`)

	// ============================================================
	// 2. EXPLICACAO DE CADA ETAPA
	// ============================================================
	fmt.Println("--- 2. Explicacao das Etapas ---")
	fmt.Println(`
  1. LINT (golangci-lint):
     - Verifica estilo, erros comuns, performance
     - Roda ANTES dos testes (falha rapido)
     - Usa a action oficial: golangci/golangci-lint-action

  2. TEST (go test -race):
     - Roda TODOS os testes com race detector
     - Gera coverage report
     - Upload para Codecov (badge no README)
     - -covermode=atomic para testes concorrentes

  3. BUILD (matrix strategy):
     - Compila para multiplas plataformas em paralelo
     - matrix.goos x matrix.goarch = linux/amd64, darwin/arm64, etc
     - Injeta versao via ldflags
     - Upload como artifact para download

  4. DOCKER:
     - So roda em push para main ou tags
     - Build multi-stage (ver lab_00)
     - Push para GitHub Container Registry (GHCR)
     - Tags automaticas: sha, version, latest
`)

	// ============================================================
	// 3. GOLANGCI-LINT CONFIG
	// ============================================================
	fmt.Println("--- 3. .golangci.yml ---")
	fmt.Println(`
  # .golangci.yml
  linters:
    enable:
      - gofmt          # Formatacao padrao
      - goimports      # Imports organizados
      - govet          # Analise estatica oficial
      - errcheck       # Erros nao tratados
      - staticcheck    # Analise estatica avancada
      - unused         # Codigo nao utilizado
      - gosimple       # Simplificacoes sugeridas
      - ineffassign    # Atribuicoes sem efeito
      - misspell       # Erros de digitacao
      - gocritic       # Sugestoes de estilo
      - revive         # Substituto do golint

  linters-settings:
    govet:
      enable-all: true
    errcheck:
      check-type-assertions: true
    gocritic:
      enabled-tags:
        - diagnostic
        - style
        - performance

  issues:
    exclude-dirs:
      - vendor
      - testdata
    max-issues-per-linter: 50
    max-same-issues: 10
`)

	// ============================================================
	// 4. DICAS
	// ============================================================
	fmt.Println("--- 4. Dicas ---")
	fmt.Println(`
  - Setup Go action com cache: actions/setup-go@v5 ja cacheia modulos
  - Separar lint e test: falha rapida se lint falhar
  - Matrix build: compila todas as plataformas em paralelo
  - needs: [lint, test] garante ordem (build so se ambos passarem)
  - Secrets: use GitHub Secrets para tokens e credenciais
  - Branch protection: exija CI verde antes de merge
`)

	fmt.Println("---------------------------------------------")
	fmt.Println("PONTO CHAVE:")
	fmt.Println("  CI = Lint -> Test -> Build (automatico em cada push)")
	fmt.Println("  CD = Docker build + push (automatico em main/tags)")
	fmt.Println("  Matrix = compilacao paralela multi-plataforma")
	fmt.Println("  golangci-lint = padrao da industria para Go")
}
