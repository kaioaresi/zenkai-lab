# Modulo 08 - Design de Interface de Tools / Tool Interface Design

> **Task Statement 2.1** | Dominio 2: Tool Design & MCP Integration (18% do exame)

---

## Pergunta Gatilho

Seu agente de suporte ao cliente tem duas tools: `get_customer` e `lookup_order`. Quando o usuario pergunta "check order #12345 status", o agente chama `get_customer` em vez de `lookup_order`. Voce verifica e ambas as descricoes dizem apenas "Retrieves [entity] information." O que voce corrige primeiro?

---

## Analogia Feynman

Imagine que voce esta em um predio de escritorios sem placas nas portas. Voce precisa do contador, mas todas as portas dizem apenas "Profissional aqui dentro". Voce vai abrir a porta errada varias vezes. Agora imagine que cada porta tem: "Contador - Impostos, declaracoes, notas fiscais. NAO faz folha de pagamento (sala 305)." Voce acerta de primeira.

**Tool descriptions sao as placas nas portas do seu agente.** Claude nao tem intuicao -- ele le a descricao e decide. Se a placa e vaga, ele entra na sala errada.

---

## Teoria (30%)

### Tool Descriptions: O Mecanismo Primario de Selecao

Este e o conceito mais importante deste modulo: **tool descriptions sao O mecanismo primario que Claude usa para selecao de tools**. Nao e um complemento, nao e documentacao -- e o unico sinal que o modelo tem para decidir qual tool chamar.

Uma boa descricao de tool inclui:

1. **O que a tool faz** (funcao primaria)
2. **Quais inputs espera** (tipos, formatos, restricoes)
3. **Exemplos de queries** que devem acionar esta tool
4. **Edge cases** (o que ela NAO faz)
5. **Fronteiras com tools similares** (diferenciacao explicita)

### O Problema do Misrouting

Misrouting acontece quando duas ou mais tools tem descricoes sobrepostas. O modelo nao consegue distinguir qual usar e escolhe de forma inconsistente.

**Causa raiz:** descricoes vagas ou identicas.

**Exemplo classico do exame:**

```json
{
  "tools": [
    {
      "name": "get_customer",
      "description": "Retrieves customer information."
    },
    {
      "name": "lookup_order",
      "description": "Retrieves order information."
    }
  ]
}
```

Com essas descricoes, a query "check order #12345 status" pode ir para qualquer uma. O modelo ve "information" em ambas e o contexto de "order" nao e forte o suficiente para desambiguar porque `get_customer` tambem poderia ter dados de pedidos.

### Tool Splitting: De Generico para Especifico

Quando uma tool faz coisas demais, divida-a em tools com proposito especifico:

**Antes (generico):**
```json
{
  "name": "analyze_document",
  "description": "Analyzes a document."
}
```

**Depois (especifico):**
```json
[
  {
    "name": "extract_data_points",
    "description": "Extracts specific data points (dates, amounts, names) from a document. Use when the user needs structured data from unstructured text."
  },
  {
    "name": "summarize_content",
    "description": "Generates a concise summary of a document's main points. Use when the user wants an overview, NOT specific data extraction."
  },
  {
    "name": "verify_claim_against_source",
    "description": "Checks if a specific claim is supported by the source document. Use when the user asks 'does the document say X?' or needs fact-checking."
  }
]
```

### Keyword Sensitivity no System Prompt

Cuidado: instrucoes no system prompt que mencionam keywords podem criar associacoes involuntarias com tools. Se o system prompt diz "sempre verifique o status do pedido antes de responder" e existe uma tool `check_status`, o modelo pode chama-la mesmo quando nao e relevante. Seja preciso sobre QUANDO acionar tools no system prompt.

---

## Armadilhas do Exame

| Armadilha | Por que e errado | Resposta correta |
|-----------|-----------------|------------------|
| "Adicionar few-shot examples para corrigir misrouting" | Few-shot trata o sintoma, nao a causa. O modelo ainda tem descricoes ambiguas | Melhorar as descricoes das tools |
| "Criar um routing classifier antes das tools" | Over-engineering. O mecanismo nativo de selecao por descricao e suficiente | Melhorar as descricoes das tools |
| "Consolidar tools similares em uma unica tool" | Aumenta complexidade da tool unica, dificulta manutencao | Melhorar as descricoes, mantendo tools separadas |
| "Descricoes curtas sao melhores porque usam menos tokens" | Economia de tokens aqui causa erros de roteamento que custam muito mais | Descricoes detalhadas com fronteiras claras |

**Regra de ouro para o exame:** Quando o cenario descreve misrouting entre tools, a resposta quase sempre e **melhorar as descricoes**. Nao few-shot, nao classificadores, nao consolidacao.

---

## Lab Pratico (70%)

### Lab 1: Diagnosticando Misrouting

**Cenario:** Um agente de Customer Support tem as seguintes tools:

```json
{
  "tools": [
    {
      "name": "get_customer",
      "description": "Retrieves customer information."
    },
    {
      "name": "lookup_order",
      "description": "Retrieves order information."
    },
    {
      "name": "check_inventory",
      "description": "Checks product information."
    }
  ]
}
```

**Problema:** A query "check order #12345 status" esta sendo roteada para `get_customer`.

**Exercicio:** Reescreva as descricoes para eliminar ambiguidade.

<details>
<summary>Solucao</summary>

```json
{
  "tools": [
    {
      "name": "get_customer",
      "description": "Retrieves customer profile data: name, email, phone, address, account status. Use when the user asks about WHO a customer is or their contact/account details. Input: customer_id (string) or email (string). Does NOT return order history — use lookup_order for that."
    },
    {
      "name": "lookup_order",
      "description": "Retrieves order details: status, items, shipping tracking, payment info, timestamps. Use when the user asks about a specific order by order number or wants to check shipment/delivery status. Input: order_id (string, format: #NNNNN). Does NOT return customer profile data — use get_customer for that."
    },
    {
      "name": "check_inventory",
      "description": "Checks real-time stock availability and warehouse location for a specific product SKU. Use when the user asks 'is product X in stock?' or needs quantity available. Input: product_sku (string). Does NOT return order status or customer data."
    }
  ]
}
```

**Pontos-chave da solucao:**
- Cada descricao diz o que RETORNA (campos especificos)
- Cada descricao diz QUANDO usar (tipo de query)
- Cada descricao diz o que NAO faz (fronteira com outras tools)
- Inputs sao documentados com tipo e formato

</details>

---

### Lab 2: Tool Splitting

**Cenario:** Voce tem uma tool generica que faz tudo:

```json
{
  "name": "process_document",
  "description": "Processes a document and returns results."
}
```

Esta tool e chamada para: extrair dados, resumir, verificar claims, e traduzir. O agente frequentemente retorna resultados inconsistentes porque a tool nao sabe qual operacao executar.

**Exercicio:** Divida em 4 tools especificas com descricoes completas.

<details>
<summary>Solucao</summary>

```json
{
  "tools": [
    {
      "name": "extract_data_points",
      "description": "Extracts structured data points from a document: dates, monetary amounts, names, addresses, percentages. Returns a JSON object with labeled fields. Use when the user needs specific values pulled from unstructured text. Input: document_id (string), fields_to_extract (array of strings, optional — extracts all if omitted). Does NOT summarize or translate."
    },
    {
      "name": "summarize_content",
      "description": "Generates a concise summary of a document's main arguments and conclusions. Returns a structured summary with key_points array and overall_conclusion. Use when the user wants an overview or 'what does this document say?' Input: document_id (string), max_length (integer, optional, default 200 words). Does NOT extract specific data points."
    },
    {
      "name": "verify_claim_against_source",
      "description": "Checks whether a specific factual claim is supported, contradicted, or not mentioned in a source document. Returns verdict (supported|contradicted|not_found) with relevant_excerpt. Use when the user asks 'does document X say Y?' or needs fact verification. Input: document_id (string), claim (string). Does NOT summarize the full document."
    },
    {
      "name": "translate_document",
      "description": "Translates a document's content to a target language while preserving formatting. Returns translated text. Use when the user asks for a document in another language. Input: document_id (string), target_language (string, ISO 639-1 code). Does NOT analyze, summarize, or extract data."
    }
  ]
}
```

</details>

---

### Lab 3: System Prompt e Associacoes Involuntarias

**Cenario:** O system prompt do agente contem:

```
You are a customer support agent. Always check the customer's order status
before responding to any question. Use get_customer to find the customer first.
```

**Problema:** O agente chama `get_customer` para TODA interacao, mesmo quando o usuario so quer saber o horario de funcionamento da loja.

**Exercicio:** Reescreva o system prompt para evitar chamadas involuntarias.

<details>
<summary>Solucao</summary>

```
You are a customer support agent.

Tool usage rules:
- Call get_customer ONLY when the user provides a customer identifier (name, email,
  or customer ID) AND their question requires customer-specific data.
- Call lookup_order ONLY when the user asks about a specific order (by order number
  or tracking reference).
- For general questions (store hours, return policy, FAQ), respond directly
  without calling any tool.
```

**Ponto-chave:** O system prompt original usava linguagem absoluta ("Always check... before responding to any question") que forçava chamadas de tool em todos os contextos. A versao corrigida especifica condicoes explicitas para cada tool.

</details>

---

## Questoes de Simulado

### Questao 1

Um agente de suporte tem duas tools: `get_customer` (descricao: "Retrieves customer information") e `lookup_order` (descricao: "Retrieves order information"). Usuarios reportam que perguntas sobre pedidos frequentemente acionam `get_customer`. Qual a melhor correcao?

- **A)** Adicionar few-shot examples no system prompt mostrando quando usar cada tool
- **B)** Reescrever as descricoes das tools com campos retornados, queries esperadas e fronteiras explicitas entre elas
- **C)** Criar um routing classifier que analisa a query antes de passar para o agente
- **D)** Consolidar ambas as tools em uma unica `get_info` com parametro `type`

<details>
<summary>Resposta</summary>

**B)** Reescrever as descricoes das tools.

- **A errado:** Few-shot trata o sintoma. O modelo ainda tem descricoes ambiguas e pode falhar em queries diferentes das exemplificadas.
- **B correto:** Tool descriptions sao o mecanismo primario de selecao. Descricoes detalhadas com fronteiras claras resolvem a causa raiz.
- **C errado:** Over-engineering. O mecanismo nativo de selecao por descricao e suficiente quando bem configurado.
- **D errado:** Consolidacao aumenta a complexidade da tool e nao resolve o problema de selecao -- apenas move a ambiguidade para dentro do parametro `type`.

</details>

---

### Questao 2

Um agente de pesquisa tem uma tool generica `analyze_document` que extrai dados, resume e verifica claims. O agente frequentemente retorna resumos quando deveria extrair dados especificos. Qual abordagem resolve o problema?

- **A)** Adicionar um parametro `operation_type` obrigatorio na tool existente
- **B)** Dividir em tools especificas (`extract_data_points`, `summarize_content`, `verify_claim`) com descricoes que incluam fronteiras
- **C)** Usar temperature 0 para garantir determinismo na selecao de operacao
- **D)** Adicionar instrucoes no system prompt detalhando quando usar cada operacao

<details>
<summary>Resposta</summary>

**B)** Dividir em tools especificas.

- **A errado:** Melhora um pouco, mas o modelo ainda precisa decidir o valor do parametro. Com tools separadas, a descricao de cada uma guia a selecao nativamente.
- **B correto:** Tool splitting cria interfaces claras. Cada tool tem uma descricao focada que elimina ambiguidade.
- **C errado:** Temperature afeta a geracao de texto, nao a logica de selecao de tools de forma previsivel. Nao resolve o problema.
- **D errado:** Instrucoes no system prompt sao mais frageis que descricoes de tools. O mecanismo primario de selecao sao as descricoes.

</details>

---

### Questao 3

Ao escrever a descricao de uma tool chamada `search_knowledge_base`, qual conjunto de informacoes e MAIS importante incluir?

- **A)** O algoritmo de busca interno, a versao da API e o SLA de resposta
- **B)** O que a tool retorna, exemplos de queries que devem aciona-la, e o que ela NAO faz
- **C)** O nome do time responsavel, o link da documentacao interna e o historico de mudancas
- **D)** Apenas uma frase curta como "Searches the knowledge base" para economizar tokens no contexto

<details>
<summary>Resposta</summary>

**B)** O que retorna, exemplos de queries, e fronteiras.

- **A errado:** Detalhes de implementacao interna nao ajudam o modelo a decidir QUANDO usar a tool.
- **B correto:** Esses tres elementos sao o que Claude precisa para selecao correta: o que recebe de volta, quando acionar, e quando NAO acionar.
- **C errado:** Metadados organizacionais nao contribuem para selecao de tools.
- **D errado:** Descricoes vagas sao a causa #1 de misrouting. A economia de tokens e negligivel comparada ao custo de chamadas incorretas.

</details>

---

## Checkpoint Feynman

Antes de avancar, responda SEM consultar o material:

1. **Por que tool descriptions sao chamadas de "mecanismo primario" de selecao?** (Dica: e o unico sinal disponivel para o modelo)
2. **O que causa misrouting entre tools?** (Dica: pense nas placas das portas)
3. **Quando voce tem uma tool generica que faz 4 coisas, qual a solucao?** (Dica: tool splitting)
4. **Qual a armadilha mais comum no exame sobre misrouting?** (Dica: envolve few-shot)

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

<details>
<summary>Gabarito Resumido</summary>

1. **Tool descriptions sao o mecanismo primario** porque Claude nao tem acesso ao codigo da tool, nem a exemplos de uso historico. A descricao e literalmente a unica informacao que o modelo usa para decidir qual tool chamar.

2. **Misrouting e causado por descricoes vagas ou sobrepostas.** Quando duas tools tem descricoes similares ("Retrieves X information"), o modelo nao consegue distinguir qual usar.

3. **Tool splitting:** dividir a tool generica em tools especificas, cada uma com descricao focada que inclui o que faz, quando usar, e o que NAO faz.

4. **A armadilha e sugerir few-shot examples como correcao de misrouting.** Few-shot trata o sintoma mas nao a causa raiz (descricoes ambiguas). A resposta correta e sempre melhorar as descricoes.

</details>
