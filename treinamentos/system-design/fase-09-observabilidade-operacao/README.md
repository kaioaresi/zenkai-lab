# Fase 9: Observabilidade e Operacao

> Se voce nao consegue distinguir um sistema saudavel de um sistema silenciosamente degradado,
> voce nao opera producao -- voce torce para que ela funcione.

---

## Menu da fase

| Bloco | Topicos |
|---|---|
| **Contexto** | [O que voce vai aprender](#o-que-voce-vai-aprender) · [Por que isso importa para SRE/Platform](#por-que-isso-importa-para-sreplatform) · [Observabilidade e Operacao](#observabilidade-e-operacao-por-que-estao-na-mesma-fase) · [Como ler esta fase](#como-ler-esta-fase) |
| **Sinais e armazenamento** | [Logs, Metrics, Traces](#os-tres-pilares-logs-metrics-traces) · [Coleta e Armazenamento de Metricas](#coleta-e-armazenamento-de-metricas) · [Prometheus](#prometheus) · [Grafana](#grafana) |
| **Confiabilidade operacional** | [Alerting](#alerting) · [SLI, SLO e SLA](#sli-slo-e-sla) · [Percentis](#percentis-p50-p95-p99) · [Kafka Monitoring](#kafka-monitoring) |
| **Diagnostico** | [CPU, I/O, Memoria](#diagnosticando-gargalos-cpu-io-memoria) · [Sidecar Pattern](#sidecar-pattern-para-observabilidade) · [Trade-offs](#tabela-de-trade-offs) · [Testes de Carga](#testes-de-carga-estresse-spike-e-soak) |
| **Pratica e dominio** | [Labs](#labs) · [Desafio da fase](#desafio-da-fase) · [Aprofundamento](#aprofundamento-nos-livros) · [Cases reais](#cases-reais-de-uso) · [Checklist](#checklist-de-competencia) |

## Cases reais por topico importante

Use estes cases como fechamento de cada bloco conceitual.

| Topico | Case real | O que observar |
|---|---|---|
| Logs, metrics e traces | [OpenTelemetry Docs](https://opentelemetry.io/docs/) | Telemetria precisa de contexto comum para correlacionar sinais |
| Prometheus | [Prometheus - Overview](https://prometheus.io/docs/introduction/overview/) | Modelo pull, labels e PromQL moldam como voce diagnostica sistemas |
| Alerting | [Google SRE Workbook - Alerting on SLOs](https://sre.google/workbook/alerting-on-slos/) | Alerta bom mira impacto ao usuario, nao ruido operacional |
| SLI/SLO/SLA | [Google SRE Book - Service Level Objectives](https://sre.google/sre-book/service-level-objectives/) | SLO conecta confiabilidade, produto e ritmo de mudanca |
| Tracing | [Uber Engineering - Jaeger](https://www.uber.com/blog/jaeger/) | Trace distribuido mostra onde a latencia se espalha entre servicos |
| Testes de carga | [Grafana k6 Docs](https://grafana.com/docs/k6/latest/) | Carga, spike e soak testam limites diferentes do sistema |

---

## O que voce vai aprender

- logs, metrics e traces
- pipeline de metricas
- Prometheus, InfluxDB e TimescaleDB
- Grafana
- alerting
- multi-burn rate alerting
- SLI, SLO e SLA
- error budget
- escolha de bons SLIs
- operacao em producao

## Por que isso importa para SRE/Platform

Voce ja passou por um incidente onde o sistema estava "no ar" mas os usuarios reclamavam de lentidao? Ja investigou um problema que comecou 40 minutos antes do primeiro alerta? Ja tentou correlacionar logs de 5 servicos sem um trace ID?

Observabilidade e o que separa **reagir a incidentes** de **antecipar e diagnosticar**. Sem metricas, voce nao sabe que o problema existe. Sem logs estruturados, voce nao sabe o que aconteceu. Sem traces, voce nao sabe onde o tempo foi gasto. E sem alertas bem calibrados, voce ou dorme enquanto producao queima, ou acorda 10 vezes por noite por falsos positivos.

Para SRE/Platform, observabilidade nao e um nice-to-have. E a fundacao de tudo: incident response, capacity planning, SLO tracking, post-mortem com dados reais. Um sistema sem observabilidade e uma caixa-preta que voce opera no escuro.

---

## Observabilidade e Operacao: por que estao na mesma fase

Muita gente aprende logs, metricas e traces como se fossem um modulo isolado. Em producao, isso e incompleto. Observabilidade so prova valor quando fecha o ciclo operacional:

1. detectar degradacao
2. diagnosticar a causa
3. priorizar resposta
4. validar recuperacao
5. aprender com o incidente

Por isso esta fase une duas perguntas:

- **como eu enxergo o sistema?**
logs, metrics, traces, dashboards, SLI e SLO.

- **como eu opero o sistema a partir desse sinal?**
alerting, burn rate, error budget, triagem, capacidade e post-mortem.

Sem a primeira metade, operacao vira intuicao. Sem a segunda, observabilidade vira painel bonito sem efeito real.

---

## Como ler esta fase

Siga esta ordem: primeiro `sinal` (`logs`, `metrics`, `traces`), depois `instrumentacao e armazenamento`, depois `decisao operacional` (`alerting`, `SLI/SLO`, `error budget`). Isso evita estudar ferramentas soltas e ajuda a ligar cada metrica a uma acao real em producao.

---

## Os Tres Pilares: Logs, Metrics, Traces

Cada pilar responde um tipo diferente de pergunta. Nenhum substitui o outro.

### Logs

Registros discretos de eventos. Respondem **o que aconteceu**.

Um log util e estruturado, pesquisavel e contextualizado. Um log ruim e uma string generica que ninguem consegue filtrar.

```
RUIM
[ERROR] payment failed

UTIL
ts=2026-04-03T10:22:11Z level=error service=checkout correlation_id=abc-123
message="payment failed" reason="timeout calling gateway" retryable=true duration_ms=5023
```

**Para SRE**: structured logging (JSON ou key-value) nao e luxo. E o que permite fazer queries no Elasticsearch, CloudWatch Logs Insights ou Loki. Se o log nao tem correlation_id, service name e timestamp ISO, ele e quase inutil em producao distribuida.

#### Niveis de log

| Nivel | Quando usar | Exemplo |
|---|---|---|
| DEBUG | Investigacao local, nunca em producao continuo | Payload completo de uma request |
| INFO | Eventos normais de negocio | Pedido criado, pagamento aprovado |
| WARN | Degradacao ou comportamento inesperado mas recuperavel | Retry acionado, fallback ativado |
| ERROR | Falha de operacao que precisa de atencao | Timeout em dependencia, erro de validacao |
| FATAL | Processo nao consegue continuar | Conexao com banco impossivel, config ausente |

**Para SRE**: logue o suficiente para diagnosticar, nao tanto a ponto de afogar o sistema em custo e ruido. Em alta escala, o volume de logs pode ser o maior custo de observabilidade. Use sampling para DEBUG/INFO em endpoints de alto throughput.

### Metrics

Valores numericos agregados ao longo do tempo. Respondem **quanto, com que frequencia, qual tendencia**.

Metricas sao baratas de coletar, armazenar e consultar comparadas a logs. Sao a primeira linha de defesa para detectar anomalias.

#### Tipos de metricas

| Tipo | O que mede | Exemplo |
|---|---|---|
| Counter | Total acumulado (so sobe) | Total de requests, total de erros |
| Gauge | Valor instantaneo (sobe e desce) | Conexoes ativas, uso de memoria, queue depth |
| Histogram | Distribuicao de valores | Latencia por bucket (p50, p95, p99) |
| Summary | Percentis pre-calculados no cliente | Latencia p99 calculada no application |

**Para SRE**: counters sao para rates (req/s, errors/s). Gauges sao para saturacao (CPU%, memoria%, conexoes). Histograms sao para latencia. Confundir o tipo de metrica leva a dashboards que mentem.

#### Golden Signals

O Google SRE Book define quatro sinais que normalmente revelam o estado real de um servico:

| Sinal | Pergunta | Metrica tipica |
|---|---|---|
| Latency | O usuario esta esperando demais? | p50, p95, p99 de response time |
| Traffic | Quanta carga o sistema esta recebendo? | req/s, bytes/s |
| Errors | Qual a taxa de falha? | 5xx/s, error rate % |
| Saturation | Algum recurso esta no limite? | CPU%, memoria%, queue depth, thread pool usage |

#### RED e USE: dois frameworks complementares

| Framework | Foco | Melhor para |
|---|---|---|
| RED (Rate, Errors, Duration) | Servicos e APIs | Dashboard de microservicos |
| USE (Utilization, Saturation, Errors) | Recursos de infra | Dashboard de host/container/node |

**Para SRE**: comece com RED para cada servico e USE para cada recurso. Se voce tem esses dois, cobre 90% dos cenarios de triagem.

### Traces

Representacao do caminho completo de uma requisicao atraves de multiplos servicos. Respondem **onde o tempo foi gasto**.

Um trace e composto de spans. Cada span representa uma operacao (chamada HTTP, query no banco, publish em fila). Spans tem parent-child relationship formando uma arvore.

```
Trace: checkout-request (total: 1200ms)
  |-- span: api-gateway (15ms)
  |-- span: auth-service (45ms)
  |-- span: catalog-service (120ms)
  |-- span: pricing-service (850ms)  <-- gargalo
  |-- span: payment-service (170ms)
```

**Para SRE**: traces sao essenciais para diagnosticar latencia em arquiteturas distribuidas. Sem traces, voce fica comparando timestamps de logs entre servicos -- lento, impreciso e fragil.

#### Sampling: como coletar traces sem quebrar o banco

**Por que existe**: um sistema com 10.000 req/s geraria 10.000 traces por segundo. Coletar, transferir e armazenar todos os traces seria proibitivamente caro. Sampling decide **quais traces coletar** de forma a manter visibilidade sem custo linear.

**Head-based sampling** (decisao no inicio do trace):

```
Request chega -> Decide AGORA se vai coletar (ex: 1% de probabilidade)
  SIM: instrumenta todos os spans, transmite para o backend
  NAO: descarta, sem overhead de instrumentacao

Vantagem: overhead minimo, sem necessidade de buffer
Problema: erros ocorrem em 0.01% das requests -- se sample rate e 1%,
          voce provavelmente NAO vai capturar o trace do erro
```

**Tail-based sampling** (decisao ao final do trace):

```
Request chega -> Coleta TODOS os spans em buffer temporario
Trace completa -> Avalia criterios para manter:
  - Houve erro em qualquer span? -> Manter (100%)
  - Latencia > threshold? -> Manter (100%)
  - Request normal? -> Descartar (exceto X% aleatorio)

Vantagem: garante captura de traces interessantes (erros, latencia alta)
Problema: requer buffer em memoria para spans incompletos, mais complexo
```

**Onde cada um e adequado**:
| Cenario | Head-based | Tail-based |
|---|---|---|
| Debugging de latencia e erros | Ruim (pode nao capturar) | Ideal |
| Volume muito alto (> 100k req/s) | Necessario (overhead menor) | Caro (buffer enorme) |
| Implementacao simples | Facil (flag no inicio) | Complexa (requer collector) |
| Erros sao criticos | Nao recomendado | Obrigatorio |

**Para SRE**: OpenTelemetry Collector suporta tail-based sampling com filtros configuraveis. Uma configuracao tipica: manter 100% dos traces com erro, 100% dos traces com latencia > 2s, e 1% dos traces normais. Isso captura problemas sem custo proibitivo.

#### OpenTelemetry

OpenTelemetry (OTel) e o padrao aberto para instrumentacao de traces, metrics e logs. Ele unifica a coleta dos tres pilares com SDKs para todas as linguagens relevantes e exporters para backends diversos (Jaeger, Zipkin, Grafana Tempo, Datadog, etc).

**Para SRE**: adote OpenTelemetry como padrao de instrumentacao. Ele desacopla a instrumentacao no codigo do backend de armazenamento. Voce pode trocar de Jaeger para Tempo sem mudar uma linha de codigo da aplicacao.

#### Correlation ID

Em sistemas distribuidos, uma requisicao atravessa multiplos servicos. Sem um identificador comum propagado em headers, correlacionar logs, metricas e traces entre servicos e adivinhacao.

**Para SRE**: propague correlation_id (ou trace_id do OpenTelemetry) em todo header de chamada interna. Inclua no log estruturado. Isso transforma investigacao de incidentes de horas em minutos.

---

## Coleta e Armazenamento de Metricas

### Arquitetura de Metrics Pipeline

```
Application -> Exporter/Agent -> Collector -> Time-Series DB -> Visualization -> Alerting
                                    |
                              (Prometheus,     (Prometheus TSDB,    (Grafana)    (Alertmanager,
                               OTel Collector)  InfluxDB,                        PagerDuty)
                                                TimescaleDB)
```

### Prometheus

Modelo pull: o Prometheus faz scrape de endpoints `/metrics` dos servicos em intervalo configuravel. Armazena em TSDB local otimizado para time-series.

| Caracteristica | Detalhe |
|---|---|
| Modelo de coleta | Pull (scrape via HTTP) |
| Formato de dados | Exposition format (text-based) |
| Query language | PromQL |
| Storage | TSDB local, retention configuravel |
| Service discovery | Kubernetes, Consul, DNS, static config |

**Para SRE**: Prometheus e o padrao de facto para metricas em ambientes Kubernetes. Mas o storage local tem limitacoes de retencao e alta disponibilidade. Para long-term storage, use Thanos ou Cortex como camada de agregacao.

#### PromQL: como consultar metricas no Prometheus

**Por que existe**: time-series data tem uma natureza diferente de SQL -- voce precisa calcular taxas, agregar ao longo do tempo, e comparar janelas temporais. PromQL e a linguagem desenhada especificamente para isso.

**Como funciona**: PromQL opera sobre **series temporais** identificadas por nome de metrica + labels.

```
Exemplos praticos:

# Taxa de requests por segundo (rate calcula a derivada no tempo)
rate(http_requests_total[5m])

# Taxa de erros (requests 5xx)
rate(http_requests_total{status=~"5.."}[5m])

# Error rate percentual
rate(http_requests_total{status=~"5.."}[5m]) /
rate(http_requests_total[5m]) * 100

# p99 de latencia
histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))

# Metrica por servico (agregando por label)
sum by (service) (rate(http_requests_total[5m]))

# Alertar se error rate > 1% nos ultimos 5 min
rate(http_requests_total{status=~"5.."}[5m]) /
rate(http_requests_total[5m]) > 0.01
```

**Conceitos fundamentais**:
- `rate()`: taxa de crescimento por segundo de um counter (requer janela de tempo `[5m]`)
- `sum by (label)`: agrega multiplas series em uma, agrupando por label
- `histogram_quantile()`: calcula percentis a partir de histogramas
- `[5m]` (range vector): janela de tempo para calcular taxas

**Para SRE**: counters so sobem -- `rate()` calcula o quanto subiram por segundo. Se voce ver `http_requests_total` diretamente, vai ver um numero enorme e crescente. O que importa e `rate(http_requests_total[5m])` -- requests por segundo nos ultimos 5 minutos. Confundir gauge com counter e um erro comum que gera metricas sem sentido.

#### TSDB: por que bancos de dados de time-series existem

**Por que existe**: bancos de dados relacionais sao otimizados para acessos por ID, com atualizacoes e deletes frequentes. Time-series data e radicalmente diferente: timestamp ordenado, append-only, queries focadas em ranges de tempo. Usar PostgreSQL para guardar 1 bilhao de pontos de metrica seria inviavel.

**Como funciona**: o Prometheus TSDB organiza dados em **blocos** de 2 horas, cada bloco sendo um mini-banco imutavel. Dentro de cada bloco, series temporais sao comprimidas com algoritmos especializados (Gorilla compression):

```
Caracteristicas do TSDB:
  - Timestamps: delta-delta encoding (economiza bytes em intervalos regulares)
  - Values: XOR-based encoding (valores similares consecutivos sao muito comprimidos)
  - Resultado: ~1.3 bytes por ponto de dado (vs 16 bytes em formato raw)

Bloco de 2h:
  1000 series x 720 pontos (a cada 10s) x 1.3 bytes = ~936 KB
  vs sem compressao: 1000 x 720 x 16 bytes = ~11.5 MB
```

**Thanos e Cortex**: o TSDB local do Prometheus tem limitacoes -- sem HA, retencao tipica de 15 dias, sem federation multi-cluster. Thanos e Cortex adicionam uma camada de object storage (S3, GCS) como long-term storage, permitindo retencao de meses ou anos com query unificada.

**Para SRE**: configure retencao do Prometheus com base no custo de disco vs necessidade de historico. `--storage.tsdb.retention.time=15d` e um ponto de partida razoavel. Para compliance ou capacity planning de longo prazo, adicione Thanos com regras de compactacao (block compaction) para reduzir o numero de pontos historicos.

### InfluxDB e TimescaleDB

Alternativas para armazenamento de time-series com modelos diferentes.

| Criterio | Prometheus | InfluxDB | TimescaleDB |
|---|---|---|---|
| Modelo | Pull | Push | Push (SQL) |
| Query | PromQL | InfluxQL/Flux | SQL padrao |
| Storage | TSDB custom | TSM engine | PostgreSQL extension |
| Melhor para | Metricas de infra/app | IoT, metricas custom | Quando voce ja tem PostgreSQL |

**Para SRE**: a escolha de time-series DB depende do ecossistema. Se voce ja esta em Kubernetes com Grafana, Prometheus e a escolha natural. Se precisa de SQL e ja tem PostgreSQL, TimescaleDB reduz complexidade operacional.

### Grafana

Camada de visualizacao que se conecta a multiplos data sources (Prometheus, InfluxDB, Elasticsearch, CloudWatch, etc). Dashboards sao compostos por panels com queries especificas.

**Para SRE**: um dashboard bom responde quatro perguntas: o que quebrou, onde quebrou, ha quanto tempo, e esta piorando. Se o dashboard nao responde isso em 30 segundos, ele precisa ser redesenhado.

---

## Alerting

Alerting e a ponte entre observabilidade e operacao. Uma metrica so vira ferramenta de SRE quando ela consegue chamar atencao no momento certo, com contexto suficiente e ruido controlado.

### Principios de alertas eficazes

Alertas existem para notificar humanos sobre condicoes que exigem acao. Se o alerta nao e acionavel, ele e ruido.

| Principio | Descricao |
|---|---|
| Alerte em sintomas, nao em causas | "p99 > 800ms por 10min" e melhor que "CPU > 70%" |
| Todo alerta precisa de acao | Se ninguem precisa agir, nao e alerta -- e dashboard |
| Inclua runbook | Link direto para o procedimento de resposta |
| Use multi-window, multi-burn rate | Evita falsos positivos por oscilacoes curtas |
| Agrupe e desduplicar | Evita 200 notificacoes para o mesmo incidente |

### Multi-burn rate alerting

Em vez de alertar em threshold fixo, calcule a taxa de consumo do error budget em janelas diferentes:

- Janela curta (5min): detecta incidentes agudos
- Janela longa (1h): detecta degradacao gradual

Se ambas as janelas indicam queima acelerada do budget, o alerta dispara. Isso reduz drasticamente falsos positivos.

**Para SRE**: multi-burn rate e o padrao recomendado pelo Google SRE Workbook para alertas baseados em SLO. E mais complexo de configurar, mas elimina a maioria do ruido de alertas.

### Exemplo mental de burn rate

Se o SLO mensal permite 43 minutos de erro e o servico consome 10 minutos em 30 minutos, o problema nao e "um pico pequeno". A taxa de queima esta alta demais e, se continuar, o budget acaba antes do fim do periodo.

```mermaid
flowchart LR
    SLO[SLO define budget] --> Burn[Burn rate mede velocidade de consumo]
    Burn --> Short[Janela curta\nincidente agudo]
    Burn --> Long[Janela longa\ndegradacao sustentada]
    Short --> Alert{Ambas ruins?}
    Long --> Alert
    Alert -->|sim| Page[aciona humano]
    Alert -->|nao| Dashboard[fica em dashboard]
```

**Regra pratica**: alerte quando o usuario esta sofrendo e alguem precisa agir agora. O resto deve virar dashboard, ticket ou relatorio.

---

## SLI, SLO e SLA

SLI, SLO e SLA aparecem nesta fase porque sao o ponto em que arquitetura, negocio e operacao finalmente passam a falar a mesma lingua. Eles traduzem comportamento tecnico em compromisso observavel.

### Definicoes

| Termo | O que e | Quem define | Exemplo |
|---|---|---|---|
| SLI (Service Level Indicator) | Metrica observavel do comportamento | Engenharia | 99.95% das requests com status < 500 |
| SLO (Service Level Objective) | Alvo interno para o SLI | Engenharia + Produto | "Nosso alvo e 99.9% de sucesso" |
| SLA (Service Level Agreement) | Compromisso contratual com penalidade | Negocio + Juridico | "Se disponibilidade < 99.5%, credito de 10%" |

### Error Budget

Se o SLO e 99.9%, voce tem 0.1% de erro permitido por periodo. Esse espaco e o error budget.

```
SLO 99.9% em 30 dias
= 43.2 minutos de indisponibilidade permitida
= budget para deploys, experimentos, migracao
```

**Para SRE**: error budget e a ferramenta de negociacao entre velocidade de entrega e confiabilidade. Se o budget esta saudavel, o time pode deployar com mais frequencia. Se o budget esta esgotado, o foco muda para estabilidade. Sem error budget, a discussao entre SRE e produto e subjetiva.

### Escolhendo bons SLIs

| Tipo de servico | SLI recomendado |
|---|---|
| API sincrona | Availability (% success), Latency (p99) |
| Pipeline de dados | Freshness (idade do dado mais recente), Correctness |
| Storage | Durability, Availability, Latency |
| Streaming (Kafka) | Consumer lag, End-to-end latency |

**Para SRE**: SLI ruim gera SLO que nao reflete a experiencia do usuario. "CPU < 80%" nao e SLI -- e metrica de recurso. "99.9% das requests completam em < 500ms" e SLI porque reflete o que o usuario percebe.

### Como sair de metrica para SLO

```mermaid
flowchart TD
    UserNeed["Usuario quer concluir checkout"] --> SLI["SLI\n% de checkouts concluídos\nem menos de 2s"]
    SLI --> SLO["SLO\n99.5% em 30 dias"]
    SLO --> Alert["Alerta\nburn rate alto"]
    SLO --> Decision["Decisao\npausar release ou corrigir"]
```

Checklist para um bom SLO:

- mede experiencia do usuario, nao apenas recurso interno
- tem janela temporal clara
- tem threshold objetivo
- tem dono
- tem acao quando falha
- nao promete perfeicao sem necessidade de negocio

---

## Percentis: p50, p95, p99

Media esconde a cauda. Percentis revelam a experiencia real.

| Percentil | Significado | Uso |
|---|---|---|
| p50 (mediana) | Metade dos requests sao mais rapidos que isso | Visao do caso tipico |
| p95 | 95% dos requests sao mais rapidos | Limite aceitavel para maioria |
| p99 | 99% sao mais rapidos, 1% e pior | SLO realista de experiencia |
| p99.9 | Cauda extrema | Sistemas de alta sensibilidade (pagamentos) |

**Para SRE**: se p50 esta em 50ms e p99 esta em 3s, voce nao tem um sistema rapido -- voce tem um sistema com cauda catastrofica. A cauda e onde moram os problemas: GC pauses, lock contention, cache miss, connection pool exhaustion.

---

## Kafka Monitoring

Kafka e um componente critico em pipelines de dados. Monitora-lo corretamente e a diferenca entre antecipar problemas e ser surpreendido por perda de mensagens ou lag crescente.

### Metricas de Broker

| Metrica | O que indica | Alerta quando |
|---|---|---|
| UnderReplicatedPartitions | Replicas atrasadas em relacao ao leader | > 0 por mais de 5 minutos |
| ActiveControllerCount | Quantos controllers existem no cluster | != 1 (0 = sem controller, > 1 = split brain) |
| RequestHandlerIdleRatio | % de tempo que threads de request estao ociosas | < 0.2 (indica saturacao) |
| BytesInPerSec / BytesOutPerSec | Throughput de entrada e saida | Desvio significativo da baseline |
| PartitionCount | Numero de partitions por broker | Desbalanceamento entre brokers |
| LogFlushLatency | Tempo para flush de log no disco | Picos indicam I/O saturado |

**Para SRE**: `UnderReplicatedPartitions > 0` e o alerta mais critico de um cluster Kafka. Significa que replicas estao atrasadas e, se o leader cair, pode haver perda de dados. Investigue imediatamente: disco lento, rede saturada, broker sobrecarregado.

### Consumer Lag

Consumer lag e a diferenca entre o offset mais recente no topico e o offset do consumer group. Lag crescente significa que o consumidor nao esta acompanhando o produtor.

| Cenario | Causa provavel | Acao |
|---|---|---|
| Lag constante e pequeno | Normal, consumer um pouco atras | Monitorar, nao agir |
| Lag crescendo linearmente | Consumer mais lento que producer | Escalar consumers ou otimizar processamento |
| Lag com picos periodicos | Batch processing, rebalancing | Verificar frequencia de commits e rebalances |
| Lag zerou e voltou a subir | Consumer reiniciou ou rebalanceou | Verificar logs do consumer group |

**Para SRE**: monitore lag por consumer group E por partition. Lag agregado pode esconder uma partition parada. Use `kafka-consumer-groups.sh --describe` ou ferramentas como Burrow para monitoramento continuo.

### Monitoramento End-to-End

Alem de metricas individuais, monitore a latencia de ponta a ponta: tempo entre o producer publicar uma mensagem e o consumer processa-la.

Isso revela problemas que metricas individuais nao capturam: batching excessivo no producer, retention misconfiguration, ou consumers processando em ordem errada.

### Client Monitoring: Producer e Consumer

| Metrica (Producer) | O que indica |
|---|---|
| batch-size-avg | Tamanho medio dos batches enviados |
| record-queue-time-avg | Tempo que records ficam na fila interna antes de envio |
| request-latency-avg | Latencia media de requests ao broker |
| records-per-request-avg | Eficiencia de batching |

| Metrica (Consumer) | O que indica |
|---|---|
| fetch-latency-avg | Tempo medio de fetch requests |
| records-consumed-rate | Taxa de consumo de records |
| commit-latency-avg | Tempo para commit de offsets |
| rebalance-latency-avg | Duracao media de rebalances |

**Para SRE**: `record-queue-time-avg` alto no producer indica que o producer esta gerando mensagens mais rapido do que consegue enviar -- backpressure interna. `fetch-latency-avg` alto no consumer pode indicar broker sobrecarregado ou rede saturada.

---

## Diagnosticando Gargalos: CPU, I/O, Memoria

Quando o sistema degrada, o primeiro passo e identificar **qual recurso** esta no limite. A abordagem errada e assumir "precisa de mais maquina" sem diagnosticar.

### CPU-bound

| Sinal | Ferramenta | O que procurar |
|---|---|---|
| CPU % alto sustentado | top, htop, mpstat | Processos consumindo CPU |
| Load average > num cores | uptime | Fila de processos esperando CPU |
| User time alto | mpstat | Codigo da aplicacao consumindo |
| System time alto | mpstat | Kernel/syscalls consumindo (I/O indireta?) |

**Para SRE**: CPU alta com system time alto pode nao ser CPU-bound real -- pode ser I/O gerando syscalls excessivas. Sempre verifique I/O wait antes de concluir que o problema e CPU.

### I/O-bound

| Sinal | Ferramenta | O que procurar |
|---|---|---|
| iowait alto | iostat, vmstat | CPU esperando disco |
| await alto | iostat -x | Latencia de operacoes de disco |
| disk queue length | iostat | Fila de operacoes pendentes |
| Network retransmits | ss, netstat | Perda de pacotes indicando saturacao de rede |

**Para SRE**: iowait alto com CPU idle alto e o sinal classico de I/O-bound. O sistema nao esta ocupado -- esta esperando. Solucoes: SSD em vez de HDD, cache para reduzir reads, batching para reduzir writes, ou mover para storage mais rapido.

### Memory-bound

| Sinal | Ferramenta | O que procurar |
|---|---|---|
| Swap usage crescendo | free, vmstat | Sistema usando disco como memoria |
| OOM kills | dmesg, journalctl | Kernel matando processos por falta de memoria |
| Page faults altos | vmstat (si/so) | Swap in/out intenso |
| GC pauses longos | Logs da aplicacao, JMX | Heap cheia, GC lutando para liberar |

**Para SRE**: swap e o inimigo silencioso de latencia. Um sistema em swap pode ter CPU e disco "normais" mas latencia 100x maior. Em containers, configure limites de memoria e monitore OOM kills. Em JVM, monitore heap usage e GC pause time como metricas primarias.

### Tabela de diagnostico rapido

| Sintoma | Provavel causa | Primeiro comando |
|---|---|---|
| p99 alto, CPU normal | I/O ou lock contention | `iostat -x 1` |
| CPU 100%, throughput baixo | CPU-bound, hot loop, GC | `top -H`, verificar GC logs |
| Latencia instavel, picos aleatorios | GC pauses, swap | `vmstat 1`, `free -h` |
| Throughput caiu, nada mudou | Disco degradado, vizinho barulhento | `iostat -x 1`, `dmesg` |
| OOM kill no container | Limite de memoria muito baixo ou memory leak | `dmesg`, `kubectl describe pod` |

---

## Sidecar Pattern para Observabilidade

Em arquiteturas de microservicos, o sidecar pattern permite adicionar coleta de logs, metricas e traces sem modificar o codigo da aplicacao.

O sidecar roda como um container auxiliar no mesmo pod (Kubernetes) ou host, interceptando trafego de rede e coletando telemetria.

```
Pod
+---------------------+
| App Container       |-----> Business Logic
| (sua aplicacao)     |
+---------------------+
| Sidecar Container   |-----> Coleta logs, metricas, traces
| (OTel Collector,    |-----> Proxy com metricas (Envoy)
|  Fluentd, etc)      |-----> mTLS, retry, circuit breaker
+---------------------+
```

**Para SRE**: sidecars sao a base de service meshes como Istio e Linkerd. Eles adicionam observabilidade e resiliencia sem mudar codigo, mas adicionam consumo de recursos e complexidade operacional. Monitore o overhead do sidecar -- ele nao deve consumir mais recursos que a aplicacao.

---

## Tabela de Trade-offs

| Decisao | Ganho | Perda |
|---|---|---|
| Structured logging (JSON) | Queries precisas, parsing automatico | Mais verboso, custo de serialization |
| Sampling de traces (10%) | Reduz custo e volume drasticamente | Pode perder traces de erros raros |
| Prometheus (pull) vs push | Service discovery, menos config no app | Nao funciona bem atras de NAT/firewall |
| Alertar em SLO burn rate vs threshold | Menos falsos positivos, alinhado com impacto | Mais complexo de configurar |
| Sidecar para telemetria | Zero mudanca no codigo, padronizado | Overhead de recursos, latencia adicional |
| Metricas em alta cardinalidade | Granularidade maxima | Explode storage, queries lentas |
| Centralizar logs vs log local | Pesquisa unificada, retencao | Custo de transferencia e armazenamento |

---

## Anti-patterns

| Anti-pattern | Problema | O que fazer |
|---|---|---|
| Log generico sem contexto | Impossivel filtrar ou correlacionar | Structured logging com correlation_id, service, operation |
| Alertar em CPU% fixo | Falso positivo constante, alerta ignorado | Alertar em sintomas do usuario (latencia, error rate) |
| Dashboard com 50 graficos | Ninguem sabe onde olhar no incidente | 4-6 panels por dashboard, organizados por Golden Signals |
| SLO copiado de outro time | Nao reflete o servico real | Definir SLI a partir da experiencia do usuario |
| Monitorar so o happy path | Erros silenciosos nao sao detectados | Monitore error rate, DLQ size, consumer lag, timeout rate |
| Metricas sem retencao adequada | Nao consegue comparar com semana passada | Defina retencao por tipo: 15s resolution 2 semanas, 1min resolution 90 dias |
| Traces em 100% sem sampling | Custo proibitivo em alta escala | Head-based ou tail-based sampling (veja abaixo), 1-10% para endpoints de alto volume |
| Health check que retorna 200 sempre | Orquestrador acha que esta saudavel quando nao esta | Health check verifica dependencias criticas (DB, cache, filas) |

---

## Testes de Carga, Estresse, Spike e Soak

Teste de performance nao e apenas "rodar muitas requests". Cada tipo responde uma pergunta diferente.

| Tipo | Pergunta que responde | Como executar | Sinal principal |
|---|---|---|---|
| **Load test** | O sistema aguenta a carga esperada? | Carga alvo realista por tempo definido | p95/p99, error rate, throughput |
| **Stress test** | Onde o sistema quebra? | Aumenta carga ate falhar | ponto de saturacao, fila, erro dominante |
| **Spike test** | Como reage a pico subitissimo? | Salta de carga baixa para muito alta | auto-scaling, cold start, queda de cache |
| **Soak test** | Existe degradacao com o tempo? | Carga moderada por horas/dias | memory leak, conexoes presas, disco crescendo |

### Metodologia minima

1. Defina objetivo: `500 RPS`, `p99 < 300ms`, `error rate < 0.1%`.
2. Aqueca cache e conexoes antes de medir, ou declare que o teste mede cold start.
3. Gere carga de fora do sistema testado; o gerador nao pode ser o gargalo.
4. Meca cliente e servidor: latencia vista pelo usuario, CPU, memoria, I/O, rede, filas e banco.
5. Registre ambiente, versao, massa de dados e configuracao. Teste sem contexto nao e reproduzivel.

### Como ler resultado

- Throughput para de subir e latencia sobe: saturacao.
- CPU baixa e p99 alto: provavel I/O, lock, dependencia externa ou fila.
- Error rate sobe depois de p99 subir: o sistema estava degradando antes de falhar.
- Consumer lag cresce continuamente: produtores estao acima da capacidade dos consumidores.

**Para SRE**: o objetivo do teste nao e provar que "aguenta". E descobrir o limite, o modo de falha e o alarme que dispara antes do usuario perceber.

---

## Labs

| Lab | Arquivo | O que exercita |
|---|---|---|
| Metricas e alertas | `labs-golang/lab_09_metricas/main.go` | Exposicao de metricas Prometheus em Go, counters, gauges, histograms |
| Structured logging | `labs-golang/lab_09_structured_logging/main.go` | Logging estruturado com correlation_id e niveis, comparacao com log nao estruturado |
| Distributed tracing | `labs-golang/lab_09_tracing/main.go` | Trace ID propagado entre servicos simulados e identificacao do gargalo |

### Como rodar

```bash
cd labs-golang
go run ./lab_09_structured_logging
go run ./lab_09_tracing
go run ./lab_09_metricas
```

O lab de metricas sobe um servidor em `http://localhost:8091`. Em outro terminal:

```bash
curl http://localhost:8091/produtos
curl http://localhost:8091/metrics
```

### O que observar nos labs

1. **Metricas**: exporte metricas via `/metrics`, scrape com Prometheus, visualize no Grafana. Observe como histograms capturam a distribuicao de latencia que a media esconde.
2. **Structured logging**: compare a facilidade de busca entre log texto livre e log JSON. Filtre por correlation_id para seguir uma request.
3. **Tracing**: observe como spans formam a arvore de uma requisicao e como identificar o servico gargalo se torna trivial com traces.

### Modelo 3: Diagnostico de Incidente com Observabilidade

Situacao real:

```text
Usuarios relatam lentidao no checkout.
A media de latencia parece aceitavel, mas p99 esta alto.
Logs existem, mas sem correlation_id a investigacao demora.
Traces mostram que um servico especifico concentra o tempo.
```

Antes de adicionar mais dashboards, diagnostique:

1. Qual SLI representa a experiencia do usuario?
2. O problema aparece em p95/p99 antes da taxa de erro?
3. Existe correlation_id nos logs?
4. O trace mostra qual span e o gargalo?
5. O alerta dispara antes ou depois do usuario perceber?
6. Existe runbook para investigar?
7. As metricas tem labels uteis sem cardinalidade explosiva?

Use esta leitura para classificar:

| Evidencia | Diagnostico provavel |
|---|---|
| media normal e p99 alto | cauda escondida pela media |
| erro sobe depois da latencia | degradacao precede falha |
| logs sem correlation_id | investigacao manual e lenta |
| trace aponta um span lento | dependencia gargalo |
| alertas demais e pouco acionaveis | ruido operacional |
| sem SLO/error budget | prioridade de confiabilidade indefinida |

Roteiro da analise:

```text
1. Gere requests e leia /metrics.
2. Compare media, p95 e p99.
3. Use logs estruturados para seguir uma request.
4. Use tracing para identificar o gargalo.
5. Defina SLI, SLO, alertas e runbook.
6. Declare quais sinais seriam dashboard, alerta ou apenas debug.
```

Se nao puder rodar os labs, use as evidencias prontas em
[`exercicios/evidencias/desafio_09_resultados_exemplo.md`](../exercicios/evidencias/desafio_09_resultados_exemplo.md).

### Desafio da fase

Depois de rodar os labs ou analisar as evidencias prontas, faca o
[Desafio 09 - Diagnostico de Incidente com Observabilidade](../exercicios/desafio_09_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_09_template.md`](../exercicios/resposta_desafio_09_template.md)
e avalie com a rubrica em [`exercicios/desafio_09_rubrica.md`](../exercicios/desafio_09_rubrica.md).

---

## Aprofundamento nos Livros

Os titulos dos livros e caminhos dos PDFs estao centralizados em [REFERENCIAS.md](../REFERENCIAS.md). As tabelas abaixo ainda usam atalhos curtos para economizar espaco.

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Diagnosticar CPU, I/O, memory | BBG | p.70 | Ferramentas e sinais para identificar tipo de gargalo |
| Which database for metrics collection | BBG | p.126 | Time-series DBs: InfluxDB, Prometheus, TimescaleDB |
| Metrics monitoring and alerting system | BBG | p.129 | Arquitetura: collection, storage, alerting |
| Back-of-the-envelope estimation | BBG | p.157 | Como transformar usuarios, requests e storage em hipoteses de teste de carga |
| Kafka Monitoring: metricas de broker | KDG | cap 10, p.211-235 | Under-replicated partitions, request handler idle, bytes in/out |
| Kafka Monitoring: consumer lag | KDG | cap 10, p.243 | Como medir e alertar sobre lag |
| Kafka Monitoring: end-to-end | KDG | cap 10, p.244 | Monitoramento completo de pipeline |
| Client monitoring: producer e consumer | KDG | cap 10, p.236-242 | Batch size, record queue time, fetch latency |
| Sidecar Pattern para observabilidade | MSP | Sidecar Pattern | Coleta de logs/metricas/traces via sidecar |
| Guideline: Metrics Don't Lie | SDA | cap 1, p.28-29 | Metricas e observabilidade como guideline de design, por que medir antes de otimizar |
| Reliability: MTBF e MTTR | SDA | cap 1, p.15-16 | Como medir confiabilidade do sistema, relacao com SLOs e alertas |

---

## Livros usados neste modulo

- System Design on AWS
- ByteByteGo - The Big Archive
- Cracking GAAM Technical Interviews

---

## Cases reais de uso

### Case 1: Google SRE e SLOs como controle de operacao

Fonte oficial:

- [Google SRE Book - Service Level Objectives](https://sre.google/sre-book/service-level-objectives/)

**Contexto**

O Google SRE Book trata SLI/SLO/error budget como mecanismo de controle. A ideia e medir o que importa para o usuario e usar o erro permitido para decidir quando acelerar entrega, reduzir risco ou investir em confiabilidade.

**Design**

```mermaid
flowchart LR
    Signals[Logs / metrics / traces] --> SLI[SLI]
    SLI --> SLO[SLO]
    SLO --> Budget[Error budget]
    Budget --> Alert[Alertas acionaveis]
    Budget --> Release[Decisao de release]
```

**Por que esse design faz sentido**

- separa sintoma importante de ruido operacional
- evita alertas para eventos que nao afetam usuario
- conecta confiabilidade com decisao de produto
- cria criterio para pausar releases quando o budget queima rapido

**Licao para o dia a dia**

Nao comece observabilidade perguntando "que metricas consigo coletar?". Comece perguntando "como o usuario percebe degradacao?". Depois transforme isso em SLI, SLO, alertas e runbooks.

### Case 2: Uber Jaeger e tracing em microservicos

Fontes oficiais:

- [Uber Engineering - Evolving Distributed Tracing at Uber Engineering](https://www.uber.com/blog/distributed-tracing/)
- [Jaeger Documentation - Architecture](https://www.jaegertracing.io/docs/latest/architecture/)

**Contexto**

Uber cresceu para milhares de microservicos e perdeu visibilidade sobre o caminho completo de uma request. Metrics e logs continuam uteis, mas nao mostram facilmente a cadeia causal entre servicos. Jaeger foi criado para rastrear spans e traces distribuidos.

**Design**

```mermaid
flowchart LR
    ServiceA[Service A] -->|trace context| ServiceB[Service B]
    ServiceB -->|trace context| ServiceC[Service C]
    ServiceA --> Agent[Agent / Collector]
    ServiceB --> Agent
    ServiceC --> Agent
    Agent --> Storage[Trace storage]
    Storage --> Query[Query UI]
```

**Por que esse design faz sentido**

- propaga contexto de trace junto com a request
- permite visualizar latencia por span e dependencia
- ajuda a encontrar fan-out, caminho critico e downstream lento
- suporta sampling para nao gravar tudo em escala alta

**Licao para o dia a dia**

Tracing nao substitui logs e metricas; ele conecta os dois ao caminho da request. Em arquitetura distribuida, inclua `trace_id`, `span_id`, propagacao entre servicos e sampling controlado desde cedo.

## Checklist de Competencia

Antes de seguir para o desafio final, voce deve saber responder:

- [ ] Qual a diferenca entre logs, metrics e traces? Quando cada um e a ferramenta certa para diagnosticar?
- [ ] O que e structured logging e por que e essencial em sistemas distribuidos?
- [ ] Como funciona o modelo pull do Prometheus? Quais as limitacoes de storage local?
- [ ] O que sao SLI, SLO e SLA? Como error budget conecta confiabilidade com velocidade de entrega?
- [ ] Qual a diferenca entre alertar em threshold fixo e multi-burn rate? Por que o segundo reduz ruido?
- [ ] Cite as metricas criticas de um cluster Kafka: broker, consumer lag e client metrics.
- [ ] O que UnderReplicatedPartitions > 0 significa e por que e o alerta mais critico de Kafka?
- [ ] Dado um sistema com p99 alto e CPU normal, qual sua sequencia de diagnostico para identificar se e I/O, memoria ou lock contention?
- [ ] O que e o sidecar pattern e como ele adiciona observabilidade sem modificar o codigo da aplicacao?
- [ ] Quais os Golden Signals e como eles se mapeiam para RED e USE?
- [ ] Qual a diferenca entre load test, stress test, spike test e soak test?
- [ ] Quais metricas voce coleta no cliente e no servidor durante um teste de carga?
- [ ] Como voce identifica o ponto de saturacao de um sistema?
- [ ] O que os cases Google SRE e Uber Jaeger ensinam sobre observabilidade orientada a usuario e causalidade?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Desafio Final](../desafio-final/README.md) - Projeto integrado aplicando todos os conceitos
