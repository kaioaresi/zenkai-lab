# Fase 1: O Cerebro

> **Pergunta Gatilho:** Se voce pudesse escolher o cerebro do seu agente como escolhe o motor
> de um carro... voce colocaria um motor de Ferrari num carro de entregas? E um motor de
> Fusca numa ambulancia?

---

## A Analogia Feynman: O Cerebro e o Motor

Imagine que voce esta montando uma equipe de trabalho. Voce precisa contratar pessoas
para diferentes funcoes:

```
FUNCAO                    TIPO DE "CEREBRO" IDEAL
---------------------------------------------------
Recepcionista             Rapido, barato, simples
  (responder FAQs)          -> Modelo pequeno (Haiku, GPT-4o-mini)

Analista financeiro       Preciso, bom com numeros
  (processar dados)         -> Modelo medio com tools (Sonnet, GPT-4o)

Diretor estrategico       Profundo, criativo, caro
  (decisoes complexas)      -> Modelo grande (Opus, o1, Gemini Ultra)
```

**Voce NAO usa o mesmo modelo para tudo.** Isso e um dos erros mais comuns.
E como contratar um PhD para atender telefone — funciona, mas e desperdicio.

---

## Conceito Core: Escolhendo o LLM Certo

### Os 5 Criterios de Selecao (do livro, Cap. 2)

#### 1. Janela de Contexto
Quanto "texto" o modelo consegue processar de uma vez.

```
Modelo              Contexto        Analogia
-------              --------        --------
GPT-4o-mini          128K tokens     Le um livro pequeno
Claude Sonnet        200K tokens     Le uma tese de doutorado
Gemini 1.5 Pro       2M tokens       Le uma biblioteca inteira
```

**Por que importa para agentes?** Um agente precisa manter em mente:
- O historico da conversa
- As instrucoes do sistema
- Os resultados das ferramentas
- O contexto do problema

Se a janela e pequena, o agente "esquece" coisas. Como um funcionario com amnesia.

#### 2. Suporte Nativo a Function Calling
Isso e CRITICO. Function calling e como o LLM "sabe" usar ferramentas.

```
SEM function calling:
  LLM: "Eu acho que a resposta e 42"  (inventou)

COM function calling:
  LLM: "Vou chamar a calculadora: calculate(6*7)"
  Tool: "42"
  LLM: "A resposta e 42"  (verificou)
```

#### 3. Robustez e Consistencia
O modelo da a mesma resposta quando perguntado a mesma coisa?

```python
# TESTE DE ROBUSTEZ: rode isso 10 vezes
for i in range(10):
    resposta = llm.invoke("Classifique: 'Estou furioso!' -> positivo/negativo")
    print(f"Tentativa {i}: {resposta}")

# Modelo robusto:   10/10 -> "negativo"
# Modelo fragil:     7/10 -> "negativo", 3/10 -> "misto" ou "nao sei"
```

#### 4. Custo vs Performance
```
                    CUSTO
                      ^
                      |
         Opus/o1  *   |
                      |
         Sonnet   *   |         <- Sweet spot para agentes
                      |
         Haiku    *   |
         Mini     *   |
                      +-------------------------> CAPACIDADE
```

**Regra de ouro:** Use o modelo mais BARATO que resolve seu problema.
Comece pequeno, escale se necessario.

#### 5. Adaptabilidade (RAG vs Fine-tuning)

```
Pergunta: "Seu agente precisa de conhecimento especializado?"

NAO -> Use o modelo base. Pronto.

SIM -> "Esse conhecimento muda frequentemente?"
         |
    SIM: Use RAG           NAO: Considere Fine-tuning
    (busca em tempo real)  (treina o modelo)
```

### Deployment: Onde Rodar o Modelo

```
OPCAO 1: Cloud API (OpenAI, Anthropic, Google)
  Pro: Facil, rapido, sempre atualizado
  Con: Custo por token, dados saem da sua rede
  Quando: Prototipo, MVP, dados nao-sensiveis

OPCAO 2: Self-hosted (vLLM, Ollama, TGI)
  Pro: Controle total, dados ficam com voce
  Con: Precisa de GPU, manutencao
  Quando: Dados sensiveis, alta escala, regulamentacao

OPCAO 3: Edge (dispositivo local)
  Pro: Latencia zero, funciona offline
  Con: Modelos menores, hardware limitado
  Quando: IoT, tempo real, privacidade extrema
```

---

## Lab 1: Comparando Modelos para Agentes

**Objetivo:** Medir empiricamente qual modelo e melhor para diferentes tarefas agente.
Voce vai criar um "benchmark de agente" simples.

### Arquivo: `labs/lab_01_benchmark_modelos.py`

```python
"""
LAB 1: Benchmark de Modelos para Agentes
=========================================
Objetivo: Descobrir qual modelo e melhor para qual tipo de tarefa.

Feynman diria: "Nao acredite em ninguem. Meça voce mesmo."
"""

import time
import json
from typing import Callable
from dataclasses import dataclass, field

# Voce pode trocar por qualquer provider
from langchain_openai import ChatOpenAI
from langchain_core.messages import HumanMessage, SystemMessage

@dataclass
class BenchmarkResult:
    modelo: str
    tarefa: str
    tempo_ms: float
    resposta: str
    correto: bool
    custo_estimado: float = 0.0

# ========================================
# DEFINICAO DAS TAREFAS DE BENCHMARK
# ========================================

TAREFAS = [
    {
        "nome": "classificacao_simples",
        "descricao": "Classificar sentimento de texto",
        "prompt": "Classifique o sentimento como 'positivo', 'negativo' ou 'neutro'. "
                  "Responda APENAS com a classificacao.\n\nTexto: 'Esse produto e horrivel, "
                  "nunca mais compro!'",
        "resposta_esperada": "negativo",
        "tipo": "simples"
    },
    {
        "nome": "tool_selection",
        "descricao": "Escolher a ferramenta correta",
        "prompt": """Voce tem 3 ferramentas disponiveis:
1. calculadora(expressao) - para calculos matematicos
2. buscar_clima(cidade) - para informacoes de clima
3. buscar_noticias(tema) - para noticias recentes

O usuario perguntou: "Vai chover amanha em Curitiba?"

Qual ferramenta voce usaria? Responda APENAS com o nome da ferramenta.""",
        "resposta_esperada": "buscar_clima",
        "tipo": "tool_selection"
    },
    {
        "nome": "raciocinio_cadeia",
        "descricao": "Raciocinio em multiplos passos",
        "prompt": """Um cliente quer um emprestimo de R$50.000.
- Renda mensal: R$8.000
- Dividas atuais: R$2.000/mes
- Score de credito: 720

Regras:
- Parcela maxima: 30% da renda liquida (renda - dividas)
- Score minimo: 650
- Taxa de juros: 1.5% ao mes

Calcule: qual o valor maximo da parcela que ele pode pagar?
Responda APENAS com o valor numerico em reais.""",
        "resposta_esperada": "1800",
        "tipo": "raciocinio"
    },
    {
        "nome": "instrucao_complexa",
        "descricao": "Seguir instrucoes complexas com restricoes",
        "prompt": """Voce e um agente de compliance. Analise esta transacao:

Transacao: Transferencia de R$150.000 para conta no exterior
Cliente: Pessoa fisica, renda declarada R$10.000/mes

Regras de compliance:
1. Transacoes acima de R$100.000 precisam de aprovacao gerencial
2. Transferencias internacionais precisam de justificativa documentada
3. Se o valor > 15x a renda mensal, e considerado suspeito

Responda em JSON com o formato:
{"aprovado": bool, "motivos": [lista de strings], "acao": "aprovar/rejeitar/escalar"}""",
        "resposta_esperada": "escalar",  # Verificaremos se contem "escalar"
        "tipo": "compliance"
    }
]

def avaliar_resposta(resposta: str, esperado: str, tipo: str) -> bool:
    """Avalia se a resposta do modelo esta correta."""
    resposta_lower = resposta.lower().strip()
    esperado_lower = esperado.lower().strip()

    if tipo == "simples":
        return esperado_lower in resposta_lower
    elif tipo == "tool_selection":
        return esperado_lower in resposta_lower
    elif tipo == "raciocinio":
        # Aceita se o numero aparece na resposta
        return esperado_lower in resposta_lower.replace(".", "").replace(",", "")
    elif tipo == "compliance":
        return esperado_lower in resposta_lower
    return False

def benchmark_modelo(modelo_nome: str, modelo) -> list[BenchmarkResult]:
    """Roda todas as tarefas em um modelo e retorna resultados."""
    resultados = []

    for tarefa in TAREFAS:
        inicio = time.time()

        messages = [
            SystemMessage(content="Voce e um agente de IA preciso e conciso."),
            HumanMessage(content=tarefa["prompt"])
        ]

        try:
            resposta = modelo.invoke(messages)
            tempo = (time.time() - inicio) * 1000  # ms

            correto = avaliar_resposta(
                resposta.content,
                tarefa["resposta_esperada"],
                tarefa["tipo"]
            )

            resultado = BenchmarkResult(
                modelo=modelo_nome,
                tarefa=tarefa["nome"],
                tempo_ms=round(tempo, 2),
                resposta=resposta.content[:200],
                correto=correto
            )
        except Exception as e:
            resultado = BenchmarkResult(
                modelo=modelo_nome,
                tarefa=tarefa["nome"],
                tempo_ms=0,
                resposta=f"ERRO: {str(e)}",
                correto=False
            )

        resultados.append(resultado)
    return resultados

def imprimir_resultados(todos_resultados: dict[str, list[BenchmarkResult]]):
    """Imprime uma tabela comparativa bonita."""
    print("\n" + "=" * 80)
    print("  RESULTADO DO BENCHMARK DE MODELOS PARA AGENTES")
    print("=" * 80)

    # Header
    modelos = list(todos_resultados.keys())
    print(f"\n{'Tarefa':<25}", end="")
    for m in modelos:
        print(f"| {m:<25}", end="")
    print()
    print("-" * (25 + 27 * len(modelos)))

    # Resultados por tarefa
    for tarefa in TAREFAS:
        print(f"{tarefa['nome']:<25}", end="")
        for modelo in modelos:
            resultados = todos_resultados[modelo]
            r = next(r for r in resultados if r.tarefa == tarefa["nome"])
            status = "OK" if r.correto else "FAIL"
            print(f"| {status} ({r.tempo_ms:>6.0f}ms)         ", end="")
        print()

    # Score total
    print("-" * (25 + 27 * len(modelos)))
    print(f"{'SCORE TOTAL':<25}", end="")
    for modelo in modelos:
        resultados = todos_resultados[modelo]
        score = sum(1 for r in resultados if r.correto)
        total = len(resultados)
        print(f"| {score}/{total}                      ", end="")
    print()

if __name__ == "__main__":
    print("Iniciando benchmark de modelos para agentes...")
    print("Isso pode levar alguns minutos.\n")

    # Configure os modelos que voce quer testar
    modelos = {
        "gpt-4o-mini": ChatOpenAI(model="gpt-4o-mini", temperature=0),
        "gpt-4o": ChatOpenAI(model="gpt-4o", temperature=0),
        # Descomente para testar outros:
        # "claude-sonnet": ChatAnthropic(model="claude-sonnet-4-20250514"),
        # "gemini-pro": ChatGoogleGenerativeAI(model="gemini-1.5-pro"),
    }

    todos_resultados = {}
    for nome, modelo in modelos.items():
        print(f"Testando {nome}...")
        todos_resultados[nome] = benchmark_modelo(nome, modelo)

    imprimir_resultados(todos_resultados)

    print("\n--- CONCLUSAO ---")
    print("O melhor modelo para agentes e aquele que:")
    print("1. Acerta TODAS as tarefas de tool_selection")
    print("2. Segue instrucoes complexas (compliance)")
    print("3. Tem latencia aceitavel para sua aplicacao")
    print("4. Cabe no seu orcamento")
```

---

## Lab 1B: RAG - Dando Memoria Especializada ao Agente

**Objetivo:** Seu agente precisa responder perguntas sobre politicas internas de uma empresa.
Ele nao foi treinado com esses dados. Solucao: RAG (Retrieval-Augmented Generation).

### Arquivo: `labs/lab_01b_rag_basico.py`

```python
"""
LAB 1B: RAG Basico - Dando Conhecimento Especializado ao Agente
================================================================

Analogia Feynman: RAG e como dar uma "cola" para o agente.
Em vez de decorar todas as respostas, ele consulta um livro
antes de responder. Igual voce faz numa prova com consulta.

SEM RAG: "Qual a politica de reembolso?" -> "Nao sei, invento algo"
COM RAG: "Qual a politica de reembolso?" -> *consulta documento* -> "Ate R$500 sem aprovacao"
"""

from langchain_openai import ChatOpenAI, OpenAIEmbeddings
from langchain_community.vectorstores import FAISS
from langchain.text_splitter import RecursiveCharacterTextSplitter
from langchain.chains import RetrievalQA
from langchain_core.documents import Document

# ========================================
# PASSO 1: Criar a "base de conhecimento"
# ========================================

# Simula documentos de politica interna de uma empresa
DOCUMENTOS_POLITICA = [
    """POLITICA DE EMPRESTIMOS - SECAO 1: ELEGIBILIDADE
    Para ser elegivel a um emprestimo pessoal, o cliente deve:
    - Ter idade minima de 21 anos
    - Possuir renda comprovada minima de R$3.000 mensais
    - Ter score de credito acima de 600 pontos
    - Nao possuir restricoes no CPF nos ultimos 12 meses
    - Ter vinculo empregaticio ha pelo menos 6 meses OU ser autonomo
      com comprovacao de renda dos ultimos 24 meses""",

    """POLITICA DE EMPRESTIMOS - SECAO 2: LIMITES E TAXAS
    Os limites de emprestimo sao calculados conforme a renda:
    - Renda ate R$5.000: limite maximo de R$25.000, taxa de 2.1% ao mes
    - Renda de R$5.001 a R$10.000: limite maximo de R$75.000, taxa de 1.8% ao mes
    - Renda de R$10.001 a R$20.000: limite maximo de R$150.000, taxa de 1.5% ao mes
    - Renda acima de R$20.000: limite maximo de R$300.000, taxa de 1.2% ao mes
    O prazo maximo e de 60 meses para qualquer faixa de renda.""",

    """POLITICA DE EMPRESTIMOS - SECAO 3: DOCUMENTACAO
    Documentos obrigatorios para solicitacao:
    - RG e CPF (originais)
    - Comprovante de residencia dos ultimos 3 meses
    - Holerite ou declaracao de imposto de renda
    - Extrato bancario dos ultimos 3 meses
    Para valores acima de R$100.000, e necessario tambem:
    - Declaracao de bens
    - Certidao negativa de debitos federais""",

    """POLITICA DE EMPRESTIMOS - SECAO 4: COMPLIANCE E ANTI-FRAUDE
    Todas as solicitacoes passam por verificacao automatica:
    - Checagem de PEP (Pessoa Exposta Politicamente)
    - Verificacao em listas de sancoes internacionais
    - Analise de compatibilidade renda x valor solicitado
    - Deteccao de documentos adulterados via IA
    Casos suspeitos sao encaminhados para analise manual do comite.
    O prazo de analise manual e de ate 5 dias uteis.""",
]

def criar_base_conhecimento():
    """Cria o vector store com os documentos."""
    docs = [Document(page_content=texto) for texto in DOCUMENTOS_POLITICA]

    # Divide em chunks menores para busca mais precisa
    splitter = RecursiveCharacterTextSplitter(
        chunk_size=500,
        chunk_overlap=50,
        separators=["\n\n", "\n", ". ", " "]
    )
    chunks = splitter.split_documents(docs)

    print(f"Documentos originais: {len(docs)}")
    print(f"Chunks apos split: {len(chunks)}")

    # Cria embeddings e indexa
    embeddings = OpenAIEmbeddings()
    vectorstore = FAISS.from_documents(chunks, embeddings)

    return vectorstore

# ========================================
# PASSO 2: Criar o agente com RAG
# ========================================

def criar_agente_rag(vectorstore):
    """Cria um agente que consulta a base antes de responder."""
    llm = ChatOpenAI(model="gpt-4o-mini", temperature=0)

    qa_chain = RetrievalQA.from_chain_type(
        llm=llm,
        chain_type="stuff",  # Coloca todos os docs relevantes no prompt
        retriever=vectorstore.as_retriever(
            search_kwargs={"k": 3}  # Busca os 3 chunks mais relevantes
        ),
        return_source_documents=True,
    )

    return qa_chain

# ========================================
# PASSO 3: Testar!
# ========================================

if __name__ == "__main__":
    print("=" * 60)
    print("  AGENTE COM RAG - CONSULTOR DE POLITICAS")
    print("=" * 60)

    # Criar base de conhecimento
    print("\nCriando base de conhecimento...")
    vectorstore = criar_base_conhecimento()

    # Criar agente
    print("Criando agente RAG...")
    agente = criar_agente_rag(vectorstore)

    # Perguntas de teste
    perguntas = [
        "Qual a renda minima para conseguir um emprestimo?",
        "Tenho renda de R$8.000. Qual meu limite e qual a taxa?",
        "Quais documentos preciso para um emprestimo de R$120.000?",
        "O que acontece se minha solicitacao for considerada suspeita?",
        "Posso pegar um emprestimo se sou autonomo?",
    ]

    for pergunta in perguntas:
        print(f"\n{'='*60}")
        print(f"PERGUNTA: {pergunta}")
        print(f"{'='*60}")

        resultado = agente.invoke({"query": pergunta})

        print(f"\nRESPOSTA: {resultado['result']}")
        print(f"\nFONTES CONSULTADAS:")
        for i, doc in enumerate(resultado['source_documents'][:2]):
            print(f"  [{i+1}] {doc.page_content[:100]}...")

    print("\n" + "=" * 60)
    print("OBSERVE: O agente NUNCA inventa informacoes!")
    print("Ele sempre consulta os documentos antes de responder.")
    print("Isso e RAG: Retrieval-Augmented Generation.")
    print("=" * 60)
```

---

## Desafio 1: Agente Multi-Modelo

> "Crie um agente que usa modelos diferentes para tarefas diferentes:
> - Modelo barato para classificacao inicial
> - Modelo medio para analise
> - Modelo caro so para decisoes criticas"

### Arquivo: `exercicios/desafio_01_multi_modelo.py`

```python
"""
DESAFIO 1: Agente Router Multi-Modelo
======================================
Crie um sistema que roteia perguntas para modelos diferentes
baseado na complexidade da tarefa.

Isso e um padrao REAL usado em producao para otimizar custos.
Empresas economizam ate 80% do custo de LLM com esse pattern.
"""

# TODO: Implemente um router que:
# 1. Analisa a complexidade da pergunta (use um modelo barato para isso)
# 2. Roteia para o modelo adequado:
#    - Simples -> gpt-4o-mini (classificacao, FAQ)
#    - Medio   -> gpt-4o (analise, raciocinio)
#    - Complexo -> gpt-4o com chain-of-thought (decisoes criticas)
# 3. Retorna a resposta + qual modelo foi usado + custo estimado

# BONUS: Adicione fallback - se o modelo principal falhar, tente o proximo
```

---

## Reflexao da Fase 1

> "Se alguem te perguntar 'qual modelo devo usar pro meu agente?',
> qual seria sua resposta em uma frase?"

Boa resposta: *"Depende da tarefa: comece com o mais barato que funciona,
meça a qualidade, e escale so se necessario."*

---

## Conexao com o Livro

| Topico desta fase | Capitulo do livro |
|---|---|
| Criterios de selecao de LLM | Cap. 2 - Model selection: choosing the right foundation |
| Function calling | Cap. 2 - Native support for tool use |
| Deployment | Cap. 2 - Deployment and performance optimization |
| RAG para agentes | Cap. 3 - Contextual enhancement with RAG |
| Fine-tuning vs RAG | Cap. 3 - The spectrum of tuning |
| AgentOps | Cap. 2 - AgentOps: managing LLMs |

---

**Proximo:** [Fase 2 - A Anatomia](../fase-02-a-anatomia/README.md) - Construindo um agente completo com corpo, sentidos e memoria
