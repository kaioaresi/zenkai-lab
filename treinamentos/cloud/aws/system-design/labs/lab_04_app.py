# -*- coding: utf-8 -*-
"""
LAB 4: App Web que Simula Processamento Pesado
================================================
Cada request "processa" dados (simula CPU-bound work).
Vamos medir o throughput com 1 instancia e depois com 4.
"""

from fastapi import FastAPI
import time
import os
import hashlib

app = FastAPI(title="App Escalavel")

INSTANCE_ID = os.getenv("INSTANCE_ID", "solo")


def trabalho_pesado(dados: str) -> str:
    """
    Simula processamento CPU-bound.
    Em producao, isso poderia ser: redimensionar imagem,
    processar pagamento, gerar relatorio, etc.
    """
    resultado = dados
    for _ in range(50000):
        resultado = hashlib.sha256(resultado.encode()).hexdigest()
    return resultado


@app.get("/health")
def health():
    return {"status": "ok", "instance": INSTANCE_ID}


@app.post("/processar/{dados}")
def processar(dados: str):
    """Processa dados e retorna resultado com ID da instancia."""
    inicio = time.time()
    resultado = trabalho_pesado(dados)
    duracao = time.time() - inicio

    return {
        "instance": INSTANCE_ID,
        "dados": dados,
        "hash": resultado[:16],
        "tempo_processamento": f"{duracao:.3f}s"
    }


@app.get("/info")
def info():
    """Mostra informacoes da instancia."""
    return {
        "instance_id": INSTANCE_ID,
        "pid": os.getpid(),
        "hostname": os.uname().nodename
    }
