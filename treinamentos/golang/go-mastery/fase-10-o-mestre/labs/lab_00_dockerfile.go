// Lab 00 — Dockerfile Multi-Stage para Go
// Objetivo: Entender os conceitos de containerizacao de aplicacoes Go
// com multi-stage build, distroless, e otimizacao de binario.
//
// Execute: go run lab_00_dockerfile.go

package main

import "fmt"

func main() {
	fmt.Println("=== Dockerfile Multi-Stage para Go ===\n")

	// ============================================================
	// 1. POR QUE MULTI-STAGE?
	// ============================================================
	fmt.Println("--- 1. Por que Multi-Stage Build? ---")
	fmt.Println(`
  Sem multi-stage:
    golang:1.24 image = ~1.5GB (tem compilador, ferramentas, SO completo)
    Sua app final     = ~15MB

  Com multi-stage:
    Stage 1 (builder): usa golang:1.24 para COMPILAR
    Stage 2 (runtime): usa distroless (~2MB) para EXECUTAR
    Imagem final      = ~17MB (binario + base minima)

  Reducao: de ~1.5GB para ~17MB = 98% menor!
`)

	// ============================================================
	// 2. DOCKERFILE COMPLETO
	// ============================================================
	fmt.Println("--- 2. Dockerfile Multi-Stage Completo ---")
	fmt.Println(`
  # ============================================
  # Stage 1: BUILDER (tem TUDO para compilar)
  # ============================================
  FROM golang:1.24-alpine AS builder

  # Dependencias de build
  RUN apk add --no-cache git upx

  WORKDIR /build

  # Cache de dependencias (layer cache do Docker)
  # Copiar go.mod/go.sum ANTES do codigo = cache de download
  COPY go.mod go.sum ./
  RUN go mod download

  # Copiar codigo fonte
  COPY . .

  # Build arguments para version injection
  ARG VERSION=dev
  ARG GIT_COMMIT=unknown
  ARG BUILD_DATE=unknown

  # Compilar binario ESTATICO otimizado
  RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
      -ldflags "-s -w \
          -X main.Version=${VERSION} \
          -X main.GitCommit=${GIT_COMMIT} \
          -X main.BuildDate=${BUILD_DATE}" \
      -o /app/server .

  # Comprimir binario (opcional, reduz ~60%)
  RUN upx --best --lzma /app/server

  # ============================================
  # Stage 2: RUNTIME (MINIMO para executar)
  # ============================================
  FROM gcr.io/distroless/static-debian12:nonroot

  COPY --from=builder /app/server /server

  USER nonroot:nonroot
  EXPOSE 8080

  HEALTHCHECK --interval=30s --timeout=3s \
      CMD ["/server", "health"]

  ENTRYPOINT ["/server"]
  CMD ["serve", "--host", "0.0.0.0", "--port", "8080"]
`)

	// ============================================================
	// 3. CONCEITOS CHAVE
	// ============================================================
	fmt.Println("--- 3. Conceitos Chave ---")
	fmt.Println(`
  CGO_ENABLED=0:
    - Desabilita C interop (cgo)
    - Gera binario 100% estatico (sem dependencia de libc)
    - OBRIGATORIO para distroless (nao tem libc!)

  -ldflags "-s -w":
    -s = remove symbol table (debug symbols)
    -w = remove DWARF debugging info
    Reducao tipica: 20-30% menor

  UPX (Ultimate Packer for Executables):
    - Comprime o binario executavel
    - Reducao tipica: 50-70%
    - Trade-off: startup ~50ms mais lento (descomprime em memoria)
    - Bom para: CLI tools, containers
    - Evite para: apps com startup critico

  Distroless:
    - Imagem base do Google sem NADA alem do runtime
    - Sem shell, sem package manager, sem utilities
    - Beneficio: superficie de ataque MINIMA
    - Se precisa de shell para debug: use alpine no lugar

  Layer Cache:
    - COPY go.mod go.sum ./ + RUN go mod download ANTES de COPY . .
    - Se codigo muda mas deps nao, Docker reutiliza cache de download
    - Economiza MINUTOS em cada rebuild
`)

	// ============================================================
	// 4. COMANDOS DE BUILD
	// ============================================================
	fmt.Println("--- 4. Comandos de Build ---")
	fmt.Println(`
  # Build basico
  docker build -t minha-app .

  # Build com version injection
  docker build \
    --build-arg VERSION=$(git describe --tags --always) \
    --build-arg GIT_COMMIT=$(git rev-parse --short HEAD) \
    --build-arg BUILD_DATE=$(date -u +%%Y-%%m-%%dT%%H:%%M:%%SZ) \
    -t minha-app:v1.0.0 .

  # Verificar tamanho
  docker images minha-app

  # Executar
  docker run -p 8080:8080 minha-app:v1.0.0

  # Inspecionar (ver layers)
  docker history minha-app:v1.0.0
`)

	fmt.Println("---------------------------------------------")
	fmt.Println("PONTO CHAVE:")
	fmt.Println("  Go + Docker = combinacao perfeita")
	fmt.Println("  Binario estatico = nao precisa de runtime")
	fmt.Println("  Multi-stage = imagem final ~15-20MB")
	fmt.Println("  Distroless = seguranca maxima")
}
