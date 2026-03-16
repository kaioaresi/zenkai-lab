# Modulo 04 - Enforcement de Workflow e Handoff

> **Task Statement 1.4** | Dominio 1: Arquitetura Agentica & Orquestracao (27%)

---

## Pergunta Gatilho

Seu agente de suporte ao cliente processa reembolsos corretamente 92% das vezes, mas dados de producao mostram que em 8% dos casos ele processa o reembolso **sem verificar a titularidade da conta**. Qual abordagem resolve esse problema com garantia de 100%?

Se voce pensou em "melhorar o system prompt" ou "adicionar few-shot examples", este modulo vai mudar sua forma de pensar.

---

## Analogia Feynman

Pense em um aeroporto.

Existem duas formas de garantir que passageiros mostrem o passaporte antes de embarcar:

1. **Placa na parede**: "Apresente seu passaporte antes de embarcar." A maioria das pessoas obedece. Mas de vez em quando, alguem passa direto porque estava distraida, porque a placa estava escondida, ou porque simplesmente ignorou.

2. **Catraca fisica**: Voce literalmente NAO CONSEGUE passar para a area de embarque sem escanear o passaporte. Nao importa se voce esta distraido, apressado, ou tentando burlar. A catraca e um bloqueio fisico.

No mundo de agentes de IA:
- **Placa na parede** = instrucoes no system prompt ("sempre verifique a conta antes de processar reembolso")
- **Catraca fisica** = prerequisite gate programatico (a tool de reembolso so executa se `verify_account` ja foi chamada)

A placa funciona na maioria das vezes. A catraca funciona **todas as vezes**.

O exame quer que voce saiba **quando usar cada uma**.

---

## Teoria (30%)

### O Espectro de Enforcement

Existem dois extremos para garantir que um agente siga regras:

#### 1. Prompt-Based Guidance (Orientacao via Prompt)

Instrucoes no system prompt que dizem ao modelo o que fazer:

```
System prompt: "Antes de processar qualquer reembolso, SEMPRE verifique
a identidade do cliente chamando verify_account. Nunca pule esta etapa."
```

**Caracteristicas:**
- Funciona na maioria das vezes (90-98%)
- Taxa de falha nao-zero — o modelo PODE ignorar
- Facil de implementar e modificar
- Adequado para regras de baixo risco

#### 2. Programmatic Enforcement (Enforcement Programatico)

Hooks ou prerequisite gates que **fisicamente bloqueiam** a execucao de ferramentas ate que pre-condicoes sejam satisfeitas:

```python
# A tool process_refund so executa se verify_account ja retornou sucesso
# Nao importa o que o modelo "decide" — o codigo bloqueia
```

**Caracteristicas:**
- Funciona 100% das vezes
- O modelo nao pode burlar — e codigo, nao instrucao
- Requer implementacao no Agent SDK (hooks)
- Adequado para regras de alto risco

### A Regra de Decisao do Exame

Esta e a regra mais testada do Dominio 1:

```
SE consequencia = financeira / seguranca / compliance
    ENTAO → enforcement programatico (hooks, prerequisite gates)

SE consequencia = formatacao / estilo / preferencia
    ENTAO → prompt-based guidance
```

**Exemplos de alto risco (programatico):**
- Processar reembolso sem verificar conta
- Transferir dinheiro sem validacao de compliance
- Acessar dados sensiveis sem autenticacao
- Aprovar transacao acima de limite sem gerente

**Exemplos de baixo risco (prompt guidance):**
- Responder em tom formal vs informal
- Formatar output como tabela vs lista
- Incluir saudacao no inicio da resposta
- Usar terminologia tecnica vs leiga

### Requisicoes Multi-Concern

Quando um cliente chega com multiplos problemas em uma unica mensagem:

> "Meu pedido #1234 chegou quebrado, eu fui cobrado duas vezes no cartao, e o app nao carrega minha lista de desejos."

O agente deve:
1. **Decompor** a mensagem em itens distintos (produto quebrado, cobranca dupla, bug no app)
2. **Investigar cada item em paralelo** (chamar tools simultaneamente)
3. **Sintetizar** uma resolucao unificada (uma resposta coerente que aborda tudo)

### Protocolos de Handoff Estruturado

Quando o agente escala para um humano, o handoff deve ser **self-contained** porque:

> **O atendente humano NAO tem acesso ao transcript da conversa.**

O handoff deve compilar:

| Campo | Descricao | Exemplo |
|-------|-----------|---------|
| Customer ID | Identificador unico | `CUST-78432` |
| Resumo da Conversa | O que aconteceu ate agora | "Cliente reportou cobranca dupla de R$299,90 no pedido #1234" |
| Analise de Causa Raiz | O que o agente descobriu | "Sistema confirma duas transacoes identicas em 2min de intervalo" |
| Valor do Reembolso | Quantia calculada | R$ 299,90 |
| Acao Recomendada | O que o agente sugere | "Reembolsar segunda cobranca + oferecer cupom de 10%" |

Se o handoff for incompleto, o atendente humano precisa re-investigar tudo do zero — desperdicio de tempo e experiencia ruim para o cliente.

---

## Armadilhas do Exame

### Armadilha 1: Prompt-Based para High-Stakes

O exame VAI apresentar opcoes como:
- "Adicionar instrucao enfatica no system prompt: 'NUNCA processe reembolso sem verificar a conta'"
- "Incluir few-shot examples mostrando a sequencia correta"

Essas opcoes parecem razoaveis. **REJEITE-AS** quando o cenario envolver dinheiro, seguranca ou compliance.

### Armadilha 2: Routing Classifier como Solucao

Um routing classifier decide PARA ONDE enviar a requisicao, nao COMO executar o workflow. Ele nao garante que etapas pre-requisito sejam cumpridas.

### Armadilha 3: Handoff Incompleto

Se a questao fala em escalar para humano e uma das opcoes e "transferir a conversa", essa opcao esta ERRADA. O humano nao tem o transcript. O handoff deve ser um pacote de informacoes compilado.

### Armadilha 4: "Enhanced System Prompt" para Taxa de Falha

Se o cenario diz que dados de producao mostram falhas (ex: "8% dos casos nao seguem o protocolo"), a solucao nao e melhorar o prompt. Prompt-based SEMPRE tera taxa de falha nao-zero. Enforcement programatico e a unica forma de ir a 0%.

---

## Lab Pratico (70%)

### Lab 4.1 — Analisando o Problema: 8% de Falha

**Cenario**: Dados de producao mostram que em 8% dos casos, seu agente de suporte processa reembolsos sem verificar a titularidade da conta.

Vamos analisar as quatro opcoes possiveis:

#### Opcao A: Prerequisite Gate Programatico

```python
import anthropic
from datetime import datetime

# Registro de tools ja executadas nesta sessao
executed_tools: dict[str, dict] = {}

def pre_tool_hook(tool_name: str, tool_input: dict) -> dict | None:
    """
    Hook que intercepta chamadas de tool ANTES da execucao.
    Retorna None para permitir, ou dict com erro para bloquear.
    """
    if tool_name == "process_refund":
        # Verificar se verify_account foi executada com sucesso
        if "verify_account" not in executed_tools:
            return {
                "error": True,
                "message": (
                    "BLOQUEADO: process_refund requer que verify_account "
                    "seja executada primeiro. Chame verify_account com o "
                    "customer_id antes de processar o reembolso."
                )
            }

        # Verificar se a verificacao foi bem-sucedida
        verification = executed_tools["verify_account"]
        if not verification.get("verified"):
            return {
                "error": True,
                "message": (
                    "BLOQUEADO: verify_account retornou verificacao "
                    "negativa. Nao e possivel processar reembolso para "
                    "conta nao verificada."
                )
            }

        # Verificar se a verificacao nao expirou (5 minutos)
        verified_at = verification.get("timestamp")
        if verified_at:
            elapsed = (datetime.now() - verified_at).total_seconds()
            if elapsed > 300:
                return {
                    "error": True,
                    "message": (
                        "BLOQUEADO: verificacao de conta expirou "
                        f"({int(elapsed)}s). Execute verify_account "
                        "novamente."
                    )
                }

    return None  # Permitir execucao


def post_tool_hook(tool_name: str, tool_result: dict) -> dict:
    """
    Hook que intercepta resultados de tool APOS a execucao.
    Registra tools executadas para verificacao de prerequisitos.
    """
    if tool_name == "verify_account":
        executed_tools["verify_account"] = {
            "verified": tool_result.get("verified", False),
            "customer_id": tool_result.get("customer_id"),
            "timestamp": datetime.now()
        }

    return tool_result  # Passar resultado sem modificacao
```

### Implementacao em Go / Go Implementation

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

// executedTools registra tools ja executadas nesta sessao.
var (
	executedTools   = make(map[string]toolExecution)
	executedToolsMu sync.RWMutex
)

type toolExecution struct {
	Verified   bool
	CustomerID string
	Timestamp  time.Time
}

// preToolHook intercepta chamadas de tool ANTES da execucao.
// Retorna um erro nao-nil para bloquear, nil para permitir.
func preToolHook(toolName string, toolInput map[string]any) error {
	if toolName == "process_refund" {
		executedToolsMu.RLock()
		verification, exists := executedTools["verify_account"]
		executedToolsMu.RUnlock()

		// Verificar se verify_account foi executada
		if !exists {
			return fmt.Errorf(
				"BLOQUEADO: process_refund requer que verify_account "+
					"seja executada primeiro. Chame verify_account com o "+
					"customer_id antes de processar o reembolso",
			)
		}

		// Verificar se a verificacao foi bem-sucedida
		if !verification.Verified {
			return fmt.Errorf(
				"BLOQUEADO: verify_account retornou verificacao "+
					"negativa. Nao e possivel processar reembolso para "+
					"conta nao verificada",
			)
		}

		// Verificar se a verificacao nao expirou (5 minutos)
		elapsed := time.Since(verification.Timestamp)
		if elapsed > 5*time.Minute {
			return fmt.Errorf(
				"BLOQUEADO: verificacao de conta expirou (%s). "+
					"Execute verify_account novamente",
				elapsed.Truncate(time.Second),
			)
		}
	}

	return nil // Permitir execucao
}

// postToolHook intercepta resultados de tool APOS a execucao.
// Registra tools executadas para verificacao de prerequisitos.
func postToolHook(toolName string, toolResult map[string]any) {
	if toolName == "verify_account" {
		verified, _ := toolResult["verified"].(bool)
		customerID, _ := toolResult["customer_id"].(string)

		executedToolsMu.Lock()
		executedTools["verify_account"] = toolExecution{
			Verified:   verified,
			CustomerID: customerID,
			Timestamp:  time.Now(),
		}
		executedToolsMu.Unlock()
	}
}
```

**Por que funciona**: O codigo FISICAMENTE impede `process_refund` de executar sem `verify_account`. O modelo nao tem como burlar isso. Taxa de falha: **0%**.

#### Opcao B: Enhanced System Prompt

```
System prompt: "REGRA CRITICA: Voce DEVE chamar verify_account antes de
process_refund. NUNCA pule esta etapa. Se o cliente pedir reembolso,
primeiro verifique a conta. Isso e obrigatorio e inegociavel."
```

**Por que NAO funciona**: Prompts sao probabilisticos. Mesmo com linguagem enfatica ("NUNCA", "CRITICA", "obrigatorio"), o modelo pode ignorar em edge cases. Se ja falha 8% das vezes, melhorar o prompt pode reduzir para 3-5%, mas NUNCA para 0%.

#### Opcao C: Few-Shot Examples

```
System prompt: "Exemplos de como processar reembolsos:

Exemplo 1:
Cliente: Quero reembolso do pedido #1234
Agente: Vou verificar sua conta primeiro. [chama verify_account]
Agente: Conta verificada. Processando reembolso. [chama process_refund]

Exemplo 2:
Cliente: Cobrado errado, quero meu dinheiro de volta
Agente: Preciso confirmar sua identidade. [chama verify_account]
Agente: Identidade confirmada. [chama process_refund]"
```

**Por que NAO funciona**: Few-shot melhora consistency para FORMATO e ESTILO, nao para enforcement de regras. O modelo pode seguir o padrao 95% das vezes, mas few-shot nao cria um bloqueio fisico.

#### Opcao D: Routing Classifier

```python
def route_request(message: str) -> str:
    """Classifica a intencao e roteia para o agente certo."""
    if "reembolso" in message or "refund" in message:
        return "refund_agent"
    elif "bug" in message or "erro" in message:
        return "tech_support_agent"
    return "general_agent"
```

**Por que NAO funciona**: O routing classifier decide PARA QUAL agente enviar a requisicao. Ele nao controla COMO o agente executa o workflow internamente. O `refund_agent` ainda pode pular a verificacao.

#### Resposta correta: A

### Lab 4.2 — Implementando Prerequisite Gates com Agent SDK

```python
import anthropic
from dataclasses import dataclass, field
from datetime import datetime


@dataclass
class WorkflowState:
    """Rastreia o estado do workflow para enforcement de prerequisitos."""
    verified_accounts: dict[str, datetime] = field(default_factory=dict)
    pending_refunds: list[dict] = field(default_factory=list)
    VERIFICATION_TTL_SECONDS: int = 300  # 5 minutos

    def is_account_verified(self, customer_id: str) -> bool:
        """Verifica se a conta foi verificada e se a verificacao e valida."""
        if customer_id not in self.verified_accounts:
            return False

        elapsed = (datetime.now() - self.verified_accounts[customer_id]).total_seconds()
        if elapsed > self.VERIFICATION_TTL_SECONDS:
            del self.verified_accounts[customer_id]
            return False

        return True

    def register_verification(self, customer_id: str):
        """Registra verificacao bem-sucedida."""
        self.verified_accounts[customer_id] = datetime.now()


# Estado global do workflow
workflow = WorkflowState()


# =====================================================
# Definicao das Tools
# =====================================================

tools = [
    {
        "name": "verify_account",
        "description": (
            "Verifica a titularidade da conta do cliente. "
            "DEVE ser chamada antes de qualquer operacao financeira."
        ),
        "input_schema": {
            "type": "object",
            "properties": {
                "customer_id": {
                    "type": "string",
                    "description": "ID unico do cliente (ex: CUST-12345)"
                }
            },
            "required": ["customer_id"]
        }
    },
    {
        "name": "process_refund",
        "description": (
            "Processa reembolso para o cliente. "
            "Requer verify_account executada previamente."
        ),
        "input_schema": {
            "type": "object",
            "properties": {
                "customer_id": {
                    "type": "string",
                    "description": "ID do cliente"
                },
                "order_id": {
                    "type": "string",
                    "description": "ID do pedido"
                },
                "amount": {
                    "type": "number",
                    "description": "Valor do reembolso em reais"
                },
                "reason": {
                    "type": "string",
                    "description": "Motivo do reembolso"
                }
            },
            "required": ["customer_id", "order_id", "amount", "reason"]
        }
    },
    {
        "name": "escalate_to_human",
        "description": (
            "Escala o caso para um atendente humano com handoff estruturado. "
            "Use quando: o cliente pede explicitamente, ha gap de politica, "
            "ou nao ha progresso apos tentativas."
        ),
        "input_schema": {
            "type": "object",
            "properties": {
                "customer_id": {"type": "string"},
                "conversation_summary": {
                    "type": "string",
                    "description": "Resumo completo do que aconteceu"
                },
                "root_cause": {
                    "type": "string",
                    "description": "Analise da causa raiz do problema"
                },
                "refund_amount": {
                    "type": "number",
                    "description": "Valor calculado do reembolso, se aplicavel"
                },
                "recommended_action": {
                    "type": "string",
                    "description": "Acao recomendada para o atendente"
                }
            },
            "required": [
                "customer_id",
                "conversation_summary",
                "root_cause",
                "recommended_action"
            ]
        }
    }
]


# =====================================================
# Hooks de Enforcement
# =====================================================

def enforce_prerequisite(tool_name: str, tool_input: dict) -> dict | None:
    """
    Pre-tool hook: bloqueia tools que requerem prerequisitos nao cumpridos.

    Retorna:
        None -> permite execucao
        dict -> bloqueia com mensagem de erro
    """
    if tool_name == "process_refund":
        customer_id = tool_input.get("customer_id", "")

        if not workflow.is_account_verified(customer_id):
            return {
                "type": "tool_result",
                "content": (
                    f"BLOQUEADO: Conta {customer_id} nao verificada. "
                    "Execute verify_account primeiro."
                ),
                "is_error": True
            }

    return None


def handle_tool_result(tool_name: str, tool_input: dict, result: str) -> str:
    """
    Post-tool hook: registra resultados relevantes para o estado do workflow.
    """
    if tool_name == "verify_account":
        customer_id = tool_input.get("customer_id", "")
        if "verificada com sucesso" in result.lower() or "verified" in result.lower():
            workflow.register_verification(customer_id)

    return result


# =====================================================
# Loop Agentico com Enforcement
# =====================================================

def run_agent_with_enforcement(user_message: str):
    """Executa o loop agentico com prerequisite gates."""
    client = anthropic.Anthropic()

    messages = [{"role": "user", "content": user_message}]

    system_prompt = """Voce e um agente de suporte ao cliente.
Regras:
- Para reembolsos, verifique a conta do cliente primeiro com verify_account
- Se nao conseguir resolver, escale para humano com todas as informacoes
- Decomponha requisicoes multi-concern em itens separados
- Investigue cada item e sintetize uma resolucao unificada"""

    while True:
        response = client.messages.create(
            model="claude-sonnet-4-20250514",
            max_tokens=4096,
            system=system_prompt,
            tools=tools,
            messages=messages
        )

        # Verificar stop_reason
        if response.stop_reason == "end_turn":
            # Modelo terminou — extrair texto final
            for block in response.content:
                if hasattr(block, "text"):
                    print(f"\nAgente: {block.text}")
            break

        # Processar tool_use blocks
        tool_results = []
        for block in response.content:
            if block.type == "tool_use":
                tool_name = block.name
                tool_input = block.input

                # ===== PRE-TOOL HOOK: ENFORCEMENT =====
                blocked = enforce_prerequisite(tool_name, tool_input)
                if blocked:
                    print(f"  [HOOK] {blocked['content']}")
                    tool_results.append({
                        "type": "tool_result",
                        "tool_use_id": block.id,
                        "content": blocked["content"],
                        "is_error": True
                    })
                    continue

                # Executar a tool (simulacao)
                result = simulate_tool(tool_name, tool_input)

                # ===== POST-TOOL HOOK: REGISTRO =====
                result = handle_tool_result(tool_name, tool_input, result)

                print(f"  [TOOL] {tool_name} -> {result[:100]}...")
                tool_results.append({
                    "type": "tool_result",
                    "tool_use_id": block.id,
                    "content": result
                })

        # Adicionar resposta do modelo e resultados das tools
        messages.append({"role": "assistant", "content": response.content})
        messages.append({"role": "user", "content": tool_results})


def simulate_tool(tool_name: str, tool_input: dict) -> str:
    """Simula execucao de tools para o lab."""
    if tool_name == "verify_account":
        return f"Conta {tool_input['customer_id']} verificada com sucesso. Titular: Joao Silva."

    if tool_name == "process_refund":
        return (
            f"Reembolso de R${tool_input['amount']:.2f} processado "
            f"para pedido {tool_input['order_id']}. "
            f"ID transacao: TXN-{tool_input['order_id']}-REF"
        )

    if tool_name == "escalate_to_human":
        return (
            f"Caso escalado para atendente humano. "
            f"Ticket criado: TKT-{tool_input['customer_id']}-001"
        )

    return "Tool nao reconhecida"


# =====================================================
# Teste: O que acontece sem enforcement vs com enforcement
# =====================================================

if __name__ == "__main__":
    print("=" * 60)
    print("TESTE: Agente com Prerequisite Gate")
    print("=" * 60)
    print()

    # Este cenario forca o agente a seguir o protocolo
    run_agent_with_enforcement(
        "Sou o cliente CUST-78432. Quero reembolso do pedido #9876, "
        "fui cobrado R$299,90 duas vezes."
    )
```

### Implementacao em Go / Go Implementation

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

// WorkflowState rastreia o estado do workflow para enforcement de prerequisitos.
type WorkflowState struct {
	VerifiedAccounts     map[string]time.Time
	PendingRefunds       []map[string]any
	VerificationTTL      time.Duration
}

// NewWorkflowState cria um estado de workflow com TTL padrao de 5 minutos.
func NewWorkflowState() *WorkflowState {
	return &WorkflowState{
		VerifiedAccounts: make(map[string]time.Time),
		VerificationTTL:  5 * time.Minute,
	}
}

// IsAccountVerified verifica se a conta foi verificada e se a verificacao e valida.
func (w *WorkflowState) IsAccountVerified(customerID string) bool {
	verifiedAt, exists := w.VerifiedAccounts[customerID]
	if !exists {
		return false
	}
	if time.Since(verifiedAt) > w.VerificationTTL {
		delete(w.VerifiedAccounts, customerID)
		return false
	}
	return true
}

// RegisterVerification registra verificacao bem-sucedida.
func (w *WorkflowState) RegisterVerification(customerID string) {
	w.VerifiedAccounts[customerID] = time.Now()
}

// EnforcePrerequisite e o pre-tool hook: bloqueia tools sem prerequisitos.
func (w *WorkflowState) EnforcePrerequisite(toolName string, toolInput map[string]any) error {
	if toolName == "process_refund" {
		customerID, _ := toolInput["customer_id"].(string)
		if !w.IsAccountVerified(customerID) {
			return fmt.Errorf(
				"BLOQUEADO: Conta %s nao verificada. Execute verify_account primeiro",
				customerID,
			)
		}
	}
	return nil
}

// HandleToolResult e o post-tool hook: registra resultados relevantes.
func (w *WorkflowState) HandleToolResult(toolName string, toolInput map[string]any, result string) {
	if toolName == "verify_account" {
		customerID, _ := toolInput["customer_id"].(string)
		lower := strings.ToLower(result)
		if strings.Contains(lower, "verificada com sucesso") || strings.Contains(lower, "verified") {
			w.RegisterVerification(customerID)
		}
	}
}

// SimulateTool simula execucao de tools para o lab.
func SimulateTool(toolName string, toolInput map[string]any) string {
	switch toolName {
	case "verify_account":
		return fmt.Sprintf("Conta %s verificada com sucesso. Titular: Joao Silva.", toolInput["customer_id"])
	case "process_refund":
		amount, _ := toolInput["amount"].(float64)
		return fmt.Sprintf("Reembolso de R$%.2f processado para pedido %s. ID transacao: TXN-%s-REF",
			amount, toolInput["order_id"], toolInput["order_id"])
	case "escalate_to_human":
		return fmt.Sprintf("Caso escalado para atendente humano. Ticket criado: TKT-%s-001",
			toolInput["customer_id"])
	default:
		return "Tool nao reconhecida"
	}
}

// RunAgentWithEnforcement executa o loop agentico com prerequisite gates.
func RunAgentWithEnforcement(userMessage string) {
	client := anthropic.NewClient()
	workflow := NewWorkflowState()

	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock(userMessage)),
	}

	systemPrompt := `Voce e um agente de suporte ao cliente.
Regras:
- Para reembolsos, verifique a conta do cliente primeiro com verify_account
- Se nao conseguir resolver, escale para humano com todas as informacoes
- Decomponha requisicoes multi-concern em itens separados
- Investigue cada item e sintetize uma resolucao unificada`

	// Definicao de tools usando anthropic.Tool
	tools := []anthropic.ToolUnionParam{
		anthropic.ToolUnionParam{
			OfTool: &anthropic.ToolParam{
				Name:        "verify_account",
				Description: anthropic.String("Verifica a titularidade da conta do cliente."),
				InputSchema: anthropic.ToolInputSchemaParam{
					Properties: map[string]any{
						"customer_id": map[string]any{
							"type":        "string",
							"description": "ID unico do cliente (ex: CUST-12345)",
						},
					},
					Required: []string{"customer_id"},
				},
			},
		},
		anthropic.ToolUnionParam{
			OfTool: &anthropic.ToolParam{
				Name:        "process_refund",
				Description: anthropic.String("Processa reembolso para o cliente."),
				InputSchema: anthropic.ToolInputSchemaParam{
					Properties: map[string]any{
						"customer_id": map[string]any{"type": "string"},
						"order_id":    map[string]any{"type": "string"},
						"amount":      map[string]any{"type": "number"},
						"reason":      map[string]any{"type": "string"},
					},
					Required: []string{"customer_id", "order_id", "amount", "reason"},
				},
			},
		},
		anthropic.ToolUnionParam{
			OfTool: &anthropic.ToolParam{
				Name:        "escalate_to_human",
				Description: anthropic.String("Escala o caso para um atendente humano com handoff estruturado."),
				InputSchema: anthropic.ToolInputSchemaParam{
					Properties: map[string]any{
						"customer_id":          map[string]any{"type": "string"},
						"conversation_summary": map[string]any{"type": "string"},
						"root_cause":           map[string]any{"type": "string"},
						"recommended_action":   map[string]any{"type": "string"},
					},
					Required: []string{"customer_id", "conversation_summary", "root_cause", "recommended_action"},
				},
			},
		},
	}

	for {
		response, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
			Model:    anthropic.ModelClaudeSonnet4_20250514,
			MaxTokens: 4096,
			System:   []anthropic.TextBlockParam{anthropic.NewTextBlock(systemPrompt)},
			Tools:    tools,
			Messages: messages,
		})
		if err != nil {
			fmt.Printf("Erro na API: %v\n", err)
			return
		}

		// Verificar stop_reason
		if response.StopReason == "end_turn" {
			for _, block := range response.Content {
				if block.Type == "text" {
					fmt.Printf("\nAgente: %s\n", block.Text)
				}
			}
			break
		}

		// Processar tool_use blocks
		var toolResults []anthropic.ContentBlockParamUnion
		for _, block := range response.Content {
			if block.Type != "tool_use" {
				continue
			}

			var toolInput map[string]any
			_ = json.Unmarshal([]byte(block.Input.AsUnion().Value), &toolInput)

			// ===== PRE-TOOL HOOK: ENFORCEMENT =====
			if err := workflow.EnforcePrerequisite(block.Name, toolInput); err != nil {
				fmt.Printf("  [HOOK] %s\n", err)
				toolResults = append(toolResults, anthropic.NewToolResultBlock(
					block.ID, err.Error(), true,
				))
				continue
			}

			// Executar a tool (simulacao)
			result := SimulateTool(block.Name, toolInput)

			// ===== POST-TOOL HOOK: REGISTRO =====
			workflow.HandleToolResult(block.Name, toolInput, result)

			fmt.Printf("  [TOOL] %s -> %s\n", block.Name, result)
			toolResults = append(toolResults, anthropic.NewToolResultBlock(
				block.ID, result, false,
			))
		}

		// Adicionar resposta do modelo e resultados das tools
		messages = append(messages, anthropic.NewAssistantMessage(response.Content...))
		messages = append(messages, anthropic.NewUserMessage(toolResults...))
	}
}

func main() {
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("TESTE: Agente com Prerequisite Gate")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println()

	RunAgentWithEnforcement(
		"Sou o cliente CUST-78432. Quero reembolso do pedido #9876, " +
			"fui cobrado R$299,90 duas vezes.",
	)
}
```

### Lab 4.3 — Handoff Estruturado

Implemente o handoff que o exame exige — self-contained, com todas as informacoes que o atendente humano precisa:

```python
from dataclasses import dataclass
from typing import Optional


@dataclass
class HandoffPacket:
    """
    Pacote de handoff para escalacao humana.

    REGRA DO EXAME: O atendente humano NAO tem acesso ao transcript
    da conversa. Tudo que ele precisa saber deve estar NESTE pacote.
    """
    customer_id: str
    conversation_summary: str
    root_cause_analysis: str
    recommended_action: str
    refund_amount: Optional[float] = None
    order_ids: list[str] = None
    priority: str = "normal"  # normal, high, critical

    def validate(self) -> list[str]:
        """Valida se o handoff esta completo."""
        errors = []

        if not self.customer_id:
            errors.append("customer_id ausente")
        if not self.conversation_summary or len(self.conversation_summary) < 20:
            errors.append("conversation_summary ausente ou muito curto")
        if not self.root_cause_analysis or len(self.root_cause_analysis) < 20:
            errors.append("root_cause_analysis ausente ou muito curto")
        if not self.recommended_action:
            errors.append("recommended_action ausente")

        return errors

    def to_dict(self) -> dict:
        """Converte para dicionario para envio."""
        errors = self.validate()
        if errors:
            raise ValueError(
                f"Handoff incompleto. Campos faltando: {', '.join(errors)}"
            )

        return {
            "customer_id": self.customer_id,
            "summary": self.conversation_summary,
            "root_cause": self.root_cause_analysis,
            "action": self.recommended_action,
            "refund": self.refund_amount,
            "orders": self.order_ids or [],
            "priority": self.priority
        }


# Exemplo de handoff bem feito
handoff_bom = HandoffPacket(
    customer_id="CUST-78432",
    conversation_summary=(
        "Cliente reportou cobranca dupla de R$299,90 no pedido #9876. "
        "Agente verificou conta com sucesso. Sistema confirma duas "
        "transacoes identicas (TXN-001 e TXN-002) processadas com "
        "2 minutos de intervalo no mesmo cartao final 4532."
    ),
    root_cause_analysis=(
        "Timeout na resposta do gateway de pagamento causou retry "
        "automatico, resultando em cobranca dupla. Bug conhecido "
        "no modulo de pagamento (ticket ENG-4521)."
    ),
    recommended_action=(
        "Reembolsar R$299,90 referente a TXN-002 (segunda cobranca). "
        "Oferecer cupom de 10% como compensacao pelo inconveniente."
    ),
    refund_amount=299.90,
    order_ids=["#9876"],
    priority="high"
)

# Exemplo de handoff RUIM (que o exame quer que voce identifique)
handoff_ruim = HandoffPacket(
    customer_id="CUST-78432",
    conversation_summary="Cliente quer reembolso",  # Muito vago!
    root_cause_analysis="",  # Vazio!
    recommended_action="Resolver o problema do cliente"  # Generico!
)

# Testar
print("Handoff BOM:")
print(handoff_bom.to_dict())
print()

print("Handoff RUIM:")
print(handoff_ruim.validate())  # -> lista de erros
```

### Implementacao em Go / Go Implementation

```go
package main

import (
	"errors"
	"fmt"
	"strings"
)

// HandoffPacket e o pacote de handoff para escalacao humana.
//
// REGRA DO EXAME: O atendente humano NAO tem acesso ao transcript
// da conversa. Tudo que ele precisa saber deve estar NESTE pacote.
type HandoffPacket struct {
	CustomerID          string   `json:"customer_id"`
	ConversationSummary string   `json:"summary"`
	RootCauseAnalysis   string   `json:"root_cause"`
	RecommendedAction   string   `json:"action"`
	RefundAmount        *float64 `json:"refund,omitempty"`
	OrderIDs            []string `json:"orders,omitempty"`
	Priority            string   `json:"priority"` // normal, high, critical
}

// Validate verifica se o handoff esta completo.
// Retorna lista de erros encontrados.
func (h *HandoffPacket) Validate() []string {
	var errs []string

	if h.CustomerID == "" {
		errs = append(errs, "customer_id ausente")
	}
	if len(h.ConversationSummary) < 20 {
		errs = append(errs, "conversation_summary ausente ou muito curto")
	}
	if len(h.RootCauseAnalysis) < 20 {
		errs = append(errs, "root_cause_analysis ausente ou muito curto")
	}
	if h.RecommendedAction == "" {
		errs = append(errs, "recommended_action ausente")
	}

	return errs
}

// ToMap converte para map para envio. Retorna erro se handoff incompleto.
func (h *HandoffPacket) ToMap() (map[string]any, error) {
	if errs := h.Validate(); len(errs) > 0 {
		return nil, fmt.Errorf("handoff incompleto. Campos faltando: %s",
			strings.Join(errs, ", "))
	}

	result := map[string]any{
		"customer_id": h.CustomerID,
		"summary":     h.ConversationSummary,
		"root_cause":  h.RootCauseAnalysis,
		"action":      h.RecommendedAction,
		"orders":      h.OrderIDs,
		"priority":    h.Priority,
	}
	if h.RefundAmount != nil {
		result["refund"] = *h.RefundAmount
	}
	return result, nil
}

func main() {
	refundAmount := 299.90

	// Exemplo de handoff bem feito
	handoffBom := HandoffPacket{
		CustomerID: "CUST-78432",
		ConversationSummary: "Cliente reportou cobranca dupla de R$299,90 no pedido #9876. " +
			"Agente verificou conta com sucesso. Sistema confirma duas " +
			"transacoes identicas (TXN-001 e TXN-002) processadas com " +
			"2 minutos de intervalo no mesmo cartao final 4532.",
		RootCauseAnalysis: "Timeout na resposta do gateway de pagamento causou retry " +
			"automatico, resultando em cobranca dupla. Bug conhecido " +
			"no modulo de pagamento (ticket ENG-4521).",
		RecommendedAction: "Reembolsar R$299,90 referente a TXN-002 (segunda cobranca). " +
			"Oferecer cupom de 10% como compensacao pelo inconveniente.",
		RefundAmount: &refundAmount,
		OrderIDs:     []string{"#9876"},
		Priority:     "high",
	}

	// Exemplo de handoff RUIM (que o exame quer que voce identifique)
	handoffRuim := HandoffPacket{
		CustomerID:          "CUST-78432",
		ConversationSummary: "Cliente quer reembolso", // Muito vago!
		RootCauseAnalysis:   "",                       // Vazio!
		RecommendedAction:   "Resolver o problema do cliente", // Generico!
	}

	fmt.Println("Handoff BOM:")
	if data, err := handoffBom.ToMap(); err != nil {
		fmt.Printf("  Erro: %v\n", err)
	} else {
		fmt.Printf("  %v\n", data)
	}

	fmt.Println()
	fmt.Println("Handoff RUIM:")
	if errs := handoffRuim.Validate(); len(errs) > 0 {
		fmt.Printf("  Erros: %v\n", errs)
	}

	// Verificacao: ToMap deve falhar para handoff ruim
	if _, err := handoffRuim.ToMap(); err != nil {
		var validErr error
		if errors.As(err, &validErr) {
			fmt.Printf("  ToMap bloqueado: %v\n", err)
		}
	}
}
```

### Lab 4.4 — Requisicao Multi-Concern

Pratique a decomposicao de requisicoes complexas:

```python
# Cenario: Cliente envia mensagem com 3 problemas diferentes
mensagem_cliente = """
Oi, tenho tres problemas:
1. Meu pedido #1234 chegou com o produto quebrado
2. Fui cobrado duas vezes no cartao (pedido #5678)
3. O app nao carrega minha lista de desejos desde ontem
"""

# A decomposicao que o agente deve fazer:
concerns = [
    {
        "id": 1,
        "tipo": "produto_defeituoso",
        "tools_necessarias": ["lookup_order", "check_return_policy"],
        "dados": {"order_id": "#1234"},
        "pode_executar_em_paralelo": True
    },
    {
        "id": 2,
        "tipo": "cobranca_dupla",
        "tools_necessarias": ["verify_account", "lookup_transactions"],
        "dados": {"order_id": "#5678"},
        "pode_executar_em_paralelo": True
    },
    {
        "id": 3,
        "tipo": "bug_tecnico",
        "tools_necessarias": ["check_service_status", "lookup_known_issues"],
        "dados": {"feature": "wishlist"},
        "pode_executar_em_paralelo": True
    }
]

# Ponto-chave para o exame:
# - Decompor em itens DISTINTOS
# - Investigar cada um em PARALELO (nao sequencialmente)
# - Sintetizar em UMA resolucao unificada no final
#
# O modelo pode fazer tool calls em paralelo quando os itens sao independentes.
# Isso reduz latencia e melhora a experiencia do cliente.

print("Decomposicao Multi-Concern:")
print(f"Total de concerns: {len(concerns)}")
print(f"Paralelizaveis: {sum(1 for c in concerns if c['pode_executar_em_paralelo'])}")
print()

for concern in concerns:
    print(f"Concern {concern['id']}: {concern['tipo']}")
    print(f"  Tools: {', '.join(concern['tools_necessarias'])}")
    print(f"  Dados: {concern['dados']}")
    print()
```

### Implementacao em Go / Go Implementation

```go
package main

import (
	"fmt"
	"strings"
)

// Concern representa um item distinto de uma requisicao multi-concern.
type Concern struct {
	ID                    int
	Tipo                  string
	ToolsNecessarias      []string
	Dados                 map[string]string
	PodeExecutarParalelo  bool
}

func main() {
	// Cenario: Cliente envia mensagem com 3 problemas diferentes
	mensagemCliente := `Oi, tenho tres problemas:
1. Meu pedido #1234 chegou com o produto quebrado
2. Fui cobrado duas vezes no cartao (pedido #5678)
3. O app nao carrega minha lista de desejos desde ontem`

	fmt.Println("Mensagem do cliente:")
	fmt.Println(mensagemCliente)
	fmt.Println()

	// A decomposicao que o agente deve fazer:
	concerns := []Concern{
		{
			ID:               1,
			Tipo:             "produto_defeituoso",
			ToolsNecessarias: []string{"lookup_order", "check_return_policy"},
			Dados:            map[string]string{"order_id": "#1234"},
			PodeExecutarParalelo: true,
		},
		{
			ID:               2,
			Tipo:             "cobranca_dupla",
			ToolsNecessarias: []string{"verify_account", "lookup_transactions"},
			Dados:            map[string]string{"order_id": "#5678"},
			PodeExecutarParalelo: true,
		},
		{
			ID:               3,
			Tipo:             "bug_tecnico",
			ToolsNecessarias: []string{"check_service_status", "lookup_known_issues"},
			Dados:            map[string]string{"feature": "wishlist"},
			PodeExecutarParalelo: true,
		},
	}

	// Ponto-chave para o exame:
	// - Decompor em itens DISTINTOS
	// - Investigar cada um em PARALELO (nao sequencialmente)
	// - Sintetizar em UMA resolucao unificada no final
	//
	// O modelo pode fazer tool calls em paralelo quando os itens sao independentes.
	// Isso reduz latencia e melhora a experiencia do cliente.

	paralelizaveis := 0
	for _, c := range concerns {
		if c.PodeExecutarParalelo {
			paralelizaveis++
		}
	}

	fmt.Println("Decomposicao Multi-Concern:")
	fmt.Printf("Total de concerns: %d\n", len(concerns))
	fmt.Printf("Paralelizaveis: %d\n", paralelizaveis)
	fmt.Println()

	for _, c := range concerns {
		fmt.Printf("Concern %d: %s\n", c.ID, c.Tipo)
		fmt.Printf("  Tools: %s\n", strings.Join(c.ToolsNecessarias, ", "))
		fmt.Printf("  Dados: %v\n", c.Dados)
		fmt.Println()
	}
}
```

---

## Questoes de Simulado

### Questao 1

**Cenario**: Dados de producao mostram que seu agente de suporte processa reembolsos sem verificar a titularidade da conta em 8% dos casos. Qual abordagem resolve esse problema?

A) Implementar um prerequisite gate programatico que bloqueia `process_refund` ate que `verify_account` seja completada com sucesso

B) Adicionar instrucoes enfaticas no system prompt: "NUNCA processe reembolso sem verificar a conta primeiro"

C) Incluir few-shot examples no prompt mostrando a sequencia correta de verificacao seguida de reembolso

D) Implementar um routing classifier que direciona requisicoes de reembolso para um agente especializado

<details>
<summary>Resposta</summary>

**A) Prerequisite gate programatico.**

A questao descreve um cenario de alto risco (financeiro) com taxa de falha mensuravel. Prompt-based solutions (B e C) sao probabilisticas e nunca atingem 0% de falha. O routing classifier (D) decide para onde enviar a requisicao, mas nao controla como o workflow e executado internamente. Somente um prerequisite gate programatico garante que a tool de reembolso so executa apos verificacao.

**Regra**: consequencia financeira = enforcement programatico.

</details>

---

### Questao 2

**Cenario**: Um agente de suporte precisa escalar um caso complexo para um atendente humano. Qual abordagem de handoff e mais eficaz?

A) Transferir o transcript completo da conversa para o atendente humano revisar

B) Compilar um pacote de handoff contendo: customer ID, resumo da conversa, analise de causa raiz, valor do reembolso e acao recomendada

C) Enviar apenas o customer ID e o ultimo pedido do cliente, para que o atendente humano investigue

D) Criar um resumo automatico do sentimento da conversa e enviar com o customer ID

<details>
<summary>Resposta</summary>

**B) Pacote de handoff self-contained.**

O atendente humano NAO tem acesso ao transcript da conversa (elimina A). Enviar apenas customer ID (C) forca o humano a re-investigar tudo. Analise de sentimento (D) nao fornece informacoes acionaveis. O handoff deve ser self-contained com todas as informacoes que o atendente precisa para agir imediatamente.

</details>

---

### Questao 3

**Cenario**: Seu agente de suporte precisa garantir que respostas aos clientes usem tom formal e incluam saudacao no inicio. Qual abordagem e mais apropriada?

A) Implementar um hook programatico que verifica o tom da resposta antes de enviar

B) Adicionar instrucoes no system prompt sobre tom formal e saudacao

C) Criar um prerequisite gate que bloqueia respostas sem saudacao

D) Implementar um post-processing pipeline que reformata todas as respostas

<details>
<summary>Resposta</summary>

**B) Instrucoes no system prompt.**

Tom e saudacao sao questoes de estilo/formatacao, NAO de seguranca ou financeiro. A regra de decisao do exame diz: baixo risco = prompt-based guidance. Hooks programaticos (A, C) sao overkill para formatacao. Post-processing pipeline (D) adiciona complexidade desnecessaria para algo que o prompt resolve bem.

**Regra**: consequencia de estilo = prompt-based guidance.

</details>

---

### Questao 4

**Cenario**: Um cliente envia a seguinte mensagem: "Meu pedido #1234 chegou quebrado, fui cobrado duas vezes no pedido #5678, e quero cancelar minha assinatura premium." Como o agente deve processar essa requisicao?

A) Resolver cada problema sequencialmente, esperando a resolucao de cada um antes de iniciar o proximo

B) Identificar o problema mais urgente e resolver primeiro, depois abordar os outros se houver tempo

C) Decompor em tres itens distintos, investigar cada um em paralelo, e sintetizar uma resolucao unificada

D) Escalar imediatamente para um atendente humano, pois a complexidade excede a capacidade do agente

<details>
<summary>Resposta</summary>

**C) Decompor, investigar em paralelo, sintetizar.**

Requisicoes multi-concern devem ser decompostas em itens distintos e investigadas em paralelo para reduzir latencia. Processamento sequencial (A) e desnecessariamente lento. Priorizar um problema (B) ignora os outros. Escalar imediatamente (D) desperica a capacidade do agente. O padrao correto e: decomposicao -> investigacao paralela -> sintese unificada.

</details>

---

### Questao 5

**Cenario**: Voce esta projetando um agente que processa transferencias internacionais. Regulamentacao exige verificacao de compliance antes de qualquer transferencia. Qual implementacao e correta?

A) Adicionar no system prompt: "Obrigatorio: execute compliance_check antes de qualquer transfer_funds"

B) Implementar um hook pre-tool que bloqueia `transfer_funds` se `compliance_check` nao foi executada com resultado positivo

C) Treinar o modelo com few-shot examples de transferencias com compliance check

D) Implementar um routing classifier que direciona transferencias internacionais para um agente com compliance integrado

<details>
<summary>Resposta</summary>

**B) Hook pre-tool que bloqueia transfer_funds.**

Transferencias internacionais envolvem regulamentacao (compliance) — consequencia legal. A regra do exame e inequivoca: compliance = enforcement programatico. System prompt (A) e few-shot (C) sao probabilisticos. Routing classifier (D) nao garante que o agente especializado seguira o protocolo internamente. Hook pre-tool e a unica garantia de 100%.

</details>

---

## Checkpoint Feynman

Explique em uma frase:

> **Se o agente ignorar a regra e a consequencia for perda de dinheiro, processo judicial, ou violacao de seguranca, a regra deve ser enforcement programatico (hook/gate que bloqueia fisicamente). Se a consequencia for apenas uma resposta mal formatada ou com tom errado, prompt-based guidance e suficiente.**

Se voce consegue explicar isso para alguem que nunca viu o conceito e essa pessoa entende, voce dominou o Modulo 04.

---

## Resumo Visual

```
                    REGRA DE DECISAO DO EXAME
                    =========================

   Consequencia da falha?
          |
          +---> Financeira / Seguranca / Compliance
          |         |
          |         v
          |     ENFORCEMENT PROGRAMATICO
          |     (hooks, prerequisite gates)
          |     Taxa de falha: 0%
          |
          +---> Formatacao / Estilo / Preferencia
                    |
                    v
                PROMPT-BASED GUIDANCE
                (system prompt instructions)
                Taxa de falha: baixa, mas > 0%


   HANDOFF PARA HUMANO
   ====================
   Humano NAO tem transcript!
   Handoff deve ser SELF-CONTAINED:
   [Customer ID] + [Resumo] + [Causa Raiz] + [Valor] + [Acao]
```
