# Exercício 01 — Dashboard de Produção

**Dificuldade:** Médio
**Tempo estimado:** 60 minutos

---

## Contexto

Você precisa criar um dashboard de produção para o `sample-app` que qualquer engenheiro de plantão possa abrir durante um incidente e entender o estado do sistema em menos de 30 segundos.

---

## Requisitos

### Layout do Dashboard

Organize em 3 linhas (rows):

**Row 1 — Overview (saúde instantânea)**

| Panel | Tipo | Query |
|-------|------|-------|
| Availability SLI (últimos 5m) | Stat com threshold | Disponibilidade instantânea |
| Error Rate (últimos 5m) | Stat com threshold | Taxa de erro |
| Latência p99 (últimos 5m) | Stat com threshold | histogram_quantile 0.99 |
| Requests/s | Stat | rate total |

**Row 2 — Tendências (últimas 3 horas)**

| Panel | Tipo | Conteúdo |
|-------|------|---------|
| Latência por percentil | Time series | p50, p95, p99 no mesmo gráfico |
| Requests por status code | Time series | Stacked, breakdown por status |
| Error Budget Consumido | Gauge | 0-100%, vermelho > 80% |

**Row 3 — Saturation**

| Panel | Tipo | Query |
|-------|------|-------|
| CPU Usage | Time series | por core ou total |
| Memory Usage | Time series | usado vs disponível |
| Goroutines | Time series | go_goroutines (se disponível) |

### Requisitos Técnicos

1. **Variável de template:** crie uma variável `$job` que permite trocar entre jobs sem editar o dashboard
   - Todas as queries devem usar `{job="$job"}` em vez de `{job="sample-app"}`

2. **Anotações:** configure anotações automáticas para alertas disparados
   - Grafana → Dashboard Settings → Annotations → Add annotation
   - Data source: Prometheus
   - Query: `ALERTS{job="$job"}`

3. **Thresholds visuais** obrigatórios:
   - Latência p99: verde < 200ms, amarelo < 500ms, vermelho > 500ms
   - Error Rate: verde < 0.1%, amarelo < 1%, vermelho > 1%
   - Availability: verde > 99.9%, amarelo > 99.5%, vermelho < 99.5%

4. **Time range padrão:** últimas 3 horas com auto-refresh a cada 30s

---

## Entregável

1. Export do dashboard em JSON (`Dashboard Settings > JSON Model > Copy`)
2. Salve em `grafana-dashboard-four-signals.json`
3. Capture screenshot do dashboard com dados reais visíveis

---

## Critérios de Avaliação

| Critério | Obrigatório |
|----------|-------------|
| 3 rows com os panels listados | Sim |
| Variável `$job` funcional | Sim |
| Thresholds corretos nos Stat panels | Sim |
| Anotações de alertas configuradas | Sim |
| Dashboard faz sentido em < 30s para um desconhecido | Sim |
