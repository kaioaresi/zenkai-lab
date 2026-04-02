# -*- coding: utf-8 -*-
"""
session_store.py - Gerenciamento de sessoes com Redis

Em vez de guardar sessoes no servidor (que nao escala),
guardamos no Redis. Qualquer instancia do app pode ler a sessao.
"""

import redis
import json
import uuid
import time


r = redis.Redis(host="localhost", port=6379, decode_responses=True)

SESSION_TTL = 1800  # 30 minutos


def criar_sessao(usuario_id: str, dados: dict) -> str:
    """Cria uma nova sessao e retorna o session_id."""
    session_id = str(uuid.uuid4())

    sessao = {
        "usuario_id": usuario_id,
        "criado_em": time.time(),
        "dados": json.dumps(dados),
    }

    # HSET salva como hash (estrutura ideal pra sessoes)
    r.hset(f"sessao:{session_id}", mapping=sessao)
    r.expire(f"sessao:{session_id}", SESSION_TTL)

    # Indice reverso: saber qual sessao pertence a qual usuario
    r.set(f"usuario_sessao:{usuario_id}", session_id, ex=SESSION_TTL)

    print(f"[+] Sessao criada: {session_id[:8]}... para usuario {usuario_id}")
    return session_id


def obter_sessao(session_id: str) -> dict | None:
    """Busca uma sessao pelo session_id."""
    sessao = r.hgetall(f"sessao:{session_id}")

    if not sessao:
        print(f"[-] Sessao {session_id[:8]}... nao encontrada ou expirada")
        return None

    # Renovar TTL a cada acesso (sliding expiration)
    r.expire(f"sessao:{session_id}", SESSION_TTL)

    print(f"[+] Sessao encontrada para usuario {sessao['usuario_id']}")
    return sessao


def destruir_sessao(session_id: str) -> None:
    """Remove uma sessao (logout)."""
    sessao = r.hgetall(f"sessao:{session_id}")

    if sessao:
        r.delete(f"sessao:{session_id}")
        r.delete(f"usuario_sessao:{sessao['usuario_id']}")
        print(f"[+] Sessao {session_id[:8]}... destruida")


# --- Teste ---
if __name__ == "__main__":
    # Simular login
    sid = criar_sessao("joao_123", {"role": "admin", "tema": "dark"})

    # Simular request autenticado
    sessao = obter_sessao(sid)
    print(f"    Dados: {sessao}")

    # Simular logout
    destruir_sessao(sid)

    # Tentar acessar sessao destruida
    obter_sessao(sid)
