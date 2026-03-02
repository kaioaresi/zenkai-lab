# Modulo 08 - Skills (Habilidades Customizadas)

> Crie extensoes reutilizaveis que transformam o Claude Code em um assistente sob medida para seu workflow.

---

## Indice

1. [O que sao Skills](#81-o-que-sao-skills)
2. [Diferenca entre built-in commands e skills](#82-diferenca-entre-built-in-commands-e-skills)
3. [Carregamento sob demanda](#83-carregamento-sob-demanda)
4. [Estrutura de uma Skill](#84-estrutura-de-uma-skill)
5. [Frontmatter completo](#85-frontmatter-completo)
6. [Localizacoes por prioridade](#86-localizacoes-por-prioridade)
7. [Injecao dinamica de contexto](#87-injecao-dinamica-de-contexto)
8. [Substituicao de argumentos](#88-substituicao-de-argumentos)
9. [Skills bundled (incluidas)](#89-skills-bundled-incluidas)
10. [Invocacao: automatica vs manual](#810-invocacao-automatica-vs-manual)
11. [Exemplo 1: Explicador de codigo](#811-exemplo-1-explicador-de-codigo-com-analogias-e-diagramas)
12. [Exemplo 2: Gerador de testes](#812-exemplo-2-gerador-de-testes-automatizados)
13. [Exemplo 3: Revisor de PR](#813-exemplo-3-revisor-de-pr-com-contexto-dinamico)
14. [Exemplo 4: Buscador de leads](#814-exemplo-4-buscador-de-leads-para-outbound)
15. [Exemplo 5: Pesquisador de literatura tecnica](#815-exemplo-5-pesquisador-de-literatura-tecnica)
16. [Exemplo 6: Migrador de componentes](#816-exemplo-6-migrador-de-componentes-entre-frameworks)
17. [Exemplo 7: Documentador de API](#817-exemplo-7-documentador-de-api)
18. [Exemplo 8: Analisador de performance](#818-exemplo-8-analisador-de-performance)
19. [Lab pratico](#819-lab-pratico)

---

## 8.1 O que sao Skills

Skills sao **extensoes reutilizaveis baseadas em prompt** que voce pode criar para o Claude Code. Elas funcionam como "receitas" que o Claude segue quando invocadas, usando suas ferramentas existentes (Read, Edit, Bash, Grep, etc.) para executar tarefas complexas de forma consistente.

### Analogia

Pense em skills como **macros inteligentes**. Em vez de repetir o mesmo conjunto de instrucoes toda vez que quer fazer uma tarefa, voce encapsula essas instrucoes em uma skill e invoca com um comando simples.

**Sem skill:**
```
> Leia o arquivo src/auth/login.ts, entenda cada funcao, identifique
> edge cases, gere testes com Vitest seguindo o padrao AAA, coloque
> em src/auth/login.test.ts, rode os testes, e corrija qualquer falha.
> Use mocks apenas para dependencias externas. O naming deve seguir
> "should [verbo] when [condicao]".
```

**Com skill:**
```
/test-generator src/auth/login.ts
```

O resultado e o mesmo, mas a skill encapsula toda a logica e garante consistencia.

---

## 8.2 Diferenca entre built-in commands e skills

| Aspecto | Built-in Commands | Skills |
|---------|-------------------|--------|
| **Implementacao** | Logica fixa no codigo do Claude Code | Prompt em Markdown |
| **Customizavel** | Nao | Sim (voce cria e edita) |
| **Onde mora** | Dentro do binario | `.claude/skills/`, `~/.claude/skills/` |
| **Exemplos** | `/clear`, `/compact`, `/model` | `/test-generator`, `/pr-reviewer` |
| **Execucao** | Acao direta (limpar, trocar modelo) | Claude interpreta e orquestra |
| **Escopo** | Global (todos os projetos) | Projeto, usuario ou managed |

### Na pratica

Built-in commands fazem coisas como limpar historico, trocar modelo, mostrar custo - acoes que nao precisam de "inteligencia" do Claude.

Skills, por outro lado, definem **o que o Claude deve fazer e como** - ele usa todo o seu poder de raciocinio e ferramentas para completar a tarefa descrita na skill.

---

## 8.3 Carregamento sob demanda

Uma vantagem crucial das skills e que elas **nao consomem contexto ocioso**. Diferente do CLAUDE.md que e carregado integralmente no inicio da sessao, skills so sao carregadas quando invocadas.

```
Inicio da sessao:
  CLAUDE.md: ~2,000 tokens carregados  ← Sempre presente
  Skills: 0 tokens                     ← Nao carregadas

Apos invocar /test-generator:
  CLAUDE.md: ~2,000 tokens
  test-generator/SKILL.md: ~500 tokens ← Carregado sob demanda
  reference.md: ~300 tokens            ← Carregado junto (se existir)

Apos a skill completar:
  Se context: fork → tokens liberados (rodou em subagente)
  Se sem fork → tokens permanecem no contexto
```

Isso significa que voce pode ter **dezenas de skills** sem impactar a performance - apenas a skill invocada consome tokens.

---

## 8.4 Estrutura de uma Skill

### Estrutura de diretorio

```
.claude/skills/minha-skill/
├── SKILL.md              # OBRIGATORIO: definicao da skill
├── reference.md          # Opcional: material de referencia
├── examples.md           # Opcional: exemplos de entrada/saida
└── scripts/              # Opcional: scripts auxiliares
    ├── validate.sh       #   Script de validacao
    └── transform.py      #   Script de transformacao
```

### SKILL.md (obrigatorio)

Este e o unico arquivo obrigatorio. Ele contem o frontmatter (metadados) e o prompt que o Claude segue:

```markdown
---
name: minha-skill
description: Breve descricao do que esta skill faz
---

# Instrucoes

Voce e um [papel]. Quando invocado:

1. Faca [passo 1]
2. Faca [passo 2]
3. Faca [passo 3]

## Formato de Saida

Retorne o resultado no formato:
- Item 1
- Item 2
```

### reference.md (opcional)

Material de referencia que e carregado junto com a skill. Util para:
- Padroes de codigo que a skill deve seguir
- Templates
- Regras detalhadas

```markdown
<!-- .claude/skills/test-generator/reference.md -->

# Padrao de Testes

## Template de Arquivo de Teste
```typescript
import { describe, it, expect } from 'vitest'
import { funcao } from './modulo'

describe('funcao', () => {
  it('should [comportamento] when [condicao]', () => {
    // Arrange
    const input = ...

    // Act
    const result = funcao(input)

    // Assert
    expect(result).toBe(...)
  })
})
```

## Edge Cases Obrigatorios
- Input nulo/undefined
- Input vazio (string vazia, array vazio)
- Limites numericos
- Erros esperados (throw)
```

### examples.md (opcional)

Exemplos de entrada e saida esperada. Ajuda o Claude a entender o padrao:

```markdown
<!-- .claude/skills/test-generator/examples.md -->

# Exemplo 1

Entrada: src/utils/format-date.ts
```typescript
export function formatDate(date: Date, format: string): string {
  // ...
}
```

Saida: src/utils/format-date.test.ts
```typescript
import { describe, it, expect } from 'vitest'
import { formatDate } from './format-date'

describe('formatDate', () => {
  it('should format date as DD/MM/YYYY', () => {
    const date = new Date(2024, 0, 15)
    expect(formatDate(date, 'DD/MM/YYYY')).toBe('15/01/2024')
  })

  it('should handle invalid date', () => {
    expect(() => formatDate(null as any, 'DD/MM/YYYY')).toThrow()
  })
})
```
```

### scripts/ (opcional)

Scripts auxiliares que a skill pode usar via Bash:

```bash
#!/bin/bash
# .claude/skills/test-generator/scripts/check-coverage.sh

FILE=$1
npx vitest run "$FILE" --coverage --reporter=json 2>/dev/null | \
  jq '.total.lines.pct'
```

---

## 8.5 Frontmatter completo

O frontmatter e o bloco YAML no inicio do SKILL.md que define metadados e comportamento da skill. Aqui esta **cada campo** explicado em detalhe:

```yaml
---
# IDENTIFICACAO
name: test-generator
# Nome da skill. Usado para invocacao: /test-generator
# Obrigatorio. Deve ser unico entre skills do mesmo escopo.

description: Gera testes automatizados para funcoes e modulos TypeScript
# Descricao da skill. Usada para:
# 1. Invocacao automatica (Claude decide usar baseado nesta descricao)
# 2. Listagem em /skills
# Quanto mais clara a descricao, melhor a invocacao automatica.

argument-hint: "[caminho-do-arquivo] [opcoes]"
# Dica de argumentos mostrada na ajuda.
# Exemplos: "[arquivo]", "[PR-number]", "[topico] [profundidade]"

# CONTROLE DE INVOCACAO
disable-model-invocation: false
# Se true, o Claude NUNCA invoca automaticamente esta skill.
# So pode ser chamada explicitamente com /nome.
# Default: false (Claude pode invocar automaticamente)
# Usar true para skills destrutivas ou que consomem muitos tokens.

user-invocable: true
# Se true, o usuario pode invocar com /nome.
# Se false, so o Claude pode invocar (via description match).
# Default: true

# FERRAMENTAS E MODELO
allowed-tools: Read, Grep, Glob, Bash, Edit, Write
# Lista de ferramentas que a skill pode usar.
# Se omitido, herda as ferramentas da sessao principal.
# Util para restringir: uma skill de analise nao precisa de Edit.

model: sonnet
# Modelo a usar quando executar esta skill.
# Valores: opus, sonnet, haiku
# Se omitido, herda o modelo da sessao.
# Dica: use haiku para skills simples e rapidas.

# CONTEXTO E ISOLAMENTO
context: fork
# Como a skill executa em relacao ao contexto principal.
#
# Sem "context" (padrao):
#   - Roda no contexto principal da conversa
#   - Tokens consumidos ficam no contexto
#   - Resultado fica no historico
#
# context: fork
#   - Roda em um SUBAGENTE isolado
#   - Tem seu proprio contexto (nao polui o principal)
#   - Apenas o resultado final volta para o contexto principal
#   - Ideal para skills que processam muito conteudo
#
# RECOMENDACAO: Use "context: fork" para skills que:
#   - Leem muitos arquivos
#   - Geram muito output
#   - Fazem pesquisa extensiva

agent: Explore
# Tipo de agente quando usando context: fork.
# Valores:
#   - Explore: agente read-only (rapido, usa Haiku)
#   - General-purpose: agente com todas as ferramentas
# Se omitido, usa General-purpose.

# MEMORIA
memory: user
# Onde salvar memorias desta skill.
# Valores:
#   - user: ~/.claude/agent-memory/<skill>/MEMORY.md
#   - project: .claude/agent-memory/<skill>/MEMORY.md
#   - local: .claude/agent-memory-local/<skill>/MEMORY.md
# Se omitido, nao salva memorias entre invocacoes.

# EXECUCAO
background: false
# Se true, a skill roda em background (nao bloqueia a conversa).
# O usuario pode continuar interagindo enquanto a skill trabalha.
# Default: false (bloqueia ate completar)

isolation: worktree
# Se "worktree", a skill roda em uma git worktree isolada.
# Mudancas nao afetam a branch principal ate merge.
# Ideal para skills que fazem muitas edicoes.
# Se omitido, roda no diretorio de trabalho atual.

# HOOKS
hooks:
  PreToolUse:
    - matcher: "Bash"
      hooks:
        - type: command
          command: ".claude/skills/test-generator/scripts/validate.sh"
# Hooks especificos desta skill.
# Mesma sintaxe dos hooks globais (settings.json).
# Executam APENAS durante a execucao desta skill.
---
```

### Exemplos de frontmatter para diferentes cenarios

**Skill simples (leitura apenas):**
```yaml
---
name: code-explainer
description: Explica codigo com analogias simples
allowed-tools: Read, Grep, Glob
model: haiku
context: fork
agent: Explore
---
```

**Skill de edicao (cuidadosa):**
```yaml
---
name: refactor-helper
description: Auxilia na refatoracao de codigo
allowed-tools: Read, Grep, Glob, Edit, Bash
model: sonnet
disable-model-invocation: true
---
```

**Skill pesada (isolada):**
```yaml
---
name: full-audit
description: Auditoria completa de seguranca do projeto
allowed-tools: Read, Grep, Glob, Bash
model: opus
context: fork
background: true
isolation: worktree
memory: project
---
```

---

## 8.6 Localizacoes por prioridade

Skills podem existir em 4 localizacoes, cada uma com prioridade diferente:

### 1. Managed (Prioridade mais alta)

```
Linux:   /etc/claude-code/skills/
macOS:   /Library/Application Support/ClaudeCode/skills/
Windows: C:\Program Files\ClaudeCode\skills\
```

Definidas pela organizacao. Nao podem ser removidas pelo usuario.

### 2. Project (Compartilhado via git)

```
.claude/skills/
```

Skills do projeto, compartilhadas com todo o time via git.

### 3. User (Pessoal, todos os projetos)

```
~/.claude/skills/
```

Skills pessoais que funcionam em qualquer projeto.

### 4. Plugin

```
<plugin-dir>/skills/
```

Skills fornecidas por plugins instalados.

### Resolucao de conflitos

Se duas skills tem o mesmo nome em localizacoes diferentes, a de **maior prioridade** prevalece:

```
managed > project > user > plugin
```

---

## 8.7 Injecao dinamica de contexto

Skills podem incluir **conteudo gerado dinamicamente** usando a sintaxe `` !`comando` ``. O comando e executado antes do prompt ser enviado ao Claude, e seu output e injetado no conteudo da skill.

### Sintaxe

```markdown
---
name: pr-reviewer
description: Revisa o PR atual
---

## Contexto do PR

Diff atual:
!`gh pr diff`

Descricao do PR:
!`gh pr view --json title,body --jq '.title + "\n" + .body'`

Arquivos modificados:
!`gh pr diff --name-only`

## Sua tarefa
Revise o PR acima focando em...
```

### Como funciona

1. Quando a skill e invocada, Claude encontra os blocos `` !`...` ``
2. Cada comando e executado no shell
3. O output substitui o bloco `` !`...` ``
4. O prompt resultante (com outputs injetados) e enviado ao Claude

### Exemplos de injecao

```markdown
# Contexto de Git
Branch atual: !`git branch --show-current`
Ultimo commit: !`git log --oneline -1`
Status: !`git status --short`

# Contexto do projeto
Versao Node: !`node --version`
Dependencias: !`cat package.json | jq '.dependencies | keys[]'`

# Contexto do sistema
OS: !`uname -s`
Diretorio: !`pwd`
```

### Cuidados

- Comandos que falham retornam string vazia
- Comandos lentos atrasam o carregamento da skill
- Nao use comandos interativos (que pedem input)
- Cuidado com comandos que produzem output muito grande (consomem tokens)

---

## 8.8 Substituicao de argumentos

Quando uma skill e invocada com argumentos, eles podem ser acessados no prompt usando variaveis especiais:

### $ARGUMENTS

Todos os argumentos como uma unica string:

```markdown
---
name: explique
description: Explica um conceito ou arquivo
---

Explique detalhadamente: $ARGUMENTS

Use analogias do dia a dia. Inclua diagramas ASCII quando util.
```

**Invocacao:**
```
/explique o padrao Observer em TypeScript
```

**Resultado:** Claude recebe "Explique detalhadamente: o padrao Observer em TypeScript"

### $ARGUMENTS[N] e $N

Argumento por posicao (0-indexed para $ARGUMENTS[N], 1-indexed para $N):

```markdown
---
name: compare
description: Compara dois arquivos ou conceitos
argument-hint: "[item1] [item2]"
---

Compare os seguintes itens:

1. Primeiro: $ARGUMENTS[0]
   Alternativa: $1

2. Segundo: $ARGUMENTS[1]
   Alternativa: $2

Destaque diferencas, similaridades e quando usar cada um.
```

**Invocacao:**
```
/compare React Vue
```

### ${CLAUDE_SESSION_ID}

ID unico da sessao atual (util para logs ou tracking):

```markdown
---
name: audit-log
description: Gera log de auditoria
---

Session ID: ${CLAUDE_SESSION_ID}

Registre todas as mudancas feitas nesta sessao:
1. Liste todos os arquivos editados
2. Resuma cada mudanca
3. Timestamp de cada acao
```

### Exemplo combinado

```markdown
---
name: migrate
description: Migra um componente de um framework para outro
argument-hint: "[arquivo] [de-framework] [para-framework]"
---

# Migracao de Componente

Arquivo alvo: $1
Framework origem: $2
Framework destino: $3

## Instrucoes

1. Leia o arquivo $1
2. Analise o codigo que usa $2
3. Converta para o equivalente em $3
4. Mantenha a mesma funcionalidade
5. Adapte testes se existirem
6. Rode os testes para validar
```

**Invocacao:**
```
/migrate src/components/UserCard.tsx React Svelte
```

---

## 8.9 Skills bundled (incluidas)

O Claude Code vem com skills built-in que estao disponiveis em qualquer projeto:

### /simplify

**Revisa mudancas recentes** usando 3 agentes paralelos que analisam diferentes aspectos do codigo.

```
/simplify
```

**O que faz:**
- Agente 1: Busca complexidade desnecessaria
- Agente 2: Identifica codigo duplicado
- Agente 3: Sugere oportunidades de refatoracao

**Quando usar:**
- Depois de implementar uma feature grande
- Antes de criar um PR
- Quando o codigo "funciona mas esta feio"

**Exemplo:**
```
> [implementar feature de auth]
> [varios arquivos editados]

/simplify

# Claude analisa todas as mudancas e sugere simplificacoes
# Pode sugerir: extrair funcoes, remover duplicacoes, renomear variaveis
```

### /batch

**Aplica mudancas em larga escala** usando 5-30 worktree agents paralelos.

```
/batch [instrucao de mudanca]
```

**O que faz:**
- Cria multiplas worktrees
- Distribui arquivos entre agents
- Cada agent aplica a mudanca nos seus arquivos
- Resultados sao consolidados

**Quando usar:**
- Migracoes em massa
- Adicionar padrao a todos os arquivos
- Refatoracoes repetitivas em muitos arquivos

**Exemplos:**
```
/batch adicione tratamento de erro em todas as funcoes async de src/api/
/batch converta todos os imports CommonJS para ES modules
/batch adicione JSDoc em todas as funcoes exportadas
/batch atualize todas as chamadas de fetch para usar a nova classe HttpClient
/batch adicione o header de licenca em todos os arquivos .ts
```

### /debug

**Analisa e diagnostica problemas** na sessao atual.

```
/debug [descricao do problema]
```

**O que faz:**
- Analisa o contexto da sessao (o que voce estava fazendo)
- Identifica possiveis causas do problema
- Sugere passos de investigacao
- Pode executar comandos de diagnostico

**Exemplos:**
```
/debug os testes estao falhando com timeout
/debug a aplicacao crasha ao fazer login
/debug o build demora 5 minutos quando deveria demorar 30 segundos
```

### /commit-push-pr

**Faz commit, push e cria PR** em um unico passo.

```
/commit-push-pr
```

**O que faz:**
1. Analisa mudancas (`git diff`)
2. Gera mensagem de commit descritiva
3. Faz commit
4. Faz push para remote
5. Cria Pull Request com descricao

---

## 8.10 Invocacao: automatica vs manual

### Invocacao manual

O usuario digita explicitamente o nome da skill:

```
/test-generator src/auth/login.ts
/pr-reviewer
/explique o padrao Repository
```

### Invocacao automatica

O Claude pode invocar skills automaticamente baseado na **descricao** (campo `description` do frontmatter) quando o pedido do usuario corresponde ao proposito da skill.

**Exemplo:**

```yaml
---
name: test-generator
description: Gera testes automatizados para funcoes e modulos
---
```

Se o usuario digitar:
```
> gere testes para o arquivo src/utils/format.ts
```

O Claude pode reconhecer que essa instrucao corresponde a `description` da skill `test-generator` e invoca-la automaticamente.

### Controlando a invocacao automatica

```yaml
# Permite invocacao automatica (padrao)
disable-model-invocation: false

# Bloqueia invocacao automatica (so manual)
disable-model-invocation: true
```

**Quando bloquear invocacao automatica:**
- Skills destrutivas (deletam arquivos, fazem deploy)
- Skills caras (usam Opus, processam muitos arquivos)
- Skills que voce quer controlar quando rodam

---

## 8.11 Exemplo 1: Explicador de Codigo com Analogias e Diagramas

```
.claude/skills/code-explainer/
├── SKILL.md
└── examples.md
```

**SKILL.md:**
```markdown
---
name: code-explainer
description: Explica codigo de forma didatica usando analogias do cotidiano e diagramas ASCII
argument-hint: "[arquivo-ou-conceito]"
allowed-tools: Read, Grep, Glob
model: sonnet
context: fork
agent: Explore
---

# Explicador de Codigo

Voce e um professor de programacao experiente que explica conceitos complexos
usando analogias do dia a dia e diagramas visuais.

## O que explicar

$ARGUMENTS

## Processo

1. **Leia o codigo** (se for um arquivo) ou identifique o conceito
2. **Identifique os componentes** principais e suas relacoes
3. **Crie uma analogia** do mundo real que represente o comportamento
4. **Desenhe um diagrama ASCII** mostrando o fluxo
5. **Explique passo a passo** como funciona
6. **Identifique padroes de design** usados
7. **Sugira melhorias** (se aplicavel)

## Formato de Saida

### Analogia
[Analogia do cotidiano - restaurante, correio, fabrica, etc.]

### Diagrama
```
[Diagrama ASCII mostrando o fluxo]
```

### Explicacao Detalhada
[Explicacao passo a passo, referenciando a analogia]

### Padroes Identificados
[Design patterns, principios SOLID, etc.]

### O que Poderia Melhorar
[Sugestoes construtivas]

## Regras
- Use portugues brasileiro
- Analogias devem ser acessiveis (nao use jargao)
- Diagramas devem ser claros e bem formatados
- Nao assuma conhecimento previo de patterns
- Se o codigo tiver bugs, aponte gentilmente
```

**examples.md:**
```markdown
# Exemplo de Explicacao

## Input
Arquivo: src/middleware/auth.ts com middleware de JWT

## Output Esperado

### Analogia
Imagine um seguranca de boate. Quando voce chega, ele pede seu RG (token JWT).
Ele verifica se o RG e verdadeiro (valida a assinatura), se nao esta vencido
(verifica expiracao), e se voce tem idade suficiente (verifica permissoes).
Se tudo OK, voce entra. Se nao, ele te barra na porta.

### Diagrama
```
Requisicao HTTP
      │
      ▼
┌─────────────┐
│  Tem token? │──NAO──> 401 Unauthorized
└──────┬──────┘
       │ SIM
       ▼
┌──────────────┐
│ Token valido?│──NAO──> 403 Forbidden
└──────┬───────┘
       │ SIM
       ▼
┌──────────────┐
│ Tem permissao│──NAO──> 403 Forbidden
└──────┬───────┘
       │ SIM
       ▼
  Proxima rota
```
```

**Invocacao:**
```
/code-explainer src/services/payment-processor.ts
/code-explainer o padrao Observer
/code-explainer como funciona o sistema de auth deste projeto
```

---

## 8.12 Exemplo 2: Gerador de Testes Automatizados

```
.claude/skills/test-generator/
├── SKILL.md
├── reference.md
└── scripts/
    └── check-coverage.sh
```

**SKILL.md:**
```markdown
---
name: test-generator
description: Gera testes automatizados completos para funcoes e modulos
argument-hint: "[arquivo-ou-funcao]"
allowed-tools: Read, Grep, Glob, Edit, Write, Bash
model: sonnet
---

# Gerador de Testes Automatizados

## Alvo

$ARGUMENTS

## Processo

1. **Leia o arquivo alvo** e entenda cada funcao exportada
2. **Identifique o framework de teste** do projeto (Vitest, Jest, Bun test, pytest, Go test)
3. **Analise dependencias** da funcao (imports, injecoes)
4. **Liste edge cases** obrigatorios:
   - Inputs validos (happy path)
   - Inputs invalidos (null, undefined, vazio, tipos errados)
   - Limites (arrays vazios, strings vazias, numeros extremos)
   - Erros esperados (throws, rejects)
   - Condicoes de corrida (se async)
5. **Gere o arquivo de teste** seguindo o padrao do projeto
6. **Execute os testes**: `npm test -- [arquivo]` ou equivalente
7. **Corrija falhas** ate todos passarem
8. **Reporte cobertura** final

## Regras

- Co-localize testes: `modulo.test.ts` ao lado de `modulo.ts`
- Use o mesmo framework de teste que o projeto ja usa
- Mock apenas dependencias externas (APIs, DB, filesystem)
- NUNCA mock funcoes internas do mesmo modulo
- Naming: `should [comportamento] when [condicao]`
- Padrao AAA (Arrange, Act, Assert) com comentarios
- Um assert por test case (idealmente)
- Verifique se ja existe arquivo de teste e ADICIONE testes, nao substitua
- Se o projeto tem `conftest.py` ou `testutils`, use-os

## Formato de Teste (TypeScript/Vitest)

```typescript
import { describe, it, expect, vi } from 'vitest'
import { minhaFuncao } from './meu-modulo'

describe('minhaFuncao', () => {
  // Happy path
  it('should retornar X when recebe Y', () => {
    // Arrange
    const input = ...

    // Act
    const result = minhaFuncao(input)

    // Assert
    expect(result).toBe(...)
  })

  // Edge case
  it('should throw when recebe null', () => {
    expect(() => minhaFuncao(null)).toThrow()
  })
})
```
```

**reference.md:**
```markdown
# Referencia de Testes

## Matchers Comuns (Vitest/Jest)
- `expect(x).toBe(y)` - Igualdade estrita
- `expect(x).toEqual(y)` - Igualdade profunda
- `expect(x).toBeTruthy()` - Truthy
- `expect(x).toBeNull()` - Null
- `expect(x).toContain(y)` - Array/string contem
- `expect(x).toThrow()` - Lanca excecao
- `expect(x).resolves.toBe(y)` - Promise resolve
- `expect(x).rejects.toThrow()` - Promise rejeita

## Mocking
- `vi.fn()` - Funcao mock
- `vi.spyOn(obj, 'method')` - Spy
- `vi.mock('./module')` - Mock de modulo

## Async
- `it('desc', async () => { await ... })`
- `expect(promise).resolves`
- `expect(promise).rejects`
```

**scripts/check-coverage.sh:**
```bash
#!/bin/bash
FILE=$1
npx vitest run "$FILE" --coverage --reporter=json 2>/dev/null | \
  jq '.total.lines.pct // "N/A"'
```

**Invocacao:**
```
/test-generator src/services/user-service.ts
/test-generator src/utils/validators.ts
/test-generator src/api/handlers/auth.ts
```

---

## 8.13 Exemplo 3: Revisor de PR com Contexto Dinamico

```
.claude/skills/pr-reviewer/
└── SKILL.md
```

**SKILL.md:**
```markdown
---
name: pr-reviewer
description: Revisa Pull Requests com foco em seguranca, qualidade e boas praticas
argument-hint: "[PR-number] (opcional, usa PR atual se omitido)"
allowed-tools: Read, Grep, Glob, Bash
model: opus
context: fork
---

# Revisor de Pull Request

## Contexto do PR

### Diff Completo
!`gh pr diff 2>/dev/null || echo "Nenhum PR ativo - use /pr-reviewer [numero]"`

### Informacoes do PR
!`gh pr view --json title,body,author,labels,additions,deletions 2>/dev/null || echo "N/A"`

### Comentarios Existentes
!`gh pr view --comments 2>/dev/null || echo "Sem comentarios"`

### Arquivos Modificados
!`gh pr diff --name-only 2>/dev/null || echo "N/A"`

## Criterios de Revisao

### 1. Seguranca (CRITICO)
- [ ] Sem credenciais expostas (API keys, tokens, passwords)
- [ ] Sem SQL injection (inputs sanitizados)
- [ ] Sem XSS (outputs escaped)
- [ ] Autenticacao/autorizacao correta
- [ ] Dados sensiveis nao expostos em logs
- [ ] Dependencies sem CVEs conhecidos

### 2. Corretude (ALTO)
- [ ] Logica correta (nao apenas "funciona")
- [ ] Edge cases tratados
- [ ] Error handling adequado
- [ ] Race conditions prevenidas (se async)
- [ ] Null/undefined checks
- [ ] Tipos corretos (sem any, sem type assertions desnecessarias)

### 3. Performance (MEDIO)
- [ ] Sem N+1 queries
- [ ] Sem loops desnecessarios
- [ ] Memoization onde apropriado
- [ ] Lazy loading para dados grandes
- [ ] Indices de banco considerados

### 4. Manutencao (MEDIO)
- [ ] Naming claro e consistente
- [ ] Funcoes pequenas e focadas
- [ ] DRY (sem duplicacao significativa)
- [ ] Complexidade ciclomatica aceitavel
- [ ] Comentarios onde o "por que" nao e obvio

### 5. Testes (ALTO)
- [ ] Testes novos para codigo novo
- [ ] Testes existentes atualizados
- [ ] Edge cases cobertos
- [ ] Testes passando

## Formato de Saida

### Resumo
[1-2 frases sobre o PR]

### Criticos (bloqueia merge)
- [ ] [descricao] - arquivo:linha

### Avisos (deve corrigir)
- [ ] [descricao] - arquivo:linha

### Sugestoes (nice to have)
- [ ] [descricao] - arquivo:linha

### Pontos Positivos
- [O que esta bom no PR]

### Veredito
[ ] APROVAR
[ ] APROVAR COM RESSALVAS
[ ] SOLICITAR MUDANCAS
[ ] BLOQUEAR
```

**Invocacao:**
```
/pr-reviewer           # Revisa o PR atual da branch
/pr-reviewer 42        # Revisa PR #42
```

---

## 8.14 Exemplo 4: Buscador de Leads para Outbound

```
.claude/skills/lead-finder/
└── SKILL.md
```

**SKILL.md:**
```markdown
---
name: lead-finder
description: Busca e qualifica leads para campanhas de outbound sales
argument-hint: "[segmento/ICP] [regiao] [quantidade]"
allowed-tools: WebSearch, WebFetch, Bash, Read, Write
model: sonnet
context: fork
disable-model-invocation: true
---

# Buscador de Leads para Outbound

## Parametros de Busca

$ARGUMENTS

## Processo

1. **Definir ICP (Ideal Customer Profile)** baseado nos argumentos
2. **Pesquisar empresas** no segmento informado
3. **Filtrar por criterios**:
   - Tamanho (funcionarios, receita)
   - Regiao geografica
   - Stack tecnologica (se relevante)
   - Sinais de compra (contratando, crescendo, levantou investimento)
4. **Identificar tomadores de decisao**:
   - C-level (CEO, CTO, CFO)
   - VP/Diretor da area relevante
   - Gerentes de decisao
5. **Coletar informacoes publicas**:
   - Nome completo
   - Cargo
   - Empresa
   - LinkedIn (URL publica)
   - Email corporativo (se publico)
   - Tamanho da empresa
   - Sinais de fit

## Formato de Saida

### ICP Definido
| Criterio | Valor |
|----------|-------|
| Segmento | ... |
| Tamanho | ... |
| Regiao | ... |
| Stack | ... |

### Leads Encontrados

| # | Nome | Cargo | Empresa | LinkedIn | Email | Fit Score |
|---|------|-------|---------|----------|-------|-----------|
| 1 | ... | ... | ... | ... | ... | Alto/Medio/Baixo |

### Sugestao de Abordagem
Para cada lead de fit Alto, sugira um angulo de abordagem personalizado.

## Regras
- Apenas informacoes PUBLICAS (LinkedIn, site da empresa, Crunchbase)
- NUNCA invente emails - so inclua se encontrar publicamente
- Priorize qualidade sobre quantidade
- Classifique o fit de forma honesta
- Inclua fonte de cada informacao
```

**Invocacao:**
```
/lead-finder startups de SaaS B2B no Brasil com 50-200 funcionarios
/lead-finder empresas de logistica no Sudeste que usam tecnologia
/lead-finder fintechs em Sao Paulo que levantaram Serie A recentemente 10
```

---

## 8.15 Exemplo 5: Pesquisador de Literatura Tecnica

```
.claude/skills/literature-search/
└── SKILL.md
```

**SKILL.md:**
```markdown
---
name: literature-search
description: Pesquisa e sintetiza literatura tecnica sobre um topico especifico
argument-hint: "[topico] [profundidade: shallow|deep]"
allowed-tools: WebSearch, WebFetch, Read, Write
model: opus
context: fork
disable-model-invocation: true
---

# Pesquisador de Literatura Tecnica

## Topico

$ARGUMENTS

## Processo

1. **Definir escopo** da pesquisa baseado no topico
2. **Buscar fontes primarias**:
   - Documentacao oficial
   - Papers academicos (arxiv, Google Scholar)
   - RFC/especificacoes
   - Blog posts de autores reconhecidos
   - Conferencias (talks, slides)
3. **Filtrar por relevancia e qualidade**:
   - Preferir fontes recentes (ultimo 2 anos)
   - Preferir autores reconhecidos na area
   - Preferir fontes com peer review
4. **Sintetizar informacoes**:
   - Resumo de cada fonte (2-3 frases)
   - Pontos de convergencia (consenso)
   - Pontos de divergencia (debate)
   - Lacunas no conhecimento
5. **Gerar relatorio** estruturado

## Formato de Saida

### Visao Geral
[Resumo do topico em 1 paragrafo]

### Fontes Principais

| # | Titulo | Autor/Org | Tipo | Ano | URL |
|---|--------|-----------|------|-----|-----|
| 1 | ... | ... | Paper/Doc/Blog | ... | ... |

### Sintese por Fonte
Para cada fonte:
- **Resumo**: [2-3 frases]
- **Contribuicao principal**: [1 frase]
- **Limitacoes**: [se aplicavel]

### Consensos
[O que as fontes concordam]

### Controversias
[Onde as fontes divergem]

### Lacunas
[O que ainda nao foi bem coberto]

### Recomendacao de Leitura
[Ordem sugerida de leitura, do basico ao avancado]

## Regras
- Sempre inclua links para as fontes
- Diferencie fatos de opinioes
- Marque claramente quando algo e especulacao
- Prefira fontes primarias a secundarias
- Indique o nivel de confianca de cada informacao
```

**Invocacao:**
```
/literature-search arquitetura hexagonal vs clean architecture deep
/literature-search estado da arte em LLM fine-tuning 2025
/literature-search melhores praticas de observabilidade em microservicos
```

---

## 8.16 Exemplo 6: Migrador de Componentes entre Frameworks

```
.claude/skills/component-migrator/
├── SKILL.md
└── reference.md
```

**SKILL.md:**
```markdown
---
name: component-migrator
description: Migra componentes de um framework frontend para outro mantendo a funcionalidade
argument-hint: "[arquivo] [framework-origem] [framework-destino]"
allowed-tools: Read, Grep, Glob, Edit, Write, Bash
model: opus
disable-model-invocation: true
---

# Migrador de Componentes

## Parametros

- Arquivo: $1
- De: $2
- Para: $3

## Processo

1. **Ler o componente original** em $1
2. **Analisar a estrutura**:
   - Props/inputs
   - Estado interno
   - Lifecycle hooks
   - Event handlers
   - Slots/children
   - Estilos
   - Dependencias
3. **Mapear equivalencias** entre $2 e $3:
   - State management
   - Lifecycle equivalentes
   - Binding syntax
   - Event handling
   - Conditional rendering
   - List rendering
   - Slot/projection equivalents
4. **Gerar componente migrado**
5. **Adaptar testes** (se existirem)
6. **Atualizar imports** nos arquivos que usam o componente
7. **Testar** se possivel

## Mapeamentos Conhecidos

### React -> Vue 3
- `useState` -> `ref()` / `reactive()`
- `useEffect` -> `onMounted`, `watch`
- `useMemo` -> `computed`
- `{condition && <X/>}` -> `v-if`
- `{items.map(x => <X/>)}` -> `v-for`
- `children` -> `<slot />`
- `className` -> `class`
- `onClick` -> `@click`

### React -> Svelte
- `useState` -> `let` / `$state()`
- `useEffect` -> `$effect()` / `onMount`
- `{condition && <X/>}` -> `{#if condition}`
- `{items.map()}` -> `{#each items}`
- `children` -> `<slot />`

### Vue 3 -> React
- `ref()` -> `useState`
- `computed` -> `useMemo`
- `v-if` -> `{condition && ...}`
- `v-for` -> `.map()`
- `<slot>` -> `children`
- `@click` -> `onClick`

## Regras
- Manter TODA a funcionalidade original
- Adaptar ao estilo idiomatico do framework destino
- NAO traduzir literalmente - use patterns nativos
- Se algo nao tem equivalente direto, documentar a diferenca
- Preservar acessibilidade (aria-*, roles)
- Manter os mesmos nomes de props/eventos quando possivel
```

**Invocacao:**
```
/component-migrator src/components/UserCard.tsx React Vue3
/component-migrator src/components/Modal.tsx React Svelte
/component-migrator src/components/DataTable.vue Vue3 React
```

---

## 8.17 Exemplo 7: Documentador de API

```
.claude/skills/api-documenter/
└── SKILL.md
```

**SKILL.md:**
```markdown
---
name: api-documenter
description: Gera documentacao OpenAPI/Swagger completa a partir do codigo fonte
argument-hint: "[diretorio-de-rotas]"
allowed-tools: Read, Grep, Glob, Write, Bash
model: sonnet
context: fork
---

# Documentador de API

## Alvo

$ARGUMENTS

## Processo

1. **Escanear rotas** no diretorio informado
2. **Para cada rota, identificar**:
   - Metodo HTTP (GET, POST, PUT, DELETE, PATCH)
   - Path e parametros de rota
   - Query parameters
   - Request body (schema)
   - Response body (schema e status codes)
   - Headers obrigatorios
   - Autenticacao necessaria
   - Validacoes (Zod, Joi, class-validator)
3. **Inferir schemas** dos tipos TypeScript/Python
4. **Gerar documentacao** em formato OpenAPI 3.0
5. **Salvar** em docs/api.yaml ou docs/api.json

## Formato de Saida

Gere um arquivo OpenAPI 3.0 valido com:
- Info (titulo, versao, descricao)
- Servers
- Paths com operacoes
- Components/Schemas
- Security schemes
- Tags para organizacao

## Regras
- Inferir tipos dos schemas de validacao (Zod -> OpenAPI)
- Incluir exemplos em cada endpoint
- Agrupar por tag (recurso)
- Documentar erros comuns (400, 401, 403, 404, 500)
- Se ja existir documentacao, ATUALIZAR (nao substituir)
```

**Invocacao:**
```
/api-documenter src/api/routes/
/api-documenter src/controllers/
```

---

## 8.18 Exemplo 8: Analisador de Performance

```
.claude/skills/perf-analyzer/
└── SKILL.md
```

**SKILL.md:**
```markdown
---
name: perf-analyzer
description: Analisa performance do codigo e sugere otimizacoes com metricas
argument-hint: "[arquivo-ou-modulo]"
allowed-tools: Read, Grep, Glob, Bash
model: opus
context: fork
agent: Explore
---

# Analisador de Performance

## Alvo

$ARGUMENTS

## Checklist de Analise

### 1. Complexidade Algoritmica
- [ ] Identificar loops aninhados (O(n^2) ou pior)
- [ ] Buscar operacoes em arrays que poderiam usar Map/Set
- [ ] Verificar recursoes sem memoization
- [ ] Identificar sort + filter que poderiam ser combinados

### 2. Operacoes de I/O
- [ ] Queries N+1 (loop com query dentro)
- [ ] Falta de batching em operacoes de banco
- [ ] Leituras de arquivo desnecessarias
- [ ] Falta de cache para dados que mudam pouco
- [ ] Requisicoes HTTP sequenciais que poderiam ser paralelas

### 3. Memoria
- [ ] Memory leaks (event listeners nao removidos, closures)
- [ ] Buffers grandes nao liberados
- [ ] Acumulo em arrays/maps globais
- [ ] Copias desnecessarias de objetos grandes

### 4. Renderizacao (Frontend)
- [ ] Re-renders desnecessarios
- [ ] Falta de useMemo/useCallback
- [ ] Listas grandes sem virtualizacao
- [ ] Imagens sem lazy loading
- [ ] Bundle size excessivo

### 5. Concorrencia
- [ ] Operacoes async nao paralelizadas (Promise.all)
- [ ] Locks desnecessarios
- [ ] Race conditions
- [ ] Debounce/throttle ausente em handlers frequentes

## Formato de Saida

### Resumo de Performance
| Metrica | Situacao Atual | Risco |
|---------|---------------|-------|
| Complexidade | O(?) | Alto/Medio/Baixo |
| I/O | X queries/operacao | ... |
| Memoria | ~X MB estimado | ... |

### Problemas Encontrados

Para cada problema:
- **Arquivo**: caminho:linha
- **Severidade**: Critico / Alto / Medio / Baixo
- **Problema**: descricao
- **Impacto**: estimativa de impacto
- **Solucao**: como corrigir
- **Antes/Depois**: exemplo de codigo

### Quick Wins
[Top 3 mudancas que teriam mais impacto com menos esforco]
```

**Invocacao:**
```
/perf-analyzer src/services/report-generator.ts
/perf-analyzer src/api/
/perf-analyzer src/components/DataTable.tsx
```

---

## 8.19 Lab Pratico

### Exercicio 1: Criar skill simples de explicacao de codigo

```bash
mkdir -p .claude/skills/explainer

cat > .claude/skills/explainer/SKILL.md << 'EOF'
---
name: explainer
description: Explica codigo de forma simples com analogias
argument-hint: "[arquivo-ou-conceito]"
allowed-tools: Read, Grep, Glob
model: haiku
context: fork
agent: Explore
---

# Explicador Simples

Explique o seguinte de forma clara e acessivel: $ARGUMENTS

Regras:
1. Use uma analogia do cotidiano
2. Desenhe um diagrama ASCII se ajudar
3. Explique como se falasse com alguem sem experiencia tecnica
4. Maximo 200 palavras
5. Responda em portugues brasileiro
EOF

# Testar
claude
/explainer src/index.ts
/explainer o padrao MVC
```

### Exercicio 2: Criar skill de geracao de testes

```bash
mkdir -p .claude/skills/tester

cat > .claude/skills/tester/SKILL.md << 'EOF'
---
name: tester
description: Gera testes automatizados para um arquivo
argument-hint: "[arquivo]"
allowed-tools: Read, Grep, Glob, Edit, Write, Bash
model: sonnet
---

# Gerador de Testes

Gere testes para: $ARGUMENTS

Processo:
1. Leia o arquivo e entenda as funcoes
2. Identifique o framework de teste do projeto
3. Gere testes cobrindo happy path e edge cases
4. Execute os testes
5. Corrija falhas ate todos passarem
6. Reporte cobertura

Regras:
- Co-locar testes: modulo.test.ts ao lado de modulo.ts
- Padrao AAA (Arrange, Act, Assert)
- Naming: "should [verbo] when [condicao]"
- Mock apenas dependencias externas
EOF

# Testar
claude
/tester src/utils/validators.ts
```

### Exercicio 3: Skill com context: fork (subagente)

```bash
mkdir -p .claude/skills/codebase-overview

cat > .claude/skills/codebase-overview/SKILL.md << 'EOF'
---
name: codebase-overview
description: Gera visao geral completa do codebase
allowed-tools: Read, Grep, Glob, Bash
model: sonnet
context: fork
---

# Visao Geral do Codebase

Analise todo o projeto e gere uma visao geral completa:

1. **Stack tecnologica** (linguagens, frameworks, ferramentas)
2. **Estrutura de diretorios** (arvore com descricoes)
3. **Ponto de entrada** (como o app inicia)
4. **Modulos principais** (o que cada um faz)
5. **Dependencias externas** (e por que sao usadas)
6. **Como rodar** (build, test, dev)

Formato: Markdown com diagramas ASCII onde util.
Responda em portugues brasileiro.
EOF

# Testar
claude
/codebase-overview
```

### Exercicio 4: Skill com injecao dinamica

```bash
mkdir -p .claude/skills/git-summary

cat > .claude/skills/git-summary/SKILL.md << 'EOF'
---
name: git-summary
description: Resume atividade recente do git
allowed-tools: Read, Bash
model: haiku
context: fork
---

# Resumo de Atividade Git

## Dados

Branch atual: !`git branch --show-current`

Ultimos 10 commits:
!`git log --oneline -10`

Arquivos modificados (nao commitados):
!`git status --short`

Diff pendente:
!`git diff --stat`

## Tarefa

Crie um resumo em portugues brasileiro:
1. Em qual branch estamos e o que ela parece fazer
2. Resumo dos ultimos commits (agrupados por tipo)
3. O que esta pendente (nao commitado)
4. Sugestao de proximo passo
EOF

# Testar
claude
/git-summary
```

### Exercicio 5: Skill com argumentos posicionais

```bash
mkdir -p .claude/skills/compare

cat > .claude/skills/compare/SKILL.md << 'EOF'
---
name: compare
description: Compara dois arquivos, conceitos ou abordagens
argument-hint: "[item1] [item2]"
allowed-tools: Read, Grep, Glob
model: sonnet
context: fork
---

# Comparacao

## Itens para comparar

1. **Primeiro**: $1
2. **Segundo**: $2

## Analise

Compare os dois itens acima em:

1. **Similaridades**: O que tem em comum
2. **Diferencas**: O que difere
3. **Vantagens de cada um**: Quando usar um vs outro
4. **Trade-offs**: O que voce ganha e perde com cada opcao
5. **Recomendacao**: Qual usar em qual cenario

Use tabela comparativa e seja objetivo.
Responda em portugues brasileiro.
EOF

# Testar
claude
/compare React Vue
/compare src/old-auth.ts src/new-auth.ts
/compare REST GraphQL
```

### Exercicio 6: Testar skills bundled

```bash
# Fazer algumas mudancas no projeto primeiro
echo "// TODO: implementar" > temp-file.ts

claude

# Testar /simplify (analisa mudancas recentes)
/simplify

# Testar /debug
/debug o projeto nao esta rodando

# Limpar
rm temp-file.ts
```

### Exercicio 7: Skill user-level (global)

```bash
mkdir -p ~/.claude/skills/translate

cat > ~/.claude/skills/translate/SKILL.md << 'EOF'
---
name: translate
description: Traduz texto entre portugues e ingles mantendo contexto tecnico
argument-hint: "[texto-ou-arquivo]"
allowed-tools: Read
model: haiku
context: fork
---

# Tradutor Tecnico

Traduza o seguinte mantendo terminologia tecnica precisa: $ARGUMENTS

Regras:
- Se o texto esta em portugues, traduza para ingles
- Se esta em ingles, traduza para portugues brasileiro
- Mantenha termos tecnicos em ingles (API, endpoint, deploy, etc.)
- Mantenha formatacao Markdown
- Mantenha blocos de codigo inalterados
EOF

# Esta skill funciona em QUALQUER projeto
claude
/translate README.md
/translate "Como implementar autenticacao JWT com refresh tokens"
```

### Exercicio 8: Listar e verificar skills

```bash
claude

# Listar todas as skills disponiveis
/skills

# Verificar que suas skills aparecem
# Verificar prioridade (managed > project > user > plugin)
```

### Checklist de conclusao

- [ ] Criou skill simples de explicacao (read-only)
- [ ] Criou skill de geracao de testes (com edicao)
- [ ] Criou skill com context: fork (subagente isolado)
- [ ] Criou skill com injecao dinamica (`` !`comando` ``)
- [ ] Criou skill com argumentos posicionais ($1, $2)
- [ ] Testou skills bundled (/simplify, /debug)
- [ ] Criou skill user-level (~/.claude/skills/)
- [ ] Listou todas as skills com /skills
- [ ] Entende a diferenca entre invocacao automatica e manual
- [ ] Entende todos os campos do frontmatter

---

> **Proximo nivel**: [03 - Avancado](../03-avancado/README.md) - Onde voce vai aprender MCP, subagentes, hooks, worktrees, agent teams e muito mais
