# Fase 09 — A Arquitetura Limpa

> **Pergunta Gatilho:** "Como um sistema com 435 arquivos Go consegue ser testável, extensível e manutenível sem virar uma bola de lama?"

## Analogia Feynman

Imagine que seu código é um hospital. Na **arquitetura espaguete**, médicos, enfermeiros, farmácia e administração estão todos na mesma sala — qualquer mudança na farmácia afeta os médicos. Na **arquitetura hexagonal**, cada departamento tem suas portas (ports) e conectores (adapters). A farmácia não sabe se o pedido veio do pronto-socorro ou da UTI — ela recebe pela porta e entrega pela porta. Se trocar o sistema de estoque da farmácia, nenhum médico precisa mudar seu modo de trabalhar.

O infra-vision-analyzer é exatamente assim: as interfaces (`ports/`) definem os contratos, as implementações (`adapters/`) podem ser trocadas sem mexer nos handlers.

> **Para DevOps/SRE/Platform Engineers:**
> O controller pattern de Kubernetes É arquitetura hexagonal: o reconciler é um port, o client-go é um adapter, o CRD é o domain model. Entender hexagonal é entender como operators funcionam.

## Conceitos Fundamentais

### Arquitetura Hexagonal (Ports & Adapters)

```
                    ┌─────────────────────────────────┐
                    │          ADAPTERS (IN)           │
                    │  HTTP Handlers  │  CLI Commands  │
                    └────────┬────────┴────────┬───────┘
                             │                 │
                    ┌────────▼─────────────────▼───────┐
                    │           PORTS (IN)              │
                    │  Interfaces que o CORE expõe      │
                    │  (como o core quer ser CHAMADO)   │
                    └────────────────┬──────────────────┘
                                    │
                    ┌───────────────▼───────────────────┐
                    │           CORE DOMAIN             │
                    │  Models, Business Logic, Rules    │
                    │  (NÃO depende de nada externo)    │
                    └───────────────┬───────────────────┘
                                    │
                    ┌───────────────▼───────────────────┐
                    │          PORTS (OUT)              │
                    │  Interfaces que o CORE precisa     │
                    │  (como o core quer CHAMAR outros)  │
                    └────────┬─────────────────┬────────┘
                             │                 │
                    ┌────────▼─────────────────▼────────┐
                    │         ADAPTERS (OUT)             │
                    │  Memory Store │ Postgres │ Redis   │
                    └──────────────────────────────────┘
```

### Ports (Interfaces como Contratos)

```go
// internal/api/ports/store.go
// Interface Segregation Principle — interfaces pequenas e focadas

// ScanRepository — operações de Scan
type ScanRepository interface {
    CreateScan(ctx context.Context, job *core.ScanJob) error
    GetScan(ctx context.Context, id string) (*core.ScanJob, error)
    UpdateScan(ctx context.Context, id string, update func(*core.ScanJob)) error
    ListScans(ctx context.Context) ([]*core.ScanJob, error)
}

// ResourceRepository — operações de Resource
type ResourceRepository interface {
    UpsertResources(ctx context.Context, scanID string, resources []model.Resource) error
    GetResource(ctx context.Context, id string) (*model.Resource, error)
    ListResources(ctx context.Context, opts ListOptions) ([]model.Resource, int, error)
}

// FindingRepository — operações de Finding
type FindingRepository interface {
    SaveFindings(ctx context.Context, scanID string, findings []model.Finding) error
    GetFinding(ctx context.Context, id string) (*model.Finding, error)
    ListFindings(ctx context.Context, opts ListOptions) ([]model.Finding, int, error)
}

// ScanStore — interface COMPOSTA (para quem precisa de tudo)
type ScanStore interface {
    ScanRepository
    ResourceRepository
    FindingRepository
}
```

```go
// internal/api/ports/scanner.go
type Scanner interface {
    Name() string
    Scan(ctx context.Context, opts ScanOptions) (*ScanResult, error)
}

// internal/api/ports/service_factory.go
type ServiceFactory interface {
    GetOrCreateVectorStore(ctx context.Context, config VectorStoreConfig) (VectorStorePort, error)
    GetOrCreateLLM(ctx context.Context, config LLMConfig) (llms.Model, error)
    Close() error
}
```

### Core Domain

```go
// internal/api/core/scan.go
// Modelos de domínio — NÃO dependem de nada externo

type ScanJob struct {
    ID          string
    Status      ScanStatus
    Target      string
    StartedAt   time.Time
    CompletedAt *time.Time
    Resources   int
    Findings    int
    Error       string
}

type ScanStatus string

const (
    ScanStatusPending   ScanStatus = "pending"
    ScanStatusRunning   ScanStatus = "running"
    ScanStatusCompleted ScanStatus = "completed"
    ScanStatusFailed    ScanStatus = "failed"
)

// Domain errors
type AppError struct {
    Code       string
    Message    string
    HTTPStatus int
    Err        error
}
```

### Adapters (Implementações)

```go
// internal/api/adapters/memory/store.go
// Implementação in-memory para desenvolvimento e testes

type Store struct {
    mu        sync.RWMutex
    scans     map[string]*core.ScanJob
    resources map[string][]model.Resource
    findings  map[string][]model.Finding
}

func NewStore() *Store {
    return &Store{
        scans:     make(map[string]*core.ScanJob),
        resources: make(map[string][]model.Resource),
        findings:  make(map[string][]model.Finding),
    }
}

// Implementa ScanRepository
func (s *Store) CreateScan(ctx context.Context, job *core.ScanJob) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.scans[job.ID] = job
    return nil
}

func (s *Store) GetScan(ctx context.Context, id string) (*core.ScanJob, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    job, ok := s.scans[id]
    if !ok {
        return nil, domain.ErrNotFound("scan")
    }
    return job, nil
}

// Implementa ResourceRepository
func (s *Store) UpsertResources(ctx context.Context, scanID string, resources []model.Resource) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.resources[scanID] = resources
    return nil
}
```

### Factory Pattern (com Cache Thread-Safe)

```go
// internal/api/adapters/service_factory.go
type DefaultServiceFactory struct {
    vectorStores   map[string]ports.VectorStorePort
    vectorStoresMu sync.RWMutex
    llms           map[string]llms.Model
    llmsMu         sync.RWMutex
}

func (f *DefaultServiceFactory) GetOrCreateVectorStore(
    ctx context.Context, config ports.VectorStoreConfig,
) (ports.VectorStorePort, error) {
    key := config.CacheKey()

    // Double-check locking
    f.vectorStoresMu.RLock()
    if store, ok := f.vectorStores[key]; ok {
        f.vectorStoresMu.RUnlock()
        return store, nil
    }
    f.vectorStoresMu.RUnlock()

    f.vectorStoresMu.Lock()
    defer f.vectorStoresMu.Unlock()

    // Check again (outra goroutine pode ter criado)
    if store, ok := f.vectorStores[key]; ok {
        return store, nil
    }

    // Criar novo
    store, err := createVectorStore(ctx, config)
    if err != nil {
        return nil, err
    }
    f.vectorStores[key] = store
    return store, nil
}
```

### Registry Pattern

```go
// internal/collector/registry.go
type CollectorRegistry struct {
    mu         sync.RWMutex
    collectors map[string]Collector
    groups     map[string][]string
}

func NewRegistry() *CollectorRegistry {
    return &CollectorRegistry{
        collectors: make(map[string]Collector),
        groups:     make(map[string][]string),
    }
}

func (r *CollectorRegistry) Register(name, group string, c Collector) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.collectors[name] = c
    r.groups[group] = append(r.groups[group], name)
}

func (r *CollectorRegistry) Get(name string) (Collector, bool) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    c, ok := r.collectors[name]
    return c, ok
}

func (r *CollectorRegistry) GetByGroup(group string) []Collector {
    r.mu.RLock()
    defer r.mu.RUnlock()
    var result []Collector
    for _, name := range r.groups[group] {
        if c, ok := r.collectors[name]; ok {
            result = append(result, c)
        }
    }
    return result
}
```

### Builder Pattern

```go
// internal/model/finding_builder.go
type FindingBuilder struct {
    finding Finding
}

func NewFinding() *FindingBuilder {
    return &FindingBuilder{
        finding: Finding{
            ID:        uuid.New().String(),
            CreatedAt: time.Now(),
        },
    }
}

func (b *FindingBuilder) WithSeverity(s Severity) *FindingBuilder {
    b.finding.Severity = s
    return b
}

func (b *FindingBuilder) WithTitle(t string) *FindingBuilder {
    b.finding.Title = t
    return b
}

func (b *FindingBuilder) WithResource(r Resource) *FindingBuilder {
    b.finding.ResourceID = r.ID()
    b.finding.ResourceType = r.Type()
    return b
}

func (b *FindingBuilder) Build() Finding {
    return b.finding
}

// Uso fluente
finding := NewFinding().
    WithSeverity(SeverityHigh).
    WithTitle("Security Group aberto").
    WithResource(sg).
    Build()
```

### Dependency Injection (sem framework)

```go
// main.go ou cmd/serve.go — composição na raiz

func setupServer() *http.Server {
    // Criar dependências (bottom-up)
    logger, _ := zap.NewProduction()
    store := memory.NewStore()
    registry := collector.NewRegistry()
    factory := adapters.NewServiceFactory()

    // Registrar collectors
    aws.RegisterCollectors(registry)

    // Criar handlers (injetar dependências)
    scanHandler := handlers.NewScanHandler(logger, store, registry)
    findingHandler := handlers.NewFindingHandler(logger, store)
    healthHandler := handlers.NewHealthHandler(logger)

    // Montar router
    r := chi.NewRouter()
    r.Use(middleware.LoggingMiddleware(logger))
    r.Route("/api/v1", func(r chi.Router) {
        r.Mount("/scans", scanHandler.Routes())
        r.Mount("/findings", findingHandler.Routes())
        r.Get("/health", healthHandler.Check)
    })

    return &http.Server{Addr: ":8080", Handler: r}
}
```

### DI Frameworks — Quando Manual Não Escala

#### A Progressão

| Estágio | Ferramenta | Quando usar |
|---------|-----------|-------------|
| 1 | DI manual (composition root) | Projetos até ~20 dependências |
| 2 | Google Wire (code generation) | Projetos médios, type-safety em compile-time |
| 3 | Uber FX (runtime reflection) | Projetos grandes, lifecycle management complexo |

> **Regra:** Comece SEMPRE com DI manual. Só migre quando a dor for real.

#### Google Wire

Wire gera código em compile-time. Você define "providers" e Wire monta o grafo.

```go
// wire.go (arquivo de configuração)
//go:build wireinject

package main

import "github.com/google/wire"

func InitializeApp(cfg Config) (*App, error) {
    wire.Build(
        NewDatabase,       // func(Config) (*sql.DB, error)
        NewUserRepository, // func(*sql.DB) UserRepository
        NewUserService,    // func(UserRepository) *UserService
        NewUserHandler,    // func(*UserService) *UserHandler
        NewApp,            // func(*UserHandler) *App
    )
    return nil, nil // Wire substitui isso em compile-time
}
```

```bash
# Gera wire_gen.go com a implementação real
wire ./...
```

#### Uber FX

FX resolve dependências em runtime e gerencia lifecycle (start/stop).

```go
func main() {
    fx.New(
        fx.Provide(
            NewConfig,
            NewDatabase,
            NewUserRepository,
            NewUserService,
            NewUserHandler,
        ),
        fx.Invoke(StartServer),  // Ponto de entrada
    ).Run()
}
```

**Lifecycle hooks** — para recursos que precisam de init/cleanup:

```go
fx.Provide(func(lc fx.Lifecycle, cfg Config) (*sql.DB, error) {
    db, err := sql.Open("postgres", cfg.DSN)
    if err != nil {
        return nil, err
    }
    lc.Append(fx.Hook{
        OnStart: func(ctx context.Context) error { return db.PingContext(ctx) },
        OnStop:  func(ctx context.Context) error { return db.Close() },
    })
    return db, err
})
```

> **Fonte:** Dependency Injection in Golang (PDF)

---

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 00 | Ports & Adapters | [lab_00_hexagonal.go](labs/lab_00_hexagonal.go) | Ports, adapters |
| 01 | Repository Pattern | [lab_01_repository.go](labs/lab_01_repository.go) | ISP, composite |
| 02 | Factory Pattern | [lab_02_factory.go](labs/lab_02_factory.go) | Factory, cache |
| 03 | Builder Pattern | [lab_03_builder.go](labs/lab_03_builder.go) | Fluent builder |
| 04 | DI Composition | [lab_04_di.go](labs/lab_04_di.go) | Composição na raiz |
| 05 | Google Wire | [lab_05_wire.go](labs/lab_05_wire.go) | Wire providers, injectors |
| 06 | Uber FX | [lab_06_fx.go](labs/lab_06_fx.go) | FX Provide, Invoke, Lifecycle |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Notification Ports | [ex_01_notification_ports.go](exercicios/ex_01_notification_ports.go) | Médio |
| 02 | Multi Adapters | [ex_02_multi_adapters.go](exercicios/ex_02_multi_adapters.go) | Difícil |
| 03 | Repository ISP | [ex_03_repository.go](exercicios/ex_03_repository.go) | Difícil |
| 04 | Factory Cache | [ex_04_factory.go](exercicios/ex_04_factory.go) | Difícil |
| 05 | Registry Plugin | [ex_05_registry.go](exercicios/ex_05_registry.go) | Difícil |
| 06 | **Projeto: Hexagonal App** | [ex_06_hexagonal_app.go](exercicios/ex_06_hexagonal_app.go) | Desafio |
| 07 | DI Frameworks | [ex_07_di_frameworks.go](exercicios/ex_07_di_frameworks.go) | Difícil |

## Critérios de Conclusão

- [ ] Definir ports (interfaces) para um sistema completo
- [ ] Implementar 2+ adapters para a mesma port
- [ ] Aplicar Interface Segregation (interfaces pequenas + compostas)
- [ ] Implementar Factory com cache thread-safe
- [ ] Usar Builder pattern para objetos complexos
- [ ] Compor dependências sem framework de DI
- [ ] Trocar adapter sem mudar nenhum handler
- [ ] Conhecer DI frameworks (Wire e FX) e saber quando usar
- [ ] Completar todos os 7 exercícios

## Próximo Passo

[Fase 10 — O Mestre Completo](../fase-10-o-mestre/)

---

*Referência: https://go.dev/doc/effective_go#interfaces*
