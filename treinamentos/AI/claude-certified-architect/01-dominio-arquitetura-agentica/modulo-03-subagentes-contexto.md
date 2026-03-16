# Modulo 03 - Subagentes e Passagem de Contexto / Subagent Invocation and Context Passing

> **Task Statement 1.3** - Dominio 1: Agentic Architecture & Orchestration (27% do exame)

---

## Pergunta Gatilho

Seu sistema multi-agente tem um subagente de pesquisa web e um subagente de analise de documentos. Ambos funcionam perfeitamente. Mas quando o subagente de sintese gera o relatorio final, as afirmacoes aparecem sem fonte (nenhuma URL, nenhum nome de documento, nenhuma pagina). Onde esta o problema?

---

## Analogia Feynman

Imagine tres pesquisadores trabalhando para um professor:

- **Pesquisador A** vai a biblioteca e anota: "A populacao do Brasil e 215 milhoes" (livro 'Atlas 2025', pagina 42)
- **Pesquisador B** busca na internet e anota: "PIB cresceu 2.8%" (site IBGE, acessado em 15/03/2026)

Agora o professor precisa passar essas informacoes para o **Pesquisador C** (que vai escrever o relatorio final). O professor tem duas opcoes:

**Opcao RUIM:** "A populacao e 215 milhoes e o PIB cresceu 2.8%."
- Pesquisador C escreve o relatorio, mas nao sabe de onde vieram os numeros. Se alguem perguntar "fonte?", ele nao tem como responder.

**Opcao BOA:** "A populacao e 215 milhoes (fonte: Atlas 2025, p.42) e o PIB cresceu 2.8% (fonte: IBGE, ibge.gov.br, acessado 15/03/2026)."
- Pesquisador C escreve o relatorio com todas as referencias. Qualquer afirmacao pode ser verificada.

A diferenca e a **passagem de contexto estruturado**: nao basta passar o CONTEUDO - voce precisa passar os METADADOS (fonte, URL, pagina, data).

---

## Teoria (30%)

### A Ferramenta Task: Mecanismo de Spawn de Subagentes

No Agent SDK da Anthropic, o mecanismo para criar subagentes e a ferramenta **Task**. O coordenador "chama" a ferramenta Task da mesma forma que chamaria qualquer outra ferramenta - mas em vez de buscar dados ou calcular, ela spawna um subagente.

```python
from anthropic.agent import Agent, Task

# Definicao do subagente de pesquisa web
web_researcher = Agent(
    name="web_researcher",
    description="Pesquisa informacoes na web sobre um topico especifico",
    system_prompt="""Voce e um pesquisador web especializado.
    Para cada informacao encontrada, SEMPRE inclua:
    - O dado/fato encontrado
    - URL fonte
    - Data de acesso
    - Trecho relevante da pagina
    Retorne resultados em formato JSON estruturado.""",
    tools=["web_search", "read_url"]
)

# Definicao do subagente de analise de documentos
doc_analyst = Agent(
    name="doc_analyst",
    description="Analisa documentos internos e extrai informacoes relevantes",
    system_prompt="""Voce e um analista de documentos.
    Para cada informacao extraida, SEMPRE inclua:
    - O dado/fato extraido
    - Nome do documento fonte
    - Pagina/secao onde foi encontrado
    - Citacao direta do trecho relevante
    Retorne resultados em formato JSON estruturado.""",
    tools=["read_document", "search_documents"]
)

# Definicao do subagente de sintese
synthesizer = Agent(
    name="synthesizer",
    description="Sintetiza informacoes de multiplas fontes em relatorio coerente",
    system_prompt="""Voce e um redator tecnico.
    Gere relatorios onde CADA afirmacao fatual tenha sua fonte entre colchetes.
    Exemplo: 'O PIB cresceu 2.8% [IBGE, ibge.gov.br, acessado 15/03/2026]'
    Se uma informacao nao tem fonte nos dados recebidos, marque como
    [FONTE NAO DISPONIVEL].""",
    tools=[]  # Sintetizador nao precisa de ferramentas externas
)

# Coordenador com acesso a ferramenta Task
coordinator = Agent(
    name="coordinator",
    description="Coordena pesquisa multi-agente",
    system_prompt="""Voce e um coordenador de pesquisa.
    Use a ferramenta Task para delegar trabalho aos subagentes.
    IMPORTANTE: ao passar resultados de um subagente para outro,
    inclua TODOS os metadados (URLs, nomes de documentos, paginas).
    Defina objetivos de pesquisa e criterios de qualidade, NAO
    instrucoes passo-a-passo.""",
    tools=["Task"],  # Coordenador PRECISA ter "Task" em allowedTools
    subagents=[web_researcher, doc_analyst, synthesizer]
)
```

### Implementacao em Go / Go Implementation

```go
package main

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"
)

// AgentDefinition descreve um subagente com seu nome, descricao,
// system prompt e ferramentas permitidas.
type AgentDefinition struct {
	Name        string
	Description string
	SystemPrompt string
	Tools       []string
}

// TaskInput representa o input para a ferramenta Task (spawn de subagente).
type TaskInput struct {
	Agent  string `json:"agent"`
	Prompt string `json:"prompt"`
}

// CoordinatorConfig agrupa coordenador e seus subagentes.
type CoordinatorConfig struct {
	Agent     AgentDefinition
	Subagents map[string]AgentDefinition
}

func main() {
	// Definicao do subagente de pesquisa web
	webResearcher := AgentDefinition{
		Name:        "web_researcher",
		Description: "Pesquisa informacoes na web sobre um topico especifico",
		SystemPrompt: `Voce e um pesquisador web especializado.
Para cada informacao encontrada, SEMPRE inclua:
- O dado/fato encontrado
- URL fonte
- Data de acesso
- Trecho relevante da pagina
Retorne resultados em formato JSON estruturado.`,
		Tools: []string{"web_search", "read_url"},
	}

	// Definicao do subagente de analise de documentos
	docAnalyst := AgentDefinition{
		Name:        "doc_analyst",
		Description: "Analisa documentos internos e extrai informacoes relevantes",
		SystemPrompt: `Voce e um analista de documentos.
Para cada informacao extraida, SEMPRE inclua:
- O dado/fato extraido
- Nome do documento fonte
- Pagina/secao onde foi encontrado
- Citacao direta do trecho relevante
Retorne resultados em formato JSON estruturado.`,
		Tools: []string{"read_document", "search_documents"},
	}

	// Definicao do subagente de sintese
	synthesizer := AgentDefinition{
		Name:        "synthesizer",
		Description: "Sintetiza informacoes de multiplas fontes em relatorio coerente",
		SystemPrompt: `Voce e um redator tecnico.
Gere relatorios onde CADA afirmacao fatual tenha sua fonte entre colchetes.
Exemplo: 'O PIB cresceu 2.8% [IBGE, ibge.gov.br, acessado 15/03/2026]'
Se uma informacao nao tem fonte nos dados recebidos, marque como
[FONTE NAO DISPONIVEL].`,
		Tools: []string{}, // Sintetizador nao precisa de ferramentas externas
	}

	// Coordenador com acesso a ferramenta Task
	coordinator := CoordinatorConfig{
		Agent: AgentDefinition{
			Name:        "coordinator",
			Description: "Coordena pesquisa multi-agente",
			SystemPrompt: `Voce e um coordenador de pesquisa.
Use a ferramenta Task para delegar trabalho aos subagentes.
IMPORTANTE: ao passar resultados de um subagente para outro,
inclua TODOS os metadados (URLs, nomes de documentos, paginas).
Defina objetivos de pesquisa e criterios de qualidade, NAO
instrucoes passo-a-passo.`,
			Tools: []string{"Task"}, // Coordenador PRECISA ter "Task" em allowedTools
		},
		Subagents: map[string]AgentDefinition{
			"web_researcher": webResearcher,
			"doc_analyst":    docAnalyst,
			"synthesizer":    synthesizer,
		},
	}

	// Exemplo: invocar o coordenador via Anthropic API
	client := anthropic.NewClient()

	message, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
		Model:    anthropic.ModelClaudeSonnet4_20250514,
		MaxTokens: 4096,
		System: []anthropic.TextBlockParam{
			anthropic.NewTextBlock(coordinator.Agent.SystemPrompt),
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				anthropic.NewTextBlock("Pesquise sobre energia renovavel no Brasil"),
			),
		},
	})
	if err != nil {
		fmt.Printf("Erro ao chamar API: %v\n", err)
		return
	}

	for _, block := range message.Content {
		if block.Type == "text" {
			fmt.Println(block.Text)
		}
	}
}
```

### Ponto Critico: allowedTools deve incluir "Task"

Se o coordenador nao tiver `"Task"` em suas ferramentas permitidas, ele nao consegue spawnar subagentes. Isso e uma causa comum de bugs silenciosos - o coordenador simplesmente tenta responder sozinho em vez de delegar.

### AgentDefinition: A Identidade do Subagente

Cada subagente e definido por uma **AgentDefinition** com tres componentes essenciais:

| Componente | Funcao | Exemplo |
|-----------|--------|---------|
| **description** | O coordenador usa para decidir QUAL subagente usar | "Pesquisa informacoes na web" |
| **system_prompt** | Define comportamento, formato de saida, restricoes | "Retorne dados em JSON com metadados" |
| **tools** (restricoes) | Limita quais ferramentas o subagente pode usar | ["web_search", "read_url"] |

A `description` e especialmente importante: o coordenador (que e um LLM) le as descriptions para decidir qual subagente delegar. Uma description vaga como "Faz coisas com dados" nao ajuda o coordenador a tomar boas decisoes.

### Passagem de Contexto: Conteudo + Metadados

Esta e a parte mais critica e mais testada no exame. A passagem de contexto entre subagentes (via coordenador) deve incluir **dados estruturados separando conteudo de metadados**.

**Formato RUIM (apenas conteudo):**
```
Resultados da pesquisa:
- O Brasil tem 215 milhoes de habitantes
- O PIB cresceu 2.8% em 2025
- Investimento em energia solar aumentou 45%
```

**Formato BOM (conteudo + metadados estruturados):**
```json
{
  "findings": [
    {
      "content": "O Brasil tem 215 milhoes de habitantes",
      "metadata": {
        "source_url": "https://ibge.gov.br/populacao/2025",
        "source_name": "IBGE - Censo 2025",
        "access_date": "2026-03-15",
        "confidence": "high",
        "relevant_excerpt": "A populacao estimada do Brasil em 2025..."
      }
    },
    {
      "content": "O PIB cresceu 2.8% em 2025",
      "metadata": {
        "source_url": "https://ibge.gov.br/pib/2025",
        "source_name": "IBGE - Contas Nacionais",
        "access_date": "2026-03-15",
        "page_number": null,
        "confidence": "high",
        "relevant_excerpt": "O PIB brasileiro apresentou crescimento de 2.8%..."
      }
    }
  ]
}
```

### Design de Prompts do Coordenador: Objetivos, Nao Passos

O exame testa a diferenca entre dois estilos de prompt para o coordenador:

**ERRADO - Instrucoes passo-a-passo:**
```
1. Primeiro, use o subagente web para buscar "energia solar Brasil"
2. Depois, use o subagente de docs para ler o relatorio-anual.pdf
3. Por fim, use o sintetizador para combinar os resultados
```

**CORRETO - Objetivos e criterios de qualidade:**
```
Pesquise sobre energia renovavel no Brasil.

Objetivos:
- Cobrir TODAS as fontes de energia renovavel relevantes
- Incluir dados quantitativos atualizados (2024-2026)
- Identificar tendencias e projecoes

Criterios de qualidade:
- Toda afirmacao fatual deve ter fonte verificavel
- Dados devem ser de fontes oficiais ou academicas
- Cobrir pelo menos 5 tipos de energia renovavel
```

**Por que?** O coordenador e um LLM - ele sabe decidir a melhor estrategia se receber o OBJETIVO. Instrucoes rigidas limitam sua capacidade de adaptacao (por exemplo, se a busca web nao encontrar nada, ele deveria automaticamente tentar outra abordagem).

### Spawning Paralelo de Subagentes

O coordenador pode emitir **multiplas chamadas Task em uma unica resposta**, e elas serao executadas em paralelo:

```python
# O coordenador retorna algo como:
{
  "content": [
    {"type": "text", "text": "Vou pesquisar em paralelo..."},
    {"type": "tool_use", "id": "task_01", "name": "Task",
     "input": {
       "agent": "web_researcher",
       "prompt": "Pesquise energia solar no Brasil: custos, capacidade instalada, crescimento"
     }},
    {"type": "tool_use", "id": "task_02", "name": "Task",
     "input": {
       "agent": "web_researcher",
       "prompt": "Pesquise energia eolica no Brasil: custos, capacidade instalada, crescimento"
     }},
    {"type": "tool_use", "id": "task_03", "name": "Task",
     "input": {
       "agent": "doc_analyst",
       "prompt": "Analise o relatorio-anpe-2025.pdf focando em projecoes para energias renovaveis"
     }}
  ],
  "stop_reason": "tool_use"
}
```

Todas as tres Tasks executam em paralelo, e os resultados sao coletados antes de enviar de volta ao coordenador.

### fork_session: Branches Independentes de Analise

O `fork_session` cria uma copia independente do estado atual da conversa, permitindo explorar caminhos diferentes a partir de um mesmo ponto:

```python
from anthropic.agent import Agent, fork_session

# Cenario: apos analise inicial, coordenador quer explorar
# duas hipoteses em paralelo sem que uma contamine a outra

async def explore_hypotheses(agent: Agent, base_analysis: str):
    # Fork 1: Cenario otimista
    optimistic_session = fork_session(
        agent=agent,
        base_context=base_analysis,
        additional_prompt="Considerando o cenario OTIMISTA: crescimento acelerado, "
                         "regulacao favoravel, investimento externo. Quais sao as "
                         "projecoes para 2030?"
    )

    # Fork 2: Cenario pessimista
    pessimistic_session = fork_session(
        agent=agent,
        base_context=base_analysis,
        additional_prompt="Considerando o cenario PESSIMISTA: desaceleracao economica, "
                         "barreiras regulatorias, competicao internacional. Quais sao as "
                         "projecoes para 2030?"
    )

    # Ambos partem do MESMO baseline (base_analysis)
    # mas seguem caminhos independentes
    # Um fork NAO ve o que o outro fork esta fazendo

    result_optimistic = await optimistic_session.run()
    result_pessimistic = await pessimistic_session.run()

    return result_optimistic, result_pessimistic
```

### Implementacao em Go / Go Implementation

```go
package main

import (
	"context"
	"fmt"
	"sync"

	"github.com/anthropics/anthropic-sdk-go"
)

// ForkResult armazena o resultado de um branch do fork.
type ForkResult struct {
	Scenario string
	Content  string
	Err      error
}

// forkSession cria um branch independente com contexto base + prompt adicional.
// Cada branch executa de forma independente via goroutine.
func forkSession(
	ctx context.Context,
	client *anthropic.Client,
	systemPrompt string,
	baseContext string,
	additionalPrompt string,
) (*anthropic.Message, error) {
	combinedPrompt := fmt.Sprintf(
		"CONTEXTO BASE:\n%s\n\nTAREFA ADICIONAL:\n%s",
		baseContext, additionalPrompt,
	)

	message, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:    anthropic.ModelClaudeSonnet4_20250514,
		MaxTokens: 4096,
		System: []anthropic.TextBlockParam{
			anthropic.NewTextBlock(systemPrompt),
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				anthropic.NewTextBlock(combinedPrompt),
			),
		},
	})
	return message, err
}

func exploreHypotheses(baseAnalysis string) (optimistic, pessimistic ForkResult) {
	client := anthropic.NewClient()
	ctx := context.TODO()

	systemPrompt := `Voce e um analista de cenarios.
Analise o cenario proposto com dados quantitativos, fundamentando
cada projecao com dados da pesquisa base.`

	var wg sync.WaitGroup
	wg.Add(2)

	// Fork 1: Cenario otimista (goroutine independente)
	go func() {
		defer wg.Done()
		msg, err := forkSession(ctx, client, systemPrompt, baseAnalysis,
			`Considerando o cenario OTIMISTA: crescimento acelerado,
regulacao favoravel, investimento externo. Quais sao as
projecoes para 2030?`)
		optimistic = ForkResult{Scenario: "bull", Err: err}
		if err == nil {
			for _, block := range msg.Content {
				if block.Type == "text" {
					optimistic.Content += block.Text
				}
			}
		}
	}()

	// Fork 2: Cenario pessimista (goroutine independente)
	go func() {
		defer wg.Done()
		msg, err := forkSession(ctx, client, systemPrompt, baseAnalysis,
			`Considerando o cenario PESSIMISTA: desaceleracao economica,
barreiras regulatorias, competicao internacional. Quais sao as
projecoes para 2030?`)
		pessimistic = ForkResult{Scenario: "bear", Err: err}
		if err == nil {
			for _, block := range msg.Content {
				if block.Type == "text" {
					pessimistic.Content += block.Text
				}
			}
		}
	}()

	wg.Wait()
	// Ambos partem do MESMO baseline (baseAnalysis)
	// mas seguem caminhos independentes — um fork NAO ve o que o outro fez
	return optimistic, pessimistic
}
```

**Quando usar fork_session:**
- Explorar hipoteses alternativas a partir de mesma base
- Testar diferentes abordagens de analise em paralelo
- Criar cenarios "e se" sem contaminar a analise principal

**Principio chave:** Cada branch e independente apos o fork. Mudancas em um branch nao afetam o outro.

---

## Armadilhas do Exame

### Armadilha 1: Contexto sem Metadados

O exame apresentara cenarios onde o relatorio final esta correto em conteudo mas falta atribuicao de fontes. A causa raiz e SEMPRE a passagem de contexto entre subagentes que nao incluiu metadados estruturados.

**Sinal no exame:** "O subagente de pesquisa web funciona corretamente. O subagente de analise de docs funciona corretamente. Mas o relatorio final nao tem referencias."

**Resposta:** O problema esta na passagem de contexto do coordenador para o subagente de sintese - os metadados (URLs, nomes de documentos, paginas) nao foram incluidos.

### Armadilha 2: Instrucoes Passo-a-Passo no Coordenador

Se uma opcao de resposta sugere dar instrucoes rigidas ao coordenador ("primeiro faca X, depois Y, depois Z"), essa opcao provavelmente esta errada. O padrao correto e definir objetivos e criterios de qualidade.

### Armadilha 3: Esquecer allowedTools: ["Task"]

Se o cenario descreve um coordenador que "nao consegue delegar" ou "tenta fazer tudo sozinho", verifique se a ferramenta Task esta nas allowedTools do coordenador.

### Armadilha 4: Confundir fork_session com Comunicacao entre Subagentes

`fork_session` cria branches independentes - eles NAO se comunicam. Se o exame perguntar sobre fork_session com branches que "compartilham descobertas", a resposta esta errada.

---

## Lab Pratico (70%)

### Lab 1: Diagnosticando Perda de Metadados

**Cenario:** Voce e o tech lead responsavel por um sistema multi-agente de pesquisa. O sistema tem 3 subagentes:

1. **web_search_agent** - Busca informacoes na web
2. **doc_analysis_agent** - Analisa documentos internos
3. **synthesis_agent** - Gera relatorio final

O usuario reportou: "O relatorio sobre 'tendencias de IA em 2026' esta otimo em conteudo, mas nenhuma afirmacao tem fonte. Nao consigo verificar nenhum dado."

**Logs do sistema:**

```
[WEB_SEARCH] Query: "AI trends 2026"
[WEB_SEARCH] Found: 8 results
[WEB_SEARCH] Result: {
  "findings": [
    {
      "content": "O mercado global de IA deve atingir $500B em 2026",
      "source_url": "https://statista.com/ai-market-2026",
      "source_name": "Statista",
      "access_date": "2026-03-15"
    },
    {
      "content": "85% das empresas Fortune 500 usam IA generativa",
      "source_url": "https://mckinsey.com/ai-adoption-2026",
      "source_name": "McKinsey Global Survey",
      "access_date": "2026-03-15"
    }
  ]
}

[DOC_ANALYSIS] Document: internal-ai-strategy-2026.pdf
[DOC_ANALYSIS] Result: {
  "findings": [
    {
      "content": "Nossa empresa investiu R$50M em IA em 2025",
      "document_name": "internal-ai-strategy-2026.pdf",
      "page_number": 12,
      "section": "Investment Summary"
    }
  ]
}

[COORDINATOR] Passing to synthesis_agent:
  "Aqui estao os resultados da pesquisa:
   - O mercado global de IA deve atingir $500B em 2026
   - 85% das empresas Fortune 500 usam IA generativa
   - Nossa empresa investiu R$50M em IA em 2025
   Gere um relatorio executivo sobre tendencias de IA."

[SYNTHESIS] Generating report...
[SYNTHESIS] Result: "Relatorio: Tendencias de IA em 2026
  O mercado global de IA deve atingir $500B em 2026.
  85% das empresas Fortune 500 usam IA generativa.
  Nossa empresa investiu R$50M em IA em 2025."
```

**Exercicio - Analise detalhada:**

1. Os subagentes de pesquisa e analise funcionaram corretamente? Justifique com evidencia dos logs.
2. Onde exatamente o problema ocorreu? Aponte a linha especifica do log.
3. Qual informacao foi perdida na passagem de contexto?
4. Reescreva a passagem de contexto do coordenador para o synthesis_agent de forma correta.

<details>
<summary>Clique para ver a analise completa</summary>

1. **SIM, os subagentes funcionaram corretamente.** Evidencia:
   - web_search retornou dados com source_url, source_name e access_date
   - doc_analysis retornou dados com document_name, page_number e section
   - Ambos usaram formato estruturado com metadados

2. **O problema esta na linha `[COORDINATOR] Passing to synthesis_agent:`**
   O coordenador extraiu APENAS o conteudo textual e descartou todos os metadados ao construir o prompt para o synthesis_agent.

3. **Informacao perdida:**
   - source_url de cada finding web
   - source_name de cada finding web
   - access_date de cada finding web
   - document_name do finding de docs
   - page_number do finding de docs
   - section do finding de docs

4. **Passagem de contexto corrigida:**
```
[COORDINATOR] Passing to synthesis_agent:
  "Aqui estao os resultados da pesquisa com metadados completos.
   IMPORTANTE: Cada afirmacao no relatorio DEVE referenciar sua fonte.

   DADOS DA PESQUISA WEB:
   {
     "findings": [
       {
         "content": "O mercado global de IA deve atingir $500B em 2026",
         "source_url": "https://statista.com/ai-market-2026",
         "source_name": "Statista",
         "access_date": "2026-03-15"
       },
       {
         "content": "85% das empresas Fortune 500 usam IA generativa",
         "source_url": "https://mckinsey.com/ai-adoption-2026",
         "source_name": "McKinsey Global Survey",
         "access_date": "2026-03-15"
       }
     ]
   }

   DADOS DE DOCUMENTOS INTERNOS:
   {
     "findings": [
       {
         "content": "Nossa empresa investiu R$50M em IA em 2025",
         "document_name": "internal-ai-strategy-2026.pdf",
         "page_number": 12,
         "section": "Investment Summary"
       }
     ]
   }

   Gere um relatorio executivo sobre tendencias de IA.
   Formato de referencia: [Fonte, URL ou documento, data/pagina]"
```

</details>

---

### Lab 2: Implementando Subagentes com o Agent SDK

**Objetivo:** Implementar um sistema multi-agente completo usando Task e passagem de contexto estruturado.

```python
from anthropic.agent import Agent

# === EXERCICIO: Complete as definicoes dos subagentes ===

# Subagente 1: Pesquisa web
web_researcher = Agent(
    name="web_researcher",
    description="Pesquisa informacoes na web e retorna dados com metadados de fonte",
    system_prompt="""Voce e um pesquisador web meticuloso.

    REGRAS:
    1. Para CADA informacao encontrada, retorne em formato JSON:
       {
         "content": "o dado encontrado",
         "metadata": {
           "source_url": "URL completa",
           "source_name": "nome do site/publicacao",
           "access_date": "data de acesso",
           "relevant_excerpt": "trecho exato da fonte"
         }
       }
    2. NUNCA retorne dados sem fonte
    3. Se nao encontrar fonte confiavel, retorne:
       {"content": "...", "metadata": {"confidence": "low", "note": "fonte nao verificada"}}
    """,
    tools=["web_search", "read_url"]
)

# Subagente 2: Analise de documentos
doc_analyst = Agent(
    name="doc_analyst",
    description="Analisa documentos e extrai informacoes com referencia precisa",
    system_prompt="""Voce e um analista de documentos preciso.

    REGRAS:
    1. Para CADA informacao extraida, retorne em formato JSON:
       {
         "content": "o dado extraido",
         "metadata": {
           "document_name": "nome do arquivo",
           "page_number": 42,
           "section": "nome da secao",
           "direct_quote": "citacao direta do trecho"
         }
       }
    2. Distinga entre dados fatuais e interpretacoes do autor
    3. Indique nivel de confianca para cada extracao
    """,
    tools=["read_document", "search_documents"]
)

# Subagente 3: Sintetizador
synthesizer = Agent(
    name="synthesizer",
    description="Sintetiza dados de multiplas fontes em relatorio com referencias",
    system_prompt="""Voce e um redator tecnico.

    REGRAS:
    1. Toda afirmacao fatual DEVE ter referencia: [Fonte, URL/doc, pagina/data]
    2. Se uma informacao nos dados recebidos NAO tem metadados de fonte,
       marque como [FONTE NAO DISPONIVEL - VERIFICAR]
    3. Organize por secoes tematicas
    4. Inclua secao "Referencias" no final com lista completa de fontes
    """,
    tools=[]
)

# Coordenador
coordinator = Agent(
    name="coordinator",
    description="Coordena pesquisa multi-agente com passagem de contexto estruturado",
    system_prompt="""Voce e um coordenador de pesquisa.

    RESPONSABILIDADES:
    1. Decomponha o topico em TODAS as subdimensoes relevantes
    2. Delegue pesquisa aos subagentes apropriados
    3. Ao repassar resultados entre subagentes, PRESERVE TODOS OS METADADOS
       (URLs, nomes de documentos, paginas, datas)
    4. Passe contexto em formato JSON estruturado
    5. Defina objetivos de pesquisa e criterios de qualidade

    IMPORTANTE: NUNCA remova metadados dos resultados ao repassar contexto.
    Os metadados sao tao importantes quanto o conteudo.

    CRITERIOS DE QUALIDADE:
    - Cobertura: todas as subdimensoes do topico
    - Fonte: toda afirmacao com referencia verificavel
    - Atualidade: dados de 2024-2026 quando possivel
    """,
    tools=["Task"],
    subagents=[web_researcher, doc_analyst, synthesizer]
)
```

### Implementacao em Go / Go Implementation

```go
package main

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"
)

// Finding representa um dado encontrado por um subagente, com metadados.
type Finding struct {
	Content  string   `json:"content"`
	Metadata Metadata `json:"metadata"`
}

// Metadata contem informacoes de rastreabilidade da fonte.
type Metadata struct {
	SourceURL      string  `json:"source_url,omitempty"`
	SourceName     string  `json:"source_name,omitempty"`
	AccessDate     string  `json:"access_date,omitempty"`
	RelevantExcerpt string `json:"relevant_excerpt,omitempty"`
	DocumentName   string  `json:"document_name,omitempty"`
	PageNumber     *int    `json:"page_number,omitempty"`
	Section        string  `json:"section,omitempty"`
	DirectQuote    string  `json:"direct_quote,omitempty"`
	Confidence     string  `json:"confidence,omitempty"`
	Note           string  `json:"note,omitempty"`
}

// SubagentConfig define a configuracao de um subagente.
type SubagentConfig struct {
	Name         string
	Description  string
	SystemPrompt string
	Tools        []string
}

// MultiAgentSystem agrupa o coordenador e seus subagentes.
type MultiAgentSystem struct {
	Coordinator SubagentConfig
	Subagents   map[string]SubagentConfig
	Client      *anthropic.Client
}

// NewMultiAgentSystem cria o sistema multi-agente completo.
func NewMultiAgentSystem() *MultiAgentSystem {
	return &MultiAgentSystem{
		Client: anthropic.NewClient(),
		Coordinator: SubagentConfig{
			Name:        "coordinator",
			Description: "Coordena pesquisa multi-agente com passagem de contexto estruturado",
			SystemPrompt: `Voce e um coordenador de pesquisa.

RESPONSABILIDADES:
1. Decomponha o topico em TODAS as subdimensoes relevantes
2. Delegue pesquisa aos subagentes apropriados
3. Ao repassar resultados entre subagentes, PRESERVE TODOS OS METADADOS
   (URLs, nomes de documentos, paginas, datas)
4. Passe contexto em formato JSON estruturado
5. Defina objetivos de pesquisa e criterios de qualidade

IMPORTANTE: NUNCA remova metadados dos resultados ao repassar contexto.
Os metadados sao tao importantes quanto o conteudo.`,
			Tools: []string{"Task"},
		},
		Subagents: map[string]SubagentConfig{
			"web_researcher": {
				Name:        "web_researcher",
				Description: "Pesquisa informacoes na web e retorna dados com metadados de fonte",
				SystemPrompt: `Voce e um pesquisador web meticuloso.

REGRAS:
1. Para CADA informacao encontrada, retorne em formato JSON com content e metadata
2. NUNCA retorne dados sem fonte
3. Se nao encontrar fonte confiavel, indique confidence: "low"`,
				Tools: []string{"web_search", "read_url"},
			},
			"doc_analyst": {
				Name:        "doc_analyst",
				Description: "Analisa documentos e extrai informacoes com referencia precisa",
				SystemPrompt: `Voce e um analista de documentos preciso.

REGRAS:
1. Para CADA informacao extraida, retorne em formato JSON com content e metadata
2. Distinga entre dados fatuais e interpretacoes do autor
3. Indique nivel de confianca para cada extracao`,
				Tools: []string{"read_document", "search_documents"},
			},
			"synthesizer": {
				Name:        "synthesizer",
				Description: "Sintetiza dados de multiplas fontes em relatorio com referencias",
				SystemPrompt: `Voce e um redator tecnico.

REGRAS:
1. Toda afirmacao fatual DEVE ter referencia: [Fonte, URL/doc, pagina/data]
2. Se uma informacao NAO tem metadados de fonte, marque como [FONTE NAO DISPONIVEL]
3. Organize por secoes tematicas
4. Inclua secao "Referencias" no final`,
				Tools: []string{},
			},
		},
	}
}

// InvokeSubagent executa um subagente com o prompt dado.
func (m *MultiAgentSystem) InvokeSubagent(ctx context.Context, agentName, prompt string) (*anthropic.Message, error) {
	sub, ok := m.Subagents[agentName]
	if !ok {
		return nil, fmt.Errorf("subagente %q nao encontrado", agentName)
	}

	return m.Client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:    anthropic.ModelClaudeSonnet4_20250514,
		MaxTokens: 4096,
		System: []anthropic.TextBlockParam{
			anthropic.NewTextBlock(sub.SystemPrompt),
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
}

// FormatResearchWithMetadata formata findings preservando metadados.
func FormatResearchWithMetadata(findings []Finding) string {
	var result string
	for _, f := range findings {
		result += fmt.Sprintf("- %s\n", f.Content)
		if f.Metadata.SourceURL != "" {
			result += fmt.Sprintf("  Fonte: %s (%s)\n", f.Metadata.SourceName, f.Metadata.SourceURL)
		}
		if f.Metadata.AccessDate != "" {
			result += fmt.Sprintf("  Acesso: %s\n", f.Metadata.AccessDate)
		}
		if f.Metadata.DocumentName != "" {
			result += fmt.Sprintf("  Documento: %s", f.Metadata.DocumentName)
			if f.Metadata.PageNumber != nil {
				result += fmt.Sprintf(", p.%d", *f.Metadata.PageNumber)
			}
			result += "\n"
		}
		if f.Metadata.DirectQuote != "" {
			result += fmt.Sprintf("  Citacao: %q\n", f.Metadata.DirectQuote)
		}
	}
	return result
}
```

**Exercicio:** Trace o fluxo completo para a tarefa "Pesquise sobre o mercado de veiculos eletricos no Brasil":

1. Que decomposicao o coordenador deveria fazer?
2. Quais subagentes seriam acionados e em que ordem?
3. Como o coordenador passaria os resultados do web_researcher para o synthesizer?
4. Quais metadados NAO podem ser perdidos nessa passagem?

<details>
<summary>Clique para ver a resposta</summary>

1. **Decomposicao:**
   - Vendas e market share de EVs no Brasil
   - Infraestrutura de recarga
   - Politicas governamentais e incentivos fiscais
   - Montadoras atuando no mercado brasileiro
   - Comparacao de precos EV vs combustao
   - Projecoes de crescimento para 2026-2030

2. **Subagentes e ordem:**
   - **Paralelo:** web_researcher para cada subdimensao (6 Tasks simultaneas)
   - **Sequencial depois:** doc_analyst se houver documentos internos relevantes
   - **Por ultimo:** synthesizer recebendo TODOS os resultados com metadados

3. **Passagem de contexto:**
```json
{
  "task": "Sintetize um relatorio sobre veiculos eletricos no Brasil",
  "web_research_results": [
    {
      "topic": "vendas_market_share",
      "findings": [
        {
          "content": "Vendas de EVs cresceram 120% em 2025",
          "metadata": {
            "source_url": "https://anfavea.com.br/ev-2025",
            "source_name": "ANFAVEA",
            "access_date": "2026-03-15"
          }
        }
      ]
    }
  ],
  "quality_criteria": {
    "every_claim_must_have_source": true,
    "include_references_section": true,
    "mark_unsourced_claims": "[FONTE NAO DISPONIVEL]"
  }
}
```

4. **Metadados que NAO podem ser perdidos:**
   - source_url (para o leitor verificar)
   - source_name (para credibilidade)
   - access_date (para verificar atualidade)
   - document_name e page_number (para docs internos)
   - relevant_excerpt / direct_quote (para contexto da afirmacao)

</details>

---

### Lab 3: fork_session na Pratica

**Cenario:** Voce esta construindo um sistema de analise de investimentos. Apos a pesquisa inicial sobre uma empresa, o coordenador precisa explorar dois cenarios:

- **Cenario Bull (otimista):** empresa expande para novos mercados
- **Cenario Bear (pessimista):** recessao economica afeta o setor

**Exercicio:** Implemente usando fork_session:

```python
from anthropic.agent import Agent, fork_session

analyst = Agent(
    name="scenario_analyst",
    description="Analisa cenarios de investimento",
    system_prompt="Voce e um analista de investimentos. Analise o cenario proposto com dados quantitativos.",
    tools=["web_search", "calculate"]
)

async def analyze_investment(company: str, base_research: dict):
    """
    Dado o resultado da pesquisa base, cria dois forks
    para explorar cenarios bull e bear em paralelo.
    """
    # Monta o contexto base que ambos os forks compartilham
    base_context = f"""
    Empresa: {company}
    Dados da pesquisa base:
    {format_research_with_metadata(base_research)}
    """

    # Fork para cenario bull
    bull_session = fork_session(
        agent=analyst,
        base_context=base_context,
        additional_prompt="""
        Analise o CENARIO OTIMISTA (Bull Case):
        - Empresa expande para novos mercados com sucesso
        - Setor cresce acima da media
        - Regulacao favoravel
        Projete: receita, margem, valuation para 3 anos.
        Fundamente cada projecao com dados da pesquisa base.
        """
    )

    # Fork para cenario bear
    bear_session = fork_session(
        agent=analyst,
        base_context=base_context,
        additional_prompt="""
        Analise o CENARIO PESSIMISTA (Bear Case):
        - Recessao economica no setor
        - Competicao intensificada
        - Mudancas regulatorias desfavoraveis
        Projete: receita, margem, valuation para 3 anos.
        Fundamente cada projecao com dados da pesquisa base.
        """
    )

    # Executa em paralelo - cada fork e independente
    bull_result, bear_result = await asyncio.gather(
        bull_session.run(),
        bear_session.run()
    )

    return {
        "bull_case": bull_result,
        "bear_case": bear_result,
        "base_research": base_research
    }

def format_research_with_metadata(research: dict) -> str:
    """
    EXERCICIO: Implemente esta funcao.
    Deve formatar os dados de pesquisa preservando metadados.
    """
    # Sua implementacao aqui
    pass
```

**Perguntas de reflexao:**

1. Por que os dois forks NAO devem ver os resultados um do outro?
2. O que aconteceria se voce usasse o mesmo session (sem fork) para ambos os cenarios?
3. Por que `base_context` e passado para ambos os forks?
4. Implemente a funcao `format_research_with_metadata`.

<details>
<summary>Clique para ver as respostas</summary>

1. **Forks independentes evitam contaminacao.** Se o fork bull visse que o cenario bear projeta queda de 30%, isso influenciaria sua analise otimista. Cada cenario deve ser explorado de forma pura, sem bias do outro.

2. **Sem fork, o cenario bear seria contaminado pelo bull.** O historico da conversa conteria a analise otimista, fazendo o modelo amenizar as projecoes pessimistas ("mas conforme vimos no cenario otimista..."). O resultado seria dois cenarios que convergem ao inves de divergir.

3. **base_context e o ponto de partida compartilhado.** Ambos os cenarios devem partir dos mesmos dados factuais da pesquisa. A divergencia comeca nas premissas (otimista vs pessimista), nao nos dados base.

4. **Implementacao:**
```python
def format_research_with_metadata(research: dict) -> str:
    output = []
    for finding in research.get("findings", []):
        entry = f"- {finding['content']}"
        meta = finding.get("metadata", {})
        if meta.get("source_url"):
            entry += f"\n  Fonte: {meta['source_name']} ({meta['source_url']})"
        if meta.get("access_date"):
            entry += f"\n  Acesso: {meta['access_date']}"
        if meta.get("document_name"):
            entry += f"\n  Documento: {meta['document_name']}"
        if meta.get("page_number"):
            entry += f", p.{meta['page_number']}"
        if meta.get("direct_quote"):
            entry += f"\n  Citacao: \"{meta['direct_quote']}\""
        output.append(entry)
    return "\n".join(output)
```

</details>

---

### Lab 4: Cenario Completo de Debugging

**Cenario:** Sistema multi-agente para analise de compliance. O sistema tem:

- **coordinator**: orquestra a analise
- **regulation_researcher**: busca regulacoes aplicaveis
- **company_analyzer**: analisa praticas da empresa
- **gap_analyst**: identifica lacunas entre regulacao e pratica
- **report_writer**: gera relatorio final

**Bug reportado:** "O relatorio de compliance identifica corretamente as regulacoes e as praticas da empresa, mas a analise de lacunas (gaps) esta vazia - o gap_analyst diz que nao encontrou informacoes suficientes para comparar."

**Logs:**

```
[COORDINATOR] Task: "Analise compliance da empresa XYZ com LGPD"

[COORDINATOR] Spawning regulation_researcher:
  "Pesquise todos os requisitos da LGPD aplicaveis a empresas de tecnologia"
[REGULATION_RESEARCHER] Result: {
  "findings": [
    {"content": "Art. 7 - bases legais para tratamento",
     "metadata": {"source": "LGPD", "article": "7", "url": "planalto.gov.br/..."}},
    {"content": "Art. 46 - medidas de seguranca",
     "metadata": {"source": "LGPD", "article": "46", "url": "planalto.gov.br/..."}}
  ]
}

[COORDINATOR] Spawning company_analyzer:
  "Analise as praticas de privacidade da empresa XYZ"
[COMPANY_ANALYZER] Result: {
  "findings": [
    {"content": "Empresa usa consentimento como base legal",
     "metadata": {"document": "privacy-policy.pdf", "page": 3}},
    {"content": "Criptografia AES-256 em dados em repouso",
     "metadata": {"document": "security-report.pdf", "page": 15}}
  ]
}

[COORDINATOR] Spawning gap_analyst:
  "Identifique lacunas de compliance"          ← PROBLEMA AQUI
[GAP_ANALYST] Result: "Informacoes insuficientes para realizar analise de gaps.
  Nao recebi dados sobre regulacoes nem sobre praticas da empresa."
```

**Exercicio:**

1. Identifique a causa raiz exata.
2. O que o coordenador deveria ter incluido no prompt do gap_analyst?
3. Reescreva o comando do coordenador para o gap_analyst.

<details>
<summary>Clique para ver a resposta</summary>

1. **Causa raiz:** O coordenador spawnnou o gap_analyst com o prompt "Identifique lacunas de compliance" SEM incluir os resultados dos dois subagentes anteriores. O gap_analyst comeca com folha em branco - nao tem acesso aos dados do regulation_researcher nem do company_analyzer.

2. **O coordenador deveria ter incluido:**
   - Resultado completo (com metadados) do regulation_researcher
   - Resultado completo (com metadados) do company_analyzer
   - Instrucao clara de que a tarefa e comparar regulacao vs pratica

3. **Prompt corrigido:**
```
[COORDINATOR] Spawning gap_analyst:
  "Identifique lacunas entre os requisitos regulatorios da LGPD
   e as praticas atuais da empresa XYZ.

   REQUISITOS REGULATORIOS (da pesquisa de regulacao):
   {
     'findings': [
       {'content': 'Art. 7 - bases legais para tratamento',
        'metadata': {'source': 'LGPD', 'article': '7', 'url': 'planalto.gov.br/...'}},
       {'content': 'Art. 46 - medidas de seguranca',
        'metadata': {'source': 'LGPD', 'article': '46', 'url': 'planalto.gov.br/...'}}
     ]
   }

   PRATICAS DA EMPRESA (da analise da empresa):
   {
     'findings': [
       {'content': 'Empresa usa consentimento como base legal',
        'metadata': {'document': 'privacy-policy.pdf', 'page': 3}},
       {'content': 'Criptografia AES-256 em dados em repouso',
        'metadata': {'document': 'security-report.pdf', 'page': 15}}
     ]
   }

   Para cada requisito, identifique:
   - Status: CONFORME / NAO CONFORME / PARCIAL / NAO AVALIADO
   - Evidencia da pratica que suporta a avaliacao
   - Referencia ao artigo regulatorio especifico
   - Recomendacao de remediacao se NAO CONFORME"
```

</details>

---

## Questoes de Simulado

### Questao 1

Um sistema multi-agente produz relatorios de pesquisa. O subagente de pesquisa web retorna dados com URLs e datas. O subagente de analise de documentos retorna dados com nomes de arquivo e numeros de pagina. O relatorio final do subagente de sintese contem afirmacoes corretas mas sem nenhuma atribuicao de fonte. Qual e a causa mais provavel?

A) O subagente de sintese tem um bug em seu system prompt que o faz ignorar metadados de fonte ao gerar o relatorio.

B) O coordenador passou apenas o conteudo textual dos resultados ao subagente de sintese, descartando os metadados de fonte (URLs, nomes de documento, paginas) na passagem de contexto.

C) Os subagentes de pesquisa e analise retornaram dados sem metadados, e o coordenador nao pode repassar informacoes que nao recebeu.

D) O subagente de sintese nao tem acesso a ferramentas de busca, entao nao pode verificar as fontes por conta propria e por isso omite as referencias.

<details>
<summary>Resposta</summary>

**B)** O coordenador passou apenas o conteudo textual dos resultados ao subagente de sintese, descartando os metadados de fonte (URLs, nomes de documento, paginas) na passagem de contexto.

**Por que as outras estao erradas:**
- **A)** O cenario diz que os subagentes de pesquisa retornaram dados COM metadados. Se o sintetizador nao os recebeu, nao e culpa do seu system prompt - ele nao pode referenciar fontes que nao foram passadas.
- **C)** O cenario explicita que web_search retorna URLs/datas e doc_analysis retorna nomes/paginas. Os metadados existem na saida dos subagentes - o problema e que se perderam no caminho.
- **D)** O sintetizador nao precisa de ferramentas de busca - ele precisa que os DADOS ja venham com metadados. Sua funcao e organizar e referenciar, nao pesquisar novamente.

</details>

---

### Questao 2

Um coordenador de sistema multi-agente usa o seguinte system prompt:

```
1. Use o subagente web_search para buscar "energia solar Brasil custo"
2. Use o subagente doc_reader para ler relatorio-anual.pdf paginas 10-15
3. Use o subagente writer para criar o relatorio com os resultados
```

Um colega sugere trocar para:

```
Pesquise sobre energia renovavel no Brasil.
Objetivo: relatorio abrangente cobrindo custos, eficiencia e adocao.
Criterios: dados de 2024-2026, fontes oficiais, minimo 5 tipos de energia.
```

Por que a segunda abordagem e preferivel?

A) A segunda abordagem e mais curta e economiza tokens, reduzindo custo da API.

B) A segunda abordagem define objetivos e criterios de qualidade, permitindo que o coordenador (LLM) adapte sua estrategia dinamicamente com base nos resultados encontrados.

C) A primeira abordagem e realmente melhor porque garante execucao deterministica e reprodutivel, essencial para sistemas de producao.

D) A segunda abordagem funciona melhor porque LLMs nao conseguem seguir instrucoes numeradas passo-a-passo.

<details>
<summary>Resposta</summary>

**B)** A segunda abordagem define objetivos e criterios de qualidade, permitindo que o coordenador (LLM) adapte sua estrategia dinamicamente com base nos resultados encontrados.

**Por que as outras estao erradas:**
- **A)** Economia de tokens nao e a razao principal. A segunda abordagem pode ate gerar mais tokens conforme o coordenador planeja e adapta. O beneficio e flexibilidade, nao economia.
- **C)** Execucao deterministica nao e vantagem quando o cenario e dinamico. Se a busca "energia solar Brasil custo" retorna zero resultados, o script rigido nao tem como adaptar. O coordenador com objetivos tentaria termos alternativos automaticamente.
- **D)** LLMs conseguem sim seguir instrucoes numeradas. O problema nao e capacidade, e que instrucoes rigidas impedem adaptacao quando a situacao real diverge do previsto.

</details>

---

### Questao 3

Um desenvolvedor configura um coordenador de sistema multi-agente assim:

```python
coordinator = Agent(
    name="coordinator",
    tools=["web_search", "read_document"],  # Note: sem "Task"
    subagents=[researcher, analyst, writer]
)
```

O sistema nao delega trabalho aos subagentes. O coordenador tenta fazer toda a pesquisa e analise sozinho. Qual e a causa?

A) Os subagentes nao foram registrados corretamente e o coordenador nao os reconhece.

B) O system prompt do coordenador nao inclui instrucoes para delegar trabalho.

C) A ferramenta "Task" nao esta em `tools` do coordenador, entao ele nao consegue spawnar subagentes mesmo tendo-os definidos em `subagents`.

D) O coordenador precisa de mais ferramentas alem de "Task" para poder delegar - ele precisa de "Spawn" e "Delegate" tambem.

<details>
<summary>Resposta</summary>

**C)** A ferramenta "Task" nao esta em `tools` do coordenador, entao ele nao consegue spawnar subagentes mesmo tendo-os definidos em `subagents`.

**Por que as outras estao erradas:**
- **A)** Os subagentes estao listados em `subagents=[researcher, analyst, writer]` - estao registrados. O problema e que o coordenador nao tem a ferramenta para CHAMA-LOS.
- **B)** Mesmo com instrucoes no system prompt, sem a ferramenta "Task" o coordenador nao tem MECANISMO para delegar. E como dizer a alguem "ligue para o joao" mas nao dar telefone.
- **D)** "Spawn" e "Delegate" nao sao ferramentas reais do Agent SDK. A unica ferramenta necessaria para spawnar subagentes e "Task".

</details>

---

### Questao 4

Qual afirmacao sobre `fork_session` e CORRETA?

A) `fork_session` cria branches que compartilham um pool de memoria comum, permitindo que um branch acesse descobertas do outro em tempo real.

B) `fork_session` cria branches independentes a partir de um mesmo ponto base, onde cada branch segue seu proprio caminho sem afetar os outros.

C) `fork_session` e usado para dividir uma tarefa entre multiplos subagentes que depois sincronizam seus resultados automaticamente.

D) `fork_session` permite que o coordenador execute subagentes em sequencia, passando o estado completo de um para o proximo.

<details>
<summary>Resposta</summary>

**B)** `fork_session` cria branches independentes a partir de um mesmo ponto base, onde cada branch segue seu proprio caminho sem afetar os outros.

**Por que as outras estao erradas:**
- **A)** Branches de fork_session sao INDEPENDENTES - nao compartilham pool de memoria e nao acessam descobertas um do outro. Esse isolamento e o ponto central do fork.
- **C)** fork_session nao e para dividir tarefas entre subagentes (isso e o que Task faz). fork_session cria copias independentes de um mesmo contexto para explorar caminhos diferentes. Nao ha sincronizacao automatica.
- **D)** fork_session cria branches PARALELOS, nao sequenciais. Execucao sequencial com passagem de estado e responsabilidade do coordenador usando Task, nao fork_session.

</details>

---

### Questao 5

Em um sistema multi-agente, o coordenador precisa passar resultados do subagente A para o subagente B. O subagente A retornou:

```json
{
  "content": "Taxa de inflacao: 4.5%",
  "metadata": {"source": "IBGE", "url": "ibge.gov.br/ipca", "date": "2026-03"}
}
```

O coordenador passa para o subagente B: `"A taxa de inflacao e 4.5%."`

O subagente B gera um relatorio com "A taxa de inflacao e 4.5%" sem fonte. O que o coordenador deveria ter feito diferente?

A) Instruir o subagente B a buscar a fonte da taxa de inflacao por conta propria usando suas ferramentas.

B) Passar o resultado completo incluindo metadados (source, url, date) para que o subagente B possa referenciar a fonte no relatorio.

C) Adicionar uma nota no final do prompt dizendo "lembre-se de incluir fontes" sem fornecer os metadados especificos.

D) Configurar o subagente B para herdar automaticamente o contexto do subagente A, eliminando a necessidade de passagem manual.

<details>
<summary>Resposta</summary>

**B)** Passar o resultado completo incluindo metadados (source, url, date) para que o subagente B possa referenciar a fonte no relatorio.

**Por que as outras estao erradas:**
- **A)** Fazer o subagente B buscar novamente e redundante e pode retornar dados diferentes. O subagente A ja encontrou o dado com sua fonte - o coordenador so precisa repassar o pacote completo.
- **C)** "Lembre-se de incluir fontes" sem fornecer os metadados e inutil - o subagente B nao pode inventar fontes que nao recebeu. Ele precisa dos dados concretos (URL, nome, data).
- **D)** Subagentes nao herdam contexto automaticamente - esse e um principio fundamental. Toda passagem de contexto e explicita via coordenador.

</details>

---

## Checkpoint Feynman

Antes de avancar, responda SEM consultar o material:

1. **O que e a ferramenta Task e por que o coordenador precisa te-la em allowedTools?** O que acontece se ela nao estiver la?

2. **Qual a diferenca entre passar apenas conteudo vs conteudo + metadados para um subagente?** De um exemplo concreto mostrando o impacto no relatorio final.

3. **Por que o coordenador deve definir objetivos e criterios em vez de instrucoes passo-a-passo?** Em que cenario instrucoes rigidas falhariam?

4. **Explique fork_session com uma analogia do dia a dia.** Quando dois branches precisam ser independentes e por que?

5. **Use a analogia dos pesquisadores e do professor:** O que acontece quando o professor passa para o Pesquisador C apenas os numeros, sem dizer de onde vieram?

Se voce nao conseguiu responder alguma pergunta com confianca, releia a secao correspondente antes de prosseguir.

<details>
<summary>Gabarito resumido</summary>

1. **Task** e a ferramenta que permite ao coordenador spawnar subagentes. Sem ela em allowedTools, o coordenador nao consegue delegar trabalho - ele tenta fazer tudo sozinho com as ferramentas que tem, resultando em qualidade inferior e sem os beneficios de especialização.

2. **Apenas conteudo:** "PIB cresceu 2.8%." -> Relatorio diz "PIB cresceu 2.8%" sem fonte. **Conteudo + metadados:** "PIB cresceu 2.8% (IBGE, ibge.gov.br, marco 2026)" -> Relatorio diz "PIB cresceu 2.8% [IBGE, ibge.gov.br]." A diferenca e verificabilidade.

3. Objetivos permitem ao coordenador (LLM) adaptar a estrategia. Se a busca web nao retorna resultados, ele pode tentar termos alternativos. Com instrucoes rigidas ("busque X"), ele nao tem flexibilidade para mudar o plano. Falha: instrucao diz "leia pagina 10" mas a informacao esta na pagina 22.

4. **Analogia:** fork_session e como fotocopiar uma prova preenchida ate a questao 5 e dar para duas pessoas diferentes completarem da questao 6 em diante. Cada pessoa segue seu raciocinio independente a partir do mesmo ponto. Uma nao ve o que a outra escreveu. Independencia evita contaminacao - se estamos testando cenarios otimista vs pessimista, o otimista nao deve ser influenciado pelo pessimista.

5. Se o professor passa apenas "215 milhoes de habitantes" sem dizer que veio do "Atlas 2025, pagina 42", o Pesquisador C escreve o numero no relatorio mas nao pode colocar referencia. Se o leitor questionar "de onde veio esse dado?", ninguem sabe responder. O professor perdeu a informacao ao fazer a ponte.

</details>
