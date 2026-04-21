# Fase 2: Consistencia

> Quando voce replica um dado para ganhar disponibilidade, voce nao duplicou o dado -- voce criou
> um problema de consenso. A pergunta nao e "o dado esta la", e "qual versao e a verdade agora".

---

## Por que isso importa para SRE/Platform

Consistencia e o pilar mais traicoeiro de sistemas distribuidos porque **falhas de consistencia sao silenciosas**. O sistema nao cai, nao retorna erro, nao dispara alerta. Ele simplesmente retorna um valor que nao e mais verdade.

Na pratica, isso se manifesta como:

- **Cobranca dupla**: o servico de pagamento processou, o timeout disparou, o retry cobrou de novo
- **Estoque fantasma**: duas replicas aceitaram a venda do ultimo item -- agora voce tem -1 em estoque
- **Leitura suja**: um servico le dados parcialmente atualizados de uma transacao que ainda nao commitou
- **Lost update**: dois processos leem o mesmo registro, ambos escrevem, o primeiro e sobrescrito sem aviso

A maioria dos incidentes de consistencia nao aparece no dashboard de erros. Aparece no financeiro, no suporte ao cliente, no audit trail. Para SRE, entender os mecanismos de consistencia e o que separa "o sistema esta funcionando" de "o sistema esta correto".

---

## Isolation Levels: O Contrato do Banco de Dados

Quando duas transacoes executam em paralelo, o isolation level define **o que uma transacao pode ver das mudancas da outra**. Isso nao e teoria -- e a configuracao que determina se seu sistema vai ter bugs de concorrencia em producao.

### Os quatro niveis

| Nivel | O que permite | O que previne | Custo |
|---|---|---|---|
| **Read Uncommitted** | Le dados nao commitados (dirty reads) | Nada | Minimo -- quase nunca usado em producao |
| **Read Committed** | Le apenas dados commitados | Dirty reads | Baixo -- default do PostgreSQL |
| **Repeatable Read** | Mesma query retorna mesmos resultados dentro da transacao | Dirty reads, non-repeatable reads | Medio -- default do MySQL/InnoDB |
| **Serializable** | Transacoes executam como se fossem sequenciais | Tudo: dirty reads, non-repeatable reads, phantom reads | Alto -- locks pesados ou abort rate alto |

### Anomalias por nivel

| Anomalia | Read Uncommitted | Read Committed | Repeatable Read | Serializable |
|---|---|---|---|---|
| **Dirty read** (le dado nao commitado) | Possivel | Impedido | Impedido | Impedido |
| **Non-repeatable read** (releitura da valores diferentes) | Possivel | Possivel | Impedido | Impedido |
| **Phantom read** (nova row aparece no range) | Possivel | Possivel | Possivel* | Impedido |
| **Lost update** (escrita sobrescrita sem deteccao) | Possivel | Possivel | Depende do banco | Impedido |

*MySQL InnoDB previne phantoms em Repeatable Read via gap locks. PostgreSQL nao.

### Decisao para SRE

O isolation level e uma **configuracao de infraestrutura** que afeta corretude. Se voce opera um PostgreSQL em Read Committed (default), toda query que faz SELECT seguido de UPDATE sem FOR UPDATE esta vulneravel a lost updates. Se voce opera MySQL em Repeatable Read, phantoms podem nao ser problema, mas deadlocks por gap locks sao.

**Regra pratica**: conheca o isolation level default do banco que voce opera. A maioria dos bugs de concorrencia em producao vem de desenvolvedores que assumem Serializable mas rodam em Read Committed.

---

## MVCC: Como Bancos Modernos Implementam Isolamento

Multi-Version Concurrency Control e o mecanismo que permite **leitores nao bloquearem escritores e escritores nao bloquearem leitores**. Em vez de travar o registro, o banco mantem multiplas versoes.

### Como funciona

```
Transacao T1 (escrita):        Transacao T2 (leitura):

1. Le registro: {saldo: 5000, versao: 7}
2. Cria nova versao:           1. Le registro: ve versao 7 (snapshot)
   {saldo: 4000, versao: 8}   2. MVCC serve versao 7 para T2
3. Commit: versao 8 visivel    3. T2 continua lendo versao 7
                                  (consistente dentro da transacao)
```

### MVCC no PostgreSQL vs MySQL

| Aspecto | PostgreSQL | MySQL (InnoDB) |
|---|---|---|
| **Armazenamento de versoes** | Na propria tabela (tuple versioning) | Undo log separado |
| **Cleanup** | VACUUM remove versoes mortas | Purge thread limpa undo log |
| **Impacto operacional** | VACUUM atrasado = tabela incha (bloat) | Undo log grande = recovery lento |
| **Snapshot** | Transaction ID based | Read view com trx_id |

### Para SRE

MVCC e o motivo pelo qual:

- **PostgreSQL precisa de VACUUM**: versoes mortas acumulam. Se o autovacuum nao da conta, a tabela cresce indefinidamente e queries ficam lentas. Monitore `n_dead_tup` e `last_autovacuum`.
- **Long-running transactions sao perigosas**: uma transacao aberta ha horas impede cleanup de versoes antigas. Em PostgreSQL, bloqueia VACUUM. Em MySQL, undo log cresce.
- **Bloat e um problema operacional real**: tabela de 10GB com 90% de dead tuples. Queries fazem sequential scan em 10GB quando o dado util e 1GB. A solucao e `pg_repack` ou `VACUUM FULL` (que trava a tabela).

---

## CAP Theorem Aplicado

Na Fase 0 voce aprendeu o CAP theorem. Agora vamos aplicar na pratica: **como sistemas reais fazem a escolha entre CP e AP, e o que isso significa para operacao**.

### Por que a escolha e sempre entre CP e AP

Network partitions acontecem. Cabo cortado, switch com defeito, AZ isolada. Quando a partition acontece, o sistema tem duas opcoes:

1. **CP**: rejeitar escritas/leituras ate a partition resolver. Dados corretos, mas sistema indisponivel.
2. **AP**: continuar servindo, mas replicas podem divergir. Sistema disponivel, mas dados podem estar errados.

### Sistemas reais e suas escolhas

| Sistema | Escolha | Comportamento durante partition | Implicacao operacional |
|---|---|---|---|
| **etcd/ZooKeeper** | CP | Rejeita escritas se nao tem quorum | Cluster de 3 nos tolera 1 falha. Se 2 caem, servico para. |
| **PostgreSQL sync replication** | CP | Escrita bloqueia ate replica confirmar | Replica offline = escritas param. Timeout de replication e critico. |
| **DynamoDB (default)** | AP | Aceita escritas em qualquer no disponivel | Eventual consistency. Leituras podem retornar dados antigos. |
| **Cassandra** | Tunavel | Depende do consistency level (ONE, QUORUM, ALL) | CL=QUORUM e CP para aquela operacao. CL=ONE e AP. |
| **Kafka** | CP para dados committed | Se ISR < min.insync.replicas, producer recebe erro | `min.insync.replicas=2` com `acks=all` garante que dados committed sobrevivem a falha de 1 broker. |

### Consistencia tunavel

A maioria dos sistemas modernos nao e puramente CP ou AP. Eles permitem **tunning por operacao**:

- **DynamoDB**: `ConsistentRead=true` faz leitura forte (CP) por 2x o custo. Default e eventual (AP).
- **Cassandra**: `CONSISTENCY QUORUM` exige maioria. `CONSISTENCY ONE` aceita qualquer replica.
- **Kafka**: `acks=all` + `min.insync.replicas=2` e CP. `acks=1` e AP para dados nao replicados.

**Para SRE**: a escolha CP vs AP nao e global -- e **por operacao**. Checkout precisa de consistencia forte. Feed de timeline aceita eventual. O sistema mais maduro usa CP cirurgicamente nos pontos criticos e AP em todo o resto.

---

## Consistencia Forte vs Eventual: Mecanismos e Failure Modes

![Comparacao visual entre consistencia forte e consistencia eventual](../assets/diagrams/consistency-spectrum.svg)

### Consistencia Forte

O sistema garante que, apos uma escrita bem-sucedida, qualquer leitura subsequente retorna o valor atualizado. Mecanismos:

- **Synchronous replication**: escrita so retorna apos todas as replicas (ou quorum) confirmarem
- **Consensus protocols**: Raft, Paxos, Zab -- nos concordam sobre a ordem das operacoes
- **Distributed locks**: apenas um writer por vez em um recurso

**Failure modes**:

| Falha | O que acontece | Impacto |
|---|---|---|
| Replica lenta | Escrita bloqueia esperando a replica mais lenta | Latencia de escrita sobe para p99 da replica mais lenta |
| Replica offline | Quorum pode ficar indisponivel | Se replicas_online < quorum, escritas param |
| Network partition | Lado minoritario fica read-only ou indisponivel | Servicos que dependem do lado minoritario falham |
| Split brain | Dois nos acham que sao leader | Dados divergem. Resolucao exige intervencao ou fencing. |

### Consistencia Eventual

O sistema garante que, se nenhuma nova escrita ocorrer, todas as replicas eventualmente convergem para o mesmo valor. O "eventualmente" pode ser milissegundos ou minutos.

**Mecanismos de convergencia**:

- **Anti-entropy (Merkle trees)**: replicas comparam hashes de dados e sincronizam diferencas
- **Read repair**: durante leitura, se replicas divergem, o valor mais recente e propagado
- **Hinted handoff**: se uma replica esta offline, outra guarda as escritas e entrega quando ela voltar
- **Last Writer Wins (LWW)**: conflito resolvido por timestamp. Simples, mas perde escritas.

### Mecanismos de Convergencia em Detalhe

Cada mecanismo acima e uma solucao para um problema especifico de sincronizacao. Entender por que cada um existe evita escolha errada de estrategia.

#### Merkle Tree (Anti-Entropy)

**Por que existe**: em sistemas com milhoes de chaves espalhadas por multiplas replicas, comparar cada par de chaves para detectar divergencias seria O(n) -- impossivel em larga escala. Precisamos de uma forma de detectar divergencias em O(log n).

**Como funciona**: uma Merkle tree e uma arvore de hashes onde cada folha contem o hash de um bloco de dados, e cada no interno e o hash dos seus filhos. Para comparar dois nodes:
```
Node A (Merkle Tree):         Node B (Merkle Tree):
        [H(H1+H2)]                    [H(H1+H2')]
       /           \                 /            \
    [H1]          [H2]           [H1]            [H2']
    /   \         /   \          /   \            /   \
[k1] [k2]  [k3] [k4]        [k1] [k2]  [k3'] [k4]

1. Compara raiz: diferente (H2 != H2')
2. Vai para subarvore direita: compara H2 vs H2' (diferente)
3. Compara filhos: H3 vs H3' (diferente), H4 vs H4 (igual)
4. Sincroniza apenas k3 -- o resto esta em sync
```

Sem Merkle tree, A precisaria transferir todas as chaves para B comparar. Com Merkle tree, A encontra a divergencia em O(log n) passos e transfere apenas os dados diferentes.

**Onde/quando usar**: Cassandra usa Merkle trees para anti-entropy repair (`nodetool repair`). DynamoDB usa internamente. Git tambem e baseado em Merkle trees -- o que permite `git diff` ser eficiente.

**Para SRE**: `nodetool repair` no Cassandra e o processo que dispara anti-entropy. Se nao rodar periodicamente, replicas divergem silenciosamente. Em clusters grandes, `repair` consome I/O significativo -- agende fora do horario de pico.

---

#### Read Repair

**Por que existe**: repair em background (anti-entropy) e periodico. Mas em sistemas eventualmente consistentes, leituras podem retornar dados stale entre dois ciclos de repair. Read repair resolve divergencias de forma "lazy" -- no momento em que o dado e lido.

**Como funciona**:
```
Cliente faz leitura (quorum read):
  Replica A: {saldo: 5000, versao: 8}
  Replica B: {saldo: 4000, versao: 9}  <-- versao mais recente
  Replica C: {saldo: 5000, versao: 8}

Coordinator compara versoes:
  B tem versao mais recente (9)
  A e C estao stale (versao 8)

Read repair (assincrono):
  Coordinator envia versao 9 para A e C
  Cliente recebe {saldo: 4000} (correto)
  A e C sao atualizados em background
```

O repair pode ser **sincrono** (cliente espera) ou **assincrono** (cliente recebe e repair acontece em background). Assincrono e o default na maioria dos sistemas -- menos latencia para o cliente.

**Onde/quando usar**: Cassandra, DynamoDB, Riak. Em Cassandra, configuravel via `read_repair_chance` (0 a 1, probabilidade de disparar read repair em cada leitura).

**Para SRE**: read repair tem custo. Se `read_repair_chance = 1.0`, cada leitura faz write nas replicas stale -- multiplica o I/O de escrita. Em sistemas com escrita intensa, reduza `read_repair_chance` e confie mais no `nodetool repair` periodico.

---

#### Hinted Handoff

**Por que existe**: quando uma replica esta offline, escritas para ela seriam perdidas. Hinted handoff preserva essas escritas temporariamente em outro node para entrega posterior -- sem bloquear o cliente.

**Como funciona**:
```
Escrita para chave K (quorum: 2 de 3 replicas):
  Replica A: DISPONIVEL -> grava K
  Replica B: DISPONIVEL -> grava K  (quorum atingido, cliente recebe sucesso)
  Replica C: OFFLINE

  Node B guarda um "hint": {
    destino: Replica C,
    dado: K,
    timestamp: agora
  }

  Quando Replica C volta online:
    Node B detecta (via gossip ou health check)
    Node B entrega o hint para Replica C
    Replica C processa e fica em sync
```

**Onde/quando usar**: Cassandra, Riak, DynamoDB. Em Cassandra, hints ficam em disco por `max_hint_window_in_ms` (default: 3 horas). Se Replica C ficar offline por mais tempo, o hint e descartado e `nodetool repair` deve sincronizar.

**Para SRE**: hints em disco crescem quando replicas ficam offline. Monitore `HintsInProgress` e `HintedHandoffPendingTasks`. Um backlog alto indica que replicas estao ficando offline frequentemente ou o throughput de hints esta abaixo do rate de escrita.

---

#### Last Writer Wins (LWW)

**Por que existe**: quando duas escritas concorrentes chegam a uma replica leaderless sem coordenacao, alguma regra de resolucao e necessaria. LWW e a mais simples: vence a escrita com o timestamp mais recente.

**Como funciona**:
```
Escrita concorrente (sem coordenacao):
  Node A (clock: 10:00:01.000): {saldo: 4000}
  Node B (clock: 10:00:01.002): {saldo: 5000}

  Quando A e B sincronizam:
  B tem timestamp maior --> {saldo: 5000} vence
  {saldo: 4000} e descartado silenciosamente
```

**O problema**: LWW depende de relogios sincronizados. Com clock skew de 100ms entre nodes, o "mais recente" pode na verdade ser o que chegou primeiro. Isso causa **perda silenciosa de escrita** -- sem erro, sem aviso, dado simplesmente desaparece.

**Para SRE**: sistemas que usam LWW (Cassandra com TIMESTAMP, DynamoDB streams) precisam de NTP configurado e monitorado. Drift acima de 10ms entre nodes e sinal de problema. `clockdiff` e `chronyc tracking` sao ferramentas para monitorar skew.

**Failure modes**:

| Falha | O que acontece | Impacto |
|---|---|---|
| Replication lag alto | Leituras retornam dados de segundos/minutos atras | Usuario ve saldo antigo, estoque desatualizado |
| Clock skew (LWW) | Timestamps inconsistentes entre nos | Escrita mais recente pode ser descartada se clock esta atrasado |
| Conflito nao resolvido | Duas escritas concorrentes no mesmo registro | Dados corrompidos ou perda silenciosa de escrita |
| Convergencia incompleta | Hinted handoff falha, anti-entropy nao executa | Replicas permanentemente divergentes |

---

## Replication Models

Como dados sao copiados entre nos determina o perfil de consistencia e disponibilidade do sistema.

### Single-leader (Primary-Secondary)

```
Escritas --> [Leader] --> replicacao --> [Follower 1]
                                    --> [Follower 2]
Leituras <-- [Leader] ou [Followers]
```

- **Vantagem**: sem conflitos de escrita, modelo simples
- **Desvantagem**: leader e gargalo de escrita e ponto unico de falha
- **Exemplo**: PostgreSQL streaming replication, MySQL replication, Kafka partition leader

**Para SRE**: failover de leader e o evento mais critico. Se o failover e manual, voce tem downtime. Se e automatico, cuidado com split brain. Monitore replication lag dos followers -- se um follower esta 30 segundos atrasado e voce faz failover para ele, voce perde 30 segundos de dados.

### Multi-leader

```
Escritas --> [Leader A] <-- replicacao --> [Leader B] <-- Escritas
```

- **Vantagem**: escritas em multiplas regioes, menor latencia para usuarios locais
- **Desvantagem**: conflitos de escrita sao inevitaveis, resolucao de conflitos e complexa
- **Exemplo**: DynamoDB global tables, CockroachDB, Cassandra (leaderless mas similar)

**Para SRE**: multi-leader adiciona uma classe inteira de problemas (conflict resolution, causal ordering, convergence). So use quando latencia cross-region e inaceitavel para escritas.

### Leaderless

```
Escritas --> [No A] + [No B] + [No C]  (quorum write: W nos)
Leituras <-- [No A] + [No B] + [No C]  (quorum read: R nos)
             Se W + R > N, leitura encontra escrita mais recente
```

- **Vantagem**: sem leader, sem failover, alta disponibilidade
- **Desvantagem**: quorum tuning e complexo, sloppy quorums podem causar stale reads
- **Exemplo**: DynamoDB (modo default), Cassandra, Riak

**Para SRE**: em leaderless, a formula `W + R > N` determina se leituras sao consistentes. Se `W=1, R=1, N=3`, voce tem alta performance mas pode ler dados antigos. Se `W=2, R=2, N=3`, voce tem consistencia mas perde disponibilidade se 2 nos caem.

---

## Optimistic Locking e MVCC na Pratica

Optimistic locking e o mecanismo para **detectar conflitos de escrita sem travar o recurso**. Em vez de prevenir concorrencia (pessimistic lock), voce permite e detecta se houve conflito no momento do commit.

### Mecanica

```
Thread A:                              Thread B:
1. SELECT saldo, version              1. SELECT saldo, version
   FROM contas WHERE id=1                FROM contas WHERE id=1
   --> saldo=5000, version=7             --> saldo=5000, version=7

2. UPDATE contas                       2. UPDATE contas
   SET saldo=4000, version=8              SET saldo=4500, version=8
   WHERE id=1 AND version=7              WHERE id=1 AND version=7

3. rows_affected = 1 (SUCESSO)        3. rows_affected = 0 (CONFLITO!)
                                       4. Retry: SELECT novamente
                                          --> saldo=4000, version=8
                                       5. UPDATE SET saldo=3500, version=9
                                          WHERE id=1 AND version=8
```

### Quando usar

| Cenario | Optimistic | Pessimistic |
|---|---|---|
| **Conflitos raros** (< 5%) | Ideal -- sem overhead de lock | Overhead desnecessario |
| **Conflitos frequentes** (> 30%) | Retry storm, throughput cai | Melhor -- serializa o acesso |
| **Transacoes curtas** | Ideal | Aceitavel |
| **Transacoes longas** | Risco de starvation (retry infinito) | Risco de deadlock e lock prolongado |

### Para SRE

Optimistic locking falha silenciosamente se a aplicacao nao verifica `rows_affected`. Se o UPDATE retorna 0 rows e a aplicacao ignora, o dado foi perdido. Monitore metricas de retry rate -- se conflitos estao acima de 10%, considere pessimistic locking ou redesign do acesso.

---

## Idempotencia como Mecanismo de Consistencia

Na Fase 1 voce aprendeu idempotencia como tecnica de dedup. Aqui o foco e diferente: idempotencia como **garantia de consistencia em sistemas distribuidos** onde retries sao inevitaveis.

### O problema do double charge

```
Cliente --> API Gateway --> Payment Service --> Payment Provider
                                    |
                              timeout (30s)
                                    |
                              retry automatico
                                    |
                           Payment Provider processou
                           a primeira requisicao!
                           Agora processa a segunda.
                           COBRANCA DUPLA.
```

### Idempotency key como solucao

```
Primeira tentativa:
  POST /charge
  Idempotency-Key: pay-abc-123
  --> Payment Service verifica: pay-abc-123 nao existe
  --> Processa cobranca
  --> Grava: {key: pay-abc-123, status: completed, result: {id: txn-456}}

Retry (timeout):
  POST /charge
  Idempotency-Key: pay-abc-123
  --> Payment Service verifica: pay-abc-123 JA EXISTE
  --> Retorna resultado armazenado: {id: txn-456}
  --> ZERO processamento adicional
```

### Reconciliacao

Mesmo com idempotencia, sistemas financeiros precisam de **reconciliacao**: processo periodico que compara registros entre sistemas para detectar divergencias.

- **T+0 reconciliation**: comparacao no mesmo dia. Detecta problemas rapido.
- **Bilateral reconciliation**: ambos os lados (seu sistema e o provider) trocam registros e comparam.
- **Alertas de divergencia**: diferenca acima de threshold dispara investigacao.

**Para SRE**: reconciliacao e o safety net final. Idempotencia previne o problema. Reconciliacao detecta quando a prevencao falhou. Sistemas financeiros maduros tem ambos.

---

## Tabela de Trade-offs

| Decisao | Ganho | Perda | Contexto de producao |
|---|---|---|---|
| Consistencia forte em vez de eventual | Dados sempre corretos | Latencia de escrita sobe, disponibilidade cai | Use apenas em pontos criticos: checkout, saldo, reserva |
| Serializable em vez de Read Committed | Zero anomalias de concorrencia | Throughput cai, abort rate sobe | Raramente necessario -- aplicacao pode compensar com optimistic lock |
| Synchronous replication | Zero data loss no failover | Latencia de escrita = latencia da replica mais lenta | Critico para dados financeiros. Aceitavel se replicas estao na mesma AZ. |
| Optimistic locking em vez de pessimistic | Sem bloqueio, maior throughput | Retry em caso de conflito | Ideal quando conflitos sao raros (< 5% das escritas) |
| Multi-leader replication | Escritas locais em cada regiao | Conflitos inevitaveis, resolucao complexa | Justificavel apenas quando latencia cross-region e inaceitavel |
| Idempotency key em todo endpoint de escrita | Retry seguro, sem duplicacao | Estado adicional, storage de keys | Obrigatorio em qualquer endpoint que modifica estado critico |
| Eventual consistency com reconciliacao | Alta disponibilidade + safety net | Complexidade operacional do reconciliador | Padrao para sistemas financeiros maduros |

---

## Anti-patterns e Armadilhas

### 1. Assumir que o banco garante tudo

O isolation level default do PostgreSQL e Read Committed. Se voce faz `SELECT saldo` seguido de `UPDATE saldo = saldo - valor` em duas statements separadas, outra transacao pode modificar o saldo entre o SELECT e o UPDATE. Isso e um lost update, e o banco **nao** previne no nivel default.

### 2. Replication lag invisivel

Aplicacao escreve no leader e imediatamente le do follower. O follower ainda nao recebeu a replicacao. O usuario cria um pedido e ao redirecionar para a pagina de detalhes, ve "pedido nao encontrado". Solucao: read-after-write consistency via sticky sessions ou leitura do leader apos escrita.

### 3. Optimistic lock sem verificacao

```
result = db.execute("UPDATE ... WHERE version = ?", version)
// Se result.rows_affected == 0, o update nao aconteceu!
// Aplicacao que ignora isso perde dados silenciosamente.
```

### 4. Idempotency key com TTL curto demais

Se a key expira em 5 minutos mas o retry pode vir em 10 minutos (apos manual retry ou reprocessamento de fila), a segunda tentativa vai processar como se fosse nova. TTL deve cobrir o maior intervalo de retry possivel.

### 5. Clock skew em Last Writer Wins

Se o No A tem clock 2 segundos adiantado e o No B esta correto, escritas do No A sempre "vencem" mesmo quando chegaram antes. NTP drift entre servidores e causa real de perda de dados em sistemas LWW.

### 6. VACUUM atrasado no PostgreSQL

Transacao aberta ha horas impede VACUUM de limpar dead tuples. Tabela incha, queries ficam lentas, disco enche. Monitore `pg_stat_activity` para long-running transactions e `pg_stat_user_tables` para `n_dead_tup`.

---

## Labs

| Lab | Arquivo | O que exercita |
|---|---|---|
| Strong consistency | `labs-golang/lab_02_strong_consistency/main.go` | KV store com escrita sincrona em todas as replicas -- sinta a latencia |
| Eventual consistency | `labs-golang/lab_02_eventual_consistency/main.go` | KV store com replicacao assincrona -- observe leituras inconsistentes |
| Comparacao | `labs-golang/lab_02_comparacao/main.go` | Load test contra ambas versoes, metricas lado a lado |

### Como rodar

```bash
# Terminal 1: strong consistency
cd labs-golang/lab_02_strong_consistency && go run main.go

# Terminal 2: eventual consistency
cd labs-golang/lab_02_eventual_consistency && go run main.go

# Terminal 3: comparacao
cd labs-golang/lab_02_comparacao && go run main.go
```

### O que observar

- **Strong**: latencia de escrita alta (espera todas as replicas), mas leituras sempre corretas
- **Eventual**: latencia de escrita baixa, mas leituras podem retornar valores antigos
- Compare as metricas: throughput, p99 de escrita, taxa de leituras inconsistentes
- Responda: em qual cenario cada modelo e aceitavel? Qual o custo real da consistencia forte?

---

## Aprofundamento nos Livros

### Onde encontrar os PDFs

| Sigla | Livro | Caminho |
|---|---|---|
| BBG | ByteByteGo - The Big Archive | `~/Documentos/livros/livros/system-design-e-arquitetura/avancado/bytebytego-the-big-archive.pdf` |
| KDG | Kafka - The Definitive Guide | `~/Documentos/livros/livros/system-design-e-arquitetura/avancado/kafka-the-definitive-guide.pdf` |
| SDA | System Design on AWS | `~/Documentos/livros/livros/system-design-e-arquitetura/intermediario/system-design-on-aws.pdf` |

### Leituras para esta fase

| Topico | Livro | Paginas | O que voce vai aprender |
|---|---|---|---|
| Database isolation levels com MVCC | BBG | p.4-5 | Serializable, Repeatable Read, Read Committed, Read Uncommitted com diagramas de lock |
| Tradeoff latencia vs consistencia | BBG | p.67 | Quando aceitar consistencia eventual e quando exigir forte |
| Optimistic locking | BBG | p.65 | Mecanica de version-based locking com diagramas |
| Avoid double charge | BBG | p.136 | Idempotencia em sistemas de pagamento |
| Reconciliation | BBG | p.122, 131 | Como sistemas financeiros garantem consistencia eventual correta |
| Kafka Internals: replication | KDG | cap 5, p.95-113 | Como replication funciona por dentro: controller, leader, follower, physical storage |
| Reliable Data Delivery no Kafka | KDG | cap 6, p.115-133 | Replication factor, ISR, unclean leader election, acks config, producer retries |
| Consistency spectrum model | SDA | cap 1, p.4-8 | Strong, monotonic read/write, causal e eventual consistency com diagramas |
| CAP e PACELC theorem | SDA | cap 1, p.24-26 | CAP com Venn diagram, PACELC como extensao pratica do CAP |
| Replication patterns | SDA | cap 1, p.12-14 | Multileader vs single-leader replication, trade-offs de cada modelo |
| Consistency em bancos relacionais (ACID) | SDA | cap 2 (livro completo) | Write-ahead logging, locking, data versioning em RDBMS |
| Consistency em bancos NoSQL (BASE) | SDA | cap 3 (livro completo) | Tunable consistency, Cassandra, leaderless replication |

---

## Checklist de Competencia

Antes de avancar para a Fase 2.5, voce deve saber responder:

- [ ] Qual o isolation level default do banco que voce opera? Quais anomalias ele permite?
- [ ] Explique MVCC: por que leitores nao bloqueiam escritores no PostgreSQL? Qual o custo operacional (VACUUM)?
- [ ] Em um sistema com 3 replicas e quorum write (W=2), o que acontece se 2 replicas ficam offline?
- [ ] Qual a diferenca entre optimistic e pessimistic locking? Quando o retry rate de optimistic lock indica que voce deve mudar de estrategia?
- [ ] Como idempotency key previne double charge? O que acontece se o TTL da key e menor que o intervalo de retry?
- [ ] No Kafka, qual a relacao entre `acks=all`, `min.insync.replicas` e tolerancia a falha de brokers?
- [ ] Dado um sistema com replication lag de 5 segundos, como voce garante read-after-write consistency para o usuario que acabou de escrever?
- [ ] O que e reconciliacao e por que sistemas financeiros precisam dela mesmo tendo idempotencia?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 2.5 - Modelagem de Dados](../fase-02-5-modelagem-de-dados/README.md) - Data modeling, access patterns, partitioning e a escolha do banco certo
