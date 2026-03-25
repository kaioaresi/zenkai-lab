# Lab 02 — SLI com PromQL

**Objetivo:** Implementar SLIs de disponibilidade e latência usando PromQL. Ao final, você terá queries funcionais que medem a experiência real do usuário.

**Tempo estimado:** 60 minutos

**Pré-requisito:** Lab 01 concluído (ambiente rodando).

---

## Teoria Mínima (leia antes de executar)

Um SLI bem definido tem três propriedades:
1. **Mede o usuário, não a infra** — latência da requisição, não CPU do servidor
2. **É uma proporção** — eventos bons / total de eventos (resultado entre 0 e 1)
3. **Tem granularidade suficiente** — use `rate()` com janela de 5m para sensibilidade adequada

---

## Parte 1 — SLI de Disponibilidade

**Definição:** Proporção de requisições HTTP com resposta de sucesso (2xx).

### Query base

```promql
# Numerador: requests bem-sucedidas (2xx)
sum(rate(http_requests_total{job="sample-app",status=~"2.."}[5m]))

# Denominador: total de requests
sum(rate(http_requests_total{job="sample-app"}[5m]))

# SLI completo
sum(rate(http_requests_total{job="sample-app",status=~"2.."}[5m]))
/
sum(rate(http_requests_total{job="sample-app"}[5m]))
```

**Execute no Prometheus UI** — o resultado deve ser um valor entre 0.0 e 1.0.

Um valor de `0.997` significa 99.7% de disponibilidade naquele intervalo de 5 minutos.

### Variação: excluir health checks do SLI

Health checks artificialmente inflam o SLI pois quase nunca falham. Exclua-os:

```promql
sum(rate(http_requests_total{job="sample-app",status=~"2..",path!="/health"}[5m]))
/
sum(rate(http_requests_total{job="sample-app",path!="/health"}[5m]))
```

---

## Parte 2 — SLI de Latência

**Definição:** Proporção de requisições respondidas em menos de 200ms.

```promql
# Requer métricas de histogram (http_request_duration_seconds_bucket)
sum(rate(http_request_duration_seconds_bucket{job="sample-app",le="0.2"}[5m]))
/
sum(rate(http_request_duration_seconds_count{job="sample-app"}[5m]))
```

**Nota:** `le="0.2"` significa "less than or equal to 0.2 seconds" (200ms). O bucket acumula todos os requests mais rápidos que esse threshold.

### Percentis de latência (para diagnóstico)

```promql
# p50 (mediana)
histogram_quantile(0.50, sum by(le) (rate(http_request_duration_seconds_bucket{job="sample-app"}[5m])))

# p95
histogram_quantile(0.95, sum by(le) (rate(http_request_duration_seconds_bucket{job="sample-app"}[5m])))

# p99
histogram_quantile(0.99, sum by(le) (rate(http_request_duration_seconds_bucket{job="sample-app"}[5m])))
```

**Diferença entre SLI de latência e percentil:**
- SLI de latência = proporção de requests abaixo do threshold (para SLO)
- Percentil = valor que X% dos requests ficam abaixo (para diagnóstico)

---

## Parte 3 — SLI de Error Rate

```promql
# Proporção de requisições com erro (5xx)
sum(rate(http_requests_total{job="sample-app",status=~"5.."}[5m]))
/
sum(rate(http_requests_total{job="sample-app"}[5m]))
```

**Atenção:** error rate é o inverso do SLI de disponibilidade. Um SLO de 99.5% disponibilidade equivale a um error rate máximo de 0.5%.

---

## Parte 4 — SLI com Janela Rolling de 28 Dias

Para avaliar o SLO real (não instantâneo), use `[28d]`:

```promql
# Disponibilidade nos últimos 28 dias
sum(rate(http_requests_total{job="sample-app",status=~"2.."}[28d]))
/
sum(rate(http_requests_total{job="sample-app"}[28d]))
```

**Limitação:** Prometheus tem limite de retenção configurado (7d no lab). Para 28d, você precisa de Thanos ou VictoriaMetrics. No lab, use `[7d]` para simular.

---

## Gerar Tráfego para Testar

O `sample-app` pode receber tráfego via curl:

```bash
# Gerar tráfego de sucesso
while true; do curl -s http://localhost:8080/; sleep 0.1; done &

# Gerar alguns erros (endpoint retorna 500 baseado no parâmetro)
# Depende do endpoint do sample-app — verifique: curl http://localhost:8080/metrics | grep http_requests
```

---

## Critério de Sucesso

- [ ] SLI de disponibilidade retorna valor entre 0.990 e 1.000
- [ ] SLI de latência retorna valor entre 0.0 e 1.0
- [ ] p99 de latência retorna valor em segundos (ex: `0.089`)
- [ ] Você consegue escrever a query de SLI de disponibilidade de memória em 2 minutos

**Teste rápido:** Feche o lab, espere 10 minutos, e escreva as 3 queries sem consultar este arquivo.
