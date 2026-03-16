# Modulo 22 - Loops de Validacao-Retry (Task Statement 4.4)

> Dominio 4: Prompt Engineering & Structured Output (20% do exame)

---

## Pergunta Gatilho

Voce implementou extracao de dados de contratos usando tool_use. O JSON sempre vem sintaticamente correto, mas em 20% dos casos o campo `total_value` nao bate com a soma dos `line_items`, e em 10% o campo `start_date` e posterior ao `end_date`. Voce nao pode adicionar mais campos ao schema porque o problema e SEMANTICO, nao estrutural. Como voce corrige esses erros sem intervencao humana?

---

## Analogia Feynman

Imagine um professor corrigindo provas. Ele tem duas abordagens:

**Abordagem 1 -- Corrigir e devolver sem feedback:**
O aluno entrega a prova com erros. O professor marca "ERRADO" e devolve. O aluno refaz sem saber O QUE errou. Resultado: mesmos erros repetidos.

**Abordagem 2 -- Corrigir COM feedback especifico:**
O aluno entrega a prova. O professor marca: "Questao 3: voce escreveu que a soma e R$1.200, mas os itens somam R$1.500. Confira a conta." O aluno refaz com foco no erro especifico. Resultado: correcao eficaz.

Loops de validacao-retry sao a Abordagem 2. Voce valida o output, identifica o erro ESPECIFICO, e reenvia para Claude com: (1) o documento original, (2) a extracao que falhou, e (3) o erro de validacao detalhado. Claude corrige com foco.

---

## Teoria (30%)

### O Padrao Retry-with-Error-Feedback

O loop de validacao-retry eficaz tem 3 componentes obrigatorios na mensagem de retry:

```
[1] Documento Original
        |
        v
[2] Claude extrai dados (primeira tentativa)
        |
        v
[3] Validacao programatica (codigo, nao Claude)
        |
    Passou? -> Aceitar resultado
        |
    Falhou? -> Construir mensagem de erro ESPECIFICA
        |
        v
[4] Re-enviar: documento original + extracao falha + erro especifico
        |
        v
[5] Claude corrige com base no feedback
        |
        v
[6] Re-validar (max 2-3 tentativas)
```

**O ponto critico:** Na etapa 4, voce envia TRES coisas:
1. O documento original (para Claude re-consultar a fonte)
2. A extracao que falhou (para Claude ver o que fez)
3. O erro ESPECIFICO da validacao (para Claude saber O QUE corrigir)

### Fronteira de Eficacia: Quando Retry Funciona vs Quando Nao Funciona

Este e o conceito mais testado no exame para este Task Statement:

| Tipo de Erro | Retry EFICAZ? | Por Que |
|-------------|---------------|---------|
| Formato incorreto (data DD/MM/YYYY em vez de YYYY-MM-DD) | SIM | Erro mecanico, correcao direta |
| Valor no campo errado (CNPJ do fornecedor no campo do cliente) | SIM | Erro de posicionamento, re-leitura corrige |
| Soma dos itens != total | SIM | Erro de calculo/transcricao, feedback especifico guia correcao |
| Tipo de dado errado (string em vez de number) | SIM | Erro de formato, correcao trivial |
| **Informacao genuinamente ausente** | **NAO** | **Dado nao existe no documento. Retry nao cria informacao.** |
| **Documento ilegivel/corrompido** | **NAO** | **Problema de input, nao de processamento.** |
| **Ambiguidade real no documento** | **NAO** | **Duas interpretacoes validas. Retry pode oscilar entre elas.** |

**Regra de ouro para o exame:** Se a informacao NAO EXISTE no documento, retry e inutil. Claude nao vai "encontrar" algo que nao esta la. O retry so funciona para erros de PROCESSAMENTO, nao para ausencia de DADOS.

### Implementacao do Retry com Feedback

```python
import anthropic
import json

client = anthropic.Anthropic()

def extract_with_retry(document: str, tools: list, max_retries: int = 2):
    messages = [
        {"role": "user", "content": f"Extraia os dados desta fatura:\n\n{document}"}
    ]

    for attempt in range(max_retries + 1):
        response = client.messages.create(
            model="claude-sonnet-4-20250514",
            max_tokens=4096,
            tools=tools,
            tool_choice={"type": "tool", "name": "extract_invoice"},
            messages=messages
        )

        # Extrair resultado
        result = None
        for block in response.content:
            if block.type == "tool_use":
                result = block.input
                tool_use_id = block.id

        # Validar
        errors = validate_extraction(result, document)

        if not errors:
            return {"status": "success", "data": result, "attempts": attempt + 1}

        if attempt < max_retries:
            # Construir feedback de erro especifico
            error_feedback = format_validation_errors(errors)

            # Adicionar ao historico: resposta do Claude + feedback
            messages.append({"role": "assistant", "content": response.content})
            messages.append({
                "role": "user",
                "content": f"""A extracao anterior tem os seguintes erros de validacao:

{error_feedback}

Por favor, re-analise o documento original e corrija APENAS os campos com erro.
Mantenha os campos que estavam corretos."""
            })

    return {"status": "failed", "data": result, "errors": errors, "attempts": max_retries + 1}


def validate_extraction(result: dict, document: str) -> list:
    errors = []

    # Validacao 1: Soma dos line_items vs total
    if result.get("line_items") and result.get("total_amount"):
        items_sum = sum(item["amount"] for item in result["line_items"])
        if abs(items_sum - result["total_amount"]) > 0.01:
            errors.append({
                "type": "sum_mismatch",
                "message": f"Soma dos line_items ({items_sum}) != total_amount ({result['total_amount']}). "
                           f"Verifique se ha desconto, imposto ou item faltando.",
                "field": "total_amount"
            })

    # Validacao 2: Formato de data
    if result.get("due_date"):
        try:
            from datetime import datetime
            datetime.strptime(result["due_date"], "%Y-%m-%d")
        except ValueError:
            errors.append({
                "type": "date_format",
                "message": f"due_date '{result['due_date']}' nao esta no formato YYYY-MM-DD.",
                "field": "due_date"
            })

    # Validacao 3: CNPJ presente no documento?
    if result.get("vendor_cnpj"):
        cnpj_digits = ''.join(filter(str.isdigit, result["vendor_cnpj"]))
        if cnpj_digits not in document.replace(".", "").replace("/", "").replace("-", ""):
            errors.append({
                "type": "cnpj_not_found",
                "message": f"CNPJ '{result['vendor_cnpj']}' nao foi encontrado no documento original. "
                           f"Pode ser fabricado.",
                "field": "vendor_cnpj"
            })

    return errors


def format_validation_errors(errors: list) -> str:
    lines = []
    for i, error in enumerate(errors, 1):
        lines.append(f"{i}. [{error['type']}] Campo: {error['field']}")
        lines.append(f"   Problema: {error['message']}")
    return "\n".join(lines)
```

### Versao em Go / Go Version

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

type ValidationError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Field   string `json:"field"`
}

type ExtractionResult struct {
	VendorName string  `json:"vendor_name"`
	VendorCNPJ *string `json:"vendor_cnpj"`
	TotalAmount float64 `json:"total_amount"`
	DueDate    *string `json:"due_date"`
	LineItems  []struct {
		Description string  `json:"description"`
		Amount      float64 `json:"amount"`
	} `json:"line_items"`
}

type RetryResult struct {
	Status   string           `json:"status"`
	Data     json.RawMessage  `json:"data"`
	Errors   []ValidationError `json:"errors,omitempty"`
	Attempts int              `json:"attempts"`
}

func extractWithRetry(client *anthropic.Client, document string, tools []anthropic.ToolUnionParam, maxRetries int) RetryResult {
	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(
			anthropic.NewTextBlock("Extraia os dados desta fatura:\n\n" + document),
		),
	}

	var lastResult json.RawMessage
	var lastErrors []ValidationError

	for attempt := 0; attempt <= maxRetries; attempt++ {
		message, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
			Model:     anthropic.ModelClaude3_5Sonnet20241022,
			MaxTokens: 4096,
			Tools:     tools,
			ToolChoice: anthropic.ToolChoice{
				Type: anthropic.ToolChoiceTypeTool,
				Name: "extract_invoice",
			},
			Messages: messages,
		})
		if err != nil {
			lastErrors = []ValidationError{{Type: "api_error", Message: err.Error(), Field: ""}}
			continue
		}

		// Extrair resultado da tool_use
		for _, block := range message.Content {
			if block.Type == "tool_use" {
				rawInput, _ := json.Marshal(block.Input)
				lastResult = rawInput
			}
		}

		// Validar
		var extracted ExtractionResult
		json.Unmarshal(lastResult, &extracted)
		validationErrors := validateExtraction(extracted, document)

		if len(validationErrors) == 0 {
			return RetryResult{Status: "success", Data: lastResult, Attempts: attempt + 1}
		}

		lastErrors = validationErrors

		if attempt < maxRetries {
			errorFeedback := formatValidationErrors(validationErrors)

			// Adicionar ao historico: resposta do Claude + feedback
			messages = append(messages, anthropic.NewAssistantMessage(message.Content...))
			messages = append(messages, anthropic.NewUserMessage(
				anthropic.NewTextBlock(fmt.Sprintf(
					"A extracao anterior tem os seguintes erros de validacao:\n\n%s\n\nPor favor, re-analise o documento original e corrija APENAS os campos com erro.\nMantenha os campos que estavam corretos.",
					errorFeedback,
				)),
			))
		}
	}

	return RetryResult{Status: "failed", Data: lastResult, Errors: lastErrors, Attempts: maxRetries + 1}
}

func validateExtraction(result ExtractionResult, document string) []ValidationError {
	var errors []ValidationError

	// Validacao 1: Soma dos line_items vs total
	if len(result.LineItems) > 0 && result.TotalAmount > 0 {
		var itemsSum float64
		for _, item := range result.LineItems {
			itemsSum += item.Amount
		}
		if math.Abs(itemsSum-result.TotalAmount) > 0.01 {
			errors = append(errors, ValidationError{
				Type:    "sum_mismatch",
				Message: fmt.Sprintf("Soma dos line_items (%.2f) != total_amount (%.2f). Verifique se ha desconto, imposto ou item faltando.", itemsSum, result.TotalAmount),
				Field:   "total_amount",
			})
		}
	}

	// Validacao 2: Formato de data
	if result.DueDate != nil {
		_, err := time.Parse("2006-01-02", *result.DueDate)
		if err != nil {
			errors = append(errors, ValidationError{
				Type:    "date_format",
				Message: fmt.Sprintf("due_date '%s' nao esta no formato YYYY-MM-DD.", *result.DueDate),
				Field:   "due_date",
			})
		}
	}

	// Validacao 3: CNPJ presente no documento
	if result.VendorCNPJ != nil {
		re := regexp.MustCompile(`\D`)
		cnpjDigits := re.ReplaceAllString(*result.VendorCNPJ, "")
		cleanDoc := strings.NewReplacer(".", "", "/", "", "-", "").Replace(document)
		if !strings.Contains(cleanDoc, cnpjDigits) {
			errors = append(errors, ValidationError{
				Type:    "cnpj_not_found",
				Message: fmt.Sprintf("CNPJ '%s' nao foi encontrado no documento original. Pode ser fabricado.", *result.VendorCNPJ),
				Field:   "vendor_cnpj",
			})
		}
	}

	return errors
}

func formatValidationErrors(errors []ValidationError) string {
	var lines []string
	for i, e := range errors {
		lines = append(lines, fmt.Sprintf("%d. [%s] Campo: %s", i+1, e.Type, e.Field))
		lines = append(lines, fmt.Sprintf("   Problema: %s", e.Message))
	}
	return strings.Join(lines, "\n")
}
```

### Campos detected_pattern para Rastreamento

Quando Claude processa muitos documentos, e util rastrear padroes de decisao para auditoria:

```json
{
  "name": "extract_invoice",
  "input_schema": {
    "type": "object",
    "properties": {
      "total_amount": {"type": "number"},
      "calculated_total": {
        "type": ["number", "null"],
        "description": "Soma calculada dos line_items. null se nao ha line_items."
      },
      "total_conflict_detected": {
        "type": "boolean",
        "description": "true se calculated_total != total_amount declarado no documento"
      },
      "dismissed_findings": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "field": {"type": "string"},
            "reason": {"type": "string"},
            "detected_pattern": {"type": "string"}
          }
        },
        "description": "Campos ou achados que foram identificados mas descartados, com justificativa"
      }
    }
  }
}
```

### Self-Correction: Campos de Conflito (calculated vs stated)

O pattern de `calculated_total` vs `stated_total` com `conflict_detected` e especialmente poderoso para auto-correcao:

```json
{
  "stated_total": 5000.00,
  "calculated_total": 4500.00,
  "total_conflict_detected": true,
  "conflict_resolution": "O documento declara R$5.000 mas a soma dos itens e R$4.500. Possivel taxa de servico ou imposto nao listado como line_item."
}
```

**Como isso funciona na pratica:** Ao forcar Claude a preencher AMBOS os totais (declarado e calculado) e um boolean de comparacao, voce o obriga a VERIFICAR a consistencia durante a extracao. O pipeline downstream pode:
1. Aceitar automaticamente quando `conflict_detected: false`
2. Route para revisao humana quando `conflict_detected: true`
3. Auditar padroes de conflito ao longo do tempo

**Outro pattern de self-correction -- due_date_source:**

```json
{
  "due_date": "2024-02-15",
  "due_date_source": {
    "type": "string",
    "enum": ["explicit_in_document", "calculated_from_terms", "inferred_from_context", "not_found"]
  },
  "due_date_calculation": "emissao 16/01/2024 + 30 dias = 15/02/2024"
}
```

Se `due_date_source = "inferred_from_context"`, seu codigo sabe que o valor e menos confiavel. Se `"calculated_from_terms"`, voce pode verificar programaticamente o calculo.

---

## Armadilhas do Exame

1. **Retry para dados ausentes**: Se a questao descreve uma fatura sem data de vencimento e pergunta se retry resolve, a resposta e NAO. Retry e eficaz para erros de processamento, nao para ausencia de dados.

2. **Retry cego vs retry com feedback**: Se uma opcao diz "reenviar o mesmo prompt" e outra diz "reenviar com o erro especifico", a segunda e sempre superior. Retry sem feedback = Claude repete o mesmo resultado.

3. **Numero maximo de retries**: O exame pode perguntar sobre loops infinitos. Best practice: 2-3 retries no maximo. Se nao corrigiu em 3 tentativas, o problema provavelmente nao e de processamento.

4. **Validacao por Claude vs validacao programatica**: A validacao (soma de itens, formato de data, CNPJ presente) deve ser feita por CODIGO, nao por Claude. Claude avalia e extrai, codigo valida deterministicamente.

5. **Self-correction como substituto de validacao**: Campos como `calculated_total` e `totals_match` MELHORAM a taxa de acerto mas NAO substituem validacao programatica. Sao complementares.

---

## Lab Pratico (70%)

### Lab 1: Construindo um Retry Loop Basico

**Tarefa:** Implemente o padrao retry-with-error-feedback completo.

**Setup:**
1. Use o schema de `extract_invoice` do Modulo 21
2. Implemente 3 validacoes:
   - Soma dos line_items vs total_amount (tolerancia de R$0.01)
   - Formato de data (YYYY-MM-DD)
   - CNPJ presente no documento original

**Documento de teste (projetado para causar erros):**
```
FATURA #F-2024-0892
Empresa: Solucoes Digitais Ltda
CNPJ: 45.678.901/0001-23
Emissao: 05 de fevereiro de 2024
Prazo: 45 dias da emissao

Servicos prestados:
1. Desenvolvimento de API REST - R$ 8.500,00
2. Configuracao de CI/CD - R$ 2.300,00
3. Treinamento da equipe (16h) - R$ 4.200,00

Subtotal: R$ 15.000,00
Desconto contratual (10%): -R$ 1.500,00
TOTAL A PAGAR: R$ 13.500,00
```

**Pontos criticos para validacao:**
- Soma dos itens = R$15.000, mas total = R$13.500 (desconto!)
- Data de vencimento precisa ser CALCULADA (05/02/2024 + 45 dias = 22/03/2024)
- CNPJ deve estar presente no documento

**Resultado esperado:** Na primeira tentativa, Claude pode extrair total como 15.000 (sem desconto) ou errar a data. O retry com feedback deve corrigir.

---

### Lab 2: Fronteira de Eficacia -- Quando Retry NAO Funciona

**Tarefa:** Teste o retry contra 3 documentos onde ele NAO deveria funcionar.

**Documento A (informacao ausente):**
```
Recibo de Pagamento
Empresa: FastPay
Valor: R$ 750,00
Obrigado pela preferencia.
```
-> Retry vai "encontrar" uma data de vencimento? NAO. O campo deve ser null.

**Documento B (ambiguidade real):**
```
Contrato de Servico
Valor mensal: R$ 2.000,00
Valor anual: R$ 22.000,00
Vigencia: 12 meses a partir da assinatura
```
-> O total e R$2.000 (mensal) ou R$22.000 (anual)? Retry vai oscilar entre as duas interpretacoes.

**Documento C (texto corrompido):**
```
F4TUR4 #2024
Empr3s4: T#chC0rp
V@lor: R$ ?.??0,00
```
-> Retry vai decodificar texto corrompido? NAO.

**Documentar para cada caso:**
1. Resultado da primeira tentativa
2. Resultado do retry (se o loop tentou)
3. O retry melhorou algo? Por que?

---

### Lab 3: Campos de Conflito e Self-Correction

**Tarefa:** Adicione campos de auto-deteccao de conflito ao schema e observe o comportamento:

```json
{
  "name": "extract_with_selfcheck",
  "input_schema": {
    "type": "object",
    "required": ["stated_total", "calculated_total", "total_conflict_detected"],
    "properties": {
      "line_items": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "description": {"type": "string"},
            "amount": {"type": "number"}
          }
        }
      },
      "stated_total": {
        "type": "number",
        "description": "Valor total COMO DECLARADO no documento"
      },
      "calculated_total": {
        "type": "number",
        "description": "Soma dos amounts de TODOS os line_items. Calcule voce mesmo, nao copie."
      },
      "total_conflict_detected": {
        "type": "boolean",
        "description": "true se calculated_total != stated_total"
      },
      "conflict_resolution": {
        "type": ["string", "null"],
        "description": "Se conflict=true, explique a discrepancia (desconto, imposto, etc)"
      }
    }
  }
}
```

**Teste contra a fatura do Lab 1** (que tem desconto de 10%).

**Perguntas:**
- Claude detectou o conflito entre soma (R$15.000) e total (R$13.500)?
- A `conflict_resolution` explicou o desconto de 10%?
- Compare: quantas vezes o retry EXTERNO foi necessario COM vs SEM campos de self-correction?

---

### Lab 4: Pipeline Completo com Retry + Routing

**Tarefa:** Construa um pipeline que combina retry automatico e routing humano:

```
Documento -> Extracao -> Validacao
                            |
                    Erro recuperavel? (formato, soma, posicao)
                            |
                    SIM -> Retry com feedback (max 2x)
                            |
                    NAO -> Route para humano (dado ausente, ambiguidade)
                            |
                    Retry funcionou?
                            |
                    SIM -> Aceitar resultado
                    NAO -> Route para humano
```

**Implementar:**
1. Funcao `classify_error(error)` -> `"recoverable"` ou `"unrecoverable"`
   - Recuperaveis: sum_mismatch, date_format, field_swap
   - Irrecuperaveis: data_absent, document_corrupted, ambiguous_source
2. Logica de routing baseada na classificacao
3. Log de auditoria: documento_id, tentativas, erros, resultado final, rota (auto/humano)

**Testar com os 4 documentos dos labs anteriores e documentar a rota de cada um.**

---

## Questoes de Simulado

### Questao 1

Um pipeline de extracao de faturas falha na validacao porque a soma dos line_items (R$4.500) nao bate com o total extraido (R$5.000). O documento original mostra um imposto de R$500 que nao foi listado como line_item. Qual abordagem e mais eficaz?

A) Fazer retry enviando apenas o documento original novamente sem feedback adicional.

B) Fazer retry enviando o documento original, a extracao falha e a mensagem: "A soma dos line_items (R$4.500) difere do total (R$5.000). Verifique se ha impostos, taxas ou descontos nao capturados como line_items."

C) Aceitar o resultado como esta e adicionar uma nota de "possivel discrepancia" no log.

D) Aumentar max_tokens para permitir que Claude analise o documento com mais profundidade.

<details>
<summary>Resposta</summary>

**B) Fazer retry enviando o documento original, a extracao falha e a mensagem de erro especifica.**

- A) ERRADO: Retry sem feedback e "retry cego". Claude provavelmente vai gerar o mesmo resultado porque nao sabe o que corrigir.
- B) CERTO: O feedback especifico ("soma difere do total, verifique impostos/taxas") guia Claude para procurar o dado faltante (imposto de R$500). O padrao retry-with-error-feedback e eficaz para erros de processamento onde a informacao existe no documento.
- C) ERRADO: Aceitar dados incorretos e propagar o erro downstream. A informacao existe no documento e pode ser corrigida.
- D) ERRADO: max_tokens controla o tamanho da resposta, nao a profundidade da analise. O problema nao e truncamento.

</details>

### Questao 2

Uma equipe implementa retry para seu pipeline de extracao. Eles notam que para documentos onde o CNPJ do fornecedor NAO esta presente, o retry continua gerando CNPJs fabricados a cada tentativa. Qual e a causa raiz?

A) O modelo precisa de mais tentativas (aumentar max_retries de 3 para 10).

B) O campo CNPJ esta definido como `required` e `type: "string"` no schema, forcando Claude a sempre retornar um valor.

C) O feedback de erro nao e especifico o suficiente sobre o CNPJ fabricado.

D) O modelo nao e capaz de determinar se um CNPJ esta presente ou ausente no documento.

<details>
<summary>Resposta</summary>

**B) O campo CNPJ esta definido como `required` e `type: "string"` no schema, forcando Claude a sempre retornar um valor.**

- A) ERRADO: Mais retries para dado genuinamente ausente e inutil. Retry nao cria informacao que nao existe. Este e exatamente o caso de fronteira onde retry NAO funciona.
- B) CERTO: Se o campo e `required` + `type: "string"`, Claude PRECISA retornar uma string. Como o dado nao existe no documento, ele fabrica. A solucao e tornar o campo nullable (`type: ["string", "null"]`) e nao-required.
- C) ERRADO: Mesmo com feedback perfeito, se o schema FORCA um valor, Claude vai fabricar. O problema e estrutural (schema), nao de feedback.
- D) ERRADO: Claude consegue determinar presenca/ausencia de CNPJ. O problema e que o schema nao permite retornar null.

</details>

### Questao 3

Qual tecnica melhora a taxa de auto-correcao de Claude durante a extracao, ANTES de precisar de um loop de retry externo?

A) Incluir no schema campos como `calculated_total` e `totals_match` que forcam Claude a verificar consistencia durante a extracao.

B) Aumentar a temperatura para que Claude explore mais opcoes antes de decidir.

C) Adicionar 10 exemplos few-shot de extracoes corretas para calibrar o modelo.

D) Usar tool_choice="auto" para que Claude decida quando a extracao precisa de mais cuidado.

<details>
<summary>Resposta</summary>

**A) Incluir no schema campos como `calculated_total` e `totals_match` que forcam Claude a verificar consistencia durante a extracao.**

- A) CERTO: Campos de auto-correcao forcam Claude a VERIFICAR explicitamente sua propria extracao. Ao calcular `calculated_total` e comparar com o total declarado, Claude detecta inconsistencias durante a geracao, nao depois.
- B) ERRADO: Temperatura maior aumenta variabilidade, nao precisao. Para extracao, temperatura baixa e mais adequada.
- C) ERRADO: Few-shot melhora consistencia de formato e julgamento, mas nao forca verificacao aritmetica cross-field.
- D) ERRADO: tool_choice="auto" permite texto livre e nao tem relacao com auto-correcao.

</details>

### Questao 4

Qual afirmacao sobre a fronteira de eficacia do retry e CORRETA?

A) Retry com feedback e eficaz para todos os tipos de erro, desde que o numero de tentativas seja suficiente.

B) Retry com feedback e eficaz para erros de formato, posicionamento e calculo, mas INEFICAZ para informacao genuinamente ausente no documento.

C) Retry sem feedback e igualmente eficaz ao retry com feedback, pois Claude re-analisa o documento de qualquer forma.

D) Retry e mais eficaz que corrigir o schema ou o prompt original, pois permite correcao iterativa.

<details>
<summary>Resposta</summary>

**B) Retry com feedback e eficaz para erros de formato, posicionamento e calculo, mas INEFICAZ para informacao genuinamente ausente no documento.**

- A) ERRADO: Retry nao e eficaz para TODOS os tipos. Informacao ausente, documentos corrompidos e ambiguidades reais nao sao resolvidos por retry, independente do numero de tentativas.
- B) CERTO: A fronteira de eficacia e clara. Retry funciona para erros de PROCESSAMENTO (formato errado, dado no campo errado, calculo incorreto). Nao funciona para problemas de INPUT (dado ausente, documento ilegivel, ambiguidade genuina).
- C) ERRADO: Retry sem feedback e significativamente menos eficaz. Claude tende a repetir o mesmo erro se nao sabe o que corrigir.
- D) ERRADO: Corrigir o schema ou prompt e quase sempre preferivel a depender de retry. Retry e para erros RESIDUAIS, nao para problemas sistematicos.

</details>

---

## Checkpoint Feynman

Responda SEM consultar o material:

1. **Quais sao os 3 componentes de um retry eficaz?** Explique por que cada um e necessario.

2. **Quando retry NAO funciona?** Liste 3 cenarios com justificativa.

3. **O que e o pattern calculated_total vs stated_total?** Como ele habilita routing automatico e auto-correcao?

4. **Por que a validacao deve ser programatica e nao por Claude?** Explique com um exemplo concreto.

Se nao conseguiu responder com confianca, releia o modulo antes de prosseguir.

<details>
<summary>Gabarito Resumido</summary>

1. **3 componentes**: (1) Documento original -- para Claude re-consultar a fonte, (2) Extracao que falhou -- para Claude ver o que fez, (3) Erro ESPECIFICO da validacao -- para Claude saber O QUE corrigir. Sem o erro especifico, Claude repete o mesmo resultado.

2. **Retry nao funciona para**: (1) Informacao genuinamente ausente -- nao ha data de vencimento no documento, retry nao vai "encontrar", (2) Documento corrompido/ilegivel -- problema de input, nao de processamento, (3) Ambiguidade real -- duas interpretacoes validas, retry oscila entre elas sem convergir.

3. **calculated_total** e a soma dos line_items calculada por Claude. **stated_total** e o total declarado no documento. Se sao diferentes, `total_conflict_detected: true` e o pipeline pode: aceitar automaticamente se false, route para humano se true. A auto-correcao funciona porque FORCAR Claude a preencher ambos os campos obriga a verificacao durante a geracao.

4. Claude AVALIA (interpreta, extrai), codigo VALIDA (soma, formato, presenca). Exemplo: Claude extrai line_items e total. Codigo calcula sum(items) e compara com total. Se Claude validasse a si mesmo, poderia "confirmar" sua propria resposta errada -- nao ha verificacao independente.

</details>
