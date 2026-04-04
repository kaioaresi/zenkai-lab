# Fase 0: O Alicerce

> Se voce opera sistemas em producao, voce ja faz system design -- so que sem vocabulario formal.
> Esta fase te da o modelo mental e a linguagem tecnica para transformar decisoes intuitivas em decisoes deliberadas.

---

## Por que isso importa para SRE/Platform

Voce ja recebeu um alerta de madrugada porque um servico nao escalou. Voce ja viu um deploy derrubar producao porque ninguem pensou no rollback. Voce ja discutiu se "bota mais maquina" resolve ou se o problema e arquitetural.

System Design e exatamente isso: o conjunto de decisoes sobre **como componentes se conectam, onde dados ficam, o que acontece quando algo falha, e como o sistema cresce**. A diferenca entre um SRE que apaga incendio e um que previne incendio esta na capacidade de avaliar essas decisoes antes que elas virem alertas.

---

## O que e System Design

System Design e o processo de definir a **arquitetura, componentes, fluxos de dados e mecanismos de resiliencia** de um sistema para satisfazer requisitos funcionais e nao-funcionais.

Nao e sobre codigo. E sobre **decisoes**:

- **Como** os componentes se comunicam (sync, async, event-driven)
- **Onde** os dados vivem e como sao replicados
- **O que** acontece quando um componente falha
- **Quando** escalar e qual estrategia usar (vertical, horizontal, auto)
- **Quanto** custa cada decisao em latencia, consistencia, complexidade operacional

Para SRE/Platform, system design e o que determina se o sistema que voce opera vai ser previsivel e observavel, ou se vai ser uma caixa-preta que te acorda as 3h da manha.

---

## Os 7 Pilares Fundamentais

Qualquer sistema distribuido em producao precisa resolver estes 7 problemas. A arte esta em saber **onde colocar o peso** -- nenhum sistema resolve todos perfeitamente.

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

**Para SRE**: a maioria dos sistemas nao e puramente CP ou AP. Eles sao AP por default e CP em pontos criticos. Saber identificar onde exigir CP e onde aceitar AP e o que separa um design maduro de um design ingenuo.

---

## Numeros que Todo SRE Deve Saber

Esses numeros fundamentam qualquer estimativa de capacidade (back-of-envelope):

| Operacao | Latencia |
|---|---|
| L1 cache reference | ~1 ns |
| L2 cache reference | ~4 ns |
| Branch mispredict | ~5 ns |
| Mutex lock/unlock | ~25 ns |
| Main memory reference | ~100 ns |
| SSD random read | ~16 us |
| Read 1 MB sequentially from memory | ~250 us |
| Round trip within same datacenter | ~500 us |
| Read 1 MB sequentially from SSD | ~1 ms |
| HDD seek | ~10 ms |
| Read 1 MB sequentially from HDD | ~20 ms |
| Send packet CA -> Netherlands -> CA | ~150 ms |

**Por que isso importa**: se voce sabe que um round trip no datacenter custa ~500us e um HDD seek custa ~10ms, voce entende por que cache reduz latencia em 20x e por que SSD muda o jogo para workloads random-read-heavy. Essas ordens de grandeza guiam decisoes de arquitetura.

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

## Mapa Mental: Componentes de um Sistema em Producao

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

## Labs

| Lab | Arquivo | O que exercita |
|---|---|---|
| Monolito que quebra | `labs-golang/lab_00_monolito/main.go` | API simples em Go com SQLite, single worker -- sinta os limites |
| Load test | `labs-golang/lab_00_load_test/main.go` | Bombardeie o monolito com 10, 50, 200 clientes e observe onde quebra |

### O que observar nos labs:

1. **Com 10 clientes**: tudo funciona, latencia baixa
2. **Com 50 clientes**: latencia sobe, alguns timeouts comecam
3. **Com 200 clientes**: falhas em cascata, throughput despenca

O objetivo e **sentir** o problema antes de estudar a solucao. Depois de rodar, responda: o gargalo foi CPU, I/O, banco de dados, ou rede? Como voce sabe?

---

## Aprofundamento nos Livros

### Onde encontrar os PDFs

| Sigla | Livro | Caminho |
|---|---|---|
| BBG | ByteByteGo - The Big Archive | `~/Documentos/livros/livros/system-design-e-arquitetura/avancado/bytebytego-the-big-archive.pdf` |
| SDF | System Design (Fundamentos) | `~/Documentos/livros/livros/system-design-e-arquitetura/fundamentos-basicos/system-design.pdf` |
| SDB | System Design Blueprint | `~/Documentos/livros/livros/system-design-e-arquitetura/intermediario/sd-blueprint.pdf` |
| CTI | Cracking GAAM Technical Interviews | `~/Documentos/livros/livros/system-design-e-arquitetura/intermediario/cracking-gamam-technical-interviews.pdf` |
| SDA | System Design on AWS | `~/Documentos/livros/livros/system-design-e-arquitetura/intermediario/system-design-on-aws.pdf` |
| KDG | Kafka - The Definitive Guide | `~/Documentos/livros/livros/system-design-e-arquitetura/avancado/kafka-the-definitive-guide.pdf` |
| MEM | What Every Programmer Should Know About Memory | `~/Documentos/livros/livros/system-design-e-arquitetura/avancado/what-every-programmer-should-know-about-memory.pdf` |
| MSP | Microservices Architecture Design Patterns | `~/Documentos/livros/livros/system-design-e-arquitetura/intermediario/microservices-architecture-design-patterns.pdf` |

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Golden rules de system design | SDF | completo | Regras de decisao rapida: read-heavy -> cache, write-heavy -> queue, ACID -> RDBMS |
| Mapa mental de arquitetura completa | SDB | poster completo | Visao end-to-end de todos os componentes e como se conectam |
| IaaS vs PaaS vs SaaS | BBG | p.6 | Modelo de responsabilidade em cada camada de cloud |
| Back-of-envelope estimation | BBG | p.157 | Como estimar QPS, storage, bandwidth com numeros reais |
| How to scale a website to millions of users | BBG | p.55-57 | Progressao completa: single server -> LB -> DB replication -> cache -> CDN -> sharding |
| Como Big Tech avalia system design | CTI | introducao | Framework de avaliacao e o que entrevistadores procuram |
| System Design Concepts: os 7 pilares | SDA | cap 1, p.2-18 | Comunicacao, consistencia, disponibilidade, reliability, scalability, maintainability, fault tolerance |
| Fallacies of Distributed Computing | SDA | cap 1, p.20-22 | As 8 falacias com contexto AWS Well-Architected Framework |
| System Design Trade-offs | SDA | cap 1, p.22-26 | Time vs space, latency vs throughput, CAP e PACELC theorem |
| System Design Guidelines | SDA | cap 1, p.27-30 | 5 guidelines: modularity, KISS, metrics, TINSTAAFL, use cases |

---

## Checklist de Competencia

Antes de avancar para a Fase 1, voce deve saber responder:

- [ ] Qual a diferenca pratica entre consistencia forte e eventual? Quando cada uma e aceitavel?
- [ ] Por que "comprar servidor maior" (scale up) tem limite e quando voce deve migrar para scale out?
- [ ] O que sao os SLI, SLO e SLA do sistema que voce opera hoje? Estao definidos corretamente?
- [ ] Dado um sistema com 10M usuarios e ratio read/write de 50:1, como voce estima QPS e storage?
- [ ] Cite 3 decisoes de system design que impactam diretamente a operabilidade do sistema para SRE
- [ ] O que e blast radius e como voce limita a propagacao de falhas na arquitetura?
- [ ] No teorema CAP, por que a escolha real em producao e entre CP e AP, nao entre os tres?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 1 - A Conversa](../fase-01-a-conversa/README.md) - Comunicacao entre servicos: sync, async, filas, streams e delivery semantics
