# Fase 1: Comunicacao

> Se dois servicos precisam trocar informacao e voce nao pensou em como, voce acabou de criar
> um acoplamento invisivel que vai te acordar de madrugada quando um deles ficar lento.

---

## Menu da fase

| Bloco | Topicos |
|---|---|
| **Contexto** | [O que voce vai aprender](#o-que-voce-vai-aprender) · [Por que isso importa para SRE/Platform](#por-que-isso-importa-para-sreplatform) · [Como ler esta fase](#como-ler-esta-fase) |
| **Modelos de comunicacao** | [Comunicacao Sincrona](#comunicacao-sincrona) · [Protocolos](#protocolos) · [Circuit Breaker](#circuit-breaker-a-protecao-contra-cascading-failure) · [Bulkhead](#bulkhead-isolamento-de-falhas-por-pool) · [Comunicacao Assincrona](#comunicacao-assincrona) |
| **Entrega correta** | [Limites e Quotas](#limites-e-quotas-operacionais) · [ACK](#mecanismo-de-acknowledge-ack) · [Delivery Semantics](#delivery-semantics) · [Idempotencia](#idempotencia) · [Deduplicacao](#deduplicacao) · [Ordering](#ordering-ordenacao) |
| **Filas em producao** | [Topics, Partitions e Consumer Groups](#topics-partitions-e-consumer-groups) · [Retries, Backoff e Jitter](#retries-backoff-e-jitter) · [DLQ](#dead-letter-queue-dlq) · [Poison Messages](#poison-messages) · [Backpressure](#backpressure) |
| **Pratica e dominio** | [Labs](#labs) · [Desafio da fase](#desafio-da-fase) · [Aprofundamento](#aprofundamento-nos-livros) · [Cases reais](#cases-reais-de-uso) · [Checklist](#checklist-de-competencia) |

## Cases reais por topico importante

Use estes cases como fechamento de cada bloco conceitual.

| Topico | Case real | O que observar |
|---|---|---|
| Comunicacao sincrona | [AWS Builders Library - Timeouts, retries, and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/) | Chamada remota sem timeout e retry controlado vira amplificador de falha |
| Circuit breaker e bulkhead | [Netflix Hystrix - How it Works](https://github.com/Netflix/Hystrix/wiki/How-it-Works) | Dependencias lentas precisam falhar rapido e consumir recursos isolados |
| Comunicacao assincrona | [Amazon SQS - Dead-letter queues](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html) | Fila exige ACK, retry, DLQ e tratamento de poison messages |
| Delivery semantics e ordering | [Kafka Docs - Message delivery semantics](https://kafka.apache.org/documentation/#semantics) | Exactly-once depende de idempotencia, transacao e configuracao correta |
| Backpressure | [Reactive Streams specification](https://www.reactive-streams.org/) | Produtor precisa respeitar capacidade real do consumidor |

---

## O que voce vai aprender

- comunicacao sincrona vs assincrona
- HTTP/REST, gRPC e GraphQL
- HTTP/1.1 vs HTTP/2 vs HTTP/3
- filas, pub/sub e streaming
- ordering e delivery semantics
- idempotencia e deduplicacao
- retries, backoff e jitter
- backpressure

## Por que isso importa para SRE/Platform

A forma como servicos se comunicam determina diretamente:

- **Cascading failures**: chamada sincrona para um servico lento trava toda a cadeia
- **Throughput do sistema**: async com filas pode absorver picos sem derrubar backend
- **Resiliencia**: se o consumidor cai, a mensagem esta salva na fila ou foi perdida?
- **Complexidade operacional**: filas e streams adicionam componentes que voce precisa monitorar

A maioria dos incidentes em producao envolve comunicacao entre servicos -- timeout mal configurado, retry storm, fila crescendo sem limite, consumer lag subindo. Entender os modelos de comunicacao e seus failure modes e o que te permite operar com confianca.

---

## Como ler esta fase

Esta fase fica mais facil se voce seguir quatro perguntas, nesta ordem:

1. Como os componentes trocam informacao: chamada direta ou mensagem intermediada?
2. Como garantir que a entrega nao cause perda, duplicacao ou reordenacao indevida?
3. Como operar filas e streams quando o volume cresce e os consumidores falham?
4. Como essas escolhas mudam a fronteira entre servicos, APIs e dominios?

Se for sua primeira leitura, concentre-se primeiro em `sincrono vs assincrono`, `delivery semantics`, `idempotencia` e `backpressure`. Os detalhes de quotas, Kafka e topologias de integracao podem ser revisitados depois.

---

## Parte 1 - Escolhendo o Modelo de Comunicacao

## Comunicacao Sincrona

O emissor envia uma requisicao e **bloqueia ate receber resposta**. Se o receptor demorar, o emissor fica travado. Se o receptor cair, o emissor recebe erro.

```mermaid
flowchart TD
    subgraph Sync[Sincrona]
        Client1[Cliente] -->|request| Service1[Servico]
        Service1 -->|response| Client1
    end

    subgraph Queue[Fila / Pub-Sub]
        Producer[Produtor] --> Broker[Fila ou broker]
        Broker --> Consumer[Consumidor]
    end

    subgraph Stream[Stream]
        Producer2[Produtor] --> Topic[Topic append-only]
        Topic --> ConsumerA[Consumer group A]
        Topic --> ConsumerB[Consumer group B]
    end
```

### Protocolos

| Protocolo | Caracteristica | Quando usar |
|---|---|---|
| HTTP/REST | Ubiquo, text-based, stateless | APIs publicas, integracao entre times, CRUD simples |
| gRPC | Binary (protobuf), HTTP/2, streaming, contract-first | Comunicacao interna entre servicos, baixa latencia, schema forte |
| GraphQL | Query language, cliente decide o shape da resposta | BFF (Backend for Frontend), APIs com consumidores variados |

### HTTP/1.1 vs HTTP/2: o que muda na pratica

HTTP/1.1 abre uma conexao TCP por requisicao (ou reutiliza com keep-alive, mas processa uma requisicao de cada vez por conexao). Isso cria **head-of-line blocking**: se uma requisicao demora, as seguintes esperam.

HTTP/2 resolve com **multiplexing**: multiplas requisicoes e respostas em paralelo na mesma conexao TCP, usando streams identificados por IDs. Cada stream e independente -- uma requisicao lenta nao bloqueia as outras.

```mermaid
flowchart TD
    subgraph H1[HTTP/1.1]
        C1[Cliente] --> Conn1[Conexao TCP]
        Conn1 --> Req1[Req 1 lenta]
        Req1 --> Req2[Req 2 esperando]
        Req2 --> Req3[Req 3 esperando]
    end

    subgraph H2[HTTP/2]
        C2[Cliente] --> Conn2[Uma conexao TCP]
        Conn2 --> S1[Stream 1]
        Conn2 --> S2[Stream 2]
        Conn2 --> S3[Stream 3]
        S1 --> Server[Servidor]
        S2 --> Server
        S3 --> Server
    end
```

O gRPC usa HTTP/2 obrigatoriamente e se beneficia disso. Alem de requisicao-resposta, suporta quatro modos:
- **Unary**: uma requisicao, uma resposta (equivalente ao REST classico)
- **Server streaming**: uma requisicao, stream de respostas (ex: progresso de upload, eventos em tempo real)
- **Client streaming**: stream de requisicoes, uma resposta (ex: upload de arquivo em chunks)
- **Bidirectional streaming**: dois streams simultaneos (ex: chat, colaboracao em tempo real)

O contrato e definido em `.proto` e compilado -- ambos os lados precisam ter o mesmo schema ou a comunicacao falha. Isso e um trade-off: mais rigidez durante desenvolvimento, menos surpresas em producao.

### E o HTTP/3?

HTTP/3 leva a mesma ideia de multiplexing para cima de **QUIC sobre UDP**, reduzindo o head-of-line blocking que ainda existe no TCP. A intuicao pratica e:

- **HTTP/1.1**: fila por conexao
- **HTTP/2**: varias streams na mesma conexao TCP
- **HTTP/3**: varias streams sobre QUIC, com melhor comportamento em redes com perda

Para esta fase, o importante e entender a progressao do problema: primeiro o gargalo era a conexao por request, depois virou o gargalo do TCP sob perda. A analise detalhada de QUIC, 0-RTT e HPACK aparece na [Fase 7 - Distribuicao Global](../fase-07-distribuicao-global/README.md), onde esses protocolos passam a ser discutidos do ponto de vista de performance global e edge.

### Failure Modes

- **Timeout**: o receptor nao respondeu no tempo configurado. Se o timeout e muito curto, voce descarta respostas validas. Se e muito longo, threads ficam presas.
- **Cascading failure**: servico A chama B que chama C. C fica lento, B acumula threads esperando, A acumula threads esperando B. Tudo cai.
- **Retry storm**: sem backoff, milhares de clientes re-tentam simultaneamente no mesmo instante, amplificando a carga no servico ja degradado.

### Circuit Breaker: a protecao contra cascading failure

O circuit breaker e um padrao que **monitora falhas nas chamadas** e, quando ultrapassam um threshold, abre o circuito -- parando de fazer a chamada por um periodo.

Nesta fase, o objetivo e entender o impacto do padrao na comunicacao entre servicos. A Fase 3 retoma circuit breaker como mecanismo de tolerancia a falhas, com configuracao, fallback e metricas operacionais.

```
Estados:
  CLOSED (normal)  ->  falhas acima do threshold  ->  OPEN (bloqueando)
       ^                                                      |
       |                      timeout de reset               |
       +---- SUCCESS na chamada de teste  <--  HALF-OPEN  <--+
```

```mermaid
stateDiagram-v2
    [*] --> CLOSED
    CLOSED --> OPEN: falhas > threshold
    OPEN --> HALF_OPEN: timeout de reset
    HALF_OPEN --> CLOSED: chamada de teste ok
    HALF_OPEN --> OPEN: chamada de teste falha
    CLOSED --> CLOSED: chamadas ok
```

- **CLOSED**: chamadas passam normalmente. Falhas sao contadas.
- **OPEN**: chamadas sao rejeitadas imediatamente (fail fast), sem esperar timeout. O servico degradado tem chance de se recuperar.
- **HALF-OPEN**: apos o timeout de reset, uma chamada de teste passa. Se funcionar, volta a CLOSED. Se falhar, volta a OPEN.

O circuit breaker e implementado no cliente da chamada, nao no servidor. Em Go, bibliotecas como `gobreaker` encapsulam essa logica. Na AWS, o ALB tem health checks que fazem papel similar, mas no nivel de infraestrutura.

**Para SRE**: configure alertas quando circuitos abrirem. Um circuito aberto e sinal de que servico destino esta com problema. O circuit breaker salva o chamador -- mas o problema original ainda precisa ser investigado.

### Bulkhead: isolamento de falhas por pool

O padrao bulkhead separa recursos (thread pools, connection pools) por tipo de chamada. Se o servico de pagamento fica lento e consome todas as threads, o servico de busca nao deve ser impactado.

Aqui bulkhead aparece como protecao contra acoplamento temporal. Na Fase 3 ele volta como estrategia de reducao de blast radius.

**Sem Bulkhead**

```mermaid
flowchart LR
    Pagamentos --> Pool
    Busca --> Pool

    subgraph Pool["Thread Pool Global"]
        P1["P"]
        P2["P"]
        P3["P"]
        P4["P"]
        P5["P"]
    end

    Pool --> Resultado["Pagamentos lentos bloqueiam busca"]
```

**Com Bulkhead**

```mermaid
flowchart LR
    Pagamentos --> PoolA
    Busca --> PoolB

    subgraph PoolA["Pagamentos (Pool A)"]
        P1["P"]
        P2["P"]
        P3["P"]
    end

    subgraph PoolB["Busca (Pool B)"]
        B1["B"]
        B2["B"]
        B3["B"]
    end

    PoolA --> R1["Isolado"]
    PoolB --> R2["Busca continua OK"]
```

### Quando usar sincrono

- O cliente **precisa** da resposta para continuar (login, consulta de saldo, validacao)
- A latencia aceitavel e baixa (<100ms) e o servico destino e confiavel
- A operacao e idempotente ou voce aceita o risco de falha visivel para o usuario

### Quando evitar sincrono

- Processamento que pode levar segundos ou minutos (geracao de relatorio, encoding de video)
- Chamadas em cadeia longa (A -> B -> C -> D) -- cada hop multiplica o risco
- Operacoes onde o usuario nao precisa esperar o resultado (envio de email, notificacao)

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| SOAP vs REST vs GraphQL vs gRPC comparados | BBG | p.62 |
| Circuit Breaker Pattern em microsservicos | MSP | Circuit Breaker Pattern |
| Sync vs async com diagramas de sequencia | SDA | cap 1, p.2-4 |

---

## Comunicacao Assincrona

O emissor envia a mensagem e **segue em frente**. A mensagem fica em um intermediario (fila, topico, stream) ate ser processada pelo consumidor.

### Modelos

Existem tres modelos fundamentais de comunicacao assincrona. A escolha entre eles determina quem recebe a mensagem, por quanto tempo ela persiste, e se pode ser relida.

---

#### Fila (Queue) -- Point-to-Point

**Mecanismo**: uma mensagem entra na fila e e entregue a **exatamente um** consumidor. Depois de processada e confirmada (ACK), a mensagem desaparece. Se houver multiplos consumers, eles competem pela mensagem -- o primeiro que pegar processa.

```
Diagrama: Fila (Queue)

  Producer A ----+
                 |
  Producer B ----+---> [ FILA: msg1, msg2, msg3, msg4, msg5 ] --> Consumer A (pega msg1, msg3, msg5)
                 |                                             |
  Producer C ----+                                            +--> Consumer B (pega msg2, msg4)

  Regras:
  - msg1 vai para Consumer A OU Consumer B, nunca para os dois
  - Consumer A e B competem: quem pegar primeiro, processa
  - Mensagem processada e confirmada -> desaparece da fila
  - Consumer cai antes do ACK -> mensagem volta para a fila (reentregue)
```

**Exemplos AWS**: SQS Standard (at-least-once), SQS FIFO (exactly-once, ordenada)

**Casos de uso reais**:
- Processar pedidos de e-commerce: cada pedido deve ser processado exatamente uma vez
- Redimensionar imagens: cada imagem vai para um worker disponivel
- Enviar emails transacionais: um email por mensagem, sem duplicata
- Executar jobs em background: transcodificacao de video, geracao de PDF

**Trade-offs**:
| Vantagem | Desvantagem |
|---|---|
| Simplicidade: semantica clara, facil de operar | Sem replay: mensagem processada some |
| Escala horizontalmente so adicionando consumers | Um consumidor por mensagem: nao ha fan-out nativo |
| Retry e DLQ nativos no SQS | SQS FIFO limita throughput (3000 msg/s com batching) |
| Consumers processam em paralelo sem coordenacao | Sem retencao longa: maximo 14 dias no SQS |

---

#### Pub/Sub (Publish/Subscribe) -- Fan-out

**Mecanismo**: o producer publica em um **topico** e a mensagem e entregue a **todos os assinantes** registrados simultaneamente. O broker nao retem a mensagem -- se um assinante nao estava disponivel no momento da publicacao, ele **perde a mensagem**.

```
Diagrama: Pub/Sub

  Producer -----> [ TOPICO: "pedido.criado" ]
                          |
           +--------------+--------------+
           |              |              |
           v              v              v
     Email-Service  Analytics-Svc  Estoque-Svc
     (recebe copia) (recebe copia) (recebe copia)

  Regras:
  - Todos os assinantes recebem a mesma mensagem
  - Broker NAO retem: assinante offline perde a mensagem
  - Novos assinantes so recebem mensagens futuras
  - Falha em um assinante nao afeta os outros
```

**Exemplos AWS**: SNS (topicos), EventBridge (event bus), Google Pub/Sub

**Padrao SNS + SQS (fan-out com durabilidade)**:

Como SNS nao retem mensagens, o padrao mais robusto na AWS e combinar SNS com SQS: cada assinante tem sua propria fila SQS. O SNS entrega para as filas -- mesmo que o servico esteja fora, a mensagem fica na fila esperando.

```
  Evento -> SNS -> SQS (email-service)      -> Email-Service (processa no seu ritmo)
               -> SQS (analytics-service)  -> Analytics-Service
               -> SQS (estoque-service)    -> Estoque-Service

  Beneficio: falha no Email-Service nao bloqueia os outros
```

**Casos de uso reais**:
- Invalidacao de cache distribuido: um evento invalida cache em todas as replicas
- Notificacoes de evento de dominio: `usuario.criado` dispara email, analytics, onboarding
- Broadcast de configuracao: atualizar feature flags em todos os servicos simultaneamente
- Fanout de push notifications: enviar para iOS, Android, e web ao mesmo tempo

**Trade-offs**:
| Vantagem | Desvantagem |
|---|---|
| Fan-out nativo: um publish, N consumidores | Sem retencao: assinante offline perde mensagem |
| Desacoplamento total entre producer e consumers | Sem replay: impossivel reprocessar eventos passados |
| Adicionar novo assinante nao requer mudanca no producer | Sem ordering entre assinantes |
| Simples de configurar (SNS em minutos) | Sem garantia de entrega para assinantes HTTP (retries limitados) |

---

#### Stream -- Log Distribuido Persistente

**Mecanismo**: as mensagens sao gravadas em um **log append-only duravel**, particionado e replicado. Multiplos **consumer groups** independentes podem ler o mesmo stream, cada um rastreando sua propria posicao (offset). Mensagens nao sao deletadas apos consumo -- ficam retidas pelo tempo configurado.

```
Diagrama: Stream (Kafka/Kinesis)

  Producer A ----+
  Producer B ----+---> [ TOPICO: "pedidos" (3 partitions) ]
  Producer C ----+
                   |
                   | Partition 0: [evt0][evt3][evt6][evt9]...  <- log append-only
                   | Partition 1: [evt1][evt4][evt7][evt10]... <- duravel, retido por dias/anos
                   | Partition 2: [evt2][evt5][evt8][evt11]... <- ordenado dentro da particao
                   |
           +-------+-------+
           |               |
    Consumer Group A  Consumer Group B    <- independentes entre si
    (checkout-svc)    (analytics-svc)
      |    |    |         |    |    |
      P0   P1   P2        P0   P1   P2   <- cada group tem seu proprio offset
    off=9 off=7 off=11  off=3 off=1 off=5

  Regras:
  - Cada consumer group le em seu proprio ritmo (offset independente)
  - Mensagem nao e deletada apos consumo
  - Novo consumer group pode ler desde o inicio (offset=0) -- REPLAY
  - Ordem garantida dentro de cada partition
  - Producer define a partition key (ex: order_id) -> mesma entidade, mesma partition
```

**Exemplos AWS**: Amazon MSK (Kafka gerenciado), Amazon Kinesis Data Streams

**Por que o Kafka foi criado**:

O LinkedIn em 2010 tinha M produtores e N consumidores com integracao custom entre cada par: M*N pipelines para manter, cada um com seu proprio protocolo, buffer e failure mode.

Kafka resolveu com um **log centralizado**: produtores escrevem em topicos, consumidores leem no seu ritmo. Novos consumidores nao afetam produtores. O dado fica no log -- cada consumer group e uma "visao" independente sobre o mesmo dado.

Isso e fundamentalmente diferente de uma fila: na fila, mensagem consumida desaparece e ha um unico consumidor por mensagem. No stream, a mensagem fica e cada consumer group e um consumidor independente.

**Casos de uso reais**:
- Event sourcing: o log e a fonte da verdade, estados sao derivados do log
- Auditoria regulatoria: todo evento deve ser rastreavel por anos
- Pipeline de dados em tempo real: ingerir clickstream, processar, alimentar ML/analytics
- Change Data Capture (CDC): replicar mudancas do banco para outros sistemas
- Replay apos bug: reprocessar eventos dos ultimos 7 dias com o consumer corrigido

**Trade-offs**:
| Vantagem | Desvantagem |
|---|---|
| Replay: reprocessar qualquer janela de tempo | Complexidade operacional muito maior (brokers, zookeeper/KRaft, monitoring) |
| N consumer groups independentes sobre o mesmo dado | Curva de aprendizado alta (offsets, partitions, ISR, rebalance) |
| Retencao configuravel (dias a anos) | Custo de infra mais alto que SQS/SNS |
| Ordering garantido por partition key | Sem fan-out simples: cada consumer group precisa ser criado explicitamente |
| Alto throughput (milhoes de msg/s com particoes) | Latencia minima maior que SQS para casos simples (overhead de batching) |

---

### Comparacao: quando escolher cada modelo

| Criterio | Fila (SQS) | Pub/Sub (SNS) | Stream (Kafka/Kinesis) |
|---|---|---|---|
| **Consumidores** | Um por mensagem (competem) | N assinantes (todos recebem) | N consumer groups independentes |
| **Retencao** | Ate 14 dias | Nao retem (entrega imediata) | Configuravel (horas a anos) |
| **Replay** | Nao | Nao | Sim (por offset) |
| **Ordering** | FIFO opcional (SQS FIFO) | Nao garante | Garantido dentro da partition |
| **Throughput** | Alto (SQS Standard ilimitado) | Alto | Muito alto (escala horizontal) |
| **Complexidade operacional** | Baixa | Baixa | Alta |
| **Caso de uso principal** | Job queue, task distribution | Fan-out, broadcast de eventos | Event sourcing, pipelines, auditoria |
| **Quando NAO usar** | Quando precisa de replay ou fan-out | Quando precisa de retencao ou ordering | Quando o problema e simples e sem replay |

**Regra pratica**:
- Um trabalho por evento, sem replay -> **fila**
- Multiplos consumidores para o mesmo evento, sem replay -> **pub/sub**
- Replay, auditoria, consumer groups independentes, ordering -> **stream**
- Fan-out com durabilidade por consumidor -> **SNS + SQS**

Se voce reteve so uma ideia desta primeira parte, retenha esta: primeiro escolha se o sistema precisa de resposta imediata ou pode desacoplar no tempo. So depois vale discutir broker, protocolo ou produto especifico.

---

## Parte 2 - Garantindo Entrega Correta

### Limites e Quotas operacionais

Esta secao e referencia operacional. Na primeira leitura, voce pode passar rapido por ela e voltar quando precisar dimensionar capacidade, configurar alertas ou validar limites de cloud.

Conhecer os limites dos servicos e essencial para dimensionar corretamente e evitar surpresas em producao. Use os numeros abaixo como referencia operacional, mas confirme sempre na documentacao oficial antes de desenhar capacidade ou prometer SLA: quotas de cloud mudam por regiao, conta, modo de operacao e data.

#### AWS SQS

| Parametro | Standard Queue | FIFO Queue |
|---|---|---|
| **Tamanho maximo da mensagem** | 1 MiB | 1 MiB |
| **Mensagens em-flight (processando)** | ~120.000 | 120.000 |
| **Retencao da mensagem** | 4 dias (default) / 60s a 14 dias | 4 dias (default) / 60s a 14 dias |
| **VisibilityTimeout** | 30s (default) / 0 a 43.200s (12h) | 30s (default) / 0 a 43.200s (12h) |
| **Delay Queue (entrega atrasada)** | 0s (default) / ate 15 minutos | 0s (default) / ate 15 minutos |
| **Long polling max wait** | 20 segundos | 20 segundos |
| **Batch size (send/receive/delete)** | 10 mensagens | 10 mensagens |
| **Throughput** | Praticamente ilimitado (escala automatica) | 300 TPS / 3.000 msg/s com batch |
| **FIFO High Throughput Mode** | N/A | Varia por regiao; pode chegar a dezenas de milhares de TPS |
| **Filas por conta (default)** | 1.000 (soft limit, pode aumentar) | 1.000 |
| **Atributos por mensagem** | 10 | 10 |

> **SQS Extended Client**: para mensagens maiores que 1 MiB, use o SQS Extended Client Library que armazena o payload no S3 (suporta ate 2 GB). A mensagem na fila contem apenas o ponteiro S3.

> **In-flight limit e critico**: se voce tem 120.000 mensagens visando e seus consumers estao lentos, o SQS para de entregar novas mensagens ate o numero cair. Isso trava o sistema. Monitore `ApproximateNumberOfMessagesNotVisible`.

#### AWS SNS

| Parametro | Standard Topics | FIFO Topics |
|---|---|---|
| **Tamanho maximo da mensagem** | 256 KB | 256 KB |
| **Topicos por conta** | 100.000 | 1.000 |
| **Assinaturas por topico** | 12.500.000 | 100 |
| **Throughput (publicacao)** | 30.000 msg/s (us-east-1) / 9.000 msg/s (outras regioes principais) | 30.000 TPS (High Throughput Mode, jan/2025) |
| **Batch size (PublishBatch)** | 10 mensagens | 10 mensagens |
| **Retencao** | Nao retem (entrega imediata) | Nao retem |
| **Subscribe/Unsubscribe** | 100 TPS | 100 TPS |

> **SNS nao retem mensagens**: se todos os assinantes estiverem offline no momento da publicacao, a mensagem e perdida. Por isso o padrao SNS + SQS e essencial para durabilidade.

#### Apache Kafka / AWS MSK

| Parametro | Default | Configuravel |
|---|---|---|
| **Tamanho maximo da mensagem** | 1 MB (`message.max.bytes`) | Sim -- alinhar com `replica.fetch.max.bytes` e `max.request.size` |
| **Retencao por tempo** | 7 dias (`log.retention.hours`) | Sim -- horas a anos |
| **Retencao por tamanho** | Ilimitado (`log.retention.bytes=-1`) | Sim -- em bytes por particao |
| **Producer batch size** | 16 KB (`batch.size`) | Sim |
| **Producer linger.ms** | Depende da versao/distribuicao | Sim |
| **Consumer fetch.max.bytes** | 50 MB | Sim |
| **Consumer max.partition.fetch.bytes** | 1 MB | Sim |
| **Fator de replicacao maximo** | 3 (pratica comum) / 32 (max) | Sim |

**Limites AWS MSK por modo**:

| Recurso | Standard/KRaft | Express Brokers | MSK Serverless |
|---|---|---|---|
| **Particoes por cluster** | 1.000 (m5.large) | 1.500-32.000 (varia por instancia) | 2.400 |
| **Brokers por cluster** | 30 (ZK) / 60 (KRaft) | - | N/A (gerenciado) |
| **Conexoes TCP max** | 3.000 | - | 3.000 |
| **Throughput max por particao** | Depende da instancia | 15 MB/s | - |
| **Tamanho max mensagem (Serverless)** | - | - | 8 MB |

> **Tamanho de mensagem no Kafka exige configuracao coordenada**: `message.max.bytes` (broker), `max.request.size` (producer), `replica.fetch.max.bytes` (replicacao), e `fetch.max.bytes` (consumer) precisam ser ajustados juntos. Mudar so um lado causa erros silenciosos ou rejeicao de mensagens.

#### Amazon Kinesis Data Streams

| Parametro | Limite |
|---|---|
| **Tamanho maximo do record** | 10 MiB |
| **Records por PutRecords** | 500 records |
| **Payload maximo por PutRecords** | 10 MiB |
| **Retencao** | 24h (default) / ate 365 dias |
| **Shards por conta (us-east-1, us-west-2, eu-west-1)** | 20.000 por padrao em regioes principais |
| **Throughput de escrita por shard** | 1 MB/s ou 1.000 records/s |
| **Throughput de leitura por shard** | 2 MB/s ou 2.000 records/s |
| **GetRecords max por chamada** | 10 MB ou 10.000 records |
| **Consumers por stream** | 20 (provisioned) / 50 (on-demand) |
| **Streams por conta (on-demand)** | 50 (default) |

> **Kinesis e shard-bound**: o throughput total do stream e `N shards * 1 MB/s` para escrita e `N shards * 2 MB/s` para leitura. Se uma partition key concentrar muito volume em um shard (hot shard), voce atinge o limite daquele shard mesmo que o cluster tenha capacidade sobrando.

#### RabbitMQ

| Parametro | Default | Configuravel |
|---|---|---|
| **Tamanho maximo da mensagem (v4.0+)** | 16 MiB | Sim -- hard limit 512 MiB |
| **Tamanho maximo da mensagem (v3.x)** | 128 MiB | Sim -- hard limit 512 MiB |
| **Profundidade maxima da fila (mensagens)** | Ilimitada | Sim -- via `x-max-length` por fila |
| **Profundidade maxima da fila (bytes)** | Ilimitada | Sim -- via `x-max-length-bytes` por fila |
| **Canais por conexao** | 2.047 | Sim |
| **Tentativas de entrega (v4.0+)** | 20 | Sim |
| **Consumer timeout (ACK wait)** | 30 minutos | Sim |

**Comportamento ao atingir o limite de profundidade**:
| Modo (`overflow`)| Comportamento |
|---|---|
| `drop-head` (default) | Remove mensagens mais antigas para dar lugar as novas |
| `reject-publish` | Rejeita novas mensagens com `basic.nack` |
| `reject-publish-dlx` | Rejeita e roteia para dead-letter exchange |

> **RabbitMQ sem limite de fila e perigoso**: sem `x-max-length`, a fila cresce indefinidamente ate esgotar memoria do broker. Configure limites e alarmes no `ApproximateNumberOfMessages` para detectar consumers lentos antes que virem problema.

---

### Mecanismo de acknowledge (ACK)

Em sistemas de mensageria, a mensagem so e considerada processada quando o consumidor envia um ACK ao broker. Isso e central para garantias de entrega.

```
Fluxo de ACK:
  Broker -> entrega mensagem -> Consumer
                                Consumer processa
  Broker <- ACK               <- Consumer (sucesso)

  Se o consumer cai antes do ACK:
  Broker reentrega a mensagem para outro consumer
  -> At-least-once por design
```

Em SQS, o ACK e o `DeleteMessage`. A mensagem fica invisivel durante o `VisibilityTimeout` (default 30s). Se o consumer nao deleta nesse tempo, a mensagem volta para a fila e e reentregue. Isso garante que falhas de processing nao perdem mensagens -- mas geram duplicatas.

No Kafka, o ACK e o commit do offset. O consumer controla quando comitar: auto-commit (simples, pode reprocessar) ou commit manual (mais controle, mas mais responsabilidade).

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| Origem do Kafka no LinkedIn e modelo de log distribuido | KDG | cap 1, p.1-16 |
| Async communication em detalhe na AWS | SDA | cap 6 |
| Como o Slack decide enviar uma notificacao (fan-out real) | BBG | p.32 |

---

## Delivery Semantics

Em sistema distribuido, a rede falha. Mensagens duplicam, atrasam, reordenam. Voce precisa decidir qual garantia o sistema oferece.

### Os tres modelos

| Semantica | Garantia | O que pode dar errado | Quando usar |
|---|---|---|---|
| **At-most-once** | Entrega no maximo uma vez | Mensagem pode ser perdida | Telemetria descartavel, metricas onde perda pontual e aceitavel |
| **At-least-once** | Entrega pelo menos uma vez | Mensagem pode ser duplicada | Maioria dos casos -- processamento resiliente com dedup no consumidor |
| **Effectively-once** | Efeito final sem duplicacao visivel | Exige idempotencia + dedup | Pagamento, checkout, transacoes financeiras |

**Regra pratica**:
- Perda aceitavel -> at-most-once (fire and forget)
- Perda inaceitavel, duplicacao toleravel -> at-least-once (default seguro)
- Duplicacao inaceitavel -> effectively-once via aplicacao (idempotency key + dedup)

```mermaid
flowchart TD
    subgraph AtMost[At-most-once]
        P1[Producer] -->|envia uma vez| C1[Consumer]
        P1 -. falha antes de confirmar .-> Lost[Mensagem perdida]
    end

    subgraph AtLeast[At-least-once]
        P2[Producer] -->|envia| C2[Consumer]
        P2 -->|retry| C2
        C2 --> Dup[Possivel duplicacao]
    end

    subgraph Effective[Effectively-once]
        P3[Producer] -->|idempotency key| C3[Consumer]
        C3 --> Dedup[Dedup / transacao]
        Dedup --> Effect[Efeito unico visivel]
    end
```

### Como Kafka implementa delivery semantics

- **Producer com `acks=0`**: at-most-once. Envia e nao espera confirmacao.
- **Producer com `acks=1`**: leader confirma. Pode perder se leader cair antes de replicar.
- **Producer com `acks=all`**: todas as replicas ISR confirmam. At-least-once garantido.
- **Exactly-once semantics (EOS)**: Kafka 0.11+ com idempotent producer + transactional API. Custo: mais latencia, mais complexidade.

### Exactly-once em detalhe: como funciona

Exactly-once e frequentemente mal entendido. O Kafka nao elimina duplicatas magicamente -- ele as torna **inobservaveis** usando dois mecanismos:

**1. Idempotent producer** (`enable.idempotence=true`):
- O broker atribui um `Producer ID (PID)` unico ao producer
- Cada mensagem tem um `sequence number` unico por PID+partition
- Se o broker recebe a mesma mensagem duas vezes (mesmo PID + sequence number), descarta a duplicata
- Garante exatamente-uma-vez *dentro da sessao do producer* (se o producer reiniciar, o PID muda)

**2. Transactional API** (`transactional.id` configurado):
- O producer abre uma transacao, escreve em multiplos topicos/particoes, e commita ou aborta atomicamente
- O broker mantem um `Transaction Log` dedicado
- Consumers com `isolation.level=read_committed` so enxergam mensagens de transacoes commitadas
- Isso permite **consume-process-produce** atomico: ler de topico A, processar, escrever em topico B -- tudo ou nada

```
Fluxo transacional:
  Producer: beginTransaction()
  Producer: send(topico-A, msg1)
  Producer: send(topico-B, msg2)
  Producer: commitTransaction()
    -> Broker commita atomicamente. Consumers read_committed enxergam msg1 e msg2
    -> Se o producer cai antes do commit: Broker aborta, consumers nao veem nada
```

**Custo real**: latencia adicional de ~2-10ms por batch, overhead de coordenacao. Para a maioria dos casos at-least-once + idempotencia na aplicacao e suficiente e mais simples.

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| At-most-once, at-least-once, exactly-once com diagramas | BBG | p.80 |
| Reliable Data Delivery: acks, ISR, producer retries | KDG | cap 6, p.115-133 |
| Exactly-once semantics: idempotent producer e transactions | KDG | cap 8, p.195-220 |

---

## Idempotencia

Idempotencia e a capacidade de **repetir uma operacao N vezes e o resultado final ser o mesmo** que executar uma vez.

### Por que e critico

Em at-least-once (que e o default seguro), o produtor pode reenviar a mesma mensagem por timeout, retry, ou network partition. Se o consumidor nao e idempotente, voce processa duas vezes: cobra duas vezes, cria dois pedidos, envia dois emails.

### Tecnicas

| Tecnica | Como funciona | Quando usar |
|---|---|---|
| **Idempotency key** | Cliente envia um ID unico por operacao. Servidor rejeita se ja processou. | Checkout, criacao de pedido, webhook |
| **Message ID + registro** | Consumidor registra message_id processado. Ignora duplicatas. | Consumo de filas/streams |
| **Unique constraint** | Banco rejeita insercao duplicada por constraint natural. | Quando o dado tem chave natural unica |
| **Optimistic locking** | Grava somente se versao do registro nao mudou. | Atualizacoes concorrentes |

### Implementacao server-side de idempotency key

O padrao mais robusto exige que o servidor armazene o resultado da primeira operacao e o reuse nas tentativas seguintes:

```
Tabela: idempotency_keys
  key          | status    | response_body | created_at | expires_at
  order-abc-123| completed | {"order_id":456, "status":"created"} | ... | +24h

Fluxo:
  1. Recebe request com Idempotency-Key: order-abc-123
  2. Busca a chave na tabela
  3a. Nao existe -> processa, grava resultado, retorna 201
  3b. Existe com status=completed -> retorna resultado gravado (200 ou 201)
  3c. Existe com status=processing -> retorna 409 Conflict (outro request em voo)
```

**Detalhes criticos**:
- A tabela de idempotency keys deve estar na **mesma transacao** que a operacao principal (ou usar 2PC) -- se o banco grava mas a tabela nao, ou vice-versa, voce tem inconsistencia
- Defina TTL para as chaves (24h a 7 dias tipicamente) -- chaves velhas podem ser purgadas
- O response deve incluir os mesmos headers e corpo que a operacao original

### Idempotencia em operacoes de escrita no banco

Nem toda operacao de banco e naturalmente idempotente:

```sql
-- NAO idempotente: cada execucao incrementa
UPDATE estoque SET quantidade = quantidade - 1 WHERE produto_id = 123;

-- Idempotente: grava o estado final
UPDATE estoque SET quantidade = 99 WHERE produto_id = 123 AND quantidade = 100;
-- (falha silenciosa se quantidade ja mudou -- use optimistic lock)

-- Idempotente via insert-or-ignore:
INSERT INTO pedidos (idempotency_key, ...) VALUES ('order-abc-123', ...)
  ON CONFLICT (idempotency_key) DO NOTHING;
```

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| Idempotent producer no Kafka | KDG | cap 8, p.195-205 |
| Saga Pattern e idempotencia em transacoes distribuidas | MSP | Saga Pattern |

---

## Deduplicacao

Mesmo com idempotency key no produtor, mensagens duplicam na infraestrutura (retry de broker, redelivery apos timeout de ack). O consumidor precisa estar preparado.

### Padroes

- **Registro de mensagens processadas**: tabela ou set com message_id. Antes de processar, verifica se ja foi feito.
- **Dedup por janela de tempo**: armazena IDs processados nos ultimos N minutos. Limita uso de memoria.
- **Chave composta**: `tenant_id + event_id` como chave de dedup para multi-tenant.

### Implementacao com Redis (alto throughput)

Para sistemas de alto throughput, uma tabela SQL para dedup pode se tornar gargalo. Redis com TTL e uma alternativa eficiente:

```
Fluxo com Redis:
  1. Recebe mensagem com message_id = "msg-xyz-789"
  2. SET dedup:msg-xyz-789 1 NX EX 3600
     (SET se nao existe, expira em 1h)
  3a. SET retornou OK -> mensagem nova, processa
  3b. SET retornou nil -> duplicata, descarta

Custo: ~0.1ms por operacao, sem locks, O(1)
```

**Trade-off do TTL**: a janela de dedup deve ser maior que o maximo periodo de retry do sistema. Se uma mensagem pode ser reenviada ate 24h depois, o TTL deve ser >= 24h. Janelas maiores consomem mais memoria no Redis.

### Dedup vs idempotencia: qual a diferenca

- **Idempotencia** e propriedade da operacao: executar N vezes produz o mesmo resultado. E implementado na logica de negocio.
- **Deduplicacao** e um filtro que descarta duplicatas antes de processar. E implementado na camada de consumo.

Voce pode ter os dois: dedup filtra a maioria das duplicatas rapidamente; idempotencia protege contra os casos que escapam do filtro (race condition, bug no registro de dedup, etc.).

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| Consumer commit strategies e dedup | KDG | cap 4, p.63-93 |
| Reliable Data Delivery com consumer semantics | KDG | cap 6, p.115-133 |

---

## Ordering (Ordenacao)

Ordem importa quando a **sequencia altera o estado final**.

### Quando ordem importa

- `pedido_criado` antes de `pedido_pago` -- se inverter, o pagamento nao encontra o pedido
- `estoque_reservado` antes de `estoque_liberado` -- inverter corrompe contagem
- `usuario_criado` antes de `usuario_atualizado` -- inverter perde dados

### Quando ordem nao importa

- Metricas e analytics -- agregacao e comutativa
- Contadores -- incremento e comutativo
- Notificacoes por email -- ordem de entrega nao importa

### Total order vs Partial order

**Total order** significa que toda mensagem tem uma posicao global unica. E garantido por um unico sequenciador -- mas e um gargalo: nao escala horizontalmente.

**Partial order** (o que o Kafka faz) garante ordem apenas dentro de um subconjunto (a particao). Diferentes subconjuntos podem processar em paralelo.


**Total order**

Aqui todos os eventos passam por uma unica particao.

Existe ordem global forte: tudo acontece exatamente na sequencia (msg1 -> msg2 -> ...).
Nao ha concorrencia real no consumo (um unico fluxo logico).
O gargalo e claro: throughput limitado, pois voce escala verticalmente, nao horizontalmente.

Use quando:

A ordem global e obrigatoria (ex: ledger financeiro extremamente sensivel).

```mermaid
flowchart LR
    subgraph P0["Partition 0"]
        M1["msg1"] --> M2["msg2"] --> M3["msg3"] --> M4["msg4"] --> M5["msg5"]
    end

    P0 --> R1["Ordem global garantida"]
    R1 --> R2["Throughput limitado (1 particao)"]
```

**Partial order**

Aqui os eventos sao distribuidos por chave (ex: order_id) em multiplas particoes.

A ordem e garantida dentro de cada entidade (ex: pedidos A, B, C).
Nao existe ordem global entre entidades diferentes.
Permite processamento paralelo, aumentando throughput.

Use quando:

A consistencia necessaria e por entidade, nao global.
Voce quer escala horizontal real.

```mermaid
flowchart LR
    subgraph P0["Partition 0"]
        A1["order-A-evt1"] --> A2["order-A-evt2"] --> A3["order-A-evt3"]
    end

    subgraph P1["Partition 1"]
        B1["order-B-evt1"] --> B2["order-B-evt2"]
    end

    subgraph P2["Partition 2"]
        C1["order-C-evt1"] --> C3["order-C-evt3"]
    end

    P0 --> R1["Ordem garantida por order_id"]
    P1 --> R1
    P2 --> R1

    R1 --> R2["Throughput maior (paralelismo)"]
```

### Trade-off

Mais ordem = menos paralelismo. No Kafka, ordem e garantida **dentro de uma particao**. Se voce quer ordem total, usa uma particao -- mas perde paralelismo. Se quer paralelismo, usa N particoes -- mas perde ordem entre particoes.

**Regra pratica**: particione pela entidade que precisa de ordem. Se pedidos precisam de ordem, use `order_id` como partition key. Pedidos diferentes podem processar em paralelo, mas eventos do mesmo pedido ficam na mesma particao.

### Ordering com retries: o perigo de `max.in.flight > 1`

Se o producer tem `max.in.flight.requests.per.connection > 1` (default 5) e `retries > 0`, a ordenacao pode ser violada:

```
Batch 1 (offset 0-4) enviado -> falha, sera retried
Batch 2 (offset 5-9) enviado -> sucesso
Batch 1 retried -> chega depois do Batch 2

Resultado: offset 5-9 antes de 0-4 no broker
```

Solucao: `enable.idempotence=true` (que implicitamente seta `max.in.flight=5` com ordenacao garantida via sequence numbers) ou `max.in.flight=1` (mais lento, garante ordem).

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| Ordering e partition key no Kafka | KDG | cap 3, p.41-62 |
| Building Data Pipelines: ordering e failure handling | KDG | cap 7, p.135-156 |

---

Se voce chegou ate aqui, a progressao ideal e: primeiro garantir que a mensagem chega com a semantica certa, depois proteger o consumo contra duplicacao, reordenacao e reentrega. A proxima parte entra na operacao real de streams e filas quando isso precisa escalar.

## Parte 3 - Operando Streams e Filas em Producao

## Topics, Partitions e Consumer Groups

Este e o modelo central do Kafka e de qualquer sistema de streaming.

```mermaid
flowchart TD
    Producer[Producer] --> Topic[Topic pedidos]
    Topic --> P0[Partition 0]
    Topic --> P1[Partition 1]
    Topic --> P2[Partition 2]

    subgraph GroupA[Consumer Group A]
        A1[Consumer A1]
        A2[Consumer A2]
        A3[Consumer A3]
    end

    P0 --> A1
    P1 --> A2
    P2 --> A3

    subgraph GroupB[Consumer Group B]
        B1[Consumer B1]
    end

    P0 --> B1
    P1 --> B1
    P2 --> B1
```

### Topic

Canal logico de mensagens. Exemplo: `pedidos`, `pagamentos`, `metricas-infra`.

### Partition

Cada topic e dividido em N partitions. Cada partition e um **log append-only ordenado**. Mensagens dentro de uma partition tem offset sequencial.

```
Topic: pedidos (3 partitions)

  Partition 0: [msg0, msg3, msg6, msg9, ...]
  Partition 1: [msg1, msg4, msg7, msg10, ...]
  Partition 2: [msg2, msg5, msg8, msg11, ...]
```

A partition key (normalmente um campo da mensagem como `order_id`) determina em qual partition a mensagem cai. Mesma key = mesma partition = ordem garantida para aquela entidade.

### Consumer Group

Um grupo de consumidores que dividem o trabalho. Cada partition e atribuida a **exatamente um** consumidor do grupo.

```
Consumer Group: checkout-service
  Consumer A -> Partition 0
  Consumer B -> Partition 1
  Consumer C -> Partition 2
```

**Regras**:
- Mais consumers que partitions = consumers ociosos
- Menos consumers que partitions = consumers processam multiplas partitions
- Consumer cai = **rebalancing** redistribui partitions entre os restantes

### Replication e ISR (In-Sync Replicas)

Cada partition tem um **leader** e N **replicas** (followers). O `replication.factor` define quantas copias existem. O `min.insync.replicas` define quantas replicas precisam estar em sincronia para o producer conseguir escrever com `acks=all`.

```
Partition 0 com replication.factor=3:

  Broker 1: Leader   <- Producer escreve aqui
  Broker 2: Replica  <- Replica do Broker 1 (ISR)
  Broker 3: Replica  <- Replica do Broker 1 (ISR)

  ISR (In-Sync Replicas) = {Broker 1, Broker 2, Broker 3}
```

Se `min.insync.replicas=2` e uma replica fica para tras (fora do ISR), o Kafka ainda aceita writes (2 ainda estao em sincronia). Se sobrar so o leader (ISR={Broker 1}), o Kafka rejeita writes -- a durabilidade configurada nao pode ser garantida.

**Leader election**: se o leader cai, o Kafka elege um novo leader dentre as replicas ISR. Replicas fora do ISR podem ter mensagens desatualizadas -- por isso so ISR pode virar leader (a menos que voce habilite `unclean.leader.election`, que pode causar perda de dados).

### Rebalancing

Quando um consumer entra ou sai do grupo, o Kafka redistribui partitions. Durante o rebalance:

- Processamento para brevemente
- Pode haver duplicacao temporaria (mensagens em transito)
- Consumer precisa lidar com partitions novas sem assumir estado anterior

**Para SRE**: rebalancing e a fonte mais comum de duplicacao e atraso em consumers Kafka. Monitore `consumer_lag` e eventos de rebalance. Se rebalances sao frequentes, investigue: heartbeat timeout muito agressivo, consumers instaveis, ou deploys sem graceful shutdown.

### Poll loop e liveness

O Kafka usa **poll loop** para detectar consumers vivos. O consumer precisa chamar `poll()` dentro do intervalo `max.poll.interval.ms` (default 5 minutos). Se nao chamar, o broker assume que o consumer morreu e inicia rebalance.

```
Poll loop tipico:
  while True:
    records = consumer.poll(timeout=100ms)
    for record in records:
      process(record)  <- Se isso demorar > max.poll.interval.ms, trigger rebalance
      consumer.commit()
```

Se o processamento de uma mensagem demora mais que `max.poll.interval.ms`, o consumer e expulso do grupo durante o processamento -- e a mensagem sera reentregue. Solucao: aumentar `max.poll.interval.ms` ou processar em thread separada.

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| Consumer Groups, Partition Rebalance, commits, offsets, poll loop | KDG | cap 4, p.63-93 |
| Reliable Data Delivery: replication, ISR, acks | KDG | cap 6, p.115-133 |
| Por que Kafka e rapido: zero-copy, sequential I/O, page cache, batching | BBG | p.60-62 |

---

## Retries, Backoff e Jitter

Retry sem estrategia transforma falha temporaria em colapso.

### O problema

```
Servico cai -> 1000 clientes re-tentam ao mesmo tempo -> servico sobrecarrega -> cai de novo
```

Isso e chamado de **thundering herd** ou **retry storm**.

### A solucao: exponential backoff com jitter

```
Tentativa 1: espera 1s + jitter aleatorio (0-500ms)
Tentativa 2: espera 2s + jitter
Tentativa 3: espera 4s + jitter
Tentativa 4: espera 8s + jitter
Tentativa 5: desiste ou manda para DLQ
```

**Exponential backoff** espaca as tentativas. **Jitter** evita que milhares de clientes re-tentem no mesmo instante. **Limite de tentativas** evita retry infinito.

### Tipos de jitter e por que importam

Sem jitter, todos os clients com backoff de 2s retentam juntos. Com jitter:

- **Full jitter**: `sleep = random(0, base_delay * 2^attempt)` -- distribuicao uniforme, quebra sincronizacao completamente
- **Decorrelated jitter**: `sleep = random(base_delay, sleep_anterior * 3)` -- AWS SDK usa essa abordagem, boa para cargas muito altas

```python
# Full jitter (mais simples e eficaz)
def retry_with_jitter(fn, max_attempts=5, base_delay=1.0):
    for attempt in range(max_attempts):
        try:
            return fn()
        except TransientError:
            if attempt == max_attempts - 1:
                raise
            delay = random.uniform(0, base_delay * (2 ** attempt))
            time.sleep(delay)
```

### Quando NAO fazer retry

Nem todo erro deve ser retried:

| Erro | Deve retry? | Por que |
|---|---|---|
| 500 Internal Server Error | Sim (com backoff) | Pode ser transiente |
| 503 Service Unavailable | Sim (com backoff) | Servico temporariamente indisponivel |
| 429 Too Many Requests | Sim (respeite Retry-After header) | Rate limit atingido |
| 400 Bad Request | NAO | Payload invalido, retry nao vai resolver |
| 401 Unauthorized | NAO | Credencial invalida, retry nao vai resolver |
| 404 Not Found | Depende | Se e recurso nao criado ainda, talvez. Se deletado, nao. |

### Configuracao do producer Kafka

No Kafka, o producer tem configuracoes especificas:

- `retries`: numero maximo de tentativas
- `retry.backoff.ms`: tempo entre tentativas
- `delivery.timeout.ms`: tempo total maximo para entregar a mensagem
- `max.in.flight.requests.per.connection`: se > 1 com retries, pode reordenar mensagens

**Para SRE**: se voce ve o producer com `retries=0`, provavelmente esta perdendo mensagens. Se ve `retries=MAX_INT` sem `delivery.timeout.ms`, pode travar indefinidamente. O default seguro e retries alto com delivery timeout finito.

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| Kafka Producers: sync vs async, batching, retries, ordering | KDG | cap 3, p.41-62 |
| Building Data Pipelines: failure handling, timeliness, throughput | KDG | cap 7, p.135-156 |

---

## Dead Letter Queue (DLQ)

DLQ e a **quarentena** de mensagens que falharam repetidamente.

### Quando usar

- O payload e valido mas o processamento falha (bug no consumer, servico externo fora)
- O erro e persistente apos N tentativas
- Voce quer investigar e reprocessar depois

### Quando nao usar

- Erro transiente que resolve com retry (network blip, throttling temporario)
- Mensagem invalida que nunca vai processar -- melhor dropar e logar

### DLQ no SQS: como configurar

No SQS, a DLQ e configurada como `RedrivePolicy` na fila principal:

```json
{
  "deadLetterTargetArn": "arn:aws:sqs:us-east-1:123:minha-dlq",
  "maxReceiveCount": 3
}
```

`maxReceiveCount=3` significa: se a mensagem foi recebida (e nao deletada) 3 vezes, mova para a DLQ automaticamente.

**Boas praticas**:
- A DLQ deve ter `MessageRetentionPeriod` alto (14 dias, o maximo) -- voce precisa de tempo para investigar e reprocessar
- Crie alarmes no CloudWatch para `ApproximateNumberOfMessagesVisible` na DLQ -- qualquer mensagem na DLQ e sinal de problema
- Tenha um script ou ferramenta para **mover mensagens da DLQ de volta para a fila principal** apos fix (AWS tem o `StartMessageMoveTask` desde 2023)

### DLQ no Kafka: padrao manual

O Kafka nao tem DLQ nativa. O padrao e:
1. Consumer detecta N falhas para a mesma mensagem
2. Consumer produz a mensagem em um topico de DLQ (`pedidos-dlq`)
3. Consumer commita o offset -- a mensagem "falhou formalmente"
4. Um processo separado monitora e reprocessa a DLQ

### Operacao

DLQ nao e lixao. Se a DLQ esta enchendo, **ha uma falha estrutural** no sistema:

- Bug no consumer code
- Schema incompativel entre producer e consumer
- Servico externo consistentemente fora
- Timeout muito agressivo

**Para SRE**: monitore o tamanho da DLQ como metrica critica. DLQ crescendo e sinal de problema. Tenha ferramenta de reprocessamento para mover mensagens da DLQ de volta para a fila principal apos fix.

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| Reliable Data Delivery e estrategias de consumer commit | KDG | cap 6, p.115-133 |
| Building Data Pipelines: failure handling | KDG | cap 7, p.135-156 |

---

## Poison Messages

Poison message e uma mensagem que **quebra qualquer consumer que tenta processa-la**.

### Sintomas

- Mesma mensagem falha sempre, independente de retry
- Consumer fica em loop: le, falha, le de novo (se auto-commit esta desligado)
- Fila para de processar -- todas as mensagens atras da poison ficam bloqueadas

### Por que poison messages sao perigosas

No Kafka, a ordem dentro de uma particao e garantida. Isso significa que uma poison message bloqueia toda a particao ate ser resolvida -- todas as mensagens subsequentes ficam presas. O `consumer_lag` cresce, o negocio para.

No SQS, a mensagem volta para a fila apos o `VisibilityTimeout` expirar. Sem DLQ configurada, ela fica competindo com mensagens validas indefinidamente, degradando o throughput.

### Tratamento

1. **Validar payload cedo**: rejeitar mensagens invalidas antes de tentar processar
2. **Limite de tentativas por mensagem**: apos N falhas, mover para DLQ
3. **Circuit breaker no consumer**: se X% das mensagens falham, pausar consumo e alertar
4. **Log com contexto**: registrar o payload que causou a falha para debug posterior

### Schema validation como primeira linha de defesa

Muitas poison messages surgem de **incompatibilidade de schema**: o producer mudou o formato, o consumer nao atualizou. Schema Registry (Confluent) ou AWS Glue Schema Registry resolvem isso:

- Producer valida o schema antes de enviar
- Consumer valida o schema antes de processar
- Se o schema mudou de forma incompativel, a mensagem e rejeitada **antes** de causar erro de processamento

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| Building Data Pipelines: schema evolution e reliability | KDG | cap 7, p.135-156 |
| Consumer Groups e poll loop | KDG | cap 4, p.63-93 |

---

## Backpressure

Se o produtor gera mensagens mais rapido do que o consumidor processa, o sistema precisa de um mecanismo para desacelerar.

```mermaid
flowchart TD
    subgraph Sem[Sem backpressure]
        P1[Produtor\n1000 msg/s] --> Q1[Fila cresce]
        Q1 --> C1[Consumidor\n100 msg/s]
        Q1 --> Risk[Latencia e storage explodem]
    end

    subgraph Com[Com backpressure]
        P2[Produtor] --> Q2[Fila monitorada]
        Q2 --> C2[Consumidor]
        Q2 --> Signal[Sinal de pressao]
        Signal --> Slow[Produtor desacelera\nou rejeita carga]
        Slow --> P2
    end
```

### Sem backpressure

```
Produtor (1000 msg/s) -> Fila -> Consumidor (100 msg/s)
                           |
                     Fila cresce infinitamente
                     Latencia explode
                     Memoria/disco acaba
                     Sistema cai
```

### Backpressure em sistemas reativos

O conceito de backpressure foi formalizado no **Reactive Streams Specification** (2015), adotado pelo Java 9 (`java.util.concurrent.Flow`), Akka Streams, RxJava e outros. A ideia central: o consumidor **sinaliza ao produtor** quantas mensagens consegue aceitar.

```
Subscriber (consumidor) -> request(10)  -> Publisher (produtor)
                        <- onNext(msg1) <-
                        <- onNext(msg2) <-
                        ...
                        <- onNext(msg10)<-
Subscriber processa, entao:
                        -> request(10)  -> (pede mais)
```

No HTTP/2, backpressure e implementado via **flow control**: cada stream tem uma janela de bytes. O receptor controla o tamanho da janela -- se a janela e zero, o emissor para de enviar.

No TCP, backpressure existe desde sempre: o buffer de recepcao do kernel limita o quanto o emissor pode enviar antes de receber ACK.

### Estrategias

| Estrategia | Como funciona | Trade-off |
|---|---|---|
| **Rate limiting no produtor** | Produtor respeita um limite de envio | Produtor pode acumular internamente |
| **Auto-scaling de consumers** | Mais consumers sobem quando a fila cresce | Custo de infra, tempo de warmup |
| **Queue size alerting** | Alerta quando fila passa de threshold | Reativo, nao preventivo |
| **Reject/throttle** | Retorna 429 para o produtor quando fila esta cheia | Produtor precisa lidar com rejeicao |

### Metricas para detectar backpressure

- `consumer_lag` no Kafka: diferenca entre o offset mais recente e o offset do consumer. Lag crescendo = consumer nao consegue acompanhar.
- `ApproximateAgeOfOldestMessage` no SQS: quanto tempo a mensagem mais antiga esta na fila. Crescendo = processamento atrasado.
- `queue_depth` (profundidade da fila): numero de mensagens pendentes.

**Para SRE**: monitore `queue_depth` e `consumer_lag` como metricas primarias. Configure alarmes em thresholds que permitam acao antes do colapso. Auto-scaling de consumers baseado em queue depth e o padrao mais robusto.

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| Building Data Pipelines: timeliness e throughput | KDG | cap 7, p.135-156 |
| Por que Kafka e rapido: batching e flow control | BBG | p.60-62 |

---

## Fila vs Pub/Sub vs Stream: Decisao Final

| Criterio | Fila (SQS) | Pub/Sub (SNS) | Stream (Kafka/Kinesis) |
|---|---|---|---|
| **Consumidores** | Um por mensagem | N assinantes | N consumer groups independentes |
| **Retencao** | Ate 14 dias (SQS) | Nao retem | Configuravel (dias a anos) |
| **Replay** | Nao | Nao | Sim (por offset) |
| **Ordering** | FIFO opcional | Nao garante | Por partition |
| **Complexidade** | Baixa | Baixa | Alta |
| **Melhor para** | Job queue, task processing | Notificacao, fan-out simples | Event sourcing, pipeline de dados, auditoria |

Esta secao funciona como recapitulacao operacional. Se os modelos pareceram parecidos durante a leitura, volte aqui e valide a decisao pelo que o sistema realmente precisa: um consumidor, varios consumidores, ou replay com independencia entre leitores.

### Padrao SNS + SQS (fan-out com processamento isolado)

Na AWS, e comum combinar SNS e SQS: o SNS faz fan-out do evento para N filas SQS. Cada servico tem sua propria fila, processa no seu ritmo, e falhas em um servico nao afetam os outros.

```
                    -> SQS (email-service)
Evento -> SNS ->    -> SQS (analytics-service)
                    -> SQS (audit-service)
```

Beneficio: se o email-service tem um bug e comeca a falhar, a fila do email-service enche mas o analytics-service e o audit-service continuam funcionando normalmente.

### Regra pratica

- Um trabalho por evento, sem necessidade de replay -> **fila**
- Varios consumidores para o mesmo evento, sem replay -> **pub/sub**
- Replay, auditoria, consumer groups independentes, ordering -> **stream**

### Leitura recomendada

| Topico | Livro | Referencia |
|---|---|---|
| Pub/Sub messaging: origem e modelo | KDG | cap 1, p.1-16 |
| At-most-once, at-least-once, exactly-once | BBG | p.80 |

---

## Parte 4 - Chamadas Remotas Entre Servicos

`API Gateway` e `BFF` sairam desta fase e foram para uma fase propria: [Fase 1B - Fronteiras de API e Composicao](../fase-01b-fronteiras-apis/README.md). Aqui fica apenas o que ainda pertence diretamente ao problema de comunicacao entre servicos: `RPC`.

## RPC

RPC e chamada remota com aparencia de chamada local. gRPC e o exemplo moderno mais comum: contrato `.proto`, serializacao binaria, HTTP/2 e suporte a streaming.

**Armadilha**: RPC esconde a rede. Chamada remota falha, demora, duplica, sofre timeout e precisa de retry/idempotencia. Trate como operacao distribuida, nao como funcao local.

---

## Monolito, Modular Monolith e Microservicos

Separar servicos e uma decisao de organizacao, deploy, dados e operacao. Nao e uma evolucao automatica de maturidade.

| Estilo | Quando faz sentido | Custo principal |
|---|---|---|
| **Monolito** | Produto pequeno, um time, dominio ainda mudando | Deploy unico, acoplamento interno crescente |
| **Modular monolith** | Quer limites claros sem rede entre modulos | Disciplina arquitetural; limites podem degradar |
| **Microservicos** | Times independentes, dominios estaveis, escala/ownership distintos | Rede, observabilidade, consistencia, deploy, incidentes distribuidos |

### Quando separar um servico

- O dominio tem ownership claro e muda em ritmo diferente
- O componente precisa escalar de forma independente
- O componente tem requisitos de confiabilidade ou seguranca diferentes
- O limite de dados e transacoes esta claro
- O time consegue operar mais um deploy, mais dashboards, mais alertas e mais failure modes

### Quando nao separar

- A motivacao e apenas "microservicos sao modernos"
- O banco continuaria compartilhado por todos
- As chamadas entre servicos seriam sincronicamente encadeadas no caminho critico
- O time ainda nao tem observabilidade, CI/CD e runbooks maduros

**Regra pratica**: comece com modular monolith quando o dominio ainda esta mudando. Extraia microservicos quando o limite ja ficou obvio e o custo operacional se paga.

---

## Event Sourcing pela lente da comunicacao

Nesta fase, event sourcing aparece pela lente de **como sistemas trocam e propagam eventos**. O foco aqui nao e persistencia interna do aggregate, e sim a diferenca entre:

- evento como **source of truth**
- evento como **integracao**
- evento como **mudanca capturada depois** (CDC)

Event sourcing armazena cada mudanca como um evento imutavel, em vez de armazenar apenas o estado atual.

```
Estado atual:
  conta.saldo = 120

Event sourcing:
  ContaCriada(+0)
  DepositoRealizado(+200)
  SaqueRealizado(-80)
  => saldo projetado = 120
```

### Quando usar

- Auditoria completa e replay sao requisitos centrais
- Dominio financeiro, ledger, pedidos, estoque ou workflow com historico importante
- Voce precisa reconstruir read models ou corrigir bugs reprocessando eventos
- O sistema combina bem com CQRS: writes como eventos, reads como projecoes

### Custo

- Versao de schema de eventos vira problema permanente
- Read models sao eventualmente consistentes
- Debugging exige entender fluxo temporal, nao apenas tabela atual
- Reprocessamento pode ser caro e precisa de idempotencia

**Diferenca para CDC**: CDC captura mudancas feitas no banco. Event sourcing faz dos eventos o source of truth. CDC e mecanismo de integracao; event sourcing e modelo de persistencia.

**Progressao da trilha**: aqui basta entender por que isso muda a comunicacao entre componentes. O aprofundamento de event sourcing como **modelo de persistencia e consistencia** fica na [Fase 2 - Consistencia e Modelagem de Dados](../fase-02-consistencia/README.md).

---

## Tabela de Trade-offs

| Decisao | Ganho | Perda |
|---|---|---|
| Async em vez de sync | Desacoplamento, resiliencia, absorve picos | Complexidade: fila para monitorar, eventual consistency |
| At-least-once em vez de at-most-once | Nao perde mensagem | Precisa de dedup no consumer |
| Idempotencia | Retry seguro | Mais estado, mais logica no consumer |
| Ordering por partition | Sequencia previsivel para uma entidade | Menos paralelismo |
| Backoff com jitter | Evita retry storm | Recuperacao individual pode ser mais lenta |
| DLQ | Isola falhas persistentes | Exige operacao e ferramenta de reprocessamento |
| Kafka em vez de SQS | Replay, multi-consumer, ordering | Muito mais complexidade operacional |
| Circuit breaker | Fail fast, protege chamador | Estado adicional, pode rejeitar requests validos |
| Exactly-once (Kafka EOS) | Sem duplicatas observaveis | Latencia maior, mais complexidade |
| SNS + SQS em vez de so SNS | Consumidores isolados, retry por servico | Mais filas para monitorar |
| Microservicos em vez de modular monolith | Ownership e escala independentes | Mais rede, mais consistencia eventual, mais operacao |
| Event sourcing | Auditoria e replay completos | Complexidade de schema, projecoes e reprocessamento |

---

## Labs

| Lab | Arquivo | O que exercita |
|---|---|---|
| Servidor sincrono | `labs-golang/lab_01_sincrono/main.go` | API que bloqueia durante processamento -- sinta o gargalo |
| Servidor assincrono | `labs-golang/lab_01_assincrono/main.go` | API com fila interna e workers -- compare throughput |
| Comparacao | `labs-golang/lab_01_comparacao/main.go` | Load test contra ambas versoes, lado a lado |

### Como rodar

```bash
# Terminal 1: servidor sincrono
cd labs-golang/lab_01_sincrono && go run main.go

# Terminal 2: servidor assincrono
cd labs-golang/lab_01_assincrono && go run main.go

# Terminal 3: comparacao
cd labs-golang/lab_01_comparacao && go run main.go
```

### O que observar

- **Sincrono**: ~5 req/s, p99 alto, falhas sob carga
- **Assincrono**: ~500 req/s, p99 baixo, zero falhas
- A diferenca e de ~100x. Isso demonstra por que async e o default para workloads pesados.

### Modelo de Diagnostico: Cascading Failure por Comunicacao Sincrona

Situacao real:

```text
Um servico de pedidos chama uma dependencia lenta dentro do request HTTP.
Em horario de pico, a dependencia demora, os requests acumulam, o caller abre mais conexoes,
retries aumentam a carga e o incidente se espalha para outros fluxos.
```

Antes de propor fila ou microservico, diagnostique:

1. Qual chamada esta no caminho critico?
2. O tempo do request e gasto na aplicacao ou esperando dependencia?
3. Existe timeout explicito?
4. Existe retry? Com backoff e jitter ou imediato?
5. A operacao e idempotente para permitir retry seguro?
6. Existe bulkhead separando recursos por dependencia?
7. Existe circuit breaker para falhar rapido quando a dependencia esta ruim?

Use esta leitura para classificar:

| Evidencia | Diagnostico provavel |
|---|---|
| p95/p99 sobe junto com concorrencia | dependencia lenta ou fila interna |
| Erros aumentam depois de alguns segundos | timeouts acumulando |
| Throughput nao cresce com mais clientes | gargalo serial no caminho critico |
| Retries aumentam durante falha | retry storm |
| Um endpoint lento degrada outros endpoints | falta de bulkhead |
| Requests repetidos criam duplicidade | falta de idempotencia |

Roteiro da analise:

```text
1. Rode sync e async lado a lado.
2. Compare throughput, erro e latencia.
3. Explique por que o sync prende o caller.
4. Explique por que async melhora absorcao de pico, mas cria consistencia eventual.
5. Defina timeout, retry, idempotencia, DLQ e metricas minimas.
```

Se nao puder rodar o lab, use as evidencias prontas em
[`exercicios/evidencias/desafio_01_resultados_exemplo.md`](../exercicios/evidencias/desafio_01_resultados_exemplo.md).

### Desafio da fase

Depois de rodar os labs ou analisar as evidencias prontas, faca o
[Desafio 01 - Diagnostico de Cascading Failure](../exercicios/desafio_01_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_01_template.md`](../exercicios/resposta_desafio_01_template.md),
avalie com a rubrica em [`exercicios/desafio_01_rubrica.md`](../exercicios/desafio_01_rubrica.md)
e depois compare sua linha de raciocinio com as evidencias.

---

## Aprofundamento nos Livros

Os titulos dos livros e caminhos dos PDFs estao centralizados em [REFERENCIAS.md](../REFERENCIAS.md). As tabelas abaixo ainda usam atalhos curtos para economizar espaco.

### Leituras para esta fase (sequencia recomendada)

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Sync vs async com diagramas de sequencia | SDA | cap 1, p.2-4 | Modelo mental de comunicacao sincrona e assincrona |
| SOAP vs REST vs GraphQL vs RPC comparados | BBG | p.62 | Comparacao visual de protocolos de comunicacao |
| Pub/Sub messaging e a origem do Kafka | KDG | cap 1, p.1-16 | Por que filas individuais nao escalaram no LinkedIn, modelo de log distribuido |
| Kafka Producers: sync vs async, batching | KDG | cap 3, p.41-62 | Mecanica interna do producer, acks, retries, ordering, serializers |
| Consumer Groups e Partition Rebalance | KDG | cap 4, p.63-93 | Como consumers dividem trabalho, rebalance, commits, offsets, poll loop |
| Reliable Data Delivery | KDG | cap 6, p.115-133 | Replication factor, ISR, acks config, producer retries, consumer commit strategies |
| Exactly-once semantics | KDG | cap 8, p.195-220 | Idempotent producer, transactional API, EOS |
| Building Data Pipelines | KDG | cap 7, p.135-156 | Timeliness, reliability, throughput, failure handling, Kafka Connect |
| Por que Kafka e rapido | BBG | p.60-62 | Zero-copy, sequential I/O, page cache, batching -- os 4 pilares de performance |
| At-most-once, at-least-once, exactly-once | BBG | p.80 | Delivery semantics com diagramas visuais claros |
| How Slack decides to send a notification | BBG | p.32 | Caso real de fan-out e decisao de delivery em producao |
| Circuit Breaker Pattern | MSP | Circuit Breaker Pattern | Protecao contra cascading failures em microsservicos |
| Saga Pattern | MSP | Saga Pattern | Transacoes distribuidas via sequencia de eventos locais com compensacao |
| Como microservicos colaboram | BBG | p.38-39 | Padroes de colaboracao e interacao entre microservicos |
| Async communication em detalhe | SDA | cap 6 | Protocolos e mecanismos de comunicacao assincrona na AWS |

---

## Livros usados neste modulo

- System Design on AWS
- Kafka - The Definitive Guide
- ByteByteGo - The Big Archive
- Microservices Architecture Design Patterns

---

## Cases reais de uso

### Case 1: Amazon e retries com backoff + jitter

Fonte oficial:

- [Amazon Builders' Library - Timeouts, retries, and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/)

**Contexto**

Em sistemas com chamadas remotas, falhas parciais sao normais: rede, load balancer, dependencia lenta, deploy ou sobrecarga. A Amazon mostra que retries ajudam em falhas transientes, mas tambem podem amplificar carga se cada camada tentar novamente sem coordenacao.

**Design**

```mermaid
sequenceDiagram
    participant Client
    participant ServiceA
    participant ServiceB

    Client->>ServiceA: request
    ServiceA->>ServiceB: call com timeout
    ServiceB--xServiceA: timeout
    ServiceA-->>ServiceA: backoff + jitter
    ServiceA->>ServiceB: retry limitado
    ServiceB-->>ServiceA: sucesso ou erro final
    ServiceA-->>Client: resposta
```

**Por que esse design faz sentido**

- evita espera indefinida em uma dependencia lenta
- reduz retry storm quando muitos clientes falham ao mesmo tempo
- limita multiplicacao de carga em pilhas profundas de chamadas
- obriga o desenho a tratar idempotencia e resultado parcial

**Licao para o dia a dia**

Toda chamada entre servicos precisa ter timeout, retry budget, backoff com jitter e metrica de retry. Se uma operacao nao e idempotente, retry automatico pode criar duplicidade, cobranca dupla ou inconsistencia.

### Case 2: AWS IoT e backlogs em sistemas assincronos

Fonte oficial:

- [Amazon Builders' Library - Avoiding insurmountable queue backlogs](https://aws.amazon.com/builders-library/avoiding-insurmountable-queue-backlogs/)

**Contexto**

Filas suavizam picos, mas tambem podem esconder atraso ate virar backlog impossivel de drenar. O artigo usa exemplos de sistemas como AWS IoT, onde dispositivos podem ficar offline ou ler mensagens lentamente, o que dificulta distinguir backlog esperado de degradacao real.

**Design**

```mermaid
flowchart LR
    Producer[Producer] --> Queue[Queue / PubSub]
    Queue --> Consumer[Consumers]
    Queue --> Age["Metricas de idade\nAgeOfFirstAttempt"]
    Consumer --> DLQ[DLQ]
    Age --> Alarm[Alarme cedo]
    DLQ --> Investigation[Investigacao tardia]
```

**Por que esse design faz sentido**

- medir apenas erro do producer nao mostra atraso de processamento
- DLQ e util, mas detecta problema tarde
- idade da mensagem revela se o sistema esta ficando para tras
- request id em mensagens permite reconstruir o caminho distribuido

**Licao para o dia a dia**

Em sistemas assincronos, latencia nao e so tempo de handler. Voce precisa medir idade da mensagem, consumer lag, taxa de retry, DLQ e tempo ate primeira tentativa. Fila sem metrica de atraso vira estoque invisivel de falha.

## Checklist de Competencia

Antes de avancar para a Fase 2, voce deve saber responder:

- [ ] Quando voce escolhe comunicacao sincrona e quando assincrona? Cite 2 exemplos reais de cada.
- [ ] Qual a diferenca entre fila, pub/sub e stream? Quando voce escolhe cada um?
- [ ] O que e at-least-once delivery e por que exige idempotencia no consumidor?
- [ ] Como consumer groups e partitions funcionam no Kafka? O que acontece durante rebalancing?
- [ ] O que e uma retry storm e como exponential backoff com jitter previne?
- [ ] Quando uma mensagem deve ir para DLQ em vez de continuar retrying?
- [ ] O que e backpressure e como voce monitora/previne em producao?
- [ ] Por que Kafka garante ordem apenas dentro de uma partition e qual o impacto na partition key?
- [ ] O que sao ISR (In-Sync Replicas) e como afetam a durabilidade das mensagens?
- [ ] Como funciona o circuit breaker e em que estado ele protege o chamador?
- [ ] Qual a diferenca entre idempotencia e deduplicacao? Pode ter os dois?
- [ ] Como o Kafka implementa exactly-once semantics (idempotent producer + transactions)?
- [ ] Quando um modular monolith e melhor que microservicos?
- [ ] O que e event sourcing e qual a diferenca para apenas publicar eventos apos gravar no banco?
- [ ] O que os cases Amazon sobre retries e AWS IoT sobre backlogs ensinam sobre comunicacao em producao?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 1B - Fronteiras de API e Composicao](../fase-01b-fronteiras-apis/README.md) - API Gateway, BFF e desenho da borda antes de entrar em consistencia
