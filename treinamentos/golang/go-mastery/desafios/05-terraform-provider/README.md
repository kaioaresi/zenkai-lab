# Desafio 05 — Terraform Provider Custom

> **Dificuldade:** ★★★★☆ | **Tipo:** Provider / Plugin | **Fases aplicadas:** 02, 06, 09, 11

> **"Infraestrutura como codigo so funciona quando tudo e codigo."**

---

## Contexto

Sua empresa possui uma API interna de gestao de times e projetos. Hoje a criacao de times, adicao de membros e provisionamento de projetos e feita via interface web ou scripts ad-hoc, sem versionamento ou revisao. A lideranca quer gestao declarativa desses recursos — criar um time, associar membros e vincular projetos deve passar por pull request, code review e `terraform apply`. Voce foi designado para construir um **Terraform Provider** que expoe essa API interna como resources e data sources gerenciaveis via HCL.

---

## Requisitos Funcionais

### 1. Provider Configuration
```hcl
provider "internal" {
  api_url   = "http://localhost:8080/api/v1"
  api_token = var.internal_api_token
}
```

### 2. Resources (CRUD completo)

**Resource: `internal_team`**
```hcl
resource "internal_team" "platform" {
  name        = "Platform Engineering"
  slug        = "platform-eng"
  description = "Time de plataforma interna"
  cost_center = "CC-1234"
}
```

**Resource: `internal_project`**
```hcl
resource "internal_project" "payment" {
  name        = "Payment Service"
  slug        = "payment-svc"
  team_id     = internal_team.platform.id
  environment = "production"
  repository  = "https://github.com/org/payment-svc"
  tags        = ["critical", "pci"]
}
```

Cada resource deve suportar:
- **Create** — POST para a API
- **Read** — GET para refresh do state
- **Update** — PUT/PATCH para alteracoes
- **Delete** — DELETE para remocao
- **Import** — `terraform import internal_team.platform team-uuid`

### 3. Data Sources

**Data Source: `internal_teams`**
```hcl
data "internal_teams" "all" {
  filter {
    name = "cost_center"
    value = "CC-1234"
  }
}
```

**Data Source: `internal_projects`**
```hcl
data "internal_projects" "by_team" {
  team_id = internal_team.platform.id
}
```

### 4. API Client Interno
- Client HTTP separado do resource logic
- Retry com backoff exponencial para erros transientes (429, 503)
- Timeout configuravel
- Logging de requests em modo debug

### 5. Testes de Aceitacao
- `resource.Test` com steps de create, update, import e destroy
- Verificacao de state apos cada step
- Check functions para validar atributos
- Testes rodam contra API fake ou real

### 6. Documentacao
- Gerada via `tfplugindocs`
- Exemplos de uso para cada resource e data source
- Descricao de cada atributo

---

## Requisitos Bonus

- **Nested blocks para membros** — `internal_team` aceita bloco `members` inline com role por membro
- **Plan modifiers** — `UseStateForUnknown` para campos computados, `RequiresReplace` para slug
- **Validators customizados** — slug deve ser lowercase-kebab, tags max 10 itens, environment enum
- **Modo debug** — suportar `TF_LOG=DEBUG` com logs detalhados do client HTTP
- **Datasource com paginacao** — `internal_projects` suporta API paginada transparentemente
- **Sensitive attributes** — `api_token` marcado como sensitive no schema

---

## Arquitetura Sugerida

```
terraform-provider-internal/
├── main.go
├── internal/
│   ├── provider/
│   │   ├── provider.go           # Provider definition + configure
│   │   └── provider_test.go
│   ├── resources/
│   │   ├── team_resource.go      # internal_team CRUD
│   │   ├── team_resource_test.go
│   │   ├── project_resource.go   # internal_project CRUD
│   │   └── project_resource_test.go
│   ├── datasources/
│   │   ├── teams_datasource.go   # internal_teams read
│   │   ├── teams_datasource_test.go
│   │   ├── projects_datasource.go
│   │   └── projects_datasource_test.go
│   ├── client/
│   │   ├── client.go             # HTTP client para API interna
│   │   ├── teams.go              # Metodos de team
│   │   ├── projects.go           # Metodos de project
│   │   └── errors.go             # Error types do client
│   └── models/
│       ├── team.go               # Models de state/plan
│       └── project.go
├── examples/
│   ├── provider/
│   │   └── main.tf
│   ├── resources/
│   │   ├── internal_team/
│   │   │   └── resource.tf
│   │   └── internal_project/
│   │       └── resource.tf
│   └── data-sources/
│       ├── internal_teams/
│       │   └── data-source.tf
│       └── internal_projects/
│           └── data-source.tf
├── templates/                    # tfplugindocs templates
│   └── index.md.tmpl
├── tools/
│   └── fakeapi/
│       └── main.go               # API fake para testes
├── GNUmakefile
├── Dockerfile
├── .golangci.yml
├── .goreleaser.yml
└── go.mod
```

**Decisoes-chave de design:**
- **Client isolado** — toda comunicacao HTTP vive em `client/`; resources nunca fazem HTTP direto
- **Models separados** — models de plan/state sao structs Go, mapeados de/para `tfsdk` types nos resources
- **Fake API** — um servidor HTTP simples em `tools/fakeapi/` para rodar acceptance tests sem dependencia externa
- **Plugin Framework** (nao SDKv2) — usar `terraform-plugin-framework` para aproveitar tipos nativos e plan modifiers

---

## Stack Tecnica

| Componente | Biblioteca / Ferramenta |
|---|---|
| Framework | `github.com/hashicorp/terraform-plugin-framework` v1.5+ |
| Testing | `github.com/hashicorp/terraform-plugin-testing` v1.6+ |
| Docs | `github.com/hashicorp/terraform-plugin-docs` |
| HTTP Client | `net/http` stdlib + retry wrapper |
| JSON | `encoding/json` stdlib |
| Logging | `github.com/hashicorp/terraform-plugin-log` |
| Release | `goreleaser` |
| Lint | `golangci-lint` v1.55+ |

---

## Criterios de Avaliacao

| # | Criterio | Peso | Nota 8+ | Nota 5- |
|---|----------|------|---------|---------|
| 1 | **Aderencia ao Framework** | 20% | Plugin Framework usado corretamente, schema tipado, lifecycle hooks | SDKv2 ou framework mal usado |
| 2 | **CRUD Completo** | 15% | Create, Read, Update, Delete funcionais para ambos resources | CRUD incompleto ou bugado |
| 3 | **Import** | 10% | Import funcional, state populado corretamente apos import | Sem import ou state inconsistente |
| 4 | **Testes de Aceitacao** | 15% | Steps de create/update/import/destroy, check functions, 80%+ | Sem testes ou so unitarios |
| 5 | **Client HTTP** | 10% | Separado, com retry, timeout, error handling robusto | Client inline nos resources |
| 6 | **Schema Design** | 10% | Tipos corretos, required/optional/computed claros, descriptions | Schema confuso ou incompleto |
| 7 | **Error Handling** | 5% | Diagnostics claros, erros da API traduzidos para o usuario | Erros genericos ou panic |
| 8 | **Documentacao** | 5% | tfplugindocs gerado, exemplos funcionais | Sem docs ou exemplos |
| 9 | **Codigo Idiomatico** | 5% | Naming Go, patterns do framework seguidos | Codigo nao-idiomatico |
| 10 | **Data Sources** | 5% | Filtros funcionais, leitura correta, schema adequado | Sem data sources |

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

1. **Comece pela fake API** — construa um servidor HTTP simples que responde CRUD para teams e projects; use-o durante todo o desenvolvimento
2. **Schema primeiro** — defina o schema HCL antes de implementar CRUD; isso force voce a pensar na experiencia do usuario
3. **Um resource por vez** — implemente `internal_team` completo (com testes) antes de comecar `internal_project`
4. **Import e Read sao irmãos** — `ImportState` so precisa do ID; o framework chama `Read` automaticamente depois
5. **Diagnostics, nao errors** — no framework, voce adiciona diagnostics ao response, nao retorna `error`
6. **Teste com `TF_ACC=1`** — acceptance tests so rodam com essa variavel; configure no Makefile

---

## Referencias

- [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework)
- [Plugin Framework Tutorial](https://developer.hashicorp.com/terraform/tutorials/providers-plugin-framework)
- [terraform-plugin-testing](https://github.com/hashicorp/terraform-plugin-testing)
- [tfplugindocs](https://github.com/hashicorp/terraform-plugin-docs)
- [Terraform Provider Scaffolding Framework](https://github.com/hashicorp/terraform-provider-scaffolding-framework)

---

*"Se nao esta no Terraform, nao existe."*
