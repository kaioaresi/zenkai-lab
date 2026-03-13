# Fase 8: O Mundo Real (FINAL)

> **Pergunta Gatilho:** Voce construiu um agente incrivel no Jupyter Notebook.
> Parabens. Agora... como voce coloca isso em producao servindo 10.000 usuarios
> por dia sem cair, sem vazar dados, e sem estourar o orcamento?

```
    _____ ___ _   _    _    _     _____
   |  ___|_ _| \ | |  / \  | |   | ____|
   | |_   | ||  \| | / _ \ | |   |  _|
   |  _|  | || |\  |/ ___ \| |___| |___
   |_|   |___|_| \_/_/   \_\_____|_____|

   +-----------------------------------------+
   |  FASE 8 - O GRAND FINALE                |
   |  De prototype a producao.               |
   |  De hobby a sistema enterprise.         |
   |  De "funciona na minha maquina" a       |
   |  "funciona para 10.000 usuarios/dia".   |
   +-----------------------------------------+
```

---

## A Analogia Feynman: Da Garagem a Fabrica

Voce ja viu aqueles videos de gente construindo um carro na garagem?
Fica lindo. Funciona. Anda. O cara posta no YouTube e todo mundo aplaude.

Agora... tenta fabricar 1.000 copias desse carro.

```
GARAGEM (Notebook)                    FABRICA (Producao)
==================                    ==================
1 carro                               1.000 carros/mes
Voce e o mecanico                     200 operarios
Se quebra, voce conserta              Se quebra, milhares parados
Nao precisa de manual                 Manual de 500 paginas
Gasolina do posto                     Cadeia de suprimentos global
"Funciona pra mim"                    "Funciona para todo mundo"
```

A SpaceX tem a melhor analogia: o foguete que funciona na simulacao
AINDA precisa sobreviver as condicoes reais de lancamento. Vibracao,
temperatura, pressao, falhas de sensores. A engenharia de producao
e **completamente diferente** da engenharia de prototipo.

```
PROTOTIPO                              PRODUCAO
  "O agente responde certo"     ->    "O agente responde certo 99.9% das vezes"
  "Rodou no meu notebook"       ->    "Roda em 3 containers com auto-scaling"
  "Usei minha API key"          ->    "Secrets manager + rotacao de chaves"
  "Deu erro, reiniciei"         ->    "Circuit breaker + retry + dead letter queue"
  "Custou $2 nos testes"        ->    "Budget de $500/mes com alertas"
  "Eu vi o log"                 ->    "Dashboards + alertas + traces distribuidos"
```

**O salto de notebook para producao e onde 90% dos projetos de IA morrem.**
Esta fase e sobre sobreviver a esse salto.

---

## Conceito Core: Arquitetura de Producao para Multi-Agentes

### System-Level Patterns (Capitulos 10, 12-15)

Quando voce sai do notebook e vai para producao, surgem problemas
que voce nunca pensou. O livro chama isso de "System-Level Patterns":

```
+================================================================+
|              ARQUITETURA DE PRODUCAO MULTI-AGENTE               |
+================================================================+
|                                                                 |
|  +-------------------+    +-------------------+                 |
|  |   API GATEWAY     |    |   LOAD BALANCER   |                 |
|  | (autenticacao,    |    | (distribui carga  |                 |
|  |  rate limiting)   |    |  entre replicas)  |                 |
|  +---------+---------+    +---------+---------+                 |
|            |                        |                           |
|            v                        v                           |
|  +--------------------------------------------------+          |
|  |           AGENT ORCHESTRATOR                      |          |
|  |  (decide qual agente cuida de cada tarefa)        |          |
|  +------+----------+----------+----------+----------+          |
|         |          |          |          |                      |
|         v          v          v          v                      |
|  +---------+ +---------+ +---------+ +---------+               |
|  | Agente  | | Agente  | | Agente  | | Agente  |               |
|  | Credito | | Compliance| | Risco | | Parecer |               |
|  +---------+ +---------+ +---------+ +---------+               |
|         |          |          |          |                      |
|         v          v          v          v                      |
|  +--------------------------------------------------+          |
|  |              TOOL & AGENT REGISTRY                |          |
|  |  (catalogo centralizado de quem faz o que)        |          |
|  +--------------------------------------------------+          |
|         |          |          |          |                      |
|         v          v          v          v                      |
|  +---------+ +---------+ +---------+ +---------+               |
|  |  LLM    | |  DB     | |  APIs   | |  File   |               |
|  | Provider| | Store   | | Externas| | Storage |               |
|  +---------+ +---------+ +---------+ +---------+               |
|                                                                 |
|  +--------------------------------------------------+          |
|  |            CAMADA TRANSVERSAL                     |          |
|  |  - Observability (logs, metrics, traces)          |          |
|  |  - Compliance Monitor (real-time)                 |          |
|  |  - Auth & Authorization (JWT, RBAC)               |          |
|  |  - Event Bus (comunicacao assincrona)             |          |
|  +--------------------------------------------------+          |
+================================================================+
```

### 1. Tool and Agent Registry

No notebook voce faz `tools = [tool1, tool2]` e pronto.
Em producao, voce precisa de um **catalogo centralizado**:

```
AGENT REGISTRY
==============
+------------------+-------------+----------+----------+
| Agente           | Versao      | Status   | SLA      |
+------------------+-------------+----------+----------+
| credito-analyzer | v2.3.1      | ATIVO    | 500ms    |
| compliance-check | v1.8.0      | ATIVO    | 200ms    |
| risk-assessor    | v3.0.0-beta | CANARY   | 800ms    |
| parecer-gen      | v2.1.0      | ATIVO    | 1000ms   |
+------------------+-------------+----------+----------+

TOOL REGISTRY
=============
+------------------+------------------+-----------+
| Tool             | Agentes que usam | Rate Limit|
+------------------+------------------+-----------+
| consultar_cpf    | credito, risk    | 100/min   |
| buscar_score     | credito          | 50/min    |
| verificar_lgpd   | compliance       | 200/min   |
| gerar_documento  | parecer          | 30/min    |
+------------------+------------------+-----------+
```

**Por que?** Porque em producao voce precisa saber:
- Quais agentes estao rodando
- Qual versao de cada um
- Se um agente cair, quem e afetado
- Quanto cada tool esta sendo usada

### 2. Real-Time Compliance Monitoring

Na Fase 4, voce aprendeu compliance. Em producao, isso precisa ser **real-time**:

```
                 CADA REQUISICAO
                      |
                      v
              +---------------+
              | Pre-Check     |
              | - Dados PII?  |
              | - Jurisdicao? |
              | - Consent?    |
              +-------+-------+
                      |
              APROVADO? -----> NAO --> BLOQUEAR + ALERTAR
                      |
                     SIM
                      |
                      v
              +---------------+
              | Processamento |
              | pelo Agente   |
              +-------+-------+
                      |
                      v
              +---------------+
              | Post-Check    |
              | - Output PII? |
              | - Bias check? |
              | - Audit log?  |
              +-------+-------+
                      |
                      v
                   RESPOSTA
```

### 3. Agent Authentication and Authorization

Cada agente e cada usuario precisa de identidade e permissoes:

```
MODELO RBAC PARA AGENTES
=========================

Usuario "analista_junior":
  -> Pode invocar: agente_consulta (READ)
  -> NAO pode: agente_aprovacao (WRITE)

Usuario "gerente":
  -> Pode invocar: TODOS os agentes
  -> Pode: aprovar/rejeitar recomendacoes

Agente "credito-analyzer":
  -> Pode acessar: API do Serasa, DB de clientes
  -> NAO pode: modificar saldos, acessar dados de RH

Agente "compliance-check":
  -> Pode acessar: TUDO (em modo read-only)
  -> Pode: bloquear operacoes que violam LGPD
```

### 4. Event-Driven Reactivity

Em producao, agentes nao esperam ser chamados. Eles **reagem a eventos**:

```
EVENTO: novo_pedido_emprestimo
  |
  +--> [Agente Credito] analisa automaticamente
  |
  +--> [Agente Compliance] verifica LGPD automaticamente
  |
  +--> [Agente Fraude] checa padroes suspeitos
  |
  +--> [Event: analise_completa]
         |
         +--> [Agente Parecer] gera documento final
```

Isso usa filas de mensagens (RabbitMQ, SQS, Kafka) em vez de
chamadas diretas. **Desacoplamento** e a palavra-chave.

---

### Roadmap por Nivel de Maturidade

Nao tente ir de notebook para enterprise de uma vez. Siga o roadmap:

```
NIVEL 1: "FUNCIONA"                    Semana 1-2
==================================================
[x] Agente funcionando localmente
[x] Testes basicos passando
[x] API simples (FastAPI)
[x] Logs estruturados (JSON)
[x] .env para secrets
[x] Docker basico

NIVEL 2: "CONFIAVEL"                   Semana 3-6
==================================================
[x] Tudo do Nivel 1 +
[x] Circuit breaker e retry com backoff
[x] Rate limiting por usuario
[x] Monitoramento (Prometheus + Grafana)
[x] Testes de integracao
[x] CI/CD pipeline basico
[x] Compliance pre/post checks
[x] Alertas (PagerDuty, Slack)
[x] Multi-agent com orquestrador

NIVEL 3: "ENTERPRISE"                  Semana 7-12
==================================================
[x] Tudo do Nivel 2 +
[x] Auto-scaling (Kubernetes)
[x] A/B testing de prompts
[x] Human-in-the-loop integrado
[x] Audit trail completo
[x] Feedback loop (agentes que aprendem)
[x] Multi-region deployment
[x] Cost management automatizado
[x] Chaos engineering (testes de falha)
[x] SOC2 / LGPD compliance completo
```

---

### Framework Comparison: CrewAI vs LangGraph vs Google ADK

Voce nao precisa construir tudo do zero. Existem frameworks que
resolvem 80% dos problemas de producao. Aqui esta a comparacao:

```
+==================+=================+==================+=================+
|                  |    CrewAI       |    LangGraph      |   Google ADK    |
+==================+=================+==================+=================+
| Filosofia        | "Equipe de      | "Maquina de      | "SDK integrado  |
|                  |  agentes"       |  estados"        |  com Google"    |
+------------------+-----------------+------------------+-----------------+
| Abstração        | ALTA            | MEDIA            | ALTA            |
| (facilidade)     | (mais simples)  | (mais controle)  | (opinativo)     |
+------------------+-----------------+------------------+-----------------+
| Modelo mental    | Hierarquia:     | Grafo: nos +     | Agentes com     |
|                  | Manager -> Crew | edges + estado   | tools nativos   |
+------------------+-----------------+------------------+-----------------+
| Orquestracao     | Sequencial,     | Qualquer fluxo   | Sequencial,     |
|                  | hierarquica     | (loops, branches | paralelo, loop  |
|                  |                 |  condicoes)      |                 |
+------------------+-----------------+------------------+-----------------+
| Estado           | Implicito       | Explicito        | Gerenciado      |
|                  | (via contexto)  | (TypedDict)      | (sessions)      |
+------------------+-----------------+------------------+-----------------+
| Human-in-loop    | Sim (callbacks) | Sim (interrupt)  | Sim (nativo)    |
+------------------+-----------------+------------------+-----------------+
| Observabilidade  | Basica          | LangSmith        | Cloud Trace     |
+------------------+-----------------+------------------+-----------------+
| Curva aprendizado| Baixa           | Media-Alta       | Media           |
+------------------+-----------------+------------------+-----------------+
| Melhor para      | MVPs rapidos,   | Fluxos complexos | Ecosistema      |
|                  | equipes         | com muitas       | Google (Vertex  |
|                  | pequenas        | condicoes        | AI, Cloud Run)  |
+------------------+-----------------+------------------+-----------------+
| Ponto fraco      | Menos controle  | Mais verboso,    | Lock-in Google, |
|                  | granular        | mais codigo      | menos flexivel  |
+------------------+-----------------+------------------+-----------------+
```

**Quando usar cada um:**

```
Voce quer...                          Use...
-------------------------------------------
Montar rapido, equipe pequena    -->  CrewAI
Controle total do fluxo          -->  LangGraph
Ecosistema Google Cloud          -->  Google ADK
Aprender conceitos               -->  Qualquer um (comece por CrewAI)
Producao enterprise              -->  LangGraph (mais controle) ou ADK (se Google)
```

---

### Observabilidade e IA Responsavel

Em producao, voce PRECISA ver o que esta acontecendo dentro dos agentes:

```
OS 4 PILARES DA OBSERVABILIDADE
================================

1. LOGS          "O que aconteceu?"
   -> Cada decisao, cada tool call, cada resposta
   -> JSON estruturado, nao print()

2. METRICAS      "Quanto esta acontecendo?"
   -> Latencia media por agente
   -> Taxa de erro por tool
   -> Custo por requisicao ($)
   -> Tokens consumidos por hora

3. TRACES        "Como aconteceu?"
   -> Trace distribuido de uma requisicao
   -> Quanto tempo em cada agente
   -> Onde esta o gargalo

4. AUDITORIA     "Por que aconteceu?"
   -> Explainability: por que o agente decidiu X
   -> Compliance: quem acessou dados sensiveis
   -> Reprodutibilidade: consegue recriar a decisao?
```

**IA Responsavel em producao nao e opcional.** E regulacao (LGPD, EU AI Act).

```
CHECKLIST DE IA RESPONSAVEL
=============================
[ ] Dados PII sao mascarados nos logs
[ ] Decisoes podem ser explicadas para o cliente
[ ] Existe botao de "contestar decisao"
[ ] Bias e monitorado (aprovacoes por genero, raca, regiao)
[ ] Modelo pode ser auditado por terceiros
[ ] Existe rollback para versao anterior
[ ] Consentimento do usuario e registrado
```

---

### Case Study Completo: Processamento de Emprestimos

Veja a evolucao do sistema que voce construiu ao longo do curso:

```
FASE 2: AGENTE UNICO
=====================
    Usuario --> [Agente Monolitico] --> Resposta
                    |
                    +-- consultar_cliente()
                    +-- verificar_elegibilidade()
                    +-- calcular_emprestimo()
                    +-- gerar_parecer()

    Problemas: ponto unico de falha, sem compliance, sem audit


FASE 3-7: MULTI-AGENTE (notebook)
===================================
    Usuario --> [Orquestrador]
                    |
                    +-- [Agente Credito]
                    +-- [Agente Compliance]
                    +-- [Agente Risco]
                    +-- [Agente Parecer]
                    +-- [Human-in-the-loop]
                    +-- [Self-improvement]

    Problemas: roda local, sem escala, sem auth, sem monitoring


FASE 8: PRODUCAO COM FRAMEWORK
================================

    Internet --> [API Gateway + Auth]
                        |
                        v
                [Load Balancer]
                   /    |    \
                  v     v     v
             [Pod 1] [Pod 2] [Pod 3]    <- Kubernetes
                  \     |     /
                   v    v    v
             [CrewAI Orchestrator]
                   |    |    |
                   v    v    v
             [Agentes especializados]
                   |    |    |
                   v    v    v
             [Tool Registry + Rate Limiter]
                   |    |    |
                   v    v    v
             [LLM Provider com fallback]
                        |
                        v
          [Observability: Logs + Metrics + Traces]
                        |
                        v
          [Compliance Monitor + Audit Trail]
```

---

## Lab 8: Deploy Completo com CrewAI

**Objetivo:** Construir o sistema de processamento de emprestimos
com CrewAI, FastAPI, logging estruturado e pronto para Docker.

### Arquivo: `labs/lab_08_producao_crewai.py`

```python
"""
LAB 8: Sistema de Processamento de Emprestimos - Producao com CrewAI
=====================================================================
O agente que nasceu com 25 linhas na Fase 0 agora e um sistema
enterprise-grade com multi-agentes, API REST e observabilidade.

Feynman: "A natureza nao se importa com o quao elegante e sua teoria.
          Ela se importa com o quao bem ela funciona."

Requisitos:
    pip install crewai fastapi uvicorn pydantic structlog
"""

import os
import uuid
import time
import json
import structlog
from datetime import datetime
from typing import Optional
from enum import Enum
from dataclasses import dataclass, field, asdict

from crewai import Agent, Task, Crew, Process
from crewai.tools import tool
from pydantic import BaseModel
from fastapi import FastAPI, HTTPException, BackgroundTasks
from fastapi.responses import JSONResponse

# ========================================
# CONFIGURACAO DE LOGGING ESTRUTURADO
# ========================================

structlog.configure(
    processors=[
        structlog.processors.TimeStamper(fmt="iso"),
        structlog.processors.add_log_level,
        structlog.processors.JSONRenderer()
    ]
)
logger = structlog.get_logger()

# ========================================
# MODELOS DE DADOS
# ========================================

class StatusEmprestimo(str, Enum):
    RECEBIDO = "recebido"
    ANALISANDO = "analisando"
    AGUARDANDO_HUMANO = "aguardando_aprovacao_humana"
    APROVADO = "aprovado"
    REJEITADO = "rejeitado"
    ERRO = "erro"

class SolicitacaoInput(BaseModel):
    nome: str
    cpf: str
    renda_mensal: float
    valor_solicitado: float
    prazo_meses: int
    idade: int
    score_credito: int
    dividas_atuais: float = 0.0

@dataclass
class Solicitacao:
    id: str = field(default_factory=lambda: str(uuid.uuid4())[:8])
    status: StatusEmprestimo = StatusEmprestimo.RECEBIDO
    dados: dict = field(default_factory=dict)
    resultado: Optional[str] = None
    audit_trail: list = field(default_factory=list)
    criado_em: str = field(default_factory=lambda: datetime.now().isoformat())

# Banco em memoria (em producao: Redis/PostgreSQL)
SOLICITACOES: dict[str, Solicitacao] = {}

# ========================================
# FERRAMENTAS DOS AGENTES
# ========================================

@tool
def analisar_credito(dados_json: str) -> str:
    """Analisa o credito do cliente baseado em renda, score e dividas."""
    dados = json.loads(dados_json)
    score = dados.get("score_credito", 0)
    renda = dados.get("renda_mensal", 0)
    dividas = dados.get("dividas_atuais", 0)
    comprometimento = dividas / renda if renda > 0 else 1.0

    if score >= 700 and comprometimento < 0.3:
        risco = "BAIXO"
    elif score >= 600 and comprometimento < 0.5:
        risco = "MEDIO"
    else:
        risco = "ALTO"

    return json.dumps({
        "score": score, "comprometimento_renda": round(comprometimento, 2),
        "nivel_risco": risco,
        "limite_sugerido": renda * 10 if risco == "BAIXO" else renda * 5 if risco == "MEDIO" else 0
    }, ensure_ascii=False)

@tool
def verificar_compliance_lgpd(dados_json: str) -> str:
    """Verifica se a solicitacao atende requisitos de compliance e LGPD."""
    dados = json.loads(dados_json)
    problemas = []
    if dados.get("idade", 0) < 18:
        problemas.append("Menor de idade - vedado por lei")
    if not dados.get("cpf"):
        problemas.append("CPF ausente - impossivel prosseguir sem identificacao")
    if dados.get("valor_solicitado", 0) > 1_000_000:
        problemas.append("Valor acima de R$1M requer aprovacao do comite")
    return json.dumps({
        "compliance_ok": len(problemas) == 0,
        "problemas": problemas,
        "lgpd_consent_required": True,
        "dados_sensiveis_detectados": ["cpf", "renda_mensal"]
    }, ensure_ascii=False)

@tool
def calcular_parcelas(parametros: str) -> str:
    """Calcula parcelas do emprestimo. Formato: valor,prazo,taxa_anual"""
    partes = parametros.split(",")
    valor = float(partes[0])
    prazo = int(partes[1])
    taxa_anual = float(partes[2]) if len(partes) > 2 else 0.18
    taxa_mensal = (1 + taxa_anual) ** (1/12) - 1
    parcela = valor * (taxa_mensal * (1 + taxa_mensal)**prazo) / ((1 + taxa_mensal)**prazo - 1)
    return json.dumps({
        "valor": valor, "prazo": prazo,
        "taxa_mensal_pct": round(taxa_mensal * 100, 2),
        "parcela_mensal": round(parcela, 2),
        "total_pago": round(parcela * prazo, 2),
        "juros_totais": round(parcela * prazo - valor, 2)
    }, ensure_ascii=False)

# ========================================
# DEFINICAO DOS AGENTES (CrewAI)
# ========================================

def criar_crew(dados_solicitacao: dict) -> Crew:
    """Cria a crew de agentes para processar um emprestimo."""
    dados_json = json.dumps(dados_solicitacao, ensure_ascii=False)

    analista_credito = Agent(
        role="Analista de Credito Senior",
        goal="Avaliar o risco de credito do cliente de forma precisa e justa",
        backstory="Voce e um analista com 15 anos de experiencia em credito. "
                  "Nunca aprova sem dados concretos. Seu lema: 'numeros nao mentem'.",
        tools=[analisar_credito, calcular_parcelas],
        verbose=True
    )

    oficial_compliance = Agent(
        role="Oficial de Compliance e LGPD",
        goal="Garantir que toda operacao esteja em conformidade com leis e regulacoes",
        backstory="Voce e responsavel por garantir que nenhuma operacao viole a LGPD "
                  "ou regulacoes do Banco Central. Tolerancia zero para irregularidades.",
        tools=[verificar_compliance_lgpd],
        verbose=True
    )

    gerente_parecer = Agent(
        role="Gerente de Pareceres",
        goal="Consolidar todas as analises em um parecer final claro e objetivo",
        backstory="Voce sintetiza informacoes de multiplos analistas em um parecer "
                  "que tanto o cliente quanto o regulador podem entender.",
        verbose=True
    )

    tarefa_credito = Task(
        description=f"Analise o credito do cliente com estes dados: {dados_json}. "
                    "Use a ferramenta analisar_credito e calcular_parcelas.",
        expected_output="Analise de risco com nivel, limite sugerido e calculo de parcelas",
        agent=analista_credito
    )

    tarefa_compliance = Task(
        description=f"Verifique compliance e LGPD para: {dados_json}. "
                    "Use a ferramenta verificar_compliance_lgpd.",
        expected_output="Relatorio de compliance com status e problemas encontrados",
        agent=oficial_compliance
    )

    tarefa_parecer = Task(
        description="Com base nas analises de credito e compliance anteriores, "
                    "gere um parecer final com recomendacao APROVAR ou REJEITAR. "
                    "Inclua: resumo do cliente, risco, compliance, valor e parcelas.",
        expected_output="Parecer formal com recomendacao final e justificativa",
        agent=gerente_parecer
    )

    return Crew(
        agents=[analista_credito, oficial_compliance, gerente_parecer],
        tasks=[tarefa_credito, tarefa_compliance, tarefa_parecer],
        process=Process.sequential,
        verbose=True
    )

# ========================================
# API FastAPI
# ========================================

app = FastAPI(
    title="Sistema de Emprestimos Multi-Agente",
    description="Processamento de emprestimos com CrewAI + FastAPI",
    version="1.0.0"
)

@app.post("/emprestimos/")
async def criar_solicitacao(input_data: SolicitacaoInput, background_tasks: BackgroundTasks):
    """Recebe uma solicitacao de emprestimo e processa em background."""
    solicitacao = Solicitacao(dados=input_data.model_dump())
    SOLICITACOES[solicitacao.id] = solicitacao

    logger.info("solicitacao_recebida", id=solicitacao.id, cpf=input_data.cpf[:4] + "***")
    solicitacao.audit_trail.append({"evento": "recebido", "timestamp": datetime.now().isoformat()})

    background_tasks.add_task(processar_solicitacao, solicitacao.id)

    return {"id": solicitacao.id, "status": "recebido", "mensagem": "Processamento iniciado"}

async def processar_solicitacao(solicitacao_id: str):
    """Processa a solicitacao usando a crew de agentes."""
    sol = SOLICITACOES[solicitacao_id]
    sol.status = StatusEmprestimo.ANALISANDO
    sol.audit_trail.append({"evento": "analise_iniciada", "timestamp": datetime.now().isoformat()})
    inicio = time.time()

    try:
        logger.info("processamento_iniciado", id=solicitacao_id)
        crew = criar_crew(sol.dados)
        resultado = crew.kickoff()

        sol.resultado = str(resultado)
        sol.status = StatusEmprestimo.APROVADO if "APROVAR" in str(resultado).upper() else StatusEmprestimo.REJEITADO
        sol.audit_trail.append({
            "evento": "analise_concluida",
            "status": sol.status.value,
            "duracao_seg": round(time.time() - inicio, 2),
            "timestamp": datetime.now().isoformat()
        })
        logger.info("processamento_concluido", id=solicitacao_id, status=sol.status.value,
                     duracao=round(time.time() - inicio, 2))

    except Exception as e:
        sol.status = StatusEmprestimo.ERRO
        sol.resultado = f"Erro no processamento: {str(e)}"
        sol.audit_trail.append({"evento": "erro", "detalhe": str(e), "timestamp": datetime.now().isoformat()})
        logger.error("processamento_erro", id=solicitacao_id, erro=str(e))

@app.get("/emprestimos/{solicitacao_id}")
async def consultar_solicitacao(solicitacao_id: str):
    """Consulta o status de uma solicitacao."""
    if solicitacao_id not in SOLICITACOES:
        raise HTTPException(status_code=404, detail="Solicitacao nao encontrada")
    sol = SOLICITACOES[solicitacao_id]
    return {
        "id": sol.id, "status": sol.status.value,
        "resultado": sol.resultado, "audit_trail": sol.audit_trail,
        "criado_em": sol.criado_em
    }

@app.get("/health")
async def health_check():
    return {"status": "healthy", "agentes": 3, "solicitacoes_processadas": len(SOLICITACOES)}

# ========================================
# EXECUCAO
# ========================================

if __name__ == "__main__":
    import uvicorn
    print("=" * 60)
    print("  SISTEMA DE EMPRESTIMOS MULTI-AGENTE v1.0")
    print("  CrewAI + FastAPI + Logging Estruturado")
    print("=" * 60)
    print("\nEndpoints:")
    print("  POST /emprestimos/        - Nova solicitacao")
    print("  GET  /emprestimos/{id}    - Consultar status")
    print("  GET  /health              - Health check")
    print("  GET  /docs                - Swagger UI")
    print("\nExemplo de teste com curl:")
    print("""  curl -X POST http://localhost:8000/emprestimos/ \\
    -H "Content-Type: application/json" \\
    -d '{"nome":"Maria Silva","cpf":"123.456.789-00",
         "renda_mensal":8000,"valor_solicitado":50000,
         "prazo_meses":36,"idade":35,"score_credito":720}'""")
    print("=" * 60)
    uvicorn.run(app, host="0.0.0.0", port=8000)
```

---

## Lab 8B: Mesma Coisa com LangGraph

**Objetivo:** Implementar o mesmo sistema usando LangGraph para
comparar a abordagem de "maquina de estados" com a abordagem de "crew".

### Arquivo: `labs/lab_08b_producao_langgraph.py`

```python
"""
LAB 8B: Sistema de Emprestimos - Producao com LangGraph
========================================================
O mesmo sistema do Lab 8, mas usando LangGraph.
Compare: CrewAI pensa em "equipes". LangGraph pensa em "grafos de estado".

Feynman: "O mesmo fenomeno pode ser descrito de varias formas.
          Nenhuma e mais 'real' que a outra. Cada uma ilumina algo diferente."

Requisitos:
    pip install langgraph langchain-openai fastapi uvicorn pydantic
"""

import json
import uuid
import operator
from datetime import datetime
from typing import TypedDict, Annotated, Literal

from langchain_openai import ChatOpenAI
from langchain_core.messages import HumanMessage, SystemMessage
from langgraph.graph import StateGraph, END

# ========================================
# ESTADO DO GRAFO (explicito!)
# ========================================
# No LangGraph, voce DEFINE o estado. Nada e implicito.
# Isso e a grande diferenca pro CrewAI.

class EstadoEmprestimo(TypedDict):
    solicitacao_id: str
    dados_cliente: dict
    analise_credito: dict
    analise_compliance: dict
    parecer_final: str
    status: str
    audit_trail: Annotated[list, operator.add]  # append automatico

# ========================================
# NOS DO GRAFO (cada no = uma etapa)
# ========================================

llm = ChatOpenAI(model="gpt-4o-mini", temperature=0)

def no_receber(estado: EstadoEmprestimo) -> EstadoEmprestimo:
    """No inicial: recebe e valida a solicitacao."""
    dados = estado["dados_cliente"]
    return {
        "status": "analisando",
        "audit_trail": [{"evento": "recebido", "ts": datetime.now().isoformat()}]
    }

def no_credito(estado: EstadoEmprestimo) -> EstadoEmprestimo:
    """No de analise de credito."""
    dados = estado["dados_cliente"]
    score = dados.get("score_credito", 0)
    renda = dados.get("renda_mensal", 0)
    dividas = dados.get("dividas_atuais", 0)
    comprometimento = dividas / renda if renda > 0 else 1.0

    if score >= 700 and comprometimento < 0.3:
        risco = "BAIXO"
    elif score >= 600 and comprometimento < 0.5:
        risco = "MEDIO"
    else:
        risco = "ALTO"

    analise = {
        "score": score,
        "comprometimento": round(comprometimento, 2),
        "risco": risco,
        "limite_sugerido": renda * 10 if risco == "BAIXO" else renda * 5 if risco == "MEDIO" else 0
    }
    return {
        "analise_credito": analise,
        "audit_trail": [{"evento": "credito_analisado", "risco": risco, "ts": datetime.now().isoformat()}]
    }

def no_compliance(estado: EstadoEmprestimo) -> EstadoEmprestimo:
    """No de verificacao de compliance."""
    dados = estado["dados_cliente"]
    problemas = []
    if dados.get("idade", 0) < 18:
        problemas.append("Menor de idade")
    if not dados.get("cpf"):
        problemas.append("CPF ausente")
    if dados.get("valor_solicitado", 0) > 1_000_000:
        problemas.append("Valor requer comite especial")

    analise = {"compliance_ok": len(problemas) == 0, "problemas": problemas}
    return {
        "analise_compliance": analise,
        "audit_trail": [{"evento": "compliance_verificado", "ok": analise["compliance_ok"],
                         "ts": datetime.now().isoformat()}]
    }

def no_decisao(estado: EstadoEmprestimo) -> Literal["no_aprovar", "no_rejeitar"]:
    """No condicional: decide se aprova ou rejeita."""
    credito = estado.get("analise_credito", {})
    compliance = estado.get("analise_compliance", {})

    if not compliance.get("compliance_ok", False):
        return "no_rejeitar"
    if credito.get("risco") == "ALTO":
        return "no_rejeitar"
    return "no_aprovar"

def no_aprovar(estado: EstadoEmprestimo) -> EstadoEmprestimo:
    """No de aprovacao: gera parecer positivo."""
    dados = estado["dados_cliente"]
    credito = estado["analise_credito"]
    parecer = (
        f"PARECER: APROVADO\n"
        f"Cliente: {dados.get('nome')}\n"
        f"Risco: {credito.get('risco')}\n"
        f"Limite sugerido: R${credito.get('limite_sugerido', 0):,.2f}\n"
        f"Data: {datetime.now().strftime('%d/%m/%Y %H:%M')}"
    )
    return {
        "parecer_final": parecer,
        "status": "aprovado",
        "audit_trail": [{"evento": "aprovado", "ts": datetime.now().isoformat()}]
    }

def no_rejeitar(estado: EstadoEmprestimo) -> EstadoEmprestimo:
    """No de rejeicao: gera parecer negativo."""
    dados = estado["dados_cliente"]
    credito = estado.get("analise_credito", {})
    compliance = estado.get("analise_compliance", {})
    motivos = compliance.get("problemas", [])
    if credito.get("risco") == "ALTO":
        motivos.append(f"Risco de credito ALTO (score: {credito.get('score')})")

    parecer = (
        f"PARECER: REJEITADO\n"
        f"Cliente: {dados.get('nome')}\n"
        f"Motivos: {'; '.join(motivos)}\n"
        f"Data: {datetime.now().strftime('%d/%m/%Y %H:%M')}"
    )
    return {
        "parecer_final": parecer,
        "status": "rejeitado",
        "audit_trail": [{"evento": "rejeitado", "motivos": motivos, "ts": datetime.now().isoformat()}]
    }

# ========================================
# CONSTRUCAO DO GRAFO
# ========================================

def criar_grafo():
    """Monta o grafo de processamento de emprestimos."""
    builder = StateGraph(EstadoEmprestimo)

    # Adicionar nos
    builder.add_node("no_receber", no_receber)
    builder.add_node("no_credito", no_credito)
    builder.add_node("no_compliance", no_compliance)
    builder.add_node("no_aprovar", no_aprovar)
    builder.add_node("no_rejeitar", no_rejeitar)

    # Definir fluxo
    builder.set_entry_point("no_receber")
    builder.add_edge("no_receber", "no_credito")
    builder.add_edge("no_credito", "no_compliance")
    builder.add_conditional_edges("no_compliance", no_decisao)
    builder.add_edge("no_aprovar", END)
    builder.add_edge("no_rejeitar", END)

    return builder.compile()

# ========================================
# EXECUCAO
# ========================================

if __name__ == "__main__":
    grafo = criar_grafo()

    # Caso 1: Cliente bom
    print("=" * 50)
    print("CASO 1: Maria Silva (deve aprovar)")
    print("=" * 50)
    resultado = grafo.invoke({
        "solicitacao_id": str(uuid.uuid4())[:8],
        "dados_cliente": {
            "nome": "Maria Silva", "cpf": "123.456.789-00",
            "renda_mensal": 8000, "valor_solicitado": 50000,
            "prazo_meses": 36, "idade": 35, "score_credito": 720,
            "dividas_atuais": 1500
        },
        "analise_credito": {}, "analise_compliance": {},
        "parecer_final": "", "status": "novo", "audit_trail": []
    })
    print(f"\n{resultado['parecer_final']}")
    print(f"\nAudit Trail: {json.dumps(resultado['audit_trail'], indent=2)}")

    # Caso 2: Cliente com problemas
    print("\n" + "=" * 50)
    print("CASO 2: Joao Santos (deve rejeitar)")
    print("=" * 50)
    resultado = grafo.invoke({
        "solicitacao_id": str(uuid.uuid4())[:8],
        "dados_cliente": {
            "nome": "Joao Santos", "cpf": "987.654.321-00",
            "renda_mensal": 3500, "valor_solicitado": 80000,
            "prazo_meses": 48, "idade": 19, "score_credito": 580,
            "dividas_atuais": 2000
        },
        "analise_credito": {}, "analise_compliance": {},
        "parecer_final": "", "status": "novo", "audit_trail": []
    })
    print(f"\n{resultado['parecer_final']}")
    print(f"\nAudit Trail: {json.dumps(resultado['audit_trail'], indent=2)}")

    # Visualizar o grafo
    print("\n" + "=" * 50)
    print("ESTRUTURA DO GRAFO:")
    print("=" * 50)
    print("""
    [no_receber]
         |
         v
    [no_credito]
         |
         v
    [no_compliance]
         |
    (decisao)---+
         |      |
         v      v
    [aprovar] [rejeitar]
         |      |
         v      v
        END    END
    """)
```

---

## Lab 8C: Containerizacao com Docker

### Arquivo: `labs/lab_08c_docker/Dockerfile`

```dockerfile
# ================================================
# Dockerfile para Sistema de Emprestimos Multi-Agente
# ================================================
# Feynman: "Nao existe misterio em Docker.
#           E so uma caixa isolada rodando seu programa."

FROM python:3.11-slim

# Metadados
LABEL maintainer="zenkai-lab"
LABEL description="Sistema Multi-Agente de Emprestimos"
LABEL version="1.0.0"

# Nao gerar .pyc e forcar output unbuffered (ver logs em tempo real)
ENV PYTHONDONTWRITEBYTECODE=1
ENV PYTHONUNBUFFERED=1

# Diretorio de trabalho
WORKDIR /app

# Instalar dependencias primeiro (cache do Docker)
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Copiar codigo
COPY . .

# Porta da API
EXPOSE 8000

# Health check nativo do Docker
HEALTHCHECK --interval=30s --timeout=10s --retries=3 \
    CMD python -c "import urllib.request; urllib.request.urlopen('http://localhost:8000/health')" || exit 1

# Rodar com uvicorn (producao: usar gunicorn + uvicorn workers)
CMD ["uvicorn", "lab_08_producao_crewai:app", "--host", "0.0.0.0", "--port", "8000"]
```

### Arquivo: `labs/lab_08c_docker/docker-compose.yml`

```yaml
# ================================================
# Docker Compose - Sistema Multi-Agente Completo
# ================================================
# Sobe o sistema inteiro com um comando:
#   docker-compose up --build
#
# Feynman: "A beleza de um sistema e quando cada parte
#           faz uma coisa simples, mas juntas fazem algo complexo."

version: '3.8'

services:
  # ---- API Principal (Multi-Agente) ----
  api:
    build: .
    ports:
      - "8000:8000"
    environment:
      - OPENAI_API_KEY=${OPENAI_API_KEY}
      - LOG_LEVEL=INFO
      - ENV=production
    env_file:
      - .env
    volumes:
      - logs:/app/logs
    restart: unless-stopped
    depends_on:
      redis:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "python", "-c",
             "import urllib.request; urllib.request.urlopen('http://localhost:8000/health')"]
      interval: 30s
      timeout: 10s
      retries: 3

  # ---- Redis (cache e filas) ----
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 5s
      retries: 5

  # ---- Prometheus (metricas) ----
  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9090:9090"
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
    restart: unless-stopped

  # ---- Grafana (dashboards) ----
  grafana:
    image: grafana/grafana:latest
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin
    depends_on:
      - prometheus
    restart: unless-stopped

volumes:
  logs:
  redis_data:
```

**Para rodar:**
```bash
# 1. Criar arquivo .env
echo "OPENAI_API_KEY=sua-chave-aqui" > .env

# 2. Subir tudo
docker-compose up --build

# 3. Testar
curl -X POST http://localhost:8000/emprestimos/ \
  -H "Content-Type: application/json" \
  -d '{"nome":"Maria","cpf":"123.456.789-00","renda_mensal":8000,
       "valor_solicitado":50000,"prazo_meses":36,"idade":35,
       "score_credito":720}'

# 4. Ver metricas: http://localhost:9090
# 5. Ver dashboards: http://localhost:3000
```

---

## Desafio Final: A Orquestra Completa

> **Este e o projeto final do curso inteiro.** Voce vai construir um sistema
> que usa TUDO que aprendeu em todas as 8 fases. Nao existe resposta certa --
> existe a SUA implementacao.

### Arquivo: `exercicios/desafio_final_orquestra.py`

```python
"""
DESAFIO FINAL: A Orquestra Completa
=====================================
Construa um sistema multi-agente completo que integra TUDO:

    Fase 0: Agente basico                 -> Fundacao
    Fase 1: Escolha inteligente de LLM    -> Router de modelos
    Fase 2: Anatomia completa             -> Tools e memoria
    Fase 3: Multi-agente                  -> Coordenacao
    Fase 4: Compliance                    -> LGPD e auditoria
    Fase 5: Resiliencia                   -> Fault tolerance
    Fase 6: Human-in-the-loop             -> Aprovacao humana
    Fase 7: Auto-melhoria                 -> Feedback loop
    Fase 8: Producao                      -> API + Docker

ARQUITETURA DO SISTEMA:

    +----------------------------------------------------------+
    |                    API GATEWAY (FastAPI)                   |
    |              Rate Limiting + Auth (JWT)                    |
    +-----+---------------------------+------------------------+
          |                           |
          v                           v
    +------------+            +--------------+
    | Router de  |            | Health/      |
    | Modelos    |            | Metrics      |
    | (Fase 1)   |            | Endpoint     |
    +-----+------+            +--------------+
          |
          v
    +----------------------------------------------------------+
    |               ORQUESTRADOR (Fase 3)                       |
    |         Decide quais agentes ativar                       |
    +---+----------+----------+----------+----------+----------+
        |          |          |          |          |
        v          v          v          v          v
    +--------+ +--------+ +--------+ +--------+ +--------+
    | Agente | | Agente | | Agente | | Agente | | Agente |
    |Credito | |Complia.| | Risco  | |Parecer | |Fraude  |
    |(Fase 2)| |(Fase 4)| |(Fase 2)| |(Fase 2)| |(Fase 2)|
    +---+----+ +---+----+ +---+----+ +---+----+ +---+----+
        |          |          |          |          |
        v          v          v          v          v
    +----------------------------------------------------------+
    |          CIRCUIT BREAKER + RETRY (Fase 5)                 |
    +----------------------------------------------------------+
        |          |          |          |          |
        v          v          v          v          v
    +----------------------------------------------------------+
    |            HUMAN-IN-THE-LOOP (Fase 6)                     |
    |  Se valor > R$100k OU risco ALTO -> aguardar humano       |
    +----------------------------------------------------------+
                              |
                              v
    +----------------------------------------------------------+
    |            FEEDBACK LOOP (Fase 7)                         |
    |  Resultado -> Avaliacao -> Ajuste de prompts/thresholds   |
    +----------------------------------------------------------+
                              |
                              v
    +----------------------------------------------------------+
    |            AUDIT TRAIL + COMPLIANCE LOG (Fase 4)          |
    +----------------------------------------------------------+

INSTRUCOES:
===========
1. Implemente cada bloco da arquitetura acima
2. Use CrewAI OU LangGraph (sua escolha)
3. Cada agente deve ter pelo menos 1 tool
4. O circuit breaker deve funcionar (simule falhas!)
5. O human-in-the-loop deve pausar para valores altos
6. O feedback loop deve registrar e usar avaliacoes
7. A API deve ter pelo menos 3 endpoints
8. O audit trail deve registrar TUDO

CRITERIOS DE AVALIACAO:
=======================
[ ] Sistema roda com docker-compose up            (10 pontos)
[ ] Processar 3 solicitacoes diferentes            (10 pontos)
[ ] Multi-agente funcionando                       (15 pontos)
[ ] Compliance pre/post check                      (10 pontos)
[ ] Circuit breaker ativando em falha simulada     (15 pontos)
[ ] Human-in-the-loop para valores altos           (10 pontos)
[ ] Feedback registrado e consultavel              (10 pontos)
[ ] Logs estruturados (JSON)                       (10 pontos)
[ ] Audit trail completo por solicitacao           (10 pontos)
                                            TOTAL: 100 pontos

DICA FEYNMAN: "Nao tente fazer tudo de uma vez.
Comece com o orquestrador + 2 agentes.
Depois adicione compliance. Depois resiliencia.
Uma camada de cada vez, como pintar uma parede."
"""

import json
import uuid
import time
import logging
from datetime import datetime
from typing import Optional
from dataclasses import dataclass, field

# ========================================
# TODO 1: MODELOS DE DADOS
# ========================================
# Defina os modelos para Solicitacao, Resultado, AuditEntry, Feedback

@dataclass
class AuditEntry:
    timestamp: str
    evento: str
    agente: str
    detalhes: dict

@dataclass
class Solicitacao:
    id: str = field(default_factory=lambda: str(uuid.uuid4())[:8])
    # TODO: complete com os campos necessarios
    pass

# ========================================
# TODO 2: CIRCUIT BREAKER (Fase 5)
# ========================================
# Implemente um circuit breaker que:
# - Conta falhas consecutivas
# - Abre o circuito apos 3 falhas
# - Tenta reconectar apos 30 segundos

class CircuitBreaker:
    def __init__(self, nome: str, max_falhas: int = 3, timeout_seg: int = 30):
        self.nome = nome
        self.max_falhas = max_falhas
        self.timeout_seg = timeout_seg
        # TODO: implemente
        pass

    def executar(self, funcao, *args, **kwargs):
        # TODO: implemente a logica open/closed/half-open
        pass

# ========================================
# TODO 3: AGENTES (Fase 2 + 3)
# ========================================
# Crie pelo menos 3 agentes com tools

# Agente de Credito
# TODO: implemente

# Agente de Compliance
# TODO: implemente

# Agente de Risco / Fraude
# TODO: implemente

# ========================================
# TODO 4: ORQUESTRADOR (Fase 3)
# ========================================
# Coordena os agentes, decide a ordem, coleta resultados

class Orquestrador:
    def processar(self, solicitacao: Solicitacao) -> dict:
        # TODO: implemente o fluxo completo
        # 1. Compliance pre-check
        # 2. Analise de credito (com circuit breaker)
        # 3. Analise de risco (com circuit breaker)
        # 4. Se valor > 100k: human-in-the-loop
        # 5. Gerar parecer
        # 6. Compliance post-check
        # 7. Registrar no audit trail
        pass

# ========================================
# TODO 5: HUMAN-IN-THE-LOOP (Fase 6)
# ========================================
# Implemente um mecanismo que pausa o processamento
# e aguarda aprovacao humana

class HumanApproval:
    pendentes: dict = {}

    def solicitar_aprovacao(self, solicitacao_id: str, motivo: str) -> str:
        # TODO: implemente
        # Retorna um token que o humano usa para aprovar/rejeitar
        pass

    def aprovar(self, token: str) -> bool:
        # TODO: implemente
        pass

    def rejeitar(self, token: str, motivo: str) -> bool:
        # TODO: implemente
        pass

# ========================================
# TODO 6: FEEDBACK LOOP (Fase 7)
# ========================================
# Registra avaliacoes e usa para melhorar

class FeedbackLoop:
    historico: list = []

    def registrar(self, solicitacao_id: str, avaliacao: int, comentario: str):
        # TODO: implemente
        pass

    def obter_metricas(self) -> dict:
        # TODO: retorne media de avaliacao, total de feedbacks, etc.
        pass

# ========================================
# TODO 7: API FastAPI (Fase 8)
# ========================================
# Crie os endpoints:
# POST /solicitacoes/           -> nova solicitacao
# GET  /solicitacoes/{id}       -> consultar status
# POST /aprovacao/{token}       -> humano aprova/rejeita
# POST /feedback/{id}           -> registrar feedback
# GET  /metricas                -> dashboard de metricas
# GET  /health                  -> health check

# from fastapi import FastAPI
# app = FastAPI(title="Orquestra Completa - Desafio Final")
# TODO: implemente os endpoints

# ========================================
# TODO 8: DOCKER (Fase 8)
# ========================================
# Crie um Dockerfile e docker-compose.yml
# que suba o sistema completo

# ========================================
# MAIN - Para testar localmente
# ========================================

if __name__ == "__main__":
    print("=" * 60)
    print("  DESAFIO FINAL: A ORQUESTRA COMPLETA")
    print("  Implemente os TODOs acima e rode:")
    print("    python desafio_final_orquestra.py")
    print("=" * 60)
    print()
    print("  Dica: comece pelo Orquestrador + 2 agentes.")
    print("  Depois adicione uma camada de cada vez.")
    print()
    print("  Boa sorte! Voce ja tem todas as ferramentas.")
    print("=" * 60)
```

---

## System-Level Patterns: Seguranca e Descoberta

Alem da infraestrutura basica, sistemas enterprise exigem **patterns de seguranca**
e **descoberta de servicos** que nao existem em prototipos.

### Security Patterns para Agentes

```
AMEACA                          PATTERN DE DEFESA               IMPLEMENTACAO
-------                         ----------------                -------------
Prompt Injection                Input Sanitization              Filtro de padroes maliciosos
                                                                ANTES do input chegar ao LLM

Output Leaking                  Output Filtering                Verificar se a resposta contem
(dados sensiveis no output)                                     PII, credentials, dados internos

Agent Impersonation             Agent Authentication            Cada agente tem identidade
(agente falso no sistema)                                       verificavel (token/cert)

Privilege Escalation            Sandboxing + Least Privilege    Cada agente so acessa as tools
(agente acessa o que nao deve)                                  e dados que PRECISA

Data Exfiltration               Data Classification +           Dados sensitiveis marcados,
(dados saem do perimetro)       Egress Filtering                output filtrado

Denial of Service               Rate Limiting + Circuit         Limitar requests por agente,
(sobrecarregar o sistema)       Breaker (ja vimos na Fase 5)    timeout por operacao
```

### Agent Discovery Registry

Em producao com muitos agentes, voce precisa de um **catalogo central**
para que agentes se encontrem dinamicamente.

```
+------------------------------------------+
|          AGENT REGISTRY                   |
+------------------------------------------+
| ID       | Skills       | Status   | SLA |
|----------|-------------|----------|------|
| credit-1 | [credito,PF]| healthy  | 2s  |
| credit-2 | [credito,PJ]| healthy  | 3s  |
| compl-1  | [compliance]| degraded | 5s  |
| docs-1   | [docs,ocr]  | healthy  | 4s  |
| docs-2   | [docs,ocr]  | offline  | -   |
+------------------------------------------+

COMO FUNCIONA:
  1. Agentes se REGISTRAM ao iniciar (heartbeat periodico)
  2. Orchestrador CONSULTA o registry para encontrar agentes
  3. Se agente fica offline, registry marca como indisponivel
  4. Contract-Net usa o registry para broadcast de tarefas
```

### Event-Driven Reactivity

Em vez de processar apenas requests, agentes podem **reagir a eventos**:

```
EVENTO                          AGENTE REAGE COM
------                          ----------------
Novo documento uploaded         -> Agente de OCR processa automaticamente
Score de credito mudou          -> Agente reavalia emprestimos pendentes
Alerta de fraude detectado      -> Agente de compliance bloqueia operacao
SLA de agente ultrapassado      -> Watchdog escala para agente backup
Novo regulamento publicado      -> Agente de compliance atualiza regras
```

```python
# Exemplo simplificado de Event-Driven Agent
class EventDrivenAgent:
    def __init__(self):
        self.handlers = {}

    def on(self, event_type: str, handler):
        """Registra handler para um tipo de evento."""
        self.handlers[event_type] = handler

    def emit(self, event_type: str, data: dict):
        """Dispara um evento para processamento."""
        if event_type in self.handlers:
            return self.handlers[event_type](data)

# Uso:
agent = EventDrivenAgent()
agent.on("novo_documento", lambda d: processar_ocr(d))
agent.on("alerta_fraude", lambda d: bloquear_operacao(d))
agent.on("score_mudou", lambda d: reavaliar_emprestimo(d))
```

---

## Roadmap de Maturidade Enterprise

O livro propoe um roteiro progressivo para adocao de agentes na empresa.
Nao tente pular etapas -- cada nivel constroi sobre o anterior.

```
NIVEL DE MATURIDADE AGENTICA (adaptado do Cap. 12)
===================================================

NIVEL 1: FUNDACAO (Meses 1-3)
  [x] Um agente single-purpose em producao
  [x] Observabilidade basica (logs + metricas)
  [x] Rate limiting e retry simples
  [x] Human-in-the-loop para decisoes criticas
  RESULTADO: Prova de valor, metricas iniciais

NIVEL 2: COORDENACAO (Meses 3-6)
  [x] 2-3 agentes coordenados (Supervisor pattern)
  [x] Agent Registry basico
  [x] Compliance e audit trail (FCoT)
  [x] Fallback models configurados
  [x] CI/CD para agentes
  RESULTADO: Primeiro sistema multi-agente em producao

NIVEL 3: RESILIENCIA (Meses 6-12)
  [x] Circuit breakers e checkpointing
  [x] Voting/consensus para decisoes criticas
  [x] Security patterns (input sanitization, output filtering)
  [x] Event-driven reactivity
  [x] Cost management e budgets por agente
  RESULTADO: Sistema resiliente que sobrevive a falhas

NIVEL 4: AUTONOMIA (Meses 12-18)
  [x] Self-improvement flywheel ativo
  [x] Adversarial testing continuo (red team automatizado)
  [x] Dynamic scaling de agentes
  [x] A2A cross-enterprise integrations
  [x] Dashboard executivo com ROI comprovado
  RESULTADO: Sistema que melhora sozinho e paga por si

NIVEL 5: EXCELENCIA (18+ meses)
  [x] Coevolved training entre agentes
  [x] Multi-modal perception (docs, imagens, audio)
  [x] Agentes que criam novos agentes
  [x] Governance framework maduro
  [x] Knowledge base organizacional alimentada por agentes
  RESULTADO: Plataforma agentica enterprise-grade
```

### Checklist de Production Readiness

Antes de lancar qualquer agente em producao, valide:

```
SEGURANCA:
  [ ] Input sanitization ativo (prompt injection protection)
  [ ] Output filtering ativo (PII, dados sensiveis)
  [ ] Cada agente tem identidade e permissoes minimas
  [ ] Secrets em vault (nao em codigo)
  [ ] Audit trail de TODAS as acoes

RESILIENCIA:
  [ ] Retry com exponential backoff
  [ ] Fallback model configurado
  [ ] Circuit breaker com threshold definido
  [ ] Timeout por operacao
  [ ] Dead letter queue para falhas

OBSERVABILIDADE:
  [ ] Metricas: latencia, tokens, custo, taxa de erro
  [ ] Logs estruturados com correlation ID
  [ ] Traces distribuidos (se multi-agente)
  [ ] Alertas configurados (custo > budget, error rate > 5%)
  [ ] Dashboard operacional

CUSTO:
  [ ] Budget definido por agente/mes
  [ ] Alerta quando custo > 80% do budget
  [ ] Model routing otimizado (barato para simples, caro para complexo)
  [ ] Cache de respostas frequentes
  [ ] Metricas de ROI (tempo humano salvo vs. custo API)
```

---

## LangGraph: Framework Alternativo

Ao longo do curso usamos CrewAI como framework principal. Mas em producao,
voce deve conhecer as alternativas. **LangGraph** e particularmente forte
para fluxos complexos por usar a metafora de **grafo**.

### CrewAI vs LangGraph vs Google ADK

```
CRITERIO          CREWAI             LANGGRAPH           GOOGLE ADK
--------          ------             ---------           ----------
Metafora          Equipe + roles     Grafo + nodes       Agente + tools
Curva             Baixa              Media               Media
Flexibilidade     Media              Alta                Media
State Mgmt        Implicito          Explicito (state)   Implicito
Debugging         Bom (verbose)      Excelente (visual)  Bom
Streaming         Limitado           Nativo              Nativo
Checkpointing     Manual             Nativo              Manual
Melhor para       Prototipos rapidos Fluxos complexos    Ecossistema Google

REGRA PRATICA:
  - Prototipo rapido / POC -> CrewAI
  - Fluxo complexo com condicoes -> LangGraph
  - Ecossistema Google (Gemini) -> ADK
  - Producao enterprise -> Avalie os 3 para seu caso
```

### LangGraph em 30 Segundos

```python
# Exemplo conceitual de LangGraph (fluxo de emprestimo)
from langgraph.graph import StateGraph

# 1. Definir o estado compartilhado
class LoanState(TypedDict):
    cpf: str
    credit_result: dict
    compliance_result: dict
    decision: str

# 2. Definir nodes (cada node = 1 agente ou funcao)
def analyze_credit(state): ...
def check_compliance(state): ...
def make_decision(state): ...

# 3. Definir o grafo
graph = StateGraph(LoanState)
graph.add_node("credit", analyze_credit)
graph.add_node("compliance", check_compliance)
graph.add_node("decision", make_decision)

# 4. Definir edges (fluxo)
graph.add_edge("credit", "compliance")     # Credito -> Compliance
graph.add_edge("compliance", "decision")    # Compliance -> Decisao

# 5. Condicional: se risco alto, vai para humano
graph.add_conditional_edges("decision", route_by_risk, {
    "low": END,
    "high": "human_review"
})
```

A vantagem: o **grafo e visual e debugavel**. Voce VE o fluxo, VE onde cada
agente esta, e VE o state em cada ponto. Em producao, isso e ouro.

---

## Reflexao Final

> Voce comecou com 25 linhas de Python e um agente que mal sabia somar.

Olha onde voce esta agora:

```
FASE 0: "O que e um agente?"
  -> 25 linhas, um loop, uma pergunta

FASE 1: "Qual cerebro usar?"
  -> Aprendi a escolher o LLM certo para cada tarefa

FASE 2: "Como dar um corpo ao agente?"
  -> Tools, memoria, contexto, protocolos

FASE 3: "E se um agente nao for suficiente?"
  -> Multi-agente, coordenacao, delegacao

FASE 4: "Quem vigia os agentes?"
  -> Compliance, LGPD, explicabilidade, auditoria

FASE 5: "E quando tudo da errado?"
  -> Circuit breaker, retry, fallback, chaos engineering

FASE 6: "Onde entra o humano?"
  -> Human-in-the-loop, confianca calibrada, escalacao

FASE 7: "Agentes podem melhorar sozinhos?"
  -> Feedback loops, meta-learning, auto-avaliacao

FASE 8: "Como colocar isso no mundo real?"
  -> Frameworks, Docker, API, observabilidade, producao
```

**Voce nao aprendeu a usar uma ferramenta. Voce aprendeu a PENSAR
em sistemas autonomos.** As ferramentas mudam todo ano. O pensamento fica.

Feynman dizia: *"Eu prefiro perguntas que nao podem ser respondidas
a respostas que nao podem ser questionadas."*

Agora voce tem as perguntas certas. E isso vale mais do que qualquer
framework.

---

## Conexao com o Livro

| Topico desta fase | Capitulo do livro |
|---|---|
| Tool & Agent Registry | Cap. 10 - Tool and Agent Registries |
| Compliance em producao | Cap. 12 - Real-Time Compliance Monitoring |
| Autenticacao de agentes | Cap. 13 - Agent Authentication and Authorization |
| Event-driven reactivity | Cap. 14 - Event-Driven Reactivity Patterns |
| Frameworks (CrewAI, LangGraph, ADK) | Cap. 15 - Production Frameworks |
| Observabilidade | Cap. 12 - Observability for Multi-Agent Systems |
| IA Responsavel | Cap. 13 - Responsible AI in Production |
| Roadmap de maturidade | Cap. 15 - Maturity Model for Agent Systems |
| Case study completo | Cap. 10, 15 - Loan Processing End-to-End |

---

## Certificado de Conclusao

```
+====================================================================+
|                                                                      |
|    ╔═══════════════════════════════════════════════════════════╗     |
|    ║                                                           ║     |
|    ║              CERTIFICADO DE CONCLUSAO                     ║     |
|    ║                                                           ║     |
|    ║    +-------------------------------------------------+    ║     |
|    ║    |                                                 |    ║     |
|    ║    |     MULTI-AGENT SYSTEMS:                        |    ║     |
|    ║    |     De Zero a Arquiteto de Sistemas Autonomos   |    ║     |
|    ║    |                                                 |    ║     |
|    ║    +-------------------------------------------------+    ║     |
|    ║                                                           ║     |
|    ║    Este certificado atesta que                            ║     |
|    ║                                                           ║     |
|    ║              ________________________                     ║     |
|    ║              (escreva seu nome aqui)                       ║     |
|    ║                                                           ║     |
|    ║    completou todas as 9 fases do curso, incluindo:        ║     |
|    ║                                                           ║     |
|    ║    [x] Construiu um agente do zero                        ║     |
|    ║    [x] Dominou a anatomia completa de agentes             ║     |
|    ║    [x] Coordenou multiplos agentes                        ║     |
|    ║    [x] Implementou compliance e auditoria                 ║     |
|    ║    [x] Construiu sistemas resilientes                     ║     |
|    ║    [x] Integrou humanos no loop                           ║     |
|    ║    [x] Criou agentes que aprendem                         ║     |
|    ║    [x] Deployou em producao com frameworks                ║     |
|    ║                                                           ║     |
|    ║    "O que eu nao consigo criar,                           ║     |
|    ║     eu nao entendo." - Feynman                            ║     |
|    ║                                                           ║     |
|    ║    Voce nao so entendeu.                                  ║     |
|    ║    Voce CRIOU.                                            ║     |
|    ║                                                           ║     |
|    ║    _______________    _______________                      ║     |
|    ║    Richard Feynman    Seu Orquestrador                    ║     |
|    ║    (em espirito)      (Agent v1.0)                        ║     |
|    ║                                                           ║     |
|    ╚═══════════════════════════════════════════════════════════╝     |
|                                                                      |
+====================================================================+


          *         *         *         *         *
     *         *         *         *         *
          *    PARABENS!     *         *
     *         *    Agora va construir algo       *
          *         *    que mude o mundo.   *
     *         *         *         *         *
          *         *         *         *         *
```

---

**Obrigado por ter chegado ate aqui.**

> *"A imaginacao da natureza e muito maior que a imaginacao do homem."*
> *- Richard Feynman*

Mas com agentes autonomos... estamos chegando perto.

---

**Inicio:** [Fase 0 - O Despertar](../fase-00-o-despertar/README.md) | **Anterior:** [Fase 7 - A Evolucao](../fase-07-a-evolucao/README.md)
