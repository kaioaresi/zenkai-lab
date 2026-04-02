# -*- coding: utf-8 -*-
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
        bar = "\u2588" * bar_len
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
    print("\n" + "\u2554" + "\u2550" * 58 + "\u2557")
    print("\u2551" + "  LAB 6: CACHING - Do Zero ao Hero".center(58) + "\u2551")
    print("\u255a" + "\u2550" * 58 + "\u255d")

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
    print("\n" + "\u2554" + "\u2550" * 58 + "\u2557")
    print("\u2551" + "  RESULTADO FINAL".center(58) + "\u2551")
    print("\u2560" + "\u2550" * 58 + "\u2563")
    print("\u2551" + f"  Sem cache:  {tempo_sem:.2f}s".ljust(58) + "\u2551")
    print("\u2551" + f"  Com cache:  {tempo_com:.2f}s".ljust(58) + "\u2551")
    print("\u2551" + f"  Speedup:    {speedup:.1f}x mais rapido!".ljust(58) + "\u2551")
    print("\u255a" + "\u2550" * 58 + "\u255d")

    print("\n  Moral da historia:")
    print("  Cache-aside com LRU transformou um sistema de ~5 req/s")
    print("  em um sistema de ~100+ req/s com a mesma infra.")
    print("  Isso e o poder do cache!\n")
