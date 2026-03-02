# Claude Code - Treinamento Completo

> De zero a produtivo: domine o Claude Code do terminal ao deployment

---

## Visao Geral do Treinamento

| Item | Detalhe |
|------|---------|
| **Nivel** | Iniciante ao Avancado |
| **Pre-requisitos** | Terminal basico, Git basico, conta Anthropic Pro |
| **Formato** | Modulos progressivos com exercicios praticos |
| **Filosofia** | Aprender fazendo - cada modulo tem lab pratico |

---

## MODULO 01 - Fundamentos e Instalacao

### 1.1 O que e Claude Code
- Diferenca entre Claude (chat) vs Claude Code (agente de engenharia)
- Ambientes disponiveis: Terminal CLI, VS Code, JetBrains, Desktop App, Web, Chrome Extension
- Quando usar Claude Code vs ChatGPT/Copilot
- Modelo mental: Claude Code como um engenheiro junior pareando com voce

### 1.2 Assinatura e Acesso
- Plano Pro vs Max vs Team vs Enterprise
- Limites de uso por plano
- Como verificar status da conta

### 1.3 Instalacao
- Instalacao no Linux/WSL: `curl -fsSL https://claude.ai/install.sh | bash`
- Instalacao no macOS: Homebrew ou script
- Instalacao no Windows: PowerShell ou Git Bash
- Verificacao: `claude --version`
- Primeiro login: `claude auth login`

### 1.4 Primeiro Contato
- Iniciar sessao: `cd projeto && claude`
- Fazer a primeira pergunta
- Entender o fluxo: prompt -> raciocinio -> acao -> resultado
- Sair da sessao

### Lab 01
- [ ] Instalar Claude Code
- [ ] Fazer login
- [ ] Abrir um projeto existente e pedir para explicar a estrutura
- [ ] Usar `/cost` para ver o consumo

---

## MODULO 02 - IDEs e Integracao

### 2.1 VS Code Extension
- Instalacao via Marketplace
- Atalhos: `Cmd/Ctrl+Shift+Esc` (nova aba), `Cmd/Ctrl+Esc` (foco)
- @ mentions: `@arquivo.ts`, `@arquivo.ts#5-10`, `@pasta/`
- Inline diffs: aceitar/rejeitar mudancas
- Configuracoes da extensao (settings.json do VS Code)

### 2.2 JetBrains (IntelliJ, PyCharm, WebStorm)
- Instalacao via Marketplace
- Menu Tools -> Claude Code
- Diff viewing e selection context

### 2.3 Terminal Puro (Recomendado)
- Por que o terminal e o ambiente mais poderoso
- Integracao terminal + IDE: comando `/ide`
- Multiplas sessoes em tabs/tmux

### 2.4 Desktop App
- Quando usar o app desktop
- Multi-session support
- Sessoes remotas: `claude --remote`

### Lab 02
- [ ] Configurar Claude Code no VS Code
- [ ] Usar @ mentions para referenciar arquivos
- [ ] Testar inline diffs aceitando e rejeitando
- [ ] Conectar terminal ao IDE com `/ide`

---

## MODULO 03 - Tokens, Contexto e Modelos

### 3.1 O que sao Tokens
- Token ≈ 3/4 de uma palavra (ingles) ou ~1/2 palavra (portugues)
- Tudo consome tokens: arquivos lidos, outputs de comandos, historico, instrucoes
- Input tokens vs Output tokens vs Thinking tokens

### 3.2 Janela de Contexto
- Tamanho da janela (200k tokens)
- Como monitorar: `/context`, `/cost`
- Status line customizada: `/statusline`
- Variaveis disponiveis: `${contextPercent}`, `${totalCost}`, `${gitBranch}`

### 3.3 Context Rot (Apodrecimento de Contexto)
- O que e: performance degrada conforme contexto enche
- Sintomas: respostas genericas, ignora instrucoes, loops
- Como prevenir: `/clear` entre tarefas, `/compact` para comprimir

### 3.4 Modelos Disponiveis
- **Opus**: mais capaz, mais caro, pensamento profundo
- **Sonnet**: equilibrio velocidade/custo (padrao recomendado)
- **Haiku**: rapido e barato para tarefas simples
- Trocar modelo: `/model` ou `--model sonnet`
- Modo rapido: `/fast` (mesmo modelo, output mais rapido)

### 3.5 Extended Thinking
- O que e: tokens de raciocinio antes da resposta
- Quando usar: decisoes arquiteturais, debugging complexo, algoritmos
- Configurar: `/config`, `MAX_THINKING_TOKENS=10000`
- Effort level (Opus): low, medium, high

### 3.6 Custos na Pratica
- Media: ~$6/dia por desenvolvedor
- 90% dos usuarios: < $12/dia
- Comando `/cost` para monitorar
- Dicas para reduzir custos

### Lab 03
- [ ] Configurar status line com contexto e custo
- [ ] Testar `/compact` e verificar diferenca no `/context`
- [ ] Trocar entre modelos e comparar velocidade/qualidade
- [ ] Monitorar custos de uma sessao completa

---

## MODULO 04 - CLAUDE.md - O Cerebro do Projeto

### 4.1 O que e o CLAUDE.md
- Arquivo de instrucoes que carrega em toda sessao
- Analogia: e como o onboarding de um novo dev no time
- Diferenca de CLAUDE.md vs prompts manuais

### 4.2 Hierarquia de Arquivos (Prioridade)
1. **Managed Policy**: `/etc/claude-code/CLAUDE.md` (org-wide, nao pode excluir)
2. **Projeto Root**: `./CLAUDE.md` ou `./.claude/CLAUDE.md` (compartilhado via git)
3. **Usuario Home**: `~/.claude/CLAUDE.md` (todos os projetos)
4. **Local**: `./CLAUDE.local.md` (gitignored, pessoal)
5. **Subdiretorios**: `./src/api/CLAUDE.md` (carregado sob demanda)

### 4.3 O que Incluir
- Comandos de build e test
- Regras de estilo que diferem do padrao
- Instrucoes de teste e runner preferido
- Convencoes de git (branch naming, PR)
- Decisoes arquiteturais
- Variaveis de ambiente e configuracoes

### 4.4 O que NAO Incluir
- Coisas que Claude infere do codigo
- Convencoes padrao da linguagem
- Documentacao detalhada de API (linkar ao inves)
- Informacoes que mudam frequentemente
- Obviedades como "escreva codigo limpo"

### 4.5 Tamanho e Performance
- Meta: < 200 linhas
- Se inchando: mover para skills ou `.claude/rules/`
- Se Claude ignora regras: arquivo provavelmente grande demais

### 4.6 Importar Arquivos Externos
- Sintaxe `@caminho/arquivo`
- Paths relativos, absolutos e home (`@~/`)
- Profundidade maxima: 5 niveis de referencia

### 4.7 Exemplo Completo de CLAUDE.md
```markdown
# Comandos
- Build: `npm run build`
- Test: `npm test`
- Lint: `npm run lint` -- executar antes de commits

# Estilo de Codigo
- ES modules (import/export), nunca CommonJS
- 2 espacos de indentacao
- const > let > var
- Trailing commas em multi-line

# Arquitetura
- API handlers: `src/api/handlers/`
- Componentes: `src/components/`
- Testes co-locados: `modulo.test.ts` ao lado de `modulo.ts`

# Git
- Branches: `feature/descricao`, `bugfix/numero`
- Sempre criar PR antes de merge na main
```

### Lab 04
- [ ] Criar CLAUDE.md para um projeto existente
- [ ] Usar `/init` para gerar CLAUDE.md automaticamente
- [ ] Testar hierarquia: criar CLAUDE.md no root e em subdiretorio
- [ ] Usar `@` imports para referenciar docs externos
- [ ] Verificar que Claude segue as regras definidas

---

## MODULO 05 - Diretorio .claude e Configuracoes

### 5.1 Mapa Completo do .claude/
```
.claude/
├── CLAUDE.md                  # Instrucoes do projeto
├── CLAUDE.local.md            # Instrucoes locais (gitignored)
├── settings.json              # Configuracoes compartilhadas (git)
├── settings.local.json        # Configuracoes locais (gitignored)
├── skills/                    # Skills customizadas
├── agents/                    # Subagentes customizados
├── rules/                     # Regras organizadas por topico
├── hooks/                     # Scripts de hooks
├── worktrees/                 # Worktrees gerenciadas
├── agent-memory/              # Memoria persistente de subagentes
├── .mcp.json                  # MCP servers (compartilhado)
└── .mcp.local.json            # MCP servers (local)
```

### 5.2 settings.json - Referencia Completa
- Permissoes: `permissions.allow`, `permissions.deny`, `defaultMode`
- Sandbox: `sandbox.enabled`, `sandbox.network.allowedDomains`
- Ferramentas: `tools`, `disallowedTools`
- Hooks: configuracao de hooks por evento
- Plugins: `enabledPlugins`
- Variaveis de ambiente: `env`
- Modelo: `model.default`, `model.allowedModels`
- Memoria: `autoMemoryEnabled`

### 5.3 Rules - Regras Organizadas por Topico
```
.claude/rules/
├── code-style.md      # Formatacao e convencoes
├── testing.md         # Requisitos de teste
├── security.md        # Diretrizes de seguranca
└── api-design.md      # Padroes de API
```
- Regras condicionais com `paths:` no frontmatter
- Padroes glob: `**/*.ts`, `src/api/**/*.ts`
- Symlinks para compartilhar regras entre projetos

### 5.4 Memoria Automatica
- Localizacao: `~/.claude/projects/<projeto>/memory/`
- `MEMORY.md`: indice (primeiras 200 linhas carregadas no startup)
- Arquivos por topico: `debugging.md`, `build-commands.md`
- Gerenciar: `/memory`
- Desabilitar: `autoMemoryEnabled: false` ou `CLAUDE_CODE_DISABLE_AUTO_MEMORY=1`

### 5.5 Excluir CLAUDE.md Especificos
- `claudeMdExcludes` em settings.local.json
- Glob patterns: `**/monorepo/CLAUDE.md`
- Managed policy CLAUDE.md nao pode ser excluido

### Lab 05
- [ ] Explorar a estrutura `.claude/` de um projeto
- [ ] Criar `settings.json` com permissoes customizadas
- [ ] Criar regras condicionais em `.claude/rules/`
- [ ] Verificar memoria automatica com `/memory`
- [ ] Criar regra que so carrega para arquivos `.ts`

---

## MODULO 06 - Modos de Permissao e Seguranca

### 6.1 Os Quatro Modos Principais
| Modo | Comportamento |
|------|--------------|
| `default` | Pergunta antes de cada acao |
| `acceptEdits` | Aceita edicoes automaticamente na sessao |
| `plan` | Somente leitura (exploracao sem modificacao) |
| `bypassPermissions` | Ignora todas as verificacoes (PERIGOSO) |

### 6.2 Sistema de Permissoes
- Tipos de ferramentas: read-only (sem aprovacao), bash (aprovacao permanente), edicao (aprovacao por sessao)
- Formato de regras: `Tool` ou `Tool(specifier)`
- Wildcards em bash: `Bash(npm run *)`, `Bash(git commit *)`
- Paths em Edit/Read: gitignore-style patterns
- Prefixos de path: `//` (root), `~/` (home), `/` (projeto), `./` (diretorio atual)

### 6.3 Configurar Permissoes
- Via `/permissions` interativo
- Via `settings.json`: `permissions.allow`, `permissions.deny`
- Via CLI: `--allowedTools`, `--disallowedTools`
- Permissoes especificas por ferramenta: `WebFetch(domain:github.com)`, `Agent(Explore)`

### 6.4 Sandbox
- Camada adicional de seguranca (nivel OS)
- Controla acesso de filesystem e rede de comandos Bash
- Configurar dominios permitidos: `sandbox.network.allowedDomains`
- Permissoes + Sandbox = defense-in-depth

### 6.5 Configuracoes Managed (Enterprise)
- `disableBypassPermissionsMode`
- `allowManagedPermissionRulesOnly`
- `allowManagedHooksOnly`
- Bloqueio de marketplaces e dominios

### Lab 06
- [ ] Testar cada modo de permissao
- [ ] Criar regras allow/deny customizadas
- [ ] Tentar editar arquivo protegido e ver o bloqueio
- [ ] Configurar sandbox com dominios especificos
- [ ] Usar Plan Mode para explorar sem risco

---

## MODULO 07 - Comandos Slash e CLI Avancado

### 7.1 Comandos de Sessao
- `/clear` - Limpar historico (comecar do zero)
- `/compact` - Comprimir historico para economizar contexto
- `/cost` - Ver uso de tokens e custos
- `/context` - Ver uso da janela de contexto
- `/rename` - Renomear sessao
- `/resume` - Retomar conversa anterior
- `/rewind` - Voltar a um checkpoint

### 7.2 Comandos de Configuracao
- `/model` - Ver/trocar modelo (sonnet, opus, haiku)
- `/config` - Configurar defaults (thinking, modelo)
- `/statusline` - Status line customizada
- `/fast` - Toggle modo rapido
- `/permissions` - Gerenciar permissoes
- `/memory` - Navegar e editar memorias

### 7.3 Comandos de Codigo e Ferramentas
- `/init` - Gerar/melhorar CLAUDE.md do codebase
- `/add-dir` - Adicionar diretorio extra
- `/chat` - Modo somente chat (sem execucao)
- `/agents` - Ver/gerenciar subagentes
- `/plugins` - Gerenciar plugins
- `/hooks` - Ver e configurar hooks

### 7.4 Comandos de Integracao
- `/mcp` - Conectar/autenticar MCP servers
- `/sandbox` - Configurar sandbox
- `/desktop` - Mover sessao para app desktop
- `/ide` - Conectar ao IDE
- `/browser` - Abrir Chrome para automacao

### 7.5 CLI Flags Essenciais
```bash
claude -c                        # Continuar sessao mais recente
claude -r "nome"                 # Retomar sessao por nome
claude -p "prompt"               # Modo nao-interativo
claude -p "query" --output-format json  # Saida JSON
claude --model sonnet            # Escolher modelo
claude --permission-mode plan    # Iniciar em Plan Mode
claude --worktree feature-x      # Iniciar em worktree isolada
claude --add-dir /path           # Diretorio adicional
claude --system-prompt "..."     # Prompt de sistema customizado
claude --max-turns 5             # Limitar turnos (modo print)
claude --max-budget-usd 5.00     # Limite de gasto (modo print)
```

### 7.6 Modo Nao-Interativo (Automacao)
```bash
claude -p "sua pergunta"                    # Query e sai
cat arquivo | claude -p "analise"           # Pipe como contexto
claude -p "query" --output-format json      # JSON completo
claude -p "query" --output-format stream-json  # JSON streaming
claude -p "query" --json-schema '...'       # Validar output
```

### Lab 07
- [ ] Praticar cada grupo de comandos slash
- [ ] Usar `/compact` e comparar antes/depois com `/context`
- [ ] Criar script bash que usa Claude em modo nao-interativo
- [ ] Pipeline: `git diff | claude -p "revise este diff"`
- [ ] Usar `--output-format json` para processar resposta com `jq`

---

## MODULO 08 - Skills (Habilidades Customizadas)

### 8.1 O que sao Skills
- Extensoes reutilizaveis baseadas em prompt
- Diferente de comandos built-in (logica fixa)
- Claude orquestra o trabalho usando suas ferramentas
- Carregamento sob demanda (nao consome contexto ocioso)

### 8.2 Estrutura de uma Skill
```
.claude/skills/minha-skill/
├── SKILL.md              # Obrigatorio: definicao da skill
├── reference.md          # Opcional: material de referencia
├── examples.md           # Opcional: exemplos de uso
└── scripts/
    └── helper.py         # Opcional: scripts utilitarios
```

### 8.3 Frontmatter Completo
```yaml
---
name: minha-skill
description: Quando e por que usar esta skill
argument-hint: "[arg1] [arg2]"
disable-model-invocation: false
user-invocable: true
allowed-tools: Read, Grep, Glob, Bash
model: sonnet
context: fork
agent: Explore
memory: user
background: false
isolation: worktree
hooks:
  PreToolUse:
    - matcher: "Bash"
      hooks:
        - type: command
          command: "./validate.sh"
---
```

### 8.4 Localizacoes (Prioridade)
1. Managed: `/etc/claude-code/skills/` (organizacao)
2. Projeto: `.claude/skills/` (compartilhado via git)
3. Usuario: `~/.claude/skills/` (todos os projetos)
4. Plugin: `<plugin>/skills/`

### 8.5 Injecao Dinamica de Contexto
- Usar `` !`comando` `` para executar comandos antes do conteudo
- Exemplo: `` !`gh pr diff` `` injeta o diff do PR

### 8.6 Substituicao de Argumentos
- `$ARGUMENTS` - todos os argumentos como string
- `$ARGUMENTS[N]` ou `$N` - argumento por posicao
- `${CLAUDE_SESSION_ID}` - ID da sessao

### 8.7 Skills Bundled (Incluidas)
- `/simplify` - Revisar mudancas recentes (3 agentes paralelos)
- `/batch <instrucao>` - Mudancas em larga escala (5-30 worktree agents)
- `/debug [descricao]` - Debug da sessao atual
- `/commit-push-pr` - Commit, push e PR em um passo

### 8.8 Exemplos Praticos de Skills

**Skill: Busca de Leads**
```markdown
---
name: lead-finder
description: Busca leads qualificados para outbound
allowed-tools: WebSearch, WebFetch, Bash
model: sonnet
context: fork
---
Busque leads qualificados para $ARGUMENTS.
1. Pesquise empresas no segmento informado
2. Identifique tomadores de decisao
3. Colete: nome, cargo, empresa, LinkedIn, email (se publico)
4. Priorize por fit com nosso ICP
Retorne em formato tabela markdown.
```

**Skill: Gerador de Testes**
```markdown
---
name: test-generator
description: Gera testes automatizados para funcoes
allowed-tools: Read, Write, Bash, Grep, Glob
---
Analise a funcao/arquivo em $ARGUMENTS:
1. Leia o codigo e entenda o comportamento
2. Identifique edge cases e cenarios
3. Gere testes seguindo o padrao do projeto
4. Execute os testes e corrija falhas
5. Reporte cobertura final
```

**Skill: Revisao de PR**
```markdown
---
name: pr-reviewer
description: Revisa PRs com foco em seguranca e qualidade
context: fork
agent: Explore
allowed-tools: Bash(gh *), Read, Grep, Glob
---
## Contexto do PR
- Diff: !`gh pr diff`
- Comentarios: !`gh pr view --comments`
- Arquivos: !`gh pr diff --name-only`

## Sua Tarefa
Revise este PR avaliando:
- Seguranca (OWASP Top 10)
- Performance
- Cobertura de testes
- Clareza do codigo
Retorne: Criticos, Avisos, Sugestoes.
```

**Skill: Pesquisa Academica**
```markdown
---
name: literature-search
description: Pesquisa literatura tecnica sobre um topico
allowed-tools: WebSearch, WebFetch
model: sonnet
context: fork
---
Pesquise sobre $ARGUMENTS:
1. Busque papers, artigos e documentacao oficial
2. Identifique as 5 fontes mais relevantes
3. Resuma cada fonte em 2-3 frases
4. Identifique consensos e controversias
5. Retorne com links e referencias
```

### Lab 08
- [ ] Criar skill simples que explica codigo com analogias
- [ ] Criar skill de geracao de testes
- [ ] Criar skill que roda em subagente (`context: fork`)
- [ ] Criar skill com injecao dinamica (`` !`comando` ``)
- [ ] Criar skill com argumentos posicionais
- [ ] Testar `/simplify` e `/batch` bundled

---

## MODULO 09 - Model Context Protocol (MCP)

### 9.1 O que e MCP
- Protocolo aberto para conectar Claude a ferramentas externas
- Servers expoe: Tools (funcoes), Resources (dados), Prompts (templates)
- Tipos de transporte: HTTP, SSE, Stdio

### 9.2 Instalando MCP Servers

**HTTP (Remoto)**
```bash
claude mcp add --transport http github https://api.githubcopilot.com/mcp/
claude mcp add --transport http sentry https://mcp.sentry.dev/mcp
claude mcp add --transport http notion https://mcp.notion.com/mcp
```

**Stdio (Local)**
```bash
claude mcp add --transport stdio db -- npx -y @bytebase/dbhub --dsn "postgresql://..."
claude mcp add --transport stdio slack --env SLACK_BOT_TOKEN=xoxb-xxx -- npx -y @slack/mcp-server
```

### 9.3 Gerenciando Servers
```bash
claude mcp list              # Listar todos
claude mcp get github        # Detalhes de um server
claude mcp remove github     # Remover
/mcp                         # Interface interativa
```

### 9.4 Escopos de Instalacao
- **Local** (padrao): so este projeto, em `~/.claude.json`
- **Project**: compartilhado via `.mcp.json` no git
- **User**: todos os projetos, em `~/.claude.json`

### 9.5 Autenticacao OAuth
```bash
claude mcp add --transport http sentry https://mcp.sentry.dev/mcp
# Na sessao: /mcp -> Authenticate -> Browser login
```

### 9.6 Resources com @ Mentions
```
@github:issue://123
@docs:file://api/authentication
@postgres:schema://users
```

### 9.7 Casos de Uso Praticos
- **GitHub**: revisar PRs, criar issues, buscar repos
- **Sentry**: monitorar erros em producao
- **PostgreSQL**: consultar banco de dados
- **Slack**: enviar mensagens e notificacoes
- **Chrome DevTools**: controlar navegador
- **Gmail**: ler e enviar emails
- **ClickUp**: gerenciar tarefas

### 9.8 Limites de Output e Tool Search
- Warning acima de 10,000 tokens
- Maximo padrao: 25,000 tokens
- Ajustar: `MAX_MCP_OUTPUT_TOKENS=50000`
- Tool Search automatico acima de 10% do contexto

### Lab 09
- [ ] Instalar MCP server do GitHub
- [ ] Autenticar via OAuth
- [ ] Usar Claude para criar issue via MCP
- [ ] Instalar server stdio local (ex: PostgreSQL)
- [ ] Usar @ mentions para referenciar resources
- [ ] Configurar `.mcp.json` no projeto

---

## MODULO 10 - Subagentes

### 10.1 O que sao Subagentes
- Assistentes especializados com contexto isolado
- Prompt customizado, restricoes de ferramentas, permissoes proprias
- Claude delega automaticamente baseado na descricao
- Resultado sintetizado de volta na conversa principal

### 10.2 Subagentes Built-in
| Nome | Modelo | Ferramentas | Proposito |
|------|--------|-------------|-----------|
| Explore | Haiku | Read-only | Exploracao rapida do codebase |
| Plan | Herda | Read-only | Planejamento antes de implementar |
| General-purpose | Herda | Todas | Tarefas complexas multi-passo |
| Bash | Herda | Bash only | Executar comandos terminal |

### 10.3 Criar Subagente Customizado

**Via `/agents` (interativo)**
```bash
/agents -> Create new agent -> User-level ou Project-level
```

**Via arquivo manual**
```markdown
# ~/.claude/agents/code-reviewer.md
---
name: code-reviewer
description: Revisa codigo para qualidade e seguranca
tools: Read, Grep, Glob, Bash
model: sonnet
---
Voce e um revisor de codigo senior. Ao ser invocado:
1. Execute git diff para ver mudancas recentes
2. Foque nos arquivos modificados
3. Revise: clareza, error handling, segredos expostos, testes
Retorne: Criticos, Avisos, Sugestoes.
```

### 10.4 Frontmatter de Subagente
```yaml
---
name: meu-agente
description: "Quando usar este agente"
tools: Read, Grep, Edit
disallowedTools: WebFetch
model: sonnet
permissionMode: plan
maxTurns: 10
skills:
  - api-conventions
mcpServers:
  - github
memory: user
background: false
isolation: worktree
---
```

### 10.5 Memoria Persistente de Subagentes
- `memory: user` -> `~/.claude/agent-memory/<nome>/MEMORY.md`
- `memory: project` -> `.claude/agent-memory/<nome>/MEMORY.md`
- `memory: local` -> `.claude/agent-memory-local/<nome>/MEMORY.md`

### 10.6 Foreground vs Background
- Foreground: bloqueia conversa principal ate completar
- Background: roda concorrentemente (`Ctrl+B` para enviar ao background)
- Pedir: "rode isso em background"

### 10.7 Padroes Avancados
- Isolar operacoes de alto volume (testes)
- Pesquisa paralela (multiplos subagentes simultaneos)
- Encadear subagentes (reviewer -> optimizer)
- Resume por agent ID

### Lab 10
- [ ] Criar subagente de code review
- [ ] Criar subagente de debugging
- [ ] Testar delegacao automatica vs explicita
- [ ] Rodar subagente em background
- [ ] Criar subagente com memoria persistente
- [ ] Criar subagente com isolamento worktree

---

## MODULO 11 - Hooks (Automacao Deterministica)

### 11.1 O que sao Hooks
- Comandos shell que executam automaticamente em pontos do ciclo de vida
- Diferente de CLAUDE.md (consultivo): hooks sao deterministicos e garantidos
- Casos: auto-format, bloqueio de operacoes, notificacoes, audit

### 11.2 Eventos Disponiveis
| Evento | Quando Dispara | Matcher |
|--------|---------------|---------|
| `SessionStart` | Sessao inicia/retoma | `startup`, `resume`, `compact` |
| `UserPromptSubmit` | Usuario envia prompt | Sem matcher |
| `PreToolUse` | Antes de executar ferramenta (pode bloquear) | Nome da ferramenta |
| `PostToolUse` | Apos ferramenta executar com sucesso | Nome da ferramenta |
| `Notification` | Claude precisa de atencao | `permission_prompt`, `idle_prompt` |
| `SubagentStart/Stop` | Subagente inicia/termina | Nome do agente |
| `Stop` | Claude termina de responder | Sem matcher |
| `ConfigChange` | Arquivo de config muda | `user_settings`, `skills` |
| `WorktreeCreate/Remove` | Worktree criada/removida | Sem matcher |
| `SessionEnd` | Sessao encerra | `clear`, `logout` |

### 11.3 Input/Output de Hooks
- **Stdin**: JSON com `session_id`, `cwd`, `hook_event_name`, `tool_name`, `tool_input`
- **Exit code 0**: prosseguir/permitir
- **Exit code 2**: bloquear/negar (motivo no stderr)
- **Stdout**: JSON estruturado opcional

### 11.4 Tipos de Hooks
- **Command**: `"type": "command"` (mais comum)
- **HTTP**: `"type": "http"` (webhook remoto)
- **Prompt**: `"type": "prompt"` (julgamento via LLM)
- **Agent**: `"type": "agent"` (com acesso a ferramentas)

### 11.5 Padroes Comuns

**Notificacao quando Claude precisa input**
```json
{
  "hooks": {
    "Notification": [{
      "matcher": "",
      "hooks": [{"type": "command", "command": "notify-send 'Claude' 'Precisa da sua atencao'"}]
    }]
  }
}
```

**Auto-format apos edicoes**
```json
{
  "hooks": {
    "PostToolUse": [{
      "matcher": "Edit|Write",
      "hooks": [{"type": "command", "command": "jq -r '.tool_input.file_path' | xargs npx prettier --write"}]
    }]
  }
}
```

**Bloquear edicao de arquivos protegidos**
```bash
#!/bin/bash
# .claude/hooks/protect-files.sh
INPUT=$(cat)
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')
PROTECTED=(".env" "package-lock.json" ".git/")
for pattern in "${PROTECTED[@]}"; do
  if [[ "$FILE_PATH" == *"$pattern"* ]]; then
    echo "Bloqueado: $FILE_PATH e protegido" >&2
    exit 2
  fi
done
exit 0
```

**Re-injetar contexto apos compactacao**
```json
{
  "hooks": {
    "SessionStart": [{
      "matcher": "compact",
      "hooks": [{"type": "command", "command": "echo 'Use Bun, nao npm. Execute bun test antes de commits.'"}]
    }]
  }
}
```

### Lab 11
- [ ] Configurar hook de notificacao
- [ ] Criar hook de auto-format com Prettier
- [ ] Criar script que bloqueia edicao de `.env`
- [ ] Configurar hook de re-injecao de contexto pos-compact
- [ ] Criar hook de audit que loga em arquivo
- [ ] Testar via `/hooks`

---

## MODULO 12 - Git Worktrees e Trabalho Paralelo

### 12.1 O que sao Worktrees
- Diretorios de trabalho isolados com branch proprio
- Compartilham historico git com repo principal
- Impedem que instancias Claude interfiram entre si

### 12.2 Usando Worktrees
```bash
claude --worktree feature-auth   # Criar e trabalhar em worktree nomeada
claude -w                         # Worktree com nome auto-gerado
```
- Localizacao: `<repo>/.claude/worktrees/<nome>/`
- Branch: `worktree-<nome>`

### 12.3 Cleanup de Worktrees
- Sem mudancas: worktree e branch removidos automaticamente
- Com mudancas: Claude pergunta se quer manter ou remover

### 12.4 Worktrees em Subagentes
```yaml
---
name: parallel-implementer
isolation: worktree
---
```

### 12.5 Gerenciamento Manual
```bash
git worktree add ../projeto-feature-a -b feature-a
cd ../projeto-feature-a && claude
git worktree list
git worktree remove ../projeto-feature-a
```

### 12.6 Boas Praticas
- Adicionar `.claude/worktrees/` ao `.gitignore`
- Executar setup em cada worktree (`npm install`, etc.)
- Uma worktree por tarefa paralela
- Limpar worktrees ao terminar

### Lab 12
- [ ] Criar worktree e implementar feature isolada
- [ ] Criar duas worktrees e trabalhar em paralelo
- [ ] Testar cleanup automatico (sem mudancas)
- [ ] Testar cleanup com mudancas (manter vs remover)
- [ ] Usar subagente com `isolation: worktree`

---

## MODULO 13 - Agent Teams (Equipes de Agentes)

### 13.1 O que sao Agent Teams
- Multiplas instancias Claude coordenadas
- Lead (coordenador) + N Teammates (executores)
- Task list compartilhado com dependencias
- Mailbox para comunicacao entre agentes
- Trabalho paralelo sem intervencao humana

### 13.2 Habilitar (Experimental)
```bash
CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1 claude
# Ou em settings.json:
{ "env": { "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS": "1" } }
```

### 13.3 Criar Primeira Equipe
```bash
> Crie um agent team para explorar este projeto:
> um teammate em UX, um em arquitetura tecnica, um como advogado do diabo
```

### 13.4 Controlar a Equipe
- `Shift+Down`: alternar entre teammates
- `Ctrl+T`: toggle task list
- `Enter`: ver sessao do teammate
- `Escape`: interromper e voltar ao lead

### 13.5 Modos de Display
- **In-process** (padrao): teammates rodam no mesmo terminal
- **Tmux**: cada teammate em painel separado

### 13.6 Custo e Escala
- Cada teammate = instancia separada (~3-5x custo)
- Recomendacao: 3-5 teammates
- 5-6 tarefas por teammate
- Usar Sonnet para teammates (economizar)

### 13.7 Casos de Uso
- Code review paralelo (seguranca, performance, testes)
- Investigacao com hipoteses concorrentes
- Implementacao paralela de features independentes
- Pesquisa multi-angulo

### 13.8 Limitacoes
- Sem retomada de sessao
- Um team por sessao
- Sem teams aninhados
- Lead e fixo
- Split panes requer tmux/iTerm2

### Lab 13
- [ ] Habilitar agent teams
- [ ] Criar equipe de 3 para code review paralelo
- [ ] Navegar entre teammates com atalhos
- [ ] Monitorar task list compartilhado
- [ ] Comparar custo de team vs sessao unica
- [ ] Criar equipe de investigacao de bug

---

## MODULO 14 - Desenvolvimento Pratico: Projeto Web

### 14.1 Construindo uma Pagina Web Completa
- Usar Claude Code para criar projeto do zero
- HTML + CSS + JavaScript
- Design responsivo
- Deploy na Netlify/Vercel

### 14.2 Workflow Pratico
1. Plan Mode: explorar requisitos e criar plano
2. `/init`: gerar CLAUDE.md
3. Implementar com feedback iterativo
4. Testar: Claude roda testes e verifica
5. Commit: Claude faz commit e cria PR
6. Deploy: configurar CI/CD

### Lab 14
- [ ] Criar landing page completa com Claude Code
- [ ] Usar Plan Mode para planejar antes de implementar
- [ ] Fazer Claude executar testes e corrigir erros
- [ ] Commitar e criar PR via Claude
- [ ] Fazer deploy na Vercel ou Netlify

---

## MODULO 15 - Desenvolvimento Pratico: App Full-Stack

### 15.1 Gerador de Propostas Comerciais
- Frontend: React/Next.js
- Backend: API routes
- Autenticacao: Supabase
- Pagamentos: Stripe
- Banco de dados: PostgreSQL via Supabase

### 15.2 Workflow TDD (Test-Driven Development)
- Escrever teste primeiro
- Pedir Claude para implementar
- Claude executa teste, ve falha, corrige
- Loop ate todos testes passarem

### 15.3 Integracao com Servicos Externos
- Supabase: auth + database
- Stripe: checkout + webhooks
- APIs externas: uso de MCP servers

### Lab 15
- [ ] Criar projeto Next.js com Claude Code
- [ ] Configurar Supabase auth
- [ ] Implementar CRUD com TDD
- [ ] Integrar Stripe para pagamentos
- [ ] Deploy na Vercel com variaveis de ambiente

---

## MODULO 16 - Automacao e Deployment

### 16.1 Claude Code em CI/CD
- Modo nao-interativo: `claude -p "prompt" --output-format json`
- Scripts de automacao com pipe
- Batch processing com loop
- Integrar com GitHub Actions

### 16.2 Plataformas de Deployment
- **Netlify**: sites estaticos e serverless functions
- **Vercel**: Next.js e edge functions
- **Modal**: webhooks e background jobs
- **Railway/Fly.io**: containers e APIs

### 16.3 Webhooks e Automacao
- Claude como parte de pipeline automatizado
- Processar eventos via webhooks
- Respostas automaticas a PRs e issues

### 16.4 Claude Code como MCP Server
```bash
claude mcp serve  # Expor Claude Code como server MCP
```

### Lab 16
- [ ] Criar GitHub Action que usa Claude Code
- [ ] Script batch que revisa todos arquivos modificados
- [ ] Deploy automatizado com Claude Code
- [ ] Pipeline: PR -> Claude review -> merge automatico

---

## MODULO 17 - Prompting Avancado e Boas Praticas

### 17.1 Principios Fundamentais
1. **Contexto e seu gargalo**: gerencie agressivamente
2. **Verificacao habilita autonomia**: sempre fornecer forma de Claude checar
3. **Separe pesquisa de implementacao**: Plan Mode antes de codar
4. **Configure seu ambiente**: CLAUDE.md + skills + hooks = 10x mais rapido

### 17.2 Prompting Efetivo
- Ser especifico: "adicione validacao de input na funcao login em auth.ts"
- Dar contexto: "usuarios reportam [sintoma], erro: [mensagem], verifique src/auth/"
- Referenciar padroes: "siga o padrao de HotDogWidget.php"
- Incluir verificacao: "execute os testes depois de implementar"
- Criterios de sucesso: "reducir memoria de 50MB para 10MB"

### 17.3 Padroes Anti-produtivos
- **Kitchen Sink Session**: acumular tarefas nao relacionadas -> `/clear`
- **CLAUDE.md gigante**: regras ignoradas -> prune agressivamente
- **Trust-Then-Verify Gap**: aceitar sem testar -> sempre verificar
- **Exploracao Infinita**: pesquisa sem escopo -> usar subagentes
- **Correcao em loop**: erro repetido -> `/clear` e reformular

### 17.4 Workflows por Tipo de Tarefa
- **Feature**: Plan -> Implement -> Test -> Commit -> PR
- **Bug fix**: Sintoma -> Localizar -> Causa raiz -> Fix -> Testar
- **Code review**: Diff -> Criterios -> Feedback -> Sugestoes
- **Refactoring**: Entender -> Planejar -> Implementar -> Testar

### Lab 17
- [ ] Resolver um bug complexo usando o workflow completo
- [ ] Comparar prompt vago vs especifico (medir tokens)
- [ ] Praticar Pattern: research -> plan -> implement
- [ ] Usar subagente para isolar pesquisa do contexto principal
- [ ] Documentar seus proprios prompts que funcionam bem

---

## MODULO 18 - Projeto Final

### 18.1 Construir um Projeto Completo
Usar TODOS os conceitos aprendidos para construir um projeto real:

- CLAUDE.md bem estruturado
- `.claude/` configurado (settings, rules, skills, agents)
- Skills customizadas para o dominio
- Subagentes especializados
- Hooks de automacao
- MCP servers relevantes
- Worktrees para trabalho paralelo
- Deploy automatizado
- Pipeline CI/CD com Claude Code

### 18.2 Checklist de Competencias
- [ ] Instalar e configurar Claude Code
- [ ] Criar CLAUDE.md efetivo (< 200 linhas)
- [ ] Configurar `.claude/` completo
- [ ] Gerenciar contexto e tokens eficientemente
- [ ] Usar todos os modos de permissao
- [ ] Dominar comandos slash essenciais
- [ ] Criar skills customizadas
- [ ] Configurar MCP servers
- [ ] Criar subagentes especializados
- [ ] Configurar hooks de automacao
- [ ] Usar worktrees para trabalho paralelo
- [ ] Usar agent teams para tarefas complexas
- [ ] Aplicar TDD com Claude Code
- [ ] Fazer deploy de aplicacoes
- [ ] Integrar Claude Code em CI/CD
- [ ] Aplicar boas praticas de prompting

---

## Recursos e Referencias

- **Documentacao Oficial**: https://code.claude.com/docs
- **CLI Reference**: https://code.claude.com/docs/en/cli-reference.md
- **Best Practices**: https://code.claude.com/docs/en/best-practices.md
- **Common Workflows**: https://code.claude.com/docs/en/common-workflows.md
- **Troubleshooting**: https://code.claude.com/docs/en/troubleshooting.md
- **GitHub Issues**: https://github.com/anthropics/claude-code/issues

---

> "A melhor forma de aprender e fazendo. Cada modulo tem labs praticos.
> Nao pule os labs. Execute, quebre, conserte, repita."
