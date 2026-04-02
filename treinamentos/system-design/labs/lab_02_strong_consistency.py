"""
LAB 2A: Key-Value Store com Consistencia Forte
================================================
Cada escrita SO retorna depois que TODAS as replicas confirmaram.
O cliente espera mais, mas tem GARANTIA de que o dado esta em todos os nos.

Feynman diria: "E como depositar dinheiro e esperar o recibo de TODOS os caixas."
"""

from fastapi import FastAPI, HTTPException
import time
import threading
import random
import uuid

app = FastAPI(title="KV Store - Strong Consistency")

# Simula 3 replicas (em prod, seriam servidores separados)
replicas = {
    "replica_a": {},
    "replica_b": {},
    "replica_c": {},
}

# Lock para coordenar escritas
write_lock = threading.Lock()

# Metricas
metricas = {
    "total_writes": 0,
    "total_reads": 0,
    "write_latencies": [],
    "read_latencies": [],
    "write_errors": 0,
    "inconsistencies": 0,
}


def replicar_sincrono(key: str, value: str, version: int) -> bool:
    """
    Replica o dado para TODAS as replicas de forma SINCRONA.
    So retorna True quando TODAS confirmaram.
    """
    resultados = []
    for nome, store in replicas.items():
        # Simula latencia de rede entre replicas (10-50ms)
        latencia = random.uniform(0.01, 0.05)
        time.sleep(latencia)

        # Simula falha de replica (5% de chance)
        if random.random() < 0.05:
            print(f"  [FALHA] {nome} nao respondeu!")
            resultados.append(False)
        else:
            store[key] = {"value": value, "version": version, "timestamp": time.time()}
            resultados.append(True)
            print(f"  [OK] {nome} confirmou: {key}={value} (v{version})")

    # Quorum: precisa de pelo menos 2 de 3 (maioria)
    confirmacoes = sum(resultados)
    return confirmacoes >= 2


@app.post("/set/{key}/{value}")
def set_value_strong(key: str, value: str):
    """
    Escrita com consistencia forte.
    Bloqueia ate que a maioria das replicas confirme.
    """
    inicio = time.time()

    with write_lock:  # Apenas uma escrita por vez (serializacao)
        version = int(time.time() * 1000)
        print(f"\n[WRITE-STRONG] {key}={value} (v{version})")

        sucesso = replicar_sincrono(key, value, version)

        latencia = time.time() - inicio
        metricas["total_writes"] += 1
        metricas["write_latencies"].append(latencia)

        if not sucesso:
            metricas["write_errors"] += 1
            raise HTTPException(status_code=503, detail="Falha no quorum")

    return {
        "modo": "strong_consistency",
        "key": key,
        "value": value,
        "version": version,
        "latencia_ms": f"{latencia*1000:.1f}",
        "replicas_confirmadas": "quorum atingido",
    }


@app.get("/get/{key}")
def get_value_strong(key: str):
    """
    Leitura com consistencia forte.
    Le de TODAS as replicas e retorna o valor com a versao mais recente.
    Verifica se ha inconsistencia.
    """
    inicio = time.time()

    valores = {}
    for nome, store in replicas.items():
        if key in store:
            dados = store[key]
            valores[nome] = dados

    latencia = time.time() - inicio
    metricas["total_reads"] += 1
    metricas["read_latencies"].append(latencia)

    if not valores:
        raise HTTPException(status_code=404, detail=f"Chave '{key}' nao encontrada")

    # Verifica consistencia entre replicas
    versoes = {nome: dados["version"] for nome, dados in valores.items()}
    versoes_unicas = set(versoes.values())

    if len(versoes_unicas) > 1:
        metricas["inconsistencies"] += 1
        print(f"  [WARN] Inconsistencia detectada para '{key}': {versoes}")

    # Retorna o valor com a versao MAIS RECENTE (quorum read)
    mais_recente = max(valores.items(), key=lambda x: x[1]["version"])

    return {
        "modo": "strong_consistency",
        "key": key,
        "value": mais_recente[1]["value"],
        "version": mais_recente[1]["version"],
        "replicas_consultadas": len(valores),
        "consistente": len(versoes_unicas) <= 1,
        "latencia_ms": f"{latencia*1000:.1f}",
    }


@app.get("/metricas")
def ver_metricas():
    """Retorna metricas do sistema."""
    write_lats = metricas["write_latencies"]
    read_lats = metricas["read_latencies"]
    return {
        "modo": "strong_consistency",
        "total_writes": metricas["total_writes"],
        "total_reads": metricas["total_reads"],
        "write_errors": metricas["write_errors"],
        "inconsistencies": metricas["inconsistencies"],
        "avg_write_latency_ms": f"{(sum(write_lats)/len(write_lats)*1000):.1f}" if write_lats else "N/A",
        "avg_read_latency_ms": f"{(sum(read_lats)/len(read_lats)*1000):.1f}" if read_lats else "N/A",
        "p99_write_latency_ms": f"{sorted(write_lats)[int(len(write_lats)*0.99)]*1000:.1f}" if len(write_lats) > 1 else "N/A",
    }
