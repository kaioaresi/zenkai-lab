# Desafio 09 — Chaos Testing Tool

> **Dificuldade:** ★★★★☆ | **Tipo:** Testing / Resiliencia | **Fases aplicadas:** 05, 06, 11

> **"Quebre em producao simulada para nao quebrar em producao real."**

---

## Contexto

Sua empresa adotou microservicos, mas ninguem sabe como o sistema se comporta quando um servico fica lento, retorna erros ou desaparece. Game days sao feitos manualmente — alguem faz `kill -9` num pod e todos olham dashboards. Voce foi designado para construir uma **ferramenta de chaos testing** que permite definir experimentos de falha de forma declarativa (YAML), executar injecao de falhas controlada, coletar evidencias e gerar relatorios estruturados. O objetivo e transformar game days ad-hoc em exercicios reproduziveis e documentados.

---

## Requisitos Funcionais

### 1. Experiment Definition (YAML)
```yaml
name: payment-latency-test
description: "Testar resiliencia do checkout quando payment-api esta lento"
target:
  service: payment-api
  endpoint: "http://payment-api:8080/api/v1/charge"
  method: POST

hypothesis:
  description: "Checkout deve completar em menos de 5s mesmo com payment lento"
  probe:
    url: "http://checkout:8080/api/v1/orders"
    method: POST
    body: '{"item": "test", "amount": 100}'
    expected_status: 200
    max_duration: "5s"

faults:
  - type: latency
    duration: "60s"
    params:
      delay: "3s"
      jitter: "500ms"

  - type: http_error
    duration: "30s"
    params:
      status_code: 503
      probability: 0.5

  - type: unavailable
    duration: "30s"
    params:
      drop_connections: true

steady_state:
  probes:
    - url: "http://checkout:8080/health"
      expected_status: 200
    - url: "http://payment-api:8080/health"
      expected_status: 200

rollback:
  - command: "kubectl rollout restart deployment/payment-api"
    timeout: "60s"
```

### 2. Fault Injectors
```go
type FaultInjector interface {
    Name() string
    Inject(ctx context.Context, target Target, params FaultParams) error
    Stop(ctx context.Context) error
    Status() FaultStatus
}
```

Implementar pelo menos:
- **LatencyInjector** — proxy que adiciona delay configuravel a requests
- **HTTPErrorInjector** — proxy que retorna status code de erro com probabilidade configuravel
- **UnavailableInjector** — bloqueia conexoes ao target (drop ou reject)

Cada injector deve:
- Respeitar `context.Context` para cancelamento
- Ter duracao maxima (fail-safe)
- Reportar status (active, stopped, error)
- Ser revertivel (stop limpa o estado)

### 3. Execution Engine
- **Pre-check** — verificar steady state antes de iniciar
- **Inject** — aplicar faults na ordem definida
- **Probe** — durante e apos injecao, executar hipotese
- **Collect** — capturar metricas, latencias, status codes durante o experimento
- **Rollback** — em caso de falha ou ao final, executar rollback steps
- **Report** — gerar relatorio estruturado

### 4. Evidence Collector
```go
type Evidence struct {
    Timestamp   time.Time     `json:"timestamp"`
    Phase       string        `json:"phase"`       // steady_state, fault_active, recovery
    ProbeURL    string        `json:"probe_url"`
    StatusCode  int           `json:"status_code"`
    Duration    time.Duration `json:"duration"`
    Error       string        `json:"error,omitempty"`
}
```

- Coletar probes periodicamente durante todo o experimento
- Registrar timestamp, latencia, status code e erros
- Comparar metricas pre/durante/pos injecao

### 5. Relatorio Final
```
=== Chaos Experiment Report ===
Name: payment-latency-test
Date: 2024-01-15 14:30:00 UTC
Duration: 2m30s
Result: PASSED

Hypothesis: Checkout deve completar em menos de 5s mesmo com payment lento
Verdict: CONFIRMED

Steady State (pre):  200 OK, avg 120ms
During Fault:        200 OK, avg 3.8s (within 5s threshold)
Recovery:            200 OK, avg 130ms

Faults Applied:
  - latency (3s +/- 500ms) for 60s -> OK
  - http_error (503 @ 50%) for 30s -> OK
  - unavailable (drop) for 30s -> OK

Evidence: 45 probes collected, 0 failures
```

### 6. CLI
```bash
chaos run experiment.yaml              # Executar experimento
chaos run experiment.yaml --dry-run    # Validar sem executar
chaos validate experiment.yaml         # Validar YAML
chaos report <run-id>                  # Re-exibir relatorio
chaos list                             # Listar experimentos executados
```

### 7. Testes
- **Fault injectors** — testar cada injector isoladamente com HTTP server fake
- **Engine** — testar fluxo completo com faults fake
- **Evidence collector** — testar coleta e comparacao
- **Dry-run** — testar validacao sem execucao
- **Race detector** — `go test -race` limpo
- **80%+ coverage**

---

## Requisitos Bonus

- **Integracao com metricas** — consultar Prometheus durante o experimento para enriquecer evidencias
- **Modo dry-run avancado** — mostrar exatamente o que seria feito, incluindo requests e timings simulados
- **Comparacao antes/depois** — gerar diff de metricas (latencia p50/p95/p99, error rate) pre vs durante vs pos
- **Dashboard de historico** — API para listar experimentos passados com resultado e tendencias
- **Kubernetes-native faults** — injetar falhas via NetworkPolicy ou pod delete alem de proxy HTTP
- **Export** — relatorio em JSON, Markdown e HTML

---

## Arquitetura Sugerida

```
chaos-tool/
├── main.go
├── cmd/
│   ├── root.go
│   ├── run.go
│   ├── validate.go
│   ├── report.go
│   └── list.go
├── internal/
│   ├── domain/
│   │   ├── experiment.go      # Experiment, Fault, Hypothesis models
│   │   ├── evidence.go        # Evidence model
│   │   ├── report.go          # Report model + rendering
│   │   └── errors.go
│   ├── parser/
│   │   ├── yaml_parser.go     # Parse YAML -> Experiment
│   │   ├── validator.go       # Validacao do experimento
│   │   └── parser_test.go
│   ├── engine/
│   │   ├── engine.go          # Orquestrador do experimento
│   │   ├── engine_test.go
│   │   └── phases.go          # Pre-check, inject, probe, rollback
│   ├── injector/
│   │   ├── injector.go        # FaultInjector interface
│   │   ├── latency.go         # LatencyInjector (proxy)
│   │   ├── http_error.go      # HTTPErrorInjector (proxy)
│   │   ├── unavailable.go     # UnavailableInjector
│   │   ├── registry.go        # Injector registry
│   │   └── injector_test.go
│   ├── collector/
│   │   ├── collector.go       # Evidence collector
│   │   ├── probe.go           # HTTP probe executor
│   │   └── collector_test.go
│   ├── store/
│   │   ├── store.go           # Interface Store
│   │   └── filesystem.go      # Store em arquivos JSON
│   └── config/
│       └── config.go
├── experiments/
│   ├── latency-test.yaml
│   ├── error-rate-test.yaml
│   └── unavailable-test.yaml
├── Makefile
├── Dockerfile
├── .golangci.yml
└── go.mod
```

**Decisoes-chave de design:**
- **Fases explicitas** — pre-check, inject, probe, rollback sao fases distintas no engine, nao um loop generico
- **Injectors como plugins** — registry de injectors permite adicionar novos tipos sem alterar o engine
- **Evidence imutavel** — uma vez coletada, evidence nao muda; o relatorio e derivado das evidences
- **Rollback obrigatorio** — todo experimento tem rollback steps; o engine executa mesmo em caso de panic (defer)
- **Store em filesystem** — cada execucao gera um diretorio com experiment.yaml, evidences.json e report.txt

---

## Stack Tecnica

| Componente | Biblioteca / Ferramenta |
|---|---|
| CLI | `github.com/spf13/cobra` v1.8+ |
| Config | `github.com/spf13/viper` v1.18+ |
| YAML | `gopkg.in/yaml.v3` |
| HTTP Proxy | `net/http/httputil` (ReverseProxy) |
| Logging | `go.uber.org/zap` |
| Concorrencia | `sync`, `context`, `time` |
| Metricas (bonus) | `github.com/prometheus/client_golang` |
| Lint | `golangci-lint` v1.55+ |

---

## Criterios de Avaliacao

| # | Criterio | Peso | Nota 8+ | Nota 5- |
|---|----------|------|---------|---------|
| 1 | **Seguranca Operacional** | 20% | Timeouts, rollback automatico, fail-safe, dry-run | Sem rollback, sem timeout, pode causar dano real |
| 2 | **Fault Injectors** | 15% | 3 tipos funcionais, interface clara, reversiveis | Injectors basicos ou nao-reversiveis |
| 3 | **Engine de Execucao** | 15% | Fases claras, context propagado, rollback em defer | Engine fragil, sem fases |
| 4 | **Testes** | 15% | Injectors, engine e collector testados, 80%+ coverage | Sem testes |
| 5 | **Relatorio** | 10% | Estruturado, comparacao pre/durante/pos, veredicto claro | Relatorio minimo ou inexistente |
| 6 | **Evidence Collection** | 5% | Probes periodicos, timestamps, metricas coletadas | Sem coleta de evidencias |
| 7 | **Parser e Validacao** | 5% | YAML validado, erros claros, dry-run funcional | Parser basico |
| 8 | **Arquitetura** | 5% | Injectors/engine/collector separados, interfaces | Tudo junto |
| 9 | **Codigo Idiomatico** | 5% | Naming Go, error handling, context usage | Estilo nao-Go |
| 10 | **Documentacao** | 5% | README, exemplos de YAML, explicacao do fluxo | Sem docs |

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

1. **Seguranca primeiro** — implemente rollback e timeout antes de qualquer fault injector; o engine deve ser fail-safe por design
2. **Proxy HTTP e o caminho** — use `httputil.ReverseProxy` com middleware para injetar latencia e erros; e mais simples e seguro que interceptar rede
3. **Dry-run nao e opcional** — todo experimento deve ser validavel sem efeito colateral; e sua rede de seguranca
4. **Evidence e probe sao goroutines** — rode probes em goroutine separada durante todo o experimento, coletando evidencias periodicamente
5. **Relatorio e derivado** — nao construa o relatorio durante a execucao; colete evidences e gere o relatorio no final
6. **Comece simples** — implemente apenas LatencyInjector primeiro; depois adicione os outros

---

## Referencias

- [Principles of Chaos Engineering](https://principlesofchaos.org/)
- [Chaos Monkey](https://netflix.github.io/chaosmonkey/)
- [Litmus Chaos](https://litmuschaos.io/)
- [httputil.ReverseProxy](https://pkg.go.dev/net/http/httputil#ReverseProxy)
- [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- [Context Package](https://pkg.go.dev/context)

---

*"A confianca no sistema vem de testa-lo nos piores cenarios, nao nos melhores."*
