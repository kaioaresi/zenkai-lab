# Desafio 08 — Incident Bot (ChatOps)

> **Dificuldade:** ★★★★☆ | **Tipo:** Bot / Automacao | **Fases aplicadas:** 05, 07, 08, 11

> **"Automatize a resposta, nao o panico."**

---

## Contexto

Quando um incidente acontece, seus engenheiros alternam entre terminal, dashboards, Slack e runbooks em PDFs — um processo lento e propenso a erros sob pressao. O time de SRE quer um **bot de incidentes** que centralize operacoes de resposta diretamente no canal de comunicacao (Slack ou Discord). O bot deve receber alertas via webhook (Alertmanager, PagerDuty, etc.), notificar o canal, e permitir que engenheiros executem acoes de resposta (`/status`, `/rollback`, `/runbook`) sem sair do chat. Toda acao deve ser auditada e autorizada.

---

## Requisitos Funcionais

### 1. Webhook Receiver
```
POST /webhooks/alertmanager   -> Recebe alertas do Alertmanager
POST /webhooks/pagerduty      -> Recebe eventos do PagerDuty
POST /webhooks/generic        -> Recebe payload generico
```

- Validacao de assinatura/token por fonte (header `X-Webhook-Secret` ou HMAC)
- Parse do payload para modelo interno `Alert`
- Deduplicacao de alertas por fingerprint
- Roteamento para canal correto baseado em labels/severity

### 2. Modelo de Alerta
```go
type Alert struct {
    ID          string            `json:"id"`
    Source      string            `json:"source"`      // alertmanager, pagerduty, generic
    Severity    Severity          `json:"severity"`     // critical, warning, info
    Title       string            `json:"title"`
    Description string            `json:"description"`
    Labels      map[string]string `json:"labels"`
    Status      AlertStatus       `json:"status"`       // firing, acknowledged, resolved
    FiredAt     time.Time         `json:"fired_at"`
    ResolvedAt  *time.Time        `json:"resolved_at"`
}
```

### 3. Bot Commands
```
/incident status                    -> Incidentes ativos
/incident ack <alert-id>            -> Reconhecer alerta
/incident resolve <alert-id>        -> Resolver alerta
/incident rollback <service> <env>  -> Executar rollback
/incident runbook <name>            -> Executar runbook
/incident history [--last 24h]      -> Historico de incidentes
/incident who <alert-id>            -> Quem esta respondendo
```

### 4. Command Router
- Parse de comandos com argumentos e flags
- Validacao de permissoes por comando (ex: rollback requer role `oncall`)
- Resposta sincrona para comandos rapidos, assincrona para operacoes longas
- Help automatico com descricao de cada comando

### 5. Actions (Executores)
```go
type Action interface {
    Name() string
    Execute(ctx context.Context, params ActionParams) (*ActionResult, error)
    Validate(params ActionParams) error
}
```

Actions obrigatorias:
- **StatusAction** — consulta store e retorna incidentes ativos
- **AckAction** — marca alerta como acknowledged, registra quem
- **ResolveAction** — marca alerta como resolved
- **RollbackAction** — chama API de deploys para rollback (pode ser fake)
- **RunbookAction** — executa sequencia de steps definida em YAML

### 6. Runbooks
```yaml
# runbooks/restart-service.yaml
name: restart-service
description: "Restart de servico via kubectl"
params:
  - name: service
    required: true
  - name: namespace
    default: "production"
steps:
  - name: check-pods
    command: "kubectl get pods -n {{.namespace}} -l app={{.service}}"
  - name: restart
    command: "kubectl rollout restart deployment/{{.service}} -n {{.namespace}}"
  - name: verify
    command: "kubectl rollout status deployment/{{.service}} -n {{.namespace}}"
    timeout: "120s"
```

### 7. Integracao com Chat
- Interface `ChatClient` para abstrair Slack/Discord
- Para fins de treinamento, implementar adapter **fake** que loga mensagens em stdout
- Adapter real para Slack (via `slack-go`) como bonus

### 8. Testes
- **Webhook handlers** — testar parse e validacao de cada fonte
- **Command router** — testar parse de comandos, permissoes, respostas
- **Actions** — testar cada action isoladamente com mocks
- **Runbook executor** — testar execucao de steps com mocks
- **80%+ coverage**

---

## Requisitos Bonus

- **Multiplas fontes de webhook** — suportar 3+ sources com adapters dedicados
- **Auditoria** — tabela/log de todas as acoes executadas (quem, quando, o que, resultado)
- **Respostas assincronas** — para operacoes longas, responder "executando..." e atualizar com resultado depois
- **Fila de acoes** — usar channel ou fila para processar acoes em ordem, com retry
- **Slack real** — adapter funcional para Slack com `github.com/slack-go/slack`
- **Metricas** — `incidents_total`, `action_executions_total`, `action_duration_seconds`
- **Escalation** — se alerta nao for acknowledged em X minutos, escalar para outro canal/pessoa

---

## Arquitetura Sugerida

```
incident-bot/
├── main.go
├── cmd/
│   ├── root.go
│   └── serve.go
├── internal/
│   ├── domain/
│   │   ├── alert.go           # Alert model + status enum
│   │   ├── incident.go        # Incident lifecycle
│   │   ├── action.go          # Action interface + result
│   │   └── errors.go
│   ├── webhook/
│   │   ├── handler.go         # HTTP handler generico
│   │   ├── alertmanager.go    # Parser Alertmanager
│   │   ├── pagerduty.go       # Parser PagerDuty
│   │   ├── signature.go       # Validacao de assinatura
│   │   └── handler_test.go
│   ├── bot/
│   │   ├── router.go          # Command router
│   │   ├── parser.go          # Parse de comandos
│   │   ├── permissions.go     # Autorizacao por role
│   │   └── router_test.go
│   ├── actions/
│   │   ├── status.go          # StatusAction
│   │   ├── ack.go             # AckAction
│   │   ├── resolve.go         # ResolveAction
│   │   ├── rollback.go        # RollbackAction
│   │   ├── runbook.go         # RunbookAction + executor
│   │   └── actions_test.go
│   ├── chat/
│   │   ├── client.go          # ChatClient interface
│   │   ├── fake.go            # Fake client (stdout)
│   │   └── slack.go           # Slack adapter (bonus)
│   ├── store/
│   │   ├── store.go           # Interface Store
│   │   └── memory.go          # In-memory
│   └── config/
│       └── config.go
├── runbooks/
│   ├── restart-service.yaml
│   └── check-health.yaml
├── Makefile
├── Dockerfile
├── compose.yml
├── .golangci.yml
└── go.mod
```

**Decisoes-chave de design:**
- **Webhook -> Alert -> Action pipeline** — dados fluem em uma direcao: webhook parser -> domain alert -> store -> bot command -> action -> chat response
- **ChatClient como interface** — o core nunca importa Slack ou Discord; o adapter e injetado
- **Actions desacopladas** — cada action e um struct que implementa `Action`; adicionar nova action = novo arquivo
- **Runbooks sao dados** — definidos em YAML, nao em codigo; o executor interpreta os steps
- **Permissoes declarativas** — cada comando declara qual role precisa; o router valida antes de executar

---

## Stack Tecnica

| Componente | Biblioteca / Ferramenta |
|---|---|
| Router HTTP | `github.com/go-chi/chi/v5` |
| CLI | `github.com/spf13/cobra` v1.8+ |
| Config | `github.com/spf13/viper` v1.18+ |
| Logging | `go.uber.org/zap` |
| YAML | `gopkg.in/yaml.v3` |
| Template | `text/template` stdlib |
| Slack (bonus) | `github.com/slack-go/slack` |
| UUID | `github.com/google/uuid` |
| Lint | `golangci-lint` v1.55+ |

---

## Criterios de Avaliacao

| # | Criterio | Peso | Nota 8+ | Nota 5- |
|---|----------|------|---------|---------|
| 1 | **Fluxo Webhook->Acao** | 20% | Pipeline claro, validacao, roteamento, deduplicacao | Webhook direto para acao sem validacao |
| 2 | **Command Router** | 15% | Parse robusto, help, permissoes, respostas claras | Parsing fragil, sem permissoes |
| 3 | **Actions** | 15% | Interface clara, cada action testavel, runbook funcional | Actions hardcoded, sem interface |
| 4 | **Testes** | 15% | Webhook, router, actions testados, 80%+ coverage | Sem testes |
| 5 | **Seguranca** | 10% | Assinatura validada, permissoes, audit trail | Sem validacao de webhook |
| 6 | **Arquitetura** | 10% | Camadas claras, interfaces, desacoplamento chat | Tudo misturado |
| 7 | **Error Handling** | 5% | Erros tipados, respostas uteis ao usuario | Erros genericos |
| 8 | **Runbooks** | 5% | YAML parseado, template rendering, steps executados | Sem runbooks |
| 9 | **Codigo Idiomatico** | 3% | Naming Go, patterns seguidos | Estilo nao-Go |
| 10 | **Documentacao** | 2% | README com setup, comandos, exemplos | Sem README |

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

1. **Comece pelo webhook** — receba um POST, parse, e imprima no log; depois adicione roteamento
2. **Command router e strategy pattern** — registre commands num map; o router faz lookup e despacha
3. **Fake chat primeiro** — implemente o fake client que imprime em stdout; so depois pense em Slack real
4. **Runbooks sao templates** — use `text/template` para substituir parametros antes de executar
5. **Permissoes simples** — um map de command -> roles necessarias resolve; nao precisa de RBAC complexo
6. **Teste o fluxo completo** — envie webhook via httptest, verifique que o alert foi criado e o chat foi notificado

---

## Referencias

- [Slack API](https://api.slack.com/)
- [slack-go](https://github.com/slack-go/slack)
- [Alertmanager Webhook](https://prometheus.io/docs/alerting/latest/configuration/#webhook_config)
- [PagerDuty Webhooks](https://developer.pagerduty.com/docs/webhooks/)
- [HMAC Signature Verification](https://pkg.go.dev/crypto/hmac)
- [text/template](https://pkg.go.dev/text/template)

---

*"O melhor incident response e aquele que comeca antes de voce abrir o laptop."*
