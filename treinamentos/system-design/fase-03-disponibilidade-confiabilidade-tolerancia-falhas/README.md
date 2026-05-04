# Fase 3: Disponibilidade, Confiabilidade e Tolerancia a Falhas

> Se voce nao projetou para falha, voce projetou para falhar. Em producao, a pergunta nunca e
> "se" algo vai quebrar -- e "quando", e o quanto do sistema vai junto.

---

## O que voce vai aprender

- failure modes
- circuit breaker
- bulkhead
- health checks
- failover
- redundancia
- blast radius
- cell-based architecture
- leader election
- quorum, ISR e `min.insync.replicas`

## Por que isso importa para SRE/Platform

Disponibilidade e tolerancia a falhas sao o nucleo do trabalho de SRE. Tudo que voce opera vai falhar em algum momento -- disco, rede, processo, datacenter inteiro. O que separa um sistema maduro de um fragil e a resposta a essa falha:

- **Redundancia mal planejada**: voce paga por 3 replicas mas o failover nunca foi testado. Quando o primario cai, o secundario tambem nao assume porque o health check nao detectou a falha.
- **Blast radius sem contencao**: um bug em um unico servico derruba toda a plataforma porque nao ha isolamento. Um timeout em uma dependencia externa trava todas as threads e o sistema inteiro para.
- **Failover manual**: voce precisa de intervencao humana as 3h da manha para promover uma replica. O MTTR sobe de segundos para minutos (ou horas).
- **Cross-datacenter sem teste**: voce replica dados entre regioes mas nunca validou se o failover regional funciona. Quando precisa, descobre que o RPO era maior do que imaginava.

A maioria dos incidentes graves em producao nao e causada por falha de um componente -- e causada pela **propagacao descontrolada** dessa falha. Esta fase te ensina a construir o escudo.

---

## Como ler esta fase

Esta fase rende mais se voce acompanhar tres perguntas, nesta ordem:

1. Como manter capacidade de resposta quando um componente falha?
2. Como garantir que a troca de lider ou de primario nao corrompa o estado?
3. Como limitar o raio da falha antes que ela se espalhe para o resto da plataforma?

Se for sua primeira leitura, foque primeiro em `redundancia`, `failover`, `leader election`, `circuit breaker` e `blast radius`. Os detalhes de replicacao entre datacenters servem melhor como consolidacao no final.

---

## Como esta fase se organiza

Esta fase combina dois blocos que, em muitos cursos, aparecem separados:

1. **resiliencia local**
timeouts, circuit breaker, bulkhead, health checks, failover e blast radius.

2. **coordenacao distribuida**
leader election, quorum, fencing, ISR e `min.insync.replicas`.

O motivo para juntar os dois aqui e simples: um sistema altamente disponivel nao depende apenas de ter replicas; depende tambem de saber **quem pode assumir autoridade sem corromper estado** quando a falha acontece.

---

## Parte 1 - Mantendo o Sistema de Pe

## Redundancia

Redundancia e ter **componentes duplicados** prontos para assumir quando o primario falha. Parece simples, mas a implementacao tem nuances criticas.

![Diagrama de redundancia, blast radius e failover](../assets/diagrams/failover-resilience.svg)

### Tipos de redundancia

| Tipo | Como funciona | Exemplo | Trade-off |
|---|---|---|---|
| **Active-passive** | Primario processa, secundario espera em standby | RDS Multi-AZ, Redis Sentinel | Recurso ocioso, failover tem gap |
| **Active-active** | Todos processam simultaneamente | Cluster de app servers atras de LB, DynamoDB Global Tables | Sem recurso ocioso, mas exige consistencia entre nos |
| **N+1** | N nos necessarios + 1 extra para absorver falha | Auto Scaling Group com 4 instancias onde 3 aguentam a carga | Equilibrio entre custo e resiliencia |
| **N+2** | N nos necessarios + 2 extras | Clusters criticos que precisam sobreviver a falha + manutencao simultanea | Mais caro, necessario para sistemas criticos |

### Redundancia em camadas

Redundancia precisa existir em **todas** as camadas do sistema, nao so na aplicacao:

```
DNS (Route 53 health checks + failover routing)
  |
Load Balancer (multi-AZ, cross-zone balancing)
  |
App Servers (N+1 instancias em multiplas AZs)
  |
Cache (Redis cluster com replicas, ou ElastiCache multi-AZ)
  |
Database (replicas sincronas em AZs, async entre regioes)
  |
Storage (S3 cross-region replication, EBS snapshots)
```

Se voce tem redundancia na aplicacao mas um unico banco sem replica, o banco e seu **single point of failure**. A disponibilidade do sistema e limitada pelo componente menos redundante.

### Disponibilidade em serie vs paralelo

**Em serie** (componentes dependentes): a disponibilidade total **cai**.

```
A_total = A1 x A2 x A3
        = 0.999 x 0.999 x 0.999
        = 0.997 (99.7%)
```

**Em paralelo** (componentes redundantes): a disponibilidade **sobe**.

```
A_total = 1 - (1 - A1) x (1 - A2)
        = 1 - (0.001 x 0.001)
        = 0.999999 (99.9999%)
```

Isso explica por que redundancia funciona: dois componentes de 99.9% em paralelo dao 99.9999%. Mas lembre: redundancia em paralelo numa camada nao ajuda se outra camada esta em serie sem redundancia.

---

## Failover

Failover e o mecanismo de **troca automatica** do componente com falha para o componente redundante. Sem failover, redundancia e desperdicio de dinheiro.

### Metricas de failover

| Metrica | Significado | O que impacta |
|---|---|---|
| **RTO (Recovery Time Objective)** | Tempo maximo aceitavel de indisponibilidade | Quanto tempo o usuario fica sem servico |
| **RPO (Recovery Point Objective)** | Quantidade maxima de dados que pode ser perdida | Quanto de dados voce aceita perder (em tempo) |
| **MTTR (Mean Time To Recovery)** | Tempo medio real de recuperacao | Eficiencia do failover na pratica |
| **MTTD (Mean Time To Detect)** | Tempo medio para detectar a falha | Quanto tempo ate o health check pegar |

### Modos de failover

| Modo | RTO tipico | RPO | Quando usar |
|---|---|---|---|
| **Hot standby** | Segundos | Zero (sync replication) | Banco de producao, sistemas financeiros |
| **Warm standby** | Minutos | Segundos a minutos (async replication) | Servicos criticos com tolerancia a minutos de gap |
| **Cold standby** | Horas | Variavel (backup restore) | DR, ambientes nao-criticos |
| **Pilot light** | Minutos a horas | Depende da replicacao | DR cross-region com custo otimizado |

### Como escolher o modo

Nao escolha failover pelo nome da arquitetura. Escolha pelo dano de negocio.

```mermaid
flowchart TD
    Failure[Falha do primario] --> Question{Quanto tempo e dado\nposso perder?}
    Question -->|segundos e zero perda| Hot[Hot standby]
    Question -->|minutos e pequeno gap| Warm[Warm standby]
    Question -->|horas aceitaveis| Cold[Cold standby]
    Question -->|DR com custo menor| Pilot[Pilot light]
```

Exemplo: checkout e banco de pagamentos normalmente pedem RTO baixo e RPO proximo de zero. Um ambiente de relatorios pode aceitar restauracao mais lenta. O erro comum e desenhar tudo como hot standby e descobrir depois que o custo operacional nao se paga.

### Failover automatico vs manual

Failover automatico e o ideal, mas tem riscos:

- **Split brain**: dois nos acreditam ser o primario. Ambos aceitam escritas, dados divergem. Isso e pior que downtime.
- **Flapping**: failover vai e volta rapidamente porque a deteccao e instavel. Cada troca causa disrupcao.
- **False positive**: health check detecta falha que nao existe (network blip), promove o secundario desnecessariamente.

**Para SRE**: failover automatico precisa de health checks confiaveis, quorum para decisao de promocao, e fencing do no antigo (STONITH) para evitar split brain.

#### STONITH (Shoot The Other Node In The Head)

**Por que existe**: quando o health check detecta que o primario pode ter falhado e um secundario e promovido, existe uma janela perigosa: e se o primario **nao** falhou de verdade? Ele pode estar apenas lento (GC pause, rede instavel), e agora temos dois nodes acreditando ser o primario -- split brain. Os dois aceitam escritas, dados divergem. Isso e pior que downtime.

**Como funciona**: fencing e o mecanismo de garantir que o no suspeito **realmente para** antes de o secundario assumir. STONITH e a forma mais agressiva -- literalmente desligar o no fisico ou virtual:

```
Health check detecta: Node A nao responde por 30s
Quorum de 3 sentinels vota: promover Node B

Antes de promover B:
  Sistema envia comando STONITH para Node A:
  - IPMI/BMC: desliga o servidor fisicamente
  - AWS: `ec2:StopInstances` via API
  - VMware: desliga a VM
  - SAN: revoga acesso ao storage de A

Apenas APOS confirmacao de que A foi isolado:
  Node B e promovido a primario
```

**Por que e necesario**: sem fencing, voce pode ter dois primarios gravando dados diferentes. Com fencing, mesmo que A ainda esteja "vivo" mas lento, ele foi isolado do storage/rede antes de B assumir.

**Onde usar**: Redis Sentinel, Patroni (PostgreSQL), Pacemaker/Corosync (Linux HA). Em Kubernetes, o controller manager usa lease locks como forma de fencing logico.

**Para SRE**: sistemas sem fencing nao devem ter failover automatico -- so manual. Se voce opera um banco com failover automatico sem fencing configurado, voce tem split brain latente esperando acontecer. Teste o STONITH periodicamente -- um fence que nao funciona quando precisa e tao ruim quanto nao ter.

---

## Leader Election

Leader election entra nesta fase porque disponibilidade real depende de uma resposta robusta para a pergunta: **quem e o lider agora?** Sem isso, failover automatico vira split brain com outro nome.

Em sistemas distribuidos, muitas vezes um unico no precisa ser o **lider** -- quem coordena escritas, quem executa uma tarefa agendada, quem toma decisoes de roteamento. Leader election e o mecanismo para escolher esse no e lidar com a troca quando ele falha.

### Como funciona

1. Nos participam de uma eleicao usando um sistema de consenso (ZooKeeper, etcd, Raft)
2. Um no e eleito lider; os outros sao followers
3. O lider envia heartbeats periodicos para provar que esta vivo
4. Se os followers nao recebem heartbeat em N segundos, iniciam nova eleicao
5. Novo lider e eleito; sistema continua

### Protocolos de Consenso: Raft, Paxos e ZooKeeper

Esses tres nomes aparecem constantemente em sistemas distribuidos. Cada um resolve o mesmo problema fundamental de formas diferentes.

#### Por que protocolos de consenso existem

O problema: como fazer N nodes concordarem sobre **um unico valor** (quem e o lider, qual e o proximo offset, qual e a configuracao atual) quando nodes podem falhar e a rede pode particionar?

Sem um protocolo formal, dois nodes podem acreditar simultaneamente que sao lideres -- o famoso **split brain**. Isso resulta em dados corrompidos ou divergentes.

#### Raft

**Por que existe**: Paxos (o algoritmo original de consenso) e notoriamente dificil de entender e implementar corretamente. Raft foi desenhado em 2014 especificamente para ser **compreensivel** -- mesmas garantias, design mais explicito.

**Como funciona**:
```
3 nos: A, B, C. A e o lider atual.

Operacao normal:
  Cliente escreve para A
  A propoe a B e C ("vamos gravar X no offset 42?")
  B e C respondem OK (maioria = 2 de 3 = quorum)
  A confirma a escrita para o cliente
  A notifica B e C para commitar

A falha:
  B e C param de receber heartbeat de A (timeout: 150-300ms)
  B incrementa seu term (era term 1, agora term 2)
  B se candidata e pede votos para B e C
  C vota em B (nao votou ainda no term 2)
  B vira lider do term 2
  B retoma operacao
```

**Garantia**: em qualquer momento, so um lider por term. Qualquer no com term antigo que receber mensagem do lider atual descarta suas proprias propostas.

**Onde usar**: etcd usa Raft. CockroachDB usa Raft. Kafka usa Raft (via KRaft desde 3.x). Consul usa Raft.

#### ZooKeeper e Zab

**Por que existe**: ZooKeeper foi criado para resolver um problema especifico em sistemas distribuidos do Yahoo em 2007: como manter configuracao e coordenacao de forma confiavel para clusters grandes (Hadoop, HBase)?

**Como funciona**: ZooKeeper usa o protocolo **Zab** (ZooKeeper Atomic Broadcast) -- similar ao Raft mas desenvolvido independentemente. Mantem um registro hierarquico de nodes (znodes) que podem ser criados, lidos e deletados atomicamente.

```
Znode criado atomicamente:
  /kafka/controller  -> {broker_id: 3, epoch: 7}

Kafka controller election:
  Todos os brokers tentam criar /kafka/controller
  Apenas um ganha (operacao atomica no ZooKeeper)
  Os outros ficam assistindo (watcher)
  Se /kafka/controller desaparece, nova eleicao
```

**Para SRE**: ZooKeeper precisa de maioria para funcionar (cluster de 3 tolera 1 falha, cluster de 5 tolera 2). Se mais da metade dos nos ZooKeeper caem, o cluster Kafka fica sem controller e para de aceitar novos producers. Monitore `zookeeper_avg_latency` e o numero de connections.

#### KRaft: Kafka sem ZooKeeper

**Por que existe**: ZooKeeper era uma dependencia externa que o Kafka precisava operar separadamente. Isso complicava o deployment, criava outro sistema para monitorar e limitar a escalabilidade (ZooKeeper tem limite pratico de ~100k znodes). A proposta **KIP-500** (2019) iniciou a migracao para Raft nativo no Kafka.

**Como funciona**: em vez de delegar eleicao ao ZooKeeper, os proprios brokers Kafka implementam o protocolo Raft internamente. O metadata (topicos, particoes, replicas, configuracoes) e armazenado em um topico interno `__cluster_metadata` replicado entre os nos do quorum de controllers.

```
Kafka com ZooKeeper (legado):
  [Broker 1] [Broker 2] [Broker 3]
       |           |           |
       +-----[ZooKeeper]-------+
       Controller eleito via ZK

Kafka com KRaft (moderno):
  [Broker 1 - controller] [Broker 2] [Broker 3]
  Raft interno entre brokers -- sem ZooKeeper
```

**Vantagens do KRaft**: deployment simplificado, suporte a clusters com 1M+ particoes (vs ~200k com ZooKeeper), metadata mais rapido (log em vez de ZK znodes).

**Para SRE**: em Kafka moderno, KRaft e o caminho recomendado para novos clusters, e ZooKeeper ficou no caminho de depreciacao/remocao nas versoes maiores. Se voce opera clusters antigos com ZooKeeper, trate a migracao para KRaft como projeto planejado: valide compatibilidade, automacao, backup de metadata e estrategia de rollback.

### Exemplos reais

| Sistema | Mecanismo | O que o lider faz |
|---|---|---|
| **Kafka** | Controller election via ZooKeeper/KRaft | Gerencia atribuicao de partitions, ISR, broker registration |
| **etcd** | Raft consensus | Lider aceita todas as escritas, replica para followers |
| **Redis Sentinel** | Quorum de sentinels | Detecta falha do master, promove replica, reconfigura clientes |
| **Kubernetes** | Leader election via Lease objects | Apenas um controller-manager/scheduler ativo por vez |

### Kafka Controller: caso pratico

No Kafka, o controller e o broker responsavel por operacoes administrativas criticas: eleicao de partition leaders, deteccao de brokers falhados, reassignment de replicas.

- O primeiro broker a criar o node `/controller` no ZooKeeper se torna o controller
- Se o controller cai, o ZooKeeper notifica os outros brokers via watcher
- Um novo broker assume criando o node `/controller`
- Com KRaft (Kafka sem ZooKeeper), o protocolo Raft elege o controller diretamente

**Para SRE**: monitore a estabilidade do controller. Trocas frequentes de controller indicam instabilidade no cluster -- pode ser GC pause, network partition, ou ZooKeeper sob pressao.

---

Se ate aqui o foco foi manter redundancia e autoridade corretas durante a falha, a proxima parte entra nos mecanismos que detectam degradacao cedo e impedem que ela se espalhe pelo caminho critico.

## Parte 2 - Detectando e Contendo a Falha

## Health Checks

Health checks sao o mecanismo de **deteccao de falha**. Sem health check confiavel, failover nao funciona.

### Tipos

| Tipo | O que verifica | Exemplo |
|---|---|---|
| **Liveness** | O processo esta rodando? | TCP connect na porta, `GET /healthz` retorna 200 |
| **Readiness** | O processo esta pronto para receber trafego? | `GET /readyz` verifica conexao com banco, cache quente |
| **Startup** | O processo terminou de inicializar? | Evita que liveness mate o container durante startup lento |
| **Deep health** | As dependencias estao saudaveis? | Verifica banco, cache, filas, servicos downstream |

### Armadilhas comuns

- **Health check que so verifica o processo**: o servico responde 200 mas o banco esta fora. Trafego continua chegando e falhando.
- **Deep health check em cascata**: servico A verifica B que verifica C. Se C esta lento, A e B tambem reportam unhealthy. Todo o sistema e removido do pool.
- **Intervalo muito curto**: sobrecarrega o servico e o sistema de monitoramento. Intervalo muito longo: demora para detectar falha.
- **Sem threshold de falha**: uma unica falha de health check remove o no. Network blip causa failover desnecessario.

**Regra pratica**: liveness simples (processo vivo), readiness com dependencias diretas (nao transitivas), threshold de pelo menos 3 falhas consecutivas antes de remover do pool, intervalo de 5-15 segundos para a maioria dos casos.

### Modelo mental correto

```mermaid
flowchart LR
    Liveness["Liveness\nprocesso vivo"] --> Restart[reinicia container]
    Readiness["Readiness\npronto para trafego"] --> LoadBalancer[remove/adiciona no pool]
    Startup["Startup\ninicializacao longa"] --> Protect[evita restart prematuro]
```

Liveness nao deve testar banco, fila e todos os downstreams. Se fizer isso, uma dependencia lenta pode causar restart em massa de servicos saudaveis. Readiness pode verificar dependencias diretas porque decide se a instancia deve receber trafego agora. Startup existe para aplicacoes que demoram a inicializar e nao devem ser mortas antes de terminar boot.

---

## Circuit Breaker

Circuit breaker e um **fusivel** que protege seu servico de ficar chamando uma dependencia que esta falhando.

Voce viu o conceito na Fase 1 como problema de comunicacao. Aqui o foco e operacional: thresholds, fallback, metricas e como evitar que uma dependencia lenta vire incidente global.

### O problema

```
Servico A --> Servico B (fora do ar)

Sem circuit breaker:
  Cada request para A tenta chamar B
  B nao responde, A espera ate timeout (5s)
  Threads de A ficam presas esperando
  A fica lento para todos os clientes
  Clientes de A comecam a timeout
  Cascading failure completa
```

### Os tres estados

```
        sucesso
  +------+------+
  |              |
  v              |
CLOSED ------> OPEN ------> HALF-OPEN
  ^     falhas    |    timer     |
  |    > threshold|    expira    |
  |               |              |
  +---------------+--------------+
    sucesso em         falha em
    half-open          half-open
```

| Estado | Comportamento |
|---|---|
| **CLOSED** | Trafego passa normalmente. Contabiliza falhas. |
| **OPEN** | Todas as chamadas sao rejeitadas imediatamente (fail-fast). Nao tenta chamar a dependencia. |
| **HALF-OPEN** | Permite um numero limitado de chamadas de teste. Se sucesso, volta para CLOSED. Se falha, volta para OPEN. |

### Configuracao tipica

- **Failure threshold**: 5 falhas consecutivas ou 50% de falha em janela de 60s
- **Open timeout**: 30-60 segundos antes de tentar half-open
- **Half-open requests**: 1-3 requests de teste

### Fallback

Quando o circuit esta aberto, o que o servico faz?

- **Retorna cache stale**: dados antigos sao melhores que erro
- **Retorna default**: valor padrao aceitavel para o caso de uso
- **Retorna erro gracioso**: mensagem clara para o cliente, sem expor detalhes internos
- **Degrada funcionalidade**: feature desabilitada temporariamente

**Para SRE**: circuit breaker sem metricas e invisivel. Instrumente: quantas vezes abriu, tempo em cada estado, taxa de fallback. Se o circuit esta abrindo frequentemente, a dependencia tem um problema estrutural.

### Quando nao usar fallback

Fallback ruim e pior que erro claro. Nao retorne valor padrao quando o dominio exige corretude.

| Cenario | Fallback aceitavel? | Por que |
|---|---|---|
| recomendacao de produto falhou | Sim | lista popular ainda entrega experiencia util |
| preco do produto falhou | Nao | preco errado causa perda financeira/compliance |
| autorizacao falhou | Nao | liberar acesso por default e falha de seguranca |
| avatar do usuario falhou | Sim | placeholder nao corrompe negocio |

**Regra pratica**: fallback e bom para experiencia opcional. Para dinheiro, permissao, estoque e identidade, prefira erro claro ou fail closed.

---

## Bulkhead

Bulkhead e o padrao de **isolamento de recursos** inspirado nos compartimentos estanques de um navio. Se um compartimento alaga, os outros continuam intactos.

A Fase 1 apresentou o efeito do acoplamento entre chamadas. Nesta fase, bulkhead entra como desenho deliberado de isolamento de recursos e blast radius.

### O problema

```
Servico com pool unico de 100 threads:

  Endpoint /checkout  --> usa 10 threads (rapido)
  Endpoint /relatorio --> usa 90 threads (lento, consulta pesada)

  /relatorio fica lento --> consome todas as 100 threads
  /checkout para de funcionar --> usuario nao consegue comprar
```

### A solucao

Isolar recursos por funcionalidade critica:

```
Pool de threads para /checkout:    50 threads (reservado, protegido)
Pool de threads para /relatorio:   30 threads (limitado)
Pool de threads para /outros:      20 threads (best-effort)

Se /relatorio consume todos os 30 threads:
  /checkout continua funcionando com seus 50 threads dedicados
```

### Tipos de isolamento

| Tipo | Granularidade | Exemplo |
|---|---|---|
| **Thread pool isolation** | Por dependencia ou endpoint | Hystrix thread pools, Go goroutine pools com semaforo |
| **Process isolation** | Por servico | Microservicos separados, containers distintos |
| **Infrastructure isolation** | Por workload | Clusters separados para producao/batch, databases dedicados |
| **Account isolation** | Por tenant | AWS accounts separadas para blast radius maximo |

**Para SRE**: bulkhead e o que impede que um problema localizado se torne um problema global. Sem bulkhead, qualquer dependencia lenta pode consumir todos os recursos e derrubar o servico inteiro.

---

## Blast Radius

Blast radius e a **extensao do dano** causado por uma falha. O objetivo e minimizar o blast radius de qualquer falha individual.

### Estrategias de contencao

| Estrategia | O que faz | Blast radius |
|---|---|---|
| **Monolito sem isolamento** | Uma falha derruba tudo | Sistema inteiro |
| **Circuit breaker** | Isola dependencias com falha | Funcionalidade especifica |
| **Bulkhead** | Isola pools de recursos | Endpoint ou workload especifico |
| **Cell-based architecture** | Sistema dividido em celulas independentes | Uma celula (% dos usuarios) |
| **Multi-region active-active** | Regioes independentes | Uma regiao |
| **Canary deploy** | Novas versoes para % pequeno de trafego | % do trafego no canary |

### Cell-based architecture

Modelo usado por AWS, Slack, e outros sistemas de larga escala:

```
Sistema dividido em celulas independentes:

  Celula 1: usuarios A-F    (infra propria, banco proprio)
  Celula 2: usuarios G-M    (infra propria, banco proprio)
  Celula 3: usuarios N-T    (infra propria, banco proprio)
  Celula 4: usuarios U-Z    (infra propria, banco proprio)

Router de celula direciona cada request para a celula correta.

Falha na Celula 2: apenas usuarios G-M afetados.
Celulas 1, 3, 4 continuam operando normalmente.
```

**Para SRE**: blast radius e o framework mental para avaliar qualquer mudanca. Antes de fazer deploy, pergunte: "se isso falhar, qual e o blast radius?". Se a resposta e "sistema inteiro", voce precisa de mais contencao.

---

## Parte 3 - Expandindo a Resiliencia para Multiplos Datacenters

## Cross-Datacenter Replication

Para sobreviver a falhas regionais (datacenter inteiro fora, desastre natural, falha de provider), voce precisa de dados e servicos em multiplas localizacoes.

### Modelos de replicacao

| Modelo | Consistencia | Latencia | Complexidade | Quando usar |
|---|---|---|---|---|
| **Sync replication** | Forte | Alta (round-trip entre DCs) | Media | Dados criticos com RPO=0 |
| **Async replication** | Eventual | Baixa (nao espera o DC remoto) | Baixa | Maioria dos casos, RPO>0 aceitavel |
| **Semi-sync** | Pelo menos 1 replica sync | Media | Media | Equilibrio entre consistencia e latencia |

### Kafka Cross-Cluster Mirroring

Kafka nao replica nativamente entre clusters. Ferramentas como MirrorMaker 2 copiam dados entre clusters:

```
Datacenter A (primario)         Datacenter B (DR)
+-------------------+          +-------------------+
| Kafka Cluster A   |  ------> | Kafka Cluster B   |
| Topic: pedidos    | MirrorMaker| Topic: pedidos   |
| Topic: pagamentos |          | Topic: pagamentos |
+-------------------+          +-------------------+
```

**Desafios**:
- **Lag de replicacao**: MM2 tem latencia inerente. Em failover, mensagens em transito podem ser perdidas.
- **Offset translation**: offsets no cluster A e B sao diferentes. Consumers precisam de mapeamento.
- **Topicos de configuracao**: ACLs, configs de topic, consumer groups -- tudo precisa ser replicado.
- **Ciclos**: em setup active-active, evitar que dados repliquem de volta ao cluster original.

### ISR e min.insync.replicas

No Kafka, **ISR (In-Sync Replicas)** e o conjunto de replicas que estao up-to-date com o lider. A configuracao `min.insync.replicas` define quantas replicas precisam confirmar uma escrita para ela ser considerada duravel.

```
Configuracao tipica para durabilidade:
  replication.factor = 3
  min.insync.replicas = 2
  acks = all

Significado:
  - 3 copias de cada partition
  - Escrita so e confirmada quando pelo menos 2 replicas recebem
  - Se apenas 1 replica esta em sync, producer recebe NotEnoughReplicas
```

**Para SRE**: monitore o tamanho do ISR. Se ISR < replication.factor, voce esta operando com menos redundancia do que planejou. ISR encolhendo e sinal de broker lento, disco cheio, ou network issues.

---

## Tabela de Trade-offs

| Decisao | Ganho | Perda |
|---|---|---|
| Active-active em vez de active-passive | Zero downtime em failover, uso total de recursos | Complexidade de consistencia, conflito de escritas |
| Sync replication entre DCs | RPO = 0, nenhum dado perdido | Latencia de escrita sobe (round-trip entre DCs) |
| Circuit breaker agressivo | Falha rapida, protege recursos | Pode abrir em falhas transientes, rejeitar requests validos |
| Bulkhead por endpoint | Isolamento de falha, protege paths criticos | Fragmentacao de recursos, subutilizacao em cenarios normais |
| Cell-based architecture | Blast radius minimo | Complexidade operacional, routing layer adicional |
| Health check com deep check | Detecta falhas reais end-to-end | Pode causar cascata de unhealthy se dependencia transiente falha |
| min.insync.replicas = 2 | Durabilidade garantida | Producer bloqueia se replicas caem abaixo do minimo |

---

## Anti-patterns

| Anti-pattern | Por que e perigoso | O que fazer |
|---|---|---|
| **Redundancia sem failover testado** | Paga por replicas que nunca vao funcionar quando precisar | Game days regulares, chaos engineering, teste de failover em pre-prod |
| **Health check que so verifica o processo** | Servico "saudavel" mas incapaz de processar requests | Readiness check que valida dependencias diretas |
| **Timeout infinito em chamadas externas** | Uma dependencia lenta trava todo o servico | Timeout explicito + circuit breaker em toda chamada externa |
| **Retry sem backoff em cenario de falha** | Amplifica a carga no servico ja degradado (retry storm) | Exponential backoff + jitter + limite de tentativas |
| **Failover cross-region nunca testado** | Descobre na hora do incidente que nao funciona | Failover drill trimestral, runbook atualizado, automacao |
| **Single point of failure escondido** | "Temos 3 replicas" mas todas dependem do mesmo EBS volume | Mapear SPOFs em todas as camadas, incluindo DNS, LB, storage |
| **Circuit breaker sem metricas** | Nao sabe que o circuit abriu, nao sabe quantos requests falham | Instrumentar estados, alertar em transicoes, dashboard visivel |

---

## Labs

| Lab | Arquivo | O que exercita |
|---|---|---|
| Disponibilidade e Falhas | `labs-golang/lab_03_escudo/main.go` | Redundancia, failover e health check com load balancer simulado |

### Como rodar

```bash
cd labs-golang/lab_03_escudo && go run main.go
```

### O que observar

1. **Cenario 1 (sem redundancia)**: servidor unico cai e disponibilidade despenca. Sem backup, qualquer falha e downtime total.
2. **Cenario 2 (com redundancia)**: 3 servidores, health check remove nos com falha do pool. Sistema continua operando com capacidade reduzida.
3. **Cenario 3 (failover + recovery)**: servidor cai, trafego e redirecionado, servidor volta e e readicionado ao pool. Disponibilidade proxima de 100%.

Compare os numeros finais de disponibilidade entre os cenarios. A diferenca entre "sem redundancia" e "com failover + recovery" e o valor concreto do escudo.

### Modelo de Diagnostico: Falha Parcial e Health Check Enganoso

Situacao real:

```text
O processo esta vivo e responde /health, mas nao consegue falar com banco ou fila.
O load balancer continua enviando trafego para a instancia.
Usuarios recebem erro mesmo com "tudo verde" no painel basico.
```

Antes de adicionar mais replicas, diagnostique:

1. O health check mede liveness ou readiness?
2. O load balancer remove instancia ruim do pool?
3. Quanto tempo leva para detectar e remover a instancia?
4. Existe failover automatico ou alguem precisa agir manualmente?
5. Qual e o blast radius quando uma instancia ou dependencia falha?
6. Qual RTO/RPO realista do modelo atual?
7. Existe runbook para recovery?

Use esta leitura para classificar:

| Evidencia | Diagnostico provavel |
|---|---|
| Processo vivo, requests falham | readiness ausente ou fraca |
| Todas replicas dependem do mesmo recurso | SPOF compartilhado |
| Falha de um no derruba tudo | falta de redundancia efetiva |
| Failover demora demais | health interval/threshold mal calibrado |
| Retry amplifica falha | resiliencia sem backoff/circuit breaker |
| Recuperacao depende de pessoa | RTO alto e operacionalmente fragil |

Roteiro da analise:

```text
1. Compare servidor unico, redundancia e failover com recovery.
2. Registre disponibilidade e eventos de failover.
3. Explique diferenca entre liveness e readiness.
4. Estime RTO/RPO para o modelo sem redundancia.
5. Proponha health checks, failover, circuit breaker e reducao de blast radius.
```

Se nao puder rodar o lab, use as evidencias prontas em
[`exercicios/evidencias/desafio_03_resultados_exemplo.md`](../exercicios/evidencias/desafio_03_resultados_exemplo.md).

### Desafio da fase

Depois de rodar os labs ou analisar as evidencias prontas, faca o
[Desafio 03 - Diagnostico de Falha Parcial](../exercicios/desafio_03_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_03_template.md`](../exercicios/resposta_desafio_03_template.md)
e avalie com a rubrica em [`exercicios/desafio_03_rubrica.md`](../exercicios/desafio_03_rubrica.md).

---

## Aprofundamento nos Livros

Os titulos dos livros e caminhos dos PDFs estao centralizados em [REFERENCIAS.md](../REFERENCIAS.md). As tabelas abaixo ainda usam atalhos curtos para economizar espaco.

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Handling a large-scale outage | BBG | p.49-50 | Como grandes empresas respondem a falhas massivas, war rooms, comunicacao |
| How to scale a website to millions | BBG | p.55-57 | Progressao de redundancia: single server -> LB -> replicas -> multi-DC |
| AWS Lambda behind the scenes | BBG | p.51-52 | Como a infra serverless da AWS implementa redundancia e isolamento |
| Kafka Internals: controller e leader election | KDG | cap 5, p.95-97 | Como o Kafka elege o controller, o que acontece quando o controller cai |
| Cross-Cluster Data Mirroring | KDG | cap 8, p.157-180 | MirrorMaker, replicacao entre clusters, active-standby e active-active |
| Reliable delivery: ISR e min.insync.replicas | KDG | cap 6, p.118-121 | Como ISR garante durabilidade, configuracao de replication factor e acks |
| Circuit Breaker Pattern | MSP | Circuit Breaker | Implementacao do pattern, estados, thresholds, fallback strategies |
| Bulkhead Pattern | MSP | Bulkhead | Isolamento de recursos por pool, por processo, por infraestrutura |
| Availability: medicao e nines | SDA | cap 1, p.9-11 | Medicao de disponibilidade, nines, availability em sequencia vs paralelo |
| Failover patterns: active-active e active-passive | SDA | cap 1, p.12 | Diagramas de failover, trade-offs de cada modelo |
| Reliability: MTBF e MTTR | SDA | cap 1, p.15-16 | Como medir confiabilidade, relacao entre reliability e availability, SLOs |
| Fault Tolerance: replication e checkpointing | SDA | cap 1, p.18-20 | Replication-based e checkpointing-based fault tolerance, RTO e RPO |

---

## Livros usados neste modulo

- System Design on AWS
- Kafka - The Definitive Guide
- ByteByteGo - The Big Archive
- Microservices Architecture Design Patterns

---

## Cases reais de uso

### Case 1: Netflix Hystrix e isolamento de dependencias

Fontes oficiais:

- [Netflix/Hystrix - GitHub](https://github.com/Netflix/Hystrix)
- [Netflix/Hystrix Wiki - Home](https://github.com/Netflix/Hystrix/wiki)

**Contexto**

Hystrix nasceu para isolar pontos de acesso a sistemas remotos, parar falhas em cascata e permitir degradacao controlada. O problema era que uma dependencia lenta podia consumir threads, travar chamadas e derrubar a experiencia inteira.

**Design**

```mermaid
flowchart LR
    Caller[Servico chamador] --> Command[Hystrix Command]
    Command --> Circuit[Circuit breaker]
    Command --> Pool[Thread/Semaphore isolation]
    Pool --> Dependency[Dependencia remota]
    Circuit -->|open| Fallback[Fallback / fail fast]
    Dependency -->|erro ou timeout| Metrics[Metricas em tempo real]
    Metrics --> Circuit
```

**Por que esse design faz sentido**

- limita concorrencia por dependencia, em vez de compartilhar todos os recursos
- abre circuito quando erro/latencia passam do limite
- falha rapido quando insistir so aumentaria saturacao
- expoe metricas para operacao decidir e ajustar rapidamente

**Licao para o dia a dia**

Circuit breaker sem bulkhead e incompleto. Se todos os caminhos compartilham o mesmo pool, uma dependencia lenta ainda pode consumir recursos do sistema inteiro. Proteja por dependencia e monitore abertura de circuito como sinal de degradacao real.

### Case 2: AWS Route 53 e shuffle sharding para reduzir blast radius

Fonte oficial:

- [AWS Architecture Blog - Shuffle Sharding: Massive and Magical Fault Isolation](https://aws.amazon.com/blogs/architecture/shuffle-sharding-massive-and-magical-fault-isolation/)

**Contexto**

Em sistemas multi-tenant, espalhar todos os clientes por todos os workers parece eficiente, mas aumenta blast radius: um cliente com trafego problemático ou poison request pode afetar todos. A AWS descreve shuffle sharding como tecnica para isolar grupos pequenos de recursos por cliente/objeto.

**Design**

```mermaid
flowchart TD
    CustomerA[Cliente A] --> ShardA["Workers 1, 4, 8"]
    CustomerB[Cliente B] --> ShardB["Workers 2, 4, 9"]
    CustomerC[Cliente C] --> ShardC["Workers 3, 6, 10"]
    ShardA --> Fleet[Frota compartilhada]
    ShardB --> Fleet
    ShardC --> Fleet
```

**Por que esse design faz sentido**

- preserva redundancia sem colocar todos os clientes no mesmo destino
- reduz chance de dois clientes compartilharem exatamente o mesmo conjunto
- limita impacto de um cliente problemático a um subconjunto da frota
- combina horizontal scaling com isolamento probabilistico

**Licao para o dia a dia**

Alta disponibilidade nao e apenas ter mais instancias. Se todo mundo usa todas as instancias, falhas causadas por carga ou dados ruins podem se espalhar. Pergunte sempre: "qual e o menor grupo de usuarios afetado por esta falha?"

## Checklist de Competencia

Antes de avancar para a Fase 4, voce deve saber responder:

- [ ] Qual a diferenca entre active-active e active-passive? Quando cada modelo e mais adequado?
- [ ] O que e split brain e como leader election e fencing previnem esse problema?
- [ ] Como funciona o circuit breaker? Descreva os 3 estados e quando cada transicao acontece.
- [ ] O que e bulkhead e como ele limita o blast radius de uma dependencia lenta?
- [ ] Qual a diferenca entre liveness e readiness health check? Por que separar os dois?
- [ ] No Kafka, o que e ISR e por que min.insync.replicas importa para durabilidade?
- [ ] Como cross-datacenter replication funciona no Kafka? Quais os desafios de offset translation?
- [ ] Dado um sistema com RTO de 5 minutos e RPO de zero, qual modelo de failover voce escolhe?
- [ ] O que os cases Hystrix e shuffle sharding ensinam sobre limitar blast radius?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 4 - Escalabilidade](../fase-04-escalabilidade/README.md) - Escalabilidade, capacity planning e estrategias de crescimento
