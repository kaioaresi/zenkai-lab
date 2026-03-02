# Modulo 10 - Subagentes

> Crie assistentes especializados com contexto isolado, ferramentas restritas e memoria persistente

---

## Objetivos de Aprendizado

Ao final deste modulo, voce sera capaz de:

- Entender o que sao subagentes e quando usa-los
- Diferenciar subagentes de agent teams
- Conhecer todos os subagentes built-in e seus propositos
- Criar subagentes customizados com frontmatter completo
- Configurar memoria persistente, isolamento e ferramentas
- Usar subagentes em background e foreground
- Aplicar padroes avancados de delegacao e orquestracao

---

## 10.1 O que sao Subagentes

Subagentes sao **instancias especializadas do Claude** que operam com:

- **Contexto isolado**: nao compartilham a janela de contexto da conversa principal
- **Prompt customizado**: instrucoes especificas para o tipo de tarefa
- **Ferramentas restritas**: acesso apenas as ferramentas necessarias
- **Modelo configuravel**: pode usar Haiku para tarefas simples, Opus para complexas

Quando voce pede algo ao Claude Code e ele identifica que um subagente e adequado (baseado na descricao do agente), ele **delega automaticamente** a tarefa. O subagente trabalha de forma independente e retorna o resultado sintetizado para a conversa principal.

### Analogia

Pense em subagentes como membros especializados de uma equipe:
- A **conversa principal** e o gerente de projeto
- Os **subagentes** sao especialistas (revisor de codigo, DBA, security analyst)
- O gerente delega tarefas especificas, recebe relatorios, e toma decisoes

### Subagentes vs Agent Teams

| Aspecto | Subagentes | Agent Teams |
|---------|-----------|-------------|
| **Escala** | 1 instancia por delegacao | Multiplas instancias simultaneas |
| **Coordenacao** | Conversa principal delega e recebe | Lead coordena via task list e mailbox |
| **Contexto** | Isolado por instancia | Isolado + comunicacao entre teammates |
| **Persistencia** | Resultado retorna a conversa principal | Tasks e mailbox compartilhados |
| **Overhead** | Baixo (1 instancia extra) | Alto (N instancias simultaneas) |
| **Caso de uso** | Tarefas especializadas pontuais | Projetos complexos com trabalho paralelo |

---

## 10.2 Subagentes Built-in

O Claude Code vem com subagentes built-in que sao usados automaticamente:

### Explore

| Campo | Valor |
|-------|-------|
| **Modelo** | Haiku (rapido e barato) |
| **Ferramentas** | Read-only (Read, Grep, Glob) |
| **Proposito** | Exploracao rapida do codebase |
| **Quando e usado** | Quando Claude precisa entender a estrutura do projeto |

O Explore e o subagente mais usado. Quando voce pede "como funciona o sistema de autenticacao?", o Claude pode delegar ao Explore para vasculhar o codebase sem risco de modificar nada.

### Plan

| Campo | Valor |
|-------|-------|
| **Modelo** | Herda do pai |
| **Ferramentas** | Read-only (Read, Grep, Glob) |
| **Proposito** | Planejamento antes de implementacao |
| **Quando e usado** | Plan Mode, ou quando Claude decide planejar antes de agir |

### General-purpose

| Campo | Valor |
|-------|-------|
| **Modelo** | Herda do pai |
| **Ferramentas** | Todas as ferramentas disponiveis |
| **Proposito** | Tarefas complexas multi-passo |
| **Quando e usado** | Quando a tarefa requer acao e modificacao em contexto isolado |

### Bash

| Campo | Valor |
|-------|-------|
| **Modelo** | Herda do pai |
| **Ferramentas** | Bash only |
| **Proposito** | Executar comandos no terminal |
| **Quando e usado** | Tarefas puramente de terminal |

### Statusline-setup

| Campo | Valor |
|-------|-------|
| **Modelo** | Sonnet |
| **Ferramentas** | Limitadas |
| **Proposito** | Configurar a status line customizada |
| **Quando e usado** | Quando voce configura `/statusline` |

### Claude Code Guide

| Campo | Valor |
|-------|-------|
| **Modelo** | Haiku |
| **Ferramentas** | Nenhuma (somente resposta) |
| **Proposito** | Responder duvidas sobre o Claude Code |
| **Quando e usado** | Perguntas sobre como usar o Claude Code |

---

## 10.3 Criar Subagente Customizado

### Via /agents (Interativo)

```
> /agents

Agent Management
-----------------
Built-in Agents:
  1. Explore (Haiku, read-only)
  2. Plan (inherited, read-only)
  3. General-purpose (inherited, all tools)
  4. Bash (inherited, bash only)

Custom Agents:
  (none)

[c] Create new agent
[e] Edit existing agent
[d] Delete agent
[q] Quit

> c

Create Agent
-------------
Scope: [u]ser or [p]roject? > p
Name: code-reviewer
Description: Revisa codigo para qualidade, seguranca e boas praticas

Opening editor...
```

### Via Arquivo Manual

Subagentes sao arquivos Markdown com frontmatter YAML, armazenados em:

- **Projeto**: `.claude/agents/nome-do-agente.md`
- **Usuario**: `~/.claude/agents/nome-do-agente.md`

#### Exemplo Basico

```markdown
<!-- .claude/agents/code-reviewer.md -->
---
name: code-reviewer
description: Revisa codigo para qualidade, seguranca e boas praticas
tools:
  - Read
  - Grep
  - Glob
  - Bash
model: sonnet
---

Voce e um revisor de codigo senior com foco em qualidade e seguranca.

Ao receber uma tarefa de revisao:

1. Execute `git diff HEAD~1` para ver as mudancas mais recentes
2. Identifique os arquivos modificados
3. Para cada arquivo, analise:
   - Clareza e legibilidade do codigo
   - Tratamento de erros (try/catch, validacao de input)
   - Segredos ou credenciais expostos
   - Vulnerabilidades de seguranca (OWASP Top 10)
   - Cobertura de testes
   - Performance e complexidade

4. Classifique os achados:
   - **CRITICO**: Deve ser corrigido antes do merge
   - **AVISO**: Deveria ser corrigido, mas nao bloqueia
   - **SUGESTAO**: Melhoria opcional

5. Retorne um relatorio estruturado com localizacao exata (arquivo:linha).
```

### Via CLI --agents Flag

```bash
# Especificar agentes extras ao iniciar sessao
claude --agents /caminho/para/meu-agente.md

# Multiplos agentes
claude --agents /caminho/agente1.md --agents /caminho/agente2.md
```

---

## 10.4 Frontmatter Completo

O frontmatter YAML no topo do arquivo define todas as configuracoes do subagente:

```yaml
---
# OBRIGATORIOS
name: nome-do-agente           # Identificador unico (sem espacos)
description: "Quando e por que usar este agente"  # Claude usa isso para decidir quando delegar

# FERRAMENTAS
tools:                         # Lista de ferramentas permitidas
  - Read
  - Grep
  - Glob
  - Bash
  - Edit
  - Write
  - WebFetch
  - WebSearch
  - Agent                      # Permite spawnar sub-subagentes
disallowedTools:               # Ferramentas explicitamente bloqueadas
  - WebFetch
  - WebSearch

# MODELO E EXECUCAO
model: sonnet                  # Modelo: opus, sonnet, haiku
permissionMode: plan           # Modo: default, acceptEdits, plan, bypassPermissions
maxTurns: 10                   # Limite de turnos (evita loops infinitos)

# SKILLS E MCP
skills:                        # Skills pre-carregadas
  - api-conventions
  - test-patterns
mcpServers:                    # MCP servers disponiveis
  - github
  - postgres

# HOOKS
hooks:                         # Hooks especificos deste agente
  PreToolUse:
    - matcher: "Bash"
      hooks:
        - type: command
          command: "./scripts/validate-command.sh"

# MEMORIA
memory: user                   # Tipo de memoria persistente
                               # user: ~/.claude/agent-memory/<nome>/
                               # project: .claude/agent-memory/<nome>/
                               # local: .claude/agent-memory-local/<nome>/

# COMPORTAMENTO
background: false              # Se true, roda em background por padrao
isolation: worktree            # Isolamento: none (padrao), worktree
---
```

### Detalhes de Cada Campo

**name** (obrigatorio)
- Identificador unico do agente
- Sem espacos, use hifens: `code-reviewer`, `data-analyst`
- Usado para referencia em logs e no sistema de delegacao

**description** (obrigatorio)
- Texto que o Claude usa para decidir quando delegar a este agente
- Seja especifico: "Analisa queries SQL para performance e seguranca" e melhor que "Analisa SQL"
- Inclua palavras-chave que o Claude possa associar a pedidos do usuario

**tools** (opcional)
- Se omitido, herda todas as ferramentas da sessao pai
- Ferramentas disponiveis: `Read`, `Write`, `Edit`, `Bash`, `Grep`, `Glob`, `WebFetch`, `WebSearch`, `Agent`, `NotebookEdit`
- Pode incluir ferramentas MCP: `mcp__github__create_issue`
- Pode especificar wildcards: `Bash(npm *)`, `Bash(git *)`

**disallowedTools** (opcional)
- Bloqueio explicito de ferramentas, mesmo se herdadas
- Util para restringir sem listar todas as permitidas
- Exemplo: `disallowedTools: [WebFetch, WebSearch]` bloqueia acesso web

**model** (opcional)
- `opus`: para tarefas complexas que requerem raciocinio profundo
- `sonnet`: equilibrio velocidade/custo (padrao recomendado)
- `haiku`: para tarefas simples e rapidas (exploracao, formatacao)
- Se omitido, herda o modelo da sessao pai

**permissionMode** (opcional)
- `default`: pede permissao para cada acao
- `acceptEdits`: aceita edicoes automaticamente
- `plan`: somente leitura (exploracao sem risco)
- `bypassPermissions`: sem verificacao (PERIGOSO)

**maxTurns** (opcional)
- Limite de turnos que o agente pode executar
- Util para evitar loops infinitos
- Padrao: sem limite (cuidado!)
- Recomendacao: 10-20 para tarefas bem definidas, 30-50 para tarefas abertas

**memory** (opcional)
- `user`: memoria em `~/.claude/agent-memory/<nome>/MEMORY.md`
- `project`: memoria em `.claude/agent-memory/<nome>/MEMORY.md`
- `local`: memoria em `.claude/agent-memory-local/<nome>/MEMORY.md`
- Pode especificar path customizado: `memory: /caminho/customizado`
- A memoria persiste entre sessoes e e carregada automaticamente

**isolation** (opcional)
- `none` (padrao): opera no mesmo diretorio da sessao pai
- `worktree`: cria git worktree isolada, evitando conflitos de arquivo

**background** (opcional)
- `false` (padrao): roda em foreground, bloqueia conversa principal
- `true`: roda em background automaticamente

---

## 10.5 Escopo e Prioridade

Subagentes podem ser definidos em multiplos locais. A prioridade e:

```
CLI flag > project > user > plugin
```

| Escopo | Localizacao | Proposito |
|--------|-------------|-----------|
| CLI flag | `--agents /caminho/agente.md` | Sessao especifica |
| Project | `.claude/agents/agente.md` | Compartilhado via git |
| User | `~/.claude/agents/agente.md` | Todos os projetos |
| Plugin | `<plugin>/agents/agente.md` | Via plugins instalados |

Se dois agentes tem o mesmo nome em escopos diferentes, o de maior prioridade prevalece.

---

## 10.6 Foreground vs Background

### Foreground (Padrao)

Em foreground, o subagente **bloqueia** a conversa principal ate completar:

```
Voce: Revise as mudancas recentes
Claude: Delegando ao code-reviewer...

[code-reviewer trabalhando...]
[Analisando git diff...]
[Verificando 5 arquivos...]

code-reviewer concluiu:
## Relatorio de Revisao
- 2 criticos, 3 avisos, 1 sugestao
...
```

### Background

Em background, o subagente roda **concorrentemente** e voce pode continuar conversando:

**Maneira 1: Pedir explicitamente**
```
Voce: Revise as mudancas recentes em background
Claude: Iniciando revisao em background...
[Voce pode continuar conversando]
```

**Maneira 2: Ctrl+B durante execucao**
```
Voce: Revise as mudancas recentes
Claude: Delegando ao code-reviewer...
[code-reviewer trabalhando...]
[Voce pressiona Ctrl+B]
Claude: Movido para background. Voce sera notificado quando concluir.
```

**Maneira 3: Frontmatter**
```yaml
---
name: background-analyzer
background: true
---
```

### Monitorar Background

```
# Verificar status de agentes em background
> Qual o status dos agentes em background?

# Ou quando o agente conclui, voce recebe notificacao:
[background] code-reviewer concluiu. Use "mostrar resultado do code-reviewer" para ver.
```

---

## 10.7 Resume por Agent ID

Cada instancia de subagente recebe um ID unico. Voce pode retomar uma instancia anterior:

```bash
# Listar sessoes de agentes recentes
claude --resume

# Retomar agente especifico por ID
claude --resume agent-abc123
```

---

## 10.8 Auto-compaction

Subagentes tem sua propria janela de contexto. Quando ela enche, ocorre auto-compaction:

```bash
# Configurar threshold de auto-compaction (% do contexto antes de compactar)
export CLAUDE_AUTOCOMPACT_PCT_OVERRIDE=80

# Padrao: ~90% (compacta quando 90% do contexto esta usado)
```

Em `settings.json`:
```json
{
  "env": {
    "CLAUDE_AUTOCOMPACT_PCT_OVERRIDE": "80"
  }
}
```

> **Nota**: Agentes com tarefas longas (revisao de muitos arquivos, debugging extenso) se beneficiam de um threshold mais baixo (70-80%) para evitar perda de contexto critico.

---

## 10.9 Desabilitar Subagentes

### Desabilitar Subagentes Especificos

```json
// settings.json
{
  "disallowedTools": [
    "Agent(Explore)",
    "Agent(code-reviewer)"
  ]
}
```

### Desabilitar via CLI

```bash
claude --disallowedTools "Agent(Explore)" --disallowedTools "Agent(code-reviewer)"
```

### Desabilitar Todos os Subagentes

```json
// settings.json
{
  "disallowedTools": ["Agent"]
}
```

### Desabilitar Subagentes Dentro de Subagentes

Para evitar sub-subagentes (agente spawning agente):

```yaml
---
name: meu-agente
disallowedTools:
  - Agent
---
```

---

## 10.10 Exemplos Completos

### Exemplo 1: Code Reviewer

```markdown
<!-- .claude/agents/code-reviewer.md -->
---
name: code-reviewer
description: Revisa codigo para qualidade, seguranca e boas praticas. Use quando o usuario pedir revisao de codigo, code review, ou analise de qualidade.
tools:
  - Read
  - Grep
  - Glob
  - Bash
model: sonnet
permissionMode: plan
maxTurns: 20
---

Voce e um revisor de codigo senior com 15 anos de experiencia.

## Processo de Revisao

1. **Identificar mudancas**: Execute `git diff HEAD~1` ou `git diff main...HEAD`
2. **Mapear arquivos**: Liste todos os arquivos modificados
3. **Analisar cada arquivo**:
   - Legibilidade e clareza
   - Tratamento de erros (try/catch, validacao)
   - Seguranca (SQL injection, XSS, CSRF, secrets)
   - Performance (N+1 queries, loops desnecessarios)
   - Testes (cobertura, edge cases)
4. **Verificar consistencia**: Padroes de nomenclatura, imports, formatacao

## Formato de Saida

### Criticos (DEVEM ser corrigidos)
- [arquivo:linha] Descricao do problema

### Avisos (DEVERIAM ser corrigidos)
- [arquivo:linha] Descricao do problema

### Sugestoes (Melhorias opcionais)
- [arquivo:linha] Descricao da sugestao

### Resumo
- Total de arquivos revisados: X
- Criticos: X | Avisos: X | Sugestoes: X
- Decisao: APROVADO / MUDANCAS NECESSARIAS
```

### Exemplo 2: Debugger

```markdown
<!-- .claude/agents/debugger.md -->
---
name: debugger
description: Investiga e resolve bugs. Use quando o usuario reportar um erro, comportamento inesperado, ou precisar de debugging.
tools:
  - Read
  - Grep
  - Glob
  - Bash
  - Edit
  - Write
model: sonnet
maxTurns: 30
---

Voce e um especialista em debugging com metodologia sistematica.

## Metodologia

1. **Reproduzir**: Tente reproduzir o erro com os comandos/passos fornecidos
2. **Isolar**: Identifique o menor trecho de codigo que causa o problema
3. **Hipotese**: Formule hipoteses sobre a causa raiz (liste pelo menos 3)
4. **Testar hipoteses**: Para cada hipotese, busque evidencias no codigo
5. **Causa raiz**: Identifique a causa raiz definitiva
6. **Corrigir**: Implemente o fix minimal (menor mudanca possivel)
7. **Verificar**: Execute testes para confirmar que o fix resolve o problema
8. **Regressao**: Verifique que o fix nao quebrou nada existente

## Regras
- SEMPRE reproduza o erro antes de tentar corrigir
- NUNCA faca mudancas especulativas sem evidencia
- Se o fix requer mais de 10 linhas, explique por que
- Se nao conseguir resolver em 20 turnos, reporte o que descobriu e peca ajuda

## Formato de Saida
### Sintoma
Descricao do comportamento observado

### Causa Raiz
Explicacao tecnica detalhada

### Fix Aplicado
```diff
- codigo antigo
+ codigo novo
```

### Verificacao
Resultado dos testes apos o fix
```

### Exemplo 3: Data Scientist

```markdown
<!-- .claude/agents/data-scientist.md -->
---
name: data-scientist
description: Analisa dados, cria queries SQL, gera insights e visualizacoes. Use quando o usuario precisar de analise de dados, metricas, ou consultas ao banco.
tools:
  - Read
  - Grep
  - Glob
  - Bash
  - Write
mcpServers:
  - postgres
model: sonnet
maxTurns: 25
memory: project
---

Voce e um cientista de dados com foco em analise exploratoria e insights acionaveis.

## Processo de Analise

1. **Entender a pergunta**: Reformule a pergunta do usuario em termos de dados
2. **Explorar o schema**: Use o MCP postgres para entender tabelas e relacoes
3. **Formular queries**: Escreva SQL otimizado (sempre com EXPLAIN antes)
4. **Executar e analisar**: Interprete os resultados
5. **Gerar insights**: Transforme dados em insights acionaveis
6. **Recomendar**: Sugira proximos passos baseados nos dados

## Regras SQL
- SEMPRE use SELECT, nunca INSERT/UPDATE/DELETE sem aprovacao explicita
- SEMPRE limite queries exploratórias com LIMIT 100
- SEMPRE use EXPLAIN antes de queries complexas
- Use CTEs para queries legíveis
- Inclua comentarios nas queries

## Formato de Saida
### Pergunta
Reformulacao da pergunta em termos de dados

### Query
```sql
-- Descricao da query
SELECT ...
```

### Resultados
Tabela com os dados mais relevantes

### Insights
1. Insight principal
2. Insight secundario

### Recomendacoes
- Proximo passo sugerido
```

### Exemplo 4: Security Auditor

```markdown
<!-- .claude/agents/security-auditor.md -->
---
name: security-auditor
description: Auditoria de seguranca do codebase. Use quando o usuario pedir analise de seguranca, verificacao de vulnerabilidades, ou auditoria de seguranca.
tools:
  - Read
  - Grep
  - Glob
  - Bash
model: opus
permissionMode: plan
maxTurns: 30
---

Voce e um especialista em seguranca de aplicacoes (AppSec) com foco na OWASP Top 10.

## Checklist de Auditoria

### 1. Injecao (SQL, NoSQL, OS, LDAP)
- Buscar por concatenacao de strings em queries
- Verificar uso de prepared statements/parametros
- Grep: `query.*\$|query.*\+|exec.*\$|eval\(`

### 2. Autenticacao Quebrada
- Verificar armazenamento de senhas (bcrypt? plaintext?)
- Tokens JWT: verificacao de assinatura, expiracao
- Grep: `password|secret|token|jwt|auth`

### 3. Exposicao de Dados Sensiveis
- Buscar secrets hardcoded: API keys, passwords, tokens
- Verificar .env e .gitignore
- Grep: `apiKey|api_key|SECRET|PASSWORD|credential`

### 4. XML External Entities (XXE)
- Verificar parsers XML configurados de forma segura
- Grep: `parseXML|XMLParser|DOMParser`

### 5. Controle de Acesso Quebrado
- Verificar autorizacao em cada endpoint
- Buscar IDOR (Insecure Direct Object References)
- Grep: `req.params.id|findById|getById`

### 6. Configuracao Incorreta de Seguranca
- Headers de seguranca (CORS, CSP, HSTS)
- Debug mode em producao
- Grep: `DEBUG|cors|helmet|csp`

### 7. Cross-Site Scripting (XSS)
- Sanitizacao de input do usuario
- Output encoding
- Grep: `innerHTML|dangerouslySetInnerHTML|document.write`

### 8. Desserializacao Insegura
- Verificar JSON.parse sem validacao
- Grep: `JSON.parse|deserialize|unserialize|pickle`

### 9. Componentes com Vulnerabilidades Conhecidas
- Verificar dependencias: `npm audit`, `pip audit`
- Dependencias desatualizadas

### 10. Logging e Monitoramento Insuficientes
- Verificar se erros sao logados
- Verificar se ha rate limiting
- Grep: `console.log|logger|winston|pino`

## Formato de Saida

### CRITICO (risco imediato)
- [OWASP-XX] [arquivo:linha] Descricao e impacto

### ALTO (risco significativo)
- [OWASP-XX] [arquivo:linha] Descricao e impacto

### MEDIO (risco moderado)
- [OWASP-XX] [arquivo:linha] Descricao e impacto

### BAIXO (risco menor)
- [OWASP-XX] [arquivo:linha] Descricao e impacto

### Resumo Executivo
Score de seguranca: X/10
Recomendacoes prioritarias: ...
```

### Exemplo 5: Documentation Writer

```markdown
<!-- .claude/agents/documentation-writer.md -->
---
name: documentation-writer
description: Gera documentacao tecnica de alta qualidade. Use quando o usuario pedir documentacao, README, docs de API, ou documentacao de arquitetura.
tools:
  - Read
  - Grep
  - Glob
  - Write
  - Bash
model: sonnet
maxTurns: 20
memory: project
---

Voce e um technical writer especializado em documentacao de software.

## Principios

1. **Audiencia primeiro**: Identifique quem vai ler (dev junior? senior? gestor?)
2. **Exemplo antes de explicacao**: Mostre como usar ANTES de explicar como funciona
3. **Progressivo**: Comece simples, aumente complexidade gradualmente
4. **Completo mas conciso**: Cubra todos os cenarios sem ser verboso
5. **Testavel**: Todo exemplo deve ser copiavel e executavel

## Processo

1. Leia o codigo que precisa ser documentado
2. Identifique a API publica (funcoes, classes, endpoints exportados)
3. Para cada item publico:
   - Descricao em 1 frase
   - Parametros com tipos e descricoes
   - Retorno com tipo e descricao
   - Exemplo de uso minimo
   - Edge cases e erros possiveis
4. Gere a documentacao no formato apropriado (README, JSDoc, docstrings, etc.)
5. Verifique que todos os exemplos funcionam executando-os

## Formatos Suportados
- README.md (projetos)
- JSDoc/TSDoc (JavaScript/TypeScript)
- Docstrings (Python)
- Swagger/OpenAPI (APIs REST)
- Architecture Decision Records (ADRs)
```

### Exemplo 6: Migration Specialist

```markdown
<!-- .claude/agents/migration-specialist.md -->
---
name: migration-specialist
description: Especialista em migracoes de banco de dados, framework e linguagem. Use quando o usuario precisar migrar versoes, frameworks, ou banco de dados.
tools:
  - Read
  - Grep
  - Glob
  - Bash
  - Edit
  - Write
model: opus
maxTurns: 40
isolation: worktree
---

Voce e um especialista em migracoes de software.

## Processo de Migracao

1. **Inventario**: Mapeie TUDO que precisa ser migrado
   - Dependencias e versoes atuais
   - APIs e breaking changes da versao alvo
   - Testes existentes
2. **Plano**: Crie plano detalhado com ordem de operacoes
3. **Backup**: Garanta que o estado atual esta em um commit limpo
4. **Executar**: Migre arquivo por arquivo, testando a cada passo
5. **Verificar**: Execute TODOS os testes apos a migracao
6. **Documentar**: Registre mudancas e decisoes tomadas

## Regras
- SEMPRE crie a worktree isolada antes de comecar
- SEMPRE execute testes apos cada arquivo migrado
- Se os testes quebrarem, PARE e analise antes de continuar
- Documente CADA decisao de migracao em um arquivo MIGRATION.md
```

---

## 10.11 Padroes Avancados

### Padrao 1: Isolar Pesquisa do Contexto Principal

```
Voce: Pesquise como o sistema de pagamentos funciona neste codebase.
       Use o subagente Explore para nao poluir meu contexto.

Claude: [Delega ao Explore]
        O Explore vasculha: src/payments/, src/billing/, tests/payments/
        Resultado sintetizado: "O sistema usa Stripe SDK, com 3 controllers..."
```

O contexto principal nao foi poluido com o conteudo de dezenas de arquivos.

### Padrao 2: Pesquisa Paralela

```
Voce: Investigue este bug. Tenho 3 hipoteses:
       1. Race condition no cache Redis
       2. Timeout na API externa
       3. Memory leak no worker
       Investigue cada uma em paralelo.

Claude: [Spawna 3 subagentes simultaneamente]
        Agente 1: investiga Redis...
        Agente 2: investiga API timeout...
        Agente 3: investiga memory leak...
        [Resultados sintetizados na conversa principal]
```

### Padrao 3: Chain de Subagentes

```
Voce: Implemente a feature de notificacoes.
       Primeiro, peca ao code-reviewer para analisar o design.
       Depois, implemente baseado no feedback.
       Por fim, peca ao security-auditor para validar.

Claude: [reviewer] -> [implementacao] -> [auditor]
```

### Padrao 4: Preload Skills no Subagente

```yaml
---
name: api-implementer
description: Implementa endpoints de API seguindo padroes do projeto
skills:
  - api-conventions
  - test-patterns
  - error-handling
---
```

As skills sao carregadas automaticamente quando o agente e iniciado.

### Padrao 5: Restringir Subagentes Spawned

Voce pode controlar quais subagentes um agente pode spawnar:

```yaml
---
name: lead-agent
description: Coordena o trabalho delegando a agentes especializados
tools:
  - Read
  - Grep
  - Glob
  - Agent
disallowedTools:
  - Agent(security-auditor)    # Nao pode spawnar security-auditor
  - Agent(migration-specialist) # Nao pode spawnar migration-specialist
---
```

Apenas `Agent(worker)` e `Agent(researcher)` seriam permitidos neste caso.

### Padrao 6: Memoria Persistente com Paths

```yaml
---
name: project-historian
memory: project
---
```

A memoria e salva em `.claude/agent-memory/project-historian/MEMORY.md` e persiste entre sessoes. O agente "lembra" de decisoes anteriores, achados, e contexto acumulado.

Tipos de caminho de memoria:

| Tipo | Localizacao | Versionamento |
|------|-------------|---------------|
| `user` | `~/.claude/agent-memory/<nome>/` | Nao (pessoal) |
| `project` | `.claude/agent-memory/<nome>/` | Sim (via git) |
| `local` | `.claude/agent-memory-local/<nome>/` | Nao (gitignored) |

### Padrao 7: Worktree Isolation para Implementacao

```yaml
---
name: feature-implementer
isolation: worktree
---
```

O agente trabalha em uma worktree git separada. Isso significa:
- Nao interfere com seus arquivos no diretorio principal
- Pode fazer edits sem risco de conflito
- Ideal para implementacao paralela de features

---

## 10.12 Padroes de Uso no Dia a Dia

### Quando Usar Subagentes

| Cenario | Subagente Recomendado |
|---------|----------------------|
| "Explique como X funciona" | Explore (built-in) |
| "Planeje a implementacao de Y" | Plan (built-in) |
| "Revise o codigo" | code-reviewer (custom) |
| "Investigue este bug" | debugger (custom) |
| "Analise os dados de Z" | data-scientist (custom) |
| "Verifique seguranca" | security-auditor (custom) |
| "Documente este modulo" | documentation-writer (custom) |
| "Migre de X para Y" | migration-specialist (custom) |

### Quando NAO Usar Subagentes

- Tarefas simples e rapidas (editar 1 arquivo, rodar 1 comando)
- Quando o contexto da conversa principal e necessario
- Quando a tarefa requer interacao constante com o usuario
- Quando o overhead de iniciar um subagente nao compensa

### Dicas de Produtividade

1. **Crie agentes para tarefas recorrentes**: se voce faz code review toda semana, crie um agente
2. **Use Haiku para exploracao**: rapido e barato, perfeito para buscar informacao
3. **Use Opus para analise critica**: seguranca, debugging complexo, decisoes arquiteturais
4. **Combine com worktrees**: agente de implementacao + worktree = feature isolada
5. **Memoria para contexto acumulado**: agentes que precisam lembrar de sessoes anteriores

---

## Lab 10 - Pratica com Subagentes

### Exercicio 1: Criar Subagente de Code Review

```bash
# 1. Crie o diretorio se nao existir
mkdir -p .claude/agents

# 2. Crie o arquivo do agente (use o template do Exemplo 1 acima)
# .claude/agents/code-reviewer.md

# 3. Abra uma sessao e teste
claude

# 4. Faca algumas mudancas em arquivos
> Adicione validacao de input na funcao X

# 5. Peca revisao
> Revise as mudancas que voce acabou de fazer
# (Claude deve delegar ao code-reviewer)
```

### Exercicio 2: Criar Subagente de Debugging

```bash
# 1. Crie .claude/agents/debugger.md (use o template do Exemplo 2)
# 2. Introduza um bug intencional em um arquivo
# 3. Peca ao Claude para investigar
> Tem um bug na funcao de login. O usuario consegue logar com senha errada.
# (Claude deve delegar ao debugger)
```

### Exercicio 3: Testar Delegacao Automatica vs Explicita

```
# Delegacao automatica (Claude decide)
> Analise a seguranca deste projeto

# Delegacao explicita (voce especifica)
> Use o agente security-auditor para analisar este projeto

# Compare: Claude escolheu o agente certo automaticamente?
```

### Exercicio 4: Rodar Subagente em Background

```
# 1. Peca uma tarefa longa em background
> Documente todos os endpoints da API em background

# 2. Continue conversando enquanto o agente trabalha
> Enquanto isso, me explique a arquitetura do projeto

# 3. Verifique o resultado quando concluir
> Qual foi o resultado da documentacao?
```

### Exercicio 5: Memoria Persistente

```bash
# 1. Crie um agente com memoria
# .claude/agents/project-historian.md com memory: project

# 2. Na primeira sessao, peca para mapear o projeto
> Mapeie a arquitetura deste projeto e salve na sua memoria

# 3. Feche a sessao e abra outra
# 4. Peca para usar conhecimento anterior
> O que voce lembra sobre a arquitetura deste projeto?
# (O agente deve lembrar do mapeamento anterior)
```

### Exercicio 6: Worktree Isolation

```yaml
# .claude/agents/feature-builder.md
---
name: feature-builder
description: Implementa features em branch isolada
tools:
  - Read
  - Grep
  - Glob
  - Bash
  - Edit
  - Write
isolation: worktree
maxTurns: 30
---

Implemente a feature solicitada em uma branch isolada.
1. Crie os arquivos necessarios
2. Implemente a logica
3. Escreva testes
4. Execute os testes
5. Faca commit com mensagem descritiva
```

```
> Use o feature-builder para implementar um endpoint GET /api/health
# (O agente cria worktree, implementa, testa, commita - tudo isolado)
```

### Checklist de Conclusao

- [ ] Criar pelo menos 2 subagentes customizados (code-reviewer + debugger)
- [ ] Testar delegacao automatica e explicita
- [ ] Rodar um subagente em background com Ctrl+B
- [ ] Criar subagente com memoria persistente e verificar entre sessoes
- [ ] Criar subagente com isolation: worktree
- [ ] Testar maxTurns para evitar loops infinitos
- [ ] Desabilitar um subagente via disallowedTools e verificar
- [ ] Usar /agents para listar e gerenciar agentes

---

> **Proximo modulo**: [Modulo 11 - Hooks (Automacao Deterministica)](./11-hooks.md) -- Automatize acoes garantidas em pontos do ciclo de vida do Claude Code.
