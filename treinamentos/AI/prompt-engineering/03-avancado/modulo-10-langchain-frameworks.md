# Modulo 10 - LangChain e Frameworks

> **Nivel**: Avancado
> **Tema**: Templates, LCEL, output parsers, function calling
> **Metodo**: Feynman (30% teoria, 70% pratica)
> **Referencia**: Cap. 10 - "Prompt Engineering for Generative AI" (Phoenix & Taylor)

---

## Teoria (30%)

### O que e LangChain e por que existe?

No modulo anterior voce encadeou prompts manualmente - copiando e colando saidas. Funcionou, mas e lento e propenso a erros. **LangChain e um framework que automatiza esse processo.**

> **Analogia Feynman**: LangChain e como LEGO para IA. Cada peca (prompt, modelo, parser) se encaixa perfeitamente em outras pecas. Voce nao precisa construir tudo do zero - pega as pecas prontas e monta o que quiser.

**LangChain resolve 3 problemas:**
1. **Padronizacao** - interface unica para diferentes modelos (OpenAI, Anthropic, Llama)
2. **Composicao** - facilita encadear prompts, modelos e ferramentas
3. **Reutilizacao** - componentes sao modulares e reutilizaveis

### Chat Models vs Completion Models

| Aspecto | Completion Models | Chat Models |
|---------|------------------|-------------|
| **Input** | Texto puro (string) | Lista de mensagens (system, user, assistant) |
| **Exemplos** | text-davinci-003 (descontinuado) | GPT-4, Claude, Gemini |
| **Uso** | Completar texto | Conversar, seguir instrucoes |
| **Status** | Legado | Padrao atual |

```python
# Completion Model (legado)
llm("Complete este texto: Era uma vez...")

# Chat Model (atual)
chat([
    SystemMessage("Voce e um contador de historias"),
    HumanMessage("Conte uma historia sobre um dragao")
])
```

> **Importante**: Hoje, quase tudo usa Chat Models. Completion models estao sendo descontinuados.

### Streaming

Streaming permite receber a resposta **token por token**, em vez de esperar a resposta inteira. Essencial para aplicacoes com interface de usuario.

```python
# Sem streaming: espera 10 segundos, recebe tudo de uma vez
response = chat.invoke("Conte uma historia longa")

# Com streaming: recebe palavra por palavra
for chunk in chat.stream("Conte uma historia longa"):
    print(chunk.content, end="")  # aparece progressivamente
```

### Prompt Templates

Templates sao prompts com **variaveis** que podem ser preenchidas programaticamente. Em vez de reescrever o prompt inteiro, voce muda so as variaveis.

```python
from langchain.prompts import ChatPromptTemplate

template = ChatPromptTemplate.from_messages([
    ("system", "Voce e um especialista em {area}."),
    ("human", "Explique {conceito} em {nivel} de complexidade.")
])

# Preencher variaveis
prompt = template.format_messages(
    area="fisica quantica",
    conceito="superposicao",
    nivel="iniciante"
)
```

> **Analogia**: Um template e como um formulario pre-preenchido. A estrutura ja esta pronta, voce so preenche os campos em branco.

### LCEL - LangChain Expression Language

LCEL e a forma moderna de criar cadeias no LangChain. Usa o operador `|` (pipe) para conectar componentes, similar ao pipe do Linux.

```python
# Cadeia simples: prompt → modelo → parser
chain = prompt_template | chat_model | output_parser

# Executar
result = chain.invoke({"area": "culinaria", "conceito": "emulsificacao"})
```

**O fluxo:**
```
Input (dict) → [Prompt Template] → [Chat Model] → [Output Parser] → Output (formatado)
```

Cada componente recebe a saida do anterior e passa para o proximo. E o prompt chaining do Modulo 09, mas automatizado.

### Output Parsers

Output parsers transformam a saida de texto livre do LLM em **dados estruturados** (JSON, listas, objetos Python).

```python
from langchain.output_parsers import PydanticOutputParser
from pydantic import BaseModel, Field

class Produto(BaseModel):
    nome: str = Field(description="Nome do produto")
    preco: float = Field(description="Preco em reais")
    categoria: str = Field(description="Categoria do produto")

parser = PydanticOutputParser(pydantic_object=Produto)

# O parser gera instrucoes de formato automaticamente
print(parser.get_format_instructions())
# "Retorne um JSON com os campos: nome (string), preco (float)..."
```

### Function Calling (OpenAI)

Function calling permite que o modelo **chame funcoes do seu codigo** quando necessario. O modelo nao executa a funcao - ele indica qual funcao chamar e com quais parametros.

```python
# Definir funcoes disponiveis
tools = [
    {
        "type": "function",
        "function": {
            "name": "get_weather",
            "description": "Obter a previsao do tempo para uma cidade",
            "parameters": {
                "type": "object",
                "properties": {
                    "city": {"type": "string", "description": "Nome da cidade"},
                    "unit": {"type": "string", "enum": ["celsius", "fahrenheit"]}
                },
                "required": ["city"]
            }
        }
    }
]

# O modelo decide quando chamar
# User: "Qual o tempo em Sao Paulo?"
# Model: function_call(name="get_weather", arguments={"city": "Sao Paulo", "unit": "celsius"})
```

**Parallel function calling**: Modelos mais recentes podem chamar **multiplas funcoes de uma vez**:

```
User: "Qual o tempo em Sao Paulo e no Rio?"
Model: [
    function_call("get_weather", {"city": "Sao Paulo"}),
    function_call("get_weather", {"city": "Rio de Janeiro"})
]
```

### Data Connection

LangChain oferece ferramentas para conectar LLMs a dados externos:

| Componente | Funcao | Exemplo |
|-----------|--------|---------|
| **Document Loaders** | Carregar dados de diversas fontes | PDF, CSV, websites, bancos de dados |
| **Text Splitters** | Dividir documentos grandes em pedacos | RecursiveCharacterTextSplitter |
| **Embeddings** | Converter texto em vetores numericos | OpenAIEmbeddings |
| **Vector Stores** | Armazenar e buscar vetores | FAISS, Pinecone, Chroma |

```python
from langchain.document_loaders import PyPDFLoader
from langchain.text_splitter import RecursiveCharacterTextSplitter

# Carregar PDF
loader = PyPDFLoader("relatorio.pdf")
pages = loader.load()

# Dividir em chunks
splitter = RecursiveCharacterTextSplitter(
    chunk_size=1000,     # tamanho de cada pedaco
    chunk_overlap=200    # sobreposicao entre pedacos
)
chunks = splitter.split_documents(pages)
```

### Few-Shot Prompt Templates

Templates que incluem exemplos dinamicos. Os exemplos podem ser selecionados automaticamente com base na similaridade com a pergunta do usuario.

```python
from langchain.prompts import FewShotChatMessagePromptTemplate

examples = [
    {"input": "feliz", "output": "triste"},
    {"input": "alto", "output": "baixo"},
    {"input": "rapido", "output": "lento"},
]

# Selecionar exemplos mais relevantes automaticamente
example_selector = SemanticSimilarityExampleSelector.from_examples(
    examples, embeddings, vectorstore, k=2
)
```

### Salvar e Carregar Prompts

Prompts podem ser salvos em arquivos (JSON/YAML) e carregados depois. Util para versionamento e compartilhamento.

```python
# Salvar
prompt.save("meu_prompt.json")

# Carregar
from langchain.prompts import load_prompt
prompt = load_prompt("meu_prompt.json")
```

### Query Planning

Para perguntas complexas que precisam de dados de multiplas fontes, query planning decompoe a pergunta em sub-queries.

```
Pergunta: "Compare o faturamento do Q1 2024 com Q1 2023 e liste os top 3 produtos"

Sub-queries planejadas:
  1. "Qual foi o faturamento do Q1 2024?"
  2. "Qual foi o faturamento do Q1 2023?"
  3. "Quais os top 3 produtos por faturamento em cada periodo?"
  4. "Compare os resultados"
```

---

## Pratica (70%)

> **IMPORTANTE: Alternativas Gratuitas a OpenAI API**
>
> Os exercicios deste modulo usam `langchain-openai` como exemplo, mas voce **NAO precisa pagar** pela API da OpenAI. Existem alternativas 100% gratuitas:
>
> | Alternativa | O que e | Como usar |
> |------------|---------|-----------|
> | **Google AI Studio** | API gratuita do Gemini (generosa) | `pip install langchain-google-genai` |
> | **Ollama** | Modelos locais (Llama 3, Mistral, Phi) | `pip install langchain-ollama` + `ollama pull llama3` |
> | **Hugging Face Inference API** | Free tier com modelos open source | `pip install langchain-huggingface` |
> | **Groq** | Free tier com Llama 3 (muito rapido) | `pip install langchain-groq` |
>
> **Adaptacao para Google AI Studio (recomendada como alternativa primaria):**
>
> ```python
> # Em vez de:
> # from langchain_openai import ChatOpenAI
> # chat = ChatOpenAI(model="gpt-4o-mini", temperature=0.7)
>
> # Use:
> from langchain_google_genai import ChatGoogleGenerativeAI
> chat = ChatGoogleGenerativeAI(
>     model="gemini-2.0-flash",
>     temperature=0.7,
>     google_api_key="SUA_CHAVE_AQUI"  # Obtenha gratis em https://aistudio.google.com/apikey
> )
>
> # Para Ollama (100% local, sem API key):
> # from langchain_ollama import ChatOllama
> # chat = ChatOllama(model="llama3")
>
> # Para Groq (free tier):
> # from langchain_groq import ChatGroq
> # chat = ChatGroq(model="llama-3.3-70b-versatile", api_key="SUA_CHAVE_GROQ")
> ```
>
> Todo o restante do codigo (templates, chains, parsers) funciona **exatamente igual** independente do provider.

> **Nota sobre versoes de bibliotecas:**
> Para garantir compatibilidade com os exercicios, use versoes aproximadas:
> ```
> langchain>=0.3.0
> langchain-openai>=0.2.0   # ou langchain-google-genai>=2.0.0
> langchain-community>=0.3.0
> langchain-core>=0.3.0
> python-dotenv>=1.0.0
> pydantic>=2.0.0
> faiss-cpu>=1.7.4
> ```

### Exercicio 1 - Setup e Primeira Chamada

**Objetivo**: Configurar o LangChain e fazer sua primeira chamada a um chat model.

**Setup do ambiente:**

```bash
# Criar ambiente virtual
python -m venv langchain-env
source langchain-env/bin/activate  # Linux/Mac
# langchain-env\Scripts\activate   # Windows

# Instalar dependencias
pip install langchain langchain-openai langchain-community python-dotenv
```

**Codigo - primeira chamada:**

```python
"""
Exercicio 1: Setup do LangChain e primeira chamada a um chat model.
"""
import os
from dotenv import load_dotenv
from langchain_openai import ChatOpenAI
from langchain.schema import HumanMessage, SystemMessage

# Carregar variavel de ambiente
load_dotenv()

# Inicializar o modelo
chat = ChatOpenAI(
    model="gpt-4o-mini",           # modelo a usar
    temperature=0.7,                # criatividade (0 = preciso, 1 = criativo)
    api_key=os.getenv("OPENAI_API_KEY")
)

# Chamada simples
messages = [
    SystemMessage(content="Voce e um assistente que responde em portugues de forma concisa."),
    HumanMessage(content="O que e LangChain em 2 frases?")
]

response = chat.invoke(messages)
print(response.content)

# Teste streaming
print("\n--- Streaming ---")
for chunk in chat.stream(messages):
    print(chunk.content, end="", flush=True)
print()
```

**Tarefas:**
1. Execute o codigo e observe a diferenca entre `invoke` e `stream`
2. Mude a `temperature` para 0 e 1 - compare as respostas
3. Troque o `SystemMessage` e observe como o comportamento muda
4. Tente usar um modelo diferente (ex: `gpt-4o`)

---

### Exercicio 2 - Prompt Templates com Variaveis

**Objetivo**: Criar um gerador de descricoes de produtos usando templates.

```python
"""
Exercicio 2: Prompt templates para gerador de descricoes de produtos.
"""
from langchain_openai import ChatOpenAI
from langchain.prompts import ChatPromptTemplate

chat = ChatOpenAI(model="gpt-4o-mini", temperature=0.7)

# Template com variaveis
template = ChatPromptTemplate.from_messages([
    ("system", """Voce e um copywriter especializado em {segmento}.
Seu tom e {tom} e voce escreve para o publico {publico}.
Sempre inclua um call-to-action no final."""),

    ("human", """Crie uma descricao de produto para:
Produto: {nome_produto}
Caracteristicas principais: {caracteristicas}
Preco: R$ {preco}
Diferencial: {diferencial}

A descricao deve ter no maximo {max_palavras} palavras.""")
])

# Gerar descricao para diferentes produtos
produto_1 = template.format_messages(
    segmento="tecnologia",
    tom="informal e entusiasmado",
    publico="jovens de 18-25 anos",
    nome_produto="FitBand Pro X",
    caracteristicas="monitoramento cardiaco, GPS, resistente a agua",
    preco="299,90",
    diferencial="bateria que dura 15 dias",
    max_palavras="100"
)

produto_2 = template.format_messages(
    segmento="gastronomia gourmet",
    tom="sofisticado e elegante",
    publico="chefs e entusiastas de culinaria",
    nome_produto="Faca Chef Artesanal Damasco",
    caracteristicas="aco damasco 67 camadas, cabo de madeira nobre, 20cm",
    preco="1.890,00",
    diferencial="forjada a mao por mestre cuteleiro japones",
    max_palavras="100"
)

# Gerar
print("=== PRODUTO 1 ===")
print(chat.invoke(produto_1).content)
print("\n=== PRODUTO 2 ===")
print(chat.invoke(produto_2).content)
```

**Tarefas:**
1. Crie descricoes para 3 produtos de segmentos completamente diferentes
2. Adicione uma variavel `idioma` ao template e gere em PT e EN
3. Crie um template que gere descricoes em formato de bullet points
4. Teste o que acontece quando voce passa valores vazios para as variaveis

---

### Exercicio 3 - LCEL Chain: Prompt + Model + Parser

**Objetivo**: Construir sua primeira cadeia LCEL completa.

```python
"""
Exercicio 3: Cadeia LCEL - prompt → modelo → output parser.
"""
from langchain_openai import ChatOpenAI
from langchain.prompts import ChatPromptTemplate
from langchain_core.output_parsers import StrOutputParser

chat = ChatOpenAI(model="gpt-4o-mini", temperature=0.5)

# ===== Cadeia 1: Simples =====
# Gerar uma piada sobre um tema
joke_chain = (
    ChatPromptTemplate.from_template(
        "Conte uma piada curta sobre {tema} em portugues. Apenas a piada, nada mais."
    )
    | chat
    | StrOutputParser()
)

# Executar
result = joke_chain.invoke({"tema": "programadores"})
print("Piada:", result)
print(type(result))  # <class 'str'> - ja parseado!

# ===== Cadeia 2: Encadeada (chain de chains) =====
# Passo 1: Gerar piada
# Passo 2: Explicar por que e engracada

explain_chain = (
    ChatPromptTemplate.from_template(
        "Explique por que esta piada e engracada (ou nao):\n\n\"{piada}\"\n\n"
        "Analise o humor em 2-3 frases."
    )
    | chat
    | StrOutputParser()
)

# Cadeia completa
piada = joke_chain.invoke({"tema": "inteligencia artificial"})
print("\nPiada:", piada)

explicacao = explain_chain.invoke({"piada": piada})
print("Explicacao:", explicacao)

# ===== Cadeia 3: Com RunnablePassthrough =====
from langchain_core.runnables import RunnablePassthrough, RunnableLambda

# Funcao auxiliar
def format_output(text):
    return f"\n{'='*50}\n{text}\n{'='*50}"

formatted_chain = (
    ChatPromptTemplate.from_template("Resuma em 1 frase: {texto}")
    | chat
    | StrOutputParser()
    | RunnableLambda(format_output)
)

result = formatted_chain.invoke({
    "texto": "LangChain e um framework de codigo aberto para construir aplicacoes "
             "com modelos de linguagem. Ele permite encadear chamadas a LLMs, "
             "conectar a fontes de dados externas e criar agentes autonomos."
})
print(result)
```

**Tarefas:**
1. Crie uma cadeia de 3 passos: gerar titulo → gerar introducao → gerar conclusao
2. Use `RunnableLambda` para adicionar um passo de pos-processamento (ex: contar palavras)
3. Tente encadear mais de 5 passos e observe se a qualidade se mantem
4. Experimente com `chain.batch([{"tema": "gatos"}, {"tema": "caes"}])` para processar em lote

---

### Exercicio 4 - Output Parsers para JSON Estruturado

**Objetivo**: Obter respostas do LLM em formato JSON estruturado e validado.

```python
"""
Exercicio 4: Output parsers para dados estruturados.
"""
from langchain_openai import ChatOpenAI
from langchain.prompts import ChatPromptTemplate
from langchain.output_parsers import PydanticOutputParser
from pydantic import BaseModel, Field
from typing import List, Optional

chat = ChatOpenAI(model="gpt-4o-mini", temperature=0.3)

# ===== Definir a estrutura de dados =====
class ReviewAnalysis(BaseModel):
    """Analise de uma avaliacao de produto."""
    sentimento: str = Field(description="positivo, negativo ou neutro")
    nota: int = Field(description="Nota de 1 a 5", ge=1, le=5)
    pontos_positivos: List[str] = Field(description="Lista de pontos positivos mencionados")
    pontos_negativos: List[str] = Field(description="Lista de pontos negativos mencionados")
    resumo: str = Field(description="Resumo da avaliacao em 1 frase")
    recomenda: bool = Field(description="Se o cliente recomendaria o produto")

# Criar parser
parser = PydanticOutputParser(pydantic_object=ReviewAnalysis)

# Template com instrucoes de formato
template = ChatPromptTemplate.from_messages([
    ("system", "Voce e um analista de avaliacoes de produtos. "
               "Analise a avaliacao e retorne dados estruturados.\n\n"
               "{format_instructions}"),
    ("human", "Analise esta avaliacao:\n\n{review}")
])

# Cadeia LCEL
analysis_chain = template | chat | parser

# Testar com avaliacoes reais
reviews = [
    """Comprei o notebook ha 2 meses e estou adorando! A tela e incrivel,
    a bateria dura o dia inteiro e o teclado e muito confortavel. So achei
    que poderia ter mais portas USB. No geral, excelente custo-beneficio.
    Recomendo muito!""",

    """Pessima experiencia. O produto chegou com defeito, o atendimento
    demorou 3 semanas para responder e a devolucao foi um pesadelo.
    O unico ponto positivo e que o design e bonito. Nao recomendo
    para ninguem.""",

    """O produto e ok. Faz o que promete, nada mais, nada menos.
    A qualidade e mediana e o preco e justo. Nao me surpreendeu
    nem me decepcionou. Compraria de novo se precisasse."""
]

for i, review in enumerate(reviews, 1):
    print(f"\n=== Avaliacao {i} ===")
    result = analysis_chain.invoke({
        "review": review,
        "format_instructions": parser.get_format_instructions()
    })
    print(f"Sentimento: {result.sentimento}")
    print(f"Nota: {result.nota}/5")
    print(f"Positivos: {result.pontos_positivos}")
    print(f"Negativos: {result.pontos_negativos}")
    print(f"Resumo: {result.resumo}")
    print(f"Recomenda: {'Sim' if result.recomenda else 'Nao'}")
```

**Tarefas:**
1. Crie um novo modelo Pydantic para analisar currículos (nome, habilidades, experiencia_anos, etc.)
2. Adicione validacao customizada (ex: nota deve ser entre 1 e 5)
3. Teste o que acontece quando a avaliacao e ambigua - o parser lida bem?
4. Crie um parser que retorna uma lista de objetos (ex: analisar 3 produtos de uma vez)

---

### Exercicio 5 - Document Loading e Text Splitting

**Objetivo**: Carregar documentos e dividi-los em chunks otimizados.

```python
"""
Exercicio 5: Carregar documentos e dividir em chunks.
"""
from langchain_community.document_loaders import (
    TextLoader,
    PyPDFLoader,
    CSVLoader,
    WebBaseLoader
)
from langchain.text_splitter import (
    RecursiveCharacterTextSplitter,
    CharacterTextSplitter
)

# ===== 1. Criar um documento de teste =====
sample_text = """
Capitulo 1: Introducao a Inteligencia Artificial

A inteligencia artificial (IA) e um campo da ciencia da computacao que se
dedica a criar sistemas capazes de realizar tarefas que normalmente requerem
inteligencia humana. Isso inclui aprendizado, raciocinio, percepcao e
compreensao de linguagem natural.

A historia da IA comeca na decada de 1950, quando Alan Turing propos o
famoso "Teste de Turing" para determinar se uma maquina pode exibir
comportamento inteligente indistinguivel de um ser humano.

Capitulo 2: Machine Learning

Machine Learning (ML) e um subcampo da IA que permite que sistemas aprendam
e melhorem a partir de experiencia sem serem explicitamente programados.
Existem tres tipos principais de aprendizado de maquina.

O aprendizado supervisionado usa dados rotulados para treinar modelos. O
aprendizado nao supervisionado encontra padroes em dados sem rotulos. O
aprendizado por reforco aprende atraves de tentativa e erro.

Capitulo 3: Deep Learning

Deep Learning e uma tecnica de ML baseada em redes neurais artificiais com
multiplas camadas. Essas redes, chamadas de deep neural networks, sao
inspiradas na estrutura do cerebro humano.

As aplicacoes de deep learning incluem reconhecimento de imagem,
processamento de linguagem natural, traducao automatica e veiculos autonomos.
"""

# Salvar arquivo de teste
with open("/tmp/sample_document.txt", "w") as f:
    f.write(sample_text)

# ===== 2. Carregar documento =====
loader = TextLoader("/tmp/sample_document.txt")
documents = loader.load()
print(f"Documentos carregados: {len(documents)}")
print(f"Tamanho total: {len(documents[0].page_content)} caracteres")

# ===== 3. Comparar diferentes text splitters =====

# Splitter 1: RecursiveCharacterTextSplitter (recomendado)
recursive_splitter = RecursiveCharacterTextSplitter(
    chunk_size=200,
    chunk_overlap=50,
    separators=["\n\n", "\n", ". ", " ", ""]
)
recursive_chunks = recursive_splitter.split_documents(documents)

# Splitter 2: CharacterTextSplitter (mais simples)
char_splitter = CharacterTextSplitter(
    chunk_size=200,
    chunk_overlap=50,
    separator="\n\n"
)
char_chunks = char_splitter.split_documents(documents)

# Comparar resultados
print(f"\n=== RecursiveCharacterTextSplitter ===")
print(f"Chunks gerados: {len(recursive_chunks)}")
for i, chunk in enumerate(recursive_chunks):
    print(f"\nChunk {i+1} ({len(chunk.page_content)} chars):")
    print(f"  '{chunk.page_content[:80]}...'")

print(f"\n=== CharacterTextSplitter ===")
print(f"Chunks gerados: {len(char_chunks)}")
for i, chunk in enumerate(char_chunks):
    print(f"\nChunk {i+1} ({len(chunk.page_content)} chars):")
    print(f"  '{chunk.page_content[:80]}...'")

# ===== 4. Experimentar com tamanhos diferentes =====
for chunk_size in [100, 300, 500]:
    splitter = RecursiveCharacterTextSplitter(
        chunk_size=chunk_size,
        chunk_overlap=int(chunk_size * 0.2)
    )
    chunks = splitter.split_documents(documents)
    print(f"\nChunk size {chunk_size}: {len(chunks)} chunks")
    print(f"  Media de chars por chunk: {sum(len(c.page_content) for c in chunks) / len(chunks):.0f}")
```

**Tarefas:**
1. Carregue um PDF real (seu curriculo, um artigo, etc.) e divida em chunks
2. Compare `RecursiveCharacterTextSplitter` vs `CharacterTextSplitter` - qual preserva melhor o contexto?
3. Experimente com `chunk_overlap` de 0, 50 e 200 - como afeta a qualidade?
4. Tente carregar uma pagina web com `WebBaseLoader` e processar o conteudo
5. Qual chunk_size funciona melhor para textos em portugues? Teste e documente.

---

### Exercicio 6 - Few-Shot Prompt Template com Selecao por Similaridade

**Objetivo**: Criar um few-shot prompt que seleciona os exemplos mais relevantes automaticamente.

```python
"""
Exercicio 6: Few-shot prompt template com selecao por similaridade.
"""
from langchain_openai import ChatOpenAI, OpenAIEmbeddings
from langchain.prompts import (
    ChatPromptTemplate,
    FewShotChatMessagePromptTemplate,
)
from langchain_core.example_selectors import SemanticSimilarityExampleSelector
from langchain_community.vectorstores import FAISS

chat = ChatOpenAI(model="gpt-4o-mini", temperature=0.3)
embeddings = OpenAIEmbeddings()

# ===== Base de exemplos =====
examples = [
    {
        "input": "O produto chegou quebrado e o atendimento foi horrivel",
        "classification": "NEGATIVO",
        "category": "reclamacao",
        "priority": "alta"
    },
    {
        "input": "Adorei o produto! Superou minhas expectativas, entrega rapida",
        "classification": "POSITIVO",
        "category": "elogio",
        "priority": "baixa"
    },
    {
        "input": "Quanto tempo demora a entrega para o interior de SP?",
        "classification": "NEUTRO",
        "category": "duvida_logistica",
        "priority": "media"
    },
    {
        "input": "Preciso trocar o tamanho da camiseta, como faco?",
        "classification": "NEUTRO",
        "category": "troca_devolucao",
        "priority": "media"
    },
    {
        "input": "Ja faz 20 dias e meu pedido nao chegou, vou processar!",
        "classification": "NEGATIVO",
        "category": "reclamacao",
        "priority": "critica"
    },
    {
        "input": "Voces tem desconto para compras acima de 10 unidades?",
        "classification": "NEUTRO",
        "category": "comercial",
        "priority": "media"
    },
    {
        "input": "Melhor loja online que ja comprei! Virei cliente fiel",
        "classification": "POSITIVO",
        "category": "elogio",
        "priority": "baixa"
    },
    {
        "input": "O produto parou de funcionar depois de 1 semana",
        "classification": "NEGATIVO",
        "category": "defeito",
        "priority": "alta"
    },
]

# ===== Seletor por similaridade =====
example_selector = SemanticSimilarityExampleSelector.from_examples(
    examples,
    embeddings,
    FAISS,
    k=3  # selecionar os 3 exemplos mais similares
)

# ===== Template do exemplo =====
example_template = ChatPromptTemplate.from_messages([
    ("human", "{input}"),
    ("ai", "Classificacao: {classification}\nCategoria: {category}\nPrioridade: {priority}")
])

# ===== Few-shot template =====
few_shot_template = FewShotChatMessagePromptTemplate(
    example_selector=example_selector,
    example_prompt=example_template,
)

# ===== Template final =====
final_template = ChatPromptTemplate.from_messages([
    ("system", "Voce e um classificador de mensagens de atendimento ao cliente. "
               "Classifique a mensagem do usuario seguindo o mesmo padrao dos exemplos."),
    few_shot_template,
    ("human", "{input}")
])

# ===== Testar =====
test_messages = [
    "Meu pedido veio com o produto errado, estou muito insatisfeito",
    "Voces fazem entrega no mesmo dia?",
    "Parabens pela qualidade do atendimento, nota 10!",
    "O ziper da mochila quebrou no segundo dia de uso"
]

for msg in test_messages:
    print(f"\nMensagem: '{msg}'")

    # Ver quais exemplos foram selecionados
    selected = example_selector.select_examples({"input": msg})
    print(f"Exemplos selecionados: {[ex['input'][:40] + '...' for ex in selected]}")

    # Classificar
    chain = final_template | chat
    result = chain.invoke({"input": msg})
    print(f"Resultado: {result.content}")
    print("-" * 60)
```

**Tarefas:**
1. Adicione mais 5 exemplos a base e observe se a selecao melhora
2. Mude `k=3` para `k=1` e `k=5` - como afeta a precisao?
3. Teste com mensagens ambiguas (ex: "O produto e bonito mas parou de funcionar")
4. Crie um few-shot para um dominio diferente (ex: classificacao de e-mails)

---

### Exercicio 7 - Function Calling: Weather e Calculator

**Objetivo**: Implementar function calling com duas ferramentas: clima e calculadora.

```python
"""
Exercicio 7: Function calling com ferramentas weather e calculator.
"""
import json
from langchain_openai import ChatOpenAI
from langchain_core.tools import tool

# ===== Definir ferramentas =====
@tool
def get_weather(city: str, unit: str = "celsius") -> str:
    """Obter a previsao do tempo para uma cidade.

    Args:
        city: Nome da cidade (ex: "Sao Paulo", "New York")
        unit: Unidade de temperatura - "celsius" ou "fahrenheit"
    """
    # Simulacao - em producao, chamaria uma API real
    weather_data = {
        "sao paulo": {"temp": 25, "condition": "parcialmente nublado", "humidity": 65},
        "rio de janeiro": {"temp": 32, "condition": "ensolarado", "humidity": 70},
        "curitiba": {"temp": 18, "condition": "chuvoso", "humidity": 80},
        "new york": {"temp": 15, "condition": "cloudy", "humidity": 55},
    }

    city_lower = city.lower()
    if city_lower in weather_data:
        data = weather_data[city_lower]
        temp = data["temp"]
        if unit == "fahrenheit":
            temp = temp * 9/5 + 32
        return json.dumps({
            "city": city,
            "temperature": f"{temp}{'F' if unit == 'fahrenheit' else 'C'}",
            "condition": data["condition"],
            "humidity": f"{data['humidity']}%"
        })
    return json.dumps({"error": f"Cidade '{city}' nao encontrada"})


@tool
def calculator(expression: str) -> str:
    """Calculadora que avalia expressoes matematicas.

    Args:
        expression: Expressao matematica para calcular (ex: "2 + 2", "sqrt(16)", "15 * 0.3")
    """
    import math
    try:
        # Contexto seguro para eval
        safe_dict = {
            "sqrt": math.sqrt,
            "pow": pow,
            "abs": abs,
            "round": round,
            "pi": math.pi,
            "e": math.e,
            "sin": math.sin,
            "cos": math.cos,
            "log": math.log,
        }
        result = eval(expression, {"__builtins__": {}}, safe_dict)
        return json.dumps({"expression": expression, "result": str(result)})
    except Exception as e:
        return json.dumps({"error": f"Erro ao calcular: {str(e)}"})


# ===== Configurar modelo com ferramentas =====
chat = ChatOpenAI(model="gpt-4o-mini", temperature=0)
chat_with_tools = chat.bind_tools([get_weather, calculator])

# ===== Funcao para executar o loop de tool calling =====
from langchain_core.messages import HumanMessage, ToolMessage

def run_agent(question: str):
    print(f"\nPergunta: {question}")
    print("-" * 50)

    messages = [HumanMessage(content=question)]
    response = chat_with_tools.invoke(messages)

    # Verificar se o modelo quer chamar ferramentas
    while response.tool_calls:
        messages.append(response)

        # Executar cada ferramenta solicitada
        for tool_call in response.tool_calls:
            tool_name = tool_call["name"]
            tool_args = tool_call["args"]
            print(f"  Chamando: {tool_name}({tool_args})")

            # Executar a ferramenta
            if tool_name == "get_weather":
                result = get_weather.invoke(tool_args)
            elif tool_name == "calculator":
                result = calculator.invoke(tool_args)
            else:
                result = json.dumps({"error": "Ferramenta desconhecida"})

            print(f"  Resultado: {result}")

            messages.append(ToolMessage(
                content=result,
                tool_call_id=tool_call["id"]
            ))

        # Obter resposta final
        response = chat_with_tools.invoke(messages)

    print(f"\nResposta final: {response.content}")
    return response.content


# ===== Testar =====
# Teste 1: Apenas clima
run_agent("Qual o tempo em Sao Paulo agora?")

# Teste 2: Apenas calculo
run_agent("Quanto e 15% de 1.350 reais?")

# Teste 3: Ambas as ferramentas (parallel function calling)
run_agent("Qual o tempo em SP e no Rio? E quanto e a media das duas temperaturas?")

# Teste 4: Sem ferramenta necessaria
run_agent("Qual a capital da Franca?")
```

**Tarefas:**
1. Adicione uma terceira ferramenta: `convert_currency(amount, from_currency, to_currency)`
2. Teste perguntas que exigem 2 chamadas de ferramenta sequenciais
3. O que acontece quando voce faz uma pergunta ambigua? O modelo escolhe a ferramenta certa?
4. Adicione tratamento de erro para quando a ferramenta falhar
5. Crie uma ferramenta que faz busca em uma lista de produtos (simule um banco de dados)

---

### Exercicio 8 - Feynman: Explique LangChain

**Objetivo**: Testar seu entendimento explicando LangChain de forma simples.

```
Explique LangChain para alguem que nunca programou usando a analogia de LEGO.

A explicacao deve cobrir:
1. O que sao as "pecas" de LEGO (componentes do LangChain)
2. Como voce "encaixa" as pecas (LCEL e pipes)
3. Por que e melhor usar pecas prontas do que construir do zero
4. O que sao as "instrucoes de montagem" (templates e chains)
5. O que sao as "pecas especiais" (tools e function calling)
6. Como voce pode desmontar e remontar de formas diferentes (modularidade)

Exemplos de pecas LEGO → componentes LangChain:
- Peca base (plataforma) → ?
- Peca de conexao → ?
- Peca decorativa → ?
- Motor (peca que faz coisas se moverem) → ?

Maximo: 250 palavras.

---

Explain LangChain to someone who has never coded using a LEGO analogy.

The explanation should cover:
1. What the LEGO "pieces" are (LangChain components)
2. How you "snap" pieces together (LCEL and pipes)
3. Why it's better to use ready-made pieces than build from scratch
4. What the "building instructions" are (templates and chains)
5. What the "special pieces" are (tools and function calling)
6. How you can disassemble and reassemble in different ways (modularity)

Maximum: 250 words.
```

**Desafio extra**: Apos receber a resposta, peca para o modelo criar um diagrama ASCII que represente visualmente a analogia.

---

## Checkpoint Feynman

Antes de avancar para o proximo modulo, responda SEM consultar o material:

1. **Qual a diferenca entre Chat Models e Completion Models?** Qual e o padrao atual e por que?
2. **O que e LCEL e como o operador pipe (|) funciona?** Descreva o fluxo de dados em uma cadeia prompt → modelo → parser.
3. **Para que servem Output Parsers e como eles transformam texto livre em dados estruturados?** De um exemplo pratico.
4. **O que e function calling e como o modelo decide quando chamar uma funcao?** O modelo executa a funcao ou apenas indica o que chamar?

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

---

## Resumo

- **LangChain** e um framework que padroniza, compoe e reutiliza componentes de IA - como LEGO para aplicacoes com LLMs.
- **Chat Models** (GPT-4, Claude, Gemini) recebem listas de mensagens e sao o padrao atual; Completion Models estao descontinuados.
- **Prompt Templates** permitem criar prompts com variaveis preenchidas programaticamente, garantindo consistencia.
- **LCEL** usa o operador `|` para conectar componentes em cadeia: `prompt | model | parser`.
- **Output Parsers** transformam texto livre em dados estruturados (JSON, objetos Pydantic) com validacao automatica.
- **Function Calling** permite ao modelo indicar qual funcao do seu codigo chamar e com quais parametros, sem executar diretamente.
- **Alternativas gratuitas** (Google AI Studio, Ollama, Groq) funcionam com LangChain trocando apenas o import e a inicializacao do modelo.

---

## Conexao com o Proximo Modulo

Voce aprendeu a usar LangChain para criar cadeias, templates e function calling. Mas e quando o LLM precisa de **informacoes que nao estao no treinamento dele**? No **Modulo 11 (RAG)**, voce vai aprender a conectar LLMs a dados externos - seus documentos, PDFs, bancos de dados - usando embeddings e vector stores.

> **Proximo**: Modulo 11 - RAG (Retrieval Augmented Generation)
