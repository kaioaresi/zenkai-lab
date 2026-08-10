# Módulo 7 — Production best practices (15 min)

| Tema | Prática recomendada | Erro/trade-off |
|---|---|---|
| Nomes/labels | Prefixo, unidade e sufixo: `http_server_request_duration_seconds`; labels estáveis/limitadas. | UUID, user/trace ID e URL bruta multiplicam séries. |
| Tipos | Counter só cresce; gauge é instantâneo; histogram agrega percentis no servidor; summary calcula no cliente. | Não use `rate()` em gauge; prefira histogram para SLO entre réplicas. |
| Buckets | Posicione em torno do SLO: 50ms, 100ms, 250ms, 500ms, 1s, 2.5s. | Muitos buckets custam séries; poucos escondem a fronteira. |
| Rules | Recording rule para expressão cara; alert rule com `for`, owner, severidade, runbook. | Pager por causa/pod gera fadiga; alerte no sintoma. |
| Relabeling | Descarte/normalize antes da ingestão. | Remoção é irreversível; documente motivo. |
| Retenção/remote write | Defina por pergunta, compliance e custo; remote write leva métricas ao longo prazo. | Retenção infinita local e fila ilimitada derrubam o coletor. |
| Sampling | Preserve erros e traces lentos; tail sampling decide após ver o resultado. | Head sampling perde erros raros; 100% em alto volume é caro. |
| SemConv/IDs | `service.name`, atributos HTTP/DB padrão e W3C context. | Atributos caseiros tornam consulta cross-service difícil. |
| Segurança | TLS/mTLS, RBAC, auth, redaction PII e secrets fora de logs. | Grafana público ou header Authorization em log é vazamento. |
| Escala/custo | Batch, compressão, quotas, retenção por tenant, object storage. | Open source remove licença, não CPU, disco e operação. |

```mermaid
flowchart LR
  W[Workloads] --> SDK[OTel SDK]
  W --> D[Alloy DaemonSet logs/node]
  SDK --> GW[Alloy/Collector Gateway: auth sampling enrich]
  D --> L[Loki + object storage]
  GW --> T[Tempo + object storage]
  P[Prometheus shards / Operator] --> M[Metrics TSDB + remote write]
  M --> G[Grafana RBAC dashboards alerts]
  L --> G
  T --> G
```

Plataformas maduras separam coleta, gateway e storage para quotas, sampling, autenticação e isolamento por tenant. Maturidade é contrato de telemetria, ownership, SLO e custo por time; não apenas instalar ferramentas.

## Cheat sheet e avaliação

| Termo | Lembrete |
|---|---|
| Cardinalidade | Combinações únicas de labels; multiplicador principal de custo. |
| SLI/SLO | Indicador medido/objetivo; alertas protegem error budget. |
| OTLP | Protocolo OpenTelemetry. |
| Span/trace | Unidade de trabalho/árvore causal inteira. |
| Exemplar | Amostra de métrica ligada a trace. |
| Remote write | Push Prometheus para storage remoto. |

Checklist: target está UP? Alloy alcança Loki/Tempo e lê volume? log tem trace ID? query usa labels estáveis e janela correta? hipótese explica todos os sinais?

**Avaliação:** desenhe pull versus push; adicione `payment.method`; investigue `scenario=slow` usando os três sinais; escreva alerta 5xx com owner/runbook; defenda ServiceMonitor ou PodMonitor para app atrás de Service.
