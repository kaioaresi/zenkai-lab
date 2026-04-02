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
- **Message Size** - max **256 KB** (use S3 para mensagens maiores com SQS Extended Client Library)

### FIFO Specifics
- **Message Group ID** - garante ordem dentro do grupo
- **Message Deduplication ID** - previne duplicatas (5 min window)
  - Pode usar content-based deduplication (hash SHA-256)

### SQS + Auto Scaling
- Metrica: `ApproximateNumberOfMessagesVisible`
- CloudWatch Alarm -> ASG scaling policy
- Padrao comum: SQS -> ASG de workers

### Seguranca
- **Encryption at rest** - SSE com KMS (SSE-KMS) ou SSE-SQS
- **Encryption in transit** - HTTPS endpoints
- **Access control** - IAM policies + SQS resource-based policies
- **VPC Endpoints** - acesso privado sem internet

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon SQS Overview](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html)
- [SQS FIFO Queues](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues.html)
- [SQS Dead-Letter Queues](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html)
- [SQS Visibility Timeout](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html)
- [SQS Long Polling](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-short-and-long-polling.html)

### Practice Questions - SQS

**Question 1:**
An application processes orders and each order must be processed exactly once and in the order they were received. The processing takes about 10 seconds per order. Which messaging service and configuration should be used?

A) SQS Standard Queue with long polling enabled
B) SQS FIFO Queue with Message Group ID
C) SNS with SQS Standard subscription
D) Amazon Kinesis Data Streams with a single shard

**Answer: B**
SQS FIFO queues guarantee exactly-once processing and strict ordering. Message Group ID ensures messages in the same group are processed in order. Standard queues don't guarantee order or exactly-once delivery. Kinesis could provide ordering but doesn't provide exactly-once semantics natively.

---

**Question 2:**
An SQS consumer is processing messages but occasionally fails. After 5 failures, the message should be moved to a separate queue for investigation. What should be configured?

A) Visibility Timeout of 5 seconds
B) Dead-Letter Queue with maxReceiveCount of 5
C) Delay Queue with 5-minute delay
D) Long Polling with 5-second wait time

**Answer: B**
A Dead-Letter Queue (DLQ) with maxReceiveCount set to 5 will move messages that have been received 5 times without being deleted to the DLQ for investigation and debugging.

---

**Question 3:**
A company processes SQS messages but notices that the same message is being processed by multiple consumers simultaneously, causing duplicate work. What should they adjust?

A) Increase the message retention period
B) Increase the visibility timeout
C) Enable long polling
D) Decrease the delay queue timer

**Answer: B**
If the visibility timeout is too short, the message becomes visible again before the consumer finishes processing it, allowing another consumer to pick it up. Increasing the visibility timeout to match or exceed the processing time prevents this overlap.

---

**Question 4:**
A development team needs to send messages larger than 256 KB through SQS. What is the recommended approach?

A) Compress the message payload using gzip before sending
B) Use the SQS Extended Client Library to store the payload in S3
C) Split the message into multiple smaller SQS messages
D) Increase the SQS message size limit through a service quota request

**Answer: B**
The SQS Extended Client Library allows sending messages up to 2 GB by storing the actual payload in S3 and sending a reference pointer through SQS. The 256 KB limit cannot be increased through service quotas.

---

**Question 5:**
A company wants to reduce the cost of polling an SQS queue that receives messages sporadically. Most poll requests return empty responses. Which configuration change will help?

A) Enable short polling with a 1-second interval
B) Enable long polling with a WaitTimeSeconds of 20
C) Increase the visibility timeout to 12 hours
D) Enable message deduplication

**Answer: B**
Long polling (WaitTimeSeconds between 1-20 seconds) reduces the number of empty responses by waiting until a message arrives or the timeout expires. This reduces the number of API calls and therefore the cost.

---

**Question 6:**
A solutions architect is designing a decoupled architecture with SQS. The processing workers are behind an Auto Scaling group. Which CloudWatch metric should be used to scale the number of workers based on queue depth?

A) NumberOfMessagesSent
B) ApproximateNumberOfMessagesVisible
C) NumberOfEmptyReceives
D) SentMessageSize

**Answer: B**
ApproximateNumberOfMessagesVisible represents the number of messages available for retrieval in the queue. This is the standard metric used to create CloudWatch Alarms that trigger ASG scaling policies, ensuring workers scale with workload.

---

**Question 7:**
A company uses an SQS FIFO queue for processing financial transactions. They need to ensure that transactions for the same account are processed in order, but transactions for different accounts can be processed in parallel. How should they configure the queue?

A) Create a separate FIFO queue for each account
B) Use the account ID as the Message Group ID
C) Enable content-based deduplication
D) Set the visibility timeout to 0 seconds

**Answer: B**
Using the account ID as the Message Group ID ensures that messages within the same group (account) are processed in strict FIFO order, while messages in different groups can be processed in parallel by different consumers.

---

**Question 8:**
A company wants to ensure that messages in their SQS queue are encrypted at rest using a customer-managed key for auditing purposes. Which encryption option should they choose?

A) SSE-SQS with AWS-managed keys
B) SSE-KMS with a customer-managed CMK
C) Client-side encryption with the AWS Encryption SDK
D) Enable HTTPS for the SQS endpoint

**Answer: B**
SSE-KMS with a customer-managed CMK provides server-side encryption at rest with full control over the encryption key, including the ability to audit key usage via CloudTrail. SSE-SQS uses AWS-managed keys that cannot be audited in the same way.

---

**Question 9:**
A distributed application uses SQS Standard queues. The team notices that some messages are processed more than once, causing data inconsistencies. Switching to FIFO is not possible due to throughput requirements. What is the BEST approach to handle this?

A) Enable long polling to reduce duplicate deliveries
B) Design the consumer to be idempotent
C) Reduce the visibility timeout to prevent reprocessing
D) Enable message deduplication on the Standard queue

**Answer: B**
SQS Standard queues provide at-least-once delivery, meaning duplicates are possible. The best practice is to design consumers to be idempotent so that processing the same message multiple times produces the same result. Standard queues do not support deduplication.

---

**Question 10:**
A company is using SQS with a Dead-Letter Queue. They want to move messages from the DLQ back to the source queue after fixing the processing issue. What is the recommended approach?

A) Manually read and re-send each message to the source queue
B) Use the DLQ redrive feature to move messages back to the source queue
C) Delete the DLQ and recreate it
D) Change the maxReceiveCount on the redrive policy

**Answer: B**
SQS provides a DLQ redrive feature that allows moving messages from the DLQ back to the source queue (or another queue) for reprocessing. This is the simplest and recommended approach after fixing the underlying processing issue.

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

### SNS Message Delivery
- **Retry policies** - configuraveis por protocolo de subscription
- **Dead-Letter Queue** - SNS pode enviar mensagens falhadas para SQS DLQ
- **Delivery Status Logging** - logs para CloudWatch

### Seguranca
- **Encryption** - SSE com KMS para mensagens em repouso
- **Access Policies** - resource-based policies para cross-account access
- **VPC Endpoints** - acesso privado via PrivateLink

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon SNS Overview](https://docs.aws.amazon.com/sns/latest/dg/welcome.html)
- [SNS Fan-Out Pattern](https://docs.aws.amazon.com/sns/latest/dg/sns-common-scenarios.html)
- [SNS Message Filtering](https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering.html)
- [SNS FIFO Topics](https://docs.aws.amazon.com/sns/latest/dg/sns-fifo-topics.html)

### Practice Questions - SNS

**Question 1:**
A microservices application needs to send a notification to multiple downstream services whenever an order is placed. Each service needs to process the notification independently and reliably. What is the BEST architecture?

A) SQS queue with multiple consumers polling the same queue
B) SNS topic with SQS queue subscriptions for each service (fan-out)
C) Kinesis Data Stream with multiple shards
D) Direct API calls from the order service to each downstream service

**Answer: B**
The SNS + SQS fan-out pattern allows one message to be sent to an SNS topic, which delivers it to multiple SQS queues. Each service processes from its own queue independently, ensuring decoupling, reliability, and independent processing rates.

---

**Question 2:**
A company uses SNS to notify multiple subscribers about new orders. The inventory service only needs notifications for orders above $100, while the shipping service needs all orders. How should this be implemented?

A) Create separate SNS topics for high-value and all orders
B) Use SNS subscription filter policies to filter messages by order amount
C) Have each subscriber implement filtering logic in their application
D) Use SQS to pre-filter messages before sending to SNS

**Answer: B**
SNS subscription filter policies allow each subscriber to define filters based on message attributes. The inventory service can have a filter for orders > $100, while the shipping service receives all messages. This avoids unnecessary processing and topic duplication.

---

**Question 3:**
A company needs to process events in strict order and fan them out to three downstream services that all require ordered processing. Which architecture should they use?

A) SNS Standard topic with three SQS Standard queue subscriptions
B) SNS FIFO topic with three SQS FIFO queue subscriptions
C) SNS Standard topic with three Lambda subscriptions
D) Amazon EventBridge with three SQS Standard queue targets

**Answer: B**
SNS FIFO topics support ordered message delivery and deduplication. When combined with SQS FIFO queue subscriptions, they enable ordered fan-out to multiple services. SNS FIFO topics can only have SQS FIFO queues as subscribers.

---

**Question 4:**
An SNS topic sends notifications to a Lambda function, but the Lambda function occasionally fails to process messages. The company wants to capture these failed messages for later analysis. What should they configure?

A) Enable message filtering on the SNS subscription
B) Configure a Dead-Letter Queue on the SNS subscription
C) Enable CloudWatch logging on the SNS topic
D) Increase the Lambda function timeout

**Answer: B**
SNS subscriptions support Dead-Letter Queues (DLQs). When message delivery fails after all retries, the message is sent to the configured SQS DLQ for later analysis and reprocessing.

---

**Question 5:**
A company in one AWS account needs to allow an SNS topic in another AWS account to send messages to their SQS queue. What is required?

A) Create an IAM role in the receiving account and attach it to the SQS queue
B) Add an SQS resource-based policy allowing the SNS topic ARN to send messages
C) Create a VPC peering connection between the two accounts
D) Use AWS PrivateLink to connect the two accounts

**Answer: B**
Cross-account SNS-to-SQS messaging requires an SQS resource-based (access) policy that grants the SNS topic ARN permission to call sqs:SendMessage on the queue. No VPC peering or PrivateLink is needed for this.

---

**Question 6:**
A mobile application needs to send push notifications to millions of devices across iOS and Android platforms. Which SNS feature should be used?

A) SNS Standard Topics with Email protocol
B) SNS Platform Applications for mobile push notifications
C) SNS SMS messaging
D) SNS HTTP/HTTPS subscriptions

**Answer: B**
SNS Platform Applications integrate with platform notification services (APNs for iOS, FCM for Android) to deliver push notifications to mobile devices at scale. This is the purpose-built solution for mobile push notifications.

---

**Question 7:**
A solutions architect is designing a system where an S3 bucket upload should trigger processing by three independent Lambda functions. The architect wants to avoid creating complex event routing. What is the simplest approach?

A) Configure three separate S3 event notifications, one for each Lambda
B) Configure S3 event notification to SNS topic, subscribe three Lambda functions
C) Use S3 event notification to SQS, then trigger Lambda from SQS
D) Use EventBridge to route S3 events to three Lambda functions

**Answer: B**
S3 can only send each event type to one destination per prefix. Using SNS as the single destination and subscribing three Lambda functions provides the simplest fan-out. While EventBridge also works, the SNS approach is simpler for this use case.

---

**Question 8:**
A company publishes 50,000 messages per second to an SNS topic. Some subscribers are slower than others. What should the architect do to ensure no subscriber misses messages?

A) Increase the SNS topic throughput limit
B) Subscribe SQS queues to the SNS topic instead of direct Lambda/HTTP endpoints
C) Enable SNS message batching
D) Create multiple SNS topics and split the load

**Answer: B**
SQS queues act as buffers between SNS and consumers. If a consumer is slow, messages accumulate in its SQS queue without being lost. Direct Lambda or HTTP subscriptions may drop messages if the endpoint cannot keep up with the publishing rate.

---

**Question 9:**
A company wants to encrypt all messages published to their SNS topic at rest. They need to use their own encryption key for compliance reasons. How should they configure this?

A) Enable SSE-SNS encryption on the topic
B) Enable SSE-KMS encryption on the topic with a customer-managed CMK
C) Encrypt messages client-side before publishing
D) Use a VPC endpoint for SNS to ensure encryption

**Answer: B**
SNS supports server-side encryption (SSE) using AWS KMS. For compliance requirements that mandate customer-managed keys, a customer-managed CMK should be used. This provides encryption at rest with full key control and audit capability.

---

**Question 10:**
A company publishes structured JSON messages to an SNS topic. Different subscribers need different subsets of the data. Some need only error events, others need all events. What is the MOST efficient approach?

A) Create separate SNS topics for each event type
B) Use message attributes and subscription filter policies
C) Have each subscriber parse and discard irrelevant messages
D) Use Lambda to route messages to different topics

**Answer: B**
SNS subscription filter policies allow filtering based on message attributes. Publishers add attributes (e.g., eventType: "error") and each subscriber defines a filter policy matching only the attributes they need. This is the most efficient and cost-effective approach.

---

## 3. Amazon Kinesis Data Streams

### Conceitos
- Ingestao e processamento de dados em **streaming em tempo real**
- **Shards** - unidade de capacidade
  - 1 MB/s de entrada (1.000 records/s)
  - 2 MB/s de saida
- **Partition Key** - determina em qual shard o record vai
- **Sequence Number** - identificador unico por record

### Capacity Modes
- **Provisioned Mode** - voce escolhe o numero de shards
  - Paga por shard-hora provisionado
  - Pode usar UpdateShardCount para re-shard
- **On-Demand Mode** - auto scaling automatico
  - Sem gerenciamento de capacidade
  - Paga por stream-hora + volume de dados (GB)
  - Ate 200 MB/s de escrita e 400 MB/s de leitura

### Producers e Consumers
- **Producers** - Kinesis Agent, SDK, KPL (Kinesis Producer Library)
- **Consumers:**
  - **Shared (Standard)** - 2 MB/s por shard compartilhado entre consumers (pull model)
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
| Throughput | Provisionado (shards) ou On-Demand | Ilimitado (Standard) |

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon Kinesis Data Streams Overview](https://docs.aws.amazon.com/streams/latest/dev/introduction.html)
- [Kinesis Data Streams Capacity Modes](https://docs.aws.amazon.com/streams/latest/dev/how-do-i-size-a-stream.html)
- [Kinesis Enhanced Fan-Out](https://docs.aws.amazon.com/streams/latest/dev/enhanced-consumers.html)
- [Kinesis Client Library (KCL)](https://docs.aws.amazon.com/streams/latest/dev/shared-throughput-kcl-consumers.html)

### Practice Questions - Kinesis Data Streams

**Question 1:**
A real-time analytics application needs to ingest clickstream data from millions of users. The data must be available for replay and must be processed by multiple consumer applications simultaneously. Which service should be used?

A) Amazon SQS Standard
B) Amazon SQS FIFO
C) Amazon Kinesis Data Streams
D) Amazon Data Firehose

**Answer: C**
Kinesis Data Streams supports real-time ingestion, data replay (retention up to 365 days), and multiple consumers reading the same data simultaneously. SQS doesn't support replay, and Firehose doesn't store data for replay.

---

**Question 2:**
A company uses Kinesis Data Streams with 4 shards. They have 3 consumer applications, and each needs the full stream throughput. Currently, consumers are experiencing throttling. What should they do?

A) Increase the number of shards to 12
B) Enable Enhanced Fan-Out for each consumer
C) Switch to SQS for better throughput
D) Reduce the number of consumer applications

**Answer: B**
Enhanced Fan-Out provides 2 MB/s per shard per consumer (push model), instead of sharing the 2 MB/s per shard among all consumers. This eliminates throttling when multiple consumers need full throughput from the same stream.

---

**Question 3:**
A company wants to use Kinesis Data Streams but does not want to manage shard capacity. They need the stream to automatically handle variable traffic patterns. Which capacity mode should they use?

A) Provisioned mode with Auto Scaling
B) On-Demand mode
C) Provisioned mode with manual resharding
D) Standard mode with CloudWatch alarms

**Answer: B**
Kinesis Data Streams On-Demand mode automatically manages capacity, scaling up and down based on traffic patterns. There is no need to provision or manage shards manually.

---

**Question 4:**
A Kinesis Data Stream has 6 shards. A KCL application is running on 4 EC2 instances. What happens if one instance fails?

A) The remaining 3 instances will redistribute the 6 shards among themselves
B) A new instance will be automatically launched to replace the failed one
C) Processing will stop until the failed instance is restored
D) Only the shards assigned to the failed instance will stop processing

**Answer: A**
KCL automatically rebalances shard processing among available workers. If one instance fails, the remaining instances will take over the orphaned shards. Each instance may process multiple shards, but a shard is only processed by one instance at a time.

---

**Question 5:**
A company needs to retain streaming data in Kinesis for 90 days for compliance purposes. The stream receives 500 MB/s of data. What is the primary cost concern?

A) Number of shards provisioned
B) Extended data retention storage costs
C) Number of GetRecords API calls
D) Enhanced Fan-Out subscription costs

**Answer: B**
Extended retention (beyond 24 hours) incurs additional storage costs that are proportional to the data volume retained. At 500 MB/s for 90 days, the storage costs would be very significant and likely the primary cost driver.

---

**Question 6:**
A company is choosing between Kinesis Data Streams and SQS for a new event processing system. Events must be processed in order by a single consumer, and the consumer must be able to re-read events if processing fails. Which service should they choose?

A) SQS Standard Queue
B) SQS FIFO Queue
C) Kinesis Data Streams
D) Amazon Data Firehose

**Answer: C**
Kinesis Data Streams provides ordering within a shard (via partition key) and supports data replay since data is retained in the stream and not deleted after consumption. SQS FIFO provides ordering but messages are deleted after successful processing and cannot be replayed.

---

**Question 7:**
A Kinesis Data Stream uses a partition key based on user ID. The company notices that one shard is receiving significantly more data than others, causing a "hot shard" problem. What is the BEST solution?

A) Add more shards to the stream
B) Use a more random partition key or add a random suffix to the user ID
C) Enable Enhanced Fan-Out
D) Switch to On-Demand capacity mode

**Answer: B**
Hot shards occur when partition keys are not evenly distributed. Using a more random partition key (or adding a random suffix) ensures data is distributed more evenly across shards. Simply adding shards may not solve the problem if the same partition keys keep routing to the same shard.

---

**Question 8:**
A company processes IoT sensor data using Kinesis Data Streams. They need a consumer that reads from the stream and writes aggregated results to DynamoDB. The consumer must handle shard splits and merges automatically. What should they use?

A) AWS Lambda with Kinesis trigger
B) Kinesis Client Library (KCL) on EC2
C) Direct SDK calls with GetRecords API
D) Amazon Data Firehose

**Answer: B**
KCL automatically handles shard splits, merges, and load balancing across multiple workers. It maintains checkpoints in DynamoDB and is designed for complex, long-running consumer applications. Lambda works for simpler consumers but KCL is better for aggregation across shards.

---

**Question 9:**
A real-time dashboard application reads from a Kinesis Data Stream. The dashboard needs to receive data with the lowest possible latency. Which consumer type should be used?

A) Shared throughput consumer with GetRecords
B) Enhanced Fan-Out consumer with SubscribeToShard
C) Kinesis Data Firehose consumer
D) Lambda consumer with batch window

**Answer: B**
Enhanced Fan-Out uses SubscribeToShard with HTTP/2 push, providing ~70ms latency compared to ~200ms+ for shared consumers using GetRecords (pull). This is the lowest latency option for Kinesis consumers.

---

**Question 10:**
A company is migrating from Apache Kafka to AWS. They need a streaming service that is fully managed by AWS and integrates natively with Lambda, Kinesis Data Firehose, and other AWS services. Which service should they choose?

A) Amazon MSK
B) Amazon Kinesis Data Streams
C) Amazon SQS
D) Amazon MQ with RabbitMQ

**Answer: B**
Kinesis Data Streams is the AWS-native streaming service that integrates deeply with Lambda, Firehose, and other AWS services. While MSK is also managed, it's better suited when Kafka compatibility is specifically required. Kinesis is the preferred choice for new AWS-native architectures.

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

### Fontes (Sources)
- Kinesis Data Streams
- Amazon MSK
- Direct PUT via SDK/Agent
- CloudWatch Logs, AWS IoT, SNS

### Transformacao de Dados
- Pode invocar **Lambda** para transformar dados antes da entrega
- Exemplo: converter formato, filtrar, enriquecer dados

### Buffering
- **Buffer Size** - acumula ate X MB antes de entregar (1-128 MB)
- **Buffer Interval** - entrega a cada X segundos (60-900 segundos)
- O que atingir primeiro dispara a entrega

### Formato de Dados
- Pode converter formato usando Apache Parquet ou Apache ORC (via AWS Glue schema)
- Ideal para otimizar custos de armazenamento em S3 e queries no Athena

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon Data Firehose Overview](https://docs.aws.amazon.com/firehose/latest/dev/what-is-this-service.html)
- [Firehose Destinations](https://docs.aws.amazon.com/firehose/latest/dev/create-destination.html)
- [Firehose Data Transformation](https://docs.aws.amazon.com/firehose/latest/dev/data-transformation.html)
- [Firehose Buffering](https://docs.aws.amazon.com/firehose/latest/dev/basic-deliver.html)

### Practice Questions - Amazon Data Firehose

**Question 1:**
A company needs to load streaming data into Amazon S3 for later analysis. The data should be delivered in near-real-time with optional transformation. Which service should they use?

A) Kinesis Data Streams
B) Amazon Data Firehose
C) Amazon SQS
D) AWS Step Functions

**Answer: B**
Amazon Data Firehose is designed for near-real-time delivery of streaming data to destinations like S3. It supports data transformation via Lambda and handles buffering automatically. It's fully managed with no infrastructure to manage.

---

**Question 2:**
A company wants to load streaming log data into Amazon Redshift for analytics. Which approach should they use with Amazon Data Firehose?

A) Configure Firehose to deliver directly to Redshift via JDBC
B) Configure Firehose to deliver to S3, then Firehose issues a COPY command to Redshift
C) Configure Firehose to deliver to Redshift via Kinesis Data Streams
D) Use Lambda to read from Firehose and insert into Redshift

**Answer: B**
Firehose delivers data to Redshift by first writing to an intermediate S3 bucket, then issuing a COPY command to load the data into Redshift. This is the built-in mechanism for Redshift delivery.

---

**Question 3:**
A data engineering team receives JSON log data via Firehose and wants to optimize S3 storage costs and Athena query performance. What feature should they enable?

A) S3 Intelligent-Tiering on the destination bucket
B) Firehose data format conversion to Apache Parquet
C) Firehose data compression with GZIP
D) S3 Lifecycle policies to transition to Glacier

**Answer: B**
Firehose can convert JSON data to columnar formats like Apache Parquet or ORC using a schema from AWS Glue. Columnar formats significantly reduce storage costs and improve Athena query performance compared to raw JSON.

---

**Question 4:**
An IoT application sends sensor data to Firehose. The team needs to filter out invalid readings and enrich the data with device metadata before storing in S3. How should they implement this?

A) Use Firehose built-in data filtering
B) Configure a Lambda transformation function in the Firehose delivery stream
C) Process the data in Kinesis Data Streams before Firehose
D) Use S3 Event Notifications to trigger a post-processing Lambda

**Answer: B**
Firehose supports Lambda-based data transformation. The Lambda function receives records, can filter invalid readings, enrich data with metadata, and return transformed records for delivery to S3.

---

**Question 5:**
A company sends 10 GB/hour of streaming data through Firehose to S3. They notice files are very small (many small files problem). What should they adjust?

A) Decrease the buffer interval to create files more frequently
B) Increase the buffer size to accumulate more data before delivery
C) Enable S3 multipart upload
D) Switch to Kinesis Data Streams for larger file writes

**Answer: B**
Increasing the buffer size (up to 128 MB) causes Firehose to accumulate more data before writing to S3, resulting in fewer, larger files. This helps mitigate the "small files problem" that impacts query performance.

---

**Question 6:**
A Firehose delivery stream is receiving data from Kinesis Data Streams. Some records fail Lambda transformation. What happens to the failed records?

A) Failed records are dropped permanently
B) Failed records are delivered to an error S3 prefix in the destination bucket
C) The entire delivery is retried
D) Firehose stops processing until the error is resolved

**Answer: B**
When Lambda transformation fails for some records, Firehose delivers the failed records to a separate error prefix (processing-failed/) in the destination S3 bucket. Successfully transformed records continue to be delivered normally.

---

**Question 7:**
A company needs to deliver streaming data to both S3 and OpenSearch simultaneously. How should they architect this with Firehose?

A) Create one Firehose stream with two destinations
B) Create two separate Firehose streams, one for each destination
C) Send data to Kinesis Data Streams, then fan out to two Firehose streams
D) Configure Firehose backup to S3 while delivering to OpenSearch

**Answer: C**
A single Firehose stream can only deliver to one primary destination. To deliver to both S3 and OpenSearch, use Kinesis Data Streams as the source and create two Firehose streams reading from it. Alternatively, option D works if S3 is used only as a backup, but for both as primary destinations, option C is correct.

---

**Question 8:**
What is the MINIMUM latency for data delivery with Amazon Data Firehose?

A) Real-time (milliseconds)
B) 10 seconds
C) 60 seconds
D) 5 minutes

**Answer: C**
Amazon Data Firehose has a minimum buffer interval of 60 seconds. This means data delivery is near-real-time with a minimum latency of approximately 60 seconds. For true real-time processing, Kinesis Data Streams should be used instead.

---

**Question 9:**
A company wants to archive all raw data to S3 while also delivering transformed data to OpenSearch via Firehose. How should they configure this?

A) Create two separate delivery streams
B) Enable source record backup on the Firehose delivery stream
C) Use Lambda to write raw data to S3 separately
D) Configure S3 as both source and destination

**Answer: B**
Firehose supports source record backup, which saves a copy of the original (untransformed) records to a separate S3 prefix while delivering the transformed records to the primary destination (e.g., OpenSearch).

---

**Question 10:**
A security team needs to encrypt data at rest in a Firehose delivery stream and the destination S3 bucket. Which combination of encryption should they use?

A) Firehose SSE-KMS encryption and S3 default encryption with SSE-S3
B) Client-side encryption before sending to Firehose
C) Only S3 encryption is needed since Firehose is a transit service
D) Firehose SSE-KMS encryption and S3 SSE-KMS with a customer-managed key

**Answer: D**
For comprehensive encryption, enable SSE-KMS on the Firehose delivery stream to encrypt data in transit within Firehose, and configure the destination S3 bucket with SSE-KMS using a customer-managed key for encryption at rest. This provides end-to-end encryption with auditable keys.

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

### Recursos
- **Checkpointing** - salva estado da aplicacao automaticamente
- **Snapshots** - backup manual do estado da aplicacao
- **Parallel execution** - escalabilidade automatica
- **Integracao com Glue Schema Registry** - gerenciamento de schemas

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon Managed Service for Apache Flink Overview](https://docs.aws.amazon.com/managed-flink/latest/java/what-is.html)
- [Flink SQL Reference](https://docs.aws.amazon.com/managed-flink/latest/java/how-sql.html)
- [Flink Application Components](https://docs.aws.amazon.com/managed-flink/latest/java/how-it-works.html)

### Practice Questions - Amazon Managed Service for Apache Flink

**Question 1:**
A data engineering team needs to process streaming data from Kinesis Data Streams using SQL queries in real-time to detect anomalies. Which service should they use?

A) Amazon Athena
B) Amazon Redshift Streaming Ingestion
C) Amazon Managed Service for Apache Flink
D) Amazon Data Firehose with Lambda transformation

**Answer: C**
Amazon Managed Service for Apache Flink supports real-time SQL queries on streaming data from Kinesis Data Streams and MSK. It's designed for real-time analytics, anomaly detection, and complex event processing.

---

**Question 2:**
A company needs to compute a running 5-minute average of sensor readings from an IoT data stream and alert when the average exceeds a threshold. Which service is BEST suited for this windowed aggregation?

A) Amazon Data Firehose with Lambda
B) Amazon Managed Service for Apache Flink
C) AWS Lambda consuming from Kinesis
D) Amazon CloudWatch Metrics

**Answer: B**
Apache Flink natively supports windowed aggregations (tumbling, sliding, session windows) and complex event processing. It can compute running averages over time windows and trigger alerts, which is its core strength compared to simpler Lambda-based processing.

---

**Question 3:**
A company uses Amazon Managed Service for Apache Flink to process a Kinesis Data Stream. The Flink application crashes and restarts. How does it resume processing from where it left off?

A) It starts reading from the latest record in the stream
B) It uses Flink checkpointing to restore the application state
C) It reads all data from the beginning of the stream retention period
D) A manual snapshot must be restored by an administrator

**Answer: B**
Apache Flink uses automatic checkpointing to periodically save application state. When the application restarts, it resumes from the last successful checkpoint, ensuring exactly-once processing semantics and no data loss.

---

**Question 4:**
A company needs to join two real-time data streams (orders and payments) and write the joined results to S3. Which approach is MOST appropriate?

A) Use two Lambda functions and DynamoDB to correlate streams
B) Use Amazon Managed Service for Apache Flink to join the streams
C) Use Amazon Data Firehose to merge the streams
D) Use SQS to queue both streams and join in a consumer

**Answer: B**
Apache Flink supports stream-to-stream joins, including temporal joins and windowed joins. This is a core capability for correlating events from multiple streams in real-time.

---

**Question 5:**
Which of the following are valid sources for Amazon Managed Service for Apache Flink? (Select TWO)

A) Amazon SQS
B) Amazon Kinesis Data Streams
C) Amazon S3
D) Amazon MSK (Managed Streaming for Apache Kafka)
E) Amazon Data Firehose

**Answer: B, D**
Amazon Managed Service for Apache Flink supports Kinesis Data Streams and Amazon MSK as streaming sources. SQS and Firehose are not supported as Flink sources. S3 can be used for reference data but not as a primary streaming source.

---

**Question 6:**
A company is deciding between using Lambda with Kinesis triggers and Amazon Managed Service for Apache Flink. The application requires maintaining state across events, windowed aggregations, and exactly-once processing. Which should they choose?

A) Lambda with Kinesis triggers because it's simpler
B) Amazon Managed Service for Apache Flink because it natively supports stateful processing
C) Either service works equally well for this use case
D) Lambda with DynamoDB for state management

**Answer: B**
Apache Flink is designed for stateful stream processing with built-in support for state management, windowed aggregations, and exactly-once semantics. Lambda is stateless and would require external state management, making Flink the better choice for complex stateful processing.

---

**Question 7:**
A Flink application on Amazon Managed Service for Apache Flink needs to be updated with new processing logic. The team wants to ensure no data is lost during the update. What should they do?

A) Stop the application and start a new one
B) Take a Flink snapshot before stopping, then start the new version from the snapshot
C) Deploy the new version alongside the old one
D) Use a rolling update strategy

**Answer: B**
Taking a Flink snapshot (savepoint) captures the complete application state. The new version can be started from this snapshot, resuming processing exactly where the old version stopped, ensuring no data loss.

---

**Question 8:**
A company processes streaming data from MSK using Apache Flink. They need to write aggregated results to both DynamoDB and S3. How should they configure the Flink application output?

A) Create two separate Flink applications
B) Configure multiple sinks in the Flink application
C) Use Firehose as an intermediate step
D) Write to DynamoDB and use DynamoDB Streams to S3

**Answer: B**
Apache Flink supports multiple sinks (outputs) within a single application. The processed data can be written to both DynamoDB and S3 simultaneously from the same Flink application.

---

**Question 9:**
Which programming languages are supported for developing applications on Amazon Managed Service for Apache Flink?

A) Java and Python only
B) Java, Scala, and Python
C) Java, Scala, Python, and SQL
D) Only SQL

**Answer: C**
Amazon Managed Service for Apache Flink supports applications written in Java, Scala, Python, and SQL (Flink SQL). SQL is the simplest option for common streaming analytics queries.

---

**Question 10:**
A company wants to detect fraudulent transactions in real-time by analyzing patterns across a 10-minute sliding window. The system receives 100,000 events per second from Kinesis. Which service combination is BEST?

A) Kinesis Data Streams -> Lambda -> DynamoDB
B) Kinesis Data Streams -> Amazon Managed Service for Apache Flink -> SNS
C) Kinesis Data Streams -> Firehose -> S3 -> Athena
D) SQS -> Lambda -> CloudWatch

**Answer: B**
Apache Flink excels at sliding window computations over high-throughput streams. It can process 100K events/sec with complex pattern detection and send alerts via SNS. Lambda would struggle with stateful windowed aggregations at this scale.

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
| **Map** | Itera sobre array (loop) - suporta Distributed Map para grandes datasets |
| **Pass** | Passa input para output (transformacao) |
| **Succeed** | Finaliza com sucesso |
| **Fail** | Finaliza com erro |

### Integracoes
- **Optimized integrations** - 200+ servicos AWS (Lambda, ECS, DynamoDB, SQS, SNS, etc.)
- **SDK integrations** - qualquer API AWS
- **Activity Tasks** - workers externos poll por tarefas
- **Callback pattern** - pausa execucao e aguarda callback (ex: aprovacao humana)

### Error Handling
- **Retry** - configura retries com backoff exponencial
- **Catch** - captura erros e redireciona para estado de fallback
- **Timeout** - define timeout por estado ou para o workflow inteiro

### 📖 Leitura Recomendada - Documentacao Oficial

- [AWS Step Functions Overview](https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html)
- [Standard vs Express Workflows](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-standard-vs-express.html)
- [Step Functions Error Handling](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html)
- [Step Functions Service Integrations](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-service-integrations.html)

### Practice Questions - Step Functions

**Question 1:**
An e-commerce application needs a workflow to handle order processing: validate payment, update inventory, send confirmation email, and ship order. Some steps run in parallel, and the workflow must handle failures gracefully. Which service is BEST?

A) SQS with multiple queues chained via Lambda
B) SNS with Lambda subscribers for each step
C) AWS Step Functions with Parallel and Task states
D) EventBridge with ordered rules

**Answer: C**
Step Functions provides visual workflow orchestration with support for parallel execution (Parallel state), error handling (Retry/Catch), and conditional branching (Choice state). It's ideal for multi-step business processes like order processing.

---

**Question 2:**
A company uses Step Functions to orchestrate a data processing pipeline. One step requires human approval before proceeding. How should this be implemented?

A) Use a Wait state with a long timeout
B) Use the callback pattern with a Task state and a task token
C) Use a Lambda function that polls for approval
D) Use an Activity task that sends an email

**Answer: B**
The callback pattern (waitForTaskToken) pauses the workflow and generates a task token. The token is sent to the approver (via email, SNS, etc.), who approves/rejects by calling SendTaskSuccess/SendTaskFailure with the token. This is the native Step Functions approach for human approval.

---

**Question 3:**
A company needs to process 10 million S3 objects through a Step Functions workflow. Each object requires a Lambda invocation. What Step Functions feature should they use?

A) Map state with inline mode
B) Distributed Map state
C) Parallel state with 10 million branches
D) Multiple sequential Step Functions executions

**Answer: B**
Distributed Map state is designed for processing large-scale datasets (millions of items). It can read items from S3 and execute child workflows in parallel at high concurrency, unlike inline Map which is limited in scale.

---

**Question 4:**
A Step Functions workflow calls a Lambda function that occasionally fails with a timeout error. The architect wants to retry up to 3 times with exponential backoff before routing to an error handler. How should this be configured?

A) Configure retry logic inside the Lambda function
B) Configure a Retry field with maxAttempts: 3 and a Catch field on the Task state
C) Use a Choice state to check for errors after each Task
D) Use CloudWatch Alarms to detect failures and restart the workflow

**Answer: B**
Step Functions Task states support Retry (with configurable maxAttempts, backoffRate, and interval) and Catch (to route to fallback states). This is the native, declarative way to handle transient errors without custom retry logic.

---

**Question 5:**
A company runs a high-frequency IoT data processing workflow that executes 50,000 times per second and each execution completes in under 2 seconds. Which Step Functions workflow type should they use?

A) Standard Workflow
B) Express Workflow (Asynchronous)
C) Express Workflow (Synchronous)
D) Standard Workflow with parallel execution

**Answer: B**
Express Workflows support up to 100,000 execution starts per second and are designed for high-volume, short-duration (up to 5 minutes) workloads. Asynchronous Express is ideal for fire-and-forget IoT processing. Standard Workflows max out at 25,000 starts/s.

---

**Question 6:**
A workflow orchestrates a video processing pipeline. Step 1 transcodes the video (takes 2 hours), Step 2 generates thumbnails (5 min), and Step 3 updates the database (1 second). Which workflow type is required?

A) Express Workflow (Synchronous)
B) Express Workflow (Asynchronous)
C) Standard Workflow
D) Either Standard or Express

**Answer: C**
Standard Workflows support execution durations up to 1 year. Since the transcoding step takes 2 hours, which exceeds the Express Workflow limit of 5 minutes, a Standard Workflow is required.

---

**Question 7:**
A Step Functions workflow integrates with an ECS task. The workflow should wait for the ECS task to complete before proceeding to the next step. Which integration pattern should be used?

A) Request-Response (fire and forget)
B) Run a Job (.sync) - wait for completion
C) Wait for Callback (waitForTaskToken)
D) Activity task

**Answer: B**
The .sync integration pattern (Run a Job) causes Step Functions to wait for the ECS task to complete before transitioning to the next state. This is the appropriate pattern for long-running tasks where you need to wait for completion.

---

**Question 8:**
A company wants to use Step Functions to orchestrate microservices. They need the pricing to be based on the number of requests rather than state transitions because the workflow has many states. Which option is most cost-effective?

A) Standard Workflow with fewer states
B) Express Workflow (priced per execution and duration)
C) Lambda orchestration instead of Step Functions
D) Standard Workflow with consolidation of states

**Answer: B**
Express Workflows are priced per execution and duration, not per state transition. For workflows with many state transitions, Express Workflows can be more cost-effective than Standard Workflows (which charge per state transition).

---

**Question 9:**
A Step Functions workflow needs to call 3 independent microservices simultaneously and wait for all 3 to complete before aggregating results. Which state type should be used?

A) Map state
B) Parallel state
C) Choice state
D) Three sequential Task states

**Answer: B**
The Parallel state executes multiple branches simultaneously and waits for all branches to complete before proceeding. It's designed for running independent tasks concurrently and aggregating their outputs.

---

**Question 10:**
A company is deciding between Step Functions and SQS for orchestrating a multi-step order processing workflow. The workflow requires conditional logic, error handling with retries, and a visual audit trail. Which should they choose?

A) SQS with Dead-Letter Queues for error handling
B) Step Functions for native workflow orchestration capabilities
C) Both SQS and Step Functions together
D) Lambda with custom orchestration logic

**Answer: B**
Step Functions provides native support for conditional logic (Choice state), error handling with retries (Retry/Catch), parallel execution, and a visual execution history for auditing. SQS is a messaging service, not an orchestration service, and would require custom logic for workflow control.

---

## 7. Amazon MQ, AppSync, e MSK

### Amazon MQ

#### Caracteristicas
- Message broker **gerenciado** para Apache ActiveMQ e RabbitMQ
- Suporta protocolos abertos: AMQP, MQTT, OpenWire, STOMP
- Ideal para **migrar** brokers on-premises para AWS

#### Quando usar Amazon MQ vs SQS/SNS
- **Amazon MQ** - quando a aplicacao ja usa protocolos abertos e precisa migrar com minimas mudancas
- **SQS/SNS** - para novas aplicacoes cloud-native (mais escalavel, serverless)

#### Deployment
- **Single-instance** - dev/test
- **Active/Standby** - producao (Multi-AZ failover com EFS para ActiveMQ, EBS para RabbitMQ)
- **Cluster (RabbitMQ)** - alta disponibilidade com multiplos nos

### AWS AppSync

#### Caracteristicas
- API **GraphQL** gerenciada
- Real-time com **WebSocket subscriptions**
- Offline sync para mobile
- **Caching** - AppSync caching para melhorar performance
- **Pipeline Resolvers** - encadeia multiplas operacoes em uma unica query

#### Data Sources
- DynamoDB, Aurora, Lambda, HTTP endpoints, OpenSearch, RDS
- **Resolvers** - conectam campos GraphQL a data sources

#### Casos de Uso
- APIs mobile/web com dados em tempo real
- Agregacao de dados de multiplas fontes em uma unica API
- Aplicacoes colaborativas (chat, dashboards)

### Amazon MSK (Managed Streaming for Apache Kafka)

#### Caracteristicas
- Apache Kafka **gerenciado** pela AWS
- Plenamente compativel com Kafka open-source
- Alta disponibilidade (Multi-AZ)

#### Componentes
- **Broker Nodes** - armazenam e servem dados
- **ZooKeeper Nodes** - gerenciados pela AWS (ou KRaft mode)
- **Kafka Connect** - integracoes com fontes/destinos
- **Kafka Streams** - processamento de streams

#### MSK Serverless
- Sem gerenciar capacidade de brokers
- Auto scaling automatico
- Paga por uso

#### MSK vs Kinesis Data Streams

| Aspecto | MSK | Kinesis |
|---------|-----|---------|
| Protocolo | Apache Kafka | Proprietary AWS API |
| Retencao | Ilimitada (disco) | 1-365 dias |
| Consumers | Kafka consumers | KCL, Lambda, SDK |
| Gerenciamento | Voce gerencia mais | AWS gerencia mais |
| Caso de uso | Ja usa Kafka | Novo projeto AWS-native |

### 📖 Leitura Recomendada - Documentacao Oficial

- [Amazon MQ Overview](https://docs.aws.amazon.com/amazon-mq/latest/developer-guide/welcome.html)
- [Amazon MQ Broker Architecture](https://docs.aws.amazon.com/amazon-mq/latest/developer-guide/amazon-mq-broker-architecture.html)
- [AWS AppSync Overview](https://docs.aws.amazon.com/appsync/latest/devguide/what-is-appsync.html)
- [Amazon MSK Overview](https://docs.aws.amazon.com/msk/latest/developerguide/what-is-msk.html)
- [Amazon MSK Serverless](https://docs.aws.amazon.com/msk/latest/developerguide/serverless.html)

### Practice Questions - Amazon MQ, AppSync, and MSK

**Question 1:**
A company is migrating an application from on-premises that currently uses RabbitMQ for messaging. They want minimal code changes during migration. Which AWS service should they use?

A) Amazon SQS
B) Amazon SNS
C) Amazon MQ
D) Amazon MSK

**Answer: C**
Amazon MQ is a managed service for Apache ActiveMQ and RabbitMQ. It supports open standard protocols (AMQP, MQTT, etc.), allowing migration with minimal code changes. SQS/SNS use proprietary AWS APIs that would require application changes.

---

**Question 2:**
A company needs a managed GraphQL API that provides real-time updates to a mobile application when data changes. The app also needs to work offline and sync when connectivity is restored. Which service should they use?

A) Amazon API Gateway WebSocket API
B) AWS AppSync
C) Amazon SNS with mobile push
D) Amazon EventBridge

**Answer: B**
AWS AppSync provides managed GraphQL APIs with built-in real-time subscriptions via WebSocket and offline data synchronization for mobile applications. This combination of features is unique to AppSync.

---

**Question 3:**
A company runs Apache Kafka on-premises and wants to migrate to AWS with minimal changes to their existing Kafka producers and consumers. Which service should they use?

A) Amazon Kinesis Data Streams
B) Amazon SQS FIFO
C) Amazon MSK
D) Amazon Data Firehose

**Answer: C**
Amazon MSK is fully compatible with Apache Kafka APIs. Existing Kafka producers and consumers can connect to MSK with minimal configuration changes (just updating broker endpoints).

---

**Question 4:**
A company uses Amazon MQ with ActiveMQ for production workloads. They need high availability with automatic failover. Which deployment mode should they use?

A) Single-instance broker
B) Active/Standby deployment across two AZs
C) Network of brokers in a single AZ
D) Cluster deployment with three brokers

**Answer: B**
Amazon MQ Active/Standby deployment runs brokers in two Availability Zones with shared storage (EFS for ActiveMQ). If the active broker fails, the standby broker takes over automatically.

---

**Question 5:**
A mobile application needs to aggregate data from DynamoDB, a REST API, and Aurora Serverless into a single query response. Which service provides the MOST efficient solution?

A) API Gateway with Lambda integration
B) AWS AppSync with multiple data source resolvers
C) CloudFront with Lambda@Edge
D) Application Load Balancer with target groups

**Answer: B**
AppSync supports multiple data sources (DynamoDB, HTTP, Aurora, Lambda) and can resolve different fields of a GraphQL query from different data sources in a single request using resolvers.

---

**Question 6:**
A company needs to choose between Amazon MSK and Amazon Kinesis Data Streams for a new streaming application. The application will be built using AWS-native services and does not have existing Kafka dependencies. Which service is recommended?

A) Amazon MSK because it offers unlimited retention
B) Amazon Kinesis Data Streams because it integrates natively with AWS services
C) Amazon MSK Serverless because it requires no management
D) Either service is equally suitable

**Answer: B**
For new AWS-native applications without existing Kafka dependencies, Kinesis Data Streams is recommended because of its deeper integration with AWS services (Lambda triggers, Firehose, analytics services) and simpler operational model.

---

**Question 7:**
A company uses Amazon MSK and wants to automatically scale their Kafka cluster based on storage usage. Which MSK feature should they use?

A) MSK Auto Scaling for broker count
B) MSK Auto Scaling for storage
C) MSK Serverless
D) Manual storage increase via the console

**Answer: B**
Amazon MSK supports automatic storage scaling. When enabled, MSK monitors storage utilization and automatically increases broker storage when a threshold is reached, preventing storage-full scenarios.

---

**Question 8:**
An architect is designing a messaging system for a new cloud-native application. The application needs a simple queue with at-least-once delivery and the highest possible throughput. There are no requirements for open messaging protocols. Which service should they choose?

A) Amazon MQ with ActiveMQ
B) Amazon MQ with RabbitMQ
C) Amazon SQS Standard Queue
D) Amazon MSK

**Answer: C**
For new cloud-native applications without requirements for open protocols, SQS Standard Queue provides the highest throughput (virtually unlimited), is fully serverless, and requires no infrastructure management. Amazon MQ is only recommended when open protocol compatibility is required.

---

**Question 9:**
A company wants to use MSK Connect to stream data from their MSK cluster to Amazon S3. What is MSK Connect?

A) A VPN connection between MSK and on-premises
B) A managed Kafka Connect service for running connectors
C) A direct integration between MSK and S3
D) A networking feature to connect MSK to VPCs

**Answer: B**
MSK Connect is a managed service for running Apache Kafka Connect connectors. It allows you to deploy source and sink connectors to stream data between MSK and external systems like S3, databases, and search services.

---

**Question 10:**
A company has an AppSync GraphQL API that experiences high read traffic on certain queries. Query results don't change frequently. How can they improve performance and reduce backend load?

A) Increase the Lambda function concurrency for resolvers
B) Enable AppSync caching with an appropriate TTL
C) Use CloudFront in front of the AppSync endpoint
D) Enable DynamoDB DAX for the DynamoDB data source

**Answer: B**
AppSync has built-in server-side caching that can cache resolver responses with configurable TTL. This reduces backend load and improves response times for frequently accessed, relatively static data.

---
