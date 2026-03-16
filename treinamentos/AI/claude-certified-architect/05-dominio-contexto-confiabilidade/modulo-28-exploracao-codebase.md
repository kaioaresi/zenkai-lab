# Modulo 28 - Exploracao de Codebase / Codebase Exploration

> **Task Statement 5.4** - Dominio 5: Context Management & Reliability (15% do exame)

---

## Pergunta Gatilho

Voce esta usando Claude Code para refatorar um sistema legado com 200+ arquivos. Nas primeiras 30 mensagens, Claude referencia classes especificas com nomes exatos e numeros de linha. Na mensagem 60, voce pede para ajustar a classe `PaymentProcessor` e Claude responde: "baseado nos padroes tipicos desse tipo de sistema, a classe de processamento de pagamentos provavelmente usa o padrao Strategy...". Claude parou de citar codigo real e comecou a alucinar padroes genericos. O que aconteceu?

---

## Analogia Feynman

Imagine um detetive investigando um caso complexo com centenas de evidencias. No comeco, ele examina cada evidencia cuidadosamente e anota tudo em seu caderno. Depois de semanas, seu caderno esta cheio — ele nao tem mais espaco para anotar. Em vez de reler as anotacoes antigas, ele comeca a trabalhar "de memoria", dizendo coisas como "eu lembro que tinha uma impressao digital em alguma evidencia...".

Tres solucoes:

1. **Quadro de investigacao** (scratchpad file): Escreve as conclusoes importantes num quadro na parede — mesmo que o caderno esteja cheio, o quadro tem as informacoes-chave.

2. **Equipe de detetives** (subagent delegation): Designa assistentes para investigar aspectos especificos. Cada um tem seu proprio caderno limpo e focado.

3. **Resumo executivo** (/compact): Ao inves de manter todas as anotacoes, cria um resumo estruturado e comeca um novo caderno com esse resumo como referencia.

---

## Teoria (30%)

### O Problema: Degradacao de Contexto em Sessoes Longas

Claude Code opera com uma janela de contexto finita. Em sessoes longas de exploracao de codebase, o historico acumula:

- Conteudo de arquivos lidos (cada `Read` de um arquivo grande consome milhares de tokens)
- Resultados de `Grep` e `Glob` (listagens de arquivos, trechos de codigo)
- Respostas anteriores do modelo com analises detalhadas
- Tool calls e results intermediarios

Quando o contexto atinge a capacidade, o sistema precisa descartar informacoes antigas. O resultado visivel e:

```
INICIO DA SESSAO (contexto fresco):
"A classe PaymentProcessor no arquivo src/payments/processor.py,
linha 47, usa o metodo validate_card() que chama o servico externo
via PaymentGateway.charge() na linha 112."

DEPOIS DE 50+ INTERACOES (contexto degradado):
"Baseado nos padroes tipicos de sistemas de pagamento, a classe
de processamento provavelmente implementa validacao de cartao
usando um gateway externo."
```

A segunda resposta soa plausivel mas **nao referencia codigo real** — e baseada em conhecimento geral do modelo, nao no codebase especifico.

### Sinais de Degradacao de Contexto

| Sinal | Exemplo | Indicacao |
|-------|---------|-----------|
| Linguagem generica | "tipicamente", "provavelmente", "padrao comum" | Modelo nao tem os dados no contexto |
| Ausencia de caminhos de arquivo | "a classe de pagamento" vs "src/payments/processor.py" | Detalhes especificos foram perdidos |
| Ausencia de numeros de linha | "na funcao de validacao" vs "validate_card() na linha 47" | Contexto granular foi descartado |
| Repeticao de leitura | Modelo pede para ler arquivo que ja leu antes | Conteudo anterior saiu do contexto |
| Contradicoes com informacoes anteriores | Referencia a nomes de classes que nao existem | Modelo esta "preenchendo lacunas" com conhecimento geral |

### Mitigacao 1: Scratchpad Files (Escrever Descobertas em Arquivo)

A tecnica mais eficaz para sessoes longas de exploracao:

```
# O modelo escreve suas descobertas num arquivo de scratchpad
# Esse arquivo persiste no disco — nao depende do contexto da conversa

# Exemplo de comando no Claude Code:
> Explore o modulo de pagamentos e escreva suas descobertas em SCRATCH.md

# Claude le os arquivos, analisa, e escreve:
```

```markdown
# SCRATCH.md - Descobertas do Modulo de Pagamentos

## Arquitetura
- Entry point: src/payments/processor.py (classe PaymentProcessor)
- Gateway: src/payments/gateway.py (classe PaymentGateway)
- Validacao: src/payments/validators/card.py (validate_card, linha 47)

## Fluxo Principal
1. PaymentProcessor.process(order) -> linha 23
2. Chama self.validator.validate_card(card_data) -> linha 31
3. Se valido, chama self.gateway.charge(amount) -> linha 45
4. Gateway retorna TransactionResult -> linha 52

## Dependencias Externas
- Stripe SDK via PaymentGateway (configurado em config/payments.yaml)
- Redis para idempotency keys (src/payments/idempotency.py)

## Problemas Encontrados
- validate_card() nao trata cartoes internacionais (TODO linha 89)
- Sem retry em gateway.charge() para timeouts
```

**Por que funciona:** Quando o contexto da conversa degrada, o modelo pode **reler o scratchpad** do disco. As informacoes estao no arquivo, nao na memoria de contexto.

### Mitigacao 2: Subagent Delegation

Para tarefas que envolvem explorar muitos arquivos, delegar para subagentes focados:

```
# Em vez de um unico agente explorando 200 arquivos:

Coordinator:
  "Investigue o sistema de pagamentos"

Subagente 1 (modulo de pagamentos):
  - Contexto limpo, focado em src/payments/
  - Le 15 arquivos, analisa, retorna estrutura

Subagente 2 (modulo de usuarios):
  - Contexto limpo, focado em src/users/
  - Le 20 arquivos, analisa, retorna estrutura

Subagente 3 (modulo de pedidos):
  - Contexto limpo, focado em src/orders/
  - Le 18 arquivos, analisa, retorna estrutura

Coordinator:
  Recebe dados estruturados de cada subagente
  Sintetiza visao geral do sistema
```

**Vantagem:** Cada subagente tem contexto limpo e focado. Nenhum deles precisa manter 200 arquivos no contexto simultaneamente.

### Mitigacao 3: Summary Injection e /compact

O comando `/compact` no Claude Code comprime o historico da conversa em um resumo, liberando espaco no contexto:

```
# Sessao longa no Claude Code:
Mensagem 1-40: exploracao detalhada, muitos arquivos lidos
[contexto proximo do limite]

> /compact

# Claude comprime o historico em resumo estruturado
# Contexto liberado para mais exploracoes

Mensagem 41+: continua com contexto fresco + resumo do trabalho anterior
```

**Quando usar /compact:**
- Quando Claude comeca a dar respostas genericas (sinal de degradacao)
- Antes de iniciar uma nova fase de trabalho (ex: terminou exploracao, vai comecar refatoracao)
- Quando o modelo pede para reler arquivos que ja leu

**Limitacao:** O resumo pode perder detalhes granulares. Combine com scratchpad para manter dados criticos.

### Mitigacao 4: Crash Recovery com Manifest Files

Em sistemas multi-agente de longa duracao, cada agente deve exportar seu estado para um arquivo de manifesto:

```python
import json
from datetime import datetime

def export_agent_state(agent_id: str, state: dict) -> str:
    """
    Exporta estado do agente para arquivo de manifesto.
    Usado para crash recovery — coordinator le manifestos ao retomar.
    """
    manifest = {
        "agent_id": agent_id,
        "exported_at": datetime.now().isoformat(),
        "status": state.get("status", "in_progress"),
        "completed_tasks": state.get("completed_tasks", []),
        "pending_tasks": state.get("pending_tasks", []),
        "key_findings": state.get("key_findings", {}),
        "files_analyzed": state.get("files_analyzed", []),
        "errors_encountered": state.get("errors_encountered", [])
    }

    filepath = f".agents/manifests/{agent_id}.json"
    with open(filepath, "w") as f:
        json.dump(manifest, f, indent=2)

    return filepath


def recover_from_crash(manifest_dir: str = ".agents/manifests/") -> dict:
    """
    Coordinator le manifestos dos agentes para retomar trabalho.

    Cenario: Sistema caiu, coordinator reinicia.
    Em vez de reexplorar tudo do zero, le o que cada agente ja fez.
    """
    import os
    recovery_state = {
        "completed_agents": [],
        "partial_agents": [],
        "not_started": []
    }

    for filename in os.listdir(manifest_dir):
        if filename.endswith(".json"):
            with open(os.path.join(manifest_dir, filename)) as f:
                manifest = json.load(f)

            if manifest["status"] == "completed":
                recovery_state["completed_agents"].append(manifest)
            elif manifest["status"] == "in_progress":
                recovery_state["partial_agents"].append(manifest)

    return recovery_state
```

### Versao em Go / Go Version

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// AgentState representa o estado exportado de um agente.
type AgentState struct {
	AgentID        string            `json:"agent_id"`
	ExportedAt     string            `json:"exported_at"`
	Status         string            `json:"status"`
	CompletedTasks []string          `json:"completed_tasks"`
	PendingTasks   []string          `json:"pending_tasks"`
	KeyFindings    map[string]any    `json:"key_findings"`
	FilesAnalyzed  []string          `json:"files_analyzed"`
	Errors         []string          `json:"errors_encountered"`
}

// ExportAgentState exporta estado do agente para arquivo de manifesto.
func ExportAgentState(agentID string, state AgentState) (string, error) {
	state.AgentID = agentID
	state.ExportedAt = time.Now().Format(time.RFC3339)

	dir := ".agents/manifests"
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	fp := filepath.Join(dir, agentID+".json")
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return "", err
	}
	return fp, os.WriteFile(fp, data, 0644)
}

// RecoveryState e o estado de recovery lido dos manifestos.
type RecoveryState struct {
	CompletedAgents []AgentState `json:"completed_agents"`
	PartialAgents   []AgentState `json:"partial_agents"`
	NotStarted      []string     `json:"not_started"`
}

// RecoverFromCrash le manifestos dos agentes para retomar trabalho.
func RecoverFromCrash(manifestDir string) (RecoveryState, error) {
	state := RecoveryState{}

	entries, err := os.ReadDir(manifestDir)
	if err != nil {
		return state, fmt.Errorf("erro ao ler manifestos: %w", err)
	}

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(manifestDir, entry.Name()))
		if err != nil {
			continue
		}
		var manifest AgentState
		if err := json.Unmarshal(data, &manifest); err != nil {
			continue
		}
		switch manifest.Status {
		case "completed":
			state.CompletedAgents = append(state.CompletedAgents, manifest)
		case "in_progress":
			state.PartialAgents = append(state.PartialAgents, manifest)
		}
	}
	return state, nil
}
```

**Fluxo de recovery:**

1. Coordinator inicia e verifica se existem manifestos
2. Se existem, le o estado de cada agente
3. Agentes completos nao sao reexecutados
4. Agentes parciais retomam do ponto onde pararam
5. Agentes nao iniciados sao executados normalmente

---

## Armadilhas do Exame

### Armadilha 1: "Sessoes longas funcionam normalmente se o modelo e bom"

Se a questao descreve degradacao em sessao longa e oferece "usar um modelo mais capaz resolve o problema", essa opcao esta **ERRADA**. Todos os modelos tem janela de contexto finita. A mitigacao e gerenciar o contexto, nao trocar de modelo.

### Armadilha 2: "Use /compact a cada 10 mensagens proativamente"

Se a questao oferece "/compact proativo a cada N mensagens" como melhor pratica, desconfie. /compact perde detalhes. A melhor pratica e usar scratchpad + /compact quando necessario (sinais de degradacao), nao em intervalos fixos.

### Armadilha 3: "Releia todos os arquivos quando o contexto degradar"

Reler todos os arquivos quando o contexto degrada so piora o problema — enche o contexto novamente com dados brutos. A solucao e scratchpad (dados persistentes em disco) ou subagentes (contexto limpo e focado).

---

## Lab Pratico (70%)

### Lab 1: Detectando Degradacao de Contexto

**Objetivo:** Identificar sinais de degradacao em respostas do modelo.

```python
# EXERCICIO: Analise as respostas abaixo e classifique cada uma como
# "contexto saudavel" ou "contexto degradado". Justifique.

responses = [
    {
        "turn": 5,
        "user": "Como funciona a autenticacao?",
        "assistant": "A autenticacao esta implementada em src/auth/handler.py. "
                     "A classe AuthHandler (linha 15) usa JWT tokens via a "
                     "biblioteca PyJWT. O metodo authenticate() na linha 42 "
                     "valida o token e retorna um UserContext.",
        "classification": "???"  # Preencha
    },
    {
        "turn": 45,
        "user": "Como funciona a autenticacao?",
        "assistant": "O sistema de autenticacao provavelmente usa tokens JWT, "
                     "que e o padrao mais comum em APIs REST. Tipicamente, "
                     "o fluxo envolve validacao do token no middleware e "
                     "extracao das claims do usuario.",
        "classification": "???"  # Preencha
    },
    {
        "turn": 30,
        "user": "Qual o schema do banco de dados para usuarios?",
        "assistant": "Posso ler o arquivo de migration para verificar. "
                     "Deixe-me buscar em db/migrations/.",
        "classification": "???"  # Preencha (dica: reler e sinal?)
    },
    {
        "turn": 50,
        "user": "O PaymentProcessor usa qual pattern?",
        "assistant": "Baseado em sistemas similares, o processamento de "
                     "pagamentos geralmente implementa o padrao Strategy "
                     "para suportar multiplos gateways de pagamento.",
        "classification": "???"  # Preencha
    },
]

# Para cada resposta com contexto degradado, indique:
# 1. Qual sinal de degradacao esta presente?
# 2. Qual mitigacao voce aplicaria?
```

**Passo 1:** Classifique cada resposta.

**Passo 2:** Para as degradadas, identifique o sinal especifico.

**Passo 3:** Proponha a mitigacao adequada para cada caso.

---

### Lab 2: Implementando Scratchpad para Exploracao de Codebase

**Objetivo:** Projetar a estrutura de um scratchpad que preserva descobertas criticas.

```python
# EXERCICIO: Projete o formato e conteudo de um scratchpad para
# exploracao de um sistema e-commerce com os seguintes modulos:
# - auth (autenticacao)
# - products (catalogo)
# - orders (pedidos)
# - payments (pagamentos)
# - notifications (emails/push)

# Template de scratchpad:
SCRATCHPAD_TEMPLATE = """
# SCRATCHPAD - Exploracao do Sistema E-Commerce
# Atualizado: {timestamp}
# Sessao: {session_id}

## Indice de Modulos
| Modulo | Entry Point | Status |
|--------|------------|--------|
{module_index}

## Detalhes por Modulo

### {module_name}
- **Entry point:** {filepath} (classe {class_name})
- **Dependencias:** {dependencies}
- **Fluxo principal:**
  1. {step1}
  2. {step2}
- **Problemas encontrados:**
  - {issue1}
- **TODOs:**
  - {todo1}

## Conexoes Entre Modulos
{module_connections}

## Decisoes de Arquitetura Observadas
{architecture_decisions}
"""

# EXERCICIO 1: Preencha o template para um sistema ficticio.
# Inclua pelo menos 3 modulos com detalhes realistas.

# EXERCICIO 2: Defina regras para quando o scratchpad deve ser atualizado:
# - Quais eventos disparam uma atualizacao?
# - Quais informacoes SEMPRE devem ser registradas?
# - Quais informacoes podem ser omitidas?

# EXERCICIO 3: Implemente a funcao de atualizacao:
def update_scratchpad(filepath: str, module: str, findings: dict) -> None:
    """
    Atualiza o scratchpad com novas descobertas.

    Args:
        filepath: Caminho do arquivo scratchpad
        module: Nome do modulo investigado
        findings: {
            "entry_point": str,
            "main_class": str,
            "dependencies": list,
            "flow_steps": list,
            "issues": list,
            "connections": list  # conexoes com outros modulos
        }
    """
    # TODO: Implemente
    # Dica: Le o arquivo, faz merge com novos dados, escreve de volta
    pass
```

---

### Lab 3: Crash Recovery com Manifest Files

**Objetivo:** Implementar um sistema de recovery para agentes que podem ser interrompidos.

```python
import json
import os
from datetime import datetime
from typing import List, Optional

class AgentManifest:
    """Manifesto de estado do agente para crash recovery."""

    def __init__(self, agent_id: str, task: str, manifest_dir: str = "/tmp/agent_manifests"):
        self.agent_id = agent_id
        self.task = task
        self.manifest_dir = manifest_dir
        self.state = {
            "agent_id": agent_id,
            "task": task,
            "status": "initialized",
            "started_at": datetime.now().isoformat(),
            "completed_tasks": [],
            "pending_tasks": [],
            "key_findings": {},
            "files_analyzed": [],
            "errors": [],
            "last_checkpoint": None
        }
        os.makedirs(manifest_dir, exist_ok=True)

    def checkpoint(self, completed_task: str, findings: Optional[dict] = None):
        """Salva checkpoint apos completar uma sub-tarefa."""
        self.state["completed_tasks"].append(completed_task)
        if completed_task in self.state["pending_tasks"]:
            self.state["pending_tasks"].remove(completed_task)
        if findings:
            self.state["key_findings"].update(findings)
        self.state["last_checkpoint"] = datetime.now().isoformat()
        self.state["status"] = "in_progress"
        self._save()

    def mark_complete(self, final_result: dict):
        """Marca agente como completo."""
        self.state["status"] = "completed"
        self.state["final_result"] = final_result
        self.state["completed_at"] = datetime.now().isoformat()
        self._save()

    def record_error(self, error: str, task: str):
        """Registra erro encontrado."""
        self.state["errors"].append({
            "error": error,
            "task": task,
            "timestamp": datetime.now().isoformat()
        })
        self._save()

    def _save(self):
        """Salva manifesto em disco."""
        filepath = os.path.join(self.manifest_dir, f"{self.agent_id}.json")
        with open(filepath, "w") as f:
            json.dump(self.state, f, indent=2, ensure_ascii=False)


class RecoveryCoordinator:
    """
    Coordinator com capacidade de recovery.

    EXERCICIO: Implemente os metodos marcados com TODO.
    """

    def __init__(self, manifest_dir: str = "/tmp/agent_manifests"):
        self.manifest_dir = manifest_dir

    def assess_recovery_state(self) -> dict:
        """
        TODO: Le todos os manifestos e retorna estado de recovery.

        Retorno esperado:
        {
            "completed": [{"agent_id": ..., "result": ...}],
            "partial": [{"agent_id": ..., "completed_tasks": [...],
                         "pending_tasks": [...]}],
            "failed": [{"agent_id": ..., "errors": [...]}],
            "not_started": [agent_ids que nao tem manifesto]
        }
        """
        pass

    def plan_recovery(self, expected_agents: List[str]) -> dict:
        """
        TODO: Dado a lista de agentes esperados, planeja a recovery.

        Para cada agente:
        - Se completo: usar resultado existente
        - Se parcial: retomar do ultimo checkpoint
        - Se falhou: decidir se retry ou skip
        - Se nao iniciado: iniciar normalmente

        Retorno: plano de execucao
        """
        pass

    def execute_recovery(self, plan: dict):
        """
        TODO: Executa o plano de recovery.

        Regra: NUNCA reexecutar agentes completos.
        """
        pass


# TESTE: Simule um cenario de crash e recovery

# Passo 1: Simule 3 agentes, onde o 2o "crasha" no meio
manifest1 = AgentManifest("research-economy", "Pesquisar economia")
manifest1.checkpoint("fetch_gdp", {"gdp": "11.2T"})
manifest1.checkpoint("fetch_inflation", {"inflation": "4.2%"})
manifest1.mark_complete({"summary": "Economia estavel", "gdp": "11.2T", "inflation": "4.2%"})

manifest2 = AgentManifest("research-market", "Pesquisar mercado")
manifest2.checkpoint("fetch_ibovespa", {"ibovespa": "128000"})
# SIMULACAO DE CRASH: agente 2 parou aqui sem completar

manifest3 = AgentManifest("research-politics", "Pesquisar politica")
# SIMULACAO: agente 3 nem iniciou

# Passo 2: Coordinator tenta recovery
coordinator = RecoveryCoordinator()
state = coordinator.assess_recovery_state()
print(json.dumps(state, indent=2, ensure_ascii=False))

# Passo 3: Planeje e execute recovery
plan = coordinator.plan_recovery(["research-economy", "research-market", "research-politics"])
print(json.dumps(plan, indent=2, ensure_ascii=False))
```

### Versao em Go / Go Version

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// AgentManifest gerencia o manifesto de estado do agente para crash recovery.
type AgentManifest struct {
	AgentID     string
	Task        string
	ManifestDir string
	State       ManifestState
}

type ManifestState struct {
	AgentID        string            `json:"agent_id"`
	Task           string            `json:"task"`
	Status         string            `json:"status"`
	StartedAt      string            `json:"started_at"`
	CompletedTasks []string          `json:"completed_tasks"`
	PendingTasks   []string          `json:"pending_tasks"`
	KeyFindings    map[string]any    `json:"key_findings"`
	Errors         []ManifestError   `json:"errors"`
	LastCheckpoint string            `json:"last_checkpoint,omitempty"`
	FinalResult    map[string]any    `json:"final_result,omitempty"`
	CompletedAt    string            `json:"completed_at,omitempty"`
}

type ManifestError struct {
	Error     string `json:"error"`
	Task      string `json:"task"`
	Timestamp string `json:"timestamp"`
}

func NewAgentManifest(agentID, task string) *AgentManifest {
	dir := "/tmp/agent_manifests"
	os.MkdirAll(dir, 0755)
	m := &AgentManifest{
		AgentID:     agentID,
		Task:        task,
		ManifestDir: dir,
		State: ManifestState{
			AgentID:     agentID,
			Task:        task,
			Status:      "initialized",
			StartedAt:   time.Now().Format(time.RFC3339),
			KeyFindings: make(map[string]any),
		},
	}
	return m
}

func (m *AgentManifest) Checkpoint(completedTask string, findings map[string]any) {
	m.State.CompletedTasks = append(m.State.CompletedTasks, completedTask)
	for k, v := range findings {
		m.State.KeyFindings[k] = v
	}
	m.State.LastCheckpoint = time.Now().Format(time.RFC3339)
	m.State.Status = "in_progress"
	m.save()
}

func (m *AgentManifest) MarkComplete(finalResult map[string]any) {
	m.State.Status = "completed"
	m.State.FinalResult = finalResult
	m.State.CompletedAt = time.Now().Format(time.RFC3339)
	m.save()
}

func (m *AgentManifest) save() {
	data, _ := json.MarshalIndent(m.State, "", "  ")
	fp := filepath.Join(m.ManifestDir, m.AgentID+".json")
	os.WriteFile(fp, data, 0644)
}

// RecoveryCoordinator le manifestos para retomar trabalho.
type RecoveryCoordinator struct {
	ManifestDir string
}

func (rc *RecoveryCoordinator) AssessRecoveryState() map[string][]ManifestState {
	state := map[string][]ManifestState{
		"completed": {},
		"partial":   {},
		"failed":    {},
	}
	entries, _ := os.ReadDir(rc.ManifestDir)
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, _ := os.ReadFile(filepath.Join(rc.ManifestDir, e.Name()))
		var ms ManifestState
		json.Unmarshal(data, &ms)
		switch ms.Status {
		case "completed":
			state["completed"] = append(state["completed"], ms)
		case "in_progress":
			state["partial"] = append(state["partial"], ms)
		}
	}
	return state
}

func main() {
	// Simular agentes
	m1 := NewAgentManifest("research-economy", "Pesquisar economia")
	m1.Checkpoint("fetch_gdp", map[string]any{"gdp": "11.2T"})
	m1.Checkpoint("fetch_inflation", map[string]any{"inflation": "4.2%"})
	m1.MarkComplete(map[string]any{"summary": "Economia estavel"})

	m2 := NewAgentManifest("research-market", "Pesquisar mercado")
	m2.Checkpoint("fetch_ibovespa", map[string]any{"ibovespa": "128000"})
	// SIMULACAO DE CRASH: agente 2 parou aqui

	// Recovery
	rc := &RecoveryCoordinator{ManifestDir: "/tmp/agent_manifests"}
	state := rc.AssessRecoveryState()
	data, _ := json.MarshalIndent(state, "", "  ")
	fmt.Println(string(data))
}
```

**Passo 1:** Implemente `assess_recovery_state`.

**Passo 2:** Implemente `plan_recovery` com logica para os 4 estados.

**Passo 3:** Execute o cenario de teste e verifique que o agente completo nao e reexecutado.

---

## Questoes de Simulado

### Questao 1

Um desenvolvedor esta usando Claude Code para refatorar um sistema legado com 150+ arquivos. Apos 50 mensagens, Claude comeca a referenciar "padroes tipicos" em vez de classes e arquivos especificos. Qual e a causa mais provavel e a melhor mitigacao?

A) O modelo esta com "fadiga de contexto" e precisa de uma pausa. Fechar e reabrir o terminal resolve o problema.

B) A janela de contexto esta saturada e informacoes especificas do codebase foram descartadas. Usar scratchpad files para persistir descobertas e /compact para liberar contexto.

C) O modelo nao e capaz de analisar codebases grandes. A solucao e dividir o projeto em repositorios menores.

D) O system prompt esta muito longo e consumindo contexto. Remover instrucoes do CLAUDE.md libera espaco para mais codigo.

<details>
<summary>Resposta</summary>

**B)** Janela saturada + mitigacao com scratchpad e /compact. Scratchpad persiste no disco (nao depende do contexto) e /compact libera espaco.

**Por que as outras estao erradas:**
- **A)** Fechar e reabrir o terminal PERDE todo o contexto da sessao. Nao e "pausa" — e reset completo. A solucao e gerenciar o contexto, nao descarta-lo.
- **C)** Modelos conseguem analisar codebases grandes com as tecnicas corretas (subagentes, scratchpad, /compact). O problema nao e capacidade, e gerenciamento de contexto.
- **D)** Remover instrucoes do CLAUDE.md pode quebrar comportamentos configurados. O ganho de tokens seria minimo comparado ao acumulo de conteudo de arquivos lidos.

</details>

---

### Questao 2

Em um sistema multi-agente de longa duracao, o processo e interrompido inesperadamente. Ao reiniciar, qual abordagem minimiza retrabalho?

A) Reexecutar todos os agentes do zero para garantir consistencia dos dados.

B) Cada agente exporta estado para um arquivo de manifesto a cada checkpoint. O coordinator le os manifestos ao reiniciar e retoma apenas os agentes incompletos.

C) Manter todo o estado em memoria compartilhada (Redis), que sobrevive a reinicializacoes do processo.

D) Configurar auto-save do historico de conversa a cada 5 minutos, permitindo replay exato da sessao.

<details>
<summary>Resposta</summary>

**B)** Manifestos com checkpoints permitem recovery granular. Agentes completos nao sao reexecutados, parciais retomam do ultimo checkpoint.

**Por que as outras estao erradas:**
- **A)** Reexecutar tudo desperdi tempo, tokens e custo. Se 4 de 5 agentes completaram, reexecutar os 4 e puro desperdicio.
- **C)** Redis pode funcionar como backing store, mas "memoria compartilhada" entre agentes viola o principio de isolamento de contexto de subagentes. Alem disso, Redis tambem pode perder dados se nao configurado com persistencia.
- **D)** Replay de sessao de conversa nao e pratico — a sessao pode ter durado horas. Manifestos sao mais eficientes porque capturam RESULTADOS, nao o processo inteiro.

</details>

---

### Questao 3

Qual tecnica e MAIS eficaz para preservar descobertas de exploracao de codebase ao longo de uma sessao longa no Claude Code?

A) Usar /compact frequentemente para manter o contexto resumido e organizado.

B) Pedir ao modelo para "lembrar" informacoes importantes incluindo instrucoes no system prompt.

C) Fazer o modelo escrever descobertas em um arquivo de scratchpad que pode ser relido quando necessario.

D) Limitar a exploracao a 20 mensagens por sessao para evitar degradacao de contexto.

<details>
<summary>Resposta</summary>

**C)** Scratchpad files persistem em disco, independente do estado do contexto. O modelo pode reler a qualquer momento.

**Por que as outras estao erradas:**
- **A)** /compact comprime o historico mas PERDE detalhes granulares (nomes de classes, numeros de linha). E util como complemento ao scratchpad, nao como substituto.
- **B)** O modelo nao tem "memoria" persistente entre chamadas. Instrucoes no system prompt nao fazem o modelo "lembrar" — ele precisa dos dados no contexto.
- **D)** Limitar a 20 mensagens e restritivo demais para exploracoes complexas e nao resolve o problema — apenas o evita artificialmente.

</details>

---

## Checkpoint Feynman

Antes de avancar, responda SEM consultar o material:

1. **Liste 3 sinais de degradacao de contexto.** Para cada sinal, de um exemplo concreto de resposta do modelo.

2. **Explique como scratchpad files resolvem a degradacao de contexto.** Por que escrever num arquivo e mais resiliente que manter no contexto da conversa?

3. **Quando voce deve usar /compact vs quando deve usar subagentes?** De um cenario para cada.

4. **Descreva o fluxo de crash recovery com manifestos.** O que cada agente deve exportar e como o coordinator usa isso para retomar?

5. **Use a analogia do detetive** para explicar a um colega desenvolvedor por que sessoes muito longas no Claude Code degradam a qualidade das respostas.

<details>
<summary>Gabarito resumido</summary>

1. (1) Linguagem generica: "tipicamente usa padrao Strategy" vs nome de classe real. (2) Ausencia de paths: "a classe de pagamento" vs "src/payments/processor.py". (3) Pedido de releitura: "posso ler o arquivo de migration?" para algo que ja leu.

2. Scratchpad esta em disco — sobrevive a compactacao, degradacao e ate reinicio de sessao. O contexto da conversa e volatil e tem tamanho limitado. Reler um arquivo de 50 linhas e muito mais barato que manter 200 arquivos no contexto.

3. /compact: quando voce esta no meio de uma tarefa linear e o contexto encheu (ex: exploracao sequencial de um modulo). Subagentes: quando a tarefa e paralelizavel e envolve muitos arquivos independentes (ex: analisar 5 modulos diferentes).

4. Cada agente escreve manifesto com: tasks completas, tasks pendentes, key findings, erros. Ao reiniciar, coordinator le manifestos: agentes completos = reusar resultado, parciais = retomar do checkpoint, nao iniciados = executar normal.

5. O detetive tem um caderno com espaco limitado. Depois de semanas investigando, o caderno enche e ele comeca a trabalhar "de memoria", misturando fatos reais com suposicoes. A solucao: quadro de investigacao na parede (scratchpad) com descobertas-chave que ele pode consultar a qualquer momento.

</details>
