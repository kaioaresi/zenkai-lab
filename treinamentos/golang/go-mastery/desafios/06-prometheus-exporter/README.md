# Desafio 06 — Prometheus Exporter

> **Dificuldade:** ★★★☆☆ | **Tipo:** Observabilidade / Metricas | **Fases aplicadas:** 05, 07, 10, 11

> **"Se voce nao consegue medir, voce nao consegue melhorar."**

---

## Contexto

Sua empresa possui uma API interna de gestao de deploys (similar ao Desafio 02) que nao expoe metricas nativas. O time de SRE precisa monitorar taxa de deploys, duracao, taxa de falha e distribuicao por ambiente via Grafana e configurar alertas no Alertmanager. A solucao atual e parsear logs manualmente — fragil e sem historico. Voce foi designado para construir um **Prometheus Exporter** que consulta a API periodicamente e traduz os dados em metricas padrao, consumiveis pelo ecossistema Prometheus.

---

## Requisitos Funcionais

### 1. Endpoint `/metrics`
- Expor metricas no formato OpenMetrics/Prometheus
- Servir em porta configuravel (default `:9090`)
- Endpoint `/health` para liveness probe

### 2. Metricas Obrigatorias

**Counter:**
```
# Total de deploys por ambiente e status
deploy_api_deploys_total{environment="prod",status="success"} 142
deploy_api_deploys_total{environment="prod",status="failed"} 3
deploy_api_deploys_total{environment="staging",status="success"} 287
```

**Gauge:**
```
# Deploys ativos (em andamento) por ambiente
deploy_api_active_deploys{environment="prod"} 1
deploy_api_active_deploys{environment="staging"} 0

# Tempo desde o ultimo deploy bem-sucedido (segundos)
deploy_api_last_success_seconds{environment="prod",service="payment-api"} 3600
```

**Histogram:**
```
# Duracao dos deploys em segundos
deploy_api_deploy_duration_seconds_bucket{environment="prod",le="60"} 45
deploy_api_deploy_duration_seconds_bucket{environment="prod",le="300"} 120
deploy_api_deploy_duration_seconds_bucket{environment="prod",le="+Inf"} 142
```

### 3. Custom Collector
- Implementar `prometheus.Collector` interface para metricas sob demanda
- O collector consulta a API externa a cada scrape (nao em loop interno)
- Timeout configuravel para chamadas a API
- Fallback gracioso quando API esta indisponivel (metricas zeradas, nao erro no scrape)

### 4. API Client
- Client HTTP para consultar a API de deploys
- Retry com backoff para erros transientes
- Metricas internas do proprio exporter:
  ```
  exporter_api_requests_total{status="success"}
  exporter_api_requests_total{status="error"}
  exporter_api_request_duration_seconds
  ```

### 5. Configuracao
```yaml
# config.yaml
api:
  url: "http://localhost:8080/api/v1"
  token: "${DEPLOY_API_TOKEN}"
  timeout: "10s"
server:
  port: 9090
  metrics_path: "/metrics"
collector:
  environments: ["dev", "staging", "prod"]
  services: []  # vazio = todos
```

### 6. Testes
- **Table-driven tests** para mapeamento API response -> metricas
- **Mock HTTP server** para simular API de deploys
- **Scrape test** — fazer GET `/metrics` e validar output
- **Teste de falha** — API indisponivel nao quebra o exporter
- **80%+ coverage**

---

## Requisitos Bonus

- **Registry dedicado** — nao poluir o default registry; usar `prometheus.NewRegistry()`
- **Labels configuraveis** — permitir adicionar labels estaticos via config (ex: `cluster`, `datacenter`)
- **Alerting rules** — gerar arquivo `alerts.yml` com regras de alerta sugeridas (ex: deploy falhando > 3x)
- **Multiplos targets** — consultar mais de uma API simultaneamente, cada uma como target separado
- **Grafana dashboard** — exportar JSON de dashboard Grafana pre-configurado para as metricas
- **Rate limiting interno** — evitar bombardear a API com requests se o Prometheus scrape interval for muito curto

---

## Arquitetura Sugerida

```
deploy-exporter/
├── main.go
├── cmd/
│   ├── root.go
│   └── serve.go
├── internal/
│   ├── collector/
│   │   ├── collector.go         # prometheus.Collector implementation
│   │   ├── collector_test.go
│   │   ├── deploy_metrics.go    # Definicao de metricas (Descs)
│   │   └── mapper.go            # API response -> metricas
│   ├── client/
│   │   ├── deploy_client.go     # HTTP client para API
│   │   ├── deploy_client_test.go
│   │   ├── models.go            # Response models da API
│   │   └── errors.go
│   ├── config/
│   │   └── config.go            # Viper config
│   └── server/
│       ├── server.go            # HTTP server com /metrics e /health
│       └── server_test.go
├── alerts/
│   └── deploy_alerts.yml        # Alerting rules de exemplo
├── dashboards/
│   └── deploy_dashboard.json    # Grafana dashboard (bonus)
├── Makefile
├── Dockerfile
├── compose.yml                  # Exporter + Prometheus + Grafana
├── prometheus.yml               # Config do Prometheus para scrape
├── .golangci.yml
└── go.mod
```

**Decisoes-chave de design:**
- **Custom Collector, nao metricas estaticas** — implementar `Describe()` e `Collect()` para consultar a API sob demanda a cada scrape
- **Mapper isolado** — a transformacao de response da API em metricas e uma funcao pura, testavel independentemente
- **Client desacoplado** — o collector recebe o client via interface, permitindo mock nos testes
- **compose.yml completo** — subir exporter + Prometheus + Grafana para validacao local

---

## Stack Tecnica

| Componente | Biblioteca / Ferramenta |
|---|---|
| Metricas | `github.com/prometheus/client_golang` v1.18+ |
| Config | `github.com/spf13/viper` v1.18+ |
| CLI | `github.com/spf13/cobra` v1.8+ |
| Logging | `go.uber.org/zap` |
| HTTP Client | `net/http` stdlib |
| Testing | `net/http/httptest` |
| Prometheus | Prometheus server (via Docker) |
| Grafana | Grafana (via Docker) |
| Lint | `golangci-lint` v1.55+ |

---

## Criterios de Avaliacao

| # | Criterio | Peso | Nota 8+ | Nota 5- |
|---|----------|------|---------|---------|
| 1 | **Design de Metricas** | 20% | Naming conventions seguidas, tipos corretos, labels uteis | Nomes confusos, tipos errados, label explosion |
| 2 | **Custom Collector** | 15% | Describe/Collect corretos, thread-safe, graceful on failure | Metricas estaticas sem collector ou panic no scrape |
| 3 | **Cardinalidade** | 10% | Labels limitados e controlados, sem high cardinality | Labels com valores ilimitados (ex: request ID) |
| 4 | **Testes** | 15% | Mock API, scrape test, falha graceful, 80%+ coverage | Sem testes ou so happy path |
| 5 | **Client HTTP** | 10% | Retry, timeout, error handling, metricas internas | Client basico sem retry |
| 6 | **Arquitetura** | 10% | Mapper isolado, client desacoplado, config externalizada | Tudo num arquivo so |
| 7 | **Configuracao** | 5% | Viper, env vars, defaults sensiveis | Hardcoded |
| 8 | **Docker & Compose** | 5% | Multi-stage, compose com Prometheus, scrape funcional | Sem Docker |
| 9 | **Codigo Idiomatico** | 5% | Naming Go, Prometheus naming conventions | Estilo nao-Go |
| 10 | **Documentacao** | 5% | README com metricas listadas, setup, alerting rules | Sem README |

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

1. **Naming matters** — siga as [Prometheus naming conventions](https://prometheus.io/docs/practices/naming/): `namespace_subsystem_name_unit`
2. **Custom Collector vs metricas diretas** — use `prometheus.Collector` quando os valores vem de fonte externa e precisam ser coletados sob demanda
3. **Cuidado com cardinalidade** — nunca use como label valores com alta variabilidade (ex: UUID, timestamp, IP)
4. **Teste o scrape** — faca GET `/metrics`, parse o output e valide que as metricas esperadas existem
5. **compose.yml e seu melhor amigo** — suba Prometheus + Grafana localmente para ver suas metricas no dashboard
6. **Falha graceful** — se a API esta fora, o exporter deve retornar metricas zeradas ou stale, nunca erro no scrape

---

## Referencias

- [Prometheus Client Go](https://github.com/prometheus/client_golang)
- [Writing Exporters](https://prometheus.io/docs/instrumenting/writing_exporters/)
- [Prometheus Naming Conventions](https://prometheus.io/docs/practices/naming/)
- [Prometheus Metric Types](https://prometheus.io/docs/concepts/metric_types/)
- [Grafana Provisioning](https://grafana.com/docs/grafana/latest/administration/provisioning/)
- [Alertmanager Configuration](https://prometheus.io/docs/alerting/latest/configuration/)

---

*"Metricas sem contexto sao apenas numeros; metricas com design sao inteligencia operacional."*
