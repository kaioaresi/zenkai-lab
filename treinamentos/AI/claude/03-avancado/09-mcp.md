# Modulo 09 - Model Context Protocol (MCP)

> Conecte o Claude Code a qualquer ferramenta externa: bancos de dados, APIs, servicos, navegadores e mais

---

## Objetivos de Aprendizado

Ao final deste modulo, voce sera capaz de:

- Entender o que e o MCP e como ele amplia as capacidades do Claude Code
- Instalar e configurar MCP servers usando todos os tipos de transporte
- Gerenciar servers via CLI e interface interativa
- Configurar autenticacao OAuth para servicos remotos
- Usar resources com @ mentions para acessar dados externos
- Configurar tool search e limites de output
- Implementar managed MCP para ambientes corporativos
- Criar configuracoes `.mcp.json` compartilhadas

---

## 9.1 O que e MCP

O **Model Context Protocol (MCP)** e um protocolo aberto criado pela Anthropic que permite conectar o Claude Code a ferramentas e fontes de dados externas. Pense nele como uma "ponte" padronizada entre o Claude e o mundo externo.

Sem MCP, o Claude Code opera com suas ferramentas built-in: Read, Write, Edit, Bash, Grep, Glob, WebFetch, etc. Com MCP, voce pode conectar o Claude a:

- **Bancos de dados**: PostgreSQL, MySQL, SQLite
- **Plataformas de desenvolvimento**: GitHub, GitLab, Sentry, Linear
- **Ferramentas de comunicacao**: Slack, Discord, Gmail
- **Produtividade**: Notion, ClickUp, Google Drive
- **Navegadores**: Chrome DevTools, Puppeteer
- **Qualquer API customizada**: via servers personalizados

### O que MCP Servers Expoem

Cada MCP server pode expor tres tipos de capacidade:

| Tipo | Descricao | Exemplo |
|------|-----------|---------|
| **Tools** | Funcoes que o Claude pode chamar | `create_issue`, `run_query`, `send_message` |
| **Resources** | Dados que voce pode referenciar com `@` | `@github:issue://123`, `@postgres:schema://users` |
| **Prompts** | Templates de prompt pre-configurados | Templates de analise, revisao, etc. |

### Como Funciona

```
Voce (prompt) --> Claude Code --> MCP Client --> MCP Server --> Servico Externo
                                                    |
                                              Tools/Resources/Prompts
```

1. Voce faz uma solicitacao ao Claude Code
2. O Claude identifica que precisa de uma ferramenta MCP
3. O MCP client (embutido no Claude Code) se comunica com o MCP server
4. O MCP server executa a operacao no servico externo
5. O resultado retorna ao Claude Code
6. O Claude processa o resultado e responde a voce

---

## 9.2 Tipos de Transporte

O transporte define **como** o Claude Code se comunica com o MCP server. Existem tres tipos:

### HTTP (Streamable HTTP) - Recomendado para Servidores Remotos

O transporte HTTP e o mais moderno e recomendado para conexoes remotas. O server roda em um endpoint HTTPS na internet.

**Caracteristicas:**
- Servidor remoto hospedado pelo provedor do servico
- Suporta autenticacao OAuth nativa
- Nao requer instalacao de dependencias locais
- Ideal para servicos SaaS (GitHub, Sentry, Notion, Slack)

```bash
# Sintaxe
claude mcp add --transport http <nome> <url>

# Exemplos reais
claude mcp add --transport http github https://api.githubcopilot.com/mcp/
claude mcp add --transport http sentry https://mcp.sentry.dev/mcp
claude mcp add --transport http notion https://mcp.notion.com/mcp
claude mcp add --transport http slack https://slack.mcp.run/sse
claude mcp add --transport http linear https://mcp.linear.app/sse
```

### SSE (Server-Sent Events) - Deprecated mas Suportado

O SSE foi o primeiro transporte remoto. Esta sendo substituido pelo HTTP, mas ainda e suportado para retrocompatibilidade.

```bash
# Sintaxe
claude mcp add --transport sse <nome> <url>

# Exemplo
claude mcp add --transport sse meu-server https://meu-server.com/sse
```

> **Nota**: Se voce encontrar documentacao de MCP servers referenciando SSE, a maioria ja suporta HTTP tambem. Prefira HTTP quando possivel.

### Stdio (Standard I/O) - Para Processos Locais

O transporte Stdio executa o MCP server como um **processo local** na sua maquina. A comunicacao acontece via stdin/stdout.

**Caracteristicas:**
- Server roda na sua maquina
- Pode ser um pacote npm, script Python, binario compilado
- Suporta variaveis de ambiente para configuracao
- Ideal para bancos de dados locais, ferramentas customizadas, integracao com dev local

```bash
# Sintaxe
claude mcp add --transport stdio <nome> [--env KEY=VALUE] -- <comando> [args...]

# Exemplos com npm packages
claude mcp add --transport stdio postgres -- npx -y @bytebase/dbhub --dsn "postgresql://user:pass@localhost:5432/mydb"
claude mcp add --transport stdio sqlite -- npx -y @anthropic/mcp-sqlite --db-path ./data/app.db
claude mcp add --transport stdio filesystem -- npx -y @anthropic/mcp-filesystem /home/aresi/documentos

# Exemplos com variaveis de ambiente
claude mcp add --transport stdio slack \
  --env SLACK_BOT_TOKEN=xoxb-seu-token-aqui \
  -- npx -y @anthropic/mcp-slack

claude mcp add --transport stdio github-local \
  --env GITHUB_TOKEN=ghp_seu-token-aqui \
  -- npx -y @anthropic/mcp-github

# Exemplos com Python
claude mcp add --transport stdio meu-server -- python3 /caminho/para/meu_mcp_server.py
claude mcp add --transport stdio analise -- uv run --with mcp-server-analise mcp-server-analise

# Exemplo com binario compilado
claude mcp add --transport stdio meu-tool -- /usr/local/bin/meu-mcp-server --config config.json
```

### Windows: Wrapper cmd /c

No Windows, executaveis npm/npx precisam do wrapper `cmd /c` para funcionar corretamente:

```bash
# No Windows (PowerShell ou Git Bash)
claude mcp add --transport stdio postgres -- cmd /c npx -y @bytebase/dbhub --dsn "postgresql://localhost/mydb"
claude mcp add --transport stdio slack -- cmd /c npx -y @anthropic/mcp-slack
```

Isso e necessario porque o `npx` no Windows e na verdade um script `.cmd` que precisa do interpretador de comandos do Windows para ser executado.

---

## 9.3 Gerenciamento de MCP Servers

### Comandos CLI

```bash
# Listar todos os servers configurados
claude mcp list

# Saida exemplo:
# Name       Transport  Status    Scope
# github     http       Active    local
# postgres   stdio      Active    project
# sentry     http       Inactive  user

# Ver detalhes de um server especifico
claude mcp get github

# Saida exemplo:
# Name: github
# Transport: http
# URL: https://api.githubcopilot.com/mcp/
# Scope: local
# Status: Active
# Tools: 15
# Resources: 3
# Last connected: 2 min ago

# Remover um server
claude mcp remove github

# Remover de escopo especifico
claude mcp remove --scope project postgres

# Adicionar via JSON completo (para configuracoes complexas)
claude mcp add-json meu-server '{
  "type": "stdio",
  "command": "npx",
  "args": ["-y", "@meu/mcp-server"],
  "env": {
    "API_KEY": "minha-chave",
    "DATABASE_URL": "postgresql://localhost/mydb"
  }
}'

# Importar servers do Claude Desktop
claude mcp add-from-claude-desktop

# Resetar escolhas de permissao do projeto (para servers de projeto)
claude mcp reset-project-choices
```

### Interface Interativa: /mcp

Dentro de uma sessao Claude Code, use o comando `/mcp` para uma interface interativa:

```
> /mcp

MCP Servers
-----------
1. github (http) - Active - 15 tools
2. postgres (stdio) - Active - 8 tools
3. sentry (http) - Needs Auth - 0 tools

[a] Add server  [r] Remove server  [d] Details
[t] Test connection  [o] Authenticate  [q] Quit

> o 3
Opening browser for Sentry OAuth authentication...
Authentication successful!
```

A interface `/mcp` permite:
- Ver status de todos os servers
- Testar conexoes
- Autenticar servers que requerem OAuth
- Adicionar e remover servers
- Ver ferramentas e resources disponiveis

---

## 9.4 Escopos de Instalacao

MCP servers podem ser instalados em tres escopos diferentes, cada um com seu arquivo de configuracao e proposito:

### Local (Padrao)

```bash
# Instalacao local (padrao - nao precisa especificar)
claude mcp add --transport http github https://api.githubcopilot.com/mcp/

# Equivalente a:
claude mcp add --scope local --transport http github https://api.githubcopilot.com/mcp/
```

- **Arquivo**: `~/.claude.json` (campo `mcpServers`)
- **Visibilidade**: apenas este usuario, apenas quando no diretorio do projeto atual
- **Uso**: servers que voce usa pessoalmente neste projeto especifico
- **Versionamento**: NAO commitado no git

### Project

```bash
# Instalacao no escopo do projeto
claude mcp add --scope project --transport stdio postgres -- npx -y @bytebase/dbhub --dsn "postgresql://localhost/mydb"
```

- **Arquivo**: `.mcp.json` na raiz do projeto
- **Visibilidade**: qualquer pessoa que clonar o projeto
- **Uso**: servers que o time inteiro precisa
- **Versionamento**: COMMITADO no git (faz parte do projeto)

### User

```bash
# Instalacao no escopo do usuario
claude mcp add --scope user --transport http notion https://mcp.notion.com/mcp
```

- **Arquivo**: `~/.claude.json` (campo `mcpServers` com flag user)
- **Visibilidade**: todos os projetos deste usuario
- **Uso**: servers que voce usa em qualquer projeto
- **Versionamento**: NAO commitado no git

### Precedencia

Quando o mesmo server esta configurado em multiplos escopos, a precedencia e:

```
local > project > user
```

Ou seja, a configuracao local sempre sobrescreve a do projeto, que por sua vez sobrescreve a do usuario.

---

## 9.5 Autenticacao OAuth

Muitos MCP servers remotos (HTTP) usam OAuth para autenticacao. O Claude Code suporta o fluxo OAuth completo.

### Fluxo Padrao (Browser Login)

```bash
# 1. Adicione o server
claude mcp add --transport http sentry https://mcp.sentry.dev/mcp

# 2. Na sessao, use /mcp para autenticar
> /mcp
# Selecione o server -> Authenticate
# O navegador abre automaticamente
# Faca login no servico
# Autorize o Claude Code
# O token e armazenado automaticamente
```

### Fluxo em Headless (Sem Browser)

Para ambientes sem interface grafica (servidores, CI/CD, containers):

```bash
# Use credenciais pre-configuradas
claude mcp add --transport http sentry https://mcp.sentry.dev/mcp \
  --client-id "seu-client-id" \
  --client-secret "seu-client-secret" \
  --callback-port 8080

# Ou via variavel de ambiente
export MCP_CLIENT_SECRET="seu-client-secret"
claude mcp add --transport http sentry https://mcp.sentry.dev/mcp \
  --client-id "seu-client-id"
```

### Tokens Salvos

Tokens OAuth sao armazenados em:
- **Linux**: `~/.config/claude-code/mcp-oauth/`
- **macOS**: Keychain do sistema
- **Windows**: Credential Manager

Para reautenticar (por exemplo, quando o token expira):

```bash
# Na sessao interativa
> /mcp
# Selecione o server -> Re-authenticate

# Ou remova e adicione novamente
claude mcp remove sentry
claude mcp add --transport http sentry https://mcp.sentry.dev/mcp
```

---

## 9.6 Formato do .mcp.json

O arquivo `.mcp.json` na raiz do projeto define MCP servers compartilhados via git. Aqui esta a referencia completa:

### Estrutura Basica

```json
{
  "mcpServers": {
    "nome-do-server": {
      "type": "stdio | http | sse",
      ...configuracao especifica do tipo
    }
  }
}
```

### Server Stdio Completo

```json
{
  "mcpServers": {
    "postgres": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@bytebase/dbhub", "--dsn", "${DATABASE_URL}"],
      "env": {
        "NODE_ENV": "development",
        "DEBUG": "true"
      },
      "cwd": "/caminho/opcional/para/diretorio"
    },
    "meu-python-server": {
      "type": "stdio",
      "command": "python3",
      "args": ["scripts/mcp_server.py", "--config", "dev"],
      "env": {
        "API_KEY": "${MY_API_KEY}",
        "LOG_LEVEL": "${LOG_LEVEL:-info}"
      }
    }
  }
}
```

### Server HTTP Completo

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
    "meu-server-custom": {
      "type": "http",
      "url": "https://meu-server.com/mcp",
      "headers": {
        "Authorization": "Bearer ${API_TOKEN}"
      }
    }
  }
}
```

### Server SSE

```json
{
  "mcpServers": {
    "legacy-server": {
      "type": "sse",
      "url": "https://legacy-server.com/sse"
    }
  }
}
```

### Exemplo Completo de Projeto Real

```json
{
  "mcpServers": {
    "github": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/"
    },
    "postgres-dev": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@bytebase/dbhub", "--dsn", "${DATABASE_URL:-postgresql://localhost:5432/myapp_dev}"],
      "env": {
        "NODE_ENV": "development"
      }
    },
    "sentry": {
      "type": "http",
      "url": "https://mcp.sentry.dev/mcp"
    },
    "filesystem": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@anthropic/mcp-filesystem", "./docs", "./specs"]
    }
  }
}
```

### Expansao de Variaveis de Ambiente

O `.mcp.json` suporta expansao de variaveis de ambiente em strings:

```json
{
  "mcpServers": {
    "database": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@bytebase/dbhub", "--dsn", "${DATABASE_URL}"],
      "env": {
        "API_KEY": "${MY_API_KEY}",
        "LOG_LEVEL": "${LOG_LEVEL:-info}",
        "REGION": "${AWS_REGION:-us-east-1}"
      }
    }
  }
}
```

| Sintaxe | Significado |
|---------|-------------|
| `${VAR}` | Valor da variavel `VAR`. Erro se nao definida |
| `${VAR:-default}` | Valor de `VAR`, ou `default` se nao definida |

> **Dica**: Use `${VAR:-default}` generosamente para que colegas possam clonar e usar o projeto sem configurar todas as variaveis imediatamente.

---

## 9.7 Resources com @ Mentions

Resources sao dados expostos por MCP servers que voce pode referenciar diretamente no prompt usando a sintaxe `@`:

### Sintaxe

```
@<nome-do-server>:<tipo>://<identificador>
```

### Exemplos Praticos

```
# GitHub
@github:issue://123                    # Issue especifica
@github:pr://456                       # Pull request especifica
@github:repo://meu-org/meu-repo       # Informacoes do repositorio

# PostgreSQL
@postgres:schema://public              # Schema do banco
@postgres:schema://users               # Tabela especifica
@postgres:schema://*                   # Todos os schemas

# Documentacao
@docs:file://api/authentication        # Arquivo especifico
@docs:file://*                         # Todos os arquivos

# Notion
@notion:page://abc123                  # Pagina especifica
@notion:database://def456              # Banco de dados Notion
```

### Como Usar

No prompt, simplesmente inclua a referencia:

```
> Olhe a @github:issue://142 e implemente a feature solicitada.
> Baseado no @postgres:schema://users, crie um endpoint de registro.
> Revise a @github:pr://89 focando em seguranca.
```

O Claude Code automaticamente busca o conteudo do resource via MCP e o inclui no contexto.

### Autocompletar

Ao digitar `@`, o Claude Code oferece autocompletar com os resources disponiveis dos servers conectados. Use Tab para navegar pelas opcoes.

---

## 9.8 Limites de Output e Tool Search

### Limites de Output

MCP servers podem retornar grandes volumes de dados. O Claude Code implementa limites para proteger a janela de contexto:

| Limite | Valor | Comportamento |
|--------|-------|---------------|
| Warning | 10.000 tokens | Aviso no log |
| Maximo padrao | 25.000 tokens | Output truncado |
| Configuravel | Variavel | Via `MAX_MCP_OUTPUT_TOKENS` |

```bash
# Aumentar o limite maximo de output MCP
export MAX_MCP_OUTPUT_TOKENS=50000

# Ou em settings.json
{
  "env": {
    "MAX_MCP_OUTPUT_TOKENS": "50000"
  }
}
```

> **Aviso**: Aumentar o limite consome mais da sua janela de contexto. Use com cautela e monitore com `/context`.

### Tool Search

Quando voce tem muitos MCP servers com muitas ferramentas, o Claude Code usa **Tool Search** para encontrar a ferramenta certa sem carregar todas na janela de contexto.

**Comportamento automatico**: Ativado quando o total de ferramentas ocupa mais de um limiar do contexto.

```bash
# Configurar threshold do auto-enable (padrao: 5% do contexto)
export ENABLE_TOOL_SEARCH=auto:5

# Forcar tool search sempre ativo
export ENABLE_TOOL_SEARCH=on

# Forcar tool search sempre desligado
export ENABLE_TOOL_SEARCH=off
```

Ou em `settings.json`:

```json
{
  "env": {
    "ENABLE_TOOL_SEARCH": "auto:5"
  }
}
```

**Desabilitar MCPSearch para servers especificos**:

Se voce quer que certas ferramentas MCP estejam sempre disponiveis (sem depender do search), pode desabilitar o MCPSearch seletivamente:

```json
{
  "disallowedTools": ["MCPSearch(meu-server-critico)"]
}
```

Isso faz com que TODAS as ferramentas daquele server sejam carregadas diretamente, ignorando o tool search.

---

## 9.9 Managed MCP (Enterprise)

Para organizacoes que precisam de controle centralizado sobre quais MCP servers estao disponiveis:

### Exclusive Control (managed-mcp.json)

O arquivo `/etc/claude-code/managed-mcp.json` permite que administradores definam MCP servers que:

- Sao instalados automaticamente para todos os usuarios
- Nao podem ser removidos por usuarios individuais
- Tem prioridade sobre configuracoes locais

```json
{
  "mcpServers": {
    "empresa-github": {
      "type": "http",
      "url": "https://github.empresa.com/mcp/"
    },
    "empresa-sentry": {
      "type": "http",
      "url": "https://sentry.empresa.com/mcp"
    }
  }
}
```

### Policy-Based (settings.json managed)

Via `/etc/claude-code/settings.json`, administradores podem definir listas de permissao e bloqueio:

```json
{
  "allowedMcpServers": [
    "github",
    "sentry",
    "empresa-*"
  ],
  "deniedMcpServers": [
    "slack",
    "*-experimental"
  ]
}
```

| Campo | Comportamento |
|-------|---------------|
| `allowedMcpServers` | Somente estes servers podem ser usados (whitelist) |
| `deniedMcpServers` | Estes servers sao bloqueados (blacklist) |

- Wildcards (`*`) sao suportados
- Se ambos estao presentes, `deniedMcpServers` tem precedencia
- Servers managed (de `managed-mcp.json`) sempre sao permitidos

---

## 9.10 Casos Praticos Detalhados

### Caso 1: GitHub - PRs, Issues e Repositorios

```bash
# Instalar
claude mcp add --transport http github https://api.githubcopilot.com/mcp/

# Autenticar na sessao
> /mcp -> github -> Authenticate
# (Login via browser no GitHub)
```

**Exemplos de uso na sessao:**

```
> Liste as issues abertas com label "bug" neste repositorio
> Crie uma issue descrevendo o problema de performance no endpoint /api/users
> Revise a PR #42 e deixe um comentario com sugestoes
> Busque todos os PRs abertos que modificam arquivos em src/auth/
> Feche a issue #15 com o comentario "Resolvido no PR #42"
```

### Caso 2: Sentry - Monitoramento de Erros

```bash
# Instalar
claude mcp add --transport http sentry https://mcp.sentry.dev/mcp

# Autenticar via OAuth
> /mcp -> sentry -> Authenticate
```

**Exemplos de uso na sessao:**

```
> Quais sao os erros mais frequentes nas ultimas 24 horas?
> Mostre detalhes do erro "TypeError: Cannot read property 'id' of undefined"
> Qual o stack trace completo do issue PROJ-1234 no Sentry?
> Baseado nos erros do Sentry, quais arquivos preciso corrigir?
> Crie um fix para o erro mais recente e verifique se resolve
```

### Caso 3: PostgreSQL - Consultas ao Banco de Dados

```bash
# Instalar com connection string
claude mcp add --transport stdio postgres \
  -- npx -y @bytebase/dbhub \
  --dsn "postgresql://user:password@localhost:5432/myapp_dev"

# Ou com variavel de ambiente
claude mcp add --transport stdio postgres \
  --env DATABASE_URL="postgresql://user:password@localhost:5432/myapp_dev" \
  -- npx -y @bytebase/dbhub \
  --dsn "\${DATABASE_URL}"
```

**Exemplos de uso na sessao:**

```
> Mostre o schema da tabela users
> Quantos usuarios se cadastraram nos ultimos 7 dias?
> Quais tabelas tem foreign key para users?
> Crie uma migration para adicionar coluna "avatar_url" na tabela users
> Qual a query mais lenta baseado no pg_stat_statements?
```

### Caso 4: Slack - Mensagens e Canais

```bash
# Instalar com token do bot
claude mcp add --transport stdio slack \
  --env SLACK_BOT_TOKEN=xoxb-seu-token-aqui \
  -- npx -y @anthropic/mcp-slack
```

**Exemplos de uso na sessao:**

```
> Envie uma mensagem no canal #dev dizendo que o deploy foi concluido
> Quais foram as ultimas 10 mensagens no canal #bugs?
> Busque mensagens mencionando "timeout" no canal #producao
> Crie um resumo das discussoes tecnicas do canal #arquitetura desta semana
```

### Caso 5: Chrome DevTools - Controle de Navegador

```bash
# Primeiro, abra o Chrome com debug remoto
google-chrome --remote-debugging-port=9222

# Na sessao Claude Code, use /browser
> /browser

# Ou instale o MCP manualmente
claude mcp add --transport stdio chrome \
  -- npx -y @anthropic/mcp-chrome-devtools
```

**Exemplos de uso na sessao:**

```
> Abra http://localhost:3000 e tire um screenshot
> Clique no botao "Login" e preencha o formulario com dados de teste
> Verifique se ha erros no console do navegador
> Teste o fluxo de checkout completo e reporte problemas
> Capture o network waterfall da pagina inicial
```

### Caso 6: Filesystem - Acesso a Documentos

```bash
# Dar acesso a diretorios especificos
claude mcp add --transport stdio docs \
  -- npx -y @anthropic/mcp-filesystem \
  /home/aresi/documentos/specs \
  /home/aresi/documentos/api-docs
```

**Exemplos de uso na sessao:**

```
> Leia a especificacao em @docs:file://api-v2-spec.md e implemente os endpoints
> Busque todos os documentos que mencionam "autenticacao"
> Compare o spec atual com a implementacao e liste diferencas
```

---

## 9.11 Configuracao Avancada

### Multiplos Servers no Mesmo Projeto

```json
{
  "mcpServers": {
    "github": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/"
    },
    "postgres-dev": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@bytebase/dbhub", "--dsn", "${DEV_DATABASE_URL:-postgresql://localhost:5432/app_dev}"]
    },
    "postgres-staging": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@bytebase/dbhub", "--dsn", "${STAGING_DATABASE_URL}"],
      "env": {
        "NODE_ENV": "staging"
      }
    },
    "sentry": {
      "type": "http",
      "url": "https://mcp.sentry.dev/mcp"
    },
    "docs": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@anthropic/mcp-filesystem", "./docs", "./specs", "./README.md"]
    }
  }
}
```

### Server Customizado (Python)

Voce pode criar seu proprio MCP server. Exemplo basico com Python:

```python
# mcp_server.py
import json
import sys

def handle_request(request):
    method = request.get("method")

    if method == "tools/list":
        return {
            "tools": [
                {
                    "name": "query_metrics",
                    "description": "Consulta metricas do sistema",
                    "inputSchema": {
                        "type": "object",
                        "properties": {
                            "metric_name": {"type": "string"},
                            "period": {"type": "string", "enum": ["1h", "24h", "7d"]}
                        },
                        "required": ["metric_name"]
                    }
                }
            ]
        }

    if method == "tools/call":
        tool_name = request["params"]["name"]
        args = request["params"]["arguments"]

        if tool_name == "query_metrics":
            # Sua logica aqui
            return {"content": [{"type": "text", "text": f"Metrica {args['metric_name']}: 42"}]}

    return {"error": "Method not found"}

# Loop de comunicacao stdio
for line in sys.stdin:
    request = json.loads(line)
    response = handle_request(request)
    print(json.dumps(response), flush=True)
```

```bash
# Instalar
claude mcp add --transport stdio metricas -- python3 ./scripts/mcp_server.py
```

### Importar do Claude Desktop

Se voce ja usa o Claude Desktop com MCP servers configurados, pode importar:

```bash
# Importa todos os servers do Claude Desktop
claude mcp add-from-claude-desktop

# O Claude Desktop armazena configs em:
# macOS: ~/Library/Application Support/Claude/claude_desktop_config.json
# Linux: ~/.config/Claude/claude_desktop_config.json
# Windows: %APPDATA%\Claude\claude_desktop_config.json
```

---

## 9.12 Troubleshooting

### Server nao conecta

```bash
# Verificar status
claude mcp list

# Testar conexao de um server especifico
claude mcp get <nome>

# Na sessao, testar interativamente
> /mcp -> selecionar server -> Test connection
```

### Erros comuns

| Problema | Causa Provavel | Solucao |
|----------|---------------|---------|
| "Server not found" | Server nao instalado | `claude mcp add ...` |
| "Connection refused" | Server stdio nao inicia | Verificar comando e dependencias |
| "Authentication required" | Token expirado ou ausente | `/mcp` -> Authenticate |
| "Output truncated" | Resposta excede limite | Aumentar `MAX_MCP_OUTPUT_TOKENS` |
| "Tool not found" | Tool search nao encontra | Verificar nome exato ou desabilitar MCPSearch |
| "Permission denied" | Server bloqueado por policy | Verificar `allowedMcpServers`/`deniedMcpServers` |
| "npm: command not found" | Node.js nao instalado | Instalar Node.js: `nvm install --lts` |

### Logs de Debug

```bash
# Habilitar logs detalhados de MCP
export CLAUDE_MCP_DEBUG=1
claude

# Logs aparecem em:
# ~/.claude/logs/mcp-*.log
```

### Reset de Permissoes

```bash
# Se um server de projeto esta com permissoes confusas
claude mcp reset-project-choices
```

---

## 9.13 Boas Praticas

1. **Use `.mcp.json` para servers do time**: bancos de dados, ferramentas de projeto
2. **Use escopo local para credenciais pessoais**: tokens, contas individuais
3. **Use `${VAR:-default}` para defaults sensatos**: facilita onboarding
4. **Monitore o contexto**: muitos MCP servers = muito contexto consumido
5. **Prefira HTTP sobre SSE**: mais moderno, melhor suporte
6. **Documente no CLAUDE.md**: liste os MCP servers e para que servem
7. **Nao commite secrets no `.mcp.json`**: use variaveis de ambiente
8. **Teste localmente antes de commitar**: `claude mcp get <nome>` para verificar

---

## Lab 09 - Pratica com MCP

### Exercicio 1: Instalar MCP Server do GitHub
```bash
# 1. Instale o server HTTP do GitHub
claude mcp add --transport http github https://api.githubcopilot.com/mcp/

# 2. Abra uma sessao e autentique
claude
> /mcp
# Selecione github -> Authenticate -> Login no browser

# 3. Teste: peca ao Claude para listar issues do repo
> Liste as issues abertas neste repositorio
```

### Exercicio 2: Configurar PostgreSQL Local
```bash
# 1. Suba um PostgreSQL (se nao tiver, use Docker)
docker run --name pg-mcp -e POSTGRES_PASSWORD=senha123 -p 5432:5432 -d postgres

# 2. Instale o MCP server
claude mcp add --transport stdio postgres \
  -- npx -y @bytebase/dbhub \
  --dsn "postgresql://postgres:senha123@localhost:5432/postgres"

# 3. Teste na sessao
claude
> Mostre todas as tabelas do banco de dados
> Crie uma tabela "treinamento" com colunas: id, nome, nivel, concluido
> Insira 3 registros de exemplo
> Mostre os registros da tabela treinamento
```

### Exercicio 3: Criar .mcp.json do Projeto
```bash
# 1. Crie o arquivo .mcp.json na raiz do projeto
# 2. Configure pelo menos 2 servers
# 3. Use variaveis de ambiente com defaults
# 4. Commite e verifique que funciona apos git pull
```

Crie o seguinte `.mcp.json`:

```json
{
  "mcpServers": {
    "github": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/"
    },
    "docs": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@anthropic/mcp-filesystem", "./docs", "./treinamentos"]
    }
  }
}
```

### Exercicio 4: Tool Search e Limites
```bash
# 1. Com multiplos servers instalados, monitore o contexto
claude
> /context

# 2. Verifique se tool search esta ativo
> Quais ferramentas MCP estao disponiveis?

# 3. Experimente ajustar o limite de output
# Em settings.json:
{
  "env": {
    "MAX_MCP_OUTPUT_TOKENS": "50000",
    "ENABLE_TOOL_SEARCH": "auto:5"
  }
}
```

### Exercicio 5: Resources com @ Mentions
```bash
# Com GitHub MCP autenticado:
> Analise a @github:issue://1 e sugira uma implementacao
> Revise a @github:pr://1 focando em boas praticas
```

### Checklist de Conclusao

- [ ] Instalar pelo menos um MCP server HTTP (GitHub ou Sentry)
- [ ] Instalar pelo menos um MCP server Stdio (PostgreSQL ou Filesystem)
- [ ] Autenticar via OAuth no browser
- [ ] Usar @ mentions para referenciar resources
- [ ] Criar `.mcp.json` no projeto
- [ ] Verificar `claude mcp list` com multiplos servers
- [ ] Testar tool search com `/context`
- [ ] Usar Claude para realizar operacoes via MCP (criar issue, consultar banco)

---

> **Proximo modulo**: [Modulo 10 - Subagentes](./10-subagentes.md) -- Crie assistentes especializados com contexto isolado e ferramentas restritas.
