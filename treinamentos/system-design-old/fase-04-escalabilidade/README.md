# Fase 4: Escalabilidade

> O Twitter passou de 20.000 tweets/dia em 2007 para 500 milhoes/dia em 2013.
> A diferenca entre o sistema que aguenta e o que tomba nao e sorte -- e um conjunto de decisoes
> deliberadas sobre como crescer sem reescrever tudo.

---

## Menu da fase

| Bloco | Topicos |
|---|---|
| **Contexto** | [O que voce vai aprender](#o-que-voce-vai-aprender) · [Por que isso importa para SRE/Platform](#por-que-isso-importa-para-sreplatform) · [Escala e Entrega Caminham Juntas](#escala-e-entrega-caminham-juntas) · [Como ler esta fase](#como-ler-esta-fase) |
| **Escala de servico** | [Vertical vs Horizontal](#escalabilidade-vertical-vs-horizontal) · [Scale Cube](#scale-cube) · [Auto-Scaling](#auto-scaling) |
| **Escala de dados** | [Sharding](#sharding-particionamento-de-dados) · [Consistent Hashing](#consistent-hashing) · [Replication e Read Replicas](#replication-e-read-replicas) |
| **Operacao** | [Capacity Planning](#capacity-planning) · [Deployment Strategies](#deployment-strategies) · [Trade-offs](#tabela-de-trade-offs) · [Anti-patterns](#anti-patterns) |
| **Pratica e dominio** | [Labs](#labs) · [Desafio da fase](#desafio-da-fase) · [Aprofundamento](#aprofundamento-nos-livros) · [Cases reais](#cases-reais-de-uso) · [Checklist](#checklist-de-competencia) |

## Cases reais por topico importante

Use estes cases como fechamento de cada bloco conceitual.

| Topico | Case real | O que observar |
|---|---|---|
| Escala horizontal | [Kubernetes HPA](https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/) | Escalar replicas exige metrica de trigger, janela e limite de capacidade |
| Auto-scaling | [AWS Auto Scaling - Target tracking](https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html) | Media ruim ou metrica atrasada gera oscilacao e scale-out tarde |
| Sharding | [MongoDB - Sharding](https://www.mongodb.com/docs/manual/sharding/) | Chave de shard define distribuicao, queries e custo de resharding |
| Read replicas | [Amazon RDS read replicas](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html) | Replica de leitura melhora throughput, mas introduz stale reads |
| Deployment strategies | [Kubernetes - Rolling updates](https://kubernetes.io/docs/tutorials/kubernetes-basics/update/update-intro/) | Deploy seguro precisa limitar blast radius da versao nova |

---

## O que voce vai aprender

- vertical vs horizontal
- scale cube
- auto-scaling
- sharding
- consistent hashing
- replication e read replicas
- replication lag
- capacity planning
- teoria das filas
- deployment strategies

## Por que isso importa para SRE/Platform

Voce ja viu um sistema cair porque "o trafego dobrou e ninguem planejou". Voce ja escalou verticalmente ate bater no teto da maior instancia disponivel. Voce ja discutiu se sharding resolve ou se o problema e que ninguem mediu a capacidade real antes de lancar a feature.

Escalabilidade e a diferenca entre um sistema que cresce com o negocio e um que vira gargalo. Para SRE, nao basta saber que "horizontal e melhor" -- voce precisa saber **quando** escalar vertical, **como** particionar dados sem criar hotspots, **por que** read replicas resolvem 80% dos problemas de leitura, e **quanto** hardware o sistema realmente precisa. Capacity planning nao e chute -- e matematica com numeros reais.

---

## Escala e Entrega Caminham Juntas

Escalabilidade nao e apenas colocar mais CPU ou mais replicas. Em producao, crescer com seguranca tambem exige mudar o sistema sem derrubar sua capacidade.

```mermaid
flowchart LR
    Commit[Commit] --> Build[Build]
    Build --> Tests[Testes]
    Tests --> Deploy[Deploy]
    Deploy --> Canary[Canary]
    Canary --> Observe[Metricas e logs]
    Observe --> Decision{Saudavel?}
    Decision -->|sim| Rollout[Rollout gradual]
    Decision -->|nao| Rollback[Rollback]
    Rollout --> Flags[Feature flags]
```

Por isso esta fase inclui deployment strategies:

- um deploy ruim pode reduzir a capacidade efetiva para zero
- um canary bem monitorado reduz o blast radius da mudanca
- rollback rapido diminui MTTR
- feature flags desacoplam deploy tecnico de exposicao ao usuario

---

## Como ler esta fase

Leia esta fase em tres blocos: primeiro aumente capacidade (`vertical`, `horizontal`, `scale cube`), depois distribua carga e dados (`auto-scaling`, `sharding`, `replicas`), e so entao feche com `capacity planning` e `deployment strategies`, que sao a parte operacional de crescer sem perder controle.

---

## Escalabilidade Vertical vs Horizontal

### Vertical (Scale Up)

Mais CPU, RAM, disco na mesma maquina. O servidor fica mais potente, mas continua sendo um so.

- **Vantagem**: zero mudanca na aplicacao. Banco de dados, legado, workloads que exigem muita memoria -- tudo funciona sem refatorar.
- **Limite**: a maior instancia da AWS tem 448 vCPUs e 24TB de RAM. Depois disso, acabou. E enquanto troca de instancia, tem downtime.
- **Custo**: cresce exponencialmente. Dobrar a capacidade custa mais que o dobro.
- **Risco**: ponto unico de falha. Se a maquina morre, tudo morre junto.

**Quando usar**: banco de dados relacional que nao suporta sharding facilmente, aplicacoes legadas que nao foram projetadas para distribuicao, cargas que exigem muita memoria em um unico processo (in-memory databases, caches grandes).

### Horizontal (Scale Out)

Mais instancias identicas distribuindo a carga. Cada instancia e descartavel.

- **Vantagem**: sem teto teorico de crescimento. Elimina ponto unico de falha. Custo cresce linearmente.
- **Complexidade**: exige aplicacao stateless, load balancer, externalizacao de estado (sessoes, cache), e estrategia de consistencia.
- **Pre-requisito**: a aplicacao precisa rodar em multiplas copias sem conflito. Se guarda estado local (sessao em memoria, arquivo no disco), precisa refatorar primeiro.

**Quando usar**: APIs stateless, microsservicos, qualquer workload que pode rodar em copias independentes.

### Regra pratica

Comece vertical ate doer. Scale out adiciona complexidade operacional significativa -- state management, consistency, network partitions. So migre quando vertical nao atende mais, ou quando voce precisa de alta disponibilidade que uma unica maquina nao consegue oferecer.

---

## Scale Cube

O Scale Cube e um modelo mental para pensar em tres formas independentes de escalar um sistema.

| Eixo | Estrategia | Exemplo | Trade-off |
|---|---|---|---|
| **X-axis** | Clonar instancias iguais | 10 replicas stateless atras de um load balancer | Simples, mas exige estado externo |
| **Y-axis** | Separar por funcao/dominio | catalog-service, payment-service, notification-service | Mais autonomia, mais rede e operacao |
| **Z-axis** | Separar por dados/tenant | shard por `user_id`, regiao ou tenant | Escala dados, mas cria roteamento e resharding |

Na pratica, a ordem conservadora costuma ser:

1. **X-axis**: replique a aplicacao stateless.
2. **Y-axis**: separe dominios quando ownership e ritmo de mudanca justificarem.
3. **Z-axis**: particione dados quando volume, isolamento ou compliance exigirem.

**Erro comum**: pular direto para Y-axis porque "microservicos escalam". Muitas vezes o problema era X-axis simples: mais replicas, load balancer e estado fora da instancia.

---

## Auto-Scaling

Auto-scaling e o ajuste automatico do numero de instancias baseado em metricas. Em vez de provisionar para o pico e pagar pelo ocioso, voce escala sob demanda.

### Metricas de trigger

| Metrica | Bom para | Cuidado |
|---|---|---|
| CPU | Workloads compute-bound | Para I/O-bound, CPU fica baixa mesmo sob carga |
| Queue depth | Workers de fila | Precisa de threshold bem calibrado |
| Latencia p99 | APIs com SLA | Reativo -- quando disparar, usuario ja sentiu |
| Request count | Picos previsiveis | Pode escalar por trafego leve que nao exige mais instancias |
| Custom metrics | Cenarios especificos | Mais complexidade de implementacao |

### Problemas comuns

- **Cold start**: a instancia nova leva tempo para subir, aquecer cache, compilar JIT. Picos subitos ja passaram quando a instancia esta pronta. Solucao: pre-warming, provisioned concurrency, ou manter um buffer minimo.
- **Thrashing**: scale out seguido de scale in seguido de scale out. Acontece quando o cooldown e muito curto ou o threshold e muito proximo da carga normal. Solucao: cooldown assimetrico -- scale out rapido, scale in lento.
- **Scale-to-zero sem mecanismo de wake**: se o auto-scaling remove todas as instancias, quem recebe a proxima request? Precisa de minimo >= 1 ou mecanismo de cold start rapido (Lambda, Cloud Run).

### Timeline de auto-scaling em producao

```
Tempo 0:     1 instancia, CPU ~20%
Tempo 5min:  Pico de trafego, CPU sobe para 80%
Tempo 7min:  Alarm dispara, ASG cria instancia 2
Tempo 9min:  Instancia 2 pronta, LB distribui, CPU cai para ~40% em cada
Tempo 20min: Trafego normaliza, CPU ~20% em ambas
Tempo 25min: CPU < 30% por 5 min, ASG remove instancia 2
```

Voce so pagou pela instancia extra durante 20 minutos. Isso e o valor do auto-scaling.

### Como escolher a metrica certa

Auto-scaling bom escala pelo gargalo real, nao pela metrica mais facil.

| Workload | Metrica melhor | Por que CPU pode enganar |
|---|---|---|
| API CPU-bound | CPU ou active requests | CPU representa trabalho real |
| API esperando banco | p95/p99 + connection pool usage | CPU fica baixa enquanto threads esperam I/O |
| Worker de fila | queue depth / age of oldest message | CPU pode estar baixa enquanto backlog cresce |
| Kafka consumer | consumer lag | throughput precisa acompanhar producao |
| Websocket | conexoes ativas + memoria | CPU nao mostra capacidade de conexoes |

```mermaid
flowchart LR
    Load[Carga aumenta] --> Bottleneck{Qual recurso satura?}
    Bottleneck --> CPU[CPU]
    Bottleneck --> IO[I/O ou banco]
    Bottleneck --> Queue[Fila]
    CPU --> ScaleCPU[escala por CPU]
    IO --> ScaleCustom[escala por latencia/pool]
    Queue --> ScaleLag[escala por backlog/lag]
```

**Regra pratica**: scale out rapido, scale in lento. Escalar para cima tarde causa incidente; escalar para baixo cedo causa thrashing.

---

## Sharding (Particionamento de Dados)

Quando um unico banco nao aguenta o volume de dados ou a carga de queries, voce divide os dados entre multiplos bancos. Cada pedaco e um **shard**.

### Estrategias de particionamento

| Estrategia | Como funciona | Quando usar | Problema |
|---|---|---|---|
| **Range-based** | Dados divididos por faixa (A-M no shard 1, N-Z no shard 2) | Dados naturalmente ordenados (timestamp, ID sequencial) | Hotspots se a distribuicao nao e uniforme |
| **Hash-based** | Hash da chave determina o shard (hash(user_id) % N) | Distribuicao uniforme, sem necessidade de range queries | Resharding e caro quando adiciona shards |
| **Directory-based** | Lookup table mapeia chave para shard | Flexibilidade total | Lookup table vira ponto unico de falha |

### Vertical vs Horizontal Partitioning

- **Vertical**: separa colunas em tabelas diferentes. Exemplo: dados de perfil em um banco, dados de atividade em outro. Util quando diferentes colunas tem padroes de acesso muito distintos.
- **Horizontal**: separa linhas entre bancos. Exemplo: usuarios 1-1M no shard 1, 1M-2M no shard 2. E o que a maioria das pessoas quer dizer quando fala "sharding".

### O problema do resharding

Quando voce tem 4 shards e precisa de 8, mover dados entre shards e um pesadelo operacional. Consistent hashing ameniza isso. Mesmo assim, e complexo. Sharding e uma decisao que voce evita ate nao ter escolha.

### Antes de shardar, tente isto

Sharding resolve capacidade, mas cria custo permanente de operacao. Antes dele, valide:

- query tem indice correto?
- cache resolveria o read-heavy path?
- read replica absorve leitura?
- particionamento por tempo resolve crescimento?
- vertical scaling ainda e mais barato?
- o gargalo e realmente banco ou e aplicacao/pool/conexao?

```mermaid
flowchart TD
    Problem[Banco no limite] --> Index{Indice/modelo correto?}
    Index -->|nao| FixIndex[ajuste query/modelo]
    Index -->|sim| Reads{Leitura domina?}
    Reads -->|sim| CacheReplica[cache/read replicas]
    Reads -->|nao| Writes{Escrita domina?}
    Writes -->|sim| Sharding[considerar sharding]
    Writes -->|nao| Investigate[medir gargalo real]
```

**Por que ser conservador**: depois de shardar, join cross-shard, transacao multi-shard, rebalancing, backup, restore e debugging ficam mais dificeis. Sharding deve ser resposta a evidencia, nao a ansiedade de escala.

### Consistent Hashing

**Por que existe**: o problema do resharding com hash simples (`hash(key) % N`) e que ao mudar N (adicionar ou remover um shard), **quase todos** os dados precisam migrar. Se voce tem 4 shards e adiciona 1 (total 5), `hash(key) % 4` e diferente de `hash(key) % 5` para a maioria das chaves -- voce move ~80% dos dados.

**Como funciona**: em vez de mapear chaves diretamente para shards, voce mapeia **tanto chaves quanto shards para um anel circular de valores hash** (ex: 0 a 2^32).

```
Anel (simplificado, valores 0-100):

        0/100
          |
    N3(90)|
          |
  N2(60)  |  N1(30)
          |
        N4(75)

Regra: uma chave pertence ao primeiro no encontrado
       no sentido horario a partir de hash(key)

hash("user:1") = 20  --> pertence ao N1 (30, proximo no sentido horario)
hash("user:2") = 50  --> pertence ao N2 (60)
hash("user:3") = 70  --> pertence ao N4 (75)
hash("user:4") = 80  --> pertence ao N3 (90)

Adicionando N5 no ponto 40:
  Apenas chaves entre 30 e 40 migram de N2 para N5
  Todo o resto permanece no mesmo no
  Migracao: ~1/N dos dados (1/5 = 20%), nao ~80%
```

**Virtual nodes**: um refinamento importante -- em vez de cada no fisico ter 1 ponto no anel, tem **N pontos** (virtual nodes). Isso distribui a carga de forma mais uniforme e facilita a adicao de nos com capacidades diferentes.

```
N1 fisico = virtual nodes: N1a(10), N1b(45), N1c(80)
N2 fisico = virtual nodes: N2a(25), N2b(55), N2c(90)

Com 150 virtual nodes por no fisico (padrao Cassandra):
  Distribuicao e muito mais uniforme
  Adicionar N3 move apenas 1/3 dos vnodes, nao um bloco contiguous
```

**Onde usar**: Cassandra usa consistent hashing com virtual nodes. DynamoDB usa internamente. Amazon ElastiCache Cluster usa. CDNs para distribuir conteudo entre edge nodes.

**Para SRE**: quando um no e adicionado ao Cassandra, o rebalanceamento de dados pode saturar disco e rede. Monitore `load` e `stream` progress durante adicionamento de nos. Cassandra permite limitar o throughput de streaming com `stream_throughput_outbound_megabits_per_sec`.

---

## Replication e Read Replicas

### Replicacao

Copiar dados de um no para outros para durabilidade e disponibilidade.

| Tipo | Como funciona | Trade-off |
|---|---|---|
| **Sincrona** | Escrita so confirma quando todas as replicas gravam | Consistencia forte, mas latencia alta e disponibilidade reduzida |
| **Assincrona** | Escrita confirma no primario, replicas recebem depois | Baixa latencia, mas replica pode estar atrasada (replication lag) |
| **Semi-sincrona** | Escrita confirma quando pelo menos 1 replica grava | Meio-termo entre consistencia e latencia |

### Read Replicas

A maioria dos sistemas e read-heavy (ratio 100:1 ou mais). Read replicas absorvem o trafego de leitura, liberando o primario para escritas.

```
Escritas (5%)  -----> [Primario] ----replicacao----> [Replica 1] <----- Leituras (95%)
                                 ----replicacao----> [Replica 2] <----- Leituras
                                 ----replicacao----> [Replica 3] <----- Leituras
```

**Para SRE**: monitore `replication_lag` como metrica critica. Se o lag sobe, leituras da replica retornam dados stale. Em sistemas onde consistencia importa (saldo, estoque), a aplicacao precisa rotear leituras criticas para o primario. A maioria das leituras (feed, historico, dashboard) tolera lag de poucos segundos sem impacto para o usuario.

### Replication lag como fonte de bugs

Cenario classico: usuario cria um pedido (escrita no primario), e imediatamente consulta "meus pedidos" (leitura na replica). O pedido nao aparece porque a replica ainda nao recebeu a escrita. Solucao: read-your-writes consistency -- apos escrita, rotear a proxima leitura do mesmo usuario para o primario.

---

## Capacity Planning

Capacity planning e a pratica de estimar quanto recurso o sistema precisa para atender a demanda atual e futura. Nao e chute -- e back-of-envelope com numeros reais.

### O que estimar

1. **QPS (queries per second)**: quantas requisicoes por segundo no pico?
2. **Storage growth**: quanto dado acumula por mes? Em 1 ano? Em 5 anos?
3. **Memory**: quanto cache para atingir o SLA de latencia?
4. **Network bandwidth**: quantos MB/s de entrada e saida?
5. **IOPS**: quantas operacoes de disco por segundo o banco precisa?

### Teoria das filas na pratica

Sistemas saturados se comportam como filas. Mesmo antes de falhar, a latencia cresce de forma nao linear quando a utilizacao se aproxima de 100%.

- **Arrival rate (lambda)**: quantas requisicoes chegam por segundo.
- **Service rate (mu)**: quantas requisicoes o sistema consegue processar por segundo.
- **Utilization (rho)**: `lambda / mu`. Acima de 70-80%, pequenas variacoes ja aumentam muito a fila.
- **Queue depth**: quantas requisicoes esperam processamento.
- **Little's Law**: `L = lambda * W`, onde `L` e itens no sistema, `lambda` e taxa de chegada, `W` e tempo medio no sistema.

Exemplo: se chegam 100 requests/s e o tempo medio no sistema e 200ms, entao ha em media `100 * 0.2 = 20` requests em andamento. Se o tempo sobe para 2s, agora ha 200 requests em andamento. Isso consome conexoes, memoria, goroutines/threads e pode virar cascading failure.

**Para SRE**: alertar so em CPU perde saturacao de filas. Monitore queue depth, tempo em fila, active requests, connection pool usage e consumer lag.

### Exemplo: sistema de pedidos

- 10M pedidos/mes = ~4 pedidos/segundo (media), ~40/s no pico (10x)
- Cada pedido: ~2KB = 10M * 2KB = 20GB/mes de storage novo
- Em 3 anos: 20GB * 36 = 720GB
- Read/write ratio 50:1 = 200 reads/segundo no pico
- Cache top 10% dos pedidos recentes: ~2GB em Redis

Esses numeros dizem: um RDS com read replica e um Redis pequeno resolvem. Nao precisa de sharding. Nao precisa de Kafka. Simplicidade primeiro.

### Hardware selection

Escolha de hardware nao e sobre pegar o maior -- e sobre alinhar o perfil do recurso com o perfil da carga.

| Perfil de carga | O que priorizar | Exemplo |
|---|---|---|
| Compute-bound (hash, encoding, ML) | CPU, cores | c5/c6i na AWS |
| Memory-bound (cache, in-memory DB) | RAM | r5/r6i na AWS |
| Storage-bound (data lake, logs) | Disco, IOPS | i3/d3 na AWS, NVMe |
| Network-bound (proxy, LB, streaming) | Bandwidth | instancias com enhanced networking |

Para Kafka especificamente: disco e a prioridade numero um. Kafka e um log distribuido -- sequential write e read dominam. SSD nao e necessario se o throughput sequencial do HDD atende. CPU e pouco relevante (compressao/descompressao e o maior custo). Memoria importa para page cache do OS -- quanto mais RAM, mais dados ficam em cache e menos disk I/O.

#### Page Cache: por que RAM importa para o Kafka

**Por que existe**: toda vez que um programa le um arquivo, o OS le mais do que o necessario e armazena o excesso em uma area de RAM chamada **page cache**. Se o mesmo dado for lido novamente, o OS serve da RAM em vez de ir ao disco.

**Como funciona**:
```
Consumer le mensagem do offset 1000:
  1. Kafka faz read() do arquivo de segmento
  2. OS verifica: esses blocos estao no page cache?
     SIM -> serve da RAM (~100ns)
     NAO -> le do disco (~10ms), armazena no page cache, serve
  3. Proximo consumer que ler offset 1000:
     -> page cache hit, sem disk I/O

Kafka com 64GB RAM:
  O SO pode manter ~60GB de dados de topico em page cache
  Consumers que leem dados recentes (lag pequeno) nunca tocam o disco
  Apenas consumers com lag grande (horas atras) vao ao disco
```

**Por que Kafka usa page cache em vez de cache proprio**: Kafka delega o cache ao OS intencionalmente. Isso significa que um restart do processo Kafka **nao esvazia o cache** -- o page cache persiste enquanto o OS estiver rodando. Aplicacoes com cache proprio perdem o cache no restart.

**Para SRE**: em brokers Kafka, monitore `page_cache_hit_ratio` e `kafkaServer_BrokerTopicMetrics_BytesOutPerSec` vs `kafkaServer_BrokerTopicMetrics_BytesInPerSec`. Se consumers estao lendo data antiga, o disco vai ao limite. A solucao e aumentar RAM (mais page cache) ou separar consumers de replay em brokers dedicados.

#### WAL (Write-Ahead Log)

**Por que existe**: como um banco de dados garante que uma escrita confirmada nao seja perdida se o servidor cair no meio de uma operacao? Modificar dados diretamente em disco e lento (requer random I/O) e perigoso (crash no meio deixa dado corrompido).

**Como funciona**: antes de modificar qualquer dado na tabela, o banco escreve a **intencao da modificacao** em um arquivo sequencial (WAL). So apos o WAL ser persistido (fsync), o banco confirma a transacao. A modificacao real na tabela pode acontecer depois, em background.

```
Transaction COMMIT:
  1. Escreve no WAL (sequential write, muito rapido):
     [LSN 12345] UPDATE accounts SET balance=4000 WHERE id=1
  2. fsync() -- garante que WAL esta no disco
  3. Retorna sucesso para o cliente
  4. Em background: aplica mudanca nas paginas da tabela (data files)

Crash antes do passo 4:
  Na recovery, banco le o WAL
  Reenaplica [LSN 12345] nas paginas da tabela
  Banco fica consistente
```

**Por que sequential write e rapido**: WAL sempre escreve no final do arquivo (append). Disco (HDD ou SSD) e muito mais rapido para escrita sequencial do que para escrita aleatoria. Isso torna o WAL de baixa latencia.

**Onde usar**: PostgreSQL (pg_wal), MySQL/InnoDB (redo log), Kafka (o proprio log e um WAL), RocksDB (WAL), SQLite (journal).

**Para SRE**: o WAL e o mecanismo de recovery. Em PostgreSQL, `archive_mode` copia WAL segments para backup. `pg_basebackup` + WAL archives = point-in-time recovery (PITR). Se o diretorio WAL encher o disco, o banco trava -- monitore `pg_wal` com alerta em 70% do disco.

---

## Deployment Strategies

Como colocar codigo novo em producao sem derrubar o sistema.

Deployment e delivery entram aqui porque **capacidade sem operabilidade nao escala de forma sustentavel**. Toda vez que o sistema cresce, o risco de uma mudanca mal feita cresce junto.

| Estrategia | Como funciona | Risco | Rollback |
|---|---|---|---|
| **Big bang** | Substitui tudo de uma vez | Alto: se falha, afeta 100% dos usuarios | Lento e doloroso |
| **Rolling** | Substitui instancias uma a uma | Medio: versoes coexistem temporariamente | Remove instancias novas, mantem antigas |
| **Blue/green** | Dois ambientes identicos, troca o trafego | Baixo: rollback e trocar de volta | Instantaneo: aponta LB para ambiente antigo |
| **Canary** | Nova versao em % pequeno do trafego, expande gradualmente | Baixo: blast radius controlado | Remove canary, 100% fica na versao antiga |
| **Feature flag** | Codigo novo deploy, funcionalidade desligada ate ativar | Muito baixo: deploy != release | Desliga a flag |

### Para SRE

- **Rolling** e o default para a maioria dos servicos stateless. ECS, Kubernetes, e ASG usam isso nativamente.
- **Blue/green** e ideal quando voce precisa de rollback instantaneo e pode pagar pelo dobro da infra durante o deploy.
- **Canary** e o gold standard para servicos criticos. Expor 1% do trafego a versao nova e monitorar metricas antes de expandir. Se o error rate sobe, rollback automatico.
- **Feature flags** desacoplam deploy de release. Voce deploya codigo a qualquer hora e ativa a funcionalidade quando quiser, para quem quiser.
- **CI/CD** nao e so automacao de pipeline. E o mecanismo que reduz tempo entre mudanca, validacao e rollback.

---

## Tabela de Trade-offs

| Decisao | Ganho | Perda |
|---|---|---|
| Scale up em vez de scale out | Simplicidade, zero mudanca na app | Teto fisico, ponto unico de falha, custo exponencial |
| Scale out em vez de scale up | Sem teto, alta disponibilidade, custo linear | Complexidade: stateless, LB, consistencia, network partitions |
| Auto-scaling | Custo otimizado, elasticidade | Cold start, thrashing se mal configurado, complexidade de metricas |
| Sharding | Escala de dados alem de uma maquina | Complexidade massiva: resharding, cross-shard queries, joins impossiveis |
| Read replicas | Absorve 95% das leituras, libera primario | Replication lag, read-your-writes precisa de tratamento especial |
| Replicacao sincrona | Consistencia forte | Latencia maior, disponibilidade reduzida (se replica cai, escrita trava) |
| Replicacao assincrona | Baixa latencia, alta disponibilidade | Dados podem estar stale, risco de perda se primario cai antes de replicar |
| Canary deploy | Blast radius minimo | Mais complexidade de infra, metricas por versao, rollback automatizado |
| Feature flags | Deploy desacoplado de release | Precisa governanca: dono, prazo de remocao, rollback testado |

---

## Anti-patterns

### 1. Sharding prematuro

Voce tem 100GB de dados e 500 QPS. Um unico PostgreSQL com read replica resolve. Mas alguem leu um artigo sobre como o Instagram faz sharding e agora voce tem 4 shards, cross-shard queries que levam 3x mais tempo, e ninguem sabe em qual shard esta o dado do cliente que reclamou. **Regra**: esgote vertical + read replicas + cache antes de considerar sharding.

### 2. Auto-scaling sem observabilidade

Voce configurou auto-scaling por CPU. O sistema esta com latencia alta, mas CPU esta em 30% porque o gargalo e I/O de banco. O auto-scaling nao dispara. Voce adiciona instancias manualmente, mas o problema piora porque mais instancias = mais conexoes ao banco = banco mais lento. **Regra**: antes de auto-scaling, saiba qual e o gargalo real.

### 3. Read replica como solucao para tudo

"O banco esta lento, adiciona mais replicas." Mas o problema e uma query sem indice que faz full table scan. Mais replicas so replicam o problema. **Regra**: otimize a query antes de jogar hardware no problema.

### 4. Capacity planning baseado em media

"Nosso trafego medio e 100 req/s, entao provisionamos para 100 req/s." Picos sao 10-50x a media. Black Friday, lancamento de feature, viral em rede social. **Regra**: planeje para o pico, nao para a media. Use p95/p99 do trafego historico.

### 5. Deploy big bang em producao

"Funciona em staging, manda tudo de uma vez." Staging nao tem o trafego real, os dados reais, nem os edge cases reais. Se quebra, 100% dos usuarios sao afetados. **Regra**: canary ou rolling primeiro, sempre. Big bang so para servicos internos sem impacto externo.

### 6. Feature flag permanente

Feature flag criada para reduzir risco de release vira codigo permanente. Se ninguem remove, o sistema acumula caminhos condicionais que ninguem testa. **Regra**: toda flag precisa de dono, data de expiracao, dashboard e plano de remocao.

---

## Labs

| Lab | Arquivo | O que exercita |
|---|---|---|
| App escalavel | `labs-golang/lab_04_app/main.go` | API em Go com processamento CPU-bound -- base para testar scaling |
| Benchmark | `labs-golang/lab_04_benchmark/main.go` | Load test contra 1 instancia vs 4 instancias com nginx LB |

### Como rodar

```bash
# Terminal 1: app standalone
cd labs-golang/lab_04_app && go run main.go

# Terminal 2: benchmark contra instancia unica
cd labs-golang/lab_04_benchmark && go run main.go 100 20 http://localhost:8080

# Cenario escalado com Docker Compose
cd labs-golang/lab_04_app
docker compose -f lab_04_go.docker-compose-single.yml up --build -d
go run ../lab_04_benchmark/main.go 100 20 http://localhost:8080

docker compose -f lab_04_go.docker-compose-single.yml down
docker compose -f lab_04_go.docker-compose-scaled.yml up --build -d
go run ../lab_04_benchmark/main.go 100 20 http://localhost:8080

docker compose -f lab_04_go.docker-compose-scaled.yml down
```

### O que observar

- **1 instancia**: throughput limitado, p99 alto sob carga
- **4 instancias + nginx**: throughput ~3-4x maior, p99 mais baixo, distribuicao uniforme entre workers
- O ganho nao e 4x perfeito por causa do overhead do load balancer e contencao de CPU
- Se um worker morrer, os outros continuam atendendo -- resiliencia sem complexidade

### Modelo 2: Diagnostico em Docker

Situacao real:

```text
Uma aplicacao foi empacotada em Docker Compose.
Com uma instancia, o p99 fica alto em pico.
Com quatro instancias e nginx, o throughput melhora, mas nao escala perfeitamente.
O time precisa descobrir se o limite esta na app, no host, no balanceador ou em estado compartilhado.
```

Antes de propor Kubernetes ou sharding, diagnostique:

1. Quantos containers estao rodando?
2. O nginx distribui requests entre instancias?
3. Algum container concentra trafego?
4. CPU do host saturou?
5. A aplicacao e stateless?
6. Existe volume, arquivo local ou sessao presa a instancia?
7. O gargalo e compute-bound, I/O-bound ou no load balancer?

Comandos uteis:

```bash
docker compose ps
docker compose logs --tail=50
docker stats
curl -s http://localhost:8080/info
```

Use esta leitura para classificar:

| Evidencia | Diagnostico provavel |
|---|---|
| 1 instancia com p99 alto e CPU alta | compute-bound, scale out pode ajudar |
| 4 instancias melhoram menos que 4x | overhead, CPU do host ou LB |
| uma instancia recebe quase tudo | balanceamento ruim ou sticky session |
| replicas quebram estado de usuario | app nao e stateless |
| todos containers lentos juntos | gargalo compartilhado no host ou dependencia |
| falha de um container nao derruba tudo | redundancia efetiva na camada app |

Roteiro da analise:

```text
1. Rode benchmark contra instancia unica.
2. Rode benchmark contra 4 instancias com nginx.
3. Compare throughput, p95/p99 e distribuicao por instancia.
4. Observe docker stats durante o teste.
5. Declare se scale out resolveu o gargalo ou apenas mudou o limite.
6. Defina a proxima melhoria: stateless, autoscaling, banco externo ou capacity planning.
```

Se nao puder rodar o lab, use as evidencias prontas em
[`exercicios/evidencias/desafio_04_resultados_exemplo.md`](../exercicios/evidencias/desafio_04_resultados_exemplo.md).

### Desafio da fase

Depois de rodar os labs ou analisar as evidencias prontas, faca o
[Desafio 04 - Diagnostico de Escalabilidade em Docker](../exercicios/desafio_04_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_04_template.md`](../exercicios/resposta_desafio_04_template.md)
e avalie com a rubrica em [`exercicios/desafio_04_rubrica.md`](../exercicios/desafio_04_rubrica.md).

---

## Aprofundamento nos Livros

Os titulos dos livros e caminhos dos PDFs estao centralizados em [REFERENCIAS.md](../REFERENCIAS.md). As tabelas abaixo ainda usam atalhos curtos para economizar espaco.

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Scaling website to millions of users | BBG | p.55-57 | Progressao completa: single server -> LB -> DB replication -> cache -> CDN -> sharding |
| Vertical vs horizontal partitioning | BBG | p.82-83 | Quando separar colunas vs linhas e o impacto em queries e performance |
| Read replica pattern | BBG | p.103-105 | Como read replicas funcionam, replication lag, e quando rotear para o primario |
| How does Twitter work | BBG | p.24-25 | Fan-out on write vs fan-out on read, e por que o Twitter mudou de abordagem |
| How Amazon builds and operates software | BBG | p.33-34 | Praticas de deploy, ownership, e operacao em escala massiva |
| Deployment strategies | BBG | p.30-31 | Blue/green, canary, rolling -- comparacao visual com trade-offs |
| Scale Cube e decomposicao de escala | SDB | poster completo | Separacao entre replicas, microservicos e sharding como eixos diferentes de escala |
| Hardware selection para Kafka | KDG | cap 2, p.28-37 | Como dimensionar disco, memoria, CPU e rede para brokers Kafka |
| Kafka Clusters: how many brokers? | KDG | cap 2, p.31-32 | Criterios para decidir o tamanho do cluster: throughput, retencao, replicacao |
| Production concerns | KDG | cap 2, p.36-37 | Garbage collection, datacenter layout, colocacao com ZooKeeper |
| Scalability: vertical vs horizontal | SDA | cap 1, p.16-17 | Definicao, diagramas de scale up vs scale out, quando usar cada um |
| Maintainability: operability, lucidity, modifiability | SDA | cap 1, p.17-18 | Os 3 aspectos de manutenibilidade e impacto em sistemas grandes |
| Load balancing e scaling | SDA | cap 5 (livro completo) | Abordagens detalhadas de scaling e mecanismos de load balancing na AWS |

---

## Livros usados neste modulo

- System Design on AWS
- ByteByteGo - The Big Archive
- Cracking GAAM Technical Interviews

---

## Cases reais de uso

### Case 1: Uber DOMA para reduzir complexidade de milhares de microservicos

Fonte oficial:

- [Uber Engineering - Introducing Domain-Oriented Microservice Architecture](https://www.uber.com/blog/microservice-architecture/)

**Contexto**

Uber saiu de poucos monolitos para milhares de microservicos. Isso aumentou autonomia e escala organizacional, mas tambem criou complexidade para features simples, descoberta de ownership e integracao entre dominios.

**Design**

```mermaid
flowchart TD
    Product[Product teams] --> Gateway[Domain gateway]
    Gateway --> DomainA[Domain service A]
    Gateway --> DomainB[Domain service B]
    DomainA --> Extension[Extension points]
    DomainB --> Platform[Shared platform]
```

**Por que esse design faz sentido**

- agrupa servicos por dominio, nao por crescimento acidental
- reduz acoplamento entre times consumidores e servicos internos
- preserva independencia de deploy sem expor complexidade demais
- cria extensoes e contratos para acelerar features repetidas

**Licao para o dia a dia**

Escalar servicos sem escalar boundaries vira entropia. Quando o numero de microservicos cresce, a pergunta deixa de ser "consigo escalar horizontalmente?" e passa a ser "consigo entender, operar e evoluir este dominio?"

### Case 2: Miro em Amazon EKS para suportar hipercrescimento

Fonte oficial:

- [AWS Case Study - Miro Drives Hypergrowth with Amazon EKS](https://aws.amazon.com/solutions/case-studies/miro-eks-case-study/)

**Contexto**

Miro cresceu rapidamente e precisava reduzir overhead operacional para continuar entregando produto. Segundo o case oficial da AWS, a empresa passou a usar Amazon EKS para reduzir custo e tempo gasto em manutencao de clusters.

**Design**

```mermaid
flowchart LR
    Users[Usuarios globais] --> App[Aplicacao Miro]
    App --> Services[Servicos containerizados]
    Services --> EKS[Amazon EKS]
    EKS --> Autoscaling[Scaling e operacao gerenciada]
    EKS --> Teams[Times focados em produto]
```

**Por que esse design faz sentido**

- abstrai parte da operacao de Kubernetes para um servico gerenciado
- permite escalar workload containerizado sem cada time operar cluster manualmente
- reduz toil e libera engenharia para produto
- torna capacidade, deploy e manutencao mais padronizados

**Licao para o dia a dia**

Escalabilidade nao e so adicionar replicas. Se a operacao da plataforma consome o time, o gargalo vira humano. Servicos gerenciados podem ser uma decisao arquitetural correta quando reduzem toil e preservam velocidade com controle.

## Checklist de Competencia

Antes de avancar para a Fase 5, voce deve saber responder:

- [ ] Quando voce escolhe scale up vs scale out? Cite um caso real onde vertical e a melhor opcao.
- [ ] O que e replication lag e como ele causa bugs visiveis para o usuario? Como voce mitiga?
- [ ] Qual a diferenca entre sharding range-based e hash-based? Quando cada um e apropriado?
- [ ] Por que auto-scaling por CPU nao funciona para workloads I/O-bound? Qual metrica voce usaria?
- [ ] Como voce estima a capacidade de um sistema com 10M usuarios ativos e ratio read/write de 50:1?
- [ ] O que e consistent hashing e por que facilita resharding?
- [ ] Qual a diferenca entre deploy canary e blue/green? Quando voce escolhe cada um?
- [ ] Por que sharding deve ser a ultima opcao, nao a primeira?
- [ ] Explique os eixos X, Y e Z do Scale Cube com exemplos.
- [ ] Como Little's Law ajuda a relacionar QPS, latencia e requests em andamento?
- [ ] Por que feature flags precisam de governanca e prazo de remocao?
- [ ] O que os cases Uber DOMA e Miro/EKS ensinam sobre escalar arquitetura sem perder operabilidade?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 5 - Trade-offs e Manutenibilidade](../fase-05-trade-offs-manutenibilidade/README.md) - Trade-offs, falacias de sistemas distribuidos e estimativas
