# -*- coding: utf-8 -*-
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
