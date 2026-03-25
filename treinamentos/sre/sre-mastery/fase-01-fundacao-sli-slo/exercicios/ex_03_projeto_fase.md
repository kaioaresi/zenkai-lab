# Projeto de Fase 01 — SLO Completo para API REST

**Dificuldade:** Desafio
**Tempo estimado:** 2 horas

---

## Objetivo

Implementar um sistema de SLO completo e funcional para a API do ambiente de labs. Ao final, você terá um setup de produção real com SLIs medidos, SLOs definidos, error budget calculado e alertas disparando.

---

## Requisitos

### 1. Definição de SLOs (documento)

Crie um arquivo `slo-definition.md` com:

- **2 SLOs** para o `sample-app`:
  - SLO de disponibilidade (availability)
  - SLO de latência (latency)
- Para cada SLO:
  - SLI em linguagem natural ("proporção de requests HTTP 2xx")
  - SLI como PromQL (query testada e funcionando)
  - Target + janela (ex: 99.5% em 28 dias)
  - Error budget em minutos por período
  - Error budget policy (3 estágios)

### 2. Alertas Funcionais (YAML)

Crie `prometheus/rules/sre_slos.yml` com:

- **4 alertas** no total:
  - `AvailabilityFastBurn` (burn rate > 14.4x, janelas 1h + 5m, severity: page)
  - `AvailabilitySlowBurn` (burn rate > 6x, janelas 6h + 30m, severity: ticket)
  - `LatencyFastBurn` (burn rate > 14.4x para SLI de latência, severity: page)
  - `LatencySlowBurn` (burn rate > 6x para SLI de latência, severity: ticket)
- Todos os alertas com:
  - `annotations.summary` descritiva
  - `annotations.description` com `$value` e contexto do impacto
  - `labels.slo` identificando o SLO afetado

### 3. Dashboard Grafana (panels)

Crie um dashboard com **5 panels** mínimos:

| Panel | Query | Tipo |
|-------|-------|------|
| SLI de Disponibilidade (atual) | SLI instantâneo 5m | Stat (verde > 99.5%, vermelho < 99.5%) |
| SLI de Latência p99 | histogram_quantile 0.99 | Stat |
| Error Budget Restante (%) | budget consumption query | Gauge (0-100%) |
| Burn Rate (1h) | fast burn rate query | Time series |
| Requests por status (rate) | rate por status code | Time series |

### 4. Verificação End-to-End

Documente em `verificacao.md`:
1. Como você testou que os alertas disparam (comandos usados para gerar erros)
2. Screenshot ou log mostrando o alert em estado `firing`
3. Cálculo manual do error budget restante no momento do teste

---

## Entregáveis

```
projeto-fase-01/
├── slo-definition.md
├── prometheus/
│   └── rules/
│       └── sre_slos.yml
├── grafana-dashboard.json   (export do dashboard)
└── verificacao.md
```

---

## Critérios de Aceitação

| Critério | Obrigatório |
|----------|-------------|
| Todos os 4 alertas carregam sem erro em `Status > Rules` | Sim |
| SLI de disponibilidade retorna valor entre 0.990 e 1.000 sem falhas | Sim |
| `AvailabilityFastBurn` dispara durante injeção de erros | Sim |
| Dashboard tem os 5 panels com dados reais | Sim |
| `slo-definition.md` tem error budget em minutos calculado corretamente | Sim |
| Nenhuma query usa métrica sem o label `job` | Sim |
| Error budget policy tem 3 estágios com ações concretas | Sim |

---

## Rubrica de Avaliação

| Componente | Peso | Critério de excelência |
|-----------|------|----------------------|
| SLO Definition | 25% | SLIs medem usuário, targets justificados, policy acionável |
| YAML de alertas | 35% | Multi-window correto, labels completos, thresholds adequados |
| Dashboard | 25% | Panels com thresholds visuais, dados reais visíveis |
| Verificação | 15% | Alert em `firing` documentado, cálculo manual correto |

---

## Dicas

- Não avance para a Fase 02 sem completar este projeto. O dashboard e os alertas da Fase 01 são a base de tudo que vem depois.
- Se o alert não dispara: verifique primeiro se a query tem dados (`http_requests_total` retorna algo?), depois se o threshold está correto (burn rate de 1.0 é normal — você precisa gerar erros para ver > 14.4).
- Referência de error budget para latência: use o mesmo padrão do SRE Workbook Ch.5, substituindo a query de disponibilidade pela de latência.
