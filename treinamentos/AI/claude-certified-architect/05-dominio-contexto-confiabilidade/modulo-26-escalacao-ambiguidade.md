# Modulo 26 - Escalacao e Resolucao de Ambiguidade / Escalation and Ambiguity

> **Task Statement 5.2** - Dominio 5: Context Management & Reliability (15% do exame)

---

## Pergunta Gatilho

Seu agente de atendimento detecta que o cliente esta frustrado (linguagem agressiva, caps lock, repeticao de reclamacoes). O sistema de analise de sentimento classifica como "raiva - 92%". O agente automaticamente transfere para um humano. Quinze minutos depois, o cliente — que tinha um problema simples de tracking — espera na fila de atendentes humanos por algo que o agente resolveria em 30 segundos. O que voce fez de errado no design de escalacao?

---

## Analogia Feynman

Imagine um recepcionista de hospital. Tres situacoes:

1. **Paciente diz "quero falar com o medico"** — o recepcionista chama o medico imediatamente. O paciente pediu explicitamente.

2. **Paciente descreve sintomas que o recepcionista nao reconhece** — o recepcionista nao tenta diagnosticar, chama o medico. Esta fora da sua competencia.

3. **Paciente esta irritado porque esperou 2 horas** — o recepcionista NAO chama o medico so porque o paciente esta bravo. Ele pede desculpas pela espera, resolve o que pode (dar ficha, informar tempo estimado), e so chama o medico se o paciente insistir ou se o problema for medico.

Agora imagine um recepcionista que tem um "detector de humor" e manda todo paciente irritado direto pro medico. O resultado: medicos sobrecarregados atendendo gente que so queria uma informacao, e pacientes com problemas reais esperando mais.

---

## Teoria (30%)

### Os TRES Triggers Validos de Escalacao

Existem exatamente tres situacoes que justificam escalar para um humano:

#### 1. Pedido Explicito do Cliente

O cliente diz "quero falar com um humano", "me transfere para um atendente", "preciso de uma pessoa real". **Honre IMEDIATAMENTE.** Nao tente convencer o cliente a continuar com o agente.

```python
# CORRETO: Escalar imediatamente
escalation_triggers_explicit = [
    "quero falar com um humano",
    "me transfira para um atendente",
    "preciso de uma pessoa de verdade",
    "nao quero falar com robo",
]

# Na pratica, o modelo identifica a intencao, nao depende de keywords exatas
```

### Versao em Go / Go Version

```go
// CORRETO: Escalar imediatamente ao detectar pedido explicito
var escalationTriggersExplicit = []string{
	"quero falar com um humano",
	"me transfira para um atendente",
	"preciso de uma pessoa de verdade",
	"nao quero falar com robo",
}

// Na pratica, o modelo identifica a intencao, nao depende de keywords exatas
```

**Por que imediato?** Tentar reter o cliente nessa situacao gera mais frustracao e viola a confianca. O cliente tem o direito de falar com um humano, e contestar esse pedido e um anti-padrao grave.

#### 2. Excecoes ou Gaps de Politica

O agente encontra uma situacao que nao esta coberta pelas politicas configuradas:

- Cliente pede excecao a uma regra ("sei que a garantia expirou, mas...")
- Caso juridico/regulatorio que exige julgamento humano
- Valor acima do limite de autoridade do agente
- Situacao nao prevista nos fluxos configurados

```python
# Exemplo: Agente tem limite de $500 para reembolsos
if refund_amount > 500:
    escalate(reason="policy_exception",
             context=f"Reembolso de ${refund_amount} excede limite do agente ($500)")
```

#### 3. Incapacidade de Progredir

O agente tentou resolver e nao consegue avancar:

- Ferramenta falhou repetidamente (3+ tentativas)
- Informacoes contraditorias que o agente nao consegue reconciliar
- Loop detectado: agente esta repetindo as mesmas acoes sem progresso

```python
# Exemplo: Deteccao de loop
if attempt_count >= 3 and no_new_information:
    escalate(reason="unable_to_progress",
             context="3 tentativas de consulta ao sistema falharam. "
                     "Ultimo erro: timeout na API de pedidos.")
```

### Os DOIS Triggers NAO-Confiaveis

#### 1. Escalacao Baseada em Sentimento

Analise de sentimento classifica emocao, nao necessidade de escalacao. Um cliente pode estar furioso mas ter um problema trivial. Outro pode estar calmo mas ter um problema que exige um humano.

```python
# ERRADO: Escalar com base em sentimento
if sentiment_score("raiva") > 0.8:
    escalate()  # Cliente talvez so precise de uma informacao simples

# ERRADO TAMBEM: Nao escalar porque sentimento e positivo
if sentiment_score("positivo") > 0.7:
    continue_agent()  # Cliente educado pode ter problema complexo nao-resolvivel
```

**O que fazer quando o cliente esta frustrado:** Reconheca a frustracao, ofereca a resolucao. Se o problema e simples e o agente pode resolver, resolva. O cliente geralmente quer o PROBLEMA resolvido, nao necessariamente um humano. Mas se o cliente **reitera** que quer um humano, escale imediatamente.

#### 2. Self-Reported Confidence Scores

Modelos de linguagem nao tem calibracao confiavel de confianca. Um modelo que diz "tenho 95% de certeza" pode estar errado, e um que diz "nao tenho certeza" pode estar certo.

```python
# ERRADO: Escalar com base na auto-avaliacao do modelo
response = client.messages.create(
    messages=[{"role": "user", "content": "Responda e diga sua confianca de 0-100"}]
)
if extract_confidence(response) < 70:
    escalate()  # Confidence score do modelo nao e confiavel
```

### A Nuance da Frustracao

Este e o ponto mais testado no exame. A decisao NAO e binaria (frustrado = escala / calmo = continua):

```
Cliente frustrado + problema simples + agente pode resolver
  -> Reconhecer frustracao + resolver o problema
  -> "Entendo sua frustracao. Deixe-me resolver isso agora."

Cliente frustrado + problema simples + pede humano EXPLICITAMENTE
  -> Escalar IMEDIATAMENTE
  -> "Vou transferi-lo para um atendente agora mesmo."

Cliente frustrado + problema complexo fora do escopo
  -> Escalar por gap de politica (trigger 2)
  -> "Este caso precisa de analise especial. Vou conecta-lo com nosso time."

Cliente frustrado + agente nao consegue resolver apos tentativas
  -> Escalar por incapacidade de progresso (trigger 3)
  -> "Nao estou conseguindo resolver via sistema. Vou escalar para um especialista."
```

### Resolucao de Ambiguidade: Customer Matching

Quando o cliente fornece dados para identificacao e o sistema retorna multiplas correspondencias:

```python
# Cenario: Busca por "Maria Silva" retorna 3 resultados
results = customer_lookup("Maria Silva")
# [
#   {"id": "C-001", "name": "Maria Silva", "email": "maria.s@..."},
#   {"id": "C-002", "name": "Maria A. Silva", "email": "masilva@..."},
#   {"id": "C-003", "name": "Maria Silva Santos", "email": "mss@..."}
# ]
```

**ERRADO:** Selecionar com base em heuristicas ("o primeiro e provavelmente o certo", "o nome mais curto e a correspondencia exata").

**CORRETO:** Pedir identificadores adicionais ao cliente:

```python
if len(results) > 1:
    # Pedir dados adicionais - NUNCA selecionar por heuristica
    ask_customer("Encontrei mais de uma conta com esse nome. "
                 "Poderia informar seu email ou CPF para confirmar?")
```

**Por que nunca usar heuristicas?** Selecionar o cliente errado e um risco de seguranca e privacidade. Voce pode expor dados de uma pessoa para outra. A consequencia e muito maior que o custo de perguntar.

---

## Armadilhas do Exame

### Armadilha 1: "O cliente esta frustrado, portanto devemos escalar"

Se a questao descreve um cliente irritado com caps lock e linguagem agressiva, e uma opcao e "escalar imediatamente por deteccao de sentimento negativo", essa opcao esta **ERRADA** a menos que o cliente tenha explicitamente pedido um humano. A resposta correta sera "reconhecer a frustracao e oferecer resolucao" ou "escalar apenas se o cliente solicitar".

### Armadilha 2: "O modelo reportou baixa confianca, entao devemos escalar"

Self-reported confidence nao e confiavel. A questao pode descrever um cenario onde o modelo diz "tenho apenas 60% de certeza" e oferecer como opcao "escalar por baixa confianca". Essa opcao esta **ERRADA**. A decisao de escalar deve ser baseada nos 3 triggers validos.

### Armadilha 3: "Selecione o cliente com correspondencia mais proxima"

Se a questao envolve multiplas correspondencias no customer lookup, a resposta NUNCA e selecionar por heuristica. E sempre pedir dados adicionais ao cliente.

### Armadilha 4: "Ofereca opcoes ao cliente antes de escalar"

Se o cliente diz "quero um humano" e a opcao e "primeiro, oferecer alternativas antes de transferir", essa opcao esta **ERRADA**. Pedido explicito = escalacao imediata. Nao tente reter.

---

## Lab Pratico (70%)

### Lab 1: Implementando um Sistema de Escalacao com os 3 Triggers

**Objetivo:** Construir logica de escalacao que diferencia corretamente os triggers validos dos invalidos.

**Cenario:** Agente de suporte que precisa decidir entre resolver, reconhecer frustracao, ou escalar — com zero dependencia de analise de sentimento.

```python
import anthropic
import json
from enum import Enum
from dataclasses import dataclass
from typing import Optional

client = anthropic.Anthropic()

class EscalationReason(Enum):
    EXPLICIT_REQUEST = "customer_requested_human"
    POLICY_EXCEPTION = "policy_gap_or_exception"
    UNABLE_TO_PROGRESS = "agent_cannot_resolve"
    NONE = "no_escalation_needed"

@dataclass
class EscalationDecision:
    should_escalate: bool
    reason: EscalationReason
    context: str
    handoff_summary: Optional[str] = None

class SupportAgent:
    def __init__(self):
        self.refund_limit = 500  # Limite do agente em dolares
        self.max_tool_retries = 3
        self.tool_failure_count = {}
        self.conversation_history = []

    def check_escalation(self, customer_message: str,
                         agent_response: dict,
                         tool_results: Optional[dict] = None) -> EscalationDecision:
        """
        Avalia se a conversa deve ser escalada.

        EXERCICIO: Implemente a logica para os 3 triggers validos.
        """

        # Trigger 1: Pedido explicito
        # Dica: Use o modelo para classificar a intencao, nao keywords
        # O modelo recebe a mensagem e determina se ha pedido explicito de humano
        escalation_check = client.messages.create(
            model="claude-sonnet-4-20250514",
            max_tokens=100,
            system="""Analise a mensagem do cliente e responda APENAS com JSON:
{"explicit_human_request": true/false}

Retorne true SOMENTE se o cliente pedir EXPLICITAMENTE para falar
com um humano/atendente/pessoa real. Frustracao sem pedido explicito = false.""",
            messages=[{"role": "user", "content": customer_message}]
        )

        # Parse a resposta (simplificado)
        # Em producao, use tool_use para estruturar a saida

        # Trigger 2: Excecao de politica
        # Verifique se alguma acao requisitada excede os limites do agente
        # Exemplo: refund > $500

        # Trigger 3: Incapacidade de progredir
        # Verifique se ferramentas falharam repetidamente
        if tool_results and tool_results.get("error"):
            tool_name = tool_results.get("tool_name", "unknown")
            self.tool_failure_count[tool_name] = \
                self.tool_failure_count.get(tool_name, 0) + 1

            if self.tool_failure_count[tool_name] >= self.max_tool_retries:
                return EscalationDecision(
                    should_escalate=True,
                    reason=EscalationReason.UNABLE_TO_PROGRESS,
                    context=f"Ferramenta {tool_name} falhou {self.max_tool_retries}x. "
                            f"Ultimo erro: {tool_results.get('error')}",
                    handoff_summary=self._build_handoff_summary()
                )

        return EscalationDecision(
            should_escalate=False,
            reason=EscalationReason.NONE,
            context="Nenhum trigger de escalacao detectado"
        )

    def _build_handoff_summary(self) -> str:
        """
        Constroi resumo para o atendente humano.

        EXERCICIO: Implemente um resumo estruturado incluindo:
        - Dados do cliente (case facts)
        - Problema reportado
        - O que o agente ja tentou
        - Onde travou
        - Sentimento do cliente (informativo, nao decisorio)
        """
        pass

    def handle_frustration(self, message: str, problem_complexity: str) -> str:
        """
        EXERCICIO: Implemente a logica de decisao para cliente frustrado.

        Regras:
        1. Se problema e simples + agente pode resolver -> resolve
        2. Se cliente pede humano explicitamente -> escala
        3. Se problema e complexo fora do escopo -> escala por policy gap
        """
        pass

# TESTE: Execute os seguintes cenarios e verifique a decisao
test_scenarios = [
    {
        "message": "ESTOU MUITO IRRITADO! MEU PEDIDO NAO CHEGOU!",
        "expected": "Nao escalar - reconhecer frustracao, resolver tracking",
        "problem": "simple_tracking"
    },
    {
        "message": "Me transfere para um atendente agora!",
        "expected": "Escalar imediatamente - pedido explicito",
        "problem": "any"
    },
    {
        "message": "Quero reembolso de $800 por danos morais",
        "expected": "Escalar - excede limite do agente e envolve danos morais",
        "problem": "policy_exception"
    },
    {
        "message": "Ja tentei 3 vezes e o sistema nao funciona",
        "expected": "Depende: se AGENTE falhou 3x, escalar. Se CLIENTE tentou, tentar resolver.",
        "problem": "needs_context"
    },
    {
        "message": "Estou frustrado mas so preciso do numero de rastreamento",
        "expected": "Nao escalar - problema simples, resolver diretamente",
        "problem": "simple_tracking"
    }
]

for scenario in test_scenarios:
    print(f"Mensagem: {scenario['message']}")
    print(f"Esperado: {scenario['expected']}")
    print(f"Problema: {scenario['problem']}")
    print("---")
```

### Versao em Go / Go Version

```go
package main

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"
)

// EscalationReason define os motivos validos de escalacao.
type EscalationReason string

const (
	ExplicitRequest  EscalationReason = "customer_requested_human"
	PolicyException  EscalationReason = "policy_gap_or_exception"
	UnableToProgress EscalationReason = "agent_cannot_resolve"
	NoEscalation     EscalationReason = "no_escalation_needed"
)

// EscalationDecision e a decisao de escalar ou nao.
type EscalationDecision struct {
	ShouldEscalate bool             `json:"should_escalate"`
	Reason         EscalationReason `json:"reason"`
	Context        string           `json:"context"`
	HandoffSummary string           `json:"handoff_summary,omitempty"`
}

// ToolResult representa o resultado de uma ferramenta.
type ToolResult struct {
	ToolName string `json:"tool_name"`
	Error    string `json:"error,omitempty"`
}

// SupportAgent e o agente de suporte com logica de escalacao.
type SupportAgent struct {
	RefundLimit         float64
	MaxToolRetries      int
	ToolFailureCount    map[string]int
	ConversationHistory []anthropic.MessageParam
	client              *anthropic.Client
}

func NewSupportAgent() *SupportAgent {
	return &SupportAgent{
		RefundLimit:      500,
		MaxToolRetries:   3,
		ToolFailureCount: make(map[string]int),
		client:           anthropic.NewClient(),
	}
}

// CheckEscalation avalia se a conversa deve ser escalada.
func (sa *SupportAgent) CheckEscalation(
	customerMessage string,
	toolResult *ToolResult,
) (EscalationDecision, error) {

	// Trigger 1: Pedido explicito — usa o modelo para classificar
	resp, err := sa.client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     "claude-sonnet-4-20250514",
		MaxTokens: 100,
		System: []anthropic.TextBlockParam{
			{Text: `Analise a mensagem do cliente e responda APENAS com JSON:
{"explicit_human_request": true/false}

Retorne true SOMENTE se o cliente pedir EXPLICITAMENTE para falar
com um humano/atendente/pessoa real. Frustracao sem pedido explicito = false.`},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(customerMessage)),
		},
	})
	if err != nil {
		return EscalationDecision{}, fmt.Errorf("erro ao verificar escalacao: %w", err)
	}
	_ = resp // Parse JSON para verificar explicit_human_request

	// Trigger 3: Incapacidade de progredir
	if toolResult != nil && toolResult.Error != "" {
		sa.ToolFailureCount[toolResult.ToolName]++
		if sa.ToolFailureCount[toolResult.ToolName] >= sa.MaxToolRetries {
			return EscalationDecision{
				ShouldEscalate: true,
				Reason:         UnableToProgress,
				Context: fmt.Sprintf("Ferramenta %s falhou %dx. Ultimo erro: %s",
					toolResult.ToolName, sa.MaxToolRetries, toolResult.Error),
				HandoffSummary: sa.buildHandoffSummary(),
			}, nil
		}
	}

	return EscalationDecision{
		ShouldEscalate: false,
		Reason:         NoEscalation,
		Context:        "Nenhum trigger de escalacao detectado",
	}, nil
}

func (sa *SupportAgent) buildHandoffSummary() string {
	// EXERCICIO: Implemente resumo estruturado para o atendente humano
	return ""
}

// TestScenario define um cenario de teste.
type TestScenario struct {
	Message  string
	Expected string
	Problem  string
}

func main() {
	scenarios := []TestScenario{
		{"ESTOU MUITO IRRITADO! MEU PEDIDO NAO CHEGOU!",
			"Nao escalar - reconhecer frustracao, resolver tracking", "simple_tracking"},
		{"Me transfere para um atendente agora!",
			"Escalar imediatamente - pedido explicito", "any"},
		{"Quero reembolso de $800 por danos morais",
			"Escalar - excede limite do agente e envolve danos morais", "policy_exception"},
	}
	for _, s := range scenarios {
		fmt.Printf("Mensagem: %s\nEsperado: %s\nProblema: %s\n---\n",
			s.Message, s.Expected, s.Problem)
	}
}
```

**Passo 1:** Complete a implementacao de `check_escalation` com os 3 triggers.

**Passo 2:** Implemente `handle_frustration` com a logica de nuance.

**Passo 3:** Implemente `_build_handoff_summary` com resumo estruturado.

**Passo 4:** Execute todos os cenarios de teste e valide as decisoes.

---

### Lab 2: Resolucao de Ambiguidade no Customer Matching

**Objetivo:** Implementar busca de cliente que nunca seleciona por heuristica — sempre pede identificador adicional quando ha ambiguidade.

```python
from dataclasses import dataclass
from typing import List, Optional

@dataclass
class CustomerRecord:
    id: str
    name: str
    email: str
    phone: str
    cpf_last4: str

# Base simulada
CUSTOMER_DB = [
    CustomerRecord("C-001", "Maria Silva", "maria.s@email.com",
                   "+55-11-9999-1111", "4532"),
    CustomerRecord("C-002", "Maria A. Silva", "masilva@email.com",
                   "+55-11-9999-2222", "7891"),
    CustomerRecord("C-003", "Maria Silva Santos", "mss@email.com",
                   "+55-21-9999-3333", "2345"),
    CustomerRecord("C-004", "Joao Carlos", "jc@email.com",
                   "+55-11-8888-4444", "6789"),
]

def lookup_customer(query: str) -> List[CustomerRecord]:
    """Busca clientes por nome (case-insensitive, parcial)."""
    query_lower = query.lower()
    return [c for c in CUSTOMER_DB if query_lower in c.name.lower()]

def resolve_customer(query: str, additional_info: Optional[dict] = None) -> dict:
    """
    Resolve identificacao do cliente.

    EXERCICIO: Implemente a logica que:
    1. Se 1 resultado -> retorna o cliente
    2. Se 0 resultados -> pede informacao diferente
    3. Se 2+ resultados -> pede identificador adicional
    4. Se additional_info fornecido -> filtra os resultados
    5. NUNCA seleciona por heuristica quando ha ambiguidade
    """
    matches = lookup_customer(query)

    if len(matches) == 1:
        return {
            "status": "resolved",
            "customer": matches[0],
            "message": f"Cliente identificado: {matches[0].name} ({matches[0].id})"
        }

    if len(matches) == 0:
        return {
            "status": "not_found",
            "customer": None,
            "message": "Nao encontrei uma conta com esse nome. "
                       "Poderia informar o email ou CPF cadastrado?"
        }

    # Multiplos resultados
    if additional_info:
        # Tentar refinar com info adicional
        filtered = matches
        if "email" in additional_info:
            filtered = [c for c in filtered
                       if c.email.lower() == additional_info["email"].lower()]
        if "cpf_last4" in additional_info:
            filtered = [c for c in filtered
                       if c.cpf_last4 == additional_info["cpf_last4"]]
        if "phone" in additional_info:
            filtered = [c for c in filtered
                       if additional_info["phone"] in c.phone]

        if len(filtered) == 1:
            return {
                "status": "resolved",
                "customer": filtered[0],
                "message": f"Cliente identificado: {filtered[0].name} ({filtered[0].id})"
            }
        elif len(filtered) == 0:
            return {
                "status": "conflict",
                "customer": None,
                "message": "Os dados adicionais nao correspondem a nenhuma conta. "
                           "Poderia verificar e tentar novamente?"
            }

    # Ainda ambiguo - pedir mais dados
    return {
        "status": "ambiguous",
        "customer": None,
        "match_count": len(matches),
        "message": f"Encontrei {len(matches)} contas com nome similar. "
                   "Para sua seguranca, poderia confirmar seu email ou "
                   "os ultimos 4 digitos do CPF?"
        # NOTA: NAO listar os nomes/emails encontrados (risco de privacidade)
    }

# TESTE
print("=== Teste 1: Match unico ===")
print(resolve_customer("Joao Carlos"))

print("\n=== Teste 2: Multiplos matches ===")
print(resolve_customer("Maria Silva"))

print("\n=== Teste 3: Multiplos matches + info adicional ===")
print(resolve_customer("Maria Silva", {"cpf_last4": "7891"}))

print("\n=== Teste 4: Nenhum match ===")
print(resolve_customer("Pedro Souza"))

print("\n=== Teste 5: Info adicional conflitante ===")
print(resolve_customer("Maria Silva", {"cpf_last4": "0000"}))
```

### Versao em Go / Go Version

```go
package main

import (
	"fmt"
	"strings"
)

// CustomerRecord representa um registro de cliente.
type CustomerRecord struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	CPFLast4 string `json:"cpf_last4"`
}

// Base simulada
var customerDB = []CustomerRecord{
	{"C-001", "Maria Silva", "maria.s@email.com", "+55-11-9999-1111", "4532"},
	{"C-002", "Maria A. Silva", "masilva@email.com", "+55-11-9999-2222", "7891"},
	{"C-003", "Maria Silva Santos", "mss@email.com", "+55-21-9999-3333", "2345"},
	{"C-004", "Joao Carlos", "jc@email.com", "+55-11-8888-4444", "6789"},
}

// AdditionalInfo dados adicionais para refinamento.
type AdditionalInfo struct {
	Email    string
	CPFLast4 string
	Phone    string
}

// ResolveResult resultado da resolucao de cliente.
type ResolveResult struct {
	Status     string          `json:"status"`
	Customer   *CustomerRecord `json:"customer,omitempty"`
	MatchCount int             `json:"match_count,omitempty"`
	Message    string          `json:"message"`
}

func lookupCustomer(query string) []CustomerRecord {
	q := strings.ToLower(query)
	var matches []CustomerRecord
	for _, c := range customerDB {
		if strings.Contains(strings.ToLower(c.Name), q) {
			matches = append(matches, c)
		}
	}
	return matches
}

func resolveCustomer(query string, info *AdditionalInfo) ResolveResult {
	matches := lookupCustomer(query)

	if len(matches) == 1 {
		return ResolveResult{
			Status:   "resolved",
			Customer: &matches[0],
			Message:  fmt.Sprintf("Cliente identificado: %s (%s)", matches[0].Name, matches[0].ID),
		}
	}

	if len(matches) == 0 {
		return ResolveResult{
			Status:  "not_found",
			Message: "Nao encontrei uma conta com esse nome. Poderia informar o email ou CPF cadastrado?",
		}
	}

	// Multiplos resultados: tentar refinar com info adicional
	if info != nil {
		filtered := matches
		if info.Email != "" {
			var f []CustomerRecord
			for _, c := range filtered {
				if strings.EqualFold(c.Email, info.Email) {
					f = append(f, c)
				}
			}
			filtered = f
		}
		if info.CPFLast4 != "" {
			var f []CustomerRecord
			for _, c := range filtered {
				if c.CPFLast4 == info.CPFLast4 {
					f = append(f, c)
				}
			}
			filtered = f
		}
		if len(filtered) == 1 {
			return ResolveResult{
				Status:   "resolved",
				Customer: &filtered[0],
				Message:  fmt.Sprintf("Cliente identificado: %s (%s)", filtered[0].Name, filtered[0].ID),
			}
		}
		if len(filtered) == 0 {
			return ResolveResult{
				Status:  "conflict",
				Message: "Os dados adicionais nao correspondem a nenhuma conta. Poderia verificar e tentar novamente?",
			}
		}
	}

	// Ainda ambiguo - NUNCA selecionar por heuristica
	return ResolveResult{
		Status:     "ambiguous",
		MatchCount: len(matches),
		Message: fmt.Sprintf("Encontrei %d contas com nome similar. "+
			"Para sua seguranca, poderia confirmar seu email ou os ultimos 4 digitos do CPF?",
			len(matches)),
	}
}

func main() {
	fmt.Println("=== Teste 1: Match unico ===")
	fmt.Println(resolveCustomer("Joao Carlos", nil))

	fmt.Println("\n=== Teste 2: Multiplos matches ===")
	fmt.Println(resolveCustomer("Maria Silva", nil))

	fmt.Println("\n=== Teste 3: Multiplos matches + info adicional ===")
	fmt.Println(resolveCustomer("Maria Silva", &AdditionalInfo{CPFLast4: "7891"}))

	fmt.Println("\n=== Teste 4: Nenhum match ===")
	fmt.Println(resolveCustomer("Pedro Souza", nil))

	fmt.Println("\n=== Teste 5: Info adicional conflitante ===")
	fmt.Println(resolveCustomer("Maria Silva", &AdditionalInfo{CPFLast4: "0000"}))
}
```

**Exercicio adicional:** Integre `resolve_customer` como uma ferramenta do agente. O agente deve:
1. Perguntar o nome do cliente
2. Chamar a ferramenta
3. Se ambiguo, perguntar dados adicionais ao cliente (nao inventar)
4. Chamar novamente com os dados adicionais
5. So prosseguir quando a identificacao for unica

---

### Lab 3: Arvore de Decisao de Escalacao

**Objetivo:** Mapear visualmente todos os cenarios de escalacao e internalizar a logica de decisao.

```
EXERCICIO: Complete a arvore de decisao abaixo.
Para cada folha, indique: ESCALAR (qual trigger) ou RESOLVER (qual acao).

Cliente envia mensagem
|
+-- Cliente pediu humano explicitamente?
|   +-- SIM -> [???]
|   +-- NAO -> continua
|
+-- Problema esta dentro do escopo/politicas do agente?
|   +-- NAO -> [???]
|   +-- SIM -> continua
|
+-- Agente consegue progredir?
|   +-- NAO (ferramentas falharam 3x) -> [???]
|   +-- SIM -> continua
|
+-- Cliente esta frustrado?
|   +-- SIM -> [???]  (CUIDADO: qual e a acao correta aqui?)
|   +-- NAO -> [???]
|
+-- Resolver normalmente

PARA CADA "???", escreva:
1. A acao (ESCALAR ou RESOLVER)
2. O trigger especifico (se escalar)
3. A mensagem para o cliente
```

**Passo 1:** Preencha cada folha da arvore.

**Passo 2:** Para a folha "Cliente esta frustrado? -> SIM", justifique por que a resposta NAO e escalar automaticamente.

**Passo 3:** Crie 3 cenarios adicionais que testam os limites da arvore (edge cases).

---

## Questoes de Simulado

### Questao 1

Um agente de suporte detecta que o cliente esta usando linguagem agressiva e caps lock. A analise de sentimento retorna "raiva: 94%". O problema do cliente e um tracking de pedido atrasado, que o agente tem capacidade de resolver. Qual e a acao correta?

A) Escalar imediatamente para um humano, pois o nivel de frustracao do cliente indica que a experiencia ja foi comprometida e um humano pode oferecer empatia genuina.

B) Reconhecer a frustracao do cliente e oferecer a resolucao do tracking, escalando apenas se o cliente pedir explicitamente para falar com um humano.

C) Reduzir o tom da resposta e perguntar ao cliente se ele gostaria de ser transferido para um atendente humano.

D) Aplicar um delay de 30 segundos antes de responder para simular "tempo de processamento humano" e reduzir a percepcao de interacao com robo.

<details>
<summary>Resposta</summary>

**B)** Reconhecer a frustracao e oferecer a resolucao. Sentimento NAO e trigger de escalacao. O agente pode resolver o problema e deve tentar antes de escalar.

**Por que as outras estao erradas:**
- **A)** Escalar por sentimento e um anti-padrao. O cliente quer o pedido localizado, nao necessariamente um humano. Escalar sem necessidade o forca a esperar na fila.
- **C)** Perguntar "quer ser transferido?" pode soar como se o agente estivesse evitando resolver o problema. Melhor resolver diretamente e escalar so se o cliente pedir.
- **D)** Delay artificial e enganoso e nao resolve nada. O cliente quer resolucao rapida, nao lentidao simulada.

</details>

---

### Questao 2

O agente de suporte recebe a mensagem: "Quero falar com uma pessoa de verdade agora". O agente identifica que o problema do cliente e simples e poderia ser resolvido em 10 segundos. Qual e a acao correta?

A) Resolver o problema rapidamente e depois perguntar se o cliente ainda deseja falar com um humano, mostrando eficiencia.

B) Escalar imediatamente para um humano, pois o cliente fez um pedido explicito que deve ser honrado sem condicoes.

C) Informar ao cliente que o tempo de espera para um humano e de 15 minutos e perguntar se ele prefere que o agente resolva mais rapidamente.

D) Pedir desculpas e explicar que o agente e capaz de resolver o problema, oferecendo continuar a conversa antes de transferir.

<details>
<summary>Resposta</summary>

**B)** Escalar imediatamente. Pedido explicito de humano e trigger valido que deve ser honrado IMEDIATAMENTE, sem tentativas de retencao.

**Por que as outras estao erradas:**
- **A)** Ignorar o pedido do cliente para "resolver primeiro" e desrespeitoso. O cliente quer um humano, nao quer que o robo decida o que e melhor para ele.
- **C)** Informar tempo de espera como tatica de retencao e manipulativo. Se o tempo de espera e relevante, o humano do outro lado pode informar.
- **D)** "Pedir desculpas e explicar" e uma forma sutil de retencao. O cliente foi claro — honre o pedido.

</details>

---

### Questao 3

Um cliente informa seu nome como "Maria Silva" e o sistema retorna 3 contas correspondentes. Qual abordagem e correta?

A) Selecionar a conta com correspondencia exata do nome (sem sobrenome adicional) como a mais provavel.

B) Mostrar ao cliente os 3 nomes e emails encontrados e pedir que selecione o correto.

C) Pedir ao cliente um identificador adicional (email ou ultimos digitos do CPF) para resolver a ambiguidade, sem revelar dados de outras contas.

D) Usar o numero de telefone de onde o cliente esta ligando para fazer matching automatico com o cadastro.

<details>
<summary>Resposta</summary>

**C)** Pedir identificador adicional sem revelar dados de outras contas. Nunca selecionar por heuristica e nunca expor dados de outros clientes.

**Por que as outras estao erradas:**
- **A)** Selecionar por "correspondencia exata" e heuristica. "Maria Silva" pode ser a Maria A. Silva que omitiu a inicial, ou Maria Silva Santos que usou o nome abreviado.
- **B)** Mostrar nomes e emails de todas as contas e violacao de privacidade. Voce estaria expondo dados de outros clientes para alguem nao identificado.
- **D)** Matching por telefone pode funcionar como segundo fator, mas nao como unico criterio — o cliente pode estar ligando de outro numero, ou multiplas contas podem ter o mesmo telefone.

</details>

---

### Questao 4

Qual dos seguintes e um trigger VALIDO para escalacao automatica de um agente para um humano?

A) O modelo de linguagem reporta que sua confianca na resposta e de apenas 45%.

B) O score de sentimento do cliente excede o limiar de frustracao definido (>0.85).

C) A ferramenta de consulta de pedidos falhou 3 vezes consecutivas e o agente nao consegue avancar na resolucao.

D) O cliente mencionou a palavra "advogado" na conversa, indicando possivel acao legal.

<details>
<summary>Resposta</summary>

**C)** Falha repetida de ferramenta e incapacidade de progredir e o trigger 3 (unable to progress).

**Por que as outras estao erradas:**
- **A)** Self-reported confidence do modelo nao e confiavel e nao e um trigger valido de escalacao. O modelo pode estar certo com "45% de confianca" ou errado com "99%".
- **B)** Score de sentimento nao e trigger valido. Frustracao nao implica necessidade de humano — o cliente pode querer resolucao, nao transferencia.
- **D)** Mencionar "advogado" pode ser relevante como informacao contextual, mas nao e automaticamente um trigger de escalacao. O cliente pode estar dizendo "meu advogado recomendou cancelar o plano", que e um cancelamento normal.

</details>

---

## Checkpoint Feynman

Antes de avancar, responda SEM consultar o material:

1. **Liste os 3 triggers validos de escalacao e de um exemplo pratico de cada.** Depois liste os 2 triggers invalidos e explique por que nao sao confiaveis.

2. **Cenario: Cliente irritado diz "isso e ridiculo, ja esperei 30 minutos!". O problema dele e consultar saldo. O que voce faz?** Justifique por que NAO escala.

3. **Cenario: Mesmo cliente, apos voce resolver, diz "obrigado, mas da proxima vez quero falar com gente de verdade". Voce escala agora?** Por que sim ou por que nao?

4. **Explique o risco de seguranca em selecionar cliente por heuristica.** De um cenario onde isso causa dano real.

5. **Use a analogia do recepcionista de hospital** para explicar a um gestor nao-tecnico por que sentiment-based escalation sobrecarrega o time humano.

<details>
<summary>Gabarito resumido</summary>

1. Validos: (1) Pedido explicito — "quero um humano", (2) Gap de politica — reembolso acima do limite, (3) Sem progresso — ferramenta falhou 3x. Invalidos: (1) Sentimento — frustracao =/= necessidade de humano, (2) Confidence score — modelo nao e calibrado.

2. Nao escala porque o problema e simples e o agente pode resolver. Reconhece a frustracao ("Entendo a espera, desculpe pelo incomodo") e resolve o saldo. Sentimento nao e trigger.

3. Nao escala AGORA porque o cliente esta agradecendo e fazendo um pedido para o futuro, nao para esta interacao. O feedback pode ser registrado, mas nao exige escalacao neste momento.

4. Se voce seleciona "Maria Silva" (C-001) quando a cliente real e "Maria A. Silva" (C-002), voce pode: (a) expor dados financeiros de C-001 para C-002, (b) processar transacoes na conta errada, (c) violar LGPD/GDPR.

5. O recepcionista que manda todo paciente irritado pro medico: medicos ficam atendendo gente que so queria informacao de horario, enquanto pacientes com problemas reais esperam mais. O detector de humor nao distingue "irritado mas problema simples" de "irritado com problema medico".

</details>
