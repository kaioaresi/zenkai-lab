# Modulo 01 - Loops Agenticos / Agentic Loops

> **Task Statement 1.1** - Dominio 1: Agentic Architecture & Orchestration (27% do exame)

---

## Pergunta Gatilho

Voce construiu um agente que usa ferramentas (calculadora, busca web, leitura de arquivos). Ele funciona bem em 80% dos casos, mas as vezes para antes de terminar o trabalho, e outras vezes continua rodando sem necessidade. O que esta errado no seu loop?

---

## Analogia Feynman

Imagine um garcom em um restaurante. O garcom recebe o pedido (request), vai ate a cozinha (Claude), e a cozinha responde de duas formas:

1. **"Preciso do molho especial da despensa"** (tool_use) - O garcom vai buscar o molho, traz de volta pra cozinha, e espera a proxima instrucao.
2. **"Prato pronto, pode servir"** (end_turn) - O garcom leva o prato finalizado para o cliente.

O erro que muitos cometem e ficar olhando para a COR do prato pra decidir se esta pronto ("tem verde? entao esta pronto!"), em vez de simplesmente ouvir o que a cozinha disse. A cozinha sempre te diz explicitamente: "preciso de mais ingrediente" ou "pode servir". Confie no sinal, nao na aparencia.

---

## Teoria (30%)

### O Ciclo de Vida Completo do Loop Agentico

Um loop agentico e o padrao fundamental para construir agentes que usam ferramentas. O ciclo funciona assim:

```
[Voce] --envia request--> [Claude API]
                              |
                    Claude processa e retorna response
                              |
                    Inspeciona stop_reason
                         /          \
                   "tool_use"     "end_turn"
                      /                \
           Executa ferramenta(s)    FINALIZADO
           Anexa resultados ao       (retorna resposta
            historico de msgs         ao usuario)
           Envia de volta ao
              Claude API
              (repete ciclo)
```

### Os Tres Sinais Criticos

O campo `stop_reason` na resposta da API e a UNICA fonte confiavel para decidir o que fazer:

| stop_reason | Significado | Acao |
|-------------|-------------|------|
| `"tool_use"` | Claude quer usar uma ou mais ferramentas | Execute as ferramentas, anexe resultados, envie de volta |
| `"end_turn"` | Claude terminou o trabalho | Extraia a resposta final e entregue ao usuario |
| `"max_tokens"` | Resposta foi cortada pelo limite de tokens | Trate como continuacao necessaria |

### O Padrao Correto em Codigo

```python
import anthropic

client = anthropic.Anthropic()

tools = [
    {
        "name": "get_weather",
        "description": "Retorna a previsao do tempo para uma cidade",
        "input_schema": {
            "type": "object",
            "properties": {
                "city": {"type": "string", "description": "Nome da cidade"}
            },
            "required": ["city"]
        }
    }
]

def execute_tool(tool_name: str, tool_input: dict) -> str:
    """Executa a ferramenta e retorna o resultado como string."""
    if tool_name == "get_weather":
        # Simulacao - em producao, chamaria uma API real
        return f"Tempo em {tool_input['city']}: 25°C, ensolarado"
    return "Ferramenta desconhecida"

def run_agent(user_message: str) -> str:
    messages = [{"role": "user", "content": user_message}]

    while True:
        response = client.messages.create(
            model="claude-sonnet-4-20250514",
            max_tokens=4096,
            tools=tools,
            messages=messages
        )

        # === DECISAO BASEADA EM stop_reason (CORRETO) ===
        if response.stop_reason == "end_turn":
            # Claude terminou - extrair texto final
            final_text = ""
            for block in response.content:
                if block.type == "text":
                    final_text += block.text
            return final_text

        if response.stop_reason == "tool_use":
            # Claude quer usar ferramentas - processar TODAS
            # Primeiro, anexa a resposta do assistant ao historico
            messages.append({"role": "assistant", "content": response.content})

            # Depois, executa cada ferramenta e anexa resultados
            tool_results = []
            for block in response.content:
                if block.type == "tool_use":
                    result = execute_tool(block.name, block.input)
                    tool_results.append({
                        "type": "tool_result",
                        "tool_use_id": block.id,
                        "content": result
                    })

            messages.append({"role": "user", "content": tool_results})

# Uso
resposta = run_agent("Qual o tempo em Sao Paulo e no Rio de Janeiro?")
print(resposta)
```

### Versao em Go / Go Version

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/anthropics/anthropic-sdk-go"
)

func main() {
	client := anthropic.NewClient()

	tools := []anthropic.ToolUnionParam{
		anthropic.ToolUnionParam{
			OfTool: &anthropic.ToolParam{
				Name:        "get_weather",
				Description: anthropic.String("Retorna a previsao do tempo para uma cidade"),
				InputSchema: anthropic.ToolInputSchemaParam{
					Properties: map[string]interface{}{
						"city": map[string]interface{}{
							"type":        "string",
							"description": "Nome da cidade",
						},
					},
					Required: []string{"city"},
				},
			},
		},
	}

	executeTool := func(toolName string, toolInput map[string]interface{}) string {
		if toolName == "get_weather" {
			city, _ := toolInput["city"].(string)
			return fmt.Sprintf("Tempo em %s: 25°C, ensolarado", city)
		}
		return "Ferramenta desconhecida"
	}

	runAgent := func(userMessage string) (string, error) {
		messages := []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(userMessage)),
		}

		for {
			response, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
				Model:     anthropic.ModelClaudeSonnet4_20250514,
				MaxTokens: 4096,
				Tools:     tools,
				Messages:  messages,
			})
			if err != nil {
				return "", fmt.Errorf("erro na API: %w", err)
			}

			// === DECISAO BASEADA EM stop_reason (CORRETO) ===
			if response.StopReason == "end_turn" {
				var finalText string
				for _, block := range response.Content {
					if block.Type == "text" {
						finalText += block.Text
					}
				}
				return finalText, nil
			}

			if response.StopReason == "tool_use" {
				// Anexa a resposta do assistant ao historico
				messages = append(messages, response.ToParam())

				// Executa cada ferramenta e coleta resultados
				var toolResults []anthropic.ContentBlockParamUnion
				for _, block := range response.Content {
					if block.Type == "tool_use" {
						input := map[string]interface{}{}
						_ = block.Input.UnmarshalJSON([]byte(block.Input.RawJSON()))
						result := executeTool(block.Name, input)
						toolResults = append(toolResults, anthropic.NewToolResultBlock(
							block.ID,
							result,
							false,
						))
					}
				}

				messages = append(messages, anthropic.NewUserMessage(toolResults...))
			}
		}
	}

	resposta, err := runAgent("Qual o tempo em Sao Paulo e no Rio de Janeiro?")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resposta)
}
```

**Pontos criticos neste codigo:**

1. O loop continua enquanto `stop_reason == "tool_use"` e para quando `stop_reason == "end_turn"`
2. A resposta completa do assistant (incluindo blocos de texto E tool_use) e anexada ao historico
3. Os tool_results sao enviados com o `tool_use_id` correto para cada ferramenta
4. Multiplas ferramentas podem ser chamadas em uma unica resposta - todas devem ser processadas

### Decisao Dirigida pelo Modelo vs Arvores de Decisao Pre-Configuradas

O exame testa a diferenca entre dois paradigmas:

**Modelo dirigindo (correto para agentes):**
- Claude decide QUANDO usar ferramentas e QUAIS ferramentas usar
- Claude decide QUANDO parar (via stop_reason)
- O codigo apenas reage aos sinais do modelo
- Flexivel: lida com cenarios imprevistos

**Arvore de decisao pre-configurada (anti-padrao para agentes):**
- Desenvolvedor define regras rigidas: "primeiro busca, depois analisa, depois responde"
- Codigo decide quando parar baseado em heuristicas
- Quebra quando o cenario real nao segue o fluxo esperado

---

## Armadilhas do Exame

### Anti-Padrao 1: Parsing de Linguagem Natural para Terminacao

```python
# ERRADO - Nao faca isso!
while True:
    response = client.messages.create(...)
    text = response.content[0].text

    if "concluido" in text.lower() or "pronto" in text.lower():
        break  # Para baseado em palavras na resposta
```

### Versao em Go / Go Version - Anti-Padrao 1

```go
// ERRADO - Nao faca isso!
for {
    response, _ := client.Messages.New(context.TODO(), params)
    text := response.Content[0].Text

    if strings.Contains(strings.ToLower(text), "concluido") ||
        strings.Contains(strings.ToLower(text), "pronto") {
        break // Para baseado em palavras na resposta
    }
}
```

**Por que esta errado:** Linguagem natural e ambigua. Claude pode dizer "Pronto, vou buscar os dados agora" (significando que esta COMECANDO, nao terminando). O `stop_reason` existe exatamente para eliminar essa ambiguidade.

### Anti-Padrao 2: Caps de Iteracao Arbitrarios como Mecanismo Primario

```python
# ERRADO - Nao faca isso!
for i in range(10):  # Para depois de 10 iteracoes, nao importa o que
    response = client.messages.create(...)
    if response.stop_reason == "tool_use":
        # processa ferramentas
        pass
    else:
        break
# Se chegou aqui sem break, o agente foi cortado arbitrariamente
```

### Versao em Go / Go Version - Anti-Padrao 2

```go
// ERRADO - Nao faca isso!
for i := 0; i < 10; i++ { // Para depois de 10 iteracoes, nao importa o que
    response, _ := client.Messages.New(context.TODO(), params)
    if response.StopReason == "tool_use" {
        // processa ferramentas
        continue
    }
    break
}
// Se chegou aqui apos 10 iteracoes, o agente foi cortado arbitrariamente
```

**Por que esta errado:** Se a tarefa precisa de 12 iteracoes, o agente para na 10a sem terminar. Se precisa de 3, roda 3 e para normalmente - mas o cap de 10 da falsa sensacao de seguranca. Caps de iteracao podem existir como **safety net** (limite de emergencia), mas NUNCA como o mecanismo primario de terminacao.

### Anti-Padrao 3: Checar Tipo de Conteudo como Indicador de Conclusao

```python
# ERRADO - Nao faca isso!
while True:
    response = client.messages.create(...)

    if response.content[0].type == "text":
        return response.content[0].text  # Assumiu que texto = fim
```

### Versao em Go / Go Version - Anti-Padrao 3

```go
// ERRADO - Nao faca isso!
for {
    response, _ := client.Messages.New(context.TODO(), params)

    if response.Content[0].Type == "text" {
        fmt.Println(response.Content[0].Text) // Assumiu que texto = fim
        return
    }
}
```

**Por que esta errado:** Claude pode retornar texto E tool_use na MESMA resposta. Por exemplo:

```json
{
  "content": [
    {"type": "text", "text": "Vou verificar o tempo nas duas cidades..."},
    {"type": "tool_use", "id": "toolu_01", "name": "get_weather", "input": {"city": "SP"}},
    {"type": "tool_use", "id": "toolu_02", "name": "get_weather", "input": {"city": "RJ"}}
  ],
  "stop_reason": "tool_use"
}
```

Se voce checa `content[0].type == "text"` e para, perdeu as duas chamadas de ferramenta. O `stop_reason` e `"tool_use"`, indicando que ainda ha trabalho a fazer.

---

## Lab Pratico (70%)

### Lab 1: Implementando o Loop Agentico Correto

**Objetivo:** Construir um agente funcional com loop agentico completo.

**Cenario:** Voce esta criando um agente assistente de pesquisa que tem acesso a 3 ferramentas:
- `search_web`: busca na web
- `read_url`: le o conteudo de uma URL
- `calculate`: faz calculos matematicos

**Passo 1:** Implemente o loop agentico completo:

```python
import anthropic
import json

client = anthropic.Anthropic()

tools = [
    {
        "name": "search_web",
        "description": "Busca informacoes na web sobre um topico",
        "input_schema": {
            "type": "object",
            "properties": {
                "query": {"type": "string", "description": "Termo de busca"}
            },
            "required": ["query"]
        }
    },
    {
        "name": "read_url",
        "description": "Le e extrai o conteudo de uma URL",
        "input_schema": {
            "type": "object",
            "properties": {
                "url": {"type": "string", "description": "URL para ler"}
            },
            "required": ["url"]
        }
    },
    {
        "name": "calculate",
        "description": "Realiza calculos matematicos",
        "input_schema": {
            "type": "object",
            "properties": {
                "expression": {"type": "string", "description": "Expressao matematica"}
            },
            "required": ["expression"]
        }
    }
]

def execute_tool(name: str, input_data: dict) -> str:
    """Simula a execucao de ferramentas."""
    if name == "search_web":
        return json.dumps({
            "results": [
                {"title": "PIB Brasil 2025", "url": "https://exemplo.com/pib",
                 "snippet": "PIB do Brasil em 2025: R$ 11.2 trilhoes"},
                {"title": "Populacao Brasil", "url": "https://exemplo.com/pop",
                 "snippet": "Populacao estimada: 215 milhoes"}
            ]
        })
    elif name == "read_url":
        return "Conteudo da pagina: PIB do Brasil em 2025 foi de R$ 11.2 trilhoes. Taxa de crescimento: 2.8%. Populacao: 215 milhoes."
    elif name == "calculate":
        try:
            result = eval(input_data["expression"])  # Simplificado - use parser seguro em producao!
            return str(result)
        except Exception as e:
            return f"Erro no calculo: {e}"
    return "Ferramenta nao encontrada"

def run_research_agent(question: str) -> str:
    """
    Executa o agente de pesquisa com loop agentico completo.

    EXERCICIO: Analise este codigo e identifique por que ele funciona
    corretamente comparado com os anti-padroes da secao de teoria.
    """
    messages = [{"role": "user", "content": question}]
    iteration = 0
    MAX_SAFETY_ITERATIONS = 50  # Safety net, NAO mecanismo primario

    while iteration < MAX_SAFETY_ITERATIONS:
        iteration += 1
        print(f"\n--- Iteracao {iteration} ---")

        response = client.messages.create(
            model="claude-sonnet-4-20250514",
            max_tokens=4096,
            tools=tools,
            messages=messages,
            system="Voce e um assistente de pesquisa. Use as ferramentas disponiveis para responder com dados precisos."
        )

        print(f"stop_reason: {response.stop_reason}")
        print(f"Blocos de conteudo: {len(response.content)}")

        # Decisao baseada UNICAMENTE em stop_reason
        if response.stop_reason == "end_turn":
            final = ""
            for block in response.content:
                if block.type == "text":
                    final += block.text
            return final

        if response.stop_reason == "tool_use":
            # Anexa resposta completa do assistant
            messages.append({"role": "assistant", "content": response.content})

            # Processa TODAS as tool calls
            tool_results = []
            for block in response.content:
                if block.type == "tool_use":
                    print(f"  Executando: {block.name}({json.dumps(block.input, ensure_ascii=False)})")
                    result = execute_tool(block.name, block.input)
                    tool_results.append({
                        "type": "tool_result",
                        "tool_use_id": block.id,
                        "content": result
                    })

            messages.append({"role": "user", "content": tool_results})

    return "ERRO: Limite de seguranca atingido (safety net). Investigue o loop."

# Teste
resposta = run_research_agent(
    "Qual o PIB per capita do Brasil em 2025? Busque o PIB total e a populacao, depois calcule."
)
print("\n=== RESPOSTA FINAL ===")
print(resposta)
```

### Versao em Go / Go Version - Lab 1

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
)

var tools = []anthropic.ToolUnionParam{
	{
		OfTool: &anthropic.ToolParam{
			Name:        "search_web",
			Description: anthropic.String("Busca informacoes na web sobre um topico"),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: map[string]interface{}{
					"query": map[string]interface{}{
						"type": "string", "description": "Termo de busca",
					},
				},
				Required: []string{"query"},
			},
		},
	},
	{
		OfTool: &anthropic.ToolParam{
			Name:        "read_url",
			Description: anthropic.String("Le e extrai o conteudo de uma URL"),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: map[string]interface{}{
					"url": map[string]interface{}{
						"type": "string", "description": "URL para ler",
					},
				},
				Required: []string{"url"},
			},
		},
	},
	{
		OfTool: &anthropic.ToolParam{
			Name:        "calculate",
			Description: anthropic.String("Realiza calculos matematicos"),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: map[string]interface{}{
					"expression": map[string]interface{}{
						"type": "string", "description": "Expressao matematica",
					},
				},
				Required: []string{"expression"},
			},
		},
	},
}

func executeTool(name string, inputData map[string]interface{}) string {
	switch name {
	case "search_web":
		results := []map[string]string{
			{"title": "PIB Brasil 2025", "url": "https://exemplo.com/pib",
				"snippet": "PIB do Brasil em 2025: R$ 11.2 trilhoes"},
			{"title": "Populacao Brasil", "url": "https://exemplo.com/pop",
				"snippet": "Populacao estimada: 215 milhoes"},
		}
		data, _ := json.Marshal(map[string]interface{}{"results": results})
		return string(data)
	case "read_url":
		return "Conteudo da pagina: PIB do Brasil em 2025 foi de R$ 11.2 trilhoes. Taxa de crescimento: 2.8%. Populacao: 215 milhoes."
	case "calculate":
		expr, _ := inputData["expression"].(string)
		// Simplificado - use um parser seguro em producao!
		return fmt.Sprintf("Resultado de %s = (calculado)", expr)
	default:
		return "Ferramenta nao encontrada"
	}
}

func runResearchAgent(question string) (string, error) {
	client := anthropic.NewClient()
	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock(question)),
	}

	const maxSafetyIterations = 50 // Safety net, NAO mecanismo primario

	for iteration := 1; iteration <= maxSafetyIterations; iteration++ {
		fmt.Printf("\n--- Iteracao %d ---\n", iteration)

		response, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
			Model:     anthropic.ModelClaudeSonnet4_20250514,
			MaxTokens: 4096,
			Tools:     tools,
			Messages:  messages,
			System: []anthropic.TextBlockParam{
				{Text: "Voce e um assistente de pesquisa. Use as ferramentas disponiveis para responder com dados precisos."},
			},
		})
		if err != nil {
			return "", fmt.Errorf("erro na API: %w", err)
		}

		fmt.Printf("stop_reason: %s\n", response.StopReason)
		fmt.Printf("Blocos de conteudo: %d\n", len(response.Content))

		// Decisao baseada UNICAMENTE em stop_reason
		if response.StopReason == "end_turn" {
			var final strings.Builder
			for _, block := range response.Content {
				if block.Type == "text" {
					final.WriteString(block.Text)
				}
			}
			return final.String(), nil
		}

		if response.StopReason == "tool_use" {
			// Anexa resposta completa do assistant
			messages = append(messages, response.ToParam())

			// Processa TODAS as tool calls
			var toolResults []anthropic.ContentBlockParamUnion
			for _, block := range response.Content {
				if block.Type == "tool_use" {
					var input map[string]interface{}
					_ = json.Unmarshal([]byte(block.Input.RawJSON()), &input)
					inputJSON, _ := json.Marshal(input)
					fmt.Printf("  Executando: %s(%s)\n", block.Name, string(inputJSON))
					result := executeTool(block.Name, input)
					toolResults = append(toolResults, anthropic.NewToolResultBlock(
						block.ID, result, false,
					))
				}
			}

			messages = append(messages, anthropic.NewUserMessage(toolResults...))
		}
	}

	return "ERRO: Limite de seguranca atingido (safety net). Investigue o loop.", nil
}

func main() {
	resposta, err := runResearchAgent(
		"Qual o PIB per capita do Brasil em 2025? Busque o PIB total e a populacao, depois calcule.",
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\n=== RESPOSTA FINAL ===")
	fmt.Println(resposta)
}
```

**Passo 2:** Execute e observe o log. Responda:

1. Quantas iteracoes o agente usou?
2. Em que ordem ele chamou as ferramentas?
3. Claude decidiu a ordem ou voce pre-definiu?
4. O que aconteceria se voce limitasse para `MAX_SAFETY_ITERATIONS = 2`?

---

### Lab 2: Diagnosticando o Bug de Terminacao Prematura

**Cenario:** Um desenvolvedor implementou um agente, mas ele termina antes de completar a tarefa. O usuario pede "Busque o preco do Bitcoin e do Ethereum e calcule a diferenca", mas o agente retorna apenas o texto introdutorio de Claude sem os dados.

**Codigo com bug:**

```python
def run_agent_buggy(user_message: str) -> str:
    messages = [{"role": "user", "content": user_message}]

    while True:
        response = client.messages.create(
            model="claude-sonnet-4-20250514",
            max_tokens=4096,
            tools=tools,
            messages=messages
        )

        # ===== BUG ESTA AQUI =====
        # O desenvolvedor verifica o PRIMEIRO bloco de conteudo
        if response.content[0].type == "text":
            return response.content[0].text
        # ==========================

        # Se nao era texto, processa ferramentas
        messages.append({"role": "assistant", "content": response.content})
        tool_results = []
        for block in response.content:
            if block.type == "tool_use":
                result = execute_tool(block.name, block.input)
                tool_results.append({
                    "type": "tool_result",
                    "tool_use_id": block.id,
                    "content": result
                })
        messages.append({"role": "user", "content": tool_results})

    return "Nao deveria chegar aqui"
```

### Versao em Go / Go Version - Lab 2 (Codigo com bug)

```go
func runAgentBuggy(userMessage string) (string, error) {
	client := anthropic.NewClient()
	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock(userMessage)),
	}

	for {
		response, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
			Model:     anthropic.ModelClaudeSonnet4_20250514,
			MaxTokens: 4096,
			Tools:     tools,
			Messages:  messages,
		})
		if err != nil {
			return "", err
		}

		// ===== BUG ESTA AQUI =====
		// O desenvolvedor verifica o PRIMEIRO bloco de conteudo
		if response.Content[0].Type == "text" {
			return response.Content[0].Text, nil
		}
		// ==========================

		// Se nao era texto, processa ferramentas
		messages = append(messages, response.ToParam())

		var toolResults []anthropic.ContentBlockParamUnion
		for _, block := range response.Content {
			if block.Type == "tool_use" {
				var input map[string]interface{}
				_ = json.Unmarshal([]byte(block.Input.RawJSON()), &input)
				result := executeTool(block.Name, input)
				toolResults = append(toolResults, anthropic.NewToolResultBlock(
					block.ID, result, false,
				))
			}
		}
		messages = append(messages, anthropic.NewUserMessage(toolResults...))
	}
}
```

**Exercicio:** Responda por escrito antes de ver a solucao:

1. Qual e exatamente o bug?
2. Por que Claude retorna texto junto com tool_use?
3. Qual resposta da API causaria o problema? Desenhe o JSON.
4. Como voce corrigiria? Escreva o codigo corrigido.

<details>
<summary>Clique para ver a analise do bug</summary>

**O bug:** A linha `if response.content[0].type == "text"` assume que se o primeiro bloco e texto, Claude terminou. Mas Claude frequentemente retorna texto explicativo ANTES das tool_use calls:

```json
{
  "content": [
    {"type": "text", "text": "Vou buscar os precos do Bitcoin e Ethereum..."},
    {"type": "tool_use", "id": "toolu_01", "name": "search_web",
     "input": {"query": "preco bitcoin hoje"}},
    {"type": "tool_use", "id": "toolu_02", "name": "search_web",
     "input": {"query": "preco ethereum hoje"}}
  ],
  "stop_reason": "tool_use"
}
```

O `content[0].type` e `"text"`, entao o codigo retorna "Vou buscar os precos do Bitcoin e Ethereum..." sem nunca executar as buscas.

**Correcao:** Substituir a verificacao de tipo de conteudo por verificacao de `stop_reason`:

```python
# CORRETO
if response.stop_reason == "end_turn":
    final = ""
    for block in response.content:
        if block.type == "text":
            final += block.text
    return final
```

### Versao em Go / Go Version - Correcao do Bug

```go
// CORRETO
if response.StopReason == "end_turn" {
    var final strings.Builder
    for _, block := range response.Content {
        if block.Type == "text" {
            final.WriteString(block.Text)
        }
    }
    return final.String(), nil
}
```

</details>

---

### Lab 3: Construindo Historico de Mensagens Correto

**Objetivo:** Entender a estrutura exata do historico de mensagens em um loop agentico.

**Exercicio:** Dado o cenario abaixo, escreva manualmente (sem rodar codigo) o array `messages` completo apos cada iteracao:

**Cenario:** Usuario pergunta "Quanto e 15% de 200? E 20% de 350?"

**Iteracao 1 - Request:**
```python
messages = [
    {"role": "user", "content": "Quanto e 15% de 200? E 20% de 350?"}
]
```

### Versao em Go / Go Version - Iteracao 1 Request
```go
messages := []anthropic.MessageParam{
    anthropic.NewUserMessage(anthropic.NewTextBlock("Quanto e 15% de 200? E 20% de 350?")),
}
```

**Iteracao 1 - Response de Claude:**
```json
{
  "content": [
    {"type": "text", "text": "Vou calcular os dois valores."},
    {"type": "tool_use", "id": "toolu_calc1", "name": "calculate",
     "input": {"expression": "200 * 0.15"}},
    {"type": "tool_use", "id": "toolu_calc2", "name": "calculate",
     "input": {"expression": "350 * 0.20"}}
  ],
  "stop_reason": "tool_use"
}
```

**Exercicio - Escreva o messages COMPLETO antes da Iteracao 2:**

<details>
<summary>Clique para ver a resposta</summary>

```python
messages = [
    # Mensagem original do usuario
    {"role": "user", "content": "Quanto e 15% de 200? E 20% de 350?"},

    # Resposta COMPLETA do assistant (texto + tool_use)
    {"role": "assistant", "content": [
        {"type": "text", "text": "Vou calcular os dois valores."},
        {"type": "tool_use", "id": "toolu_calc1", "name": "calculate",
         "input": {"expression": "200 * 0.15"}},
        {"type": "tool_use", "id": "toolu_calc2", "name": "calculate",
         "input": {"expression": "350 * 0.20"}}
    ]},

    # Resultados das ferramentas (role "user" com tool_result)
    {"role": "user", "content": [
        {"type": "tool_result", "tool_use_id": "toolu_calc1", "content": "30.0"},
        {"type": "tool_result", "tool_use_id": "toolu_calc2", "content": "70.0"}
    ]}
]
```

### Versao em Go / Go Version - Historico completo antes da Iteracao 2

```go
// Mensagem original do usuario
messages := []anthropic.MessageParam{
    anthropic.NewUserMessage(anthropic.NewTextBlock("Quanto e 15% de 200? E 20% de 350?")),
}

// Resposta COMPLETA do assistant (texto + tool_use) - anexada via response.ToParam()
// O SDK converte automaticamente os blocos de conteudo para o formato correto
messages = append(messages, response.ToParam())

// Resultados das ferramentas (role "user" com tool_result)
messages = append(messages, anthropic.NewUserMessage(
    anthropic.NewToolResultBlock("toolu_calc1", "30.0", false),
    anthropic.NewToolResultBlock("toolu_calc2", "70.0", false),
))
```

**Pontos criticos:**
- A resposta do assistant inclui TODOS os blocos (texto + tool_use), nao apenas os tool_use
- Os tool_results vao em uma UNICA mensagem role "user", nao em mensagens separadas
- Cada tool_result deve referenciar o `tool_use_id` correto
- A ordem dos tool_results deve corresponder aos tool_use_ids
- Em Go, `response.ToParam()` converte a resposta do assistant para o formato correto de mensagem

</details>

---

## Questoes de Simulado

### Questao 1

Um desenvolvedor implementou um agente que pesquisa dados financeiros. O agente usa o seguinte loop:

```python
while True:
    response = client.messages.create(model="claude-sonnet-4-20250514", ...)
    for block in response.content:
        if block.type == "text" and "analise completa" in block.text.lower():
            return block.text
    # ... processa ferramentas ...
```

O agente as vezes para prematuramente e outras vezes nao para nunca. Qual e a causa raiz?

A) O modelo nao foi instruido a dizer "analise completa" no system prompt, entao a verificacao falha de forma inconsistente.

B) A verificacao de terminacao usa parsing de linguagem natural em vez do campo `stop_reason`, que e o mecanismo confiavel para determinar quando o modelo terminou.

C) O loop deveria ter um limite maximo de iteracoes para garantir que sempre termine em tempo finito.

D) O bloco de texto deveria ser verificado com regex em vez de `in` para matching mais preciso da frase de terminacao.

<details>
<summary>Resposta</summary>

**B)** A verificacao de terminacao usa parsing de linguagem natural em vez do campo `stop_reason`, que e o mecanismo confiavel para determinar quando o modelo terminou.

**Por que as outras estao erradas:**
- **A)** Mesmo que o system prompt instruisse Claude a dizer "analise completa", linguagem natural continua ambigua - Claude poderia dizer "A analise completa mostra que preciso buscar mais dados" (usando a frase sem significar terminacao). O problema e o METODO, nao a instrucao.
- **C)** Limites de iteracao sao safety nets, nao solucoes para logica de terminacao incorreta. O loop nao para corretamente porque a condicao de parada esta errada.
- **D)** Regex mais preciso nao resolve o problema fundamental - linguagem natural nao e um sinal de controle confiavel. `stop_reason` existe exatamente para isso.

</details>

---

### Questao 2

Um agente recebe a seguinte resposta da API Claude:

```json
{
  "content": [
    {"type": "text", "text": "Encontrei informacoes relevantes. Vou analisar os dados..."},
    {"type": "tool_use", "id": "toolu_abc", "name": "analyze_data",
     "input": {"dataset": "vendas_2025"}}
  ],
  "stop_reason": "tool_use"
}
```

O codigo do agente e:

```python
if response.content[0].type == "text":
    return response.content[0].text
```

O que acontece?

A) O agente retorna o texto e depois executa a ferramenta em background, completando a tarefa normalmente.

B) O agente retorna "Encontrei informacoes relevantes. Vou analisar os dados..." sem nunca executar `analyze_data`, porque a verificacao de tipo do primeiro bloco ignora o `stop_reason` que indica trabalho pendente.

C) O agente lanca uma excecao porque `content[0]` nao pode ser do tipo "text" quando `stop_reason` e "tool_use".

D) O agente executa a ferramenta corretamente porque o Python processa todos os blocos de conteudo automaticamente antes de retornar.

<details>
<summary>Resposta</summary>

**B)** O agente retorna "Encontrei informacoes relevantes. Vou analisar os dados..." sem nunca executar `analyze_data`, porque a verificacao de tipo do primeiro bloco ignora o `stop_reason` que indica trabalho pendente.

**Por que as outras estao erradas:**
- **A)** Nao existe execucao em "background" - o `return` encerra a funcao imediatamente. As ferramentas so sao executadas se o codigo explicitamente as processa.
- **C)** A API Claude pode e frequentemente retorna texto junto com tool_use. Nao ha restricao que impeca isso. O texto geralmente e uma explicacao do que Claude esta prestes a fazer.
- **D)** Python nao processa automaticamente blocos de conteudo da API. O desenvolvedor e responsavel por iterar e executar cada ferramenta.

</details>

---

### Questao 3

Voce esta projetando um agente que executa tarefas complexas de analise de dados. A tarefa pode exigir entre 2 e 30 chamadas de ferramenta dependendo da complexidade. Qual abordagem e a MAIS adequada para controlar o loop?

A) Definir `max_iterations = 15` (media entre 2 e 30) como condicao primaria de parada, pois cobre a maioria dos casos de uso.

B) Usar `stop_reason` como mecanismo primario de terminacao, com um limite alto de seguranca (ex: 100 iteracoes) para prevenir loops infinitos causados por bugs.

C) Implementar um timer de 60 segundos - se o agente nao terminar nesse tempo, forcar parada e retornar resultados parciais ao usuario.

D) Analisar o conteudo de cada resposta e parar quando Claude produzir um paragrafo com mais de 100 palavras, indicando que esta gerando a resposta final.

<details>
<summary>Resposta</summary>

**B)** Usar `stop_reason` como mecanismo primario de terminacao, com um limite alto de seguranca (ex: 100 iteracoes) para prevenir loops infinitos causados por bugs.

**Por que as outras estao erradas:**
- **A)** Um cap de 15 iteracoes corta tarefas que precisam de 16-30 iteracoes. O cap nao deve ser o mecanismo PRIMARIO - deve ser um safety net com margem generosa.
- **C)** Timers como mecanismo de parada sao problematicos: tarefas complexas legitimamente demoram mais. Alem disso, nao ha relacao entre tempo e completude - o agente pode ter terminado 95% do trabalho quando o timer dispara.
- **D)** Contar palavras em paragrafos nao e um sinal de completude. Claude pode gerar texto longo como parte intermediaria da analise antes de chamar mais ferramentas.

</details>

---

### Questao 4

Em um loop agentico, apos receber uma resposta com `stop_reason: "tool_use"` contendo dois blocos `tool_use`, o desenvolvedor constroi a proxima mensagem assim:

```python
messages.append({"role": "user", "content": [
    {"type": "tool_result", "tool_use_id": "toolu_01", "content": "resultado 1"}
]})
messages.append({"role": "user", "content": [
    {"type": "tool_result", "tool_use_id": "toolu_02", "content": "resultado 2"}
]})
```

Qual problema este codigo causa?

A) Nenhum problema - a API aceita multiplas mensagens "user" consecutivas e processa corretamente os resultados.

B) A API rejeita a requisicao porque dois tool_results devem ser enviados em uma unica mensagem "user", e porque a resposta do assistant nao foi anexada ao historico antes dos tool_results.

C) Os resultados sao processados na ordem inversa, fazendo Claude associar "resultado 1" ao `toolu_02` e vice-versa.

D) A API aceita mas ignora silenciosamente o segundo tool_result, fazendo Claude pensar que a segunda ferramenta falhou.

<details>
<summary>Resposta</summary>

**B)** A API rejeita a requisicao porque dois tool_results devem ser enviados em uma unica mensagem "user", e porque a resposta do assistant nao foi anexada ao historico antes dos tool_results.

**Por que as outras estao erradas:**
- **A)** A API Messages exige alternancia user/assistant. Duas mensagens "user" consecutivas violam essa regra. Alem disso, o historico precisa da mensagem do assistant antes dos tool_results.
- **C)** tool_results sao associados por `tool_use_id`, nao por ordem. Mesmo que a ordem fosse trocada, os IDs garantiriam a associacao correta - mas isso e irrelevante porque o codigo falha antes.
- **D)** A API nao ignora silenciosamente - ela retorna um erro explicito quando o formato esta incorreto.

</details>

---

### Questao 5

Qual e a principal vantagem de decisoes dirigidas pelo modelo (model-driven) sobre arvores de decisao pre-configuradas em loops agenticos?

A) Decisoes dirigidas pelo modelo sao mais rapidas porque o modelo nao precisa processar as ferramentas, apenas escolhe-las.

B) O modelo pode adaptar sua estrategia dinamicamente com base nos resultados intermediarios, enquanto arvores pre-configuradas seguem caminhos fixos independente do contexto.

C) Arvores de decisao pre-configuradas nao conseguem usar ferramentas, apenas decisoes do modelo permitem tool use.

D) Decisoes dirigidas pelo modelo garantem que o agente sempre encontrara a resposta correta, eliminando erros de raciocinio.

<details>
<summary>Resposta</summary>

**B)** O modelo pode adaptar sua estrategia dinamicamente com base nos resultados intermediarios, enquanto arvores pre-configuradas seguem caminhos fixos independente do contexto.

**Por que as outras estao erradas:**
- **A)** Decisoes dirigidas pelo modelo nao sao mais rapidas - cada decisao requer uma chamada ao modelo. A vantagem e flexibilidade, nao velocidade.
- **C)** Arvores de decisao podem perfeitamente chamar ferramentas - elas apenas definem a ORDEM e CONDICOES de forma rigida no codigo, em vez de deixar o modelo decidir.
- **D)** Modelos podem cometer erros de raciocinio. A vantagem nao e eliminar erros, mas ter flexibilidade para adaptar a estrategia conforme novas informacoes surgem.

</details>

---

## Checkpoint Feynman

Antes de avancar para o proximo modulo, responda SEM consultar o material:

1. **Desenhe o ciclo de vida completo de um loop agentico.** Quais sao os passos desde o request ate a resposta final? Qual campo voce inspeciona para decidir o proximo passo?

2. **Explique com suas palavras por que checar `response.content[0].type == "text"` e perigoso.** De um exemplo concreto de resposta da API que quebraria esse codigo.

3. **Qual a diferenca entre um safety net de iteracoes e usar iteracoes como mecanismo primario de parada?** Por que o primeiro e aceitavel e o segundo nao?

4. **Por que a resposta do assistant deve ser anexada ao historico ANTES dos tool_results?** O que acontece se voce pular esse passo?

5. **Explique para alguem nao-tecnico: por que o agente deve ouvir o "sinal da cozinha" em vez de olhar a "cor do prato"?** (Use a analogia do garcom.)

Se voce nao conseguiu responder alguma pergunta com confianca, releia a secao correspondente antes de prosseguir.

<details>
<summary>Gabarito resumido</summary>

1. Request -> Claude processa -> inspeciona `stop_reason` -> se "tool_use": executa ferramentas, anexa assistant + tool_results ao historico, envia de volta -> se "end_turn": extrai texto final, termina.

2. Claude pode retornar texto E tool_use na mesma resposta. Exemplo: `[text: "Vou buscar...", tool_use: search_web]` com `stop_reason: "tool_use"`. Checar content[0].type == "text" retornaria o texto introdutorio sem executar a busca.

3. Safety net: limite alto (ex: 100) que so dispara se houver bug, nao interfere no uso normal. Mecanismo primario: limite baseado em estimativa (ex: 10) que corta trabalho legitimo ou permite iteracoes desnecessarias. O primeiro protege contra bugs; o segundo substitui incorretamente a logica de terminacao.

4. A API exige alternancia user/assistant. Sem a mensagem do assistant, voce teria duas mensagens "user" consecutivas (a original e os tool_results), causando erro. Alem disso, Claude precisa ver seu proprio raciocinio anterior para manter coerencia.

5. O garcom nao precisa ser especialista em culinaria para saber se o prato esta pronto - a cozinha sempre diz claramente "preciso de mais ingrediente" ou "pode servir". Tentar adivinhar pela aparencia do prato e arriscado porque um prato pode parecer pronto mas precisar de mais tempero, ou parecer incompleto mas estar finalizado de proposito.

</details>
