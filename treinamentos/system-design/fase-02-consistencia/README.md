# Fase 2: Consistencia e Modelagem de Dados

> Quando voce replica um dado para ganhar disponibilidade, voce nao duplicou o dado -- voce criou
> um problema de consenso. A pergunta nao e "o dado esta la", e "qual versao e a verdade agora".

---

## O que voce vai aprender

- consistencia forte vs eventual
- isolation levels
- MVCC
- CAP aplicado
- modelos de replicacao
- transacoes: ACID, 2PC e saga
- CQRS e event sourcing
- access patterns first
- SQL vs NoSQL
- indices
- partition key design e hot partitions

## Por que isso importa para SRE/Platform

Consistencia e o pilar mais traicoeiro de sistemas distribuidos porque **falhas de consistencia sao silenciosas**. O sistema nao cai, nao retorna erro, nao dispara alerta. Ele simplesmente retorna um valor que nao e mais verdade.

Na pratica, isso se manifesta como:

- **Cobranca dupla**: o servico de pagamento processou, o timeout disparou, o retry cobrou de novo
- **Estoque fantasma**: duas replicas aceitaram a venda do ultimo item -- agora voce tem -1 em estoque
- **Leitura suja**: um servico le dados parcialmente atualizados de uma transacao que ainda nao commitou
- **Lost update**: dois processos leem o mesmo registro, ambos escrevem, o primeiro e sobrescrito sem aviso

A maioria dos incidentes de consistencia nao aparece no dashboard de erros. Aparece no financeiro, no suporte ao cliente, no audit trail. Para SRE, entender os mecanismos de consistencia e o que separa "o sistema esta funcionando" de "o sistema esta correto".

Modelagem de dados entra na mesma fase porque consistencia sem access pattern vira teoria solta. O modelo de dados define onde voce pode exigir consistencia forte, onde aceita consistencia eventual, quais queries escalam e quais partitions viram gargalo.

---

## Como ler esta fase

Esta fase fica mais clara se voce seguir quatro perguntas, nesta ordem:

1. Como o banco evita que operacoes concorrentes se pisem?
2. O que muda quando o dado passa a existir em replicas e servicos diferentes?
3. Como modelar dados para atender consultas reais sem criar gargalos?
4. Como coordenar mudancas maiores sem perder corretude nem operabilidade?

Se for sua primeira leitura, foque primeiro em `isolation levels`, `consistencia forte vs eventual`, `access patterns first` e `transacoes`. Os blocos de storage, tipos de banco e IDs globais funcionam melhor como consolidacao no final.

---

## Parte 1 - Controlando Concorrencia Local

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

Se a primeira parte explicou como manter corretude dentro de um unico banco, a proxima responde o que acontece quando o mesmo dado passa a viver em replicas, quoruns e servicos diferentes.

## Parte 2 - Escolhendo Consistencia Distribuida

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

## Parte 3 - Modelando para Consulta, Escrita e Escala

## Access Patterns First

O erro mais comum em data layer e desenhar tabelas antes de entender as consultas. Design de staff-level comeca ao contrario:

1. **Quais sao as consultas principais?** -- liste as queries que o sistema executa 80% do tempo
2. **Qual e a frequencia de cada consulta?** -- 10 req/s e diferente de 10k req/s
3. **Qual e o SLA de latencia de cada uma?** -- p99 < 50ms exige estrutura diferente de p99 < 500ms
4. **Qual dado exige consistencia forte?** -- checkout sim, catalogo nao
5. **O que pode ser duplicado para ganhar velocidade?** -- denormalizacao intencional, nao acidental

### Exemplo: e-commerce

As consultas reais de um e-commerce tipico:

| Consulta | Frequencia | SLA p99 | Consistencia |
|---|---|---|---|
| Listar produtos por categoria | Altissima | < 100ms | Eventual |
| Buscar produto por nome | Alta | < 200ms | Eventual |
| Ver detalhes do produto | Altissima | < 50ms | Eventual |
| Consultar estoque no checkout | Alta | < 100ms | Forte |
| Criar pedido com debito de estoque | Media | < 500ms | Forte (transacional) |
| Consultar pedidos por usuario | Media | < 200ms | Eventual |
| Consultar pedidos por status (admin) | Baixa | < 1s | Eventual |

Essas consultas determinam a modelagem. Nao o inverso. Se voce desenha o schema antes de ter essa tabela, voce esta otimizando para o diagrama ER, nao para producao.

**Regra pratica**:

| Situacao | Acao |
|---|---|
| Consulta frequente e critica | Otimize o modelo especificamente para ela |
| Consulta rara | Nao complique o modelo para atende-la |
| Leitura precisa ser rapida | Crie estrutura dedicada para leitura (read model, materialized view) |
| Escrita e o gargalo | Simplifique o caminho de gravacao, minimize indices |

---

## SQL vs NoSQL: Decisao por Contexto

Nao existe banco "melhor". Existe banco que combina com o problema. A escolha errada nao aparece no dia 1 -- aparece quando o sistema precisa escalar e o modelo nao permite.

### Criterios de decisao

| Criterio | SQL (PostgreSQL, MySQL) | NoSQL (DynamoDB, Cassandra, MongoDB) |
|---|---|---|
| Relacionamentos complexos | Excelente -- joins nativos | Limitado -- joins sao responsabilidade da aplicacao |
| Transacoes ACID | Nativo e maduro | Varia por produto (DynamoDB tem transacoes limitadas) |
| Flexibilidade de schema | Schema rigido, migrations obrigatorias | Schema flexivel, evolucao mais simples |
| Escala horizontal | Possivel mas complexo (sharding manual, Citus) | Nativo na maioria dos produtos |
| Consultas ad hoc | Excelente -- SQL e expressivo | Limitado ao modelo de acesso pre-definido |
| Acesso previsivel por chave | Bom | Excelente -- otimizado para key-value access |

### Quando SQL costuma ser a escolha certa

- Dominio com transacoes fortes: pedidos, pagamentos, estoque, reservas
- Dados com relacoes de integridade referencial: usuario -> pedido -> item -> produto
- Necessidade de consultas ad hoc e reporting
- Time com experiencia em SQL e operacao de RDBMS

### Quando NoSQL costuma ser a escolha certa

- Escala horizontal e prioridade desde o inicio (milhoes de escritas/segundo)
- Access patterns bem definidos e previsiveis (key-value, wide-column)
- Dados semi-estruturados ou com schema que muda frequentemente
- Sistemas que precisam de latencia consistente em qualquer escala (DynamoDB single-digit ms)

### O ponto que a maioria erra

NoSQL nao e desculpa para modelagem ruim. Se a consulta nao foi pensada antes, o sistema acaba cheio de scans, joins manuais na aplicacao e gambiarras de sincronizacao. NoSQL exige **mais** disciplina de modelagem, nao menos -- porque voce nao tem o SQL para salvar queries mal planejadas.

---

## Partition Key Design

![Diagrama de distribuicao de carga entre particoes](../assets/diagrams/data-partitioning.svg)

Quando os dados crescem alem do que uma maquina suporta, a pergunta muda de "onde esta a linha" para "em qual particao isso vive". A partition key (ou shard key) e a decisao mais importante em qualquer sistema distribuido de dados.

### O que uma boa partition key precisa ter

- **Alta cardinalidade**: muitos valores distintos para distribuir entre partitions
- **Distribuicao uniforme**: sem concentracao desproporcional em poucos valores
- **Alinhamento com access patterns**: as queries mais frequentes devem conseguir acessar dados em uma unica partition
- **Estabilidade**: o valor nao muda apos a escrita (reparticionamento e caro)

### Exemplos de decisao

| Partition Key | Cardinalidade | Risco | Veredicto |
|---|---|---|---|
| `country_code` | Baixa (~200) | Hot partition: Brasil ou EUA concentram 80% do trafego | Ruim |
| `created_date` | Media | Hot partition: todos escrevem na data de hoje | Ruim para escrita |
| `user_id` | Alta | Funciona se nao ha power users extremos | Bom para maioria dos casos |
| `tenant_id + entity_id` | Muito alta | Distribui bem, alinha com multi-tenant | Bom |
| `order_id` (UUID) | Muito alta | Distribui perfeitamente, mas dificulta range queries | Bom para point lookups |

### Composite keys

Em DynamoDB, a combinacao de partition key + sort key permite queries dentro de uma partition:

```
PK: tenant_id#user_123
SK: order#2024-01-15#order_456

Query: PK = "tenant_id#user_123" AND SK begins_with("order#2024-01")
```

Isso retorna todos os pedidos de janeiro para aquele usuario, sem scan. O modelo e desenhado para a query, nao para o diagrama ER.

---

## Hot Partitions

Hot partition e quando uma partition recebe carga desproporcional em relacao as demais. E a causa raiz de throttling, latencia alta e degradacao em sistemas particionados.

### Sinais em producao

- **Throttling intermitente**: DynamoDB retorna `ProvisionedThroughputExceededException` para uma partition enquanto outras estao ociosas
- **Latencia assimetrica**: p99 alto em queries para certos tenants, baixo para outros
- **CPU/IO concentrado**: em Cassandra ou Kafka, um no processa muito mais que os outros
- **Metricas de particionamento desiguais**: partition size ou request count muito diferente entre shards

### Tecnicas de mitigacao

| Tecnica | Como funciona | Quando usar |
|---|---|---|
| Sufixo aleatorio na key | `user_123#shard_7` -- espalha escritas em N sub-partitions | Contador de alta escrita, metricas agregadas |
| Bucket temporal | `user_123#2024-01` -- divide carga por janela | Dados com write-heavy em periodo recente |
| Write sharding com agregacao | Escreve em N shards, agrega na leitura | Contadores distribuidos (likes, views) |
| Cache na frente da partition quente | Redis/Memcached absorve leituras repetidas | Dado quente que e lido muito mais que escrito |
| Pre-agregacao | Calcula resultado periodicamente em vez de em tempo real | Dashboards, rankings, leaderboards |

### O erro classico

Escolher uma partition key que funciona para 1000 registros e colapsa com 100 milhoes. Staff-level design considera o crescimento e os piores tenants, nao a media. O tenant que tem 50% dos dados vai definir o comportamento do seu sistema, nao o tenant medio.

---

## Indices: Aposta em um Padrao de Consulta

Indice e a diferenca entre O(n) scan e O(log n) seek. Mas cada indice e uma aposta: voce paga custo de escrita e storage em troca de leitura mais rapida para um padrao especifico de consulta.

### O que um indice resolve

- Busca rapida por campos de filtro (`WHERE status = 'active'`)
- Ordenacao sem sort em memoria (`ORDER BY created_at DESC`)
- Cobertura de queries frequentes sem acessar a tabela base (covering index)

### O que um indice custa

- **Escrita mais lenta**: cada INSERT/UPDATE precisa atualizar todos os indices
- **Mais storage**: indice ocupa disco e memoria
- **Manutencao**: indices fragmentam, precisam de VACUUM/REINDEX, bloat pode degradar performance

### Tipos relevantes

| Tipo | Para que serve | Exemplo |
|---|---|---|
| Primary index (B-tree) | Acesso por PK | `SELECT * FROM orders WHERE id = ?` |
| Secondary index | Busca por campo alternativo | `SELECT * FROM orders WHERE user_id = ?` |
| Composite index | Query com multiplos filtros | `WHERE tenant_id = ? AND status = ? AND created_at > ?` |
| Partial index | Indexa subconjunto dos dados | `WHERE status = 'pending'` -- ignora os 99% que sao 'completed' |
| GSI (DynamoDB) | Access pattern alternativo em NoSQL | Query por `status + created_at` quando PK e `order_id` |

### Trade-off central

| Mais indices | Menos indices |
|---|---|
| Leitura rapida para mais padroes | Leitura rapida apenas para PK |
| Escrita mais lenta | Escrita mais rapida |
| Mais storage e manutencao | Menos overhead |
| Risco de indice inutilizado que so custa | Risco de query lenta que faz scan |

**Regra de producao**: monitore quais indices sao realmente usados. Indice que nao aparece em nenhum query plan e custo puro. Em PostgreSQL, `pg_stat_user_indexes` mostra uso de cada indice. Em DynamoDB, CloudWatch mostra consumed capacity por GSI.

---

Se voce chegou ate aqui, a progressao ideal foi: primeiro entender concorrencia, depois distribuicao, depois modelagem. A ultima parte fecha o ciclo mostrando como agrupar mudancas, separar leitura de escrita e escolher a persistencia certa para cada contexto.

## Parte 4 - Fechando o Ciclo de Consistencia

## Transacoes: Escopo Minimo, Impacto Maximo

Transacao existe para agrupar operacoes e preservar consistencia. Mas transacao distribuida e cara -- cada participante adicional e mais latencia, mais pontos de falha, mais contencao.

### Quando transacao forte e necessaria

- Debitar saldo e registrar transferencia (atomicidade financeira)
- Reservar estoque e criar pedido (estado consistente)
- Atualizar multiplas tabelas que precisam estar sincronizadas (integridade referencial)

### Quando transacao forte e excessiva

- Incrementar contador de views (eventual consistency suficiente)
- Registrar log de auditoria (append-only, sem conflito)
- Atualizar cache derivado (pode ser recalculado)

### Trade-offs

| Escopo da transacao | Beneficio | Custo |
|---|---|---|
| Transacao local (single DB) | Rapida, simples, ACID garantido | Limitada a um banco |
| Transacao distribuida (2PC) | Consistencia entre multiplos bancos | Latencia alta, bloqueio de recursos, ponto de falha |
| Saga (compensacao) | Escala, sem lock distribuido | Complexidade de implementacao, consistencia eventual |

### 2PC (Two-Phase Commit): transacao distribuida classica

**Por que existe**: quando uma operacao precisa modificar dados em dois bancos diferentes de forma atomica (ambos commitam ou ambos rollback), voce precisa de um protocolo de coordenacao. O problema: banco A nao sabe o que banco B vai fazer, e vice-versa.

**Como funciona**: um coordenador (geralmente o servico que inicia a transacao) orquestra em duas fases:

```
Fase 1 - Prepare (Voting):
  Coordenador -> Banco A: "Prepare para commitar X"
  Coordenador -> Banco B: "Prepare para commitar Y"
  Banco A: reserva recursos, grava em WAL, responde "READY"
  Banco B: reserva recursos, grava em WAL, responde "READY"

Fase 2 - Commit:
  Se ambos disseram READY:
    Coordenador -> Banco A: "Commit"
    Coordenador -> Banco B: "Commit"
  Se qualquer um disse ABORT:
    Coordenador -> Banco A: "Rollback"
    Coordenador -> Banco B: "Rollback"
```

**O problema critico**: entre a Fase 1 e a Fase 2, os bancos ficam com recursos **bloqueados** esperando o commit. Se o coordenador cair nesse intervalo, os bancos ficam em estado incerto indefinidamente -- nem commitam, nem rollback. Um DBA precisa intervir.

**Onde usar**: usado em bancos relacionais (XA transactions), algumas implementacoes de microservicos quando consistencia forte e absolutamente necessaria, sistemas legados.

**Para SRE**: evite 2PC em sistemas de alta disponibilidade. O bloqueio distribuido cria janelas de indisponibilidade proporcional ao numero de participantes. Um banco lento bloqueia todos os outros. Na pratica, a maioria dos sistemas modernos substitui 2PC por Saga.

### Saga: consistencia eventual por compensacao

**Por que existe**: o problema do 2PC e o lock distribuido. Saga elimina os locks dividindo uma transacao distribuida em uma sequencia de **transacoes locais** com **compensacoes** em caso de falha.

**Como funciona**: cada passo e uma transacao local independente. Se um passo falha, saga executa compensacoes nos passos anteriores.

```
Saga: criar pedido com debito de estoque e cobranca

Passo 1: Criar pedido (DB de pedidos)
  sucesso -> prossegue para Passo 2
  
Passo 2: Reservar estoque (DB de estoque)
  sucesso -> prossegue para Passo 3
  falha -> Compensacao 1: cancelar pedido (Passo 1 revertido)

Passo 3: Processar pagamento (servico externo)
  sucesso -> fim, tudo commitado
  falha -> Compensacao 2: liberar reserva de estoque
          Compensacao 1: cancelar pedido

Estado final: ou todos os 3 passos sucederam, ou todos foram compensados
```

**Dois estilos de Saga**:
- **Coreografado (choreography)**: cada servico publica eventos e outros reagem. Sem coordenador central. Mais simples de implementar, mas mais dificil de debugar o fluxo completo.
- **Orquestrado (orchestration)**: um servico central (saga orchestrator) coordena os passos e compensacoes. Mais facil de entender e monitorar, mais acoplamento.

**O que Saga NAO garante**: consistencia forte durante a execucao. Entre o Passo 1 e o Passo 3, o sistema esta em estado intermediario visivel. Se um usuario consultar o estoque entre o Passo 2 e a Compensacao 2, vera o estoque reservado mesmo que a saga va falhar. Isso e consistencia eventual -- aceitavel para a maioria dos dominios, mas nao para financeiro critico.

**Onde usar**: checkout e-commerce (criar pedido + reservar estoque + cobrar), onboarding de usuario (criar conta + enviar email + criar workspace), qualquer fluxo multi-servico que pode ser compensado.

**Para SRE**: sagas precisam de observabilidade. Monitore sagas em estado intermediario por mais tempo que o esperado -- indica step com problema. Implemente timeout por step e compensacao automatica. Sem isso, sagas "pendentes" acumulam e corrompem o estado do sistema.

### Principio de design

Reduza o escopo da transacao ao minimo necessario. Se voce tem um fluxo de 5 etapas e apenas 2 precisam ser atomicas, coloque transacao apenas nessas 2. As outras 3 podem ser async com compensacao em caso de falha.

---

## Normalizacao vs Desnormalizacao

Essa nao e uma decisao de banco -- e uma decisao de arquitetura que impacta performance, consistencia e complexidade operacional.

### Normalizacao

Divide dados em estruturas menores para eliminar redundancia. Atualizacao em um unico lugar. Integridade garantida por foreign keys.

| Vantagem | Custo |
|---|---|
| Dado existe em um unico lugar | Mais joins em leitura |
| Atualizacao centralizada | Queries mais complexas |
| Integridade referencial nativa | Pode degradar latencia em queries multi-tabela |
| Menos storage | Mais carga no banco para resolver joins |

### Desnormalizacao

Duplica dados intencionalmente para otimizar leitura. O dado existe em multiplos lugares, e a aplicacao e responsavel por manter consistencia.

| Vantagem | Custo |
|---|---|
| Leitura rapida sem joins | Escrita mais complexa (atualizar N lugares) |
| Modelo alinhado com a query | Inconsistencia possivel entre copias |
| Melhor para read-heavy workloads | Mais storage |
| Necessario em NoSQL (sem joins nativos) | Exige processo de sincronizacao confiavel |

### Quando desnormalizar

- Leitura domina sobre escrita (ratio > 10:1)
- O dado duplicado muda raramente (nome de categoria, endereco de entrega no pedido)
- A consistencia eventual entre copias e aceitavel para o dominio
- Voce precisa de latencia baixa e o join e o gargalo

### Quando manter normalizado

- Dado muda frequentemente e precisa ser consistente em tempo real
- O dominio exige integridade referencial (financeiro, regulatorio)
- O volume de escrita e alto e atualizar N copias e inviavel

---

## CQRS: Command Query Responsibility Segregation

CQRS separa o modelo de escrita (command) do modelo de leitura (query). Em vez de um unico schema que serve para ambos, voce tem dois modelos otimizados para seus respectivos usos.

### O que resolve

- Leitura e escrita tem requisitos muito diferentes (schema, escala, latencia)
- Queries de leitura sao complexas demais para o modelo transacional
- Voce precisa de views pre-computadas para dashboards ou APIs de listagem

### Como funciona

```
Escrita -> Command Model (normalizado, transacional) -> Evento -> Projecao -> Read Model (desnormalizado, otimizado)

Leitura -> Read Model diretamente (sem joins, sem agregacao em runtime)
```

### Trade-offs

| Ganho | Custo |
|---|---|
| Leitura otimizada independente da escrita | Mais componentes (event bus, projector, read store) |
| Escala independente de read e write | Consistencia eventual entre modelos |
| Modelo de leitura pode ser reconstruido | Complexidade operacional significativa |
| Permite tecnologias diferentes para cada lado | Mais infra para monitorar e manter |

### Quando faz sentido

- E-commerce com catalogo pesado (milhoes de leituras) e checkout transacional (milhares de escritas)
- Sistemas com painel analitico que nao pode degradar o transacional
- Cenarios onde o read model precisa de formato completamente diferente do write model

### Quando nao faz sentido

- CRUD simples onde leitura e escrita usam o mesmo schema
- Sistema pequeno onde a complexidade adicional nao se justifica
- Time sem maturidade para operar read model separado, event bus e projecoes

CQRS e uma ferramenta poderosa com custo operacional alto. Use quando o problema justifica o custo.

---

## Event Sourcing

Na [Fase 1 - Comunicacao](../fase-01-comunicacao/README.md), event sourcing apareceu pela lente de eventos e integracao. Aqui ele entra pela lente que realmente interessa para esta fase: **persistencia, consistencia e reconstruicao de estado**.

CQRS e event sourcing aparecem juntos com frequencia, mas nao sao a mesma coisa.

- **CQRS** separa modelo de escrita e modelo de leitura
- **Event sourcing** guarda os eventos como fonte da verdade e reconstroi o estado a partir deles

Em um sistema tradicional:

```
estado atual -> UPDATE saldo = 4000
```

Em event sourcing:

```
evento 1 -> conta_criada
evento 2 -> deposito_realizado
evento 3 -> saque_realizado
estado atual = projecao dos eventos
```

### O que ele resolve

- auditoria forte: voce sabe **o que aconteceu**, nao apenas **como o registro ficou**
- replay: pode reconstruir projecoes apos bug ou mudanca de regra
- integracao natural com filas, streams e modelos orientados a eventos

### O que ele custa

- modelo mental mais dificil que CRUD tradicional
- necessidade de versionamento de eventos
- projecoes defasadas e consistencia eventual nas leituras
- operacao mais cara: reprocessamento, snapshots, schema evolution

### Regra pratica

Use event sourcing quando o historico do dominio e parte essencial do proprio negocio: financeiro, trilha de auditoria, ledger, sistemas altamente event-driven. Nao use so porque Kafka esta no stack.

Se a sua duvida principal for "como esses eventos circulam entre componentes?", volte para a [Fase 1 - Comunicacao](../fase-01-comunicacao/README.md). Se a duvida for "como isso vira verdade persistida e leitura consistente?", esta e a fase certa.

---

## Storage Types: Block vs File vs Object

A escolha do tipo de storage impacta performance, custo e modelo de acesso. Cada tipo existe para um padrao de uso diferente.

Esta secao olha storage pela lente de modelagem e access pattern. A Fase 6 volta ao tema pela lente de performance, latencia fisica e cache.

| Tipo | Exemplo AWS | Latencia | Modelo de acesso | Quando usar |
|---|---|---|---|---|
| **Block** | EBS | Muito baixa (sub-ms) | Blocos de disco, mount em uma instancia | Banco de dados, filesystem de alta performance |
| **File** | EFS | Baixa-media | Filesystem compartilhado (NFS/SMB) | Dados compartilhados entre instancias, CMS, legacy |
| **Object** | S3 | Media (10-100ms) | Key-value via HTTP, imutavel | Backups, logs, media, data lake, artefatos |

### Erro comum

Usar S3 como se fosse filesystem (milhares de PUTs pequenos por segundo) ou usar EBS para dados que poderiam estar em S3 (custo 10x maior sem necessidade de latencia baixa).

---

## RAID, IOPS e Performance de Disco

RAID combina multiplos discos para melhorar performance, disponibilidade ou ambos. Em cloud, voce raramente monta RAID manualmente em aplicacoes comuns, mas precisa entender o modelo para avaliar EBS, storage local, bancos e clusters que usam disco intensivamente.

| RAID | Como funciona | Ganho | Risco/custo |
|---|---|---|---|
| **RAID 0** | Striping sem redundancia | Mais throughput e capacidade | Se um disco falha, perde tudo |
| **RAID 1** | Espelhamento | Alta disponibilidade, leitura pode melhorar | Custo 2x de storage |
| **RAID 5** | Striping com paridade distribuida | Boa eficiencia de espaco | Write penalty, rebuild lento e arriscado |
| **RAID 6** | Paridade dupla | Tolera 2 falhas | Write penalty maior |
| **RAID 10** | Striping + espelhamento | Boa performance e redundancia | Custo alto de capacidade |

### IOPS, throughput e latencia

- **IOPS**: quantas operacoes de I/O por segundo. Importa para banco com leitura/escrita aleatoria.
- **Throughput**: quantos MB/s. Importa para backup, scan, analytics, streaming e replicacao.
- **Latencia**: quanto tempo cada operacao demora. Importa diretamente no p99 da aplicacao.
- **Queue depth**: quantas operacoes ficam esperando no device. Queue alta com latencia alta indica saturacao.

**Write penalty**: RAID com paridade precisa ler dados/paridade antigos e escrever dados/paridade novos. Uma escrita logica pode virar varias operacoes fisicas. Isso explica por que RAID 5/6 pode ser ruim para workloads com muitas escritas aleatorias.

**Para SRE**: em bancos, monitore IOPS usado, throughput, latencia de volume, queue depth e espaco livre. Disco cheio ou saturado costuma aparecer como p99 alto antes de virar erro explicito.

---

## Choosing the Right Database

Nao existe banco universal. A decisao depende do access pattern, do modelo de consistencia e da escala necessaria.

| Tipo de banco | Exemplo | Melhor para | Nao indicado para |
|---|---|---|---|
| **Relacional** | PostgreSQL, MySQL, Aurora | Transacoes ACID, queries ad hoc, relacoes complexas | Escala horizontal massiva, schema altamente dinamico |
| **Key-Value** | DynamoDB, Redis | Acesso por chave com latencia previsivel | Queries complexas, joins, agregacoes |
| **Wide-Column** | Cassandra, ScyllaDB | Escrita massiva, time-series, dados distribuidos | Transacoes multi-row, queries ad hoc |
| **Document** | MongoDB, DocumentDB | Schema flexivel, dados semi-estruturados | Transacoes distribuidas complexas |
| **Graph** | Neo4j, Neptune | Relacionamentos complexos (social, fraude, recomendacao) | Dados tabulares simples, escala horizontal |
| **Time-Series** | InfluxDB, TimescaleDB, Prometheus | Metricas, IoT, dados temporais com agregacao | Dados transacionais, queries por entidade |
| **Search** | Elasticsearch, OpenSearch | Full-text search, logs, analytics | Source of truth, transacoes |

### Regra pratica

Comece com PostgreSQL ate ter evidencia concreta de que nao atende. A maioria dos sistemas nunca precisa de mais que um RDBMS bem operado. Quando precisar escalar, escale o ponto especifico: adicione Redis para cache, Elasticsearch para search, DynamoDB para access patterns de alta escala. Nao troque o banco inteiro porque um access pattern nao escala.

---

## Globally Unique IDs

Em sistemas distribuidos, gerar IDs unicos sem coordenacao central e um problema fundamental. Cada abordagem tem trade-offs claros.

| Estrategia | Ordenavel | Tamanho | Coordenacao | Trade-off |
|---|---|---|---|---|
| UUID v4 | Nao | 128 bits | Nenhuma | Fragmenta indice B-tree (insercao aleatoria) |
| UUID v7 | Sim (timestamp prefix) | 128 bits | Nenhuma | Melhor para B-tree, revela timestamp |
| Snowflake ID | Sim | 64 bits | Precisa de machine ID unico | Compacto, ordenavel, mas exige coordenacao minima |
| Auto-increment | Sim | 32-64 bits | Centralizada (single DB) | Simples, mas nao funciona multi-region sem conflito |
| ULID | Sim | 128 bits | Nenhuma | Similar a UUID v7, lexicograficamente ordenavel |

**Para SRE**: UUID v4 como PK em tabelas grandes causa fragmentacao de indice e write amplification. Se voce ve performance de INSERT degradando ao longo do tempo em PostgreSQL com UUID v4, considere migrar para UUID v7 ou ULID. A diferenca em tabelas com bilhoes de linhas e significativa.

---

## Tabela de Trade-offs

| Decisao | Ganho | Perda | Contexto de producao |
|---|---|---|---|
| Consistencia forte em vez de eventual | Dados sempre corretos | Latencia de escrita sobe, disponibilidade cai | Use apenas em pontos criticos: checkout, saldo, reserva |
| Serializable em vez de Read Committed | Zero anomalias de concorrencia | Throughput cai, abort rate sobe | Raramente necessario -- aplicacao pode compensar com optimistic lock |
| Synchronous replication | Zero data loss no failover | Latencia de escrita = latencia da replica mais lenta | Critico para dados financeiros. Aceitavel se replicas estao proximas |
| Optimistic locking em vez de pessimistic | Sem bloqueio, maior throughput | Retry em caso de conflito | Ideal quando conflitos sao raros |
| Multi-leader replication | Escritas locais em cada regiao | Conflitos inevitaveis, resolucao complexa | Justificavel apenas quando latencia cross-region e inaceitavel |
| Idempotency key em todo endpoint de escrita | Retry seguro, sem duplicacao | Estado adicional, storage de keys | Obrigatorio em qualquer endpoint que modifica estado critico |
| SQL em vez de NoSQL | ACID, joins, queries ad hoc | Escala horizontal mais trabalhosa | Default conservador para sistemas transacionais |
| NoSQL em vez de SQL | Escala horizontal e latencia previsivel | Modelagem rigida por access pattern | Bom quando as queries sao conhecidas e o volume exige distribuicao |
| Mais indices | Leituras mais rapidas | Escritas mais lentas, storage e manutencao | Indexe apenas queries reais e monitoradas |
| Desnormalizacao | Leitura rapida e modelo alinhado a query | Inconsistencia entre copias | Use quando leitura domina e eventual consistency e aceitavel |
| CQRS | Read/write escalam e evoluem separados | Mais componentes e consistencia eventual | Use quando o modelo de leitura e muito diferente do transacional |
| Eventual consistency com reconciliacao | Alta disponibilidade + safety net | Complexidade operacional do reconciliador | Padrao para sistemas financeiros maduros |

## Anti-patterns e Armadilhas

### Consistencia

1. **Assumir que o banco garante tudo**: o isolation level default do PostgreSQL e Read Committed. `SELECT` seguido de `UPDATE` sem lock/version pode perder update.
2. **Replication lag invisivel**: escrever no leader e ler imediatamente do follower pode mostrar dado antigo. Use read-after-write consistency quando necessario.
3. **Optimistic lock sem verificacao**: se `rows_affected == 0`, o update nao aconteceu. Ignorar isso perde dados silenciosamente.
4. **Idempotency key com TTL curto demais**: o TTL precisa cobrir o maior intervalo de retry possivel.
5. **Clock skew em Last Writer Wins**: relogios divergentes fazem escritas antigas vencerem conflitos.
6. **VACUUM atrasado no PostgreSQL**: transacoes longas impedem cleanup, geram bloat e degradam queries.

### Modelagem de Dados

| Anti-pattern | Porque e perigoso | O que fazer |
|---|---|---|
| Modelar tabelas antes de conhecer queries | Gera full scans, joins desnecessarios, indices inuteis | Comece pelos access patterns, modele para as queries reais |
| Escolher partition key por conveniencia | Cria hot partition que nenhum auto-scaling resolve | Analise cardinalidade e distribuicao antes de escolher |
| Desnormalizar tudo | Escrita vira pesadelo, inconsistencia vira regra | Desnormalize apenas o que o access pattern justifica |
| Transacao distribuida para tudo | Latencia e contencao escalam linearmente | Reduza escopo, use saga ou async onde possivel |
| Indice em cada coluna | Escrita degrada, storage explode, manutencao aumenta | Indexe apenas o que e realmente consultado em producao |
| Usar RDBMS para time-series | Tabela cresce infinitamente, queries de janela ficam lentas | Use banco time-series ou particione por tempo |
| NoSQL sem modelagem previa | Acaba com scans, filtros na aplicacao, gambiarras | NoSQL exige mais disciplina de modelagem, nao menos |
| UUID v4 como PK em tabela grande | Fragmentacao de indice, write amplification | Use UUID v7, ULID ou Snowflake ID |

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
- Pergunte-se: se eu tivesse escolhido uma partition key ruim, como isso afetaria o comportamento sob carga?
- Pergunte-se: se o indice certo nao existisse, qual seria o impacto no p99?

### Modelo de Diagnostico: Inconsistencia, Duplicidade e Stale Reads

Situacao real:

```text
Usuarios relatam que o status do pedido muda para "pago" e depois volta para "pendente".
Alguns pagamentos aparecem duplicados apos retry.
Leituras feitas logo depois da escrita nem sempre mostram o valor atualizado.
```

Antes de trocar banco ou exigir consistencia forte em tudo, diagnostique:

1. Qual operacao exige read-after-write correto?
2. Qual fluxo aceita consistencia eventual?
3. A escrita possui idempotency key?
4. Existe optimistic locking ou versao do registro?
5. Existe reconciliacao para corrigir divergencias?
6. A partition key distribui carga ou cria hot partition?
7. Os indices sustentam os access patterns reais?

Use esta leitura para classificar:

| Evidencia | Diagnostico provavel |
|---|---|
| Escrita forte tem p99 alto | coordenacao/replicacao sincrona |
| Escrita eventual e rapida, mas leitura vem stale | replication lag |
| Mesmo pagamento aparece duas vezes | falta de idempotencia |
| Atualizacao sobrescreve valor novo | lost update/ausencia de versionamento |
| Uma chave concentra carga | hot partition |
| Query degrada conforme dados crescem | indice ou modelo inadequado |

Roteiro da analise:

```text
1. Compare strong e eventual.
2. Meca latencia de escrita e taxa de stale reads.
3. Classifique quais campos precisam de consistencia forte.
4. Proponha idempotencia, versionamento e reconciliacao onde fizer sentido.
5. Declare o trade-off: menor latencia vs leitura possivelmente antiga.
```

Se nao puder rodar o lab, use as evidencias prontas em
[`exercicios/evidencias/desafio_02_resultados_exemplo.md`](../exercicios/evidencias/desafio_02_resultados_exemplo.md).

### Desafio da fase

Depois de rodar os labs ou analisar as evidencias prontas, faca o
[Desafio 02 - Diagnostico de Inconsistencia](../exercicios/desafio_02_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_02_template.md`](../exercicios/resposta_desafio_02_template.md)
e avalie com a rubrica em [`exercicios/desafio_02_rubrica.md`](../exercicios/desafio_02_rubrica.md).

## Aprofundamento nos Livros

Os titulos dos livros e caminhos dos PDFs estao centralizados em [REFERENCIAS.md](../REFERENCIAS.md). As tabelas abaixo ainda usam atalhos curtos para economizar espaco.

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
| Vertical vs horizontal partitioning | BBG | p.82-83 | Sharding strategies, partition key design, hot partition |
| Globally unique IDs | BBG | p.22-23 | UUID, Snowflake, auto-increment distribuido -- trade-offs |
| Block vs file vs object storage | BBG | p.94-95 | Quando usar S3 vs EBS vs EFS |
| Why SSD is fast | BBG | p.47-48 | Random I/O, sequential I/O, latencia e diferenca pratica entre SSD e HDD |
| Which DB for metrics collection | BBG | p.126 | Time-series DBs, InfluxDB, Prometheus |
| CQRS Pattern | MSP | CQRS Pattern | Separacao de read/write model, quando faz sentido, custos |
| Relational databases e ACID | SDA | cap 2 (livro completo) | Modelagem relacional, transacoes, checkpointing, recovery |
| Nonrelational data stores | SDA | cap 3 (livro completo) | Key-value, wide-column, document stores, consistent hashing, BASE properties |
| Visual guide: choosing the right database | BBG | p.20-21 | Arvore de decisao visual para SQL vs NoSQL vs Graph vs Time-series |

## Livros usados neste modulo

- System Design on AWS
- ByteByteGo - The Big Archive
- Microservices Architecture Design Patterns
- Kafka - The Definitive Guide

---

## Cases reais de uso

### Case 1: Google Spanner e consistencia externa global

Fontes oficiais:

- [Google Research - Spanner: Google's Globally-Distributed Database](https://research.google/pubs/spanner-googles-globally-distributed-database/)
- [Google Cloud Spanner - TrueTime and external consistency](https://cloud.google.com/spanner/docs/true-time-external-consistency)

**Contexto**

Spanner foi desenhado para dados distribuidos globalmente sem abrir mao de transacoes consistentes. A decisao central foi combinar replicacao, MVCC e TrueTime para dar timestamps ordenados globalmente e permitir consistencia externa.

**Design**

```mermaid
flowchart LR
    Client[Client] --> Tx[Transaction]
    Tx --> TrueTime[TrueTime]
    Tx --> Leader[Leader replica]
    Leader --> Quorum[Write quorum]
    Quorum --> Replicas[Replicas multi-region]
    Replicas --> Read[Consistent reads]
```

**Por que esse design faz sentido**

- aplica consistencia forte onde reordenar transacoes geraria bug de negocio
- usa MVCC para leituras consistentes sem bloquear todas as escritas
- assume que consistencia global custa latencia e quorum
- torna o contrato de leitura/escrita mais simples para a aplicacao

**Licao para o dia a dia**

Consistencia forte global nao e gratis. Use quando o dominio exige ordem real de eventos, como dinheiro, estoque critico, direito de acesso ou ledger. Se o usuario aceita atraso controlado, consistencia eventual pode reduzir custo e latencia.

### Case 2: DynamoDB Global Tables e escolha entre MREC/MRSC

Fontes oficiais:

- [Amazon DynamoDB Global Tables](https://aws.amazon.com/dynamodb/global-tables/)
- [DynamoDB Developer Guide - How global tables work](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/multi-region-strong-consistency-gt.html)

**Contexto**

DynamoDB Global Tables replica dados entre regioes e oferece modos de consistencia diferentes. O modo eventual multi-regiao prioriza baixa latencia e disponibilidade com convergencia posterior; o modo forte multi-regiao prioriza leitura sempre atual com maior custo/latencia.

**Design**

```mermaid
flowchart TD
    AppUS[App US] --> ReplicaUS[DynamoDB Replica US]
    AppEU[App EU] --> ReplicaEU[DynamoDB Replica EU]
    ReplicaUS <-->|MREC eventual ou MRSC forte| ReplicaEU
    ReplicaUS --> Metric[ReplicationLatency]
    ReplicaEU --> Metric
```

**Por que esse design faz sentido**

- aproxima leitura/escrita do usuario para reduzir latencia
- permite continuidade se uma regiao falha
- explicita o trade-off entre RPO, latencia e consistencia
- exige monitorar replication latency quando a escolha e eventual

**Licao para o dia a dia**

Nao diga apenas "multi-region". Declare o modo de consistencia, o RPO aceito, a regra de conflito e o que o usuario pode ver logo apos escrever. Sem isso, a arquitetura parece resiliente no diagrama, mas ambigua no comportamento.

## Checklist de Competencia

Antes de avancar para a Fase 3, voce deve saber responder:

- [ ] Qual o isolation level default do banco que voce opera? Quais anomalias ele permite?
- [ ] Explique MVCC: por que leitores nao bloqueiam escritores no PostgreSQL? Qual o custo operacional (VACUUM)?
- [ ] Em um sistema com 3 replicas e quorum write (W=2), o que acontece se 2 replicas ficam offline?
- [ ] Qual a diferenca entre optimistic e pessimistic locking? Quando cada um e apropriado?
- [ ] Como idempotency key previne double charge? O que acontece se o TTL da key e menor que o intervalo de retry?
- [ ] No Kafka, qual a relacao entre `acks=all`, `min.insync.replicas` e tolerancia a falha de brokers?
- [ ] Dado um sistema com replication lag de 5 segundos, como voce garante read-after-write consistency para o usuario que acabou de escrever?
- [ ] O que e reconciliacao e por que sistemas financeiros precisam dela mesmo tendo idempotencia?
- [ ] Por que design de data model comeca pelos access patterns e nao pelo diagrama ER? Cite um exemplo onde inverter a ordem causa problema em producao.
- [ ] Quais criterios voce usa para decidir entre SQL e NoSQL? Em que cenario voce usaria ambos no mesmo sistema?
- [ ] O que faz uma partition key ser boa? Explique por que `country_code` e uma escolha ruim para um sistema global.
- [ ] O que e hot partition, quais sao os sinais em producao e como voce mitiga?
- [ ] Quando voce adiciona um indice e quando voce remove um? Como voce monitora indices inutilizados?
- [ ] Quando desnormalizacao compensa e quando ela cria mais problemas do que resolve?
- [ ] O que e CQRS, qual problema ele resolve e por que voce nao usaria em um CRUD simples?
- [ ] Explique os trade-offs entre UUID v4, UUID v7 e Snowflake ID como primary key em tabelas com bilhoes de linhas.
- [ ] Qual a diferenca entre block, file e object storage? Quando voce escolhe cada um?
- [ ] Qual a diferenca entre IOPS, throughput e latencia de disco?
- [ ] Por que RAID 5/6 tem write penalty e quando RAID 10 faz mais sentido?
- [ ] O que os cases Spanner e DynamoDB Global Tables ensinam sobre escolher consistencia pelo dominio?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 3 - Disponibilidade, Confiabilidade e Tolerancia a Falhas](../fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md) - Disponibilidade, tolerancia a falhas e mecanismos de protecao
