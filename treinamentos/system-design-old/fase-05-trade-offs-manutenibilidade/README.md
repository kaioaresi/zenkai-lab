# Fase 5: Trade-offs e Manutenibilidade

> Todo sistema distribuido e uma colecao de trade-offs. A diferenca entre um engenheiro junior e um senior
> nao e saber mais solucoes -- e saber justificar por que escolheu uma e abriu mao da outra.

---

## Menu da fase

| Bloco | Topicos |
|---|---|
| **Contexto** | [O que voce vai aprender](#o-que-voce-vai-aprender) · [Por que isso importa para SRE/Platform](#por-que-isso-importa-para-sreplatform) · [Arquitetura de Sistemas](#arquitetura-de-sistemas-escolhendo-fronteiras) · [Como ler esta fase](#como-ler-esta-fase) |
| **Fundamentos de decisao** | [8 Falacias](#as-8-falacias-da-computacao-distribuida) · [Back-of-Envelope](#back-of-envelope-estimation) · [Como Apresentar Trade-offs](#como-apresentar-trade-offs) · [Pull vs Push](#pull-vs-push) |
| **Cases de design** | [Sistemas Financeiros](#design-de-sistemas-financeiros) · [Core Banking](#case-core-banking) · [Flash Sales](#design-de-flash-sales) · [Votacao em Massa](#case-sistema-de-votacao-em-massa) · [Notificacoes Omnichannel](#case-notificacoes-omnichannel) · [E-commerce com Saga](#case-e-commerce-com-saga) |
| **Pratica e dominio** | [Tabela de Trade-offs](#tabela-de-trade-offs) · [Anti-patterns](#anti-patterns) · [Labs](#labs) · [Cases reais](#cases-reais-de-uso) · [Checklist](#checklist-de-competencia) |

## Cases reais por topico importante

Use estes cases como fechamento de cada bloco conceitual.

| Topico | Case real | O que observar |
|---|---|---|
| Falacias distribuidas | [AWS Builders Library - Timeouts, retries, and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/) | Rede falha, latencia varia e retry sem limite piora incidentes |
| Trade-offs de arquitetura | [InfoQ - Prime Video switched from serverless to EC2 and ECS](https://www.infoq.com/news/2023/05/prime-ec2-ecs-saves-costs/) | Microservico nao e virtude; fronteira errada aumenta custo e operacao |
| Sistemas financeiros | [Stripe - Idempotent requests](https://docs.stripe.com/api/idempotent_requests) | Dinheiro exige idempotencia, auditoria e reconciliacao |
| Flash sales | [AWS Builders Library - Avoiding insurmountable queue backlogs](https://aws.amazon.com/builders-library/avoiding-insurmountable-queue-backlogs/) | Pico de demanda exige fila, admissao, backpressure e degradacao |
| Saga | [Microsoft Azure - Saga distributed transactions](https://learn.microsoft.com/en-us/azure/architecture/patterns/saga) | Consistencia de processo longo precisa compensacao, nao lock global |

---

## O que voce vai aprender

- falacias da computacao distribuida
- back-of-envelope estimation
- PACELC
- como apresentar trade-offs
- sistemas financeiros e core banking
- flash sales
- notificacoes omnichannel
- e-commerce com saga
- casos reais aplicados

## Por que isso importa para SRE/Platform

Voce ja participou de uma revisao de arquitetura onde alguem disse "vamos usar Kafka" sem explicar por que nao SQS. Voce ja viu um sistema financeiro que escolheu consistencia eventual e perdeu dinheiro. Voce ja ouviu "a rede e confiavel" como premissa de design -- e depois ficou de plantao resolvendo o incidente.

Trade-offs sao o nucleo de system design. Cada decisao tem um custo oculto: escolher latencia baixa significa relaxar consistencia. Escolher durabilidade maxima significa aceitar throughput menor. Escolher simplicidade hoje pode significar rewrite amanha.

Para SRE/Platform, saber articular trade-offs e o que te permite:

- **Influenciar decisoes de arquitetura** antes que virem problemas em producao
- **Justificar investimento** em infraestrutura com numeros concretos (back-of-envelope)
- **Negociar SLAs realistas** com times de produto baseado no que o design suporta
- **Evitar as 8 falacias** que transformam suposicoes em incidentes

---

## Arquitetura de Sistemas: escolhendo fronteiras

Antes de discutir os casos reais, vale explicitar uma decisao que aparece por baixo de quase todos eles: **como dividir o sistema?**

```mermaid
flowchart TD
    Client[Clientes] --> Edge[Edge / API Gateway]
    Edge --> BFF[BFF por canal]
    BFF --> Domain[Camada de dominio]
    Domain --> Services[Servicos / modulos]
    Services --> Data[Dados]
    Services --> Events[Eventos]

    Edge --> Cross[Auth\nRate limit\nObservabilidade]
    Domain --> Policies[Regras de negocio]
    Data --> Storage[(Storage)]
    Events --> Broker[Broker / stream]
```

| Opcao | Quando ajuda | Quando atrapalha |
|---|---|---|
| **Monolito** | produto no inicio, dominio mudando, time pequeno | quando ownership, deploy ou escala ja pedem isolamento |
| **Modular monolith** | separa responsabilidades sem pagar o custo total de rede | quando modulos realmente precisam de autonomia de deploy |
| **Microservices** | dominios estaveis, ownership claro, escala/compliance diferentes | quando usados cedo demais e transformam simplicidade em latencia distribuida |

### Pecas que costumam entrar nessa decisao

- **API Gateway** para auth, roteamento e observabilidade de borda
- **BFF** quando canais diferentes pedem respostas diferentes
- **service-to-service communication** quando a fronteira vira chamada remota
- **DDD leve** para usar fronteiras de dominio como heuristica, nao como religiao

Aqui o foco nao e reexplicar a mecanica de API Gateway, BFF ou RPC. `API Gateway` e `BFF` agora aparecem na [Fase 1B - Fronteiras de API e Composicao](../fase-01b-fronteiras-apis/README.md), enquanto `RPC` continua na [Fase 1 - Comunicacao](../fase-01-comunicacao/README.md). O foco aqui e decidir **quando o custo operacional dessas fronteiras se paga**.

### Regra pratica

Se dois modulos mudam sempre juntos, escalam juntos e falham juntos, separa-los cedo demais tende a aumentar acoplamento via rede em vez de reduzir acoplamento real.

---

## Como ler esta fase

Esta fase funciona melhor se voce alternar entre principio e caso real: primeiro entenda as `falacias`, `estimativas` e `trade-offs`; depois use os estudos de caso para ver quando essas escolhas realmente se pagam ou viram custo operacional.

---

## As 8 Falacias da Computacao Distribuida

Em 1994, L. Peter Deutsch (e mais tarde James Gosling) documentaram 8 suposicoes que todo engenheiro faz quando comeca a trabalhar com sistemas distribuidos. **Todas estao erradas.**

### 1. A rede e confiavel

Pacotes se perdem, conexoes caem, switches falham. Em 2017, um erro de configuracao no S3 us-east-1 derrubou metade da internet. **Consequencia para SRE**: todo call externo precisa de timeout, retry com backoff, e circuit breaker. Se voce nao projetou para falha de rede, voce projetou para incidente.

### 2. A latencia e zero

Uma chamada local leva nanosegundos. Uma chamada entre servicos no mesmo datacenter leva ~500us. Entre regioes, ~150ms. **Consequencia para SRE**: cada hop de rede adicionado na arquitetura multiplica latencia. Microservicos excessivos transformam latencia local em latencia distribuida acumulada.

### 3. A largura de banda e infinita

Links saturam. Transferir 1TB entre regioes leva horas e custa dinheiro. **Consequencia para SRE**: payload inflado (JSON verboso, campos desnecessarios, logs excessivos) consome bandwidth que parece infinita ate o dia que nao e.

### 4. A rede e segura

Todo pacote pode ser interceptado, modificado ou injetado. **Consequencia para SRE**: mTLS entre servicos, zero trust networking, e segmentacao de rede nao sao opcionais -- sao baseline.

### 5. A topologia nao muda

IPs mudam, instancias sobem e descem, AZs ficam indisponiveis. **Consequencia para SRE**: hardcodar enderecos e projetar para falha. Service discovery e DNS dinamico existem porque a topologia muda constantemente.

### 6. Existe um unico administrador

Em cloud, multiplos times, vendors e provedores controlam pedacos diferentes da rede. **Consequencia para SRE**: voce nao controla a rede entre seu servico e a API do parceiro. Projete assumindo que a outra ponta pode mudar comportamento sem aviso.

### 7. O custo de transporte e zero

Serializar, enviar, deserializar, validar -- tudo custa CPU, memoria e tempo. **Consequencia para SRE**: protocolos binarios (protobuf, gRPC) existem porque o custo de transportar JSON verboso em alto throughput e real e mensuravel.

### 8. A rede e homogenea

Sua rede usa diferentes protocolos, MTUs, firewalls, proxies e load balancers. **Consequencia para SRE**: um pacote que funciona em dev pode fragmentar em producao por diferenca de MTU. Testar apenas em rede local nao valida o comportamento real.

**Regra pratica**: revise cada falacia contra o sistema que voce opera hoje. Onde voce esta assumindo que uma delas e verdade? Esse e seu proximo ponto de falha.

---

## Back-of-Envelope Estimation

Antes de defender qualquer decisao de design, voce precisa de numeros. Nao numeros exatos -- **ordens de grandeza** que validam ou invalidam uma abordagem.

A Fase 0 apresentou estimativas como fundamento. Aqui elas viram ferramenta de defesa: voce usa os numeros para justificar uma decisao arquitetural, rejeitar complexidade prematura ou provar que uma solucao simples basta.

### O Framework

1. **Esclarecer requisitos**: quantos usuarios, quantas operacoes, qual SLA
2. **Estimar QPS**: usuarios * operacoes/dia / 86400 = QPS medio. Pico = 2-5x medio
3. **Estimar storage**: tamanho medio por registro * volume * retencao
4. **Estimar bandwidth**: QPS * tamanho medio por request/response
5. **Estimar memoria (cache)**: regra 80/20 -- 20% dos dados geram 80% dos acessos

### Exemplo: sistema de notificacoes push

- 50M usuarios ativos/dia, 5 notificacoes/dia cada = 250M notificacoes/dia
- QPS medio: 250M / 86400 = ~2900/s. Pico (horario nobre): ~10.000/s
- Cada notificacao: ~1KB (payload + metadata) = 250GB/dia de throughput
- Retencao 30 dias: 7.5TB de storage
- Cache de device tokens (50M * 200B): ~10GB em memoria

Esses numeros te dizem: precisa de sistema distribuido, nao cabe em um servidor. Kafka ou SQS para buffer de picos. Redis para cache de tokens. Isso e estimation guiando design -- **numeros antes de diagramas**.

### Numeros de referencia

| Operacao | Latencia |
|---|---|
| L1 cache | ~1 ns |
| Main memory | ~100 ns |
| SSD random read | ~16 us |
| Round trip no datacenter | ~500 us |
| Read 1 MB de SSD | ~1 ms |
| HDD seek | ~10 ms |
| Round trip intercontinental | ~150 ms |

| Escala | Valor |
|---|---|
| 1 dia em segundos | 86.400 (~100K) |
| 1 QPS sustentado | ~2.5M requests/mes |
| 1 GB/s sustentado | ~2.5 PB/mes |
| 99.99% uptime | ~52 min downtime/ano |

---

## Como Apresentar Trade-offs

Em entrevistas de system design e revisoes de arquitetura, a habilidade mais valiosa nao e ter a resposta certa -- e **demonstrar que voce avaliou alternativas e sabe o custo de cada uma**.

### O Framework de Apresentacao

1. **Identifique a decisao**: "Precisamos escolher entre X e Y"
2. **Liste criterios**: latencia, consistencia, custo, complexidade operacional, time-to-market
3. **Avalie cada opcao contra os criterios**: use tabela, nao texto corrido
4. **Declare a recomendacao e o motivo**: "Recomendo X porque o criterio dominante e Z"
5. **Explicite o que voce esta abrindo mao**: "Estamos aceitando [custo] em troca de [beneficio]"

### PACELC: a extensao pratica do CAP

**Por que existe**: o CAP theorem descreve o que acontece **durante uma partition de rede**. Mas partitions sao eventos raros. O que o sistema faz na operacao **normal** (sem partition)? PACELC responde essa pergunta.

**Como funciona**: PACELC divide o comportamento em dois casos:

```
P (Partition ocorre):
  Sistema escolhe entre:
  A (Availability) -- continua respondendo, pode ter dados stale
  C (Consistency)  -- para ou rejeita ate partition resolver

E (Else -- operacao normal, sem partition):
  Sistema escolhe entre:
  L (Latency)     -- responde rapido, pode relaxar consistencia
  C (Consistency) -- garante consistencia, aceita latencia maior
```

**Sistemas reais no modelo PACELC**:

| Sistema | P: A ou C? | E: L ou C? | Descricao |
|---|---|---|---|
| DynamoDB (default) | A | L | AP durante partition, eventual consistency no normal |
| DynamoDB (ConsistentRead) | A | C | AP durante partition, forte no normal (custo 2x) |
| PostgreSQL sync replication | C | C | CP durante partition, forte no normal (espera replica) |
| Cassandra (ONE) | A | L | AP e baixa latencia em tudo |
| Cassandra (QUORUM) | C | C | CP e latencia maior em tudo |
| etcd/ZooKeeper | C | C | Sempre CP, sempre espera consenso |
| MongoDB (primario) | C | L | CP durante partition, leitura local no normal |

**Por que PACELC importa mais que CAP para SRE**: na pratica, voce opera o sistema 99.99% do tempo **sem partition** (no "E" do PACELC). A latencia vs consistencia do caso normal e o que define a experiencia do usuario diariamente. CAP e um cenario de emergencia. PACELC e o comportamento do dia a dia.

**Para SRE**: ao escolher consistencia tunavel (DynamoDB, Cassandra), o PACELC te ajuda a decidir: use L (latencia baixa) para operacoes de leitura que toleram stale (feed, catalogo), use C (consistencia forte) para operacoes criticas (checkout, saldo). Misturar os dois dentro do mesmo servico e uma habilidade de staff-level.

### Exemplo: escolher entre polling e push para dashboard real-time

| Criterio | Polling (pull) | WebSocket (push) |
|---|---|---|
| Latencia de atualizacao | Depende do intervalo (1-30s) | Sub-segundo |
| Carga no servidor | Alta (requests repetidos, maioria sem dados novos) | Baixa (envia so quando tem dado novo) |
| Complexidade de infra | Baixa (HTTP stateless) | Alta (conexoes persistentes, state management) |
| Escalabilidade | Facil de escalar horizontalmente | Requer sticky sessions ou pub/sub backend |
| Resiliencia a falha | Simples (proximo poll recupera) | Precisa de reconnect logic |

**Recomendacao**: para dashboard com <100 usuarios simultaneos, polling de 5s e suficiente e operacionalmente simples. Para >10K usuarios com requisito de sub-segundo, WebSocket com Redis pub/sub no backend.

---

## Pull vs Push

Dois modelos fundamentais de distribuicao de dados que aparecem em todo lugar: APIs, messaging, caching, CDN, monitoring.

### Pull (Polling)

O consumidor **pede** dados periodicamente. Simples, stateless, facil de debugar. Despertica recursos quando nao ha dados novos.

**Onde aparece**: Prometheus scraping metricas, cliente HTTP fazendo polling de API, consumer Kafka fazendo poll(), CDN pull-through cache.

### Push

O produtor **envia** dados quando disponiveis. Eficiente em bandwidth, baixa latencia, mas requer que o produtor conheca os consumidores e gerencie conexoes.

**Onde aparece**: webhooks, WebSocket, server-sent events, SNS push notification, Graphite push de metricas.

### Trade-off central

| Aspecto | Pull | Push |
|---|---|---|
| Latencia | Limitada pelo intervalo de polling | Imediata |
| Eficiencia de rede | Baixa (muitos requests vazios) | Alta (so envia quando necessario) |
| Controle de flow | No consumidor (backpressure natural) | No produtor (pode sobrecarregar consumidor) |
| Complexidade | Baixa | Alta (state de conexoes, retry de delivery) |
| Observabilidade | Facil (request/response stateless) | Dificil (conexoes persistentes, estado distribuido) |

**Regra pratica de SRE**: pull e mais facil de operar e debugar. Push e mais eficiente e rapido. Se voce nao tem requisito forte de latencia real-time, comece com pull. Prometheus escolheu pull por design -- e operacionalmente mais simples do que push-based monitoring.

---

## Design de Sistemas Financeiros

Sistemas financeiros sao o caso extremo de trade-offs: **errar significa perder dinheiro ou violar regulacao**. As decisoes aqui sao diferentes de um sistema de conteudo ou analytics.

### Principios inegociaveis

1. **Idempotencia obrigatoria**: toda operacao financeira deve ser segura para retry. Uma cobranca duplicada e incidente critico.
2. **Auditoria completa**: toda mutacao de estado precisa de log imutavel. Nao e opcional -- e regulatorio.
3. **Consistencia forte onde importa**: saldo, transacoes, reservas exigem consistencia forte. Feed de atividade pode ser eventual.
4. **Reconciliacao como rotina**: sistemas financeiros assumem que discrepancias vao acontecer. Reconciliacao batch (diaria, horaria) e o safety net.

### Anatomia de um pagamento

```
Cliente -> API Gateway -> Payment Service -> Validacao
                                |
                          [Idempotency check]
                                |
                    +-----------+-----------+
                    |                       |
              Reserva (hold)          Notificacao
                    |                  (async, eventual)
                    |
              Captura (confirm)
                    |
              Ledger (registro imutavel)
                    |
              Reconciliacao (batch)
```

**Decisoes criticas**:
- **Two-phase: reserve then capture** -- nao cobre direto. Reserve primeiro, confirme depois. Se algo falha entre os dois passos, o hold expira e o dinheiro volta.
- **Idempotency key por operacao** -- o cliente envia um ID unico. Se a mesma key chega duas vezes, retorna o resultado da primeira execucao.
- **Ledger append-only** -- nunca altere um registro de transacao. Para corrigir, crie uma nova entrada de estorno.

### Trade-offs especificos

| Decisao | Ganho | Custo |
|---|---|---|
| Consistencia forte no saldo | Corretude, compliance | Latencia maior, throughput menor |
| Two-phase (reserve + capture) | Seguranca contra cobranca incorreta | Complexidade de estado, timeouts de reserva |
| Ledger append-only | Auditoria, rastreabilidade | Storage crescente, queries mais complexas |
| Reconciliacao batch | Detecta discrepancias | Custo operacional, delay na deteccao |

---

## Case: Core Banking

Core banking e mais rigoroso que um payment checkout comum. O sistema precisa manter contas, saldos, lancamentos, transferencias, limites, bloqueios, conciliacao e auditoria sob regras regulatorias.

### Modelo mental

- **Ledger append-only** e source of truth: nao edite saldo historico.
- **Saldo materializado** e uma projecao: serve leitura rapida, mas pode ser reconstruido do ledger.
- **Lancamento dobrado**: toda movimentacao tem debito e credito. O sistema precisa fechar em zero.
- **Idempotencia por comando**: transferencia repetida com mesma chave retorna o mesmo resultado.
- **Reconciliacao diaria**: compara ledger interno, processadores externos, bancos parceiros e extratos.

```
TransferCommand(idempotency_key)
        |
        v
Validation -> Account Lock/Version Check -> Append Ledger Entries
        |                                      |
        |                                      v
        +------------------------------> Balance Projection
                                               |
                                               v
                                      Reconciliation Jobs
```

### Trade-off central

Core banking geralmente aceita menor throughput em troca de corretude, rastreabilidade e previsibilidade. Feed, notificacao e analytics podem ser eventuais; saldo disponivel e ledger nao.

---

## Design de Flash Sales

Flash sale e o oposto do sistema financeiro em filosofia: **velocidade e disponibilidade dominam**, mas voce ainda nao pode vender mais do que tem (overselling).

### O problema

- 100K usuarios acessam simultaneamente para comprar 1000 unidades
- Pico de QPS pode ser 100x o normal em segundos
- Se o sistema cair, o prejuizo e de reputacao e receita
- Se vender mais do que o estoque, o prejuizo e financeiro e logistico

### Estrategias

1. **Rate limiting agressivo na borda**: CDN e API Gateway filtram antes de chegar no backend. Captcha, fila virtual, sala de espera.
2. **Pre-aquecimento de cache**: dados de produto e estoque em Redis antes do evento. Zero reads no banco durante o pico.
3. **Decrement atomico de estoque**: `DECR` no Redis e atomico. Se retornar >= 0, usuario ganhou. Se < 0, estoque acabou. Zero locks no banco.
4. **Processamento assincrono do pedido**: o "ganhou" e sincrono (fast path). O "processa pagamento e logistica" e assincrono (slow path via fila).
5. **Separacao read/write**: pagina de produto e read-heavy (CDN/cache). Compra e write-heavy (backend dedicado).

### Arquitetura simplificada

```
Usuarios -> CDN (pagina estatica) -> API Gateway (rate limit)
                                          |
                                    [Fila virtual / sala de espera]
                                          |
                                    Stock Service (Redis DECR)
                                          |
                                   +----- | -----+
                                   |             |
                              Ganhou         Esgotado
                                   |             |
                            Queue (async)   Resposta 200
                                   |        "esgotado"
                            Payment + Order
                            (processamento normal)
```

### Trade-offs de flash sale

| Decisao | Ganho | Custo |
|---|---|---|
| Fila virtual na borda | Protege backend, UX controlada | Complexidade de implementacao, latencia percebida |
| Estoque no Redis | Atomicidade sem lock, latencia sub-ms | Redis e SPOF se nao for cluster, dados volateis |
| Pedido assincrono | Backend nao precisa aguentar pico write | Usuario espera confirmacao, precisa de UX de "processando" |
| Rate limit agressivo | Sistema sobrevive | Usuarios legitimos podem ser bloqueados |

---

## Case: Sistema de Votacao em Massa

Um sistema de votacao estilo reality show tem caracteristicas proprias: picos extremos em janelas curtas, alta exposicao publica, risco de fraude e resultado que precisa ser explicavel.

### Decisoes principais

- **Ingestao altamente disponivel**: aceitar votos rapidamente, com validacao minima no caminho critico.
- **Deduplicacao e antifraude**: limitar por usuario/dispositivo/IP/regra de negocio.
- **Fila/stream no write path**: separar recebimento do voto de agregacao.
- **Agregacao eventual**: contador em tempo real pode ser aproximado; resultado oficial vem de job auditavel.
- **Rate limiting na borda**: absorver bots antes do backend.
- **Auditoria**: armazenar eventos brutos por janela para recontagem.

```
CDN/WAF -> API Gateway(rate limit) -> Vote Ingest -> Stream
                                                 -> Raw Vote Storage
Stream -> Dedup/Aggregator -> Live Counter
Raw Vote Storage -> Audit/Recount -> Official Result
```

**Trade-off**: consistencia forte em cada voto derruba throughput. O desenho maduro aceita ingestao eventual, mas garante auditoria e recontagem deterministica.

---

## Case: Notificacoes Omnichannel

Omnichannel significa escolher e coordenar canais como email, SMS, push, WhatsApp e in-app. O problema nao e apenas enviar mensagens; e respeitar preferencia, prioridade, custo, janela de contato, deduplicacao e fallback.

### Componentes

- **Preference service**: canal permitido, opt-in/opt-out, idioma, horario.
- **Template service**: conteudo versionado por canal.
- **Decision engine**: escolhe canal por prioridade, custo e urgencia.
- **Channel adapters**: integracoes com provedores externos.
- **Retry e DLQ por canal**: SMS e email falham de formas diferentes.
- **Deduplicacao cross-channel**: nao enviar email e push duplicados se a regra diz "apenas um contato".

```
Evento -> Notification Orchestrator
             |-> Preferences
             |-> Templates
             |-> Decision Engine
                    |-> Email Queue -> Provider
                    |-> SMS Queue   -> Provider
                    |-> Push Queue  -> Provider
                    |-> WhatsApp    -> Provider
```

**Trade-off**: orquestracao central facilita politica global, mas vira ponto critico. Coreografar por eventos reduz acoplamento, mas torna rastreabilidade e dedup mais dificeis.

---

## Case: E-commerce com Saga

Checkout de e-commerce cruza estoque, pagamento, pedido, nota fiscal, antifraude e notificacao. Uma transacao ACID unica entre todos esses sistemas e fragil. Saga divide o fluxo em transacoes locais com compensacoes.

```
CreateOrder
  -> ReserveInventory
  -> AuthorizePayment
  -> ConfirmOrder
  -> EmitInvoice
  -> NotifyCustomer

Compensacoes:
  PaymentFailed -> ReleaseInventory -> CancelOrder
  InvoiceFailed -> RefundPayment -> ReleaseInventory -> CancelOrder
```

### Decisoes

- Use **orquestracao** quando voce precisa de visibilidade central do estado da saga.
- Use **coreografia** quando os dominios sao independentes e o fluxo e simples.
- Cada passo precisa ser **idempotente**.
- Cada evento precisa ter **correlation_id** para tracing e suporte.
- Estados intermediarios devem ser visiveis para atendimento: `PENDING_PAYMENT`, `RESERVED`, `CONFIRMED`, `CANCELLED`.

---

## Tabela de Trade-offs

| Decisao | Ganho | Perda |
|---|---|---|
| Consistencia forte vs eventual | Corretude garantida | Latencia e disponibilidade reduzidas |
| Pull vs push | Simplicidade operacional (pull) | Latencia de atualizacao (pull), complexidade (push) |
| Estimation antes de design | Decisoes baseadas em dados | Tempo de analise antes de comecar |
| Two-phase payment | Seguranca financeira | Complexidade de estado e timeouts |
| Estoque em cache (flash sale) | Performance extrema | Risco de inconsistencia, SPOF |
| Rate limit agressivo | Sistema sobrevive a picos | Falsos positivos bloqueiam usuarios validos |
| Ledger append-only | Auditoria e compliance | Storage crescente, queries complexas |
| Fila virtual | UX controlada sob carga | Implementacao complexa, latencia percebida |
| Core banking com ledger append-only | Corretude e auditoria | Queries e reprocessamento mais complexos |
| Votacao com agregacao eventual | Aguenta picos extremos | Resultado ao vivo pode divergir do oficial |
| Omnichannel orquestrado | Politica global e dedup centralizados | Orquestrador vira componente critico |
| Saga em checkout | Evita transacao distribuida forte | Estados intermediarios e compensacoes complexas |

---

## Anti-patterns

### 1. Ignorar as falacias

Assumir que a rede e confiavel, que latencia e zero, que bandwidth e infinita. Cada falacia ignorada e um incidente futuro. **Correcao**: revise as 8 falacias contra cada decisao de design. Pergunte: "o que acontece se essa suposicao for falsa?"

### 2. Estimation por sentimento

"Acho que aguenta" nao e estimation. Sem numeros, voce nao sabe se precisa de 1 servidor ou 100. **Correcao**: faca back-of-envelope antes de qualquer decisao de infra. Ordens de grandeza bastam.

### 3. Trade-off sem explicitar o custo

Dizer "vamos usar Kafka" sem explicar o que voce esta ganhando e o que esta perdendo. **Correcao**: toda decisao de design deve ter a frase "estamos aceitando [custo] em troca de [beneficio]".

### 4. Tratar sistema financeiro como CRUD

Aplicar o mesmo padrao de um CRUD de conteudo para pagamentos. Sem idempotencia, sem auditoria, sem reconciliacao. **Correcao**: sistemas financeiros tem requisitos proprios e inegociaveis. Trate como dominio especial.

### 5. Flash sale sem pre-aquecimento

Lancar uma flash sale sem cache aquecido, sem rate limiting, sem fila virtual. O sistema cai nos primeiros 10 segundos. **Correcao**: pre-aqueca cache, configure rate limits, implemente fila virtual. Teste com carga sintetica antes do evento.

### 6. Push sem backpressure

Implementar push para milhares de consumidores sem mecanismo de backpressure. Consumidores lentos acumulam mensagens, memoria explode. **Correcao**: implemente backpressure (drop, buffer com limite, throttle) em qualquer sistema push.

---

## Labs

| Lab | Arquivo | O que exercita |
|---|---|---|
| Teorema CAP na pratica | `labs-golang/lab_05_cap_theorem/main.go` | Cluster de 3 nos com replicacao -- observe trade-off entre consistencia e disponibilidade |
| Teste de CAP | `labs-golang/lab_05_cap_test/main.go` | Teste automatizado que simula partition e valida comportamento CP vs AP |

### Como rodar

```bash
# Terminal 1: suba o cluster de 3 nos
cd labs-golang/lab_05_cap_theorem && go run main.go

# Terminal 2: rode os testes de CAP
cd labs-golang/lab_05_cap_test && go run main.go
```

### O que observar

1. **Sem partition**: todos os nos respondem com dados consistentes, latencia baixa
2. **Com partition simulada**: no modo CP, nos isolados recusam leituras (indisponivel mas consistente). No modo AP, nos isolados respondem com dados potencialmente stale (disponivel mas inconsistente)
3. **Apos recuperacao**: observe quanto tempo leva para convergir e como o sistema reconcilia

O objetivo e **sentir** o trade-off CAP na pratica. Nao e teoria -- e o que acontece quando a rede falha entre seus nos.

### Modelo de Diagnostico: Design Review de Trade-offs

Situacao real:

```text
O time quer escolher entre CP e AP durante uma partition.
Ao mesmo tempo, alguem sugere Kafka, microservicos e multi-regiao sem declarar requisitos.
Seu papel e conduzir um design review: problema, evidencias, alternativas, decisao e custo.
```

Antes de defender uma arquitetura, diagnostique:

1. Qual requisito e inegociavel: disponibilidade, consistencia, latencia, custo ou simplicidade?
2. O sistema esta em partition ou em operacao normal?
3. A decisao e CAP ou PACELC?
4. Qual impacto para o usuario se o dado ficar stale?
5. Qual impacto se a operacao for recusada?
6. Qual volume estimado de QPS, storage e bandwidth?
7. A equipe consegue operar a complexidade proposta?

Use esta leitura para classificar:

| Evidencia | Decisao provavel |
|---|---|
| saldo, pagamento ou estoque critico | favorecer CP/consistencia |
| feed, analytics ou recomendacao | favorecer AP/disponibilidade |
| pico previsivel e extremo | fila, backpressure e pre-warming |
| baixa maturidade operacional | manter arquitetura simples |
| requisitos vagos | parar e estimar antes de escolher servico |
| proposta sem custo declarado | trade-off incompleto |

Roteiro da analise:

```text
1. Rode o lab de CAP.
2. Compare comportamento CP e AP durante partition.
3. Declare requisitos e premissas numericas.
4. Liste 2 ou 3 alternativas viaveis.
5. Escolha uma e explique o custo.
6. Diga explicitamente o que voce nao faria agora.
```

Se nao puder rodar o lab, use as evidencias prontas em
[`exercicios/evidencias/desafio_05_resultados_exemplo.md`](../exercicios/evidencias/desafio_05_resultados_exemplo.md).

### Desafio da fase

Depois de rodar os labs ou analisar as evidencias prontas, faca o
[Desafio 05 - Design Review de Trade-offs](../exercicios/desafio_05_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_05_template.md`](../exercicios/resposta_desafio_05_template.md)
e avalie com a rubrica em [`exercicios/desafio_05_rubrica.md`](../exercicios/desafio_05_rubrica.md).

---

## Aprofundamento nos Livros

Os titulos dos livros e caminhos dos PDFs estao centralizados em [REFERENCIAS.md](../REFERENCIAS.md). As tabelas abaixo ainda usam atalhos curtos para economizar espaco.

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Tradeoff latencia vs consistencia | BBG | p.67 | Como diferentes niveis de consistencia impactam latencia e quando relaxar cada um |
| System Design Interview Tips | BBG | p.139 | Framework para apresentar trade-offs em entrevistas e revisoes de arquitetura |
| Back-of-envelope estimation | BBG | p.157 | Metodo sistematico para estimar QPS, storage, bandwidth com numeros reais |
| Reliability guarantees vs performance | KDG | cap 6, p.115-133 | Trade-off entre replication factor, acks e throughput no Kafka |
| Building Data Pipelines: considerations | KDG | cap 7, p.135-156 | Decisoes de timeliness, reliability e throughput em pipelines de dados |
| Design a payment system | BBG | p.153 | Arquitetura completa de sistema de pagamentos com idempotencia e reconciliacao |
| Design a flash sale system | BBG | p.155 | Estrategias para lidar com picos extremos sem overselling |
| Pull vs push models | BBG | p.117 | Comparacao detalhada de modelos de distribuicao de dados |
| Notification flow | BBG | p.32, p.107-110 | Decisoes de envio, email receiving/sending flow e padroes de notificacao |
| Saga Pattern | MSP | Saga Pattern | Transacoes distribuidas via passos locais e compensacoes |
| Como Big Tech avalia system design | CTI | completo | Framework de avaliacao, o que entrevistadores procuram, como estruturar respostas |
| Fallacies of Distributed Computing | SDA | cap 1, p.20-22 | As 8 falacias com mapeamento para AWS Well-Architected Framework |
| System Design Trade-offs completos | SDA | cap 1, p.22-26 | Time vs space, latency vs throughput, performance vs scalability, CAP e PACELC |
| System Design Guidelines | SDA | cap 1, p.27-30 | Modularity (KISS), metrics, TINSTAAFL -- principios para avaliar trade-offs |

---

## Livros usados neste modulo

- System Design on AWS
- ByteByteGo - The Big Archive
- Cracking GAAM Technical Interviews
- Microservices Architecture Design Patterns

---

## Cases reais de uso

### Case 1: Prime Video e a volta para um monolito operacional

Fonte oficial:

- [Prime Video Tech - Scaling up the Prime Video audio/video monitoring service and reducing costs by 90%](https://www.primevideotech.com/video-streaming/scaling-up-the-prime-video-audio-video-monitoring-service-and-reducing-costs-by-90)

**Contexto**

O servico de monitoramento de qualidade de audio/video do Prime Video usava componentes distribuidos e orquestracao serverless. Em alta escala, o custo de orquestracao e transferencia intermediaria ficou alto, e havia gargalos para monitorar todos os streams desejados.

**Design**

```mermaid
flowchart LR
    Stream[Live stream] --> App[Single process app]
    App --> Decode[Decode frames]
    App --> Detectors[Defect detectors]
    App --> Result[Analysis result]
    App --> ECS[ECS on EC2]
```

**Por que esse design faz sentido**

- remove transferencia intermediaria via storage quando os dados podiam ficar em memoria
- reduz custo de orquestracao por segundo de stream analisado
- simplifica fluxo operacional mantendo escala por replicas do processo
- mostra que microservicos nao sao sempre a resposta mais barata ou mais simples

**Licao para o dia a dia**

Arquitetura distribuida se paga quando ha ownership, escala ou evolucao independentes. Se os componentes mudam juntos, escalam juntos e trocam muito dado intermediario, um modulo/processo unico pode ser mais simples, rapido e barato.

### Case 2: Amazon e fallback que piorou uma falha

Fonte oficial:

- [Amazon Builders' Library - Avoiding fallback in distributed systems](https://aws.amazon.com/builders-library/avoiding-fallback-in-distributed-systems/)

**Contexto**

A Amazon relata um caso antigo em que o site usava cache para velocidade de entrega. Quando caches falharam, a aplicacao caiu para um fallback que consultava diretamente o banco. O fallback intuitivo amplificou carga, travou o banco e aumentou o escopo do incidente.

**Design**

```mermaid
flowchart TD
    Web[Web servers] --> Cache[Cache local]
    Cache --> DB[Supply chain DB]
    Cache -- falha --> Fallback[Fallback direto ao DB]
    Fallback --> Overload[DB overload]
    Overload --> Outage[Outage ampliado]
```

**Por que esse design falhou**

- fallback raramente executado nao tinha confiabilidade provada
- caminho alternativo nao suportava o volume real
- falha parcial virou falha sistemica
- o design violou a pergunta: se o banco aguenta direto, por que cache existe?

**Licao para o dia a dia**

Todo fallback precisa ser tratado como modo operacional real, testado e dimensionado. Caso contrario, prefira fail fast, load shedding, dados precomputados, failover exercitado ou degradacao explicita. Fallback nao testado e divida operacional escondida.

## Checklist de Competencia

Antes de avancar para a Fase 6, voce deve saber responder:

- [ ] Qual a diferenca entre CAP theorem e PACELC? Por que PACELC e mais relevante para o dia a dia operacional?
- [ ] Cite as 8 falacias da computacao distribuida e explique como 3 delas ja causaram problemas em sistemas que voce operou
- [ ] Dado um sistema com 10M usuarios e 20 requests/dia, estime QPS medio, pico, storage anual e cache necessario
- [ ] Qual a diferenca entre pull e push? Quando voce escolhe cada um? Por que Prometheus escolheu pull?
- [ ] Como voce apresenta um trade-off em revisao de arquitetura? Qual framework voce usa?
- [ ] Por que sistemas financeiros exigem idempotencia obrigatoria e ledger append-only?
- [ ] O que e two-phase (reserve + capture) e por que nao cobrar direto?
- [ ] Desenhe a arquitetura de uma flash sale para 100K usuarios e 1000 unidades. Onde esta o gargalo?
- [ ] O que e backpressure e por que e critico em sistemas push?
- [ ] Como voce desenharia core banking com ledger append-only e reconciliacao?
- [ ] Por que um sistema de votacao em massa deve separar ingestao, agregacao ao vivo e resultado oficial?
- [ ] Quais componentes sao necessarios em notificacoes omnichannel?
- [ ] Como uma saga de checkout compensa falhas em estoque, pagamento e pedido?
- [ ] O que os cases Prime Video e Amazon fallback ensinam sobre trade-offs que parecem bons no diagrama, mas caros em producao?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 6 - Performance e Cache](../fase-06-performance-cache/README.md) - Caching, hierarquia de memoria e estrategias de performance
