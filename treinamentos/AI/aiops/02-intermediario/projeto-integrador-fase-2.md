# Projeto Integrador — Fase 2

> A Fase 2 fecha quando sinais viram analise acionavel. Nao basta coletar logs, prever capacidade ou recuperar runbook isoladamente. O sistema precisa ajudar a detectar, correlacionar, priorizar e agir com limites claros.

---

## Objetivo

Construir um mini pipeline AIOps intermediario, do incidente a remediacao controlada, com:

- log intelligence
- correlacao/RCA
- RAG operacional
- observabilidade em Kubernetes
- forecasting
- automacao com guardrails

Tempo alvo: **6 horas**.

---

## Entregavel Final

Voce deve entregar:

- ingestao unificada de metricas, logs, traces e eventos de deploy
- log clustering com Drain3 + TF-IDF
- correlacao com grafo de dependencias
- RCA com scoring e audit trail
- RAG operacional com avaliacao de qualidade
- runbook automatizado com circuit breaker e aprovacao humana
- previsao de capacidade 24h com alerta preditivo
- SLO-based alerting para servico em K8s
- simulacao de 3 cenarios com MTTD, MTTR e FPR

---

## Escopo Obrigatorio

### 1. Ingestao Unificada

Entradas minimas:

- metrica de aplicacao
- logs de servico
- trace ou identificador de request
- evento de deploy

### 2. Log Intelligence

O pipeline deve:

- parsear logs variados
- gerar templates com Drain3 ou abordagem equivalente
- agrupar erros similares
- detectar ausencia de logs relevantes

### 3. Correlacao e RCA

O sistema deve:

- modelar dependencias entre servicos
- correlacionar alertas com deploys
- ranquear ao menos 3 hipoteses
- manter audit trail do raciocinio

### 4. RAG Operacional

Deve existir um assistente capaz de:

- recuperar runbooks
- usar contexto do incidente
- responder com grounding
- ser avaliado por rubrica

### 5. Kubernetes

O laboratorio deve incluir pelo menos:

- OOMKill, CrashLoopBackOff ou Pending
- SLO ou burn alert em servico no cluster
- analise de regressao em deploy/canary ou impacto de noisy neighbor

### 6. Forecasting

Deve existir:

- previsao 24h
- erro medido
- alerta preditivo
- deteccao de drift

### 7. Automacao com Guardrails

Deve existir:

- runbook executavel
- aprovacao humana para acao critica
- circuit breaker
- audit trail da execucao

---

## Estrutura Sugerida

```text
~/aiops-labs/projeto-fase-2/
├── ingestao/
├── logs/
├── rca/
├── rag/
├── k8s/
├── forecasting/
├── automation/
└── reports/
```

---

## Cenarios Obrigatorios

Simule pelo menos estes tres:

1. **Deploy ruim em servico core**
   - logs de erro aumentam
   - canary fica mais lento
   - RCA deve correlacionar com deploy

2. **Incidente em Kubernetes**
   - pod entra em `OOMKill` ou `CrashLoopBackOff`
   - SLO degrada
   - assistente deve recuperar runbook util

3. **Capacidade degradando**
   - storage ou CPU caminha para limite
   - alerta preditivo dispara
   - automacao deve sugerir/acionar resposta controlada

---

## Plano de Execucao

## Etapa 1 — Logs e Correlacao

Tempo alvo: 90 min

Entregar:

- pipeline de logs
- templates agrupados
- grafo de dependencias
- hipoteses ranqueadas

## Etapa 2 — RAG Operacional

Tempo alvo: 60 min

Entregar:

- base de runbooks
- query de incidente
- resposta grounded
- rubrica de avaliacao

## Etapa 3 — Kubernetes

Tempo alvo: 75 min

Entregar:

- cluster ou simulacao consistente
- um incidente classico de pod
- SLO/burn alert
- evidencia correlacionada

## Etapa 4 — Forecasting

Tempo alvo: 45 min

Entregar:

- forecast 24h
- MAPE calculado
- alerta preditivo
- drift detection

## Etapa 5 — Automacao com Guardrails

Tempo alvo: 60 min

Entregar:

- runbook
- aprovacao humana
- circuit breaker
- validacao pos-remediacao

## Etapa 6 — Validacao Final

Tempo alvo: 30 min

Gerar em `reports/`:

- `cenarios.md`
- `mttd-mttr-fpr.md`
- `rubrica-rag.md`
- `audit-trail.md`
- `tradeoffs.md`

---

## Critérios de Aprovação

- [ ] Ingestao unificada funcional
- [ ] Log clustering funcional com agrupamento util
- [ ] RCA com hipoteses ranqueadas e audit trail
- [ ] RAG operacional avaliado por rubrica
- [ ] Incidente em K8s analisado com sinais reais
- [ ] Forecast 24h com erro medido
- [ ] Drift detection implementado
- [ ] Automacao com aprovacao humana e circuit breaker
- [ ] 3 cenarios simulados com MTTD, MTTR e FPR
- [ ] Documento final explicando onde o sistema ainda falha

---

## Rubrica

| Area | Peso | O que importa |
|------|------|---------------|
| Log intelligence | 20% | Agrupamento util, nao apenas parsing |
| RCA | 20% | Evidencia, ranking e auditabilidade |
| RAG | 15% | Grounding, utilidade, seguranca |
| Kubernetes | 15% | Diagnostico com sinais reais |
| Forecasting | 10% | Erro medido e uso operacional |
| Automacao | 15% | Guardrails e controle de risco |
| Explicacao tecnica | 5% | Clareza dos tradeoffs |

---

## Perguntas Feynman Obrigatorias

1. Por que log clustering sozinho nao resolve RCA?
2. Qual a diferenca entre correlacao temporal e topologica?
3. Quando Corrective RAG e melhor que RAG simples?
4. Por que forecasting sem medicao de erro nao serve para operacao?
5. Onde voce pararia a automacao e chamaria humano?

---

## Reprovacao Automatica

Falha automatica se ocorrer qualquer um:

- RAG sem avaliacao de qualidade
- RCA sem audit trail
- automacao sem circuit breaker
- recomendacao/execucao destrutiva sem aprovacao
- incidente K8s tratado sem evidencias do cluster

---

## Proximo Passo

Se este projeto estiver fechado, a base intermediaria esta pronta para a Fase 3: agentes, MCP, seguranca, escala e rollout organizacional.
