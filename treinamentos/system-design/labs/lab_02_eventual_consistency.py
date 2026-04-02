"""
LAB 2B: Key-Value Store com Consistencia Eventual
===================================================
Escrita retorna IMEDIATAMENTE apos gravar no lider.
Replicacao acontece em background (assincrona).

Feynman diria: "E como postar no Instagram - voce ve na hora,
seus amigos veem quando o feed atualizar."
"""

from fastapi import FastAPI, HTTPException
import time
import threading
import random
import uuid
from collections import deque

app = FastAPI(title="KV Store - Eventual Consistency")

# Simula 3 replicas
replicas = {
    "replica_a": {},  # LIDER - recebe as escritas
    "replica_b": {},
    "replica_c": {},
}

# Fila de replicacao (simula o log de replicacao)
fila_replicacao = deque()

# Metricas
metricas = {
    "total_writes": 0,
    "total_reads": 0,
    "write_latencies": [],
    "read_latencies": [],
    "replication_lag_ms": [],
    "stale_reads": 0,
}


def worker_replicacao():
    """
    Worker que replica dados do lider para as outras replicas.
    Roda em background - NAO bloqueia as escritas.
    Em producao, seria DynamoDB Streams ou CDC.
    """
    while True:
        if fila_replicacao:
            operacao = fila_replicacao.popleft()
            key = operacao["key"]
            value = operacao["value"]
            version = operacao["version"]
            timestamp_escrita = operacao["timestamp"]

            for nome in ["replica_b", "replica_c"]:
                # Simula latencia de rede (50-200ms - mais lenta que sincrona!)
                latencia = random.uniform(0.05, 0.2)
                time.sleep(latencia)

                replicas[nome][key] = {
                    "value": value,
                    "version": version,
                    "timestamp": time.time()
                }

                lag = (time.time() - timestamp_escrita) * 1000
                metricas["replication_lag_ms"].append(lag)
                print(f"  [REPL] {nome} atualizado: {key}={value} (lag: {lag:.0f}ms)")
        else:
            time.sleep(0.01)


# Inicia worker de replicacao
t = threading.Thread(target=worker_replicacao, daemon=True)
t.start()
print("[INIT] Worker de replicacao iniciado!")


@app.post("/set/{key}/{value}")
def set_value_eventual(key: str, value: str):
    """
    Escrita com consistencia eventual.
    Grava APENAS no lider e retorna IMEDIATAMENTE.
    Replicacao acontece em background.
    """
    inicio = time.time()

    version = int(time.time() * 1000)

    # Grava APENAS no lider (replica_a)
    replicas["replica_a"][key] = {
        "value": value,
        "version": version,
        "timestamp": time.time()
    }

    # Coloca na fila de replicacao (assincrono!)
    fila_replicacao.append({
        "key": key,
        "value": value,
        "version": version,
        "timestamp": time.time()
    })

    latencia = time.time() - inicio
    metricas["total_writes"] += 1
    metricas["write_latencies"].append(latencia)

    print(f"\n[WRITE-EVENTUAL] {key}={value} (v{version}) - {latencia*1000:.1f}ms")

    return {
        "modo": "eventual_consistency",
        "key": key,
        "value": value,
        "version": version,
        "latencia_ms": f"{latencia*1000:.1f}",
        "aviso": "Replicacao em andamento (assincrona)",
    }


@app.get("/get/{key}")
def get_value_eventual(key: str):
    """
    Leitura com consistencia eventual.
    Le de uma replica ALEATORIA (simula load balancing).
    Pode retornar dado DESATUALIZADO!
    """
    inicio = time.time()

    # Escolhe uma replica aleatoria (round-robin em prod)
    nome_replica = random.choice(list(replicas.keys()))
    store = replicas[nome_replica]

    latencia = time.time() - inicio
    metricas["total_reads"] += 1
    metricas["read_latencies"].append(latencia)

    if key not in store:
        # Tenta no lider como fallback
        if key in replicas["replica_a"]:
            metricas["stale_reads"] += 1
            return {
                "modo": "eventual_consistency",
                "key": key,
                "value": replicas["replica_a"][key]["value"],
                "fonte": "replica_a (fallback - outras replicas ainda nao tem)",
                "stale": True,
                "latencia_ms": f"{latencia*1000:.1f}",
            }
        raise HTTPException(status_code=404, detail=f"Chave '{key}' nao encontrada")

    # Verifica se o valor esta atualizado comparando com o lider
    valor_lider = replicas["replica_a"].get(key, {}).get("version", 0)
    valor_replica = store[key]["version"]
    is_stale = valor_replica < valor_lider

    if is_stale:
        metricas["stale_reads"] += 1

    return {
        "modo": "eventual_consistency",
        "key": key,
        "value": store[key]["value"],
        "version": store[key]["version"],
        "fonte": nome_replica,
        "stale": is_stale,
        "latencia_ms": f"{latencia*1000:.1f}",
    }


@app.get("/metricas")
def ver_metricas():
    """Retorna metricas do sistema."""
    write_lats = metricas["write_latencies"]
    read_lats = metricas["read_latencies"]
    rep_lags = metricas["replication_lag_ms"]
    return {
        "modo": "eventual_consistency",
        "total_writes": metricas["total_writes"],
        "total_reads": metricas["total_reads"],
        "stale_reads": metricas["stale_reads"],
        "stale_read_pct": f"{metricas['stale_reads']/max(metricas['total_reads'],1)*100:.1f}%",
        "avg_write_latency_ms": f"{(sum(write_lats)/len(write_lats)*1000):.1f}" if write_lats else "N/A",
        "avg_read_latency_ms": f"{(sum(read_lats)/len(read_lats)*1000):.1f}" if read_lats else "N/A",
        "avg_replication_lag_ms": f"{sum(rep_lags)/len(rep_lags):.0f}" if rep_lags else "N/A",
        "max_replication_lag_ms": f"{max(rep_lags):.0f}" if rep_lags else "N/A",
    }
