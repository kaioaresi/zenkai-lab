# Plano de Treinamento - Go Mastery

## Visão Geral

| Atributo | Valor |
|----------|-------|
| Linguagem | Go (Golang) 1.24+ |
| Duração estimada | 12-16 semanas (dedicação parcial) |
| Nível | Zero ao Profissional |
| Metodologia | Feynman + Project-Based Learning |
| Exercícios totais | 110+ |
| Projetos de fase | 11 |
| Projeto final | 1 (Mini Infra Vision Analyzer) |
| Referência principal | [Go Official Docs](https://go.dev/doc/) |
| Projeto referência | infra-vision-analyzer |

---

## Fase 00 — O Despertar do Gopher

**Objetivo:** Entender por que Go existe, instalar o ambiente e escrever seus primeiros programas.

### Conteúdo
- Por que Go foi criado (problema do Google com C++ e compilação)
- Instalação e configuração do ambiente
- `go run`, `go build`, `go fmt`
- Estrutura de um programa Go: `package`, `import`, `func main()`
- `fmt.Println`, `fmt.Printf`, `fmt.Scanf`
- Variáveis: `var`, `:=`, tipos básicos
- Constantes e `iota`

### Exercícios (6)
1. Hello World customizado com seu nome
2. Calculadora de IMC com entrada do usuário
3. Conversor de temperatura (Celsius/Fahrenheit/Kelvin)
4. Gerador de tabuada com formatação alinhada
5. Calculadora de juros compostos
6. **Projeto:** CLI Calculator com operações básicas e histórico

### Referência Oficial
- https://go.dev/doc/tutorial/getting-started
- https://go.dev/tour/basics

---

## Fase 01 — Os Alicerces

**Objetivo:** Dominar o sistema de tipos, controle de fluxo e funções.

### Conteúdo
- Tipos primitivos: `int`, `float64`, `string`, `bool`, `byte`, `rune`
- Type conversions e type assertions
- `if/else`, `switch` (com e sem expressão), `for` (único loop do Go)
- `for range` sobre strings, arrays
- Funções: múltiplos retornos, named returns, variadic
- Funções como valores (first-class functions)
- Closures
- `defer`, `panic`, `recover`
- Arrays vs Slices (introdução)

### Exercícios (8)
1. Verificador de palíndromo com suporte a Unicode
2. FizzBuzz com switch (sem if/else)
3. Gerador de senha segura usando `crypto/rand`
4. Função que retorna múltiplos valores (divisão com resto e erro)
5. Implementar `map`, `filter`, `reduce` genéricos com closures
6. Fibonacci com memoização usando closure
7. Mini-interpretador de expressões com `defer` para cleanup
8. **Projeto:** Data Validator — validar CPF, email, data com funções puras

### Referência Oficial
- https://go.dev/tour/flowcontrol
- https://go.dev/tour/moretypes
- https://go.dev/doc/effective_go#functions

---

## Fase 02 — As Estruturas de Poder

**Objetivo:** Entender structs, métodos, ponteiros e interfaces — o coração do Go.

### Conteúdo
- Structs: declaração, inicialização, embedding (composição)
- Métodos: value receivers vs pointer receivers
- Ponteiros: `*` e `&`, quando usar
- Interfaces: implícitas, interface vazia `any`
- Composição vs Herança (Go não tem herança!)
- Type assertions e type switches
- Stringer interface (`fmt.Stringer`)
- Error interface (introdução)
- Generics básico (Go 1.18+): type parameters, constraints

### Exercícios (8)
1. Sistema de formas geométricas com interface `Shape` (Area, Perimeter)
2. Builder pattern para construir objetos complexos (inspirado em `FindingBuilder`)
3. Conta bancária com métodos e ponteiros (saldo, depósito, saque)
4. Sistema de animais com embedding (BaseAnimal + comportamentos)
5. Implementar `Stringer` para formatação customizada de structs
6. Type switch para processar diferentes tipos de pagamento
7. Função genérica `Contains[T comparable]` para slices
8. **Projeto:** Sistema de Inventário com interface `Resource` (inspirado em `model.Resource`)

### Referência Oficial
- https://go.dev/tour/methods
- https://go.dev/doc/effective_go#interfaces
- https://go.dev/doc/tutorial/generics

---

## Fase 03 — O Arsenal Completo

**Objetivo:** Dominar as estruturas de dados do Go e o tratamento de erros profissional.

### Conteúdo
- Slices em profundidade: `make`, `append`, `copy`, slice tricks
- Maps: CRUD, iteração, maps de maps
- Strings, bytes e runes: `strings`, `strconv`, `unicode`
- Error handling idiomático: `errors.New`, `fmt.Errorf` com `%w`
- Custom error types (inspirado em `AppError`)
- `errors.Is`, `errors.As`, sentinel errors
- Trabalhando com JSON: `encoding/json`, tags, marshal/unmarshal
- Trabalhando com arquivos: `os`, `io`, `bufio`
- io.Reader e io.Writer: composição, io.Copy, io.Pipe, bytes.Buffer
- io.TeeReader, io.MultiReader, io.MultiWriter
- Expressões regulares: `regexp`

### Exercícios (9)
1. Implementar uma stack e queue genéricas usando slices
2. Word counter que lê arquivo e retorna mapa de frequências
3. Custom error type `ValidationError` com código e detalhes (como `AppError`)
4. Parser de CSV manual usando `bufio.Scanner`
5. Serializador/deserializador JSON de structs complexos com tags customizadas
6. Grep simplificado: buscar padrão regex em arquivos de um diretório
7. Sistema de erros com wrapping e unwrapping (sentinel + custom)
8. **Projeto:** Log Parser — ler logs, parsear, filtrar, gerar relatório JSON
9. Compor io.Reader/io.Writer para transformar dados em pipeline

### Referência Oficial
- https://go.dev/blog/slices-intro
- https://go.dev/blog/maps
- https://go.dev/blog/error-handling-and-go
- https://go.dev/blog/go1.13-errors

---

## Fase 04 — A Modularidade

**Objetivo:** Organizar código em packages e modules como um profissional.

### Conteúdo
- Packages: criação, exportação (maiúscula), internal packages
- Go Modules: `go mod init`, `go mod tidy`, `go.sum`
- Dependências: `go get`, versionamento semântico
- Package `internal/` (encapsulamento de pacotes)
- Package `cmd/` para entry points
- Padrão de projeto de diretórios Go (inspirado em infra-vision-analyzer)
- Init functions e ordem de inicialização
- Documentação com `godoc`
- `reflect` package: TypeOf, ValueOf, iterando campos de struct
- `//go:embed` (Go 1.16+): embeddando arquivos no binário
- Build tags / build constraints (`//go:build`)
- `go generate` para geração de código

### Exercícios (9)
1. Criar módulo com package `mathutil` exportando funções
2. Separar o Log Parser (fase 03) em packages: `parser`, `filter`, `reporter`
3. Criar package `internal/validator` com validações reutilizáveis
4. Usar package externo (`github.com/fatih/color`) para output colorido
5. Documentar um package completo com exemplos executáveis
6. **Projeto:** Multi-Package App — reorganizar todos exercícios anteriores em estrutura profissional
7. Struct Tag Reader — usar reflect para ler e validar tags de struct
8. Embed Config — embeddar arquivo de configuração padrão no binário
9. Build Tags — criar versões debug/release com build constraints

### Referência Oficial
- https://go.dev/doc/modules/
- https://go.dev/blog/using-go-modules
- https://go.dev/doc/effective_go#packages

---

## Fase 05 — A Grande Concorrência

**Objetivo:** Dominar goroutines, channels e patterns de concorrência — o superpoder do Go.

### Conteúdo
- Goroutines: leves, baratas, como funcionam (M:N scheduling)
- Channels: unbuffered vs buffered, direcionais
- `select` statement: multiplexação de channels
- Patterns: fan-out/fan-in, pipeline, worker pool
- `sync.WaitGroup`: sincronização de goroutines
- `sync.Mutex` e `sync.RWMutex`: proteção de dados compartilhados
- `sync.Once`: inicialização lazy thread-safe
- `sync.Map`: mapa concorrente lock-free
- `context.Context`: cancelamento, timeout, deadline
- Race conditions e `go run -race`
- `atomic` package para operações atômicas

### Exercícios (10)
1. Download paralelo: buscar N URLs concorrentemente com goroutines
2. Producer-Consumer com channel buffered
3. Worker Pool: processar jobs com N workers (inspirado em `DocumentProcessingConfig`)
4. Pipeline de 3 estágios: gerar → transformar → salvar usando channels
5. Fan-out/Fan-in: distribuir trabalho e coletar resultados
6. Implementar rate limiter usando `time.Ticker` e channel
7. Cache thread-safe com `sync.RWMutex` (double-check locking como `ServiceFactory`)
8. Context com timeout: operação que cancela após N segundos
9. Detector de race condition: encontrar e corrigir bugs de concorrência
10. **Projeto:** Pipeline Processor — sistema de ETL concorrente com stages, workers e graceful shutdown

### Referência Oficial
- https://go.dev/tour/concurrency
- https://go.dev/doc/effective_go#concurrency
- https://go.dev/blog/pipelines
- https://go.dev/blog/context

---

## Fase 06 — O Teste é Lei

**Objetivo:** Escrever testes profissionais — unitários, de integração, benchmarks e mocks.

### Conteúdo
- `testing` package: `Test`, `Benchmark`, `Example`
- Table-driven tests (padrão ouro do Go)
- `t.Run` para sub-testes, `t.Parallel()` para testes paralelos
- Test helpers e `t.Helper()`
- Testando com interfaces (dependency injection em testes)
- Mock patterns: implementações fake para testes (como `MockClock`)
- `httptest` para testar handlers HTTP
- Coverage: `go test -cover`, `go tool cover`
- Benchmarks: `b.N`, `b.ResetTimer()`, `b.ReportAllocs()`
- Fuzzing: `testing.F` (Go 1.18+)
- `testify` (quando usar e quando não usar)

### Exercícios (8)
1. Table-driven test para função de validação de CPF (da Fase 01)
2. Benchmark comparando 3 implementações de busca em slice
3. Mock de interface: testar serviço que depende de `Repository`
4. Criar `MockClock` para testar código que depende de `time.Now()` (como `util/clock.go`)
5. `httptest`: testar um handler HTTP completo com request/response
6. Fuzz test para encontrar bugs em parser de entrada
7. Test fixture: setup e teardown com `TestMain`
8. **Projeto:** Test Suite Completa — alcançar 90%+ de coverage no Pipeline Processor (Fase 05)

### Referência Oficial
- https://go.dev/doc/tutorial/add-a-test
- https://pkg.go.dev/testing
- https://go.dev/blog/subtests
- https://go.dev/doc/security/fuzz/

---

## Fase 07 — A Rede Digital

**Objetivo:** Construir APIs HTTP profissionais com Go.

### Conteúdo
- `net/http`: Server, Handler, HandlerFunc, ServeMux
- Request/Response: headers, body, status codes
- Roteamento com `chi` router (como infra-vision-analyzer)
- JSON API: encoding/decoding, validation
- Middleware pattern: logging, auth, CORS, rate limiting
- `http.ResponseWriter` wrapper para capturar status (como `responseWriter`)
- Context em requests HTTP
- WebSocket básico com `golang.org/x/net/websocket`
- Graceful shutdown com `signal.Notify`
- CORS e segurança básica
- JWT authentication middleware
- TLS/HTTPS configuração
- Security headers middleware
- Input sanitization e OWASP Top 10 awareness

### Exercícios (9)
1. Servidor HTTP básico com `net/http` que serve JSON
2. CRUD API com `chi` router e armazenamento em memória
3. Middleware de logging que registra method, path, status e duração (como `LoggingMiddleware`)
4. Middleware de rate limiting por IP
5. Wrapper de `ResponseWriter` para capturar status code
6. API com validação de input usando `go-playground/validator`
7. Graceful shutdown com `context` e `signal.Notify`
8. **Projeto:** REST API Completa — API de gerenciamento de tarefas com CRUD, middleware stack, validação e graceful shutdown
9. Security Middleware — implementar JWT auth + security headers + input sanitization

### Referência Oficial
- https://pkg.go.dev/net/http
- https://go.dev/doc/articles/wiki/
- https://go.dev/blog/context

---

## Fase 07b — O Guardião dos Dados

**Objetivo:** Dominar acesso a banco de dados em Go — SQL, migrations, connection pooling e patterns.

### Conteúdo
- `database/sql`: Open, Query, QueryRow, Exec
- Connection pooling: SetMaxOpenConns, SetMaxIdleConns
- Prepared statements e SQL injection prevention
- Migrations com `golang-migrate`
- `sqlx` para queries mais ergonômicas
- Repository pattern com interface
- Transactions: Begin, Commit, Rollback
- Context-aware queries
- PostgreSQL com `pgx`

### Exercícios (8)
1. CRUD básico com `database/sql` e SQLite
2. Connection pool configuração e monitoramento
3. Migrations up/down com golang-migrate
4. Repository pattern com interface + implementação SQL
5. Transactions: transferência bancária atômica
6. Queries com `sqlx` — StructScan, NamedExec
7. Bulk insert otimizado com prepared statements
8. **Projeto:** API + Banco — REST API da Fase 07 com persistência real em PostgreSQL

### Referência Oficial
- https://pkg.go.dev/database/sql
- https://go.dev/doc/database/
- https://github.com/jmoiron/sqlx

---

## Fase 08 — O Artesão de CLIs

**Objetivo:** Construir ferramentas de linha de comando profissionais.

### Conteúdo
- `cobra` framework: commands, subcommands, flags
- `viper`: configuração multi-source (flags, env, file, defaults)
- `zap` structured logging: levels, fields, formatação
- Configuração 12-factor com variáveis de ambiente
- Profile management (como infra-vision-analyzer)
- Smart output: detectar terminal vs pipe (como `GetSmartOutputFormat`)
- Múltiplos formatos de saída: JSON, YAML, Table, Markdown
- Tabelas no terminal com `tablewriter`
- Cores e formatação com `fatih/color`
- Progress bars e spinners

### Exercícios (7)
1. CLI básica com Cobra: `app version`, `app help`
2. Subcomandos com flags: `app scan --region us-east-1 --format json`
3. Configuração com Viper: ler de arquivo YAML + env vars + flags (como `root.go`)
4. Logger com Zap: 3 níveis (silent, verbose, debug) (como `NewLoggerWithVerbose`)
5. Output multi-formato: mesmos dados em JSON, YAML e table
6. Detecção inteligente de terminal vs pipe
7. **Projeto:** CLI Tool Profissional — ferramenta que lista processos do sistema com filtros, múltiplos outputs e configuração persistente

### Referência Oficial
- https://cobra.dev/
- https://github.com/spf13/viper
- https://pkg.go.dev/go.uber.org/zap

---

## Fase 09 — A Arquitetura Limpa

**Objetivo:** Aplicar padrões de arquitetura e design patterns profissionais.

### Conteúdo
- Arquitetura Hexagonal (Ports & Adapters) — como infra-vision-analyzer
- Domain-Driven Design (DDD) em Go
- Ports: interfaces como contratos (`ports/scanner.go`, `ports/store.go`)
- Adapters: implementações concretas (`adapters/memory/`, `adapters/chroma/`)
- Interface Segregation Principle (ISP): interfaces pequenas e focadas
- Repository pattern com interface segregation
- Factory pattern (como `ServiceFactory`)
- Builder pattern (como `FindingBuilder`)
- Registry pattern (como `CollectorRegistry`)
- Strategy pattern para formatadores
- Dependency injection sem framework
- Composite interfaces

### Exercícios (6)
1. Definir ports (interfaces) para um sistema de notificações
2. Implementar 3 adapters: email, SMS, push notification
3. Repository pattern com in-memory store e interface segregation (como `ScanStore`)
4. Factory com cache thread-safe (como `ServiceFactory` com double-check locking)
5. Registry de plugins com registro dinâmico (como `CollectorRegistry`)
6. **Projeto:** Hexagonal App — aplicação com ports, adapters, core domain, handlers e testes

### Referência Oficial
- https://go.dev/doc/effective_go#interfaces
- https://go.dev/blog/laws-of-reflection (para patterns avançados)

---

## Fase 10 — O Mestre Completo

**Objetivo:** Preparar código para produção — Docker, CI/CD, profiling e deploy.

### Conteúdo
- Dockerfile multi-stage (como infra-vision-analyzer)
- Docker Compose para desenvolvimento
- Binary stripping: `-ldflags "-s -w"`
- Version injection no build: `-X main.Version=$(VERSION)`
- Cross-compilation: `GOOS`, `GOARCH`
- Makefile profissional (como infra-vision-analyzer)
- `golangci-lint`: configuração e uso
- Profiling: `pprof`, CPU profile, memory profile
- `go test -race` para detectar race conditions
- Métricas e health checks
- GitHub Actions para CI/CD
- Release com `goreleaser`
- gRPC: protobuf, server, client, interceptors
- OpenTelemetry: tracing, metrics, exporters
- Delve debugger: breakpoints, remote debugging
- `go tool trace` para análise de runtime
- Escape analysis com `go build -gcflags='-m'`
- Go Memory Model: happens-before, sincronização

### Exercícios (9)
1. Dockerfile multi-stage com distroless (como infra-vision-analyzer)
2. Docker Compose com serviço Go + PostgreSQL
3. Makefile com targets: build, test, lint, docker, release (como infra-vision-analyzer)
4. Injetar versão e commit no binário via ldflags
5. Pipeline GitHub Actions: lint → test → build → docker
6. **Projeto:** Production Deploy — containerizar o projeto da Fase 09 com CI/CD completo
7. Serviço gRPC com protobuf e interceptors
8. Instrumentar aplicação com OpenTelemetry tracing
9. Escape analysis — otimizar alocações heap vs stack

### Referência Oficial
- https://docs.docker.com/language/golang/
- https://go.dev/blog/pprof
- https://golangci-lint.run/

---

## Desafio Final — Mini Infra Vision Analyzer

**Objetivo:** Construir uma versão simplificada do infra-vision-analyzer aplicando TUDO que foi aprendido.

### Requisitos
Construir um **System Analyzer** que:

1. **CLI com Cobra** — comandos `scan`, `serve`, `version`
2. **Arquitetura Hexagonal** — ports, adapters, core domain
3. **Collectors** — coletar informações do sistema (CPU, memória, disco, processos)
4. **REST API** — endpoints para iniciar scan, listar resultados, buscar por ID
5. **Concorrência** — collectors rodando em goroutines com worker pool
6. **WebSocket** — notificações em tempo real do progresso do scan
7. **Múltiplos outputs** — JSON, YAML, Table
8. **Logging estruturado** — Zap com contexto
9. **Configuração** — Viper com arquivo + env vars
10. **Testes** — 80%+ coverage com table-driven tests
11. **Docker** — Multi-stage build com health check
12. **Makefile** — build, test, lint, docker

### Avaliação
O projeto será avaliado pelo [agente de avaliação](avaliacao/) em 10 critérios com nota de 0-10 cada.

---

## Fontes e Referências

| Fonte | Tipo | Link |
|-------|------|------|
| Go Documentation | Oficial | https://go.dev/doc/ |
| Effective Go | Oficial | https://go.dev/doc/effective_go |
| Go Spec | Oficial | https://go.dev/ref/spec |
| Go Blog | Oficial | https://go.dev/blog/ |
| Go by Example | Tutorial | https://gobyexample.com/ |
| Go Standard Library | Referência | https://pkg.go.dev/std |
| infra-vision-analyzer | Projeto | Projeto de referência production-ready |
