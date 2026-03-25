# Projeto Final — Design Completo de SRE para um Serviço

**Dificuldade:** Desafio
**Tempo estimado:** 3-4 horas

---

## Contexto

Você é o primeiro SRE contratado em uma startup de fintech. O serviço principal é um `payment-api` com:

- 50.000 transações/dia (pico: 5.000/hora)
- 4 microserviços: `payment-api`, `fraud-detector`, `ledger-service`, `notification-service`
- 3 dependências externas: banco de dados PostgreSQL, Kafka, e gateway de pagamento externo
- Time de engenharia: 6 devs, 1 SRE (você)
- SLA contratual com clientes: 99.9% de disponibilidade do endpoint `/process-payment`

---

## Entregáveis

### 1. SLO Definition Document (`slo-definitions.md`)

Defina **no mínimo 3 SLOs** para o serviço:

```markdown
## SLO 1: Disponibilidade do Endpoint de Pagamento
- SLI: proporção de requests POST /process-payment com resposta 2xx
- Target: 99.9% em rolling window de 28 dias
- Error budget: 0.1% = 43.2 minutos/mês
- Justificativa: alinhado ao SLA contratual. Margem pequena mas viável.

## Error Budget Policy
[defina os 3 estágios com ações concretas]
```

Requisitos mínimos:
- SLO de disponibilidade para o endpoint crítico (`/process-payment`)
- SLO de latência (p99) para o mesmo endpoint
- SLO de disponibilidade para endpoint secundário (ex: `/payment-status`)
- Error budget policy com 3 estágios

### 2. Alerting Strategy (`alerting-strategy.md`)

**4 alertas obrigatórios** com YAML completo:

1. `PaymentAPIFastBurn` — burn rate > 14.4x, severity: page
2. `PaymentAPISlowBurn` — burn rate > 6x, severity: ticket
3. `FraudDetectorDegraded` — latência do fraud-detector > 2x normal, severity: ticket
4. `ExternalGatewayErrors` — error rate em chamadas ao gateway externo > 5%, severity: page

Para cada alert:
- Multi-window onde aplicável
- `annotations.description` com impacto em número (não "alguns usuários")
- `annotations.runbook` URL

### 3. On-Call Design (`oncall-design.md`)

Com um time de 1 SRE + 6 devs, responda:

1. **Estrutura do on-call:** quem está no pager? Só o SRE? Devs em rotação?
2. **Escalation path para SEV1:** o que acontece se o SRE não responde em 5 minutos?
3. **Meta de alertas acionáveis:** qual % de alertas de on-call deve exigir ação real?
4. **Processo de revisão mensal de alertas:** como você decide se um alert está gerando ruído?

### 4. Postmortem Template (`postmortem-template.md`)

Template customizado para o `payment-api` com:
- Seção de impacto financeiro (transações afetadas × ticket médio)
- Seção de impacto regulatório (obrigação de reportar para banco central se > 30min de indisponibilidade — fictício, mas realista)
- Seção de action items com campos: `owner_role`, `deadline`, `ticket_url`, `prevents_recurrence: bool`

### 5. Toil Inventory (`toil-inventory.md`)

Liste **5 processos manuais** que você antecipa no primeiro mês como SRE deste serviço.

Para cada um:
- Descrição do processo
- Frequência estimada
- Tempo por ocorrência
- Custo anual em horas
- Prioridade de automação (Alta/Média/Baixa) com justificativa

### 6. Chaos Engineering Backlog (`chaos-backlog.md`)

3 experimentos planejados, cada um com:

```markdown
## Experimento: [nome]
**Hipótese:** [steady state + evento + comportamento esperado]
**Blast radius:** [o que pode ser afetado]
**Duração:** [quanto tempo injetar o caos]
**Critério de sucesso:** [como saber se o sistema se comportou como esperado]
**Rollback:** [como reverter em < 2 minutos]
**Dependência:** [pré-requisitos para executar — ex: circuit breaker implementado]
```

Sugestões (escolha 3 diferentes):
- Gateway externo com latência de 5s
- PostgreSQL read replica down (só escrita funcionando)
- Kafka com partição lenta (throughput reduzido)
- Fraud detector completamente down (degradação graceful esperada)
- Network partition entre payment-api e ledger-service

### 7. Capacity Plan (`capacity-plan.md`)

Dados atuais: 50k transações/dia, pico de 5k/hora.

Projeção para 2x o tráfego atual (100k transações/dia):

1. **Bottleneck analysis:** qual componente vai saturar primeiro? (baseado nos resultados do lab de load test)
2. **Scaling strategy:** horizontal scaling, vertical scaling, ou ambos? Para qual serviço?
3. **SLO impact:** os SLOs atuais são mantidos com 2x tráfego? Se não, o que muda?
4. **Runway:** com crescimento de 20% ao mês, em quantas semanas você precisa escalar?

---

## Estrutura de Entregáveis

```
projeto-final/
├── slo-definitions.md
├── alerting-strategy.md
│   └── rules/
│       └── payment_api_alerts.yml
├── oncall-design.md
├── postmortem-template.md
├── toil-inventory.md
├── chaos-backlog.md
└── capacity-plan.md
```

---

## Rubrica de Avaliação

| Componente | Peso | Critério de excelência |
|-----------|------|----------------------|
| SLO Definitions | 20% | SLIs medem usuário, error budget policy com ações concretas nos 3 estágios |
| Alerting Strategy | 25% | YAML válido, zero alertas em causa pura, multi-window nos burn rate alerts |
| On-Call Design | 15% | Realista para time de 7 pessoas, escalation path completo, meta quantificada |
| Postmortem Template | 15% | Inclui impacto financeiro, seção regulatória, action items com todos os campos |
| Toil Inventory | 10% | 5 processos com custo anual calculado e prioridade justificada |
| Chaos Backlog | 10% | 3 experimentos com hipótese, blast radius, rollback definidos |
| Capacity Plan | 5% | Bottleneck identificado, runway calculado com math explícito |

---

## Critério de Aprovação

- Mínimo 80% na rubrica
- YAML de alertas carrega sem erros no Prometheus
- Zero action items individuais no template de postmortem
- Pelo menos 1 SLO alinhado ao SLA contratual (99.9%)

---

*Este projeto é o critério de conclusão do treinamento completo de SRE. Se você chegou aqui e completou tudo, você tem as ferramentas conceituais e práticas para atuar como SRE em qualquer time de produto.*
