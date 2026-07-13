# Fase 2: Consistencia e Modelagem de Dados

> Consistencia nao e "o banco esta funcionando". Consistencia e saber qual resposta o sistema pode dar
> quando existe concorrencia, retry, replica atrasada, falha parcial ou escrita duplicada.

---

## Menu da fase

| Bloco | Topicos |
|---|---|
| **Contexto** | [O que voce vai aprender](#o-que-voce-vai-aprender) · [O que nao vamos aprofundar agora](#o-que-nao-vamos-aprofundar-agora) · [Por que isso importa para SRE/Platform](#por-que-isso-importa-para-sreplatform) · [Como ler esta fase](#como-ler-esta-fase) |
| **Consistencia** | [Modelo mental minimo](#modelo-mental-minimo) · [Consistencia forte](#consistencia-forte) · [Consistencia eventual](#consistencia-eventual) · [CAP aplicado](#cap-aplicado-sem-exagero) |
| **Corretude operacional** | [Replicas e stale reads](#replicas-e-stale-reads) · [Idempotencia](#idempotencia-defesa-contra-retry-perigoso) · [Transacao, saga e compensacao](#transacao-saga-e-compensacao) |
| **Modelagem** | [Access patterns first](#modelagem-macro-access-patterns-first) · [SQL vs NoSQL](#sql-vs-nosql-em-alto-nivel) · [Partition key e hot partition](#partition-key-e-hot-partition) · [Indices](#indices-sem-mergulhar-no-detalhe) |
| **Pratica e dominio** | [Tabela de decisao](#tabela-de-decisao-rapida) · [Anti-patterns](#anti-patterns-e-armadilhas) · [Labs](#labs) · [Cases reais](#cases-reais-de-uso) · [Checklist](#checklist-de-competencia) |

## Cases reais por topico importante

Use estes cases como fechamento de cada bloco conceitual.

| Topico | Case real | O que observar |
|---|---|---|
| Consistencia forte | [Google Spanner paper](https://research.google/pubs/spanner-googles-globally-distributed-database/) | Consistencia global exige custo de coordenacao, tempo e quorum |
| Consistencia eventual | [Amazon Dynamo paper](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf) | Disponibilidade alta pode aceitar reconciliacao posterior |
| Idempotencia | [Stripe - Idempotent requests](https://docs.stripe.com/api/idempotent_requests) | Retry seguro depende de chave idempotente e semantica de escrita clara |
| Saga e compensacao | [Microsoft Azure - Saga distributed transactions](https://learn.microsoft.com/en-us/azure/architecture/patterns/saga) | Transacao distribuida longa vira orquestracao com compensacao |
| Hot partition | [AWS DynamoDB - Partition key design](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/bp-partition-key-design.html) | Chave mal escolhida concentra carga e limita escala |

---

## O que voce vai aprender

Nesta fase, o objetivo e visao macro. Voce deve sair sabendo decidir:

- quando exigir consistencia forte
- quando aceitar consistencia eventual
- como retries criam duplicidade se nao houver idempotencia
- como replicas podem devolver leitura antiga
- como escolher SQL vs NoSQL em alto nivel
- por que access pattern vem antes de modelo de dados
- como partition key errada cria gargalo
- quando transacao simples basta e quando saga entra no desenho

## O que nao vamos aprofundar agora

Estes assuntos sao importantes, mas nao sao prioridade para uma primeira visao de system design:

| Tema | Por que nao agora | Quando estudar |
|---|---|---|
| MVCC interno de PostgreSQL/MySQL | detalha implementacao de banco | quando voce operar banco em producao ou investigar bloat/locks |
| Merkle tree, read repair, hinted handoff e LWW | mecanismos internos de bancos AP | quando estudar Cassandra/DynamoDB internals |
| 2PC em detalhe | protocolo distribuido pesado e pouco usado diretamente no dia a dia | quando estudar transacoes distribuidas formais |
| CQRS e event sourcing | padroes avancados e faceis de aplicar cedo demais | quando houver leitura/escrita com modelos realmente diferentes ou auditoria forte |
| RAID, IOPS, block/file/object storage em detalhe | pertence mais a storage/infrastrutura | quando estiver desenhando camada de storage ou banco gerenciado |
| UUID v4/v7, Snowflake e IDs globais em detalhe | otimizacao de escala e ordenacao | quando chave primaria virar gargalo ou houver multi-region writes |

**Regra desta fase**: aprenda a escolher o nivel de consistencia e o modelo de dados. Os mecanismos internos ficam para uma segunda passada.

---

## Por que isso importa para SRE/Platform

Falhas de consistencia muitas vezes nao aparecem como `500`. Elas aparecem como:

- cobranca dupla
- pedido criado duas vezes
- estoque negativo
- leitura antiga depois de salvar
- dado sobrescrito por outra escrita concorrente
- relatorio financeiro divergente

O sistema pode estar "verde" nos dashboards e ainda estar errado para o usuario ou para o financeiro. Por isso, consistencia precisa ser desenhada explicitamente.

---

## Como ler esta fase

Leia em quatro perguntas:

1. Esse dado precisa estar correto imediatamente?
2. O que acontece se a mesma operacao rodar duas vezes?
3. O usuario pode ver dado antigo por alguns segundos?
4. O modelo de dados atende as consultas reais sem criar gargalo?

Se voce conseguir responder essas quatro perguntas, ja tem uma base macro suficiente para seguir a trilha.

---

## Modelo mental minimo

### Consistencia forte

Consistencia forte significa que, depois de uma escrita confirmada, leituras futuras precisam ver essa escrita.

Use quando erro de dado vira problema grave:

- pagamento
- saldo
- estoque critico
- permissao de acesso
- pedido confirmado
- ledger financeiro

```mermaid
sequenceDiagram
    participant User
    participant API
    participant DB

    User->>API: confirmar pagamento
    API->>DB: gravar pagamento com transacao
    DB-->>API: commit confirmado
    API-->>User: pagamento confirmado
    User->>API: consultar pagamento
    API->>DB: leitura consistente
    DB-->>API: pagamento confirmado
```

**Por que usar**: o sistema fica mais simples de raciocinar e evita divergencia em dados criticos.

**Custo**: mais latencia, menos disponibilidade durante falhas e mais coordenacao.

### Consistencia eventual

Consistencia eventual significa que replicas, caches ou visoes derivadas podem ficar temporariamente atrasadas, mas devem convergir depois.

Use quando atraso pequeno e aceitavel:

- feed
- ranking
- contador de likes
- recomendacoes
- busca
- analytics
- dashboards nao financeiros

```mermaid
sequenceDiagram
    participant User
    participant API
    participant Primary
    participant Replica

    User->>API: atualizar perfil
    API->>Primary: grava novo perfil
    Primary-->>API: ok
    API-->>User: salvo
    Primary-->>Replica: replica depois
    User->>API: ler via replica
    API->>Replica: leitura
    Replica-->>API: valor antigo por alguns segundos
```

**Por que usar**: reduz latencia, melhora disponibilidade e permite escala.

**Custo**: usuario pode ver dado antigo; voce precisa saber onde isso e aceitavel.

---

## CAP aplicado sem exagero

CAP e um modelo para pensar sistemas distribuidos quando existe falha de comunicacao entre nos. Ele diz que, diante de uma **partition de rede**, um sistema distribuido nao consegue garantir ao mesmo tempo:

- **Consistency (C)**: todos os clientes veem a mesma versao correta do dado
- **Availability (A)**: todo request para um no ativo recebe resposta de sucesso ou falha controlada, sem ficar bloqueado indefinidamente
- **Partition tolerance (P)**: o sistema continua lidando com o fato de que a rede pode separar os nos em grupos que nao se comunicam

O ponto mais importante: em sistema distribuido real, **P nao e opcional**. A rede pode falhar. AZ pode ficar isolada. Link pode degradar. Pacotes podem atrasar. Entao, quando a partition acontece, a decisao pratica fica entre preservar C ou preservar A.

```mermaid
flowchart TD
    Normal["Sistema normal\nreplicas se comunicam"] --> Partition["Partition de rede\nreplicas nao concordam"]
    Partition --> Choice{Durante a partition,\no que o sistema prioriza?}
    Choice --> CP["CP\nrecusa operacoes que podem divergir"]
    Choice --> AP["AP\naceita operacoes e reconcilia depois"]
```

### Exemplo concreto

Imagine duas replicas do mesmo estoque:

```text
Replica A: estoque item X = 1
Replica B: estoque item X = 1
```

A rede falha. A replica A nao consegue falar com a B.

Agora dois usuarios tentam comprar o ultimo item, um chegando na replica A e outro na replica B.

```mermaid
sequenceDiagram
    participant User1
    participant ReplicaA
    participant ReplicaB
    participant User2

    Note over ReplicaA,ReplicaB: Partition de rede
    User1->>ReplicaA: comprar ultimo item
    User2->>ReplicaB: comprar ultimo item
```

O sistema precisa escolher:

- **CP**: preservar consistencia e recusar algumas operacoes
- **AP**: continuar disponivel e aceitar divergencia temporaria

### Escolha CP

No modelo CP, a replica que nao consegue provar que tem quorum ou permissao para escrever recusa a operacao.

```mermaid
flowchart LR
    Partition[Partition] --> Quorum{Tenho quorum?}
    Quorum -->|sim| Write[aceita escrita]
    Quorum -->|nao| Reject[recusa / read-only / erro controlado]
```

**Por que escolher CP**: e melhor negar temporariamente do que confirmar um estado errado.

Use quando uma resposta errada e pior do que indisponibilidade parcial:

- vender o ultimo item duas vezes
- autorizar acesso indevido
- debitar saldo incorretamente
- confirmar pagamento em ordem errada

### Escolha AP

No modelo AP, as replicas continuam aceitando operacoes mesmo sem falar entre si. Depois, quando a rede volta, o sistema tenta reconciliar.

```mermaid
flowchart LR
    Partition[Partition] --> AcceptA[Replica A aceita escrita]
    Partition --> AcceptB[Replica B aceita escrita]
    AcceptA --> Divergence[Estados divergentes]
    AcceptB --> Divergence
    Divergence --> Reconcile[Reconciliacao posterior]
```

**Por que escolher AP**: e melhor responder agora e corrigir depois do que deixar a experiencia indisponivel.

Use quando atraso ou divergencia temporaria e aceitavel:

- feed social
- curtidas
- busca
- recomendacoes
- analytics
- cache
- views derivadas

Tabela pratica:

| Dominio | Escolha comum | Por que |
|---|---|---|
| pagamento | CP | duplicidade ou ordem errada custa dinheiro |
| estoque do ultimo item | CP | vender mais do que existe gera compensacao cara |
| feed social | AP | atraso pequeno e aceitavel |
| busca | AP | indice atrasado e aceitavel |
| permissao de acesso | CP | acesso indevido e falha de seguranca |

### O que CAP nao esta dizendo

CAP nao diz que voce precisa escolher "C, A ou P" para o sistema inteiro. Isso e uma simplificacao ruim.

Em sistemas reais:

- a escolha costuma ser **por operacao**, nao por empresa inteira
- o mesmo produto pode usar CP para pagamento e AP para feed
- "eventual consistency" nao significa "qualquer bagunca"; precisa convergir
- "available" nao significa "sem latencia"; significa conseguir responder apesar da partition
- fora de partition, voce ainda tem trade-offs de latencia, custo e complexidade, mas isso ja e PACELC, nao CAP puro

### Pergunta certa de design

Nao pergunte: "meu sistema e CP ou AP?"

Pergunte:

| Pergunta | Se a resposta for sim | Tendencia |
|---|---|---|
| Confirmar errado causa perda financeira, seguranca ou violacao legal? | prefira recusar durante falha | CP |
| O usuario aceita ver dado antigo por alguns segundos? | prefira disponibilidade e convergencia | AP |
| A informacao e uma view derivada de outro source of truth? | pode recalcular/reconciliar | AP |
| A escrita define a verdade oficial do negocio? | precisa ordem e controle | CP |
| Da para compensar depois sem dano grave? | aceite eventual + reconciliacao | AP |

**Regra pratica**: use CP nos pontos de verdade do negocio. Use AP em leituras derivadas, cache, busca e experiencias que toleram atraso. O desenho maduro mistura os dois de forma consciente.

---

## Replicas e stale reads

Replicas melhoram escala de leitura e disponibilidade, mas criam uma pergunta: a replica ja recebeu a escrita?

```mermaid
flowchart LR
    App[Aplicacao] --> Primary[Primary DB]
    Primary --> ReplicaA[Read replica A]
    Primary --> ReplicaB[Read replica B]
    App --> ReplicaA
    App --> ReplicaB
```

Problema comum:

1. Usuario altera o proprio perfil.
2. Escrita vai para o primary.
3. A tela seguinte le da replica.
4. Replica ainda esta atrasada.
5. Usuario ve o valor antigo e acha que nao salvou.

Mitigacoes simples:

- depois de escrever, ler do primary por alguns segundos para aquele usuario
- usar sticky read/session consistency
- mostrar estado otimista no cliente
- medir replication lag
- nao usar replica para fluxos que precisam de read-after-write

**Pergunta de design**: depois de uma escrita, quem precisa ver o valor novo imediatamente?

---

## Idempotencia: defesa contra retry perigoso

Idempotencia significa que **executar a mesma operacao mais de uma vez produz o mesmo resultado final**.

Isso e diferente de "nao fazer retry". Em sistemas reais, retry acontece por varios motivos:

- o cliente perdeu a conexao
- o gateway deu timeout
- o worker caiu depois de processar
- a fila entregou a mesma mensagem de novo
- o load balancer trocou a conexao

O problema nao e repetir uma leitura. Repetir `GET /pedido/123` normalmente nao muda nada. O problema e repetir uma operacao que muda estado: cobrar, criar pedido, reservar estoque, transferir saldo.

Exemplo de falha:

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant Payment

    Client->>API: POST /charge
    API->>Payment: cobrar
    Payment-->>API: cobrado
    API--xClient: timeout
    Client->>API: retry POST /charge
    API->>Payment: cobrar de novo
```

O cliente nao sabe se a primeira cobranca falhou ou se apenas a resposta se perdeu. Se ele tentar de novo sem protecao, pode cobrar duas vezes.

### Solucao: idempotency key

Uma idempotency key e um identificador unico gerado pelo cliente para uma tentativa logica de operacao. O servidor guarda o resultado associado a essa key.

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant Store
    participant Payment

    Client->>API: POST /charge Idempotency-Key=abc
    API->>Store: key abc existe?
    Store-->>API: nao
    API->>Payment: cobrar
    Payment-->>API: sucesso
    API->>Store: salvar resultado para abc
    API-->>Client: sucesso
    Client->>API: retry com key abc
    API->>Store: key abc existe?
    Store-->>API: retornar resultado anterior
```

**Por que isso importa**: se o cliente, gateway ou worker repetir a request, o sistema retorna o mesmo resultado em vez de executar a acao duas vezes.

### Design basico

```mermaid
flowchart LR
    Request[Request com Idempotency-Key] --> Check{Key existe?}
    Check -->|sim| Previous[Retorna resultado salvo]
    Check -->|nao| Lock[Reserva key / lock]
    Lock --> Execute[Executa operacao]
    Execute --> Save[Salva resultado]
    Save --> Response[Retorna resposta]
```

Detalhes que importam:

- a key deve representar uma operacao logica, nao uma request qualquer
- o servidor precisa salvar status e resposta, nao apenas "ja vi essa key"
- duas requests simultaneas com a mesma key precisam ser serializadas ou bloqueadas
- o TTL da key deve cobrir a janela maxima de retry
- se o payload mudar para a mesma key, o servidor deve rejeitar ou tratar como erro

Use idempotencia em:

- pagamento
- criacao de pedido
- reserva de estoque
- transferencia
- envio de mensagem critica
- processamento de eventos at-least-once

**Erro comum**: achar que idempotencia e apenas "deduplicar por request_id". Deduplicacao remove repeticoes observadas. Idempotencia define o contrato: repetir a mesma intencao retorna o mesmo resultado e nao duplica efeito.

---

## Transacao, saga e compensacao

Esta decisao responde uma pergunta: **a mudanca de estado acontece em uma unica fronteira transacional ou atravessa varios servicos?**

### Quando transacao simples basta

Use uma transacao local quando tudo acontece no mesmo banco e precisa ser atomico.

```text
BEGIN
  cria pedido
  debita estoque
  registra pagamento pendente
COMMIT
```

**Por que faz sentido**: uma unica fronteira transacional e simples, forte e facil de auditar. Ou tudo confirma, ou nada confirma.

```mermaid
flowchart LR
    API[API] --> DB[(Mesmo banco)]
    DB --> Order[Criar pedido]
    DB --> Stock[Debitar estoque]
    DB --> Payment[Registrar pagamento pendente]
```

Use transacao local quando:

- os dados estao no mesmo banco
- a duracao da operacao e curta
- voce precisa de atomicidade real
- rollback simples resolve a falha

Evite transacao longa para esperar usuario, chamada externa, webhook ou servico de pagamento. Transacao nao deve ficar aberta esperando o mundo.

### Quando saga entra

Saga entra quando o fluxo atravessa varios servicos ou bancos.

```mermaid
flowchart LR
    Order[Criar pedido] --> Stock[Reservar estoque]
    Stock --> Payment[Autorizar pagamento]
    Payment --> Confirm[Confirmar pedido]
    Payment -->|falha| Release[Compensar: liberar estoque]
```

**Por que faz sentido**: nao tenta manter uma transacao distribuida longa entre servicos. Cada etapa confirma localmente e, se algo falhar, executa compensacao.

Exemplo de estados:

| Etapa | Estado criado | Compensacao se falhar depois |
|---|---|---|
| criar pedido | `PENDING` | cancelar pedido |
| reservar estoque | `RESERVED` | liberar estoque |
| autorizar pagamento | `AUTHORIZED` | cancelar autorizacao |
| confirmar pedido | `CONFIRMED` | abrir reconciliacao se confirmacao parcial |

**Custo**: voce precisa desenhar estados intermediarios, compensacoes, timeout e reconciliacao.

### Duas formas comuns

| Modelo | Como funciona | Quando usar |
|---|---|---|
| **Orquestrada** | um coordenador chama cada etapa | fluxo de negocio claro e centralizado |
| **Coreografada** | eventos disparam proximas etapas | times independentes e fluxo mais distribuido |

Para visao macro, prefira entender a ideia: saga nao garante "tudo junto agora"; ela garante progresso controlado, compensacao e reconciliacao.

**Regra pratica**: se tudo cabe em um banco, prefira transacao local. Se atravessa servicos, pense em saga e compensacao. Se a compensacao nao e possivel, talvez voce precise redesenhar o fluxo para reservar/autorizar antes de confirmar.

---

## Modelagem macro: access patterns first

Access pattern e a forma concreta como o produto le e escreve dados. Nao e "temos usuarios e pedidos"; e "listar os ultimos 20 pedidos de um usuario ordenados por data".

Nao comece pelo diagrama ER. Comece pelas perguntas que o sistema precisa responder em producao:

- quem consulta?
- por qual chave?
- com qual filtro?
- com qual ordenacao?
- com qual volume?
- com qual latencia alvo?
- com que consistencia?

Exemplo de e-commerce:

| Access pattern | Implicacao de modelo | Por que |
|---|---|---|
| buscar produto por categoria | indice/visao por categoria | evita scan em todos os produtos |
| listar pedidos de um usuario por data | chave `user_id + created_at` | atende a tela principal de historico |
| encontrar pedido por id | chave direta por `order_id` | lookup pontual deve ser barato |
| calcular ranking de produto | visao/materializacao separada | ranking e agregacao, nao transacao principal |
| auditar pagamento | log/ledger append-only | auditoria precisa preservar historico |

**Por que isso importa**: um modelo bonito que nao atende as queries reais vira problema de performance. Em bancos distribuidos, query errada vira scan caro, hot partition ou indice impossivel.

### Exemplo de erro

Modelo inicial:

```text
orders(order_id, user_id, status, created_at, total)
```

Parece bom. Mas a tela principal precisa:

```text
listar pedidos do usuario 123 dos ultimos 90 dias, ordenados do mais novo para o mais antigo
```

Se o banco nao tem acesso eficiente por `user_id + created_at`, a aplicacao pode acabar fazendo scan por data, filtrando na aplicacao ou criando indice tarde demais.

**Regra pratica**: antes de escolher banco, liste as 5 queries mais importantes. O modelo deve nascer dessas queries.

---

## SQL vs NoSQL em alto nivel

Essa decisao nao e "qual banco e melhor?". A pergunta correta e: **qual contrato de dados o dominio precisa agora?**

| Use SQL quando | Use NoSQL quando |
|---|---|
| precisa de transacao forte | precisa de escala horizontal previsivel |
| relacoes importam | access patterns sao bem conhecidos |
| consultas mudam com frequencia | consultas sao simples e repetitivas |
| consistencia e integridade sao prioridade | baixa latencia e volume sao prioridade |
| equipe conhece bem modelagem relacional | voce aceita modelar por query |

### Exemplo pratico

Para um checkout inicial:

```text
usuarios -> pedidos -> pagamentos -> itens do pedido
```

SQL costuma ser melhor porque:

- relacoes importam
- transacao local ajuda
- queries ainda podem mudar
- integridade e auditoria sao importantes

Para uma tabela de eventos de tracking em altissimo volume:

```text
eventos por device_id + timestamp
```

NoSQL/time-series pode fazer mais sentido porque:

- access pattern e previsivel
- escrita e massiva
- consulta e por chave/tempo
- joins nao sao importantes

Erros comuns:

- usar NoSQL para fugir de modelagem
- usar SQL com joins enormes em caminho critico de alta escala
- escolher banco por moda, nao por access pattern
- ignorar consistencia necessaria do dominio
- assumir que NoSQL nao tem schema; ele tem schema implicito no codigo e nas queries

### Perguntas de decisao

| Pergunta | Tende para |
|---|---|
| preciso mudar consultas com frequencia? | SQL |
| preciso de transacao entre varias tabelas? | SQL |
| minha query principal e sempre por chave conhecida? | NoSQL |
| volume de escrita e enorme e relacoes sao simples? | NoSQL |
| preciso de joins complexos/ad hoc? | SQL |
| aceito duplicar dados para ler rapido? | NoSQL |

**Regra pratica**: para MVP e dominio incerto, SQL costuma ser a escolha mais segura. NoSQL entra quando escala, latencia ou padrao de acesso justificam o custo de modelar por query.

---

## Partition key e hot partition

Partition key define como dados e carga sao distribuidos.

Boa partition key:

- distribui escrita e leitura
- evita concentrar trafego em poucas chaves
- combina com o access pattern principal
- permite crescimento sem mover tudo manualmente

Exemplos:

| Chave | Problema |
|---|---|
| `country_code` | poucos paises concentram quase toda a carga |
| `created_at` | writes recentes caem sempre na mesma faixa |
| `tenant_id` | um tenant grande pode dominar uma partition |
| `user_id` | bom para dados por usuario, ruim para consultas globais |

```mermaid
flowchart LR
    Requests[Requests] --> Key{Partition key}
    Key --> Hot[Uma partition quente]
    Key --> Balanced[Carga distribuida]
    Hot --> Throttle[Throttle / p99 alto]
    Balanced --> Stable[Latencia estavel]
```

Sinais de hot partition:

- p99 alto em algumas chaves
- throttling em uma partition
- CPU/IO desigual entre shards
- usuario ou tenant especifico degradando todo o sistema

Mitigacoes:

- adicionar componente de espalhamento na chave
- sharding por tenant grande
- separar workloads de leitura e escrita
- materializar visoes diferentes
- aplicar rate limit por tenant/chave

---

## Indices sem mergulhar no detalhe

Indice e uma aposta: voce paga escrita e storage para ganhar leitura.

Use indice quando:

- query e frequente
- seletividade e boa
- esta no caminho critico
- sem indice a query faz scan caro

Evite criar indice para toda coluna. Cada indice aumenta custo de escrita, storage e manutencao.

**Pergunta pratica**: esta query existe no produto ou so parece util? Se existe, qual QPS, latencia alvo e cardinalidade?

---

## Tabela de decisao rapida

| Pergunta | Se sim | Se nao |
|---|---|---|
| erro causa dinheiro/permissao/estoque errado? | consistencia forte | eventual pode servir |
| operacao pode repetir por retry? | idempotency key | retry simples pode bastar |
| usuario precisa ler a propria escrita agora? | leia do primary ou garanta session consistency | replica eventual pode servir |
| fluxo cruza varios servicos? | saga/compensacao | transacao local |
| queries sao incertas e relacionais? | SQL | NoSQL so se access patterns estiverem claros |
| uma chave concentra carga? | redesenhe partition key | continue medindo distribuicao |

---

## Anti-patterns e armadilhas

- exigir consistencia forte em tudo e depois reclamar de latencia
- aceitar consistencia eventual em pagamento, estoque critico ou permissao
- fazer retry sem idempotency key
- ler de replica logo depois de escrever e chamar isso de bug do frontend
- escolher NoSQL antes de conhecer access patterns
- usar partition key de baixa cardinalidade
- criar CQRS/event sourcing antes de ter problema real
- resolver divergencia manualmente sem trilha de auditoria

---

## Labs

Use os labs para observar o trade-off principal: escrita forte tende a ser mais lenta, escrita eventual tende a aceitar leitura antiga.

### Como rodar

```bash
# Terminal 1: strong consistency
python labs/lab_02_strong_consistency.py

# Terminal 2: eventual consistency
python labs/lab_02_eventual_consistency.py

# Terminal 3: comparacao
python labs/lab_02_comparacao.py
```

### O que observar

- latencia de escrita forte
- chance de stale read no modelo eventual
- comportamento de retry
- onde idempotencia seria necessaria
- qual dado aceitaria atraso e qual nao aceitaria

Se nao puder rodar o lab, use as evidencias prontas em
[`exercicios/evidencias/desafio_02_resultados_exemplo.md`](../exercicios/evidencias/desafio_02_resultados_exemplo.md).

### Desafio da fase

Depois de rodar os labs ou analisar as evidencias prontas, faca o
[Desafio 02 - Diagnostico de Inconsistencia](../exercicios/desafio_02_diagnostico.md).

Use o template em [`exercicios/resposta_desafio_02_template.md`](../exercicios/resposta_desafio_02_template.md)
e avalie com a rubrica em [`exercicios/desafio_02_rubrica.md`](../exercicios/desafio_02_rubrica.md).

---

## Aprofundamento opcional

Estude estes temas depois que a visao macro estiver clara:

| Tema | Motivo para estudar depois |
|---|---|
| isolation levels completos | quando precisar diagnosticar anomalias reais em SQL |
| MVCC e VACUUM | quando operar PostgreSQL/MySQL em producao |
| Merkle tree, read repair, hinted handoff | quando estudar bancos AP/leaderless |
| 2PC | quando estudar transacoes distribuidas formais |
| CQRS | quando leitura e escrita exigirem modelos muito diferentes |
| Event sourcing | quando auditoria/event replay forem requisito forte |
| RAID/IOPS/storage types | quando desenhar storage fisico ou escolher classe de storage |
| IDs globais | quando ordenacao/distribuicao de chave virar problema |

---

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

---

## Checklist de Competencia

Antes de avancar para a Fase 3, voce deve saber responder:

- [ ] Quando voce exige consistencia forte e quando aceita consistencia eventual?
- [ ] O que e stale read e como replication lag causa esse comportamento?
- [ ] Como idempotency key evita cobranca ou pedido duplicado em caso de retry?
- [ ] Quando usar transacao local e quando usar saga com compensacao?
- [ ] Por que access pattern deve vir antes do modelo de dados?
- [ ] Quando SQL e a escolha mais segura e quando NoSQL passa a fazer sentido?
- [ ] O que faz uma partition key ser ruim? Cite um exemplo de hot partition.
- [ ] Que metrica ou evidencia mostraria que uma replica esta atrasada?
- [ ] O que os cases Spanner e DynamoDB Global Tables ensinam sobre escolher consistencia pelo dominio?

Se alguma resposta for vaga, releia a secao correspondente e volte aos exemplos.

---

**Proximo**: [Fase 3 - Disponibilidade, Confiabilidade e Tolerancia a Falhas](../fase-03-disponibilidade-confiabilidade-tolerancia-falhas/README.md) - Disponibilidade, tolerancia a falhas e mecanismos de protecao
