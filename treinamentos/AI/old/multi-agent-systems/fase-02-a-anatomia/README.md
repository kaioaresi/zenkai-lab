# Fase 2: A Anatomia

> **Pergunta Gatilho:** Se um agente e como um corpo humano, o LLM e o cerebro.
> Mas... de que adianta um cerebro sem olhos, maos, e memoria? Como voce daria
> "sentidos" e "membros" a uma inteligencia artificial?

---

## A Analogia Feynman: O Agente e um Cirurgiao

Pense num cirurgiao em uma sala de operacao:

```
CIRURGIAO                           AGENTE
---------                           ------
Olhos (ve o paciente)         ->    Sensores (recebe dados, documentos, APIs)
Cerebro (decide o que fazer)  ->    LLM (raciocina sobre o problema)
Maos (opera)                  ->    Tools (executa acoes)
Memoria (experiencia)         ->    Context/Memory (historico, RAG)
Prontuario (registro)         ->    Logs (observabilidade)
Enfermeira (ajuda)            ->    Outros agentes (delegacao)
Protocolo (regras)            ->    System Prompt (instrucoes)
```

Um cirurgiao sem instrumentos e so um cara com conhecimento.
Um LLM sem tools e so um modelo que gera texto. **A magia esta na combinacao.**

---

## Conceito Core: Anatomia Completa de um Agente

### O Ciclo Perceber-Raciocinar-Agir (Detalhado)

```
                    +---------------------------+
                    |     ENVIRONMENT CONTEXT    |
                    |  (dados, APIs, documentos) |
                    +-------------+-------------+
                                  |
                         1. PERCEPCAO
                    +-------------v-------------+
                    |    INPUT PROCESSING        |
                    |  - Parse user request      |
                    |  - Retrieve context (RAG)  |
                    |  - Check memory            |
                    +-------------+-------------+
                                  |
                         2. RACIOCINIO
                    +-------------v-------------+
                    |    LLM + SYSTEM PROMPT     |
                    |  - Analyze situation       |
                    |  - Plan actions            |
                    |  - Select tools            |
                    +-------------+-------------+
                                  |
                         3. ACAO
                    +-------------v-------------+
                    |    TOOL EXECUTION          |
                    |  - Call APIs               |
                    |  - Query databases         |
                    |  - Generate outputs        |
                    +-------------+-------------+
                                  |
                         4. OBSERVACAO
                    +-------------v-------------+
                    |    RESULT PROCESSING       |
                    |  - Evaluate outcome        |
                    |  - Update memory           |
                    |  - Decide: done or retry?  |
                    +------|----------|---------+
                           |          |
                     DONE: respond   NOT DONE: loop back to step 2
```

### Case Study do Livro: Travel Planning Agent

O livro usa um exemplo brilhante - um agente de planejamento de viagem:

```
Usuario: "Quero viajar para Tokyo em marco, orcamento de $3000"

Agente Orquestrador:
  |
  |-- [Tool: buscar_voos] -> "Voo SP-Tokyo: $1200 em marco"
  |-- [Tool: buscar_hotel] -> "Hotel 3 estrelas: $80/noite x 7 = $560"
  |-- [Tool: buscar_atracoes] -> "Top 10 atracoes, custo medio: $50/dia"
  |-- [Raciocinio] -> "$1200 + $560 + $350 = $2110, sobram $890"
  |-- [Tool: buscar_restaurantes] -> "Orcamento de comida: ~$60/dia = $420"
  |
  v
  "Plano completo: voo+hotel+atracoes+comida = $2530, sobram $470 de reserva"
```

### Protocolos de Comunicacao: MCP e A2A

O livro destaca dois protocolos emergentes:

**MCP (Model Context Protocol):** Como agentes acessam ferramentas
```
Agente -> MCP Server -> Ferramenta (API, DB, etc.)
```
Pense no MCP como um "USB universal" para agentes.

**A2A (Agent-to-Agent):** Como agentes conversam entre si
```
Agente A -> A2A Protocol -> Agente B
```
Pense no A2A como o "email" entre agentes.

---

## Conceito Core: Taxonomia de Memoria para Agentes

A memoria e o que transforma um agente que "responde" em um agente que **aprende e evolui**.
Sem memoria, cada interacao comeca do zero. Com memoria, o agente acumula experiencia.

### Os 5 Tipos de Memoria

```
TIPO                O QUE ARMAZENA              ANALOGIA HUMANA          IMPLEMENTACAO
----                ------------------          ---------------          -------------
Conversational      Contexto da sessao atual    Memoria de curto prazo   Context window do LLM
(Short-term)        "O que falamos agora?"      (RAM)                    Chat history buffer

Semantic            Conhecimento factual         Conhecimento geral       RAG + Vector DB
(Knowledge)         "O que eu sei sobre X?"     (o que voce estudou)     Embeddings + retrieval

Episodic            Experiencias passadas        Memorias pessoais        Log de decisoes
(Experience)        "O que aconteceu quando      (o que voce viveu)       + busca por similaridade
                     fiz X da ultima vez?"

Procedural          Como fazer tarefas           Habilidades motoras      Prompts dinamicos
(Skills)            "Qual o processo para X?"   (andar de bicicleta)     Tool selection history

Working             Notas durante raciocinio     Rascunho mental          Scratchpad / state dict
(Scratchpad)        "Resultados intermediarios"  (papel de rascunho)      durante execucao
```

### Quando Usar Cada Tipo

```
CENARIO                                          TIPO DE MEMORIA
-------                                          ---------------
Agente de chat com contexto na conversa          Conversational
Agente que consulta documentos da empresa        Semantic (RAG)
Agente que lembra decisoes anteriores            Episodic
  "Ja analisei este CPF, resultado foi X"
Agente que melhora sua performance               Procedural
  "Da ultima vez, essa abordagem funcionou"
Agente que faz calculos multi-step               Working
  "Resultado parcial do passo 1 = Y"
```

### Arquitetura de Memoria em Camadas

```
+--------------------------------------------------+
|              AGENTE EM EXECUCAO                    |
|                                                    |
|  +--------------------------------------------+  |
|  |  WORKING MEMORY (Scratchpad)                |  |
|  |  Resultados intermediarios da tarefa atual  |  |
|  +--------------------------------------------+  |
|                      |                             |
|  +--------------------------------------------+  |
|  |  CONVERSATIONAL MEMORY (Short-term)         |  |
|  |  Historico da conversa atual                |  |
|  +--------------------------------------------+  |
|                      |                             |
|  +-----------------+-+--+---------------------+   |
|  | SEMANTIC MEMORY |    | EPISODIC MEMORY     |   |
|  | (RAG / Vector DB)    | (Decisoes passadas) |   |
|  | Conhecimento externo | Experiencias vividas|   |
|  +--------------------+-+---------------------+   |
|                      |                             |
|  +--------------------------------------------+  |
|  |  PROCEDURAL MEMORY                          |  |
|  |  Padroes de sucesso aprendidos             |  |
|  +--------------------------------------------+  |
+--------------------------------------------------+
```

**Regra Pratica:**
- **Fase 2** (agora): Voce implementa Conversational + Working
- **Fase 1** (ja viu): Semantic memory via RAG
- **Desafio 2** (abaixo): Voce implementa Episodic memory
- **Fase 7** (futuro): Procedural memory com self-improvement

**Feynman diria:** *"A diferenca entre um novato e um expert nao e inteligencia -- e memoria.
O expert lembra o que funcionou e o que falhou. Um agente sem memoria e eternamente novato."*

---

## Lab 2: Agente Completo de Processamento de Emprestimos

**Objetivo:** Construir um agente REAL que analisa solicitacoes de emprestimo.
Este e o agente que voce vai evoluir ao longo de todo o curso.

### Arquivo: `labs/lab_02_agente_emprestimo.py`

```python
"""
LAB 2: Agente de Processamento de Emprestimos
==============================================
Este e o agente que vai crescer com voce durante todo o curso.
Hoje ele e simples. Na Fase 8, sera um sistema enterprise-grade.

Feynman: "Comece com o caso mais simples possivel.
          Depois, adicione complexidade uma camada de cada vez."
"""

import json
from datetime import datetime
from dataclasses import dataclass
from typing import Optional

from langchain_openai import ChatOpenAI
from langchain.agents import tool, AgentExecutor, create_react_agent
from langchain.prompts import PromptTemplate

# ========================================
# MODELOS DE DADOS
# ========================================

@dataclass
class SolicitacaoEmprestimo:
    nome: str
    cpf: str
    renda_mensal: float
    valor_solicitado: float
    prazo_meses: int
    idade: int
    score_credito: int
    dividas_atuais: float = 0.0
    emprego_meses: int = 0

# Banco de dados simulado
CLIENTES_DB = {
    "123.456.789-00": SolicitacaoEmprestimo(
        nome="Maria Silva", cpf="123.456.789-00",
        renda_mensal=8000, valor_solicitado=50000,
        prazo_meses=36, idade=35, score_credito=720,
        dividas_atuais=1500, emprego_meses=48
    ),
    "987.654.321-00": SolicitacaoEmprestimo(
        nome="Joao Santos", cpf="987.654.321-00",
        renda_mensal=3500, valor_solicitado=80000,
        prazo_meses=48, idade=19, score_credito=580,
        dividas_atuais=500, emprego_meses=4
    ),
    "456.789.123-00": SolicitacaoEmprestimo(
        nome="Ana Oliveira", cpf="456.789.123-00",
        renda_mensal=15000, valor_solicitado=120000,
        prazo_meses=60, idade=42, score_credito=810,
        dividas_atuais=3000, emprego_meses=120
    ),
}

# ========================================
# FERRAMENTAS DO AGENTE
# ========================================

@tool
def consultar_cliente(cpf: str) -> str:
    """Consulta dados de um cliente pelo CPF. Retorna informacoes cadastrais e financeiras."""
    cliente = CLIENTES_DB.get(cpf)
    if not cliente:
        return f"Cliente com CPF {cpf} nao encontrado no sistema."
    return json.dumps({
        "nome": cliente.nome,
        "cpf": cliente.cpf,
        "renda_mensal": cliente.renda_mensal,
        "valor_solicitado": cliente.valor_solicitado,
        "prazo_meses": cliente.prazo_meses,
        "idade": cliente.idade,
        "score_credito": cliente.score_credito,
        "dividas_atuais": cliente.dividas_atuais,
        "emprego_meses": cliente.emprego_meses
    }, indent=2)

@tool
def verificar_elegibilidade(cpf: str) -> str:
    """Verifica se o cliente atende aos criterios minimos de elegibilidade para emprestimo."""
    cliente = CLIENTES_DB.get(cpf)
    if not cliente:
        return "Cliente nao encontrado"

    problemas = []

    if cliente.idade < 21:
        problemas.append(f"Idade ({cliente.idade}) abaixo do minimo (21 anos)")
    if cliente.renda_mensal < 3000:
        problemas.append(f"Renda (R${cliente.renda_mensal}) abaixo do minimo (R$3.000)")
    if cliente.score_credito < 600:
        problemas.append(f"Score ({cliente.score_credito}) abaixo do minimo (600)")
    if cliente.emprego_meses < 6:
        problemas.append(f"Tempo de emprego ({cliente.emprego_meses} meses) abaixo do minimo (6 meses)")

    if problemas:
        return json.dumps({
            "elegivel": False,
            "problemas": problemas
        }, indent=2, ensure_ascii=False)

    return json.dumps({
        "elegivel": True,
        "problemas": []
    }, indent=2)

@tool
def calcular_emprestimo(parametros: str) -> str:
    """Calcula detalhes do emprestimo: parcela, juros totais, e limite maximo.
    Parametros em formato: renda,valor,prazo,dividas,score"""
    try:
        partes = parametros.split(",")
        renda = float(partes[0])
        valor = float(partes[1])
        prazo = int(partes[2])
        dividas = float(partes[3]) if len(partes) > 3 else 0
        score = int(partes[4]) if len(partes) > 4 else 700

        # Determinar taxa baseada na renda
        if renda <= 5000:
            taxa_mensal = 0.021
            limite_max = 25000
        elif renda <= 10000:
            taxa_mensal = 0.018
            limite_max = 75000
        elif renda <= 20000:
            taxa_mensal = 0.015
            limite_max = 150000
        else:
            taxa_mensal = 0.012
            limite_max = 300000

        # Parcela maxima: 30% da renda liquida
        renda_liquida = renda - dividas
        parcela_maxima = renda_liquida * 0.30

        # Calcular parcela do emprestimo (Price)
        if taxa_mensal > 0:
            parcela = valor * (taxa_mensal * (1 + taxa_mensal)**prazo) / ((1 + taxa_mensal)**prazo - 1)
        else:
            parcela = valor / prazo

        total_pago = parcela * prazo
        juros_totais = total_pago - valor

        aprovado = (
            valor <= limite_max and
            parcela <= parcela_maxima and
            prazo <= 60
        )

        return json.dumps({
            "valor_solicitado": valor,
            "taxa_mensal": f"{taxa_mensal*100:.1f}%",
            "prazo_meses": prazo,
            "parcela_mensal": round(parcela, 2),
            "parcela_maxima_permitida": round(parcela_maxima, 2),
            "total_a_pagar": round(total_pago, 2),
            "juros_totais": round(juros_totais, 2),
            "limite_maximo_faixa": limite_max,
            "dentro_do_limite": valor <= limite_max,
            "parcela_cabe_no_orcamento": parcela <= parcela_maxima,
            "recomendacao": "APROVAR" if aprovado else "REJEITAR"
        }, indent=2, ensure_ascii=False)

    except Exception as e:
        return f"Erro no calculo: {str(e)}. Use o formato: renda,valor,prazo,dividas,score"

@tool
def gerar_parecer(dados_json: str) -> str:
    """Gera um parecer formal sobre a solicitacao de emprestimo baseado nos dados analisados."""
    try:
        dados = json.loads(dados_json)
        parecer = f"""
========================================
  PARECER DE ANALISE DE EMPRESTIMO
  Data: {datetime.now().strftime('%d/%m/%Y %H:%M')}
========================================

Cliente: {dados.get('nome', 'N/A')}
CPF: {dados.get('cpf', 'N/A')}

ANALISE:
- Elegibilidade: {'APROVADO' if dados.get('elegivel', False) else 'REPROVADO'}
- Valor Solicitado: R$ {dados.get('valor_solicitado', 0):,.2f}
- Parcela Mensal: R$ {dados.get('parcela', 0):,.2f}
- Recomendacao: {dados.get('recomendacao', 'PENDENTE')}

OBSERVACOES:
{dados.get('observacoes', 'Nenhuma observacao adicional.')}

========================================
  Documento gerado automaticamente
  por Agente de Analise de Credito v1.0
========================================
"""
        return parecer
    except:
        return "Erro ao gerar parecer. Forneca dados em formato JSON valido."

# ========================================
# CONFIGURACAO DO AGENTE
# ========================================

SYSTEM_PROMPT = """Voce e um Analista de Credito IA experiente e meticuloso.

Seu processo de analise DEVE seguir estas etapas, nesta ordem:

1. CONSULTAR o cliente pelo CPF para obter todos os dados
2. VERIFICAR a elegibilidade do cliente
3. Se elegivel, CALCULAR os detalhes do emprestimo
4. GERAR um parecer formal com sua recomendacao

REGRAS INVIOLAVEIS:
- Nunca aprove um emprestimo sem verificar elegibilidade primeiro
- Nunca invente dados - use APENAS informacoes retornadas pelas ferramentas
- Se o cliente nao for elegivel, explique claramente os motivos
- Seja preciso com numeros - confira os calculos

Voce tem acesso a estas ferramentas:
{tools}

Nomes das ferramentas: {tool_names}

Use este formato:

Thought: [seu raciocinio]
Action: [nome da ferramenta]
Action Input: [input para a ferramenta]
Observation: [resultado da ferramenta]
... (repita quantas vezes necessario)
Thought: Tenho todas as informacoes para dar o parecer final
Final Answer: [parecer completo]

Solicitacao: {input}

{agent_scratchpad}"""

def criar_agente():
    llm = ChatOpenAI(model="gpt-4o-mini", temperature=0)
    tools = [consultar_cliente, verificar_elegibilidade, calcular_emprestimo, gerar_parecer]
    prompt = PromptTemplate.from_template(SYSTEM_PROMPT)
    agent = create_react_agent(llm, tools, prompt)
    executor = AgentExecutor(
        agent=agent,
        tools=tools,
        verbose=True,  # Mostra o raciocinio passo-a-passo
        max_iterations=10,
        handle_parsing_errors=True
    )
    return executor

# ========================================
# EXECUCAO
# ========================================

if __name__ == "__main__":
    agente = criar_agente()

    print("=" * 60)
    print("  AGENTE DE PROCESSAMENTO DE EMPRESTIMOS v1.0")
    print("  Observe o raciocinio passo-a-passo!")
    print("=" * 60)

    # Caso 1: Cliente bom (deve aprovar)
    print("\n" + "=" * 60)
    print("CASO 1: Maria Silva - Boa candidata")
    print("=" * 60)
    resultado = agente.invoke({
        "input": "Analise a solicitacao de emprestimo do CPF 123.456.789-00"
    })
    print(f"\n{resultado['output']}")

    # Caso 2: Cliente com problemas (deve rejeitar)
    print("\n" + "=" * 60)
    print("CASO 2: Joao Santos - Candidato com problemas")
    print("=" * 60)
    resultado = agente.invoke({
        "input": "Analise a solicitacao de emprestimo do CPF 987.654.321-00"
    })
    print(f"\n{resultado['output']}")

    # Caso 3: Cliente premium (deve aprovar)
    print("\n" + "=" * 60)
    print("CASO 3: Ana Oliveira - Candidata premium")
    print("=" * 60)
    resultado = agente.invoke({
        "input": "Analise a solicitacao de emprestimo do CPF 456.789.123-00"
    })
    print(f"\n{resultado['output']}")
```

---

## Desafio 2: Adicione Memoria ao Agente

> "Modifique o agente para que ele se lembre de analises anteriores.
> Se o mesmo CPF for consultado duas vezes, ele deve dizer:
> 'Ja analisei este cliente em [data]. O resultado foi [X].
> Deseja uma reavaliacao?'"

### Arquivo: `exercicios/desafio_02_agente_com_memoria.py`

```python
"""
DESAFIO 2: Agente com Memoria Persistente
==========================================
Adicione um sistema de memoria simples ao agente de emprestimos.

Dica: Use um dicionario como "banco de dados" de decisoes anteriores.
Crie uma nova tool: consultar_historico(cpf) que busca analises passadas.

BONUS AVANCADO: Use um vector store para armazenar e buscar
decisoes similares (nao identicas) - isso e o inicio de "aprendizado".
"""

# TODO: Implemente aqui
# 1. Crie um historico_decisoes = {} para armazenar decisoes
# 2. Crie uma tool consultar_historico que busca no dicionario
# 3. Modifique o system prompt para instruir o agente a checar historico PRIMEIRO
# 4. Crie uma tool registrar_decisao que salva no dicionario
# 5. Teste: analise o mesmo CPF duas vezes e veja se o agente reconhece
```

---

## Reflexao da Fase 2

> "Qual e a parte mais importante da anatomia de um agente:
> o cerebro (LLM), os sentidos (inputs), ou as maos (tools)?"

Resposta Feynman: *"Nenhuma delas sozinha vale alguma coisa.
E a conexao entre elas que cria inteligencia. O cerebro mais
poderoso do mundo e inutil numa jarra."*

---

## Conexao com o Livro

| Topico desta fase | Capitulo do livro |
|---|---|
| Anatomia completa do agente | Cap. 4 - The anatomy of an agent |
| Case study Travel Agent | Cap. 4 - Case study: Travel Planning Agent |
| Case study Loan Processing | Cap. 4 - Case study: Agentic Loan Processing |
| MCP e A2A | Cap. 4 - Multi-agent coordination via A2A |
| Data stores e contexto | Cap. 4 - Data stores and environment context |
| Modelos de interacao | Cap. 4 - Agent interaction models |

---

**Proximo:** [Fase 3 - A Sociedade](../fase-03-a-sociedade/README.md) - O que acontece quando um agente sozinho nao e suficiente?
