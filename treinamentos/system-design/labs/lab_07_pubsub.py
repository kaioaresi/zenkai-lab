# -*- coding: utf-8 -*-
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
