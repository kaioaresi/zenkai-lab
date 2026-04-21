# Fase 2.5: Modelagem de Dados

> Banco de dados nao e um museu para dados. E uma maquina de responder perguntas.
> Se voce modela tabelas antes de conhecer as queries, voce esta otimizando para o diagrama, nao para producao.

---

## Por que isso importa para SRE/Platform

Voce ja viu um servico degradar porque uma query fazia full table scan em uma tabela de 500 milhoes de linhas. Voce ja investigou um incidente onde uma hot partition no DynamoDB causava throttling em cascata. Voce ja ouviu "o banco esta lento" e descobriu que o problema era um indice faltando -- ou sobrando.

A forma como dados sao modelados e armazenados determina diretamente:

- **Latencia de leitura**: query sem indice adequado e O(n) scan em vez de O(log n) seek
- **Throughput de escrita**: cada indice adicional e um custo na escrita, cada transacao distribuida e um round trip a mais
- **Escalabilidade horizontal**: partition key mal escolhida cria hot spots que nenhum auto-scaling resolve
- **Custo operacional**: modelo errado gera workarounds que viram debt permanente -- scans noturnos, cache layers desnecessarios, replicas de leitura que mascaram o problema
- **Resiliencia**: transacao mal delimitada segura locks por tempo demais e cria contenção que escala para outage

A maioria dos problemas de performance em producao nao e de infra. E de modelagem. Entender `access patterns`, `partition key design` e trade-offs de normalizacao e o que te permite debugar a causa raiz em vez de ficar adicionando cache na frente de um modelo quebrado.

---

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

Quando os dados crescem alem do que uma maquina suporta, a pergunta muda de "onde esta a linha" para "em qual particao isso vive". A partition key (ou shard key) e a decisao mais importante em qualquer sistema distribuido de dados.

![Diagrama de distribuicao de carga entre particoes](../assets/diagrams/data-partitioning.svg)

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

## Transacoes: Escopo Minimo, Impacto Maximo

Transacao existe para agrupar operacoes e preservar consistencia. Mas transacao distribuida e cara -- cada participante adicional e mais latencia, mais pontos de falha, mais contenção.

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

## Optimistic Locking

Optimistic locking assume que conflitos sao raros. Em vez de travar o recurso antes de ler, voce le com uma versao e tenta gravar exigindo que a versao nao tenha mudado.

### Fluxo

```
1. Le registro: { stock: 10, version: 7 }
2. Calcula atualizacao: stock = 10 - 1 = 9
3. UPDATE ... SET stock = 9, version = 8 WHERE id = X AND version = 7
4. Se version mudou -> 0 rows affected -> retry ou aborta
```

### Compare-and-Swap (CAS)

Optimistic locking e implementado via CAS: a escrita so acontece se o valor atual e o esperado. Em DynamoDB, isso e `ConditionExpression`. Em SQL, e `WHERE version = ?`. Em etcd/ZooKeeper, e nativo.

### Quando usar

- Concorrencia moderada onde conflitos sao infrequentes
- O custo de retry e aceitavel
- Voce nao quer segurar locks (que bloqueiam outros leitores/escritores)

### Quando evitar

- Conflito altissimo (muitas escritas no mesmo registro simultaneamente) -- retry vira loop
- Reprocessamento e caro ou tem side effects
- Voce precisa de exclusao mutua garantida (use pessimistic locking ou distributed lock)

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

## Storage Types: Block vs File vs Object

A escolha do tipo de storage impacta performance, custo e modelo de acesso. Cada tipo existe para um padrao de uso diferente.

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

## Anti-patterns e Armadilhas

| Anti-pattern | Porque e perigoso | O que fazer |
|---|---|---|
| Modelar tabelas antes de conhecer queries | Gera full scans, joins desnecessarios, indices inuteis | Comece pelos access patterns, modele para as queries reais |
| Escolher partition key por conveniencia | Cria hot partition que nenhum auto-scaling resolve | Analise cardinalidade e distribuicao antes de escolher |
| Desnormalizar tudo | Escrita vira pesadelo, inconsistencia vira regra | Desnormalize apenas o que o access pattern justifica |
| Transacao distribuida para tudo | Latencia e contenção escalam linearmente | Reduza escopo, use saga ou async onde possivel |
| Indice em cada coluna | Escrita degrada, storage explode, manutencao aumenta | Indexe apenas o que e realmente consultado em producao |
| Usar RDBMS para time-series | Tabela cresce infinitamente, queries de janela ficam lentas | Use banco time-series ou particione por tempo |
| NoSQL sem modelagem previa | Acaba com scans, filtros na aplicacao, gambiarras | NoSQL exige mais disciplina de modelagem, nao menos |
| UUID v4 como PK em tabela grande | Fragmentacao de indice, write amplification | Use UUID v7, ULID ou Snowflake ID |

---

## Labs

Esta fase nao possui labs praticos dedicados. Os conceitos de data modeling sao exercitados nos labs das fases adjacentes:

| Lab | Arquivo | Relevancia para esta fase |
|---|---|---|
| Strong consistency | `labs-golang/lab_02_strong_consistency/main.go` | Transacoes e consistencia forte em pratica |
| Eventual consistency | `labs-golang/lab_02_eventual_consistency/main.go` | Consistencia eventual e trade-offs de leitura |
| Comparacao | `labs-golang/lab_02_comparacao/main.go` | Comparacao direta entre modelos de consistencia |

### O que observar nos labs

1. **Strong consistency**: observe o custo de latencia para garantir consistencia -- cada transacao espera confirmacao
2. **Eventual consistency**: observe como leituras podem retornar dados stale e como o sistema converge
3. **Comparacao**: rode ambos sob carga e compare throughput vs corretude

Ao rodar, pergunte-se: se eu tivesse escolhido a partition key errada, como isso afetaria o comportamento sob carga? Se o indice nao existisse, qual seria o impacto no p99?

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
| Visual guide: choosing the right database | BBG | p.20-21 | Arvore de decisao visual para SQL vs NoSQL vs Graph vs Time-series |
| Optimistic locking em detalhe | BBG | p.65 | Version fields, CAS operations, quando usar |
| Vertical vs horizontal partitioning | BBG | p.82-83 | Sharding strategies, partition key design, hot partition |
| Globally unique IDs | BBG | p.22-23 | UUID, Snowflake, auto-increment distribuido -- trade-offs |
| Block vs file vs object storage | BBG | p.94-95 | Quando usar S3 vs EBS vs EFS |
| Why SSD is fast | BBG | p.47-48 | Random I/O, sequential I/O, latencia e diferenca pratica entre SSD e HDD |
| Which DB for metrics collection | BBG | p.126 | Time-series DBs, InfluxDB, Prometheus |
| CQRS Pattern | MSP | CQRS Pattern | Separacao de read/write model, quando faz sentido, custos |
| Relational databases e ACID | SDA | cap 2 (livro completo) | Modelagem relacional, transacoes, checkpointing, recovery |
| Nonrelational data stores | SDA | cap 3 (livro completo) | Key-value, wide-column, document stores, consistent hashing, BASE properties |

---

## Checklist de Competencia

Antes de avancar para a Fase 3, voce deve saber responder:

- [ ] Por que design de data model comeca pelos access patterns e nao pelo diagrama ER? Cite um exemplo onde inverter a ordem causa problema em producao.
- [ ] Quais criterios voce usa para decidir entre SQL e NoSQL? Em que cenario voce usaria ambos no mesmo sistema?
- [ ] O que faz uma partition key ser boa? Explique por que `country_code` e uma escolha ruim para um sistema global.
- [ ] O que e hot partition, quais sao os sinais em producao e como voce mitiga?
- [ ] Quando voce adiciona um indice e quando voce remove um? Como voce monitora indices inutilizados?
- [ ] Qual a diferenca entre optimistic locking e pessimistic locking? Quando cada um e apropriado?
- [ ] Quando desnormalizacao compensa e quando ela cria mais problemas do que resolve?
- [ ] O que e CQRS, qual problema ele resolve e por que voce nao usaria em um CRUD simples?
- [ ] Explique os trade-offs entre UUID v4, UUID v7 e Snowflake ID como primary key em tabelas com bilhoes de linhas.
- [ ] Qual a diferenca entre block, file e object storage? Quando voce escolhe cada um?
- [ ] Qual a diferenca entre IOPS, throughput e latencia de disco?
- [ ] Por que RAID 5/6 tem write penalty e quando RAID 10 faz mais sentido?

Se alguma resposta for vaga, releia a secao correspondente ou consulte os livros referenciados.

---

**Proximo**: [Fase 3 - Disponibilidade, Confiabilidade e Tolerancia a Falhas](../fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md) - Disponibilidade, tolerancia a falhas e mecanismos de protecao
