# Modulo 09 - Respostas de Erro Estruturadas / Structured Error Responses

> **Task Statement 2.2** | Dominio 2: Tool Design & MCP Integration (18% do exame)

---

## Pergunta Gatilho

Sua tool de busca de clientes retorna um array vazio `[]` para o CPF informado. O agente interpreta como falha de acesso ao banco de dados e tenta 3 vezes antes de escalar para um humano. Na verdade, o cliente simplesmente nao existe. O que esta errado na sua estrutura de erro?

---

## Analogia Feynman

Imagine que voce liga para o banco e a atendente diz "nao consegui a informacao". Voce nao sabe se:

- O sistema esta fora do ar (tente de novo em 5 minutos)
- Voce deu o CPF errado (corrija o numero)
- Voce nao tem conta nesse banco (procure outro banco)
- Voce nao tem permissao para acessar essa conta (fale com o gerente)

Cada situacao exige uma acao diferente, mas a mensagem e a mesma. **Erros estruturados sao como a atendente dizer nao apenas "nao consegui" mas tambem POR QUE nao conseguiu e O QUE voce pode fazer.**

---

## Teoria (30%)

### O Flag isError do MCP

No Model Context Protocol (MCP), tool results podem incluir um campo `isError` que sinaliza explicitamente ao modelo que algo deu errado. Isso e critico porque sem esse flag, o modelo pode interpretar uma mensagem de erro como conteudo valido e tentar processar normalmente.

```json
{
  "type": "tool_result",
  "tool_use_id": "toolu_abc123",
  "content": "Error: Database connection timeout after 30s",
  "isError": true
}
```

Quando `isError: true`, Claude sabe que precisa lidar com a falha em vez de tratar o texto como dado util.

### As 4 Categorias de Erro

Nem todo erro e igual. Cada categoria exige uma estrategia de recuperacao diferente:

| Categoria | Retryable? | Acao do Agente | Exemplo |
|-----------|-----------|----------------|---------|
| **Transient** | Sim | Retry com backoff | Timeout, rate limit, 503 |
| **Validation** | Nao (fix input) | Corrigir input e reenviar | Formato invalido, campo obrigatorio faltando |
| **Business** | Nao | Fluxo alternativo | Conta cancelada, saldo insuficiente, item fora de catalogo |
| **Permission** | Nao | Escalar para humano | Token expirado, acesso negado, nivel de autorizacao insuficiente |

### Erro Estruturado com Metadados

Em vez de retornar apenas uma string de erro, inclua metadados que permitam ao agente tomar decisoes automaticas:

```json
{
  "type": "tool_result",
  "tool_use_id": "toolu_abc123",
  "isError": true,
  "content": {
    "errorCategory": "transient",
    "isRetryable": true,
    "retryAfterMs": 5000,
    "description": "Database connection timeout after 30s. The database server is responding slowly.",
    "suggestedAction": "Retry the request after 5 seconds."
  }
}
```

```json
{
  "type": "tool_result",
  "tool_use_id": "toolu_def456",
  "isError": true,
  "content": {
    "errorCategory": "business",
    "isRetryable": false,
    "description": "Customer account #12345 was closed on 2024-01-15. Cannot retrieve active order data.",
    "suggestedAction": "Inform the customer their account is closed and direct them to reactivation process."
  }
}
```

### A Distincao Critica: Access Failure vs Valid Empty Result

**Este e o conceito mais testado deste modulo no exame.**

| Situacao | O que aconteceu | Resposta correta | isError |
|----------|----------------|------------------|---------|
| **Access Failure** | A tool NAO CONSEGUIU consultar o banco | Retry ou escalar | `true` |
| **Valid Empty Result** | A tool consultou o banco com sucesso e nao encontrou nada | Informar que nao existe | `false` |

**Access Failure:**
```json
{
  "isError": true,
  "content": {
    "errorCategory": "transient",
    "isRetryable": true,
    "description": "Failed to query customer database: connection refused."
  }
}
```

**Valid Empty Result (NAO e erro):**
```json
{
  "isError": false,
  "content": {
    "results": [],
    "query": "CPF 123.456.789-00",
    "message": "No customer found matching the provided CPF. The query executed successfully."
  }
}
```

Confundir os dois quebra a logica de recuperacao: o agente fica fazendo retry de algo que nunca vai retornar resultado (o cliente nao existe) ou desiste prematuramente quando deveria tentar de novo (o banco de dados estava temporariamente indisponivel).

### Propagacao de Erros em Multi-Agent

Em arquiteturas com multiplos agentes:

1. **Erros transient:** o subagente tenta recuperar localmente (retry com backoff)
2. **Erros que o subagente nao resolve:** propaga para o coordinator com contexto estruturado
3. **Resultados parciais:** sempre inclua o que JA foi obtido junto com o erro

```json
{
  "status": "partial_failure",
  "completed": [
    {"source": "database_a", "result": {"customer_name": "Maria Silva"}}
  ],
  "failed": [
    {
      "source": "database_b",
      "errorCategory": "transient",
      "description": "Timeout after 3 retries",
      "isRetryable": true
    }
  ]
}
```

---

## Armadilhas do Exame

| Armadilha | Por que e errado | Resposta correta |
|-----------|-----------------|------------------|
| "Retornar array vazio como erro" | Array vazio pode ser um resultado valido (query ok, sem match) | Distinguir access failure (isError: true) de empty result (isError: false, results: []) |
| "Retry para erro de business logic" | Conta cancelada nao vai se reativar sozinha com retry | Erros de business requerem fluxo alternativo, nao retry |
| "Suprimir erros de subagente silenciosamente" | O coordinator perde visibilidade e nao pode tomar decisoes | Propagar erros estruturados com resultados parciais |
| "Tratar todo erro como transient e fazer retry" | Desperdiça recursos e atrasa a resposta para erros que nunca se resolverao | Categorizar erros e aplicar estrategia especifica por categoria |

---

## Lab Pratico (70%)

### Lab 1: Classificando Erros

**Exercicio:** Para cada cenario abaixo, identifique a categoria do erro e a acao correta do agente.

| # | Cenario | Categoria? | Acao? |
|---|---------|-----------|-------|
| 1 | API retorna HTTP 429 Too Many Requests | ? | ? |
| 2 | Usuario informou email sem @ | ? | ? |
| 3 | Pedido nao pode ser cancelado porque ja foi enviado | ? | ? |
| 4 | Token de API expirou | ? | ? |
| 5 | Busca por CPF retorna lista vazia | ? | ? |
| 6 | Servidor retorna HTTP 503 Service Unavailable | ? | ? |

<details>
<summary>Solucao</summary>

| # | Cenario | Categoria | Acao |
|---|---------|-----------|------|
| 1 | HTTP 429 | **Transient** | Retry com backoff (respeitar Retry-After header) |
| 2 | Email sem @ | **Validation** | Informar ao usuario que o formato e invalido, solicitar correcao |
| 3 | Pedido ja enviado | **Business** | Informar que cancelamento nao e possivel, oferecer alternativas (devolucao apos entrega) |
| 4 | Token expirado | **Permission** | Escalar para renovacao de credenciais ou solicitar reautenticacao |
| 5 | CPF sem resultados | **NAO e erro** | isError: false. Informar ao usuario que nao existe cadastro com esse CPF |
| 6 | HTTP 503 | **Transient** | Retry com backoff |

**Atencao especial ao item 5:** lista vazia NAO e erro. A query executou com sucesso.

</details>

---

### Lab 2: Construindo Respostas de Erro Estruturadas

**Exercicio:** Implemente respostas de erro estruturadas para os 4 cenarios abaixo. Inclua: `isError`, `errorCategory`, `isRetryable`, `description` e `suggestedAction`.

**Cenario A:** Timeout ao consultar estoque

**Cenario B:** CEP informado tem formato invalido (5 digitos em vez de 8)

**Cenario C:** Cliente tenta comprar produto descontinuado

**Cenario D:** Agente nao tem permissao para acessar dados financeiros do cliente

<details>
<summary>Solucao</summary>

**Cenario A - Transient:**
```json
{
  "type": "tool_result",
  "tool_use_id": "toolu_001",
  "isError": true,
  "content": {
    "errorCategory": "transient",
    "isRetryable": true,
    "retryAfterMs": 3000,
    "description": "Inventory service timeout after 10s. Service may be under heavy load.",
    "suggestedAction": "Retry after 3 seconds. If failure persists after 3 attempts, inform the customer of temporary unavailability."
  }
}
```

**Cenario B - Validation:**
```json
{
  "type": "tool_result",
  "tool_use_id": "toolu_002",
  "isError": true,
  "content": {
    "errorCategory": "validation",
    "isRetryable": false,
    "description": "Invalid ZIP code format: '12345'. Expected 8 digits (XXXXX-XXX or XXXXXXXX), received 5 digits.",
    "suggestedAction": "Ask the customer to provide the complete 8-digit ZIP code."
  }
}
```

**Cenario C - Business:**
```json
{
  "type": "tool_result",
  "tool_use_id": "toolu_003",
  "isError": true,
  "content": {
    "errorCategory": "business",
    "isRetryable": false,
    "description": "Product SKU-789 'Widget Pro' was discontinued on 2024-06-01. No remaining stock.",
    "suggestedAction": "Inform the customer the product is discontinued. Suggest replacement product SKU-790 'Widget Pro 2' or similar alternatives."
  }
}
```

**Cenario D - Permission:**
```json
{
  "type": "tool_result",
  "tool_use_id": "toolu_004",
  "isError": true,
  "content": {
    "errorCategory": "permission",
    "isRetryable": false,
    "description": "Access denied: agent role 'support_tier1' does not have permission to access financial_data scope.",
    "suggestedAction": "Escalate to a Tier 2 agent or financial department for this request."
  }
}
```

</details>

---

### Lab 3: Access Failure vs Valid Empty Result

**Cenario:** Seu agente de suporte recebe a pergunta: "Qual o status do meu pedido? Meu CPF e 999.999.999-99." A tool `lookup_customer` retorna `[]`.

O agente atual faz:
1. Interpreta como falha de conexao
2. Retry 3 vezes (todas retornam `[]`)
3. Escala para humano com mensagem "Sistema indisponivel"

**Exercicio:**

Parte A: Qual o problema com esse fluxo?

Parte B: Reescreva a resposta da tool para distinguir claramente os dois cenarios.

Parte C: Escreva a logica de decisao do agente baseada na resposta estruturada.

<details>
<summary>Solucao</summary>

**Parte A:** O problema e que `[]` (lista vazia) esta sendo interpretado como access failure quando na verdade e um valid empty result. A tool consultou o banco com sucesso e nao encontrou nenhum cliente com esse CPF. Retry nao vai mudar nada.

**Parte B - Access Failure (quando o banco esta indisponivel):**
```json
{
  "isError": true,
  "content": {
    "errorCategory": "transient",
    "isRetryable": true,
    "description": "Failed to query customer database: connection timeout after 5s.",
    "suggestedAction": "Retry after 3 seconds."
  }
}
```

**Parte B - Valid Empty Result (quando o CPF nao existe):**
```json
{
  "isError": false,
  "content": {
    "results": [],
    "query": {"cpf": "999.999.999-99"},
    "querySuccessful": true,
    "message": "Query completed successfully. No customer record found for the provided CPF."
  }
}
```

**Parte C - Logica de decisao:**
```
IF isError == true AND errorCategory == "transient":
    Retry ate 3 vezes com backoff
    Se falhar apos 3 tentativas, informar ao cliente sobre indisponibilidade temporaria

ELSE IF isError == false AND results == []:
    NAO fazer retry
    Informar ao cliente: "Nao encontramos cadastro com o CPF informado.
    Poderia verificar o numero ou informar outro dado como email ou numero do pedido?"

ELSE IF isError == false AND results.length > 0:
    Prosseguir com os dados encontrados
```

</details>

---

### Lab 4: Propagacao em Multi-Agent

**Cenario:** Um coordinator precisa consolidar dados de 3 fontes para responder ao usuario. O subagente de pesquisa consegue dados de 2 fontes mas a terceira da timeout.

**Exercicio:** Estruture a resposta do subagente para o coordinator, incluindo resultados parciais e o erro.

<details>
<summary>Solucao</summary>

```json
{
  "task": "gather_customer_360_view",
  "status": "partial_failure",
  "completed": [
    {
      "source": "crm_database",
      "result": {
        "customer_name": "Maria Silva",
        "account_status": "active",
        "since": "2020-03-15"
      }
    },
    {
      "source": "order_history",
      "result": {
        "total_orders": 47,
        "last_order": "2024-11-28",
        "last_order_status": "delivered"
      }
    }
  ],
  "failed": [
    {
      "source": "support_tickets",
      "errorCategory": "transient",
      "isRetryable": true,
      "description": "Support ticket service timeout after 3 retries (5s, 10s, 20s).",
      "suggestedAction": "Proceed with available data. Retry support ticket lookup in a separate request if needed."
    }
  ],
  "recommendation": "Sufficient data available to answer most customer queries. Support ticket history is missing but non-critical for current request."
}
```

**Ponto-chave:** O subagente tentou recuperar localmente (3 retries), falhou, e propagou o erro com contexto completo. O coordinator pode decidir se precisa da terceira fonte ou se os dados parciais sao suficientes.

</details>

---

## Questoes de Simulado

### Questao 1

Uma tool de busca de clientes retorna um array vazio `[]` para um CPF informado. O agente interpreta como falha do sistema e faz retry 3 vezes antes de escalar. Qual e o problema fundamental?

- **A)** O agente deveria fazer mais retries antes de escalar (5 em vez de 3)
- **B)** A tool nao distingue entre access failure (nao conseguiu consultar) e valid empty result (consultou, nao encontrou)
- **C)** O agente deveria usar um cache local para evitar consultas repetidas ao banco
- **D)** A tool deveria retornar HTTP 404 em vez de array vazio

<details>
<summary>Resposta</summary>

**B)** A tool nao distingue entre access failure e valid empty result.

- **A errado:** Mais retries nao resolvem -- o cliente nao existe, entao qualquer numero de retries retornara o mesmo resultado.
- **B correto:** A causa raiz e que `[]` e ambiguo. Pode significar "nao consegui acessar os dados" OU "acessei e nao encontrei nada". A tool precisa retornar `isError: true` para falhas de acesso e `isError: false` com `results: []` para resultados vazios validos.
- **C errado:** Cache nao resolve o problema de classificacao de erro. Apenas evitaria chamadas repetidas ao mesmo resultado incorretamente classificado.
- **D errado:** HTTP 404 e um status de transporte, nao resolve a ambiguidade semantica no nivel da tool response.

</details>

---

### Questao 2

Em uma arquitetura multi-agent, um subagente encontra um erro de "conta cancelada" ao tentar processar um pedido. Qual a melhor estrategia?

- **A)** Retry com backoff exponencial, pois pode ser uma inconsistencia temporaria
- **B)** Silenciar o erro e retornar resultado parcial sem mencionar a falha
- **C)** Propagar o erro como business error (nao retryable) com resultados parciais obtidos ate o momento
- **D)** Terminar toda a workflow imediatamente e informar ao usuario que houve um erro fatal

<details>
<summary>Resposta</summary>

**C)** Propagar como business error com resultados parciais.

- **A errado:** "Conta cancelada" e um erro de business, nao transient. Retry nao vai reativar a conta.
- **B errado:** Suprimir erros silenciosamente priva o coordinator de informacoes necessarias para tomar a decisao correta.
- **C correto:** O subagente classifica corretamente como business error (nao retryable), inclui o que ja obteve, e permite que o coordinator decida o proximo passo (ex: oferecer reativacao ao cliente).
- **D errado:** Terminar toda a workflow e excessivo. O coordinator pode ter caminhos alternativos.

</details>

---

### Questao 3

Qual das seguintes respostas de tool esta CORRETAMENTE estruturada para um erro de validacao?

- **A)** `{"isError": true, "content": "Invalid input"}`
- **B)** `{"isError": true, "content": {"errorCategory": "validation", "isRetryable": false, "description": "Email format invalid: missing @ symbol", "suggestedAction": "Ask user to provide a valid email address"}}`
- **C)** `{"isError": false, "content": {"errorCategory": "validation", "description": "Invalid email"}}`
- **D)** `{"isError": true, "content": {"errorCategory": "transient", "isRetryable": true, "description": "Email validation failed"}}`

<details>
<summary>Resposta</summary>

**B)** A resposta com metadados completos e categorias corretas.

- **A errado:** Falta metadados estruturados. "Invalid input" nao diz ao agente o que esta invalido nem o que fazer.
- **B correto:** Inclui todos os campos necessarios: isError true, categoria correta (validation), isRetryable false (precisa corrigir input, nao tentar de novo), descricao especifica, e acao sugerida.
- **C errado:** isError deveria ser true para um erro de validacao. Com isError false, o modelo pode tratar como resultado valido.
- **D errado:** Categoria incorreta. Validacao nao e transient. Marcar como retryable faria o agente tentar novamente com o mesmo input invalido.

</details>

---

## Checkpoint Feynman

Antes de avancar, responda SEM consultar o material:

1. **Quais sao as 4 categorias de erro e a acao correta para cada uma?** (Dica: TVBP)
2. **Qual a diferenca entre access failure e valid empty result?** (Dica: a tool CONSEGUIU ou NAO CONSEGUIU consultar?)
3. **Por que e errado fazer retry de um erro de business logic?** (Dica: conta cancelada)
4. **O que um subagente deve incluir quando propaga um erro para o coordinator?** (Dica: resultados parciais)

<details>
<summary>Gabarito Resumido</summary>

1. **Transient** (retry com backoff), **Validation** (corrigir input), **Business** (fluxo alternativo, NAO retry), **Permission** (escalar para humano/nivel superior).

2. **Access failure:** a tool NAO conseguiu acessar a fonte de dados (timeout, conexao recusada) -- isError: true, pode ser retryable. **Valid empty result:** a tool consultou com sucesso e nao encontrou nada -- isError: false, results: []. Confundir os dois causa retries infinitos ou desistencias prematuras.

3. Porque a condicao de negocio nao muda com retry. Uma conta cancelada nao vai se reativar, um produto descontinuado nao vai voltar ao estoque. O agente precisa oferecer uma alternativa, nao tentar de novo.

4. O subagente deve propagar: o **erro estruturado com categoria**, os **resultados parciais** ja obtidos, e uma **recomendacao** se os dados parciais sao suficientes para continuar.

</details>
