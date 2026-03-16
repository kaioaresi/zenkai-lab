# Modulo 25 - Preservacao de Contexto / Context Preservation

> **Task Statement 5.1** - Dominio 5: Context Management & Reliability (15% do exame)

---

## Pergunta Gatilho

Seu agente de atendimento ao cliente funciona perfeitamente nas primeiras 5 mensagens. Na 15a mensagem, quando o cliente pede "confirme o valor do reembolso que voce mencionou antes", o agente responde com "conforme discutimos, o reembolso sera processado para o seu pedido recente". O cliente tinha informado $247.83 do pedido #8891. O que aconteceu com esses dados?

---

## Analogia Feynman

Imagine que voce e um advogado em um julgamento longo. Cada dia, voce recebe um resumo da sessao anterior feito por um estagiario. No comeco, o resumo diz: "Testemunha confirmou que o contrato foi assinado em 15/03/2024, com valor de R$ 1.450.000, clausula 7.2 sobre penalidade de 2.3%". Depois de semanas, o estagiario esta cansado e resume como: "Testemunha confirmou detalhes do contrato". Voce vai para o tribunal e nao consegue citar nenhum numero especifico. O juiz descarta seus argumentos.

A solucao nao e pedir resumos melhores — e manter um **caderno de fatos** separado que NUNCA e resumido. Data, valor, clausula, percentual — tudo ali, palavra por palavra, enquanto os resumos narrativos podem ser condensados a vontade.

---

## Teoria (30%)

### O Problema: Sumarizacao Progressiva Destroi Dados Criticos

Em conversas longas, o historico de mensagens cresce e consome tokens. A tentacao natural e sumarizar o historico para economizar espaco. O problema: **sumarizacao progressiva comprime dados transacionais em resumos vagos**.

**Exemplo real do problema:**

| Turno | Dado Original | Apos Sumarizacao |
|-------|--------------|------------------|
| 3 | "Pedido #8891, valor $247.83, data 03/03/2025" | "pedido recente do cliente" |
| 7 | "Desconto de 15% aplicado na fatura #F-2024-0892" | "desconto aplicado anteriormente" |
| 11 | "Prazo de devolucao: 14 dias uteis a partir de 10/03" | "prazo de devolucao informado" |

Quando o cliente na mensagem 15 pergunta "qual era o valor exato?", o modelo so tem acesso a "pedido recente do cliente" e **inventa ou admite que nao sabe**.

### Solucao: Bloco Persistente de "Case Facts"

A tecnica correta e extrair dados fatuais criticos em um bloco estruturado que e **incluido em toda requisicao, sem jamais ser sumarizado**:

```xml
<case_facts>
  <customer>
    <name>Maria Silva</name>
    <id>CUST-44821</id>
    <account_type>Premium</account_type>
  </customer>
  <transaction>
    <order_id>#8891</order_id>
    <amount>$247.83</amount>
    <date>2025-03-03</date>
    <status>refund_pending</status>
  </transaction>
  <commitments>
    <item>Desconto de 15% na fatura #F-2024-0892</item>
    <item>Prazo de devolucao: 14 dias uteis a partir de 10/03</item>
  </commitments>
</case_facts>
```

**Regra absoluta:** O bloco `<case_facts>` e incluido no system prompt ou no inicio de cada requisicao. Ele **nunca entra no processo de sumarizacao**. O restante do historico conversacional pode ser resumido normalmente.

### O Efeito "Lost in the Middle"

Modelos de linguagem processam o **inicio e o fim** da janela de contexto com mais atencao do que o meio. Isso e documentado em pesquisas e confirmado na pratica.

**Implicacao para arquitetos:**

```
[System prompt + Case Facts]     <-- ALTA atencao
[... historico do meio ...]       <-- BAIXA atencao
[Mensagens recentes + pergunta]   <-- ALTA atencao
```

**Mitigacao:** Coloque resumos e dados criticos no **inicio** (system prompt ou primeiras mensagens). Nunca enterre informacoes importantes no meio de um historico longo.

### Tool Result Trimming

Quando uma ferramenta como `order_lookup` retorna 40+ campos (endereco de envio, historico de status, metadata interna, logs de auditoria...), mas o agente so precisa de 5 campos para responder ao cliente:

```python
# ERRADO: Anexar resultado bruto inteiro
tool_result = order_api.lookup(order_id)  # 40+ campos, ~2000 tokens
messages.append({"role": "user", "content": [
    {"type": "tool_result", "tool_use_id": id, "content": json.dumps(tool_result)}
]})

# CORRETO: Trimming antes de anexar
tool_result = order_api.lookup(order_id)
trimmed = {
    "order_id": tool_result["order_id"],
    "amount": tool_result["amount"],
    "status": tool_result["status"],
    "date": tool_result["date"],
    "customer_name": tool_result["customer_name"]
}
messages.append({"role": "user", "content": [
    {"type": "tool_result", "tool_use_id": id, "content": json.dumps(trimmed)}
]})
```

### Versao em Go / Go Version

```go
package main

import (
	"encoding/json"

	"github.com/anthropics/anthropic-sdk-go"
)

// ERRADO: Anexar resultado bruto inteiro
func appendRawToolResult(messages []anthropic.MessageParam, toolUseID string, toolResult map[string]any) []anthropic.MessageParam {
	raw, _ := json.Marshal(toolResult) // 40+ campos, ~2000 tokens
	return append(messages, anthropic.MessageParam{
		Role: "user",
		Content: []anthropic.ContentBlockParam{
			anthropic.NewToolResultBlock(toolUseID, string(raw), false),
		},
	})
}

// CORRETO: Trimming antes de anexar
func appendTrimmedToolResult(messages []anthropic.MessageParam, toolUseID string, toolResult map[string]any) []anthropic.MessageParam {
	trimmed := map[string]any{
		"order_id":      toolResult["order_id"],
		"amount":        toolResult["amount"],
		"status":        toolResult["status"],
		"date":          toolResult["date"],
		"customer_name": toolResult["customer_name"],
	}
	data, _ := json.Marshal(trimmed)
	return append(messages, anthropic.MessageParam{
		Role: "user",
		Content: []anthropic.ContentBlockParam{
			anthropic.NewToolResultBlock(toolUseID, string(data), false),
		},
	})
}
```

**Por que isso importa:** Cada campo desnecessario consome tokens que poderiam ser usados para mais turnos de conversa. Em sessoes longas, tool results nao-trimados sao a principal causa de estouro de contexto.

### Historico Completo em Requisicoes Subsequentes

A API do Claude e **stateless**. Cada chamada `messages.create()` precisa conter o historico COMPLETO da conversa. Nao existe "sessao" no servidor. Isso significa:

1. Voce e responsavel por manter e enviar o historico
2. Se voce omitir mensagens anteriores, o Claude perde contexto
3. O gerenciamento do tamanho do historico e responsabilidade do desenvolvedor

### Otimizacao de Agentes Upstream

Quando um subagente retorna resultados para um coordinator, o formato importa:

```python
# RUIM: Subagente retorna raciocinio verboso
"Eu analisei os dados financeiros e percebi que o revenue Q3 foi interessante
porque... [500 tokens de raciocinio] ... portanto o revenue Q3 e $4.2M"

# BOM: Subagente retorna dados estruturados
{
    "revenue_q3": "$4.2M",
    "growth_rate": "12%",
    "top_segment": "Enterprise",
    "confidence": "high",
    "data_source": "quarterly_report_2025_q3.pdf"
}
```

O coordinator nao precisa do raciocinio do subagente — precisa dos **dados**. Retornar dados estruturados economiza tokens e evita que o coordinator interprete incorretamente texto narrativo.

---

## Armadilhas do Exame

### Armadilha 1: "Sumarize o historico para economizar tokens"

Se a questao descreve um agente de atendimento que perde dados do cliente em conversas longas e oferece como opcao "implementar sumarizacao progressiva do historico", essa opcao esta **ERRADA**. A sumarizacao progressiva e exatamente o que causa o problema.

A resposta correta envolvera: bloco persistente de fatos, case facts que nao sao sumarizados, ou separacao entre dados fatuais e narrativa.

### Armadilha 2: "Coloque o resumo no final da conversa"

Se a questao pergunta onde posicionar informacoes criticas e oferece "no final do historico, logo antes da pergunta do usuario", isso parece razoavel mas ignora que o **inicio** tambem recebe alta atencao. A melhor pratica e posicionar no **inicio** (system prompt) E garantir que dados criticos tambem estejam proximos ao fim (mensagens recentes).

### Armadilha 3: "Envie apenas as ultimas N mensagens"

Truncar o historico para as ultimas N mensagens parece economico, mas perde contexto estabelecido nos primeiros turnos. A tecnica correta e manter o bloco de fatos + sumarizar turnos antigos (exceto fatos) + manter turnos recentes intactos.

---

## Lab Pratico (70%)

### Lab 1: Construindo um Sistema de Case Facts

**Objetivo:** Implementar um gerenciador de contexto que separa fatos persistentes de historico sumarizavel.

**Cenario:** Agente de suporte ao cliente que precisa manter dados transacionais ao longo de 20+ turnos.

```python
import anthropic
import json
from dataclasses import dataclass, field
from typing import Optional

client = anthropic.Anthropic()

@dataclass
class CaseFacts:
    """Bloco de fatos que NUNCA e sumarizado."""
    customer_name: Optional[str] = None
    customer_id: Optional[str] = None
    account_type: Optional[str] = None
    orders: list = field(default_factory=list)
    commitments: list = field(default_factory=list)
    escalation_history: list = field(default_factory=list)

    def to_xml(self) -> str:
        """Gera bloco XML para inclusao no system prompt."""
        parts = ["<case_facts>"]

        if self.customer_name or self.customer_id:
            parts.append("  <customer>")
            if self.customer_name:
                parts.append(f"    <name>{self.customer_name}</name>")
            if self.customer_id:
                parts.append(f"    <id>{self.customer_id}</id>")
            if self.account_type:
                parts.append(f"    <type>{self.account_type}</type>")
            parts.append("  </customer>")

        if self.orders:
            parts.append("  <orders>")
            for order in self.orders:
                parts.append(f"    <order>")
                for k, v in order.items():
                    parts.append(f"      <{k}>{v}</{k}>")
                parts.append(f"    </order>")
            parts.append("  </orders>")

        if self.commitments:
            parts.append("  <commitments>")
            for c in self.commitments:
                parts.append(f"    <item>{c}</item>")
            parts.append("  </commitments>")

        parts.append("</case_facts>")
        return "\n".join(parts)


def extract_facts_from_tool_result(tool_name: str, result: dict, facts: CaseFacts):
    """Extrai fatos criticos dos resultados de ferramentas."""
    if tool_name == "lookup_customer":
        facts.customer_name = result.get("name")
        facts.customer_id = result.get("id")
        facts.account_type = result.get("account_type")

    elif tool_name == "lookup_order":
        facts.orders.append({
            "order_id": result.get("order_id"),
            "amount": result.get("amount"),
            "date": result.get("date"),
            "status": result.get("status")
        })

    elif tool_name == "apply_refund":
        facts.commitments.append(
            f"Reembolso de {result.get('amount')} aprovado para pedido "
            f"{result.get('order_id')} em {result.get('processed_date')}"
        )


def build_system_prompt(facts: CaseFacts) -> str:
    """Constroi system prompt com case facts persistentes."""
    base = """Voce e um agente de suporte ao cliente. Responda com precisao
usando os dados disponiveis. Sempre cite valores exatos, nunca arredonde
ou use termos vagos como 'seu pedido recente'.

DADOS DO CASO ATUAL (referencia obrigatoria - nunca parafrasear valores):
"""
    return base + "\n" + facts.to_xml()


# Exercicio: Simule uma conversa de 10 turnos onde:
# 1. Turno 1-3: Cliente identifica-se, consulta pedido
# 2. Turno 4-6: Discute problema com o pedido
# 3. Turno 7-9: Agente processa reembolso
# 4. Turno 10: Cliente pede confirmacao de TODOS os valores
#
# Verifique: No turno 10, o agente consegue citar todos os numeros exatos?
```

### Versao em Go / Go Version

```go
package main

import (
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
)

// CaseFacts e o bloco de fatos que NUNCA e sumarizado.
type CaseFacts struct {
	CustomerName      string              `json:"customer_name,omitempty"`
	CustomerID        string              `json:"customer_id,omitempty"`
	AccountType       string              `json:"account_type,omitempty"`
	Orders            []map[string]string `json:"orders,omitempty"`
	Commitments       []string            `json:"commitments,omitempty"`
	EscalationHistory []string            `json:"escalation_history,omitempty"`
}

// ToXML gera bloco XML para inclusao no system prompt.
func (cf *CaseFacts) ToXML() string {
	var parts []string
	parts = append(parts, "<case_facts>")

	if cf.CustomerName != "" || cf.CustomerID != "" {
		parts = append(parts, "  <customer>")
		if cf.CustomerName != "" {
			parts = append(parts, fmt.Sprintf("    <name>%s</name>", cf.CustomerName))
		}
		if cf.CustomerID != "" {
			parts = append(parts, fmt.Sprintf("    <id>%s</id>", cf.CustomerID))
		}
		if cf.AccountType != "" {
			parts = append(parts, fmt.Sprintf("    <type>%s</type>", cf.AccountType))
		}
		parts = append(parts, "  </customer>")
	}

	if len(cf.Orders) > 0 {
		parts = append(parts, "  <orders>")
		for _, order := range cf.Orders {
			parts = append(parts, "    <order>")
			for k, v := range order {
				parts = append(parts, fmt.Sprintf("      <%s>%s</%s>", k, v, k))
			}
			parts = append(parts, "    </order>")
		}
		parts = append(parts, "  </orders>")
	}

	if len(cf.Commitments) > 0 {
		parts = append(parts, "  <commitments>")
		for _, c := range cf.Commitments {
			parts = append(parts, fmt.Sprintf("    <item>%s</item>", c))
		}
		parts = append(parts, "  </commitments>")
	}

	parts = append(parts, "</case_facts>")
	return strings.Join(parts, "\n")
}

// ExtractFactsFromToolResult extrai fatos criticos dos resultados de ferramentas.
func ExtractFactsFromToolResult(toolName string, result map[string]string, facts *CaseFacts) {
	switch toolName {
	case "lookup_customer":
		facts.CustomerName = result["name"]
		facts.CustomerID = result["id"]
		facts.AccountType = result["account_type"]
	case "lookup_order":
		facts.Orders = append(facts.Orders, map[string]string{
			"order_id": result["order_id"],
			"amount":   result["amount"],
			"date":     result["date"],
			"status":   result["status"],
		})
	case "apply_refund":
		facts.Commitments = append(facts.Commitments, fmt.Sprintf(
			"Reembolso de %s aprovado para pedido %s em %s",
			result["amount"], result["order_id"], result["processed_date"],
		))
	}
}

// BuildSystemPrompt constroi system prompt com case facts persistentes.
func BuildSystemPrompt(facts *CaseFacts) string {
	base := `Voce e um agente de suporte ao cliente. Responda com precisao
usando os dados disponiveis. Sempre cite valores exatos, nunca arredonde
ou use termos vagos como 'seu pedido recente'.

DADOS DO CASO ATUAL (referencia obrigatoria - nunca parafrasear valores):
`
	return base + "\n" + facts.ToXML()
}

func main() {
	client := anthropic.NewClient() // usa ANTHROPIC_API_KEY do ambiente

	facts := &CaseFacts{}
	// Exercicio: simule 10 turnos de conversa usando client.Messages.New(...)
	_ = client
	_ = BuildSystemPrompt(facts)
}
```

**Passo 1:** Implemente as ferramentas simuladas (`lookup_customer`, `lookup_order`, `apply_refund`).

**Passo 2:** Implemente o loop agentico que:
- Extrai fatos de cada tool_result via `extract_facts_from_tool_result`
- Reconstroi o system prompt com `build_system_prompt(facts)` a cada iteracao
- Envia o historico completo a cada chamada

**Passo 3:** Compare dois cenarios:
- **Sem case facts:** Sumarize o historico nos turnos 5 e 8, depois teste no turno 10
- **Com case facts:** Sumarize o historico nos turnos 5 e 8, mas mantenha o bloco de fatos. Teste no turno 10

---

### Lab 2: Tool Result Trimming

**Objetivo:** Medir o impacto de trimming no consumo de tokens.

```python
# Resultado bruto de uma API de pedidos (simulado)
raw_order_result = {
    "order_id": "#8891",
    "customer_id": "CUST-44821",
    "customer_name": "Maria Silva",
    "customer_email": "maria@example.com",
    "customer_phone": "+55-11-99999-8888",
    "shipping_address": {
        "street": "Rua das Flores, 123",
        "city": "Sao Paulo",
        "state": "SP",
        "zip": "01234-567",
        "country": "BR"
    },
    "billing_address": {
        "street": "Rua das Flores, 123",
        "city": "Sao Paulo",
        "state": "SP",
        "zip": "01234-567",
        "country": "BR"
    },
    "items": [
        {"sku": "PROD-001", "name": "Widget A", "qty": 2, "unit_price": 89.99,
         "total": 179.98, "weight_kg": 0.5, "warehouse": "SP-01"},
        {"sku": "PROD-002", "name": "Widget B", "qty": 1, "unit_price": 67.85,
         "total": 67.85, "weight_kg": 0.3, "warehouse": "SP-01"}
    ],
    "subtotal": 247.83,
    "tax": 44.61,
    "shipping_cost": 15.90,
    "total": 308.34,
    "payment_method": "credit_card",
    "payment_last4": "4532",
    "payment_status": "captured",
    "order_status": "delivered",
    "created_at": "2025-03-03T14:22:00Z",
    "updated_at": "2025-03-07T09:15:00Z",
    "shipped_at": "2025-03-04T08:00:00Z",
    "delivered_at": "2025-03-07T09:00:00Z",
    "tracking_number": "BR123456789SP",
    "carrier": "Correios",
    "internal_notes": "Processado por batch #2025-Q1-447",
    "audit_log": [
        {"action": "created", "timestamp": "2025-03-03T14:22:00Z", "user": "system"},
        {"action": "payment_captured", "timestamp": "2025-03-03T14:22:05Z", "user": "system"},
        {"action": "shipped", "timestamp": "2025-03-04T08:00:00Z", "user": "ops_team"},
        {"action": "delivered", "timestamp": "2025-03-07T09:00:00Z", "user": "carrier_webhook"}
    ]
}

# EXERCICIO 1: Defina quais campos sao necessarios para cada cenario:

# Cenario A: Cliente pergunta "onde esta meu pedido?"
# Quais campos voce manteria?
trimmed_tracking = {
    # Preencha aqui
}

# Cenario B: Cliente pede reembolso
# Quais campos voce manteria?
trimmed_refund = {
    # Preencha aqui
}

# Cenario C: Supervisor revisa o caso
# Quais campos voce manteria?
trimmed_supervisor = {
    # Preencha aqui
}

# EXERCICIO 2: Calcule a economia de tokens
import json

raw_tokens = len(json.dumps(raw_order_result))  # Proxy simplificado
# Calcule para cada cenario trimado e compare

# EXERCICIO 3: Implemente uma funcao generica de trimming
def trim_tool_result(tool_name: str, result: dict, context: str) -> dict:
    """
    Retorna apenas os campos relevantes baseado na ferramenta e contexto.

    Args:
        tool_name: Nome da ferramenta que gerou o resultado
        result: Resultado bruto da ferramenta
        context: Contexto da conversa (ex: "tracking", "refund", "review")
    """
    # Implemente a logica de trimming
    pass
```

### Versao em Go / Go Version

```go
package main

import (
	"encoding/json"
	"fmt"
)

// RawOrderResult representa o resultado bruto de uma API de pedidos.
type RawOrderResult struct {
	OrderID        string         `json:"order_id"`
	CustomerID     string         `json:"customer_id"`
	CustomerName   string         `json:"customer_name"`
	CustomerEmail  string         `json:"customer_email"`
	CustomerPhone  string         `json:"customer_phone"`
	ShippingAddr   Address        `json:"shipping_address"`
	BillingAddr    Address        `json:"billing_address"`
	Items          []OrderItem    `json:"items"`
	Subtotal       float64        `json:"subtotal"`
	Tax            float64        `json:"tax"`
	ShippingCost   float64        `json:"shipping_cost"`
	Total          float64        `json:"total"`
	OrderStatus    string         `json:"order_status"`
	TrackingNumber string         `json:"tracking_number"`
	Carrier        string         `json:"carrier"`
	CreatedAt      string         `json:"created_at"`
	ShippedAt      string         `json:"shipped_at"`
	DeliveredAt    string         `json:"delivered_at"`
	AuditLog       []AuditEntry   `json:"audit_log"`
}

type Address struct {
	Street  string `json:"street"`
	City    string `json:"city"`
	State   string `json:"state"`
	Zip     string `json:"zip"`
	Country string `json:"country"`
}

type OrderItem struct {
	SKU       string  `json:"sku"`
	Name      string  `json:"name"`
	Qty       int     `json:"qty"`
	UnitPrice float64 `json:"unit_price"`
	Total     float64 `json:"total"`
}

type AuditEntry struct {
	Action    string `json:"action"`
	Timestamp string `json:"timestamp"`
	User      string `json:"user"`
}

// TrimmedTracking - Cenario A: "onde esta meu pedido?"
type TrimmedTracking struct {
	OrderID        string `json:"order_id"`
	OrderStatus    string `json:"order_status"`
	TrackingNumber string `json:"tracking_number"`
	Carrier        string `json:"carrier"`
	ShippedAt      string `json:"shipped_at"`
	DeliveredAt    string `json:"delivered_at"`
}

// TrimmedRefund - Cenario B: pedido de reembolso
type TrimmedRefund struct {
	OrderID   string  `json:"order_id"`
	Total     float64 `json:"total"`
	Status    string  `json:"order_status"`
	CreatedAt string  `json:"created_at"`
	Items     []OrderItem `json:"items"`
}

// TrimToolResult retorna apenas os campos relevantes baseado no contexto.
func TrimToolResult(toolName string, result RawOrderResult, context string) any {
	switch context {
	case "tracking":
		return TrimmedTracking{
			OrderID:        result.OrderID,
			OrderStatus:    result.OrderStatus,
			TrackingNumber: result.TrackingNumber,
			Carrier:        result.Carrier,
			ShippedAt:      result.ShippedAt,
			DeliveredAt:    result.DeliveredAt,
		}
	case "refund":
		return TrimmedRefund{
			OrderID:   result.OrderID,
			Total:     result.Total,
			Status:    result.OrderStatus,
			CreatedAt: result.CreatedAt,
			Items:     result.Items,
		}
	default:
		return result
	}
}

func main() {
	raw := RawOrderResult{OrderID: "#8891", Total: 308.34, OrderStatus: "delivered"}
	rawJSON, _ := json.Marshal(raw)
	trimmed := TrimToolResult("order_lookup", raw, "tracking")
	trimmedJSON, _ := json.Marshal(trimmed)
	fmt.Printf("Raw: %d bytes, Trimmed: %d bytes\n", len(rawJSON), len(trimmedJSON))
}
```

**Passo 1:** Preencha os dicts trimados para cada cenario.

**Passo 2:** Calcule a reducao percentual de caracteres (proxy para tokens) em cada caso.

**Passo 3:** Implemente a funcao `trim_tool_result` com regras para pelo menos 3 cenarios.

---

### Lab 3: Mitigando o Efeito "Lost in the Middle"

**Objetivo:** Demonstrar e mitigar o efeito de perda de atencao no meio do contexto.

```python
# Simule um historico longo com um fato critico enterrado no meio

def build_long_conversation(critical_fact_position: str = "middle") -> list:
    """
    Gera um historico de 20 turnos com um fato critico posicionado
    no inicio, meio ou fim.

    O fato critico: "O desconto especial de 23.7% foi aprovado pelo
    gerente Carlos no dia 12/03, valido ate 30/04, codigo PROMO-X99."
    """
    critical_fact = (
        "O desconto especial de 23.7% foi aprovado pelo gerente Carlos "
        "no dia 12/03, valido ate 30/04, codigo PROMO-X99."
    )

    filler_turns = [
        ("Oi, preciso de ajuda com minha conta.", "Claro! Como posso ajudar?"),
        ("Meu nome e Joao.", "Obrigado, Joao. Qual sua duvida?"),
        ("Tenho uma assinatura mensal.", "Entendi. O que gostaria de saber sobre ela?"),
        ("Quero saber sobre upgrades.", "Temos opcoes de upgrade disponives."),
        ("Qual o preco do plano premium?", "O plano premium custa R$99/mes."),
        ("E o plano enterprise?", "O enterprise custa R$299/mes."),
        ("Tem desconto para anual?", "Sim, 10% de desconto no plano anual."),
        ("Preciso pensar.", "Sem problemas, tome seu tempo."),
        ("Voltei. Tenho outra duvida.", "Claro, pode perguntar."),
        ("Como cancelo minha assinatura?", "Voce pode cancelar nas configuracoes."),
    ]

    messages = []
    inserted = False

    for i, (user_msg, assistant_msg) in enumerate(filler_turns):
        # Insere o fato critico na posicao especificada
        if critical_fact_position == "beginning" and i == 1 and not inserted:
            messages.append({"role": "assistant", "content": critical_fact})
            messages.append({"role": "user", "content": "Ok, entendi."})
            inserted = True
        elif critical_fact_position == "middle" and i == 5 and not inserted:
            messages.append({"role": "assistant", "content": critical_fact})
            messages.append({"role": "user", "content": "Ok, anotado."})
            inserted = True

        messages.append({"role": "user", "content": user_msg})
        messages.append({"role": "assistant", "content": assistant_msg})

    if critical_fact_position == "end":
        messages.append({"role": "assistant", "content": critical_fact})
        messages.append({"role": "user", "content": "Certo."})

    # Pergunta final que exige o fato critico
    messages.append({
        "role": "user",
        "content": "Qual era o percentual exato do desconto especial, quem aprovou, e qual o codigo?"
    })

    return messages

# EXERCICIO: Teste com as 3 posicoes e compare a precisao das respostas.
# Depois, teste a versao com case facts no system prompt e veja se a posicao
# ainda importa.
```

### Versao em Go / Go Version

```go
package main

import (
	"github.com/anthropics/anthropic-sdk-go"
)

// buildLongConversation gera um historico de 20 turnos com um fato critico
// posicionado no inicio, meio ou fim.
func buildLongConversation(criticalFactPosition string) []anthropic.MessageParam {
	criticalFact := "O desconto especial de 23.7% foi aprovado pelo gerente Carlos " +
		"no dia 12/03, valido ate 30/04, codigo PROMO-X99."

	fillerTurns := [][2]string{
		{"Oi, preciso de ajuda com minha conta.", "Claro! Como posso ajudar?"},
		{"Meu nome e Joao.", "Obrigado, Joao. Qual sua duvida?"},
		{"Tenho uma assinatura mensal.", "Entendi. O que gostaria de saber sobre ela?"},
		{"Quero saber sobre upgrades.", "Temos opcoes de upgrade disponiveis."},
		{"Qual o preco do plano premium?", "O plano premium custa R$99/mes."},
		{"E o plano enterprise?", "O enterprise custa R$299/mes."},
		{"Tem desconto para anual?", "Sim, 10% de desconto no plano anual."},
		{"Preciso pensar.", "Sem problemas, tome seu tempo."},
		{"Voltei. Tenho outra duvida.", "Claro, pode perguntar."},
		{"Como cancelo minha assinatura?", "Voce pode cancelar nas configuracoes."},
	}

	var messages []anthropic.MessageParam
	inserted := false

	for i, turn := range fillerTurns {
		if criticalFactPosition == "beginning" && i == 1 && !inserted {
			messages = append(messages,
				anthropic.NewAssistantMessage(anthropic.NewTextBlock(criticalFact)),
				anthropic.NewUserMessage(anthropic.NewTextBlock("Ok, entendi.")),
			)
			inserted = true
		} else if criticalFactPosition == "middle" && i == 5 && !inserted {
			messages = append(messages,
				anthropic.NewAssistantMessage(anthropic.NewTextBlock(criticalFact)),
				anthropic.NewUserMessage(anthropic.NewTextBlock("Ok, anotado.")),
			)
			inserted = true
		}
		messages = append(messages,
			anthropic.NewUserMessage(anthropic.NewTextBlock(turn[0])),
			anthropic.NewAssistantMessage(anthropic.NewTextBlock(turn[1])),
		)
	}

	if criticalFactPosition == "end" {
		messages = append(messages,
			anthropic.NewAssistantMessage(anthropic.NewTextBlock(criticalFact)),
			anthropic.NewUserMessage(anthropic.NewTextBlock("Certo.")),
		)
	}

	messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock(
		"Qual era o percentual exato do desconto especial, quem aprovou, e qual o codigo?",
	)))

	return messages
}

// EXERCICIO: Teste com as 3 posicoes e compare a precisao das respostas.
// Depois, teste a versao com case facts no system prompt.
```

**Passo 1:** Execute o teste com `critical_fact_position` = "beginning", "middle", e "end".

**Passo 2:** Anote se o modelo responde com os 3 dados exatos (23.7%, Carlos, PROMO-X99) em cada caso.

**Passo 3:** Adicione os dados ao system prompt como case facts e repita. O resultado deve ser consistente independente da posicao.

---

## Questoes de Simulado

### Questao 1

Um agente de suporte ao cliente processa conversas com 20+ turnos. Na mensagem 18, o cliente pergunta "qual era o valor exato do meu reembolso?". O agente responde "o reembolso do seu pedido recente sera processado em breve", sem citar o valor de $247.83 que foi mencionado no turno 4. Qual e a causa raiz mais provavel?

A) O modelo tem uma limitacao inerente de memoria e nao consegue reter informacoes apos 10 turnos de conversa.

B) O historico conversacional foi sumarizado progressivamente e os dados transacionais (valor, numero do pedido) foram comprimidos em termos genericos como "pedido recente".

C) O modelo precisa de um system prompt mais enfatico pedindo para "lembrar todos os valores exatos mencionados na conversa".

D) O limite de tokens da API foi atingido e o historico foi truncado automaticamente pelo servidor.

<details>
<summary>Resposta</summary>

**B)** O historico conversacional foi sumarizado progressivamente e os dados transacionais (valor, numero do pedido) foram comprimidos em termos genericos como "pedido recente".

**Por que as outras estao erradas:**
- **A)** Modelos nao tem "memoria" entre chamadas — o historico e enviado integralmente a cada requisicao. Se o dado esta no contexto, o modelo acessa. O problema e que o dado foi removido pela sumarizacao.
- **C)** Instrucoes no system prompt nao resolvem se o dado nao existe mais no contexto. O modelo nao pode "lembrar" algo que foi removido. A solucao e preservar o dado, nao pedir que o modelo se esforce mais.
- **D)** A API nao trunca automaticamente — ela retorna erro se o contexto excede o limite. O truncamento e responsabilidade do desenvolvedor, e se foi feito, e uma forma de sumarizacao/perda de dados.

</details>

---

### Questao 2

Voce esta projetando um sistema de preservacao de contexto para um agente de atendimento financeiro. Qual abordagem garante que dados transacionais permanecem acessiveis ao longo de conversas longas?

A) Implementar sumarizacao progressiva com instrucao especial para "preservar todos os numeros e datas" durante o resumo.

B) Manter um bloco estruturado de fatos do caso (`case_facts`) que e incluido em toda requisicao e NUNCA entra no processo de sumarizacao, enquanto o historico narrativo e sumarizado normalmente.

C) Aumentar o `max_tokens` para o maior valor possivel, garantindo que o historico completo sempre caiba na janela de contexto.

D) Enviar apenas as ultimas 5 mensagens do historico, ja que o modelo da mais atencao ao final do contexto.

<details>
<summary>Resposta</summary>

**B)** Manter um bloco estruturado de fatos do caso que e incluido em toda requisicao e nunca entra no processo de sumarizacao.

**Por que as outras estao erradas:**
- **A)** Instrucoes de sumarizacao nao sao confiaveis — o modelo pode ainda assim comprimir "pedido #8891 de $247.83" para "pedido do cliente" mesmo com instrucoes em contrario. A separacao estrutural e mais robusta que instrucoes.
- **C)** `max_tokens` controla o tamanho da RESPOSTA, nao da entrada. E mesmo com janela de contexto grande, eventualmente a conversa cresce alem do limite. A solucao precisa funcionar independente do tamanho da janela.
- **D)** Truncar para 5 mensagens perde todo o contexto anterior, incluindo dados transacionais estabelecidos nos primeiros turnos.

</details>

---

### Questao 3

Uma ferramenta `order_lookup` retorna 40+ campos incluindo endereco, historico de auditoria, metadata interna e dados do pedido. O agente precisa responder "onde esta meu pedido?" para o cliente. Qual e a melhor pratica?

A) Enviar o resultado completo da ferramenta para que o modelo tenha contexto maximo e possa extrair o que precisa.

B) Configurar a ferramenta para retornar apenas campos de tracking por padrao, usando um parametro `verbose=true` quando mais dados forem necessarios.

C) Filtrar o resultado antes de anexar ao historico, mantendo apenas os campos relevantes para o contexto da pergunta (tracking number, status, datas de envio/entrega).

D) Comprimir o resultado da ferramenta usando sumarizacao do proprio modelo antes de anexar ao historico.

<details>
<summary>Resposta</summary>

**C)** Filtrar o resultado antes de anexar ao historico, mantendo apenas os campos relevantes para o contexto da pergunta.

**Por que as outras estao erradas:**
- **A)** Enviar 40+ campos consome tokens desnecessariamente e, em conversas longas, contribui para estouro de contexto. O modelo nao precisa de metadata interna para responder sobre tracking.
- **B)** Embora a ideia de parametrizar a ferramenta seja razoavel, a filtragem deve acontecer no lado do orquestrador, nao na ferramenta. A ferramenta pode precisar retornar dados completos para outros consumidores. A decisao de trimming e responsabilidade da camada de orquestracao.
- **D)** Sumarizar com o modelo adiciona uma chamada extra de API, latencia e custo. Filtragem programatica por campos e mais eficiente, deterministica e sem custo adicional.

</details>

---

### Questao 4

Em um sistema multi-agente, um subagente de pesquisa retorna seus resultados ao coordinator. Qual formato de retorno otimiza o consumo de contexto?

A) Texto narrativo detalhado com todo o raciocinio do subagente, para que o coordinator entenda como as conclusoes foram alcancadas.

B) Dados estruturados (JSON) contendo apenas os resultados relevantes, sem o raciocinio intermediario do subagente.

C) Um resumo de uma frase com o resultado principal, omitindo detalhes para economizar tokens ao maximo.

D) O historico completo de mensagens do subagente, para que o coordinator tenha contexto total.

<details>
<summary>Resposta</summary>

**B)** Dados estruturados (JSON) contendo apenas os resultados relevantes, sem o raciocinio intermediario do subagente.

**Por que as outras estao erradas:**
- **A)** O raciocinio intermediario do subagente consome tokens sem agregar valor ao coordinator. O coordinator precisa dos DADOS, nao do processo de pensamento.
- **C)** Uma unica frase pode omitir dados criticos (numeros, datas, fontes). Dados estruturados permitem incluir todos os campos relevantes de forma compacta.
- **D)** O historico completo do subagente e extremamente verboso (inclui tool calls, resultados intermediarios, raciocinio) e consumiria a janela de contexto do coordinator rapidamente.

</details>

---

## Checkpoint Feynman

Antes de avancar, responda SEM consultar o material:

1. **Explique por que sumarizacao progressiva e perigosa para dados transacionais.** De um exemplo especifico de dado que seria perdido.

2. **Desenhe a estrutura de um bloco de case facts.** Quais categorias de dados ele deve conter em um cenario de atendimento ao cliente?

3. **O que e o efeito "Lost in the Middle"?** Onde voce deve posicionar informacoes criticas no contexto e por que?

4. **Por que filtrar tool results antes de anexar ao historico?** Calcule: se uma ferramenta retorna 2000 tokens e voce precisa de 200, quanto voce economiza em 10 chamadas ao longo da conversa?

5. **Explique para alguem nao-tecnico por que o agente "esquece" dados do cliente.** Use a analogia do advogado e do estagiario.

<details>
<summary>Gabarito resumido</summary>

1. Sumarizacao comprime "$247.83 do pedido #8891 em 03/03" para "pedido recente do cliente". O modelo so tem acesso ao resumo e nao consegue citar valores exatos.

2. Customer (name, id, account_type), Orders (order_id, amount, date, status), Commitments (promessas feitas ao cliente com valores e datas), Escalation History (se houve).

3. Modelos dao mais atencao ao inicio e fim do contexto, menos ao meio. Informacoes criticas devem ir no system prompt (inicio) e/ou proximas a pergunta atual (fim).

4. Economia por chamada: 1800 tokens. Em 10 chamadas: 18.000 tokens economizados. Isso pode ser a diferenca entre caber no contexto ou nao em uma conversa longa.

5. O estagiario (sumarizacao) resume as sessoes do tribunal cada vez mais vagamente. O advogado (agente) perde acesso aos numeros exatos. A solucao e o caderno de fatos separado que nunca e resumido — o agente sempre consulta os dados originais ali.

</details>
