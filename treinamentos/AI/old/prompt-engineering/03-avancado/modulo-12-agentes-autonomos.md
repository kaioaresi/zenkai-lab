# Modulo 12 - Agentes Autonomos

> **Nivel**: Avancado
> **Tema**: ReAct, tools, memory, plan-and-execute
> **Metodo**: Feynman (30% teoria, 70% pratica)
> **Referencia**: Cap. 12 - "Prompt Engineering for Generative AI" (Phoenix & Taylor)

---

## Teoria (30%)

### O que sao Agentes de IA?

Ate agora voce aprendeu a criar cadeias (chains) - sequencias fixas e predeterminadas de passos. **Agentes sao diferentes**: eles decidem **quais passos tomar** com base na situacao.

> **Analogia Feynman**: Uma cadeia (chain) e como uma receita - voce segue os passos na ordem. Um agente e como um **detetive resolvendo um caso** - ele analisa as pistas, decide o proximo passo, investiga, e repete ate resolver o misterio. Ninguem disse para ele "primeiro va a cena do crime, depois entreviste a testemunha". Ele decide sozinho.

```
CHAIN (cadeia fixa):
  Passo 1 → Passo 2 → Passo 3 → Resultado
  (sempre os mesmos passos, na mesma ordem)

AGENTE (decisoes dinamicas):
  Pensar → Decidir acao → Executar → Observar resultado → Pensar de novo → ...
  (os passos mudam dependendo do que acontece)
```

### Chain-of-Thought como Base

Agentes usam Chain-of-Thought (Modulo 07) como fundamento. O modelo "pensa em voz alta" antes de agir:

```
Pergunta: "Qual era a populacao de Toquio quando a cidade sediou as Olimpiadas?"

Pensamento: "Preciso saber em que ano Toquio sediou as Olimpiadas.
             Toquio sediou em 1964 e 2020. Preciso buscar a populacao
             em ambos os anos."

Acao: buscar("populacao Toquio 1964 2020")
```

### O Padrao ReAct (Reason + Act)

ReAct e o padrao mais importante para agentes. Combina **raciocinio** (Reason) com **acao** (Act) em um loop:

```
Loop ReAct:

  1. THINK  (Pensar)   → "Preciso descobrir X para responder a pergunta"
  2. ACT    (Agir)     → Chamar uma ferramenta (busca, calculadora, etc.)
  3. OBSERVE (Observar) → Ver o resultado da ferramenta
  4. REPEAT (Repetir)  → Voltar ao passo 1 se nao tiver a resposta completa

  ... ate ter informacao suficiente para dar a resposta final.
```

**Exemplo concreto:**

```
Pergunta: "Quem e o CEO da empresa que criou o ChatGPT e qual a idade dele?"

[Think]   Preciso descobrir qual empresa criou o ChatGPT.
[Act]     search("empresa que criou o ChatGPT")
[Observe] "OpenAI e a empresa que criou o ChatGPT"

[Think]   Agora preciso saber quem e o CEO da OpenAI.
[Act]     search("CEO da OpenAI")
[Observe] "Sam Altman e o CEO da OpenAI"

[Think]   Agora preciso saber a idade do Sam Altman.
[Act]     search("Sam Altman idade nascimento")
[Observe] "Sam Altman nasceu em 22 de abril de 1985"

[Think]   Tenho todas as informacoes. Posso responder.
[Answer]  "O CEO da OpenAI (empresa que criou o ChatGPT) e Sam Altman,
           que tem 40 anos (nascido em 22/04/1985)."
```

### Ferramentas (Tools)

Ferramentas sao **funcoes que o agente pode chamar**. Elas estendem as capacidades do LLM para alem de gerar texto.

| Ferramenta | O que faz | Exemplo |
|-----------|-----------|---------|
| **Search** | Busca na internet | "Quem ganhou a eleicao?" |
| **Calculator** | Faz calculos matematicos | "Quanto e 15% de 3.450?" |
| **Code Interpreter** | Executa codigo Python | "Gere um grafico com esses dados" |
| **Database** | Consulta banco de dados | "Quantos pedidos tivemos hoje?" |
| **API** | Chama APIs externas | "Qual o tempo em SP?" |
| **File Reader** | Le arquivos | "O que diz o contrato.pdf?" |

### OpenAI Functions vs ReAct

Duas abordagens para agentes:

| Aspecto | OpenAI Functions | ReAct |
|---------|-----------------|-------|
| **Como funciona** | Modelo decide qual funcao chamar via API nativa | Prompt instrui o modelo a seguir o loop Think/Act/Observe |
| **Raciocinio** | Implicito (dentro do modelo) | Explicito (visivel no output) |
| **Compatibilidade** | Apenas modelos OpenAI (e compatíveis) | Qualquer LLM |
| **Depuracao** | Mais dificil (caixa preta) | Mais facil (raciocinio visivel) |
| **Velocidade** | Mais rapido | Mais lento (mais tokens) |
| **Precisao** | Alta para ferramentas simples | Alta para tarefas complexas |

### Agent Toolkits

LangChain oferece toolkits prontos - conjuntos de ferramentas para dominios especificos:

- **SQLDatabaseToolkit**: Consultar bancos de dados SQL
- **PandasToolkit**: Manipular DataFrames
- **GmailToolkit**: Gerenciar e-mails
- **GitHubToolkit**: Interagir com repositorios
- **FileManagementToolkit**: Ler, escrever e listar arquivos

### Agentes Customizados

Voce pode criar agentes com ferramentas totalmente customizadas para seu dominio:

```python
@tool
def consultar_estoque(produto_id: str) -> str:
    """Consulta o estoque de um produto pelo ID."""
    # Sua logica aqui
    return f"Produto {produto_id}: 42 unidades em estoque"

@tool
def calcular_frete(cep: str, peso_kg: float) -> str:
    """Calcula o frete para um CEP e peso."""
    # Sua logica aqui
    return f"Frete para {cep}: R$ 25,90 (3-5 dias uteis)"
```

### Tipos de Memoria

Agentes precisam de memoria para manter contexto entre interacoes.

#### Memoria de Curto Prazo (Conversa Atual)

| Tipo | Como funciona | Ideal para |
|------|--------------|-----------|
| **ConversationBufferMemory** | Guarda TODAS as mensagens | Conversas curtas (< 20 msgs) |
| **ConversationSummaryMemory** | Resume mensagens antigas | Conversas longas |
| **ConversationTokenBufferMemory** | Guarda ate N tokens | Controlar custo de API |
| **ConversationBufferWindowMemory** | Guarda as ultimas K mensagens | Equilibrio simples |

```
ConversationBufferMemory (guarda tudo):
  msg1, msg2, msg3, ..., msg50 → envia TUDO ao modelo (caro!)

ConversationSummaryMemory (resume):
  [Resumo: usuario perguntou sobre planos e precos], msg48, msg49, msg50

ConversationTokenBufferMemory (limite de tokens):
  ..., msg45, msg46, msg47, msg48, msg49, msg50 (ultimos 2000 tokens)
```

#### Memoria de Longo Prazo (Persistente)

- Armazenada em banco de dados, vector store ou arquivo
- Persiste entre sessoes
- Exemplo: preferencias do usuario, historico de interacoes anteriores

### Plan-and-Execute Agents

Em vez de agir passo a passo (ReAct), estes agentes primeiro **criam um plano completo** e depois executam cada etapa:

```
Tarefa: "Crie um relatorio comparativo de 3 concorrentes"

FASE 1 - PLAN (Planejar):
  1. Identificar os 3 principais concorrentes
  2. Pesquisar informacoes de cada um
  3. Criar tabela comparativa
  4. Escrever analise
  5. Formatar como relatorio

FASE 2 - EXECUTE (Executar):
  Executando passo 1... ok
  Executando passo 2... ok
  Executando passo 3... ok
  Executando passo 4... ok
  Executando passo 5... ok

  Relatorio pronto!
```

**Vantagem**: O plano pode ser revisado antes de executar. Se o passo 2 falhar, o plano pode ser refeito.

### Tree of Thoughts

Extensao do Chain-of-Thought onde o modelo explora **multiplos caminhos de raciocinio** simultaneamente:

```
Problema: "Como aumentar vendas em 30%?"

                    [Problema]
                   /    |     \
            [Caminho A] [Caminho B] [Caminho C]
            Marketing   Produto     Preco
           /    |         |         |    \
      Online  Offline  Novo feat  Desconto  Bundle
        |       |         |         |         |
     (avaliar) (avaliar) (avaliar) (avaliar) (avaliar)
                          |
                    [Melhor solucao]
```

### Callbacks

Callbacks permitem monitorar o que o agente esta fazendo em tempo real:

- **on_llm_start**: Quando o modelo comeca a gerar
- **on_tool_start**: Quando uma ferramenta e chamada
- **on_tool_end**: Quando uma ferramenta retorna resultado
- **on_chain_start/end**: Inicio e fim de cada chain
- **on_agent_action**: Cada acao que o agente toma

Uteis para: logging, monitoramento, debugging, e cobranca.

### Agencia Excessiva (Excessive Agency)

Agentes sao poderosos, mas dar **autonomia demais** a um LLM e um dos riscos mais serios de seguranca -- listado como OWASP Top 10 #8 para aplicacoes LLM. Agencia excessiva ocorre quando o agente tem mais capacidades, permissoes ou autonomia do que deveria.

**Tres formas de agencia excessiva:**

| Tipo | O que e | Cenario real |
|------|---------|-------------|
| **Permissoes excessivas** | Agente com acesso alem do necessario | App medica com RAG recebe permissao de UPDATE/DELETE no banco. Atacante usa prompt injection para alterar prontuarios |
| **Autonomia excessiva** | Agente executa acoes sem aprovacao humana | App financeira rebalanceia carteira automaticamente. Hacker usa injecao indireta para manipular trades |
| **Funcionalidade excessiva** | Agente tem features que abrem riscos desnecessarios | App de triagem de curriculos ganha feature de "recomendar candidato" -- viola legislacao de IA em contratacao |

**Principio do menor privilegio:** Trate seu agente como um usuario no sistema. Dê apenas as permissoes MINIMAS necessarias:

```
ERRADO:
  Agente → acesso total ao banco (SELECT, INSERT, UPDATE, DELETE)

CORRETO:
  Agente → apenas SELECT em tabelas especificas
  Agente → INSERT apenas em tabela de logs
  Acoes destrutivas → requerem aprovacao humana
```

**Human-in-the-loop:** Para acoes com consequencias reais (enviar email, fazer transacao, deletar dados), sempre exija confirmacao humana. O LLM pode errar por alucinacao, pode ser manipulado por prompt injection, ou pode simplesmente interpretar mal a intencao do usuario.

**Regra pratica ao projetar agentes:**
1. Liste todas as acoes que o agente PODE fazer
2. Para cada acao, pergunte: "O que acontece se o agente fizer isso por engano ou por manipulacao?"
3. Se a resposta for "dano significativo" → exija aprovacao humana
4. Monitore e logue TODAS as acoes do agente para auditoria

---

## Pratica (70%)

> **IMPORTANTE: Alternativas Gratuitas para Agentes**
>
> Os exercicios usam `ChatOpenAI`, mas agentes funcionam com qualquer LLM que suporte function calling:
>
> | Alternativa | Como usar com agentes |
> |------------|----------------------|
> | **Google AI Studio** | `ChatGoogleGenerativeAI(model="gemini-2.0-flash")` - suporta function calling |
> | **Ollama** | `ChatOllama(model="llama3")` - funciona para agentes simples |
> | **Groq** | `ChatGroq(model="llama-3.3-70b-versatile")` - free tier, rapido |
>
> ```python
> # Troque apenas a inicializacao do modelo:
> from langchain_google_genai import ChatGoogleGenerativeAI
> chat = ChatGoogleGenerativeAI(model="gemini-2.0-flash", temperature=0)
> # O restante do codigo (tools, AgentExecutor, etc.) funciona igual.
> ```

### Exercicio 1 - Loop ReAct Manual

**Objetivo**: Implementar o padrao ReAct manualmente para entender como funciona por dentro.

```python
"""
Exercicio 1: Loop ReAct manual - sem framework, puro Python + LLM.
"""
from langchain_openai import ChatOpenAI
from langchain.schema import HumanMessage, SystemMessage

chat = ChatOpenAI(model="gpt-4o-mini", temperature=0)

# ===== Ferramentas simuladas =====
def search(query: str) -> str:
    """Simula uma busca na internet."""
    knowledge_base = {
        "capital do brasil": "A capital do Brasil e Brasilia, fundada em 1960.",
        "populacao brasilia": "Brasilia tem aproximadamente 3.05 milhoes de habitantes (2024).",
        "pib brasil 2024": "O PIB do Brasil em 2024 foi de aproximadamente R$ 11 trilhoes.",
        "presidente brasil 2024": "O presidente do Brasil em 2024 e Luiz Inacio Lula da Silva.",
        "area brasil": "O Brasil tem area de 8.515.767 km2, o 5o maior pais do mundo.",
        "openai ceo": "O CEO da OpenAI e Sam Altman, nascido em 22 de abril de 1985.",
        "chatgpt lancamento": "O ChatGPT foi lancado em 30 de novembro de 2022.",
        "python criador": "Python foi criada por Guido van Rossum em 1991.",
    }
    query_lower = query.lower()
    for key, value in knowledge_base.items():
        if key in query_lower or any(word in query_lower for word in key.split()):
            return value
    return f"Nenhum resultado encontrado para: '{query}'"


def calculator(expression: str) -> str:
    """Calculadora simples."""
    try:
        result = eval(expression, {"__builtins__": {}})
        return f"Resultado: {result}"
    except Exception as e:
        return f"Erro no calculo: {str(e)}"


TOOLS_DESCRIPTION = """
Ferramentas disponiveis:
1. search(query) - Busca informacoes. Use para fatos, dados, nomes, datas.
2. calculator(expression) - Calcula expressoes matematicas. Use para contas.

Para usar uma ferramenta, responda EXATAMENTE neste formato:
THINK: [seu raciocinio sobre o que fazer]
ACTION: [nome_da_ferramenta]
INPUT: [parametro da ferramenta]

Quando tiver a resposta final, responda:
THINK: [raciocinio final]
ANSWER: [resposta completa para o usuario]
"""

def run_react_agent(question: str, max_steps: int = 5):
    """Executa o loop ReAct manualmente."""
    print(f"\n{'='*60}")
    print(f"PERGUNTA: {question}")
    print(f"{'='*60}")

    # Historico de conversacao
    messages = [
        SystemMessage(content=f"""Voce e um assistente que resolve perguntas passo a passo.
Voce TEM que usar as ferramentas para buscar informacoes - NAO invente dados.

{TOOLS_DESCRIPTION}

IMPORTANTE: Siga EXATAMENTE o formato especificado. Um passo por vez."""),
        HumanMessage(content=question)
    ]

    for step in range(max_steps):
        print(f"\n--- Passo {step + 1} ---")

        # Obter resposta do modelo
        response = chat.invoke(messages)
        response_text = response.content
        print(response_text)

        # Verificar se tem resposta final
        if "ANSWER:" in response_text:
            answer = response_text.split("ANSWER:")[-1].strip()
            print(f"\n{'='*60}")
            print(f"RESPOSTA FINAL: {answer}")
            print(f"Passos necessarios: {step + 1}")
            print(f"{'='*60}")
            return answer

        # Extrair acao e input
        if "ACTION:" in response_text and "INPUT:" in response_text:
            action_line = response_text.split("ACTION:")[-1].split("\n")[0].strip()
            input_line = response_text.split("INPUT:")[-1].split("\n")[0].strip()

            # Executar ferramenta
            if "search" in action_line.lower():
                observation = search(input_line)
            elif "calculator" in action_line.lower():
                observation = calculator(input_line)
            else:
                observation = f"Ferramenta '{action_line}' nao encontrada."

            print(f"\nOBSERVATION: {observation}")

            # Adicionar ao historico
            messages.append(response)
            messages.append(HumanMessage(
                content=f"OBSERVATION: {observation}\n\nContinue o raciocinio."
            ))
        else:
            messages.append(response)
            messages.append(HumanMessage(
                content="Por favor, siga o formato: THINK/ACTION/INPUT ou THINK/ANSWER."
            ))

    print("\nLimite de passos atingido!")
    return None


# ===== Testar =====
# Pergunta simples (1 busca)
run_react_agent("Qual a capital do Brasil?")

# Pergunta que requer 2 buscas
run_react_agent("Quem criou o Python e em que ano o ChatGPT foi lancado?")

# Pergunta que requer busca + calculo
run_react_agent(
    "Se o PIB do Brasil em 2024 fosse dividido igualmente entre os "
    "habitantes de Brasilia, quanto cada pessoa receberia?"
)
```

**O que observar:**
- O modelo segue o padrao Think → Act → Observe?
- Ele decide a ferramenta certa para cada situacao?
- Quantos passos precisa para perguntas simples vs complexas?

**Tarefas:**
1. Adicione mais dados ao `knowledge_base` e teste perguntas mais complexas
2. Adicione uma terceira ferramenta (ex: `get_date()` que retorna a data atual)
3. Teste com perguntas que nao tem resposta na base - como o agente lida?
4. Tente "confundir" o agente com perguntas ambiguas

---

### Exercicio 2 - Agente LangChain com Calculator e Search

**Objetivo**: Criar um agente completo usando LangChain com ferramentas reais.

```python
"""
Exercicio 2: Agente LangChain com ferramentas calculator e search.
"""
from langchain_openai import ChatOpenAI
from langchain_core.tools import tool
from langchain.agents import AgentExecutor, create_tool_calling_agent
from langchain.prompts import ChatPromptTemplate, MessagesPlaceholder
import json
import math

# ===== Ferramentas =====
@tool
def calculator(expression: str) -> str:
    """Calculadora matematica. Use para qualquer calculo numerico.
    Aceita expressoes Python como: 2+2, 15*0.3, sqrt(16), 2**10

    Args:
        expression: Expressao matematica para calcular
    """
    try:
        safe_dict = {
            "sqrt": math.sqrt, "pow": pow, "abs": abs, "round": round,
            "pi": math.pi, "e": math.e, "sin": math.sin, "cos": math.cos,
            "log": math.log, "log10": math.log10, "ceil": math.ceil,
            "floor": math.floor,
        }
        result = eval(expression, {"__builtins__": {}}, safe_dict)
        return f"{expression} = {result}"
    except Exception as e:
        return f"Erro: {str(e)}"


@tool
def search_knowledge(query: str) -> str:
    """Busca informacoes em uma base de conhecimento. Use para encontrar
    fatos, dados, nomes, datas e informacoes especificas.

    Args:
        query: Termo ou pergunta para buscar
    """
    # Base de conhecimento simulada (em producao, seria uma API real)
    kb = {
        "brasil": {
            "capital": "Brasilia",
            "populacao": "203 milhoes (2024)",
            "pib": "R$ 11 trilhoes (2024)",
            "area": "8.515.767 km2",
            "presidente": "Lula (2023-2026)",
            "moeda": "Real (BRL)",
        },
        "empresas_tech": {
            "apple": {"valor_mercado": "US$ 3.4 trilhoes", "ceo": "Tim Cook", "fundacao": "1976"},
            "microsoft": {"valor_mercado": "US$ 3.1 trilhoes", "ceo": "Satya Nadella", "fundacao": "1975"},
            "google": {"valor_mercado": "US$ 2.1 trilhoes", "ceo": "Sundar Pichai", "fundacao": "1998"},
            "openai": {"ceo": "Sam Altman", "fundacao": "2015", "produto": "ChatGPT, GPT-4, DALL-E"},
        },
        "conversao": {
            "dolar_real": "1 USD = 5.05 BRL (media 2024)",
            "euro_real": "1 EUR = 5.50 BRL (media 2024)",
        }
    }

    query_lower = query.lower()
    results = []

    # Busca simples por palavras-chave
    for category, data in kb.items():
        data_str = json.dumps(data, ensure_ascii=False).lower()
        if any(word in data_str for word in query_lower.split()):
            results.append(f"[{category}]: {json.dumps(data, ensure_ascii=False, indent=2)}")

    if results:
        return "\n".join(results)
    return f"Nenhum resultado para: '{query}'"


@tool
def date_today() -> str:
    """Retorna a data e hora atuais. Use quando precisar saber que dia e hoje."""
    from datetime import datetime
    now = datetime.now()
    return f"Hoje e {now.strftime('%d/%m/%Y')} ({now.strftime('%A')}), {now.strftime('%H:%M')}"


# ===== Configurar agente =====
chat = ChatOpenAI(model="gpt-4o-mini", temperature=0)
tools = [calculator, search_knowledge, date_today]

prompt = ChatPromptTemplate.from_messages([
    ("system", """Voce e um assistente inteligente que usa ferramentas para responder
perguntas com precisao. Sempre use as ferramentas disponiveis em vez de inventar dados.
Responda em portugues de forma clara e direta.
Quando fizer calculos, mostre o raciocinio."""),
    MessagesPlaceholder(variable_name="chat_history", optional=True),
    ("human", "{input}"),
    MessagesPlaceholder(variable_name="agent_scratchpad"),
])

agent = create_tool_calling_agent(chat, tools, prompt)
agent_executor = AgentExecutor(
    agent=agent,
    tools=tools,
    verbose=True,  # Mostra o raciocinio do agente
    max_iterations=5,
    handle_parsing_errors=True,
)

# ===== Testar =====
questions = [
    "Que dia e hoje?",
    "Qual a populacao do Brasil?",
    "Se o PIB do Brasil fosse dividido pela populacao, quanto seria per capita?",
    "Qual empresa de tech tem maior valor de mercado e quem e o CEO?",
    "Converta o valor de mercado da Apple de dolares para reais.",
    "Calcule a raiz quadrada de 144 mais o cubo de 5.",
]

for q in questions:
    print(f"\n{'='*60}")
    result = agent_executor.invoke({"input": q})
    print(f"\nResposta: {result['output']}")
```

**Tarefas:**
1. Observe o `verbose=True` - veja como o agente "pensa" antes de agir
2. Adicione uma ferramenta de conversao de unidades
3. Teste perguntas que exigem 3+ chamadas de ferramentas
4. O que acontece se voce definir `max_iterations=2` para perguntas complexas?
5. Crie uma ferramenta que retorna dados de um dicionario Python (simula banco de dados)

---

### Exercicio 3 - Agente com Memoria

**Objetivo**: Adicionar memoria a um agente para que ele lembre de conversas anteriores.

```python
"""
Exercicio 3: Agente conversacional com memoria.
"""
from langchain_openai import ChatOpenAI
from langchain_core.tools import tool
from langchain.agents import AgentExecutor, create_tool_calling_agent
from langchain.prompts import ChatPromptTemplate, MessagesPlaceholder
from langchain_community.chat_message_histories import ChatMessageHistory
from langchain_core.runnables.history import RunnableWithMessageHistory
import math

chat = ChatOpenAI(model="gpt-4o-mini", temperature=0.3)

# ===== Ferramentas =====
@tool
def calculator(expression: str) -> str:
    """Calculadora matematica para expressoes numericas.

    Args:
        expression: Expressao matematica (ex: "2+2", "sqrt(16)")
    """
    try:
        safe = {"sqrt": math.sqrt, "pow": pow, "abs": abs, "pi": math.pi}
        result = eval(expression, {"__builtins__": {}}, safe)
        return str(result)
    except Exception as e:
        return f"Erro: {e}"

@tool
def search_products(query: str) -> str:
    """Busca produtos no catalogo da loja.

    Args:
        query: Nome ou categoria do produto para buscar
    """
    catalog = [
        {"nome": "Notebook ProBook X1", "preco": 4599.90, "categoria": "eletronicos", "estoque": 15},
        {"nome": "Mouse Wireless MX3", "preco": 299.90, "categoria": "perifericos", "estoque": 42},
        {"nome": "Teclado Mecanico K7", "preco": 449.90, "categoria": "perifericos", "estoque": 28},
        {"nome": "Monitor 27 UltraWide", "preco": 2899.90, "categoria": "eletronicos", "estoque": 8},
        {"nome": "Headset Gamer Pro", "preco": 599.90, "categoria": "perifericos", "estoque": 35},
        {"nome": "Webcam 4K Stream", "preco": 399.90, "categoria": "perifericos", "estoque": 20},
        {"nome": "SSD 1TB NVMe", "preco": 499.90, "categoria": "componentes", "estoque": 50},
        {"nome": "Cadeira Ergonomica Plus", "preco": 1899.90, "categoria": "moveis", "estoque": 12},
    ]

    results = [p for p in catalog
               if query.lower() in p["nome"].lower()
               or query.lower() in p["categoria"].lower()]

    if results:
        return "\n".join(
            f"- {p['nome']}: R${p['preco']:.2f} ({p['estoque']} em estoque)"
            for p in results
        )
    return f"Nenhum produto encontrado para '{query}'"

tools = [calculator, search_products]

# ===== Prompt com espaco para historico =====
prompt = ChatPromptTemplate.from_messages([
    ("system", """Voce e um assistente de vendas de uma loja de tecnologia.
Seja amigavel, prestativo e proativo. Sugira produtos complementares.
Use as ferramentas para buscar produtos e fazer calculos.
Responda em portugues.

IMPORTANTE: Voce tem memoria da conversa. Use informacoes anteriores
para dar respostas personalizadas."""),
    MessagesPlaceholder(variable_name="chat_history"),
    ("human", "{input}"),
    MessagesPlaceholder(variable_name="agent_scratchpad"),
])

# ===== Criar agente =====
agent = create_tool_calling_agent(chat, tools, prompt)
agent_executor = AgentExecutor(
    agent=agent, tools=tools, verbose=True, max_iterations=5
)

# ===== Adicionar memoria =====
message_history = ChatMessageHistory()

agent_with_memory = RunnableWithMessageHistory(
    agent_executor,
    lambda session_id: message_history,
    input_messages_key="input",
    history_messages_key="chat_history",
)

# ===== Simular conversa =====
config = {"configurable": {"session_id": "user_123"}}

conversation = [
    "Oi! Estou procurando perifericos para montar meu setup.",
    "Quais opcoes de mouse voces tem?",
    "E teclados?",
    "Quanto ficaria o mouse e o teclado juntos? Tem desconto?",
    "O que mais voce recomendaria para completar o setup?",
    "Qual o total de tudo que voce sugeriu ate agora?",
    "Voce lembra qual foi o primeiro produto que perguntei?",
]

print("=" * 60)
print("ASSISTENTE DE VENDAS - LOJA TECH")
print("=" * 60)

for msg in conversation:
    print(f"\nCliente: {msg}")
    print("-" * 40)

    response = agent_with_memory.invoke(
        {"input": msg},
        config=config
    )

    print(f"\nAssistente: {response['output']}")
    print("=" * 60)

# Verificar historico
print(f"\nTotal de mensagens no historico: {len(message_history.messages)}")
```

**O que observar:**
- O agente lembra do que foi discutido anteriormente?
- Ele faz referencias a produtos mencionados antes?
- A ultima pergunta ("Voce lembra qual foi o primeiro produto?") funciona?

**Tarefas:**
1. Continue a conversa por mais 10 mensagens - a memoria continua funcionando?
2. Teste com perguntas que referenciam mensagens antigas (ex: "volte ao que falamos no inicio")
3. O que acontece se voce criar um novo `session_id`? (nova conversa, sem memoria)
4. Implemente um limite de historico para evitar exceder o context window

---

### Exercicio 4 - Buffer vs Summary Memory

**Objetivo**: Comparar como diferentes tipos de memoria funcionam em conversas longas.

```python
"""
Exercicio 4: Comparar ConversationBufferMemory vs ConversationSummaryMemory.
"""
from langchain_openai import ChatOpenAI
from langchain.memory import ConversationBufferMemory, ConversationSummaryMemory
from langchain.chains import ConversationChain

chat = ChatOpenAI(model="gpt-4o-mini", temperature=0.5)

# ===== Conversa de 20 mensagens para simular =====
messages = [
    "Oi! Meu nome e Rafael e trabalho como engenheiro de dados.",
    "Estou pensando em migrar nossa infraestrutura para a nuvem.",
    "Atualmente usamos servidores on-premise com PostgreSQL e Redis.",
    "O volume de dados e de aproximadamente 5TB, crescendo 200GB por mes.",
    "Nosso time tem 8 pessoas: 3 engenheiros de dados, 2 devops, 3 analistas.",
    "O orcamento anual para infraestrutura e de R$ 500 mil.",
    "Estamos considerando AWS e GCP. O que voce recomenda?",
    "Ja temos alguma experiencia com AWS S3 e Lambda.",
    "O principal problema atual e latencia nas queries - algumas levam 30 segundos.",
    "Usamos Airflow para orquestracao de pipelines.",
    "Os analistas usam muito Metabase para dashboards.",
    "Temos requisitos de compliance LGPD - dados devem ficar no Brasil.",
    "Qual seria o primeiro passo da migracao?",
    "Quanto tempo voce estima para a migracao completa?",
    "E sobre custos mensais na nuvem, o que esperar?",
    "Precisamos de alta disponibilidade - nosso SLA e 99.9%.",
    "Temos picos de processamento as segundas e sextas.",
    "O CEO quer ver um POC em 30 dias. E viavel?",
    "Quais os maiores riscos dessa migracao?",
    "Pode resumir tudo o que discutimos e dar uma recomendacao final?",
]

# ===== Teste 1: ConversationBufferMemory =====
print("=" * 60)
print("TESTE 1: ConversationBufferMemory (guarda TUDO)")
print("=" * 60)

buffer_memory = ConversationBufferMemory(return_messages=True)
buffer_chain = ConversationChain(llm=chat, memory=buffer_memory, verbose=False)

for i, msg in enumerate(messages, 1):
    response = buffer_chain.predict(input=msg)
    if i % 5 == 0 or i == len(messages):
        print(f"\n[Msg {i}] Usuario: {msg}")
        print(f"[Msg {i}] Bot: {response[:200]}...")
        # Verificar tamanho da memoria
        total_chars = sum(len(m.content) for m in buffer_memory.chat_memory.messages)
        print(f"  >>> Memoria: {len(buffer_memory.chat_memory.messages)} msgs, {total_chars} chars")

# ===== Teste 2: ConversationSummaryMemory =====
print("\n" + "=" * 60)
print("TESTE 2: ConversationSummaryMemory (resume mensagens antigas)")
print("=" * 60)

summary_memory = ConversationSummaryMemory(llm=chat, return_messages=True)
summary_chain = ConversationChain(llm=chat, memory=summary_memory, verbose=False)

for i, msg in enumerate(messages, 1):
    response = summary_chain.predict(input=msg)
    if i % 5 == 0 or i == len(messages):
        print(f"\n[Msg {i}] Usuario: {msg}")
        print(f"[Msg {i}] Bot: {response[:200]}...")
        # Verificar resumo
        summary = summary_memory.moving_summary_buffer
        print(f"  >>> Resumo ({len(summary)} chars): {summary[:150]}...")

# ===== Comparacao final =====
print("\n" + "=" * 60)
print("COMPARACAO FINAL")
print("=" * 60)

buffer_chars = sum(len(m.content) for m in buffer_memory.chat_memory.messages)
summary_chars = len(summary_memory.moving_summary_buffer)

print(f"\nBufferMemory:")
print(f"  Total de mensagens: {len(buffer_memory.chat_memory.messages)}")
print(f"  Total de caracteres: {buffer_chars}")
print(f"  Custo relativo: {'$' * min(10, buffer_chars // 1000)}")

print(f"\nSummaryMemory:")
print(f"  Tamanho do resumo: {summary_chars} chars")
print(f"  Reducao: {(1 - summary_chars/buffer_chars)*100:.1f}%")
print(f"  Custo relativo: {'$' * max(1, summary_chars // 1000)}")

# Teste de relembracao
print("\n--- Teste de Memoria ---")
recall_questions = [
    "Qual e o meu nome e profissao?",
    "Qual o volume de dados que mencionei?",
    "Quantas pessoas tem no meu time?",
]

for q in recall_questions:
    print(f"\nPergunta: {q}")
    buffer_answer = buffer_chain.predict(input=q)
    summary_answer = summary_chain.predict(input=q)
    print(f"  Buffer: {buffer_answer[:150]}...")
    print(f"  Summary: {summary_answer[:150]}...")
```

**O que observar:**
- O BufferMemory usa muito mais tokens (e mais caro)
- O SummaryMemory perde detalhes, mas mantem o essencial
- Qual memoria lembra melhor dos detalhes especificos?

**Tarefas:**
1. Aumente para 40 mensagens - em qual ponto o BufferMemory vira problema?
2. Teste `ConversationBufferWindowMemory(k=10)` como meio-termo
3. Qual memoria responde melhor a pergunta "Qual era meu orcamento?"
4. Em que cenarios o SummaryMemory e claramente melhor? E pior?
5. Implemente `ConversationTokenBufferMemory(max_token_limit=2000)`

---

### Exercicio 5 - Plan-and-Execute Agent

**Objetivo**: Criar um agente que planeja antes de executar.

```python
"""
Exercicio 5: Agente plan-and-execute - planeja e depois executa.
"""
from langchain_openai import ChatOpenAI
from langchain.prompts import ChatPromptTemplate
from langchain_core.output_parsers import StrOutputParser

chat = ChatOpenAI(model="gpt-4o-mini", temperature=0.3)
chat_planner = ChatOpenAI(model="gpt-4o-mini", temperature=0.1)

# ===== Fase 1: PLANNER =====
planner_template = ChatPromptTemplate.from_template("""
Voce e um planejador de tarefas. Dada uma tarefa complexa, crie um plano
detalhado com passos numerados.

Regras:
- Cada passo deve ser especifico e executavel
- Maximo de 7 passos
- Cada passo deve ter uma descricao clara do que fazer
- Inclua a dependencia de passos anteriores quando houver

Tarefa: {task}

Retorne APENAS o plano no formato:
PASSO 1: [descricao]
PASSO 2: [descricao]
...
PASSO N: [descricao]
""")

planner_chain = planner_template | chat_planner | StrOutputParser()

# ===== Fase 2: EXECUTOR =====
executor_template = ChatPromptTemplate.from_template("""
Voce e um executor de tarefas. Execute o passo atual do plano.

Plano completo:
{plan}

Resultados dos passos anteriores:
{previous_results}

Passo atual para executar:
{current_step}

Execute este passo de forma completa e detalhada. Retorne o resultado.
""")

executor_chain = executor_template | chat | StrOutputParser()

# ===== Fase 3: VERIFICADOR =====
verifier_template = ChatPromptTemplate.from_template("""
Voce e um verificador de qualidade. Avalie se o resultado do passo esta adequado.

Passo executado: {step}
Resultado: {result}

O resultado esta:
1. Completo? (sim/nao)
2. Correto? (sim/nao)
3. Precisa de retrabalho? (sim/nao)

Se precisa de retrabalho, explique o que esta faltando.
Responda de forma concisa.
""")

verifier_chain = verifier_template | chat | StrOutputParser()

# ===== Plan-and-Execute Loop =====
def plan_and_execute(task: str):
    print(f"\n{'='*60}")
    print(f"TAREFA: {task}")
    print(f"{'='*60}")

    # Fase 1: Planejar
    print("\n--- FASE 1: PLANEJAMENTO ---")
    plan = planner_chain.invoke({"task": task})
    print(plan)

    # Extrair passos
    steps = [line.strip() for line in plan.split("\n")
             if line.strip().startswith("PASSO")]

    if not steps:
        print("Erro: Nenhum passo identificado no plano.")
        return

    # Fase 2: Executar cada passo
    print("\n--- FASE 2: EXECUCAO ---")
    results = []

    for i, step in enumerate(steps):
        print(f"\n>>> Executando: {step}")
        print("-" * 40)

        # Executar
        previous = "\n".join(
            f"Passo {j+1}: {r[:200]}" for j, r in enumerate(results)
        ) if results else "Nenhum (primeiro passo)"

        result = executor_chain.invoke({
            "plan": plan,
            "previous_results": previous,
            "current_step": step,
        })

        print(f"Resultado: {result[:300]}...")

        # Verificar
        verification = verifier_chain.invoke({
            "step": step,
            "result": result,
        })
        print(f"Verificacao: {verification}")

        results.append(result)

    # Fase 3: Compilar resultado final
    print("\n--- FASE 3: RESULTADO FINAL ---")
    compile_template = ChatPromptTemplate.from_template("""
Compile todos os resultados em uma resposta final coerente.

Tarefa original: {task}

Resultados de cada passo:
{all_results}

Crie uma resposta final completa, organizada e profissional.
""")

    compile_chain = compile_template | chat | StrOutputParser()

    all_results = "\n\n".join(
        f"=== Passo {i+1} ===\n{r}" for i, r in enumerate(results)
    )

    final = compile_chain.invoke({
        "task": task,
        "all_results": all_results,
    })

    print(final)
    return final


# ===== Testar =====
# Tarefa 1: Planejamento de produto
plan_and_execute(
    "Crie um plano de lancamento para um aplicativo de delivery de comida "
    "saudavel em Curitiba, incluindo analise de mercado, estrategia de "
    "precos, plano de marketing e metricas de sucesso para os 3 primeiros meses."
)

# Tarefa 2: Analise tecnica
plan_and_execute(
    "Projete a arquitetura de um sistema de recomendacao de filmes "
    "que suporte 1 milhao de usuarios, incluindo escolha de tecnologias, "
    "design do banco de dados, algoritmo de recomendacao e plano de deploy."
)
```

**O que observar:**
- O plano gerado faz sentido? Os passos estao na ordem certa?
- O verificador realmente pega problemas?
- A resposta final e coerente com todos os passos?

**Tarefas:**
1. Adicione capacidade de re-planejar quando um passo falha
2. Implemente execucao paralela de passos independentes
3. Adicione ferramentas reais (busca, calculadora) ao executor
4. Compare o resultado com um prompt unico pedindo a mesma coisa
5. Teste com tarefas de diferentes complexidades

---

### Exercicio 6 - Agente com Ferramentas Customizadas

**Objetivo**: Criar um agente com ferramentas especificas para seu dominio.

```python
"""
Exercicio 6: Agente com ferramentas customizadas (leitor de CSV, analisador de dados).
"""
import csv
import json
import io
from langchain_openai import ChatOpenAI
from langchain_core.tools import tool
from langchain.agents import AgentExecutor, create_tool_calling_agent
from langchain.prompts import ChatPromptTemplate, MessagesPlaceholder

chat = ChatOpenAI(model="gpt-4o-mini", temperature=0)

# ===== Criar arquivo CSV de teste =====
csv_data = """nome,departamento,salario,data_admissao,cidade
Ana Silva,Engenharia,12500,2021-03-15,Sao Paulo
Bruno Costa,Marketing,8900,2022-06-01,Rio de Janeiro
Carla Mendes,Engenharia,14200,2020-01-10,Curitiba
Diego Santos,Vendas,7500,2023-02-20,Sao Paulo
Elena Rodrigues,RH,9800,2021-08-05,Belo Horizonte
Fernando Lima,Engenharia,15800,2019-11-15,Sao Paulo
Gabriela Souza,Marketing,9200,2022-09-01,Rio de Janeiro
Hugo Pereira,Vendas,8100,2023-05-10,Curitiba
Isabela Oliveira,Engenharia,13600,2020-07-20,Sao Paulo
Joao Almeida,RH,10500,2021-04-01,Belo Horizonte
Karen Martins,Vendas,7800,2023-08-15,Rio de Janeiro
Lucas Ferreira,Engenharia,16500,2018-12-01,Curitiba
Maria Gomes,Marketing,11200,2020-03-15,Sao Paulo
Nadia Costa,RH,9500,2022-01-10,Sao Paulo
Oscar Vieira,Vendas,8400,2023-01-05,Belo Horizonte
"""

with open("/tmp/funcionarios.csv", "w") as f:
    f.write(csv_data)

# ===== Ferramentas customizadas =====
@tool
def read_csv_file(filepath: str) -> str:
    """Le um arquivo CSV e retorna seu conteudo em formato legivel.

    Args:
        filepath: Caminho do arquivo CSV (ex: /tmp/funcionarios.csv)
    """
    try:
        with open(filepath, 'r') as f:
            reader = csv.DictReader(f)
            rows = list(reader)

        if not rows:
            return "Arquivo vazio."

        # Retornar resumo + primeiras linhas
        result = f"Arquivo: {filepath}\n"
        result += f"Colunas: {', '.join(rows[0].keys())}\n"
        result += f"Total de linhas: {len(rows)}\n\n"
        result += "Primeiras 5 linhas:\n"

        for i, row in enumerate(rows[:5]):
            result += f"  {i+1}. {json.dumps(row, ensure_ascii=False)}\n"

        if len(rows) > 5:
            result += f"  ... (mais {len(rows)-5} linhas)\n"

        return result
    except FileNotFoundError:
        return f"Arquivo nao encontrado: {filepath}"
    except Exception as e:
        return f"Erro ao ler arquivo: {str(e)}"


@tool
def analyze_csv_column(filepath: str, column: str, operation: str) -> str:
    """Analisa uma coluna especifica de um arquivo CSV.

    Args:
        filepath: Caminho do arquivo CSV
        column: Nome da coluna para analisar
        operation: Operacao a realizar - "sum", "avg", "min", "max", "count",
                   "unique", "group_by"
    """
    try:
        with open(filepath, 'r') as f:
            reader = csv.DictReader(f)
            rows = list(reader)

        if not rows or column not in rows[0]:
            return f"Coluna '{column}' nao encontrada. Colunas: {list(rows[0].keys())}"

        values = [row[column] for row in rows]

        if operation == "unique":
            unique_vals = sorted(set(values))
            return f"Valores unicos em '{column}': {unique_vals} ({len(unique_vals)} unicos)"

        if operation == "count":
            return f"Total de registros: {len(values)}"

        if operation == "group_by":
            groups = {}
            for v in values:
                groups[v] = groups.get(v, 0) + 1
            sorted_groups = sorted(groups.items(), key=lambda x: x[1], reverse=True)
            result = f"Agrupamento por '{column}':\n"
            for val, count in sorted_groups:
                result += f"  {val}: {count} ({count/len(values)*100:.1f}%)\n"
            return result

        # Operacoes numericas
        try:
            numeric_values = [float(v.replace(',', '.')) for v in values]
        except ValueError:
            return f"Coluna '{column}' nao e numerica. Use 'unique' ou 'group_by'."

        if operation == "sum":
            return f"Soma de '{column}': {sum(numeric_values):,.2f}"
        elif operation == "avg":
            avg = sum(numeric_values) / len(numeric_values)
            return f"Media de '{column}': {avg:,.2f}"
        elif operation == "min":
            min_val = min(numeric_values)
            min_row = rows[numeric_values.index(min_val)]
            return f"Minimo de '{column}': {min_val:,.2f} ({json.dumps(min_row, ensure_ascii=False)})"
        elif operation == "max":
            max_val = max(numeric_values)
            max_row = rows[numeric_values.index(max_val)]
            return f"Maximo de '{column}': {max_val:,.2f} ({json.dumps(max_row, ensure_ascii=False)})"
        else:
            return f"Operacao '{operation}' nao reconhecida. Use: sum, avg, min, max, count, unique, group_by"

    except Exception as e:
        return f"Erro: {str(e)}"


@tool
def filter_csv(filepath: str, column: str, value: str) -> str:
    """Filtra linhas de um CSV onde a coluna contem o valor especificado.

    Args:
        filepath: Caminho do arquivo CSV
        column: Nome da coluna para filtrar
        value: Valor para filtrar (busca parcial, case-insensitive)
    """
    try:
        with open(filepath, 'r') as f:
            reader = csv.DictReader(f)
            rows = list(reader)

        filtered = [row for row in rows
                    if value.lower() in row.get(column, "").lower()]

        if not filtered:
            return f"Nenhum registro encontrado com '{column}' contendo '{value}'"

        result = f"Filtro: {column} contendo '{value}'\n"
        result += f"Registros encontrados: {len(filtered)}\n\n"

        for i, row in enumerate(filtered, 1):
            result += f"  {i}. {json.dumps(row, ensure_ascii=False)}\n"

        return result
    except Exception as e:
        return f"Erro: {str(e)}"


# ===== Configurar agente =====
tools = [read_csv_file, analyze_csv_column, filter_csv]

prompt = ChatPromptTemplate.from_messages([
    ("system", """Voce e um analista de dados que ajuda a explorar arquivos CSV.
Use as ferramentas disponiveis para responder perguntas sobre os dados.
Sempre comece lendo o arquivo para entender a estrutura antes de analisar.
Apresente os resultados de forma clara e formatada.
Responda em portugues."""),
    ("human", "{input}"),
    MessagesPlaceholder(variable_name="agent_scratchpad"),
])

agent = create_tool_calling_agent(chat, tools, prompt)
executor = AgentExecutor(agent=agent, tools=tools, verbose=True, max_iterations=8)

# ===== Testar =====
questions = [
    "Leia o arquivo /tmp/funcionarios.csv e me diga quantos funcionarios tem.",
    "Qual o salario medio de todos os funcionarios?",
    "Quem ganha o maior salario e quem ganha o menor?",
    "Quantos funcionarios tem em cada departamento?",
    "Quais funcionarios sao de Sao Paulo e qual o salario medio deles?",
    "Compare o salario medio de Engenharia vs Marketing vs Vendas.",
    "Liste todos os funcionarios contratados em 2023.",
]

for q in questions:
    print(f"\n{'='*60}")
    result = executor.invoke({"input": q})
    print(f"\nResposta: {result['output']}")
```

**Tarefas:**
1. Adicione uma ferramenta `export_report` que gera um resumo em texto
2. Crie uma ferramenta que gera graficos simples com matplotlib (salva como PNG)
3. Teste com um CSV real do seu trabalho
4. Adicione tratamento para CSVs com encoding diferente (latin-1, utf-8-sig)
5. Crie uma ferramenta que compara dois CSVs diferentes
6. Implemente uma ferramenta `sort_csv` para ordenar por coluna

---

### Exercicio 7 - Feynman: Explique Agentes de IA

**Objetivo**: Testar seu entendimento explicando agentes de forma simples.

```
Explique Agentes de IA para alguem leigo usando a analogia de um
detetive resolvendo um caso.

A explicacao deve cobrir:
1. O que e o "caso" (a tarefa/pergunta do usuario)
2. O que sao as "ferramentas do detetive" (tools - lupa, banco de dados, laboratorio)
3. Como o detetive "pensa" antes de agir (ReAct - Think)
4. Como o detetive "investiga" (Act - usa ferramentas)
5. Como o detetive "analisa as pistas" (Observe - interpreta resultados)
6. Por que as vezes precisa voltar e investigar de novo (loop)
7. O que e o "caderno do detetive" (memoria)
8. A diferenca entre um detetive novato e um experiente (agente simples vs sofisticado)

Cenario exemplo:
  Caso: "Descubra quem roubou o bolo da cozinha do escritorio"
  Ferramentas: cameras de seguranca, entrevistas, analise de migalhas
  Loop ReAct aplicado a esse caso

Maximo: 300 palavras.

---

Explain AI Agents to a layperson using a detective solving a case analogy.

The explanation should cover:
1. What the "case" is (the user's task/question)
2. What the "detective's tools" are (tools - magnifying glass, database, lab)
3. How the detective "thinks" before acting (ReAct - Think)
4. How the detective "investigates" (Act - uses tools)
5. How the detective "analyzes clues" (Observe - interprets results)
6. Why sometimes they need to go back and investigate again (loop)
7. What the "detective's notebook" is (memory)
8. The difference between a rookie and an experienced detective (simple vs sophisticated agent)

Maximum: 300 words.
```

**Desafio extra**: Apos receber a resposta, peca para o modelo criar um fluxograma ASCII do loop ReAct aplicado ao caso do detetive.

---

## Checkpoint Feynman

Antes de concluir o Nivel 3, responda SEM consultar o material:

1. **Qual a diferenca fundamental entre chains e agentes?** Quando voce usaria cada um?
2. **Descreva o loop ReAct (Think -> Act -> Observe) com um exemplo concreto.** O que acontece em cada etapa?
3. **Quais sao os 3 tipos de memoria para agentes e quando usar cada um?** (Buffer, Summary, TokenBuffer)
4. **O que e plan-and-execute e como ele difere de um agente ReAct simples?** Qual e mais adequado para tarefas complexas?

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

---

## Para Ir Alem

Alem do LangChain, o ecossistema de agentes de IA esta evoluindo rapidamente. Considere explorar:

- **CrewAI** (https://crewai.com) - framework para criar **equipes de agentes** que colaboram entre si, cada um com papel e objetivo definidos. Ideal para tarefas que precisam de multiplas perspectivas.
- **AutoGen** (Microsoft) (https://github.com/microsoft/autogen) - framework para agentes conversacionais multi-agente, onde agentes dialogam entre si para resolver problemas.
- **MCP Protocol (Model Context Protocol)** (Anthropic) - protocolo aberto que padroniza como agentes se conectam a ferramentas e fontes de dados externas, funcionando como um "USB-C para IA".
- **LangGraph** (https://langchain-ai.github.io/langgraph/) - extensao do LangChain para criar agentes com fluxos mais complexos usando grafos de estado.
- **Smolagents** (Hugging Face) - framework leve para agentes que escrevem e executam codigo Python diretamente.

Esses frameworks representam a evolucao natural do que voce aprendeu neste modulo - de agentes individuais para sistemas multi-agente orquestrados.

---

## Resumo

- **Agentes** decidem dinamicamente quais passos tomar, diferente de chains que seguem sequencias fixas.
- O **padrao ReAct** (Reason + Act) combina raciocinio e acao em um loop: Pensar -> Agir -> Observar -> Repetir.
- **Ferramentas (tools)** dao ao agente a capacidade de interagir com o mundo externo: buscar dados, calcular, chamar APIs.
- **Memoria** permite ao agente manter contexto entre interacoes: BufferMemory (tudo), SummaryMemory (resumida), TokenBufferMemory (por limite de tokens).
- **Plan-and-Execute** separa planejamento de execucao, gerando um plano completo antes de executar cada passo.
- **Frameworks modernos** como CrewAI, AutoGen e MCP Protocol expandem o conceito para sistemas multi-agente e integracao padronizada.

---

## Conclusao do Nivel 3 - Avancado

Parabens! Voce concluiu o nivel avancado. Aqui esta um resumo do que voce domina agora:

```
Modulo 09: Prompt Chaining
  → Decompor tarefas complexas em passos simples
  → Encadear prompts de forma sequencial
  → Tecnica least-to-most

Modulo 10: LangChain
  → Templates, LCEL, output parsers
  → Function calling e ferramentas
  → Carregar e dividir documentos

Modulo 11: RAG
  → Embeddings e similaridade vetorial
  → FAISS e vector databases
  → Pipeline completo: load → chunk → embed → query → generate

Modulo 12: Agentes Autonomos
  → Padrao ReAct (Think → Act → Observe)
  → Agentes com ferramentas e memoria
  → Plan-and-execute
```

### O que vem no Nivel 4 (Mestre)?

No proximo nivel, voce vai aplicar tudo isso em cenarios de producao:

- **Modulo 13**: Prompt Engineering para Imagens (DALL-E, Midjourney, Stable Diffusion)
- **Modulo 14**: Tecnicas Avancadas de Imagem (Inpainting, ControlNet)
- **Modulo 15**: Construindo Aplicacoes com AI (end-to-end)
- **Modulo 16**: Meta Prompting e Fronteiras (prompts que geram prompts)

> **Proximo**: Nivel 4 - Mestre
