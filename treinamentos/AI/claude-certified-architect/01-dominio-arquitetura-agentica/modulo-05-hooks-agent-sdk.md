# Modulo 05 - Hooks no Agent SDK

> **Task Statement 1.5** | Dominio 1: Arquitetura Agentica & Orquestracao (27%)

---

## Pergunta Gatilho

Seu agente usa tres MCP tools diferentes para buscar dados de clientes: uma retorna timestamps Unix (`1709251200`), outra retorna ISO 8601 (`2024-03-01T00:00:00Z`), e a terceira retorna formato brasileiro (`01/03/2024`). O modelo recebe esses dados inconsistentes e frequentemente confunde datas nas respostas. Voce deve padronizar os dados antes que o modelo os processe, OU instruir o modelo a converter formatos via prompt?

Se voce pensou "coloco no prompt para ele converter", este modulo vai te mostrar por que isso falha e qual e a solucao deterministica.

---

## Analogia Feynman

Imagine uma fabrica de carros.

Os fornecedores entregam pecas de diferentes paises: parafusos em milimetros (Europa), em polegadas (EUA), e em medidas proprietarias (Japao). Voce tem duas opcoes:

1. **Treinar o operario**: "Ei, quando voce receber pecas em polegadas, converta para milimetros na sua cabeca antes de montar." O operario e bom, mas de vez em quando erra a conversao — especialmente quando esta sob pressao ou quando as pecas sao parecidas.

2. **Instalar um adaptador na esteira**: Antes de qualquer peca chegar ao operario, ela passa por um modulo que automaticamente converte tudo para milimetros. O operario SEMPRE recebe pecas no mesmo padrao. Zero erro de conversao.

No Agent SDK:
- **Treinar o operario** = prompt dizendo "converta timestamps para ISO 8601"
- **Adaptador na esteira** = **PostToolUse hook** que normaliza dados automaticamente antes do modelo ver

Para interceptar ANTES da execucao (ex: bloquear uma transferencia acima de $500):
- **Treinar o operario** = prompt dizendo "nao processe transferencias acima de $500"
- **Inspetor de seguranca** = **PreToolUse hook** que bloqueia a chamada antes dela acontecer

O adaptador e o inspetor sao determinisicos. O operario e probabilistico.

---

## Teoria (30%)

### Tipos de Hooks no Agent SDK

O Agent SDK oferece dois pontos de interceptacao no ciclo de vida de uma tool call:

```
                  CICLO DE VIDA DE UMA TOOL CALL
                  ================================

   Modelo decide chamar tool
          |
          v
   +------------------+
   | PRE-TOOL HOOK    |  <-- Intercepta ANTES da execucao
   | (Tool Call        |      Pode: bloquear, modificar, redirecionar
   |  Interception)    |
   +------------------+
          |
          | (se permitido)
          v
   +------------------+
   | EXECUCAO DA TOOL |  <-- A tool roda normalmente
   +------------------+
          |
          v
   +------------------+
   | POST-TOOL HOOK   |  <-- Intercepta APOS execucao
   | (PostToolUse)     |      Pode: normalizar, enriquecer, filtrar
   +------------------+
          |
          v
   Modelo recebe resultado
   (limpo e consistente)
```

### PostToolUse Hooks

Interceptam o **resultado** de uma tool apos a execucao, antes do modelo processar.

**Caso de uso principal**: Normalizar dados heterogeneos de diferentes MCP tools.

**Problema sem hook**: Tres MCP tools retornam datas em formatos diferentes:
- Tool A (sistema legado): Unix timestamp `1709251200`
- Tool B (API REST): ISO 8601 `2024-03-01T00:00:00Z`
- Tool C (banco local): Formato BR `01/03/2024 14:30`

O modelo recebe esses formatos misturados e precisa interpretar cada um. Na maioria das vezes acerta, mas pode confundir `01/03` (1 de marco BR) com `January 3rd` (3 de janeiro US).

**Solucao com hook**: Um PostToolUse normaliza TUDO para ISO 8601 antes do modelo ver. O modelo sempre recebe `2024-03-01T00:00:00Z`, independente da tool de origem.

### Tool Call Interception Hooks (PreToolUse)

Interceptam a **chamada** de uma tool antes da execucao.

**Caso de uso 1**: Bloquear reembolsos acima de $500 e redirecionar para escalacao humana.

**Caso de uso 2**: Exigir aprovacao de gerente para operacoes que excedem limites de autoridade.

**Caso de uso 3**: Enforce de regras de compliance (ex: verificacao obrigatoria antes de transferencia).

### O Framework de Decisao: Hooks vs Prompts

Esta e a distincao central que o exame testa:

| Aspecto | Hooks | Prompts |
|---------|-------|---------|
| Natureza | Deterministico | Probabilistico |
| Taxa de sucesso | 100% | 90-98% |
| Quando usar | Negocio perde dinheiro ou enfrenta risco legal com UMA UNICA falha | Falha ocasional e toleravel |
| Exemplos | Bloquear transacao, verificar compliance, normalizar dados criticos | Tom de voz, formato de resposta, estilo |
| Implementacao | Codigo Python no Agent SDK | Instrucoes no system prompt |

**A regra de ouro**:

> Se o negocio perderia dinheiro ou enfrentaria risco legal com uma UNICA falha, use hook. Se a falha e apenas inconveniente, use prompt.

---

## Armadilhas do Exame

### Armadilha 1: "Melhorar o Prompt" para Normalizacao de Dados

O exame pode apresentar um cenario onde dados de diferentes tools vem em formatos inconsistentes. Uma opcao sera "adicionar instrucoes no system prompt para o modelo converter formatos."

**Problema**: O modelo pode converter errado (especialmente datas ambiguas como `01/02/2024`). PostToolUse hook garante conversao correta 100% das vezes.

### Armadilha 2: Hooks para Regras de Estilo

O exame pode apresentar um cenario de baixo risco (tom da resposta, formato de output) com hook como opcao. **NAO use hook para regras de estilo** — e overkill. Prompt-based guidance e suficiente e mais flexivel.

### Armadilha 3: Confundir Pre e Post Hooks

- **Pre-hook**: Intercepta ANTES da execucao (bloquear, redirecionar)
- **Post-hook**: Intercepta DEPOIS da execucao (normalizar, enriquecer)

Se a questao fala em "bloquear", a resposta e pre-hook. Se fala em "normalizar dados de retorno", a resposta e post-hook.

### Armadilha 4: "Adicionar Instrucoes na Tool Description"

Tool descriptions controlam QUANDO o modelo escolhe a tool, nao como os resultados sao processados. Nao servem para enforcement ou normalizacao.

---

## Lab Pratico (70%)

### Lab 5.1 — PostToolUse Hook: Normalizacao de Dados

O problema: tres MCP tools retornam datas em formatos diferentes. Vamos criar um PostToolUse hook que normaliza tudo para ISO 8601.

```python
from datetime import datetime, timezone
import re
from typing import Any


class DataNormalizer:
    """
    PostToolUse hook que normaliza dados heterogeneos de diferentes
    MCP tools antes do modelo processar.

    Problema: Tool A retorna Unix timestamp, Tool B retorna ISO 8601,
    Tool C retorna formato brasileiro. O modelo recebe dados inconsistentes.

    Solucao: Este hook intercepta TODOS os resultados e normaliza para
    um formato unico antes do modelo ver.
    """

    # Patterns para detectar formatos de data
    UNIX_TIMESTAMP_PATTERN = re.compile(r"^\d{10}$")
    BR_DATE_PATTERN = re.compile(
        r"(\d{2}/\d{2}/\d{4}(?:\s+\d{2}:\d{2}(?::\d{2})?)?)"
    )
    ISO_PARTIAL_PATTERN = re.compile(
        r"(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.\d+)?Z?"
    )

    # Status codes para converter
    STATUS_MAP = {
        "200": "success",
        "404": "not_found",
        "500": "internal_error",
        "403": "forbidden",
        "401": "unauthorized",
        "1": "active",
        "0": "inactive",
        "-1": "suspended"
    }

    def normalize_timestamp(self, value: str) -> str:
        """Converte qualquer formato de data para ISO 8601 UTC."""
        value = value.strip()

        # Unix timestamp (10 digitos)
        if self.UNIX_TIMESTAMP_PATTERN.match(value):
            dt = datetime.fromtimestamp(int(value), tz=timezone.utc)
            return dt.isoformat()

        # Formato brasileiro: DD/MM/YYYY HH:MM:SS
        br_match = self.BR_DATE_PATTERN.match(value)
        if br_match:
            date_str = br_match.group(1)
            formats = [
                "%d/%m/%Y %H:%M:%S",
                "%d/%m/%Y %H:%M",
                "%d/%m/%Y"
            ]
            for fmt in formats:
                try:
                    dt = datetime.strptime(date_str, fmt).replace(
                        tzinfo=timezone.utc
                    )
                    return dt.isoformat()
                except ValueError:
                    continue

        # ISO 8601 parcial (sem timezone) — adicionar Z
        iso_match = self.ISO_PARTIAL_PATTERN.match(value)
        if iso_match:
            return iso_match.group(1) + "+00:00"

        # Se nao reconhecer, retornar original
        return value

    def normalize_status_code(self, value: str) -> str:
        """Converte codigos numericos de status para strings descritivas."""
        return self.STATUS_MAP.get(str(value).strip(), value)

    def normalize_tool_result(self, tool_name: str, result: dict) -> dict:
        """
        Ponto de entrada do PostToolUse hook.
        Recebe o resultado bruto da tool e retorna dados normalizados.
        """
        normalized = {}

        for key, value in result.items():
            if not isinstance(value, str):
                normalized[key] = value
                continue

            # Normalizar campos que parecem datas
            if any(hint in key.lower() for hint in
                   ["date", "time", "created", "updated", "timestamp", "at"]):
                normalized[key] = self.normalize_timestamp(value)

            # Normalizar campos que parecem status codes
            elif any(hint in key.lower() for hint in
                     ["status", "state", "code"]):
                normalized[key] = self.normalize_status_code(value)

            else:
                normalized[key] = value

        return normalized


# =====================================================
# Demonstracao: Dados ANTES e DEPOIS do hook
# =====================================================

normalizer = DataNormalizer()

# Simulacao: resultados de 3 MCP tools diferentes
tool_results = {
    "legacy_crm_tool": {
        "customer_name": "Maria Santos",
        "created_at": "1709251200",        # Unix timestamp
        "last_purchase_date": "1711929600", # Unix timestamp
        "account_status": "1",              # Codigo numerico
        "tier": "premium"
    },
    "rest_api_tool": {
        "customer_name": "Maria Santos",
        "created_at": "2024-03-01T00:00:00Z",     # ISO 8601
        "last_purchase_date": "2024-04-01T00:00:00.000Z",  # ISO com ms
        "account_status": "200",                    # HTTP status code
        "tier": "premium"
    },
    "local_db_tool": {
        "customer_name": "Maria Santos",
        "created_at": "01/03/2024 10:30",    # Formato BR
        "last_purchase_date": "01/04/2024",  # Formato BR sem hora
        "account_status": "active",          # Ja e string (nao muda)
        "tier": "premium"
    }
}

print("=" * 70)
print("DEMONSTRACAO: PostToolUse Hook - Normalizacao de Dados")
print("=" * 70)

for tool_name, result in tool_results.items():
    normalized = normalizer.normalize_tool_result(tool_name, result)

    print(f"\n--- {tool_name} ---")
    print(f"  ANTES (raw):")
    for k, v in result.items():
        print(f"    {k}: {v}")

    print(f"  DEPOIS (normalizado):")
    for k, v in normalized.items():
        print(f"    {k}: {v}")

print()
print("O modelo SEMPRE recebe dados no mesmo formato,")
print("independente de qual tool produziu o resultado.")
```

**Output esperado:**

```
--- legacy_crm_tool ---
  ANTES (raw):
    created_at: 1709251200
    account_status: 1
  DEPOIS (normalizado):
    created_at: 2024-03-01T00:00:00+00:00
    account_status: active

--- rest_api_tool ---
  ANTES (raw):
    created_at: 2024-03-01T00:00:00Z
    account_status: 200
  DEPOIS (normalizado):
    created_at: 2024-03-01T00:00:00+00:00
    account_status: success

--- local_db_tool ---
  ANTES (raw):
    created_at: 01/03/2024 10:30
    account_status: active
  DEPOIS (normalizado):
    created_at: 2024-03-01T10:30:00+00:00
    account_status: active
```

### Implementacao em Go / Go Implementation

```go
package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// PostToolHook define a interface para hooks executados apos uma tool call.
type PostToolHook interface {
	NormalizeToolResult(toolName string, result map[string]string) map[string]string
}

// DataNormalizer implementa PostToolHook para normalizar dados heterogeneos
// de diferentes MCP tools antes do modelo processar.
//
// Problema: Tool A retorna Unix timestamp, Tool B retorna ISO 8601,
// Tool C retorna formato brasileiro. O modelo recebe dados inconsistentes.
//
// Solucao: Este hook intercepta TODOS os resultados e normaliza para
// um formato unico antes do modelo ver.
type DataNormalizer struct{}

var (
	unixTimestampPattern = regexp.MustCompile(`^\d{10}$`)
	brDatePattern        = regexp.MustCompile(`(\d{2}/\d{2}/\d{4}(?:\s+\d{2}:\d{2}(?::\d{2})?)?)`)
	isoPartialPattern    = regexp.MustCompile(`(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.\d+)?Z?`)
)

var statusMap = map[string]string{
	"200": "success",
	"404": "not_found",
	"500": "internal_error",
	"403": "forbidden",
	"401": "unauthorized",
	"1":   "active",
	"0":   "inactive",
	"-1":  "suspended",
}

// NormalizeTimestamp converte qualquer formato de data para ISO 8601 UTC.
func (d *DataNormalizer) NormalizeTimestamp(value string) string {
	value = strings.TrimSpace(value)

	// Unix timestamp (10 digitos)
	if unixTimestampPattern.MatchString(value) {
		ts, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return value
		}
		return time.Unix(ts, 0).UTC().Format(time.RFC3339)
	}

	// Formato brasileiro: DD/MM/YYYY HH:MM:SS
	if brDatePattern.MatchString(value) {
		dateStr := brDatePattern.FindStringSubmatch(value)[1]
		layouts := []string{
			"02/01/2006 15:04:05",
			"02/01/2006 15:04",
			"02/01/2006",
		}
		for _, layout := range layouts {
			t, err := time.Parse(layout, dateStr)
			if err == nil {
				return t.UTC().Format(time.RFC3339)
			}
		}
	}

	// ISO 8601 parcial (sem timezone) — adicionar +00:00
	if isoPartialPattern.MatchString(value) {
		match := isoPartialPattern.FindStringSubmatch(value)[1]
		return match + "+00:00"
	}

	return value
}

// NormalizeStatusCode converte codigos numericos de status para strings descritivas.
func (d *DataNormalizer) NormalizeStatusCode(value string) string {
	v := strings.TrimSpace(value)
	if mapped, ok := statusMap[v]; ok {
		return mapped
	}
	return value
}

// NormalizeToolResult e o ponto de entrada do PostToolUse hook.
// Recebe o resultado bruto da tool e retorna dados normalizados.
func (d *DataNormalizer) NormalizeToolResult(toolName string, result map[string]string) map[string]string {
	normalized := make(map[string]string, len(result))

	dateHints := []string{"date", "time", "created", "updated", "timestamp", "at"}
	statusHints := []string{"status", "state", "code"}

	for key, value := range result {
		keyLower := strings.ToLower(key)

		if containsAny(keyLower, dateHints) {
			normalized[key] = d.NormalizeTimestamp(value)
		} else if containsAny(keyLower, statusHints) {
			normalized[key] = d.NormalizeStatusCode(value)
		} else {
			normalized[key] = value
		}
	}

	return normalized
}

func containsAny(s string, substrs []string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// =====================================================
// Demonstracao: Dados ANTES e DEPOIS do hook
// =====================================================

func main() {
	normalizer := &DataNormalizer{}

	// Simulacao: resultados de 3 MCP tools diferentes
	type toolEntry struct {
		name   string
		result map[string]string
	}

	toolResults := []toolEntry{
		{
			name: "legacy_crm_tool",
			result: map[string]string{
				"customer_name":      "Maria Santos",
				"created_at":         "1709251200",
				"last_purchase_date": "1711929600",
				"account_status":     "1",
				"tier":               "premium",
			},
		},
		{
			name: "rest_api_tool",
			result: map[string]string{
				"customer_name":      "Maria Santos",
				"created_at":         "2024-03-01T00:00:00Z",
				"last_purchase_date": "2024-04-01T00:00:00.000Z",
				"account_status":     "200",
				"tier":               "premium",
			},
		},
		{
			name: "local_db_tool",
			result: map[string]string{
				"customer_name":      "Maria Santos",
				"created_at":         "01/03/2024 10:30",
				"last_purchase_date": "01/04/2024",
				"account_status":     "active",
				"tier":               "premium",
			},
		},
	}

	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("DEMONSTRACAO: PostToolUse Hook - Normalizacao de Dados")
	fmt.Println(strings.Repeat("=", 70))

	for _, entry := range toolResults {
		normalized := normalizer.NormalizeToolResult(entry.name, entry.result)

		fmt.Printf("\n--- %s ---\n", entry.name)
		fmt.Println("  ANTES (raw):")
		for k, v := range entry.result {
			fmt.Printf("    %s: %s\n", k, v)
		}
		fmt.Println("  DEPOIS (normalizado):")
		for k, v := range normalized {
			fmt.Printf("    %s: %s\n", k, v)
		}
	}

	fmt.Println()
	fmt.Println("O modelo SEMPRE recebe dados no mesmo formato,")
	fmt.Println("independente de qual tool produziu o resultado.")
}
```

### Lab 5.2 — PreToolUse Hook: Bloqueio por Politica

O problema: o agente ocasionalmente processa reembolsos acima de $500, que requerem aprovacao humana por politica da empresa.

```python
from dataclasses import dataclass
from typing import Optional


@dataclass
class PolicyViolation:
    """Representa uma violacao de politica detectada por um hook."""
    rule_id: str
    description: str
    tool_name: str
    tool_input: dict
    action: str  # "block", "redirect", "flag"
    redirect_to: Optional[str] = None


class PolicyEnforcementHook:
    """
    PreToolUse hook que intercepta chamadas de tool ANTES da execucao
    e verifica conformidade com politicas da empresa.

    Regras implementadas:
    1. Reembolsos > $500 -> bloquear, redirecionar para humano
    2. Transferencias internacionais -> exigir compliance_check previa
    3. Acesso a dados sensiveis -> exigir verify_account previa
    """

    def __init__(self):
        self.completed_checks: dict[str, bool] = {}

    def register_completed_check(self, check_name: str, success: bool):
        """Registra que um check foi completado."""
        self.completed_checks[check_name] = success

    def check_refund_limit(
        self, tool_input: dict
    ) -> Optional[PolicyViolation]:
        """Regra 1: Reembolsos acima de $500 requerem aprovacao humana."""
        amount = tool_input.get("amount", 0)

        if amount > 500:
            return PolicyViolation(
                rule_id="REFUND-001",
                description=(
                    f"Reembolso de ${amount:.2f} excede o limite de "
                    f"$500.00 para processamento automatico."
                ),
                tool_name="process_refund",
                tool_input=tool_input,
                action="redirect",
                redirect_to="escalate_to_human"
            )

        return None

    def check_transfer_compliance(
        self, tool_input: dict
    ) -> Optional[PolicyViolation]:
        """Regra 2: Transferencias internacionais requerem compliance check."""
        is_international = tool_input.get("international", False)
        destination = tool_input.get("destination_country", "")

        if is_international or destination not in ("", "BR"):
            if not self.completed_checks.get("compliance_check"):
                return PolicyViolation(
                    rule_id="TRANSFER-001",
                    description=(
                        f"Transferencia internacional para "
                        f"{destination or 'pais nao especificado'} "
                        f"requer compliance_check previa."
                    ),
                    tool_name="transfer_funds",
                    tool_input=tool_input,
                    action="block"
                )

        return None

    def check_sensitive_data_access(
        self, tool_input: dict
    ) -> Optional[PolicyViolation]:
        """Regra 3: Acesso a dados sensiveis requer verificacao de conta."""
        if not self.completed_checks.get("verify_account"):
            return PolicyViolation(
                rule_id="DATA-001",
                description=(
                    "Acesso a dados sensiveis requer "
                    "verify_account previa."
                ),
                tool_name="get_sensitive_data",
                tool_input=tool_input,
                action="block"
            )

        return None

    def intercept(
        self, tool_name: str, tool_input: dict
    ) -> Optional[PolicyViolation]:
        """
        Ponto de entrada do PreToolUse hook.
        Retorna PolicyViolation se a chamada viola alguma regra,
        ou None se e permitida.
        """
        # Mapa de regras por tool
        rules = {
            "process_refund": [self.check_refund_limit],
            "transfer_funds": [self.check_transfer_compliance],
            "get_sensitive_data": [self.check_sensitive_data_access],
        }

        checks = rules.get(tool_name, [])
        for check in checks:
            violation = check(tool_input)
            if violation:
                return violation

        return None


# =====================================================
# Integracao com o Loop Agentico
# =====================================================

def agentic_loop_with_hooks():
    """
    Demonstra o loop agentico com PreToolUse e PostToolUse hooks.
    """
    policy_hook = PolicyEnforcementHook()
    data_normalizer = DataNormalizer()

    # Simular chamadas de tool que o modelo faria
    test_calls = [
        {
            "tool_name": "process_refund",
            "tool_input": {
                "customer_id": "CUST-001",
                "amount": 750.00,
                "reason": "Produto defeituoso"
            }
        },
        {
            "tool_name": "process_refund",
            "tool_input": {
                "customer_id": "CUST-002",
                "amount": 49.90,
                "reason": "Nao gostou"
            }
        },
        {
            "tool_name": "transfer_funds",
            "tool_input": {
                "customer_id": "CUST-003",
                "amount": 1200.00,
                "destination_country": "US",
                "international": True
            }
        },
        {
            "tool_name": "transfer_funds",
            "tool_input": {
                "customer_id": "CUST-004",
                "amount": 300.00,
                "destination_country": "BR",
                "international": False
            }
        }
    ]

    print("=" * 70)
    print("DEMONSTRACAO: PreToolUse Hook - Enforcement de Politicas")
    print("=" * 70)

    for call in test_calls:
        tool_name = call["tool_name"]
        tool_input = call["tool_input"]

        print(f"\n--- Chamada: {tool_name} ---")
        print(f"  Input: {tool_input}")

        # ===== PRE-TOOL HOOK =====
        violation = policy_hook.intercept(tool_name, tool_input)

        if violation:
            print(f"  [BLOQUEADO] Regra {violation.rule_id}")
            print(f"  Motivo: {violation.description}")
            print(f"  Acao: {violation.action}")
            if violation.redirect_to:
                print(f"  Redirecionar para: {violation.redirect_to}")
        else:
            print(f"  [PERMITIDO] Nenhuma violacao detectada")
            print(f"  Tool executaria normalmente")


# Executar demonstracao
agentic_loop_with_hooks()
```

**Output esperado:**

```
--- Chamada: process_refund ---
  Input: {'customer_id': 'CUST-001', 'amount': 750.0, ...}
  [BLOQUEADO] Regra REFUND-001
  Motivo: Reembolso de $750.00 excede o limite de $500.00
  Acao: redirect
  Redirecionar para: escalate_to_human

--- Chamada: process_refund ---
  Input: {'customer_id': 'CUST-002', 'amount': 49.9, ...}
  [PERMITIDO] Nenhuma violacao detectada

--- Chamada: transfer_funds ---
  Input: {'customer_id': 'CUST-003', 'destination_country': 'US', ...}
  [BLOQUEADO] Regra TRANSFER-001
  Motivo: Transferencia internacional para US requer compliance_check previa
  Acao: block

--- Chamada: transfer_funds ---
  Input: {'customer_id': 'CUST-004', 'destination_country': 'BR', ...}
  [PERMITIDO] Nenhuma violacao detectada
```

### Implementacao em Go / Go Implementation

```go
package main

import (
	"fmt"
	"strings"
)

// PreToolHook define a interface para hooks executados antes de uma tool call.
type PreToolHook interface {
	Intercept(toolName string, toolInput map[string]interface{}) *PolicyViolation
}

// PolicyViolation representa uma violacao de politica detectada por um hook.
type PolicyViolation struct {
	RuleID      string
	Description string
	ToolName    string
	ToolInput   map[string]interface{}
	Action      string // "block", "redirect", "flag"
	RedirectTo  string // opcional
}

// PolicyEnforcementHook implementa PreToolHook para interceptar chamadas de tool
// ANTES da execucao e verificar conformidade com politicas da empresa.
//
// Regras implementadas:
// 1. Reembolsos > $500 -> bloquear, redirecionar para humano
// 2. Transferencias internacionais -> exigir compliance_check previa
// 3. Acesso a dados sensiveis -> exigir verify_account previa
type PolicyEnforcementHook struct {
	CompletedChecks map[string]bool
}

func NewPolicyEnforcementHook() *PolicyEnforcementHook {
	return &PolicyEnforcementHook{
		CompletedChecks: make(map[string]bool),
	}
}

// RegisterCompletedCheck registra que um check foi completado.
func (h *PolicyEnforcementHook) RegisterCompletedCheck(checkName string, success bool) {
	h.CompletedChecks[checkName] = success
}

// checkRefundLimit verifica Regra 1: Reembolsos acima de $500 requerem aprovacao humana.
func (h *PolicyEnforcementHook) checkRefundLimit(toolInput map[string]interface{}) *PolicyViolation {
	amount, ok := toolInput["amount"].(float64)
	if !ok {
		return nil
	}

	if amount > 500 {
		return &PolicyViolation{
			RuleID: "REFUND-001",
			Description: fmt.Sprintf(
				"Reembolso de $%.2f excede o limite de $500.00 para processamento automatico.",
				amount,
			),
			ToolName:   "process_refund",
			ToolInput:  toolInput,
			Action:     "redirect",
			RedirectTo: "escalate_to_human",
		}
	}

	return nil
}

// checkTransferCompliance verifica Regra 2: Transferencias internacionais requerem compliance check.
func (h *PolicyEnforcementHook) checkTransferCompliance(toolInput map[string]interface{}) *PolicyViolation {
	isInternational, _ := toolInput["international"].(bool)
	destination, _ := toolInput["destination_country"].(string)

	if isInternational || (destination != "" && destination != "BR") {
		if !h.CompletedChecks["compliance_check"] {
			desc := destination
			if desc == "" {
				desc = "pais nao especificado"
			}
			return &PolicyViolation{
				RuleID: "TRANSFER-001",
				Description: fmt.Sprintf(
					"Transferencia internacional para %s requer compliance_check previa.",
					desc,
				),
				ToolName:  "transfer_funds",
				ToolInput: toolInput,
				Action:    "block",
			}
		}
	}

	return nil
}

// checkSensitiveDataAccess verifica Regra 3: Acesso a dados sensiveis requer verificacao de conta.
func (h *PolicyEnforcementHook) checkSensitiveDataAccess(toolInput map[string]interface{}) *PolicyViolation {
	if !h.CompletedChecks["verify_account"] {
		return &PolicyViolation{
			RuleID:      "DATA-001",
			Description: "Acesso a dados sensiveis requer verify_account previa.",
			ToolName:    "get_sensitive_data",
			ToolInput:   toolInput,
			Action:      "block",
		}
	}

	return nil
}

// Intercept e o ponto de entrada do PreToolUse hook.
// Retorna *PolicyViolation se a chamada viola alguma regra, ou nil se permitida.
func (h *PolicyEnforcementHook) Intercept(toolName string, toolInput map[string]interface{}) *PolicyViolation {
	type checkFunc func(map[string]interface{}) *PolicyViolation

	rules := map[string][]checkFunc{
		"process_refund":    {h.checkRefundLimit},
		"transfer_funds":   {h.checkTransferCompliance},
		"get_sensitive_data": {h.checkSensitiveDataAccess},
	}

	checks, ok := rules[toolName]
	if !ok {
		return nil
	}

	for _, check := range checks {
		if violation := check(toolInput); violation != nil {
			return violation
		}
	}

	return nil
}

// =====================================================
// Integracao com o Loop Agentico
// =====================================================

type ToolCall struct {
	ToolName  string
	ToolInput map[string]interface{}
}

func agenticLoopWithHooks() {
	policyHook := NewPolicyEnforcementHook()

	testCalls := []ToolCall{
		{
			ToolName: "process_refund",
			ToolInput: map[string]interface{}{
				"customer_id": "CUST-001",
				"amount":      750.00,
				"reason":      "Produto defeituoso",
			},
		},
		{
			ToolName: "process_refund",
			ToolInput: map[string]interface{}{
				"customer_id": "CUST-002",
				"amount":      49.90,
				"reason":      "Nao gostou",
			},
		},
		{
			ToolName: "transfer_funds",
			ToolInput: map[string]interface{}{
				"customer_id":        "CUST-003",
				"amount":             1200.00,
				"destination_country": "US",
				"international":      true,
			},
		},
		{
			ToolName: "transfer_funds",
			ToolInput: map[string]interface{}{
				"customer_id":        "CUST-004",
				"amount":             300.00,
				"destination_country": "BR",
				"international":      false,
			},
		},
	}

	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("DEMONSTRACAO: PreToolUse Hook - Enforcement de Politicas")
	fmt.Println(strings.Repeat("=", 70))

	for _, call := range testCalls {
		fmt.Printf("\n--- Chamada: %s ---\n", call.ToolName)
		fmt.Printf("  Input: %v\n", call.ToolInput)

		// ===== PRE-TOOL HOOK =====
		violation := policyHook.Intercept(call.ToolName, call.ToolInput)

		if violation != nil {
			fmt.Printf("  [BLOQUEADO] Regra %s\n", violation.RuleID)
			fmt.Printf("  Motivo: %s\n", violation.Description)
			fmt.Printf("  Acao: %s\n", violation.Action)
			if violation.RedirectTo != "" {
				fmt.Printf("  Redirecionar para: %s\n", violation.RedirectTo)
			}
		} else {
			fmt.Println("  [PERMITIDO] Nenhuma violacao detectada")
			fmt.Println("  Tool executaria normalmente")
		}
	}
}

func main() {
	agenticLoopWithHooks()
}
```

### Lab 5.3 — Cenario de Decisao: Hook ou Prompt?

**Cenario**: Seu agente ocasionalmente processa transferencias internacionais sem executar os checks de compliance obrigatorios. A equipe de compliance reportou 3 violacoes no ultimo mes. Voce deve usar hook ou enhanced prompt?

Analise:

```python
# =====================================================
# Framework de Decisao: Hook vs Prompt
# =====================================================

scenarios = [
    {
        "descricao": (
            "Agente processa transferencias internacionais "
            "sem compliance check"
        ),
        "consequencia": "Violacao regulatoria, multa, risco legal",
        "frequencia_falha": "3 violacoes/mes",
        "tolerancia_falha": "Zero — uma unica violacao pode gerar multa",
        "decisao": "HOOK (PreToolUse)",
        "justificativa": (
            "Consequencia legal. Uma unica falha = multa. "
            "Hook garante 100%. Prompt nao garante."
        )
    },
    {
        "descricao": (
            "Agente responde em ingles quando deveria "
            "responder em portugues"
        ),
        "consequencia": "Experiencia ruim para o cliente",
        "frequencia_falha": "2% das respostas",
        "tolerancia_falha": "Toleravel — cliente pode pedir para trocar idioma",
        "decisao": "PROMPT (system prompt)",
        "justificativa": (
            "Consequencia de experiencia, nao financeira/legal. "
            "Prompt resolve 98% dos casos. Hook seria overkill."
        )
    },
    {
        "descricao": (
            "Agente processa reembolsos acima de $500 "
            "sem aprovacao de gerente"
        ),
        "consequencia": "Perda financeira, violacao de politica interna",
        "frequencia_falha": "5% dos reembolsos acima de $500",
        "tolerancia_falha": "Zero — cada caso e perda financeira real",
        "decisao": "HOOK (PreToolUse)",
        "justificativa": (
            "Consequencia financeira direta. "
            "Hook bloqueia 100% dos casos acima do limite."
        )
    },
    {
        "descricao": (
            "Agente nao inclui numero do protocolo "
            "no final da conversa"
        ),
        "consequencia": "Cliente nao tem referencia para follow-up",
        "frequencia_falha": "8% das conversas",
        "tolerancia_falha": "Baixa — mas nao causa perda financeira",
        "decisao": "PROMPT (system prompt)",
        "justificativa": (
            "Inconveniente, nao catastrofico. "
            "Melhorar o prompt reduz a falha para <2%."
        )
    },
    {
        "descricao": (
            "Agente acessa dados de cartao de credito "
            "sem verificar identidade do cliente"
        ),
        "consequencia": "Violacao de PCI-DSS, exposicao de dados sensiveis",
        "frequencia_falha": "1% dos acessos",
        "tolerancia_falha": "Zero — regulamentacao PCI-DSS exige 100%",
        "decisao": "HOOK (PreToolUse)",
        "justificativa": (
            "Compliance regulatorio (PCI-DSS). "
            "Mesmo 1% de falha e inaceitavel. Hook obrigatorio."
        )
    }
]

print("=" * 70)
print("FRAMEWORK DE DECISAO: Hook vs Prompt")
print("=" * 70)

for i, s in enumerate(scenarios, 1):
    print(f"\nCenario {i}: {s['descricao']}")
    print(f"  Consequencia: {s['consequencia']}")
    print(f"  Frequencia de falha: {s['frequencia_falha']}")
    print(f"  Tolerancia: {s['tolerancia_falha']}")
    print(f"  >>> DECISAO: {s['decisao']}")
    print(f"  Justificativa: {s['justificativa']}")
```

### Implementacao em Go / Go Implementation

```go
package main

import (
	"fmt"
	"strings"
)

// Scenario representa um cenario de decisao entre Hook e Prompt.
type Scenario struct {
	Descricao       string
	Consequencia    string
	FrequenciaFalha string
	TolerancieFalha string
	Decisao         string
	Justificativa   string
}

func main() {
	scenarios := []Scenario{
		{
			Descricao:       "Agente processa transferencias internacionais sem compliance check",
			Consequencia:    "Violacao regulatoria, multa, risco legal",
			FrequenciaFalha: "3 violacoes/mes",
			TolerancieFalha: "Zero — uma unica violacao pode gerar multa",
			Decisao:         "HOOK (PreToolUse)",
			Justificativa:   "Consequencia legal. Uma unica falha = multa. Hook garante 100%. Prompt nao garante.",
		},
		{
			Descricao:       "Agente responde em ingles quando deveria responder em portugues",
			Consequencia:    "Experiencia ruim para o cliente",
			FrequenciaFalha: "2% das respostas",
			TolerancieFalha: "Toleravel — cliente pode pedir para trocar idioma",
			Decisao:         "PROMPT (system prompt)",
			Justificativa:   "Consequencia de experiencia, nao financeira/legal. Prompt resolve 98% dos casos. Hook seria overkill.",
		},
		{
			Descricao:       "Agente processa reembolsos acima de $500 sem aprovacao de gerente",
			Consequencia:    "Perda financeira, violacao de politica interna",
			FrequenciaFalha: "5% dos reembolsos acima de $500",
			TolerancieFalha: "Zero — cada caso e perda financeira real",
			Decisao:         "HOOK (PreToolUse)",
			Justificativa:   "Consequencia financeira direta. Hook bloqueia 100% dos casos acima do limite.",
		},
		{
			Descricao:       "Agente nao inclui numero do protocolo no final da conversa",
			Consequencia:    "Cliente nao tem referencia para follow-up",
			FrequenciaFalha: "8% das conversas",
			TolerancieFalha: "Baixa — mas nao causa perda financeira",
			Decisao:         "PROMPT (system prompt)",
			Justificativa:   "Inconveniente, nao catastrofico. Melhorar o prompt reduz a falha para <2%.",
		},
		{
			Descricao:       "Agente acessa dados de cartao de credito sem verificar identidade do cliente",
			Consequencia:    "Violacao de PCI-DSS, exposicao de dados sensiveis",
			FrequenciaFalha: "1% dos acessos",
			TolerancieFalha: "Zero — regulamentacao PCI-DSS exige 100%",
			Decisao:         "HOOK (PreToolUse)",
			Justificativa:   "Compliance regulatorio (PCI-DSS). Mesmo 1% de falha e inaceitavel. Hook obrigatorio.",
		},
	}

	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("FRAMEWORK DE DECISAO: Hook vs Prompt")
	fmt.Println(strings.Repeat("=", 70))

	for i, s := range scenarios {
		fmt.Printf("\nCenario %d: %s\n", i+1, s.Descricao)
		fmt.Printf("  Consequencia: %s\n", s.Consequencia)
		fmt.Printf("  Frequencia de falha: %s\n", s.FrequenciaFalha)
		fmt.Printf("  Tolerancia: %s\n", s.TolerancieFalha)
		fmt.Printf("  >>> DECISAO: %s\n", s.Decisao)
		fmt.Printf("  Justificativa: %s\n", s.Justificativa)
	}
}
```

### Lab 5.4 — Integracao Completa: Pre + Post Hooks

Combine os dois tipos de hooks em um loop agentico funcional:

```python
import anthropic
from typing import Any, Optional


class AgentWithHooks:
    """
    Agente com PreToolUse e PostToolUse hooks integrados.

    PreToolUse: Bloqueia chamadas que violam politicas.
    PostToolUse: Normaliza resultados de diferentes tools.
    """

    def __init__(self):
        self.client = anthropic.Anthropic()
        self.policy_hook = PolicyEnforcementHook()
        self.data_normalizer = DataNormalizer()
        self.tools = self._define_tools()

    def _define_tools(self) -> list[dict]:
        return [
            {
                "name": "verify_account",
                "description": "Verifica identidade do titular da conta.",
                "input_schema": {
                    "type": "object",
                    "properties": {
                        "customer_id": {"type": "string"}
                    },
                    "required": ["customer_id"]
                }
            },
            {
                "name": "process_refund",
                "description": "Processa reembolso. Requer verificacao previa.",
                "input_schema": {
                    "type": "object",
                    "properties": {
                        "customer_id": {"type": "string"},
                        "amount": {"type": "number"},
                        "reason": {"type": "string"}
                    },
                    "required": ["customer_id", "amount", "reason"]
                }
            },
            {
                "name": "lookup_order",
                "description": "Busca detalhes de um pedido.",
                "input_schema": {
                    "type": "object",
                    "properties": {
                        "order_id": {"type": "string"}
                    },
                    "required": ["order_id"]
                }
            },
            {
                "name": "escalate_to_human",
                "description": "Escala caso para atendente humano.",
                "input_schema": {
                    "type": "object",
                    "properties": {
                        "customer_id": {"type": "string"},
                        "summary": {"type": "string"},
                        "root_cause": {"type": "string"},
                        "recommended_action": {"type": "string"},
                        "refund_amount": {"type": "number"}
                    },
                    "required": [
                        "customer_id", "summary",
                        "root_cause", "recommended_action"
                    ]
                }
            }
        ]

    def pre_tool_hook(
        self, tool_name: str, tool_input: dict
    ) -> Optional[dict]:
        """
        Hook executado ANTES de cada tool call.
        Retorna None para permitir, ou dict de erro para bloquear.
        """
        violation = self.policy_hook.intercept(tool_name, tool_input)

        if violation:
            if violation.action == "redirect":
                # Redirecionar para escalacao humana
                return {
                    "is_error": True,
                    "content": (
                        f"[POLICY] {violation.description} "
                        f"Use {violation.redirect_to} para este caso."
                    )
                }
            elif violation.action == "block":
                return {
                    "is_error": True,
                    "content": (
                        f"[POLICY] {violation.description} "
                        f"Conclua o prerequisito antes de prosseguir."
                    )
                }

        return None  # Permitir execucao

    def post_tool_hook(
        self, tool_name: str, tool_input: dict, result: dict
    ) -> dict:
        """
        Hook executado APOS cada tool call.
        Normaliza dados antes do modelo processar.
        """
        return self.data_normalizer.normalize_tool_result(
            tool_name, result
        )

    def simulate_tool_execution(
        self, tool_name: str, tool_input: dict
    ) -> dict:
        """Simula execucao de tools (substituir por chamadas reais)."""
        simulations = {
            "verify_account": {
                "verified": True,
                "customer_name": "Ana Costa",
                "verified_at": "1710345600",  # Unix timestamp
                "account_status": "1"         # Codigo numerico
            },
            "process_refund": {
                "success": True,
                "refund_id": "REF-20240315-001",
                "processed_at": "15/03/2024 14:30",  # Formato BR
                "status": "200"
            },
            "lookup_order": {
                "order_id": tool_input.get("order_id", ""),
                "total": 299.90,
                "created_at": "2024-03-01T10:00:00Z",  # ISO
                "status": "delivered"
            },
            "escalate_to_human": {
                "ticket_id": "TKT-001",
                "created_at": "1710518400",  # Unix
                "status": "200"
            }
        }
        return simulations.get(tool_name, {"error": "Tool nao encontrada"})

    def run(self, user_message: str):
        """Executa o loop agentico com hooks."""
        messages = [{"role": "user", "content": user_message}]

        system = (
            "Voce e um agente de suporte ao cliente. "
            "Verifique a conta antes de processar reembolsos. "
            "Se nao conseguir resolver, escale para humano com "
            "todas as informacoes necessarias."
        )

        print(f"\nCliente: {user_message}\n")

        while True:
            response = self.client.messages.create(
                model="claude-sonnet-4-20250514",
                max_tokens=4096,
                system=system,
                tools=self.tools,
                messages=messages
            )

            if response.stop_reason == "end_turn":
                for block in response.content:
                    if hasattr(block, "text"):
                        print(f"Agente: {block.text}")
                break

            tool_results = []
            for block in response.content:
                if block.type != "tool_use":
                    continue

                # ===== PRE-TOOL HOOK =====
                blocked = self.pre_tool_hook(block.name, block.input)
                if blocked:
                    print(f"  [PRE-HOOK] BLOQUEADO: {blocked['content']}")
                    tool_results.append({
                        "type": "tool_result",
                        "tool_use_id": block.id,
                        "content": blocked["content"],
                        "is_error": True
                    })
                    continue

                # Executar tool
                raw_result = self.simulate_tool_execution(
                    block.name, block.input
                )

                # ===== POST-TOOL HOOK =====
                normalized_result = self.post_tool_hook(
                    block.name, block.input, raw_result
                )

                print(f"  [TOOL] {block.name}")
                print(f"    Raw:        {raw_result}")
                print(f"    Normalized: {normalized_result}")

                # Registrar checks para prerequisitos
                if block.name == "verify_account":
                    self.policy_hook.register_completed_check(
                        "verify_account",
                        normalized_result.get("verified", False)
                    )

                tool_results.append({
                    "type": "tool_result",
                    "tool_use_id": block.id,
                    "content": str(normalized_result)
                })

            messages.append({"role": "assistant", "content": response.content})
            messages.append({"role": "user", "content": tool_results})


# =====================================================
# Executar o agente
# =====================================================

if __name__ == "__main__":
    agent = AgentWithHooks()

    # Teste 1: Reembolso normal (abaixo de $500)
    print("=" * 70)
    print("TESTE 1: Reembolso normal ($49.90)")
    print("=" * 70)
    agent.run(
        "Sou o cliente CUST-123. Quero reembolso de $49.90 "
        "do pedido #ORD-456. O produto veio errado."
    )

    # Teste 2: Reembolso acima do limite ($750)
    print("\n" + "=" * 70)
    print("TESTE 2: Reembolso acima do limite ($750)")
    print("=" * 70)
    agent = AgentWithHooks()  # Reset state
    agent.run(
        "Sou o cliente CUST-789. Preciso de reembolso de $750 "
        "do pedido #ORD-012. Produto chegou danificado."
    )
```

### Implementacao em Go / Go Implementation

```go
package main

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

// =====================================================
// Interfaces de Hook
// =====================================================

// PostToolHook define a interface para hooks executados apos uma tool call.
type PostToolHook interface {
	NormalizeToolResult(toolName string, result map[string]string) map[string]string
}

// PreToolHook define a interface para hooks executados antes de uma tool call.
type PreToolHook interface {
	Intercept(toolName string, toolInput map[string]interface{}) *PolicyViolation
}

// =====================================================
// PolicyViolation
// =====================================================

type PolicyViolation struct {
	RuleID      string
	Description string
	ToolName    string
	ToolInput   map[string]interface{}
	Action      string // "block", "redirect", "flag"
	RedirectTo  string
}

// =====================================================
// DataNormalizer (PostToolHook)
// =====================================================

type DataNormalizer struct{}

var (
	unixTimestampPattern = regexp.MustCompile(`^\d{10}$`)
	brDatePattern        = regexp.MustCompile(`(\d{2}/\d{2}/\d{4}(?:\s+\d{2}:\d{2}(?::\d{2})?)?)`)
	isoPartialPattern    = regexp.MustCompile(`(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.\d+)?Z?`)
)

var statusMap = map[string]string{
	"200": "success", "404": "not_found", "500": "internal_error",
	"403": "forbidden", "401": "unauthorized",
	"1": "active", "0": "inactive", "-1": "suspended",
}

func (d *DataNormalizer) NormalizeTimestamp(value string) string {
	value = strings.TrimSpace(value)

	if unixTimestampPattern.MatchString(value) {
		ts, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return value
		}
		return time.Unix(ts, 0).UTC().Format(time.RFC3339)
	}

	if brDatePattern.MatchString(value) {
		dateStr := brDatePattern.FindStringSubmatch(value)[1]
		for _, layout := range []string{"02/01/2006 15:04:05", "02/01/2006 15:04", "02/01/2006"} {
			if t, err := time.Parse(layout, dateStr); err == nil {
				return t.UTC().Format(time.RFC3339)
			}
		}
	}

	if isoPartialPattern.MatchString(value) {
		return isoPartialPattern.FindStringSubmatch(value)[1] + "+00:00"
	}

	return value
}

func (d *DataNormalizer) NormalizeStatusCode(value string) string {
	if mapped, ok := statusMap[strings.TrimSpace(value)]; ok {
		return mapped
	}
	return value
}

func (d *DataNormalizer) NormalizeToolResult(toolName string, result map[string]string) map[string]string {
	normalized := make(map[string]string, len(result))
	dateHints := []string{"date", "time", "created", "updated", "timestamp", "at"}
	statusHints := []string{"status", "state", "code"}

	for key, value := range result {
		keyLower := strings.ToLower(key)
		switch {
		case containsAny(keyLower, dateHints):
			normalized[key] = d.NormalizeTimestamp(value)
		case containsAny(keyLower, statusHints):
			normalized[key] = d.NormalizeStatusCode(value)
		default:
			normalized[key] = value
		}
	}
	return normalized
}

func containsAny(s string, substrs []string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// =====================================================
// PolicyEnforcementHook (PreToolHook)
// =====================================================

type PolicyEnforcementHook struct {
	CompletedChecks map[string]bool
}

func NewPolicyEnforcementHook() *PolicyEnforcementHook {
	return &PolicyEnforcementHook{CompletedChecks: make(map[string]bool)}
}

func (h *PolicyEnforcementHook) RegisterCompletedCheck(checkName string, success bool) {
	h.CompletedChecks[checkName] = success
}

func (h *PolicyEnforcementHook) Intercept(toolName string, toolInput map[string]interface{}) *PolicyViolation {
	switch toolName {
	case "process_refund":
		if amount, ok := toolInput["amount"].(float64); ok && amount > 500 {
			return &PolicyViolation{
				RuleID:      "REFUND-001",
				Description: fmt.Sprintf("Reembolso de $%.2f excede o limite de $500.00 para processamento automatico.", amount),
				ToolName:    toolName,
				ToolInput:   toolInput,
				Action:      "redirect",
				RedirectTo:  "escalate_to_human",
			}
		}
	case "transfer_funds":
		isIntl, _ := toolInput["international"].(bool)
		dest, _ := toolInput["destination_country"].(string)
		if isIntl || (dest != "" && dest != "BR") {
			if !h.CompletedChecks["compliance_check"] {
				if dest == "" {
					dest = "pais nao especificado"
				}
				return &PolicyViolation{
					RuleID:      "TRANSFER-001",
					Description: fmt.Sprintf("Transferencia internacional para %s requer compliance_check previa.", dest),
					ToolName:    toolName,
					ToolInput:   toolInput,
					Action:      "block",
				}
			}
		}
	case "get_sensitive_data":
		if !h.CompletedChecks["verify_account"] {
			return &PolicyViolation{
				RuleID:      "DATA-001",
				Description: "Acesso a dados sensiveis requer verify_account previa.",
				ToolName:    toolName,
				ToolInput:   toolInput,
				Action:      "block",
			}
		}
	}
	return nil
}

// =====================================================
// AgentWithHooks — Integracao Completa
// =====================================================

type AgentWithHooks struct {
	client         *anthropic.Client
	policyHook     *PolicyEnforcementHook
	dataNormalizer *DataNormalizer
	tools          []anthropic.ToolUnionParam
}

func NewAgentWithHooks() *AgentWithHooks {
	client := anthropic.NewClient() // usa ANTHROPIC_API_KEY do env

	tools := []anthropic.ToolUnionParam{
		anthropic.ToolUnionParam{
			OfTool: &anthropic.ToolParam{
				Name:        "verify_account",
				Description: anthropic.String("Verifica identidade do titular da conta."),
				InputSchema: anthropic.ToolInputSchemaParam{
					Properties: map[string]interface{}{
						"customer_id": map[string]string{"type": "string"},
					},
					Required: []string{"customer_id"},
				},
			},
		},
		anthropic.ToolUnionParam{
			OfTool: &anthropic.ToolParam{
				Name:        "process_refund",
				Description: anthropic.String("Processa reembolso. Requer verificacao previa."),
				InputSchema: anthropic.ToolInputSchemaParam{
					Properties: map[string]interface{}{
						"customer_id": map[string]string{"type": "string"},
						"amount":      map[string]string{"type": "number"},
						"reason":      map[string]string{"type": "string"},
					},
					Required: []string{"customer_id", "amount", "reason"},
				},
			},
		},
		anthropic.ToolUnionParam{
			OfTool: &anthropic.ToolParam{
				Name:        "lookup_order",
				Description: anthropic.String("Busca detalhes de um pedido."),
				InputSchema: anthropic.ToolInputSchemaParam{
					Properties: map[string]interface{}{
						"order_id": map[string]string{"type": "string"},
					},
					Required: []string{"order_id"},
				},
			},
		},
		anthropic.ToolUnionParam{
			OfTool: &anthropic.ToolParam{
				Name:        "escalate_to_human",
				Description: anthropic.String("Escala caso para atendente humano."),
				InputSchema: anthropic.ToolInputSchemaParam{
					Properties: map[string]interface{}{
						"customer_id":        map[string]string{"type": "string"},
						"summary":            map[string]string{"type": "string"},
						"root_cause":         map[string]string{"type": "string"},
						"recommended_action": map[string]string{"type": "string"},
						"refund_amount":      map[string]string{"type": "number"},
					},
					Required: []string{"customer_id", "summary", "root_cause", "recommended_action"},
				},
			},
		},
	}

	return &AgentWithHooks{
		client:         client,
		policyHook:     NewPolicyEnforcementHook(),
		dataNormalizer: &DataNormalizer{},
		tools:          tools,
	}
}

// preToolHook executa ANTES de cada tool call.
// Retorna nil para permitir, ou um mapa de erro para bloquear.
func (a *AgentWithHooks) preToolHook(toolName string, toolInput map[string]interface{}) map[string]interface{} {
	violation := a.policyHook.Intercept(toolName, toolInput)
	if violation == nil {
		return nil
	}

	switch violation.Action {
	case "redirect":
		return map[string]interface{}{
			"is_error": true,
			"content":  fmt.Sprintf("[POLICY] %s Use %s para este caso.", violation.Description, violation.RedirectTo),
		}
	case "block":
		return map[string]interface{}{
			"is_error": true,
			"content":  fmt.Sprintf("[POLICY] %s Conclua o prerequisito antes de prosseguir.", violation.Description),
		}
	}
	return nil
}

// postToolHook executa APOS cada tool call. Normaliza dados antes do modelo processar.
func (a *AgentWithHooks) postToolHook(toolName string, result map[string]string) map[string]string {
	return a.dataNormalizer.NormalizeToolResult(toolName, result)
}

// simulateToolExecution simula execucao de tools (substituir por chamadas reais).
func (a *AgentWithHooks) simulateToolExecution(toolName string) map[string]string {
	simulations := map[string]map[string]string{
		"verify_account": {
			"verified":       "true",
			"customer_name":  "Ana Costa",
			"verified_at":    "1710345600",
			"account_status": "1",
		},
		"process_refund": {
			"success":      "true",
			"refund_id":    "REF-20240315-001",
			"processed_at": "15/03/2024 14:30",
			"status":       "200",
		},
		"lookup_order": {
			"order_id":   "ORD-456",
			"total":      "299.90",
			"created_at": "2024-03-01T10:00:00Z",
			"status":     "delivered",
		},
		"escalate_to_human": {
			"ticket_id":  "TKT-001",
			"created_at": "1710518400",
			"status":     "200",
		},
	}

	if result, ok := simulations[toolName]; ok {
		return result
	}
	return map[string]string{"error": "Tool nao encontrada"}
}

// Run executa o loop agentico com hooks.
func (a *AgentWithHooks) Run(userMessage string) {
	ctx := context.Background()

	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(
			anthropic.NewTextBlock(userMessage),
		),
	}

	systemPrompt := "Voce e um agente de suporte ao cliente. " +
		"Verifique a conta antes de processar reembolsos. " +
		"Se nao conseguir resolver, escale para humano com todas as informacoes necessarias."

	fmt.Printf("\nCliente: %s\n\n", userMessage)

	for {
		response, err := a.client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:     anthropic.ModelClaudeSonnet4_20250514,
			MaxTokens: 4096,
			System: []anthropic.TextBlockParam{
				{Text: systemPrompt},
			},
			Tools:    a.tools,
			Messages: messages,
		})
		if err != nil {
			fmt.Printf("Erro na API: %v\n", err)
			return
		}

		if response.StopReason == anthropic.MessageStopReasonEndTurn {
			for _, block := range response.Content {
				if block.Type == anthropic.ContentBlockTypeText {
					fmt.Printf("Agente: %s\n", block.Text)
				}
			}
			break
		}

		var toolResults []anthropic.ContentBlockParamUnion

		for _, block := range response.Content {
			if block.Type != anthropic.ContentBlockTypeToolUse {
				continue
			}

			toolName := block.Name
			toolInput := make(map[string]interface{})
			// block.Input e um json.RawMessage; decodificar conforme necessario
			// Para este exemplo, usamos uma conversao simplificada
			_ = block.Input

			// ===== PRE-TOOL HOOK =====
			blocked := a.preToolHook(toolName, toolInput)
			if blocked != nil {
				content, _ := blocked["content"].(string)
				fmt.Printf("  [PRE-HOOK] BLOQUEADO: %s\n", content)
				toolResults = append(toolResults,
					anthropic.NewToolResultBlock(block.ID, content, true),
				)
				continue
			}

			// Executar tool
			rawResult := a.simulateToolExecution(toolName)

			// ===== POST-TOOL HOOK =====
			normalizedResult := a.postToolHook(toolName, rawResult)

			fmt.Printf("  [TOOL] %s\n", toolName)
			fmt.Printf("    Raw:        %v\n", rawResult)
			fmt.Printf("    Normalized: %v\n", normalizedResult)

			// Registrar checks para prerequisitos
			if toolName == "verify_account" {
				a.policyHook.RegisterCompletedCheck(
					"verify_account",
					normalizedResult["verified"] == "true",
				)
			}

			toolResults = append(toolResults,
				anthropic.NewToolResultBlock(block.ID, fmt.Sprintf("%v", normalizedResult), false),
			)
		}

		messages = append(messages, anthropic.NewAssistantMessage(response.Content...))
		messages = append(messages, anthropic.NewUserMessage(toolResults...))
	}
}

// =====================================================
// Executar o agente
// =====================================================

func main() {
	// Teste 1: Reembolso normal (abaixo de $500)
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("TESTE 1: Reembolso normal ($49.90)")
	fmt.Println(strings.Repeat("=", 70))
	agent1 := NewAgentWithHooks()
	agent1.Run("Sou o cliente CUST-123. Quero reembolso de $49.90 do pedido #ORD-456. O produto veio errado.")

	// Teste 2: Reembolso acima do limite ($750)
	fmt.Println()
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("TESTE 2: Reembolso acima do limite ($750)")
	fmt.Println(strings.Repeat("=", 70))
	agent2 := NewAgentWithHooks()
	agent2.Run("Sou o cliente CUST-789. Preciso de reembolso de $750 do pedido #ORD-012. Produto chegou danificado.")
}
```

---

## Questoes de Simulado

### Questao 1

**Cenario**: Seu agente usa tres MCP tools diferentes que retornam datas em formatos variados (Unix timestamps, ISO 8601, formato local). O modelo frequentemente confunde datas ao sintetizar respostas. Qual abordagem resolve esse problema?

A) Adicionar instrucoes no system prompt: "Sempre converta datas para formato ISO 8601 antes de responder"

B) Implementar um PostToolUse hook que normaliza todos os timestamps para ISO 8601 antes do modelo processar

C) Atualizar as tool descriptions para pedir que cada tool retorne ISO 8601

D) Adicionar few-shot examples mostrando conversao de datas nos resultados

<details>
<summary>Resposta</summary>

**B) PostToolUse hook que normaliza timestamps.**

O modelo confunde datas — isso e um problema de dados inconsistentes que chega ao modelo. PostToolUse hooks interceptam resultados APOS a execucao e ANTES do modelo processar, garantindo normalizacao 100% deterministica. System prompt (A) e probabilistico — o modelo pode errar a conversao. Tool descriptions (C) controlam selecao de tool, nao formato de retorno. Few-shot (D) melhora consistency de formato de output, nao processamento de dados de input.

</details>

---

### Questao 2

**Cenario**: O agente ocasionalmente processa transferencias internacionais sem executar checks de compliance obrigatorios. A equipe reportou 3 violacoes regulatorias no ultimo mes. Qual abordagem e correta?

A) Adicionar instrucoes enfaticas no system prompt: "OBRIGATORIO: execute compliance_check antes de qualquer transferencia internacional"

B) Implementar um PreToolUse hook que bloqueia `transfer_funds` se `compliance_check` nao foi executada com sucesso

C) Criar few-shot examples mostrando a sequencia correta: compliance_check seguido de transfer_funds

D) Implementar um PostToolUse hook que verifica o resultado da transferencia e reverte se compliance nao foi feita

<details>
<summary>Resposta</summary>

**B) PreToolUse hook que bloqueia transfer_funds.**

Violacao regulatoria = consequencia legal. Uma unica falha pode gerar multa. Hooks sao determinisiticos (100%), prompts sao probabilisticos (A e C nao garantem). PostToolUse (D) age DEPOIS da execucao — a transferencia ja aconteceu, reverter e mais complexo e nao previne a violacao. PreToolUse bloqueia ANTES da execucao, prevenindo a violacao.

</details>

---

### Questao 3

**Cenario**: Voce quer garantir que o agente sempre inclua uma saudacao no inicio e uma despedida no final das respostas. Qual abordagem e mais apropriada?

A) Implementar um PostToolUse hook que adiciona saudacao e despedida

B) Implementar um PreToolUse hook que verifica se a resposta tera saudacao

C) Adicionar instrucoes no system prompt sobre tom, saudacao e despedida

D) Criar um hook que bloqueia respostas sem saudacao

<details>
<summary>Resposta</summary>

**C) Instrucoes no system prompt.**

Saudacao e despedida sao questoes de ESTILO, nao de seguranca ou financeiro. A regra de decisao: baixo risco = prompt-based guidance. Hooks (A, B, D) sao overkill para formatacao de resposta e adicionam complexidade desnecessaria. Alem disso, PostToolUse hooks (A) interceptam resultados de TOOLS, nao a resposta final do modelo.

</details>

---

### Questao 4

**Cenario**: Diferentes MCP tools retornam status codes em formatos variados: uma retorna `200`, outra retorna `"success"`, e uma terceira retorna `1`. O modelo precisa processar esses status de forma consistente. O que voce implementa?

A) Um routing classifier que direciona cada tool para um agente especializado

B) Instrucoes no system prompt mapeando cada formato para seu significado

C) Um PostToolUse hook que converte todos os status codes para strings descritivas padronizadas

D) Tool descriptions detalhadas explicando o formato de retorno de cada tool

<details>
<summary>Resposta</summary>

**C) PostToolUse hook que converte status codes.**

O problema e normalizacao de dados heterogeneos — exatamente o caso de uso de PostToolUse hooks. O hook converte `200` -> `"success"`, `1` -> `"active"` de forma deterministica antes do modelo ver. System prompt (B) e probabilistico — o modelo pode confundir codigos. Routing classifier (A) resolve routing, nao normalizacao. Tool descriptions (D) ajudam na selecao de tool, nao no processamento de resultados.

</details>

---

### Questao 5

**Cenario**: Voce precisa decidir entre hooks e prompts para quatro regras diferentes. Qual combinacao esta correta?

**Regras:**
1. Bloquear reembolsos acima de $1000
2. Responder em tom formal
3. Exigir verificacao de identidade antes de acessar dados de cartao
4. Incluir numero do caso em cada resposta

A) Hook para 1 e 3; Prompt para 2 e 4

B) Hook para 1, 2, 3 e 4

C) Prompt para 1, 2, 3 e 4

D) Hook para 1 e 2; Prompt para 3 e 4

<details>
<summary>Resposta</summary>

**A) Hook para 1 e 3; Prompt para 2 e 4.**

Aplicando a regra de decisao:
- Regra 1 (reembolso > $1000): consequencia financeira -> **HOOK**
- Regra 2 (tom formal): consequencia de estilo -> **PROMPT**
- Regra 3 (verificacao antes de dados de cartao): consequencia de seguranca/compliance (PCI-DSS) -> **HOOK**
- Regra 4 (numero do caso): consequencia de formatacao -> **PROMPT**

B esta errado porque usa hooks para estilo. C esta errado porque usa prompts para financeiro/seguranca. D esta errado porque usa hook para tom (baixo risco) e prompt para dados de cartao (alto risco).

</details>

---

## Checkpoint Feynman

Explique em uma frase:

> **PostToolUse hooks normalizam dados DEPOIS que a tool roda (limpam o que o modelo vai receber). PreToolUse hooks bloqueiam chamadas ANTES da tool rodar (impedem acoes proibidas). Use hooks quando uma unica falha causa perda financeira ou legal. Use prompts quando a falha e apenas inconveniente.**

Se voce consegue explicar isso para alguem que nunca viu o conceito e essa pessoa entende, voce dominou o Modulo 05.

---

## Resumo Visual

```
              HOOKS NO AGENT SDK
              ===================

   Modelo decide chamar tool
          |
          v
   +-------------------+
   | PRE-TOOL HOOK     |   Bloquear? Redirecionar?
   | (antes execucao)  |   Ex: refund > $500 -> bloqueia
   +-------------------+   Ex: sem compliance -> bloqueia
          |
          | permitido
          v
   +-------------------+
   | TOOL EXECUTA      |
   +-------------------+
          |
          v
   +-------------------+
   | POST-TOOL HOOK    |   Normalizar? Enriquecer?
   | (apos execucao)   |   Ex: Unix -> ISO 8601
   +-------------------+   Ex: "200" -> "success"
          |
          v
   Modelo recebe dados
   limpos e consistentes


   DECISAO: HOOK vs PROMPT
   ========================
   Perda financeira com 1 falha?  -> HOOK (100%)
   Risco legal com 1 falha?       -> HOOK (100%)
   Violacao de compliance?         -> HOOK (100%)
   Formatacao/estilo/tom?          -> PROMPT (~98%)
```
