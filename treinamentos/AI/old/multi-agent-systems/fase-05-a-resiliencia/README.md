# Fase 5: A Resiliencia

> **Pergunta Gatilho:** Seu agente esta processando 1000 emprestimos por dia.
> De repente, a API do LLM cai. O que acontece? Se a resposta for
> "tudo para", voce tem um problema.

---

## A Analogia Feynman: O Aviao e o Sistema Imunologico

Voce ja reparou que um aviao tem **dois motores**, **dois sistemas hidraulicos**,
**dois computadores de navegacao**, e ate **dois pilotos**?

```
AVIAO COMERCIAL                         SISTEMA DE AGENTES
-----------------                       -------------------
2 motores                          ->   2+ modelos LLM (primario + fallback)
2 sistemas hidraulicos             ->   2+ caminhos de execucao
2 computadores de navegacao        ->   Consenso entre agentes (voting)
Piloto + copiloto                  ->   Agente + supervisor
Caixa-preta (registra tudo)        ->   Checkpointing (salva progresso)
Procedimentos de emergencia        ->   Retry, escalation, fallback
Treinamento de simulacao           ->   Chaos testing (quebrar de proposito)
```

**Nenhum aviao depende de um unico componente para voar.**

Agora pense no sistema imunologico:

```
SISTEMA IMUNOLOGICO                     SISTEMA RESILIENTE DE AGENTES
---------------------                   ------------------------------
Pele (barreira externa)            ->   Input validation, sandboxing
Febre (resposta generica)          ->   Retry automatico
Globulos brancos (ataque)          ->   Agentes de defesa, watchdogs
Anticorpos (memoria)               ->   Cache de respostas, checkpoints
Celulas T (especializadas)         ->   Agentes especificos de recuperacao
Auto-cura (regeneracao)            ->   Auto-healing, agent resuscitation
```

O corpo humano **nao para de funcionar** quando um virus entra.
Ele detecta, isola, combate e se recupera. Seu sistema de agentes
deve fazer o mesmo.

---

## Conceito Core: Robustez e Tolerancia a Falhas

### Os 5 Niveis de Robustez de Agentes

Do livro (Cap. 7), existe uma piramide de maturidade:

```
                        /\
                       /  \
                      / L5 \        NIVEL 5: AUTO-CURA
                     / AUTO \       O sistema detecta, diagnostica
                    / HEALING\      e corrige falhas sozinho.
                   /----------\
                  /    L4      \    NIVEL 4: ADAPTATIVO
                 /  ADAPTATIVO  \   Muda estrategia quando algo
                /    (muta o     \  falha. Tenta de outro jeito.
               /     prompt)      \
              /--------------------\
             /        L3            \   NIVEL 3: REDUNDANTE
            /     REDUNDANCIA       \   Multiplos agentes, modelos
           /     (voting, fallback)  \  fallback, consenso.
          /--------------------------\
         /           L2               \   NIVEL 2: RECUPERAVEL
        /       CHECKPOINTING         \   Salva progresso. Se cair,
       /    (salva estado, retry)      \  retoma de onde parou.
      /--------------------------------\
     /             L1                    \   NIVEL 1: BASICO
    /         RETRY SIMPLES               \   Tenta de novo se falhar.
   /          (exponential backoff)        \  Maioria dos sistemas para aqui.
  /--------------------------------------------\
 /                  L0                          \   NIVEL 0: FRAGIL
/            SEM PROTECAO                        \   Falhou? Morreu. Game over.
/------------------------------------------------\

ONDE VOCE ESTA HOJE? Provavelmente no L0 ou L1.
ONDE VOCE PRECISA ESTAR? No minimo L3 para producao.
```

---

### Padrao 1: Retry Adaptativo com Mutacao de Prompt

Retry simples e repetir a mesma coisa. **Retry adaptativo e tentar diferente.**

```
TENTATIVA 1: "Analise este emprestimo: {dados}"
     |
     x  FALHOU (timeout)
     |
TENTATIVA 2: "Resuma em 3 linhas a decisao sobre: {dados_simplificados}"
     |                                              ^^^^^^^^^^^^^^^^^
     x  FALHOU (erro de parsing)                   prompt mais curto!
     |
TENTATIVA 3: "Responda SIM ou NAO: este emprestimo deve ser aprovado? {dados_minimos}"
     |                                                                 ^^^^^^^^^^^^^^
     v  SUCESSO                                                       prompt minimalista!
```

A cada falha, o sistema **simplifica o prompt** e **reduz a complexidade**
da resposta esperada. Isso aumenta drasticamente a chance de sucesso.

---

### Padrao 2: Consenso por Execucao Paralela (Majority Voting)

Em vez de confiar em **um unico agente**, mande a mesma pergunta para tres:

```
                    +---> Agente A: "APROVAR"  --+
                    |                            |
Solicitacao --------+---> Agente B: "APROVAR"  --+---> CONSENSO: APROVAR (2/3)
                    |                            |
                    +---> Agente C: "REJEITAR" --+

Se 2 de 3 concordam, essa e a decisao.
Se todos discordam, escala para um humano.
```

**Por que funciona?** Pela mesma razao que juri tem 12 pessoas,
nao uma. Um agente pode alucinar. Tres alucinarem da mesma forma
e estatisticamente improvavel.

---

### Padrao 3: Escalacao Atrasada (Delayed Escalation)

Nao mande tudo para o "chefe" imediatamente. Tente resolver localmente primeiro:

```
FALHA DETECTADA
     |
     v
[1] Retry simples (mesma config)          <-- 90% resolve aqui
     |
     x falhou
     v
[2] Retry com prompt mutado               <-- 7% resolve aqui
     |
     x falhou
     v
[3] Fallback model (modelo alternativo)   <-- 2.5% resolve aqui
     |
     x falhou
     v
[4] Escalacao para supervisor             <-- 0.4% chega aqui
     |
     x falhou
     v
[5] Escalacao para humano                 <-- 0.1% chega aqui
```

Resultado: **99.9% das falhas sao resolvidas automaticamente.**

---

### Padrao 4: Watchdog Timeout Supervisor

Um agente pode ficar preso num loop infinito. O watchdog e um "guardiao"
que mata agentes travados:

```
+-------------------+       +-------------------+
|   AGENTE DE       |       |   WATCHDOG        |
|   TRABALHO        |       |   SUPERVISOR      |
|                   |       |                   |
|  Executando...    | <---- |  Timer: 30s       |
|  Executando...    |       |  Timer: 25s       |
|  Executando...    |       |  Timer: 20s       |
|  ...preso?        |       |  Timer: 5s        |
|  ...loop?         |       |  TIMEOUT!         |
|                   |  KILL |                   |
|  [TERMINADO]      | <---- |  Reiniciando...   |
+-------------------+       |  Novo agente      |
                             +-------------------+
```

---

### Padrao 5: Checkpointing Incremental

Salve o progresso a cada etapa. Se cair, retome de onde parou:

```
PROCESSAMENTO DE EMPRESTIMO (sem checkpoint):
  [Validar] -> [Consultar] -> [Calcular] -> [Decidir] -> [Gerar Parecer]
                                    ^
                                    | CRASH!
                                    |
  Resultado: Comeca TUDO de novo. Desperdicou trabalho.

PROCESSAMENTO DE EMPRESTIMO (com checkpoint):
  [Validar] -> SAVE -> [Consultar] -> SAVE -> [Calcular] -> SAVE -> ...
                                         ^
                                         | CRASH!
                                         |
  Resultado: Retoma do ultimo SAVE. So refaz [Calcular] em diante.
```

---

### Padrao 6: Ressuscitacao de Agente (Auto-Healing)

Quando um agente morre, o sistema automaticamente:

1. Detecta a morte (heartbeat falhou)
2. Diagnostica a causa (logs, ultimo checkpoint)
3. Cria um novo agente com o mesmo estado
4. Retoma do ultimo checkpoint

```
Agente #42: [VIVO] -> [VIVO] -> [VIVO] -> [MORTO]
                                               |
Supervisor:  beat ok   beat ok   beat ok   SEM BEAT!
                                               |
                                          Ressuscitar!
                                               |
Agente #42b: ................ [VIVO - retomando do checkpoint 3]
```

---

### Padrao 7: Grafo de Dependencias Causais

Nem toda falha precisa reiniciar tudo. Um grafo causal mostra o que depende do que:

```
[Validar CPF] ---> [Consultar Score] ---> [Calcular Risco]
                                               |
                                               v
[Validar Renda] ------> [Calcular Parcela] -> [Decisao Final]
                                               ^
                                               |
[Verificar Dividas] ---------------------------+

Se "Consultar Score" falha:
  - Precisa refazer: Calcular Risco, Decisao Final
  - NAO precisa refazer: Validar CPF, Validar Renda, Verificar Dividas
```

---

### Padrao 8: Isolamento por Envelope de Execucao (Sandboxing)

Cada agente roda num "envelope" isolado. Se um quebrar, nao contamina os outros:

```
+------------------------------------------+
|  SISTEMA                                  |
|                                           |
|  +----------+  +----------+  +----------+ |
|  | SANDBOX  |  | SANDBOX  |  | SANDBOX  | |
|  | Agente A |  | Agente B |  | Agente C | |
|  |          |  |          |  |    BUG!   | |
|  |  [OK]    |  |  [OK]    |  |  [CRASH] | |
|  +----------+  +----------+  +----------+ |
|       |              |            X        |
|   Continua       Continua     Isolado!     |
|   normal         normal       Nao afeta    |
|                               A nem B      |
+------------------------------------------+
```

---

### Padrao 9: Rate Limiting e Invocacao de Modelo Fallback

Controle quantas chamadas por segundo e tenha um plano B:

```
Modelo Primario: GPT-4o
  |
  |--- Rate limit: 60 req/min
  |--- Se exceder ou falhar:
  |
  v
Modelo Fallback 1: Claude Sonnet
  |
  |--- Rate limit: 40 req/min
  |--- Se exceder ou falhar:
  |
  v
Modelo Fallback 2: Gemini Flash
  |
  |--- Rate limit: 100 req/min
  |--- Se exceder ou falhar:
  |
  v
Modelo Local: Ollama (Llama 3)
  |
  +--- Sempre disponivel, sem rate limit
       (mas mais lento e menos capaz)
```

---

### Padrao 10: Trust Decay e Canary Testing

**Trust Decay:** A confianca num agente diminui com o tempo se nao for revalidada:

```
Trust Score do Agente:

100% |****
     |    ****
 80% |        ****
     |            ****
 60% |                ****
     |                    **  <-- Revalidacao: score sobe
 80% |                      ****
     |                          ****
 60% |                              *  <-- Sem revalidacao: continua caindo
     |
 40% |  <-- ABAIXO DO LIMIAR: agente removido do pool
     +-----------------------------------------> Tempo
```

**Canary Agent:** Antes de atualizar todos, atualize UM agente e monitore:

```
Pool de Agentes:      [v1] [v1] [v1] [v1] [v1]
                                 |
Canary Deploy:        [v1] [v1] [v2] [v1] [v1]   <-- So 1 atualizado
                                 |
Monitorar 24h:                [OK?]
                              /    \
                          SIM       NAO
                           |          |
                   Atualizar       Rollback
                   todos            o canary
```

---

### Padrao 11: Auto-Defesa de Agente (Agent Self-Defense)

Agentes devem se proteger contra inputs maliciosos:

```
Input recebido -> [Validacao] -> [Sanitizacao] -> [Execucao]
                      |               |
                      |               +-- Remove injection attempts
                      |
                      +-- Rejeita inputs fora do escopo
                          (prompt injection, jailbreak, etc.)
```

---

### Padrao 12: Defesa em Malha (Agent Mesh Defense)

Agentes monitoram uns aos outros, formando uma rede de vigilancia:

```
     Agente A
    /    |    \
   /     |     \          Cada agente monitora 2 vizinhos.
  v      v      v         Se A detecta B agindo estranho,
Agente B --- Agente C     A reporta ao supervisor.
```

---

## Lab 5: Sistema Tolerante a Falhas

**Objetivo:** Construir um sistema de processamento de emprestimos
que sobrevive a falhas de API, timeouts e erros.

### Arquivo: `labs/lab_05_sistema_resiliente.py`

```python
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
import signal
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
```

---

## Lab 5B: Parallel Voting - Consenso entre Agentes

**Objetivo:** 3 agentes analisam o mesmo emprestimo. A maioria vence.

### Arquivo: `labs/lab_05b_voting_agents.py`

```python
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
            emoji = "+" if voto.decisao == "APROVAR" else "-"
            print(f"  [{emoji}] {voto.agente:20s} -> {voto.decisao:8s} "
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
```

---

## Desafio 5: Chaos Monkey

> "Construa um 'Chaos Monkey' - um agente do caos que quebra coisas de
> proposito para testar a resiliencia do seu sistema. Se o sistema sobreviver,
> voce sabe que e robusto de verdade."

### Arquivo: `exercicios/desafio_05_chaos_monkey.py`

```python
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
```

---

## O Custo Real da Resiliencia

Cada pattern de resiliencia custa tokens. Antes de adicionar redundancia,
calcule se o custo compensa.

### Simulador de Custo por Arquitetura

```
CENARIO: Processar 1.000 emprestimos/mes
Custo medio por emprestimo: ~2.000 tokens de input + 500 tokens de output

ARQUITETURA 1: Agente Solo (sem resiliencia)
  1.000 x 2.500 tokens = 2.5M tokens/mes
  Custo GPT-4o-mini: ~$0.75/mes
  Custo GPT-4o:      ~$12.50/mes
  Taxa de falha:      ~5% (50 emprestimos com erro)

ARQUITETURA 2: Retry (3 tentativas max)
  1.000 x 2.500 tokens x 1.15 (15% retry) = 2.875M tokens
  Custo GPT-4o-mini: ~$0.86/mes (+15%)
  Taxa de falha:      ~1% (10 emprestimos com erro)

ARQUITETURA 3: Retry + Fallback Model
  950 chamadas modelo primario + 50 chamadas fallback
  Custo: ~$0.90/mes (+20%)
  Taxa de falha:      ~0.3% (3 emprestimos com erro)

ARQUITETURA 4: Voting (3 agentes)
  1.000 x 2.500 tokens x 3 = 7.5M tokens
  Custo GPT-4o-mini: ~$2.25/mes (3x!)
  Taxa de falha:      ~0.1% (1 emprestimo com erro)

ARQUITETURA 5: Voting + Retry + Fallback + Checkpoint
  Custo estimado: ~$3.00/mes (4x o basico)
  Taxa de falha:      ~0.01% (praticamente zero)
```

### Regra de Decisao

```
SE custo_do_erro > custo_da_resiliencia:
    ADICIONE a camada de resiliencia

EXEMPLO:
  Um emprestimo mal analisado causa prejuizo de R$ 5.000
  50 erros/mes x R$ 5.000 = R$ 250.000/mes de prejuizo

  Custo da resiliencia: $3/mes = ~R$ 15/mes

  ROI = (R$ 250.000 - R$ 15) / R$ 15 = 16.666x

  VEREDICTO: Adicionar TODAS as camadas de resiliencia.
```

**Feynman diria:** *"Nao adicione resiliencia por medo. Adicione por calculo.
Se o custo de um erro e baixo, aceite o erro. Se o custo e alto, invista
na prevencao. A engenharia e a arte de otimizar tradeoffs."*

---

## Reflexao da Fase 5

> "A medida real da qualidade de um sistema nao e como ele funciona
> quando tudo da certo. E como ele funciona quando tudo da errado."

A Netflix nao ficou famosa por nunca cair. Ficou famosa porque
**quando algo cai, ninguem percebe.** O sistema se auto-cura tao
rapido que o usuario nem sabe que houve um problema.

Seu sistema de agentes deveria ser igual. Nao prometa "nunca vai falhar"
-- prometa "quando falhar, se recupera sozinho em segundos."

> *Feynman: "A natureza usa a redundancia como estrategia de sobrevivencia.*
> *O DNA tem mecanismos de correcao de erro. O cerebro tem plasticidade.*
> *O sistema imunologico tem memoria. A resiliencia nao e um feature --*
> *e o motivo pelo qual a vida existe ha 3.8 bilhoes de anos."*

---

## Conexao com o Livro

| Topico desta fase | Capitulo do livro |
|---|---|
| 5 Niveis de Robustez de Agentes | Cap. 7 - Robustness levels |
| Retry com mutacao de prompt | Cap. 7 - Adaptive retry with prompt mutation |
| Consenso paralelo (Majority Voting) | Cap. 7 - Parallel execution consensus |
| Escalacao atrasada | Cap. 7 - Delayed escalation strategy |
| Watchdog timeout | Cap. 7 - Watchdog timeout supervisor |
| Checkpointing incremental | Cap. 7 - Incremental checkpointing |
| Auto-healing / ressuscitacao | Cap. 7 - Auto-healing agent resuscitation |
| Grafo de dependencias causais | Cap. 7 - Causal dependency graph |
| Sandboxing / isolamento | Cap. 7 - Execution envelope isolation |
| Rate limiting e fallback model | Cap. 7 - Rate-limited and fallback invocation |
| Trust decay e scoring | Cap. 7 - Trust decay and scoring |
| Canary agent testing | Cap. 7 - Canary agent testing |
| Auto-defesa de agente | Cap. 7 - Agent self-defense |
| Defesa em malha | Cap. 7 - Agent mesh defense |

---

**Proximo:** [Fase 6 - O Humano](../fase-06-o-humano/README.md) - Como manter o humano no controle sem perder a eficiencia dos agentes?
