# Exercício 01 — Runbook: HighErrorBudgetBurnRate

## Objetivo

Escrever um runbook completo e operacional para o alerta `HighErrorBudgetBurnRate`. Um runbook é um documento que um engineer de plantão pode seguir às 3 da manhã, com sono, para diagnosticar e mitigar um problema — sem precisar consultar ninguém ou lembrar de cabeça como funciona o sistema.

**Entregável**: arquivo Markdown com runbook completo, com queries PromQL testadas e pelo menos 3 cenários de mitigação.

---

## Contexto do Alerta

### Quando este alerta dispara

O alerta `HighErrorBudgetBurnRate` dispara quando o serviço está consumindo o error budget em uma taxa que, se mantida, vai esgotar o budget antes do fim do mês.

A regra de alerting usa a abordagem de **multi-window, multi-burn-rate** descrita no Google SRE Workbook, capítulo 5.

```yaml
# prometheus/rules/slo-alerts.yaml
groups:
  - name: slo.error_budget_burn_rate
    rules:
      # Burn rate alto por 1h — crítico (page imediato)
      - alert: HighErrorBudgetBurnRate
        expr: |
          (
            job:slo_error_budget_burn_rate:ratio_rate1h{job="payment-api"} > (14.4 * 0.001)
          ) and (
            job:slo_error_budget_burn_rate:ratio_rate5m{job="payment-api"} > (14.4 * 0.001)
          )
        for: 2m
        labels:
          severity: critical
          team: sre
          slo: availability
        annotations:
          summary: "High error budget burn rate for {{ $labels.job }}"
          description: >
            {{ $labels.job }} está consumindo error budget a {{ $value | humanizePercentage }}
            por hora (14.4x o normal). Se mantido, o budget mensal será esgotado em
            {{ with query "time() + (1 - (job:slo_error_budget_remaining:ratio{job=\"payment-api\"})) / (job:slo_error_budget_burn_rate:ratio_rate1h{job=\"payment-api\"})" }}{{ . | first | value | humanizeDuration }}{{ end }}.
          runbook_url: "https://wiki.internal/runbooks/high-error-budget-burn-rate"

      # Burn rate médio por 6h — warning (ticket)
      - alert: MediumErrorBudgetBurnRate
        expr: |
          (
            job:slo_error_budget_burn_rate:ratio_rate6h{job="payment-api"} > (6 * 0.001)
          ) and (
            job:slo_error_budget_burn_rate:ratio_rate30m{job="payment-api"} > (6 * 0.001)
          )
        for: 15m
        labels:
          severity: warning
          team: sre
          slo: availability
        annotations:
          summary: "Medium error budget burn rate for {{ $labels.job }}"
          runbook_url: "https://wiki.internal/runbooks/high-error-budget-burn-rate"
```

**O que significa burn rate 14.4x:**
- SLO de 99.9% = 0.1% de budget = 43.2 minutos por mês
- Burn rate 1x = consumir o budget uniformemente ao longo do mês
- Burn rate 14.4x = consumir em 1/14.4 do tempo = budget esgotado em ~2 dias
- Burn rate 14.4x por 1 hora = 2.1% do budget mensal consumido nessa hora

---

## Runbook

### 1. Trigger — O alerta disparou. Confirme antes de agir.

```bash
# Confirmar que o alerta é real e não um falso positivo
# Query 1: verificar error rate atual (últimos 5 minutos)
# No Prometheus UI (http://prometheus.internal:9090) ou via curl:

curl -s 'http://prometheus.internal:9090/api/v1/query' \
  --data-urlencode 'query=
    sum(rate(http_requests_total{job="payment-api", status=~"5.."}[5m]))
    /
    sum(rate(http_requests_total{job="payment-api"}[5m]))
  ' | python3 -m json.tool

# Resultado esperado se alerta real: valor próximo ou maior que 0.001 (0.1%)
# Se o resultado for < 0.0001 (<0.01%): possível falso positivo, checar janela de tempo
```

```promql
# Query 2: verificar burn rate atual nas duas janelas
job:slo_error_budget_burn_rate:ratio_rate1h{job="payment-api"}
job:slo_error_budget_burn_rate:ratio_rate5m{job="payment-api"}

# Se ambas > 0.0144 (14.4 × 0.001), alerta legítimo
```

```promql
# Query 3: quanto de error budget resta no mês?
job:slo_error_budget_remaining:ratio{job="payment-api"}

# Resultado: 0.0 = esgotado, 1.0 = 100% restante
# Ex: 0.42 = 42% restante = ~18 minutos de budget no mês
```

---

### 2. Contexto — O que este alerta significa

**Error budget** é o contrato entre o time de produto e o time de SRE. Um SLO de 99.9% significa que o serviço pode ficar fora do ar (ou com erro) por no máximo 43.2 minutos por mês. O error budget é essa margem de tolerância.

Quando o `HighErrorBudgetBurnRate` dispara:
- O serviço está falhando em uma taxa acelerada
- Em 1-2 dias, o SLO mensal será violado se não for corrigido
- Dependendo do budget restante, pode ser crítico agir **agora** ou pode haver tempo para investigação cuidadosa

**Impacto potencial:**
- Se budget for esgotado: violação do SLO → freeze de features (dependendo da error budget policy)
- Usuários estão experienciando erros agora
- Serviços downstream que dependem do `payment-api` podem estar sendo afetados em cascata

---

### 3. Triage — Diagnosticar o problema

Execute estas queries em ordem. Cada uma estreita o escopo da investigação.

#### Step 1: Identificar qual endpoint está falhando

```promql
# Top 5 endpoints com maior error rate (últimos 10 minutos)
topk(5,
  sum by (handler, method) (
    rate(http_requests_total{job="payment-api", status=~"5.."}[10m])
  )
  /
  sum by (handler, method) (
    rate(http_requests_total{job="payment-api"}[10m])
  )
)
```

#### Step 2: Identificar o tipo de erro

```promql
# Distribuição por status code (últimos 10 minutos)
sum by (status) (
  rate(http_requests_total{job="payment-api", status=~"5.."}[10m])
)
```

```bash
# Verificar logs de erro para mensagem específica
# Se usando kubectl:
kubectl logs -n production -l app=payment-api --since=10m \
  | grep -E '"level":"error"|"level":"fatal"' \
  | jq -r '.msg' | sort | uniq -c | sort -rn | head -20

# Se usando Loki (via logcli):
logcli query '{app="payment-api", level="error"}' --since=10m \
  | jq -r '.message' | sort | uniq -c | sort -rn | head -20
```

#### Step 3: Correlacionar com deploy recente

```bash
# Verificar se houve deploy recente
kubectl rollout history deployment/payment-api -n production | tail -5

# Verificar quando o pod atual foi iniciado
kubectl get pods -n production -l app=payment-api \
  -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.status.startTime}{"\n"}{end}'
```

#### Step 4: Verificar dependências

```promql
# Error rate do banco de dados
sum(rate(db_query_errors_total{service="payment-api"}[5m]))
/
sum(rate(db_queries_total{service="payment-api"}[5m]))

# Latência do banco (p99)
histogram_quantile(0.99,
  sum by (le) (
    rate(db_query_duration_seconds_bucket{service="payment-api"}[5m])
  )
)

# Verificar connection pool
db_connections_active{service="payment-api"}
db_connections_max{service="payment-api"}
```

```promql
# Verificar chamadas para serviços externos
sum by (target_service) (
  rate(http_client_requests_total{source_service="payment-api", status=~"5.."}[5m])
)
```

#### Step 5: Verificar se é problema de saturation/capacidade

```promql
# CPU usage (últimos 5 min)
sum(rate(container_cpu_usage_seconds_total{
  namespace="production",
  pod=~"payment-api-.*"
}[5m])) by (pod)

# Memory usage vs limit
sum(container_memory_working_set_bytes{
  namespace="production",
  pod=~"payment-api-.*"
}) by (pod)
/
sum(kube_pod_container_resource_limits{
  namespace="production",
  pod=~"payment-api-.*",
  resource="memory"
}) by (pod)

# Verificar se há pods em OOMKilled
kubectl get events -n production \
  --field-selector reason=OOMKilling \
  --sort-by='.lastTimestamp' | tail -10
```

---

### 4. Mitigation Options

Com base na triage, escolha o cenário que corresponde ao que você encontrou.

#### Cenário A: Erro causado por deploy recente (< 2 horas)

**Sintomas**: erro iniciou junto com deploy, logs mostram erro em código novo, sem degradação de dependências.

```bash
# Verificar que é realmente o deploy novo o causador
kubectl rollout history deployment/payment-api -n production
# Confirmar: quando o erro começou vs quando o deploy ocorreu

# Executar rollback imediato
kubectl rollout undo deployment/payment-api -n production

# Monitorar rollback
kubectl rollout status deployment/payment-api -n production --timeout=5m

# Aguardar 2 minutos e verificar error rate
watch -n 10 'curl -s "http://prometheus.internal:9090/api/v1/query" \
  --data-urlencode "query=sum(rate(http_requests_total{job=\"payment-api\",status=~\"5..\"}[2m]))/sum(rate(http_requests_total{job=\"payment-api\"}[2m]))" \
  | python3 -c "import sys,json; d=json.load(sys.stdin); print(d[\"data\"][\"result\"][0][\"value\"][1])"'
```

**Critério de sucesso**: error rate < 0.001 (0.1%) por 5 minutos contínuos após rollback.

#### Cenário B: Saturação de banco de dados (connection pool ou query lenta)

**Sintomas**: logs mostram erros de DB, `db_connections_active` próximo ou igual ao máximo, latência de queries subindo.

```bash
# Opção 1: Aumentar connection pool (se pool está esgotado)
# Editar ConfigMap do pool (ajuste para o seu serviço)
kubectl patch configmap payment-api-config -n production \
  --type merge \
  -p '{"data":{"DB_MAX_CONNECTIONS":"200"}}'

# Reiniciar pods para pegar nova configuração
kubectl rollout restart deployment/payment-api -n production
kubectl rollout status deployment/payment-api -n production --timeout=5m

# Opção 2: Identificar e matar queries longas no PostgreSQL
# Conectar ao banco (ajuste connection string)
psql $DATABASE_URL -c "
  SELECT pid, now() - pg_stat_activity.query_start AS duration, query, state
  FROM pg_stat_activity
  WHERE (now() - pg_stat_activity.query_start) > interval '30 seconds'
  ORDER BY duration DESC;
"

# Matar queries travadas (substitua {pid} pelo PID identificado)
psql $DATABASE_URL -c "SELECT pg_terminate_backend({pid});"

# Opção 3: Escalar horizontalmente (se o problema for throughput, não queries individuais)
kubectl scale deployment/payment-api -n production --replicas=6
# (baseline: verifique o valor atual antes de escalar)
```

**Critério de sucesso**: `db_connections_active` abaixo de 70% do máximo por 5 minutos.

#### Cenário C: Dependência externa degradada (circuit breaker / fallback)

**Sintomas**: erros no payment-api correlacionados com latência/erros em serviço externo (ex: provedor de antifraude, gateway de pagamento).

```bash
# Verificar se a dependência externa está degradada
curl -s https://status.external-provider.com/api/v2/status.json \
  | python3 -c "import sys,json; d=json.load(sys.stdin); print(d['status']['description'])"

# Habilitar modo degradado (se o serviço suporta — ajuste o nome do flag)
curl -s -X POST https://featureflags.internal/api/v1/flags/payment-fraud-check/disable \
  -H "Authorization: Bearer $FEATUREFLAG_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"reason": "External provider degraded - INC-2026-XXX"}'

# OU: Se há circuit breaker configurado, forçar estado aberto
kubectl exec -n production deployment/payment-api -- \
  curl -s -X POST http://localhost:8081/actuator/circuitbreakers/fraud-check/open

# Verificar se o fallback está funcionando
kubectl logs -n production -l app=payment-api --since=2m \
  | grep -i "fallback\|circuit.open\|degraded.mode"
```

**Critério de sucesso**: error rate cai para < 0.001 e logs confirmam operação em modo degradado.

---

### 5. Escalation Path

Use este critério para decidir quando e para quem escalar.

| Situação | Ação | Quem Acionar |
|----------|------|--------------|
| Budget > 50% restante e causa identificada | Investigar e corrigir sem escalar | Ops Lead on-call |
| Budget < 50% restante OU causa não identificada em 15 min | Escalar imediatamente | Escalation on-call (Tech Lead/Staff Engineer) |
| Budget < 20% restante OU impacto financeiro estimado > R$ 50k | Escalar para management | Engineering Manager |
| Suspeita de incidente de segurança (dados vazados, acessos não autorizados) | Escalar imediatamente, não mitigar sozinho | Security team + Engineering Manager |
| Dependência externa confirmada degradada | Acionar time responsável pela integração | Team owner da integração |

**Como escalar:**
```bash
# Via PagerDuty CLI (se configurado)
pd incident create \
  --title "HighErrorBudgetBurnRate - payment-api" \
  --service-id PXXXXXX \
  --urgency high \
  --body "Error budget < 50%. Investigação em andamento. Timeline: [link]"

# Via Slack (canal #incidents)
# @oncall-escalation HighErrorBudgetBurnRate disparou em payment-api.
# Budget restante: X%. Causa: [identificada/não identificada].
# Timeline: [link]. Preciso de [o que você precisa].
```

---

### 6. Rollback Procedure

Se qualquer ação de mitigação piorar a situação:

```bash
# Verificar estado atual antes de reverter qualquer coisa
kubectl get pods -n production -l app=payment-api
kubectl rollout history deployment/payment-api -n production

# Reverter para versão anterior do deployment
kubectl rollout undo deployment/payment-api -n production

# Se o rollback não estiver disponível (mais de 10 revisões), fazer rollback para revisão específica
kubectl rollout undo deployment/payment-api -n production --to-revision=3

# Monitorar retorno ao estado anterior
kubectl rollout status deployment/payment-api -n production

# Reverter feature flag (se habilitou modo degradado)
curl -s -X POST https://featureflags.internal/api/v1/flags/payment-fraud-check/enable \
  -H "Authorization: Bearer $FEATUREFLAG_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"reason": "Rollback from INC-2026-XXX"}'

# Reverter aumento de replicas (se escalou)
kubectl scale deployment/payment-api -n production --replicas=3
# (substitua 3 pelo valor original)
```

---

### 7. Verification Steps — Como saber que resolveu

Execute estas verificações antes de declarar o incidente resolvido:

```bash
# Verificação 1: Error rate abaixo do threshold por 5 minutos contínuos
echo "Aguardando 5 minutos para confirmar estabilidade..."
for i in $(seq 1 5); do
  sleep 60
  rate=$(curl -s "http://prometheus.internal:9090/api/v1/query" \
    --data-urlencode "query=sum(rate(http_requests_total{job=\"payment-api\",status=~\"5..\"}[1m]))/sum(rate(http_requests_total{job=\"payment-api\"}[1m]))" \
    | python3 -c "import sys,json; d=json.load(sys.stdin); print(float(d['data']['result'][0]['value'][1]))" 2>/dev/null)
  echo "Minuto $i: error_rate=$rate (threshold=0.001)"
done
```

```promql
# Verificação 2: Burn rate voltou ao normal (< 1x)
job:slo_error_budget_burn_rate:ratio_rate5m{job="payment-api"}
# Esperado: < 0.001

# Verificação 3: Latência p99 dentro do SLO
histogram_quantile(0.99,
  sum by (le) (
    rate(http_request_duration_seconds_bucket{job="payment-api"}[5m])
  )
)
# Esperado: < 0.3 (300ms — ajuste para o SLO do seu serviço)

# Verificação 4: Error budget alerta não está mais ativo
# Prometheus UI → Alerts → filtrar por alertname=HighErrorBudgetBurnRate → deve estar "inactive"
```

```bash
# Verificação 5: Saúde geral dos pods
kubectl get pods -n production -l app=payment-api
# Todos devem estar em Running, 0 restarts recentes

# Verificação 6: Serviços downstream recuperados
# Verificar error rate dos serviços que dependem do payment-api
curl -s "http://prometheus.internal:9090/api/v1/query" \
  --data-urlencode "query=sum(rate(http_requests_total{job=~\"checkout-service|order-service\",status=~\"5..\"}[5m]))/sum(rate(http_requests_total{job=~\"checkout-service|order-service\"}[5m]))" \
  | python3 -m json.tool
```

---

### 8. Links de Referência

- [Dashboard SLO payment-api](http://grafana.internal/d/payment-slo)
- [Dashboard payment-api geral](http://grafana.internal/d/payment-api)
- [Logs payment-api (Loki)](http://grafana.internal/explore?datasource=loki&query={app="payment-api"})
- [Runbook auth-service (dependência)](https://wiki.internal/runbooks/auth-service-503)
- [Error Budget Policy do time](https://wiki.internal/sre/error-budget-policy)
- [Documentação do SLO payment-api](https://wiki.internal/slo/payment-api)
- [Google SRE Workbook — Chapter 5: Alerting on SLOs](https://sre.google/workbook/alerting-on-slos/)
- [PagerDuty escalation guide](https://wiki.internal/oncall/escalation-guide)

---

## Critérios de Aceitação do Exercício

Para considerar este exercício completo:

- [ ] Runbook tem seção de "confirmar o alerta" com pelo menos 1 query PromQL específica
- [ ] Seção de triage tem pelo menos 4 queries PromQL diferentes cobrindo: error rate, dependências, capacidade, e deploy recente
- [ ] Seção de mitigation tem pelo menos 3 cenários diferentes com comandos específicos
- [ ] Escalation path define claramente quando e para qual role escalar
- [ ] Verification steps incluem queries mensuráveis (não "verificar se está ok")
- [ ] Rollback procedure é específico e executável por engineer sem contexto adicional
- [ ] Você consegue executar todo o runbook sem consultar documentação adicional
