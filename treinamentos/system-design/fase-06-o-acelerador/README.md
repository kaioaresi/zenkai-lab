# Fase 6: O Acelerador

> **Pergunta Gatilho:** Por que o YouTube consegue servir 500 horas de video por minuto
> para bilhoes de usuarios, mas seu banco de dados ficaria de joelhos com 1% dessa carga?

---

## A Analogia Feynman: A Biblioteca

Imagine que voce esta escrevendo um trabalho de faculdade:

- **Sua mesa (L1 Cache):** Os 3-4 livros que voce esta usando AGORA. Acesso instantaneo, basta esticar a mao. Mas cabe pouca coisa.
- **Estante do quarto (L2 Cache):** Mais livros, a 5 passos de distancia. Rapido, mas nao tanto quanto a mesa.
- **Predio da biblioteca (L3 Cache):** Milhares de livros, a 10 minutos de caminhada. Bem mais lento.
- **Emprestimo interbibliotecas (Banco de Dados):** O livro que voce precisa esta em OUTRA cidade. Dias de espera.

```
VELOCIDADE DE ACESSO

  Sua mesa (L1)          |████|                    ~1ns     (instantaneo)
  Estante do quarto (L2) |████████|                ~10ns    (rapido)
  Predio biblioteca (L3) |████████████████|         ~100ns   (ok)
  Interbibliotecas (DB)  |████████████████████████████████████████| ~10ms (lento!)

  A diferenca entre L1 e DB e de ~10.000.000x
```

**Feynman diria:** *"Voce nao vai ate a biblioteca buscar o dicionario toda vez que
precisa de uma palavra. Voce deixa ele na mesa. Cache e isso: manter perto o que
voce usa com frequencia."*

---

## Conceito Core: Caching - Politicas e Estrategias (30%)

### O que e Cache?

Cache e um armazenamento temporario de dados frequentemente acessados, posicionado
mais perto de quem consome. O principio fundamental e a **localidade de referencia**:

- **Localidade temporal:** Se voce acessou um dado agora, provavelmente vai acessar de novo em breve.
- **Localidade espacial:** Se voce acessou um dado, provavelmente vai acessar dados proximos a ele.

### Terminologia Essencial

```
  REQUEST                    CACHE
    |                    +----------+
    |--- busca dado ---->| Tem o    |--- SIM ---> CACHE HIT  (rapido!)
    |                    | dado?    |
    |                    +----------+
    |                         |
    |                        NAO
    |                         |
    |                         v
    |                    CACHE MISS (vai buscar no DB, lento)
    |                         |
    |                         v
    |                  Armazena no cache para a proxima vez
```

- **Cache Hit:** O dado estava no cache. Rapido!
- **Cache Miss:** O dado NAO estava no cache. Precisa buscar na origem (lento).
- **Hit Ratio:** Porcentagem de requests que resultam em hit.

```
                    Hits
  Hit Ratio = ─────────────── x 100
              Hits + Misses

  Hit Ratio de 95% = a cada 100 requests, 95 sao servidas pelo cache
                     e so 5 precisam ir ao banco de dados
```

### Por que Cache Funciona? Amdahl + Pareto

**Lei de Amdahl aplicada a cache:**

Se 90% das suas requests podem ser cacheadas e o cache e 100x mais rapido que o DB:

```
  Sem cache:   100 requests x 100ms (DB) = 10.000ms total
  Com cache:   90 requests x 1ms (cache) + 10 requests x 100ms (DB)
             = 90ms + 1.000ms = 1.090ms total

  Speedup = 10.000 / 1.090 = ~9.2x mais rapido!
```

**Distribuicao de Pareto (Regra 80/20):**

Na maioria dos sistemas, 20% dos dados geram 80% dos acessos. Isso significa que
voce precisa cachear apenas 20% dos dados para atender 80% das requests!

```
  DISTRIBUICAO DE ACESSOS (tipica)

  Acessos
  |
  |█
  |██
  |████
  |███████
  |█████████████
  |████████████████████████
  |████████████████████████████████████████████████
  +────────────────────────────────────────────────> Dados
   20% dos dados              80% dos dados
   (80% dos acessos)          (20% dos acessos)
   CACHEAR ESTES!             Deixa no DB
```

---

### Politicas de Evicao (Eviction Policies)

O cache tem espaco limitado. Quando esta cheio e precisa guardar algo novo,
quem sai? A politica de evicao decide isso.

#### Tabela Comparativa

| Politica | Logica | Pros | Contras | Quando usar |
|---|---|---|---|---|
| **Belady's** | Remove o item que sera usado mais tarde no futuro | Otimo teorico | Impossivel (requer previsao do futuro) | Benchmark teorico |
| **FIFO** | Remove o mais antigo (fila) | Simples, O(1) | Ignora frequencia de uso | Dados com validade temporal |
| **LIFO** | Remove o mais recente (pilha) | Simples, O(1) | Contra-intuitivo | Raramente usado |
| **LRU** | Remove o menos recentemente usado | Bom para localidade temporal | Overhead de ordenacao | Uso geral (mais popular) |
| **MRU** | Remove o mais recentemente usado | Bom para scans sequenciais | Contra-intuitivo | Acesso ciclico |
| **LFU** | Remove o menos frequentemente usado | Mantém itens populares | Poluicao por itens antigos | Padroes de acesso estaveis |
| **LFRU** | Combina LRU + LFU | Equilibra recencia e frequencia | Mais complexo | Padroes mistos |
| **Allowlist** | So cacheia itens de uma lista pre-definida | Controle total | Rigido, nao adaptativo | Dados criticos conhecidos |

#### Como cada politica funciona:

```
FIFO (First In, First Out) - Fila de supermercado
+---+---+---+---+
| A | B | C | D |  <-- Cache cheio (capacidade 4)
+---+---+---+---+
  ^                    Entra E, sai A (o mais antigo)
  sai
+---+---+---+---+
| B | C | D | E |
+---+---+---+---+


LRU (Least Recently Used) - "Quem nao e visto, nao e lembrado"
+---+---+---+---+
| D | A | C | B |  <-- Ordenado por ultimo uso (D = mais antigo)
+---+---+---+---+
  ^
  sai                  Acessa A -> A vai pro final
+---+---+---+---+
| D | C | B | A |
+---+---+---+---+
  ^
  sai                  Entra E, sai D (menos recentemente usado)
+---+---+---+---+
| C | B | A | E |
+---+---+---+---+


LFU (Least Frequently Used) - "Quem aparece menos, sai"
+-------+-------+-------+-------+
| A (5) | B (3) | C (1) | D (7) |  <-- Numero = vezes acessado
+-------+-------+-------+-------+
           ^
           C sai (menor frequencia)

Entra E, sai C (1 acesso, o menos frequente)
+-------+-------+-------+-------+
| A (5) | B (3) | E (1) | D (7) |
+-------+-------+-------+-------+
```

---

### Invalidacao de Cache

O cache tem dados "velhos" (stale). Como garantir que ele esteja atualizado?

```
O DILEMA DA INVALIDACAO

  "There are only two hard things in Computer Science:
   cache invalidation and naming things."
                                        -- Phil Karlton
```

#### Estrategias de Invalidacao

| Estrategia | Como funciona | Consistencia | Complexidade |
|---|---|---|---|
| **Active (Push)** | A origem notifica o cache quando o dado muda | Alta | Alta |
| **On Modification** | Ao escrever, invalida/atualiza o cache | Alta | Media |
| **On Read** | Ao ler, verifica se o dado ainda e valido | Media | Media |
| **TTL (Time-To-Live)** | Dado expira apos X segundos | Eventual | Baixa |

```
ACTIVE (Push)
+--------+  1. Atualiza  +--------+  2. Notifica  +--------+
| App    |-------------->|   DB   |--------------->| Cache  |
+--------+               +--------+                +--------+
                                                    Invalida!


TTL (Time-To-Live)
+--------+                +--------+
| Cache  |  dado_x: 42   | Timer  |
|        |  TTL: 60s      |  57... |
|        |                |  58... |
|        |                |  59... |
|        |  EXPIROU!      |  60!   |  -> Remove dado_x
+--------+                +--------+
```

---

### Estrategias de Cache (Caching Strategies)

#### Estrategias para Leitura Intensiva

**1. Cache-Aside (Lazy Loading)**

A aplicacao gerencia o cache diretamente. E a estrategia MAIS comum.

```
                    CACHE-ASIDE (Lazy Loading)

  CACHE HIT:
  +------+  1. GET key  +---------+
  | App  |------------>|  Cache  |--- HIT! ---> Retorna dado
  +------+             +---------+

  CACHE MISS:
  +------+  1. GET key  +---------+
  | App  |------------>|  Cache  |--- MISS!
  +------+             +---------+
     |                                |
     | 2. GET from DB                 |
     v                                |
  +------+                            |
  |  DB  |--- 3. Retorna dado ------->|
  +------+                            |
     |                                v
     |              4. SET no cache +---------+
     +----------------------------->|  Cache  |
                                    +---------+
     5. Retorna dado para o cliente
```

- **Pros:** So cacheia o que e realmente acessado, falha do cache nao derruba o sistema
- **Contras:** Primeiro acesso sempre lento (cold start), dados podem ficar stale

**2. Read-Through**

O cache e responsavel por buscar no DB quando ha miss. A aplicacao so fala com o cache.

```
                    READ-THROUGH

  +------+  1. GET key  +---------+  2. Miss?  +------+
  | App  |------------>|  Cache  |----------->|  DB  |
  +------+             |         |<-----------|      |
     ^                 |  3. Armazena         +------+
     |                 |  e retorna  |
     +---- 4. Dado ----|            |
                       +---------+
```

- **Pros:** Logica centralizada no cache, app simplificada
- **Contras:** Acoplamento com o cache provider, primeiro acesso lento

**3. Refresh-Ahead**

O cache recarrega dados ANTES de expirarem, baseado em previsao de uso.

```
                    REFRESH-AHEAD

  +------+             +---------+              +------+
  | App  |------------>|  Cache  |              |  DB  |
  +------+             |         |              +------+
                       | TTL: 60s|
                       | Refresh |
                       | factor: |
                       |  0.8    |
                       +---------+
                            |
                     Quando TTL chega em 80% (48s):
                            |
                            v
                     Recarrega do DB em background
                     (sem o cliente esperar!)
```

- **Pros:** Latencia consistentemente baixa, sem cold misses para dados populares
- **Contras:** Complexo, pode recarregar dados que ninguem vai usar

#### Estrategias para Escrita Intensiva

**4. Write-Through**

Escreve no cache E no DB ao mesmo tempo. Garante consistencia.

```
                    WRITE-THROUGH

  +------+  1. WRITE   +---------+  2. WRITE   +------+
  | App  |------------>|  Cache  |------------>|  DB  |
  +------+             +---------+             +------+
     ^                      |                      |
     |                      |                      |
     +--- 3. Confirmacao ---+--- so confirma ------+
          (quando ambos confirmam)
```

- **Pros:** Cache sempre consistente com DB, sem dados stale
- **Contras:** Latencia de escrita maior (escreve 2x), cache pode ter dados nunca lidos

**5. Write-Around**

Escreve DIRETO no DB, ignorando o cache. Evita poluir o cache com dados pouco lidos.

```
                    WRITE-AROUND

  +------+  1. WRITE              +------+
  | App  |---------------------->|  DB  |
  +------+                       +------+
     |
     |  (Cache so e preenchido via leitura - Cache-Aside)
     |
     v
  +---------+
  |  Cache  |  <-- Nao sabe da escrita!
  +---------+      Dado pode ficar stale ate expirar (TTL)
```

- **Pros:** Cache nao e poluido com dados write-only
- **Contras:** Cache miss garantido na primeira leitura apos escrita

**6. Write-Back (Write-Behind)**

Escreve so no cache. O cache "descarrega" para o DB depois, em batch.

```
                    WRITE-BACK

  +------+  1. WRITE   +---------+
  | App  |------------>|  Cache  |  <-- Escrita confirmada instantaneamente!
  +------+             +---------+
                            |
                      (acumula escritas)
                            |
                     2. Periodicamente (batch)
                            |
                            v
                       +------+
                       |  DB  |  <-- Escritas em lote, mais eficiente
                       +------+
```

- **Pros:** Escrita ultra-rapida, batch reduz carga no DB
- **Contras:** Risco de perda de dados se o cache cair antes do flush!

#### Tabela Resumo das Estrategias

| Estrategia | Tipo | Latencia Leitura | Latencia Escrita | Consistencia | Risco |
|---|---|---|---|---|---|
| Cache-Aside | Leitura | Miss inicial lento | N/A | Eventual (TTL) | Dados stale |
| Read-Through | Leitura | Miss inicial lento | N/A | Eventual | Acoplamento |
| Refresh-Ahead | Leitura | Consistente baixa | N/A | Boa | Recargas inuteis |
| Write-Through | Escrita | Rapida (cache hit) | Lenta (2x write) | Forte | Poluicao de cache |
| Write-Around | Escrita | Miss apos escrita | Normal (1x DB) | Eventual | Dados stale |
| Write-Back | Escrita | Rapida (cache hit) | Ultra-rapida | Fraca | Perda de dados |

---

### Cache Deployment: Onde Colocar o Cache?

| Tipo | Onde vive | Latencia | Compartilhamento | Capacidade | Exemplo |
|---|---|---|---|---|---|
| **In-Process** | Dentro da aplicacao (memoria) | ~ns | Nenhum (so aquele processo) | Limitada (heap) | HashMap, Guava Cache |
| **Interprocess** | Mesmo servidor, processo separado | ~us | Entre processos no mesmo host | Media | Memcached local |
| **Remote** | Servidor(es) dedicado(s) | ~ms | Entre todas as instancias | Grande | ElastiCache (Redis) |

```
IN-PROCESS                INTERPROCESS              REMOTE

+------------------+     +------------------+      +--------+    +--------+
| App Instance 1   |     | Server           |      | App 1  |    | App 2  |
| +------+         |     | +------+ +-----+ |      +---+----+    +---+----+
| | Cache |        |     | | App  | |Cache| |          |              |
| +------+         |     | +------+ +-----+ |          v              v
+------------------+     +------------------+      +------------------+
                                                   | Redis Cluster    |
+------------------+                               | (ElastiCache)    |
| App Instance 2   |     Processos compartilham    +------------------+
| +------+         |     o cache via IPC
| | Cache |        |                               Todas as instancias
| +------+         |                               compartilham o cache
+------------------+

Caches isolados!
(dados duplicados)
```

---

### Mecanismos de Cache na Pratica

Caching nao e uma coisa so. Existe cache em MULTIPLAS camadas:

```
+----------+    +---------+    +----------+    +---------+    +----------+
| Cliente  |--->|   CDN   |--->|Web Server|--->|   App   |--->|    DB    |
| (Browser)|    |(CloudFr)|    | (Nginx)  |    | (Redis) |    |(RDS/Dyn) |
+----------+    +---------+    +----------+    +---------+    +----------+
  Cache L1       Cache L2       Cache L3       Cache L4        Cache L5
  (browser       (edge          (proxy         (app cache)     (query cache)
   cache)         cache)         cache)
```

| Camada | O que cacheia | TTL tipico | Tecnologia AWS |
|---|---|---|---|
| **Client-side** | HTML, CSS, JS, imagens | Horas/Dias | Cache-Control headers |
| **CDN** | Assets estaticos, APIs | Minutos/Horas | CloudFront |
| **Web Server** | Respostas HTTP | Segundos/Minutos | Nginx proxy_cache |
| **Application** | Objetos, sessoes, resultados | Segundos/Minutos | ElastiCache (Redis/Memcached) |
| **Database - Query** | Resultados de queries SQL | Segundos | MySQL Query Cache (deprecado) |
| **Database - Object** | Objetos serializados (User, Product) | Minutos | ElastiCache + serializacao |

**Cache de Query vs Cache de Objeto:**

```
QUERY-LEVEL CACHE:
  Chave: hash("SELECT * FROM users WHERE id = 42")
  Valor: {id: 42, name: "Ana", ...}
  Problema: Qualquer INSERT/UPDATE invalida o cache!

OBJECT-LEVEL CACHE (melhor!):
  Chave: "user:42"
  Valor: User(id=42, name="Ana", ...)
  Vantagem: Invalida apenas o objeto alterado!
```

---

## Lab 6: Construindo uma Camada de Cache do Zero (70%)

**Objetivo:** Implementar cache na pratica com Python puro, sem frameworks.
Voce vai sentir na pele a diferenca entre cache hit e cache miss.

### Opcao Go

Arquivo equivalente:
- `../labs-golang/lab_06_cache.go`

```bash
cd treinamentos/system-design/labs-golang
go run lab_06_cache.go
```

### Passo 1: O "Banco de Dados Lento" (simulado)

```python
# arquivo: labs/lab_06_cache.py
"""
LAB 6: Camada de Cache Completa
=================================
Implementa LRU Cache, Cache-Aside e Write-Through do zero.
Mede performance com e sem cache.
"""

import time
import random
from collections import OrderedDict
from functools import wraps


# ============================================================
# PARTE 1: O "Banco de Dados" Lento
# ============================================================

class SlowDatabase:
    """
    Simula um banco de dados lento.
    Cada consulta demora entre 100ms e 300ms (como um DB real sob carga).
    """

    def __init__(self):
        # "Tabela" de usuarios
        self.data = {}
        self.read_count = 0
        self.write_count = 0

        # Popula com dados iniciais
        for i in range(1, 101):
            self.data[f"user:{i}"] = {
                "id": i,
                "nome": f"Usuario_{i}",
                "email": f"user{i}@example.com",
                "score": random.randint(0, 1000)
            }

    def get(self, key: str) -> dict | None:
        """Busca no 'banco' - LENTO!"""
        time.sleep(random.uniform(0.1, 0.3))  # Simula latencia do DB
        self.read_count += 1
        return self.data.get(key)

    def set(self, key: str, value: dict) -> None:
        """Escreve no 'banco' - LENTO!"""
        time.sleep(random.uniform(0.1, 0.3))  # Simula latencia do DB
        self.write_count += 1
        self.data[key] = value

    def stats(self) -> dict:
        return {
            "total_reads": self.read_count,
            "total_writes": self.write_count
        }


# ============================================================
# PARTE 2: LRU Cache com OrderedDict
# ============================================================

class LRUCache:
    """
    Cache LRU (Least Recently Used) implementado com OrderedDict.

    OrderedDict mantem a ordem de insercao E permite mover itens
    para o final (move_to_end). Perfeito para LRU!

    Estrutura interna:
      OrderedDict: {key1: val1, key2: val2, ..., keyN: valN}
                    ^                              ^
                    Menos recente                  Mais recente
                    (proximo a ser removido)
    """

    def __init__(self, capacity: int = 100, default_ttl: float = 60.0):
        self.capacity = capacity
        self.default_ttl = default_ttl
        self.cache = OrderedDict()  # {key: (value, expire_time)}
        self.hits = 0
        self.misses = 0

    def get(self, key: str):
        """
        Busca no cache.
        - Se existe e nao expirou: CACHE HIT (move para o final)
        - Se nao existe ou expirou: CACHE MISS
        """
        if key in self.cache:
            value, expire_time = self.cache[key]

            # Verifica TTL
            if time.time() < expire_time:
                self.hits += 1
                # Move para o final (mais recentemente usado)
                self.cache.move_to_end(key)
                return value
            else:
                # TTL expirou - remove
                del self.cache[key]

        self.misses += 1
        return None

    def set(self, key: str, value, ttl: float = None):
        """
        Armazena no cache.
        - Se cache cheio: remove o menos recentemente usado (primeiro item)
        - Configura TTL para expiracao
        """
        if ttl is None:
            ttl = self.default_ttl

        expire_time = time.time() + ttl

        if key in self.cache:
            # Atualiza e move para o final
            self.cache.move_to_end(key)
        elif len(self.cache) >= self.capacity:
            # Cache cheio! Remove o LRU (primeiro item)
            evicted_key, _ = self.cache.popitem(last=False)
            print(f"  [EVICT] Removido do cache: {evicted_key}")

        self.cache[key] = (value, expire_time)

    def delete(self, key: str) -> bool:
        """Remove um item do cache (invalidacao)."""
        if key in self.cache:
            del self.cache[key]
            return True
        return False

    def clear(self):
        """Limpa todo o cache."""
        self.cache.clear()
        self.hits = 0
        self.misses = 0

    def stats(self) -> dict:
        total = self.hits + self.misses
        hit_ratio = (self.hits / total * 100) if total > 0 else 0
        return {
            "size": len(self.cache),
            "capacity": self.capacity,
            "hits": self.hits,
            "misses": self.misses,
            "hit_ratio": f"{hit_ratio:.1f}%"
        }


# ============================================================
# PARTE 3: Cache-Aside Pattern (Lazy Loading)
# ============================================================

class CacheAsideService:
    """
    Implementa o padrao Cache-Aside:
    1. App tenta ler do cache
    2. Se HIT: retorna do cache
    3. Se MISS: busca do DB, armazena no cache, retorna
    """

    def __init__(self, db: SlowDatabase, cache: LRUCache):
        self.db = db
        self.cache = cache

    def get_user(self, user_id: int) -> dict | None:
        key = f"user:{user_id}"

        # Passo 1: Tenta o cache
        cached = self.cache.get(key)
        if cached is not None:
            return cached  # CACHE HIT!

        # Passo 2: Cache miss - busca no DB (LENTO)
        data = self.db.get(key)
        if data is not None:
            # Passo 3: Armazena no cache para proxima vez
            self.cache.set(key, data)

        return data


# ============================================================
# PARTE 4: Write-Through Pattern
# ============================================================

class WriteThroughService:
    """
    Implementa o padrao Write-Through:
    1. Escreve no cache
    2. Escreve no DB
    3. So confirma quando AMBOS confirmam
    """

    def __init__(self, db: SlowDatabase, cache: LRUCache):
        self.db = db
        self.cache = cache

    def get_user(self, user_id: int) -> dict | None:
        """Leitura: mesmo que cache-aside."""
        key = f"user:{user_id}"

        cached = self.cache.get(key)
        if cached is not None:
            return cached

        data = self.db.get(key)
        if data is not None:
            self.cache.set(key, data)

        return data

    def update_user(self, user_id: int, updates: dict) -> dict:
        """
        Escrita Write-Through:
        1. Atualiza no cache
        2. Atualiza no DB
        Garante consistencia (cache sempre atualizado)
        """
        key = f"user:{user_id}"

        # Busca dado atual
        current = self.db.data.get(key, {})
        current.update(updates)

        # Escreve em AMBOS
        self.cache.set(key, current)   # Cache (rapido)
        self.db.set(key, current)      # DB (lento, mas necessario)

        return current


# ============================================================
# PARTE 5: Benchmark - A Hora da Verdade
# ============================================================

def benchmark_sem_cache(db: SlowDatabase, num_requests: int, user_ids: list):
    """Testa acesso direto ao DB (sem cache)."""
    print("\n" + "=" * 60)
    print("  BENCHMARK: SEM CACHE (direto no DB)")
    print("=" * 60)

    latencias = []
    inicio = time.time()

    for i in range(num_requests):
        user_id = random.choice(user_ids)
        t0 = time.time()
        db.get(f"user:{user_id}")
        latencias.append(time.time() - t0)

    duracao = time.time() - inicio
    latencias.sort()

    print(f"  Requests:     {num_requests}")
    print(f"  Duracao:      {duracao:.2f}s")
    print(f"  Throughput:   {num_requests / duracao:.1f} req/s")
    print(f"  Latencia avg: {sum(latencias) / len(latencias) * 1000:.1f}ms")
    print(f"  Latencia p50: {latencias[len(latencias) // 2] * 1000:.1f}ms")
    print(f"  Latencia p99: {latencias[int(len(latencias) * 0.99)] * 1000:.1f}ms")
    print(f"  DB reads:     {num_requests}")
    print("=" * 60)

    return duracao


def benchmark_com_cache(service: CacheAsideService, num_requests: int, user_ids: list):
    """Testa acesso com cache-aside."""
    print("\n" + "=" * 60)
    print("  BENCHMARK: COM CACHE (Cache-Aside + LRU)")
    print("=" * 60)

    latencias = []
    hits_por_bloco = []
    bloco_size = num_requests // 10
    inicio = time.time()

    for i in range(num_requests):
        user_id = random.choice(user_ids)
        t0 = time.time()
        service.get_user(user_id)
        latencias.append(time.time() - t0)

        # Rastreia hit ratio por bloco de requests
        if (i + 1) % bloco_size == 0:
            stats = service.cache.stats()
            hits_por_bloco.append(stats["hit_ratio"])

    duracao = time.time() - inicio
    latencias.sort()
    stats = service.cache.stats()

    print(f"  Requests:     {num_requests}")
    print(f"  Duracao:      {duracao:.2f}s")
    print(f"  Throughput:   {num_requests / duracao:.1f} req/s")
    print(f"  Latencia avg: {sum(latencias) / len(latencias) * 1000:.1f}ms")
    print(f"  Latencia p50: {latencias[len(latencias) // 2] * 1000:.1f}ms")
    print(f"  Latencia p99: {latencias[int(len(latencias) * 0.99)] * 1000:.1f}ms")
    print(f"  Cache hits:   {stats['hits']}")
    print(f"  Cache misses: {stats['misses']}")
    print(f"  Hit ratio:    {stats['hit_ratio']}")
    print(f"  DB reads:     {service.db.read_count}")
    print("=" * 60)

    # Mostra evolucao do hit ratio
    print("\n  Evolucao do Hit Ratio ao longo do tempo:")
    print("  " + "-" * 45)
    for idx, ratio in enumerate(hits_por_bloco, 1):
        bloco_num = idx * bloco_size
        bar_len = int(float(ratio.replace("%", "")) / 2)
        bar = "█" * bar_len
        print(f"  Req {bloco_num:>5}: {ratio:>6} |{bar}")
    print("  " + "-" * 45)

    return duracao


def benchmark_write_through(service: WriteThroughService, num_reads: int,
                             num_writes: int, user_ids: list):
    """Testa write-through com mix de leituras e escritas."""
    print("\n" + "=" * 60)
    print("  BENCHMARK: WRITE-THROUGH")
    print("=" * 60)

    latencias_read = []
    latencias_write = []
    inicio = time.time()

    # Mistura reads e writes
    operacoes = (["read"] * num_reads) + (["write"] * num_writes)
    random.shuffle(operacoes)

    for op in operacoes:
        user_id = random.choice(user_ids)
        t0 = time.time()

        if op == "read":
            service.get_user(user_id)
            latencias_read.append(time.time() - t0)
        else:
            service.update_user(user_id, {"score": random.randint(0, 1000)})
            latencias_write.append(time.time() - t0)

    duracao = time.time() - inicio
    stats = service.cache.stats()

    print(f"  Total ops:    {num_reads + num_writes}")
    print(f"  Reads:        {num_reads}")
    print(f"  Writes:       {num_writes}")
    print(f"  Duracao:      {duracao:.2f}s")
    print(f"  Cache stats:  {stats['hit_ratio']} hit ratio")
    if latencias_read:
        latencias_read.sort()
        print(f"  Read avg:     {sum(latencias_read) / len(latencias_read) * 1000:.1f}ms")
    if latencias_write:
        latencias_write.sort()
        print(f"  Write avg:    {sum(latencias_write) / len(latencias_write) * 1000:.1f}ms")
    print("=" * 60)

    return duracao


# ============================================================
# EXECUCAO PRINCIPAL
# ============================================================

if __name__ == "__main__":
    print("\n" + "╔" + "═" * 58 + "╗")
    print("║" + "  LAB 6: CACHING - Do Zero ao Hero".center(58) + "║")
    print("╚" + "═" * 58 + "╝")

    # Configuracao
    NUM_REQUESTS = 200
    CACHE_CAPACITY = 50
    NUM_UNIQUE_USERS = 30  # 30 usuarios unicos (cabe no cache de 50)

    # Distribuicao Pareto: alguns usuarios sao MUITO mais acessados
    # Simula a regra 80/20
    popular_users = list(range(1, 7))        # 6 usuarios "famosos" (20%)
    normal_users = list(range(7, NUM_UNIQUE_USERS + 1))  # Resto (80%)

    # 80% dos acessos vao para os 20% de usuarios populares
    user_ids = (popular_users * 8 + normal_users * 2)

    # ---- Teste 1: Sem cache ----
    db1 = SlowDatabase()
    tempo_sem = benchmark_sem_cache(db1, NUM_REQUESTS, user_ids)

    # ---- Teste 2: Com cache (Cache-Aside) ----
    db2 = SlowDatabase()
    cache2 = LRUCache(capacity=CACHE_CAPACITY, default_ttl=300)
    service2 = CacheAsideService(db2, cache2)
    tempo_com = benchmark_com_cache(service2, NUM_REQUESTS, user_ids)

    # ---- Teste 3: Write-Through ----
    db3 = SlowDatabase()
    cache3 = LRUCache(capacity=CACHE_CAPACITY, default_ttl=300)
    service3 = WriteThroughService(db3, cache3)
    benchmark_write_through(service3, num_reads=150, num_writes=50, user_ids=user_ids)

    # ---- Resultado Final ----
    speedup = tempo_sem / tempo_com if tempo_com > 0 else 0
    print("\n" + "╔" + "═" * 58 + "╗")
    print("║" + "  RESULTADO FINAL".center(58) + "║")
    print("╠" + "═" * 58 + "╣")
    print("║" + f"  Sem cache:  {tempo_sem:.2f}s".ljust(58) + "║")
    print("║" + f"  Com cache:  {tempo_com:.2f}s".ljust(58) + "║")
    print("║" + f"  Speedup:    {speedup:.1f}x mais rapido!".ljust(58) + "║")
    print("╚" + "═" * 58 + "╝")

    print("\n  Moral da historia:")
    print("  Cache-aside com LRU transformou um sistema de ~5 req/s")
    print("  em um sistema de ~100+ req/s com a mesma infra.")
    print("  Isso e o poder do cache!\n")
```

### Como rodar:

```bash
# Nenhuma dependencia externa! Python puro.
python labs/lab_06_cache.py
```

### Resultado esperado:

```
╔══════════════════════════════════════════════════════════╗
║              LAB 6: CACHING - Do Zero ao Hero           ║
╚══════════════════════════════════════════════════════════╝

==========================================================
  BENCHMARK: SEM CACHE (direto no DB)
==========================================================
  Requests:     200
  Duracao:      40.12s
  Throughput:   5.0 req/s
  Latencia avg: 200.3ms
  Latencia p50: 199.5ms
  Latencia p99: 295.1ms
  DB reads:     200
==========================================================

==========================================================
  BENCHMARK: COM CACHE (Cache-Aside + LRU)
==========================================================
  Requests:     200
  Duracao:      6.83s
  Throughput:   29.3 req/s
  Latencia avg: 33.2ms
  Latencia p50: 0.1ms      <-- Cache hits sao INSTANTANEOS
  Latencia p99: 280.4ms    <-- Misses ainda vao ao DB
  Cache hits:   170
  Cache misses: 30
  Hit ratio:    85.0%
  DB reads:     30          <-- Reduziu 85% da carga no DB!
==========================================================

  Evolucao do Hit Ratio ao longo do tempo:
  ---------------------------------------------
  Req    20:  25.0% |████████████
  Req    40:  55.0% |███████████████████████████
  Req    60:  68.3% |██████████████████████████████████
  Req    80:  75.0% |█████████████████████████████████████
  Req   100:  79.0% |███████████████████████████████████████
  Req   120:  81.7% |████████████████████████████████████████
  Req   140:  83.6% |█████████████████████████████████████████
  Req   160:  84.4% |██████████████████████████████████████████
  Req   180:  85.0% |██████████████████████████████████████████
  Req   200:  85.0% |██████████████████████████████████████████
  ---------------------------------------------

╔══════════════════════════════════════════════════════════╗
║                    RESULTADO FINAL                      ║
╠══════════════════════════════════════════════════════════╣
║  Sem cache:  40.12s                                     ║
║  Com cache:  6.83s                                      ║
║  Speedup:    5.9x mais rapido!                          ║
╚══════════════════════════════════════════════════════════╝
```

**Observe:** O hit ratio comeca BAIXO (cache frio) e vai subindo conforme o cache
"esquenta". Isso e o comportamento classico do Cache-Aside / Lazy Loading!

---

## Desafio 6: Cache Multi-Nivel com Redis

> **Missao:** Implemente um cache de dois niveis:
> - **L1:** In-process (dicionario Python, ultra-rapido)
> - **L2:** Redis (compartilhado entre instancias)
> - **Invalidacao:** TTL-based (L1 com TTL curto, L2 com TTL longo)
> - **Infra:** docker-compose com Redis
> - **Metricas:** Meca a diferenca entre L1 hit, L2 hit e cache miss

### docker-compose.yml

```yaml
# arquivo: exercicios/desafio_06/docker-compose.yml
services:
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    command: redis-server --maxmemory 100mb --maxmemory-policy allkeys-lru
```

### Esqueleto do desafio

```python
# arquivo: exercicios/desafio_06/multi_level_cache.py
"""
DESAFIO 6: Cache Multi-Nivel (L1 + L2 Redis)
==============================================
Instrucoes:
1. Suba o Redis: docker-compose up -d
2. Implemente a classe MultiLevelCache
3. Meca: L1 hit (~0.001ms) vs L2 hit (~1ms) vs DB miss (~200ms)
4. BONUS: Adicione invalidacao por pub/sub do Redis

Comandos uteis:
  pip install redis
  docker-compose up -d
  docker-compose down
"""

import redis
import json
import time
from collections import OrderedDict

# TODO: Implemente a classe MultiLevelCache
class MultiLevelCache:
    def __init__(self, l1_capacity=100, l1_ttl=10, l2_ttl=300):
        """
        L1: In-process LRU (rapido, pequeno, TTL curto)
        L2: Redis (mais lento, grande, TTL longo, compartilhado)
        """
        # TODO: Inicialize o L1 (use a classe LRUCache do lab)
        # TODO: Inicialize o L2 (conexao Redis)
        pass

    def get(self, key: str):
        """
        Hierarquia de busca:
        1. Tenta L1 (in-process) -> ~0.001ms
        2. Se miss, tenta L2 (Redis) -> ~1ms
        3. Se miss, retorna None (caller busca do DB) -> ~200ms

        Se encontrar no L2, promove para L1!
        """
        # TODO: Implemente a hierarquia de busca
        pass

    def set(self, key: str, value, ttl_l1=None, ttl_l2=None):
        """Escreve em AMBOS os niveis."""
        # TODO: Escreve no L1 e no L2 (Redis com json.dumps)
        pass

    def invalidate(self, key: str):
        """Remove de AMBOS os niveis."""
        # TODO: Invalida L1 e L2
        pass

    def stats(self):
        """Retorna metricas de ambos os niveis."""
        # TODO: Retorne hits/misses de L1 e L2
        pass


# TODO: Benchmark comparativo
# Meca o tempo de:
#   - 1000 L1 hits
#   - 1000 L2 hits (invalide L1 antes)
#   - 1000 DB misses (invalide L1 e L2)
# Resultado esperado:
#   L1 hit:    ~0.001ms (1 microsegundo)
#   L2 hit:    ~0.5-1ms
#   DB miss:   ~100-300ms
#   Diferenca: L1 e ~100.000x mais rapido que DB!
```

---

## Reflexao da Fase 6

Antes de seguir, responda em **uma frase**:

> "Por que 'cache invalidation' e considerado um dos problemas mais dificeis da computacao?"

Se voce respondeu algo como *"Porque e impossivel garantir que TODOS os caches
em TODOS os niveis estejam perfeitamente sincronizados com a fonte de verdade
em tempo real, e qualquer decisao de quando invalidar envolve um tradeoff entre
consistencia e performance"*, voce entendeu o drama.

---

## Conexao com o Livro

| Topico desta fase | Referencia no livro |
|---|---|
| Beneficios do caching | Cap. 4 - Benefits of Caching, p. 32-33 |
| Politicas de evicao | Cap. 4 - Eviction Policies, p. 33-35 |
| Invalidacao de cache | Cap. 4 - Invalidation, p. 36-37 |
| Estrategias de cache | Cap. 4 - Strategies, p. 38-41 |
| Deployment de cache | Cap. 4 - Deployment, p. 41-43 |
| Mecanismos de cache | Cap. 4 - Mechanisms, p. 43-44 |

---

**Proximo:** [Fase 7 - A Rede Global](../fase-07-a-rede-global/README.md) - CDN, Edge Computing e como servir conteudo para o mundo inteiro
