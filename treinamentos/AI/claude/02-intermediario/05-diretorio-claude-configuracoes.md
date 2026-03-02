# Modulo 05 - Diretorio .claude e Configuracoes

> O centro de controle do Claude Code no seu projeto. Cada arquivo, cada opcao, cada detalhe explicado.

---

## Indice

1. [Mapa completo do diretorio .claude/](#51-mapa-completo-do-diretorio-claude)
2. [settings.json - Referencia completa](#52-settingsjson---referencia-completa)
3. [Localizacoes de settings](#53-localizacoes-de-settings)
4. [Bloco permissions](#54-bloco-permissions)
5. [Bloco sandbox](#55-bloco-sandbox)
6. [Bloco tools e disallowedTools](#56-bloco-tools-e-disallowedtools)
7. [Bloco hooks](#57-bloco-hooks)
8. [Bloco plugins](#58-bloco-plugins)
9. [Bloco env](#59-bloco-env)
10. [Bloco model](#510-bloco-model)
11. [Outras configuracoes](#511-outras-configuracoes)
12. [.mcp.json - Configuracao de MCP Servers](#512-mcpjson---configuracao-de-mcp-servers)
13. [Diferenca entre settings.json, settings.local.json e managed](#513-diferenca-entre-settingsjson-settingslocaljson-e-managed)
14. [Cada arquivo do .claude/ explicado](#514-cada-arquivo-do-claude-explicado)
15. [Lab pratico](#515-lab-pratico)

---

## 5.1 Mapa completo do diretorio .claude/

O diretorio `.claude/` e o **centro de configuracao** do Claude Code em um projeto. Aqui esta a arvore completa com todos os arquivos e subdiretorios possiveis:

```
.claude/
├── CLAUDE.md                     # Instrucoes do projeto (alternativa ao ./CLAUDE.md raiz)
├── settings.json                 # Configuracoes compartilhadas (commitado no git)
├── settings.local.json           # Configuracoes locais (gitignored)
├── .mcp.json                     # MCP servers compartilhados (commitado no git)
├── .mcp.local.json               # MCP servers locais (gitignored)
│
├── rules/                        # Regras organizadas por topico
│   ├── code-style.md             #   Formatacao e convencoes
│   ├── testing.md                #   Requisitos de teste
│   ├── security.md               #   Diretrizes de seguranca
│   └── api-design.md             #   Padroes de API
│
├── skills/                       # Skills customizadas do projeto
│   ├── code-explainer/           #   Skill de explicacao de codigo
│   │   ├── SKILL.md              #     Definicao da skill
│   │   ├── reference.md          #     Material de referencia
│   │   └── examples.md           #     Exemplos
│   ├── test-generator/           #   Skill de geracao de testes
│   │   └── SKILL.md
│   └── pr-reviewer/              #   Skill de revisao de PR
│       └── SKILL.md
│
├── agents/                       # Subagentes customizados
│   ├── code-reviewer.md          #   Agente de code review
│   ├── debugger.md               #   Agente de debugging
│   └── architect.md              #   Agente de arquitetura
│
├── hooks/                        # Scripts de hooks
│   ├── pre-edit-check.sh         #   Verificacao antes de editar
│   ├── post-edit-format.sh       #   Formatacao apos editar
│   └── notification.sh           #   Script de notificacao
│
├── worktrees/                    # Worktrees gerenciadas pelo Claude
│   ├── feature-auth/             #   Worktree para feature de auth
│   └── bugfix-login/             #   Worktree para bugfix
│
└── agent-memory/                 # Memoria persistente de subagentes
    ├── code-reviewer/
    │   └── MEMORY.md
    └── debugger/
        └── MEMORY.md
```

### Arquivos na raiz do projeto (fora do .claude/)

Alem do diretorio `.claude/`, existem arquivos que ficam na raiz do projeto:

```
projeto/
├── CLAUDE.md                     # Instrucoes do projeto (visivel na raiz)
├── CLAUDE.local.md               # Instrucoes locais pessoais (gitignored)
├── .claude/                      # Diretorio de configuracao (descrito acima)
└── ...
```

### Arquivos no home do usuario

```
~/.claude/
├── CLAUDE.md                     # Instrucoes globais (todos os projetos)
├── settings.json                 # Configuracoes globais do usuario
├── rules/                        # Regras globais
│   └── preferences.md
├── skills/                       # Skills globais
│   └── my-custom-skill/
│       └── SKILL.md
├── agents/                       # Agentes globais
│   └── my-agent.md
├── projects/                     # Dados por projeto
│   └── <hash-do-projeto>/
│       └── memory/               # Memorias do projeto
│           ├── MEMORY.md
│           └── build-commands.md
└── credentials/                  # Credenciais e tokens
```

---

## 5.2 settings.json - Referencia completa

O `settings.json` e o arquivo principal de configuracao do Claude Code. Ele controla permissoes, sandbox, ferramentas, hooks, modelos e praticamente tudo sobre o comportamento do Claude.

### Estrutura geral

```json
{
  "permissions": {
    "defaultMode": "default",
    "allow": [],
    "deny": []
  },
  "sandbox": {
    "enabled": true,
    "network": {
      "enabled": true,
      "allowedDomains": []
    }
  },
  "tools": [],
  "disallowedTools": [],
  "hooks": {},
  "enabledPlugins": [],
  "extraKnownMarketplaces": [],
  "env": {},
  "model": {
    "default": "sonnet",
    "allowedModels": []
  },
  "effortLevel": "high",
  "alwaysThinkingEnabled": false,
  "MAX_THINKING_TOKENS": 10000,
  "autoMemoryEnabled": true,
  "claudeMdExcludes": [],
  "additionalDirectories": [],
  "cleanupPeriodDays": 30
}
```

---

## 5.3 Localizacoes de settings

O settings.json pode existir em 4 localizacoes diferentes, cada uma com escopo e prioridade proprios:

| Localizacao | Arquivo | Escopo | Git | Quem configura |
|-------------|---------|--------|-----|----------------|
| **Managed** | `/etc/claude-code/settings.json` (Linux) | Organizacao inteira | N/A | Admin de TI |
| **User** | `~/.claude/settings.json` | Todos os projetos do usuario | Nao | Voce |
| **Project** | `.claude/settings.json` | Este projeto (time) | Sim | Time |
| **Local** | `.claude/settings.local.json` | Este projeto (pessoal) | Nao | Voce |

### Ordem de merge (prioridade)

```
Managed (mais alta prioridade)
  └── User
       └── Project
            └── Local (mais baixa prioridade, exceto para allow/deny)
```

Para a maioria das configuracoes, managed prevalece sobre todas. Porem, para `permissions.allow` e `permissions.deny`, as listas sao **combinadas** (merged) em vez de sobrescritas - ou seja, se managed nega algo, nenhum nivel inferior pode permitir.

### Managed settings (Enterprise)

Em ambientes corporativos, administradores podem definir settings managed:

```
Linux:   /etc/claude-code/settings.json
macOS:   /Library/Application Support/ClaudeCode/settings.json
Windows: C:\Program Files\ClaudeCode\settings.json
```

Configuracoes managed-only (so fazem sentido no nivel managed):

```json
{
  "permissions": {
    "defaultMode": "default",
    "allow": [],
    "deny": ["Bash(rm -rf *)"]
  },
  "disableBypassPermissionsMode": true,
  "allowManagedPermissionRulesOnly": true,
  "allowManagedHooksOnly": true,
  "model": {
    "pinned": "sonnet",
    "allowedModels": ["sonnet", "haiku"]
  }
}
```

---

## 5.4 Bloco permissions

### defaultMode

Define o modo de permissao padrao ao iniciar uma sessao:

```json
{
  "permissions": {
    "defaultMode": "default"
  }
}
```

Valores possiveis:
- `"default"` - Pede aprovacao para acoes (padrao)
- `"acceptEdits"` - Aceita edicoes automaticamente
- `"plan"` - Somente leitura
- `"dontAsk"` - Nao pede permissao (usa allow/deny lists)
- `"bypassPermissions"` - Ignora todas as verificacoes (perigoso)

### allow

Lista de ferramentas/acoes permitidas automaticamente (sem pedir aprovacao):

```json
{
  "permissions": {
    "allow": [
      "Read",
      "Glob",
      "Grep",
      "Bash(npm run *)",
      "Bash(git status)",
      "Bash(git diff *)",
      "Bash(git log *)",
      "Bash(git add *)",
      "Bash(git commit *)",
      "Bash(bun test *)",
      "Bash(ls *)",
      "Bash(cat *)",
      "Edit(//src/**)",
      "Write(//src/**)",
      "WebFetch(domain:docs.anthropic.com)"
    ]
  }
}
```

### deny

Lista de ferramentas/acoes explicitamente negadas (bloqueadas):

```json
{
  "permissions": {
    "deny": [
      "Bash(rm -rf *)",
      "Bash(sudo *)",
      "Bash(curl * | bash)",
      "Bash(wget * | bash)",
      "Edit(//.env*)",
      "Write(//.env*)",
      "Bash(git push --force *)",
      "Bash(git reset --hard *)",
      "Bash(docker rm *)",
      "Bash(DROP TABLE *)",
      "Bash(DROP DATABASE *)"
    ]
  }
}
```

### Formato de regras de permissao

As regras seguem o formato `Tool` ou `Tool(specifier)`:

```
Ferramenta        Significado
─────────────────────────────────────────────
Read              Qualquer leitura de arquivo
Edit              Qualquer edicao de arquivo
Write             Qualquer escrita de arquivo
Bash              Qualquer comando bash
Glob              Busca de arquivos por pattern
Grep              Busca de conteudo em arquivos
WebFetch          Busca web
Agent             Subagentes
Skill             Skills
mcp__*            Ferramentas MCP
```

Com especificadores:

```
Bash(npm run *)              Qualquer npm run com qualquer argumento
Bash(git commit *)           Git commit com qualquer argumento
Edit(//src/**)               Editar qualquer arquivo em src/
Read(~/secrets/*)            Ler qualquer arquivo em ~/secrets/
WebFetch(domain:github.com)  Fetch apenas do github.com
Agent(Explore)               Apenas o agente Explore
mcp__github(*)               Qualquer ferramenta do MCP github
```

---

## 5.5 Bloco sandbox

O sandbox adiciona uma camada de seguranca no nivel do sistema operacional, restringindo o que comandos Bash podem fazer:

```json
{
  "sandbox": {
    "enabled": true,
    "network": {
      "enabled": true,
      "allowedDomains": [
        "registry.npmjs.org",
        "api.github.com",
        "pypi.org",
        "crates.io"
      ]
    }
  }
}
```

### sandbox.enabled

- `true`: Ativa sandbox para comandos Bash (restringe filesystem e rede)
- `false`: Desativa sandbox (comandos tem acesso total)

### sandbox.network.enabled

- `true`: Comandos Bash podem acessar a rede (restrito a allowedDomains se configurado)
- `false`: Comandos Bash nao podem acessar a rede

### sandbox.network.allowedDomains

Lista de dominios que comandos Bash podem acessar. Se vazia e network esta habilitada, todos os dominios sao permitidos:

```json
{
  "sandbox": {
    "network": {
      "allowedDomains": [
        "registry.npmjs.org",
        "api.github.com",
        "*.amazonaws.com",
        "pypi.org"
      ]
    }
  }
}
```

---

## 5.6 Bloco tools e disallowedTools

### tools

Lista de ferramentas adicionais habilitadas (alem das built-in):

```json
{
  "tools": [
    "mcp__github",
    "mcp__sentry",
    "mcp__postgres"
  ]
}
```

### disallowedTools

Lista de ferramentas explicitamente desabilitadas:

```json
{
  "disallowedTools": [
    "WebFetch",
    "mcp__slack"
  ]
}
```

Util para:
- Bloquear acesso a web em ambientes offline
- Desabilitar MCP servers especificos
- Restringir ferramentas em ambientes de producao

---

## 5.7 Bloco hooks

Os hooks permitem executar comandos automaticamente em pontos especificos do ciclo de vida do Claude Code. A configuracao detalhada esta no modulo de hooks (avancado), mas aqui esta a referencia da estrutura:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Edit|Write",
        "hooks": [
          {
            "type": "command",
            "command": ".claude/hooks/pre-edit-check.sh"
          }
        ]
      }
    ],
    "PostToolUse": [
      {
        "matcher": "Edit|Write",
        "hooks": [
          {
            "type": "command",
            "command": ".claude/hooks/post-edit-format.sh"
          }
        ]
      }
    ],
    "Notification": [
      {
        "matcher": "",
        "hooks": [
          {
            "type": "command",
            "command": "notify-send 'Claude Code' 'Precisa da sua atencao'"
          }
        ]
      }
    ],
    "SessionStart": [
      {
        "matcher": "compact",
        "hooks": [
          {
            "type": "command",
            "command": "echo 'Lembrete: use bun, nao npm'"
          }
        ]
      }
    ],
    "Stop": [
      {
        "matcher": "",
        "hooks": [
          {
            "type": "command",
            "command": ".claude/hooks/on-stop.sh"
          }
        ]
      }
    ]
  }
}
```

### Eventos disponiveis

| Evento | Quando dispara | Matcher |
|--------|---------------|---------|
| `SessionStart` | Sessao inicia/retoma | `startup`, `resume`, `compact` |
| `UserPromptSubmit` | Usuario envia prompt | Sem matcher |
| `PreToolUse` | Antes de ferramenta | Nome da ferramenta |
| `PostToolUse` | Apos ferramenta | Nome da ferramenta |
| `Notification` | Claude precisa atencao | `permission_prompt`, `idle_prompt` |
| `SubagentStart` | Subagente inicia | Nome do agente |
| `SubagentStop` | Subagente termina | Nome do agente |
| `Stop` | Claude termina resposta | Sem matcher |
| `ConfigChange` | Config muda | `user_settings`, `skills` |
| `WorktreeCreate` | Worktree criada | Sem matcher |
| `WorktreeRemove` | Worktree removida | Sem matcher |
| `SessionEnd` | Sessao encerra | `clear`, `logout` |

### Tipos de hooks

| Tipo | Descricao |
|------|-----------|
| `command` | Executa comando shell |
| `http` | Faz requisicao HTTP (webhook) |
| `prompt` | Julgamento via LLM |
| `agent` | Agente com acesso a ferramentas |

---

## 5.8 Bloco plugins

### enabledPlugins

Lista de plugins habilitados:

```json
{
  "enabledPlugins": [
    "claude-code-plugin-eslint",
    "claude-code-plugin-docker"
  ]
}
```

### extraKnownMarketplaces

URLs de marketplaces adicionais para descoberta de plugins:

```json
{
  "extraKnownMarketplaces": [
    "https://marketplace.empresa.com/claude-plugins"
  ]
}
```

---

## 5.9 Bloco env

Define variaveis de ambiente que o Claude Code usa ou passa para subprocessos:

```json
{
  "env": {
    "NODE_ENV": "development",
    "DATABASE_URL": "postgresql://localhost:5432/devdb",
    "CLAUDE_CODE_DISABLE_AUTO_MEMORY": "0",
    "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS": "1",
    "MAX_MCP_OUTPUT_TOKENS": "50000",
    "MAX_THINKING_TOKENS": "16000"
  }
}
```

### Variaveis de ambiente do Claude Code

| Variavel | Descricao | Default |
|----------|-----------|---------|
| `CLAUDE_CODE_DISABLE_AUTO_MEMORY` | Desabilitar memoria automatica | `0` |
| `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS` | Habilitar agent teams | `0` |
| `MAX_MCP_OUTPUT_TOKENS` | Limite de tokens para output MCP | `25000` |
| `MAX_THINKING_TOKENS` | Maximo de tokens de raciocinio | `10000` |
| `ANTHROPIC_API_KEY` | API key customizada | (plano) |
| `CLAUDE_CODE_USE_BEDROCK` | Usar AWS Bedrock | `0` |
| `CLAUDE_CODE_USE_VERTEX` | Usar Google Vertex | `0` |

---

## 5.10 Bloco model

### model.default

Define o modelo padrao para novas sessoes:

```json
{
  "model": {
    "default": "sonnet"
  }
}
```

Valores: `"opus"`, `"sonnet"`, `"haiku"`

### model.allowedModels

Restringe quais modelos podem ser usados (util para managed settings):

```json
{
  "model": {
    "allowedModels": ["sonnet", "haiku"]
  }
}
```

### model.pinned (managed-only)

Fixa um modelo que nao pode ser alterado pelo usuario:

```json
{
  "model": {
    "pinned": "sonnet"
  }
}
```

---

## 5.11 Outras configuracoes

### effortLevel

Controla o nivel de esforco do Claude (afeta profundidade de raciocinio):

```json
{
  "effortLevel": "high"
}
```

Valores: `"low"`, `"medium"`, `"high"`

### alwaysThinkingEnabled

Habilita extended thinking em todas as respostas:

```json
{
  "alwaysThinkingEnabled": true
}
```

### MAX_THINKING_TOKENS

Maximo de tokens dedicados ao raciocinio (thinking):

```json
{
  "MAX_THINKING_TOKENS": 16000
}
```

### autoMemoryEnabled

Habilita/desabilita memoria automatica:

```json
{
  "autoMemoryEnabled": true
}
```

### claudeMdExcludes

Exclui CLAUDE.md especificos do carregamento (util para monorepos):

```json
{
  "claudeMdExcludes": [
    "packages/legacy/CLAUDE.md",
    "vendor/**/CLAUDE.md"
  ]
}
```

### additionalDirectories

Diretorios adicionais que o Claude pode acessar (fora do projeto):

```json
{
  "additionalDirectories": [
    "/home/user/shared-libs",
    "/home/user/docs"
  ]
}
```

### cleanupPeriodDays

Periodo em dias para limpeza automatica de dados antigos (worktrees, cache):

```json
{
  "cleanupPeriodDays": 30
}
```

---

## 5.12 .mcp.json - Configuracao de MCP Servers

### O que e

O `.mcp.json` configura **MCP (Model Context Protocol) servers** - servicos que estendem as capacidades do Claude Code com ferramentas externas.

### Localizacoes

| Arquivo | Escopo | Git |
|---------|--------|-----|
| `.claude/.mcp.json` | Projeto (time) | Sim |
| `.claude/.mcp.local.json` | Projeto (pessoal) | Nao |
| `~/.claude/.mcp.json` | Global (usuario) | Nao |

### Estrutura

```json
{
  "mcpServers": {
    "nome-do-server": {
      "type": "tipo-de-transporte",
      "url": "url-ou-comando",
      "env": {},
      "args": []
    }
  }
}
```

### Tipos de transporte

**HTTP (remoto):**
```json
{
  "mcpServers": {
    "github": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/"
    },
    "sentry": {
      "type": "http",
      "url": "https://mcp.sentry.dev/mcp"
    },
    "notion": {
      "type": "http",
      "url": "https://mcp.notion.com/mcp"
    }
  }
}
```

**SSE (Server-Sent Events):**
```json
{
  "mcpServers": {
    "custom-server": {
      "type": "sse",
      "url": "http://localhost:8080/mcp/sse"
    }
  }
}
```

**Stdio (local, subprocesso):**
```json
{
  "mcpServers": {
    "database": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@bytebase/dbhub", "--dsn", "postgresql://localhost:5432/mydb"],
      "env": {
        "DB_PASSWORD": "${DB_PASSWORD}"
      }
    },
    "slack": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@slack/mcp-server"],
      "env": {
        "SLACK_BOT_TOKEN": "${SLACK_BOT_TOKEN}"
      }
    },
    "filesystem": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@anthropic/mcp-server-filesystem", "/home/user/documents"]
    }
  }
}
```

### Environment variable expansion

O `.mcp.json` suporta expansao de variaveis de ambiente com a sintaxe `${VAR}`:

```json
{
  "mcpServers": {
    "postgres": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@bytebase/dbhub", "--dsn", "${DATABASE_URL}"],
      "env": {
        "PGPASSWORD": "${PGPASSWORD}"
      }
    }
  }
}
```

Isso permite que credenciais fiquem em variaveis de ambiente (`.env` ou exportadas no shell) em vez de hardcoded no arquivo de configuracao.

### Exemplo completo de .mcp.json para um time

```json
{
  "mcpServers": {
    "github": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/"
    },
    "sentry": {
      "type": "http",
      "url": "https://mcp.sentry.dev/mcp"
    },
    "database": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@bytebase/dbhub", "--dsn", "${DATABASE_URL}"]
    }
  }
}
```

---

## 5.13 Diferenca entre settings.json, settings.local.json e managed

### Quando usar cada um

| Cenario | Arquivo | Por que |
|---------|---------|---------|
| Regras do time (todos devem seguir) | `.claude/settings.json` | Commitado no git, compartilhado |
| Suas preferencias pessoais neste projeto | `.claude/settings.local.json` | Gitignored, so voce |
| Suas preferencias em todos os projetos | `~/.claude/settings.json` | Global pessoal |
| Politica da empresa (obrigatoria) | `/etc/claude-code/settings.json` | Managed, nao pode sobrescrever |

### Exemplos praticos

**settings.json (compartilhado com o time):**
```json
{
  "permissions": {
    "allow": [
      "Bash(bun test *)",
      "Bash(bun run *)",
      "Bash(git status)",
      "Bash(git diff *)",
      "Bash(git log *)"
    ],
    "deny": [
      "Bash(rm -rf *)",
      "Bash(sudo *)",
      "Bash(git push --force *)"
    ]
  },
  "model": {
    "default": "sonnet"
  }
}
```

**settings.local.json (so voce, neste projeto):**
```json
{
  "permissions": {
    "allow": [
      "Bash(git push *)",
      "Bash(docker compose *)"
    ]
  },
  "env": {
    "DATABASE_URL": "postgresql://localhost:5433/mydb_dev"
  },
  "claudeMdExcludes": [
    "packages/legacy/CLAUDE.md"
  ],
  "model": {
    "default": "opus"
  }
}
```

**~/.claude/settings.json (global pessoal):**
```json
{
  "autoMemoryEnabled": true,
  "alwaysThinkingEnabled": false,
  "model": {
    "default": "sonnet"
  },
  "permissions": {
    "allow": [
      "Bash(ls *)",
      "Bash(cat *)",
      "Bash(which *)",
      "Bash(* --version)",
      "Bash(* --help)"
    ]
  }
}
```

**Managed settings (admin de TI):**
```json
{
  "permissions": {
    "deny": [
      "Bash(curl * | bash)",
      "Bash(wget * | bash)",
      "Bash(sudo *)",
      "Bash(rm -rf /)"
    ]
  },
  "disableBypassPermissionsMode": true,
  "allowManagedPermissionRulesOnly": false,
  "model": {
    "allowedModels": ["sonnet", "haiku"]
  },
  "sandbox": {
    "enabled": true,
    "network": {
      "allowedDomains": [
        "registry.npmjs.org",
        "api.github.com",
        "pypi.org"
      ]
    }
  }
}
```

### Regras de merge

Quando multiplos settings existem, as regras de merge sao:

1. **Escalares** (strings, numbers, booleans): managed prevalece, depois user, project, local
2. **Arrays allow/deny**: sao **combinadas** (merged) - nao sobrescritas
3. **deny prevalece sobre allow**: se algo esta em deny de qualquer nivel, e bloqueado
4. **Managed nao pode ser sobrescrito**: se managed define `disableBypassPermissionsMode: true`, nenhum outro nivel pode muda-lo

```
Resultado final = merge(managed, user, project, local)

Para allow: managed.allow + user.allow + project.allow + local.allow
Para deny:  managed.deny + user.deny + project.deny + local.deny

deny SEMPRE prevalece sobre allow (em qualquer nivel)
```

---

## 5.14 Cada arquivo do .claude/ explicado

### .claude/CLAUDE.md

Alternativa ao `./CLAUDE.md` na raiz. Instrucoes persistentes do projeto. Se ambos existirem, ambos sao carregados.

**Quando usar**: quando voce prefere manter a raiz do projeto limpa.

### .claude/settings.json

Configuracoes compartilhadas do projeto. Commitado no git. Todo o time usa as mesmas configuracoes.

**Quando usar**: sempre. E o arquivo de configuracao principal.

### .claude/settings.local.json

Configuracoes pessoais para este projeto. Automaticamente adicionado ao `.gitignore`.

**Quando usar**: preferencias pessoais, caminhos locais, modelos preferidos, permissoes extras.

### .claude/.mcp.json

Configuracao de MCP servers compartilhada. Commitado no git.

**Quando usar**: quando o time inteiro precisa dos mesmos MCP servers (ex: GitHub, Sentry).

### .claude/.mcp.local.json

Configuracao de MCP servers pessoal. Gitignored.

**Quando usar**: MCP servers que so voce usa (ex: banco local, ferramentas pessoais).

### .claude/rules/

Diretorio de regras organizadas por topico. Cada arquivo `.md` e uma regra. Podem ser condicionais com frontmatter `paths:`.

**Quando usar**: quando o CLAUDE.md esta ficando grande demais.

### .claude/skills/

Diretorio de skills customizadas do projeto. Cada skill e um subdiretorio com pelo menos um `SKILL.md`.

**Quando usar**: tarefas repetitivas que podem ser automatizadas com prompt customizado.

### .claude/agents/

Diretorio de subagentes customizados. Cada arquivo `.md` define um agente.

**Quando usar**: quando voce precisa de assistentes especializados com contexto e ferramentas restritos.

### .claude/hooks/

Diretorio para scripts de hooks. Os scripts sao referenciados no `settings.json` na secao `hooks`.

**Quando usar**: automacao deterministica (auto-format, bloqueio de arquivos, notificacoes).

### .claude/worktrees/

Diretorio gerenciado automaticamente pelo Claude Code para worktrees. NAO edite manualmente.

**Quando usar**: criado automaticamente quando voce usa `claude --worktree` ou `claude -w`.

### .claude/agent-memory/

Memoria persistente de subagentes do projeto. Cada agente tem um subdiretorio com `MEMORY.md`.

**Quando usar**: criado automaticamente quando subagentes com `memory: project` salvam informacoes.

---

## 5.15 Lab Pratico

### Exercicio 1: Explorar a estrutura .claude/

Examine a estrutura de um projeto que ja usa Claude Code:

```bash
# Verifique se o diretorio existe
ls -la .claude/

# Veja todos os arquivos recursivamente
find .claude/ -type f 2>/dev/null

# Se nao existe, crie a estrutura basica
mkdir -p .claude/rules .claude/skills .claude/hooks
```

### Exercicio 2: Criar settings.json com permissoes customizadas

```bash
# Criar settings.json compartilhado
cat > .claude/settings.json << 'SETTINGS'
{
  "permissions": {
    "allow": [
      "Bash(npm run *)",
      "Bash(npm test *)",
      "Bash(git status)",
      "Bash(git diff *)",
      "Bash(git log *)",
      "Bash(git add *)",
      "Bash(git commit *)",
      "Bash(ls *)",
      "Bash(cat *)"
    ],
    "deny": [
      "Bash(rm -rf *)",
      "Bash(sudo *)",
      "Bash(git push --force *)",
      "Bash(git reset --hard *)"
    ]
  },
  "model": {
    "default": "sonnet"
  },
  "autoMemoryEnabled": true
}
SETTINGS

# Criar settings.local.json pessoal
cat > .claude/settings.local.json << 'SETTINGS'
{
  "permissions": {
    "allow": [
      "Bash(docker compose *)",
      "Bash(git push *)"
    ]
  },
  "model": {
    "default": "opus"
  }
}
SETTINGS

echo "settings.local.json" >> .gitignore
```

### Exercicio 3: Criar regras condicionais em .claude/rules/

```bash
# Regra geral (sempre carregada)
cat > .claude/rules/general.md << 'EOF'
# Regras Gerais

- Sempre responda em portugues brasileiro
- Rode testes antes de commitar mudancas
- Use conventional commits em ingles
EOF

# Regra condicional para TypeScript
cat > .claude/rules/typescript.md << 'EOF'
---
paths:
  - "**/*.ts"
  - "**/*.tsx"
---

# Regras TypeScript

- Usar strict mode
- Preferir interface ao inves de type para objetos
- Enums proibidos - usar as const satisfies
- Imports absolutos com @/ prefix
EOF

# Regra condicional para testes
cat > .claude/rules/testing.md << 'EOF'
---
paths:
  - "**/*.test.*"
  - "**/*.spec.*"
  - "__tests__/**"
---

# Regras de Teste

- Padrao AAA: Arrange, Act, Assert
- Um assert por test case (idealmente)
- Nomear: "should [comportamento] when [condicao]"
- Mock apenas dependencias externas
EOF
```

### Exercicio 4: Configurar .mcp.json

```bash
# Criar configuracao de MCP servers compartilhada
cat > .claude/.mcp.json << 'EOF'
{
  "mcpServers": {
    "github": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/"
    }
  }
}
EOF

# Criar configuracao local (pessoal)
cat > .claude/.mcp.local.json << 'EOF'
{
  "mcpServers": {
    "local-db": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@bytebase/dbhub", "--dsn", "${DATABASE_URL}"]
    }
  }
}
EOF
```

### Exercicio 5: Verificar memoria automatica

```bash
# Iniciar sessao Claude
claude

# Ensinar algo
> Lembre-se: neste projeto usamos pnpm, nunca npm

# Verificar memoria
/memory

# Ver onde a memoria foi salva
ls -la ~/.claude/projects/

# Sair e reabrir para testar persistencia
# Ctrl+C
claude
> Como instalo dependencias neste projeto?
```

### Exercicio 6: Montar estrutura completa .claude/

Monte a estrutura completa do `.claude/` para um projeto real:

```bash
# Estrutura completa
mkdir -p .claude/{rules,skills,hooks,agents}

# settings.json
cat > .claude/settings.json << 'EOF'
{
  "permissions": {
    "allow": [
      "Bash(npm run *)",
      "Bash(git status)",
      "Bash(git diff *)"
    ],
    "deny": [
      "Bash(rm -rf *)",
      "Bash(sudo *)"
    ]
  },
  "model": {
    "default": "sonnet"
  },
  "autoMemoryEnabled": true,
  "sandbox": {
    "enabled": true
  }
}
EOF

# CLAUDE.md
cat > .claude/CLAUDE.md << 'EOF'
# Meu Projeto

## Comandos
- Dev: `npm run dev`
- Test: `npm test`
- Build: `npm run build`
- Lint: `npm run lint`

## Stack
- TypeScript + React + Next.js
- Drizzle ORM + PostgreSQL
- Vitest para testes

## Regras
- Veja .claude/rules/ para regras detalhadas
EOF

# Verificar estrutura
find .claude/ -type f | sort
```

### Checklist de conclusao

- [ ] Explorou a estrutura completa do .claude/
- [ ] Criou settings.json com permissoes allow/deny
- [ ] Criou settings.local.json com configuracoes pessoais
- [ ] Criou regras condicionais com paths: no frontmatter
- [ ] Configurou .mcp.json para MCP servers
- [ ] Verificou e testou memoria automatica
- [ ] Entende a diferenca entre settings compartilhados e locais
- [ ] Sabe onde ficam os settings managed (enterprise)

---

> **Proximo modulo**: [06 - Modos de Permissao e Seguranca](./06-modos-permissao-seguranca.md) - Onde voce vai aprender a controlar exatamente o que o Claude pode e nao pode fazer
