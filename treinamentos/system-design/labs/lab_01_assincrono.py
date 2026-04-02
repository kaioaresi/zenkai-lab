"""
LAB 1B: Pizzaria Assincrona
=============================
Pedido vai para uma FILA. Cliente recebe confirmacao instantanea.
Pizzas sao preparadas em background por workers independentes.
"""

from fastapi import FastAPI
import asyncio
import random
import uuid
from collections import deque
from threading import Thread
import time

app = FastAPI(title="Pizzaria Assincrona")

# Simula uma fila de mensagens (em prod, seria SQS)
fila_pedidos = deque()
pedidos_status = {}


def worker_pizzaiolo():
    """
    Worker que consome a fila de pedidos.
    Em producao, seria uma Lambda ou ECS task consumindo SQS.
    """
    while True:
        if fila_pedidos:
            pedido = fila_pedidos.popleft()
            pedido_id = pedido["id"]
            pizza = pedido["pizza"]

            print(f"[WORKER] Preparando: {pizza} (ID: {pedido_id})")
            pedidos_status[pedido_id] = "preparando"

            # Simula preparo (mas NAO bloqueia o servidor web!)
            tempo = random.uniform(1.0, 3.0)
            time.sleep(tempo)

            pedidos_status[pedido_id] = "pronta"
            print(f"[WORKER] Pronta: {pizza} (ID: {pedido_id}) em {tempo:.1f}s")
        else:
            time.sleep(0.1)  # Polling da fila


# Inicia 3 workers (3 pizzaiolos!)
for i in range(3):
    t = Thread(target=worker_pizzaiolo, daemon=True)
    t.start()
    print(f"[INIT] Pizzaiolo {i+1} pronto!")


@app.post("/pedido/{pizza}")
async def fazer_pedido_async(pizza: str):
    """
    Fluxo assincrono:
    1. Recebe pedido
    2. Coloca na FILA (instantaneo!)
    3. Retorna ID para o cliente acompanhar

    Cliente NAO espera a pizza ficar pronta.
    """
    pedido_id = str(uuid.uuid4())[:8]

    # Coloca na fila (em prod: sqs.send_message())
    fila_pedidos.append({"id": pedido_id, "pizza": pizza})
    pedidos_status[pedido_id] = "na_fila"

    print(f"[ASYNC] Pedido {pedido_id} na fila: {pizza}")

    return {
        "modo": "assincrono",
        "pedido_id": pedido_id,
        "pizza": pizza,
        "status": "na_fila",
        "mensagem": "Acompanhe em /status/{pedido_id}"
    }


@app.get("/status/{pedido_id}")
async def consultar_status(pedido_id: str):
    """Cliente consulta o status quando quiser (polling)."""
    status = pedidos_status.get(pedido_id, "nao_encontrado")
    return {"pedido_id": pedido_id, "status": status}


@app.get("/fila")
async def ver_fila():
    """Mostra o tamanho da fila."""
    return {
        "pedidos_na_fila": len(fila_pedidos),
        "total_processados": len(pedidos_status)
    }
