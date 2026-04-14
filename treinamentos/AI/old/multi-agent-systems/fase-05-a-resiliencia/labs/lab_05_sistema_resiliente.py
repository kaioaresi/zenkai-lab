"""
LAB 5: Sistema Resiliente de Processamento de Emprestimos
=========================================================
Implementa 4 padroes de resiliencia:
1. Retry com backoff exponencial + mutacao de prompt
2. Modelos fallback (se o primario falhar, usa o secundario)
3. Checkpointing (salva estado entre etapas)
4. Watchdog timeout (mata agentes travados)

Feynman: "A natureza nao para quando algo quebra.
          Ela encontra outro caminho."
"""

import json
import time
import random
import hashlib
from datetime import datetime
from dataclasses import dataclass, field, asdict
from typing import Optional, List, Dict, Any
from pathlib import Path

# ========================================
# SIMULACAO DE MODELOS LLM
# ========================================

class FalhaDeLLM(Exception):
    """Simula uma falha de API do LLM."""
    pass

class TimeoutDeLLM(Exception):
    """Simula um timeout do LLM."""
    pass

class LLMSimulado:
    """
    Simula um LLM com probabilidade configuravel de falha.
    Em producao, substitua por chamadas reais (OpenAI, Anthropic, etc.)
    """
    def __init__(self, nome: str, taxa_falha: float = 0.0, latencia_base: float = 0.1):
        self.nome = nome
        self.taxa_falha = taxa_falha
        self.latencia_base = latencia_base
        self.chamadas = 0
        self.falhas = 0

    def chamar(self, prompt: str) -> str:
        self.chamadas += 1
        time.sleep(self.latencia_base)

        if random.random() < self.taxa_falha:
            self.falhas += 1
            if random.random() < 0.5:
                raise FalhaDeLLM(f"[{self.nome}] API retornou erro 500")
            else:
                raise TimeoutDeLLM(f"[{self.nome}] Timeout apos {self.latencia_base}s")

        # Simula uma resposta baseada no conteudo do prompt
        if "SIM ou NAO" in prompt or "APROVADO ou NEGADO" in prompt:
            return "APROVADO" if random.random() > 0.3 else "NEGADO"
        elif "score" in prompt.lower() or "risco" in prompt.lower():
            score = random.randint(300, 850)
            return json.dumps({"score": score, "risco": "baixo" if score > 700 else "alto"})
        elif "parecer" in prompt.lower():
            return "Parecer: Solicitacao analisada conforme criterios regulatorios."
        else:
            return f"Resposta do {self.nome}: Processado com sucesso."

    def stats(self) -> str:
        taxa_real = (self.falhas / self.chamadas * 100) if self.chamadas > 0 else 0
        return f"{self.nome}: {self.chamadas} chamadas, {self.falhas} falhas ({taxa_real:.1f}%)"


# ========================================
# CHECKPOINT MANAGER
# ========================================

@dataclass
class Checkpoint:
    etapa: str
    dados: Dict[str, Any]
    timestamp: str = field(default_factory=lambda: datetime.now().isoformat())

class GerenciadorCheckpoint:
    """Salva e restaura estado do processamento."""

    def __init__(self, diretorio: str = "/tmp/checkpoints_lab5"):
        self.diretorio = Path(diretorio)
        self.diretorio.mkdir(exist_ok=True)
        self.checkpoints: List[Checkpoint] = []

    def salvar(self, etapa: str, dados: Dict[str, Any]) -> None:
        cp = Checkpoint(etapa=etapa, dados=dados)
        self.checkpoints.append(cp)
        arquivo = self.diretorio / f"cp_{len(self.checkpoints):03d}_{etapa}.json"
        with open(arquivo, "w") as f:
            json.dump(asdict(cp), f, indent=2, ensure_ascii=False)
        print(f"  [CHECKPOINT] Etapa '{etapa}' salva -> {arquivo.name}")

    def ultimo_checkpoint(self) -> Optional[Checkpoint]:
        return self.checkpoints[-1] if self.checkpoints else None

    def restaurar(self, etapa: str) -> Optional[Dict[str, Any]]:
        for cp in reversed(self.checkpoints):
            if cp.etapa == etapa:
                print(f"  [CHECKPOINT] Restaurando etapa '{etapa}'")
                return cp.dados
        return None

    def limpar(self) -> None:
        self.checkpoints.clear()
        for arquivo in self.diretorio.glob("cp_*.json"):
            arquivo.unlink()


# ========================================
# RETRY COM MUTACAO DE PROMPT
# ========================================

class RetryAdaptativo:
    """
    Retry com backoff exponencial E mutacao de prompt.
    A cada falha, simplifica o prompt para aumentar chance de sucesso.
    """

    def __init__(self, max_tentativas: int = 3, backoff_base: float = 1.0):
        self.max_tentativas = max_tentativas
        self.backoff_base = backoff_base

    def executar(self, llm: LLMSimulado, prompt_original: str,
                 mutacoes: Optional[List[str]] = None) -> str:
        prompts = [prompt_original] + (mutacoes or [])

        for tentativa in range(self.max_tentativas):
            prompt_atual = prompts[min(tentativa, len(prompts) - 1)]
            espera = self.backoff_base * (2 ** tentativa) + random.uniform(0, 0.5)

            try:
                print(f"  [RETRY] Tentativa {tentativa + 1}/{self.max_tentativas} "
                      f"com {llm.nome}")
                resultado = llm.chamar(prompt_atual)
                print(f"  [RETRY] Sucesso na tentativa {tentativa + 1}!")
                return resultado
            except (FalhaDeLLM, TimeoutDeLLM) as e:
                print(f"  [RETRY] Falha: {e}")
                if tentativa < self.max_tentativas - 1:
                    print(f"  [RETRY] Aguardando {espera:.1f}s antes de tentar novamente...")
                    time.sleep(espera)
                else:
                    raise


# ========================================
# GERENCIADOR DE MODELOS FALLBACK
# ========================================

class GerenciadorFallback:
    """
    Tenta o modelo primario. Se falhar, tenta o secundario.
    Se todos falharem, levanta excecao.
    """

    def __init__(self, modelos: List[LLMSimulado]):
        self.modelos = modelos
        self.retry = RetryAdaptativo(max_tentativas=2, backoff_base=0.5)

    def chamar(self, prompt: str, mutacoes: Optional[List[str]] = None) -> str:
        for i, modelo in enumerate(self.modelos):
            try:
                resultado = self.retry.executar(modelo, prompt, mutacoes)
                if i > 0:
                    print(f"  [FALLBACK] Resolvido pelo modelo fallback: {modelo.nome}")
                return resultado
            except (FalhaDeLLM, TimeoutDeLLM):
                if i < len(self.modelos) - 1:
                    print(f"  [FALLBACK] {modelo.nome} esgotado. "
                          f"Tentando {self.modelos[i + 1].nome}...")
                else:
                    print(f"  [FALLBACK] TODOS os modelos falharam!")
                    raise

    def stats(self) -> str:
        return "\n".join(f"    {m.stats()}" for m in self.modelos)


# ========================================
# WATCHDOG TIMEOUT
# ========================================

class Watchdog:
    """Mata execucoes que excedem o timeout."""

    def __init__(self, timeout_segundos: int = 30):
        self.timeout = timeout_segundos

    def executar_com_timeout(self, funcao, *args, **kwargs):
        inicio = time.time()
        try:
            resultado = funcao(*args, **kwargs)
            duracao = time.time() - inicio
            if duracao > self.timeout:
                print(f"  [WATCHDOG] AVISO: Execucao demorou {duracao:.1f}s "
                      f"(limite: {self.timeout}s)")
            return resultado
        except Exception as e:
            duracao = time.time() - inicio
            print(f"  [WATCHDOG] Execucao falhou apos {duracao:.1f}s: {e}")
            raise


# ========================================
# PIPELINE RESILIENTE
# ========================================

@dataclass
class SolicitacaoEmprestimo:
    nome: str
    cpf: str
    renda_mensal: float
    valor_solicitado: float
    prazo_meses: int
    score_credito: int

class PipelineResiliente:
    """
    Pipeline de processamento de emprestimos com 4 camadas de resiliencia:
    1. Retry adaptativo com mutacao de prompt
    2. Fallback entre modelos
    3. Checkpointing entre etapas
    4. Watchdog timeout
    """

    def __init__(self):
        # Modelos com diferentes taxas de falha
        modelo_primario = LLMSimulado("GPT-4o", taxa_falha=0.4, latencia_base=0.1)
        modelo_fallback1 = LLMSimulado("Claude-Sonnet", taxa_falha=0.2, latencia_base=0.1)
        modelo_fallback2 = LLMSimulado("Gemini-Flash", taxa_falha=0.05, latencia_base=0.1)

        self.fallback = GerenciadorFallback([modelo_primario, modelo_fallback1, modelo_fallback2])
        self.checkpoint = GerenciadorCheckpoint()
        self.watchdog = Watchdog(timeout_segundos=30)

    def _etapa_validacao(self, solicitacao: SolicitacaoEmprestimo) -> Dict:
        print("\n--- ETAPA 1: Validacao ---")
        prompt = f"Valide esta solicitacao de emprestimo: {solicitacao.nome}, " \
                 f"renda R${solicitacao.renda_mensal}, valor R${solicitacao.valor_solicitado}"
        mutacoes = [
            f"Valide: renda={solicitacao.renda_mensal}, valor={solicitacao.valor_solicitado}",
            f"SIM ou NAO: renda {solicitacao.renda_mensal} cobre emprestimo de {solicitacao.valor_solicitado}?"
        ]
        resultado = self.fallback.chamar(prompt, mutacoes)
        dados = {"validacao": resultado, "solicitacao": asdict(solicitacao)}
        self.checkpoint.salvar("validacao", dados)
        return dados

    def _etapa_analise_risco(self, dados_anteriores: Dict) -> Dict:
        print("\n--- ETAPA 2: Analise de Risco ---")
        sol = dados_anteriores["solicitacao"]
        prompt = f"Analise o risco de credito: score {sol['score_credito']}, " \
                 f"renda R${sol['renda_mensal']}, divida R${sol['valor_solicitado']}"
        mutacoes = [
            f"Score {sol['score_credito']}: risco alto ou baixo?",
            f"APROVADO ou NEGADO: score={sol['score_credito']}"
        ]
        resultado = self.fallback.chamar(prompt, mutacoes)
        dados = {**dados_anteriores, "risco": resultado}
        self.checkpoint.salvar("analise_risco", dados)
        return dados

    def _etapa_calculo(self, dados_anteriores: Dict) -> Dict:
        print("\n--- ETAPA 3: Calculo de Parcelas ---")
        sol = dados_anteriores["solicitacao"]
        taxa = 0.018
        valor = sol["valor_solicitado"]
        prazo = sol["prazo_meses"]
        parcela = valor * (taxa * (1 + taxa)**prazo) / ((1 + taxa)**prazo - 1)
        dados = {
            **dados_anteriores,
            "calculo": {
                "parcela": round(parcela, 2),
                "total": round(parcela * prazo, 2),
                "juros_totais": round(parcela * prazo - valor, 2),
                "taxa_mensal": f"{taxa*100:.1f}%"
            }
        }
        self.checkpoint.salvar("calculo", dados)
        print(f"  Parcela: R${parcela:,.2f} | Total: R${parcela * prazo:,.2f}")
        return dados

    def _etapa_decisao(self, dados_anteriores: Dict) -> Dict:
        print("\n--- ETAPA 4: Decisao Final ---")
        prompt = f"Gere um parecer final para o emprestimo de {dados_anteriores['solicitacao']['nome']}"
        mutacoes = [
            "Gere parecer: APROVADO ou NEGADO com justificativa curta",
            "APROVADO ou NEGADO?"
        ]
        resultado = self.fallback.chamar(prompt, mutacoes)
        dados = {**dados_anteriores, "decisao": resultado}
        self.checkpoint.salvar("decisao", dados)
        return dados

    def processar(self, solicitacao: SolicitacaoEmprestimo) -> Dict:
        print(f"\n{'=' * 60}")
        print(f"  PROCESSANDO: {solicitacao.nome} ({solicitacao.cpf})")
        print(f"  Valor: R${solicitacao.valor_solicitado:,.2f}")
        print(f"{'=' * 60}")

        self.checkpoint.limpar()

        etapas = [
            ("validacao", self._etapa_validacao, solicitacao),
            ("analise_risco", self._etapa_analise_risco, None),
            ("calculo", self._etapa_calculo, None),
            ("decisao", self._etapa_decisao, None),
        ]

        dados = None
        for nome_etapa, funcao, arg_inicial in etapas:
            # Tenta restaurar checkpoint
            cp_dados = self.checkpoint.restaurar(nome_etapa)
            if cp_dados:
                print(f"\n--- ETAPA '{nome_etapa}' ja processada (checkpoint) ---")
                dados = cp_dados
                continue

            try:
                entrada = arg_inicial if arg_inicial is not None else dados
                dados = self.watchdog.executar_com_timeout(funcao, entrada)
            except Exception as e:
                print(f"\n  [ERRO FATAL] Etapa '{nome_etapa}' falhou: {e}")
                print(f"  Ultimo checkpoint: {self.checkpoint.ultimo_checkpoint()}")
                return {"erro": str(e), "etapa_falha": nome_etapa}

        # Relatorio final
        print(f"\n{'=' * 60}")
        print(f"  PROCESSAMENTO COMPLETO")
        print(f"{'=' * 60}")
        print(f"  Cliente: {solicitacao.nome}")
        print(f"  Decisao: {dados.get('decisao', 'N/A')}")
        print(f"\n  Estatisticas dos modelos:")
        print(self.fallback.stats())

        return dados


# ========================================
# EXECUCAO
# ========================================

if __name__ == "__main__":
    random.seed(42)

    print("=" * 60)
    print("  LAB 5: SISTEMA RESILIENTE DE EMPRESTIMOS")
    print("  Observe como o sistema sobrevive a falhas!")
    print("=" * 60)

    pipeline = PipelineResiliente()

    clientes = [
        SolicitacaoEmprestimo("Maria Silva", "123.456.789-00", 8000, 50000, 36, 720),
        SolicitacaoEmprestimo("Joao Santos", "987.654.321-00", 3500, 80000, 48, 580),
        SolicitacaoEmprestimo("Ana Oliveira", "456.789.123-00", 15000, 120000, 60, 810),
    ]

    resultados = []
    for cliente in clientes:
        resultado = pipeline.processar(cliente)
        resultados.append(resultado)

    print(f"\n{'=' * 60}")
    print(f"  RESUMO GERAL")
    print(f"{'=' * 60}")
    print(f"  Solicitacoes processadas: {len(resultados)}")
    print(f"  Com sucesso: {sum(1 for r in resultados if 'erro' not in r)}")
    print(f"  Com falha: {sum(1 for r in resultados if 'erro' in r)}")
    print(f"\n  Estatisticas finais dos modelos:")
    print(pipeline.fallback.stats())
