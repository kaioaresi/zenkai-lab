# Fase 10 — O Mestre Completo

> **Pergunta Gatilho:** "Por que Go é ideal para containers e cloud-native — gerando um binário único de 10MB que roda em qualquer lugar?"

## Analogia Feynman

Imagine que você construiu uma máquina incrível na sua oficina. Agora precisa **entregar no cliente**. Na maioria das linguagens, você precisa enviar: a máquina + o manual + as ferramentas de montagem + o combustível especial + o operador treinado. Em Go, você envia **um único pacote selado** que já tem tudo dentro (binário estático). O cliente só liga na tomada (executa).

**Docker multi-stage** é como uma fábrica com duas salas: na primeira sala (builder) você tem TODAS as ferramentas para montar a máquina. Na segunda sala (runtime) você coloca APENAS a máquina finalizada. O resultado? Uma imagem de 15MB em vez de 1.5GB.

> **Para DevOps/SRE/Platform Engineers:**
> Day-2 operations: rollout strategies, canary deploys, runbooks automatizados, SLO/SLI com métricas Go, profiling de serviços em produção com pprof.

## Conceitos Fundamentais

### Dockerfile Multi-Stage

```dockerfile
# ============================================
# Stage 1: BUILDER (tem TUDO para compilar)
# ============================================
FROM golang:1.24-alpine AS builder

# Dependências de build
RUN apk add --no-cache git upx

WORKDIR /build

# Cache de dependências (layer cache do Docker)
COPY go.mod go.sum ./
RUN go mod download

# Copiar código fonte
COPY . .

# Build arguments para version injection
ARG VERSION=dev
ARG GIT_COMMIT=unknown
ARG BUILD_DATE=unknown

# Compilar binário estático otimizado
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags "-s -w \
        -X main.Version=${VERSION} \
        -X main.GitCommit=${GIT_COMMIT} \
        -X main.BuildDate=${BUILD_DATE}" \
    -o /app/server .

# Comprimir binário (opcional, reduz ~60%)
RUN upx --best --lzma /app/server

# ============================================
# Stage 2: RUNTIME (MÍNIMO para executar)
# ============================================
FROM gcr.io/distroless/static-debian12:nonroot

# Copiar apenas o binário
COPY --from=builder /app/server /server

# Usuário não-root (segurança)
USER nonroot:nonroot

# Porta e healthcheck
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s \
    CMD ["/server", "health"]

ENTRYPOINT ["/server"]
CMD ["serve", "--host", "0.0.0.0", "--port", "8080"]
```

### Docker Compose

```yaml
# compose.yml
services:
  app:
    build:
      context: .
      args:
        VERSION: ${VERSION:-dev}
        GIT_COMMIT: ${GIT_COMMIT:-unknown}
    ports:
      - "8080:8080"
    environment:
      - MYTOOL_LOG_LEVEL=info
      - MYTOOL_DB_HOST=postgres
      - MYTOOL_DB_PORT=5432
    depends_on:
      postgres:
        condition: service_healthy
    restart: unless-stopped

  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: mytool
      POSTGRES_USER: app
      POSTGRES_PASSWORD: ${DB_PASSWORD:-secret}
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U app"]
      interval: 10s
      timeout: 5s
      retries: 5

volumes:
  pgdata:
```

### Makefile Profissional

```makefile
# Variáveis
APP_NAME := mytool
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS := -ldflags "-s -w \
	-X main.Version=$(VERSION) \
	-X main.GitCommit=$(GIT_COMMIT) \
	-X main.BuildDate=$(BUILD_DATE)"

.PHONY: all build test lint clean docker

all: lint test build

## Build
build:
	@echo "Building $(APP_NAME) $(VERSION)..."
	CGO_ENABLED=0 go build $(LDFLAGS) -o bin/$(APP_NAME) .

build-all: ## Cross-compile para Linux, macOS, Windows
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o bin/$(APP_NAME)-linux-amd64 .
	GOOS=linux   GOARCH=arm64 go build $(LDFLAGS) -o bin/$(APP_NAME)-linux-arm64 .
	GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o bin/$(APP_NAME)-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/$(APP_NAME)-windows-amd64.exe .

## Test
test:
	go test -v -race -cover ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## Lint
lint:
	golangci-lint run ./...

## Docker
docker:
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg GIT_COMMIT=$(GIT_COMMIT) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		-t $(APP_NAME):$(VERSION) .

docker-run: docker
	docker run -p 8080:8080 $(APP_NAME):$(VERSION)

## Clean
clean:
	rm -rf bin/ coverage.out coverage.html

## Help
help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'
```

### Version Injection

```go
// internal/version/version.go
package version

// Definidas em tempo de build via -ldflags
var (
    Version   = "dev"
    GitCommit = "unknown"
    BuildDate = "unknown"
)

func Info() string {
    return fmt.Sprintf("%s (commit: %s, built: %s)", Version, GitCommit, BuildDate)
}
```

### golangci-lint

```yaml
# .golangci.yml
linters:
  enable:
    - gofmt
    - goimports
    - govet
    - errcheck
    - staticcheck
    - unused
    - gosimple
    - ineffassign
    - misspell
    - gocritic
    - revive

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
  max-issues-per-linter: 50
```

### Profiling com pprof

```go
import _ "net/http/pprof"

// Adicionar endpoint de profiling
go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()
```

```bash
# CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# Memory profile
go tool pprof http://localhost:6060/debug/pprof/heap

# Goroutine profile
go tool pprof http://localhost:6060/debug/pprof/goroutine

# Visualizar no browser
go tool pprof -http=:8081 cpu.prof
```

### GitHub Actions CI/CD

```yaml
# .github/workflows/ci.yml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.24'
      - uses: golangci/golangci-lint-action@v6
        with:
          version: latest

  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.24'
      - run: go test -v -race -coverprofile=coverage.out ./...
      - uses: codecov/codecov-action@v4
        with:
          file: coverage.out

  build:
    needs: [lint, test]
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.24'
      - run: make build-all
      - uses: actions/upload-artifact@v4
        with:
          name: binaries
          path: bin/

  docker:
    needs: [build]
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/main'
    steps:
      - uses: actions/checkout@v4
      - uses: docker/build-push-action@v5
        with:
          push: false
          tags: mytool:${{ github.sha }}
```

### gRPC — Comunicação entre Serviços

```go
// 1. Definir o serviço em Protobuf (service.proto)
// syntax = "proto3";
// service ItemService {
//   rpc GetItem(GetItemRequest) returns (Item);
//   rpc ListItems(ListRequest) returns (stream Item);
// }

// 2. Gerar código Go:
// protoc --go_out=. --go-grpc_out=. service.proto

// 3. Implementar o servidor
type itemServer struct {
    pb.UnimplementedItemServiceServer
    store ItemStore
}

func (s *itemServer) GetItem(ctx context.Context, req *pb.GetItemRequest) (*pb.Item, error) {
    item, err := s.store.Get(ctx, req.Id)
    if err != nil {
        return nil, status.Errorf(codes.NotFound, "item not found: %v", err)
    }
    return item, nil
}

// 4. Interceptors (middleware para gRPC)
func LoggingInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler) (any, error) {
    start := time.Now()
    resp, err := handler(ctx, req)
    log.Printf("gRPC %s took %v", info.FullMethod, time.Since(start))
    return resp, err
}

// 5. Iniciar servidor
lis, _ := net.Listen("tcp", ":50051")
srv := grpc.NewServer(grpc.UnaryInterceptor(LoggingInterceptor))
pb.RegisterItemServiceServer(srv, &itemServer{store: store})
srv.Serve(lis)
```

### OpenTelemetry — Observabilidade

```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/trace"
    "go.opentelemetry.io/otel/metric"
)

// Tracing
tracer := otel.Tracer("meu-servico")
ctx, span := tracer.Start(ctx, "processar-item")
defer span.End()
span.SetAttributes(attribute.String("item.id", id))

// Metrics
meter := otel.Meter("meu-servico")
counter, _ := meter.Int64Counter("requests_total")
counter.Add(ctx, 1, metric.WithAttributes(attribute.String("method", "GET")))

// Histogram para latência
histogram, _ := meter.Float64Histogram("request_duration_ms")
histogram.Record(ctx, float64(time.Since(start).Milliseconds()))

// Exporters: Jaeger (tracing), Prometheus (metrics), OTLP (ambos)
```

### Delve (dlv) — Debugger para Go

```bash
# Instalar
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug interativo
dlv debug main.go

# Comandos básicos dentro do dlv:
# break main.go:42      — breakpoint na linha 42
# continue (c)          — continuar execução
# next (n)              — próxima linha
# step (s)              — entrar na função
# print (p) variavel    — imprimir valor
# goroutines            — listar goroutines
# goroutine N           — trocar para goroutine N
# stack (bt)            — backtrace

# Debug remoto (para containers)
dlv debug --headless --listen=:2345 --api-version=2
# Conectar do VS Code com launch.json "remotePath"
```

### go tool trace

```bash
# Gerar trace em testes
go test -trace=trace.out ./...

# Visualizar no browser
go tool trace trace.out

# O trace mostra:
# - Timeline de goroutines
# - Scheduler latency
# - Syscalls e bloqueios
# - GC pauses
# - Network I/O
```

### Escape Analysis

```bash
# Ver decisões de alocação do compilador
go build -gcflags='-m' ./...

# Output mais detalhado
go build -gcflags='-m -m' ./...

# Exemplo de output:
# ./main.go:10:6: moved to heap: x    ← variável escapou para o heap
# ./main.go:15:2: s does not escape   ← ficou na stack (mais rápido)

# Regras gerais:
# - Ponteiros retornados → escapam para heap
# - Interfaces → podem causar escape
# - Closures capturando variáveis → podem causar escape
# - Slices grandes ou de tamanho desconhecido → heap
```

### Go Memory Model

```go
// O Go Memory Model define quando leituras em uma goroutine
// podem observar escritas feitas em outra goroutine.

// Garantias de happens-before:
// 1. Dentro da mesma goroutine: ordem do programa
// 2. sync.Mutex: Unlock() happens-before Lock()
// 3. Channel: send happens-before receive
// 4. sync.Once: f() happens-before Once.Do(f) retornar
// 5. sync.WaitGroup: Done() happens-before Wait()

// ❌ NÃO faça: compartilhar dados sem sincronização
// ✅ FAÇA: use channels, mutexes ou atomic
// Sempre rode com -race em desenvolvimento!
```

### Kubernetes client-go — Falando com o Cluster

> client-go é como ter uma linha direta com o control plane do Kubernetes. Em vez de executar `kubectl get pods`, você faz isso programaticamente.

#### Conectando ao cluster

```go
import (
    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/tools/clientcmd"
    "k8s.io/client-go/rest"
)

func NewK8sClient() (*kubernetes.Clientset, error) {
    // Em ambiente local: usa kubeconfig
    config, err := clientcmd.BuildConfigFromFlags("",
        filepath.Join(os.Getenv("HOME"), ".kube", "config"))
    if err != nil {
        // Em pod: usa service account automaticamente
        config, err = rest.InClusterConfig()
        if err != nil {
            return nil, err
        }
    }
    return kubernetes.NewForConfig(config)
}
```

#### Listando pods

```go
pods, err := clientset.CoreV1().Pods("default").List(ctx, metav1.ListOptions{
    LabelSelector: "app=api-gateway",
})
for _, pod := range pods.Items {
    fmt.Printf("Pod: %s | Status: %s | IP: %s\n",
        pod.Name, pod.Status.Phase, pod.Status.PodIP)
}
```

#### Watch events com Informers

```go
factory := informers.NewSharedInformerFactory(clientset, 30*time.Second)
podInformer := factory.Core().V1().Pods().Informer()

podInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
    AddFunc:    func(obj interface{}) { fmt.Println("Pod criado") },
    UpdateFunc: func(old, new interface{}) { fmt.Println("Pod atualizado") },
    DeleteFunc: func(obj interface{}) { fmt.Println("Pod removido") },
})

factory.Start(ctx.Done())
factory.WaitForCacheSync(ctx.Done())
```

> **Fonte:** Go for DevOps (Packt), Cap. 9

---

### Prometheus Instrumentation — Métricas Custom

> Prometheus é como um médico que faz check-up periódico — ele vem até você e pergunta como você está.

#### Tipos de métricas

| Tipo | Comportamento | Exemplo |
|------|--------------|---------|
| **Counter** | Só sobe | `http_requests_total` |
| **Gauge** | Sobe e desce | `goroutines_active` |
| **Histogram** | Distribuição (buckets) | `request_duration_seconds` |
| **Summary** | Percentis (client-side) | `response_size_bytes` |

#### Expondo métricas

```go
import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var requestDuration = prometheus.NewHistogramVec(
    prometheus.HistogramOpts{
        Name:    "http_request_duration_seconds",
        Help:    "Duração das requests HTTP",
        Buckets: prometheus.DefBuckets,
    },
    []string{"method", "path", "status"},
)

func init() {
    prometheus.MustRegister(requestDuration)
}

// Middleware que coleta métricas
func metricsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)
        duration := time.Since(start).Seconds()
        requestDuration.WithLabelValues(r.Method, r.URL.Path, "200").Observe(duration)
    })
}

// Endpoint /metrics
http.Handle("/metrics", promhttp.Handler())
```

> **Fonte:** Go for DevOps (Packt), Cap. 4

---

### Chaos Engineering — Resiliência na Prática

> Chaos Engineering é como um simulado de incêndio — você causa o problema de propósito para saber se está preparado.

#### Circuit Breaker com sony/gobreaker

```go
import "github.com/sony/gobreaker/v2"

cb := gobreaker.NewCircuitBreaker[[]byte](gobreaker.Settings{
    Name:        "external-api",
    MaxRequests: 3,                // requests permitidos em half-open
    Interval:    10 * time.Second, // janela de contagem de falhas
    Timeout:     30 * time.Second, // tempo em open antes de half-open
    ReadyToTrip: func(counts gobreaker.Counts) bool {
        return counts.ConsecutiveFailures > 5
    },
})

result, err := cb.Execute(func() ([]byte, error) {
    return callExternalAPI()
})
```

#### Health checks avançados

```go
type HealthChecker interface {
    Name() string
    Check(ctx context.Context) error
}

func healthHandler(checkers []HealthChecker) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        results := make(map[string]string)
        healthy := true
        for _, checker := range checkers {
            if err := checker.Check(r.Context()); err != nil {
                results[checker.Name()] = err.Error()
                healthy = false
            } else {
                results[checker.Name()] = "ok"
            }
        }
        if !healthy {
            w.WriteHeader(http.StatusServiceUnavailable)
        }
        json.NewEncoder(w).Encode(results)
    }
}
```

> **Fonte:** Go for DevOps (Packt), Cap. 11

---

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | Dockerfile | [lab_00_dockerfile.go](labs/lab_00_dockerfile.go) | Multi-stage build |
| 01 | Makefile | [lab_01_makefile.go](labs/lab_01_makefile.go) | Build automation |
| 02 | Version | [lab_02_version.go](labs/lab_02_version.go) | ldflags injection |
| 03 | Profiling | [lab_03_profiling.go](labs/lab_03_profiling.go) | pprof |
| 04 | CI/CD | [lab_04_cicd.go](labs/lab_04_cicd.go) | GitHub Actions |
| 05 | gRPC | [lab_05_grpc.go](labs/lab_05_grpc.go) | Protobuf, server, client |
| 06 | Observabilidade | [lab_06_observability.go](labs/lab_06_observability.go) | Tracing, metrics |
| 07 | Debugger | [lab_07_debugger.go](labs/lab_07_debugger.go) | dlv, trace |
| 08 | Kubernetes client-go | [lab_08_client_go.go](labs/lab_08_client_go.go) | Clientset, informers |
| 09 | Prometheus | [lab_09_prometheus.go](labs/lab_09_prometheus.go) | Counter, histogram, /metrics |
| 10 | Chaos Engineering | [lab_10_chaos.go](labs/lab_10_chaos.go) | Circuit breaker, health checks |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Dockerfile Multi-Stage | [ex_01_dockerfile.go](exercicios/ex_01_dockerfile.go) | Médio |
| 02 | Docker Compose | [ex_02_compose.go](exercicios/ex_02_compose.go) | Médio |
| 03 | Makefile Completo | [ex_03_makefile.go](exercicios/ex_03_makefile.go) | Médio |
| 04 | Version Injection | [ex_04_version.go](exercicios/ex_04_version.go) | Fácil |
| 05 | CI Pipeline | [ex_05_ci.go](exercicios/ex_05_ci.go) | Difícil |
| 06 | **Projeto: Production Deploy** | [ex_06_production.go](exercicios/ex_06_production.go) | Desafio |
| 07 | gRPC Service | [ex_07_grpc.go](exercicios/ex_07_grpc.go) | Difícil |
| 08 | Observabilidade com OpenTelemetry | [ex_08_observability.go](exercicios/ex_08_observability.go) | Difícil |
| 09 | Escape Analysis | [ex_09_escape.go](exercicios/ex_09_escape.go) | Médio |
| 10 | Kubernetes client-go | [ex_10_client_go.go](exercicios/ex_10_client_go.go) | Difícil |
| 11 | Prometheus Metrics | [ex_11_prometheus.go](exercicios/ex_11_prometheus.go) | Difícil |
| 12 | Circuit Breaker | [ex_12_circuit_breaker.go](exercicios/ex_12_circuit_breaker.go) | Difícil |

## Critérios de Conclusão

- [ ] Criar Dockerfile multi-stage com distroless
- [ ] Docker Compose com app + banco de dados
- [ ] Makefile com build, test, lint, docker
- [ ] Injetar versão via ldflags
- [ ] Configurar golangci-lint
- [ ] Pipeline CI/CD no GitHub Actions
- [ ] Criar serviço gRPC básico com interceptors
- [ ] Instrumentar código com OpenTelemetry (tracing + metrics)
- [ ] Debugar aplicação com dlv
- [ ] Analisar escape analysis com `go build -gcflags='-m'`
- [ ] Conectar ao Kubernetes com client-go e listar recursos
- [ ] Instrumentar aplicação com métricas Prometheus
- [ ] Implementar circuit breaker para chamadas externas
- [ ] Completar todos os 12 exercícios

## Próximo Passo

[Desafio Final — Mini Infra Vision Analyzer](../desafio-final/)

---

*Referência: https://docs.docker.com/language/golang/, https://go.dev/blog/pprof*
