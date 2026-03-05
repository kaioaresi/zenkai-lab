# Modulo 09 - Integracao e Mensageria

## 1. Amazon SQS (Simple Queue Service)

### Standard Queue vs FIFO Queue

| Aspecto | Standard | FIFO |
|---------|----------|------|
| **Throughput** | Ilimitado | 300 msg/s (batch: 3000/s) |
| **Ordem** | Best-effort (pode desordenar) | Garantida (FIFO) |
| **Entrega** | At-least-once (pode duplicar) | Exactly-once |
| **Nome** | Qualquer | Deve terminar em `.fifo` |

### Conceitos Importantes

- **Visibility Timeout** - tempo que mensagem fica invisivel apos ser lida (default 30s, max 12h)
  - Se consumer nao deleta no tempo, mensagem reaparece na fila
  - Ajustar para tempo de processamento da aplicacao
- **Dead-Letter Queue (DLQ)** - fila para mensagens que falharam N vezes (maxReceiveCount)
  - **Redrive Policy** - define quando mover para DLQ
  - DLQ deve ser do mesmo tipo (Standard->Standard, FIFO->FIFO)
- **Long Polling** - consumer espera ate mensagens chegarem (1-20s) - **reduz custos e latencia**
- **Short Polling** - retorna imediatamente (pode retornar vazio)
- **Message Retention** - 1 minuto a 14 dias (default 4 dias)
- **Delay Queue** - atrasa entrega da mensagem (0-15 minutos)
- **Message Size** - max **256 KB** (use S3 para mensagens maiores)

### FIFO Specifics
- **Message Group ID** - garante ordem dentro do grupo
- **Message Deduplication ID** - previne duplicatas (5 min window)
  - Pode usar content-based deduplication (hash SHA-256)

### SQS + Auto Scaling
- Metrica: `ApproximateNumberOfMessagesVisible`
- CloudWatch Alarm -> ASG scaling policy
- Padrao comum: SQS -> ASG de workers

---

## 2. Amazon SNS (Simple Notification Service)

### Conceitos
- Servico de **pub/sub** (publish/subscribe)
- **Topics** - canal de comunicacao
- **Subscriptions** - destinos que recebem mensagens

### Tipos de Subscription
- SQS, Lambda, HTTP/HTTPS, Email, SMS, Kinesis Data Firehose

### Fan-Out Pattern (SNS + SQS)
```
Producer -> SNS Topic -> SQS Queue 1 (Servico A)
                      -> SQS Queue 2 (Servico B)
                      -> Lambda (Servico C)
```
- Desacopla producer de consumers
- Cada consumer processa independentemente
- Garante que todos consumers recebem a mensagem

### Message Filtering
- **Subscription Filter Policy** - filtra mensagens por atributos
- Cada subscriber recebe apenas mensagens relevantes
- Evita logica de filtragem no consumer

### SNS FIFO
- Ordenacao e deduplicacao (como SQS FIFO)
- Subscribers limitados: SQS FIFO queues
- Fan-out ordenado: SNS FIFO -> multiplas SQS FIFO

---

## 3. Amazon Kinesis Data Streams

### Conceitos
- Ingestao e processamento de dados em **streaming em tempo real**
- **Shards** - unidade de capacidade
  - 1 MB/s de entrada (1.000 records/s)
  - 2 MB/s de saida
- **Partition Key** - determina em qual shard o record vai
- **Sequence Number** - identificador unico por record

### Producers e Consumers
- **Producers** - Kinesis Agent, SDK, KPL (Kinesis Producer Library)
- **Consumers:**
  - **Shared (Standard)** - 2 MB/s por shard compartilhado entre consumers
  - **Enhanced Fan-Out** - 2 MB/s por shard **por consumer** (push model, HTTP/2)
- **KCL (Kinesis Client Library)** - facilita processamento distribuido

### Retencao
- Default: 24 horas
- Maximo: 365 dias
- Dados podem ser reprocessados (replay)

### Kinesis vs SQS

| Aspecto | Kinesis Data Streams | SQS |
|---------|---------------------|-----|
| Modelo | Streaming (multiplos consumers) | Queue (1 consumer por mensagem) |
| Retencao | 1-365 dias | 1 min - 14 dias |
| Replay | Sim | Nao (mensagem deletada apos processamento) |
| Ordenacao | Por shard (partition key) | FIFO ou best-effort |
| Throughput | Provisionado (shards) | Ilimitado (Standard) |

---

## 4. Amazon Data Firehose (antigo Kinesis Data Firehose)

### Caracteristicas
- Servico **near-real-time** para entregar dados de streaming para destinos
- **Totalmente gerenciado** - sem shards, auto scaling
- Latencia minima: **60 segundos** (buffer)
- **Nao armazena dados** - apenas entrega

### Destinos
- **Amazon S3** (mais comum)
- **Amazon Redshift** (via S3 intermediario)
- **Amazon OpenSearch**
- **Splunk**
- **HTTP Endpoint**
- **Datadog, New Relic, MongoDB** (parceiros)

### Transformacao de Dados
- Pode invocar **Lambda** para transformar dados antes da entrega
- Exemplo: converter formato, filtrar, enriquecer dados

### Buffering
- **Buffer Size** - acumula ate X MB antes de entregar (1-128 MB)
- **Buffer Interval** - entrega a cada X segundos (60-900 segundos)
- O que atingir primeiro dispara a entrega

---

## 5. Amazon Managed Service for Apache Flink

### Caracteristicas
- Processamento de streams em **tempo real**
- Usa Apache Flink (open-source)
- SQL ou codigo Java/Scala/Python
- Fontes: Kinesis Data Streams, Amazon MSK
- Destinos: Kinesis Data Streams, Firehose, S3, Lambda

### Casos de Uso
- Analytics em tempo real
- Deteccao de anomalias
- Agregacao de metricas em janelas de tempo
- ETL de streaming

---

## 6. AWS Step Functions

### Conceitos
- Orquestracao de **workflows serverless** via state machines
- Visual workflow designer
- Definido em **Amazon States Language (ASL)** - JSON

### Standard vs Express Workflows

| Aspecto | Standard | Express |
|---------|----------|---------|
| Duracao max | 1 ano | 5 minutos |
| Execucoes | Ate 25.000/s start | Ate 100.000/s start |
| Pricing | Por transicao de estado | Por execucao + duracao |
| Execucao | Exactly-once | At-least-once (async) / At-most-once (sync) |
| Caso de uso | Workflows longos, order processing | Alta frequencia, IoT, streaming |

### Tipos de Estado

| Estado | Funcao |
|--------|--------|
| **Task** | Executa trabalho (Lambda, ECS, Batch, DynamoDB, SNS, SQS, etc.) |
| **Choice** | Branching condicional |
| **Parallel** | Execucao paralela de branches |
| **Wait** | Aguarda tempo ou timestamp |
| **Map** | Itera sobre array (loop) |
| **Pass** | Passa input para output (transformacao) |
| **Succeed** | Finaliza com sucesso |
| **Fail** | Finaliza com erro |

### Integracoes
- **Optimized integrations** - 200+ servicos AWS (Lambda, ECS, DynamoDB, SQS, SNS, etc.)
- **SDK integrations** - qualquer API AWS
- **Activity Tasks** - workers externos poll por tarefas

---

## 7. Amazon MQ

### Caracteristicas
- Message broker **gerenciado** para Apache ActiveMQ e RabbitMQ
- Suporta protocolos abertos: AMQP, MQTT, OpenWire, STOMP
- Ideal para **migrar** brokers on-premises para AWS

### Quando usar Amazon MQ vs SQS/SNS
- **Amazon MQ** - quando a aplicacao ja usa protocolos abertos e precisa migrar com minimas mudancas
- **SQS/SNS** - para novas aplicacoes cloud-native (mais escalavel, serverless)

### Deployment
- **Single-instance** - dev/test
- **Active/Standby** - producao (Multi-AZ failover)
- **Cluster (RabbitMQ)** - alta disponibilidade com multiplos nos

---

## 8. AWS AppSync

### Caracteristicas
- API **GraphQL** gerenciada
- Real-time com **WebSocket subscriptions**
- Offline sync para mobile

### Data Sources
- DynamoDB, Aurora, Lambda, HTTP endpoints, OpenSearch
- **Resolvers** - conectam campos GraphQL a data sources

### Casos de Uso
- APIs mobile/web com dados em tempo real
- Agregacao de dados de multiplas fontes em uma unica API
- Aplicacoes colaborativas (chat, dashboards)

---

## 9. Amazon MSK (Managed Streaming for Apache Kafka)

### Caracteristicas
- Apache Kafka **gerenciado** pela AWS
- Plenamente compativel com Kafka open-source
- Alta disponibilidade (Multi-AZ)

### Componentes
- **Broker Nodes** - armazenam e servem dados
- **ZooKeeper Nodes** - gerenciados pela AWS
- **Kafka Connect** - integracoes com fontes/destinos
- **Kafka Streams** - processamento de streams

### MSK Serverless
- Sem gerenciar capacidade de brokers
- Auto scaling automatico
- Paga por uso

### MSK vs Kinesis Data Streams

| Aspecto | MSK | Kinesis |
|---------|-----|---------|
| Protocolo | Apache Kafka | Proprietary AWS API |
| Retencao | Ilimitada (disco) | 1-365 dias |
| Consumers | Kafka consumers | KCL, Lambda, SDK |
| Gerenciamento | Voce gerencia mais | AWS gerencia mais |
| Caso de uso | Ja usa Kafka | Novo projeto AWS-native |

---

## Pontos-Chave para o Exame

- **SQS** = desacoplamento 1:1; **SNS** = pub/sub 1:N; **SNS + SQS** = fan-out
- **SQS FIFO** = ordenacao garantida, exactly-once, 300 msg/s
- **Long Polling** = mais eficiente (reduz custo); **Short Polling** = retorna imediato
- **Kinesis** = streaming real-time, replay, multiplos consumers; **SQS** = queue, sem replay
- **Firehose** = near real-time delivery para S3/Redshift (buffer 60s min)
- **Step Functions** = orquestracao de workflows; Standard (1 ano) vs Express (5 min)
- **Amazon MQ** = migracao de brokers on-premises (ActiveMQ, RabbitMQ)
- **MSK** = Kafka gerenciado; usar quando ja tem Kafka
- **AppSync** = GraphQL gerenciado com real-time subscriptions

---

## Practice Questions

**Question 1:**
An application processes orders and each order must be processed exactly once and in the order they were received. The processing takes about 10 seconds per order. Which messaging service and configuration should be used?

A) SQS Standard Queue
B) SQS FIFO Queue with Message Group ID
C) SNS with SQS Standard subscription
D) Amazon Kinesis Data Streams

**Answer: B**
SQS FIFO queues guarantee exactly-once processing and strict ordering. Message Group ID ensures messages in the same group are processed in order. Standard queues don't guarantee order or exactly-once delivery.

---

**Question 2:**
A microservices application needs to send a notification to multiple downstream services whenever an order is placed. Each service needs to process the notification independently. What is the BEST architecture?

A) SQS queue with multiple consumers
B) SNS topic with SQS queue subscriptions for each service (fan-out)
C) Kinesis Data Stream with multiple shards
D) EventBridge with multiple rules

**Answer: B**
The SNS + SQS fan-out pattern allows one message to be sent to an SNS topic, which delivers it to multiple SQS queues. Each service processes from its own queue independently, ensuring decoupling and reliability.

---

**Question 3:**
A real-time analytics application needs to ingest clickstream data from millions of users. The data must be available for replay and must be processed by multiple consumer applications simultaneously. Which service should be used?

A) Amazon SQS Standard
B) Amazon SQS FIFO
C) Amazon Kinesis Data Streams
D) Amazon Data Firehose

**Answer: C**
Kinesis Data Streams supports real-time ingestion, data replay (retention up to 365 days), and multiple consumers reading the same data simultaneously. SQS doesn't support replay, and Firehose doesn't store data.

---

**Question 4:**
A company needs to load streaming data into Amazon S3 for later analysis. The data should be delivered in near-real-time with optional transformation. Which service should they use?

A) Kinesis Data Streams
B) Amazon Data Firehose
C) Amazon SQS
D) AWS Step Functions

**Answer: B**
Amazon Data Firehose is designed for near-real-time delivery of streaming data to destinations like S3. It supports data transformation via Lambda and handles buffering automatically.

---

**Question 5:**
A company is migrating an application from on-premises that currently uses RabbitMQ for messaging. They want minimal code changes during migration. Which AWS service should they use?

A) Amazon SQS
B) Amazon SNS
C) Amazon MQ
D) Amazon MSK

**Answer: C**
Amazon MQ is a managed service for Apache ActiveMQ and RabbitMQ. It supports open standard protocols (AMQP, MQTT, etc.), allowing migration with minimal code changes. SQS/SNS use proprietary protocols.

---

**Question 6:**
An e-commerce application needs a workflow to handle order processing: validate payment, update inventory, send confirmation email, and ship order. Some steps run in parallel, and the workflow must handle failures gracefully. Which service is BEST?

A) SQS with multiple queues
B) SNS with Lambda subscribers
C) AWS Step Functions
D) EventBridge with rules

**Answer: C**
Step Functions provides visual workflow orchestration with support for parallel execution, error handling, retries, and conditional branching. It's ideal for multi-step business processes like order processing.

---

**Question 7:**
An SQS consumer is processing messages but occasionally fails. After 5 failures, the message should be moved to a separate queue for investigation. What should be configured?

A) Visibility Timeout of 5 seconds
B) Dead-Letter Queue with maxReceiveCount of 5
C) Delay Queue with 5-minute delay
D) Long Polling with 5-second wait time

**Answer: B**
A Dead-Letter Queue (DLQ) with maxReceiveCount set to 5 will move messages that have been received 5 times without being deleted to the DLQ for investigation and debugging.

---

**Question 8:**
A company needs a managed GraphQL API that provides real-time updates to a mobile application when data changes. Which service should they use?

A) Amazon API Gateway WebSocket API
B) AWS AppSync
C) Amazon SNS
D) Amazon EventBridge

**Answer: B**
AWS AppSync provides managed GraphQL APIs with built-in real-time subscriptions via WebSocket. It's specifically designed for mobile and web applications that need real-time data updates.

---

**Question 9:**
A company processes SQS messages but notices that the same message is being processed by multiple consumers simultaneously, causing duplicate work. What should they adjust?

A) Increase the message retention period
B) Increase the visibility timeout
C) Enable long polling
D) Switch to a FIFO queue

**Answer: B**
If the visibility timeout is too short, the message becomes visible again before the consumer finishes processing it, allowing another consumer to pick it up. Increasing the visibility timeout prevents this overlap.

---

**Question 10:**
A data engineering team needs to process streaming data from Kinesis Data Streams using SQL queries in real-time to detect anomalies. Which service should they use?

A) Amazon Athena
B) Amazon Redshift Streaming
C) Amazon Managed Service for Apache Flink
D) Amazon Data Firehose

**Answer: C**
Amazon Managed Service for Apache Flink (formerly Kinesis Data Analytics) supports real-time SQL queries on streaming data from Kinesis Data Streams and MSK. It's designed for real-time analytics and anomaly detection.
