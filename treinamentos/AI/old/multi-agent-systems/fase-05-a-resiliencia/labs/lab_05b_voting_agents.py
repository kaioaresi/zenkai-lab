"""
LAB 5B: Voting Agents - Consenso por Maioria
=============================================
3 agentes analisam o mesmo emprestimo independentemente.
A decisao final e por voto majoritario.

Feynman: "Se tres pessoas olham para a mesma coisa e duas concordam,
          a chance de estarem certas e muito maior do que se
          uma pessoa sozinha decidir."
"""

import json
import random
import time
from dataclasses import dataclass
from typing import List, Dict, Tuple
from collections import Counter

# ========================================
# AGENTE VOTANTE
# ========================================

@dataclass
class Voto:
    agente: str
    decisao: str        # "APROVAR" ou "REJEITAR"
    confianca: float    # 0.0 a 1.0
    justificativa: str
    tempo_ms: float

class AgenteVotante:
    """Um agente que analisa emprestimos e vota."""

    def __init__(self, nome: str, personalidade: str, peso: float = 1.0):
        self.nome = nome
        self.personalidade = personalidade
        self.peso = peso

    def analisar(self, renda: float, valor: float, score: int, prazo: int) -> Voto:
        inicio = time.time()

        # Cada agente tem uma "personalidade" que influencia a analise
        parcela_estimada = valor / prazo
        comprometimento = parcela_estimada / renda

        if self.personalidade == "conservador":
            limiar_score = 700
            limiar_comprometimento = 0.25
        elif self.personalidade == "moderado":
            limiar_score = 650
            limiar_comprometimento = 0.30
        else:  # agressivo
            limiar_score = 600
            limiar_comprometimento = 0.35

        # Simula variabilidade do LLM (pequena aleatoriedade)
        variacao = random.uniform(-50, 50)
        score_ajustado = score + variacao

        aprovado = (
            score_ajustado >= limiar_score and
            comprometimento <= limiar_comprometimento
        )

        confianca = min(1.0, max(0.1,
            (score_ajustado - 500) / 400 * (1 - comprometimento)
        ))

        decisao = "APROVAR" if aprovado else "REJEITAR"
        tempo = (time.time() - inicio) * 1000

        justificativa = (
            f"Score ajustado: {score_ajustado:.0f} (limiar: {limiar_score}), "
            f"Comprometimento: {comprometimento:.1%} (limiar: {limiar_comprometimento:.0%})"
        )

        return Voto(
            agente=self.nome,
            decisao=decisao,
            confianca=round(confianca, 2),
            justificativa=justificativa,
            tempo_ms=round(tempo, 2)
        )


# ========================================
# SISTEMA DE VOTACAO
# ========================================

class SistemaVotacao:
    """Gerencia a votacao entre multiplos agentes."""

    def __init__(self, agentes: List[AgenteVotante]):
        self.agentes = agentes

    def votar(self, renda: float, valor: float, score: int, prazo: int) -> Dict:
        print(f"\n  Iniciando votacao com {len(self.agentes)} agentes...")
        print(f"  Dados: renda=R${renda:,.0f} | valor=R${valor:,.0f} | "
              f"score={score} | prazo={prazo}m")
        print()

        votos: List[Voto] = []

        # Simula execucao paralela (em producao, use asyncio ou threads)
        for agente in self.agentes:
            voto = agente.analisar(renda, valor, score, prazo)
            votos.append(voto)
            simbolo = "+" if voto.decisao == "APROVAR" else "-"
            print(f"  [{simbolo}] {voto.agente:20s} -> {voto.decisao:8s} "
                  f"(confianca: {voto.confianca:.0%}) | {voto.justificativa}")

        # Contagem ponderada
        peso_aprovar = sum(v.confianca * a.peso
                          for v, a in zip(votos, self.agentes) if v.decisao == "APROVAR")
        peso_rejeitar = sum(v.confianca * a.peso
                           for v, a in zip(votos, self.agentes) if v.decisao == "REJEITAR")

        # Maioria simples
        contagem = Counter(v.decisao for v in votos)
        decisao_maioria = contagem.most_common(1)[0][0]

        # Consenso unanime?
        unanime = len(set(v.decisao for v in votos)) == 1

        print(f"\n  {'=' * 50}")
        print(f"  RESULTADO DA VOTACAO:")
        print(f"  {'=' * 50}")
        print(f"  Votos APROVAR:  {contagem.get('APROVAR', 0)} "
              f"(peso total: {peso_aprovar:.2f})")
        print(f"  Votos REJEITAR: {contagem.get('REJEITAR', 0)} "
              f"(peso total: {peso_rejeitar:.2f})")
        print(f"  Decisao: {decisao_maioria} {'(UNANIME)' if unanime else '(MAIORIA)'}")

        return {
            "decisao": decisao_maioria,
            "unanime": unanime,
            "votos": [{"agente": v.agente, "decisao": v.decisao,
                       "confianca": v.confianca} for v in votos],
            "peso_aprovar": round(peso_aprovar, 2),
            "peso_rejeitar": round(peso_rejeitar, 2)
        }


# ========================================
# EXECUCAO
# ========================================

if __name__ == "__main__":
    random.seed(42)

    agentes = [
        AgenteVotante("Agente-Conservador", "conservador", peso=1.2),
        AgenteVotante("Agente-Moderado", "moderado", peso=1.0),
        AgenteVotante("Agente-Agressivo", "agressivo", peso=0.8),
    ]

    sistema = SistemaVotacao(agentes)

    print("=" * 60)
    print("  LAB 5B: VOTING AGENTS - CONSENSO POR MAIORIA")
    print("=" * 60)

    casos = [
        ("Maria Silva - Boa candidata", 8000, 50000, 720, 36),
        ("Joao Santos - Candidato arriscado", 3500, 80000, 580, 48),
        ("Ana Oliveira - Candidata premium", 15000, 120000, 810, 60),
        ("Carlos Souza - Caso limite", 5000, 40000, 660, 36),
    ]

    for descricao, renda, valor, score, prazo in casos:
        print(f"\n{'=' * 60}")
        print(f"  CASO: {descricao}")
        print(f"{'=' * 60}")
        resultado = sistema.votar(renda, valor, score, prazo)
