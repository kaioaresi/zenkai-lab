# -*- coding: utf-8 -*-
"""
LAB 5: Teorema CAP na Pratica
==============================
Um key-value store distribuido com 3 nos que demonstra
o teorema CAP quando uma particao de rede acontece.

Voce vai ver COM SEUS PROPRIOS OLHOS:
- Modo CP: rejeita escritas quando nao consegue replicar (consistente, mas indisponivel)
- Modo AP: aceita escritas mesmo sem replicar (disponivel, mas inconsistente)

Requisitos:
    pip install fastapi uvicorn httpx
"""

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import httpx
import asyncio
import time
import statistics
import random
from typing import Optional
from collections import defaultdict
import threading
import uvicorn
import sys
import json


# =============================================================
# CONFIGURACAO DO CLUSTER
# =============================================================

class NodeConfig:
    """Configuracao de um no do cluster."""
    def __init__(self, node_id: int, port: int, peers: list[tuple[int, int]]):
        self.node_id = node_id
        self.port = port
        self.peers = peers  # lista de (node_id, porta)


# =============================================================
# KEY-VALUE STORE DISTRIBUIDO
# =============================================================

class DistributedKVStore:
    """
    Key-Value Store distribuido que demonstra o teorema CAP.

    Dois modos de operacao:
    - CP (Consistent + Partition-tolerant): rejeita escrita se nao
      consegue replicar para a maioria dos nos
    - AP (Available + Partition-tolerant): aceita escrita mesmo sem
      conseguir replicar, resultando em inconsistencia temporaria
    """

    def __init__(self, config: NodeConfig, mode: str = "CP"):
        self.config = config
        self.mode = mode  # "CP" ou "AP"
        self.data: dict[str, dict] = {}
        self.version_clock: dict[str, int] = defaultdict(int)

        # Simulacao de particao de rede
        self.blocked_peers: set[int] = set()

        # Metricas
        self.metrics = {
            "writes_total": 0,
            "writes_success": 0,
            "writes_failed": 0,
            "reads_total": 0,
            "reads_consistent": 0,
            "reads_stale": 0,
            "replication_success": 0,
            "replication_failed": 0,
            "latencies": [],
        }

    def block_peer(self, peer_id: int):
        """Simula particao de rede: bloqueia comunicacao com um peer."""
        self.blocked_peers.add(peer_id)
        print(f"[NO {self.config.node_id}] PARTICAO: comunicacao com No {peer_id} BLOQUEADA")

    def unblock_peer(self, peer_id: int):
        """Remove particao de rede simulada."""
        self.blocked_peers.discard(peer_id)
        print(f"[NO {self.config.node_id}] RECUPERACAO: comunicacao com No {peer_id} RESTAURADA")

    def unblock_all(self):
        """Remove todas as particoes."""
        self.blocked_peers.clear()
        print(f"[NO {self.config.node_id}] TODAS as particoes removidas")

    async def put(self, key: str, value: str) -> dict:
        """
        Escreve um valor.
        - Modo CP: so confirma se conseguiu replicar para maioria
        - Modo AP: confirma sempre, replica em background
        """
        start_time = time.time()
        self.metrics["writes_total"] += 1

        # Incrementa version clock
        self.version_clock[key] += 1
        version = self.version_clock[key]

        entry = {
            "value": value,
            "version": version,
            "timestamp": time.time(),
            "origin_node": self.config.node_id,
        }

        if self.mode == "CP":
            result = await self._put_cp(key, entry)
        else:
            result = await self._put_ap(key, entry)

        latency = (time.time() - start_time) * 1000  # em ms
        self.metrics["latencies"].append(latency)
        return result

    async def _put_cp(self, key: str, entry: dict) -> dict:
        """
        Modo CP: Consistency + Partition tolerance.
        Requer que a MAIORIA dos nos confirme antes de retornar sucesso.
        Se nao conseguir -> REJEITA a escrita (perde disponibilidade).
        """
        # Salva localmente
        self.data[key] = entry

        # Tenta replicar para os peers
        total_nodes = len(self.config.peers) + 1  # peers + eu
        quorum = (total_nodes // 2) + 1  # maioria
        acks = 1  # eu mesmo ja confirmei

        for peer_id, peer_port in self.config.peers:
            if peer_id in self.blocked_peers:
                print(f"[NO {self.config.node_id}] CP: No {peer_id} BLOQUEADO (particao)")
                self.metrics["replication_failed"] += 1
                continue

            try:
                async with httpx.AsyncClient(timeout=2.0) as client:
                    resp = await client.post(
                        f"http://localhost:{peer_port}/internal/replicate",
                        json={"key": key, "entry": entry}
                    )
                    if resp.status_code == 200:
                        acks += 1
                        self.metrics["replication_success"] += 1
            except Exception as e:
                print(f"[NO {self.config.node_id}] CP: Falha ao replicar para No {peer_id}: {e}")
                self.metrics["replication_failed"] += 1

        if acks >= quorum:
            self.metrics["writes_success"] += 1
            return {
                "status": "ok",
                "mode": "CP",
                "key": key,
                "version": entry["version"],
                "acks": acks,
                "quorum": quorum,
                "message": f"Escrita confirmada por {acks}/{total_nodes} nos (quorum={quorum})"
            }
        else:
            # Rollback local (nao atingiu quorum)
            del self.data[key]
            self.version_clock[key] -= 1
            self.metrics["writes_failed"] += 1
            raise HTTPException(
                status_code=503,
                detail={
                    "status": "error",
                    "mode": "CP",
                    "key": key,
                    "acks": acks,
                    "quorum": quorum,
                    "message": f"ESCRITA REJEITADA: apenas {acks}/{total_nodes} nos confirmaram "
                               f"(necessario {quorum}). Consistencia > Disponibilidade."
                }
            )

    async def _put_ap(self, key: str, entry: dict) -> dict:
        """
        Modo AP: Availability + Partition tolerance.
        SEMPRE aceita a escrita localmente. Tenta replicar, mas nao exige.
        Se nao conseguir replicar -> dados ficam INCONSISTENTES entre nos.
        """
        # Salva localmente SEMPRE
        self.data[key] = entry
        self.metrics["writes_success"] += 1

        # Tenta replicar (best effort)
        replicated_to = []
        for peer_id, peer_port in self.config.peers:
            if peer_id in self.blocked_peers:
                print(f"[NO {self.config.node_id}] AP: No {peer_id} BLOQUEADO, "
                      f"dado ficara INCONSISTENTE")
                self.metrics["replication_failed"] += 1
                continue

            try:
                async with httpx.AsyncClient(timeout=2.0) as client:
                    resp = await client.post(
                        f"http://localhost:{peer_port}/internal/replicate",
                        json={"key": key, "entry": entry}
                    )
                    if resp.status_code == 200:
                        replicated_to.append(peer_id)
                        self.metrics["replication_success"] += 1
            except Exception:
                self.metrics["replication_failed"] += 1

        return {
            "status": "ok",
            "mode": "AP",
            "key": key,
            "version": entry["version"],
            "replicated_to": replicated_to,
            "warning": "Dado aceito localmente. Pode estar INCONSISTENTE em outros nos."
                       if len(replicated_to) < len(self.config.peers) else None,
            "message": f"Escrita aceita! Replicada para {len(replicated_to)}/{len(self.config.peers)} peers."
        }

    def get(self, key: str) -> dict:
        """Le um valor do store local."""
        self.metrics["reads_total"] += 1

        if key not in self.data:
            raise HTTPException(status_code=404, detail=f"Chave '{key}' nao encontrada")

        entry = self.data[key]
        return {
            "key": key,
            "value": entry["value"],
            "version": entry["version"],
            "origin_node": entry["origin_node"],
            "served_by": self.config.node_id,
            "mode": self.mode,
        }

    def replicate(self, key: str, entry: dict):
        """Recebe replicacao de outro no."""
        current = self.data.get(key)

        # Last-write-wins baseado em version
        if current is None or entry["version"] > current["version"]:
            self.data[key] = entry
            return True
        return False

    def get_percentiles(self) -> dict:
        """Calcula percentis de latencia."""
        lats = sorted(self.metrics["latencies"])
        if not lats:
            return {"p50": 0, "p90": 0, "p95": 0, "p99": 0}

        def percentile(data, p):
            k = (len(data) - 1) * (p / 100)
            f = int(k)
            c = f + 1 if f + 1 < len(data) else f
            d = k - f
            return data[f] + d * (data[c] - data[f])

        return {
            "p50": round(percentile(lats, 50), 2),
            "p90": round(percentile(lats, 90), 2),
            "p95": round(percentile(lats, 95), 2),
            "p99": round(percentile(lats, 99), 2),
            "min": round(min(lats), 2),
            "max": round(max(lats), 2),
            "count": len(lats),
        }


# =============================================================
# API REST PARA CADA NO
# =============================================================

def create_node_app(config: NodeConfig, mode: str = "CP") -> FastAPI:
    """Cria a aplicacao FastAPI para um no do cluster."""

    app = FastAPI(title=f"KV Store - No {config.node_id} ({mode})")
    store = DistributedKVStore(config, mode)

    class PutRequest(BaseModel):
        value: str

    class ReplicateRequest(BaseModel):
        key: str
        entry: dict

    @app.post("/kv/{key}")
    async def put_value(key: str, req: PutRequest):
        """Escreve um valor no store distribuido."""
        return await store.put(key, req.value)

    @app.get("/kv/{key}")
    def get_value(key: str):
        """Le um valor do store local."""
        return store.get(key)

    @app.get("/kv")
    def list_all():
        """Lista todos os dados locais."""
        return {
            "node_id": config.node_id,
            "mode": mode,
            "data": {
                k: {"value": v["value"], "version": v["version"]}
                for k, v in store.data.items()
            }
        }

    @app.post("/internal/replicate")
    def receive_replication(req: ReplicateRequest):
        """Endpoint interno para receber replicacoes."""
        success = store.replicate(req.key, req.entry)
        return {"replicated": success}

    # ---- Controle de particao (simulacao) ----

    @app.post("/partition/block/{peer_id}")
    def block_peer(peer_id: int):
        """Simula particao de rede com um peer."""
        store.block_peer(peer_id)
        return {"status": f"No {peer_id} BLOQUEADO para No {config.node_id}"}

    @app.post("/partition/unblock/{peer_id}")
    def unblock_peer(peer_id: int):
        """Remove particao simulada."""
        store.unblock_peer(peer_id)
        return {"status": f"No {peer_id} DESBLOQUEADO para No {config.node_id}"}

    @app.post("/partition/unblock-all")
    def unblock_all():
        """Remove todas as particoes."""
        store.unblock_all()
        return {"status": "Todas as particoes removidas"}

    # ---- Metricas ----

    @app.get("/metrics")
    def get_metrics():
        """Retorna metricas do no."""
        return {
            "node_id": config.node_id,
            "mode": mode,
            "metrics": {
                "writes_total": store.metrics["writes_total"],
                "writes_success": store.metrics["writes_success"],
                "writes_failed": store.metrics["writes_failed"],
                "reads_total": store.metrics["reads_total"],
                "replication_success": store.metrics["replication_success"],
                "replication_failed": store.metrics["replication_failed"],
            },
            "latency_percentiles_ms": store.get_percentiles(),
        }

    @app.post("/mode/{new_mode}")
    def change_mode(new_mode: str):
        """Muda o modo entre CP e AP em runtime."""
        if new_mode not in ("CP", "AP"):
            raise HTTPException(status_code=400, detail="Modo deve ser CP ou AP")
        store.mode = new_mode
        return {"status": f"Modo alterado para {new_mode}", "node_id": config.node_id}

    return app


# =============================================================
# INICIALIZACAO DO CLUSTER (3 NOS)
# =============================================================

def start_cluster(mode: str = "CP"):
    """
    Inicia um cluster com 3 nos nas portas 8001, 8002, 8003.
    """
    nodes = [
        NodeConfig(1, 8001, [(2, 8002), (3, 8003)]),
        NodeConfig(2, 8002, [(1, 8001), (3, 8003)]),
        NodeConfig(3, 8003, [(1, 8001), (2, 8002)]),
    ]

    threads = []
    for node_config in nodes:
        app = create_node_app(node_config, mode)

        def run_node(a=app, p=node_config.port):
            uvicorn.run(a, host="0.0.0.0", port=p, log_level="warning")

        t = threading.Thread(target=run_node, daemon=True)
        t.start()
        threads.append(t)
        print(f"[CLUSTER] No {node_config.node_id} iniciado na porta {node_config.port} (modo {mode})")

    return threads


if __name__ == "__main__":
    mode = sys.argv[1].upper() if len(sys.argv) > 1 else "CP"
    print(f"\n{'='*60}")
    print(f"  CLUSTER KEY-VALUE STORE - MODO {mode}")
    print(f"  3 nos: http://localhost:8001, :8002, :8003")
    print(f"{'='*60}\n")

    threads = start_cluster(mode)

    # Mantem o processo principal rodando
    try:
        while True:
            time.sleep(1)
    except KeyboardInterrupt:
        print("\n[CLUSTER] Encerrando...")
