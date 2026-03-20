# Desafio 02 — REST API de Gestao de Deploys

> **Dificuldade:** ★★★☆☆ | **Tipo:** API REST | **Fases aplicadas:** 03, 06, 07, 07b, 09

> **"Quem controla os deploys, controla a estabilidade."**

---

## Contexto

Sua empresa opera dezenas de microservicos distribuidos em tres ambientes: `dev`, `staging` e `prod`. Hoje o rastreamento de deploys acontece por mensagens em canais do Slack e planilhas compartilhadas — ninguem sabe com certeza qual versao esta rodando onde, e rollbacks sao feitos manualmente via SSH. Voce recebeu a missao de construir uma **API interna de gestao de deploys** que centralize o registro, consulta, aprovacao e rollback de deploys, servindo como fonte unica de verdade para todo o time de engenharia.

---

## Requisitos Funcionais

### 1. CRUD de Deploys
```
POST   /api/v1/deploys              -> Registrar novo deploy
GET    /api/v1/deploys              -> Listar deploys (com filtros)
GET    /api/v1/deploys/{id}         -> Detalhes de um deploy
PATCH  /api/v1/deploys/{id}         -> Atualizar status
DELETE /api/v1/deploys/{id}         -> Remover registro (soft delete)
```

Filtros obrigatorios:
- `?environment=prod` — por ambiente
- `?status=success` — por status (`pending`, `running`, `success`, `failed`, `rolledback`)
- `?service=payment-api` — por nome do servico
- `?from=2024-01-01&to=2024-01-31` — intervalo de datas
- Paginacao com `?page=1&per_page=20`

### 2. Operacao de Rollback
```
POST /api/v1/deploys/{id}/rollback  -> Rollback para deploy anterior
```

- Localiza o deploy anterior bem-sucedido do mesmo servico e ambiente
- Cria um novo registro de deploy com status `rolledback`
- Marca o deploy atual como `rolledback`
- Retorna erro se nao houver deploy anterior disponivel

### 3. Autenticacao e Autorizacao
- JWT com claims `sub`, `role`, `exp`
- Roles: `viewer` (somente leitura), `deployer` (criar/rollback), `admin` (tudo)
- Endpoint de login simplificado ou token gerado via CLI

### 4. Modelo de Dados
```go
type Deploy struct {
    ID          string    `json:"id"`
    Service     string    `json:"service"`
    Version     string    `json:"version"`
    Environment string    `json:"environment"`
    Status      string    `json:"status"`
    CommitSHA   string    `json:"commit_sha"`
    DeployedBy  string    `json:"deployed_by"`
    StartedAt   time.Time `json:"started_at"`
    FinishedAt  *time.Time `json:"finished_at,omitempty"`
    RollbackOf  *string   `json:"rollback_of,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

### 5. Persistencia
- SQLite para desenvolvimento local, Postgres para producao
- Migrations gerenciadas via `golang-migrate` ou `goose`
- Repository pattern com interface para trocar implementacao

### 6. Middleware Stack
- **Logging** — method, path, status, duration (Zap structured)
- **Recovery** — panic -> 500 com stack trace no log
- **Request ID** — UUID propagado via header `X-Request-ID`
- **Auth** — validacao JWT em rotas protegidas
- **CORS** — configuravel por ambiente

---

## Requisitos Bonus

- **Webhook pos-deploy** — dispara POST para URL configuravel com payload do deploy (retry com backoff exponencial)
- **Metricas Prometheus** — `deploys_total` (counter por ambiente/status), `deploy_duration_seconds` (histogram), `active_deploys` (gauge)
- **Rate limiting** — por IP e por token, configuravel via Viper
- **Audit log** — tabela separada registrando quem fez o que, quando, com diff de campos alterados
- **Healthcheck rico** — `/health` retorna status do banco, uptime, versao e ultimo deploy

---

## Arquitetura Sugerida

```
deploy-api/
├── main.go
├── cmd/
│   ├── root.go
│   ├── serve.go
│   └── migrate.go
├── internal/
│   ├── domain/
│   │   ├── deploy.go          # Entity + value objects
│   │   ├── errors.go          # Sentinel errors do dominio
│   │   └── deploy_status.go   # Enum de status com validacao
│   ├── ports/
│   │   ├── repository.go      # DeployRepository interface
│   │   ├── notifier.go        # WebhookNotifier interface
│   │   └── service.go         # DeployService interface
│   ├── services/
│   │   └── deploy_service.go  # Logica de negocio
│   ├── adapters/
│   │   ├── postgres/
│   │   │   └── deploy_repo.go # Implementacao Postgres
│   │   ├── sqlite/
│   │   │   └── deploy_repo.go # Implementacao SQLite
│   │   └── webhook/
│   │       └── notifier.go    # HTTP webhook client
│   ├── handlers/
│   │   ├── deploy_handler.go  # HTTP handlers
│   │   ├── auth_handler.go    # Login/token
│   │   ├── middleware.go      # Middleware stack
│   │   └── dto/
│   │       ├── request.go     # DTOs de entrada
│   │       └── response.go    # DTOs de saida
│   └── config/
│       └── config.go          # Viper config
├── migrations/
│   ├── 001_create_deploys.up.sql
│   └── 001_create_deploys.down.sql
├── Makefile
├── Dockerfile
├── compose.yml
├── .golangci.yml
└── go.mod
```

**Decisoes-chave de design:**
- **Domain puro** — entidades sem dependencia de framework ou banco
- **DTOs separados** — request/response nunca expoe entidade diretamente
- **Repository pattern** — permite trocar SQLite por Postgres sem alterar service
- **Service layer** — toda logica de negocio (inclusive rollback) vive aqui, handlers so fazem parse/serialize

---

## Stack Tecnica

| Componente | Biblioteca / Ferramenta |
|---|---|
| Router HTTP | `github.com/go-chi/chi/v5` |
| Logging | `go.uber.org/zap` |
| Config | `github.com/spf13/viper` |
| JWT | `github.com/golang-jwt/jwt/v5` |
| Banco | `github.com/mattn/go-sqlite3` ou `github.com/jackc/pgx/v5` |
| Migrations | `github.com/golang-migrate/migrate/v4` |
| UUID | `github.com/google/uuid` |
| Metricas | `github.com/prometheus/client_golang` |
| Lint | `golangci-lint` v1.55+ |

---

## Criterios de Avaliacao

| # | Criterio | Peso | Nota 8+ | Nota 5- |
|---|----------|------|---------|---------|
| 1 | **Arquitetura** | 15% | Camadas claras, domain puro, dependency injection | Handlers com SQL direto |
| 2 | **API Design** | 15% | RESTful, status codes corretos, paginacao, filtros | Rotas inconsistentes, sem paginacao |
| 3 | **Error Handling** | 10% | Sentinel errors, wrapping, mapeamento HTTP consistente | Erros genericos ou engolidos |
| 4 | **Testes** | 15% | 80%+ coverage, table-driven, mock repo, httptest | Sem testes ou so unitarios triviais |
| 5 | **Persistencia** | 10% | Migrations, repository interface, transacoes corretas | Queries inline, sem migrations |
| 6 | **Autenticacao** | 10% | JWT validado, roles respeitados, token refresh | Auth basica ou sem protecao |
| 7 | **Codigo Idiomatico** | 10% | Naming Go, error as value, `go vet` limpo | Estilo nao-idiomatico |
| 8 | **Rollback** | 5% | Atomico, validado, cria registro, trata edge cases | Rollback simplista ou quebrado |
| 9 | **Docker & Build** | 5% | Multi-stage, compose com banco, Makefile completo | Dockerfile basico |
| 10 | **Documentacao** | 5% | README com exemplos curl, godoc, swagger/openapi | Sem README |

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

1. **Comece pelo domain** — defina `Deploy`, seus status possiveis e erros antes de tocar em HTTP
2. **Rollback e criacao** — um rollback e essencialmente um novo deploy apontando para o anterior; trate como operacao de negocio, nao como PATCH
3. **Teste o service isolado** — use mock repository para validar regras de rollback e filtros sem banco real
4. **JWT minimo** — nao precisa de OAuth2 completo; um endpoint que gera token com claims fixos ja serve
5. **Migrations primeiro** — crie o schema antes de implementar o repository
6. **Use transacoes** — rollback envolve atualizar um registro e criar outro; faca atomicamente

---

## Referencias

- [Go Database/SQL Tutorial](https://go.dev/doc/database/sql)
- [Chi Router](https://github.com/go-chi/chi)
- [golang-jwt](https://github.com/golang-jwt/jwt)
- [golang-migrate](https://github.com/golang-migrate/migrate)
- [pgx — PostgreSQL Driver](https://github.com/jackc/pgx)
- [RESTful API Design Best Practices](https://restfulapi.net/)

---

*"Deploy sem rastreabilidade e como dirigir sem retrovisor."*
