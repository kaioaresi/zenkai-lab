# Desafio 07 — Pipeline CI/CD Engine

> **Dificuldade:** ★★★★★ | **Tipo:** Engine / Runtime | **Fases aplicadas:** 03, 05, 08, 09

> **"Quem entende o motor, nao depende da ferramenta."**

---

## Contexto

Sua empresa depende de um SaaS de CI/CD que esta cada vez mais caro e limitado. O time de plataforma decidiu construir uma **engine de pipelines interna** como prova de conceito — capaz de parsear definicoes declarativas em YAML, executar estagios com controle de concorrencia, aplicar retries e timeouts, e relatar status em tempo real. O objetivo nao e substituir GitHub Actions, mas entender profundamente como uma engine funciona e ter uma base para customizacoes internas (compliance checks, security gates, deploy hooks) que o SaaS nao suporta.

---

## Requisitos Funcionais

### 1. Pipeline Definition (YAML)
```yaml
name: deploy-payment
version: "1.0"
timeout: "15m"

stages:
  - name: build
    jobs:
      - name: compile
        command: "go build -o bin/app ./cmd/app"
        timeout: "5m"
      - name: lint
        command: "golangci-lint run ./..."
        timeout: "2m"

  - name: test
    depends_on: [build]
    jobs:
      - name: unit-tests
        command: "go test -race -cover ./..."
        timeout: "5m"
        retries: 2
      - name: integration-tests
        command: "go test -tags=integration ./..."
        timeout: "10m"

  - name: deploy
    depends_on: [test]
    jobs:
      - name: deploy-staging
        command: "kubectl apply -f k8s/"
        timeout: "3m"
        environment:
          KUBECONFIG: "/path/to/staging"
```

### 2. Execution Model
- **Stages** executam sequencialmente (ou em paralelo quando sem dependencias)
- **Jobs** dentro de um stage executam em paralelo via worker pool
- Cada job e um processo isolado (`os/exec`)
- Stage so inicia quando todos os stages de `depends_on` completam com sucesso
- Falha em qualquer job marca o stage como `failed` e cancela stages dependentes

### 3. Worker Pool
- Numero de workers configuravel (default: numero de CPUs)
- Jobs sao enviados para o pool via channel
- Cada worker respeita `context.Context` para cancelamento
- Backpressure: se todos os workers estao ocupados, novos jobs aguardam

### 4. Retry e Timeout
- `retries: N` — re-executar job ate N vezes em caso de falha
- `timeout` por job e por pipeline (o que chegar primeiro)
- Cancelamento via `context.WithTimeout` propagado
- Backoff entre retries (linear ou exponencial configuravel)

### 5. Status e Eventos
```go
type JobStatus string
const (
    StatusPending  JobStatus = "pending"
    StatusRunning  JobStatus = "running"
    StatusSuccess  JobStatus = "success"
    StatusFailed   JobStatus = "failed"
    StatusCanceled JobStatus = "canceled"
    StatusRetrying JobStatus = "retrying"
)
```

- Persistencia de status em memoria (interface `Store`)
- Eventos emitidos a cada transicao de estado
- Logs capturados (stdout + stderr) por job

### 6. CLI ou API
```bash
# Opcao CLI
pipeline run pipeline.yaml              # Executar pipeline
pipeline run pipeline.yaml --dry-run    # Validar sem executar
pipeline status <run-id>                # Status de uma execucao
pipeline logs <run-id> <job-name>       # Logs de um job
pipeline list                           # Listar execucoes recentes
```

Ou equivalente via API REST:
```
POST /api/v1/pipelines/run        -> Iniciar pipeline
GET  /api/v1/runs/{id}            -> Status da execucao
GET  /api/v1/runs/{id}/logs/{job} -> Logs do job
GET  /api/v1/runs                 -> Listar execucoes
```

### 7. Testes
- **Concorrencia** — testar worker pool com jobs rapidos e lentos, cancelamento mid-flight
- **Retry** — testar job que falha N-1 vezes e depois sucede
- **Timeout** — testar job que excede timeout e e cancelado
- **DAG** — testar que stages respeitam dependencias
- **Race detector** — `go test -race` limpo
- **80%+ coverage**

---

## Requisitos Bonus

- **DAG de dependencias** — stages com dependencias arbitrarias (nao apenas linear); detectar ciclos
- **Templates reutilizaveis** — `templates:` section no YAML, referenciavel via `use: template-name`
- **WebSocket para progresso** — stream de eventos em tempo real para UI ou CLI
- **Plugins de executor** — alem de `os/exec`, suportar executor Docker (rodar job em container) via interface
- **Metricas** — `pipeline_runs_total`, `job_duration_seconds`, `job_retries_total`
- **Artifacts** — jobs podem declarar outputs que stages posteriores consomem como inputs

---

## Arquitetura Sugerida

```
pipeline-engine/
├── main.go
├── cmd/
│   ├── root.go
│   ├── run.go
│   ├── status.go
│   ├── logs.go
│   └── list.go
├── internal/
│   ├── domain/
│   │   ├── pipeline.go       # Pipeline, Stage, Job models
│   │   ├── run.go            # PipelineRun, JobRun models
│   │   ├── status.go         # Status enum e transicoes
│   │   └── errors.go         # Sentinel errors
│   ├── parser/
│   │   ├── yaml_parser.go    # Parse YAML -> Pipeline
│   │   ├── validator.go      # Validacao de schema e DAG
│   │   └── parser_test.go
│   ├── engine/
│   │   ├── engine.go         # Orquestrador principal
│   │   ├── scheduler.go      # Resolve DAG, despacha stages
│   │   ├── worker_pool.go    # Pool de workers com channels
│   │   └── engine_test.go
│   ├── executor/
│   │   ├── executor.go       # Interface Executor
│   │   ├── process.go        # os/exec executor
│   │   └── docker.go         # Docker executor (bonus)
│   ├── store/
│   │   ├── store.go          # Interface Store
│   │   └── memory.go         # In-memory implementation
│   ├── events/
│   │   ├── emitter.go        # Event emitter
│   │   └── types.go          # Event types
│   └── config/
│       └── config.go
├── examples/
│   ├── simple.yaml
│   ├── parallel.yaml
│   └── with-retries.yaml
├── Makefile
├── Dockerfile
├── .golangci.yml
└── go.mod
```

**Decisoes-chave de design:**
- **Pipeline imutavel** — uma vez parseado, o pipeline definition nao muda; o run e um snapshot
- **Scheduler resolve DAG** — o scheduler determina quais stages podem rodar em paralelo e despacha jobs para o pool
- **Executor como interface** — `os/exec` e apenas uma implementacao; Docker executor e outro adapter
- **Events para desacoplamento** — o engine emite eventos; CLI, API e WebSocket sao consumers independentes
- **Store separado** — toda persistencia (status, logs) passa por interface; hoje e memoria, amanha pode ser Redis ou Postgres

---

## Stack Tecnica

| Componente | Biblioteca / Ferramenta |
|---|---|
| CLI | `github.com/spf13/cobra` v1.8+ |
| Config | `github.com/spf13/viper` v1.18+ |
| YAML | `gopkg.in/yaml.v3` |
| Logging | `go.uber.org/zap` |
| WebSocket (bonus) | `github.com/gorilla/websocket` ou `nhooyr.io/websocket` |
| Router (se API) | `github.com/go-chi/chi/v5` |
| Concorrencia | `sync`, `context`, `golang.org/x/sync/errgroup` |
| Lint | `golangci-lint` v1.55+ |

---

## Criterios de Avaliacao

| # | Criterio | Peso | Nota 8+ | Nota 5- |
|---|----------|------|---------|---------|
| 1 | **Concorrencia** | 20% | Worker pool correto, channels tipados, context propagado, race-free | Goroutines soltas, sem sync, race conditions |
| 2 | **Modelo de Execucao** | 15% | Stages com dependencias, jobs paralelos, cancel propagado | Execucao sequencial sem controle |
| 3 | **Retry e Timeout** | 10% | Retries com backoff, timeout por job e pipeline, cancelamento limpo | Sem retry ou timeout |
| 4 | **Testes** | 15% | Cenarios de concorrencia, falha, retry, timeout, 80%+ coverage | Sem testes ou so happy path |
| 5 | **Parser e Validacao** | 10% | YAML parseado, validado, ciclos detectados, erros claros | Parser basico sem validacao |
| 6 | **Arquitetura** | 10% | Engine/scheduler/executor separados, interfaces claras | Tudo junto |
| 7 | **Error Handling** | 5% | Erros tipados, wrapping, propagacao correta | Erros engolidos |
| 8 | **CLI/API** | 5% | Comandos uteis, output legivel, dry-run | CLI minima |
| 9 | **Codigo Idiomatico** | 5% | Naming Go, patterns de concorrencia Go | Estilo nao-Go |
| 10 | **Extensibilidade** | 5% | Novo executor = novo adapter, evento novo = novo consumer | Alterar core para adicionar funcionalidade |

### Classificacao

| Nota Final | Nivel |
|-----------|-------|
| 90-100 | Gopher Mestre — Pronto para liderar projetos Go |
| 75-89 | Gopher Avancado — Contribui em projetos complexos |
| 60-74 | Gopher Intermediario — Bom fundamento, precisa praticar mais |
| 40-59 | Gopher Iniciante — Revisar fases anteriores |
| 0-39 | Precisa recomecar do Fase 00 |

---

## Dicas

1. **Comece pelo parser** — parse o YAML, valide a estrutura e imprima o pipeline; so depois pense em execucao
2. **Worker pool e o coracao** — implemente e teste o pool isoladamente com jobs fake antes de integrar com o engine
3. **Context e seu melhor amigo** — propague context desde o topo; timeout de pipeline cancela tudo via context
4. **DAG nao precisa de biblioteca** — uma topological sort simples com deteccao de ciclos resolve
5. **Teste com jobs fake** — use `echo` ou `sleep` como comandos para testar concorrencia sem depender de ferramentas reais
6. **Eventos antes de WebSocket** — implemente o event emitter com channel; WebSocket e so mais um consumer

---

## Referencias

- [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)
- [os/exec](https://pkg.go.dev/os/exec)
- [Context](https://pkg.go.dev/context)
- [Worker Pool Pattern](https://gobyexample.com/worker-pools)
- [Topological Sort](https://en.wikipedia.org/wiki/Topological_sorting)

---

*"A complexidade de um pipeline esta na orquestracao, nao nos comandos."*
