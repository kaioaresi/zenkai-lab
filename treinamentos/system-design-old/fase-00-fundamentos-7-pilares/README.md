# Fase 0: Fundamentos dos 7 Pilares

> Se voce opera sistemas em producao, voce ja faz system design -- so que sem vocabulario formal.
> Esta fase te da o modelo mental e a linguagem tecnica para transformar decisoes intuitivas em decisoes deliberadas.

---

## Menu da fase

| Bloco | Topicos |
|---|---|
| **Contexto** | [O que voce vai aprender](#o-que-voce-vai-aprender) · [Por que isso importa para SRE/Platform](#por-que-isso-importa-para-sreplatform) · [Como ler esta fase](#como-ler-esta-fase) |
| **Modelo mental** | [O que e System Design](#o-que-e-system-design) · [Requisitos Funcionais vs Nao-Funcionais](#requisitos-funcionais-vs-nao-funcionais) · [Os 7 Pilares Fundamentais](#os-7-pilares-fundamentais) · [CAP na Pratica](#o-teorema-cap-na-pratica) |
| **Medicao e estimativa** | [PACELC](#pacelc-o-que-acontece-quando-nao-ha-partition) · [Numeros que Todo SRE Deve Saber](#numeros-que-todo-sre-deve-saber) · [Back-of-Envelope Estimation](#back-of-envelope-estimation) |
| **Fluxo de sistema** | [Mapa Mental](#mapa-mental-componentes-de-um-sistema-em-producao) · [Fundamentos de Rede](#fundamentos-de-rede-que-voce-precisa-dominar) · [Load Balancers e Proxies Reversos](#load-balancers-e-proxies-reversos) |
| **Pratica e dominio** | [Labs](#labs) · [Desafio da fase](#desafio-da-fase) · [Aprofundamento](#aprofundamento-nos-livros) · [Cases reais](#cases-reais-de-uso) · [Checklist](#checklist-de-competencia) |

## Cases reais por topico importante

Use estes cases como fechamento de cada bloco conceitual.

| Topico | Case real | O que observar |
|---|---|---|
| System design e requisitos nao-funcionais | [Google SRE - Service Level Objectives](https://sre.google/sre-book/service-level-objectives/) | SLO transforma requisito abstrato em contrato operacional mensuravel |
| CAP/PACELC | [Amazon Dynamo paper](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf) | Alta disponibilidade exige escolhas explicitas de consistencia |
| Latencia e numeros de referencia | [AWS Builders Library - Timeouts, retries, and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/) | Percentis, timeouts e retries viram decisoes de arquitetura |
| Load balancers e proxies | [NGINX - Reverse Proxy](https://docs.nginx.com/nginx/admin-guide/web-server/reverse-proxy/) | Proxy e load balancer sao parte do caminho critico, nao detalhe de infraestrutura |

---

## O que voce vai aprender

- o que e system design
- requisitos funcionais vs nao-funcionais
- os 7 pilares do curso
- CAP e PACELC como limites de decisao
- numeros de latencia e throughput
- back-of-envelope estimation
- trade-offs fundamentais
- mapa de componentes e request flow
- fundamentos de rede: TCP/IP e DNS basico

## Por que isso importa para SRE/Platform

Voce ja recebeu um alerta de madrugada porque um servico nao escalou. Voce ja viu um deploy derrubar producao porque ninguem pensou no rollback. Voce ja discutiu se "bota mais maquina" resolve ou se o problema e arquitetural.

System Design e exatamente isso: o conjunto de decisoes sobre **como componentes se conectam, onde dados ficam, o que acontece quando algo falha, e como o sistema cresce**. A diferenca entre um SRE que apaga incendio e um que previne incendio esta na capacidade de avaliar essas decisoes antes que elas virem alertas.

---

## Como ler esta fase

Esta fase funciona como base do resto do curso. Leia nesta ordem:

1. `o que e system design` e `requisitos`
2. `7 pilares` e `CAP/PACELC`
3. `latencia, throughput e estimation`
4. `mapa de componentes` e `fundamentos de rede`

Se alguma fase posterior parecer abstrata demais, volte para esta. Ela nao existe para esgotar cada topico, e sim para criar o vocabulario e o modelo mental que o restante da trilha vai reutilizar.

---

## Parte 1 - Construindo o Modelo Mental

## O que e System Design

System Design e o processo de definir a **arquitetura, componentes, fluxos de dados e mecanismos de resiliencia** de um sistema para satisfazer requisitos funcionais e nao-funcionais.

```mermaid
flowchart TD
    Requirements[Requisitos\nfuncionais e nao-funcionais] --> Architecture[Arquitetura]
    Architecture --> Communication[Comunicacao]
    Architecture --> Data[Dados]
    Architecture --> Resilience[Resiliencia]
    Architecture --> Scale[Escala]
    Architecture --> Operations[Operacao]

    Communication --> Tradeoffs[Trade-offs]
    Data --> Tradeoffs
    Resilience --> Tradeoffs
    Scale --> Tradeoffs
    Operations --> Tradeoffs

    Tradeoffs --> Decision[Decisao explicita\ncom custo conhecido]
```

Nao e sobre codigo. E sobre **decisoes**:

- **Como** os componentes se comunicam (sync, async, event-driven)
- **Onde** os dados vivem e como sao replicados
- **O que** acontece quando um componente falha
- **Quando** escalar e qual estrategia usar (vertical, horizontal, auto)
- **Quanto** custa cada decisao em latencia, consistencia, complexidade operacional

Para SRE/Platform, system design e o que determina se o sistema que voce opera vai ser previsivel e observavel, ou se vai ser uma caixa-preta que te acorda as 3h da manha.

---

## Requisitos Funcionais vs Nao-Funcionais

Antes de falar de banco, cache, fila ou load balancer, voce precisa saber **o que o sistema precisa fazer** e **sob quais restricoes ele precisa fazer isso**.

| Tipo | Pergunta | Exemplos |
|---|---|---|
| **Funcional** | O que o sistema precisa entregar? | criar pedido, autenticar usuario, emitir nota, gerar relatorio |
| **Nao-funcional** | Em quais limites e condicoes isso precisa acontecer? | latencia < 200ms, 99.9% de disponibilidade, RPO=0, custo maximo mensal |

**Erro comum**: desenhar a arquitetura cedo demais a partir da feature principal e descobrir depois que o requisito dominante era outro. Um sistema pode "funcionar" e ainda assim falhar no objetivo do negocio porque nao atende latencia, consistencia, custo, compliance ou operabilidade.

**Regra pratica**:

- requisito funcional define o fluxo principal
- requisito nao-funcional define o formato da arquitetura

Exemplo: "mostrar saldo" e funcional. "saldo nao pode ficar stale apos transferencia" e nao-funcional. E esse segundo requisito que empurra o sistema para consistencia mais forte, leitura no primario ou confirmacao transacional.

---

## Os 7 Pilares Fundamentais

Qualquer sistema distribuido em producao precisa resolver estes 7 problemas. A arte esta em saber **onde colocar o peso** -- nenhum sistema resolve todos perfeitamente.

```mermaid
flowchart TD
    System[System Design] --> C[1 Comunicacao]
    System --> D[2 Dados e Consistencia]
    System --> A[3 Disponibilidade]
    System --> S[4 Escalabilidade]
    System --> P[5 Performance]
    System --> O[6 Observabilidade]
    System --> Sec[7 Seguranca]

    C --> Trade[Trade-offs de arquitetura]
    D --> Trade
    A --> Trade
    S --> Trade
    P --> Trade
    O --> Trade
    Sec --> Trade
```

### 1. Comunicacao

Como os componentes trocam informacao.

- **Sincrona**: request-response (HTTP, gRPC). O chamador bloqueia ate receber resposta.
- **Assincrona**: mensagens via fila ou stream (SQS, Kafka, SNS). O chamador envia e segue.
- **Event-driven**: componentes reagem a eventos sem acoplamento direto (EventBridge).

**Decisao de SRE**: comunicacao sincrona cria acoplamento temporal -- se o destino esta lento, o origem tambem fica. Isso e a raiz de cascading failures. Quanto mais async voce conseguir colocar no caminho critico, mais resiliente o sistema fica.

### 2. Consistencia

Todos os nos veem o mesmo dado ao mesmo tempo?

- **Consistencia forte**: apos uma escrita, qualquer leitura retorna o valor atualizado. Custo: latencia e disponibilidade.
- **Consistencia eventual**: apos uma escrita, leituras podem retornar valores antigos por um periodo. Custo: complexidade de reconciliacao.

**Decisao de SRE**: consistencia forte e cara e fragil. A maioria dos sistemas precisa de consistencia forte apenas em poucos pontos criticos (checkout, saldo, reserva). O resto pode ser eventual. Saber onde exigir consistencia forte e onde relaxar e uma das decisoes mais importantes.

### 3. Disponibilidade

O sistema responde quando requisitado? Medido em nines:

| SLA | Downtime/ano | Downtime/mes |
|---|---|---|
| 99% | 3.65 dias | 7.3 horas |
| 99.9% | 8.76 horas | 43.8 min |
| 99.99% | 52.6 min | 4.38 min |
| 99.999% | 5.26 min | 26.3 seg |

Cada nine a mais custa exponencialmente mais em engenharia e infraestrutura. A maioria dos sistemas nao precisa de 99.999% -- e a maioria que promete 99.99% nao mede corretamente.

**Decisao de SRE**: defina o SLA baseado no impacto de negocio, nao no ego tecnico. Um sistema de analytics com 99.9% e perfeitamente aceitavel. Um sistema de pagamentos precisa de 99.99%+. Medir SLI/SLO/SLA corretamente e mais importante do que atingir cinco nines.

#### SLI, SLO e SLA em uma linha

```
SLI = o que voce mede
SLO = o alvo interno que voce tenta cumprir
SLA = o compromisso contratual com consequencia financeira
```

Exemplo: medir `99.9% das requests com latencia < 300ms` e SLI/SLO. Prometer isso em contrato com penalidade vira SLA.

Esta fase so precisa do vocabulario. A definicao operacional de bons SLIs, error budget e alertas aparece na [Fase 9 - Observabilidade e Operacao](../fase-09-observabilidade-operacao/README.md).

### 4. Confiabilidade

O sistema faz o que promete, sem perder dados e sem corromper estado.

- **Durabilidade**: dados gravados nao sao perdidos (replicacao, backups).
- **Corretude**: operacoes produzem resultados corretos mesmo sob concorrencia.
- **Idempotencia**: repetir uma operacao nao muda o resultado final.

**Decisao de SRE**: confiabilidade nao e opcional -- e o baseline. Se o sistema perde dados ou produz resultados errados, nenhuma otimizacao de performance importa. Priorize durabilidade (replicacao, WAL, snapshots) antes de qualquer otimizacao.

### 5. Escalabilidade

A capacidade de lidar com aumento de carga sem degradacao proporcional.

- **Vertical (scale up)**: mais CPU, RAM, disco na mesma maquina. Simples, mas tem teto fisico e e ponto unico de falha.
- **Horizontal (scale out)**: mais instancias. Complexo (requer stateless, load balancing, data partitioning), mas sem teto teorico.
- **Auto-scaling**: ajuste automatico baseado em metricas (CPU, queue depth, latencia). Funciona bem para workloads previsiveis; para picos subitos, pre-warming e necessario.

**Decisao de SRE**: comece vertical ate doer. Scale out adiciona complexidade operacional significativa (state management, consistency, network partitions). So faca quando vertical nao atende mais. E quando fizer, tenha metricas claras para o trigger de scaling -- "escalar por CPU" funciona para compute-bound, mas para I/O-bound voce precisa de outras metricas.

### 6. Manutenibilidade

A facilidade de operar, modificar e debugar o sistema.

- **Operabilidade**: deploy sem downtime, rollback rapido, runbooks claros.
- **Simplicidade**: menos componentes, menos integracao, menos modos de falha.
- **Evolvabilidade**: mudar uma parte sem quebrar o resto (baixo acoplamento).

**Decisao de SRE**: manutenibilidade e o pilar que mais impacta o dia-a-dia. Um sistema com 99.99% de disponibilidade mas que leva 4 horas para deployar e impossivel de debugar e um pesadelo operacional. Prefira arquiteturas simples que voce consegue operar com confianca.

### 7. Tolerancia a Falhas

O que acontece quando -- nao se -- algo quebra.

- **Redundancia**: componentes duplicados que assumem quando o primario falha.
- **Failover**: mecanismo automatico de troca para o componente redundante.
- **Graceful degradation**: o sistema continua operando com capacidade reduzida em vez de falhar completamente.
- **Blast radius**: o quanto uma falha se propaga. Circuit breakers, bulkheads, e timeouts limitam a propagacao.

**Decisao de SRE**: assuma que tudo vai falhar. Projete para que a falha de qualquer componente individual nao derrube o sistema inteiro. Isso significa: sem single points of failure, health checks agressivos, failover automatico, e circuit breakers em todas as chamadas externas.

---

## O Teorema CAP na Pratica

Em um sistema distribuido com network partition, voce so pode garantir **dois de tres**:

- **Consistency**: todos os nos veem o mesmo dado
- **Availability**: toda requisicao recebe resposta
- **Partition Tolerance**: o sistema funciona mesmo com falha de rede entre nos

Na pratica, partitions acontecem. Entao a escolha real e entre **CP** (consistente mas pode ficar indisponivel) e **AP** (disponivel mas pode retornar dados antigos).

| Tipo | Exemplo | Quando usar |
|---|---|---|
| CP | ZooKeeper, etcd, bancos SQL com sync replication | Dados criticos: config distribuida, locks, saldo financeiro |
| AP | Cassandra, DynamoDB (default), DNS | Dados onde eventual consistency e aceitavel: cache, sessao, feed |

**Para SRE**: CAP nao e um menu para escolher "dois atributos favoritos". Em producao voce sempre precisa tolerar partition; a decisao real e se, durante uma partition, o sistema prefere recusar operacoes para preservar consistencia (CP) ou continuar respondendo aceitando dados possivelmente stale (AP).

Esta fase apresenta o vocabulario. A Fase 2 aprofunda mecanismos de consistencia, quorum, replication lag e reconciliacao.

---

## Parte 2 - Aprendendo a Medir e Comparar

## PACELC: o que acontece quando nao ha partition

CAP explica o comportamento **durante falha de rede**. O problema e que a maior parte da vida do sistema acontece **sem partition**. PACELC existe para responder a pergunta que CAP nao responde: no dia normal, sem falha, o sistema esta otimizando **latencia** ou **consistencia**?

```
Se houver Partition:
  escolha entre Availability e Consistency

Else (sem partition):
  escolha entre Latency e Consistency
```

Aqui, o objetivo e so fixar a pergunta certa:

- durante falha: prefiro disponibilidade ou consistencia?
- sem falha: prefiro latencia ou consistencia?

**Por que isso importa**: dois sistemas podem ser "CP" durante falha, mas no dia a dia um deles responder em 5ms com leitura local e outro em 50ms esperando confirmacao remota. PACELC ajuda a conversar sobre esse custo cotidiano sem confundir emergencia com operacao normal.

**Regra pratica**:

- use `L` quando stale e aceitavel e o ganho de latencia muda a experiencia
- use `C` quando o custo de um dado incorreto e maior que o custo do atraso

Na trilha, PACELC volta com mais detalhes, exemplos e casos reais na [Fase 5 - Trade-offs e Manutenibilidade](../fase-05-trade-offs-manutenibilidade/README.md). Aqui ele fica deliberadamente curto para nao competir com a parte dedicada.

---

## Numeros que Todo SRE Deve Saber

Esses numeros fundamentam qualquer estimativa de capacidade (back-of-envelope). Eles foram originalmente compilados por Jeff Dean (Google) e representam **ordens de grandeza** -- nao precisam ser exatos, mas voce precisa saber a diferenca entre nanosegundos, microsegundos e milissegundos para tomar decisoes de arquitetura.

### Unidades de tempo

Antes de olhar a tabela, entenda a escala:

- **1 ns (nanosegundo)** = 0.000000001 segundo -- operacoes dentro do processador
- **1 us (microsegundo)** = 1.000 ns -- operacoes de memoria e SSD
- **1 ms (milissegundo)** = 1.000 us = 1.000.000 ns -- operacoes de disco e rede

Cada salto de unidade e **1000x mais lento**. Isso e a chave para entender a tabela.

### A tabela de latencias

| Operacao | Latencia | O que significa na pratica |
|---|---|---|
| L1 cache reference | ~1 ns | Dado que a CPU ja tem no cache mais proximo. Instantaneo. |
| L2 cache reference | ~4 ns | Cache secundario da CPU. Ainda extremamente rapido. |
| Branch mispredict | ~5 ns | CPU "chutou" o caminho errado num if/else e teve que voltar. |
| Mutex lock/unlock | ~25 ns | Custo de sincronizar acesso entre threads. Parece barato, mas em loops apertados mata performance. |
| Main memory (RAM) reference | ~100 ns | Acessar a RAM e ~100x mais lento que L1 cache. Por isso caches existem. |
| SSD random read | ~16 us | Ler um bloco aleatorio de SSD. ~160x mais lento que RAM. |
| Read 1 MB sequentially from memory | ~250 us | Ler sequencialmente da RAM. Throughput alto, latencia baixa. |
| Round trip within same datacenter | ~500 us | Ida e volta de rede dentro do mesmo DC. Parece rapido, mas e 500.000 ns. |
| Read 1 MB sequentially from SSD | ~1 ms | 4x mais lento que ler da RAM. SSD e otimo para leitura sequencial. |
| HDD seek | ~10 ms | O braco do disco precisa se mover fisicamente. 10.000.000 ns. |
| Read 1 MB sequentially from HDD | ~20 ms | 80x mais lento que ler da RAM. HDD so serve para storage frio. |
| Send packet CA -> Netherlands -> CA | ~150 ms | Limitado pela velocidade da luz. Nenhuma otimizacao de software resolve isso. |

### Como ler essa tabela -- o modelo mental

Pense na tabela como uma **hierarquia de distancia do processador**:

```
CPU Registers (sub-nanosegundo)
  |
  v
L1 Cache (~1 ns) -----> mais rapido, menor capacidade (~64 KB)
  |
  v
L2 Cache (~4 ns) -----> um pouco maior (~256 KB - 1 MB)
  |
  v
RAM (~100 ns) ---------> grande (~16-512 GB), mas 100x mais lento que L1
  |
  v
SSD (~16 us) ----------> persistente, ~160x mais lento que RAM
  |
  v
HDD (~10 ms) ----------> enorme e barato, mas ~100.000x mais lento que RAM
  |
  v
Rede local (~500 us) --> outro servidor no mesmo datacenter
  |
  v
Internet (~150 ms) ----> outro continente, limitado pela fisica
```

Quanto mais longe do processador, mais lento e maior a capacidade. Esse trade-off entre **velocidade e capacidade** e o que fundamenta toda decisao de cache, replicacao e particionamento.

### Decisoes de arquitetura que saem desses numeros

| Insight | Numeros por tras | Decisao |
|---|---|---|
| Cache reduz latencia em 100-1000x | RAM (~100 ns) vs SSD (~16 us) vs HDD (~10 ms) | Use Redis/Memcached para dados hot. O custo de RAM extra se paga em latencia. |
| SSD muda o jogo para random reads | SSD random (~16 us) vs HDD seek (~10 ms) = ~625x | Se seu workload e random-read-heavy (banco de dados, indices), SSD e obrigatorio. |
| Rede nao e gratis | Round trip DC (~500 us) = 500.000 ns | Cada chamada entre microservicos custa ~500us. 10 chamadas sequenciais = 5ms so de rede. Minimize hops no caminho critico. |
| Latencia intercontinental tem piso fisico | CA->Netherlands->CA (~150 ms) | CDN e replicacao geografica sao as unicas solucoes. Nao adianta otimizar codigo. |
| Leitura sequencial >> leitura aleatoria | SSD random (~16 us) vs SSD sequential 1MB (~1 ms para 1MB inteiro) | Kafka, WAL de banco de dados e logs usam escrita/leitura sequencial de proposito. |
| Mutex em hot path e perigoso | Mutex (~25 ns) * milhoes de operacoes = segundos | Prefira estruturas lock-free ou particionamento de dados para evitar contencao. |

### Exemplo pratico: por que o Redis e tao rapido?

Redis armazena tudo em RAM (~100 ns por acesso). Se voce tivesse o mesmo dado em disco HDD, cada leitura custaria ~10 ms. Isso e uma diferenca de **100.000x**. Mesmo contra SSD (~16 us), RAM e ~160x mais rapido. E por isso que um cache em memoria transforma a latencia de um sistema: voce sai de milissegundos para nanosegundos nos dados mais acessados.

Esta e apenas a intuicao de latencia. A Fase 6 aprofunda Redis, Memcached, politicas de evicao, invalidacao, persistencia e ataques ao cache.

### Exemplo pratico: por que microservicos com muitos hops ficam lentos?

Se seu request passa por 5 servicos sequenciais dentro do datacenter, so de round trip de rede voce gasta: 5 * 500 us = 2.5 ms. Adicione processamento em cada servico (~1-5 ms cada) e voce ja esta em 7-27 ms antes de tocar no banco de dados. Agora imagine se o banco esta em outro datacenter ou se algum servico faz chamada sincrona para um terceiro. A latencia explode. **Esse e o custo oculto de arquiteturas distribuidas** -- e por que a secao sobre comunicacao sincrona vs assincrona importa tanto.

**Por que isso importa para SRE**: quando voce esta investigando um problema de latencia em producao, esses numeros te dizem **onde procurar**. Se a latencia do endpoint e 200ms mas o processamento e simples, o problema provavelmente e I/O (disco ou rede), nao CPU. Se a latencia sobe sob concorrencia, pode ser contencao de locks. Os numeros te dao o modelo mental para diagnosticar antes de sair adicionando metricas aleatorias.

---

## Back-of-Envelope Estimation

Antes de desenhar qualquer sistema, estime:

1. **QPS (queries per second)**: quantas requisicoes por segundo o sistema precisa aguentar?
2. **Storage**: quanto dado o sistema acumula em 1 ano? 5 anos?
3. **Bandwidth**: quantos MB/s de entrada e saida?
4. **Memory**: quanto cache e necessario para atingir o SLA de latencia?

### Exemplo: sistema de URL shortener

- 100M URLs criadas/mes = ~40 URLs/segundo de escrita
- Ratio read/write 100:1 = ~4000 reads/segundo
- Cada URL: ~500 bytes = 100M * 500B = 50GB/mes de storage
- Em 5 anos: 50GB * 60 = 3TB
- Cache 20% dos hot URLs: 4000 * 86400 * 500B * 0.2 = ~35GB em cache

Esses numeros te dizem: um unico servidor com SSD e Redis provavelmente aguenta. Nao precisa de sharding no dia 1. Isso e system design -- **evitar complexidade prematura**.

---

## Parte 3 - Enxergando o Sistema Como Fluxo

## Mapa Mental: Componentes de um Sistema em Producao

```mermaid
flowchart LR
    User[Usuario] --> DNS[DNS]
    DNS --> CDN[CDN]
    CDN --> LB[Load Balancer]
    LB --> Gateway[API Gateway]
    Gateway --> Backend[Backend]
    Backend --> DB[(Database)]

    Gateway --> EdgeControls[Rate limit\nAuth/AuthZ\nTLS]
    Backend --> Cache[(Cache)]
    Backend --> Queue[Queue / Stream]
    DB --> Replicas[(Replicas)]
    DB --> Shards[(Shards)]
    DB --> Backups[(Backups)]

    Backend --> Observability[Metrics\nLogs\nTraces\nAlerts]
```

```
Request -> DNS -> CDN -> Load Balancer -> API Gateway -> Backend -> Database
                                              |              |          |
                                          Rate Limit    Cache Layer   Replicas
                                          Auth/AuthZ    Queue/Stream  Shards
                                          TLS Term.     Workers       Backups
                                              |
                                         Observability
                                         (Metrics, Logs, Traces, Alerts)
```

Cada componente desse mapa sera aprofundado em uma fase do treinamento. O objetivo da Fase 0 e que voce consiga olhar esse mapa e saber **por que** cada peca existe e **qual problema** ela resolve.

---

## Fundamentos de Rede que Voce Precisa Dominar

System design nao exige decorar todos os campos de um pacote TCP, mas exige saber onde a rede cria latencia, perda, limite de throughput e modos de falha.

| Conceito | O que significa | Impacto no design |
|---|---|---|
| **TCP** | Conexao confiavel, ordenada, com controle de congestionamento | Bom para HTTP, gRPC, bancos e filas; handshake e retransmissoes adicionam latencia |
| **UDP** | Datagrama sem conexao, sem garantia de entrega | Base de DNS, QUIC e streaming; aplicacao/protocolo precisa lidar com perda |
| **TLS** | Criptografia e autenticacao sobre a conexao | Protege dados, mas adiciona handshake; pode terminar no load balancer ou gateway |
| **DNS** | Traduz nome para IP com cache em varios niveis | TTL alto reduz carga, mas atrasa failover; TTL baixo aumenta flexibilidade e custo |
| **MTU** | Tamanho maximo do pacote na rede | MTU inconsistente causa fragmentacao ou perda silenciosa, comum em VPN/tunelamento |
| **Bandwidth** | Capacidade maxima de transferencia por segundo | Uploads, video, replicacao e backup podem saturar rede antes de CPU |
| **Latency** | Tempo de ida e volta ou resposta | Cada hop remoto no caminho critico soma no p99 |

**Regra pratica de SRE**: quando um sistema "esta lento", separe o diagnostico em DNS, handshake TCP/TLS, tempo no load balancer, tempo na aplicacao, tempo em dependencias e tempo de transferencia. Sem essa decomposicao, voce so tem uma media agregada que nao explica nada.

### Ferramentas uteis para esse diagnostico

| Parte do problema | Ferramentas praticas | O que ajudam a responder |
|---|---|---|
| **DNS** | `dig`, `drill`, `nslookup` | O nome resolve? Qual IP voltou? Quanto tempo a resolucao levou? O TTL esta coerente? |
| **Caminho de rede** | `ping`, `mtr`, `traceroute` | Ha perda, jitter ou hop anormal antes do destino? |
| **Handshake TCP/TLS** | `curl -w`, `openssl s_client`, `ss -tan`, `tcpdump` | A conexao demora para abrir? O TLS negocia rapido? Ha SYN retransmitido ou reset? |
| **Load balancer / proxy** | logs do Nginx, HAProxy, Envoy, ALB; metricas de `upstream_response_time` | A lentidao esta antes do app ou o proxy esta esperando backend? |
| **Aplicacao** | APM/tracing, logs estruturados, `pprof`, metricas Prometheus | Qual endpoint esta lento? CPU? lock? GC? fila interna? |
| **Dependencias** | traces, slow query log, `EXPLAIN`, metricas de Redis/Kafka/DB | O tempo sumiu no banco, cache, fila ou chamada HTTP interna? |
| **Transferencia** | `curl -w`, `iftop`, `nload`, `sar -n`, `tcpdump` | O problema e payload grande, compressao ausente ou rede saturada? |
| **Carga controlada** | `hey`, `wrk`, `k6`, `ab` | O problema aparece sob concorrencia? O p95/p99 explode ou so a media? |

### Tutorial pratico: decompondo uma request lenta

Suponha que `https://api.exemplo.com/pedidos/123` "esta lento". O objetivo nao e adivinhar. O objetivo e quebrar o tempo total em partes.

1. Meça a request do lado do cliente

```bash
curl -sS -o /dev/null \
  -w 'dns=%{time_namelookup}\ntcp=%{time_connect}\ntls=%{time_appconnect}\nttfb=%{time_starttransfer}\ntotal=%{time_total}\n' \
  https://api.exemplo.com/pedidos/123
```

Leitura rapida:

- `time_namelookup`: custo de DNS.
- `time_connect`: tempo ate abrir TCP.
- `time_appconnect`: tempo ate concluir TLS.
- `time_starttransfer`: tempo ate o primeiro byte voltar; aqui costuma morar LB + app + dependencias.
- `time_total`: tempo completo incluindo transferencia do body.

2. Se DNS esta alto, investigue resolucao e cache

```bash
dig api.exemplo.com
dig +trace api.exemplo.com
```

Procure respostas inconsistentes, TTL exageradamente baixo, IP errado ou resolvers lentos.

3. Se TCP/TLS esta alto, valide handshake e caminho

```bash
openssl s_client -connect api.exemplo.com:443 -servername api.exemplo.com < /dev/null
mtr -rw api.exemplo.com
ss -tan | grep ':443'
```

Se houver perda, retransmissao, SYN pendente ou muitos handshakes lentos, o problema esta antes da aplicacao.

4. Se o gargalo parece estar antes do primeiro byte, abra o proxy/load balancer

Em Nginx, por exemplo, olhe campos como:

- `request_time`: tempo total visto pelo proxy.
- `upstream_connect_time`: tempo para conectar no backend.
- `upstream_header_time`: tempo ate o backend responder headers.
- `upstream_response_time`: tempo total do backend.

Regra pratica:

- `request_time` alto com `upstream_*` baixo: suspeite cliente lento, rede ruim ou transferencia do response.
- `upstream_header_time` alto: backend ou dependencia esta demorando para produzir resposta.
- `upstream_connect_time` alto: problema de conexao entre proxy e app.

5. Entre na aplicacao com trace e logs estruturados

Voce quer uma linha do tempo por request:

- request chegou
- autenticacao
- consulta no banco
- chamada para cache
- chamada HTTP interna
- serializacao da resposta

Sem `request_id` e sem trace/span por dependencia, voce volta para a adivinhacao.

6. Quebre o tempo da aplicacao em dependencias

Perguntas objetivas:

- Banco: slow query log, `EXPLAIN`, conexoes esgotadas, lock?
- Redis: latencia de rede ou misses demais?
- HTTP interno: timeout curto demais, retry em cascata, pool exaurido?
- Fila: consumidor atrasado, backlog, batch grande demais?

Se uma dependencia domina o span, a lentidao da aplicacao e efeito, nao causa raiz.

7. Confira se o problema esta na transferencia

Quando `ttfb` esta aceitavel mas `total` explode, normalmente o problema e payload ou rede:

- response muito grande
- compressao ausente
- cliente lendo devagar
- link saturado

Ferramentas uteis:

```bash
curl -I https://api.exemplo.com/pedidos/123
iftop
nload
```

8. Reproduza sob carga, mas olhando percentis

```bash
hey -n 1000 -c 50 https://api.exemplo.com/pedidos/123
```

Se a media parece boa mas o p99 explode, o sistema nao esta "saudavel"; ele esta mascarando fila, lock, pool ou dependencia intermitente.

### Heuristica de leitura rapida

- DNS alto: resolver, cache, TTL, falha de rota ate resolvedor.
- TCP alto: rede, firewall, SYN retransmitido, backlog, saturation.
- TLS alto: certificado, cipher, CPU no terminador TLS, renegociacao.
- TTFB alto: proxy, aplicacao ou dependencia.
- `total - ttfb` alto: transferencia lenta ou payload grande.

O padrao profissional e esse: **meça no cliente, confirme no proxy, quebre na aplicacao, prove na dependencia**.

---

## Load Balancers e Proxies Reversos

Um load balancer distribui trafego entre instancias. Um reverse proxy recebe requests em nome dos backends e pode aplicar roteamento, TLS termination, compressao, headers, rate limit e observabilidade.

| Camada | Exemplo | O que decide | Quando usar |
|---|---|---|---|
| **L4** | NLB, TCP proxy | IP, porta, conexao TCP | Baixa latencia, trafego TCP puro, TLS pass-through |
| **L7** | ALB, Nginx, Envoy, HAProxy | HTTP path, host, headers, cookies | APIs HTTP, path-based routing, auth, observabilidade por rota |
| **Reverse proxy** | Nginx, Envoy, Traefik | Encaminhamento e politicas antes do backend | Centralizar TLS, gzip, retries, headers, timeouts |

Algoritmos comuns:

- **Round robin**: simples, distribui sequencialmente; funciona quando instancias sao similares.
- **Weighted round robin**: usa pesos; bom para canary ou instancias de tamanhos diferentes.
- **Least connections**: manda para quem tem menos conexoes ativas; util para requests longos.
- **Hash/stickiness**: mantem usuario ou sessao no mesmo backend; simplifica sessao, mas reduz balanceamento perfeito.

**Armadilha**: sticky session parece conveniente, mas esconde estado dentro da instancia. Se a instancia morre, a sessao vai junto. Prefira servicos stateless com sessao em Redis, banco ou token assinado.

---

## Labs

| Lab | Arquivo | O que exercita |
|---|---|---|
| Monolito que quebra | `labs-golang/lab_00_monolito/main.go` | API simples em Go com processamento serial -- sinta os limites |
| Load test | `labs-golang/lab_00_load_test/main.go` | Bombardeie o monolito com 10, 50, 200 clientes e observe onde quebra |

### Modelo 1: Diagnostico Local de Sistema Legado

Esta fase comeca pelo cenario mais comum em operacao: voce recebeu acesso a uma maquina onde
um sistema legado ja esta rodando. Antes de propor AWS, Docker, Kubernetes ou microservicos,
voce precisa descobrir **o que existe, como mede, onde falha e qual risco operacional esta exposto**.

Historia do lab:

```text
Voce recebeu acesso a uma maquina antiga da pizzaria.
A aplicacao roda direto no host.
Existe um processo HTTP escutando na porta 8000.
Os pedidos sao processados no mesmo processo que recebe requests.
Em horario de pico, clientes reclamam de lentidao e alguns pedidos falham.
Seu trabalho e diagnosticar antes de propor arquitetura.
```

#### Passo 1: Inventario do processo

Descubra qual processo representa a aplicacao e se existe apenas uma instancia.

```bash
ps aux | grep -E "uvicorn|lab_00|go run|pizzaria"
pgrep -af "uvicorn|lab_00|pizzaria"
```

Perguntas que voce deve responder:

- Qual processo esta atendendo a aplicacao?
- Qual usuario executa o processo?
- Existe uma ou varias instancias?
- Se o processo morrer, existe supervisor ou restart automatico?

#### Passo 2: Portas e endpoints

Descubra onde a aplicacao escuta e quais endpoints basicos existem.

```bash
ss -lntp
curl -s http://localhost:8000/health
curl -s http://localhost:8000/cardapio
```

Perguntas que voce deve responder:

- Qual porta esta exposta?

```text
Resposta:
Como estou executando uma app golang, apenas executar o ss nao vai trazer a porta correta, pois o pid pai nao vai bater com pid descrito no ss, para isso eu preciso pegar a arvore de dependencias do processo pai e descobrir os processos filho ao qual vao me mostrar o pid filho com a porta correta `ps -ef --forest | grep "<pid pai>"` esse pid filho eu executo um `ss -lntp | grep <id filho>` ai me mostrar qual porta a app esta usando, que nesse caso e a '8000'
```

- Existe health check?

```text
Resposta: sim existe "curl localhost:8000/health"

```

- Existe readiness check ou apenas um endpoint que diz que o processo esta vivo?

```text
Resposta: Nao, apenas liveness
```

- A aplicacao depende de algum banco, arquivo, fila ou servico local?

```text
Resposta: Executando o `ss -lntp`, `ps aux | grep -E ""`, `env | grep -Ei "db|data"`  e `lsoft -i -Np <pid filho>` nao identifiquei nenhum outra db no host, possivelmente esta salvando local
```

#### Passo 3: Logs

Procure logs antes de rodar carga. Sem logs, diagnostico vira adivinhacao.

```bash
journalctl -n 50 --no-pager
ls -lah logs/ 2>/dev/null
tail -n 50 app.log 2>/dev/null
```

Perguntas que voce deve responder:

- Consigo ver cada request?

```text
Resposta: Nao, stdout esta exebindo direto no terminal
```

- O log mostra status HTTP, duracao e erro?

```text
Resposta: Nao, retorno apenas via resquest
```

- Existe `request_id` ou `correlation_id`?

```text
Resposta: Nao.
```

- O log permite saber se a falha foi na app, no banco, na fila ou na rede?

```text
Resposta: Nao.
```


#### Passo 4: Carga controlada

Rode carga leve, media e pesada. Se sua maquina local variar muito, use as evidencias prontas
em [`exercicios/evidencias/desafio_00_resultados_exemplo.md`](../exercicios/evidencias/desafio_00_resultados_exemplo.md).

Terminal 1:

```bash
make lab0-go
```

Terminal 2:

```bash
make lab0-test-go CLIENTS=10 REQUESTS=5
make lab0-test-go CLIENTS=50 REQUESTS=5
make lab0-test-go CLIENTS=200 REQUESTS=5
```

Registre:

| Cenario | Clientes | Requests/cliente | Sucesso | Falha | Throughput | Latencia media | Latencia maxima |
|---|---:|---:|---:|---:|---:|---:|---:|
| Leve | 10 | 5 |  |  |  |  |  |
| Medio | 50 | 5 |  |  |  |  |  |
| Pesado | 200 | 5 |  |  |  |  |  |

#### Passo 5: Recursos durante o teste

Enquanto a carga roda, observe o host.

```bash
top
vmstat 1
free -h
df -h
```

Se estiver disponivel no seu ambiente:

```bash
iostat 1
```

Use esta tabela para classificar o gargalo:

| Evidencia | Diagnostico provavel |
|---|---|
| CPU perto de 100% | CPU-bound |
| Memoria cheia ou swap ativa | Pressao de memoria |
| Disco com espera alta | I/O-bound |
| Muitas conexoes esperando | Concorrencia, rede ou fila interna |
| Latencia sobe mas throughput para de crescer | Gargalo serial ou fila interna |
| Erros/timeouts crescem com concorrencia | Saturacao ou dependencia lenta |

No lab da pizzaria, o gargalo esperado e **processamento serial/concorrencia**: uma unica unidade
de trabalho aceita pedido por vez, entao a fila cresce quando muitos clientes chegam juntos.

#### Passo 6: Disponibilidade e risco

Agora pare de olhar apenas para performance. Pergunte o que acontece se algo cai.

- Existe apenas uma maquina?
- Existe apenas um processo?
- O estado esta local no processo, arquivo ou banco local?
- Existe backup?
- Existe restart automatico?
- Existe load balancer removendo instancia ruim?
- Existe health check externo?

Se a resposta for "sim" para maquina unica e processo unico, voce encontrou um single point of
failure. Estime:

```text
RTO = quanto tempo ate alguem perceber, acessar e restaurar
RPO = quanto dado pode ser perdido desde a ultima gravacao/backup confiavel
```

#### Passo 7: Primeira evolucao arquitetural

A primeira resposta nao deve ser Kubernetes, Kafka ou microservicos. Para este cenario, a evolucao
conservadora e:

```text
Cliente
  |
  v
[Load Balancer]
  |
  +---------------------+
  |                     |
  v                     v
[App stateless #1]   [App stateless #2]
  |                     |
  +----------+----------+
             |
             v
       [Banco externo]
             |
             v
       [Fila de pedidos]
             |
             v
          [Worker]
```

Explique o trade-off: voce reduz risco e melhora escala, mas adiciona componentes, custo e
necessidade de observabilidade.

### O que observar nos labs:

1. **Com 10 clientes**: o sistema ainda deve concluir a maior parte das requests
2. **Com 50 clientes**: latencia e timeouts devem crescer
3. **Com 200 clientes**: falhas em cascata e espera excessiva devem ficar evidentes

O objetivo e **sentir** o problema antes de estudar a solucao. Depois de rodar, responda: o gargalo foi CPU, I/O, banco de dados, rede, fila interna ou concorrencia? Como voce sabe?

### Desafio da fase

Depois de rodar os labs ou analisar as evidencias prontas, faca o [Desafio 00 - Diagnostico da Pizzaria Monolito](../exercicios/desafio_00_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_00_template.md`](../exercicios/resposta_desafio_00_template.md) para estruturar sua resposta. Depois avalie com a rubrica em [`exercicios/desafio_00_rubrica.md`](../exercicios/desafio_00_rubrica.md) e compare com a resposta modelo em [`exercicios/desafio_00_resposta_modelo.md`](../exercicios/desafio_00_resposta_modelo.md).

---

## Aprofundamento nos Livros

Os titulos dos livros e caminhos dos PDFs estao centralizados em [REFERENCIAS.md](../REFERENCIAS.md). As tabelas abaixo ainda usam atalhos curtos para economizar espaco.

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Golden rules de system design | SDF | completo | Regras de decisao rapida: read-heavy -> cache, write-heavy -> queue, ACID -> RDBMS |
| Mapa mental de arquitetura completa | SDB | poster completo | Visao end-to-end de todos os componentes e como se conectam |
| IaaS vs PaaS vs SaaS | BBG | p.6 | Modelo de responsabilidade em cada camada de cloud |
| Back-of-envelope estimation | BBG | p.157-158 | Como estimar QPS, storage, bandwidth com numeros reais. Inclui exemplo pratico de como estimativas evitam decisoes prematuras (ex: sharding desnecessario) |
| Load balancing, API Gateway e reverse proxy | SDB | poster completo | Responsabilidades de load balancer, gateway, TLS termination, throttling, request routing e algoritmos de distribuicao |
| Hierarquia de memoria e CPU caches | MEM | secao 1-3 (p.1-14) | Entenda POR QUE L1/L2/RAM tem latencias tao diferentes: arquitetura de hardware, Northbridge/Southbridge, e como a distancia fisica do processador afeta velocidade |
| Latencia vs Throughput trade-off | SDA | cap 1, p.22-24 | A relacao entre latencia e throughput: otimizar um pode piorar o outro. Contexto AWS para decisoes praticas |
| Reliability: MTBF, MTTR e SLOs | SDA | cap 1, p.15-16 | Como medir confiabilidade com MTBF e MTTR, e a relacao entre reliability e availability. Contexto para entender por que SLIs/SLOs precisam medir a experiencia real do usuario |
| Availability patterns e SLAs | SDA | cap 1, p.11-14 | Failover (active-active, active-passive) e replication (multi-leader, single-leader). Os patterns que sustentam os SLAs na pratica |
| How to scale a website to millions of users | BBG | p.55-57 | Progressao completa: single server -> LB -> DB replication -> cache -> CDN -> sharding |
| Como Big Tech avalia system design | CTI | introducao | Framework de avaliacao e o que entrevistadores procuram |
| System Design Concepts: os 7 pilares | SDA | cap 1, p.2-18 | Comunicacao, consistencia, disponibilidade, reliability, scalability, maintainability, fault tolerance |
| Fallacies of Distributed Computing | SDA | cap 1, p.20-22 | As 8 falacias com contexto AWS Well-Architected Framework |
| System Design Trade-offs | SDA | cap 1, p.22-26 | Time vs space, latency vs throughput, CAP e PACELC theorem |
| System Design Guidelines | SDA | cap 1, p.27-30 | 5 guidelines: modularity, KISS, metrics, TINSTAAFL, use cases |

---

## Livros usados neste modulo

- System Design on AWS
- ByteByteGo - The Big Archive
- System Design Blueprint
- System Design (Fundamentos)

---

## Cases reais de uso

### Case 1: Google SRE e SLOs como contrato operacional

Fonte oficial:

- [Google SRE Book - Service Level Objectives](https://sre.google/sre-book/service-level-objectives/)

**Contexto**

O capitulo de SLOs do Google SRE Book defende que nao da para operar corretamente um servico sem saber quais comportamentos importam para o usuario e como medi-los. Essa e a base pratica dos pilares de confiabilidade, disponibilidade, latencia e operabilidade.

**Design**

```mermaid
flowchart LR
    User[Usuario] --> Need["Necessidade real\nex: resposta rapida"]
    Need --> SLI["SLI\nlatencia / erro / throughput"]
    SLI --> SLO["SLO\nobjetivo mensuravel"]
    SLO --> Budget["Error budget"]
    Budget --> Decision["Decisao\nlançar, pausar, corrigir"]
```

**Por que esse design faz sentido**

- transforma qualidade em contrato mensuravel, nao em opiniao
- conecta requisito de produto com decisao tecnica
- evita perseguir 100% de disponibilidade quando o custo nao se justifica
- cria criterio objetivo para priorizar confiabilidade versus novas features

**Licao para o dia a dia**

Antes de discutir arquitetura, defina o que precisa ser verdade para o usuario: latencia, disponibilidade, durabilidade, frescor dos dados ou throughput. Sem SLI/SLO, voce nao sabe se esta melhorando o sistema ou apenas adicionando componentes.

### Case 2: Amazon e timeouts/retries como fundamento de sistemas distribuidos

Fonte oficial:

- [Amazon Builders' Library - Timeouts, retries, and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/)

**Contexto**

A Amazon trata falhas em chamadas remotas como inevitaveis. O artigo mostra que timeouts mal escolhidos, retries sem limite e falta de jitter podem transformar uma falha pequena em outage maior. Isso conecta diretamente comunicacao, latencia, throughput, disponibilidade e fault tolerance.

**Design**

```mermaid
flowchart LR
    Caller[Servico chamador] --> Timeout[Timeout por chamada]
    Timeout --> Retry[Retry limitado]
    Retry --> Backoff[Exponential backoff]
    Backoff --> Jitter[Jitter]
    Jitter --> Downstream[Dependencia]
```

**Por que esse design faz sentido**

- timeout impede consumo infinito de recursos esperando uma dependencia
- retry limitado cobre falhas transientes sem multiplicar carga indefinidamente
- backoff reduz pressao sobre sistemas degradados
- jitter evita que todos os clientes tentem novamente ao mesmo tempo

**Licao para o dia a dia**

Timeout, retry e jitter nao sao detalhes de biblioteca; sao decisoes de system design. Todo desenho com chamada remota precisa declarar: timeout, quantidade maxima de retries, politica de backoff, idempotencia e metrica de retry rate.

## Checklist de Competencia

Antes de avancar para a Fase 1, voce deve saber responder:

- [ ] Qual a diferenca pratica entre consistencia forte e eventual? Quando cada uma e aceitavel?
- [ ] Por que "comprar servidor maior" (scale up) tem limite e quando voce deve migrar para scale out?
- [ ] O que sao os SLI, SLO e SLA do sistema que voce opera hoje? Estao definidos corretamente?
- [ ] Dado um sistema com 10M usuarios e ratio read/write de 50:1, como voce estima QPS e storage?
- [ ] Cite 3 decisoes de system design que impactam diretamente a operabilidade do sistema para SRE
- [ ] O que e blast radius e como voce limita a propagacao de falhas na arquitetura?
- [ ] No teorema CAP, por que a escolha real em producao e entre CP e AP, nao entre os tres?
- [ ] Qual a diferenca entre load balancing L4 e L7? Quando voce usaria cada um?
- [ ] Por que sticky session e perigoso para alta disponibilidade?
- [ ] Como voce separa latencia de DNS, TCP/TLS, proxy, aplicacao e banco durante um incidente?
- [ ] O que os cases Google SRE e Amazon Builders' Library ensinam sobre transformar requisitos em contratos operacionais?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 1 - Comunicacao](../fase-01-comunicacao/README.md) - Comunicacao entre servicos: sync, async, filas, streams e delivery semantics
