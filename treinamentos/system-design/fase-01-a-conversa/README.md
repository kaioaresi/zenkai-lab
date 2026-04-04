# Fase 1: A Conversa

> Se dois servicos precisam trocar informacao e voce nao pensou em como, voce acabou de criar
> um acoplamento invisivel que vai te acordar de madrugada quando um deles ficar lento.

---

## Por que isso importa para SRE/Platform

A forma como servicos se comunicam determina diretamente:

- **Cascading failures**: chamada sincrona para um servico lento trava toda a cadeia
- **Throughput do sistema**: async com filas pode absorver picos sem derrubar backend
- **Resiliencia**: se o consumidor cai, a mensagem esta salva na fila ou foi perdida?
- **Complexidade operacional**: filas e streams adicionam componentes que voce precisa monitorar

A maioria dos incidentes em producao envolve comunicacao entre servicos -- timeout mal configurado, retry storm, fila crescendo sem limite, consumer lag subindo. Entender os modelos de comunicacao e seus failure modes e o que te permite operar com confianca.

---

## Comunicacao Sincrona

O emissor envia uma requisicao e **bloqueia ate receber resposta**. Se o receptor demorar, o emissor fica travado. Se o receptor cair, o emissor recebe erro.

### Protocolos

| Protocolo | Caracteristica | Quando usar |
|---|---|---|
| HTTP/REST | Ubiquo, text-based, stateless | APIs publicas, integracao entre times, CRUD simples |
| gRPC | Binary (protobuf), HTTP/2, streaming, contract-first | Comunicacao interna entre servicos, baixa latencia, schema forte |
| GraphQL | Query language, cliente decide o shape da resposta | BFF (Backend for Frontend), APIs com consumidores variados |

### Failure Modes

- **Timeout**: o receptor nao respondeu no tempo configurado. Se o timeout e muito curto, voce descarta respostas validas. Se e muito longo, threads ficam presas.
- **Cascading failure**: servico A chama B que chama C. C fica lento, B acumula threads esperando, A acumula threads esperando B. Tudo cai.
- **Retry storm**: sem backoff, milhares de clientes re-tentam simultaneamente no mesmo instante, amplificando a carga no servico ja degradado.

### Quando usar sincrono

- O cliente **precisa** da resposta para continuar (login, consulta de saldo, validacao)
- A latencia aceitavel e baixa (<100ms) e o servico destino e confiavel
- A operacao e idempotente ou voce aceita o risco de falha visivel para o usuario

### Quando evitar sincrono

- Processamento que pode levar segundos ou minutos (geracao de relatorio, encoding de video)
- Chamadas em cadeia longa (A -> B -> C -> D) -- cada hop multiplica o risco
- Operacoes onde o usuario nao precisa esperar o resultado (envio de email, notificacao)

---

## Comunicacao Assincrona

O emissor envia a mensagem e **segue em frente**. A mensagem fica em um intermediario (fila, topico, stream) ate ser processada pelo consumidor.

### Modelos

| Modelo | Mecanismo | Exemplo AWS | Quando usar |
|---|---|---|---|
| **Fila (Queue)** | Point-to-point. Uma mensagem, um consumidor. | SQS | Trabalho unico por mensagem: processar pedido, redimensionar imagem |
| **Pub/Sub** | Fan-out. Uma mensagem, N assinantes. | SNS | Broadcast: notificacao, invalidacao de cache, evento de dominio |
| **Stream** | Log append-only duravel. N consumer groups, replay. | Kinesis, MSK (Kafka) | Eventos duraveis: auditoria, event sourcing, pipeline de dados |

### Por que Kafka existe

O LinkedIn em 2010 tinha dezenas de sistemas gerando dados (metricas, logs, atividade de usuario) e dezenas consumindo (analytics, search, monitoring). Cada par produtor-consumidor tinha uma integracao custom. Com M produtores e N consumidores, eram M*N pipelines para manter.

Kafka resolveu isso com um **log distribuido centralizado**: produtores escrevem em topicos, consumidores leem no seu ritmo. Novos consumidores nao afetam produtores. Dados ficam retidos por tempo configuravel, permitindo replay.

Isso e fundamentalmente diferente de uma fila: na fila, a mensagem e consumida e desaparece. No Kafka, a mensagem fica no log e cada consumer group rastreia sua posicao (offset) independentemente.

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

### Como Kafka implementa delivery semantics

- **Producer com `acks=0`**: at-most-once. Envia e nao espera confirmacao.
- **Producer com `acks=1`**: leader confirma. Pode perder se leader cair antes de replicar.
- **Producer com `acks=all`**: todas as replicas ISR confirmam. At-least-once garantido.
- **Exactly-once semantics (EOS)**: Kafka 0.11+ com idempotent producer + transactional API. Custo: mais latencia, mais complexidade.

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

### Exemplo pratico

```
POST /checkout
  Idempotency-Key: order-abc-123
  
  1a tentativa -> cria pedido 456, retorna 201
  retry (timeout) -> encontra order-abc-123 ja processado, retorna 200 com pedido 456
  
  Resultado: um unico pedido, independente de quantas tentativas
```

---

## Deduplicacao

Mesmo com idempotency key no produtor, mensagens duplicam na infraestrutura (retry de broker, redelivery apos timeout de ack). O consumidor precisa estar preparado.

### Padroes

- **Registro de mensagens processadas**: tabela ou set com message_id. Antes de processar, verifica se ja foi feito.
- **Dedup por janela de tempo**: armazena IDs processados nos ultimos N minutos. Limita uso de memoria.
- **Chave composta**: `tenant_id + event_id` como chave de dedup para multi-tenant.

### Custo

Dedup exige estado. Esse estado precisa ser duravel (se o consumidor reiniciar, nao pode reprocessar tudo). Em sistemas de alto throughput, o set de IDs pode crescer -- janela de tempo e necessaria.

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

### Trade-off

Mais ordem = menos paralelismo. No Kafka, ordem e garantida **dentro de uma particao**. Se voce quer ordem total, usa uma particao -- mas perde paralelismo. Se quer paralelismo, usa N particoes -- mas perde ordem entre particoes.

**Regra pratica**: particione pela entidade que precisa de ordem. Se pedidos precisam de ordem, use `order_id` como partition key. Pedidos diferentes podem processar em paralelo, mas eventos do mesmo pedido ficam na mesma particao.

---

## Topics, Partitions e Consumer Groups

Este e o modelo central do Kafka e de qualquer sistema de streaming.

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

### Rebalancing

Quando um consumer entra ou sai do grupo, o Kafka redistribui partitions. Durante o rebalance:

- Processamento para brevemente
- Pode haver duplicacao temporaria (mensagens em trânsito)
- Consumer precisa lidar com partitions novas sem assumir estado anterior

**Para SRE**: rebalancing e a fonte mais comum de duplicacao e atraso em consumers Kafka. Monitore `consumer_lag` e eventos de rebalance. Se rebalances sao frequentes, investigue: heartbeat timeout muito agressivo, consumers instáveis, ou deploys sem graceful shutdown.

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

### Configuracao do producer Kafka

No Kafka, o producer tem configuracoes especificas:

- `retries`: numero maximo de tentativas
- `retry.backoff.ms`: tempo entre tentativas
- `delivery.timeout.ms`: tempo total maximo para entregar a mensagem
- `max.in.flight.requests.per.connection`: se > 1 com retries, pode reordenar mensagens

**Para SRE**: se voce ve o producer com `retries=0`, provavelmente esta perdendo mensagens. Se ve `retries=MAX_INT` sem `delivery.timeout.ms`, pode travar indefinidamente. O default seguro e retries alto com delivery timeout finito.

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

### Operacao

DLQ nao e lixao. Se a DLQ esta enchendo, **ha uma falha estrutural** no sistema:

- Bug no consumer code
- Schema incompativel entre producer e consumer
- Servico externo consistentemente fora
- Timeout muito agressivo

**Para SRE**: monitore o tamanho da DLQ como metrica critica. DLQ crescendo e sinal de problema. Tenha ferramenta de reprocessamento para mover mensagens da DLQ de volta para a fila principal apos fix.

---

## Poison Messages

Poison message e uma mensagem que **quebra qualquer consumer que tenta processa-la**.

### Sintomas

- Mesma mensagem falha sempre, independente de retry
- Consumer fica em loop: le, falha, le de novo (se auto-commit esta desligado)
- Fila para de processar -- todas as mensagens atras da poison ficam bloqueadas

### Tratamento

1. **Validar payload cedo**: rejeitar mensagens invalidas antes de tentar processar
2. **Limite de tentativas por mensagem**: apos N falhas, mover para DLQ
3. **Circuit breaker no consumer**: se X% das mensagens falham, pausar consumo e alertar
4. **Log com contexto**: registrar o payload que causou a falha para debug posterior

---

## Backpressure

Se o produtor gera mensagens mais rapido do que o consumidor processa, o sistema precisa de um mecanismo para desacelerar.

### Sem backpressure

```
Produtor (1000 msg/s) -> Fila -> Consumidor (100 msg/s)
                           |
                     Fila cresce infinitamente
                     Latencia explode
                     Memoria/disco acaba
                     Sistema cai
```

### Estrategias

| Estrategia | Como funciona | Trade-off |
|---|---|---|
| **Rate limiting no produtor** | Produtor respeita um limite de envio | Produtor pode acumular internamente |
| **Auto-scaling de consumers** | Mais consumers sobem quando a fila cresce | Custo de infra, tempo de warmup |
| **Queue size alerting** | Alerta quando fila passa de threshold | Reativo, nao preventivo |
| **Reject/throttle** | Retorna 429 para o produtor quando fila esta cheia | Produtor precisa lidar com rejeicao |

**Para SRE**: monitore `queue_depth` e `consumer_lag` como metricas primarias. Configure alarmes em thresholds que permitam acao antes do colapso. Auto-scaling de consumers baseado em queue depth e o padrao mais robusto.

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

### Regra pratica

- Um trabalho por evento, sem necessidade de replay -> **fila**
- Varios consumidores para o mesmo evento, sem replay -> **pub/sub**
- Replay, auditoria, consumer groups independentes, ordering -> **stream**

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

---

## Aprofundamento nos Livros

### Onde encontrar os PDFs

| Sigla | Livro | Caminho |
|---|---|---|
| BBG | ByteByteGo - The Big Archive | `~/Documentos/livros/livros/system-design-e-arquitetura/avancado/bytebytego-the-big-archive.pdf` |
| KDG | Kafka - The Definitive Guide | `~/Documentos/livros/livros/system-design-e-arquitetura/avancado/kafka-the-definitive-guide.pdf` |
| MSP | Microservices Architecture Design Patterns | `~/Documentos/livros/livros/system-design-e-arquitetura/intermediario/microservices-architecture-design-patterns.pdf` |
| SDA | System Design on AWS | `~/Documentos/livros/livros/system-design-e-arquitetura/intermediario/system-design-on-aws.pdf` |

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Pub/Sub messaging e a origem do Kafka | KDG | cap 1, p.1-16 | Por que filas individuais nao escalaram no LinkedIn, modelo de log distribuido |
| Kafka Producers: sync vs async, batching | KDG | cap 3, p.41-62 | Mecanica interna do producer, acks, retries, ordering, serializers |
| Consumer Groups e Partition Rebalance | KDG | cap 4, p.63-93 | Como consumers dividem trabalho, rebalance, commits, offsets, poll loop |
| Reliable Data Delivery | KDG | cap 6, p.115-133 | Replication factor, ISR, acks config, producer retries, consumer commit strategies |
| Building Data Pipelines | KDG | cap 7, p.135-156 | Timeliness, reliability, throughput, failure handling, Kafka Connect |
| Por que Kafka e rapido | BBG | p.60-62 | Zero-copy, sequential I/O, page cache, batching -- os 4 pilares de performance |
| At-most-once, at-least-once, exactly-once | BBG | p.80 | Delivery semantics com diagramas visuais claros |
| SOAP vs REST vs GraphQL vs RPC | BBG | p.62 | Comparacao visual de protocolos de comunicacao |
| How Slack decides to send a notification | BBG | p.32 | Caso real de fan-out e decisao de delivery em producao |
| Gateway Pattern | MSP | Gateway Pattern | API Gateway como ponto unico de entrada: auth, routing, rate limiting |
| Saga Pattern | MSP | Saga Pattern | Transacoes distribuidas via sequencia de eventos locais com compensacao |
| Sync vs async communication | SDA | cap 1, p.2-4 | Modelo mental de comunicacao sincrona e assincrona com diagramas de sequencia |
| Async communication em detalhe | SDA | cap 6 (livro completo) | Protocolos e mecanismos de comunicacao assincrona na AWS |

---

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

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 2 - A Promessa](../fase-02-a-promessa/README.md) - Consistencia, isolation levels, e o que acontece quando os dados mentem
