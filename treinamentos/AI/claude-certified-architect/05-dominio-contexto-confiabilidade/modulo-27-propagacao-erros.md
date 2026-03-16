# Modulo 27 - Propagacao de Erros / Error Propagation

> **Task Statement 5.3** - Dominio 5: Context Management & Reliability (15% do exame)

---

## Pergunta Gatilho

Seu sistema multi-agente pesquisa 5 fontes em paralelo para gerar um relatorio financeiro. Um dos agentes falha ao acessar a API da bolsa de valores (timeout). O relatorio final e entregue ao usuario com 4 de 5 secoes preenchidas, sem nenhuma indicacao de que a secao de cotacoes esta faltando. O usuario toma decisoes de investimento baseado em dados incompletos. O que falhou na propagacao de erros?

---

## Analogia Feynman

Imagine uma equipe de jornalistas preparando uma edicao especial do jornal. Cinco reporters vao cobrir diferentes aspectos:

1. Reporter A pesquisa economia — **entrega a materia**
2. Reporter B pesquisa politica — **entrega a materia**
3. Reporter C pesquisa esportes — **nao consegue entrevistar o tecnico** (telefone desligado)
4. Reporter D pesquisa cultura — **entrega a materia**
5. Reporter E pesquisa tecnologia — **entrega a materia**

O editor tem tres opcoes ruins e uma boa:

- **Opcao ruim 1 (Supressao silenciosa):** Publicar o jornal sem a secao de esportes, como se nunca existisse. Leitor acha que nao tinha nada de esporte pra reportar.
- **Opcao ruim 2 (Matar o jornal):** "Nao conseguimos tudo, entao nao publica nada." Quatro materias boas sao desperdicadas.
- **Opcao BOA:** Publicar as 4 materias e colocar na secao de esportes: "Materia indisponivel — nao foi possivel contatar o tecnico. Atualizacao sera publicada amanha." O leitor sabe exatamente o que tem e o que falta.

---

## Teoria (30%)

### Contexto Estruturado de Erro

Quando um agente ou ferramenta falha, o erro deve ser propagado com **contexto suficiente** para que o proximo agente (ou o usuario final) tome decisoes informadas:

```python
@dataclass
class StructuredError:
    """Formato padrao para propagacao de erros em multi-agente."""
    failure_type: str        # "timeout", "auth_failure", "rate_limit", "parse_error"
    what_was_attempted: str  # "Consulta de cotacoes na API da B3"
    partial_results: dict    # Dados que FORAM obtidos antes da falha
    alternative_approaches: list  # Sugestoes de fallback
    timestamp: str
    agent_id: str

# Exemplo de erro bem estruturado
error = StructuredError(
    failure_type="timeout",
    what_was_attempted="Consulta de cotacoes em tempo real via API B3 (endpoint /quotes/realtime)",
    partial_results={
        "last_successful_quote": {"PETR4": 38.50, "timestamp": "2025-03-14T14:00:00Z"},
        "note": "Dados de 1 hora atras, podem estar desatualizados"
    },
    alternative_approaches=[
        "Usar cache local de cotacoes (ultima atualizacao: 1h atras)",
        "Consultar fonte alternativa (Yahoo Finance API)",
        "Aguardar e tentar novamente em 5 minutos"
    ],
    timestamp="2025-03-14T15:02:33Z",
    agent_id="quotes-agent-01"
)
```

### Versao em Go / Go Version

```go
package main

import "time"

// StructuredError e o formato padrao para propagacao de erros em multi-agente.
type StructuredError struct {
	FailureType            string            `json:"failure_type"`
	WhatWasAttempted       string            `json:"what_was_attempted"`
	PartialResults         map[string]any    `json:"partial_results"`
	AlternativeApproaches  []string          `json:"alternative_approaches"`
	Timestamp              time.Time         `json:"timestamp"`
	AgentID                string            `json:"agent_id"`
}

// Exemplo de erro bem estruturado
var exampleError = StructuredError{
	FailureType:      "timeout",
	WhatWasAttempted: "Consulta de cotacoes em tempo real via API B3 (endpoint /quotes/realtime)",
	PartialResults: map[string]any{
		"last_successful_quote": map[string]any{
			"PETR4": 38.50, "timestamp": "2025-03-14T14:00:00Z",
		},
		"note": "Dados de 1 hora atras, podem estar desatualizados",
	},
	AlternativeApproaches: []string{
		"Usar cache local de cotacoes (ultima atualizacao: 1h atras)",
		"Consultar fonte alternativa (Yahoo Finance API)",
		"Aguardar e tentar novamente em 5 minutos",
	},
	Timestamp: time.Date(2025, 3, 14, 15, 2, 33, 0, time.UTC),
	AgentID:   "quotes-agent-01",
}
```

**Os 4 campos criticos:**

| Campo | Por que e necessario |
|-------|---------------------|
| `failure_type` | O coordinator precisa saber SE pode fazer retry (timeout) vs SE deve escalar (auth_failure) |
| `what_was_attempted` | O coordinator precisa saber O QUE falhou para decidir o impacto |
| `partial_results` | Dados parciais podem ser suficientes ou uteis para a sintese |
| `alternative_approaches` | O agente que falhou e quem melhor sabe quais alternativas existem |

### Os DOIS Anti-Padroes de Propagacao de Erro

#### Anti-Padrao 1: Supressao Silenciosa

O agente falha e retorna resultado vazio como se fosse sucesso:

```python
# ERRADO: Supressao silenciosa
def fetch_stock_quotes(symbols: list) -> dict:
    try:
        return api.get_quotes(symbols)
    except TimeoutError:
        return {}  # Retorna dict vazio — parece que nao ha cotacoes

# O coordinator recebe {} e NAO sabe se:
# - Nao existem cotacoes (resultado valido vazio)
# - A API falhou (erro que precisa de tratamento)
# - Os dados existem mas nao foram obtidos (lacuna no relatorio)
```

### Versao em Go / Go Version

```go
// ERRADO: Supressao silenciosa
func fetchStockQuotesWrong(symbols []string) (map[string]float64, error) {
	quotes, err := api.GetQuotes(symbols)
	if err != nil {
		return map[string]float64{}, nil // Retorna map vazio — parece que nao ha cotacoes
	}
	return quotes, nil
}

// CORRETO: Propagar erro com contexto
func fetchStockQuotesCorrect(symbols []string) (map[string]float64, *StructuredError) {
	quotes, err := api.GetQuotes(symbols)
	if err != nil {
		return nil, &StructuredError{
			FailureType:      "timeout",
			WhatWasAttempted: "Consulta de cotacoes via API B3",
			PartialResults:   nil,
			AlternativeApproaches: []string{"Usar cache local", "Fonte alternativa"},
		}
	}
	return quotes, nil
}
```

**Por que e perigoso:** O coordinator trata `{}` como "nenhuma cotacao disponivel" e gera o relatorio sem a secao de mercado financeiro. O usuario nao sabe que os dados existem mas nao foram obtidos.

#### Anti-Padrao 2: Terminacao do Workflow

O pipeline inteiro e abortado porque um componente falhou:

```python
# ERRADO: Matar o pipeline
def generate_report(sections: list) -> str:
    results = []
    for section in sections:
        result = fetch_section_data(section)
        if result.get("error"):
            raise Exception(f"Falha em {section}, abortando relatorio")
            # Descarta TUDO porque UMA secao falhou
        results.append(result)
    return compile_report(results)
```

**Por que e perigoso:** 4 de 5 secoes foram obtidas com sucesso. Descartar tudo e desperdicar trabalho e tempo. O usuario prefere um relatorio com 4 secoes + nota sobre a 5a faltante do que nenhum relatorio.

### Access Failure vs Valid Empty Result

Este conceito aparece no Dominio 2 (tool design), mas aqui o foco e na **propagacao entre agentes** em sistema multi-agente:

```python
# Cenario: Agente de pesquisa busca artigos sobre um topico raro

# Resultado 1: Access failure — a API nao respondeu
{
    "status": "error",
    "failure_type": "timeout",
    "data": None,
    "message": "API de artigos nao respondeu em 30s"
}
# Acao do coordinator: retry, fonte alternativa, ou anotar lacuna

# Resultado 2: Valid empty result — nao existem artigos
{
    "status": "success",
    "data": [],
    "message": "Busca retornou 0 resultados para o topico"
}
# Acao do coordinator: incluir no relatorio "nenhum artigo encontrado"
```

**A diferenca critica para multi-agente:** Quando um subagente retorna resultado vazio ao coordinator, o coordinator PRECISA saber se e "nao encontrou" (dado confiavel) ou "nao conseguiu buscar" (lacuna que precisa ser anotada). Sem essa distincao, o relatorio final mistura "nao existe" com "nao foi verificado".

### Coverage Annotations

Quando o coordinator sintetiza resultados de multiplos subagentes, deve anotar explicitamente quais areas tem cobertura completa, parcial ou nenhuma:

```python
def synthesize_report(agent_results: dict) -> dict:
    """
    Sintetiza resultados de multiplos agentes em relatorio final.
    Inclui anotacoes de cobertura.
    """
    report = {
        "content": {},
        "coverage": {
            "complete": [],
            "partial": [],
            "missing": []
        },
        "methodology_notes": []
    }

    for agent_id, result in agent_results.items():
        if result["status"] == "success":
            report["content"][agent_id] = result["data"]
            report["coverage"]["complete"].append({
                "section": agent_id,
                "source": result.get("source"),
                "data_date": result.get("data_date")
            })

        elif result["status"] == "partial":
            report["content"][agent_id] = result["data"]
            report["coverage"]["partial"].append({
                "section": agent_id,
                "what_is_covered": result.get("covered_fields"),
                "what_is_missing": result.get("missing_fields"),
                "reason": result.get("failure_reason")
            })

        elif result["status"] == "error":
            report["coverage"]["missing"].append({
                "section": agent_id,
                "reason": result.get("failure_reason"),
                "alternatives_attempted": result.get("alternatives_attempted"),
                "impact": result.get("impact_assessment")
            })
            report["methodology_notes"].append(
                f"Secao '{agent_id}' indisponivel: {result.get('failure_reason')}. "
                f"Alternativas tentadas: {result.get('alternatives_attempted')}."
            )

    return report
```

**Exemplo de saida:**

```json
{
  "content": {
    "economia": {"pib": "11.2T", "inflacao": "4.2%"},
    "politica": {"aprovacao": "45%", "reformas": ["tributaria", "administrativa"]},
    "cultura": {"eventos": 12, "bilheteria": "R$2.3B"}
  },
  "coverage": {
    "complete": ["economia", "politica", "cultura"],
    "partial": [],
    "missing": [{
      "section": "mercado_financeiro",
      "reason": "API B3 timeout apos 3 tentativas",
      "alternatives_attempted": ["cache local (desatualizado em 2h)"],
      "impact": "Cotacoes em tempo real indisponiveis. Dados de 2h atras disponiveis como fallback."
    }]
  },
  "methodology_notes": [
    "Secao 'mercado_financeiro' indisponivel: API B3 timeout apos 3 tentativas. Alternativas tentadas: cache local (desatualizado em 2h)."
  ]
}
```

O usuario ve o relatorio E sabe exatamente o que esta faltando e por que.

---

## Armadilhas do Exame

### Armadilha 1: "Retorne {} quando a ferramenta falha"

Se a questao descreve um agente que retorna dict vazio em caso de erro, e uma opcao diz "retornar resultado vazio e apropriado para nao interromper o workflow", essa opcao esta **ERRADA**. Resultado vazio sem indicador de erro e supressao silenciosa.

### Armadilha 2: "Aborte o pipeline se qualquer agente falhar"

Se a questao oferece "lancar excecao e abortar todo o relatorio quando um agente falha", essa opcao esta **ERRADA** (a menos que o componente falhado seja absolutamente critico e nenhum dos outros resultados tenha valor sem ele — cenario raro).

### Armadilha 3: "O resultado esta vazio, entao nao ha dados"

Se a questao descreve um agente que retornou `[]` e a opcao e "incluir no relatorio que nao existem dados sobre o topico", verifique se o resultado foi `status: success` ou `status: error`. Vazio com sucesso = nao existe. Vazio com erro = nao foi verificado. A resposta correta distingue os dois.

---

## Lab Pratico (70%)

### Lab 1: Implementando Propagacao de Erros em Multi-Agente

**Objetivo:** Construir um sistema que propaga erros corretamente e gera relatorios com anotacoes de cobertura.

```python
import json
from dataclasses import dataclass, field
from typing import Optional, List
from enum import Enum
import random

class ResultStatus(Enum):
    SUCCESS = "success"
    PARTIAL = "partial"
    ERROR = "error"

@dataclass
class AgentResult:
    """Resultado padronizado de um subagente."""
    agent_id: str
    status: ResultStatus
    data: Optional[dict] = None
    failure_type: Optional[str] = None
    failure_reason: Optional[str] = None
    partial_fields_covered: Optional[list] = None
    partial_fields_missing: Optional[list] = None
    alternatives_attempted: Optional[list] = None
    alternative_data: Optional[dict] = None

def simulate_research_agent(agent_id: str, topic: str) -> AgentResult:
    """
    Simula um agente de pesquisa com falhas aleatorias.
    Em producao, cada agente faria chamadas reais a APIs.
    """
    # Simula diferentes tipos de resultado
    outcome = random.choice(["success", "success", "success", "partial", "error"])

    if outcome == "success":
        return AgentResult(
            agent_id=agent_id,
            status=ResultStatus.SUCCESS,
            data={
                "summary": f"Dados completos sobre {topic}",
                "metrics": {"value_1": random.randint(100, 999),
                           "value_2": round(random.uniform(1, 100), 2)},
                "source": f"api.{topic.replace(' ', '')}.com",
                "data_date": "2025-03-15"
            }
        )
    elif outcome == "partial":
        return AgentResult(
            agent_id=agent_id,
            status=ResultStatus.PARTIAL,
            data={
                "summary": f"Dados parciais sobre {topic}",
                "metrics": {"value_1": random.randint(100, 999)},
            },
            partial_fields_covered=["value_1"],
            partial_fields_missing=["value_2"],
            failure_reason=f"API retornou dados incompletos para {topic}"
        )
    else:
        return AgentResult(
            agent_id=agent_id,
            status=ResultStatus.ERROR,
            failure_type="timeout",
            failure_reason=f"API de {topic} nao respondeu em 30s",
            alternatives_attempted=[
                f"Cache local de {topic} (2h desatualizado)",
                f"Fonte secundaria: backup-api.{topic.replace(' ', '')}.com"
            ],
            alternative_data={
                "summary": f"Dados de cache (2h atras) sobre {topic}",
                "metrics": {"value_1": random.randint(100, 999)},
                "stale": True,
                "cache_age_hours": 2
            }
        )

class ReportCoordinator:
    """
    Coordinator que sintetiza resultados de multiplos agentes.

    EXERCICIO: Implemente os metodos marcados com TODO.
    """

    def __init__(self, sections: List[dict]):
        """
        Args:
            sections: Lista de {"agent_id": str, "topic": str}
        """
        self.sections = sections
        self.results: List[AgentResult] = []

    def run_agents(self):
        """Executa todos os agentes (em producao, seria paralelo)."""
        for section in self.sections:
            result = simulate_research_agent(section["agent_id"], section["topic"])
            self.results.append(result)
            print(f"[{result.agent_id}] Status: {result.status.value}")

    def synthesize(self) -> dict:
        """
        TODO: Implemente a sintese de resultados com:
        1. Conteudo de agentes com sucesso
        2. Conteudo parcial com anotacao do que falta
        3. Secoes faltantes com motivo e dados alternativos (se disponiveis)
        4. Coverage annotations
        5. Methodology notes

        REGRAS:
        - Nunca suprimir erros silenciosamente
        - Nunca abortar por falha de um agente
        - Distinguir "nao existe" de "nao foi possivel verificar"
        - Se ha dados alternativos (cache), incluir com flag de stale
        """
        report = {
            "content": {},
            "coverage": {"complete": [], "partial": [], "missing": []},
            "methodology_notes": [],
            "generated_at": "2025-03-15T10:00:00Z"
        }

        for result in self.results:
            # TODO: Implemente a logica para cada status
            pass

        return report

    def render_for_user(self, report: dict) -> str:
        """
        TODO: Renderize o relatorio em texto legivel.
        Inclua uma secao de "Notas de Cobertura" no final
        listando o que esta completo, parcial e faltando.
        """
        pass


# Teste
coordinator = ReportCoordinator([
    {"agent_id": "economia", "topic": "economia brasileira"},
    {"agent_id": "mercado", "topic": "mercado financeiro"},
    {"agent_id": "politica", "topic": "cenario politico"},
    {"agent_id": "tecnologia", "topic": "setor de tecnologia"},
    {"agent_id": "energia", "topic": "setor energetico"},
])

coordinator.run_agents()
report = coordinator.synthesize()
print("\n=== RELATORIO ===")
print(json.dumps(report, indent=2, ensure_ascii=False))
print("\n=== VERSAO USUARIO ===")
print(coordinator.render_for_user(report))
```

### Versao em Go / Go Version

```go
package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
)

// ResultStatus indica o status do resultado de um agente.
type ResultStatus string

const (
	StatusSuccess ResultStatus = "success"
	StatusPartial ResultStatus = "partial"
	StatusError   ResultStatus = "error"
)

// AgentResult e o resultado padronizado de um subagente.
type AgentResult struct {
	AgentID               string       `json:"agent_id"`
	Status                ResultStatus `json:"status"`
	Data                  map[string]any `json:"data,omitempty"`
	FailureType           string       `json:"failure_type,omitempty"`
	FailureReason         string       `json:"failure_reason,omitempty"`
	PartialFieldsCovered  []string     `json:"partial_fields_covered,omitempty"`
	PartialFieldsMissing  []string     `json:"partial_fields_missing,omitempty"`
	AlternativesAttempted []string     `json:"alternatives_attempted,omitempty"`
	AlternativeData       map[string]any `json:"alternative_data,omitempty"`
}

func simulateResearchAgent(agentID, topic string) AgentResult {
	outcomes := []ResultStatus{StatusSuccess, StatusSuccess, StatusSuccess, StatusPartial, StatusError}
	outcome := outcomes[rand.Intn(len(outcomes))]

	switch outcome {
	case StatusSuccess:
		return AgentResult{
			AgentID: agentID,
			Status:  StatusSuccess,
			Data: map[string]any{
				"summary": fmt.Sprintf("Dados completos sobre %s", topic),
				"metrics": map[string]any{
					"value_1": rand.Intn(900) + 100,
					"value_2": float64(rand.Intn(10000)) / 100.0,
				},
			},
		}
	case StatusPartial:
		return AgentResult{
			AgentID:              agentID,
			Status:               StatusPartial,
			Data:                 map[string]any{"summary": fmt.Sprintf("Dados parciais sobre %s", topic)},
			PartialFieldsCovered: []string{"value_1"},
			PartialFieldsMissing: []string{"value_2"},
			FailureReason:        fmt.Sprintf("API retornou dados incompletos para %s", topic),
		}
	default:
		return AgentResult{
			AgentID:       agentID,
			Status:        StatusError,
			FailureType:   "timeout",
			FailureReason: fmt.Sprintf("API de %s nao respondeu em 30s", topic),
			AlternativesAttempted: []string{
				fmt.Sprintf("Cache local de %s (2h desatualizado)", topic),
			},
		}
	}
}

// ReportCoordinator sintetiza resultados de multiplos agentes.
type ReportCoordinator struct {
	Sections []Section
	Results  []AgentResult
}

type Section struct {
	AgentID string
	Topic   string
}

func (rc *ReportCoordinator) RunAgents() {
	for _, s := range rc.Sections {
		result := simulateResearchAgent(s.AgentID, s.Topic)
		rc.Results = append(rc.Results, result)
		fmt.Printf("[%s] Status: %s\n", result.AgentID, result.Status)
	}
}

// Synthesize sintetiza resultados com coverage annotations.
// EXERCICIO: Implemente a logica para cada status.
func (rc *ReportCoordinator) Synthesize() map[string]any {
	report := map[string]any{
		"content":          map[string]any{},
		"coverage":         map[string]any{"complete": []any{}, "partial": []any{}, "missing": []any{}},
		"methodology_notes": []string{},
	}

	for _, result := range rc.Results {
		content := report["content"].(map[string]any)
		coverage := report["coverage"].(map[string]any)
		notes := report["methodology_notes"].([]string)

		switch result.Status {
		case StatusSuccess:
			content[result.AgentID] = result.Data
			coverage["complete"] = append(coverage["complete"].([]any), result.AgentID)
		case StatusPartial:
			content[result.AgentID] = result.Data
			coverage["partial"] = append(coverage["partial"].([]any), map[string]any{
				"section": result.AgentID,
				"missing": result.PartialFieldsMissing,
			})
		case StatusError:
			coverage["missing"] = append(coverage["missing"].([]any), map[string]any{
				"section": result.AgentID,
				"reason":  result.FailureReason,
			})
			report["methodology_notes"] = append(notes, fmt.Sprintf(
				"Secao '%s' indisponivel: %s", result.AgentID, result.FailureReason))
		}
	}
	return report
}

func main() {
	coordinator := &ReportCoordinator{
		Sections: []Section{
			{"economia", "economia brasileira"},
			{"mercado", "mercado financeiro"},
			{"politica", "cenario politico"},
		},
	}
	coordinator.RunAgents()
	report := coordinator.Synthesize()
	data, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println(string(data))
}
```

**Passo 1:** Implemente `synthesize()` com tratamento dos 3 status.

**Passo 2:** Implemente `render_for_user()` com secao de notas de cobertura.

**Passo 3:** Execute 5 vezes e observe como o relatorio se adapta a diferentes combinacoes de sucesso/falha.

---

### Lab 2: Distinguindo Access Failure de Valid Empty

**Objetivo:** Implementar um wrapper de ferramenta que distingue os dois cenarios.

```python
from dataclasses import dataclass
from typing import Optional, Any

@dataclass
class ToolResponse:
    """Resposta padronizada de ferramenta que distingue erro de vazio."""
    success: bool
    data: Any
    is_empty: bool  # True quando sucesso + dados vazios
    error: Optional[dict] = None

    @classmethod
    def ok(cls, data: Any) -> "ToolResponse":
        """Retorno com sucesso."""
        return cls(success=True, data=data, is_empty=(data is None or data == [] or data == {}))

    @classmethod
    def fail(cls, failure_type: str, message: str,
             partial_data: Any = None) -> "ToolResponse":
        """Retorno com falha."""
        return cls(
            success=False,
            data=partial_data,
            is_empty=False,
            error={"type": failure_type, "message": message}
        )


def search_articles(topic: str, simulate_failure: bool = False) -> ToolResponse:
    """
    Busca artigos sobre um topico.

    EXERCICIO: Use esta funcao para entender a diferenca entre
    access failure e valid empty.
    """
    if simulate_failure:
        return ToolResponse.fail(
            failure_type="timeout",
            message="API de artigos nao respondeu em 30s"
        )

    # Simula busca
    if topic == "quantum_blockchain_ai_fusion":
        return ToolResponse.ok([])  # Topico tao nicho que nao ha artigos
    else:
        return ToolResponse.ok([
            {"title": f"Artigo sobre {topic}", "source": "arxiv"}
        ])


# EXERCICIO: Para cada cenario, indique a acao correta do coordinator

# Cenario 1: search retorna ok([])
result1 = search_articles("quantum_blockchain_ai_fusion")
# O que o coordinator deve fazer?
# A) Anotar "nenhum artigo encontrado" no relatorio
# B) Tentar fonte alternativa
# C) Marcar como lacuna

# Cenario 2: search retorna fail(timeout)
result2 = search_articles("economia", simulate_failure=True)
# O que o coordinator deve fazer?
# A) Anotar "nenhum artigo encontrado" no relatorio
# B) Tentar fonte alternativa ou retry
# C) Ignorar e seguir

# Cenario 3: Como o coordinator distingue os dois?
# Escreva a logica de decisao:
def coordinator_decision(result: ToolResponse, section_name: str) -> dict:
    """
    TODO: Implemente a logica que retorna a acao correta baseada
    no status do ToolResponse.
    """
    pass
```

### Versao em Go / Go Version

```go
package main

import "fmt"

// ToolResponse distingue erro de vazio.
type ToolResponse struct {
	Success bool       `json:"success"`
	Data    any        `json:"data"`
	IsEmpty bool       `json:"is_empty"`
	Error   *ToolError `json:"error,omitempty"`
}

type ToolError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func ToolResponseOK(data any) ToolResponse {
	isEmpty := data == nil
	if arr, ok := data.([]any); ok {
		isEmpty = len(arr) == 0
	}
	return ToolResponse{Success: true, Data: data, IsEmpty: isEmpty}
}

func ToolResponseFail(failureType, message string) ToolResponse {
	return ToolResponse{
		Success: false,
		Data:    nil,
		IsEmpty: false,
		Error:   &ToolError{Type: failureType, Message: message},
	}
}

func searchArticles(topic string, simulateFailure bool) ToolResponse {
	if simulateFailure {
		return ToolResponseFail("timeout", "API de artigos nao respondeu em 30s")
	}
	if topic == "quantum_blockchain_ai_fusion" {
		return ToolResponseOK([]any{}) // Topico nicho, nao ha artigos
	}
	return ToolResponseOK([]any{map[string]string{"title": "Artigo sobre " + topic}})
}

// CoordinatorDecision decide acao baseada no ToolResponse.
func CoordinatorDecision(result ToolResponse, sectionName string) map[string]string {
	if result.Success && result.IsEmpty {
		return map[string]string{
			"action":  "report_empty",
			"message": fmt.Sprintf("Pesquisa realizada para '%s', nenhum resultado encontrado.", sectionName),
		}
	}
	if !result.Success {
		return map[string]string{
			"action":  "retry_or_annotate",
			"message": fmt.Sprintf("Falha ao buscar '%s': %s. Tentar alternativa.", sectionName, result.Error.Message),
		}
	}
	return map[string]string{
		"action":  "include",
		"message": fmt.Sprintf("Dados de '%s' obtidos com sucesso.", sectionName),
	}
}
```

---

### Lab 3: Cobertura de Erro em Pipeline Sequencial

**Objetivo:** Quando erros acontecem em pipelines sequenciais (nao paralelos), a propagacao e diferente.

```python
def sequential_pipeline():
    """
    Pipeline onde cada etapa depende da anterior:
    1. Buscar dados brutos
    2. Limpar/normalizar dados
    3. Analisar dados
    4. Gerar visualizacoes
    5. Compilar relatorio

    Se etapa 2 falha, etapas 3-5 nao podem executar.
    Mas a etapa 1 COMPLETOU com sucesso.

    EXERCICIO: Implemente tratamento que:
    - Preserva resultados das etapas completas
    - Anota onde o pipeline parou e por que
    - Sugere acoes (retry etapa 2, pular para etapa 3 com dados brutos, etc.)
    - NAO descarta tudo so porque uma etapa falhou
    """

    pipeline_state = {
        "completed_stages": [],
        "failed_stage": None,
        "stage_results": {},
        "recovery_options": []
    }

    # Etapa 1: Buscar dados
    try:
        raw_data = {"values": [100, 200, 300], "source": "api_v2"}
        pipeline_state["completed_stages"].append("fetch")
        pipeline_state["stage_results"]["fetch"] = raw_data
    except Exception as e:
        pipeline_state["failed_stage"] = {"stage": "fetch", "error": str(e)}
        # Se fetch falha, nada mais pode ser feito
        return pipeline_state

    # Etapa 2: Limpar dados (SIMULAR FALHA)
    try:
        raise ValueError("Formato de data invalido na coluna 'timestamp'")
    except Exception as e:
        pipeline_state["failed_stage"] = {"stage": "clean", "error": str(e)}
        pipeline_state["recovery_options"] = [
            "Retry com parser de data alternativo",
            "Pular limpeza e usar dados brutos (risco de inconsistencia)",
            "Solicitar dados com formato correto ao fornecedor"
        ]
        # NAO retornar aqui sem preservar o que ja foi feito!

    # TODO: O que o pipeline deve retornar?
    # Como o usuario/coordinator sabe o que funcionou e o que nao?
    return pipeline_state

# Execute e analise o resultado
result = sequential_pipeline()
print(json.dumps(result, indent=2, ensure_ascii=False))

# PERGUNTA: Se voce fosse o coordinator, o que faria com este resultado?
```

---

## Questoes de Simulado

### Questao 1

Um sistema multi-agente coleta dados de 5 fontes para um relatorio. O agente de "mercado financeiro" falha com timeout. O coordinator recebe `{}` como resultado desse agente. Qual e o problema com esse design?

A) O dict vazio e eficiente e permite que o coordinator gere o relatorio sem interromper o pipeline.

B) O coordinator nao consegue distinguir entre "nao existem dados de mercado" (resultado valido) e "a API falhou" (erro que precisa de tratamento), pois ambos resultam em dados vazios.

C) O dict vazio causa erro de parsing no coordinator porque campos obrigatorios estao faltando.

D) O timeout deveria ter sido tratado pelo agente internamente, sem propagar nada para o coordinator.

<details>
<summary>Resposta</summary>

**B)** O coordinator nao consegue distinguir entre resultado valido vazio e falha de acesso. Isso e supressao silenciosa — o erro mais perigoso em propagacao multi-agente.

**Por que as outras estao erradas:**
- **A)** "Eficiente" nao e o criterio — o criterio e corretude. Um relatorio que omite dados silenciosamente e pior que um relatorio que explicita suas lacunas.
- **C)** O problema nao e tecnico (parsing), e semantico (significado). O coordinator pode processar `{}` sem erro, mas tira a conclusao errada.
- **D)** O agente pode tentar retry internamente, mas se falhar, DEVE propagar o erro com contexto. Esconder falhas internamente e exatamente a supressao silenciosa.

</details>

---

### Questao 2

Qual e a abordagem correta quando um subagente falha em um sistema multi-agente que gera relatorios?

A) Abortar todo o relatorio e pedir ao usuario para tentar novamente mais tarde, garantindo que so relatorios completos sejam entregues.

B) Entregar o relatorio com as secoes disponiveis e incluir anotacoes de cobertura indicando quais secoes estao faltando, por que falharam e quais alternativas foram tentadas.

C) Substituir silenciosamente a secao faltante com dados genericos de um template pre-definido para manter a completude do relatorio.

D) Reexecutar automaticamente todo o pipeline ate que todos os agentes retornem sucesso, com limite de 10 tentativas.

<details>
<summary>Resposta</summary>

**B)** Entregar com anotacoes de cobertura. O usuario recebe valor das secoes completas E sabe exatamente o que falta.

**Por que as outras estao erradas:**
- **A)** Abortar descarta trabalho valido de 4 agentes. O usuario perde tudo por causa de 1 falha. Este e o anti-padrao de terminacao de workflow.
- **C)** Dados genericos de template sao enganosos — o usuario acha que sao dados reais. Pior que omitir e incluir dados falsos.
- **D)** Reexecutar TODO o pipeline e desperdicar recursos dos 4 agentes que ja tiveram sucesso. Retry deveria ser apenas para o agente falhado, e com limite razoavel.

</details>

---

### Questao 3

Um agente de pesquisa busca artigos sobre "computacao quantica aplicada a logistica" e retorna uma lista vazia `[]` com `status: "success"`. O coordinator deve:

A) Marcar como lacuna no relatorio e tentar fontes alternativas, pois a lista vazia provavelmente indica falha de busca.

B) Incluir no relatorio que nao foram encontrados artigos sobre esse topico especifico, pois o status de sucesso indica que a busca foi executada corretamente e o resultado vazio e valido.

C) Omitir a secao do relatorio, pois nao ha dados para apresentar.

D) Pedir ao modelo para gerar um resumo baseado em conhecimento geral sobre o topico, compensando a falta de artigos.

<details>
<summary>Resposta</summary>

**B)** Status de sucesso + resultado vazio = busca executada corretamente, resultado valido. O topico pode ser muito nicho para ter artigos publicados.

**Por que as outras estao erradas:**
- **A)** O status e "success" — a busca funcionou. Tratar sucesso como falha ignora a distincao entre access failure e valid empty.
- **C)** Omitir sem explicacao e supressao silenciosa. O usuario nao sabe se o topico foi pesquisado ou nao. Melhor: "Pesquisa realizada, nenhum artigo encontrado."
- **D)** Gerar conteudo com "conhecimento geral" sem fontes e fabricacao. O relatorio deve reportar o que foi encontrado (nada, neste caso), nao inventar.

</details>

---

## Checkpoint Feynman

Antes de avancar, responda SEM consultar o material:

1. **Quais sao os 4 campos criticos de um erro estruturado?** Explique por que cada um e necessario para o coordinator tomar decisoes.

2. **Descreva os 2 anti-padroes de propagacao de erro** com um exemplo pratico de cada. Qual e o dano de cada um?

3. **Qual a diferenca entre access failure e valid empty result?** De um exemplo de cada e explique como o coordinator deve tratar diferentemente.

4. **O que sao coverage annotations?** Por que o relatorio final deve incluir informacoes sobre o que NAO foi coberto?

5. **Use a analogia dos jornalistas** para explicar a um gerente de produto por que o sistema nao deve abortar todo o relatorio quando uma fonte falha.

<details>
<summary>Gabarito resumido</summary>

1. (1) failure_type — coordinator decide se retry (timeout) ou escalar (auth). (2) what_was_attempted — impacto da falha. (3) partial_results — dados uteis mesmo com falha. (4) alternative_approaches — agente que falhou sugere fallbacks.

2. (1) Supressao silenciosa: retorna {} em vez de erro. Dano: usuario acha que dados nao existem quando na verdade nao foram obtidos. (2) Terminacao de workflow: aborta tudo por falha de 1 componente. Dano: 4 de 5 resultados validos sao desperdicados.

3. Access failure: API nao respondeu (timeout). Acao: retry ou fonte alternativa. Valid empty: API respondeu, resultado = []. Acao: reportar "nao encontrado". Confundir os dois = reportar "nao existe" quando na verdade "nao foi verificado".

4. Anotacoes no relatorio indicando quais secoes estao completas, parciais ou faltando, com motivos. Necessario porque o usuario precisa saber a confiabilidade de cada parte do relatorio para tomar decisoes informadas.

5. Quatro reporters entregaram materias excelentes. O quinto nao conseguiu entrevistar alguem. O editor nao joga fora o jornal inteiro — publica as 4 materias e coloca uma nota na 5a secao. O leitor recebe valor e sabe o que falta.

</details>
