# Fase 0: O Despertar

> **Pergunta Gatilho:** Se voce pudesse contratar um estagiario que nunca dorme, nunca reclama,
> e pode ler 10.000 paginas por minuto... mas que as vezes inventa coisas — voce confiaria
> nele para tomar decisoes importantes?

---

## A Analogia Feynman: Do Martelo ao Estagiario

Pense na evolucao das ferramentas:

```
Martelo          Calculadora         Google           ChatGPT          AGENTE
  |                  |                 |                 |                |
  v                  v                 v                 v                v
Faz UMA coisa    Faz contas        Busca info      Conversa com     DECIDE e AGE
quando voce      quando voce       quando voce     voce sobre       SOZINHO com
bate             aperta botao      digita          qualquer coisa   base em objetivos
```

**Um agente de IA e uma entidade que PERCEBE seu ambiente, RACIOCINA sobre o que fazer,
e AGE para atingir um objetivo.** Nao e um chatbot. Nao e um script. E algo no meio do
caminho entre um programa e um funcionario.

A diferenca crucial: **um chatbot responde. Um agente DECIDE.**

---

## Conceito Core: O Modelo de Maturidade GenAI

O livro apresenta um modelo de maturidade que e brilhante na sua simplicidade:

```
Level 1: Chatbot            "Me faz um resumo desse texto"
   |
Level 2: Chatbot + Tools    "Busca o clima e me diz se levo guarda-chuva"
   |
Level 3: Single Agent       "Analisa esse contrato e destaca riscos"
   |
Level 4: Multi-Agent        "Equipe: um analisa numeros, outro verifica compliance"
   |
Level 5: Coordenacao        "Agentes negociam entre si para otimizar resultado"
   |
Level 6: Auto-melhoria      "O sistema aprende com seus erros automaticamente"
```

**Neste curso, voce vai subir do Level 1 ao Level 6.** Cada fase e um degrau.

### Os 3 Pilares de um Agente

Todo agente, do mais simples ao mais complexo, tem exatamente 3 coisas:

1. **Percepcao (Sensing):** Como ele recebe informacao do mundo
   - Input do usuario, APIs, documentos, sensores, banco de dados

2. **Raciocinio (Reasoning):** Como ele decide o que fazer
   - O LLM e o "cerebro". Prompts sao as "instrucoes do chefe"

3. **Acao (Acting):** Como ele muda o mundo
   - Chamar APIs, escrever arquivos, enviar emails, criar relatorios

```
         +------------------+
         |   AMBIENTE       |
         |  (mundo real)    |
         +--------+---------+
                  |
            PERCEPCAO (input)
                  |
                  v
         +------------------+
         |    RACIOCINIO    |
         |   (LLM + Prompt) |
         +--------+---------+
                  |
              ACAO (output)
                  |
                  v
         +------------------+
         |   AMBIENTE       |
         |  (mundo mudou!)  |
         +------------------+
```

### O Agentic Stack Moderno

```
+-----------------------------------------------+
|              APLICACAO DO USUARIO               |
+-----------------------------------------------+
|           FRAMEWORK DE AGENTES                  |
|    (CrewAI, LangGraph, Google ADK)             |
+-----------------------------------------------+
|              FERRAMENTAS (Tools)                |
|    APIs, Banco de Dados, Web Search, etc.      |
+-----------------------------------------------+
|         LLM (o cerebro do agente)              |
|    GPT-4, Claude, Gemini, Llama, etc.          |
+-----------------------------------------------+
|           INFRAESTRUTURA                        |
|    Cloud, GPU, Vector DB, Observabilidade      |
+-----------------------------------------------+
```

---

## Antes de Construir: Quando Usar (e NAO Usar) Agentes

> **Regra de Ouro:** Nao use agentes quando um script simples resolve o problema.

Antes de sair construindo agentes para tudo, voce precisa de um **framework de decisao**.
Muitos projetos fracassam porque usaram agentes onde uma automacao tradicional bastava.

### O Framework de Scenario Selection

```
SUA TAREFA PRECISA DE UM AGENTE?
=================================

Pergunte-se:

  1. A tarefa exige RACIOCINIO sobre dados nao-estruturados?
     SIM -> Candidata a agente
     NAO -> Script tradicional provavelmente resolve

  2. A tarefa exige DECISOES com base em contexto variavel?
     SIM -> Candidata a agente
     NAO -> Regras de negocio (if/else) provavelmente resolvem

  3. A tarefa exige USO DINAMICO DE FERRAMENTAS?
     (O sistema precisa decidir QUAIS ferramentas usar em runtime?)
     SIM -> Agente e a melhor opcao
     NAO -> Pipeline fixo resolve

  4. O custo de um agente (latencia + tokens + complexidade)
     COMPENSA vs. uma solucao tradicional?
     SIM -> Construa o agente
     NAO -> Use a solucao mais simples
```

### Exemplos Praticos

```
TAREFA                              AGENTE?   POR QUE?
-----                               -------   --------
Enviar email todo dia as 9h         NAO       Cron job resolve
Classificar ticket de suporte       TALVEZ    Se categorias sao fixas, ML classico basta.
                                              Se precisa entender contexto livre, agente.
Analisar contrato e listar riscos   SIM       Requer raciocinio sobre texto nao-estruturado
Gerar relatorio de vendas           NAO       SQL + template resolve
Planejar viagem com orcamento       SIM       Requer uso dinamico de tools + raciocinio
Validar CPF                         NAO       Uma funcao de 5 linhas resolve
Negociar preco com fornecedor       SIM       Requer raciocinio, contexto, e adaptacao
```

### A Armadilha do "Agente para Tudo"

```
                  Complexidade da Solucao
                        ^
                        |
   Agente Multi-Agent   |                    ****
   Agente Single        |               ****
   LLM + Pipeline       |          ****
   ML Classico          |     ****
   Script/Regras        | ****
                        +------------------------->
                          Complexidade da Tarefa

   A MELHOR solucao esta na DIAGONAL.
   Acima da diagonal = over-engineering.
   Abaixo da diagonal = solucao insuficiente.
```

**Feynman diria:** *"Se voce pode resolver com um `if/else`, nao precisa de inteligencia artificial.
Reserve a IA para problemas que realmente exigem inteligencia."*

---

## Lab 0: Seu Primeiro Agente em 25 Linhas

**Objetivo:** Criar um agente que decide SOZINHO quais ferramentas usar para responder
uma pergunta. Nao e um chatbot — e um agente que PENSA e AGE.

### Arquivo: `labs/lab_00_primeiro_agente.py`

```python
"""
LAB 0: Seu Primeiro Agente
==========================
Objetivo: Entender a diferenca entre um chatbot e um agente.

Um chatbot faz isso:
  usuario: "Qual o clima em SP?"
  chatbot: "Nao sei, sou apenas um modelo de linguagem"

Um agente faz isso:
  usuario: "Qual o clima em SP?"
  agente:  *pensa* "Preciso de uma ferramenta de clima"
           *age* chama a API de clima
           *responde* "Em SP esta 22C com chance de chuva"
"""

from langchain_openai import ChatOpenAI
from langchain.agents import tool, AgentExecutor, create_react_agent
from langchain.prompts import PromptTemplate

# PASSO 1: Definir as ferramentas do agente
# Pense nisso como as "habilidades" do seu estagiario
@tool
def calcular(expressao: str) -> str:
    """Calcula uma expressao matematica. Use para qualquer conta."""
    try:
        return str(eval(expressao))  # Em producao, use uma lib segura!
    except Exception as e:
        return f"Erro no calculo: {e}"

@tool
def buscar_info(consulta: str) -> str:
    """Busca informacoes sobre um tema. Use quando precisar de dados."""
    # Simulacao - em producao, conecte a uma API real
    base_conhecimento = {
        "populacao brasil": "Aproximadamente 214 milhoes de habitantes (2024)",
        "pib brasil": "R$ 10.9 trilhoes (2024)",
        "capital brasil": "Brasilia, fundada em 21 de abril de 1960",
    }
    for chave, valor in base_conhecimento.items():
        if chave in consulta.lower():
            return valor
    return f"Nao encontrei informacoes sobre: {consulta}"

# PASSO 2: Configurar o "cerebro" do agente
llm = ChatOpenAI(model="gpt-4o-mini", temperature=0)

# PASSO 3: Dar instrucoes ao agente (o "prompt do chefe")
template = """Voce e um assistente inteligente que usa ferramentas para responder perguntas.

Voce tem acesso a estas ferramentas:
{tools}

Nomes das ferramentas: {tool_names}

Para usar uma ferramenta, use EXATAMENTE este formato:

Thought: Preciso pensar sobre o que fazer
Action: nome_da_ferramenta
Action Input: o que passar para a ferramenta
Observation: o resultado da ferramenta
... (repita se necessario)
Thought: Agora sei a resposta final
Final Answer: a resposta para o usuario

Pergunta: {input}

{agent_scratchpad}"""

prompt = PromptTemplate.from_template(template)

# PASSO 4: Montar o agente
tools = [calcular, buscar_info]
agent = create_react_agent(llm, tools, prompt)
executor = AgentExecutor(agent=agent, tools=tools, verbose=True)

# PASSO 5: Testar!
if __name__ == "__main__":
    print("=" * 60)
    print("  SEU PRIMEIRO AGENTE DE IA")
    print("  Observe como ele PENSA antes de agir!")
    print("=" * 60)

    perguntas = [
        "Quanto e 42 * 37 + 158?",
        "Qual a populacao do Brasil?",
        "Se o PIB do Brasil e 10.9 trilhoes e a populacao e 214 milhoes, qual o PIB per capita?",
    ]

    for pergunta in perguntas:
        print(f"\n{'='*60}")
        print(f"PERGUNTA: {pergunta}")
        print(f"{'='*60}")
        resultado = executor.invoke({"input": pergunta})
        print(f"\nRESPOSTA FINAL: {resultado['output']}")
```

### O que observar ao rodar:

1. **O agente PENSA** (Thought) antes de agir
2. **Ele ESCOLHE** qual ferramenta usar
3. **Na terceira pergunta**, ele usa DUAS ferramentas em sequencia!
4. Ele primeiro busca dados, depois calcula — **exatamente como um humano faria**

---

## Desafio 0: Transforme o Agente

Modifique o agente do lab para resolver este problema:

> "Crie um agente que funcione como um mini-consultor financeiro.
> Ele deve ter 3 ferramentas: consultar saldo, consultar taxa de juros,
> e calcular rendimento. O usuario pergunta 'Quanto meu dinheiro vai render
> em 12 meses?' e o agente precisa usar todas as 3 ferramentas na ordem certa."

### Arquivo: `exercicios/desafio_00_consultor.py`

```python
"""
DESAFIO 0: Mini Consultor Financeiro
=====================================
Instrucoes:
1. Crie 3 ferramentas: consultar_saldo, consultar_taxa, calcular_rendimento
2. O agente deve encadear as ferramentas automaticamente
3. BONUS: Adicione uma ferramenta que recomenda investimento baseado no perfil

Dica do Feynman: "Se voce nao consegue explicar o que cada ferramenta faz
em uma frase, voce nao entendeu o suficiente."
"""

from langchain_openai import ChatOpenAI
from langchain.agents import tool, AgentExecutor, create_react_agent
from langchain.prompts import PromptTemplate

# TODO: Implemente as ferramentas aqui
@tool
def consultar_saldo(conta: str) -> str:
    """Consulta o saldo de uma conta bancaria."""
    # Simule um saldo
    pass

@tool
def consultar_taxa(tipo_investimento: str) -> str:
    """Consulta a taxa de juros atual para um tipo de investimento."""
    # Simule taxas
    pass

@tool
def calcular_rendimento(parametros: str) -> str:
    """Calcula o rendimento de um investimento. Parametros: valor,taxa,meses"""
    # Implemente o calculo de juros compostos
    pass

# TODO: Configure o LLM, prompt, e executor
# TODO: Teste com a pergunta: "Quanto meu dinheiro vai render em 12 meses?"
```

---

## Reflexao da Fase 0

Antes de seguir para a Fase 1, responda em **uma frase**:

> "Qual a diferenca fundamental entre um chatbot e um agente?"

Se voce respondeu algo como *"Um agente decide quais acoes tomar sozinho para atingir
um objetivo"*, voce entendeu. Se nao, releia a secao sobre os 3 Pilares.

---

## Conexao com o Livro

| Topico desta fase | Capitulo do livro |
|---|---|
| Modelo de Maturidade GenAI | Cap. 1 - The GenAI Maturity Model |
| Anatomia basica do agente | Cap. 1 - The anatomy of agentic AI |
| Agentic Stack | Cap. 1 - The new agentic stack |
| Aplicacoes de negocio | Cap. 1 - Overview of business applications |
| Scenario Selection (quando usar agentes) | O'Reilly - Building AI Agents, Cap. 2 - Designing Agent Systems |
| Design Tradeoffs | O'Reilly - Building AI Agents, Cap. 2 - Core Components & Tradeoffs |

---

**Proximo:** [Fase 1 - O Cerebro](../fase-01-o-cerebro/README.md) - Escolhendo e preparando o LLM perfeito para seu agente
