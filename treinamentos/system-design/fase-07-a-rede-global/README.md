# Fase 7: A Rede Global

> **Pergunta Gatilho:** Como a Netflix consegue fazer um filme de 2h comecar a rodar
> em 2 segundos para um usuario no Brasil, se os servidores estao nos EUA?

---

## A Analogia Feynman: A Banca de Revistas

Imagine que voce publica uma revista em Sao Paulo (o **servidor de origem**).

Se todo leitor do Brasil inteiro tiver que ir ate Sao Paulo pra comprar a revista,
vai ter fila, vai demorar, e o leitor de Manaus vai desistir antes de chegar.

Agora imagine que voce distribui copias da revista para **bancas de jornal** em cada
cidade do Brasil. O leitor de Manaus vai na banca da esquina e pega a revista em
2 minutos.

```
SEM CDN (Todo mundo vai no deposito central)

          Manaus --------+
          Recife --------+----> [ Deposito SP ] (sobrecarregado!)
          Porto Alegre --+     (origem unica)
          Belem ---------+

          Latencia: 200-500ms | Servidor sobrecarregado


COM CDN (Bancas locais em cada cidade)

          Manaus ------> [ Banca Manaus ]
          Recife ------> [ Banca Recife ]     <---- [ Deposito SP ]
          Porto Alegre > [ Banca POA   ]              (origem)
          Belem -------> [ Banca Belem ]

          Latencia: 5-20ms | Servidor de origem tranquilo
```

**Feynman diria:** *"Se voce pode colocar uma copia perto do leitor, por que
faria ele atravessar o pais inteiro?"*

Agora, a banca pode funcionar de dois jeitos:
- **Push CDN:** O deposito MANDA as revistas pra todas as bancas ANTES de alguem pedir
  (bom pra conteudo popular, tipo revista semanal)
- **Pull CDN:** A banca so encomenda a revista quando alguem pede pela primeira vez
  (bom pra conteudo raro, tipo revista de nicho)

E o **cache** e exatamente a prateleira da banca -- guarda as copias mais pedidas
na frente, e joga fora as que ninguem compra.

---

## Conceito Core: CDNs, Redis e Cache no Mundo Real

### 1. Content Delivery Networks (CDNs)

Uma CDN e uma rede de servidores distribuidos pelo mundo que armazena copias
do conteudo perto dos usuarios finais.

#### Push CDN vs Pull CDN

```
PUSH CDN                                    PULL CDN
(Conteudo pre-distribuido)                  (Conteudo cacheado sob demanda)

+--------+    push     +---------+          +--------+   1. request   +---------+
| Origem |------------>| Edge SP |          | Origem |<--------------| Edge SP |
|        |------------>| Edge RJ |          |        |               |         |
|        |------------>| Edge BH |          |        |--2. resposta->|  salva  |
+--------+             +---------+          +--------+               | no cache|
                                                                     +---------+
Quando usar:                                Quando usar:
- Video streaming (Netflix, Disney+)        - Sites de noticias
- Assets estaticos que SABEMOS              - E-commerce (milhoes de produtos,
  que serao acessados                         nem todos populares)
- Conteudo popular e previsivel             - APIs com respostas cacheaveeis
```

| Caracteristica      | Push CDN                        | Pull CDN                           |
|----------------------|---------------------------------|------------------------------------|
| Quando cacheia       | Antes do request                | No primeiro request                |
| Custo de storage     | Alto (tudo replicado)           | Baixo (so o que foi pedido)        |
| Primeiro acesso      | Rapido (ja esta la)             | Lento (precisa buscar na origem)   |
| Ideal para           | Conteudo popular e previsivel   | Conteudo de cauda longa            |
| Invalidacao          | Voce controla                   | TTL ou purge manual                |

#### Tecnicas Avancadas de CDN

**Content Fragmentation (Fragmentacao de Conteudo):**
Em vez de cachear uma pagina inteira, quebra em pedacos. Assim, se so o preco muda,
invalida so o fragmento do preco.

**Edge Side Includes (ESI):**
O edge server monta a pagina final combinando fragmentos cacheados com fragmentos
dinamicos buscados na origem.

```
+------------------------------------------+
|  Pagina montada no Edge (ESI)            |
|                                          |
|  [ Header - cacheado 24h ]              |
|  [ Menu   - cacheado 1h  ]              |
|  [ Preco  - buscado na origem em tempo  |
|             real via ESI include ]       |
|  [ Footer - cacheado 24h ]              |
+------------------------------------------+
```

**Personalizacao de Conteudo:**
O edge identifica o usuario (cookie, geolocation) e serve conteudo personalizado
sem ir ate a origem.

**Arquitetura Multitier:**

```
                         +----------------+
                         |   Origem       |
                         | (seu servidor) |
                         +-------+--------+
                                 |
                    +------------+------------+
                    |                         |
              +-----+------+          +------+-----+
              | Mid-tier   |          | Mid-tier   |
              | Cache (SP) |          | Cache (US) |
              +-----+------+          +------+-----+
                    |                         |
              +-----+-----+           +------+-----+
              |           |           |            |
         +----+---+  +----+---+  +---+----+  +----+---+
         |Edge RJ |  |Edge BH |  |Edge NY |  |Edge LA |
         +--------+  +--------+  +--------+  +--------+
```

**DNS Redirection:**
O DNS resolve o dominio para o IP do edge server mais proximo do usuario
baseado em geolocation.

```
1. Usuario em Manaus pede: cdn.meusite.com
2. DNS resolve para: 177.x.x.x (edge Manaus)
3. Usuario em Tokyo pede: cdn.meusite.com
4. DNS resolve para: 103.x.x.x (edge Tokyo)
```

**Client Multiplexing:**
Multiplas conexoes do cliente sao multiplexadas em uma unica conexao
entre o edge e a origem, reduzindo overhead de TCP handshake.

#### Consistencia de Conteudo em CDNs

O maior desafio de CDN: **como garantir que o edge serve conteudo atualizado?**

| Estrategia         | Como funciona                                           | Trade-off                          |
|--------------------|---------------------------------------------------------|------------------------------------|
| Periodic Polling   | Edge pergunta a origem "mudou?" de tempos em tempos     | Simples, mas desperica bandwidth   |
| TTL (Time to Live) | Conteudo expira apos N segundos, edge busca de novo     | Simples, pode servir conteudo stale|
| Leases             | Origem concede "aluguel" do conteudo por tempo limitado | Mais controle, mais complexidade   |

```
TTL (Time to Live):
   Edge cacheia o conteudo com TTL=60s
   |-------- 60 segundos ---------|
   [conteudo valido]              [expira] --> busca na origem

Lease (Aluguel):
   Origem diz: "voce pode usar esse conteudo por 30s"
   Se o conteudo muda ANTES dos 30s, a origem AVISA o edge
   (mais preciso, mas exige comunicacao ativa)
```

#### AWS CloudFront

O CloudFront e a CDN da AWS. Tem **600+ pontos de presenca** no mundo.

```
+------------------+     +------------------+     +-----------------+
|  S3 Bucket       |     |  CloudFront      |     |  Usuario        |
|  (Origem)        |<----|  (Edge Location)  |<----|  (Browser)      |
|  - index.html    |     |  - Cache          |     |  GET /index.html|
|  - style.css     |     |  - SSL/TLS        |     |                 |
|  - video.mp4     |     |  - Compressao     |     |                 |
+------------------+     +------------------+     +-----------------+
```

Principais features:
- **Origins:** S3, EC2, ALB, qualquer HTTP server
- **Behaviors:** regras por path (/api/* vai pra ALB, /* vai pra S3)
- **Cache policies:** TTL customizavel por tipo de conteudo
- **Lambda@Edge:** codigo rodando no edge (personalizacao, A/B testing)
- **Origin Shield:** camada extra de cache entre edges e origem

---

### 1.5 Multi-Region de Verdade: Alem da CDN

CDN resolve **latencia de leitura** e reduz carga na origem.
Ela NAO resolve, sozinha:
- escrita em multiplas regioes
- ownership de dados
- failover de banco
- conflitos entre regioes
- read-after-write para operacoes criticas

Staff-level design comeca com esta pergunta:

> "Estou distribuindo cache pelo mundo ou estou distribuindo o sistema de negocio?"

Se a resposta for "sistema de negocio", voce precisa decidir:

1. Onde as escritas acontecem?
2. Quais dados podem ficar stale?
3. O que acontece quando uma regiao inteira cai?
4. Quem resolve conflito se duas regioes alterarem o mesmo dado?

#### Active-Passive vs Active-Active

Esses nomes parecem simples, mas a decisao muda o sistema inteiro.

| Modelo | Como funciona | Quando usar | Vantagem | Custo/Risco |
|---|---|---|---|---|
| Active-Passive | Uma regiao principal escreve; outra fica pronta para assumir | Fluxos criticos com forte controle de consistencia | Mais simples de operar e raciocinar | Failover mais lento, capacidade ociosa |
| Active-Active | Mais de uma regiao recebe trafego e escritas | Produto exige baixa latencia de escrita global e tolera reconciliacao | Melhor latencia local, maior continuidade regional | Conflitos, reconciliação, mais complexidade operacional |

**Regra pratica de Staff:**
- comece em `active-passive` se a invariavel de negocio e critica
- so aceite `active-active` quando o ganho de negocio pagar o imposto de reconciliacao

Exemplos:
- **Pagamentos**: quase sempre active-passive ou single-writer por dominio
- **Perfil de usuario**: pode aceitar active-active com controle de versao
- **Catalogo**: leitura global, escrita concentrada, propagacao async
- **Carrinho**: depende do negocio; muitas vezes local-write + merge simples basta

#### Write Ownership e Data Locality

O erro classico e deixar "qualquer regiao escrever qualquer coisa".
Isso parece flexivel, mas vira caos durante falha e reconciliacao.

Modelos comuns:

| Modelo | Ideia | Melhor para | Risco |
|---|---|---|---|
| Single writer global | Uma regiao e dona da escrita | Pedidos, estoque, pagamentos | Latencia maior para usuarios distantes |
| Home region por tenant | Cada tenant tem regiao principal | SaaS multi-tenant, residencia de dados | Migracao de tenant e mais dificil |
| Home region por entidade | Usuario/pedido tem "regiao dona" | Sistemas globais com localidade clara | Roteamento e ownership mais complexos |
| Local write em qualquer regiao | Escreve perto do usuario e reconcilia depois | Dados tolerantes a conflito | Muito facil quebrar consistencia |

**Principio importante:** quanto mais caro o erro de negocio, menor deve ser a superficie de escrita.

#### Replicacao e Replication Lag

Replicar nao e so "copiar dado". E decidir o que o usuario vai perceber enquanto a copia nao chegou.

| Estrategia | Como funciona | Ganho | Perda |
|---|---|---|---|
| Sync cross-region | Espera confirmacao remota antes de responder | Consistencia forte | Latencia alta, disponibilidade menor |
| Async cross-region | Responde local e replica depois | Latencia menor | Leitura stale, failover com lag |
| Quorum | Exige maioria para confirmar | Bom equilibrio em alguns cenarios | Mais coordenacao, nao elimina latencia |
| Event stream + materializacao | Replica via eventos | Flexivel e desacoplado | Mais moving parts, consistencia eventual |

Ao documentar uma arquitetura multi-region, voce precisa escrever explicitamente:
- lag esperado p50/p95/p99
- quais leituras aceitam stale
- quais fluxos fazem read no primary apos write
- qual RPO e aceitavel por dado

#### Read-After-Write na Pratica

Uma das perguntas mais importantes em entrevista:

> "Depois que o usuario escreve, o que ele espera ver no proximo read?"

Nem todo dado exige a mesma garantia:

| Tipo de leitura | Exemplo | Garantia adequada |
|---|---|---|
| Confirmacao critica | pedido criado, endereco salvo, senha alterada | Read-after-write forte ou roteamento para writer |
| Monotonic read | feed ou lista que nao deve "andar para tras" | Afinidade de sessao / versao |
| Eventual | likes, analytics, recomendacao | Pode propagar em segundos |

Tecnicas uteis:
- sticky read para o writer por alguns segundos
- session token com versao/tempo da ultima escrita
- fallback de leitura para a regiao primaria
- UI explicita: "atualizacao em processamento"

#### O Que Acontece Num Failover Regional

"Regiao B assume" e uma resposta fraca. O que importa e a sequencia real.

Quando uma regiao inteira falha, normalmente acontece isto:

1. o roteamento global move trafego
2. compute sobe ou escala na regiao secundaria
3. caches estao frios
4. replicas podem estar atrasadas
5. alguns servicos podem entrar em modo degradado
6. certas escritas precisam ser bloqueadas ate o writer estar seguro

Tabela que um Staff engineer deveria produzir:

| Componente | Estado normal | Durante failover | Impacto no usuario |
|---|---|---|---|
| Catalogo | replica local + cache | cache stale + replica | preco pode atrasar alguns segundos |
| Checkout | writer principal | bloqueado ou enfileirado ate promocao | compra pode atrasar |
| Carrinho | store regional | fallback de sessao ou merge posterior | itens recentes podem atrasar |
| Analytics | pipeline async | pausado | dashboard atrasado |

Se a resposta for "tudo continua normal", quase sempre o design esta mentindo.

#### Resolucao de Conflitos

Se duas regioes podem escrever o mesmo registro, voce precisa definir a regra ANTES do incidente.

Padroes comuns:

| Estrategia | Quando serve | Risco |
|---|---|---|
| Last write wins | Campos pouco criticos | Perde atualizacao silenciosamente |
| Version check / optimistic locking | Perfil, configuracao, documentos | Gera retry/rejeicao para writer stale |
| Merge por campo | Campos independentes | Complexidade de merge sobe rapido |
| CRDT / merge comutativo | Contadores, presencia, colaboracao | Nem sempre combina com dominio |
| Reconciliacao manual | Casos raros e de alto valor | Custo operacional e atraso |

**Regra:** se voce nao consegue explicar a reconciliacao em duas frases claras, ainda nao deveria escolher active-active write.

---

### 2. Solucoes de Cache Open Source

#### Memcached: O Cache Simples e Brutal

Memcached e um cache **key-value em memoria**, puro e simples.
Nao tem estrutura de dados fancy, nao tem persistencia, nao tem replicacao.
Mas faz UMA coisa muito bem: cachear strings rapido pra caramba.

**Caracteristicas:**
- **Simples:** so GET, SET, DELETE
- **Multithreaded:** aproveita todos os cores da maquina
- **Escalabilidade horizontal:** consistent hashing distribui chaves entre nos
- **Slab allocation:** memoria pre-alocada em slabs pra evitar fragmentacao
- **LRU (Least Recently Used):** quando a memoria enche, remove o item menos acessado

```
Slab Allocation (como o Memcached organiza memoria):

+------ Slab Class 1 (64 bytes) ------+
| [item] [item] [item] [item] [item]  |
+--------------------------------------+

+------ Slab Class 2 (128 bytes) -----+
| [item]   [item]   [item]   [item]   |
+--------------------------------------+

+------ Slab Class 3 (256 bytes) -----+
| [item]      [item]      [item]      |
+--------------------------------------+

Cada item vai pro slab que melhor encaixa seu tamanho.
Evita fragmentacao de memoria que malloc/free causaria.
```

**Padrao Cache-Aside com Memcached:**

```
1. App pede dado          2. Cache MISS             3. App busca no DB
   ao Memcached              (nao tem)                 e grava no cache
+-----+    GET     +-------+              +-----+    SET     +-------+
| App |----------->| Memc. |              | App |----------->| Memc. |
|     |<-----------| MISS! |              |     |            | salvo |
+-----+            +-------+              +-----+            +-------+
                                             |
                                          +--+--+
                                          | DB  |
                                          +-----+

4. Proximo request: Cache HIT (rapido!)
+-----+    GET     +-------+
| App |----------->| Memc. |
|     |<-----------| HIT!  |  <-- resposta em <1ms
+-----+  (valor)   +-------+
```

#### Redis: O Canivete Suico do Cache

Redis e muito mais que um cache. E um **data structure server** em memoria.
Suporta strings, listas, sets, hashes, sorted sets, streams, e mais.

**Estruturas de Dados do Redis:**

```
STRINGS (o basico)
  SET usuario:123:nome "Joao"
  GET usuario:123:nome  --> "Joao"
  INCR pagina:home:views --> 1, 2, 3, 4...

LISTS (filas e pilhas)
  LPUSH fila:emails "email1" "email2"
  RPOP fila:emails --> "email1"
  Uso: filas de tarefas, timelines

SETS (conjuntos unicos)
  SADD tags:post:1 "python" "redis" "cache"
  SMEMBERS tags:post:1 --> {"python", "redis", "cache"}
  SINTER tags:post:1 tags:post:2 --> tags em comum
  Uso: tags, amigos em comum, deduplicacao

HASHES (objetos)
  HSET usuario:123 nome "Joao" idade 30 cidade "SP"
  HGET usuario:123 nome --> "Joao"
  HGETALL usuario:123 --> {nome: "Joao", idade: 30, cidade: "SP"}
  Uso: sessoes, perfis, configuracoes

SORTED SETS (ranking)
  ZADD leaderboard 100 "jogador1" 200 "jogador2" 150 "jogador3"
  ZREVRANGE leaderboard 0 2 --> ["jogador2", "jogador3", "jogador1"]
  ZRANK leaderboard "jogador1" --> posicao no ranking
  Uso: leaderboards, feeds ordenados por relevancia
```

**Persistencia: RDB vs AOF**

```
RDB (Snapshots periodicos)               AOF (Append-Only File / Write-Ahead Log)

Salva o estado inteiro do Redis           Registra CADA operacao de escrita
em intervalos regulares                   num arquivo sequencial

+-------+    a cada 5min    +------+     +-------+   cada escrita   +------+
| Redis |------------------>| .rdb |     | Redis |----------------->| .aof |
| (RAM) |                   | file |     | (RAM) |                  | file |
+-------+                   +------+     +-------+                  +------+

Vantagens:                               Vantagens:
- Arquivo compacto                        - Perda minima de dados
- Otimo pra backups                       - Pode reconstruir o estado
- Rapido pra restaurar                      completo do zero

Desvantagens:                            Desvantagens:
- Perde dados entre snapshots             - Arquivo maior
  (ate 5 minutos de dados)                - Restauracao mais lenta
- Fork pesado em datasets grandes         - I/O mais intenso
```

| Criterio           | RDB                    | AOF                          |
|--------------------|------------------------|------------------------------|
| Perda de dados     | Ate minutos            | Ate 1 segundo (fsync=always) |
| Tamanho do arquivo | Compacto               | Grande (pode reescrever)     |
| Velocidade restore | Rapido                 | Lento                        |
| Impacto em prod    | Fork pesado            | I/O constante                |
| Recomendacao       | Backup + disaster rec  | Durabilidade maxima          |

**Na pratica:** use os dois juntos. RDB pra backups rapidos, AOF pra nao perder dados.

#### Arquiteturas de Deploy do Redis

**1. Single Instance (desenvolvimento)**

```
+--------+         +---------+
| App    |-------->| Redis   |
|        |         | (unico) |
+--------+         +---------+

Problema: SPOF (Single Point of Failure)
Se o Redis cair, tudo para.
```

**2. Redis HA (Alta Disponibilidade com Replica)**

```
+--------+         +---------+     replicacao     +---------+
| App    |-------->| Redis   |------------------->| Redis   |
|        |         | PRIMARY |                    | REPLICA |
+--------+         +---------+                    +---------+
   |                                                  ^
   |              (se o primary cair,                  |
   +--------------  promove a replica) ---------------+

Problema: failover MANUAL. Alguem tem que promover a replica.
```

**3. Redis Sentinel (failover automatico)**

```
              +-------------+
              | Sentinel 1  |
              +------+------+
                     |
+-------------+      |      +-------------+
| Sentinel 2  |------+------| Sentinel 3  |
+-------------+             +-------------+
       |                          |
       |    monitoram             |
       v                          v
+---------+     replicacao     +---------+
| Redis   |------------------>| Redis   |
| PRIMARY |                   | REPLICA |
+---------+                   +---------+

Os Sentinels monitoram o primary.
Se ele cair, AUTOMATICAMENTE promovem a replica.
Quorum: maioria dos sentinels precisa concordar que o primary morreu.
Minimo: 3 sentinels (pra ter quorum de 2).
```

**4. Redis Cluster (escalabilidade horizontal)**

```
+------------------------------------------------------------------+
|                       Redis Cluster                              |
|                                                                  |
|  +----------+         +----------+         +----------+          |
|  | Node A   |         | Node B   |         | Node C   |          |
|  | slots    |         | slots    |         | slots    |          |
|  | 0-5460   |         | 5461-10922|        | 10923-16383|        |
|  +----+-----+         +----+-----+         +----+-----+          |
|       |                     |                    |               |
|  +----+-----+         +----+-----+         +----+-----+          |
|  | Replica  |         | Replica  |         | Replica  |          |
|  | A1       |         | B1       |         | C1       |          |
|  +----------+         +----------+         +----------+          |
+------------------------------------------------------------------+

Cada node e responsavel por um range de hash slots (total: 16384).
Chave "usuario:123" -> CRC16("usuario:123") % 16384 -> slot 7832 -> Node B

Vantagens:
- Escala horizontalmente (mais nos = mais memoria + throughput)
- Failover automatico (replicas promovidas se o primary cair)
- Sem single point of failure

Limitacoes:
- Multi-key operations so funcionam se as chaves estao no mesmo slot
- Mais complexo pra operar
```

#### Gerenciamento de Memoria do Redis

**Forking e Copy-on-Write (COW):**

Quando o Redis faz um snapshot RDB ou rewrite do AOF, ele usa `fork()`:

```
ANTES do fork:
+------------------+
| Processo Redis   |
| [pagina1] [pag2] |  <-- dados em memoria
| [pagina3] [pag4] |
+------------------+

DEPOIS do fork:
+------------------+     +------------------+
| Processo Redis   |     | Processo Filho   |
| (continua ativo) |     | (salva snapshot) |
+------------------+     +------------------+
        |                        |
        +--- ambos apontam ------+
        |    pras MESMAS paginas |
        v                        v
   [pagina1] [pag2] [pag3] [pag4]

Copy-on-Write:
Se o Redis (pai) ESCREVE na pagina2:
   [pagina1] [pag2-NOVA] [pag3] [pag4]   <-- pai usa a copia nova
              [pag2-VELHA]                 <-- filho ainda ve a original

Resultado: O filho salva um snapshot consistente
           enquanto o pai continua atendendo requests!

Risco: Se muitas paginas mudarem durante o fork,
       o uso de memoria pode DOBRAR temporariamente.
```

#### Redis vs Memcached: Quando Usar Cada Um

| Criterio                  | Redis                          | Memcached                      |
|---------------------------|--------------------------------|--------------------------------|
| Estruturas de dados       | Strings, lists, sets, hashes,  | Apenas strings (key-value)     |
|                           | sorted sets, streams, etc.     |                                |
| Persistencia              | RDB + AOF                      | Nenhuma (so memoria)           |
| Replicacao                | Sim (primary-replica)          | Nao nativo                     |
| Pub/Sub                   | Sim                            | Nao                            |
| Threading                 | Single-threaded (I/O threads   | Multithreaded                  |
|                           | a partir do Redis 6)           |                                |
| Escalabilidade horizontal | Redis Cluster                  | Consistent hashing (cliente)   |
| Memoria                   | Overhead por estrutura         | Mais eficiente (slab alloc)    |
| Caso de uso ideal         | Sessoes, filas, leaderboards,  | Cache simples de queries,      |
|                           | rate limiting, real-time        | cache de paginas, fragments    |
| Complexidade operacional  | Media-alta                     | Baixa                          |

**Regra pratica:**
- Precisa so de cache key-value simples e alta performance? **Memcached**
- Precisa de estruturas de dados, persistencia ou pub/sub? **Redis**
- Na duvida? **Redis** (faz tudo que o Memcached faz e mais)

#### AWS ElastiCache

O ElastiCache e o servico gerenciado da AWS pra Redis e Memcached.

```
+------------------+         +---------------------------+
|  Sua aplicacao   |         |  ElastiCache              |
|  (EC2, Lambda,   |-------->|  +-------+  +-------+    |
|   ECS, EKS)      |         |  | Node1 |  | Node2 |    |
+------------------+         |  | (pri) |->| (rep) |    |
                              |  +-------+  +-------+    |
                              |  Redis ou Memcached       |
                              +---------------------------+

Vantagens do gerenciado:
- Patches automaticos
- Backup automatico (Redis)
- Failover automatico (Multi-AZ)
- Monitoramento integrado (CloudWatch)
- Escala com poucos cliques
```

---

## Lab 7: Maos na Massa (70%)

### Opcao Go

Arquivos equivalentes:
- `../labs-golang/lab_07_session_store.go`
- `../labs-golang/lab_07_pubsub.go`
- `../labs-golang/lab_07_leaderboard.go`
- `../labs-golang/lab_07_rate_limiter.go`
- `../labs-golang/lab_07_mini_cdn.go`

```bash
cd treinamentos/system-design/labs-golang
go mod download
go run lab_07_session_store.go
go run lab_07_pubsub.go
go run lab_07_leaderboard.go
go run lab_07_rate_limiter.go
go run lab_07_mini_cdn.go
```

### Part A: Redis na Pratica com Docker

#### Setup: Subindo o Redis

```bash
# Subir Redis com Docker
docker run -d --name redis-lab -p 6379:6379 redis:7-alpine

# Testar conexao
docker exec -it redis-lab redis-cli ping
# Resposta: PONG
```

#### Instalando dependencias Python

```bash
pip install redis
```

#### 1. Session Storage (Armazenamento de Sessoes)

```python
"""
session_store.py - Gerenciamento de sessoes com Redis

Em vez de guardar sessoes no servidor (que nao escala),
guardamos no Redis. Qualquer instancia do app pode ler a sessao.
"""

import redis
import json
import uuid
import time


r = redis.Redis(host="localhost", port=6379, decode_responses=True)

SESSION_TTL = 1800  # 30 minutos


def criar_sessao(usuario_id: str, dados: dict) -> str:
    """Cria uma nova sessao e retorna o session_id."""
    session_id = str(uuid.uuid4())

    sessao = {
        "usuario_id": usuario_id,
        "criado_em": time.time(),
        "dados": json.dumps(dados),
    }

    # HSET salva como hash (estrutura ideal pra sessoes)
    r.hset(f"sessao:{session_id}", mapping=sessao)
    r.expire(f"sessao:{session_id}", SESSION_TTL)

    # Indice reverso: saber qual sessao pertence a qual usuario
    r.set(f"usuario_sessao:{usuario_id}", session_id, ex=SESSION_TTL)

    print(f"[+] Sessao criada: {session_id[:8]}... para usuario {usuario_id}")
    return session_id


def obter_sessao(session_id: str) -> dict | None:
    """Busca uma sessao pelo session_id."""
    sessao = r.hgetall(f"sessao:{session_id}")

    if not sessao:
        print(f"[-] Sessao {session_id[:8]}... nao encontrada ou expirada")
        return None

    # Renovar TTL a cada acesso (sliding expiration)
    r.expire(f"sessao:{session_id}", SESSION_TTL)

    print(f"[+] Sessao encontrada para usuario {sessao['usuario_id']}")
    return sessao


def destruir_sessao(session_id: str) -> None:
    """Remove uma sessao (logout)."""
    sessao = r.hgetall(f"sessao:{session_id}")

    if sessao:
        r.delete(f"sessao:{session_id}")
        r.delete(f"usuario_sessao:{sessao['usuario_id']}")
        print(f"[+] Sessao {session_id[:8]}... destruida")


# --- Teste ---
if __name__ == "__main__":
    # Simular login
    sid = criar_sessao("joao_123", {"role": "admin", "tema": "dark"})

    # Simular request autenticado
    sessao = obter_sessao(sid)
    print(f"    Dados: {sessao}")

    # Simular logout
    destruir_sessao(sid)

    # Tentar acessar sessao destruida
    obter_sessao(sid)
```

#### 2. Leaderboard com Sorted Sets

```python
"""
leaderboard.py - Ranking de jogadores com Redis Sorted Sets

Sorted Sets sao PERFEITOS pra leaderboards:
- ZADD adiciona/atualiza score em O(log N)
- ZREVRANGE retorna top N em O(log N + M)
- ZRANK retorna posicao em O(log N)
"""

import redis
import random


r = redis.Redis(host="localhost", port=6379, decode_responses=True)

LEADERBOARD_KEY = "game:leaderboard"


def adicionar_pontuacao(jogador: str, pontos: int) -> None:
    """Adiciona (ou incrementa) pontuacao de um jogador."""
    novo_score = r.zincrby(LEADERBOARD_KEY, pontos, jogador)
    posicao = r.zrevrank(LEADERBOARD_KEY, jogador)
    print(f"[+] {jogador}: +{pontos} pts (total: {int(novo_score)}, posicao: #{posicao + 1})")


def top_jogadores(n: int = 10) -> list:
    """Retorna os top N jogadores com suas pontuacoes."""
    resultado = r.zrevrange(LEADERBOARD_KEY, 0, n - 1, withscores=True)
    print(f"\n{'='*40}")
    print(f" TOP {n} JOGADORES")
    print(f"{'='*40}")
    for i, (jogador, score) in enumerate(resultado, 1):
        barra = "#" * int(score / 10)
        print(f" {i:>2}. {jogador:<15} {int(score):>6} pts  {barra}")
    print(f"{'='*40}\n")
    return resultado


def posicao_jogador(jogador: str) -> int | None:
    """Retorna a posicao de um jogador no ranking."""
    pos = r.zrevrank(LEADERBOARD_KEY, jogador)
    if pos is not None:
        score = r.zscore(LEADERBOARD_KEY, jogador)
        total = r.zcard(LEADERBOARD_KEY)
        print(f"[i] {jogador} esta em #{pos + 1} de {total} ({int(score)} pts)")
    return pos


# --- Teste ---
if __name__ == "__main__":
    r.delete(LEADERBOARD_KEY)  # Limpar ranking anterior

    jogadores = ["alice", "bob", "carlos", "diana", "eduardo",
                 "fernanda", "gabriel", "helena", "igor", "julia"]

    # Simular partidas
    print("Simulando 50 partidas...\n")
    for _ in range(50):
        jogador = random.choice(jogadores)
        pontos = random.randint(10, 100)
        adicionar_pontuacao(jogador, pontos)

    # Mostrar ranking final
    top_jogadores(10)

    # Consultar jogador especifico
    posicao_jogador("alice")
```

#### 3. Rate Limiter com INCR + EXPIRE

```python
"""
rate_limiter.py - Limitador de taxa com Redis

Implementa o padrao "Fixed Window Counter":
- Cada janela de tempo tem um contador
- Se o contador excede o limite, bloqueia
- O contador expira automaticamente (EXPIRE)
"""

import redis
import time


r = redis.Redis(host="localhost", port=6379, decode_responses=True)


def verificar_rate_limit(
    identificador: str,
    limite: int = 10,
    janela_segundos: int = 60,
) -> dict:
    """
    Verifica se o identificador (IP, user_id, API key) excedeu o limite.

    Retorna:
        {"permitido": bool, "restante": int, "reset_em": int}
    """
    chave = f"rate_limit:{identificador}:{int(time.time()) // janela_segundos}"

    # INCR atomico: incrementa e retorna o novo valor
    contagem = r.incr(chave)

    # Se e o primeiro request nessa janela, seta o TTL
    if contagem == 1:
        r.expire(chave, janela_segundos)

    ttl = r.ttl(chave)
    restante = max(0, limite - contagem)
    permitido = contagem <= limite

    status = "PERMITIDO" if permitido else "BLOQUEADO"
    print(
        f"[{status}] {identificador}: "
        f"{contagem}/{limite} requests "
        f"(restante: {restante}, reset em: {ttl}s)"
    )

    return {
        "permitido": permitido,
        "restante": restante,
        "reset_em": ttl,
    }


def rate_limit_sliding_window(
    identificador: str,
    limite: int = 10,
    janela_segundos: int = 60,
) -> bool:
    """
    Rate limiter com Sliding Window Log (mais preciso).
    Usa um Sorted Set onde o score e o timestamp.
    """
    agora = time.time()
    chave = f"rate_limit_sw:{identificador}"

    pipeline = r.pipeline()

    # Remover entries mais velhas que a janela
    pipeline.zremrangebyscore(chave, 0, agora - janela_segundos)

    # Contar entries na janela atual
    pipeline.zcard(chave)

    # Adicionar o request atual
    pipeline.zadd(chave, {f"{agora}": agora})

    # Setar expiracao da chave
    pipeline.expire(chave, janela_segundos)

    resultados = pipeline.execute()
    contagem = resultados[1]  # resultado do ZCARD

    permitido = contagem < limite
    status = "PERMITIDO" if permitido else "BLOQUEADO"
    print(
        f"[{status}] (sliding) {identificador}: "
        f"{contagem}/{limite} requests na janela"
    )

    return permitido


# --- Teste ---
if __name__ == "__main__":
    print("=== Fixed Window Rate Limiter ===\n")

    # Simular 15 requests de um mesmo IP (limite: 10/minuto)
    for i in range(15):
        verificar_rate_limit("192.168.1.100", limite=10, janela_segundos=60)
        time.sleep(0.1)

    print("\n=== Sliding Window Rate Limiter ===\n")

    for i in range(15):
        rate_limit_sliding_window("192.168.1.200", limite=10, janela_segundos=60)
        time.sleep(0.1)
```

#### 4. Pub/Sub Messaging

```python
"""
pubsub.py - Sistema de mensagens Pub/Sub com Redis

Redis Pub/Sub permite comunicacao em tempo real entre servicos.
Publicadores enviam mensagens para canais.
Assinantes recebem mensagens dos canais que assinaram.

IMPORTANTE: Pub/Sub do Redis e fire-and-forget.
Se o assinante nao estiver online, PERDE a mensagem.
Para filas persistentes, use Redis Streams.
"""

import redis
import threading
import time
import json


r = redis.Redis(host="localhost", port=6379, decode_responses=True)


def assinante(nome: str, canais: list[str]) -> None:
    """Assinante que escuta mensagens de um ou mais canais."""
    # Cada assinante precisa de sua propria conexao
    conn = redis.Redis(host="localhost", port=6379, decode_responses=True)
    pubsub = conn.pubsub()
    pubsub.subscribe(*canais)

    print(f"[{nome}] Inscrito nos canais: {canais}")

    for mensagem in pubsub.listen():
        if mensagem["type"] == "message":
            dados = json.loads(mensagem["data"])
            canal = mensagem["channel"]
            print(f"[{nome}] Recebeu em '{canal}': {dados}")

            # Condicao de parada pra nao rodar pra sempre
            if dados.get("tipo") == "shutdown":
                print(f"[{nome}] Desconectando...")
                break

    pubsub.unsubscribe()


def publicador(canal: str, mensagens: list[dict], intervalo: float = 1.0) -> None:
    """Publica mensagens em um canal com intervalo entre elas."""
    time.sleep(0.5)  # Dar tempo pros assinantes se conectarem

    for msg in mensagens:
        r.publish(canal, json.dumps(msg))
        print(f"[PUB] Enviou para '{canal}': {msg}")
        time.sleep(intervalo)


# --- Teste ---
if __name__ == "__main__":
    print("=== Redis Pub/Sub Demo ===\n")

    # Criar assinantes em threads separadas
    t1 = threading.Thread(
        target=assinante,
        args=("Servico-Notificacoes", ["pedidos", "pagamentos"]),
        daemon=True,
    )
    t2 = threading.Thread(
        target=assinante,
        args=("Servico-Estoque", ["pedidos"]),
        daemon=True,
    )
    t3 = threading.Thread(
        target=assinante,
        args=("Servico-Analytics", ["pedidos", "pagamentos"]),
        daemon=True,
    )

    t1.start()
    t2.start()
    t3.start()

    # Publicar mensagens
    mensagens_pedidos = [
        {"tipo": "novo_pedido", "pedido_id": 1001, "valor": 59.90},
        {"tipo": "novo_pedido", "pedido_id": 1002, "valor": 149.00},
        {"tipo": "pedido_cancelado", "pedido_id": 1001},
        {"tipo": "shutdown"},
    ]

    mensagens_pagamentos = [
        {"tipo": "pagamento_confirmado", "pedido_id": 1001, "metodo": "pix"},
        {"tipo": "pagamento_recusado", "pedido_id": 1002, "motivo": "saldo"},
        {"tipo": "shutdown"},
    ]

    pub1 = threading.Thread(
        target=publicador,
        args=("pedidos", mensagens_pedidos, 0.5),
    )
    pub2 = threading.Thread(
        target=publicador,
        args=("pagamentos", mensagens_pagamentos, 0.8),
    )

    pub1.start()
    pub2.start()

    pub1.join()
    pub2.join()
    time.sleep(2)

    print("\n[FIM] Demo Pub/Sub encerrada")
```

---

### Part B: Simulador de Mini-CDN

```python
"""
mini_cdn.py - Simulador de CDN com Redis

Simula uma CDN com:
- 1 servidor de origem (conteudo "caro" de gerar)
- 3 edge servers (cacheiam conteudo localmente)
- Roteamento DNS-like (roteia pro edge mais proximo)
- Metricas de cache hit/miss

Cada edge server e um prefixo diferente no Redis,
simulando servidores independentes.
"""

import redis
import time
import random
import hashlib
from dataclasses import dataclass, field


r = redis.Redis(host="localhost", port=6379, decode_responses=True)


# ============================================================
# SERVIDOR DE ORIGEM
# ============================================================

class OriginServer:
    """Servidor de origem -- gerar conteudo e 'caro' (lento)."""

    def __init__(self):
        self.request_count = 0
        # Conteudo disponivel na origem
        self.conteudos = {
            "/index.html": "Pagina inicial do site - versao 1.0",
            "/produto/1": "Produto: Teclado Mecanico RGB - R$ 299,90",
            "/produto/2": "Produto: Mouse Gamer 16000 DPI - R$ 189,90",
            "/produto/3": "Produto: Monitor 27 4K IPS - R$ 2.499,00",
            "/api/precos": "JSON com precos atualizados em tempo real",
            "/video/intro.mp4": "DADOS_BINARIOS_VIDEO_" + "X" * 500,
            "/css/style.css": "body { font-family: sans-serif; color: #333; }",
            "/js/app.js": "console.log('App carregado'); // bundle 500KB",
        }

    def get_conteudo(self, path: str) -> dict | None:
        """Simula busca 'cara' na origem."""
        self.request_count += 1

        # Simular latencia alta da origem (50-200ms)
        latencia = random.uniform(0.05, 0.2)
        time.sleep(latencia)

        if path in self.conteudos:
            conteudo = self.conteudos[path]
            etag = hashlib.md5(conteudo.encode()).hexdigest()[:8]
            print(
                f"  [ORIGEM] Servindo {path} "
                f"(latencia: {latencia*1000:.0f}ms, "
                f"requests totais: {self.request_count})"
            )
            return {
                "conteudo": conteudo,
                "etag": etag,
                "gerado_em": time.time(),
            }
        return None


# ============================================================
# EDGE SERVER
# ============================================================

@dataclass
class EdgeStats:
    hits: int = 0
    misses: int = 0

    @property
    def total(self) -> int:
        return self.hits + self.misses

    @property
    def hit_ratio(self) -> float:
        return (self.hits / self.total * 100) if self.total > 0 else 0.0


class EdgeServer:
    """Servidor de borda (edge) -- cache local com TTL."""

    def __init__(self, nome: str, regiao: str, origin: OriginServer, ttl: int = 30):
        self.nome = nome
        self.regiao = regiao
        self.origin = origin
        self.ttl = ttl
        self.prefix = f"edge:{nome}"
        self.stats = EdgeStats()

    def get(self, path: str) -> dict:
        """Busca conteudo: primeiro no cache local, depois na origem."""
        chave = f"{self.prefix}:{path}"
        inicio = time.time()

        # Tentar cache local (Redis simula a memoria do edge)
        cached = r.hgetall(chave)

        if cached:
            # CACHE HIT
            self.stats.hits += 1
            latencia = (time.time() - inicio) * 1000
            print(
                f"  [EDGE {self.nome}] HIT  {path} "
                f"(latencia: {latencia:.1f}ms)"
            )
            return {
                "conteudo": cached["conteudo"],
                "fonte": f"edge-{self.nome}",
                "cache": "HIT",
                "latencia_ms": latencia,
            }

        # CACHE MISS -- buscar na origem
        self.stats.misses += 1
        print(f"  [EDGE {self.nome}] MISS {path} -- buscando na origem...")

        resultado = self.origin.get_conteudo(path)

        if resultado is None:
            return {"conteudo": None, "fonte": "origin", "cache": "MISS", "erro": "404"}

        # Salvar no cache do edge
        r.hset(chave, mapping={
            "conteudo": resultado["conteudo"],
            "etag": resultado["etag"],
            "cached_em": str(resultado["gerado_em"]),
        })
        r.expire(chave, self.ttl)

        latencia = (time.time() - inicio) * 1000
        print(
            f"  [EDGE {self.nome}] Cacheado {path} "
            f"(TTL: {self.ttl}s, latencia total: {latencia:.1f}ms)"
        )

        return {
            "conteudo": resultado["conteudo"],
            "fonte": f"origin-via-edge-{self.nome}",
            "cache": "MISS",
            "latencia_ms": latencia,
        }

    def invalidar(self, path: str) -> None:
        """Invalida (purge) um conteudo do cache."""
        chave = f"{self.prefix}:{path}"
        removido = r.delete(chave)
        status = "removido" if removido else "nao estava no cache"
        print(f"  [EDGE {self.nome}] PURGE {path} ({status})")


# ============================================================
# DNS ROUTER (Roteamento para o edge mais proximo)
# ============================================================

class DnsRouter:
    """Simula roteamento DNS baseado em localizacao."""

    def __init__(self):
        self.edges: dict[str, EdgeServer] = {}
        self.regiao_map: dict[str, str] = {}

    def registrar_edge(self, edge: EdgeServer, regioes: list[str]) -> None:
        """Registra um edge server e as regioes que ele atende."""
        self.edges[edge.nome] = edge
        for regiao in regioes:
            self.regiao_map[regiao] = edge.nome

    def resolver(self, regiao_usuario: str) -> EdgeServer:
        """Resolve qual edge server atende a regiao do usuario."""
        edge_nome = self.regiao_map.get(regiao_usuario)
        if edge_nome and edge_nome in self.edges:
            return self.edges[edge_nome]
        # Fallback: retorna qualquer edge
        return list(self.edges.values())[0]


# ============================================================
# SIMULACAO
# ============================================================

def limpar_cache_edges():
    """Remove todas as chaves de edge do Redis."""
    for chave in r.scan_iter("edge:*"):
        r.delete(chave)


def main():
    print("=" * 60)
    print(" SIMULADOR DE MINI-CDN")
    print("=" * 60)

    limpar_cache_edges()

    # Setup
    origin = OriginServer()

    edge_sp = EdgeServer("SP", "sudeste", origin, ttl=30)
    edge_us = EdgeServer("US-East", "eua", origin, ttl=30)
    edge_eu = EdgeServer("EU-West", "europa", origin, ttl=30)

    dns = DnsRouter()
    dns.registrar_edge(edge_sp, ["sao_paulo", "rio", "belo_horizonte", "brasilia"])
    dns.registrar_edge(edge_us, ["new_york", "miami", "chicago"])
    dns.registrar_edge(edge_eu, ["london", "paris", "berlin"])

    # --- Simulacao 1: Requests de diferentes regioes ---
    print("\n--- Simulacao 1: Primeiro acesso (MISS em todos os edges) ---\n")

    for regiao in ["sao_paulo", "new_york", "london"]:
        edge = dns.resolver(regiao)
        print(f"Usuario em {regiao} -> Edge {edge.nome}:")
        edge.get("/index.html")
        print()

    # --- Simulacao 2: Requests repetidos (HITs) ---
    print("\n--- Simulacao 2: Acesso repetido (HITs!) ---\n")

    for regiao in ["sao_paulo", "rio", "belo_horizonte"]:
        edge = dns.resolver(regiao)
        print(f"Usuario em {regiao} -> Edge {edge.nome}:")
        edge.get("/index.html")
        print()

    # --- Simulacao 3: Conteudo variado ---
    print("\n--- Simulacao 3: Acessos variados (mix de HITs e MISSes) ---\n")

    cenarios = [
        ("sao_paulo", "/produto/1"),
        ("sao_paulo", "/produto/2"),
        ("rio", "/produto/1"),       # HIT (mesmo edge que SP)
        ("new_york", "/produto/1"),  # MISS (edge diferente)
        ("new_york", "/produto/1"),  # HIT
        ("london", "/css/style.css"),
        ("paris", "/css/style.css"),  # HIT (mesmo edge que London)
        ("sao_paulo", "/produto/1"),  # HIT
    ]

    for regiao, path in cenarios:
        edge = dns.resolver(regiao)
        print(f"Usuario em {regiao} -> {path}:")
        edge.get(path)
        print()

    # --- Simulacao 4: Cache invalidation ---
    print("\n--- Simulacao 4: Invalidacao de cache ---\n")

    print("Produto 1 mudou de preco! Invalidando em todos os edges...\n")
    for edge in [edge_sp, edge_us, edge_eu]:
        edge.invalidar("/produto/1")

    print("\nProximo acesso vai buscar na origem (MISS):\n")
    edge = dns.resolver("sao_paulo")
    edge.get("/produto/1")

    # --- Estatisticas finais ---
    print("\n" + "=" * 60)
    print(" ESTATISTICAS FINAIS")
    print("=" * 60)

    print(f"\n{'Edge':<15} {'Hits':>6} {'Misses':>8} {'Total':>7} {'Hit Ratio':>10}")
    print("-" * 50)

    total_hits = 0
    total_misses = 0

    for edge in [edge_sp, edge_us, edge_eu]:
        stats = edge.stats
        total_hits += stats.hits
        total_misses += stats.misses
        print(
            f"{edge.nome:<15} {stats.hits:>6} {stats.misses:>8} "
            f"{stats.total:>7} {stats.hit_ratio:>9.1f}%"
        )

    total = total_hits + total_misses
    global_ratio = (total_hits / total * 100) if total > 0 else 0
    print("-" * 50)
    print(
        f"{'GLOBAL':<15} {total_hits:>6} {total_misses:>8} "
        f"{total:>7} {global_ratio:>9.1f}%"
    )

    print(f"\nRequests que chegaram na origem: {origin.request_count}")
    print(f"Requests que o edge resolveu sozinho: {total_hits}")
    print(
        f"\nSem CDN: {total} requests na origem"
        f"\nCom CDN: {origin.request_count} requests na origem"
        f"\nReducao de carga: {((total - origin.request_count) / total * 100):.1f}%"
    )


if __name__ == "__main__":
    main()
```

---

## Desafio 7: Caching Real na AWS

Agora que voce entendeu os conceitos, deploy de verdade:

### Parte 1: ElastiCache Redis Cluster

```
Objetivo:
- Criar um cluster ElastiCache Redis (Multi-AZ)
- Conectar uma aplicacao (Lambda ou EC2) ao cluster
- Implementar cache-aside para queries do DynamoDB

Arquitetura:
+----------+     +---------------+     +-----------+
|  Lambda  |---->| ElastiCache   |     | DynamoDB  |
|          |     | Redis (cache) |     | (origem)  |
|          |     +-------+-------+     +-----+-----+
|          |             |                   |
|          |--- miss --->|--- busca -------->|
|          |<-- set -----|<-- retorna -------|
+----------+             |                   |
```

**Passos:**
1. Criar VPC com subnets privadas
2. Criar subnet group pro ElastiCache
3. Criar cluster Redis (node type: cache.t3.micro pra lab)
4. Criar Lambda na mesma VPC
5. Implementar cache-aside no codigo da Lambda

### Parte 2: CloudFront + S3

```
Objetivo:
- Criar um bucket S3 com conteudo estatico
- Configurar CloudFront distribution na frente do S3
- Medir latencia com e sem CDN
- Implementar invalidacao quando o conteudo muda

Arquitetura:
+---------+     +------------+     +--------+
| Usuario |---->| CloudFront |---->| S3     |
| (mundo) |     | (600+ PoPs)|     | Bucket |
+---------+     +------------+     +--------+
```

**Passos:**
1. Criar bucket S3 com website estatico
2. Criar CloudFront distribution (Origin: S3)
3. Configurar OAC (Origin Access Control)
4. Testar acesso via CloudFront URL
5. Medir latencia de diferentes regioes (usar https://www.webpagetest.org/)
6. Atualizar conteudo no S3 e criar invalidacao no CloudFront

### Parte 3: Invalidacao Automatica

```bash
# Script que atualiza conteudo e invalida cache automaticamente
#!/bin/bash

BUCKET="meu-bucket-lab7"
DISTRIBUTION_ID="E1XXXXXXXXXX"

# 1. Upload do novo conteudo
aws s3 cp ./site/ s3://$BUCKET/ --recursive

# 2. Invalidar cache no CloudFront
aws cloudfront create-invalidation \
    --distribution-id $DISTRIBUTION_ID \
    --paths "/*"

# 3. Verificar status da invalidacao
aws cloudfront list-invalidations \
    --distribution-id $DISTRIBUTION_ID \
    --query 'InvalidationList.Items[0]'
```

### Parte 4: Medir Latencia

```python
"""
medir_latencia.py - Compara latencia com e sem CDN
"""

import requests
import time
import statistics


def medir(url: str, n: int = 20) -> dict:
    """Faz N requests e retorna estatisticas de latencia."""
    latencias = []

    for i in range(n):
        inicio = time.time()
        resp = requests.get(url)
        latencia = (time.time() - inicio) * 1000
        latencias.append(latencia)

    return {
        "url": url,
        "min": min(latencias),
        "max": max(latencias),
        "media": statistics.mean(latencias),
        "mediana": statistics.median(latencias),
        "p95": sorted(latencias)[int(n * 0.95)],
    }


if __name__ == "__main__":
    urls = {
        "S3 direto": "https://meu-bucket.s3.us-east-1.amazonaws.com/index.html",
        "CloudFront": "https://d1xxxxxxxxxx.cloudfront.net/index.html",
    }

    print(f"{'Origem':<15} {'Min':>8} {'Media':>8} {'P95':>8} {'Max':>8}")
    print("-" * 55)

    for nome, url in urls.items():
        stats = medir(url)
        print(
            f"{nome:<15} {stats['min']:>7.1f}ms "
            f"{stats['media']:>7.1f}ms "
            f"{stats['p95']:>7.1f}ms "
            f"{stats['max']:>7.1f}ms"
        )
```

---

## Reflexao

> **"Quando voce escolheria Redis ao inves de Memcached, e vice-versa?"**

Pense assim:

- Voce so precisa cachear resultados de query SQL e servir rapidissimo?
  **Memcached** -- simples, multithreaded, sem overhead de estruturas.

- Voce precisa de leaderboards, sessoes complexas, filas, pub/sub,
  ou quer que o cache sobreviva a um restart? **Redis** -- mais features,
  mais flexibilidade, persistencia opcional.

- Voce tem um cenario com MUITAS threads acessando cache simples?
  **Memcached** -- o modelo multithreaded escala melhor nesse caso.

- Na duvida? **Redis.** Ele faz tudo que o Memcached faz (cache key-value)
  e ainda oferece um universo de funcionalidades extras.

A resposta "certa" depende do problema. Nao existe bala de prata.

---

## Conexao com o Livro

**System Design on AWS** - Jayanth Kumar & Mandeep Singh (O'Reilly, 2025)

| Topico desta fase | Referencia no livro |
|---|---|
| Content Delivery Networks | Cap. 4 - Content Delivery Networks, p. 44-47 |
| Push CDNs vs Pull CDNs | Cap. 4 - Push CDNs / Pull CDNs, p. 45 |
| Memcached: arquitetura e slab allocation | Cap. 4 - Memcached, p. 47-48 |
| Redis: estruturas de dados e persistencia | Cap. 4 - Redis, p. 49-54 |
| Redis deployment (HA, Sentinel, Cluster) | Cap. 4 - Availability in Redis deployments, p. 50-51 |
| Durabilidade (RDB vs AOF) | Cap. 4 - Durability in Redis deployment, p. 51-52 |
| Gerenciamento de memoria (fork + CoW) | Cap. 4 - Memory management in Redis, p. 52-53 |

> Depois de fazer o lab, releia essas paginas. Voce vai perceber que
> agora entende cada diagrama e cada trade-off mencionado no livro
> porque voce CONSTRUIU isso com suas proprias maos.

---

**Proximo:** [Desafio Final - O Arquiteto](../desafio-final/README.md) - Junte tudo e projete um sistema completo na AWS
