# Desafio 01 — Mini System Analyzer

> **Dificuldade:** ★★★★☆ | **Tipo:** CLI + API | **Fases aplicadas:** 05, 07, 08, 09, 10

> **Nota:** Este desafio e o desafio clássico em [../../desafio-final/](../../desafio-final/) compartilham a mesma especificacao. Esta versao existe para manter a numeracao consistente dentro do diretorio `desafios/`.

> **"Mostre que voce domina Go construindo um projeto real, do zero, aplicando TUDO que aprendeu."**

---

## Contexto

Sua equipe de infraestrutura precisa de visibilidade rapida sobre o estado das maquinas do parque. Hoje cada engenheiro roda comandos ad-hoc (`free -m`, `df -h`, `top`) e cola resultados em planilhas. Voce recebeu a missao de construir um **System Analyzer** — uma ferramenta CLI + API que coleta, analisa e reporta informacoes do sistema operacional de forma padronizada. Este projeto e uma versao simplificada do [infra-vision-analyzer](https://github.com/aresi/infra-vision-analyzer), aplicando os mesmos padroes e arquitetura.

---

## Requisitos Funcionais

### 1. CLI (Cobra)
```bash
# Comandos obrigatorios
sysanalyzer scan                    # Scan completo do sistema
sysanalyzer scan --collectors cpu,mem  # Scan especifico
sysanalyzer scan --format json      # Output em JSON
sysanalyzer scan --format table     # Output em tabela
sysanalyzer scan --format yaml      # Output em YAML
sysanalyzer serve --port 8080       # Iniciar API REST
sysanalyzer version                 # Versao com commit e data
```

### 2. Collectors (Goroutines + Registry)
Implementar collectors para:
- **CPU** — uso, cores, modelo
- **Memoria** — total, usado, livre, swap
- **Disco** — particoes, uso, filesystem
- **Processos** — top 10 por CPU e memoria
- **Network** — interfaces, IPs, bytes in/out

Cada collector deve:
- Implementar interface `Collector`
- Ser registrado via `CollectorRegistry`
- Rodar em goroutine separada
- Respeitar `context.Context` para cancelamento

### 3. REST API (Chi + Middleware)
```
GET  /api/v1/health              -> Health check
POST /api/v1/scans               -> Iniciar scan
GET  /api/v1/scans               -> Listar scans
GET  /api/v1/scans/{id}          -> Detalhes do scan
GET  /api/v1/scans/{id}/resources -> Recursos coletados
```

### 4. Arquitetura Hexagonal
```
sysanalyzer/
├── main.go
├── cmd/
│   ├── root.go
│   ├── scan.go
│   ├── serve.go
│   └── version.go
├── internal/
│   ├── api/
│   │   ├── ports/         # Interfaces (Scanner, Store, etc.)
│   │   ├── core/          # Domain models (ScanJob, Resource)
│   │   ├── adapters/
│   │   │   └── memory/    # In-memory store
│   │   └── handlers/      # HTTP handlers
│   ├── collector/
│   │   ├── collector.go   # Interface Collector
│   │   ├── registry.go    # CollectorRegistry
│   │   └── system/        # Implementacoes (cpu, mem, disk, proc, net)
│   ├── config/
│   │   └── constants.go   # 12-factor config
│   └── util/
│       ├── logger.go      # Zap logger factory
│       └── errors.go      # Error utilities
├── Makefile
├── Dockerfile
├── compose.yml
├── .golangci.yml
├── .github/workflows/ci.yml
├── go.mod
└── go.sum
```

### 5. Concorrencia
- Collectors rodando em **worker pool** com N workers configuravel
- **Channels** para enviar resultados dos collectors
- **Context** com timeout para cancelamento
- **WaitGroup** para sincronizacao
- **Mutex** para acesso thread-safe ao store

### 6. Middleware Stack
- Logging (method, path, status, duration)
- Request ID (UUID por request)
- Recovery (panic -> 500 com log)
- CORS

### 7. Configuracao (Viper)
```yaml
# ~/.sysanalyzer/config.yaml
server:
  port: 8080
  host: "0.0.0.0"
scan:
  timeout: "30s"
  workers: 5
log:
  level: "info"
```

### 8. Logging (Zap)
- 3 niveis: silent (warn+), verbose (info+), debug
- Structured fields (nao interpolacao)
- Request-scoped logger via context

### 9. Testes
- **80%+ coverage** geral
- **Table-driven tests** para handlers e collectors
- **Mock store** para testes de handlers
- **httptest** para testes de API
- **`go test -race`** sem warnings

### 10. Docker
- Multi-stage build (builder + distroless)
- Binary stripping (`-s -w`)
- Version injection via build args
- Health check

### 11. Makefile
```makefile
make build        # Compilar
make test         # Testar com race detector
make lint         # golangci-lint
make docker       # Build Docker image
make run          # Compilar e executar
make coverage     # Gerar relatorio de coverage
make clean        # Limpar artifacts
```

### 12. CI/CD
- GitHub Actions: lint -> test -> build -> docker

---

## Requisitos Bonus

- Request-scoped logger injetado via middleware
- Metricas Prometheus (`/metrics`) com histograma de duracao de scan
- Perfis de scan (ex: `--profile minimal` coleta apenas CPU e memoria)
- WebSocket para progresso de scan em tempo real
- Graceful shutdown com signal handling (`SIGTERM`, `SIGINT`)

---

## Stack Tecnica

| Componente | Biblioteca / Ferramenta |
|---|---|
| CLI | `github.com/spf13/cobra` v1.8+ |
| Config | `github.com/spf13/viper` v1.18+ |
| Router HTTP | `github.com/go-chi/chi/v5` |
| Logging | `go.uber.org/zap` |
| Metricas | `github.com/prometheus/client_golang` |
| UUID | `github.com/google/uuid` |
| Lint | `golangci-lint` v1.55+ |
| Container | Docker multi-stage + distroless |

---

## Criterios de Avaliacao

| # | Criterio | Peso | Nota 8+ | Nota 5- |
|---|----------|------|---------|---------|
| 1 | **Arquitetura** | 15% | Hexagonal clara, ports/adapters bem definidos, zero import circular | Tudo em `main.go` ou camadas misturadas |
| 2 | **Concorrencia** | 15% | Worker pool, channels tipados, context propagado, race-free | Goroutines soltas, sem sincronizacao |
| 3 | **Error Handling** | 10% | Custom errors, wrapping com `%w`, sentinel errors, erros nunca engolidos | `panic` ou `_` em erros |
| 4 | **Testes** | 15% | 80%+ coverage, table-driven, mocks, httptest, `-race` limpo | Poucos testes ou so happy path |
| 5 | **API Design** | 10% | RESTful, status codes corretos, middleware completo, validation | Rotas inconsistentes, sem middleware |
| 6 | **CLI** | 10% | Cobra bem estruturado, flags, multi-output, help util | Cobra basico, sem flags, output unico |
| 7 | **Codigo Idiomatico** | 10% | Naming Go, receivers corretos, error como valor, `go vet` limpo | Estilo Java/Python, nomes longos |
| 8 | **Configuracao** | 5% | Viper + env vars + defaults, 12-factor | Valores hardcoded |
| 9 | **Docker & Build** | 5% | Multi-stage, distroless, Makefile completo, CI verde | Dockerfile simples, sem Makefile |
| 10 | **Documentacao** | 5% | godoc, README com exemplos, comentarios uteis | Sem README, sem comentarios |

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

1. **Comece pelo domain** — defina seus models e interfaces antes de implementar
2. **Teste desde o inicio** — nao deixe testes para o final
3. **Use `go vet`, `go fmt`, `golangci-lint`** a cada commit
4. **Consulte o infra-vision-analyzer** como referencia de padroes
5. **Leia a documentacao oficial** — nao o Stack Overflow
6. **Commit frequentemente** — cada feature deve ser um commit

---

## Referencias

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Chi Router](https://github.com/go-chi/chi)
- [Cobra](https://github.com/spf13/cobra)
- [Viper](https://github.com/spf13/viper)
- [Zap Logger](https://github.com/uber-go/zap)
- [infra-vision-analyzer](https://github.com/aresi/infra-vision-analyzer) — projeto de referencia

---

## Entrega

1. Repositorio Git com historico limpo
2. README com instrucoes de build e uso
3. Todos os testes passando
4. Docker image funcional
5. CI pipeline verde

---

*"O verdadeiro mestre nao e aquele que sabe tudo, mas aquele que sabe construir."*
