# Desafio 10 — Internal Developer Platform (IDP)

> **Dificuldade:** ★★★★★ | **Tipo:** Plataforma / API | **Fases aplicadas:** 05, 07, 07b, 09, 10, 11

> **"A plataforma existe para que o desenvolvedor foque no produto."**

---

## Contexto

Sua empresa cresceu de 5 para 30 times de produto em dois anos. Provisionar um novo servico envolve: criar repositorio, configurar CI/CD, solicitar namespace Kubernetes, criar banco de dados, configurar DNS, adicionar ao service mesh e registrar no catalogo interno. Hoje isso leva 3 dias e um ticket para cada time de infra. A lideranca quer um **Internal Developer Platform** — uma API self-service que permita a qualquer time provisionar servicos, acompanhar deploys, consultar metricas e executar operacoes rotineiras sem depender de tickets. Este e o desafio mais completo do treinamento, integrando todos os conceitos das fases anteriores.

---

## Requisitos Funcionais

### 1. API HTTP
```
# Autenticacao
POST /api/v1/auth/login               -> Obter JWT
POST /api/v1/auth/refresh             -> Refresh token

# Catalogo de Servicos
POST   /api/v1/services               -> Registrar servico
GET    /api/v1/services               -> Listar servicos (filtros, paginacao)
GET    /api/v1/services/{slug}        -> Detalhes do servico
PATCH  /api/v1/services/{slug}        -> Atualizar servico
DELETE /api/v1/services/{slug}        -> Desregistrar servico

# Deploys
POST   /api/v1/services/{slug}/deploys          -> Iniciar deploy
GET    /api/v1/services/{slug}/deploys           -> Listar deploys
GET    /api/v1/services/{slug}/deploys/{id}      -> Detalhes do deploy
POST   /api/v1/services/{slug}/deploys/{id}/rollback -> Rollback

# Provisionamento
POST   /api/v1/services/{slug}/provision         -> Provisionar infra
GET    /api/v1/services/{slug}/provision/status   -> Status do provisionamento

# Metricas (proxy)
GET    /api/v1/services/{slug}/metrics           -> Metricas do servico

# Operacoes
POST   /api/v1/services/{slug}/operations        -> Executar operacao
GET    /api/v1/operations/{id}                    -> Status da operacao
```

### 2. Catalogo de Servicos
```go
type Service struct {
    ID          string            `json:"id"`
    Slug        string            `json:"slug"`
    Name        string            `json:"name"`
    Description string            `json:"description"`
    TeamID      string            `json:"team_id"`
    Repository  string            `json:"repository"`
    Language    string            `json:"language"`
    Framework   string            `json:"framework"`
    Tier        ServiceTier       `json:"tier"`        // critical, standard, experimental
    Environment []string          `json:"environments"` // dev, staging, prod
    Tags        []string          `json:"tags"`
    Metadata    map[string]string `json:"metadata"`
    Status      ServiceStatus     `json:"status"`
    CreatedAt   time.Time         `json:"created_at"`
    UpdatedAt   time.Time         `json:"updated_at"`
}
```

### 3. Workflow de Provisionamento
Quando alguem chama `POST /provision`, o IDP executa um workflow:

1. Criar namespace Kubernetes
2. Criar banco de dados (fake/mock)
3. Configurar DNS entry (fake/mock)
4. Registrar no service mesh (fake/mock)
5. Criar pipeline CI/CD (fake/mock)

Cada step e uma **action** com interface:
```go
type ProvisionAction interface {
    Name() string
    Execute(ctx context.Context, service Service) (*ActionResult, error)
    Rollback(ctx context.Context, service Service) error
}
```

O workflow deve:
- Executar steps em ordem
- Em caso de falha, fazer rollback dos steps ja executados (saga pattern)
- Reportar status de cada step
- Ser idempotente

### 4. Autenticacao e Autorizacao
- JWT com roles: `developer`, `team-lead`, `platform-admin`
- `developer` — CRUD no proprio time, leitura em tudo
- `team-lead` — tudo do developer + provisionar + rollback
- `platform-admin` — acesso total

### 5. Persistencia
- Postgres (ou SQLite para dev)
- Migrations gerenciadas
- Repository pattern com interfaces

### 6. Integracoes (Adapters)
Pelo menos 2 adapters externos (podem ser fakes):
- **Kubernetes adapter** — criar namespace, deployment (fake ou real via client-go)
- **Notification adapter** — enviar notificacao via Slack/webhook (fake ou real)

Outros opcionais:
- **DNS adapter** — criar registro DNS
- **Database adapter** — provisionar schema/database
- **Metrics adapter** — consultar Prometheus

### 7. Observabilidade
- **Logging** — Zap structured, request-scoped
- **Metricas** — Prometheus endpoint com `requests_total`, `request_duration_seconds`, `active_provisions`
- **Request ID** — UUID propagado em todos os logs e responses
- **Health check** — `/health` com status de dependencias

### 8. Testes
- **Domain** — regras de negocio, validacoes, workflow logic
- **Handlers** — httptest com mock services
- **Repository** — com banco em memoria ou test containers
- **Workflow** — saga pattern, rollback, idempotencia
- **80%+ coverage**
- **`go test -race`** limpo

---

## Requisitos Bonus

- **Filas assincronas** — provisionamento via fila (channel-based ou Redis) com worker consumindo
- **Multi-tenant** — cada time so ve seus servicos; platform-admin ve tudo
- **Rate limiting** — por token e por IP, configuravel
- **Trilha de auditoria** — toda operacao registrada com quem, quando, o que, resultado
- **Runbooks automatizados** — executar runbooks YAML associados a um servico
- **Service dependencies** — mapear dependencias entre servicos, impedir delete se outros dependem
- **OpenAPI spec** — gerar spec automaticamente ou manter manualmente

---

## Arquitetura Sugerida

```
idp-api/
├── main.go
├── cmd/
│   ├── root.go
│   ├── serve.go
│   └── migrate.go
├── internal/
│   ├── domain/
│   │   ├── service.go         # Service entity
│   │   ├── deploy.go          # Deploy entity
│   │   ├── operation.go       # Operation entity
│   │   ├── user.go            # User + roles
│   │   ├── errors.go          # Sentinel errors
│   │   └── events.go          # Domain events
│   ├── ports/
│   │   ├── repository.go      # ServiceRepo, DeployRepo interfaces
│   │   ├── provisioner.go     # ProvisionAction interface
│   │   ├── notifier.go        # Notifier interface
│   │   └── kubernetes.go      # K8sClient interface
│   ├── services/
│   │   ├── catalog_service.go # CRUD de servicos
│   │   ├── deploy_service.go  # Logica de deploy/rollback
│   │   ├── provision_service.go # Workflow de provisionamento (saga)
│   │   └── auth_service.go    # JWT + autorizacao
│   ├── adapters/
│   │   ├── postgres/
│   │   │   ├── service_repo.go
│   │   │   ├── deploy_repo.go
│   │   │   └── migrations/
│   │   ├── kubernetes/
│   │   │   └── client.go      # K8s adapter (fake ou real)
│   │   ├── notification/
│   │   │   ├── slack.go       # Slack adapter
│   │   │   └── webhook.go     # Generic webhook
│   │   └── fake/
│   │       ├── k8s.go         # Fake K8s para testes
│   │       └── notifier.go    # Fake notifier
│   ├── handlers/
│   │   ├── service_handler.go
│   │   ├── deploy_handler.go
│   │   ├── provision_handler.go
│   │   ├── auth_handler.go
│   │   ├── middleware.go
│   │   └── dto/
│   │       ├── request.go
│   │       └── response.go
│   └── config/
│       └── config.go
├── migrations/
│   ├── 001_create_services.up.sql
│   ├── 001_create_services.down.sql
│   ├── 002_create_deploys.up.sql
│   └── 002_create_deploys.down.sql
├── Makefile
├── Dockerfile
├── compose.yml
├── .golangci.yml
├── .github/workflows/ci.yml
└── go.mod
```

**Decisoes-chave de design:**
- **Hexagonal completa** — domain puro, ports como interfaces, adapters intercambiaveis
- **Saga pattern** — provisionamento como sequencia de steps com rollback compensatorio
- **Handlers finos** — parse request, chama service, serializa response; zero logica de negocio
- **Multi-tenant via middleware** — middleware injeta `team_id` do token; repository filtra automaticamente
- **Adapters fake** — tudo que e externo tem fake; o projeto funciona sem Kubernetes ou Slack reais

---

## Stack Tecnica

| Componente | Biblioteca / Ferramenta |
|---|---|
| Router HTTP | `github.com/go-chi/chi/v5` |
| CLI | `github.com/spf13/cobra` v1.8+ |
| Config | `github.com/spf13/viper` v1.18+ |
| JWT | `github.com/golang-jwt/jwt/v5` |
| Logging | `go.uber.org/zap` |
| Banco | `github.com/jackc/pgx/v5` ou `github.com/mattn/go-sqlite3` |
| Migrations | `github.com/golang-migrate/migrate/v4` |
| Metricas | `github.com/prometheus/client_golang` |
| UUID | `github.com/google/uuid` |
| K8s (bonus) | `k8s.io/client-go` |
| Lint | `golangci-lint` v1.55+ |

---

## Criterios de Avaliacao

| # | Criterio | Peso | Nota 8+ | Nota 5- |
|---|----------|------|---------|---------|
| 1 | **Arquitetura** | 15% | Hexagonal completa, domain puro, ports/adapters | Camadas misturadas, handler com SQL |
| 2 | **Provisionamento (Saga)** | 15% | Workflow com rollback, idempotente, status por step | Provisionamento sem rollback ou status |
| 3 | **Testes** | 15% | 80%+ coverage, table-driven, mock adapters, workflow testado | Sem testes ou cobertura minima |
| 4 | **API Design** | 10% | RESTful, paginacao, filtros, status codes corretos | Rotas inconsistentes |
| 5 | **Autenticacao** | 10% | JWT, roles, middleware de autorizacao, multi-tenant | Sem auth ou roles |
| 6 | **Persistencia** | 10% | Repository pattern, migrations, transacoes | Queries inline |
| 7 | **Observabilidade** | 5% | Logs estruturados, metricas, request ID, healthcheck | Sem observabilidade |
| 8 | **Error Handling** | 5% | Erros tipados, wrapping, mapeamento HTTP consistente | Erros genericos |
| 9 | **Docker & CI** | 5% | Multi-stage, compose, Makefile, CI verde | Sem Docker |
| 10 | **Extensibilidade** | 10% | Novo adapter = novo arquivo, novo provision step = novo action | Alterar core para estender |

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

1. **Comece pelo catalogo** — CRUD de servicos e a base; provisionamento e deploy dependem dele
2. **Saga pattern nao e complicado** — uma lista de actions com metodo `Execute` e `Rollback`; itere na ordem, em caso de erro itere de volta
3. **Fakes sao obrigatorios** — nao tente integrar com K8s real inicialmente; fakes permitem desenvolver e testar tudo localmente
4. **Auth como middleware** — extraia claims do JWT num middleware e injete no context; handlers so consultam o context
5. **Paginacao desde o dia 1** — implemente paginacao no repository desde o primeiro endpoint; retrofitar e doloroso
6. **compose.yml completo** — API + Postgres + migrations devem subir com um unico `docker compose up`
7. **Este desafio e grande** — divida em sprints: (1) catalogo + auth, (2) deploys, (3) provisionamento, (4) observabilidade

---

## Referencias

- [Backstage.io](https://backstage.io/) — referencia de IDP open source
- [Platform Engineering](https://platformengineering.org/)
- [Saga Pattern](https://microservices.io/patterns/data/saga.html)
- [Chi Router](https://github.com/go-chi/chi)
- [golang-jwt](https://github.com/golang-jwt/jwt)
- [pgx](https://github.com/jackc/pgx)
- [golang-migrate](https://github.com/golang-migrate/migrate)
- [12-Factor App](https://12factor.net/)

---

*"A melhor plataforma e invisivel — o desenvolvedor so percebe que ela existe quando tenta viver sem ela."*
