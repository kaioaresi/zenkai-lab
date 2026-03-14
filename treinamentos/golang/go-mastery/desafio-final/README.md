# Desafio Final — Mini System Analyzer

> **"Mostre que você domina Go construindo um projeto real, do zero, aplicando TUDO que aprendeu."**

## O Desafio

Construir um **System Analyzer** — uma ferramenta CLI + API que coleta, analisa e reporta informações do sistema operacional. Este projeto é uma versão simplificada do [infra-vision-analyzer](https://github.com/aresi/infra-vision-analyzer), aplicando os mesmos padrões e arquitetura.

## Requisitos Funcionais

### 1. CLI (Cobra)
```bash
# Comandos obrigatórios
sysanalyzer scan                    # Scan completo do sistema
sysanalyzer scan --collectors cpu,mem  # Scan específico
sysanalyzer scan --format json      # Output em JSON
sysanalyzer scan --format table     # Output em tabela
sysanalyzer scan --format yaml      # Output em YAML
sysanalyzer serve --port 8080       # Iniciar API REST
sysanalyzer version                 # Versão com commit e data
```

### 2. Collectors (Goroutines + Registry)
Implementar collectors para:
- **CPU** — uso, cores, modelo
- **Memória** — total, usado, livre, swap
- **Disco** — partições, uso, filesystem
- **Processos** — top 10 por CPU e memória
- **Network** — interfaces, IPs, bytes in/out

Cada collector deve:
- Implementar interface `Collector`
- Ser registrado via `CollectorRegistry`
- Rodar em goroutine separada
- Respeitar `context.Context` para cancelamento

### 3. REST API (Chi + Middleware)
```
GET  /api/v1/health              → Health check
POST /api/v1/scans               → Iniciar scan
GET  /api/v1/scans               → Listar scans
GET  /api/v1/scans/{id}          → Detalhes do scan
GET  /api/v1/scans/{id}/resources → Recursos coletados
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
│   │   └── system/        # Implementações (cpu, mem, disk, proc, net)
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

### 5. Concorrência
- Collectors rodando em **worker pool** com N workers configurável
- **Channels** para enviar resultados dos collectors
- **Context** com timeout para cancelamento
- **WaitGroup** para sincronização
- **Mutex** para acesso thread-safe ao store

### 6. Middleware Stack
- Logging (method, path, status, duration)
- Request ID (UUID por request)
- Recovery (panic → 500 com log)
- CORS

### 7. Configuração (Viper)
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
- 3 níveis: silent (warn+), verbose (info+), debug
- Structured fields (não interpolação)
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
make coverage     # Gerar relatório de coverage
make clean        # Limpar artifacts
```

### 12. CI/CD
- GitHub Actions: lint → test → build → docker

## Critérios de Avaliação

O projeto será avaliado pelo [agente de avaliação](../avaliacao/) nos seguintes critérios (0-10 cada):

| # | Critério | Peso | O que é avaliado |
|---|----------|------|------------------|
| 1 | **Arquitetura** | 15% | Hexagonal, ports/adapters, separação de responsabilidades |
| 2 | **Concorrência** | 15% | Goroutines, channels, sync, race-free |
| 3 | **Error Handling** | 10% | Custom errors, wrapping, sentinel, tratamento consistente |
| 4 | **Testes** | 15% | Coverage, table-driven, mocks, httptest |
| 5 | **API Design** | 10% | RESTful, middleware, validation, responses |
| 6 | **CLI** | 10% | Cobra, flags, multi-output, UX |
| 7 | **Código Idiomático** | 10% | Go conventions, naming, formatting |
| 8 | **Configuração** | 5% | Viper, 12-factor, env vars |
| 9 | **Docker & Build** | 5% | Multi-stage, Makefile, CI/CD |
| 10 | **Documentação** | 5% | godoc, README, comentários úteis |

### Classificação

| Nota Final | Nível |
|-----------|-------|
| 90-100 | Gopher Mestre — Pronto para liderar projetos Go |
| 75-89 | Gopher Avançado — Contribui em projetos complexos |
| 60-74 | Gopher Intermediário — Bom fundamento, precisa praticar mais |
| 40-59 | Gopher Iniciante — Revisar fases anteriores |
| 0-39 | Precisa recomeçar do Fase 00 |

## Dicas

1. **Comece pelo domain** — defina seus models e interfaces antes de implementar
2. **Teste desde o início** — não deixe testes para o final
3. **Use `go vet`, `go fmt`, `golangci-lint`** a cada commit
4. **Consulte o infra-vision-analyzer** como referência de padrões
5. **Leia a documentação oficial** — não o Stack Overflow
6. **Commit frequentemente** — cada feature deve ser um commit

## Entrega

1. Repositório Git com histórico limpo
2. README com instruções de build e uso
3. Todos os testes passando
4. Docker image funcional
5. CI pipeline verde

---

*"O verdadeiro mestre não é aquele que sabe tudo, mas aquele que sabe construir."*
