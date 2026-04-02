"""
LAB 1A: Pizzaria Sincrona
==========================
Cada pedido BLOQUEIA o servidor enquanto a pizza e preparada.
Simula o pior cenario: um pizzaiolo para todos os clientes.
"""

from fastapi import FastAPI
import time
import random

app = FastAPI(title="Pizzaria Sincrona")

# Simula "preparar pizza" (operacao lenta)
def preparar_pizza(pizza: str) -> dict:
    """Simula o tempo de preparo - BLOQUEIA o thread!"""
    tempo = random.uniform(1.0, 3.0)
    time.sleep(tempo)  # BLOQUEANTE!
    return {
        "pizza": pizza,
        "tempo_preparo": f"{tempo:.1f}s",
        "status": "pronta"
    }


@app.post("/pedido/{pizza}")
def fazer_pedido_sync(pizza: str):
    """
    Fluxo sincrono:
    1. Recebe pedido
    2. ESPERA a pizza ficar pronta (bloqueia!)
    3. Retorna para o cliente

    Problema: cliente fica travado esperando
    """
    print(f"[SYNC] Pedido recebido: {pizza}")
    resultado = preparar_pizza(pizza)  # BLOQUEIA AQUI
    print(f"[SYNC] Pizza pronta: {pizza}")
    return {"modo": "sincrono", **resultado}
