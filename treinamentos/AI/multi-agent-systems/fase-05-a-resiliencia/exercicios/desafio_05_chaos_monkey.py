"""
DESAFIO 5: Chaos Monkey - Testando Resiliencia
===============================================
Implemente um Chaos Monkey que injeta falhas aleatorias no sistema
e meca como ele se comporta.

Inspirado no Chaos Monkey da Netflix:
"A melhor forma de ter certeza de que seu sistema sobrevive a falhas
 e causar falhas de proposito, regularmente, em producao."

Feynman: "Nao importa quao bonita e sua teoria.
          Se ela nao sobrevive ao teste, esta errada."
"""

import random
import time
from typing import Callable, Dict, List, Any

# ========================================
# TIPOS DE CAOS
# ========================================

class ChaosMonkey:
    """
    Injeta falhas aleatorias no sistema para testar resiliencia.

    TODO: Implemente os metodos abaixo.
    """

    def __init__(self, intensidade: float = 0.3):
        """
        Args:
            intensidade: Probabilidade de injetar uma falha (0.0 a 1.0)
        """
        self.intensidade = intensidade
        self.falhas_injetadas: List[Dict] = []
        self.log: List[str] = []

    def matar_modelo(self, modelo) -> None:
        """
        Simula a morte de um modelo LLM.
        Aumente a taxa de falha para 1.0 (100%).

        TODO: Implemente
        Dica: modelo.taxa_falha = 1.0
        """
        pass

    def injetar_latencia(self, modelo, fator: float = 10.0) -> None:
        """
        Injeta latencia extra no modelo.
        Multiplique a latencia base pelo fator.

        TODO: Implemente
        Dica: modelo.latencia_base *= fator
        """
        pass

    def corromper_checkpoint(self, checkpoint_manager) -> None:
        """
        Corrompe o ultimo checkpoint (simula falha de disco).

        TODO: Implemente
        Dica: Modifique os dados do ultimo checkpoint para serem invalidos
        """
        pass

    def particionar_rede(self, modelos: list, grupo_a: list, grupo_b: list) -> None:
        """
        Simula uma particao de rede: grupo_a nao consegue falar com grupo_b.

        TODO: Implemente
        Dica: Mate todos os modelos do grupo_b (taxa_falha=1.0)
              para simular que estao inacessiveis.
        """
        pass

    def executar_caos(self, pipeline) -> Dict[str, Any]:
        """
        Executa uma rodada de caos no pipeline.

        TODO: Implemente
        1. Escolha aleatoriamente qual tipo de caos injetar
        2. Injete a falha
        3. Execute o pipeline normalmente
        4. Registre se o pipeline sobreviveu ou nao
        5. Retorne estatisticas
        """
        pass

    def relatorio(self) -> str:
        """
        Gera um relatorio das falhas injetadas e resultados.

        TODO: Implemente
        Formato sugerido:
        ==============================
        RELATORIO DO CHAOS MONKEY
        ==============================
        Falhas injetadas: X
        Pipeline sobreviveu: Y/X (Z%)
        Tipos de falha:
          - matar_modelo: N vezes
          - injetar_latencia: N vezes
          - corromper_checkpoint: N vezes
        ==============================
        """
        pass


# ========================================
# TESTE DE RESILIENCIA
# ========================================

def teste_resiliencia(pipeline, num_rodadas: int = 10):
    """
    Executa N rodadas de caos e mede a taxa de sobrevivencia.

    TODO: Implemente
    1. Crie um ChaosMonkey com intensidade 0.5
    2. Para cada rodada:
       a. Injete caos no pipeline
       b. Tente processar um emprestimo
       c. Registre sucesso ou falha
    3. Imprima o relatorio final

    Meta: O sistema deve sobreviver a pelo menos 80% das rodadas.
    """
    pass


if __name__ == "__main__":
    print("=" * 60)
    print("  DESAFIO 5: CHAOS MONKEY")
    print("  Implemente o teste de resiliencia!")
    print("=" * 60)
    print()
    print("  Passos:")
    print("  1. Complete os metodos da classe ChaosMonkey")
    print("  2. Integre com o PipelineResiliente do Lab 5")
    print("  3. Execute teste_resiliencia() e meca a taxa de sobrevivencia")
    print("  4. Meta: >= 80% de sobrevivencia com intensidade 0.5")
    print()
    print("  Dica: Importe o PipelineResiliente do lab_05:")
    print("    from lab_05_sistema_resiliente import PipelineResiliente")

    # TODO: Descomente quando implementar
    # from lab_05_sistema_resiliente import PipelineResiliente, SolicitacaoEmprestimo
    # pipeline = PipelineResiliente()
    # teste_resiliencia(pipeline, num_rodadas=20)
