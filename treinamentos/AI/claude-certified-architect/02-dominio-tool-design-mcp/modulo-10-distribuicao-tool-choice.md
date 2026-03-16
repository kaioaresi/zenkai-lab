# Modulo 10 - Distribuicao de Tools e tool_choice / Tool Distribution and tool_choice

> **Task Statement 2.3** | Dominio 2: Tool Design & MCP Integration (18% do exame)

---

## Pergunta Gatilho

Seu agente de sintese tem 18 tools disponiveis e a qualidade de selecao esta degradando. Um segundo problema: o agente de sintese retorna ao coordinator para cada verificacao de fato simples, adicionando 2-3 round trips e 40% de latencia. Analise mostra que 85% das verificacoes sao lookups simples. O que voce muda?

---

## Analogia Feynman

Imagine um cozinheiro com 18 facas diferentes na bancada. Para cada corte, ele para, olha todas as 18, pensa qual usar, e as vezes pega a errada. Agora imagine que ele tenha apenas 4-5 facas -- as que realmente precisa para aquele prato. A selecao e instantanea e precisa.

Agora imagine que esse cozinheiro precisa pedir sal ao sous-chef toda vez que quer temperar. Em 85% das vezes, ele so precisa de uma pitada. Solucao: coloque um saleiro pequeno na bancada dele. Para temperos complexos, ele ainda consulta o sous-chef.

**Menos tools = melhor selecao. Tools escopadas = menos round trips.**

---

## Teoria (30%)

### Tool Overload: O Problema das 18 Tools

Ha um limite pratico de quantas tools um agente consegue gerenciar eficientemente. Estudos e pratica mostram que a qualidade de selecao degrada significativamente acima de ~10 tools, com o ponto ideal em torno de **4-5 tools por agente**, escopadas ao papel do agente.

**Por que?** Porque o modelo precisa avaliar a descricao de CADA tool disponivel para decidir qual usar. Com 18 descricoes, a "atencao" do modelo se dilui e erros de selecao aumentam.

**Solucao:** Distribuir tools entre agentes especializados. Cada agente recebe apenas as tools relevantes para seu papel.

### tool_choice: Controlando a Selecao

O parametro `tool_choice` na API controla COMO o modelo decide sobre tools:

#### `"auto"` (padrao)
O modelo decide se chama uma tool ou responde com texto.
```json
{
  "tool_choice": {"type": "auto"}
}
```
**Quando usar:** Maioria dos casos. O modelo tem liberdade para decidir.

#### `"any"`
O modelo DEVE chamar uma tool, mas escolhe qual.
```json
{
  "tool_choice": {"type": "any"}
}
```
**Quando usar:** Quando voce quer garantir output estruturado via tool. Util para pipelines onde cada passo DEVE produzir dados estruturados.

#### Forced (tool especifica)
O modelo DEVE chamar uma tool especifica.
```json
{
  "tool_choice": {"type": "tool", "name": "extract_metadata"}
}
```
**Quando usar:** Para passos mandatorios. Exemplo: o primeiro passo de um pipeline SEMPRE deve extrair metadados antes de qualquer processamento.

### Comparacao Rapida

| Mode | Chama tool? | Escolhe qual? | Caso de uso |
|------|------------|---------------|-------------|
| `auto` | Talvez | Sim | Default, flexibilidade |
| `any` | Sempre | Sim | Structured output garantido |
| `forced` | Sempre | Nao (fixa) | Passo mandatorio no pipeline |

### Scoped Cross-Role Tools

O padrao mais eficiente para reduzir round trips sem comprometer a separacao de responsabilidades:

**Problema:** O agente de sintese precisa verificar fatos. Sem tool propria, ele retorna ao coordinator, que aciona o agente de pesquisa, que verifica e retorna. Sao 2-3 round trips para algo que, em 85% dos casos, e um simples lookup.

**Solucao:** Dar ao agente de sintese uma versao **escopada** da tool de verificacao:

```json
{
  "name": "verify_fact",
  "description": "Performs a simple fact lookup against the knowledge base. Use for straightforward factual verifications that require a single-source lookup. For complex verifications requiring cross-referencing multiple sources or analysis, return to the coordinator for the research agent to handle.",
  "input_schema": {
    "type": "object",
    "properties": {
      "claim": {"type": "string"},
      "source_id": {"type": "string"}
    },
    "required": ["claim"]
  }
}
```

O agente de sintese resolve 85% dos casos localmente. Os 15% complexos ainda passam pelo coordinator. Resultado: reducao de ~40% na latencia.

### Substituindo Tools Genericas por Alternativas Restritas

Outra tecnica de distribuicao: substituir tools genericas e poderosas por versoes restritas e seguras.

**Antes:**
```json
{
  "name": "fetch_url",
  "description": "Fetches content from any URL."
}
```

**Depois:**
```json
{
  "name": "load_document",
  "description": "Loads a document from an approved document repository URL. Validates that the URL matches the allowed domain pattern (docs.internal.company.com/*). Rejects external URLs. Use when the agent needs to read a document referenced in the conversation.",
  "input_schema": {
    "type": "object",
    "properties": {
      "url": {
        "type": "string",
        "pattern": "^https://docs\\.internal\\.company\\.com/.*$"
      }
    }
  }
}
```

Beneficios: previne acesso a URLs externas nao autorizadas, reduz superficie de ataque, descricao mais especifica melhora selecao.

---

## Armadilhas do Exame

| Armadilha | Por que e errado | Resposta correta |
|-----------|-----------------|------------------|
| "Dar todas as tools a todos os agentes" | Tool overload degrada selecao | 4-5 tools por agente, escopadas ao papel |
| "Usar tool_choice: any como default" | Forca chamadas de tool mesmo quando texto e a resposta correta | auto e o default; any so para structured output garantido |
| "Remover a necessidade do coordinator para verificacoes" | Elimina orquestracao para casos complexos | Scoped tool para simples (85%), coordinator para complexos (15%) |
| "Usar tool_choice forced para todas as tools" | Remove a capacidade do modelo de decidir | Forced so para passos mandatorios especificos |

---

## Lab Pratico (70%)

### Lab 1: Redistribuindo Tools

**Cenario:** Um unico agente tem 18 tools:

```
get_customer, lookup_order, check_inventory, process_refund,
update_address, send_email, create_ticket, assign_ticket,
search_knowledge_base, get_faq, check_warranty, calculate_shipping,
verify_identity, check_fraud, get_payment_history, apply_discount,
schedule_callback, escalate_to_supervisor
```

A qualidade de selecao esta em 72% (meta: 95%+).

**Exercicio:** Redistribua essas 18 tools em agentes especializados com 4-5 tools cada.

<details>
<summary>Solucao</summary>

**Agente: Customer Profile (4 tools)**
- `get_customer` - dados do cliente
- `update_address` - atualizar endereco
- `verify_identity` - verificar identidade
- `get_payment_history` - historico de pagamentos

**Agente: Order Management (5 tools)**
- `lookup_order` - consultar pedido
- `check_inventory` - verificar estoque
- `process_refund` - processar reembolso
- `calculate_shipping` - calcular frete
- `check_warranty` - verificar garantia

**Agente: Support Operations (5 tools)**
- `create_ticket` - criar ticket
- `assign_ticket` - atribuir ticket
- `search_knowledge_base` - buscar base de conhecimento
- `get_faq` - consultar FAQ
- `send_email` - enviar email

**Agente: Seguranca & Escalacao (4 tools)**
- `check_fraud` - verificar fraude
- `apply_discount` - aplicar desconto (requer autorizacao)
- `schedule_callback` - agendar retorno
- `escalate_to_supervisor` - escalar para supervisor

**Ponto-chave:** Cada agente tem 4-5 tools tematicamente coerentes. O coordinator direciona para o agente correto baseado na natureza da solicitacao.

</details>

---

### Lab 2: Configurando tool_choice

**Exercicio:** Para cada cenario, escolha o `tool_choice` correto e justifique.

| # | Cenario | tool_choice? |
|---|---------|-------------|
| 1 | Agente de chat geral que pode ou nao precisar de tools | ? |
| 2 | Pipeline de extracao onde CADA mensagem deve produzir JSON estruturado | ? |
| 3 | Primeiro passo de onboarding: SEMPRE coletar dados do cliente antes de qualquer coisa | ? |
| 4 | Agente de sintese que pode verificar fatos ou responder diretamente | ? |

<details>
<summary>Solucao</summary>

| # | Cenario | tool_choice | Justificativa |
|---|---------|------------|---------------|
| 1 | Chat geral | `{"type": "auto"}` | O modelo precisa de liberdade para decidir entre tool e texto |
| 2 | Pipeline de extracao | `{"type": "any"}` | DEVE produzir output estruturado via tool, mas pode escolher qual extrator usar |
| 3 | Onboarding - coleta mandatoria | `{"type": "tool", "name": "collect_customer_data"}` | Passo mandatorio especifico, sem alternativa |
| 4 | Sintese com verificacao opcional | `{"type": "auto"}` | O agente pode responder diretamente ou verificar, depende do contexto |

</details>

---

### Lab 3: Scoped Cross-Role Tool

**Cenario completo:** Arquitetura multi-agent para pesquisa:

```
Coordinator
  ├── Research Agent (5 tools: search_papers, search_web, query_database, fetch_document, analyze_source)
  ├── Synthesis Agent (3 tools: compile_report, format_citation, generate_summary)
  └── Review Agent (3 tools: check_consistency, verify_references, score_quality)
```

**Problema:** O Synthesis Agent precisa verificar fatos simples durante a compilacao do relatorio. Atualmente, ele retorna ao Coordinator que aciona o Research Agent. Metricas:
- 85% das verificacoes sao lookups simples (uma fonte)
- 15% requerem cross-referencing (multiplas fontes)
- Cada round trip adiciona ~3 segundos
- Media de 8 verificacoes por relatorio = 24 segundos de overhead

**Exercicio:** Projete a tool escopada para o Synthesis Agent e defina a regra de quando escalar.

<details>
<summary>Solucao</summary>

**Tool escopada para Synthesis Agent:**
```json
{
  "name": "quick_fact_check",
  "description": "Performs a simple single-source fact verification against the already-gathered research materials. Use ONLY for straightforward lookups: 'Is X mentioned in source Y?', 'What value does source Z report for metric W?'. Returns the relevant excerpt and a supported/not_found verdict. Do NOT use for: claims requiring cross-referencing multiple sources, statistical analysis, or subjective interpretation — return those to the coordinator for the Research Agent.",
  "input_schema": {
    "type": "object",
    "properties": {
      "claim": {
        "type": "string",
        "description": "The factual claim to verify"
      },
      "source_id": {
        "type": "string",
        "description": "The specific source document to check against"
      }
    },
    "required": ["claim", "source_id"]
  }
}
```

**Synthesis Agent atualizado (4 tools):**
- `compile_report`
- `format_citation`
- `generate_summary`
- `quick_fact_check` (nova, escopada)

**Regra de escalacao (na descricao da tool):**
- **Local (quick_fact_check):** single-source, factual, lookup direto
- **Coordinator -> Research Agent:** multi-source, analise, interpretacao

**Impacto estimado:**
- 85% de 8 verificacoes = ~7 resolvidas localmente
- 15% de 8 = ~1 via coordinator
- Reducao: de 24s para ~3s de overhead (~87% reducao)

</details>

---

### Lab 4: Tool Generica vs Restrita

**Exercicio:** Para cada tool generica abaixo, crie uma versao restrita e segura com descricao melhorada.

**Tool 1:**
```json
{"name": "execute_query", "description": "Executes a database query."}
```

**Tool 2:**
```json
{"name": "send_message", "description": "Sends a message."}
```

<details>
<summary>Solucao</summary>

**Tool 1 restrita:**
```json
{
  "name": "search_customer_records",
  "description": "Searches customer records by specific fields (name, email, phone, customer_id). Returns matching customer profiles with basic info. Uses read-only access — cannot modify data. Use when the user asks about a specific customer. Input: at least one search field required.",
  "input_schema": {
    "type": "object",
    "properties": {
      "customer_id": {"type": "string"},
      "email": {"type": "string"},
      "name": {"type": "string"},
      "phone": {"type": "string"}
    }
  }
}
```

**Tool 2 restrita:**
```json
{
  "name": "send_customer_notification",
  "description": "Sends a pre-approved notification template to a customer via their preferred channel (email or SMS). Cannot send free-form messages — only fills template variables. Use when a workflow step requires notifying the customer (order update, ticket resolution, etc.). Input: customer_id, template_id, and template variables.",
  "input_schema": {
    "type": "object",
    "properties": {
      "customer_id": {"type": "string"},
      "template_id": {"type": "string", "enum": ["order_update", "ticket_resolved", "refund_processed", "callback_scheduled"]},
      "variables": {"type": "object"}
    },
    "required": ["customer_id", "template_id"]
  }
}
```

**Pontos-chave:**
- `execute_query` -> `search_customer_records`: read-only, campos especificos, sem SQL arbitrario
- `send_message` -> `send_customer_notification`: templates pre-aprovados, sem mensagens livres

</details>

---

## Questoes de Simulado

### Questao 1

Um agente de sintese retorna ao coordinator para verificar fatos simples, gerando 2-3 round trips e 40% de latencia adicional. Analise mostra que 85% das verificacoes sao lookups simples. Qual a melhor solucao?

- **A)** Mover todas as tools de pesquisa para o agente de sintese para eliminar round trips
- **B)** Dar ao agente de sintese uma tool escopada de verificacao para lookups simples, mantendo o coordinator para verificacoes complexas
- **C)** Implementar cache no coordinator para evitar verificacoes repetidas
- **D)** Aumentar o timeout do coordinator para absorver a latencia adicional

<details>
<summary>Resposta</summary>

**B)** Tool escopada para o agente de sintese.

- **A errado:** Mover TODAS as tools de pesquisa viola o principio de 4-5 tools por agente e mistura responsabilidades.
- **B correto:** Resolve 85% dos casos com zero round trips enquanto mantem a orquestracao para os 15% complexos. Equilibrio entre autonomia e controle.
- **C errado:** Cache pode ajudar com verificacoes identicas, mas nao resolve o problema estrutural dos round trips para verificacoes novas.
- **D errado:** Nao resolve o problema, apenas esconde o sintoma.

</details>

---

### Questao 2

Qual configuracao de `tool_choice` deve ser usada quando CADA interacao de um pipeline de extracao deve obrigatoriamente produzir output estruturado via tool?

- **A)** `{"type": "auto"}` — o modelo decide se usa tool
- **B)** `{"type": "any"}` — o modelo deve usar uma tool, escolhe qual
- **C)** `{"type": "tool", "name": "extract"}` — o modelo deve usar a tool extract
- **D)** Nao definir tool_choice e usar instrucoes no system prompt

<details>
<summary>Resposta</summary>

**B)** `{"type": "any"}`.

- **A errado:** auto permite que o modelo responda com texto em vez de chamar a tool, quebrando o pipeline.
- **B correto:** Garante que o modelo SEMPRE chama uma tool (structured output), mas mantem flexibilidade de escolha quando ha multiplas tools de extracao.
- **C errado:** Forced para uma tool especifica seria correto se houvesse apenas uma tool, mas o cenario fala de pipeline de extracao que pode ter multiplos extratores.
- **D errado:** Instrucoes no system prompt nao garantem compliance -- o modelo pode ignorar e responder com texto.

</details>

---

### Questao 3

Um agente unico tem 18 tools e a qualidade de selecao esta abaixo do aceitavel. Qual abordagem resolve o problema?

- **A)** Melhorar as descricoes de todas as 18 tools para serem mais especificas
- **B)** Usar tool_choice forced para as 5 tools mais importantes
- **C)** Redistribuir as tools em multiplos agentes especializados com 4-5 tools cada
- **D)** Remover as tools menos usadas ate ficar com 10

<details>
<summary>Resposta</summary>

**C)** Redistribuir em agentes especializados.

- **A errado:** Descricoes melhores ajudam, mas 18 tools ainda e demais para um unico agente. A atencao do modelo se dilui independentemente da qualidade das descricoes.
- **B errado:** Forced remove a capacidade de decisao do modelo e so funciona para passos especificos, nao como solucao geral.
- **C correto:** 4-5 tools por agente e o padrao recomendado. Cada agente e especialista no seu dominio, e o coordinator direciona para o agente correto.
- **D errado:** Remover tools pode eliminar funcionalidades necessarias. O problema nao e a quantidade total de tools no sistema, e a quantidade por agente.

</details>

---

## Checkpoint Feynman

Antes de avancar, responda SEM consultar o material:

1. **Por que 18 tools em um unico agente e um problema?** (Dica: atencao do modelo)
2. **Qual a diferenca entre tool_choice auto, any e forced?** (Dica: "talvez, sempre-escolhe, sempre-fixa")
3. **O que e uma scoped cross-role tool e quando usar?** (Dica: saleiro na bancada)
4. **Quantas tools por agente e o ideal?** (Dica: um numero pequeno)

<details>
<summary>Gabarito Resumido</summary>

1. **18 tools dilui a atencao do modelo.** Ele precisa avaliar a descricao de cada tool antes de decidir. Mais tools = mais chances de selecao incorreta. A qualidade degrada significativamente acima de ~10.

2. **auto:** modelo decide se chama tool ou responde com texto (default). **any:** modelo DEVE chamar uma tool, mas escolhe qual (para structured output garantido). **forced:** modelo DEVE chamar uma tool ESPECIFICA (para passos mandatorios).

3. **Scoped cross-role tool** e uma versao limitada de uma tool de outro agente, dada a um agente que precisa de funcionalidade simples sem round trips. Exemplo: agente de sintese com tool de verificacao simples para resolver 85% dos casos localmente.

4. **4-5 tools por agente**, escopadas ao papel do agente.

</details>
