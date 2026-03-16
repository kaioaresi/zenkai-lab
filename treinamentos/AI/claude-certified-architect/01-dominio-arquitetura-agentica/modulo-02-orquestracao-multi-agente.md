# Modulo 02 - Orquestracao Multi-Agente / Multi-Agent Orchestration

> **Task Statement 1.2** - Dominio 1: Agentic Architecture & Orchestration (27% do exame)

---

## Pergunta Gatilho

Voce construiu um sistema multi-agente para pesquisa. O coordenador delega tarefas para subagentes especializados. O relatorio final sobre "impacto da IA nas industrias criativas" cobre apenas artes visuais. Onde esta o problema: nos subagentes ou no coordenador?

---

## Analogia Feynman

Imagine um editor-chefe de jornal (coordenador) e seus reporteres especializados (subagentes). O editor-chefe recebe a pauta "Impacto da greve dos caminhoneiros no Brasil". Ele decide quais reporteres enviar e para onde:

- Reporter de economia: impacto nos precos
- Reporter de transporte: situacao nas rodovias
- Reporter de saude: falta de medicamentos

Cada reporter trabalha **independente** - o reporter de economia nao sabe o que o de transporte descobriu. Eles nao conversam entre si. Cada um volta com sua materia e entrega ao editor-chefe, que monta a edicao final.

Se o editor-chefe esqueceu de enviar um reporter para cobrir o impacto na agricultura, a falha e do **editor-chefe**, nao dos reporteres. Eles fizeram bem o trabalho que receberam - o problema foi a **decomposicao da pauta**.

E se o reporter de saude precisasse saber dados do reporter de economia para contextualizar? O editor-chefe e quem faz essa ponte - ele pega informacao de um reporter e repassa ao outro. Reporteres NUNCA trocam informacoes diretamente.

---

## Teoria (30%)

### Arquitetura Hub-and-Spoke

O padrao fundamental para sistemas multi-agente e o **hub-and-spoke** (cubo e raios):

```
                    ┌─────────────────┐
                    │   COORDENADOR   │
                    │   (Hub/Centro)  │
                    └───────┬─────────┘
                            │
              ┌─────────────┼─────────────┐
              │             │             │
              ▼             ▼             ▼
        ┌───────────┐ ┌───────────┐ ┌───────────┐
        │ Subagente │ │ Subagente │ │ Subagente │
        │     A     │ │     B     │ │     C     │
        │ (Spoke)   │ │ (Spoke)   │ │ (Spoke)   │
        └───────────┘ └───────────┘ └───────────┘
```

**Regras fundamentais:**

1. **TODA comunicacao flui pelo coordenador.** Subagentes NUNCA se comunicam diretamente entre si.
2. **Subagentes NAO herdam o historico do coordenador.** Cada subagente comeca com uma "folha em branco" - recebe apenas o contexto que o coordenador explicitamente passa.
3. **Subagentes NAO compartilham memoria entre invocacoes.** Se o subagente A roda, termina, e depois o subagente B roda, B nao tem acesso ao que A descobriu (a menos que o coordenador repasse).

### O Que o Diagrama NAO Mostra (Anti-Padrao)

```
        ┌───────────┐     ┌───────────┐
        │ Subagente │ ──► │ Subagente │    ← ERRADO!
        │     A     │ ◄── │     B     │    Comunicacao direta
        └───────────┘     └───────────┘    entre subagentes
```

Este padrao viola o principio de isolamento. Se subagentes conversam diretamente:
- O coordenador perde visibilidade do que esta acontecendo
- Debugging se torna impossivel (quem passou qual informacao?)
- Erros se propagam sem controle entre subagentes

### Responsabilidades do Coordenador

O coordenador e o cerebro do sistema. Suas responsabilidades sao:

| Responsabilidade | Descricao | Exemplo |
|-----------------|-----------|---------|
| **Decomposicao de tarefas** | Dividir o problema em subtarefas | "Impacto da IA" → pesquisa visual arts, musica, escrita, cinema |
| **Selecao de subagentes** | Escolher qual subagente para cada tarefa | Subagente de pesquisa web para dados, subagente de analise para sintese |
| **Passagem de contexto** | Decidir que informacao cada subagente recebe | Passar descobertas do subagente A para o subagente B |
| **Agregacao de resultados** | Combinar outputs dos subagentes em resultado coerente | Montar relatorio final a partir de descobertas individuais |
| **Tratamento de erros** | Decidir o que fazer quando subagente falha | Re-tentar, usar outro subagente, ou seguir sem aquele dado |
| **Roteamento de informacao** | Mover informacao entre subagentes via contexto | Se B precisa do output de A, coordenador inclui no prompt de B |

### O Problema da Decomposicao Estreita

**Este e o cenario mais testado no exame.** Quando o resultado final esta incompleto, o instinto e culpar os subagentes. Mas na maioria dos casos, o problema esta na decomposicao feita pelo coordenador.

**Exemplo classico do exame:**

```
Tarefa: "Analise o impacto da IA nas industrias criativas"

Decomposicao RUIM do coordenador:
  └── Subagente 1: "Pesquise impacto da IA nas artes visuais"
  (Resultado: relatorio cobrindo apenas artes visuais)

Decomposicao BOA do coordenador:
  ├── Subagente 1: "Pesquise impacto da IA nas artes visuais"
  ├── Subagente 2: "Pesquise impacto da IA na musica"
  ├── Subagente 3: "Pesquise impacto da IA na escrita/literatura"
  ├── Subagente 4: "Pesquise impacto da IA no cinema/animacao"
  └── Subagente 5: "Pesquise impacto da IA no design/games"
  (Resultado: relatorio abrangente)
```

**A raiz do problema e sempre o coordenador**, porque:
- Os subagentes fizeram exatamente o que foi pedido
- Nenhum subagente sabe que existem outros subagentes ou outras subtarefas
- A visao completa do problema so existe no coordenador

### Fluxo Completo de uma Requisicao Multi-Agente

```
Usuario: "Faca um relatorio sobre energia renovavel"
         │
         ▼
┌─────────────────────────────────────────────────────────┐
│ COORDENADOR                                             │
│                                                         │
│ 1. Decompoe a tarefa:                                   │
│    - Solar, eolica, geotermica, mare, biomassa          │
│                                                         │
│ 2. Spawna subagentes (em paralelo ou sequencial):       │
│    ┌──────────────────────────────────────────────┐     │
│    │ Subagente "Solar"                            │     │
│    │ Contexto: "Pesquise energia solar: custos,   │     │
│    │  eficiencia, adocao global, tendencias"      │     │
│    │ Ferramentas: [search_web, read_url]          │     │
│    │ Resultado: {...dados sobre solar...}         │     │
│    └──────────────────────────────────────────────┘     │
│    ┌──────────────────────────────────────────────┐     │
│    │ Subagente "Eolica"                           │     │
│    │ Contexto: "Pesquise energia eolica: custos,  │     │
│    │  eficiencia, adocao global, tendencias"      │     │
│    │ Ferramentas: [search_web, read_url]          │     │
│    │ Resultado: {...dados sobre eolica...}        │     │
│    └──────────────────────────────────────────────┘     │
│    (... mais subagentes para cada tipo ...)              │
│                                                         │
│ 3. Agrega resultados de todos os subagentes             │
│                                                         │
│ 4. Gera relatorio final coerente e abrangente           │
└─────────────────────────────────────────────────────────┘
         │
         ▼
Usuario recebe relatorio completo
```

### Isolamento de Contexto - Por Que Importa

Quando o coordenador spawna um subagente:

```
Coordenador tem no historico:
  - Mensagem original do usuario
  - Sua propria analise e plano
  - Resultados de subagentes anteriores
  - 50 mensagens de contexto acumulado

Subagente recebe:
  - APENAS o que o coordenador explicitamente inclui no prompt
  - Nada do historico do coordenador
  - Nada dos outros subagentes (a menos que passado explicitamente)
```

Isso e por design:
- **Seguranca:** Subagentes nao acessam informacoes que nao precisam
- **Foco:** Contexto menor = menos confusao = melhor qualidade
- **Escalabilidade:** Subagentes podem rodar em paralelo sem conflitos

---

## Armadilhas do Exame

### Armadilha 1: Culpar o Subagente por Resultado Incompleto

**Cenario do exame:** "O relatorio sobre IA criativa so cobre artes visuais. Onde esta o problema?"

O exame espera que voce identifique: **o coordenador fez decomposicao estreita**. O subagente de artes visuais fez um trabalho excelente - ele nao tinha como saber que deveria cobrir musica tambem.

### Armadilha 2: Assumir que Subagentes Compartilham Estado

**Cenario do exame:** "O subagente B precisa de dados que o subagente A coletou. Como resolver?"

Resposta ERRADA: "Subagente B acessa os resultados de A diretamente."
Resposta CORRETA: "O coordenador passa os resultados de A no contexto ao spawnar B."

### Armadilha 3: Comunicacao Direta entre Subagentes

Se uma opcao de resposta sugere que subagentes "compartilham informacoes entre si" ou "consultam outros subagentes", essa opcao esta errada. Toda comunicacao passa pelo coordenador.

---

## Lab Pratico (70%)

### Lab 1: Diagnosticando Decomposicao Estreita

**Cenario:** Voce recebeu um bug report do sistema multi-agente de pesquisa:

```
TICKET: Relatorio sobre "energia renovavel" incompleto
DESCRICAO: O usuario pediu um relatorio abrangente sobre energia
renovavel. O sistema produziu um relatorio detalhado cobrindo
apenas energia solar e eolica. Faltou: geotermica, mare/ondas,
biomassa, fusao nuclear.
SUBAGENTES: Todos retornaram resultados de alta qualidade.
```

**Log do sistema:**

```
[COORDENADOR] Recebido: "Faca um relatorio abrangente sobre energia renovavel"
[COORDENADOR] Decomposicao:
  - Tarefa 1: "Pesquise energia solar: custos, eficiencia, tendencias"
  - Tarefa 2: "Pesquise energia eolica: custos, eficiencia, tendencias"
[COORDENADOR] Spawnando subagente_solar...
[SUBAGENTE_SOLAR] Pesquisando... Encontrados 15 artigos relevantes.
[SUBAGENTE_SOLAR] Resultado: {relatorio detalhado sobre solar}
[COORDENADOR] Spawnando subagente_eolica...
[SUBAGENTE_EOLICA] Pesquisando... Encontrados 12 artigos relevantes.
[SUBAGENTE_EOLICA] Resultado: {relatorio detalhado sobre eolica}
[COORDENADOR] Agregando resultados...
[COORDENADOR] Relatorio final gerado.
```

**Exercicio - Responda por escrito:**

1. Onde esta a causa raiz? No coordenador ou nos subagentes?
2. Que evidencia no log comprova sua resposta?
3. Como voce corrigiria o system prompt do coordenador?
4. Os subagentes precisam de alguma correcao?

<details>
<summary>Clique para ver a analise</summary>

1. **Causa raiz: COORDENADOR.** A decomposicao so gerou 2 tarefas (solar e eolica) para um topico que tem pelo menos 6 subtopicos relevantes.

2. **Evidencia no log:** A linha `[COORDENADOR] Decomposicao:` mostra apenas 2 tarefas. Os subagentes retornaram resultados de alta qualidade - o problema nao e a qualidade da pesquisa, e a cobertura.

3. **Correcao do system prompt do coordenador:**
```
Voce e um coordenador de pesquisa. Ao receber um topico:
1. Identifique TODAS as subdimensoes relevantes do topico
2. Para cada subdimensao, crie uma tarefa de pesquisa separada
3. Valide sua decomposicao: pergunte-se "que aspecto importante
   estou deixando de fora?"
4. Para "energia renovavel", considere: solar, eolica, hidrica,
   geotermica, biomassa, mare/ondas, fusao nuclear, hidrogenio verde
```

4. **Os subagentes NAO precisam de correcao.** Eles produziram resultados de alta qualidade para as tarefas que receberam. O problema esta exclusivamente na decomposicao.

</details>

---

### Lab 2: Projetando Roteamento de Informacao

**Cenario:** Voce esta construindo um sistema multi-agente para analise de mercado. O fluxo requer 3 fases:

- **Fase 1:** Subagente de coleta busca dados brutos
- **Fase 2:** Subagente de analise processa os dados (PRECISA dos dados da Fase 1)
- **Fase 3:** Subagente de relatorio gera o documento final (PRECISA da analise da Fase 2)

**Exercicio:** Desenhe o fluxo de dados mostrando como o coordenador roteia informacao entre fases.

**Template para preencher:**

```
Fase 1:
  Coordenador -> Subagente Coleta
    Contexto enviado: [???]
    Resultado retornado: [???]

Fase 2:
  Coordenador -> Subagente Analise
    Contexto enviado: [???]
    Resultado retornado: [???]

Fase 3:
  Coordenador -> Subagente Relatorio
    Contexto enviado: [???]
    Resultado retornado: [???]
```

<details>
<summary>Clique para ver a resposta</summary>

```
Fase 1:
  Coordenador -> Subagente Coleta
    Contexto enviado: "Colete dados de mercado sobre [topico]:
      precos, volumes, tendencias dos ultimos 12 meses"
    Resultado retornado: {dados_brutos: [...], fontes: [...],
      periodo: "2025-2026"}

Fase 2:
  Coordenador -> Subagente Analise
    Contexto enviado: "Analise os seguintes dados de mercado:
      [RESULTADO COMPLETO DA FASE 1]
      Identifique: tendencias, anomalias, correlacoes, previsoes"
    Resultado retornado: {tendencias: [...], anomalias: [...],
      previsoes: [...], confianca: "alta"}

Fase 3:
  Coordenador -> Subagente Relatorio
    Contexto enviado: "Gere um relatorio executivo baseado em:
      DADOS COLETADOS: [RESULTADO DA FASE 1]
      ANALISE: [RESULTADO DA FASE 2]
      Formato: sumario executivo, graficos descritivos,
      recomendacoes, apendice com dados brutos"
    Resultado retornado: {relatorio_final: "..."}
```

**Pontos criticos:**
- Cada subagente recebe APENAS o que precisa via contexto explicito do coordenador
- O subagente de analise nao "puxa" dados do subagente de coleta - o coordenador os entrega
- O subagente de relatorio recebe tanto os dados brutos quanto a analise para poder referenciar ambos
- Se a Fase 1 falhar, o coordenador decide o que fazer (re-tentar, abortar) ANTES de iniciar a Fase 2

</details>

---

### Lab 3: Simulacao de Sistema Multi-Agente

**Objetivo:** Projetar (em pseudocodigo) um sistema multi-agente completo para o cenario abaixo.

**Cenario:** Sistema de due diligence para avaliar uma startup:

```
Entrada: "Avalie a startup XYZ que opera no setor de fintech"

Saida esperada: Relatorio cobrindo:
  - Analise financeira
  - Analise do mercado/competidores
  - Analise tecnologica/produto
  - Analise regulatoria/legal
  - Analise da equipe fundadora
```

**Exercicio:** Complete o pseudocodigo:

### Versao em Python / Python Version

```python
# Definicao dos subagentes
subagentes = {
    "financeiro": {
        "description": "Analisa saude financeira, receitas, burn rate, runway",
        "tools": ["search_web", "read_financial_docs", "calculate"],
        "system_prompt": "Voce e um analista financeiro especializado em startups..."
    },
    "mercado": {
        "description": "???",  # COMPLETE
        "tools": ["???"],       # COMPLETE
        "system_prompt": "???"  # COMPLETE
    },
    "tecnologia": {
        "description": "???",  # COMPLETE
        "tools": ["???"],       # COMPLETE
        "system_prompt": "???"  # COMPLETE
    },
    "regulatorio": {
        "description": "???",  # COMPLETE
        "tools": ["???"],       # COMPLETE
        "system_prompt": "???"  # COMPLETE
    },
    "equipe": {
        "description": "???",  # COMPLETE
        "tools": ["???"],       # COMPLETE
        "system_prompt": "???"  # COMPLETE
    }
}

# System prompt do coordenador
coordinator_prompt = """
Voce e um coordenador de due diligence para investimentos em startups.

Ao receber uma solicitacao de avaliacao:
1. ???  # COMPLETE - O que o coordenador faz primeiro?
2. ???  # COMPLETE - Como decide quais subagentes usar?
3. ???  # COMPLETE - Como agrega os resultados?
4. ???  # COMPLETE - Como trata falhas?
"""

# Fluxo do coordenador
def run_due_diligence(startup_name: str, sector: str):
    # Fase 1: ???  # COMPLETE
    # Fase 2: ???  # COMPLETE
    # Fase 3: ???  # COMPLETE
    pass
```

### Versao em Go / Go Version - Exercicio

```go
package main

// Definicao dos subagentes
type SubAgent struct {
	Description  string
	Tools        []string
	SystemPrompt string
}

var subagentes = map[string]SubAgent{
	"financeiro": {
		Description:  "Analisa saude financeira, receitas, burn rate, runway",
		Tools:        []string{"search_web", "read_financial_docs", "calculate"},
		SystemPrompt: "Voce e um analista financeiro especializado em startups...",
	},
	"mercado": {
		Description:  "???", // COMPLETE
		Tools:        []string{"???"},  // COMPLETE
		SystemPrompt: "???", // COMPLETE
	},
	"tecnologia": {
		Description:  "???", // COMPLETE
		Tools:        []string{"???"},  // COMPLETE
		SystemPrompt: "???", // COMPLETE
	},
	"regulatorio": {
		Description:  "???", // COMPLETE
		Tools:        []string{"???"},  // COMPLETE
		SystemPrompt: "???", // COMPLETE
	},
	"equipe": {
		Description:  "???", // COMPLETE
		Tools:        []string{"???"},  // COMPLETE
		SystemPrompt: "???", // COMPLETE
	},
}

// System prompt do coordenador
const coordinatorPrompt = `
Voce e um coordenador de due diligence para investimentos em startups.

Ao receber uma solicitacao de avaliacao:
1. ???  // COMPLETE - O que o coordenador faz primeiro?
2. ???  // COMPLETE - Como decide quais subagentes usar?
3. ???  // COMPLETE - Como agrega os resultados?
4. ???  // COMPLETE - Como trata falhas?
`

// Fluxo do coordenador
func runDueDiligence(startupName, sector string) error {
	// Fase 1: ???  // COMPLETE
	// Fase 2: ???  // COMPLETE
	// Fase 3: ???  // COMPLETE
	return nil
}
```

<details>
<summary>Clique para ver uma solucao de referencia</summary>

### Versao em Python / Python Version - Solucao

```python
subagentes = {
    "financeiro": {
        "description": "Analisa saude financeira, receitas, burn rate, runway",
        "tools": ["search_web", "read_financial_docs", "calculate"],
        "system_prompt": "Voce e um analista financeiro especializado em startups. Avalie metricas como receita, MRR, burn rate, runway, e unit economics."
    },
    "mercado": {
        "description": "Analisa tamanho de mercado, competidores, posicionamento e tendencias",
        "tools": ["search_web", "read_url", "search_crunchbase"],
        "system_prompt": "Voce e um analista de mercado. Avalie TAM/SAM/SOM, identifique competidores diretos e indiretos, analise posicionamento e tendencias do setor."
    },
    "tecnologia": {
        "description": "Avalia stack tecnologico, inovacao, propriedade intelectual e escalabilidade",
        "tools": ["search_web", "read_url", "search_patents"],
        "system_prompt": "Voce e um CTO experiente. Avalie a tecnologia da startup: stack, patentes, diferencial tecnico, escalabilidade e divida tecnica potencial."
    },
    "regulatorio": {
        "description": "Analisa ambiente regulatorio, compliance e riscos legais",
        "tools": ["search_web", "read_legal_docs"],
        "system_prompt": "Voce e um advogado especializado em fintech. Analise o ambiente regulatorio: licencas necessarias, compliance (LGPD, Banco Central), riscos legais e pendencias."
    },
    "equipe": {
        "description": "Avalia equipe fundadora, experiencia, historico e capacidade de execucao",
        "tools": ["search_web", "search_linkedin"],
        "system_prompt": "Voce e um headhunter executivo. Avalie os fundadores: experiencia anterior, exits, formacao, complementaridade do time e capacidade de atrair talento."
    }
}

coordinator_prompt = """
Voce e um coordenador de due diligence para investimentos em startups.

Ao receber uma solicitacao de avaliacao:
1. Identifique todas as dimensoes de analise relevantes para o setor
   da startup (financeiro, mercado, tecnologia, regulatorio, equipe)
2. Spawne subagentes especializados para cada dimensao, passando
   contexto especifico sobre a startup e o setor
3. Agregue os resultados em um relatorio unificado com:
   - Sumario executivo com score de risco (1-10)
   - Pontos fortes e fracos por dimensao
   - Red flags identificadas
   - Recomendacao final (investir / nao investir / investigar mais)
4. Se um subagente falhar, registre a falha no relatorio como
   "Dimensao nao avaliada: [motivo]" e continue com os demais.
   NAO bloqueie o relatorio inteiro por uma falha parcial.
"""

def run_due_diligence(startup_name: str, sector: str):
    # Fase 1: Coleta paralela - spawna todos os subagentes
    # Todos podem rodar em paralelo pois sao independentes
    resultados = {}
    for nome, config in subagentes.items():
        contexto = f"Avalie a startup {startup_name} (setor: {sector})"
        resultados[nome] = spawn_subagent(
            description=config["description"],
            tools=config["tools"],
            system_prompt=config["system_prompt"],
            task=contexto
        )

    # Fase 2: Coordenador agrega resultados
    # Passa TODOS os resultados para o coordenador sintetizar
    agregacao_prompt = f"""
    Resultados da due diligence para {startup_name}:

    ANALISE FINANCEIRA: {resultados['financeiro']}
    ANALISE DE MERCADO: {resultados['mercado']}
    ANALISE TECNOLOGICA: {resultados['tecnologia']}
    ANALISE REGULATORIA: {resultados['regulatorio']}
    ANALISE DA EQUIPE: {resultados['equipe']}

    Gere o relatorio final consolidado.
    """

    # Fase 3: Gera relatorio final
    return coordinator.generate(agregacao_prompt)
```

### Versao em Go / Go Version - Solucao de referencia

```go
package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/anthropics/anthropic-sdk-go"
)

type SubAgentConfig struct {
	Description  string
	Tools        []anthropic.ToolUnionParam
	SystemPrompt string
}

type SubAgentResult struct {
	Name   string
	Output string
	Err    error
}

var subagentConfigs = map[string]SubAgentConfig{
	"financeiro": {
		Description:  "Analisa saude financeira, receitas, burn rate, runway",
		SystemPrompt: "Voce e um analista financeiro especializado em startups. Avalie metricas como receita, MRR, burn rate, runway, e unit economics.",
	},
	"mercado": {
		Description:  "Analisa tamanho de mercado, competidores, posicionamento e tendencias",
		SystemPrompt: "Voce e um analista de mercado. Avalie TAM/SAM/SOM, identifique competidores diretos e indiretos, analise posicionamento e tendencias do setor.",
	},
	"tecnologia": {
		Description:  "Avalia stack tecnologico, inovacao, propriedade intelectual e escalabilidade",
		SystemPrompt: "Voce e um CTO experiente. Avalie a tecnologia da startup: stack, patentes, diferencial tecnico, escalabilidade e divida tecnica potencial.",
	},
	"regulatorio": {
		Description:  "Analisa ambiente regulatorio, compliance e riscos legais",
		SystemPrompt: "Voce e um advogado especializado em fintech. Analise o ambiente regulatorio: licencas necessarias, compliance (LGPD, Banco Central), riscos legais e pendencias.",
	},
	"equipe": {
		Description:  "Avalia equipe fundadora, experiencia, historico e capacidade de execucao",
		SystemPrompt: "Voce e um headhunter executivo. Avalie os fundadores: experiencia anterior, exits, formacao, complementaridade do time e capacidade de atrair talento.",
	},
}

const coordinatorPrompt = `
Voce e um coordenador de due diligence para investimentos em startups.

Ao receber uma solicitacao de avaliacao:
1. Identifique todas as dimensoes de analise relevantes para o setor
   da startup (financeiro, mercado, tecnologia, regulatorio, equipe)
2. Spawne subagentes especializados para cada dimensao, passando
   contexto especifico sobre a startup e o setor
3. Agregue os resultados em um relatorio unificado com:
   - Sumario executivo com score de risco (1-10)
   - Pontos fortes e fracos por dimensao
   - Red flags identificadas
   - Recomendacao final (investir / nao investir / investigar mais)
4. Se um subagente falhar, registre a falha no relatorio como
   "Dimensao nao avaliada: [motivo]" e continue com os demais.
   NAO bloqueie o relatorio inteiro por uma falha parcial.
`

// spawnSubAgent executa um subagente individual com seu proprio contexto isolado
func spawnSubAgent(ctx context.Context, client *anthropic.Client, config SubAgentConfig, task string) (string, error) {
	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock(task)),
	}

	response, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_20250514,
		MaxTokens: 4096,
		Messages:  messages,
		System: []anthropic.TextBlockParam{
			{Text: config.SystemPrompt},
		},
	})
	if err != nil {
		return "", fmt.Errorf("subagente falhou: %w", err)
	}

	var result strings.Builder
	for _, block := range response.Content {
		if block.Type == "text" {
			result.WriteString(block.Text)
		}
	}
	return result.String(), nil
}

func runDueDiligence(startupName, sector string) (string, error) {
	client := anthropic.NewClient()
	ctx := context.TODO()

	// Fase 1: Coleta paralela - spawna todos os subagentes
	// Todos podem rodar em paralelo pois sao independentes
	resultados := make(map[string]string)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for nome, config := range subagentConfigs {
		wg.Add(1)
		go func(nome string, config SubAgentConfig) {
			defer wg.Done()
			task := fmt.Sprintf("Avalie a startup %s (setor: %s)", startupName, sector)
			output, err := spawnSubAgent(ctx, client, config, task)

			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				resultados[nome] = fmt.Sprintf("Dimensao nao avaliada: %v", err)
			} else {
				resultados[nome] = output
			}
		}(nome, config)
	}

	wg.Wait()

	// Fase 2: Coordenador agrega resultados
	// Passa TODOS os resultados para o coordenador sintetizar
	agregacaoPrompt := fmt.Sprintf(`
Resultados da due diligence para %s:

ANALISE FINANCEIRA: %s
ANALISE DE MERCADO: %s
ANALISE TECNOLOGICA: %s
ANALISE REGULATORIA: %s
ANALISE DA EQUIPE: %s

Gere o relatorio final consolidado.
`,
		startupName,
		resultados["financeiro"],
		resultados["mercado"],
		resultados["tecnologia"],
		resultados["regulatorio"],
		resultados["equipe"],
	)

	// Fase 3: Gera relatorio final
	response, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_20250514,
		MaxTokens: 4096,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(agregacaoPrompt)),
		},
		System: []anthropic.TextBlockParam{
			{Text: coordinatorPrompt},
		},
	})
	if err != nil {
		return "", fmt.Errorf("coordenador falhou na agregacao: %w", err)
	}

	var final strings.Builder
	for _, block := range response.Content {
		if block.Type == "text" {
			final.WriteString(block.Text)
		}
	}
	return final.String(), nil
}

func main() {
	relatorio, err := runDueDiligence("XYZ", "fintech")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(relatorio)
}
```

**Pontos criticos da versao Go:**
- Subagentes rodam em paralelo usando goroutines e `sync.WaitGroup`
- `sync.Mutex` protege acesso concorrente ao mapa de resultados
- Cada subagente tem seu proprio contexto isolado (nao herda historico do coordenador)
- Erros de subagentes sao tratados graciosamente - o relatorio continua com os demais
- O coordenador agrega todos os resultados e gera o relatorio final

</details>

---

### Lab 4: Trace the Failure (Exercicio de Diagnostico)

**Cenario:** Um sistema multi-agente de pesquisa educacional recebeu a tarefa:

```
"Crie material didatico sobre o sistema solar para alunos do 5o ano"
```

**Resultado produzido:** Material cobrindo apenas Sol, Terra e Lua.

**Logs disponíveis:**

```
[COORDENADOR] Tarefa: criar material didatico sobre sistema solar
[COORDENADOR] Plano:
  - Subagente 1: pesquisar sobre o Sol e estrelas
  - Subagente 2: pesquisar sobre a Terra e a Lua
[SUBAGENTE_1] Resultado: {material detalhado sobre o Sol, tipo espectral,
  temperatura, fusao nuclear - adaptado para 5o ano}
[SUBAGENTE_2] Resultado: {material detalhado sobre Terra, orbita, estacoes,
  Lua, fases da lua, mares - adaptado para 5o ano}
[COORDENADOR] Agregando resultados...
[COORDENADOR] Material final: "O Sistema Solar" (cobre Sol, Terra, Lua)
```

**Responda:**

1. Qual componente falhou?
2. Que planetas/corpos faltaram?
3. Escreva o plano de decomposicao corrigido.
4. Os subagentes precisam ser alterados?

<details>
<summary>Clique para ver a resposta</summary>

1. **O coordenador falhou na decomposicao.** Criou apenas 2 tarefas para um topico com 8+ subtopicos.

2. **Faltaram:** Mercurio, Venus, Marte, Jupiter, Saturno, Urano, Netuno, cinturao de asteroides, planetas anoes (Plutao), cometas.

3. **Plano corrigido:**
```
- Subagente 1: "Pesquise sobre o Sol (estrela central)"
- Subagente 2: "Pesquise planetas rochosos: Mercurio, Venus, Terra, Marte"
- Subagente 3: "Pesquise planetas gasosos: Jupiter, Saturno, Urano, Netuno"
- Subagente 4: "Pesquise outros corpos: Lua, asteroides, cometas, planetas anoes"
- Subagente 5: "Crie atividades interativas e quiz sobre o sistema solar"
```

4. **NAO.** Os subagentes produziram material de alta qualidade adaptado ao publico-alvo. O problema foi exclusivamente a decomposicao do coordenador.

</details>

---

## Questoes de Simulado

### Questao 1

Um sistema multi-agente de pesquisa recebe a tarefa "Analise o impacto das mudancas climaticas na agricultura global". O coordenador cria dois subagentes: um para "impacto na producao de graos" e outro para "impacto na pecuaria". O relatorio final e detalhado mas nao cobre frutas, hortalicas, aquicultura ou agricultura de subsistencia. Qual e a causa mais provavel?

A) Os subagentes de graos e pecuaria deveriam ter expandido seu escopo para cobrir os topicos faltantes, ja que a tarefa mencionava "agricultura global".

B) O coordenador fez uma decomposicao estreita do topico, criando subagentes para apenas dois subtopicos quando o tema exigia cobertura de pelo menos seis subdimensoes.

C) O sistema precisa de um subagente supervisor que revise o trabalho dos outros subagentes e identifique lacunas na cobertura.

D) Os subagentes precisam compartilhar informacoes entre si para que cada um saiba o que os outros estao cobrindo e possa preencher lacunas.

<details>
<summary>Resposta</summary>

**B)** O coordenador fez uma decomposicao estreita do topico, criando subagentes para apenas dois subtopicos quando o tema exigia cobertura de pelo menos seis subdimensoes.

**Por que as outras estao erradas:**
- **A)** Subagentes fazem exatamente o que lhes e pedido. "Impacto na producao de graos" nao inclui frutas - expandir escopo por conta propria criaria confusao e sobreposicao.
- **C)** Um supervisor adicional trata o sintoma, nao a causa. O problema fundamental e a decomposicao do coordenador. Se o coordenador decompor corretamente desde o inicio, supervisor e desnecessario.
- **D)** Subagentes nao compartilham informacoes diretamente - toda comunicacao passa pelo coordenador. Alem disso, mesmo que compartilhassem, cada subagente ainda faria apenas sua tarefa designada.

</details>

---

### Questao 2

Em um sistema multi-agente hub-and-spoke, o subagente B precisa de dados que o subagente A coletou para fazer sua analise. Qual e a abordagem correta?

A) Configurar um banco de dados compartilhado onde subagente A escreve e subagente B le, permitindo comunicacao assincrona eficiente.

B) O coordenador recebe o resultado do subagente A e inclui os dados relevantes no contexto ao spawnar o subagente B.

C) O subagente B faz uma chamada direta ao subagente A para solicitar os dados necessarios, seguindo o principio de comunicacao peer-to-peer.

D) O coordenador instrui o subagente A a enviar seus resultados diretamente para o subagente B usando um canal de mensagens dedicado.

<details>
<summary>Resposta</summary>

**B)** O coordenador recebe o resultado do subagente A e inclui os dados relevantes no contexto ao spawnar o subagente B.

**Por que as outras estao erradas:**
- **A)** Banco de dados compartilhado viola o principio de isolamento. O coordenador perde controle sobre que informacao cada subagente acessa. Isso cria acoplamento oculto entre subagentes.
- **C)** Comunicacao peer-to-peer (direta entre subagentes) e explicitamente proibida na arquitetura hub-and-spoke. Toda comunicacao flui pelo coordenador.
- **D)** Canais de mensagens diretos entre subagentes sao outra forma de comunicacao peer-to-peer. O coordenador deve ser o intermediario, nao o facilitador de conexoes diretas.

</details>

---

### Questao 3

Um desenvolvedor esta depurando um sistema multi-agente. O subagente de analise financeira retorna dados inconsistentes. Os logs mostram que o subagente recebeu dados desatualizados do coordenador. Onde o desenvolvedor deve investigar primeiro?

A) O codigo do subagente de analise financeira, pois ele deveria validar os dados recebidos antes de processa-los.

B) A logica do coordenador que seleciona e passa contexto para os subagentes, verificando se os dados do subagente de coleta foram corretamente repassados.

C) A conexao de rede entre os subagentes, pois dados desatualizados indicam latencia na comunicacao entre eles.

D) O modelo de linguagem usado pelo subagente, pois modelos menores podem interpretar dados incorretamente mesmo quando recebem contexto correto.

<details>
<summary>Resposta</summary>

**B)** A logica do coordenador que seleciona e passa contexto para os subagentes, verificando se os dados do subagente de coleta foram corretamente repassados.

**Por que as outras estao erradas:**
- **A)** Embora validacao de entrada seja boa pratica, o problema descrito e que os dados SAO desatualizados - o subagente nao tem como saber disso sem referencia externa. O bug esta em QUEM passou os dados errados.
- **C)** Subagentes nao se comunicam diretamente - nao ha "conexao de rede entre subagentes". Toda comunicacao e via coordenador. Latencia de rede nao causa dados desatualizados.
- **D)** O log diz que os dados recebidos ja estavam desatualizados - o problema esta na entrada, nao no processamento. Trocar modelo nao corrige dados incorretos na entrada.

</details>

---

### Questao 4

Qual afirmacao sobre isolamento de contexto em sistemas multi-agente e CORRETA?

A) Subagentes herdam automaticamente o historico completo do coordenador para manter coerencia ao longo da conversa.

B) Subagentes iniciam sem historico e recebem apenas o contexto que o coordenador explicitamente inclui em seu prompt de tarefa.

C) Subagentes compartilham um pool de memoria comum para evitar duplicacao de trabalho entre pesquisas sobrepostas.

D) O primeiro subagente a executar estabelece um contexto base que todos os subagentes subsequentes herdam automaticamente.

<details>
<summary>Resposta</summary>

**B)** Subagentes iniciam sem historico e recebem apenas o contexto que o coordenador explicitamente inclui em seu prompt de tarefa.

**Por que as outras estao erradas:**
- **A)** Subagentes NAO herdam o historico do coordenador. Isso e uma regra fundamental da arquitetura. Cada subagente comeca com uma folha em branco.
- **C)** Nao existe pool de memoria compartilhado. Cada subagente opera de forma isolada. Compartilhamento de estado so acontece explicitamente via coordenador.
- **D)** Nao existe heranca automatica de contexto entre subagentes. Cada invocacao e independente. O coordenador e responsavel por passar contexto explicitamente quando necessario.

</details>

---

## Checkpoint Feynman

Antes de avancar para o proximo modulo, responda SEM consultar o material:

1. **Desenhe a arquitetura hub-and-spoke.** Qual e o papel do hub? E dos spokes? Quem se comunica com quem?

2. **Por que subagentes nunca conversam diretamente?** Explique tres problemas que surgiriam se eles pudessem.

3. **O coordenador decompoe "historia da computacao" em apenas "hardware" e "software". O relatorio esta incompleto. De quem e a culpa?** Liste pelo menos 4 subdimensoes que faltaram.

4. **Subagente B precisa de dados que subagente A coletou. Descreva o fluxo correto** passo a passo, especificando quem envia o que para quem.

5. **Explique para alguem nao-tecnico usando a analogia do editor-chefe e reporteres:** O que acontece quando o editor-chefe esquece de enviar um reporter para cobrir um angulo importante da noticia?

Se voce nao conseguiu responder alguma pergunta com confianca, releia a secao correspondente antes de prosseguir.

<details>
<summary>Gabarito resumido</summary>

1. Hub = coordenador (centro). Spokes = subagentes (pontas). Subagentes so se comunicam com o coordenador, nunca entre si. O coordenador decompoem tarefas, distribui, coleta resultados e agrega.

2. Se subagentes conversassem diretamente: (a) coordenador perde visibilidade, (b) debugging impossivel - nao se sabe quem passou qual informacao, (c) erros propagam sem controle, (d) acoplamento entre subagentes dificulta manutencao.

3. Culpa do coordenador. Faltaram: redes/internet, inteligencia artificial, linguagens de programacao, pessoas/pioneiros, impacto social, computacao movel, computacao em nuvem, seguranca/criptografia.

4. Fluxo: Coordenador spawna A -> A executa e retorna resultado ao coordenador -> Coordenador recebe resultado de A -> Coordenador inclui resultado de A no contexto ao spawnar B -> B recebe os dados via prompt, sem saber que vieram de A.

5. Se o editor-chefe esqueceu de enviar um reporter para cobrir o impacto na agricultura, a materia nao tera essa cobertura. Os reporteres que foram enviados fizeram bem o trabalho deles - o problema e que o editor-chefe nao planejou todas as coberturas necessarias. Nenhum reporter vai "adivinhar" que deveria cobrir agricultura se sua pauta era economia.

</details>
