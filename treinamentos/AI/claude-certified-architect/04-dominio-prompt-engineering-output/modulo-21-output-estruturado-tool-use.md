# Modulo 21 - Output Estruturado com tool_use / Structured Output (Task Statement 4.3)

> Dominio 4: Prompt Engineering & Structured Output (20% do exame)

---

## Pergunta Gatilho

Voce tem um pipeline que extrai dados de faturas usando Claude e faz parse do JSON retornado. Em 95% das execucoes funciona, mas em 5% o JSON vem malformado (virgula extra, aspas faltando) e quebra o parser. Voce adiciona retry, mas o problema persiste. Como voce elimina erros de sintaxe JSON de forma definitiva?

---

## Analogia Feynman

Imagine dois cenarios de preencher um formulario:

**Cenario A (prompt-based JSON):** Voce entrega uma folha em branco e diz: "Escreva seus dados no formato de ficha medica." Cada pessoa vai organizar diferente. Um coloca nome primeiro, outro coloca CPF. Um usa barra na data, outro usa traco. Alguns esquecem campos.

**Cenario B (tool_use + JSON schema):** Voce entrega um formulario impresso com campos definidos: Nome [________], CPF [___.___.___-__], Data [__/__/____]. Cada campo tem formato definido e validacao. E impossivel entregar o formulario sem preencher os campos obrigatorios.

`tool_use` com JSON schema e o formulario impresso. Ele GARANTE que a estrutura sintatica esta correta. Mas -- e isso e crucial -- ele NAO garante que voce escreveu o nome CERTO no campo "Nome". O formulario impede erros de formato, nao erros de conteudo.

---

## Teoria (30%)

### Hierarquia de Confiabilidade de Output

```
Mais confiavel (sintaxe)
    |
    v
[1] tool_use + JSON schema     -> Elimina erros de sintaxe JSON
[2] Prompt-based JSON           -> Pode produzir JSON malformado
[3] Texto livre                 -> Sem garantia de estrutura

Mas NENHUM elimina:
    - Erros semanticos (soma dos itens != total)
    - Erros de posicionamento (valor no campo errado)
    - Fabricacao de dados (campo preenchido com dado inventado)
```

### O Que tool_use GARANTE

- JSON sintaticamente valido (chaves, virgulas, aspas corretas)
- Campos obrigatorios presentes na resposta
- Tipos de dados respeitados (string, number, boolean, array)
- Valores de enum restritos ao conjunto definido

### O Que tool_use NAO GARANTE

Este e o ponto que o exame testa com mais frequencia:

| Tipo de Erro | tool_use Previne? | Exemplo |
|-------------|-------------------|---------|
| JSON malformado | SIM | `{"name": "Joao",}` (virgula extra) |
| Campo obrigatorio ausente | SIM | Faltou retornar `total` |
| Tipo errado | SIM | `"amount": "1500"` em vez de `1500` |
| Valor fora do enum | SIM | `"status": "pendente"` quando enum = ["paid","unpaid"] |
| Soma dos itens != total | NAO | Itens somam R$1.200 mas total diz R$1.500 |
| Dado no campo errado | NAO | CNPJ do fornecedor no campo do cliente |
| Dado fabricado | NAO | Data de vencimento inventada que nao esta no documento |
| Logica de negocio violada | NAO | Desconto de 150% aplicado |

### tool_choice: Modos de Operacao

```python
# AUTO: Claude decide se usa tool ou retorna texto
# Use quando: nem toda mensagem precisa de output estruturado
tool_choice = {"type": "auto"}

# ANY: Claude DEVE chamar alguma tool, mas ESCOLHE qual
# Use quando: tem multiplas tools e Claude deve selecionar a correta
tool_choice = {"type": "any"}

# FORCED (tool especifica): Claude DEVE chamar ESTA tool
# Use quando: voce quer GARANTIR output estruturado em formato especifico
tool_choice = {"type": "tool", "name": "extract_invoice"}
```

### Versao em Go / Go Version

```go
import "github.com/anthropics/anthropic-sdk-go"

// AUTO: Claude decide se usa tool ou retorna texto
toolChoice := anthropic.ToolChoiceAuto

// ANY: Claude DEVE chamar alguma tool, mas ESCOLHE qual
toolChoice := anthropic.ToolChoiceAny

// FORCED (tool especifica): Claude DEVE chamar ESTA tool
toolChoice := anthropic.ToolChoice{
    Type: anthropic.ToolChoiceTypeTool,
    Name: "extract_invoice",
}
```

**Armadilha do exame:** Se o cenario precisa GARANTIR que a resposta venha em formato estruturado, `auto` esta ERRADO (Claude pode retornar texto). Use `any` ou forced.

### Design de Schema: Campos Nullable e Enums

**Principio:** Se um campo pode estar ausente no documento original, ele DEVE ser nullable no schema. Caso contrario, voce FORCA Claude a fabricar um valor.

```json
{
  "name": "extract_invoice",
  "description": "Extrai dados estruturados de uma fatura",
  "input_schema": {
    "type": "object",
    "required": ["vendor_name", "total_amount", "extraction_confidence"],
    "properties": {
      "vendor_name": {
        "type": "string",
        "description": "Nome do fornecedor como aparece no documento"
      },
      "vendor_cnpj": {
        "type": ["string", "null"],
        "description": "CNPJ do fornecedor. null se nao presente no documento"
      },
      "total_amount": {
        "type": "number",
        "description": "Valor total da fatura em reais"
      },
      "due_date": {
        "type": ["string", "null"],
        "description": "Data de vencimento no formato YYYY-MM-DD. null se nao presente e nao calculavel"
      },
      "payment_terms": {
        "type": ["string", "null"],
        "description": "Condicoes de pagamento em texto livre. null se nao especificadas"
      },
      "line_items": {
        "type": "array",
        "items": {
          "type": "object",
          "required": ["description", "amount"],
          "properties": {
            "description": {"type": "string"},
            "amount": {"type": "number"},
            "quantity": {"type": ["integer", "null"]}
          }
        }
      },
      "extraction_confidence": {
        "type": "string",
        "enum": ["high", "medium", "low", "unclear"],
        "description": "Confianca geral na extracao. 'unclear' quando documento e ambiguo ou ilegivel"
      },
      "category": {
        "type": "string",
        "enum": ["services", "products", "subscription", "other"],
        "description": "Categoria da fatura"
      },
      "category_detail": {
        "type": ["string", "null"],
        "description": "Quando category='other', descreva a categoria real aqui"
      }
    }
  }
}
```

**Padroes de design criticos para o exame:**

1. **Nullable fields**: `"type": ["string", "null"]` -- previne fabricacao. Claude retorna null em vez de inventar.

2. **Enum "unclear"**: Adicionar `"unclear"` ao enum de confianca da ao modelo uma saida honesta para documentos ambiguos, em vez de forcar uma escolha entre opcoes que nao se aplicam.

3. **"other" + detail string**: Para categorias, adicionar `"other"` com um campo `_detail` para texto livre. Isso captura casos fora do enum sem perder informacao.

### Configuracao Completa com a API

```python
import anthropic

client = anthropic.Anthropic()

tools = [
    {
        "name": "extract_invoice",
        "description": "Extrai dados estruturados de uma fatura. Use SEMPRE que receber um documento de fatura.",
        "input_schema": {
            "type": "object",
            "required": ["vendor_name", "total_amount"],
            "properties": {
                "vendor_name": {"type": "string"},
                "vendor_cnpj": {"type": ["string", "null"]},
                "total_amount": {"type": "number"},
                "due_date": {"type": ["string", "null"]},
                "line_items": {
                    "type": "array",
                    "items": {
                        "type": "object",
                        "required": ["description", "amount"],
                        "properties": {
                            "description": {"type": "string"},
                            "amount": {"type": "number"}
                        }
                    }
                }
            }
        }
    }
]

response = client.messages.create(
    model="claude-sonnet-4-20250514",
    max_tokens=4096,
    tools=tools,
    tool_choice={"type": "tool", "name": "extract_invoice"},  # FORCA esta tool
    messages=[
        {
            "role": "user",
            "content": "Extraia os dados desta fatura:\n\n" + invoice_text
        }
    ]
)

# Extrair resultado da tool_use
for block in response.content:
    if block.type == "tool_use":
        invoice_data = block.input  # JSON garantidamente valido
        print(invoice_data)
```

### Versao em Go / Go Version

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/anthropics/anthropic-sdk-go"
)

func main() {
	client := anthropic.NewClient()

	invoiceText := "..." // conteudo da fatura

	inputSchema := json.RawMessage(`{
		"type": "object",
		"required": ["vendor_name", "total_amount"],
		"properties": {
			"vendor_name": {"type": "string"},
			"vendor_cnpj": {"type": ["string", "null"]},
			"total_amount": {"type": "number"},
			"due_date": {"type": ["string", "null"]},
			"line_items": {
				"type": "array",
				"items": {
					"type": "object",
					"required": ["description", "amount"],
					"properties": {
						"description": {"type": "string"},
						"amount": {"type": "number"}
					}
				}
			}
		}
	}`)

	message, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
		Model:    anthropic.ModelClaude3_5Sonnet20241022,
		MaxTokens: 4096,
		Tools: []anthropic.ToolUnionParam{
			{
				OfTool: &anthropic.ToolParam{
					Name:        "extract_invoice",
					Description: anthropic.String("Extrai dados estruturados de uma fatura. Use SEMPRE que receber um documento de fatura."),
					InputSchema: inputSchema,
				},
			},
		},
		ToolChoice: anthropic.ToolChoice{
			Type: anthropic.ToolChoiceTypeTool,
			Name: "extract_invoice",
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				anthropic.NewTextBlock("Extraia os dados desta fatura:\n\n" + invoiceText),
			),
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Extrair resultado da tool_use
	for _, block := range message.Content {
		if block.Type == "tool_use" {
			invoiceData := block.Input // JSON garantidamente valido
			fmt.Printf("%+v\n", invoiceData)
		}
	}
}
```

---

## Armadilhas do Exame

1. **"tool_use previne todos os erros"**: ERRADO. tool_use previne erros de SINTAXE, nao erros SEMANTICOS. Se a questao pergunta sobre soma de itens != total, tool_use nao resolve.

2. **tool_choice "auto" quando precisa garantir formato**: Se o cenario exige output SEMPRE estruturado, `auto` e errado porque permite resposta em texto. Use `any` ou forced.

3. **Campos required para dados opcionais**: Se um campo (como CNPJ) pode nao existir no documento e voce coloca como `required` sem nullable, voce FORCA fabricacao. O exame testa isso.

4. **Prompt-based JSON como equivalente a tool_use**: O exame pode apresentar uma opcao de "pedir JSON no prompt" vs "usar tool_use". Para confiabilidade de SINTAXE, tool_use e sempre superior.

5. **Confundir tool_use com validacao de negocio**: tool_use garante estrutura, nao logica. Validacao de negocio (soma, datas consistentes) requer logica programatica adicional.

---

## Lab Pratico (70%)

### Lab 1: Prompt-Based JSON vs tool_use

**Cenario:** Compare a confiabilidade de duas abordagens para a mesma tarefa.

**Tarefa:**
1. Crie o **Prompt A** que pede JSON via instrucao de texto:
```
Extraia os dados da fatura abaixo e retorne em JSON com os campos:
vendor_name, total_amount, due_date, line_items.
Retorne APENAS o JSON, sem texto adicional.
```

2. Crie o **Prompt B** que usa tool_use com schema (como no exemplo da teoria)

3. Execute ambos contra esta fatura problematica (projetada para causar erros):
```
NOTA FISCAL DE SERVICO
Prestador: J&M Consultoria "Premium" Ltda.
CNPJ: 11.222.333/0001-44
Servicos:
  - Consultoria em TI (jan/2024): R$ 3.500,00
  - Treinamento "Agile & Scrum": R$ 1.200,00
  - Suporte 24/7 - plano "Gold": R$ 800,00
Subtotal: R$ 5.500,00
Desconto (acordo verbal): R$ 500,00
TOTAL: R$ 5.000,00
Vencimento: 30 dias da emissao (emitida em 10/01/2024)
```

**O que observar:** O Prompt A pode ter problemas com aspas internas (nome da empresa, nomes de servicos entre aspas), caracteres especiais (&), e o JSON pode vir malformado. O Prompt B (tool_use) garante sintaxe correta.

---

### Lab 2: Nullable Fields -- Prevencao de Fabricacao

**Tarefa:** Crie dois schemas para a mesma task de extracao:

**Schema A (SEM nullable):** Todos os campos sao `required` e `type: "string"`
**Schema B (COM nullable):** Campos opcionais sao `type: ["string", "null"]`

Execute ambos contra este documento MINIMALISTA:
```
Recibo Simples
Empresa: CloudTech
Valor: R$ 2.500,00
```

**Perguntas:**
- Qual schema faz Claude fabricar CNPJ, data de vencimento e line items?
- Qual schema retorna null corretamente para campos ausentes?
- Documente os campos fabricados pelo Schema A

---

### Lab 3: tool_choice Modes

**Tarefa:** Configure 3 chamadas com diferentes tool_choice e observe o comportamento:

```python
# Setup: 2 tools disponiveis
tools = [
    {
        "name": "extract_invoice",
        "description": "Extrai dados de faturas",
        "input_schema": {"type": "object", "properties": {"vendor": {"type": "string"}, "total": {"type": "number"}}, "required": ["vendor", "total"]}
    },
    {
        "name": "extract_receipt",
        "description": "Extrai dados de recibos simples",
        "input_schema": {"type": "object", "properties": {"merchant": {"type": "string"}, "amount": {"type": "number"}}, "required": ["merchant", "amount"]}
    }
]
```

### Versao em Go / Go Version

```go
// Setup: 2 tools disponiveis
tools := []anthropic.ToolUnionParam{
	{
		OfTool: &anthropic.ToolParam{
			Name:        "extract_invoice",
			Description: anthropic.String("Extrai dados de faturas"),
			InputSchema: json.RawMessage(`{"type":"object","properties":{"vendor":{"type":"string"},"total":{"type":"number"}},"required":["vendor","total"]}`),
		},
	},
	{
		OfTool: &anthropic.ToolParam{
			Name:        "extract_receipt",
			Description: anthropic.String("Extrai dados de recibos simples"),
			InputSchema: json.RawMessage(`{"type":"object","properties":{"merchant":{"type":"string"},"amount":{"type":"number"}},"required":["merchant","amount"]}`),
		},
	},
}

// Teste 1: tool_choice auto
msg1, _ := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
	Model: anthropic.ModelClaude3_5Sonnet20241022, MaxTokens: 1024,
	Tools: tools, ToolChoice: anthropic.ToolChoiceAuto,
	Messages: []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock("Qual a capital da Franca?")),
	},
})

// Teste 2: tool_choice any
msg2, _ := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
	Model: anthropic.ModelClaude3_5Sonnet20241022, MaxTokens: 1024,
	Tools: tools, ToolChoice: anthropic.ToolChoiceAny,
	Messages: []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock("Qual a capital da Franca?")),
	},
})

// Teste 3: tool_choice forced (tool especifica)
msg3, _ := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
	Model: anthropic.ModelClaude3_5Sonnet20241022, MaxTokens: 1024,
	Tools: tools,
	ToolChoice: anthropic.ToolChoice{Type: anthropic.ToolChoiceTypeTool, Name: "extract_invoice"},
	Messages: []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock("Extraia os dados desta fatura: ...")),
	},
})
```

**Teste 1:** `tool_choice = {"type": "auto"}` com mensagem "Qual a capital da Franca?"
- Esperado: Claude retorna TEXTO (nao usa tool, porque a mensagem nao e fatura)

**Teste 2:** `tool_choice = {"type": "any"}` com mensagem "Qual a capital da Franca?"
- Esperado: Claude FORCA uso de uma das tools (resultado sem sentido)

**Teste 3:** `tool_choice = {"type": "tool", "name": "extract_invoice"}` com uma fatura real
- Esperado: Claude usa extract_invoice, mesmo que extract_receipt fosse mais adequada

**Documentar:** Quando usar cada modo e os riscos de cada um.

---

### Lab 4: Enum + Other + Detail Pattern

**Tarefa:** Crie um schema de classificacao de documentos com o pattern "other + detail":

```json
{
  "name": "classify_document",
  "description": "Classifica o tipo de documento",
  "input_schema": {
    "type": "object",
    "required": ["document_type", "confidence"],
    "properties": {
      "document_type": {
        "type": "string",
        "enum": ["invoice", "receipt", "contract", "proposal", "other"]
      },
      "document_type_detail": {
        "type": ["string", "null"],
        "description": "Quando document_type='other', descreva o tipo real do documento"
      },
      "confidence": {
        "type": "string",
        "enum": ["high", "medium", "low", "unclear"]
      },
      "confidence_reasoning": {
        "type": "string",
        "description": "Justificativa para o nivel de confianca"
      }
    }
  }
}
```

**Teste com documentos variados:**
1. Uma fatura padrao (deve retornar "invoice", confidence "high")
2. Um memorando interno (deve retornar "other" + detail descritivo)
3. Um documento parcialmente ilegivel (deve retornar confidence "unclear" com reasoning)

---

## Questoes de Simulado

### Questao 1

Uma equipe tem um pipeline de extracao de faturas usando Claude. Em 5% das execucoes, o JSON retornado e sintaticamente invalido (virgulas extras, aspas nao fechadas), causando falhas no parser downstream. Qual solucao elimina esse tipo de erro?

A) Adicionar "Retorne APENAS JSON valido, sem erros de sintaxe" ao prompt.

B) Implementar um JSON validator no pipeline e fazer retry quando o JSON for invalido.

C) Migrar de prompt-based JSON para tool_use com JSON schema definido.

D) Reduzir max_tokens para forcar respostas mais curtas e menos propensas a erros.

<details>
<summary>Resposta</summary>

**C) Migrar de prompt-based JSON para tool_use com JSON schema definido.**

- A) ERRADO: Instrucoes no prompt nao GARANTEM JSON sintaticamente valido. O modelo pode gerar JSON malformado independente da instrucao.
- B) ERRADO: Retry com validator e um paliativo, nao uma solucao. O problema pode persistir e cada retry custa tokens e tempo.
- C) CERTO: tool_use com JSON schema garante que a resposta e sintaticamente valida por construcao. O modelo e forcado a gerar output que obedece ao schema.
- D) ERRADO: Reduzir max_tokens pode causar truncamento do JSON, piorando o problema.

</details>

### Questao 2

Uma equipe usa tool_use com JSON schema para extracao de faturas. O schema funciona bem sintaticamente, mas eles descobrem que em 15% das faturas, a soma dos line_items nao bate com o total extraido. Qual afirmacao e correta?

A) Isso e um bug do tool_use que deveria validar a consistencia entre campos.

B) tool_use garante consistencia sintatica e semantica; o problema esta no schema mal definido.

C) tool_use garante apenas a estrutura sintatica do JSON; validacao semantica (como soma de itens vs total) requer logica programatica adicional.

D) Adicionar uma descricao ao campo total_amount dizendo "deve ser igual a soma dos line_items" resolve o problema.

<details>
<summary>Resposta</summary>

**C) tool_use garante apenas a estrutura sintatica do JSON; validacao semantica (como soma de itens vs total) requer logica programatica adicional.**

- A) ERRADO: Nao e um bug. tool_use nao foi projetado para validacao semantica entre campos.
- B) ERRADO: tool_use NAO garante consistencia semantica, independente do schema.
- C) CERTO: tool_use garante sintaxe (JSON valido, tipos corretos, campos presentes). Logica de negocio (soma de itens = total) requer validacao programatica no codigo que processa o resultado.
- D) ERRADO: Descricoes no schema orientam o modelo mas nao GARANTEM consistencia. O modelo pode ainda gerar valores inconsistentes.

</details>

### Questao 3

Voce precisa configurar Claude para SEMPRE retornar output estruturado via tool, sem possibilidade de resposta em texto livre. Qual configuracao de tool_choice e correta?

A) `{"type": "auto"}` -- Claude decide automaticamente o melhor formato.

B) `{"type": "any"}` -- Claude deve usar uma tool, mas escolhe qual.

C) `{"type": "none"}` -- Claude nunca usa tools, garantindo texto puro.

D) `{"type": "auto"}` com instrucao no prompt: "Sempre use a tool fornecida."

<details>
<summary>Resposta</summary>

**B) `{"type": "any"}` -- Claude deve usar uma tool, mas escolhe qual.**

- A) ERRADO: `auto` permite que Claude retorne texto livre em vez de usar a tool. Nao garante output estruturado.
- B) CERTO: `any` FORCA Claude a chamar uma das tools disponiveis. Se so ha uma tool, sera essa. Se ha varias, Claude escolhe a mais apropriada. Em ambos os casos, o output e estruturado.
- C) ERRADO: `none` desabilita tools completamente. Oposto do que se quer.
- D) ERRADO: Instrucao no prompt nao GARANTE uso da tool. `auto` pode ignorar a instrucao e retornar texto. Use `any` ou forced para garantir.

Nota: Se precisar forcar uma tool ESPECIFICA, use `{"type": "tool", "name": "nome_da_tool"}`. `any` forca uso de tool mas permite escolha entre as disponiveis.

</details>

### Questao 4

Ao projetar um schema de extracao onde o CNPJ do fornecedor pode nao estar presente em todos os documentos, qual e a abordagem correta?

A) Definir `vendor_cnpj` como `required` com `type: "string"` para garantir que o campo sempre esteja presente.

B) Definir `vendor_cnpj` como `type: ["string", "null"]` (nullable) e NAO incluir em `required`.

C) Omitir o campo `vendor_cnpj` do schema e pedir via instrucao no prompt.

D) Definir `vendor_cnpj` como `required` com `type: ["string", "null"]` para garantir que o campo esteja presente, mesmo que null.

<details>
<summary>Resposta</summary>

**B) Definir `vendor_cnpj` como `type: ["string", "null"]` (nullable) e NAO incluir em `required`.**

- A) ERRADO: `required` + `type: "string"` FORCA Claude a retornar uma string. Se o CNPJ nao existe no documento, Claude vai FABRICAR um valor para cumprir o requisito do schema.
- B) CERTO: Nullable + nao-required permite que Claude retorne null quando o CNPJ nao esta presente, prevenindo fabricacao. O campo pode estar ausente ou ser null.
- C) ERRADO: Omitir do schema e pedir via prompt perde a garantia estrutural do tool_use. O campo pode vir em formato inesperado ou ser ignorado.
- D) ERRADO: Embora nullable permita null, `required` forca a presenca do campo. E melhor que A, mas a melhor pratica e nao incluir em required campos opcionais, pois nem todo documento tera informacao para preencher.

</details>

---

## Checkpoint Feynman

Responda SEM consultar o material:

1. **Qual a diferenca entre erros sintaticos e erros semanticos em output estruturado?** De exemplos de cada e diga qual tool_use resolve.

2. **Explique os 3 modos de tool_choice** (auto, any, forced) e de um cenario real para cada um.

3. **Por que campos nullable previnem fabricacao de dados?** Explique o mecanismo.

4. **Qual o papel do pattern "enum + other + detail"?** Por que nao basta ter apenas o enum?

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

<details>
<summary>Gabarito Resumido</summary>

1. **Sintaticos**: JSON malformado (virgula extra, aspas faltando) -- tool_use RESOLVE. **Semanticos**: dados logicamente incorretos (soma != total, CNPJ no campo errado, dado fabricado) -- tool_use NAO resolve. Erros semanticos requerem validacao programatica.

2. **auto**: Claude decide se usa tool ou texto. Cenario: chatbot que as vezes precisa extrair dados e as vezes responder perguntas. **any**: Claude DEVE usar uma tool. Cenario: pipeline de extracao onde TODA entrada deve gerar output estruturado. **forced**: Claude DEVE usar uma tool ESPECIFICA. Cenario: extrator de faturas com uma unica tool `extract_invoice`.

3. Se `vendor_cnpj` e `required` + `type: string`, Claude PRECISA retornar uma string. Se o dado nao existe no documento, ele fabrica. Se `type: ["string", "null"]`, Claude pode retornar null honestamente quando o dado nao existe.

4. Enum limita opcoes a valores conhecidos, mas documentos reais podem ter categorias imprevistas. "other" + `detail` captura esses casos sem perder informacao e sem forcar uma classificacao incorreta.

</details>
