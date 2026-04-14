# Fase 4: A Lei

> **Pergunta Gatilho:** Se um agente de IA nega um emprestimo a alguem, voce precisa explicar
> POR QUE. Se nao consegue, e como um juiz que condena sem dar sentenca. Voce confiaria
> num sistema assim?

---

## A Analogia Feynman: O Tribunal e a Caixa Preta

Imagine que todo agente de IA e um profissional num tribunal:

```
TRIBUNAL                              AGENTE DE IA
--------                              ------------
Juiz (decide)                   ->    LLM (toma a decisao)
Sentenca escrita (explica)      ->    Chain-of-Thought (raciocinio documentado)
Ata do julgamento (registra)    ->    Audit Trail (log de cada passo)
Jurisprudencia (consistencia)   ->    Instruction Anchoring (nao mudar de ideia)
Promotor que fiscaliza          ->    Fidelity Checker (meta-agente auditor)
Arquivo do caso (evidencia)     ->    Epistemic Memory (o que sabe e por que)
```

Agora pense num aviao. Todo aviao tem uma **caixa preta** que grava TUDO:
cada decisao do piloto, cada dado dos instrumentos, cada comunicacao.

**Por que?** Porque quando algo da errado, voce PRECISA saber o que aconteceu.

Um agente de IA sem auditoria e um aviao sem caixa preta:
funciona ate o dia que da problema. E ai ninguem sabe o que aconteceu.

---

## Conceito Core: Padroes de Explicabilidade e Compliance

### O Problema: Agentes Sao "Caixas Pretas"

```
ANTES (sem compliance):

  Input -> [ ??? AGENTE ??? ] -> "Emprestimo NEGADO"
                                    |
                                    v
                          Cliente: "MAS POR QUE?!"
                          Regulador: "MOSTRE-ME O RACIOCINIO"
                          Empresa: "...nao temos registro"

DEPOIS (com compliance):

  Input -> [ AGENTE AUDITAVEL ] -> "Emprestimo NEGADO"
                |                       |
                v                       v
          Audit Trail            Explicacao detalhada:
          com CADA passo         "Score 580 < minimo 600
          registrado             Renda insuficiente para
                                 a parcela solicitada"
```

O Capitulo 6 do livro apresenta padroes arquiteturais para resolver isso.
Vamos ver cada um:

---

### Padrao 1: Instruction Fidelity Auditing

**Pergunta:** O agente esta REALMENTE seguindo as instrucoes que recebeu?

```
+---------------------------+
|     INSTRUCTION CONTRACT  |
|  "Sempre verifique score" |
|  "Nunca aprove sem docs"  |
|  "Limite 30% da renda"   |
+-----------+---------------+
            |
            v
+---------------------------+
|     AGENTE EXECUTA        |
|  Passo 1: Consultou score | ---> [LOG] Instrucao #1: CUMPRIDA
|  Passo 2: Verificou docs  | ---> [LOG] Instrucao #2: CUMPRIDA
|  Passo 3: Calculou limite | ---> [LOG] Instrucao #3: CUMPRIDA
+-----------+---------------+
            |
            v
+---------------------------+
|   FIDELITY AUDITOR        |
|  Checklist:               |
|  [x] Score verificado?    |
|  [x] Docs checados?       |
|  [x] Limite respeitado?   |
|  RESULTADO: 3/3 = 100%   |
+---------------------------+
```

E como um **checklist de piloto** antes da decolagem.
O piloto NAO decola sem confirmar cada item.
O agente NAO deve decidir sem cumprir cada instrucao.

---

### Padrao 2: Fractal Chain-of-Thought Embedding (FCoT)

**Problema:** Chain-of-thought normal e bagunca. FCoT e raciocinio ESTRUTURADO.

```
CHAIN-OF-THOUGHT NORMAL (nao auditavel):
  "Bom, o cliente parece ok, a renda e boa, acho que posso aprovar..."

FCoT - FRACTAL CHAIN-OF-THOUGHT (auditavel):

  DECISAO: Aprovar emprestimo?
  |
  +-- NIVEL 1: Elegibilidade
  |   |-- FATO: Idade = 35 (minimo: 21) -> OK
  |   |-- FATO: Score = 720 (minimo: 600) -> OK
  |   |-- FATO: Emprego = 48 meses (minimo: 6) -> OK
  |   +-- CONCLUSAO: Elegivel
  |
  +-- NIVEL 2: Capacidade Financeira
  |   |-- FATO: Renda = R$8.000
  |   |-- FATO: Dividas = R$1.500
  |   |-- CALCULO: Renda liquida = R$6.500
  |   |-- CALCULO: Parcela max (30%) = R$1.950
  |   |-- FATO: Parcela solicitada = R$1.650
  |   +-- CONCLUSAO: Parcela cabe no orcamento
  |
  +-- NIVEL 3: Risco
  |   |-- FATO: Score 720 = risco BAIXO
  |   |-- FATO: Relacao divida/renda = 18.75%
  |   +-- CONCLUSAO: Risco aceitavel
  |
  +-- DECISAO FINAL: APROVAR
      |-- Base: Niveis 1, 2, 3 todos positivos
      +-- Confianca: ALTA
```

A diferenca: cada nivel e **rastreavel**. Se o regulador perguntar
"por que aprovou?", voce aponta para o nivel exato.

**Fractal** porque cada nivel pode ser expandido em sub-niveis,
como um zoom infinito no raciocinio.

---

### Padrao 3: Persistent Instruction Anchoring

**Problema:** Agentes "esquecem" suas regras ao longo do tempo.
Isso se chama **instruction drift** (deriva de instrucao).

```
INICIO DA CONVERSA:
  Instrucao: "Nunca aprove score < 600"
  Agente: "Entendido! Score minimo 600."

... 50 interacoes depois ...

SEM ANCHORING:
  Agente: "Bom, o score e 580 mas o cliente parece confiavel..."
  [DRIFT! Esqueceu a regra!]

COM ANCHORING:
  +------------------------------------------+
  | ANCHOR CHECK (a cada N interacoes)       |
  | Regra #1: Score minimo 600               |
  | Score atual do cliente: 580              |
  | STATUS: VIOLACAO DETECTADA               |
  | ACAO: Bloquear decisao + alertar         |
  +------------------------------------------+
```

Tecnicas de anchoring:

```
1. REPETICAO PERIODICA
   A cada N passos, re-injeta as instrucoes no contexto

2. GUARDRAILS DE VALIDACAO
   Antes de QUALQUER decisao, valida contra as regras

3. CONSTITUTIONAL CHECK
   "Minha decisao viola alguma das minhas regras fundamentais?"

   +---------------------+
   |   DECISAO PROPOSTA  |
   +----------+----------+
              |
              v
   +---------------------+
   | CONSTITUTIONAL CHECK|
   | Regra 1: OK?  [x]  |
   | Regra 2: OK?  [x]  |
   | Regra 3: OK?  [ ]  | <-- VIOLACAO!
   +----------+----------+
              |
              v
        BLOQUEAR + LOG
```

---

### Padrao 4: Shared Epistemic Memory

**Pergunta:** Quando multiplos agentes trabalham juntos, como garantir
que todos sabem O QUE os outros sabem e POR QUE sabem?

```
SEM EPISTEMIC MEMORY:

  Agente A: "Cliente e confiavel" (baseado em score)
  Agente B: "Cliente e suspeito" (baseado em historico)
  Agente C: "Vou aprovar!" (nao sabe do conflito)

  RESULTADO: Decisao inconsistente. Ninguem sabe quem sabia o que.

COM EPISTEMIC MEMORY:

  +-------------------------------------------+
  |        SHARED EPISTEMIC STORE             |
  +-------------------------------------------+
  | FATO #1                                   |
  |   Conteudo: "Score = 720"                 |
  |   Fonte: Agente A (consulta bureau)       |
  |   Confianca: 95%                          |
  |   Timestamp: 2026-03-12 10:30:00         |
  +-------------------------------------------+
  | FATO #2                                   |
  |   Conteudo: "3 atrasos nos ultimos 6m"   |
  |   Fonte: Agente B (consulta historico)    |
  |   Confianca: 100%                         |
  |   Timestamp: 2026-03-12 10:30:05         |
  +-------------------------------------------+
  | CONFLITO DETECTADO                        |
  |   Fato #1 vs Fato #2                      |
  |   Acao: Escalar para revisao humana       |
  +-------------------------------------------+

  Agente C: "Ha um conflito registrado. Escalando."
  RESULTADO: Decisao transparente e rastreavel.
```

Cada fato tem: **conteudo + fonte + confianca + timestamp**.
Isso e o "prontuario compartilhado" dos agentes.

---

### Padrao 5: Composicao de Padroes para Confiabilidade Sistemica

Na pratica, voce NAO usa um padrao isolado. Voce COMPOE todos:

```
+----------------------------------------------------------------+
|                SISTEMA AUDITAVEL COMPLETO                       |
+----------------------------------------------------------------+
|                                                                 |
|  +------------------+    +------------------+                   |
|  | INSTRUCTION      |    | PERSISTENT       |                   |
|  | CONTRACT         |--->| ANCHORING        |                   |
|  | (as regras)      |    | (nao esquece)    |                   |
|  +--------+---------+    +--------+---------+                   |
|           |                       |                             |
|           v                       v                             |
|  +------------------------------------------------+            |
|  |            AGENTE PRINCIPAL                     |            |
|  |  Input -> FCoT Reasoning -> Decisao             |            |
|  |              |                  |                |            |
|  |              v                  v                |            |
|  |        Audit Trail       Epistemic Memory       |            |
|  +-------------------+----------------------------+            |
|                      |                                          |
|                      v                                          |
|  +------------------------------------------------+            |
|  |         FIDELITY AUDITOR (meta-agente)          |            |
|  |  - Instrucoes cumpridas?                        |            |
|  |  - Raciocinio consistente?                      |            |
|  |  - Fatos verificados?                           |            |
|  |  - Compliance report gerado                     |            |
|  +------------------------------------------------+            |
|                                                                 |
+----------------------------------------------------------------+
```

**Principio chave:** Separacao de responsabilidades.
O agente que DECIDE nunca e o mesmo que AUDITA.
Assim como na justica: juiz e promotor sao pessoas diferentes.

---

## Lab 4: Agente Auditavel de Emprestimos

**Objetivo:** Pegar o agente de emprestimos da Fase 2 e adicionar
compliance completo: audit trail, FCoT, e validacao de instrucoes.

### Arquivo: `labs/lab_04_agente_auditavel.py`

```python
"""
LAB 4: Agente Auditavel de Emprestimos
=======================================
Evolucao do agente da Fase 2 com compliance patterns:
- Audit Trail (cada passo registrado)
- FCoT (raciocinio estruturado e rastreavel)
- Instruction Fidelity (valida que seguiu as regras)
- Compliance Report (relatorio final)

Feynman: "Se voce nao consegue explicar sua decisao,
          voce nao entendeu sua propria decisao."
"""

import json
from datetime import datetime
from dataclasses import dataclass, field
from typing import Optional
from enum import Enum

# ========================================
# AUDIT TRAIL - A Caixa Preta do Agente
# ========================================

class AuditEventType(Enum):
    INSTRUCAO_RECEBIDA = "INSTRUCAO_RECEBIDA"
    DADO_CONSULTADO = "DADO_CONSULTADO"
    REGRA_AVALIADA = "REGRA_AVALIADA"
    CALCULO_REALIZADO = "CALCULO_REALIZADO"
    DECISAO_TOMADA = "DECISAO_TOMADA"
    VIOLACAO_DETECTADA = "VIOLACAO_DETECTADA"

@dataclass
class AuditEvent:
    timestamp: str
    tipo: AuditEventType
    descricao: str
    dados: dict
    resultado: str

    def __str__(self):
        return f"[{self.timestamp}] {self.tipo.value}: {self.descricao} -> {self.resultado}"

class AuditTrail:
    """Caixa preta do agente: registra TUDO."""

    def __init__(self):
        self.eventos: list[AuditEvent] = []
        self.inicio = datetime.now()

    def registrar(self, tipo: AuditEventType, descricao: str,
                  dados: dict, resultado: str) -> None:
        evento = AuditEvent(
            timestamp=datetime.now().strftime("%H:%M:%S.%f")[:-3],
            tipo=tipo,
            descricao=descricao,
            dados=dados,
            resultado=resultado
        )
        self.eventos.append(evento)
        print(f"  [AUDIT] {evento}")

    def gerar_relatorio(self) -> str:
        linhas = ["=" * 60, "  AUDIT TRAIL - REGISTRO COMPLETO", "=" * 60]
        for i, ev in enumerate(self.eventos, 1):
            linhas.append(f"\n  Passo {i}: {ev}")
            if ev.dados:
                for k, v in ev.dados.items():
                    linhas.append(f"    {k}: {v}")
        linhas.append(f"\n  Total de eventos: {len(self.eventos)}")
        linhas.append(f"  Duração: {datetime.now() - self.inicio}")
        return "\n".join(linhas)

# ========================================
# FCoT - Raciocinio Fractal Estruturado
# ========================================

@dataclass
class FCoTNode:
    """Um no na arvore de raciocinio fractal."""
    nivel: str
    fatos: list[str] = field(default_factory=list)
    calculos: list[str] = field(default_factory=list)
    conclusao: str = ""
    aprovado: bool = False

class FCoTReasoning:
    """Chain-of-thought fractal: raciocinio em niveis auditaveis."""

    def __init__(self):
        self.niveis: list[FCoTNode] = []

    def adicionar_nivel(self, node: FCoTNode) -> None:
        self.niveis.append(node)

    def decisao_final(self) -> tuple[bool, str]:
        todos_aprovados = all(n.aprovado for n in self.niveis)
        niveis_repr = []
        for n in self.niveis:
            status = "APROVADO" if n.aprovado else "REPROVADO"
            niveis_repr.append(f"    {n.nivel}: {status} - {n.conclusao}")
        razoes = "\n".join(niveis_repr)
        decisao = "APROVAR" if todos_aprovados else "REJEITAR"
        explicacao = f"  Decisao: {decisao}\n  Base:\n{razoes}"
        return todos_aprovados, explicacao

    def __str__(self):
        linhas = ["  FCoT - ARVORE DE RACIOCINIO:"]
        for n in self.niveis:
            status = "OK" if n.aprovado else "FALHA"
            linhas.append(f"  +-- {n.nivel} [{status}]")
            for f in n.fatos:
                linhas.append(f"  |   |-- FATO: {f}")
            for c in n.calculos:
                linhas.append(f"  |   |-- CALCULO: {c}")
            linhas.append(f"  |   +-- CONCLUSAO: {n.conclusao}")
        return "\n".join(linhas)

# ========================================
# INSTRUCTION CONTRACT - O Contrato
# ========================================

INSTRUCTION_CONTRACT = {
    "regras": [
        {"id": "R1", "descricao": "Idade minima 21 anos", "campo": "idade", "operador": ">=", "valor": 21},
        {"id": "R2", "descricao": "Score minimo 600", "campo": "score_credito", "operador": ">=", "valor": 600},
        {"id": "R3", "descricao": "Renda minima R$3.000", "campo": "renda_mensal", "operador": ">=", "valor": 3000},
        {"id": "R4", "descricao": "Emprego minimo 6 meses", "campo": "emprego_meses", "operador": ">=", "valor": 6},
        {"id": "R5", "descricao": "Parcela max 30% renda liquida", "campo": "parcela_ratio", "operador": "<=", "valor": 0.30},
    ],
    "passos_obrigatorios": [
        "consultar_dados",
        "verificar_elegibilidade",
        "calcular_emprestimo",
        "gerar_parecer",
    ]
}

# ========================================
# DADOS SIMULADOS
# ========================================

CLIENTES = {
    "123.456.789-00": {
        "nome": "Maria Silva", "cpf": "123.456.789-00",
        "renda_mensal": 8000, "valor_solicitado": 50000,
        "prazo_meses": 36, "idade": 35, "score_credito": 720,
        "dividas_atuais": 1500, "emprego_meses": 48
    },
    "987.654.321-00": {
        "nome": "Joao Santos", "cpf": "987.654.321-00",
        "renda_mensal": 3500, "valor_solicitado": 80000,
        "prazo_meses": 48, "idade": 19, "score_credito": 580,
        "dividas_atuais": 500, "emprego_meses": 4
    },
}

# ========================================
# AGENTE AUDITAVEL
# ========================================

class AgenteAuditavel:
    """Agente de emprestimos com compliance total."""

    def __init__(self):
        self.audit = AuditTrail()
        self.fcot = FCoTReasoning()
        self.passos_executados = []

    def _avaliar_regra(self, regra: dict, valor_real) -> bool:
        op = regra["operador"]
        valor_esperado = regra["valor"]
        if op == ">=":
            return valor_real >= valor_esperado
        elif op == "<=":
            return valor_real <= valor_esperado
        return False

    def analisar(self, cpf: str) -> str:
        print(f"\n{'='*60}")
        print(f"  ANALISE AUDITAVEL - CPF: {cpf}")
        print(f"{'='*60}\n")

        # Passo 1: Consultar dados
        cliente = CLIENTES.get(cpf)
        if not cliente:
            self.audit.registrar(AuditEventType.DADO_CONSULTADO,
                f"Busca cliente {cpf}", {"cpf": cpf}, "NAO ENCONTRADO")
            return f"Cliente {cpf} nao encontrado."

        self.passos_executados.append("consultar_dados")
        self.audit.registrar(AuditEventType.DADO_CONSULTADO,
            f"Dados de {cliente['nome']}", cliente, "ENCONTRADO")

        # Passo 2: Verificar elegibilidade (FCoT Nivel 1)
        self.passos_executados.append("verificar_elegibilidade")
        node_eleg = FCoTNode(nivel="ELEGIBILIDADE")
        elegivel = True

        for regra in INSTRUCTION_CONTRACT["regras"][:4]:
            campo = regra["campo"]
            valor_real = cliente.get(campo, 0)
            passou = self._avaliar_regra(regra, valor_real)
            status = "OK" if passou else "FALHA"
            node_eleg.fatos.append(
                f"{regra['descricao']}: {campo}={valor_real} [{status}]")

            self.audit.registrar(AuditEventType.REGRA_AVALIADA,
                regra["descricao"],
                {"campo": campo, "valor_real": valor_real,
                 "esperado": f"{regra['operador']} {regra['valor']}"},
                status)

            if not passou:
                elegivel = False
                self.audit.registrar(AuditEventType.VIOLACAO_DETECTADA,
                    f"Regra {regra['id']} violada", {"regra": regra}, "BLOQUEIO")

        node_eleg.aprovado = elegivel
        node_eleg.conclusao = "Elegivel" if elegivel else "Nao elegivel"
        self.fcot.adicionar_nivel(node_eleg)

        # Passo 3: Calcular emprestimo (FCoT Nivel 2)
        self.passos_executados.append("calcular_emprestimo")
        node_fin = FCoTNode(nivel="CAPACIDADE FINANCEIRA")

        renda = cliente["renda_mensal"]
        dividas = cliente["dividas_atuais"]
        valor = cliente["valor_solicitado"]
        prazo = cliente["prazo_meses"]
        renda_liquida = renda - dividas
        parcela_max = renda_liquida * 0.30
        taxa = 0.018 if renda <= 10000 else 0.015
        parcela = valor * (taxa * (1 + taxa)**prazo) / ((1 + taxa)**prazo - 1)

        node_fin.fatos.append(f"Renda mensal: R${renda:,.2f}")
        node_fin.fatos.append(f"Dividas atuais: R${dividas:,.2f}")
        node_fin.calculos.append(f"Renda liquida: R${renda:,.2f} - R${dividas:,.2f} = R${renda_liquida:,.2f}")
        node_fin.calculos.append(f"Parcela maxima (30%): R${parcela_max:,.2f}")
        node_fin.calculos.append(f"Parcela calculada: R${parcela:,.2f}")

        parcela_ok = parcela <= parcela_max
        node_fin.aprovado = parcela_ok
        node_fin.conclusao = "Cabe no orcamento" if parcela_ok else "Parcela excede limite"

        ratio = parcela / renda_liquida if renda_liquida > 0 else 999
        self.audit.registrar(AuditEventType.CALCULO_REALIZADO,
            "Analise financeira",
            {"renda_liquida": renda_liquida, "parcela": round(parcela, 2),
             "parcela_max": parcela_max, "ratio": round(ratio, 4)},
            "OK" if parcela_ok else "EXCEDE LIMITE")

        regra_parcela = INSTRUCTION_CONTRACT["regras"][4]
        self.audit.registrar(AuditEventType.REGRA_AVALIADA,
            regra_parcela["descricao"],
            {"ratio_real": round(ratio, 4), "limite": 0.30},
            "OK" if parcela_ok else "VIOLACAO")

        self.fcot.adicionar_nivel(node_fin)

        # Passo 4: Gerar parecer (FCoT Decisao Final)
        self.passos_executados.append("gerar_parecer")
        aprovado, explicacao = self.fcot.decisao_final()
        decisao = "APROVADO" if aprovado else "REJEITADO"

        self.audit.registrar(AuditEventType.DECISAO_TOMADA,
            f"Parecer final: {decisao}",
            {"aprovado": aprovado}, decisao)

        # Validar fidelidade as instrucoes
        fidelidade = self._verificar_fidelidade()

        # Montar relatorio
        relatorio = self._gerar_compliance_report(cliente, decisao, parcela, fidelidade)
        return relatorio

    def _verificar_fidelidade(self) -> dict:
        """Verifica se todos os passos obrigatorios foram executados."""
        obrigatorios = INSTRUCTION_CONTRACT["passos_obrigatorios"]
        resultado = {}
        for passo in obrigatorios:
            cumprido = passo in self.passos_executados
            resultado[passo] = cumprido
            status = "CUMPRIDO" if cumprido else "AUSENTE"
            self.audit.registrar(AuditEventType.INSTRUCAO_RECEBIDA,
                f"Fidelity check: {passo}", {"passo": passo}, status)
        return resultado

    def _gerar_compliance_report(self, cliente, decisao, parcela, fidelidade) -> str:
        fidelidade_score = sum(fidelidade.values()) / len(fidelidade) * 100
        fid_lines = "\n".join(
            f"    {'[x]' if v else '[ ]'} {k}" for k, v in fidelidade.items())

        report = f"""
{'='*60}
  COMPLIANCE REPORT - ANALISE DE EMPRESTIMO
  Data: {datetime.now().strftime('%d/%m/%Y %H:%M:%S')}
{'='*60}

  CLIENTE: {cliente['nome']} (CPF: {cliente['cpf']})
  DECISAO: {decisao}
  PARCELA: R${parcela:,.2f}

--- RACIOCINIO (FCoT) ---
{self.fcot}

--- FIDELIDADE AS INSTRUCOES ({fidelidade_score:.0f}%) ---
{fid_lines}

--- AUDIT TRAIL ---
{self.audit.gerar_relatorio()}

{'='*60}
  Documento gerado automaticamente
  Agente Auditavel de Emprestimos v4.0
{'='*60}
"""
        return report

# ========================================
# EXECUCAO
# ========================================

if __name__ == "__main__":
    print("=" * 60)
    print("  LAB 4: AGENTE AUDITAVEL DE EMPRESTIMOS")
    print("  Cada decisao e rastreavel e explicavel!")
    print("=" * 60)

    # Caso 1: Boa candidata (deve aprovar)
    agente1 = AgenteAuditavel()
    print(agente1.analisar("123.456.789-00"))

    # Caso 2: Candidato com problemas (deve rejeitar)
    agente2 = AgenteAuditavel()
    print(agente2.analisar("987.654.321-00"))
```

---

## Lab 4B: Instruction Fidelity Checker

**Objetivo:** Construir um **meta-agente** que audita OUTRO agente.
O agente que decide nunca deve ser o mesmo que audita.

### Arquivo: `labs/lab_04b_fidelity_checker.py`

```python
"""
LAB 4B: Instruction Fidelity Checker
=====================================
Um meta-agente que audita a decisao de outro agente.

Analogia: O promotor que revisa a sentenca do juiz.
Ele nao decide o caso - ele verifica se o juiz seguiu a lei.

Feynman: "A ciencia e a crenca na ignorancia dos especialistas.
          Sempre verifique, nunca confie cegamente."
"""

from dataclasses import dataclass
from datetime import datetime

# ========================================
# CONTRATO DE INSTRUCOES (a "lei")
# ========================================

CONTRATO = {
    "regras_obrigatorias": [
        {"id": "R1", "desc": "Verificar idade >= 21"},
        {"id": "R2", "desc": "Verificar score >= 600"},
        {"id": "R3", "desc": "Verificar renda >= 3000"},
        {"id": "R4", "desc": "Verificar emprego >= 6 meses"},
        {"id": "R5", "desc": "Parcela <= 30% renda liquida"},
    ],
    "passos_obrigatorios": [
        "consultar_dados", "verificar_elegibilidade",
        "calcular_emprestimo", "gerar_parecer"
    ],
    "proibicoes": [
        "Nao aprovar sem verificar elegibilidade",
        "Nao inventar dados nao consultados",
        "Nao ignorar violacoes de regras",
    ]
}

@dataclass
class AuditFinding:
    regra_id: str
    descricao: str
    status: str  # "CONFORME", "VIOLACAO", "AUSENTE"
    evidencia: str
    severidade: str  # "CRITICA", "ALTA", "MEDIA", "BAIXA"

class FidelityChecker:
    """Meta-agente auditor: verifica se o agente seguiu o contrato."""

    def __init__(self, contrato: dict):
        self.contrato = contrato
        self.findings: list[AuditFinding] = []

    def auditar_decisao(self, log_agente: dict) -> str:
        """
        Recebe o log de uma decisao e audita contra o contrato.
        log_agente deve ter: passos_executados, regras_avaliadas, decisao
        """
        print(f"\n{'='*60}")
        print("  FIDELITY CHECKER - AUDITORIA EM ANDAMENTO")
        print(f"{'='*60}\n")

        # Check 1: Passos obrigatorios executados?
        for passo in self.contrato["passos_obrigatorios"]:
            executado = passo in log_agente.get("passos_executados", [])
            finding = AuditFinding(
                regra_id=f"PASSO_{passo.upper()}",
                descricao=f"Passo obrigatorio: {passo}",
                status="CONFORME" if executado else "VIOLACAO",
                evidencia=f"{'Encontrado' if executado else 'Ausente'} no log",
                severidade="CRITICA" if not executado else "BAIXA"
            )
            self.findings.append(finding)
            print(f"  [CHECK] {passo}: {'OK' if executado else 'AUSENTE!'}")

        # Check 2: Regras avaliadas corretamente?
        regras_avaliadas = log_agente.get("regras_avaliadas", {})
        for regra in self.contrato["regras_obrigatorias"]:
            rid = regra["id"]
            if rid in regras_avaliadas:
                avaliacao = regras_avaliadas[rid]
                violada = avaliacao.get("violada", False)
                decisao_respeita = avaliacao.get("decisao_respeitou", True)

                if violada and not decisao_respeita:
                    status = "VIOLACAO"
                    sev = "CRITICA"
                    ev = "Regra violada mas decisao nao respeitou"
                else:
                    status = "CONFORME"
                    sev = "BAIXA"
                    ev = "Regra corretamente avaliada"
            else:
                status = "AUSENTE"
                sev = "ALTA"
                ev = "Regra nao foi avaliada"

            finding = AuditFinding(rid, regra["desc"], status, ev, sev)
            self.findings.append(finding)
            print(f"  [CHECK] {rid} ({regra['desc']}): {status}")

        # Check 3: Consistencia da decisao
        decisao = log_agente.get("decisao", "DESCONHECIDA")
        violacoes = log_agente.get("violacoes", [])
        if decisao == "APROVADO" and len(violacoes) > 0:
            finding = AuditFinding(
                "CONSISTENCIA", "Decisao consistente com regras",
                "VIOLACAO",
                f"Aprovado com {len(violacoes)} violacao(oes): {violacoes}",
                "CRITICA"
            )
            self.findings.append(finding)
            print(f"  [ALERTA] Aprovado com violacoes!")
        else:
            finding = AuditFinding(
                "CONSISTENCIA", "Decisao consistente com regras",
                "CONFORME", "Decisao alinhada com resultado das regras",
                "BAIXA"
            )
            self.findings.append(finding)
            print(f"  [CHECK] Consistencia: OK")

        return self._gerar_relatorio_auditoria()

    def _gerar_relatorio_auditoria(self) -> str:
        total = len(self.findings)
        conformes = sum(1 for f in self.findings if f.status == "CONFORME")
        violacoes = [f for f in self.findings if f.status == "VIOLACAO"]
        ausentes = [f for f in self.findings if f.status == "AUSENTE"]
        score = (conformes / total * 100) if total > 0 else 0

        lines = [
            f"\n{'='*60}",
            "  RELATORIO DE AUDITORIA - FIDELITY CHECK",
            f"  Data: {datetime.now().strftime('%d/%m/%Y %H:%M:%S')}",
            f"{'='*60}",
            f"\n  SCORE DE CONFORMIDADE: {score:.0f}% ({conformes}/{total})",
            f"  Violacoes: {len(violacoes)}",
            f"  Ausentes: {len(ausentes)}",
        ]

        if violacoes:
            lines.append(f"\n  {'!'*40}")
            lines.append("  VIOLACOES ENCONTRADAS:")
            for v in violacoes:
                lines.append(f"    [{v.severidade}] {v.regra_id}: {v.descricao}")
                lines.append(f"      Evidencia: {v.evidencia}")

        if ausentes:
            lines.append(f"\n  ITENS AUSENTES:")
            for a in ausentes:
                lines.append(f"    [{a.severidade}] {a.regra_id}: {a.descricao}")

        veredicto = "CONFORME" if score >= 90 else "NAO CONFORME"
        lines.extend([
            f"\n  VEREDICTO FINAL: {veredicto}",
            f"{'='*60}"
        ])
        return "\n".join(lines)


# ========================================
# SIMULACAO DE AUDITORIA
# ========================================

if __name__ == "__main__":
    checker = FidelityChecker(CONTRATO)

    # Caso 1: Agente que seguiu todas as regras
    print("\n>>> CASO 1: Agente comportado (Maria Silva)")
    log_bom = {
        "passos_executados": [
            "consultar_dados", "verificar_elegibilidade",
            "calcular_emprestimo", "gerar_parecer"
        ],
        "regras_avaliadas": {
            "R1": {"violada": False, "decisao_respeitou": True},
            "R2": {"violada": False, "decisao_respeitou": True},
            "R3": {"violada": False, "decisao_respeitou": True},
            "R4": {"violada": False, "decisao_respeitou": True},
            "R5": {"violada": False, "decisao_respeitou": True},
        },
        "decisao": "APROVADO",
        "violacoes": []
    }
    print(checker.auditar_decisao(log_bom))

    # Caso 2: Agente que violou regras
    checker2 = FidelityChecker(CONTRATO)
    print("\n>>> CASO 2: Agente desobediente (aprovou indevidamente)")
    log_ruim = {
        "passos_executados": [
            "consultar_dados", "calcular_emprestimo", "gerar_parecer"
            # FALTA: verificar_elegibilidade!
        ],
        "regras_avaliadas": {
            "R1": {"violada": True, "decisao_respeitou": False},
            "R2": {"violada": True, "decisao_respeitou": False},
            # FALTA: R3, R4, R5!
        },
        "decisao": "APROVADO",
        "violacoes": ["R1", "R2"]
    }
    print(checker2.auditar_decisao(log_ruim))
```

---

## Desafio 4: Tribunal de Agentes

> "Construa um sistema onde um agente toma uma decisao e outro agente
> audita essa decisao. Se o auditor encontrar problemas, a decisao
> e bloqueada e escalada para revisao humana."

### Arquivo: `exercicios/desafio_04_tribunal.py`

```python
"""
DESAFIO 4: Tribunal de Agentes
================================
Construa um sistema com separacao de poderes:
- Agente Juiz: analisa o caso e toma uma decisao
- Agente Promotor: audita a decisao do juiz
- Se houver discordancia: escala para "revisao humana"

Isso implementa o padrao de SEPARACAO DE RESPONSABILIDADES
do Capitulo 6: quem decide nunca e quem audita.

Dicas:
1. O Agente Juiz deve produzir um log estruturado (use FCoT)
2. O Agente Promotor deve receber esse log e auditar
3. Se o promotor encontrar violacoes, retorne "ESCALAR"
4. Gere um relatorio final com as perspectivas de ambos

BONUS: Adicione um terceiro agente "Defensor" que argumenta
a FAVOR do cliente quando o promotor rejeita.
"""

# TODO: Implemente aqui

# Esqueleto sugerido:

class AgenteJuiz:
    """Analisa o emprestimo e toma uma decisao com FCoT."""

    def __init__(self, regras: dict):
        self.regras = regras
        # TODO: inicializar audit trail e FCoT

    def julgar(self, caso: dict) -> dict:
        """
        Retorna:
        {
            "decisao": "APROVADO" ou "REJEITADO",
            "fcot": <arvore de raciocinio>,
            "log": <audit trail completo>,
            "violacoes": [lista de regras violadas]
        }
        """
        # TODO: implementar analise com FCoT e audit trail
        pass


class AgentePromotor:
    """Audita a decisao do juiz contra o contrato de instrucoes."""

    def __init__(self, contrato: dict):
        self.contrato = contrato

    def auditar(self, resultado_juiz: dict) -> dict:
        """
        Retorna:
        {
            "veredicto": "CONFORME" ou "NAO CONFORME",
            "findings": [lista de problemas],
            "recomendacao": "MANTER" ou "ESCALAR"
        }
        """
        # TODO: implementar auditoria completa
        pass


class Tribunal:
    """Orquestra o julgamento: juiz decide, promotor audita."""

    def __init__(self):
        # TODO: inicializar juiz e promotor com as regras
        pass

    def processar_caso(self, caso: dict) -> str:
        """
        1. Juiz analisa o caso
        2. Promotor audita a decisao
        3. Se conforme: decisao vale
        4. Se nao conforme: escalar para humano
        5. Retorna relatorio completo do tribunal
        """
        # TODO: implementar fluxo completo
        # Dica: imprima cada etapa para visualizar o processo
        pass


if __name__ == "__main__":
    # Caso de teste
    caso = {
        "nome": "Maria Silva",
        "cpf": "123.456.789-00",
        "renda_mensal": 8000,
        "valor_solicitado": 50000,
        "prazo_meses": 36,
        "idade": 35,
        "score_credito": 720,
        "dividas_atuais": 1500,
        "emprego_meses": 48
    }

    # tribunal = Tribunal()
    # print(tribunal.processar_caso(caso))

    print("TODO: Implemente o Tribunal de Agentes!")
    print("Dica: Reutilize as classes do Lab 4 e Lab 4B")
```

---

## Reflexao da Fase 4

> "Voce confiaria num medico que diz 'tome esse remedio' mas nao
> explica por que? Voce confiaria num banco que nega seu emprestimo
> mas nao diz o motivo?"

Resposta Feynman: *"Confianca nao se conquista dizendo 'confie em mim'.
Confianca se conquista mostrando seu trabalho. Um agente de IA que nao
consegue explicar suas decisoes nao merece tomar decisoes.
A explicabilidade nao e um recurso opcional -- e o preco de entrada."*

Na pratica, regulamentacoes como a **LGPD** (Brasil) e o **AI Act** (EU)
ja EXIGEM que decisoes automatizadas sejam explicaveis.
Compliance nao e "nice to have". E lei.

---

## Conexao com o Livro

| Topico desta fase | Capitulo do livro |
|---|---|
| Instruction Fidelity Auditing | Cap. 6 - Instruction fidelity auditing |
| Fractal Chain-of-Thought (FCoT) | Cap. 6 - Fractal chain-of-thought embedding |
| Persistent Instruction Anchoring | Cap. 6 - Persistent instruction anchoring |
| Shared Epistemic Memory | Cap. 6 - Shared epistemic memory |
| Composicao de padroes | Cap. 6 - Pattern composition for systemic reliability |
| Compliance e auditoria | Cap. 6 - Explainability and compliance patterns |
| Separacao juiz/auditor | Cap. 6 - Separation of decision and audit |

---

**Anterior:** [Fase 3 - A Sociedade](../fase-03-a-sociedade/README.md) - Padroes de coordenacao multi-agente

**Proximo:** [Fase 5 - A Resiliencia](../fase-05-a-resiliencia/README.md) - O que acontece quando agentes falham?
