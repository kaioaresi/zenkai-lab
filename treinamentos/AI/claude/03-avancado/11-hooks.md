# Modulo 11 - Hooks (Automacao Deterministica)

> Automatize acoes garantidas em pontos do ciclo de vida do Claude Code: formatacao, bloqueio, notificacao, auditoria e mais

---

## Objetivos de Aprendizado

Ao final deste modulo, voce sera capaz de:

- Entender a diferenca entre hooks (deterministicos) e CLAUDE.md (consultivo)
- Conhecer todos os eventos do ciclo de vida e quando disparam
- Criar hooks de todos os 4 tipos: command, http, prompt, agent
- Configurar input/output JSON e exit codes corretamente
- Implementar pelo menos 8 padroes praticos de hooks
- Fazer troubleshooting de hooks que nao funcionam

---

## 11.1 O que sao Hooks

Hooks sao **comandos shell que executam automaticamente** em pontos especificos do ciclo de vida do Claude Code. Eles sao:

- **Deterministicos**: SEMPRE executam quando o evento acontece (diferente de CLAUDE.md, que e consultivo)
- **Garantidos**: Nao dependem do Claude "lembrar" ou "decidir" executar
- **Programaticos**: Sao shell scripts, HTTP requests, ou prompts LLM
- **Controlaveis**: Podem permitir, bloquear, ou modificar operacoes

### CLAUDE.md vs Hooks: A Diferenca Crucial

| Aspecto | CLAUDE.md | Hooks |
|---------|-----------|-------|
| **Natureza** | Consultivo (Claude pode ignorar) | Deterministico (SEMPRE executa) |
| **Exemplo** | "Execute prettier apos editar" | Hook PostToolUse que roda prettier |
| **Confiabilidade** | ~90% (depende do contexto) | 100% (codigo, nao sugestao) |
| **Flexibilidade** | Alta (linguagem natural) | Baixa (eventos fixos) |
| **Caso de uso** | Guias, preferencias, estilo | Automacao critica, bloqueios, auditoria |

**Regra de ouro**: Se algo PRECISA acontecer sempre, use hooks. Se e uma preferencia, use CLAUDE.md.

### Exemplos da Diferenca

```
# CLAUDE.md (consultivo - pode ser ignorado)
"Sempre execute 'npm run lint' antes de commits"

# Hook (deterministico - SEMPRE executa)
PreToolUse: matcher "Bash(git commit*)" -> executa "npm run lint"
```

---

## 11.2 Todos os Eventos

Cada evento define **quando** o hook e disparado. Aqui esta a referencia completa:

### SessionStart

| Campo | Detalhe |
|-------|---------|
| **Quando** | Sessao inicia ou retoma |
| **Matchers** | `startup`, `resume`, `compact` |
| **Uso** | Injetar contexto, configurar ambiente, notificacao |

```json
{
  "SessionStart": [{
    "matcher": "startup",
    "hooks": [{"type": "command", "command": "echo 'Bem-vindo! Projeto: meu-app'"}]
  }, {
    "matcher": "compact",
    "hooks": [{"type": "command", "command": "echo 'LEMBRETE: Use bun, nao npm. Execute bun test antes de commits.'"}]
  }, {
    "matcher": "resume",
    "hooks": [{"type": "command", "command": "echo 'Sessao retomada. Ultimo commit: '$(git log --oneline -1)"}]
  }]
}
```

### UserPromptSubmit

| Campo | Detalhe |
|-------|---------|
| **Quando** | Cada vez que o usuario envia um prompt |
| **Matchers** | Sem matcher (dispara para todo prompt) |
| **Uso** | Logging, validacao de prompt, injecao de contexto |

```json
{
  "UserPromptSubmit": [{
    "matcher": "",
    "hooks": [{"type": "command", "command": "echo '{\"timestamp\": \"'$(date -Iseconds)'\"}' >> ~/.claude/prompt-log.jsonl"}]
  }]
}
```

### PreToolUse

| Campo | Detalhe |
|-------|---------|
| **Quando** | Antes de executar uma ferramenta (pode BLOQUEAR) |
| **Matchers** | Nome da ferramenta: `Edit`, `Write`, `Bash`, `Read`, etc. |
| **Uso** | Bloquear operacoes, validar parametros, aprovar/rejeitar |

Este e o evento mais poderoso. Exit code 2 **bloqueia** a operacao.

```json
{
  "PreToolUse": [{
    "matcher": "Edit|Write",
    "hooks": [{"type": "command", "command": ".claude/hooks/protect-files.sh"}]
  }, {
    "matcher": "Bash",
    "hooks": [{"type": "command", "command": ".claude/hooks/validate-command.sh"}]
  }]
}
```

### PermissionRequest

| Campo | Detalhe |
|-------|---------|
| **Quando** | Antes do prompt de permissao aparecer para o usuario |
| **Matchers** | Nome da ferramenta |
| **Uso** | Auto-aprovar, auto-rejeitar, logging |

### PostToolUse

| Campo | Detalhe |
|-------|---------|
| **Quando** | Apos uma ferramenta executar com SUCESSO |
| **Matchers** | Nome da ferramenta: `Edit`, `Write`, `Bash`, etc. |
| **Uso** | Auto-format, notificacao, logging, pos-processamento |

```json
{
  "PostToolUse": [{
    "matcher": "Edit|Write",
    "hooks": [{"type": "command", "command": ".claude/hooks/auto-format.sh"}]
  }]
}
```

### PostToolUseFailure

| Campo | Detalhe |
|-------|---------|
| **Quando** | Apos uma ferramenta FALHAR |
| **Matchers** | Nome da ferramenta |
| **Uso** | Logging de erros, notificacao, recuperacao |

### Notification

| Campo | Detalhe |
|-------|---------|
| **Quando** | Claude precisa da atencao do usuario |
| **Matchers** | `permission_prompt`, `idle_prompt` |
| **Uso** | Notificacao de sistema (som, popup, push) |

```json
{
  "Notification": [{
    "matcher": "",
    "hooks": [{"type": "command", "command": "notify-send 'Claude Code' 'Precisa da sua atencao!'"}]
  }]
}
```

### SubagentStart

| Campo | Detalhe |
|-------|---------|
| **Quando** | Um subagente inicia |
| **Matchers** | Nome do agente |
| **Uso** | Logging, configuracao, notificacao |

### SubagentStop

| Campo | Detalhe |
|-------|---------|
| **Quando** | Um subagente termina |
| **Matchers** | Nome do agente |
| **Uso** | Logging, pos-processamento |

### Stop

| Campo | Detalhe |
|-------|---------|
| **Quando** | Claude termina de responder (fim do turno) |
| **Matchers** | Sem matcher |
| **Uso** | Pos-processamento, notificacao |

### TeammateIdle

| Campo | Detalhe |
|-------|---------|
| **Quando** | Um teammate de agent team fica ocioso |
| **Matchers** | Sem matcher |
| **Uso** | Monitoramento de agent teams |

### TaskCompleted

| Campo | Detalhe |
|-------|---------|
| **Quando** | Uma tarefa de agent team e concluida |
| **Matchers** | Sem matcher |
| **Uso** | Notificacao, pos-processamento |

### ConfigChange

| Campo | Detalhe |
|-------|---------|
| **Quando** | Arquivo de configuracao muda |
| **Matchers** | `user_settings`, `project_settings`, `skills`, `agents`, `rules` |
| **Uso** | Recarregar configuracao, notificacao |

### WorktreeCreate

| Campo | Detalhe |
|-------|---------|
| **Quando** | Uma worktree e criada |
| **Matchers** | Sem matcher |
| **Uso** | Setup da worktree (npm install, etc.), notificacao |

### WorktreeRemove

| Campo | Detalhe |
|-------|---------|
| **Quando** | Uma worktree e removida |
| **Matchers** | Sem matcher |
| **Uso** | Cleanup, notificacao |

### PreCompact

| Campo | Detalhe |
|-------|---------|
| **Quando** | Antes da compactacao do contexto |
| **Matchers** | Sem matcher |
| **Uso** | Salvar informacoes criticas antes da compactacao |

### SessionEnd

| Campo | Detalhe |
|-------|---------|
| **Quando** | Sessao encerra |
| **Matchers** | `clear`, `logout`, `exit` |
| **Uso** | Cleanup, logging final, notificacao |

---

## 11.3 Input JSON

Quando um hook e executado, ele recebe um JSON via **stdin** com informacoes sobre o evento:

```json
{
  "session_id": "sess_abc123",
  "cwd": "/home/aresi/projetos/zenkai-lab",
  "hook_event_name": "PreToolUse",
  "tool_name": "Edit",
  "tool_input": {
    "file_path": "/home/aresi/projetos/zenkai-lab/src/auth.ts",
    "old_string": "const password = req.body.password",
    "new_string": "const password = sanitize(req.body.password)"
  }
}
```

### Campos Disponiveis por Evento

| Campo | Tipo | Eventos |
|-------|------|---------|
| `session_id` | string | Todos |
| `cwd` | string | Todos |
| `hook_event_name` | string | Todos |
| `tool_name` | string | PreToolUse, PostToolUse, PostToolUseFailure, PermissionRequest |
| `tool_input` | object | PreToolUse, PostToolUse, PostToolUseFailure |
| `tool_output` | string | PostToolUse, PostToolUseFailure |
| `notification_type` | string | Notification |
| `agent_name` | string | SubagentStart, SubagentStop |
| `config_type` | string | ConfigChange |
| `prompt_text` | string | UserPromptSubmit |

### Acessar Campos no Script

```bash
#!/bin/bash
# Leitura do JSON via stdin
INPUT=$(cat)

# Extrair campos com jq
SESSION_ID=$(echo "$INPUT" | jq -r '.session_id')
TOOL_NAME=$(echo "$INPUT" | jq -r '.tool_name // empty')
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')
CWD=$(echo "$INPUT" | jq -r '.cwd')

echo "Sessao: $SESSION_ID, Ferramenta: $TOOL_NAME, Arquivo: $FILE_PATH" >&2
```

---

## 11.4 Exit Codes

O exit code do hook determina o que acontece depois:

| Exit Code | Significado | Comportamento |
|-----------|-------------|---------------|
| **0** | Sucesso/Permitir | Operacao prossegue normalmente |
| **2** | Negar/Bloquear | Operacao e BLOQUEADA. Mensagem do stderr e mostrada ao Claude |
| **Qualquer outro** | Erro | Operacao prossegue, erro e logado |

### Exemplo: Exit Code 0 (Permitir)

```bash
#!/bin/bash
# Hook que loga mas permite a operacao
INPUT=$(cat)
echo "$INPUT" >> ~/.claude/audit.log
exit 0  # Operacao prossegue
```

### Exemplo: Exit Code 2 (Bloquear)

```bash
#!/bin/bash
# Hook que bloqueia edicao de .env
INPUT=$(cat)
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')

if [[ "$FILE_PATH" == *".env"* ]]; then
    echo "BLOQUEADO: Nao e permitido editar arquivos .env" >&2
    exit 2  # Operacao BLOQUEADA
fi

exit 0  # Todas as outras operacoes permitidas
```

### Exemplo: Exit Code Diferente de 0 e 2 (Erro)

```bash
#!/bin/bash
# Hook que tenta algo que pode falhar
INPUT=$(cat)
# Se o jq nao estiver instalado, exit code 127
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')
# Operacao prossegue mesmo se o jq falhar
```

---

## 11.5 Stdout JSON Estruturado

Hooks podem retornar JSON estruturado via stdout para modificar o comportamento:

```json
{
  "hookSpecificOutput": {
    "message": "Mensagem para o Claude",
    "data": {
      "key": "value"
    }
  }
}
```

### Exemplo: Injetar Contexto via Stdout

```bash
#!/bin/bash
# Hook que injeta contexto adicional na sessao
cat << 'EOF'
{
  "hookSpecificOutput": {
    "message": "LEMBRETE: Este projeto usa TypeScript strict mode. Sempre use tipos explicitos."
  }
}
EOF
exit 0
```

### Exemplo: Retornar Dados Estruturados

```bash
#!/bin/bash
# Hook PostToolUse que retorna metricas
INPUT=$(cat)
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')

if [[ -n "$FILE_PATH" && -f "$FILE_PATH" ]]; then
    LINES=$(wc -l < "$FILE_PATH")
    SIZE=$(stat --format="%s" "$FILE_PATH" 2>/dev/null || stat -f%z "$FILE_PATH")
    cat << EOF
{
  "hookSpecificOutput": {
    "message": "Arquivo $FILE_PATH: $LINES linhas, $SIZE bytes"
  }
}
EOF
fi
exit 0
```

---

## 11.6 Tipos de Hooks

### 1. Command (Mais Comum)

Executa um comando shell. Recebe input via stdin, retorna resultado via stdout/stderr e exit code.

```json
{
  "type": "command",
  "command": ".claude/hooks/meu-hook.sh"
}
```

Exemplos de comandos:

```json
// Comando simples
{"type": "command", "command": "notify-send 'Claude' 'Tarefa concluida!'"}

// Script com caminho
{"type": "command", "command": ".claude/hooks/protect-files.sh"}

// Comando com pipe
{"type": "command", "command": "jq -r '.tool_input.file_path' | xargs npx prettier --write"}

// Comando inline complexo
{"type": "command", "command": "bash -c 'INPUT=$(cat); FILE=$(echo $INPUT | jq -r .tool_input.file_path); echo \"Editado: $FILE\" >> ~/audit.log'"}
```

### 2. HTTP (Webhook Remoto)

Envia uma HTTP request para um endpoint remoto. O corpo da request e o input JSON do hook.

```json
{
  "type": "http",
  "url": "https://hooks.meu-servico.com/claude-hook",
  "method": "POST",
  "headers": {
    "Authorization": "Bearer meu-token",
    "Content-Type": "application/json"
  }
}
```

A resposta HTTP determina o comportamento:
- **200**: Operacao prossegue (equivale exit code 0)
- **403**: Operacao bloqueada (equivale exit code 2)
- **5xx**: Erro, operacao prossegue

### 3. Prompt (Julgamento via LLM)

Usa um modelo de linguagem para tomar a decisao. O prompt recebe o contexto do evento e deve retornar uma decisao.

```json
{
  "type": "prompt",
  "prompt": "Analise esta operacao e decida se e segura. Retorne 'ALLOW' ou 'DENY: motivo'.",
  "model": "haiku"
}
```

O modelo recebe:
- O prompt definido
- O input JSON do evento
- Deve retornar `ALLOW` para permitir ou `DENY: motivo` para bloquear

### 4. Agent (Com Acesso a Ferramentas)

Tipo mais poderoso. Spawna um agente completo com acesso a ferramentas para tomar a decisao.

```json
{
  "type": "agent",
  "prompt": "Verifique se as mudancas neste arquivo seguem as convencoes do projeto.",
  "model": "sonnet",
  "tools": ["Read", "Grep", "Glob"]
}
```

O agent hook pode:
- Ler outros arquivos para verificar convencoes
- Executar comandos para validar
- Tomar decisoes complexas baseadas em contexto amplo

> **Aviso**: Agent hooks sao os mais custosos em tokens. Use somente quando a decisao requer analise complexa.

---

## 11.7 Configuracao

Hooks podem ser configurados em multiplos locais:

### settings.json do Usuario (~/.claude/settings.json)

```json
{
  "hooks": {
    "Notification": [{
      "matcher": "",
      "hooks": [{
        "type": "command",
        "command": "notify-send 'Claude Code' 'Precisa da sua atencao!'"
      }]
    }]
  }
}
```

### settings.json do Projeto (.claude/settings.json)

```json
{
  "hooks": {
    "PostToolUse": [{
      "matcher": "Edit|Write",
      "hooks": [{
        "type": "command",
        "command": ".claude/hooks/auto-format.sh"
      }]
    }],
    "PreToolUse": [{
      "matcher": "Edit|Write",
      "hooks": [{
        "type": "command",
        "command": ".claude/hooks/protect-files.sh"
      }]
    }]
  }
}
```

### No Frontmatter de Skills/Agentes

```yaml
---
name: minha-skill
hooks:
  PreToolUse:
    - matcher: "Bash"
      hooks:
        - type: command
          command: ".claude/hooks/validate-bash.sh"
  PostToolUse:
    - matcher: "Edit"
      hooks:
        - type: command
          command: ".claude/hooks/auto-lint.sh"
---
```

### Plugins

Plugins podem fornecer hooks que sao carregados automaticamente quando o plugin esta ativo.

### Prioridade

Quando multiplos hooks estao configurados para o mesmo evento:

```
Managed (empresa) > Plugin > Projeto > Usuario > Skill/Agente
```

Todos os hooks sao executados em sequencia. Se qualquer um retornar exit code 2, a operacao e bloqueada.

---

## 11.8 Exemplos Praticos Completos

### Exemplo 1: Notificacao quando Claude Precisa de Input

**Linux (notify-send):**

```json
{
  "hooks": {
    "Notification": [{
      "matcher": "",
      "hooks": [{
        "type": "command",
        "command": "notify-send -u critical 'Claude Code' 'Precisa da sua atencao!' && paplay /usr/share/sounds/freedesktop/stereo/message-new-instant.oga 2>/dev/null || true"
      }]
    }]
  }
}
```

**macOS (osascript):**

```json
{
  "hooks": {
    "Notification": [{
      "matcher": "",
      "hooks": [{
        "type": "command",
        "command": "osascript -e 'display notification \"Precisa da sua atencao!\" with title \"Claude Code\" sound name \"Ping\"'"
      }]
    }]
  }
}
```

**Windows (PowerShell):**

```json
{
  "hooks": {
    "Notification": [{
      "matcher": "",
      "hooks": [{
        "type": "command",
        "command": "powershell -Command \"[System.Reflection.Assembly]::LoadWithPartialName('System.Windows.Forms'); [System.Windows.Forms.MessageBox]::Show('Precisa da sua atencao!', 'Claude Code')\""
      }]
    }]
  }
}
```

### Exemplo 2: Auto-format com Prettier apos Edicoes

```bash
#!/bin/bash
# .claude/hooks/auto-format.sh
# Hook: PostToolUse, matcher: "Edit|Write"

INPUT=$(cat)
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')

# Verificar se o arquivo existe e tem extensao suportada
if [[ -z "$FILE_PATH" || ! -f "$FILE_PATH" ]]; then
    exit 0
fi

# Extensoes que o Prettier formata
case "$FILE_PATH" in
    *.ts|*.tsx|*.js|*.jsx|*.json|*.css|*.scss|*.html|*.md|*.yaml|*.yml)
        npx prettier --write "$FILE_PATH" 2>/dev/null
        if [[ $? -eq 0 ]]; then
            echo '{"hookSpecificOutput": {"message": "Arquivo formatado com Prettier"}}'
        fi
        ;;
esac

exit 0
```

Configuracao:

```json
{
  "hooks": {
    "PostToolUse": [{
      "matcher": "Edit|Write",
      "hooks": [{
        "type": "command",
        "command": ".claude/hooks/auto-format.sh"
      }]
    }]
  }
}
```

### Exemplo 3: Bloquear Edicao de Arquivos Protegidos

```bash
#!/bin/bash
# .claude/hooks/protect-files.sh
# Hook: PreToolUse, matcher: "Edit|Write"

INPUT=$(cat)
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')

if [[ -z "$FILE_PATH" ]]; then
    exit 0
fi

# Lista de patterns protegidos
PROTECTED_PATTERNS=(
    ".env"
    ".env.local"
    ".env.production"
    "package-lock.json"
    "yarn.lock"
    "pnpm-lock.yaml"
    "bun.lockb"
    ".git/"
    "node_modules/"
    "dist/"
    "build/"
    ".claude/settings.json"
)

for pattern in "${PROTECTED_PATTERNS[@]}"; do
    if [[ "$FILE_PATH" == *"$pattern"* ]]; then
        echo "BLOQUEADO: O arquivo '$FILE_PATH' esta na lista de protecao (pattern: $pattern). Edicao nao permitida." >&2
        exit 2
    fi
done

exit 0
```

Configuracao:

```json
{
  "hooks": {
    "PreToolUse": [{
      "matcher": "Edit|Write",
      "hooks": [{
        "type": "command",
        "command": ".claude/hooks/protect-files.sh"
      }]
    }]
  }
}
```

### Exemplo 4: Re-injetar Contexto apos Compactacao

Quando o Claude compacta o contexto (automaticamente ou via `/compact`), informacoes criticas podem ser perdidas. Este hook garante que informacoes essenciais sejam re-injetadas:

```bash
#!/bin/bash
# .claude/hooks/reinject-context.sh
# Hook: SessionStart, matcher: "compact"

cat << 'EOF'
{
  "hookSpecificOutput": {
    "message": "INSTRUCOES CRITICAS (re-injetadas apos compactacao):\n\n1. Use Bun, NUNCA npm (bun install, bun run, bun test)\n2. TypeScript strict mode - SEMPRE use tipos explicitos\n3. Testes obrigatorios antes de qualquer commit: bun test\n4. Branch naming: feature/<nome>, bugfix/<nome>, hotfix/<nome>\n5. Commits seguem Conventional Commits: feat:, fix:, chore:, docs:\n6. NUNCA edite arquivos .env diretamente\n7. API responses SEMPRE usam o formato {data, error, meta}"
  }
}
EOF
exit 0
```

Configuracao:

```json
{
  "hooks": {
    "SessionStart": [{
      "matcher": "compact",
      "hooks": [{
        "type": "command",
        "command": ".claude/hooks/reinject-context.sh"
      }]
    }]
  }
}
```

### Exemplo 5: Audit Log de Todas as Mudancas

```bash
#!/bin/bash
# .claude/hooks/audit-log.sh
# Hook: PostToolUse, matcher: "Edit|Write|Bash"

INPUT=$(cat)

SESSION_ID=$(echo "$INPUT" | jq -r '.session_id')
TOOL_NAME=$(echo "$INPUT" | jq -r '.tool_name')
CWD=$(echo "$INPUT" | jq -r '.cwd')
TIMESTAMP=$(date -Iseconds)

# Extrair detalhes dependendo da ferramenta
case "$TOOL_NAME" in
    Edit|Write)
        FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // "unknown"')
        DETAIL="file=$FILE_PATH"
        ;;
    Bash)
        COMMAND=$(echo "$INPUT" | jq -r '.tool_input.command // "unknown"')
        DETAIL="command=$COMMAND"
        ;;
    *)
        DETAIL="no details"
        ;;
esac

# Escrever no log
LOG_DIR="${HOME}/.claude/audit-logs"
mkdir -p "$LOG_DIR"
LOG_FILE="${LOG_DIR}/$(date +%Y-%m-%d).jsonl"

echo "{\"timestamp\":\"$TIMESTAMP\",\"session\":\"$SESSION_ID\",\"tool\":\"$TOOL_NAME\",\"detail\":\"$DETAIL\",\"cwd\":\"$CWD\"}" >> "$LOG_FILE"

exit 0
```

Configuracao:

```json
{
  "hooks": {
    "PostToolUse": [{
      "matcher": "Edit|Write|Bash",
      "hooks": [{
        "type": "command",
        "command": ".claude/hooks/audit-log.sh"
      }]
    }]
  }
}
```

### Exemplo 6: Validar Queries SQL (Somente SELECT)

```bash
#!/bin/bash
# .claude/hooks/validate-sql.sh
# Hook: PreToolUse, matcher: "Bash"

INPUT=$(cat)
COMMAND=$(echo "$INPUT" | jq -r '.tool_input.command // empty')

# Verificar se e um comando de banco de dados
if echo "$COMMAND" | grep -qi "psql\|mysql\|sqlite3\|pg_dump\|mongosh"; then
    # Extrair a query SQL do comando
    QUERY=$(echo "$COMMAND" | grep -oiP "(?<=-c\s['\"])[^'\"]+|(?<=<<<\s['\"])[^'\"]+")

    if [[ -n "$QUERY" ]]; then
        # Verificar se contem operacoes destrutivas
        QUERY_UPPER=$(echo "$QUERY" | tr '[:lower:]' '[:upper:]')

        if echo "$QUERY_UPPER" | grep -qE "^\s*(INSERT|UPDATE|DELETE|DROP|ALTER|TRUNCATE|CREATE|GRANT|REVOKE)"; then
            echo "BLOQUEADO: Somente queries SELECT sao permitidas. Operacao detectada: $(echo "$QUERY_UPPER" | grep -oE '^\s*(INSERT|UPDATE|DELETE|DROP|ALTER|TRUNCATE|CREATE|GRANT|REVOKE)' | head -1 | xargs)" >&2
            exit 2
        fi
    fi
fi

exit 0
```

Configuracao:

```json
{
  "hooks": {
    "PreToolUse": [{
      "matcher": "Bash",
      "hooks": [{
        "type": "command",
        "command": ".claude/hooks/validate-sql.sh"
      }]
    }]
  }
}
```

### Exemplo 7: Webhook HTTP para Notificacoes Externas

```json
{
  "hooks": {
    "Stop": [{
      "matcher": "",
      "hooks": [{
        "type": "http",
        "url": "https://hooks.slack.com/services/T00000000/B00000000/XXXXXXXXXXXXXXXXXXXXXXXX",
        "method": "POST",
        "headers": {
          "Content-Type": "application/json"
        }
      }]
    }]
  }
}
```

Para transformar o input antes de enviar ao webhook, use um command hook que faz curl:

```bash
#!/bin/bash
# .claude/hooks/slack-notify.sh
# Hook: Stop

INPUT=$(cat)
SESSION_ID=$(echo "$INPUT" | jq -r '.session_id')

curl -s -X POST "https://hooks.slack.com/services/T00000000/B00000000/XXXXX" \
  -H "Content-Type: application/json" \
  -d "{
    \"text\": \"Claude Code terminou uma tarefa na sessao $SESSION_ID\",
    \"channel\": \"#dev-notifications\"
  }" > /dev/null 2>&1

exit 0
```

### Exemplo 8: Hook de Prompt (Julgamento LLM)

```json
{
  "hooks": {
    "PreToolUse": [{
      "matcher": "Edit",
      "hooks": [{
        "type": "prompt",
        "prompt": "Analise esta edicao de arquivo. Considere:\n1. A mudanca e segura? (nao remove codigo importante)\n2. A mudanca segue boas praticas?\n3. A mudanca pode introduzir bugs?\n\nSe tudo estiver OK, retorne 'ALLOW'.\nSe houver risco, retorne 'DENY: <motivo detalhado>'.",
        "model": "haiku"
      }]
    }]
  }
}
```

### Exemplo Bonus: Auto-install Dependencias em Worktrees

```bash
#!/bin/bash
# .claude/hooks/worktree-setup.sh
# Hook: WorktreeCreate

INPUT=$(cat)
CWD=$(echo "$INPUT" | jq -r '.cwd')

# Instalar dependencias na nova worktree
if [[ -f "$CWD/package.json" ]]; then
    cd "$CWD"
    if [[ -f "bun.lockb" ]]; then
        bun install 2>/dev/null
    elif [[ -f "pnpm-lock.yaml" ]]; then
        pnpm install 2>/dev/null
    elif [[ -f "yarn.lock" ]]; then
        yarn install 2>/dev/null
    else
        npm install 2>/dev/null
    fi
    echo '{"hookSpecificOutput": {"message": "Dependencias instaladas na worktree"}}'
fi

exit 0
```

Configuracao:

```json
{
  "hooks": {
    "WorktreeCreate": [{
      "matcher": "",
      "hooks": [{
        "type": "command",
        "command": ".claude/hooks/worktree-setup.sh"
      }]
    }]
  }
}
```

---

## 11.9 Configuracao Completa de Referencia

Aqui esta um `settings.json` completo com hooks para um projeto real:

```json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "startup",
        "hooks": [{
          "type": "command",
          "command": "echo '{\"hookSpecificOutput\":{\"message\":\"Projeto: meu-app | Branch: '$(git branch --show-current)' | Node: '$(node -v)'\"}}'"
        }]
      },
      {
        "matcher": "compact",
        "hooks": [{
          "type": "command",
          "command": ".claude/hooks/reinject-context.sh"
        }]
      }
    ],
    "PreToolUse": [
      {
        "matcher": "Edit|Write",
        "hooks": [{
          "type": "command",
          "command": ".claude/hooks/protect-files.sh"
        }]
      },
      {
        "matcher": "Bash",
        "hooks": [{
          "type": "command",
          "command": ".claude/hooks/validate-sql.sh"
        }]
      }
    ],
    "PostToolUse": [
      {
        "matcher": "Edit|Write",
        "hooks": [
          {
            "type": "command",
            "command": ".claude/hooks/auto-format.sh"
          },
          {
            "type": "command",
            "command": ".claude/hooks/audit-log.sh"
          }
        ]
      },
      {
        "matcher": "Bash",
        "hooks": [{
          "type": "command",
          "command": ".claude/hooks/audit-log.sh"
        }]
      }
    ],
    "Notification": [
      {
        "matcher": "",
        "hooks": [{
          "type": "command",
          "command": "notify-send -u critical 'Claude Code' 'Precisa da sua atencao!'"
        }]
      }
    ],
    "Stop": [
      {
        "matcher": "",
        "hooks": [{
          "type": "command",
          "command": ".claude/hooks/slack-notify.sh"
        }]
      }
    ],
    "WorktreeCreate": [
      {
        "matcher": "",
        "hooks": [{
          "type": "command",
          "command": ".claude/hooks/worktree-setup.sh"
        }]
      }
    ]
  }
}
```

---

## 11.10 Troubleshooting

### Hook nao Dispara

| Verificacao | Solucao |
|-------------|---------|
| Matcher esta correto? | `Edit\|Write` (pipe como OR), nao `Edit, Write` |
| Arquivo existe? | `ls -la .claude/hooks/meu-hook.sh` |
| Permissao de execucao? | `chmod +x .claude/hooks/meu-hook.sh` |
| JSON valido no settings? | `jq . .claude/settings.json` |
| Evento correto? | PreToolUse (antes) vs PostToolUse (depois) |
| Escopo correto? | Projeto vs usuario vs managed |

```bash
# Verificar sintaxe do settings.json
jq . .claude/settings.json

# Verificar permissoes dos scripts
ls -la .claude/hooks/

# Testar script manualmente
echo '{"tool_name":"Edit","tool_input":{"file_path":"test.ts"}}' | .claude/hooks/protect-files.sh
echo "Exit code: $?"
```

### Erro de JSON no Output

```bash
# Problema: hook retorna JSON invalido
# Solucao: valide o output do hook

# Testar output do hook
echo '{"tool_name":"Edit","tool_input":{"file_path":"test.ts"}}' | .claude/hooks/meu-hook.sh | jq .

# Se jq falhar, o JSON esta invalido
```

### Loops Infinitos

Se um hook PostToolUse de Edit dispara uma edicao (por exemplo, auto-format que modifica o arquivo), isso pode criar um loop.

**Prevencao:**

```bash
#!/bin/bash
# Anti-loop: usar lock file
LOCK_FILE="/tmp/claude-hook-format-$(echo "$FILE_PATH" | md5sum | cut -d' ' -f1).lock"

if [[ -f "$LOCK_FILE" ]]; then
    # Ja estamos formatando este arquivo, sair
    exit 0
fi

touch "$LOCK_FILE"
npx prettier --write "$FILE_PATH"
rm -f "$LOCK_FILE"
exit 0
```

### Hook Lento

Hooks lentos atrasam toda a operacao do Claude Code.

```bash
# Problema: hook demora muito
# Solucao: rodar em background (para hooks que nao precisam bloquear)

#!/bin/bash
INPUT=$(cat)
# Processar em background e retornar imediatamente
(
    # Operacao lenta aqui
    echo "$INPUT" | process-slowly >> ~/.claude/slow-log.jsonl
) &
exit 0
```

### Debug de Hooks

```bash
# Habilitar debug verbose
export CLAUDE_HOOK_DEBUG=1
claude

# Verificar via /hooks na sessao
> /hooks
# Lista todos os hooks configurados e seus status
```

---

## Lab 11 - Pratica com Hooks

### Exercicio 1: Hook de Notificacao

```bash
# 1. Edite ~/.claude/settings.json
# 2. Adicione hook de Notification
{
  "hooks": {
    "Notification": [{
      "matcher": "",
      "hooks": [{
        "type": "command",
        "command": "notify-send -u critical 'Claude Code' 'Precisa da sua atencao!'"
      }]
    }]
  }
}

# 3. Inicie uma sessao e peca algo que requer permissao
claude
> Crie um novo arquivo chamado test.txt com "hello world"
# A notificacao deve aparecer quando Claude pedir permissao
```

### Exercicio 2: Auto-format com Prettier

```bash
# 1. Certifique-se de ter Prettier instalado
npm install -D prettier

# 2. Crie o script .claude/hooks/auto-format.sh (Exemplo 2 acima)
mkdir -p .claude/hooks
# (crie o script)
chmod +x .claude/hooks/auto-format.sh

# 3. Configure em .claude/settings.json
# 4. Edite um arquivo .ts e verifique que Prettier formata automaticamente
```

### Exercicio 3: Proteger Arquivos Sensiveis

```bash
# 1. Crie .claude/hooks/protect-files.sh (Exemplo 3 acima)
chmod +x .claude/hooks/protect-files.sh

# 2. Configure PreToolUse para Edit|Write
# 3. Tente editar o .env
claude
> Adicione DATABASE_URL=postgres://localhost/mydb ao arquivo .env
# Deve ser BLOQUEADO pelo hook
```

### Exercicio 4: Re-injetar Contexto pos Compactacao

```bash
# 1. Crie .claude/hooks/reinject-context.sh (Exemplo 4 acima)
chmod +x .claude/hooks/reinject-context.sh

# 2. Configure SessionStart com matcher "compact"
# 3. Em uma sessao longa, use /compact
# 4. Verifique que as instrucoes foram re-injetadas
```

### Exercicio 5: Audit Log

```bash
# 1. Crie .claude/hooks/audit-log.sh (Exemplo 5 acima)
chmod +x .claude/hooks/audit-log.sh

# 2. Configure PostToolUse para Edit|Write|Bash
# 3. Trabalhe normalmente em uma sessao
# 4. Verifique o log
cat ~/.claude/audit-logs/$(date +%Y-%m-%d).jsonl | jq .
```

### Exercicio 6: Validar Queries SQL

```bash
# 1. Crie .claude/hooks/validate-sql.sh (Exemplo 6 acima)
chmod +x .claude/hooks/validate-sql.sh

# 2. Configure PreToolUse para Bash
# 3. Tente executar uma query destrutiva
claude
> Execute: psql -c "DROP TABLE users"
# Deve ser BLOQUEADO

> Execute: psql -c "SELECT * FROM users LIMIT 10"
# Deve ser PERMITIDO
```

### Exercicio 7: Webhook Slack

```bash
# 1. Se tiver um workspace Slack com webhook configurado
# 2. Crie .claude/hooks/slack-notify.sh (Exemplo 7 acima)
# 3. Configure Stop para notificar
# 4. Trabalhe em uma sessao e veja a notificacao no Slack
```

### Exercicio 8: Hook de Prompt (LLM)

```json
// Configure em .claude/settings.json
{
  "hooks": {
    "PreToolUse": [{
      "matcher": "Edit",
      "hooks": [{
        "type": "prompt",
        "prompt": "Analise se esta edicao e segura. Retorne ALLOW ou DENY: motivo.",
        "model": "haiku"
      }]
    }]
  }
}

// Teste editando um arquivo e observe o julgamento do LLM
```

### Checklist de Conclusao

- [ ] Configurar hook de notificacao (Notification)
- [ ] Criar script de auto-format (PostToolUse para Edit|Write)
- [ ] Criar script de protecao de arquivos (PreToolUse para Edit|Write)
- [ ] Configurar re-injecao de contexto (SessionStart para compact)
- [ ] Implementar audit log (PostToolUse para Edit|Write|Bash)
- [ ] Validar queries SQL (PreToolUse para Bash)
- [ ] Testar bloqueio (exit code 2) e permissao (exit code 0)
- [ ] Verificar hooks com /hooks na sessao
- [ ] Testar manualmente os scripts com echo + pipe

---

> **Proximo modulo**: [Modulo 12 - Git Worktrees e Trabalho Paralelo](./12-worktrees.md) -- Trabalhe em multiplas features simultaneamente com isolamento completo.
