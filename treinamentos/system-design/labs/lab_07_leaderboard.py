# -*- coding: utf-8 -*-
"""
leaderboard.py - Ranking de jogadores com Redis Sorted Sets

Sorted Sets sao PERFEITOS pra leaderboards:
- ZADD adiciona/atualiza score em O(log N)
- ZREVRANGE retorna top N em O(log N + M)
- ZRANK retorna posicao em O(log N)
"""

import redis
import random


r = redis.Redis(host="localhost", port=6379, decode_responses=True)

LEADERBOARD_KEY = "game:leaderboard"


def adicionar_pontuacao(jogador: str, pontos: int) -> None:
    """Adiciona (ou incrementa) pontuacao de um jogador."""
    novo_score = r.zincrby(LEADERBOARD_KEY, pontos, jogador)
    posicao = r.zrevrank(LEADERBOARD_KEY, jogador)
    print(f"[+] {jogador}: +{pontos} pts (total: {int(novo_score)}, posicao: #{posicao + 1})")


def top_jogadores(n: int = 10) -> list:
    """Retorna os top N jogadores com suas pontuacoes."""
    resultado = r.zrevrange(LEADERBOARD_KEY, 0, n - 1, withscores=True)
    print(f"\n{'='*40}")
    print(f" TOP {n} JOGADORES")
    print(f"{'='*40}")
    for i, (jogador, score) in enumerate(resultado, 1):
        barra = "#" * int(score / 10)
        print(f" {i:>2}. {jogador:<15} {int(score):>6} pts  {barra}")
    print(f"{'='*40}\n")
    return resultado


def posicao_jogador(jogador: str) -> int | None:
    """Retorna a posicao de um jogador no ranking."""
    pos = r.zrevrank(LEADERBOARD_KEY, jogador)
    if pos is not None:
        score = r.zscore(LEADERBOARD_KEY, jogador)
        total = r.zcard(LEADERBOARD_KEY)
        print(f"[i] {jogador} esta em #{pos + 1} de {total} ({int(score)} pts)")
    return pos


# --- Teste ---
if __name__ == "__main__":
    r.delete(LEADERBOARD_KEY)  # Limpar ranking anterior

    jogadores = ["alice", "bob", "carlos", "diana", "eduardo",
                 "fernanda", "gabriel", "helena", "igor", "julia"]

    # Simular partidas
    print("Simulando 50 partidas...\n")
    for _ in range(50):
        jogador = random.choice(jogadores)
        pontos = random.randint(10, 100)
        adicionar_pontuacao(jogador, pontos)

    # Mostrar ranking final
    top_jogadores(10)

    # Consultar jogador especifico
    posicao_jogador("alice")
