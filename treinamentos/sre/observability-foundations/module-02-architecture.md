# Módulo 2 — Arquitetura (20 min)

```mermaid
flowchart TB
  Client --> App[checkout-api Go]
  App -->|/metrics pull| Prometheus
  App -->|OTLP traces push| Alloy
  App -->|JSON no volume| Alloy
  Alloy --> Tempo
  Alloy --> Loki
  Prometheus --> Grafana
  Loki --> Grafana
  Tempo --> Grafana
  Grafana -. trace_id .-> Loki
```

O fluxo importa: Prometheus busca `/metrics`; traces e logs são eventos/streams enviados ao pipeline. A simplificação “App → Alloy → Prometheus/Loki/Tempo” não descreve corretamente o scrape pull deste lab.

| Componente | Por que existe | Alternativa e trade-off |
|---|---|---|
| OTel SDK | Cria spans, propaga contexto e exporta OTLP; padroniza APIs/SDKs/semconv. | Auto-instrumentação reduz código, mas atributos de negócio exigem instrumentação manual. |
| Alloy | OTLP receiver, batch, file-tail e exporters. | OTel Collector é distribuição CNCF neutra com o mesmo papel geral. Alloy adiciona componentes Prometheus/Loki, River e integração Grafana; use Collector puro para neutralidade máxima. |
| Prometheus | TSDB + PromQL em modelo pull, com controle/health do target. | Pushgateway é para jobs curtos, não serviços; remote write é push a storage remoto. |
| Loki | Índice de labels de baixa cardinalidade, texto em chunks. | Índice de conteúdo seria mais caro; trace/request ID no corpo, nunca label. |
| Tempo | Guarda árvore, eventos e atributos de spans. | Prometheus não tem modelo causal de spans; métricas derivadas não substituem traces. |
| Grafana | Query, dashboards, alertas e links entre stores. | Não armazena a telemetria; dashboard sem owner/SLO é wallpaper. |

```mermaid
sequenceDiagram
  participant P as Prometheus
  participant A as App /metrics
  participant S as OTel SDK
  participant G as Alloy
  participant T as Tempo
  P->>A: GET /metrics (pull, 15s)
  S->>G: OTLP/gRPC spans (push)
  G->>T: OTLP/gRPC spans
```

**Kubernetes:** standalone Prometheus usa `scrape_configs`. Prometheus Operator é controller que reconcilia CRDs e configuração. `ServiceMonitor` seleciona Services/endpoints — normal para app atrás de Service. `PodMonitor` seleciona Pods diretamente — exporter sem Service, sidecar ou caso especial. Ambos exigem Operator; não existem no Prometheus standalone.
