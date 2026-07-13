# Fase 6: Performance e Cache

> A diferenca entre L1 cache e main memory e de 100x. A diferenca entre main memory e disco e de 100.000x.
> Cache e a decisao de onde pagar o custo de latencia -- e toda decisao errada aparece no p99.

---

## Menu da fase

| Bloco | Topicos |
|---|---|
| **Contexto** | [O que voce vai aprender](#o-que-voce-vai-aprender) · [Por que isso importa para SRE/Platform](#por-que-isso-importa-para-sreplatform) · [Como ler esta fase](#como-ler-esta-fase) |
| **Performance fisica** | [Hierarquia de Memoria](#hierarquia-de-memoria-do-hardware-ao-software) · [SSD vs HDD](#ssd-vs-hdd-decisao-de-storage) · [Por que Redis e Rapido](#por-que-redis-e-rapido) |
| **Cache em producao** | [Estrategias de Cache](#estrategias-de-cache) · [Invalidacao de Cache](#invalidacao-de-cache) · [Ataques ao Cache](#ataques-ao-cache-cache-attacks) · [Politicas de Evicao](#politicas-de-evicao) |
| **Operacao** | [Redis vs Memcached](#redis-vs-memcached) · [Metricas de Cache](#metricas-de-cache-para-monitoramento) · [Anti-patterns](#anti-patterns-e-armadilhas) · [Trade-offs](#tabela-de-trade-offs-em-producao) |
| **Pratica e dominio** | [Labs](#labs) · [Desafio da fase](#desafio-da-fase) · [Aprofundamento](#aprofundamento-nos-livros) · [Cases reais](#cases-reais-de-uso) · [Checklist](#checklist-de-competencia) |

## Cases reais por topico importante

Use estes cases como fechamento de cada bloco conceitual.

| Topico | Case real | O que observar |
|---|---|---|
| Hierarquia de memoria | [AOSA - The Architecture of Redis](https://aosabook.org/en/redis.html) | Performance vem de estrutura de dados, memoria e caminho critico curto |
| Estrategias de cache | [AWS Caching Overview](https://aws.amazon.com/caching/) | Cache reduz latencia e carga, mas muda semantica de frescor |
| Invalidacao de cache | [Cloudflare - Instant Purge](https://blog.cloudflare.com/instant-purge/) | Invalidar globalmente e problema de distribuicao, indice e propagacao |
| Cache attacks | [Redis - Cache stampede](https://redis.io/glossary/cache-stampede/) | Avalanche e breakdown aparecem quando muitos clientes recalculam ao mesmo tempo |
| Redis vs Memcached | [Memcached docs](https://docs.memcached.org/) | Escolha depende de estrutura de dados, persistencia, operacao e semantica |

---

## O que voce vai aprender

- latencia vs throughput
- hierarquia de memoria
- cache strategies
- invalidacao de cache
- eviction policies
- Redis vs Memcached
- cache patterns
- cache failure patterns

## Por que isso importa para SRE/Platform

Cache e o componente que mais impacta latencia percebida e carga no backend. Quando funciona, voce reduz load no banco em 10-100x e entrega p99 abaixo de 10ms. Quando falha, voce tem:

- **Cache avalanche**: milhares de keys expiram ao mesmo tempo, backend recebe flood de requests e cai
- **Cache penetration**: requests para keys que nunca existem bypassam o cache e martelam o banco
- **Cache breakdown**: uma unica hot key expira e centenas de requests concorrentes vao ao banco simultaneamente
- **Stale data em producao**: usuario ve preco antigo, saldo errado, config desatualizada
- **Memory pressure**: cache mal dimensionado causa eviction excessiva, hit ratio despenca, latencia explode

Entender a hierarquia de memoria do hardware, as estrategias de cache, os modos de falha e as diferencas entre Redis e Memcached e o que separa o SRE que configura um ElastiCache do SRE que sabe por que aquela configuracao funciona.

---

## Como ler esta fase

Leia esta fase de baixo para cima na pilha: primeiro `hierarquia de memoria`, depois `estrategias e invalidacao`, e por fim `falhas, metricas e trade-offs`. Isso ajuda a entender que cache nao e so Redis; e uma decisao de onde pagar latencia em cada camada do sistema.

---

## Hierarquia de Memoria: Do Hardware ao Software

Antes de pensar em Redis ou Memcached, entenda que cache e um conceito que existe em todas as camadas -- do transistor ao CDN. A hierarquia de memoria e a base fisica de toda decisao de caching.

```mermaid
flowchart TD
    L1[L1 Cache\n~1 ns\nmenor e mais caro] --> L2[L2 Cache\n~4 ns]
    L2 --> L3[L3 Cache\n~10-40 ns]
    L3 --> RAM[DRAM\n~100 ns]
    RAM --> SSD[SSD NVMe\n~16 us]
    SSD --> HDD[HDD\n~10 ms\nmaior e mais barato]
```

### A Piramide de Latencia

| Camada | Latencia | Tamanho tipico | Custo/GB | Volatilidade |
|---|---|---|---|---|
| L1 Cache (CPU) | ~1 ns | 32-64 KB por core | $$$$$ | Volatil |
| L2 Cache (CPU) | ~4 ns | 256 KB - 1 MB por core | $$$$ | Volatil |
| L3 Cache (CPU) | ~10-40 ns | 8-64 MB compartilhado | $$$ | Volatil |
| DRAM (Main Memory) | ~100 ns | 16-512 GB | $$ | Volatil |
| SSD (NVMe) | ~16 us | 1-30 TB | $ | Persistente |
| HDD | ~10 ms | 1-20 TB | baixo | Persistente |

A diferenca entre L1 e HDD e de ~10.000.000x. Cada nivel da piramide troca capacidade por velocidade. Essa e a lei fundamental: **quanto mais perto do processador, mais rapido e mais caro**.

**Para SRE**: quando voce dimensiona cache, esta decidindo em qual nivel da piramide colocar seus dados quentes. Redis (DRAM, ~100ns local + network overhead) vs disco (SSD ~16us, HDD ~10ms). Saber essas ordens de grandeza evita decisoes como "vamos cachear em disco para ter mais espaco" quando o problema e latencia.

### SRAM vs DRAM

CPU caches (L1/L2/L3) usam **SRAM** (Static RAM): 6 transistores por bit, sem refresh, extremamente rapida. Main memory usa **DRAM** (Dynamic RAM): 1 transistor + 1 capacitor por bit, precisa de refresh periodico, mais lenta mas muito mais densa.

Essa diferenca arquitetural explica por que L1 tem 64KB e DRAM tem 512GB. Nao e decisao de design -- e limitacao fisica.

**Para SRE**: o paper "What Every Programmer Should Know About Memory" (Drepper, 2007) detalha a arquitetura Northbridge/Southbridge, como DRAM refresh impacta latencia, e por que memoria e o gargalo de sistemas modernos. Leitura obrigatoria para quem dimensiona infraestrutura.

### Cache Lines e Localidade

CPUs nao leem bytes individuais da memoria. Leem **cache lines** de 64 bytes. Quando voce acessa o byte 0 de uma struct, os bytes 1-63 ja estao no cache.

Dois principios regem a eficiencia:

- **Localidade temporal**: dado acessado agora sera acessado novamente em breve
- **Localidade espacial**: dados proximos na memoria serao acessados em sequencia

**Para SRE**: esses mesmos principios se aplicam a cache de aplicacao. Hot keys (localidade temporal) e range queries (localidade espacial) sao os patterns que mais se beneficiam de cache. Se seu workload e random access uniforme sem hot keys, cache ajuda pouco -- hit ratio sera baixo independente do tamanho.

---

## SSD vs HDD: Decisao de Storage

Na Fase 2 voce escolheu storage pelo modelo de acesso: block, file ou object. Aqui o foco e fisico-operacional: latencia, IOPS, throughput e como isso aparece no p99.

| Caracteristica | HDD | SSD (NVMe) |
|---|---|---|
| Random read | ~10 ms (seek mecanico) | ~16 us (sem partes moveis) |
| Sequential read | ~100-200 MB/s | ~3-7 GB/s |
| Random write | ~10 ms | ~16 us |
| IOPS (random 4K) | ~100-200 | ~500.000-1.000.000 |
| Durabilidade | Partes moveis, sensivel a vibracao | Limitado por write cycles (TBW) |
| Custo/TB | ~$20 | ~$80-150 |

**Para SRE**: HDD ainda faz sentido para storage sequencial de alto volume (logs, backups, cold data). Para qualquer workload com random I/O (banco de dados, cache overflow, swap), SSD e obrigatorio. A diferenca de 625x em IOPS random nao e otimizavel -- e fisica.

### Quando SSD muda o jogo

- **Database storage**: query random access em HDD e death by a thousand seeks
- **WAL/journal**: write-ahead log precisa de fsync rapido
- **Swap**: se o sistema precisar swappar, SSD reduz o impacto de OOM-adjacent de minutos para milliseconds
- **Temp storage**: sort/merge operations em disco beneficiam enormemente de SSD

---

## Estrategias de Cache

### Cache-Aside (Lazy Loading)

A aplicacao gerencia o cache diretamente. No read, verifica o cache primeiro. No miss, busca no banco e popula o cache.

- **Fluxo read**: app -> cache -> hit? retorna. miss? -> banco -> popula cache -> retorna
- **Fluxo write**: app -> banco. Cache nao e atualizado (depende de TTL ou invalidacao explicita)
- **Vantagem**: so cacheia dados realmente acessados, falha do cache nao derruba o sistema (fallback para banco)
- **Risco**: dados stale entre escrita no banco e expiracao do TTL. Primeiro acesso sempre lento (cold start)

**Para SRE**: cache-aside e o default seguro. Se Redis cair, a aplicacao continua funcionando (mais lento, mas funciona). Monitore hit ratio -- abaixo de 80% indica que o working set nao cabe no cache ou o TTL esta muito curto.

### Read-Through

O cache e responsavel por buscar no banco quando ha miss. A aplicacao so fala com o cache, nunca diretamente com o banco.

- **Vantagem**: logica de cache centralizada, aplicacao simplificada
- **Risco**: acoplamento forte com o cache provider. Se o cache cair, nao ha fallback

### Write-Through

Escrita vai para o cache E para o banco simultaneamente. So confirma quando ambos confirmam.

- **Vantagem**: cache sempre consistente com o banco
- **Risco**: latencia de escrita dobra (2x write). Cache pode acumular dados que nunca serao lidos (poluicao)

**Para SRE**: write-through combinado com cache-aside e um pattern comum. Write-through garante consistencia, cache-aside garante que reads sejam rapidos. O custo e latencia de escrita.

### Write-Behind (Write-Back)

Escrita vai so para o cache. O cache descarrega para o banco periodicamente em batch.

- **Vantagem**: escrita ultra-rapida, batch reduz carga no banco
- **Risco critico**: se o cache cair antes do flush, dados sao **perdidos**. Isso nao e aceitavel para dados financeiros ou transacionais

**Para SRE**: write-behind e adequado para metricas, contadores, analytics -- dados onde perda pontual e toleravel. Para dados criticos, nunca use write-behind sem replicacao do cache e WAL.

### Tabela de Trade-offs das Estrategias

| Estrategia | Latencia Read | Latencia Write | Consistencia | Tolerancia a falha do cache |
|---|---|---|---|---|
| Cache-Aside | Miss inicial lento | N/A (escreve direto no DB) | Eventual (TTL) | Alta (fallback para DB) |
| Read-Through | Miss inicial lento | N/A | Eventual | Baixa (sem fallback) |
| Write-Through | Rapida (hit) | Lenta (2x write) | Forte | Media |
| Write-Behind | Rapida (hit) | Ultra-rapida | Fraca | Critica (perda de dados) |

### Como escolher sem decorar

```mermaid
flowchart TD
    Data[Dado a cachear] --> Critical{Perder dado e aceitavel?}
    Critical -->|nao| WriteBehindNo[Nao use write-behind]
    Critical -->|sim| WriteBehindMaybe[write-behind pode servir]
    WriteBehindNo --> Fresh{Precisa sempre fresco?}
    Fresh -->|sim| WriteThrough[write-through ou invalidacao ativa]
    Fresh -->|nao| CacheAside[cache-aside + TTL]
```

Use `cache-aside` como default porque e simples e falha de cache vira degradacao, nao indisponibilidade. Use `write-through` quando cache stale causa problema real. Use `write-behind` apenas quando perda eventual e aceitavel ou quando ha durabilidade propria no caminho.

---

## Invalidacao de Cache

> "There are only two hard things in Computer Science: cache invalidation and naming things." -- Phil Karlton

Invalidacao e o processo de garantir que dados no cache reflitam o estado real do banco.

### Estrategias de Invalidacao

| Estrategia | Mecanismo | Consistencia | Complexidade |
|---|---|---|---|
| **TTL (Time-To-Live)** | Dado expira apos N segundos | Eventual (janela de stale = TTL) | Baixa |
| **On Modification** | Ao escrever no banco, deleta/atualiza cache | Alta | Media |
| **Active Push** | Banco notifica cache via evento/CDC (veja abaixo) | Alta | Alta |
| **Versioning** | Key inclui versao; nova versao = nova key | Alta | Media |

**Para SRE**: TTL e o mecanismo mais simples e mais usado. O risco e o window of staleness. Para dados criticos (preco, saldo, permissao), TTL curto (segundos) ou invalidacao ativa. Para dados tolerantes (perfil, avatar, config nao-critica), TTL longo (minutos/horas).

#### CDC (Change Data Capture): invalidacao ativa

**Por que existe**: invalidar o cache no momento exato em que o banco muda requer que a aplicacao notifique o cache em cada escrita. Mas isso acopla codigo de aplicacao ao cache -- e se houver multiplos servicos escrevendo no mesmo banco? E se a escrita for feita diretamente no banco (migracao, backoffice)?

CDC resolve isso capturando mudancas **diretamente do banco de dados**, sem modificar a aplicacao.

**Como funciona**: bancos relacionais modernos mantem um log de todas as mudancas (WAL no PostgreSQL, binlog no MySQL). CDC le esse log e emite eventos para cada mudanca.

```
Fluxo com CDC:
  Aplicacao A -> UPDATE accounts SET balance=4000 WHERE id=1
  Aplicacao B -> UPDATE accounts SET balance=4500 WHERE id=1 (via backoffice)
  
  PostgreSQL WAL:
    [LSN 100]: UPDATE accounts id=1 balance=4000
    [LSN 101]: UPDATE accounts id=1 balance=4500
  
  CDC (Debezium le o WAL):
    Emite evento: {table: accounts, id: 1, old: {balance: 5000}, new: {balance: 4500}}
  
  Consumer do evento:
    Deleta chave "account:1" do Redis
    Proximo read vai ao banco (dado fresco)
```

**Ferramentas**: Debezium (open-source, suporta PostgreSQL, MySQL, MongoDB), AWS DMS, GCP Datastream, Maxwell.

**Onde usar**:
- Cache invalidation (invalidar exatamente o que mudou, sem polling)
- Sincronizacao banco -> Elasticsearch/Solr para busca
- Audit trail imutavel de todas as mudancas
- Replicacao para data warehouse sem impactar o banco de producao

**Para SRE**: CDC adiciona carga no banco (ler o WAL) e requer configuracao especifica (`wal_level = logical` no PostgreSQL). Monitore o lag do CDC -- se o consumer nao acompanha, o cache fica stale. Debezium expoe metricas via JMX/Prometheus.

### Delete vs Update no cache

Ao invalidar, prefira **delete** ao inves de **update**. Delete e idempotente -- se falhar, o proximo read faz miss e busca o dado fresco. Update pode falhar parcialmente e deixar dado corrompido.

### Pergunta certa de invalidacao

Nao pergunte apenas "qual TTL usar?". Pergunte "qual e o dano de servir dado antigo?".

| Dado | Stale aceitavel? | Estrategia comum |
|---|---|---|
| avatar, bio, preferencias | Sim | TTL minutos/horas |
| catalogo de produto | Depende | TTL curto + purge por produto |
| preco, estoque, permissao | Pouco ou nao | invalidacao ativa/delete |
| ranking, feed, recomendacao | Sim | TTL + refresh async |

**Regra pratica**: quanto maior o dano do stale, mais ativa precisa ser a invalidacao. Quanto menor o dano, mais TTL simples se paga.

---

## Ataques ao Cache (Cache Attacks)

### Cache Penetration

Requests para keys que **nunca existem** no banco. O cache sempre da miss, e toda request vai ao banco.

- **Causa**: IDs invalidos, ataques maliciosos, bugs no cliente
- **Impacto**: cache se torna inutil, banco recebe 100% da carga
- **Mitigacao**: cache de resultado negativo (key -> null com TTL curto), Bloom filter na frente do cache para rejeitar keys que certamente nao existem

**Para SRE**: se voce ve hit ratio caindo sem mudanca no workload, investigue se ha um padrao de keys inexistentes. Bloom filter com 1% de false positive rate e ~10 bits por elemento -- para 1M keys, ~1.2MB de memoria.

#### Bloom Filter em Detalhe

**Por que existe**: verificar se uma chave existe no banco antes de buscar evitaria o cache miss. Mas consultar o banco para saber se algo existe e tao caro quanto buscar -- derrota o proposito. Precisamos de uma estrutura que responda "esse elemento certamente NAO existe" em O(1) com uso minimo de memoria.

**Como funciona**: um Bloom filter e um **array de bits** (inicialmente todos 0) combinado com **k funcoes de hash**.

```
Inserindo "user:123":
  hash1("user:123") = 42  -> bit[42] = 1
  hash2("user:123") = 157 -> bit[157] = 1
  hash3("user:123") = 89  -> bit[89] = 1

Consultando "user:999" (nunca inserido):
  hash1("user:999") = 42  -> bit[42] = 1 (coincidencia!)
  hash2("user:999") = 200 -> bit[200] = 0 (!)
  Resultado: "DEFINITIVAMENTE NAO EXISTE"

Consultando "user:123" (inserido):
  hash1 = 42  -> 1
  hash2 = 157 -> 1
  hash3 = 89  -> 1
  Resultado: "PROVAVELMENTE EXISTE" (pode ser false positive)
```

**A propriedade critica**: falsos negativos sao **impossiveis** -- se o Bloom filter diz "nao existe", com certeza absoluta o elemento nao foi inserido. Falsos positivos existem com probabilidade configuravel (0.1% a 5% tipico).

**Trade-off**: mais bits por elemento = menor false positive rate, mas mais memoria. Com ~10 bits/elemento e 7 funcoes de hash, a taxa de false positive e ~1%.

**Onde usar**:
- Cache: Bloom filter na frente rejeita IDs invalidos antes de ir ao banco
- Cassandra: cada SSTable tem um Bloom filter para evitar disk reads desnecessarios em SSTables que nao contem a chave
- HBase, RocksDB: mesmo padrao -- Bloom filter por arquivo de dados
- Chrome: Bloom filter para URLs maliciosas (antes de consultar lista completa)

**Para SRE**: em Cassandra, o Bloom filter por SSTable e a razao pela qual leituras de chaves inexistentes sao baratas -- sem o Bloom filter, cada leitura precisaria verificar todas as SSTables em disco. `nodetool cfstats` mostra bloom filter false positive ratio por tabela.

### Cache Avalanche

Grande numero de keys expiram **ao mesmo tempo**, causando flood simultaneo no banco.

- **Causa**: todas as keys com mesmo TTL, populadas no mesmo momento (warmup, deploy)
- **Impacto**: banco recebe spike de load, pode cair, causando cascading failure
- **Mitigacao**: TTL com jitter randomico (TTL base + random(0, delta)), warming gradual apos deploy

**Para SRE**: se voce faz cache warmup no deploy, escalone as expiracoes. `TTL = base_ttl + random(0, base_ttl * 0.1)` distribui expiracoes ao longo de 10% do TTL, eliminando o spike.

### Cache Breakdown

Uma **unica hot key** expira, e centenas de requests concorrentes vao ao banco simultaneamente para reconstruir o cache.

- **Causa**: key com altissimo QPS expira (homepage, trending item, config global)
- **Impacto**: thundering herd no banco para reconstruir uma unica key
- **Mitigacao**: mutex/lock na reconstrucao (so um request reconstroi, outros esperam), "never expire" para hot keys com refresh em background

**Para SRE**: monitore as top-N keys por QPS. Se uma key concentra >5% do trafego total, ela e candidata a breakdown. Refresh-ahead ou TTL infinito com invalidacao ativa sao as solucoes.

---

## Politicas de Evicao

Quando o cache esta cheio, quem sai?

| Politica | Logica | Complexidade | Quando usar |
|---|---|---|---|
| **LRU** | Remove o menos recentemente usado | O(1) com hashmap + doubly linked list | Uso geral -- default seguro |
| **LFU** | Remove o menos frequentemente usado | O(log n) ou O(1) com bucket | Workloads com hot keys estaveis |
| **FIFO** | Remove o mais antigo | O(1) | Dados com validade temporal |
| **Random** | Remove item aleatorio | O(1) | Quando nenhuma heuristica e claramente melhor |
| **TTL-based** | Remove expirados primeiro | O(1) amortizado | Dados com validade natural |

**Para SRE**: Redis usa approximated LRU por default (amostra N keys, remove a menos recente). Desde Redis 4.0, LFU tambem esta disponivel (`maxmemory-policy allkeys-lfu`). Para workloads com power-law distribution (poucos hot items), LFU performa melhor que LRU.

---

## Redis vs Memcached

| Caracteristica | Redis | Memcached |
|---|---|---|
| Data structures | Strings, Lists, Sets, Sorted Sets, Hashes, Streams, HyperLogLog | Strings apenas |
| Persistencia | RDB snapshots + AOF (append-only file) | Nenhuma |
| Replicacao | Master-replica nativa | Nenhuma nativa |
| Clustering | Redis Cluster (hash slots) | Client-side consistent hashing |
| Threading | Single-threaded event loop (I/O threads desde 6.0) | Multi-threaded |
| Pub/Sub | Nativo | Nao |
| Lua scripting | Nativo | Nao |
| Memoria | Overhead por estrutura de dados (~80 bytes por key) | Slab allocator, overhead menor por key |

### Quando usar Redis

- Precisa de estruturas alem de string (sorted sets para leaderboard, lists para filas, sets para dedup)
- Precisa de persistencia (mesmo que best-effort)
- Precisa de replicacao e failover automatico
- Precisa de Pub/Sub ou Streams
- E o default para a maioria dos casos

### Quando usar Memcached

- Cache puro de key-value string, sem persistencia
- Workload com keys grandes e uniformes (sessoes, fragments HTML)
- Precisa de multi-threading nativo para saturar hardware multi-core
- Simplicidade e tudo que importa

**Para SRE**: na pratica, Redis domina. Memcached ainda tem nicho em workloads especificos onde multi-threading e slab allocation fazem diferenca mensuravel. Se voce nao tem um motivo especifico para Memcached, use Redis.

---

## Por que Redis e Rapido

Quatro fatores explicam a performance do Redis:

1. **In-memory**: todos os dados vivem em DRAM (~100ns de acesso). Zero disk I/O no caminho critico de read/write.

2. **Single-threaded event loop**: um unico thread processa todos os comandos sequencialmente. Sem locks, sem context switches, sem race conditions. O custo de coordenacao entre threads e zero.

3. **I/O multiplexing (epoll/kqueue)**: um unico thread monitora milhares de conexoes simultaneamente via syscalls nao-bloqueantes. Quando um socket tem dados, processa. Quando nao tem, segue para o proximo. Nao cria um thread por conexao.

4. **Protocolo eficiente (RESP)**: protocolo text-based simples, parsing rapido, sem overhead de serializacao complexa.

#### I/O Multiplexing: por que epoll/kqueue existem

**Por que existe**: o modelo tradicional de servidores era "um thread por conexao" -- cada cliente conectado occupava um thread. Com 10.000 clientes, voce tem 10.000 threads -- consumo de memoria enorme e context switching constante. Precisamos de uma forma de um unico thread monitorar milhares de sockets.

**Como funciona**:
```
Modelo tradicional (1 thread por conexao):
  Thread 1 -> Cliente 1 (bloqueado esperando dados)
  Thread 2 -> Cliente 2 (bloqueado esperando dados)
  ...
  Thread 10000 -> Cliente 10000 (bloqueado esperando dados)
  99% das threads ficam ociosas, consumindo memoria e CPU em context switches

Modelo epoll (Redis, Nginx, Node.js):
  1 thread registra TODOS os sockets no epoll
  epoll_wait() bloqueia ate QUALQUER socket ter dados
  Kernel notifica: "socket 42 tem dados, socket 157 tem dados"
  Thread processa socket 42, depois socket 157, volta a esperar
  Zero threads ociosas, zero context switches desnecessarios
```

**epoll vs kqueue**: `epoll` e a syscall Linux. `kqueue` e a equivalente em macOS/FreeBSD. Ambas fazem a mesma coisa -- notificacao eficiente de eventos em multiplos file descriptors.

**Por que e 10.000x mais eficiente**: sem epoll, para saber se um socket tem dados, o kernel precisa verificar cada socket individualmente (O(n)). Com epoll, o kernel mantem uma lista de sockets "prontos" e notifica em O(1) -- nao importa quantos sockets estao registrados.

**Onde usar**: Redis, Nginx, Node.js, libuv, Netty -- todos usam I/O multiplexing. E a base de qualquer servidor de alta concorrencia em linguagens com event loop.

#### AOF e RDB: como o Redis persiste dados

**Por que existe**: Redis e in-memory -- se o processo reiniciar, todos os dados somem. Para casos onde dados precisam sobreviver a restarts (cache que demora horas para aquecer, filas, sessoes), Redis oferece dois mecanismos de persistencia.

**RDB (Redis Database Backup)**:

**Como funciona**: snapshot pontual de todos os dados em um arquivo binario compacto.
```
Configuracao tipica:
  save 900 1    # snapshot se pelo menos 1 chave mudou em 900s
  save 300 10   # snapshot se 10 chaves mudaram em 300s
  save 60 10000 # snapshot se 10000 chaves mudaram em 60s

Processo:
  Redis faz fork() -> processo filho escreve RDB em background
  Processo pai continua respondendo comandos
  RDB e atomico -- snapshot consistente de um ponto no tempo
```

**Trade-off**: snapshot a cada 5 minutos significa que um crash pode perder 5 minutos de dados (RPO = 5min). Bom para backups, ruim para durabilidade alta.

**AOF (Append-Only File)**:

**Como funciona**: cada comando de escrita e appendado a um arquivo de log. Na recovery, Redis re-executa os comandos do AOF.
```
Arquivo AOF:
  *3\r\n$3\r\nSET\r\n$6\r\nuser:1\r\n$5\r\nAlice\r\n
  *3\r\n$3\r\nSET\r\n$6\r\nuser:2\r\n$3\r\nBob\r\n
  ...

Modos de sync:
  appendfsync always   -> fsync a cada comando (duravel, mas lento)
  appendfsync everysec -> fsync a cada segundo (RPO = 1s, recomendado)
  appendfsync no       -> OS decide quando flushar (mais rapido, menos seguro)
```

**AOF rewrite**: o AOF cresce indefinidamente. Redis periodicamente reescreve o AOF com o estado atual compactado (elimina operacoes redundantes como SET seguido de DEL na mesma chave).

| Caracteristica | RDB | AOF |
|---|---|---|
| RPO tipico | Minutos (intervalo entre snapshots) | 1 segundo (everysec) |
| Tamanho do arquivo | Compacto (binario) | Grande (texto, todos os comandos) |
| Impacto em performance | Fork overhead periodico | Pequeno overhead constante |
| Recovery speed | Rapido (carrega binario) | Lento (re-executa comandos) |
| Uso tipico | Backups, cache que pode ser perdido | Dados criticos, filas |

**Para SRE**: em producao, use AOF + RDB juntos (`aof-use-rdb-preamble yes`). O AOF garante durabilidade, o RDB acelera o startup. Monitore `aof_pending_rewrite` e o tamanho do arquivo AOF -- um AOF que nao e reescrito cresce indefinidamente.

**Para SRE**: single-threaded significa que um comando lento (KEYS *, SORT em set grande, Lua script longo) **bloqueia todos os outros clientes**. Monitore slow log (`SLOWLOG GET`). Em producao, nunca use KEYS -- use SCAN. Configure `rename-command KEYS ""` para prevenir uso acidental.

### Limites do single-threaded

Redis 6.0+ introduziu I/O threads para leitura/escrita de sockets, mas o processamento de comandos continua single-threaded. Para workloads CPU-bound (scripts Lua pesados, operacoes em sorted sets grandes), a CPU de um unico core e o limite. A solucao e sharding via Redis Cluster.

---

## Metricas de Cache para Monitoramento

| Metrica | O que indica | Threshold de alerta |
|---|---|---|
| `hit_ratio` | Eficiencia do cache | < 80% (investigar working set vs tamanho) |
| `evictions/sec` | Cache esta cheio, removendo dados | > 0 constante (aumentar memoria ou revisar TTL) |
| `memory_used` / `maxmemory` | Utilizacao de memoria | > 90% (risco de eviction agressiva) |
| `connected_clients` | Numero de conexoes | Proximo ao `maxclients` (connection leak?) |
| `latency` (p99) | Tempo de resposta | > 1ms (investigar slow commands) |
| `keyspace_misses` / `keyspace_hits` | Breakdown de hits e misses | Ratio degradando (mudanca de workload?) |

**Para SRE**: `INFO stats` no Redis retorna todas essas metricas. Exporte para Prometheus via redis-exporter. Alerte em hit_ratio, evictions e latencia. Se evictions estao altas mas hit_ratio esta ok, o cache esta dimensionado corretamente (evicting cold data). Se evictions estao altas E hit_ratio esta baixo, o cache esta subdimensionado.

---

## Anti-patterns e Armadilhas

| Anti-pattern | Problema | Solucao |
|---|---|---|
| Cachear tudo com mesmo TTL | Cache avalanche quando tudo expira junto | TTL com jitter randomico |
| Cache sem limite de memoria | OOM kill do processo, instabilidade do host | Sempre configurar `maxmemory` + politica de evicao |
| KEYS * em producao | Bloqueia Redis por segundos/minutos em datasets grandes | Usar SCAN com cursor |
| Cache como source of truth | Perda de dados quando cache reinicia | Cache e efemero. Banco e source of truth |
| TTL infinito sem invalidacao | Dados stale para sempre | TTL finito ou invalidacao ativa obrigatoria |
| Serializar objetos complexos no cache | Deserializacao lenta, incompatibilidade entre versoes | Cache dados simples, versionados, com schema estavel |
| Ignorar thundering herd | Hot key expira, centenas de requests reconstroem simultaneamente | Mutex na reconstrucao ou refresh-ahead |
| Cache na frente de cache | Complexidade de invalidacao multiplicada, debugging impossivel | Uma camada de cache por servico, com responsabilidade clara |

---

## Tabela de Trade-offs em Producao

| Decisao | Ganho | Custo |
|---|---|---|
| Adicionar cache layer | Latencia 10-100x menor, carga no banco reduzida | Complexidade de invalidacao, dados potencialmente stale |
| Redis em vez de Memcached | Estruturas ricas, persistencia, replicacao | Mais memoria por key, single-threaded |
| Write-behind em vez de write-through | Escrita ultra-rapida, batch eficiente | Risco de perda de dados se cache cair |
| TTL curto (segundos) | Dados mais frescos | Mais cache misses, mais carga no banco |
| TTL longo (horas) | Hit ratio alto, banco aliviado | Window de stale data maior |
| Cache-aside em vez de read-through | Fallback para banco se cache cair | App precisa gerenciar dois data sources |
| LFU em vez de LRU | Melhor para hot keys estaveis | Nao se adapta rapido a mudancas de workload |

---

## Labs

| Lab | Arquivo | O que exercita |
|---|---|---|
| Cache completo | `labs-golang/lab_06_cache/main.go` | LRU cache do zero, cache-aside, write-through, medicao de hit ratio e latencia |

### O que observar no lab

1. **Sem cache**: latencia de cada request e a latencia do banco (~100-300ms simulados)
2. **Com cache (cold)**: primeiras requests sao lentas (miss), depois aceleram
3. **Com cache (warm)**: hit ratio sobe, latencia media despenca
4. **Apos invalidacao**: hit ratio cai temporariamente, recupera conforme dados sao re-cacheados
5. **Sob pressao de memoria**: evictions comecam, hit ratio estabiliza no ponto de equilibrio

O objetivo e ver como hit ratio, eviction rate e latencia se relacionam. Mude o tamanho do cache e o TTL e observe o impacto.

### Modelo de Diagnostico: Cache e Performance

Situacao real:

```text
Um endpoint de leitura ficou lento.
O time quer colocar Redis, mas ainda nao sabe quais dados sao hot, qual hit ratio esperado,
qual TTL e aceitavel, nem se dado stale causaria problema.
```

Antes de adicionar cache, diagnostique:

1. A lentidao esta em CPU, banco, rede ou serializacao?
2. O endpoint e read-heavy?
3. Existe conjunto pequeno de chaves quentes?
4. Qual hit ratio minimo justifica o cache?
5. O dado pode ficar stale por quanto tempo?
6. Qual politica de evicao faz sentido?
7. Como invalidar cache sem derrubar o banco?

Use esta leitura para classificar:

| Evidencia | Diagnostico provavel |
|---|---|
| p99 acompanha latencia do banco | cache pode ajudar se leitura repetir |
| hit ratio baixo | cache mal dimensionado ou workload sem localidade |
| eviction alta | cache pequeno ou TTL ruim |
| muitos misses simultaneos na mesma chave | cache breakdown |
| muitos TTLs expiram juntos | cache avalanche |
| misses para chaves inexistentes | cache penetration |
| escrita fica mais lenta com cache | custo de write-through |

Roteiro da analise:

```text
1. Compare sem cache e com cache.
2. Registre latencia, throughput, DB reads e hit ratio.
3. Observe evolucao do hit ratio ao aquecer.
4. Explique o impacto de TTL, capacidade e invalidacao.
5. Declare quando cache nao e a primeira solucao.
```

Se nao puder rodar o lab, use as evidencias prontas em
[`exercicios/evidencias/desafio_06_resultados_exemplo.md`](../exercicios/evidencias/desafio_06_resultados_exemplo.md).

### Desafio da fase

Depois de rodar o lab ou analisar as evidencias prontas, faca o
[Desafio 06 - Diagnostico de Cache e Performance](../exercicios/desafio_06_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_06_template.md`](../exercicios/resposta_desafio_06_template.md)
e avalie com a rubrica em [`exercicios/desafio_06_rubrica.md`](../exercicios/desafio_06_rubrica.md).

---

## Aprofundamento nos Livros

Os titulos dos livros e caminhos dos PDFs estao centralizados em [REFERENCIAS.md](../REFERENCIAS.md). As tabelas abaixo ainda usam atalhos curtos para economizar espaco.

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Redis vs Memcached | BBG | p.64 | Comparacao tecnica: data structures, persistence, clustering |
| Cache miss attack | BBG | p.68 | Cache penetration, cache avalanche, cache breakdown -- como se proteger |
| Top cache strategies | BBG | p.71-73 | Cache-aside, write-through, write-behind, read-through com trade-offs |
| Why Redis is fast | BBG | p.76 | Single-threaded event loop, in-memory, I/O multiplexing |
| Upload large files | BBG | p.74-75 | Multipart upload, resumable upload |
| Commodity hardware e memoria | MEM | sec 2, p.3-15 | Northbridge/Southbridge, DRAM vs SRAM, por que memoria e gargalo |
| CPU cache behavior | MEM | sec 3 | Cache lines, associativity, write policies -- como hardware faz cache |
| Como escrever codigo cache-friendly | MEM | sec 6 | Practical advice: access patterns, prefetching, cache pollution |
| Why is SSD fast | BBG | p.47 | Comparacao SSD vs HDD para decisoes de storage |
| Benefits of Caching: Amdahl e Pareto | SDA | cap 4, p.32-33 | Por que caching funciona: locality, Amdahl's law, regra 80/20 |
| Cache Eviction Policies | SDA | cap 4, p.33-35 | Belady's, FIFO, LIFO, LRU, MRU, LFU, LFRU, Allowlist -- trade-offs de cada |
| Cache Invalidation | SDA | cap 4, p.36-37 | Active, on modification, on read, TTL -- quando usar cada estrategia |
| Caching Strategies | SDA | cap 4, p.38-41 | Cache-aside, read-through, refresh-ahead, write-through, write-around, write-back |
| Cache Deployment | SDA | cap 4, p.41-43 | In-process vs interprocess vs remote caching -- tabela comparativa de latencia |
| Caching Mechanisms | SDA | cap 4, p.43-44 | Client-side, CDN, web server, application, database caching -- onde aplicar cada |

---

## Livros usados neste modulo

- What Every Programmer Should Know About Memory
- System Design on AWS
- Web Performance Engineering in the Age of AI
- ByteByteGo - The Big Archive

---

## Cases reais de uso

### Case 1: Amazon e os riscos de dependencia em cache

Fonte oficial:

- [Amazon Builders' Library - Caching challenges and strategies](https://aws.amazon.com/builders-library/caching-challenges-and-strategies/)

**Contexto**

A Amazon descreve caches como poderosos e perigosos. Eles reduzem latencia e custo, mas podem criar comportamento modal: sistema rapido com cache quente e perigoso com cache frio/indisponivel. Se a dependencia foi reduzida assumindo hit ratio alto, uma falha no cache pode derrubar o backend.

**Design**

```mermaid
flowchart LR
    Service[Servico] --> Cache[Cache]
    Cache -->|hit| Response[Resposta rapida]
    Cache -->|miss| Downstream[DB / dependencia]
    Cache --> Metrics[Hit ratio / miss / load]
    Downstream --> LoadShedding[Limite de carga]
```

**Por que esse design faz sentido**

- cache deve ter metricas proprias, nao ser invisivel
- miss rate precisa ser convertido em carga esperada no downstream
- cold start e thundering herd precisam de coalescing ou limites
- erro negativo tambem pode precisar ser cacheado com TTL menor

**Licao para o dia a dia**

Cache nao e apenas otimizacao. Quando o sistema passa a depender dele para sobreviver, ele vira componente critico. Dimensione o banco para miss storms plausiveis ou implemente protecoes claras: coalescing, TTL com jitter, negative cache e load shedding.

### Case 2: Cloudflare Instant Purge e invalidacao global

Fonte oficial:

- [Cloudflare Blog - Instant Purge: invalidating cached content in under 150ms](https://blog.cloudflare.com/en-us/instant-purge/)

**Contexto**

CDNs nao sao avaliadas apenas por servir conteudo rapido; tambem precisam remover conteudo obsoleto rapidamente. Cloudflare redesenhou o sistema de purge para reduzir latencia global de invalidacao e escalar metodos como purge por tag, hostname e prefixo.

**Design**

```mermaid
flowchart LR
    User[Purge request] --> Control[Control plane]
    Control --> Network[Distribuicao global]
    Network --> EdgeA[Edge cache A]
    Network --> EdgeB[Edge cache B]
    Network --> EdgeC[Edge cache C]
    EdgeA --> Fresh[Conteudo atualizado]
```

**Por que esse design faz sentido**

- conteudo errado em cache pode ser bug de produto, preco ou compliance
- invalidacao precisa chegar aos edges, nao so ao painel de controle
- purge por tag/prefixo atende objetos compostos melhor que URL unica
- performance de purge vira requisito de produto em sistemas muito dinamicos

**Licao para o dia a dia**

Escolha TTL e invalidacao pelo risco do dado. Assets versionados podem viver muito tempo. Preco, estoque, noticia e placar precisam de estrategia de purge, surrogate keys ou stale-while-revalidate com limites claros.

## Checklist de Competencia

Antes de avancar para a Fase 7, voce deve saber responder:

- [ ] Qual a diferenca de latencia entre L1 cache, DRAM e SSD? Como isso impacta decisoes de onde colocar cache?
- [ ] Explique cache-aside, write-through e write-behind. Quando cada um e apropriado e qual o risco principal de cada?
- [ ] O que e cache penetration e como Bloom filter mitiga? Qual o custo em memoria?
- [ ] Qual a diferenca entre cache avalanche e cache breakdown? Como TTL com jitter resolve avalanche e mutex resolve breakdown?
- [ ] Por que Redis e single-threaded e ainda assim rapido? Qual o risco operacional do modelo single-threaded?
- [ ] Quando Memcached e preferivel a Redis? Cite o cenario concreto.
- [ ] Como voce dimensiona o tamanho do cache? Que metricas indicam que esta subdimensionado?
- [ ] Por que "delete" e preferivel a "update" na invalidacao de cache?
- [ ] Dado um sistema com 50k QPS de leitura e hit ratio de 95%, quantas requests chegam ao banco? Se o banco aguenta 5k QPS, qual o hit ratio minimo para nao sobrecarrega-lo?
- [ ] O que os cases Amazon cache e Cloudflare purge ensinam sobre performance sem sacrificar corretude?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 7 - Distribuicao Global](../fase-07-distribuicao-global/README.md) - CDN, DNS, HTTP e distribuicao global de conteudo
