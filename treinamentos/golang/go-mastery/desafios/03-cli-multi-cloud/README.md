# Desafio 03 — CLI Multi-Cloud

> **Dificuldade:** ★★★☆☆ | **Tipo:** CLI | **Fases aplicadas:** 04, 08, 09, 11

> **"Uma interface, multiplas nuvens."**

---

## Contexto

Sua empresa opera workloads em AWS e GCP simultaneamente. Engenheiros precisam alternar entre `aws cli` e `gcloud` constantemente para verificar o estado das VMs, consultar custos e checar a saude dos servicos. Isso gera fricao, erros e perda de tempo. Voce foi designado para construir uma **CLI unificada** que abstraia a diferenca entre providers, oferecendo comandos consistentes independentemente da nuvem. A ferramenta deve ser extensivel para suportar novos providers no futuro (Azure, OCI) sem alterar o core.

---

## Requisitos Funcionais

### 1. CLI com Cobra
```bash
# Comandos obrigatorios
multicloud vms list --provider aws          # Listar VMs na AWS
multicloud vms list --provider gcp          # Listar VMs no GCP
multicloud vms list --provider all          # Listar em todos os providers
multicloud cost summary --provider aws      # Resumo de custos AWS
multicloud cost summary --provider gcp      # Resumo de custos GCP
multicloud health check --provider aws      # Healthcheck dos servicos
multicloud health check --provider gcp      # Healthcheck dos servicos
multicloud config set-profile staging       # Trocar perfil ativo
multicloud config show                      # Mostrar config atual
multicloud version                          # Versao com commit e data
```

### 2. Port Unica (Interface)
```go
type CloudProvider interface {
    ListVMs(ctx context.Context, opts VMListOptions) ([]VM, error)
    GetCostSummary(ctx context.Context, period CostPeriod) (*CostSummary, error)
    HealthCheck(ctx context.Context) (*HealthReport, error)
    Name() string
}
```

### 3. Adapters por Provider
- **AWS adapter** — usa SDK ou fakes para simular EC2, Cost Explorer, CloudWatch
- **GCP adapter** — usa SDK ou fakes para simular Compute Engine, Billing, Monitoring
- Cada adapter implementa `CloudProvider`
- Para fins de treinamento, adapters podem usar **fakes** que retornam dados simulados

### 4. Output Multi-Formato
- `--format json` — JSON indentado
- `--format yaml` — YAML
- `--format table` — tabela alinhada com headers (default)
- Formatter como interface separada da logica de negocio

### 5. Configuracao com Profiles
```yaml
# ~/.multicloud/config.yaml
active_profile: staging
profiles:
  staging:
    aws:
      region: us-east-1
      account_id: "123456789"
    gcp:
      project: my-project-staging
      region: us-central1
  production:
    aws:
      region: us-east-1
      account_id: "987654321"
    gcp:
      project: my-project-prod
      region: us-east1
```

### 6. Testes
- **Fakes** para cada provider (dados deterministicos)
- **Table-driven tests** para formatters
- **Integration tests** para fluxo CLI completo (capture stdout)
- **80%+ coverage** geral

---

## Requisitos Bonus

- **Shell completion** — bash, zsh e fish via Cobra built-in
- **Cache local com TTL** — evitar chamadas repetidas; `--no-cache` para forcar refresh
- **Plugin system** — carregar novos providers via plugin Go ou binarios externos
- **Modo interativo** — TUI com `bubbletea` para navegar VMs e selecionar acoes
- **Comparacao cross-cloud** — `multicloud vms compare` mostra tabela lado a lado AWS vs GCP
- **Export** — `--output-file report.json` para salvar resultado em arquivo

---

## Arquitetura Sugerida

```
multicloud-cli/
├── main.go
├── cmd/
│   ├── root.go
│   ├── vms.go             # Subcomando vms
│   ├── cost.go            # Subcomando cost
│   ├── health.go          # Subcomando health
│   ├── config_cmd.go      # Subcomando config
│   └── version.go
├── internal/
│   ├── domain/
│   │   ├── vm.go          # VM model
│   │   ├── cost.go        # CostSummary model
│   │   ├── health.go      # HealthReport model
│   │   └── errors.go      # Sentinel errors
│   ├── ports/
│   │   ├── provider.go    # CloudProvider interface
│   │   └── formatter.go   # OutputFormatter interface
│   ├── adapters/
│   │   ├── aws/
│   │   │   └── provider.go  # AWS CloudProvider
│   │   ├── gcp/
│   │   │   └── provider.go  # GCP CloudProvider
│   │   └── fake/
│   │       └── provider.go  # Fake para testes
│   ├── formatter/
│   │   ├── json.go
│   │   ├── yaml.go
│   │   └── table.go
│   ├── config/
│   │   └── config.go      # Viper + profiles
│   └── service/
│       └── cloud_service.go # Orquestra providers
├── Makefile
├── Dockerfile
├── .golangci.yml
└── go.mod
```

**Decisoes-chave de design:**
- **Interface `CloudProvider`** — o core nunca importa AWS ou GCP diretamente
- **Formatter desacoplado** — adicionar YAML ou CSV nao altera logica de negocio
- **Profiles** — cada profile e um conjunto de configs por provider, similar a `aws configure --profile`
- **Service layer** — orquestra chamadas a multiplos providers em paralelo quando `--provider all`

---

## Stack Tecnica

| Componente | Biblioteca / Ferramenta |
|---|---|
| CLI | `github.com/spf13/cobra` v1.8+ |
| Config | `github.com/spf13/viper` v1.18+ |
| YAML | `gopkg.in/yaml.v3` |
| Tabela | `github.com/olekukonko/tablewriter` |
| TUI (bonus) | `github.com/charmbracelet/bubbletea` |
| Logging | `go.uber.org/zap` |
| Lint | `golangci-lint` v1.55+ |

---

## Criterios de Avaliacao

| # | Criterio | Peso | Nota 8+ | Nota 5- |
|---|----------|------|---------|---------|
| 1 | **Abstracao Multi-Cloud** | 20% | Interface clara, adapters isolados, facil adicionar provider | Logica AWS/GCP misturada no core |
| 2 | **CLI UX** | 15% | Subcomandos intuitivos, help detalhado, flags consistentes | CLI confusa, sem help, flags inconsistentes |
| 3 | **Testes** | 15% | 80%+ coverage, fakes, table-driven, CLI integration tests | Sem testes ou cobertura minima |
| 4 | **Formatters** | 10% | Interface, 3 formatos, output correto e alinhado | Output unico ou mal formatado |
| 5 | **Configuracao** | 10% | Profiles funcionais, Viper, env vars, defaults sensiveis | Config hardcoded |
| 6 | **Arquitetura** | 10% | Hexagonal, camadas claras, zero import circular | Tudo em um pacote |
| 7 | **Error Handling** | 5% | Erros tipados, wrapping, mensagens uteis ao usuario | Erros genericos ou panic |
| 8 | **Concorrencia** | 5% | Chamadas paralelas com `--provider all`, context propagado | Chamadas sequenciais |
| 9 | **Codigo Idiomatico** | 5% | Naming Go, receivers, error as value | Estilo nao-Go |
| 10 | **Extensibilidade** | 5% | Novo provider = novo adapter + registro, zero alteracao no core | Novo provider exige alterar multiplos arquivos |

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

1. **Comece pela interface** — defina `CloudProvider` e os models antes de tocar em qualquer SDK
2. **Fakes primeiro** — implemente o adapter fake e use-o para desenvolver a CLI inteira; depois substitua por SDKs reais se quiser
3. **`--provider all` e concorrencia** — use `errgroup` para chamar todos os providers em paralelo e coletar resultados
4. **Formatter e strategy pattern** — selecione o formatter com base na flag `--format` via factory
5. **Profiles sao apenas config** — nao crie logica complexa; profiles sao mapas de configuracao que Viper carrega por nome
6. **Teste o CLI end-to-end** — capture stdout e valide o output para cada formato

---

## Referencias

- [Cobra User Guide](https://github.com/spf13/cobra/blob/main/site/content/user_guide.md)
- [Viper](https://github.com/spf13/viper)
- [tablewriter](https://github.com/olekukonko/tablewriter)
- [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup)
- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- [AWS SDK for Go v2](https://github.com/aws/aws-sdk-go-v2)
- [Google Cloud Go Client](https://github.com/googleapis/google-cloud-go)

---

*"A melhor abstracao e aquela que o usuario nem percebe que existe."*
