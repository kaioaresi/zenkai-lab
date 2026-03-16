# Modulo 23 - Batch Processing (Task Statement 4.5)

> Dominio 4: Prompt Engineering & Structured Output (20% do exame)

---

## Pergunta Gatilho

Seu gerente propoe migrar TODAS as chamadas a API do Claude para a Batches API para economizar 50%. A equipe processa 200 faturas por dia (relatorio noturno) e tambem faz code review automatico em cada PR antes do merge. Voce concorda com a proposta? Por que?

---

## Analogia Feynman

Imagine dois servicos de lavanderia:

**Lavanderia expressa (API sincrona):** Voce entrega a roupa, espera 1 hora, e leva para casa. Custa R$50. Voce usa quando precisa da camisa para uma reuniao a tarde.

**Lavanderia economica (Batches API):** Voce entrega a roupa, eles processam quando tiverem capacidade, e devolvem em ate 24 horas. Custa R$25 (50% de desconto). Voce usa para lavar lencois no fim de semana.

Agora imagine seu gerente dizendo: "Vamos usar so a lavanderia economica para tudo! 50% de desconto!" O problema: quando voce precisa da camisa para a reuniao das 14h e entregou as 10h, pode receber so as 22h. A economia de R$25 nao vale o custo de ir a reuniao sem camisa.

**Batches API = lavanderia economica.** Perfeita para trabalhos que podem esperar. Desastrosa para trabalhos que bloqueiam o proximo passo.

---

## Teoria (30%)

### Message Batches API: Caracteristicas Fundamentais

| Caracteristica | Valor |
|---------------|-------|
| Economia | **50% de desconto** em relacao a API sincrona |
| Tempo de processamento | Ate **24 horas** (sem SLA de latencia) |
| Processamento multi-turn | **NAO suportado** (sem tool calling multi-turn) |
| Identificacao | Via **custom_id** por request individual |
| Limite de requests | Ate **10.000 requests** por batch |
| Resultado | Cada request tem resultado individual (sucesso/falha) |

### Regra de Matching: Sincrono vs Batch

```
SINCRONO (API padrao) -- workflow BLOQUEANTE:
- Alguem ou algo esta ESPERANDO o resultado
- Exemplos: code review pre-merge, chatbot, resposta a usuario,
  CI/CD gates, auto-complete de codigo

BATCH (Batches API) -- workflow TOLERANTE A LATENCIA:
- O resultado sera consumido DEPOIS (horas/dia seguinte)
- Exemplos: relatorio noturno, auditoria semanal, processamento de backlog,
  classificacao de documentos em massa, migracao de dados
```

**A regra e simples:**
- Se alguem (humano ou sistema) esta ESPERANDO o resultado -> **Sincrono**
- Se o resultado sera consumido DEPOIS (horas/dia seguinte) -> **Batch**

### Estrutura da Batches API

**Criando um batch:**
```python
import anthropic

client = anthropic.Anthropic()

# Cada request no batch tem um custom_id unico
requests = [
    {
        "custom_id": "invoice-2024-001",
        "params": {
            "model": "claude-sonnet-4-20250514",
            "max_tokens": 4096,
            "messages": [
                {"role": "user", "content": "Extraia os dados desta fatura:\n\n" + invoice_001_text}
            ],
            "tools": invoice_tools,
            "tool_choice": {"type": "tool", "name": "extract_invoice"}
        }
    },
    {
        "custom_id": "invoice-2024-002",
        "params": {
            "model": "claude-sonnet-4-20250514",
            "max_tokens": 4096,
            "messages": [
                {"role": "user", "content": "Extraia os dados desta fatura:\n\n" + invoice_002_text}
            ],
            "tools": invoice_tools,
            "tool_choice": {"type": "tool", "name": "extract_invoice"}
        }
    }
    # ... ate 10.000 requests
]

# Criar o batch
batch = client.messages.batches.create(requests=requests)
print(f"Batch ID: {batch.id}")
print(f"Status: {batch.processing_status}")
```

**Consultando status:**
```python
# Verificar status do batch
batch_status = client.messages.batches.retrieve(batch.id)
print(f"Status: {batch_status.processing_status}")
# processing_status: "in_progress", "ended"
# request_counts: succeeded, errored, canceled, expired
```

### Versao em Go / Go Version - Criando e Consultando Batch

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

	invoice001Text := "..." // conteudo da fatura 1
	invoice002Text := "..." // conteudo da fatura 2

	invoiceSchema := json.RawMessage(`{
		"type": "object",
		"required": ["vendor_name", "total_amount"],
		"properties": {
			"vendor_name": {"type": "string"},
			"total_amount": {"type": "number"},
			"due_date": {"type": ["string", "null"]}
		}
	}`)

	tools := []anthropic.ToolUnionParam{
		{
			OfTool: &anthropic.ToolParam{
				Name:        "extract_invoice",
				Description: anthropic.String("Extrai dados estruturados de uma fatura"),
				InputSchema: invoiceSchema,
			},
		},
	}

	// Criar o batch com custom_id unico por request
	batch, err := client.Messages.Batches.New(context.TODO(), anthropic.MessageBatchNewParams{
		Requests: []anthropic.MessageBatchIndividualRequestParam{
			{
				CustomID: "invoice-2024-001",
				Params: anthropic.MessageNewParams{
					Model:     anthropic.ModelClaude3_5Sonnet20241022,
					MaxTokens: 4096,
					Tools:     tools,
					ToolChoice: anthropic.ToolChoice{
						Type: anthropic.ToolChoiceTypeTool,
						Name: "extract_invoice",
					},
					Messages: []anthropic.MessageParam{
						anthropic.NewUserMessage(
							anthropic.NewTextBlock("Extraia os dados desta fatura:\n\n" + invoice001Text),
						),
					},
				},
			},
			{
				CustomID: "invoice-2024-002",
				Params: anthropic.MessageNewParams{
					Model:     anthropic.ModelClaude3_5Sonnet20241022,
					MaxTokens: 4096,
					Tools:     tools,
					ToolChoice: anthropic.ToolChoice{
						Type: anthropic.ToolChoiceTypeTool,
						Name: "extract_invoice",
					},
					Messages: []anthropic.MessageParam{
						anthropic.NewUserMessage(
							anthropic.NewTextBlock("Extraia os dados desta fatura:\n\n" + invoice002Text),
						),
					},
				},
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Batch ID: %s\n", batch.ID)
	fmt.Printf("Status: %s\n", batch.ProcessingStatus)

	// Consultar status do batch
	batchStatus, err := client.Messages.Batches.Get(context.TODO(), batch.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Status: %s\n", batchStatus.ProcessingStatus)
}
```

**Recuperando resultados:**
```python
# Iterar sobre resultados quando batch terminar
for result in client.messages.batches.results(batch.id):
    custom_id = result.custom_id
    if result.result.type == "succeeded":
        message = result.result.message
        # Processar resposta normalmente
        for block in message.content:
            if block.type == "tool_use":
                invoice_data = block.input
                save_extraction(custom_id, invoice_data)
    elif result.result.type == "errored":
        error = result.result.error
        log_failure(custom_id, error)
    elif result.result.type == "expired":
        log_expired(custom_id)
```

### Versao em Go / Go Version - Recuperando Resultados

```go
// Iterar sobre resultados quando batch terminar
results := client.Messages.Batches.Results(context.TODO(), batch.ID)
for results.Next() {
	entry := results.Current()
	customID := entry.CustomID

	switch entry.Result.Type {
	case "succeeded":
		msg := entry.Result.Message
		for _, block := range msg.Content {
			if block.Type == "tool_use" {
				invoiceData := block.Input
				saveExtraction(customID, invoiceData)
			}
		}
	case "errored":
		logFailure(customID, entry.Result.Error)
	case "expired":
		logExpired(customID)
	}
}
if err := results.Err(); err != nil {
	log.Fatalf("Erro ao iterar resultados: %v", err)
}
```

### Tratamento de Falhas com custom_id

O `custom_id` e o mecanismo que permite:
1. **Identificar** qual request especifica falhou
2. **Resubmeter** apenas as falhas (nao o batch inteiro)
3. **Correlacionar** resultado com o documento original

```python
def handle_batch_results(batch_id: str, original_documents: dict):
    succeeded = []
    failed = []
    expired = []

    for result in client.messages.batches.results(batch_id):
        if result.result.type == "succeeded":
            succeeded.append(result.custom_id)
        elif result.result.type == "errored":
            failed.append({
                "custom_id": result.custom_id,
                "error": result.result.error
            })
        elif result.result.type == "expired":
            expired.append(result.custom_id)

    print(f"Sucesso: {len(succeeded)}, Falhas: {len(failed)}, Expirados: {len(expired)}")

    # Resubmeter APENAS falhas -- usar custom_id para buscar documento original
    if failed:
        retry_requests = []
        for f in failed:
            doc = original_documents[f["custom_id"]]
            retry_requests.append({
                "custom_id": f["custom_id"],  # mesmo custom_id para rastreamento
                "params": {
                    "model": "claude-sonnet-4-20250514",
                    "max_tokens": 4096,
                    "messages": [
                        {"role": "user", "content": f"Extraia os dados desta fatura:\n\n{doc}"}
                    ],
                    "tools": invoice_tools,
                    "tool_choice": {"type": "tool", "name": "extract_invoice"}
                }
            })
        retry_batch = client.messages.batches.create(requests=retry_requests)
        print(f"Retry batch criado: {retry_batch.id}")

    return succeeded, failed, expired
```

### Versao em Go / Go Version - Tratamento de Falhas

```go
type FailedRequest struct {
	CustomID string
	Error    interface{}
}

func handleBatchResults(client *anthropic.Client, batchID string, originalDocuments map[string]string, tools []anthropic.ToolUnionParam) ([]string, []FailedRequest, []string) {
	var succeeded []string
	var failed []FailedRequest
	var expired []string

	results := client.Messages.Batches.Results(context.TODO(), batchID)
	for results.Next() {
		entry := results.Current()
		switch entry.Result.Type {
		case "succeeded":
			succeeded = append(succeeded, entry.CustomID)
		case "errored":
			failed = append(failed, FailedRequest{CustomID: entry.CustomID, Error: entry.Result.Error})
		case "expired":
			expired = append(expired, entry.CustomID)
		}
	}

	fmt.Printf("Sucesso: %d, Falhas: %d, Expirados: %d\n", len(succeeded), len(failed), len(expired))

	// Resubmeter APENAS falhas -- usar custom_id para buscar documento original
	if len(failed) > 0 {
		var retryRequests []anthropic.MessageBatchIndividualRequestParam
		for _, f := range failed {
			doc := originalDocuments[f.CustomID]
			retryRequests = append(retryRequests, anthropic.MessageBatchIndividualRequestParam{
				CustomID: f.CustomID,
				Params: anthropic.MessageNewParams{
					Model:     anthropic.ModelClaude3_5Sonnet20241022,
					MaxTokens: 4096,
					Tools:     tools,
					ToolChoice: anthropic.ToolChoice{
						Type: anthropic.ToolChoiceTypeTool,
						Name: "extract_invoice",
					},
					Messages: []anthropic.MessageParam{
						anthropic.NewUserMessage(
							anthropic.NewTextBlock("Extraia os dados desta fatura:\n\n" + doc),
						),
					},
				},
			})
		}
		retryBatch, err := client.Messages.Batches.New(context.TODO(), anthropic.MessageBatchNewParams{
			Requests: retryRequests,
		})
		if err != nil {
			log.Printf("Erro ao criar retry batch: %v", err)
		} else {
			fmt.Printf("Retry batch criado: %s\n", retryBatch.ID)
		}
	}

	return succeeded, failed, expired
}
```

### Estrategia: Refinar Prompt em Amostra Antes de Escalar

Antes de enviar 10.000 requests em batch, SEMPRE:

1. **Testar com 10-20 documentos** via API sincrona
2. **Validar a qualidade** dos resultados
3. **Refinar o prompt** se necessario
4. **Depois** enviar o batch completo

Isso evita desperdicar o batch inteiro com um prompt ruim. Mesmo com 50% de desconto, 10.000 requests com resultado inutil e 100% de desperdicio.

---

## Armadilhas do Exame

1. **"Batch para tudo = 50% de economia"**: ERRADO. Batch para workflows bloqueantes destroi produtividade. A economia so vale para workflows tolerantes a latencia.

2. **"Batch suporta multi-turn tool calling"**: ERRADO. Batches API NAO suporta chamadas multi-turn. Cada request e uma mensagem independente. Se voce precisa de tool calling com multiplos turnos (agentic loops), use API sincrona.

3. **"Resubmeter o batch inteiro quando ha falhas"**: ERRADO. Use custom_id para identificar falhas e resubmeter APENAS as requests que falharam.

4. **"Enviar 10.000 requests sem testar o prompt"**: ERRADO. Sempre teste com amostra pequena via API sincrona antes de escalar para batch.

5. **"Batch tem SLA de latencia"**: ERRADO. O processamento pode levar de minutos a 24 horas. Nao ha garantia de quando o resultado estara disponivel.

---

## Lab Pratico (70%)

### Lab 1: Classificando Workflows -- Sincrono vs Batch

**Tarefa:** Para cada cenario abaixo, classifique como SINCRONO ou BATCH e justifique:

| # | Cenario | Sincrono/Batch? | Justificativa |
|---|---------|----------------|---------------|
| 1 | Code review automatico que bloqueia merge de PR | | |
| 2 | Classificacao de 5.000 tickets de suporte antigos para gerar relatorio mensal | | |
| 3 | Chatbot de atendimento ao cliente respondendo em tempo real | | |
| 4 | Extracao de dados de 300 faturas para conciliacao contabil no dia seguinte | | |
| 5 | Validacao de configuracao Terraform antes de `terraform apply` | | |
| 6 | Geracao de resumos de 1.000 artigos para newsletter semanal | | |
| 7 | Analise de sentimento em tweets coletados na ultima semana | | |
| 8 | Auto-complete de codigo em IDE enquanto o desenvolvedor digita | | |

**Resultado esperado:**
- Sincrono: 1, 3, 5, 8 (alguem/algo esta esperando)
- Batch: 2, 4, 6, 7 (resultado consumido depois)

---

### Lab 2: Construindo um Batch Pipeline Completo

**Tarefa:** Implemente um pipeline completo de batch processing para extracao de faturas.

**Requisitos:**
1. Crie 5 faturas de teste com formatos variados (use as dos modulos anteriores)
2. Monte o batch com `custom_id` baseado no numero da fatura
3. Envie o batch (ou simule a estrutura se nao tiver acesso a API)
4. Implemente o handler de resultados com separacao: sucesso/falha/expirado
5. Implemente resubmissao de falhas

**Estrutura do codigo:**
```python
def build_batch_requests(invoices: list[dict]) -> list[dict]:
    """
    invoices: [{"id": "INV-001", "text": "..."}, ...]
    returns: lista de requests formatadas com custom_id
    """
    requests = []
    for inv in invoices:
        requests.append({
            "custom_id": inv["id"],
            "params": {
                "model": "claude-sonnet-4-20250514",
                "max_tokens": 4096,
                "messages": [
                    {"role": "user", "content": f"Extraia os dados:\n\n{inv['text']}"}
                ],
                "tools": invoice_tools,
                "tool_choice": {"type": "tool", "name": "extract_invoice"}
            }
        })
    return requests


def process_results(batch_id: str) -> dict:
    """Separa resultados em succeeded/failed/expired."""
    results = {"succeeded": [], "failed": [], "expired": []}

    for result in client.messages.batches.results(batch_id):
        if result.result.type == "succeeded":
            # Extrair dados da tool_use
            data = None
            for block in result.result.message.content:
                if block.type == "tool_use":
                    data = block.input
            results["succeeded"].append({"custom_id": result.custom_id, "data": data})
        elif result.result.type == "errored":
            results["failed"].append({"custom_id": result.custom_id, "error": str(result.result.error)})
        elif result.result.type == "expired":
            results["expired"].append(result.custom_id)

    return results


def retry_failed(failed: list[dict], original_invoices: dict) -> str:
    """Resubmete apenas as falhas. Retorna novo batch_id."""
    retry_reqs = []
    for f in failed:
        doc = original_invoices[f["custom_id"]]
        retry_reqs.append({
            "custom_id": f["custom_id"],
            "params": {
                "model": "claude-sonnet-4-20250514",
                "max_tokens": 4096,
                "messages": [
                    {"role": "user", "content": f"Extraia os dados:\n\n{doc}"}
                ],
                "tools": invoice_tools,
                "tool_choice": {"type": "tool", "name": "extract_invoice"}
            }
        })
    batch = client.messages.batches.create(requests=retry_reqs)
    return batch.id
```

### Versao em Go / Go Version - Pipeline Completo do Lab

```go
type Invoice struct {
	ID   string
	Text string
}

func buildBatchRequests(invoices []Invoice, tools []anthropic.ToolUnionParam) []anthropic.MessageBatchIndividualRequestParam {
	var requests []anthropic.MessageBatchIndividualRequestParam
	for _, inv := range invoices {
		requests = append(requests, anthropic.MessageBatchIndividualRequestParam{
			CustomID: inv.ID,
			Params: anthropic.MessageNewParams{
				Model:     anthropic.ModelClaude3_5Sonnet20241022,
				MaxTokens: 4096,
				Tools:     tools,
				ToolChoice: anthropic.ToolChoice{
					Type: anthropic.ToolChoiceTypeTool,
					Name: "extract_invoice",
				},
				Messages: []anthropic.MessageParam{
					anthropic.NewUserMessage(
						anthropic.NewTextBlock("Extraia os dados:\n\n" + inv.Text),
					),
				},
			},
		})
	}
	return requests
}

type BatchResults struct {
	Succeeded []struct {
		CustomID string
		Data     interface{}
	}
	Failed []struct {
		CustomID string
		Error    string
	}
	Expired []string
}

func processResults(client *anthropic.Client, batchID string) BatchResults {
	var results BatchResults

	iter := client.Messages.Batches.Results(context.TODO(), batchID)
	for iter.Next() {
		entry := iter.Current()
		switch entry.Result.Type {
		case "succeeded":
			var data interface{}
			for _, block := range entry.Result.Message.Content {
				if block.Type == "tool_use" {
					data = block.Input
				}
			}
			results.Succeeded = append(results.Succeeded, struct {
				CustomID string
				Data     interface{}
			}{CustomID: entry.CustomID, Data: data})
		case "errored":
			results.Failed = append(results.Failed, struct {
				CustomID string
				Error    string
			}{CustomID: entry.CustomID, Error: fmt.Sprintf("%v", entry.Result.Error)})
		case "expired":
			results.Expired = append(results.Expired, entry.CustomID)
		}
	}
	return results
}

func retryFailed(client *anthropic.Client, failed []struct{ CustomID, Error string }, originalInvoices map[string]string, tools []anthropic.ToolUnionParam) string {
	var retryReqs []anthropic.MessageBatchIndividualRequestParam
	for _, f := range failed {
		doc := originalInvoices[f.CustomID]
		retryReqs = append(retryReqs, anthropic.MessageBatchIndividualRequestParam{
			CustomID: f.CustomID,
			Params: anthropic.MessageNewParams{
				Model:     anthropic.ModelClaude3_5Sonnet20241022,
				MaxTokens: 4096,
				Tools:     tools,
				ToolChoice: anthropic.ToolChoice{
					Type: anthropic.ToolChoiceTypeTool,
					Name: "extract_invoice",
				},
				Messages: []anthropic.MessageParam{
					anthropic.NewUserMessage(
						anthropic.NewTextBlock("Extraia os dados:\n\n" + doc),
					),
				},
			},
		})
	}
	batch, err := client.Messages.Batches.New(context.TODO(), anthropic.MessageBatchNewParams{
		Requests: retryReqs,
	})
	if err != nil {
		log.Fatalf("Erro ao criar retry batch: %v", err)
	}
	return batch.ID
}
```

---

### Lab 3: Teste de Prompt em Amostra

**Tarefa:** Simule o workflow de "testar antes de escalar":

1. Pegue 3 faturas do Lab anterior (amostra)
2. Execute via API sincrona (nao batch)
3. Valide os resultados:
   - Todos os campos foram extraidos corretamente?
   - Ha fabricacao de dados?
   - O formato esta consistente?
4. Se encontrar problemas, ajuste o prompt
5. Re-execute a amostra e valide novamente
6. Quando a amostra estiver satisfatoria, documente que o prompt esta pronto para batch

**Template de validacao:**
```markdown
## Validacao de Prompt Pre-Batch

### Prompt versao: v3
### Data: YYYY-MM-DD
### Amostra: 3 de 500 faturas

| Fatura | vendor_name | total_amount | due_date | line_items | Problemas |
|--------|-------------|-------------|----------|------------|-----------|
| INV-001 | OK | OK | OK | OK | Nenhum |
| INV-002 | OK | ERRADO (R$1.200 vs R$1.000) | NULL (correto) | OK | Total inclui imposto |
| INV-003 | OK | OK | FABRICADO | OK | Data inventada |

### Decisao: Ajustar prompt para campo due_date (tornar nullable) antes de batch.
```

---

### Lab 4: Analise de Custo -- Batch vs Sincrono

**Tarefa:** Calcule o custo comparativo para o cenario real:

**Dados:**
- 500 faturas por dia
- Prompt medio: 2.000 tokens de input + 800 tokens de output
- Preco Sonnet (sincrono): $3.00 / 1M input tokens, $15.00 / 1M output tokens
- Preco Sonnet (batch): 50% de desconto

**Calcule:**
1. Custo diario sincrono:
   - Input: 500 * 2.000 = 1.000.000 tokens * $3.00/1M = $3.00
   - Output: 500 * 800 = 400.000 tokens * $15.00/1M = $6.00
   - Total diario sincrono: $9.00
2. Custo diario batch:
   - $9.00 * 0.50 = $4.50
3. Economia diaria: $4.50 | Economia mensal (22 dias): $99.00
4. Para cenario hibrido: code review (20 PRs/dia, sincrono) + faturas (500/dia, batch)
   - Calcule ambos e determine o custo otimizado

---

## Questoes de Simulado

### Questao 1

Um gerente propoe migrar TODAS as chamadas a API do Claude para a Message Batches API para obter 50% de economia. O sistema processa: (1) code reviews automaticos que bloqueiam merge de PRs e (2) extracao de dados de 500 faturas para relatorio noturno. Qual e a recomendacao correta?

A) Migrar tudo para Batches API. A economia de 50% justifica o ajuste nos workflows.

B) Manter tudo sincrono. A Batches API nao suporta tool_use, entao nao funcionaria para extracao de faturas.

C) Manter code reviews em API sincrona (workflow bloqueante) e migrar extracao de faturas para Batches API (tolerante a latencia).

D) Migrar code reviews para Batches API (mais tempo = analise mais profunda) e manter faturas sincrono (precisa de tool_use multi-turn).

<details>
<summary>Resposta</summary>

**C) Manter code reviews em API sincrona (workflow bloqueante) e migrar extracao de faturas para Batches API (tolerante a latencia).**

- A) ERRADO: Migrar tudo ignora que code reviews bloqueiam o merge. Desenvolvedores ficariam esperando ate 24h por um review. A economia nao compensa a perda de produtividade.
- B) ERRADO: Batches API SUPORTA tool_use (single-turn). O que nao suporta e multi-turn tool calling. Extracao de faturas com tool_use funciona em batch.
- C) CERTO: Workflows bloqueantes (code review pre-merge) precisam de API sincrona. Workflows tolerantes a latencia (relatorio noturno) se beneficiam do desconto de 50% da Batches API.
- D) ERRADO: Mais tempo de processamento em batch NAO significa analise mais profunda. Batch e sobre escalonamento e custo, nao qualidade. E a justificativa esta invertida.

</details>

### Questao 2

Ao processar um batch de 500 faturas, 15 requests falham. Qual e a abordagem correta para lidar com as falhas?

A) Resubmeter o batch inteiro (500 requests) para garantir consistencia nos resultados.

B) Identificar as 15 requests falhas pelo custom_id, analisar o erro, e resubmeter apenas essas 15 em um novo batch.

C) Ignorar as 15 falhas e processar apenas os 485 resultados bem-sucedidos.

D) Aumentar max_tokens e resubmeter o batch inteiro para evitar truncamento.

<details>
<summary>Resposta</summary>

**B) Identificar as 15 requests falhas pelo custom_id, analisar o erro, e resubmeter apenas essas 15 em um novo batch.**

- A) ERRADO: Resubmeter 500 requests quando apenas 15 falharam e desperdicio de custo (485 requests desnecessarias) e tempo.
- B) CERTO: custom_id permite identificar exatamente quais requests falharam. Analisar o erro pode revelar se e um problema do documento (corrompido) ou do prompt (precisa ajuste). Resubmeter apenas as falhas e eficiente.
- C) ERRADO: Ignorar 3% das faturas pode causar problemas na conciliacao contabil. Falhas devem ser investigadas.
- D) ERRADO: Assumir truncamento sem analisar o erro e um chute. As falhas podem ter causas variadas (documento corrompido, timeout, rate limit).

</details>

### Questao 3

Antes de enviar um batch de 10.000 documentos para classificacao, qual e a melhor pratica?

A) Enviar o batch completo imediatamente para obter resultados o mais rapido possivel.

B) Testar o prompt com 10-20 documentos via API sincrona, validar resultados, refinar se necessario, e depois enviar o batch.

C) Enviar o batch com max_retries=10 para garantir que erros sejam corrigidos automaticamente.

D) Dividir em 10 batches de 1.000 e enviar todos simultaneamente para paralelizar.

<details>
<summary>Resposta</summary>

**B) Testar o prompt com 10-20 documentos via API sincrona, validar resultados, refinar se necessario, e depois enviar o batch.**

- A) ERRADO: Enviar 10.000 requests com um prompt nao testado pode resultar em 100% de resultados inuteis. Mesmo com 50% de desconto, o custo de um batch inteiro desperdicado e significativo.
- B) CERTO: Testar com amostra pequena via sincrono permite iteracao rapida no prompt. Validar resultados manualmente garante qualidade. So escalar quando o prompt estiver calibrado.
- C) ERRADO: Batches API nao tem mecanismo nativo de retry. Retries devem ser implementados pelo caller apos o batch terminar.
- D) ERRADO: Dividir sem testar primeiro ainda desperdicaria recursos se o prompt estiver ruim. A prioridade e validar o prompt, nao paralelizar o envio.

</details>

---

## Checkpoint Feynman

Responda SEM consultar o material:

1. **Quais sao as 3 caracteristicas fundamentais da Batches API?** (economia, tempo, limitacao principal)

2. **Como voce decide entre sincrono e batch?** Descreva a regra de decisao com exemplos.

3. **O que e custom_id e por que e essencial?** Liste 3 funcoes que ele habilita.

4. **Por que testar com amostra antes de escalar?** Explique o risco de enviar batch sem testar.

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

<details>
<summary>Gabarito Resumido</summary>

1. **3 caracteristicas**: (1) 50% de desconto em relacao a API sincrona, (2) processamento em ate 24 horas sem SLA de latencia, (3) NAO suporta multi-turn tool calling -- cada request e independente.

2. **Regra de decisao**: Se alguem (humano ou sistema) esta ESPERANDO o resultado -> sincrono. Se o resultado sera consumido DEPOIS -> batch. Exemplos: code review pre-merge = sincrono (dev esperando). Relatorio noturno de faturas = batch (consumido na manha seguinte).

3. **custom_id**: Identificador unico por request no batch. Funcoes: (1) Identificar qual request falhou, (2) Correlacionar resultado com documento original, (3) Resubmeter apenas falhas sem duplicar requests bem-sucedidas.

4. **Risco**: Um prompt ruim aplicado a 10.000 requests = 10.000 resultados inuteis. Mesmo com 50% desconto, e 100% de desperdicio. Testar com 10-20 docs via sincrono permite iteracao rapida no prompt com custo minimo. So escalar quando a qualidade estiver validada.

</details>
