# -*- coding: utf-8 -*-
"""
rate_limiter.py - Limitador de taxa com Redis

Implementa o padrao "Fixed Window Counter":
- Cada janela de tempo tem um contador
- Se o contador excede o limite, bloqueia
- O contador expira automaticamente (EXPIRE)
"""

import redis
import time


r = redis.Redis(host="localhost", port=6379, decode_responses=True)


def verificar_rate_limit(
    identificador: str,
    limite: int = 10,
    janela_segundos: int = 60,
) -> dict:
    """
    Verifica se o identificador (IP, user_id, API key) excedeu o limite.

    Retorna:
        {"permitido": bool, "restante": int, "reset_em": int}
    """
    chave = f"rate_limit:{identificador}:{int(time.time()) // janela_segundos}"

    # INCR atomico: incrementa e retorna o novo valor
    contagem = r.incr(chave)

    # Se e o primeiro request nessa janela, seta o TTL
    if contagem == 1:
        r.expire(chave, janela_segundos)

    ttl = r.ttl(chave)
    restante = max(0, limite - contagem)
    permitido = contagem <= limite

    status = "PERMITIDO" if permitido else "BLOQUEADO"
    print(
        f"[{status}] {identificador}: "
        f"{contagem}/{limite} requests "
        f"(restante: {restante}, reset em: {ttl}s)"
    )

    return {
        "permitido": permitido,
        "restante": restante,
        "reset_em": ttl,
    }


def rate_limit_sliding_window(
    identificador: str,
    limite: int = 10,
    janela_segundos: int = 60,
) -> bool:
    """
    Rate limiter com Sliding Window Log (mais preciso).
    Usa um Sorted Set onde o score e o timestamp.
    """
    agora = time.time()
    chave = f"rate_limit_sw:{identificador}"

    pipeline = r.pipeline()

    # Remover entries mais velhas que a janela
    pipeline.zremrangebyscore(chave, 0, agora - janela_segundos)

    # Contar entries na janela atual
    pipeline.zcard(chave)

    # Adicionar o request atual
    pipeline.zadd(chave, {f"{agora}": agora})

    # Setar expiracao da chave
    pipeline.expire(chave, janela_segundos)

    resultados = pipeline.execute()
    contagem = resultados[1]  # resultado do ZCARD

    permitido = contagem < limite
    status = "PERMITIDO" if permitido else "BLOQUEADO"
    print(
        f"[{status}] (sliding) {identificador}: "
        f"{contagem}/{limite} requests na janela"
    )

    return permitido


# --- Teste ---
if __name__ == "__main__":
    print("=== Fixed Window Rate Limiter ===\n")

    # Simular 15 requests de um mesmo IP (limite: 10/minuto)
    for i in range(15):
        verificar_rate_limit("192.168.1.100", limite=10, janela_segundos=60)
        time.sleep(0.1)

    print("\n=== Sliding Window Rate Limiter ===\n")

    for i in range(15):
        rate_limit_sliding_window("192.168.1.200", limite=10, janela_segundos=60)
        time.sleep(0.1)
