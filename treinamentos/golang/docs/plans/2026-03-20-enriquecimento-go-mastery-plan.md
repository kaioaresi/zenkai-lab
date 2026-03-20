# Enriquecimento Go Mastery — Plano de Implementacao

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Enriquecer o treinamento Go Mastery para o perfil DevOps/SRE/Platform Engineer, adicionando profundidade tecnica sem perder simplicidade.

**Architecture:** 4 frentes independentes — injecoes em fases existentes, nova fase 11, banco de desafios, secoes contextuais. Cada frente pode ser implementada em paralelo.

**Tech Stack:** Markdown (conteudo), Go (labs/exercicios), ferramentas do ecossistema (client-go, Terraform SDK, Prometheus client, gomock, testify, Wire, FX)

**Base path:** `/home/aresi/projetos/zenkai-lab/treinamentos/golang/go-mastery`

**Convencoes:**
- Diretorios de fase: `fase-NN-descricao-com-hifen/`
- Exercicios: `ex_NN_snake_case.go` em `exercicios/`
- Labs: `lab_NN_snake_case.go` em `labs/`
- Testes: `*_test.go` pareado com o fonte
- README.md em cada fase com teoria + analogias + referencias

---

## Frente 1: Injecoes de Conteudo nas Fases Existentes

### Task 1: Fase 03 — Adicionar secao "Go Idiomatico"

**Files:**
- Modify: `fase-03-o-arsenal/README.md` (adicionar secao apos io.Reader/io.Writer)
- Create: `fase-03-o-arsenal/labs/lab_06_idiomatico.go`
- Create: `fase-03-o-arsenal/exercicios/ex_10_idiomatico.go`

**Step 1: Adicionar secao no README**

Inserir no final do README.md da fase-03 (antes de "Projeto da Fase" se existir), uma nova secao:

```markdown
---

## 7. Go Idiomatico — Escrevendo Como um Gopher

### Analogia
> Imagine dois carpinteiros: ambos fazem a mesma mesa, mas um usa 20 movimentos
> e o outro usa 10. O resultado e identico, mas o segundo e um mestre.
> Go idiomatico e sobre usar os movimentos certos.

### 7.1 Comparacao de strings sem case sensitivity

**Errado:**
\`\`\`go
if strings.ToLower(a) == strings.ToLower(b) { // aloca 2 strings novas
\`\`\`

**Idiomatico:**
\`\`\`go
if strings.EqualFold(a, b) { // zero alocacao
\`\`\`

### 7.2 Verificar se elemento existe em slice

**Errado:**
\`\`\`go
found := false
for _, v := range slice {
    if v == target {
        found = true
        break
    }
}
\`\`\`

**Idiomatico (Go 1.21+):**
\`\`\`go
if slices.Contains(slice, target) {
\`\`\`

### 7.3 Early return sobre if-else aninhado

**Errado:**
\`\`\`go
func process(data []byte) (Result, error) {
    if len(data) > 0 {
        if isValid(data) {
            result, err := parse(data)
            if err == nil {
                return result, nil
            } else {
                return Result{}, err
            }
        } else {
            return Result{}, ErrInvalid
        }
    } else {
        return Result{}, ErrEmpty
    }
}
\`\`\`

**Idiomatico:**
\`\`\`go
func process(data []byte) (Result, error) {
    if len(data) == 0 {
        return Result{}, ErrEmpty
    }
    if !isValid(data) {
        return Result{}, ErrInvalid
    }
    return parse(data)
}
\`\`\`

### 7.4 Merge de slices eficiente

**Errado:**
\`\`\`go
for _, v := range second {
    first = append(first, v)
}
\`\`\`

**Idiomatico:**
\`\`\`go
first = append(first, second...)
\`\`\`

### 7.5 Check erro + valor em uma linha

\`\`\`go
if val, err := strconv.Atoi(s); err == nil {
    fmt.Println(val)
}
\`\`\`

> **Fonte:** Efficient Golang Code (PDF)
```

**Step 2: Criar lab guiado**

Criar `fase-03-o-arsenal/labs/lab_06_idiomatico.go` com exemplos praticos que o aluno executa e observa a diferenca (incluindo benchmarks simples inline).

**Step 3: Criar exercicio**

Criar `fase-03-o-arsenal/exercicios/ex_10_idiomatico.go` — o aluno recebe funcoes "nao idiomaticas" e deve refatorar para Go idiomatico. Incluir: comparacao de strings, busca em slice, early return, merge de slices, e erro inline.

**Step 4: Commit**

```bash
git add fase-03-o-arsenal/
git commit -m "feat(fase-03): add Go idiomatico section with lab and exercise"
```

---

### Task 2: Fase 06 — Adicionar testify, gomock e testes por camada

**Files:**
- Modify: `fase-06-o-teste/README.md` (adicionar secoes)
- Create: `fase-06-o-teste/labs/lab_05_testify.go`
- Create: `fase-06-o-teste/labs/lab_05_testify_test.go`
- Create: `fase-06-o-teste/labs/lab_06_gomock.go`
- Create: `fase-06-o-teste/labs/lab_06_gomock_test.go`
- Create: `fase-06-o-teste/exercicios/ex_09_testify_gomock.go`
- Create: `fase-06-o-teste/exercicios/ex_09_testify_gomock_test.go`
- Create: `fase-06-o-teste/exercicios/ex_10_layer_tests.go`
- Create: `fase-06-o-teste/exercicios/ex_10_layer_tests_test.go`

**Step 1: Adicionar secao testify no README**

Inserir apos a secao de mocking existente:

```markdown
---

## 9. Testify — Assertions Profissionais

### Por que testify?

O `testing.T` nativo e poderoso, mas verboso para assertions complexas.
testify/assert e testify/require sao o padrao de facto em projetos Go profissionais.

### assert vs require

\`\`\`go
import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestUser(t *testing.T) {
    user, err := GetUser(1)

    // require: para na primeira falha (use para pre-condicoes)
    require.NoError(t, err)
    require.NotNil(t, user)

    // assert: continua executando (use para validacoes)
    assert.Equal(t, "alice", user.Name)
    assert.Equal(t, 30, user.Age)
    assert.NotEmpty(t, user.Email)
}
\`\`\`

**Regra:** `require` para o que impede o teste de continuar, `assert` para validacoes independentes.

---

## 10. gomock — Mocking com Code Generation

### Por que gomock?

Mocks manuais (como ensinado antes) funcionam para interfaces pequenas.
Para interfaces com muitos metodos ou quando voce precisa verificar **como** o mock foi chamado (quantas vezes, com quais argumentos, em qual ordem), gomock e a ferramenta certa.

### Instalacao

\`\`\`bash
go install go.uber.org/mock/mockgen@latest
\`\`\`

### Gerando mocks

\`\`\`bash
# A partir de uma interface
mockgen -source=internal/ports/repository.go -destination=internal/mocks/mock_repository.go -package=mocks
\`\`\`

### Usando no teste

\`\`\`go
func TestServiceCreate(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockRepo := mocks.NewMockUserRepository(ctrl)

    // Expectativa: Save deve ser chamado exatamente 1 vez com esses args
    mockRepo.EXPECT().
        Save(gomock.Any(), gomock.Eq(expectedUser)).
        Return(nil).
        Times(1)

    svc := NewUserService(mockRepo)
    err := svc.Create(context.Background(), expectedUser)
    assert.NoError(t, err)
}
\`\`\`

---

## 11. Testes por Camada — Repository, Service, Controller

### Estrategia

| Camada | O que testar | Como testar |
|--------|-------------|-------------|
| Repository | Queries, CRUD, edge cases | In-memory fake ou testcontainers |
| Service | Logica de negocio, validacoes | gomock para repository |
| Controller/Handler | HTTP status, response body, headers | httptest + gomock para service |

> **Fonte:** Testes em Go — Do basico ao avancado (Mercado Livre, 2019)
```

**Step 2: Criar labs testify e gomock**

Criar `lab_05_testify.go` + `lab_05_testify_test.go` — lab guiado demonstrando assert, require, suite, e assertions customizadas.

Criar `lab_06_gomock.go` + `lab_06_gomock_test.go` — lab guiado com interface, mock gerado, e teste usando gomock.EXPECT().

**Step 3: Criar exercicios**

Criar `ex_09_testify_gomock.go` + `_test.go` — aluno implementa testes para um servico usando testify assertions e gomock.

Criar `ex_10_layer_tests.go` + `_test.go` — aluno implementa testes para 3 camadas (repo fake, service com gomock, handler com httptest).

**Step 4: Commit**

```bash
git add fase-06-o-teste/
git commit -m "feat(fase-06): add testify, gomock and layer testing sections"
```

---

### Task 3: Fase 09 — Adicionar DI frameworks (Wire e FX)

**Files:**
- Modify: `fase-09-a-arquitetura/README.md` (adicionar secao)
- Create: `fase-09-a-arquitetura/labs/lab_05_wire.go`
- Create: `fase-09-a-arquitetura/labs/lab_06_fx.go`
- Create: `fase-09-a-arquitetura/exercicios/ex_07_di_frameworks.go`

**Step 1: Adicionar secao no README**

Inserir apos a secao de DI manual existente:

```markdown
---

## 7. DI Frameworks — Quando Manual Nao Escala

### A Progressao

| Estagio | Ferramenta | Quando usar |
|---------|-----------|-------------|
| 1 | DI manual (composition root) | Projetos ate ~20 dependencias |
| 2 | Google Wire (code generation) | Projetos medios, quer type-safety em compile-time |
| 3 | Uber FX (runtime reflection) | Projetos grandes, lifecycle management complexo |

> **Regra:** Comece SEMPRE com DI manual. So migre quando a dor for real.

### Google Wire

Wire gera codigo em compile-time. Voce define "providers" e Wire monta o grafo.

\`\`\`go
// wire.go (arquivo de configuracao)
//go:build wireinject

func InitializeApp(cfg Config) (*App, error) {
    wire.Build(
        NewDatabase,
        NewUserRepository,
        NewUserService,
        NewUserHandler,
        NewApp,
    )
    return nil, nil // Wire substitui isso
}
\`\`\`

\`\`\`bash
# Gera wire_gen.go com a implementacao real
wire ./...
\`\`\`

### Uber FX

FX resolve dependencias em runtime e gerencia lifecycle (start/stop).

\`\`\`go
func main() {
    fx.New(
        fx.Provide(
            NewConfig,
            NewDatabase,
            NewUserRepository,
            NewUserService,
            NewUserHandler,
        ),
        fx.Invoke(StartServer),
    ).Run()
}
\`\`\`

**Lifecycle hooks:**
\`\`\`go
fx.Provide(func(lc fx.Lifecycle, cfg Config) (*sql.DB, error) {
    db, err := sql.Open("postgres", cfg.DSN)
    lc.Append(fx.Hook{
        OnStart: func(ctx context.Context) error { return db.PingContext(ctx) },
        OnStop:  func(ctx context.Context) error { return db.Close() },
    })
    return db, err
})
\`\`\`

> **Fonte:** Dependency Injection in Golang (PDF)
```

**Step 2: Criar labs**

Criar `lab_05_wire.go` — lab guiado com projeto pequeno usando Wire (provider set, injector, wire_gen.go).

Criar `lab_06_fx.go` — lab guiado com projeto usando FX (Provide, Invoke, Lifecycle hooks).

**Step 3: Criar exercicio**

Criar `ex_07_di_frameworks.go` — aluno converte o exercicio ex_06 (hexagonal app com DI manual) para usar Wire OU FX (escolha do aluno).

**Step 4: Commit**

```bash
git add fase-09-a-arquitetura/
git commit -m "feat(fase-09): add Wire and Uber FX dependency injection sections"
```

---

### Task 4: Fase 10 — Expandir Kubernetes, Prometheus e Chaos Engineering

**Files:**
- Modify: `fase-10-o-mestre/README.md` (expandir secoes)
- Create: `fase-10-o-mestre/labs/lab_08_client_go.go`
- Create: `fase-10-o-mestre/labs/lab_09_prometheus.go`
- Create: `fase-10-o-mestre/labs/lab_10_chaos.go`
- Create: `fase-10-o-mestre/exercicios/ex_10_client_go.go`
- Create: `fase-10-o-mestre/exercicios/ex_11_prometheus.go`
- Create: `fase-10-o-mestre/exercicios/ex_12_circuit_breaker.go`

**Step 1: Adicionar secao Kubernetes client-go no README**

```markdown
---

## 10. Kubernetes client-go — Falando com o Cluster

### Analogia
> client-go e como ter uma linha direta com o control plane do Kubernetes.
> Em vez de executar `kubectl get pods`, voce faz isso programaticamente.

### Conectando ao cluster

\`\`\`go
import (
    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/tools/clientcmd"
)

func NewK8sClient() (*kubernetes.Clientset, error) {
    config, err := clientcmd.BuildConfigFromFlags("",
        filepath.Join(os.Getenv("HOME"), ".kube", "config"))
    if err != nil {
        return nil, err
    }
    return kubernetes.NewForConfig(config)
}
\`\`\`

### Listando pods

\`\`\`go
pods, err := clientset.CoreV1().Pods("default").List(ctx, metav1.ListOptions{})
for _, pod := range pods.Items {
    fmt.Printf("Pod: %s | Status: %s\n", pod.Name, pod.Status.Phase)
}
\`\`\`

### Watch events (informers)

\`\`\`go
factory := informers.NewSharedInformerFactory(clientset, 30*time.Second)
podInformer := factory.Core().V1().Pods().Informer()

podInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
    AddFunc:    func(obj interface{}) { fmt.Println("Pod added") },
    UpdateFunc: func(old, new interface{}) { fmt.Println("Pod updated") },
    DeleteFunc: func(obj interface{}) { fmt.Println("Pod deleted") },
})

factory.Start(ctx.Done())
factory.WaitForCacheSync(ctx.Done())
\`\`\`

> **Fonte:** Go for DevOps (Packt), Cap. 9
```

**Step 2: Adicionar secao Prometheus client_golang**

```markdown
---

## 11. Prometheus Instrumentation — Metricas Custom

### Tipos de metricas

| Tipo | Uso | Exemplo |
|------|-----|---------|
| Counter | So sobe | requests_total |
| Gauge | Sobe e desce | goroutines_active |
| Histogram | Distribuicao | request_duration_seconds |
| Summary | Percentis | response_size_bytes |

### Expondo metricas

\`\`\`go
import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var requestsTotal = prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "app_requests_total",
        Help: "Total requests by method and status",
    },
    []string{"method", "status"},
)

func init() {
    prometheus.MustRegister(requestsTotal)
}

// No handler
func metricsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        next.ServeHTTP(w, r)
        requestsTotal.WithLabelValues(r.Method, "200").Inc()
    })
}

// Endpoint /metrics
http.Handle("/metrics", promhttp.Handler())
\`\`\`

> **Fonte:** Go for DevOps (Packt), Cap. 4
```

**Step 3: Adicionar secao Chaos Engineering**

```markdown
---

## 12. Chaos Engineering — Resiliencia na Pratica

### Circuit Breaker com sony/gobreaker

\`\`\`go
import "github.com/sony/gobreaker/v2"

cb := gobreaker.NewCircuitBreaker[[]byte](gobreaker.Settings{
    Name:        "external-api",
    MaxRequests: 3,              // requests em half-open
    Interval:    10 * time.Second, // janela de contagem
    Timeout:     30 * time.Second, // tempo em open antes de half-open
    ReadyToTrip: func(counts gobreaker.Counts) bool {
        return counts.ConsecutiveFailures > 5
    },
})

result, err := cb.Execute(func() ([]byte, error) {
    return callExternalAPI()
})
\`\`\`

### Health checks avancados

\`\`\`go
type HealthChecker interface {
    Check(ctx context.Context) error
}

func healthHandler(checkers map[string]HealthChecker) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        results := make(map[string]string)
        healthy := true
        for name, checker := range checkers {
            if err := checker.Check(r.Context()); err != nil {
                results[name] = err.Error()
                healthy = false
            } else {
                results[name] = "ok"
            }
        }
        if !healthy {
            w.WriteHeader(http.StatusServiceUnavailable)
        }
        json.NewEncoder(w).Encode(results)
    }
}
\`\`\`

> **Fonte:** Go for DevOps (Packt), Cap. 11
```

**Step 4: Criar labs**

Criar `lab_08_client_go.go` — conectar ao cluster, listar pods, watch events.
Criar `lab_09_prometheus.go` — criar counter, gauge, histogram, expor /metrics.
Criar `lab_10_chaos.go` — implementar circuit breaker e health checks.

**Step 5: Criar exercicios**

Criar `ex_10_client_go.go` — CLI que lista pods com filtro por namespace e label selector.
Criar `ex_11_prometheus.go` — middleware que expoe metricas de latencia, erros e goroutines.
Criar `ex_12_circuit_breaker.go` — wrapper HTTP client com circuit breaker e retry com backoff.

**Step 6: Commit**

```bash
git add fase-10-o-mestre/
git commit -m "feat(fase-10): expand with client-go, Prometheus and chaos engineering"
```

---

## Frente 2: Nova Fase 11 — O Engenheiro de Plataforma

### Task 5: Criar estrutura da Fase 11 e README base

**Files:**
- Create: `fase-11-o-engenheiro-de-plataforma/README.md`
- Create: `fase-11-o-engenheiro-de-plataforma/labs/` (directory)
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/` (directory)

**Step 1: Criar diretorio e README**

Criar `fase-11-o-engenheiro-de-plataforma/README.md` com:

```markdown
# Fase 11 — O Engenheiro de Plataforma

> **Nivel:** Mestre+ | **Exercicios:** 21 | **Labs:** 7 | **Projeto:** Platform Toolkit

## Filosofia

> Voce nao usa Go apenas para programar — voce usa para construir a plataforma
> onde outros programam. Docker, Kubernetes, Terraform, Prometheus: todos sao Go.
> Agora e sua vez de construir ferramentas desse calibre.

## Pre-requisitos

- Fases 00-10 completas
- Cluster Kubernetes acessivel (minikube, kind ou real)
- Terraform instalado
- Familiaridade com conceitos de infra (pods, providers, metrics)

## Metodologia

| Atividade | Peso |
|-----------|------|
| Teoria + Analogias | 20% |
| Labs Guiados | 30% |
| Exercicios | 30% |
| Projeto Integrador | 20% |

---

[Secoes 1-7 serao adicionadas nas tasks seguintes]

---

## Projeto Integrador: Platform Toolkit

### Contexto
Sua equipe de plataforma precisa de uma CLI unificada que:
1. Lista e monitora recursos Kubernetes (pods, deployments, services)
2. Expoe metricas customizadas no formato Prometheus
3. Executa runbooks automatizados via SSH em hosts remotos

### Requisitos Obrigatorios
- CLI com Cobra (3 subcomandos: `k8s`, `metrics`, `runbook`)
- client-go para interacao com Kubernetes
- Prometheus client para metricas custom
- golang.org/x/crypto/ssh para execucao remota
- Arquitetura hexagonal (ports/adapters)
- Testes com gomock e testify (80%+ coverage)
- Dockerfile multi-stage
- Makefile completo

### Criterios de Avaliacao
Mesmos 10 criterios do desafio final original (0-10 cada).
```

**Step 2: Criar subdiretorios**

```bash
mkdir -p fase-11-o-engenheiro-de-plataforma/{labs,exercicios}
```

**Step 3: Commit**

```bash
git add fase-11-o-engenheiro-de-plataforma/
git commit -m "feat(fase-11): create phase structure and base README"
```

---

### Task 6: Fase 11.1 — Kubernetes client-go

**Files:**
- Modify: `fase-11-o-engenheiro-de-plataforma/README.md` (adicionar secao 1)
- Create: `fase-11-o-engenheiro-de-plataforma/labs/lab_00_client_go.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_01_pod_lister.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_02_event_watcher.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_03_resource_monitor.go`

**Step 1: Adicionar secao no README**

Secao completa sobre client-go: autenticacao (in-cluster vs kubeconfig), clientset, typed clients, informers, cache, shared informer factory, label selectors, field selectors. Incluir analogia: "client-go e como ser o kubectl, mas com superpoderes".

**Step 2: Criar lab**

`lab_00_client_go.go` — lab guiado: conectar ao cluster, listar pods de todos os namespaces, filtrar por label, watch events com informer, usar cache.

**Step 3: Criar exercicios**

- `ex_01_pod_lister.go` — CLI que lista pods com filtros (namespace, label, status). Output em tabela e JSON.
- `ex_02_event_watcher.go` — Watcher que observa eventos do cluster e imprime em tempo real (tipo `kubectl get events -w`).
- `ex_03_resource_monitor.go` — Monitor que acompanha CPU/memory de pods usando metrics API e alerta quando passa de threshold.

**Step 4: Commit**

```bash
git add fase-11-o-engenheiro-de-plataforma/
git commit -m "feat(fase-11): add module 11.1 - Kubernetes client-go"
```

---

### Task 7: Fase 11.2 — Custom Kubernetes Operator

**Files:**
- Modify: `fase-11-o-engenheiro-de-plataforma/README.md` (adicionar secao 2)
- Create: `fase-11-o-engenheiro-de-plataforma/labs/lab_01_operator.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_04_simple_operator.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_05_crd_controller.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_06_reconciler.go`

**Step 1: Adicionar secao no README**

Secao sobre operators: o que e um operator (automacao de operacoes humanas), CRDs, controller-runtime, reconciliation loop, manager, scheme, predicates. Analogia: "Um operator e como um SRE que nunca dorme — ele observa, decide e age automaticamente."

**Step 2: Criar lab**

`lab_01_operator.go` — lab guiado: scaffold com controller-runtime, CRD simples (ex: WebApp), reconciler que cria Deployment + Service a partir do CR.

**Step 3: Criar exercicios**

- `ex_04_simple_operator.go` — Operator que monitora ConfigMaps com label especifica e recria se deletados (self-healing).
- `ex_05_crd_controller.go` — CRD "CronJobBackup" que agenda backups de PVCs usando CronJobs.
- `ex_06_reconciler.go` — Reconciler com status conditions, finalizers e owner references.

**Step 4: Commit**

```bash
git add fase-11-o-engenheiro-de-plataforma/
git commit -m "feat(fase-11): add module 11.2 - Custom Kubernetes Operator"
```

---

### Task 8: Fase 11.3 — Terraform Provider SDK

**Files:**
- Modify: `fase-11-o-engenheiro-de-plataforma/README.md` (adicionar secao 3)
- Create: `fase-11-o-engenheiro-de-plataforma/labs/lab_02_terraform.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_07_tf_provider.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_08_tf_resource.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_09_tf_tests.go`

**Step 1: Adicionar secao no README**

Secao sobre Terraform Provider SDK: plugin framework, schema, CRUD lifecycle, data sources, acceptance tests, debug provider. Analogia: "Um Terraform provider e um tradutor — traduz HCL declarativo em chamadas de API imperativas."

**Step 2: Criar lab**

`lab_02_terraform.go` — lab guiado: provider minimo com 1 resource e 1 data source para uma API ficticia (pode usar httptest como backend).

**Step 3: Criar exercicios**

- `ex_07_tf_provider.go` — Provider para uma API interna ficticia (ex: gerenciar "teams" e "projects").
- `ex_08_tf_resource.go` — Resource com import, planmodifiers e validadores custom.
- `ex_09_tf_tests.go` — Acceptance tests usando resource.Test e TestStep.

**Step 4: Commit**

```bash
git add fase-11-o-engenheiro-de-plataforma/
git commit -m "feat(fase-11): add module 11.3 - Terraform Provider SDK"
```

---

### Task 9: Fase 11.4 — Prometheus Instrumentation

**Files:**
- Modify: `fase-11-o-engenheiro-de-plataforma/README.md` (adicionar secao 4)
- Create: `fase-11-o-engenheiro-de-plataforma/labs/lab_03_prometheus.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_10_custom_collector.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_11_exporter.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_12_alerting.go`

**Step 1: Adicionar secao no README**

Secao aprofundada sobre prometheus client_golang: registries, custom collectors (interface Collector), Describe/Collect pattern, constLabels vs variableLabels, histograms vs summaries, push gateway. Analogia: "Prometheus e como um medico que faz check-up periodico — ele vem ate voce e pergunta como voce esta."

**Step 2: Criar lab**

`lab_03_prometheus.go` — lab guiado: aplicacao com counter, gauge, histogram, custom collector que le /proc/meminfo, endpoint /metrics.

**Step 3: Criar exercicios**

- `ex_10_custom_collector.go` — Custom collector que expoe metricas de um processo (goroutines, memoria, file descriptors).
- `ex_11_exporter.go` — Prometheus exporter completo para uma API ficticia (scrape + transform + expose).
- `ex_12_alerting.go` — Gerar alerting rules (.yml) a partir de thresholds definidos em codigo Go.

**Step 4: Commit**

```bash
git add fase-11-o-engenheiro-de-plataforma/
git commit -m "feat(fase-11): add module 11.4 - Prometheus Instrumentation"
```

---

### Task 10: Fase 11.5 — Automacao de Infra (SSH)

**Files:**
- Modify: `fase-11-o-engenheiro-de-plataforma/README.md` (adicionar secao 5)
- Create: `fase-11-o-engenheiro-de-plataforma/labs/lab_04_ssh.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_13_ssh_exec.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_14_file_transfer.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_15_runbook.go`

**Step 1: Adicionar secao no README**

Secao sobre golang.org/x/crypto/ssh: dial, session, auth methods (password, key, agent), command execution, shell, SFTP (pkg/sftp), multiplexing, jump hosts. Analogia: "SSH programatico e como ter um controle remoto universal para todos os seus servidores."

**Step 2: Criar lab**

`lab_04_ssh.go` — lab guiado: conectar via SSH, executar comando, capturar output, transferir arquivo via SFTP, usar SSH agent.

**Step 3: Criar exercicios**

- `ex_13_ssh_exec.go` — Executor paralelo: rodar comando em N hosts simultaneamente (fan-out), coletar resultados.
- `ex_14_file_transfer.go` — Ferramenta de deploy: enviar arquivo para hosts + executar script de instalacao via SSH.
- `ex_15_runbook.go` — Runbook engine: ler YAML com passos (host, command, expect), executar sequencialmente, verificar output.

**Step 4: Commit**

```bash
git add fase-11-o-engenheiro-de-plataforma/
git commit -m "feat(fase-11): add module 11.5 - Infrastructure Automation (SSH)"
```

---

### Task 11: Fase 11.6 — Chaos Engineering

**Files:**
- Modify: `fase-11-o-engenheiro-de-plataforma/README.md` (adicionar secao 6)
- Create: `fase-11-o-engenheiro-de-plataforma/labs/lab_05_chaos.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_16_fault_injector.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_17_resilience.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_18_gameday.go`

**Step 1: Adicionar secao no README**

Secao sobre Chaos Engineering: principios (Netflix), circuit breaker (gobreaker), retry com exponential backoff, bulkhead pattern, timeout cascading, fault injection, health check patterns, graceful degradation. Analogia: "Chaos Engineering e como um simulado de incendio — voce causa o problema de proposito para saber se esta preparado."

**Step 2: Criar lab**

`lab_05_chaos.go` — lab guiado: circuit breaker com gobreaker, retry com backoff, middleware de fault injection (injeta latencia/erros via header).

**Step 3: Criar exercicios**

- `ex_16_fault_injector.go` — HTTP proxy que injeta falhas configuraveis (latencia, erros 500, connection reset) em requests.
- `ex_17_resilience.go` — HTTP client com circuit breaker + retry + timeout + bulkhead (semaforo).
- `ex_18_gameday.go` — Framework de game day: definir cenarios de falha em YAML, executar, coletar resultados, gerar relatorio.

**Step 4: Commit**

```bash
git add fase-11-o-engenheiro-de-plataforma/
git commit -m "feat(fase-11): add module 11.6 - Chaos Engineering"
```

---

### Task 12: Fase 11.7 — ChatOps & Webhooks

**Files:**
- Modify: `fase-11-o-engenheiro-de-plataforma/README.md` (adicionar secao 7)
- Create: `fase-11-o-engenheiro-de-plataforma/labs/lab_06_chatops.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_19_webhook_receiver.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_20_slack_bot.go`
- Create: `fase-11-o-engenheiro-de-plataforma/exercicios/ex_21_event_automation.go`

**Step 1: Adicionar secao no README**

Secao sobre ChatOps: webhook receivers (GitHub, GitLab, alertmanager), Slack Bot API (slack-go), command routing, event-driven automation, signature verification (HMAC). Analogia: "ChatOps e como ter um estagiario superinteligente no canal do Slack que executa qualquer tarefa que voce pedir."

**Step 2: Criar lab**

`lab_06_chatops.go` — lab guiado: webhook receiver para GitHub (push event), Slack bot que responde a /commands, HMAC verification.

**Step 3: Criar exercicios**

- `ex_19_webhook_receiver.go` — Receiver generico: aceita webhooks de multiplas fontes (GitHub, Alertmanager), valida assinatura, roteia para handlers.
- `ex_20_slack_bot.go` — Bot Slack com comandos: /deploy, /status, /rollback (pode usar mock das APIs reais).
- `ex_21_event_automation.go` — Pipeline de automacao: webhook trigger -> validacao -> execucao de action -> notificacao (Slack/email).

**Step 4: Commit**

```bash
git add fase-11-o-engenheiro-de-plataforma/
git commit -m "feat(fase-11): add module 11.7 - ChatOps and Webhooks"
```

---

## Frente 3: Banco de Desafios Finais

### Task 13: Criar estrutura de desafios e README index

**Files:**
- Rename: `desafio-final/` -> manter como esta (desafio 01)
- Create: `desafios/README.md` (index de todos os desafios)
- Create: `desafios/01-mini-system-analyzer/README.md` (copiar conteudo de desafio-final)
- Create: `desafios/02-api-gestao-deploys/README.md`
- Create: `desafios/03-cli-multi-cloud/README.md`
- Create: `desafios/04-kubernetes-operator/README.md`
- Create: `desafios/05-terraform-provider/README.md`
- Create: `desafios/06-prometheus-exporter/README.md`
- Create: `desafios/07-pipeline-cicd-engine/README.md`
- Create: `desafios/08-incident-bot/README.md`
- Create: `desafios/09-chaos-testing-tool/README.md`
- Create: `desafios/10-internal-developer-platform/README.md`

**Step 1: Criar diretorio e README index**

Criar `desafios/README.md`:

```markdown
# Banco de Desafios Finais

> Escolha **no minimo 2 desafios** para completar o treinamento.
> Pelo menos **1 deve ser nivel 4/5 ou superior**.
> Recomendado: **3+** para dominio completo.

| # | Nome | Tipo | Fases | Dificuldade |
|---|------|------|-------|-------------|
| 01 | Mini System Analyzer | CLI + API | 05,07,08,09,10 | 3/5 |
| 02 | REST API de Gestao de Deploys | API | 03,06,07,07b,09 | 3/5 |
| 03 | CLI Multi-Cloud | CLI | 04,08,09,11 | 3/5 |
| 04 | Kubernetes Operator | Operator | 02,05,09,11 | 4/5 |
| 05 | Terraform Provider Custom | Provider | 02,06,09,11 | 4/5 |
| 06 | Prometheus Exporter | Observabilidade | 05,07,10,11 | 3/5 |
| 07 | Pipeline CI/CD Engine | Automacao | 03,05,08,09 | 5/5 |
| 08 | Incident Bot (ChatOps) | Bot/Webhook | 05,07,08,11 | 3/5 |
| 09 | Chaos Testing Tool | SRE | 05,06,11 | 4/5 |
| 10 | Internal Developer Platform | Plataforma | 05,07,07b,09,10,11 | 5/5 |

## Estrutura de Cada Desafio

Cada desafio segue o mesmo formato:
- **Contexto:** cenario realista
- **Requisitos Obrigatorios:** funcionalidades minimas
- **Requisitos Bonus:** extras para ir alem
- **Arquitetura Sugerida:** estrutura de diretorios + diagramas
- **Criterios de Avaliacao:** 10 dimensoes, 0-10 cada
```

**Step 2: Copiar desafio atual**

Copiar conteudo de `desafio-final/README.md` para `desafios/01-mini-system-analyzer/README.md`. Manter `desafio-final/` original intacto como referencia.

**Step 3: Commit**

```bash
git add desafios/
git commit -m "feat(desafios): create challenge bank structure with index"
```

---

### Task 14: Desafio 02 — REST API de Gestao de Deploys

**Files:**
- Create: `desafios/02-api-gestao-deploys/README.md`

**Step 1: Escrever especificacao**

Contexto: Sua equipe precisa de uma API interna para rastrear deployments em multiplos ambientes (dev, staging, prod). A API deve registrar deploys, listar historico, fazer rollback, e expor health.

Requisitos obrigatorios: CRUD de deploys, filtros por ambiente/status/data, rollback (marca deploy anterior como ativo), autenticacao JWT, banco de dados (SQLite ou Postgres), testes 80%+, Docker.

Requisitos bonus: Webhook de notificacao pos-deploy, metricas Prometheus, rate limiting, audit log.

Criterios: mesmos 10 do desafio original.

Arquitetura sugerida: hexagonal com ports/adapters, chi router, repository pattern, middleware stack.

**Step 2: Commit**

```bash
git add desafios/02-api-gestao-deploys/
git commit -m "feat(desafios): add challenge 02 - Deploy Management API"
```

---

### Task 15: Desafio 03 — CLI Multi-Cloud

**Files:**
- Create: `desafios/03-cli-multi-cloud/README.md`

**Step 1: Escrever especificacao**

Contexto: Sua empresa usa AWS e GCP. Voce precisa de uma CLI unificada que abstrai operacoes comuns (listar VMs, verificar custos, checar status de servicos) independente do provider.

Requisitos obrigatorios: Cobra CLI com subcomandos por provider, interface Port para operacoes (ListVMs, GetCost, HealthCheck), adapters por cloud (pode usar mocks/fakes), Viper config com profiles, output multi-formato (JSON, tabela, YAML), testes 80%+.

Requisitos bonus: Plugin system para novos providers, cache local com TTL, output interativo com bubbletea, shell completion.

**Step 2: Commit**

```bash
git add desafios/03-cli-multi-cloud/
git commit -m "feat(desafios): add challenge 03 - Multi-Cloud CLI"
```

---

### Task 16: Desafio 04 — Kubernetes Operator

**Files:**
- Create: `desafios/04-kubernetes-operator/README.md`

**Step 1: Escrever especificacao**

Contexto: Sua equipe precisa de um operator que gerencia "ManagedApp" CRDs — quando alguem cria um ManagedApp, o operator automaticamente provisiona Deployment, Service, HPA e Ingress.

Requisitos obrigatorios: CRD ManagedApp com spec (image, replicas, port, ingress host), reconciler que cria/atualiza/deleta child resources, status conditions (Available, Progressing, Degraded), finalizers para cleanup, owner references, testes com envtest, Docker.

Requisitos bonus: Validating webhook, metricas do operator (reconcile duration, errors), leader election, multi-namespace watch.

**Step 2: Commit**

```bash
git add desafios/04-kubernetes-operator/
git commit -m "feat(desafios): add challenge 04 - Kubernetes Operator"
```

---

### Task 17: Desafio 05 — Terraform Provider Custom

**Files:**
- Create: `desafios/05-terraform-provider/README.md`

**Step 1: Escrever especificacao**

Contexto: Sua empresa tem uma API interna de gerenciamento de times e projetos. Voce precisa de um Terraform provider para que as equipes possam declarar seus times/projetos como codigo.

Requisitos obrigatorios: Provider com 2 resources (team, project) e 2 data sources (teams, projects), CRUD completo, import support, acceptance tests, documentacao gerada com tfplugindocs.

Requisitos bonus: Nested blocks (team members), planmodifiers, custom validators, debug mode.

**Step 2: Commit**

```bash
git add desafios/05-terraform-provider/
git commit -m "feat(desafios): add challenge 05 - Terraform Provider"
```

---

### Task 18: Desafio 06 — Prometheus Exporter

**Files:**
- Create: `desafios/06-prometheus-exporter/README.md`

**Step 1: Escrever especificacao**

Contexto: Voce precisa monitorar uma API interna que nao expoe metricas. Crie um Prometheus exporter que faz scrape da API e expoe metricas no formato Prometheus.

Requisitos obrigatorios: Custom collector (Describe/Collect), scrape configurable (intervalo, timeout, targets), metricas de saude do exporter (scrape_duration, scrape_errors), endpoint /metrics, Dockerfile, testes.

Requisitos bonus: Multi-target support (como blackbox exporter), service discovery, alerting rules prontas, Grafana dashboard JSON.

**Step 2: Commit**

```bash
git add desafios/06-prometheus-exporter/
git commit -m "feat(desafios): add challenge 06 - Prometheus Exporter"
```

---

### Task 19: Desafio 07 — Pipeline CI/CD Engine

**Files:**
- Create: `desafios/07-pipeline-cicd-engine/README.md`

**Step 1: Escrever especificacao**

Contexto: Crie um mini engine de CI/CD (tipo um Drone/Tekton simplificado). Le definicao de pipeline em YAML, executa steps em containers (ou processos), gerencia dependencias entre steps.

Requisitos obrigatorios: Parser de pipeline YAML, executor com worker pool, dependencia entre steps (DAG), output em tempo real (streaming), status tracking (pending, running, success, failed), CLI para trigger/status/logs, testes 80%+, Docker.

Requisitos bonus: Paralelismo de steps independentes, artefatos entre steps, secrets injection, webhook trigger, UI web simples.

**Step 2: Commit**

```bash
git add desafios/07-pipeline-cicd-engine/
git commit -m "feat(desafios): add challenge 07 - CI/CD Pipeline Engine"
```

---

### Task 20: Desafio 08 — Incident Bot (ChatOps)

**Files:**
- Create: `desafios/08-incident-bot/README.md`

**Step 1: Escrever especificacao**

Contexto: Sua equipe de SRE precisa de um bot para gerenciar incidentes via Slack/Discord. O bot deve criar incidentes, escalar, atualizar status, e gerar post-mortem.

Requisitos obrigatorios: Webhook receiver para alertas (Alertmanager format), command handler (/incident create, /incident update, /incident resolve), timeline tracking, severity levels, estado persistido (SQLite), notificacoes (pode usar mock de Slack API), testes.

Requisitos bonus: Escalation policies, on-call rotation, post-mortem template generator, metricas (MTTR, MTTA).

**Step 2: Commit**

```bash
git add desafios/08-incident-bot/
git commit -m "feat(desafios): add challenge 08 - Incident Bot"
```

---

### Task 21: Desafio 09 — Chaos Testing Tool

**Files:**
- Create: `desafios/09-chaos-testing-tool/README.md`

**Step 1: Escrever especificacao**

Contexto: Crie uma ferramenta de chaos testing que injeta falhas em servicos HTTP e mede a resiliencia. Tipo um Gremlin/LitmusChaos simplificado.

Requisitos obrigatorios: Proxy HTTP com fault injection (latencia, erros, connection drop), cenarios definidos em YAML, execucao com duracao e ramp-up, metricas de impacto (latencia p50/p95/p99, error rate), relatorio final, CLI, testes.

Requisitos bonus: Kubernetes pod fault injection (delete pods, network partition via NetworkPolicy), steady-state hypothesis, abort conditions, dashboard web.

**Step 2: Commit**

```bash
git add desafios/09-chaos-testing-tool/
git commit -m "feat(desafios): add challenge 09 - Chaos Testing Tool"
```

---

### Task 22: Desafio 10 — Internal Developer Platform (IDP)

**Files:**
- Create: `desafios/10-internal-developer-platform/README.md`

**Step 1: Escrever especificacao**

Contexto: Crie o backend de um Internal Developer Platform (tipo Backstage simplificado). Devs registram servicos, visualizam dependencias, e fazem self-service de infra.

Requisitos obrigatorios: API REST para CRUD de servicos (nome, owner, repo, dependencies), catalogo de servicos com busca, dependency graph (quem depende de quem), templates de infra (gerar Dockerfile/Makefile/CI a partir de template), autenticacao JWT, banco de dados, arquitetura hexagonal, testes 80%+, Docker Compose.

Requisitos bonus: Kubernetes integration (listar pods do servico), metricas por servico (via Prometheus query), scorecards (qualidade do servico: tem testes? tem docs? tem alertas?), API de scaffolding (criar repo a partir de template).

**Step 2: Commit**

```bash
git add desafios/10-internal-developer-platform/
git commit -m "feat(desafios): add challenge 10 - Internal Developer Platform"
```

---

## Frente 4: Secoes "Para DevOps/SRE" nas Fases Existentes

### Task 23: Adicionar callouts DevOps/SRE em todas as fases

**Files:**
- Modify: `fase-00-o-despertar-do-gopher/README.md`
- Modify: `fase-01-os-alicerces/README.md`
- Modify: `fase-02-as-estruturas-de-poder/README.md`
- Modify: `fase-03-o-arsenal/README.md`
- Modify: `fase-04-a-modularidade/README.md`
- Modify: `fase-05-a-concorrencia/README.md`
- Modify: `fase-06-o-teste/README.md`
- Modify: `fase-07-a-rede/README.md`
- Modify: `fase-07b-o-guardiao-dos-dados/README.md`
- Modify: `fase-08-o-artesao/README.md`
- Modify: `fase-09-a-arquitetura/README.md`
- Modify: `fase-10-o-mestre/README.md`

**Step 1: Adicionar callout em cada README**

Inserir no inicio de cada README (apos a descricao da fase, antes do conteudo tecnico) um bloco:

```markdown
> **🔧 Para DevOps/SRE/Platform Engineers**
>
> [Conteudo contextual especifico — ver design doc para cada fase]
```

Conteudo por fase:

- **Fase 00:** "Go e a linguagem do ecossistema cloud-native. Docker, Kubernetes, Terraform, Prometheus, Vault, etcd, Consul, Istio, Jaeger, CRI-O, containerd — todos escritos em Go. Aprender Go e aprender a ler, contribuir e construir as ferramentas que voce usa todo dia."

- **Fase 01:** "Parsing de YAML/JSON para configs, validacao de inputs de pipeline, conversao de tipos ao ler metricas de /proc — tudo começa aqui. Os fundamentos sao o alicerce de toda automacao que voce vai construir."

- **Fase 02:** "Kubernetes e construido sobre interfaces. runtime.Object, client.Client, Reconciler — tudo e interface. Composicao sobre heranca e o padrao dominante em todo o ecossistema. Entender isso e pre-requisito para ler o source de qualquer ferramenta cloud-native."

- **Fase 03:** "Seu dia-a-dia: parsear logs, processar metricas, ler /proc/meminfo, transformar JSON de APIs. io.Reader/io.Writer e a base de tudo — de kubectl exec a terraform plan."

- **Fase 04:** "Todo projeto de infra segue a mesma estrutura: cmd/ para entrypoints, internal/ para logica, pkg/ para bibliotecas reutilizaveis. Operators, providers, exporters — todos seguem esse padrao."

- **Fase 05:** "Watch loops de operators, reconciliation concorrente, parallel health checks, fan-out para multiplos clusters, rate limiting de API calls — concorrencia e o coração de toda ferramenta de plataforma."

- **Fase 06:** "Testar infra e diferente: fake.NewSimpleClientset() para K8s, envtest para operators, testcontainers para bancos, httptest para webhooks. Se voce nao testa, voce nao deploya."

- **Fase 07:** "Webhooks de admission, APIs internas de plataforma, health/readiness probes, endpoints de metricas — HTTP e a lingua franca da infra moderna."

- **Fase 07b:** "etcd como state store de operators, estado de reconciliation, migrations em producao com zero-downtime, connection pooling para servicos de alta disponibilidade."

- **Fase 08:** "kubectl plugins, CLIs de plataforma (terraform, helm, argocd) — todas usam Cobra. Output inteligente (JSON para maquinas, tabela para humanos) e essencial para ferramentas que vivem em pipelines e terminais."

- **Fase 09:** "O controller pattern de Kubernetes E arquitetura hexagonal: o reconciler e um port, o client-go e um adapter, o CRD e o domain model. Entender hexagonal e entender como operators funcionam."

- **Fase 10:** "Day-2 operations: rollout strategies, canary deploys, runbooks automatizados, SLO/SLI com metricas Go, profiling de servicos em producao com pprof."

**Step 2: Commit**

```bash
git add fase-*/README.md
git commit -m "feat: add DevOps/SRE context callouts to all phases"
```

---

### Task 24: Atualizar README principal do treinamento

**Files:**
- Modify: `README.md` (go-mastery root)

**Step 1: Atualizar README**

Adicionar:
1. Mencao a Fase 11 na tabela de fases e no diagrama de jornada
2. Link para `desafios/README.md` no lugar do link unico para desafio-final
3. Nota sobre o perfil alvo: "Otimizado para DevOps, SRE e Engenheiros de Plataforma"
4. Atualizar contagem de exercicios (110+ -> 130+)

**Step 2: Commit**

```bash
git add README.md
git commit -m "docs: update main README with phase 11, challenge bank, and target profile"
```

---

## Ordem de Execucao Recomendada

As 4 frentes podem ser paralelizadas, mas dentro de cada frente a ordem importa:

```
Frente 1 (Tasks 1-4):    T1 → T2 → T3 → T4         [paralelo entre si]
Frente 2 (Tasks 5-12):   T5 → T6 → T7 → T8 → T9 → T10 → T11 → T12
Frente 3 (Tasks 13-22):  T13 → T14-T22              [T14-T22 paralelo entre si]
Frente 4 (Tasks 23-24):  T23 → T24
```

**Total: 24 tasks**
