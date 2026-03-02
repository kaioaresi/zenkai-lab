# Modulo 07 - Comandos Slash e CLI Avancado

> Referencia completa de todos os comandos slash e flags CLI. De usuario casual a power user.

---

## Indice

1. [Comandos Slash - Visao Geral](#71-comandos-slash---visao-geral)
2. [Comandos de Sessao](#72-comandos-de-sessao)
3. [Comandos de Configuracao](#73-comandos-de-configuracao)
4. [Comandos de Codigo e Ferramentas](#74-comandos-de-codigo-e-ferramentas)
5. [Comandos de Integracao](#75-comandos-de-integracao)
6. [Comandos Avancados](#76-comandos-avancados)
7. [CLI Flags - Referencia Completa](#77-cli-flags---referencia-completa)
8. [Flags de Sessao](#78-flags-de-sessao)
9. [Flags de Modo Nao-Interativo](#79-flags-de-modo-nao-interativo)
10. [Flags de Modelo](#710-flags-de-modelo)
11. [Flags de Permissao](#711-flags-de-permissao)
12. [Flags de System Prompt](#712-flags-de-system-prompt)
13. [Flags de Paralelismo e Diretorios](#713-flags-de-paralelismo-e-diretorios)
14. [Flags Avancadas](#714-flags-avancadas)
15. [Subcomandos CLI](#715-subcomandos-cli)
16. [Modo Nao-Interativo Detalhado](#716-modo-nao-interativo-detalhado)
17. [Pipe de Conteudo como Contexto](#717-pipe-de-conteudo-como-contexto)
18. [Batch Processing](#718-batch-processing)
19. [Lab Pratico](#719-lab-pratico)

---

## 7.1 Comandos Slash - Visao Geral

Comandos slash sao atalhos que voce digita dentro de uma sessao interativa do Claude Code. Eles comecam com `/` e executam acoes especificas sem precisar descrever o que voce quer em linguagem natural.

```
claude
> /help          ← Comando slash (acao direta)
> /cost          ← Outro comando slash
> analise este arquivo  ← Prompt normal (linguagem natural)
```

### Lista completa por categoria

| Categoria | Comandos |
|-----------|----------|
| Sessao | `/clear`, `/compact`, `/cost`, `/context`, `/rename`, `/resume`, `/rewind` |
| Configuracao | `/model`, `/config`, `/statusline`, `/fast`, `/permissions`, `/memory` |
| Codigo | `/init`, `/add-dir`, `/chat`, `/agents`, `/plugins`, `/hooks` |
| Integracao | `/mcp`, `/sandbox`, `/desktop`, `/ide`, `/browser` |
| Avancado | `/help`, `/skills`, `/debug`, `/simplify`, `/batch` |

---

## 7.2 Comandos de Sessao

### /clear

**Limpa o historico da sessao completamente** - como comecar uma sessao nova sem sair.

```
/clear
```

**Quando usar:**
- Trocar de tarefa (evitar context rot)
- Claude esta confuso ou em loop
- Voce quer comecar do zero sem perder configs de sessao

**O que acontece:**
- Historico de mensagens e apagado
- CLAUDE.md e recarregado
- Hooks de SessionStart (matcher `clear`) sao disparados
- Permissoes de sessao sao resetadas

### /compact

**Comprime o historico** para liberar espaco na janela de contexto. Claude resume a conversa ate agora em um resumo conciso.

```
/compact
```

Voce tambem pode dar instrucoes de como comprimir:

```
/compact foque nas decisoes de arquitetura e ignore os comandos de debug
```

**Quando usar:**
- Contexto esta acima de 60-70%
- Sessao longa onde voce quer continuar sem perder contexto
- Antes de uma tarefa complexa que precisa de espaco

**O que acontece:**
- Claude resume toda a conversa em algumas linhas
- O resumo substitui o historico completo
- Voce mantem o contexto essencial com muito menos tokens
- Hooks de SessionStart (matcher `compact`) sao disparados

**Antes e depois:**
```
Antes: /context → 78% (156,000/200,000 tokens)
/compact
Depois: /context → 12% (24,000/200,000 tokens)
```

### /cost

**Mostra o custo da sessao atual** em tokens e dolares.

```
/cost
```

**Saida:**
```
Session cost:
  Input tokens:  45,230 ($0.135)
  Output tokens: 12,840 ($0.192)
  Thinking tokens: 8,500 ($0.127)
  Total: $0.454
```

### /context

**Mostra o uso da janela de contexto** como percentual e absoluto.

```
/context
```

**Saida:**
```
Context usage: 34% (68,000 / 200,000 tokens)

Breakdown:
  System prompt + CLAUDE.md: 2,400 tokens (1.2%)
  Conversation history: 52,100 tokens (26.1%)
  Tool results: 13,500 tokens (6.8%)
```

### /rename

**Renomeia a sessao atual** para facilitar encontra-la depois.

```
/rename auth-feature-implementation
/rename debug-payment-webhook
/rename refactor-user-module
```

### /resume

**Retoma uma sessao anterior.** Abre uma lista de sessoes passadas para escolher.

```
/resume
```

**Saida:**
```
Recent sessions:
  1. auth-feature-implementation (2h ago)
  2. debug-payment-webhook (1d ago)
  3. refactor-user-module (3d ago)
  4. Unnamed session (5d ago)

Select session (1-4):
```

### /rewind

**Volta a conversa a um ponto anterior**, desfazendo as ultimas interacoes.

```
/rewind
```

**Quando usar:**
- Claude fez algo errado e voce quer voltar antes daquele ponto
- Voce quer tentar uma abordagem diferente
- Muitas edicoes incorretas que voce quer desfazer

**O que acontece:**
- Mostra os checkpoints disponiveis
- Voce escolhe ate onde voltar
- As mensagens e acoes apos aquele ponto sao removidas
- Os arquivos NAO sao revertidos automaticamente (use `git checkout` se necessario)

---

## 7.3 Comandos de Configuracao

### /model

**Ve ou troca o modelo atual.**

```
/model              # Ve o modelo atual
/model sonnet       # Troca para Sonnet
/model opus         # Troca para Opus
/model haiku        # Troca para Haiku
```

**Quando trocar:**
- `opus`: Tarefas complexas (arquitetura, debugging profundo, algoritmos)
- `sonnet`: Uso geral (padrao recomendado, equilibrio custo/qualidade)
- `haiku`: Tarefas simples e rapidas (explicacoes, formatacao, queries simples)

### /config

**Abre configuracoes interativas** para ajustar o comportamento do Claude.

```
/config
```

Opcoes:
- Modelo padrao
- Extended thinking (on/off)
- Max thinking tokens
- Auto memory (on/off)
- Outras preferencias

### /statusline

**Configura a barra de status** que aparece na parte inferior do terminal.

```
/statusline
```

Variaveis disponiveis:
```
${contextPercent}   → Uso de contexto (ex: "34%")
${totalCost}        → Custo total da sessao (ex: "$0.45")
${gitBranch}        → Branch atual do git (ex: "main")
${model}            → Modelo em uso (ex: "sonnet")
${sessionName}      → Nome da sessao
```

**Exemplo de configuracao:**
```
/statusline ${model} | Context: ${contextPercent} | Cost: ${totalCost} | ${gitBranch}
```

**Resultado na barra de status:**
```
sonnet | Context: 34% | Cost: $0.45 | feature/auth
```

### /fast

**Alterna o modo rapido** (fast mode). Mesmo modelo, mas com output mais rapido (pode sacrificar um pouco de qualidade).

```
/fast           # Toggle on/off
```

**Quando usar:**
- Tarefas simples onde velocidade importa mais que profundidade
- Edicoes rapidas e pequenas
- Quando voce esta com pressa

### /permissions

**Abre o gerenciador de permissoes interativo.**

```
/permissions
```

Ver detalhes no modulo 06.

### /memory

**Gerencia as memorias salvas** pelo Claude.

```
/memory
```

Opcoes:
- Ver memorias salvas
- Editar memoria
- Deletar memoria
- Navegar entre memorias por topico

---

## 7.4 Comandos de Codigo e Ferramentas

### /init

**Gera ou atualiza o CLAUDE.md** analisando o projeto.

```
/init
```

O Claude vai:
1. Explorar a estrutura do projeto
2. Ler configs (package.json, tsconfig, etc.)
3. Identificar stack, comandos, convencoes
4. Gerar um CLAUDE.md com essas informacoes

### /add-dir

**Adiciona um diretorio extra** ao escopo do projeto.

```
/add-dir ~/projetos/shared-lib
/add-dir /home/user/docs
```

Util para dar ao Claude acesso a bibliotecas compartilhadas, documentacao ou outros projetos relacionados sem sair da sessao.

### /chat

**Ativa o modo somente chat** - Claude conversa mas nao executa ferramentas.

```
/chat
```

**Quando usar:**
- Discutir arquitetura sem querer que Claude mexa no codigo
- Brainstorm de ideias
- Perguntas conceituais

Para voltar ao modo normal, use `/chat` novamente.

### /agents

**Gerencia subagentes** - cria, lista, edita subagentes customizados.

```
/agents
```

Opcoes:
- Listar agentes disponiveis (built-in + customizados)
- Criar novo agente (user-level ou project-level)
- Editar agente existente
- Remover agente

### /plugins

**Gerencia plugins** instalados.

```
/plugins
```

### /hooks

**Ve e gerencia hooks** configurados.

```
/hooks
```

Mostra:
- Hooks ativos e seus eventos
- Status de cada hook
- Opcao de editar configuracao

---

## 7.5 Comandos de Integracao

### /mcp

**Gerencia MCP (Model Context Protocol) servers.**

```
/mcp
```

Opcoes:
- Ver servers conectados e status
- Autenticar (para servers que precisam OAuth)
- Ver ferramentas disponiveis de cada server
- Reconectar servers com erro

### /sandbox

**Configura o sandbox** da sessao.

```
/sandbox
```

### /desktop

**Move a sessao para o app desktop** do Claude.

```
/desktop
```

Util quando voce comecou no terminal e quer continuar no app desktop com UI mais rica.

### /ide

**Conecta ao IDE** (VS Code ou JetBrains).

```
/ide
```

Quando conectado, o Claude pode:
- Mostrar diffs inline no editor
- Abrir arquivos no editor
- Usar o terminal integrado

### /browser

**Abre o Chrome para automacao** via Chrome DevTools Protocol.

```
/browser
```

Permite que o Claude:
- Navegue em paginas web
- Tire screenshots
- Interaja com elementos da pagina
- Teste interfaces web

---

## 7.6 Comandos Avancados

### /help

**Mostra ajuda** com lista de todos os comandos disponiveis.

```
/help
```

### /skills

**Lista e gerencia skills** disponiveis.

```
/skills
```

Mostra skills:
- Built-in (bundled)
- Projeto (.claude/skills/)
- Usuario (~/.claude/skills/)
- Plugin

### /debug

**Skill bundled para debugging.** Analisa a sessao atual e ajuda a encontrar a causa raiz de um problema.

```
/debug
/debug os testes estao falhando com timeout
/debug a pagina nao renderiza apos o deploy
```

### /simplify

**Skill bundled que revisa mudancas recentes** usando 3 agentes paralelos para sugerir simplificacoes.

```
/simplify
```

Os 3 agentes analisam:
1. Complexidade desnecessaria
2. Codigo duplicado
3. Oportunidades de refatoracao

### /batch

**Skill bundled para mudancas em larga escala.** Usa 5-30 worktree agents para aplicar a mesma mudanca em muitos arquivos.

```
/batch adicione tratamento de erro em todas as funcoes async
/batch converta todos os componentes class para function components
/batch adicione JSDoc em todas as funcoes exportadas
```

---

## 7.7 CLI Flags - Referencia Completa

### Tabela de todas as flags

| Flag | Short | Descricao | Exemplo |
|------|-------|-----------|---------|
| `--continue` | `-c` | Continua sessao mais recente | `claude -c` |
| `--resume` | `-r` | Retoma sessao por nome | `claude -r "auth"` |
| `--from-pr` | | Carrega contexto de PR | `claude --from-pr 123` |
| `--fork-session` | | Forca novo session ao continuar | `claude -c --fork-session` |
| `--session-id` | | Retoma por ID especifico | `claude --session-id abc123` |
| `--print` | `-p` | Modo nao-interativo | `claude -p "query"` |
| `--output-format` | | Formato de saida | `--output-format json` |
| `--json-schema` | | Schema de validacao | `--json-schema '{...}'` |
| `--include-partial-messages` | | Inclui mensagens parciais no stream | |
| `--model` | | Escolhe modelo | `--model opus` |
| `--betas` | | Habilita features beta | `--betas "beta-1,beta-2"` |
| `--permission-mode` | | Modo de permissao | `--permission-mode plan` |
| `--dangerously-skip-permissions` | | Bypass total | |
| `--allowedTools` | | Permite ferramentas | `--allowedTools "Bash(npm *)"` |
| `--disallowedTools` | | Bloqueia ferramentas | `--disallowedTools "WebFetch"` |
| `--system-prompt` | | System prompt inline | `--system-prompt "..."` |
| `--append-system-prompt` | | Adiciona ao system prompt | `--append-system-prompt "..."` |
| `--system-prompt-file` | | System prompt de arquivo | `--system-prompt-file prompt.md` |
| `--append-system-prompt-file` | | Adiciona de arquivo | `--append-system-prompt-file extra.md` |
| `--worktree` | `-w` | Inicia em worktree | `claude -w feature-x` |
| `--add-dir` | | Adiciona diretorio | `--add-dir ~/lib` |
| `--remote` | | Sessao remota | `claude --remote` |
| `--teleport` | | Transfere sessao | |
| `--max-turns` | | Limite de turnos | `--max-turns 10` |
| `--max-budget-usd` | | Limite de gasto | `--max-budget-usd 5.00` |
| `--verbose` | | Output detalhado | |
| `--debug` | | Debug mode | |
| `--help` | | Mostra ajuda | |
| `--version` | `-v` | Mostra versao | |

---

## 7.8 Flags de Sessao

### -c / --continue

Continua a sessao mais recente (sem escolher):

```bash
claude -c
```

**Uso comum:** Voce fechou o terminal acidentalmente e quer voltar exatamente onde estava.

### -r / --resume

Retoma uma sessao especifica por nome ou substring:

```bash
claude -r "auth"               # Retoma sessao que contem "auth" no nome
claude -r "debug-payment"      # Retoma sessao especifica
claude --resume                # Lista sessoes para escolher
```

### --from-pr

Carrega o contexto de um Pull Request no inicio da sessao:

```bash
claude --from-pr 123           # Carrega PR #123
claude --from-pr 456 -p "revise este PR"  # Nao-interativo com PR
```

O Claude recebe automaticamente:
- Diff do PR
- Descricao e titulo
- Comentarios
- Arquivos modificados

### --fork-session

Quando usado com `-c` ou `-r`, cria uma COPIA da sessao em vez de continuar a original:

```bash
claude -c --fork-session       # Copia da sessao mais recente
```

Util quando voce quer explorar uma abordagem alternativa sem perder o progresso da sessao original.

### --session-id

Retoma uma sessao por seu ID unico:

```bash
claude --session-id a1b2c3d4-e5f6-7890-abcd-ef1234567890
```

---

## 7.9 Flags de Modo Nao-Interativo

### -p / --print

Modo nao-interativo: envia um prompt, recebe a resposta e sai:

```bash
claude -p "explique o que este projeto faz"
claude -p "liste todos os TODO no codigo"
claude -p "qual e a versao do Node?"
```

### --output-format

Define o formato da saida no modo nao-interativo:

```bash
# Texto puro (padrao)
claude -p "query" --output-format text

# JSON completo (com metadados)
claude -p "query" --output-format json

# JSON streaming (uma linha por evento)
claude -p "query" --output-format stream-json
```

**Formato text:**
```
Este projeto e uma API REST construída com Express.js...
```

**Formato json:**
```json
{
  "result": "Este projeto e uma API REST...",
  "cost": {
    "input_tokens": 1234,
    "output_tokens": 567,
    "total_cost_usd": 0.023
  },
  "session_id": "abc-123",
  "model": "sonnet"
}
```

**Formato stream-json:**
```json
{"type":"start","session_id":"abc-123"}
{"type":"text","content":"Este "}
{"type":"text","content":"projeto "}
{"type":"text","content":"e uma..."}
{"type":"end","cost":{"total_cost_usd":0.023}}
```

### --json-schema

Valida a saida contra um JSON Schema (util para automacao):

```bash
claude -p "liste os 3 maiores arquivos do projeto" \
  --output-format json \
  --json-schema '{
    "type": "object",
    "properties": {
      "files": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "path": {"type": "string"},
            "size_bytes": {"type": "number"}
          },
          "required": ["path", "size_bytes"]
        }
      }
    },
    "required": ["files"]
  }'
```

### --include-partial-messages

No formato `stream-json`, inclui mensagens parciais (fragmentos de ferramentas, thinking, etc.):

```bash
claude -p "query" --output-format stream-json --include-partial-messages
```

---

## 7.10 Flags de Modelo

### --model

Escolhe o modelo para esta sessao:

```bash
claude --model opus          # Claude Opus (mais capaz)
claude --model sonnet        # Claude Sonnet (equilibrado)
claude --model haiku         # Claude Haiku (rapido e barato)
```

### --betas

Habilita features experimentais:

```bash
claude --betas "feature-beta-1"
```

---

## 7.11 Flags de Permissao

### --permission-mode

Define o modo de permissao:

```bash
claude --permission-mode default
claude --permission-mode acceptEdits
claude --permission-mode plan
claude --permission-mode dontAsk
```

### --dangerously-skip-permissions

Bypass total de permissoes (PERIGOSO):

```bash
claude --dangerously-skip-permissions
```

### --allowedTools

Adiciona ferramentas permitidas (alem das configuradas):

```bash
claude --allowedTools "Bash(docker compose *)"
claude --allowedTools "Bash(npm *)" --allowedTools "Bash(git *)"
```

### --disallowedTools

Bloqueia ferramentas:

```bash
claude --disallowedTools "WebFetch"
claude --disallowedTools "Bash(rm *)" --disallowedTools "Bash(sudo *)"
```

---

## 7.12 Flags de System Prompt

### --system-prompt

Define um system prompt customizado que SUBSTITUI o padrao:

```bash
claude --system-prompt "Voce e um especialista em seguranca. Analise codigo focando em vulnerabilidades OWASP Top 10."
```

### --append-system-prompt

ADICIONA ao system prompt padrao (sem substituir):

```bash
claude --append-system-prompt "Sempre responda em portugues. Inclua exemplos de codigo."
```

### --system-prompt-file

Carrega system prompt de um arquivo:

```bash
claude --system-prompt-file prompts/security-review.md
```

**Conteudo de `prompts/security-review.md`:**
```markdown
Voce e um especialista em seguranca de aplicacoes.

Ao analisar codigo, foque em:
1. Injecao SQL
2. XSS (Cross-Site Scripting)
3. CSRF (Cross-Site Request Forgery)
4. Autenticacao e autorizacao
5. Exposicao de dados sensiveis

Classifique cada achado como: CRITICO, ALTO, MEDIO, BAIXO
```

### --append-system-prompt-file

Adiciona conteudo de arquivo ao system prompt:

```bash
claude --append-system-prompt-file prompts/extra-context.md
```

### Combinando system prompts

```bash
claude \
  --system-prompt-file prompts/base.md \
  --append-system-prompt "Adicional: foque no modulo de pagamento"
```

---

## 7.13 Flags de Paralelismo e Diretorios

### -w / --worktree

Inicia uma sessao em uma git worktree isolada:

```bash
claude -w                      # Worktree com nome auto-gerado
claude --worktree feature-auth # Worktree nomeada
```

A worktree e criada em `.claude/worktrees/<nome>/` com uma branch nova.

### --add-dir

Adiciona diretorio extra ao escopo:

```bash
claude --add-dir ~/projetos/shared-lib
claude --add-dir ~/docs --add-dir ~/configs
```

### --remote

Inicia uma sessao remota (para acesso via Desktop App):

```bash
claude --remote
```

### --teleport

Transfere a sessao para outro dispositivo/cliente:

```bash
claude --teleport
```

---

## 7.14 Flags Avancadas

### --max-turns

Limita o numero de turnos no modo nao-interativo:

```bash
claude -p "implemente a feature X" --max-turns 10
```

Se o Claude nao terminar em 10 turnos, para e retorna o que tem. Util para evitar loops infinitos em automacao.

### --max-budget-usd

Define um limite de gasto em dolares para a sessao:

```bash
claude -p "refatore todo o modulo de auth" --max-budget-usd 5.00
```

Se o custo atingir $5.00, o Claude para. Util para automacao onde voce quer controlar custos.

### --verbose

Mostra output detalhado (ferramentas usadas, thinking, etc.):

```bash
claude --verbose
```

### --debug

Modo debug com informacoes internas:

```bash
claude --debug
```

### --help

Mostra todas as flags e opcoes disponiveis:

```bash
claude --help
```

### -v / --version

Mostra a versao instalada:

```bash
claude --version
# Claude Code v1.2.3
```

---

## 7.15 Subcomandos CLI

### auth - Autenticacao

```bash
claude auth login          # Login na conta Anthropic
claude auth logout         # Logout
claude auth status         # Ver status da autenticacao
```

**Exemplo de auth status:**
```
Authentication status:
  Logged in: Yes
  Account: joao@empresa.com
  Plan: Pro
  Organization: Minha Empresa
  API Key: ****-****-abcd
```

### update - Atualizacao

```bash
claude update              # Atualizar para a versao mais recente
```

### mcp - Model Context Protocol

```bash
# Adicionar server
claude mcp add github --transport http https://api.githubcopilot.com/mcp/
claude mcp add db --transport stdio -- npx -y @bytebase/dbhub --dsn "${DATABASE_URL}"
claude mcp add slack --transport stdio --env SLACK_BOT_TOKEN=xoxb-xxx -- npx -y @slack/mcp-server

# Adicionar com JSON
claude mcp add-json myserver '{"type":"stdio","command":"npx","args":["-y","server-pkg"]}'

# Importar do Claude Desktop
claude mcp add-from-claude-desktop

# Listar
claude mcp list

# Detalhes
claude mcp get github

# Remover
claude mcp remove github

# Resetar escolhas de projeto
claude mcp reset-project-choices

# Servir como MCP server
claude mcp serve
```

**Flags de escopo para mcp add:**
```bash
claude mcp add -s user github ...      # Escopo usuario (todos os projetos)
claude mcp add -s project github ...   # Escopo projeto (compartilhado via git)
claude mcp add github ...              # Escopo local (padrao, so este projeto)
```

### agents - Subagentes

```bash
claude agents              # Listar agentes disponiveis
```

---

## 7.16 Modo Nao-Interativo Detalhado

O modo nao-interativo (`-p` / `--print`) transforma o Claude Code em uma **ferramenta de linha de comando** que pode ser usada em scripts, pipelines e automacao.

### Uso basico

```bash
# Query simples
claude -p "o que este projeto faz?"

# Acao e sai
claude -p "crie um arquivo hello.txt com 'Hello World'"

# Analise
claude -p "encontre todos os TODO no codigo e liste"
```

### Com controle de output

```bash
# Texto puro (para leitura humana)
claude -p "resuma as mudancas recentes" --output-format text

# JSON (para processamento automatizado)
claude -p "liste os arquivos TypeScript" --output-format json

# Stream JSON (para processamento em tempo real)
claude -p "analise o projeto" --output-format stream-json
```

### Com limites

```bash
# Limitar turnos (evitar loops)
claude -p "implemente auth OAuth" --max-turns 15

# Limitar custo
claude -p "refatore o modulo inteiro" --max-budget-usd 3.00

# Ambos
claude -p "tarefa complexa" --max-turns 20 --max-budget-usd 5.00
```

### Com permissoes automaticas

```bash
# Permitir comandos especificos sem interacao
claude -p "rode os testes e reporte" \
  --permission-mode dontAsk \
  --allowedTools "Bash(npm test *)" \
  --allowedTools "Bash(npm run lint *)"

# Aceitar edicoes automaticamente
claude -p "corrija os erros de lint" \
  --permission-mode acceptEdits \
  --allowedTools "Bash(npm run lint *)"
```

### Processamento de output JSON com jq

```bash
# Extrair apenas o resultado
claude -p "liste as dependencias" --output-format json | jq -r '.result'

# Extrair custo
claude -p "analise o projeto" --output-format json | jq '.cost.total_cost_usd'

# Extrair e formatar
claude -p "liste os 5 maiores arquivos" --output-format json | \
  jq -r '.result' | \
  head -10
```

---

## 7.17 Pipe de Conteudo como Contexto

Voce pode alimentar o Claude com conteudo via pipe (`|`), fornecendo contexto adicional:

### Exemplos basicos

```bash
# Analisar diff do git
git diff | claude -p "revise estas mudancas e aponte problemas"

# Analisar arquivo
cat src/auth/login.ts | claude -p "encontre vulnerabilidades neste codigo"

# Analisar logs
tail -100 /var/log/app.log | claude -p "identifique erros e padroes"

# Analisar output de comando
npm test 2>&1 | claude -p "os testes estao falhando, explique o problema"
```

### Exemplos avancados

```bash
# Revisar PR com diff completo
gh pr diff 123 | claude -p "faca code review deste PR focando em seguranca"

# Analisar schema de banco
pg_dump --schema-only mydb | claude -p "sugira indices e otimizacoes"

# Comparar dois arquivos
diff src/old.ts src/new.ts | claude -p "resuma as mudancas entre as versoes"

# Analisar package.json
cat package.json | claude -p "identifique dependencias desatualizadas ou com CVEs"

# Pipeline multi-etapa
git log --oneline -20 | \
  claude -p "categorize estes commits por tipo (feature, fix, chore)" \
  --output-format text
```

### Combinar pipe com flags

```bash
# Pipe + PR + JSON output
gh pr diff 42 | claude -p "avalie a qualidade deste codigo de 1 a 10" \
  --output-format json \
  --model opus

# Pipe + system prompt customizado
cat src/api/routes.ts | claude -p "analise" \
  --system-prompt "Voce e um auditor de seguranca focado em OWASP Top 10"
```

---

## 7.18 Batch Processing

### O conceito

Batch processing combina o modo nao-interativo com loops shell para processar multiplos itens automaticamente.

### Processar todos os arquivos de um tipo

```bash
# Adicionar JSDoc a todas as funcoes exportadas
for file in $(find src -name "*.ts" -not -name "*.test.ts"); do
  echo "Processando: $file"
  claude -p "adicione JSDoc a todas as funcoes exportadas em $file" \
    --permission-mode acceptEdits \
    --max-turns 5
done
```

### Revisar todos os arquivos modificados

```bash
# Revisar cada arquivo modificado no git
for file in $(git diff --name-only HEAD~5); do
  echo "=== Revisando: $file ==="
  cat "$file" | claude -p "revise este arquivo e aponte problemas" \
    --output-format text \
    --permission-mode plan
  echo ""
done
```

### Gerar testes para funcoes sem teste

```bash
# Encontrar arquivos sem teste correspondente
for file in $(find src -name "*.ts" -not -name "*.test.ts" -not -name "*.d.ts"); do
  test_file="${file%.ts}.test.ts"
  if [ ! -f "$test_file" ]; then
    echo "Gerando testes para: $file"
    claude -p "gere testes para $file e salve em $test_file" \
      --permission-mode acceptEdits \
      --max-turns 10 \
      --max-budget-usd 1.00
  fi
done
```

### Migrar imports

```bash
# Migrar de CommonJS para ES modules
for file in $(grep -rl "require(" src/ --include="*.ts"); do
  echo "Migrando: $file"
  claude -p "converta todos os require() para import/export em $file" \
    --permission-mode acceptEdits \
    --max-turns 3
done
```

### Pipeline de CI/CD

```bash
#!/bin/bash
# review.sh - Script de review automatizado

echo "=== Claude Code Automated Review ==="

# 1. Revisar diff
echo "--- Code Review ---"
REVIEW=$(git diff origin/main...HEAD | claude -p "faca code review deste diff. Aponte: bugs, seguranca, performance" \
  --output-format text \
  --permission-mode plan \
  --max-budget-usd 2.00)

echo "$REVIEW"

# 2. Verificar testes
echo "--- Test Analysis ---"
TEST_RESULT=$(npm test 2>&1 | claude -p "analise o resultado dos testes. Todos passaram? Quais falharam e por que?" \
  --output-format text \
  --permission-mode plan)

echo "$TEST_RESULT"

# 3. Gerar resumo
echo "--- Summary ---"
echo "$REVIEW" "$TEST_RESULT" | claude -p "crie um resumo executivo desta review" \
  --output-format text
```

### Usando /batch (skill bundled)

Para mudancas em larga escala no mesmo projeto, use a skill `/batch` dentro de uma sessao interativa:

```
/batch adicione tratamento de erro em todas as funcoes async em src/api/
/batch converta todos os console.log para logger.info em src/
/batch adicione o header de licenca MIT em todos os arquivos .ts
```

O `/batch` usa worktree agents paralelos (5-30) para aplicar a mudanca em muitos arquivos simultaneamente.

---

## 7.19 Lab Pratico

### Exercicio 1: Praticar comandos de sessao

```bash
claude

# Verificar contexto e custo
/context
/cost

# Fazer algumas perguntas para acumular historico
> Explique a estrutura deste projeto
> Quais sao as dependencias principais?

# Verificar contexto novamente
/context   # Deve estar maior

# Comprimir
/compact

# Verificar contexto apos compressao
/context   # Deve estar muito menor

# Renomear sessao
/rename lab-07-pratica

# Sair
# Ctrl+C

# Retomar
claude -r "lab-07"
```

### Exercicio 2: Configurar statusline

```bash
claude
/statusline ${model} | Ctx: ${contextPercent} | $${totalCost} | ${gitBranch}
```

Verifique que a barra de status mostra as informacoes formatadas.

### Exercicio 3: Modo nao-interativo

```bash
# Query simples
claude -p "quantos arquivos TypeScript tem neste projeto?"

# Com formato JSON
claude -p "liste os 5 maiores arquivos do projeto" --output-format json

# Processar com jq
claude -p "liste as dependencias do package.json" --output-format json | jq -r '.result'
```

### Exercicio 4: Pipe de conteudo

```bash
# Analisar diff
git log --oneline -10 | claude -p "resuma os ultimos commits"

# Analisar arquivo
cat README.md | claude -p "este README esta completo? O que falta?"

# Analisar output de comando
ls -la | claude -p "descreva a estrutura deste diretorio"
```

### Exercicio 5: Script de automacao

```bash
# Criar script de review
cat > claude-review.sh << 'SCRIPT'
#!/bin/bash
echo "=== Claude Code Review ==="

# Pegar diff
DIFF=$(git diff HEAD~1)

if [ -z "$DIFF" ]; then
  echo "Nenhuma mudanca para revisar"
  exit 0
fi

# Revisar
echo "$DIFF" | claude -p "Revise este diff:
1. Bugs potenciais
2. Problemas de seguranca
3. Sugestoes de melhoria
Seja conciso." \
  --output-format text \
  --permission-mode plan \
  --max-budget-usd 1.00

echo ""
echo "=== Review completa ==="
SCRIPT

chmod +x claude-review.sh
```

### Exercicio 6: Batch processing

```bash
# Criar script que analisa multiplos arquivos
cat > analyze-files.sh << 'SCRIPT'
#!/bin/bash
echo "=== Analise de Arquivos ==="

for file in $(find . -name "*.md" -maxdepth 1); do
  echo "--- $file ---"
  cat "$file" | claude -p "resuma este arquivo em uma frase" \
    --output-format text \
    --permission-mode plan
  echo ""
done
SCRIPT

chmod +x analyze-files.sh
```

### Exercicio 7: Combinar flags avancadas

```bash
# Sessao com todas as configuracoes
claude \
  --model sonnet \
  --permission-mode default \
  --allowedTools "Bash(npm *)" \
  --allowedTools "Bash(git *)" \
  --disallowedTools "Bash(rm *)" \
  --append-system-prompt "Sempre responda em portugues brasileiro"

# Modo plan para exploracao
claude --permission-mode plan --model haiku

# Automacao completa
claude -p "rode npm test e reporte resultado" \
  --permission-mode dontAsk \
  --allowedTools "Bash(npm test *)" \
  --output-format json \
  --max-turns 5 \
  --max-budget-usd 1.00
```

### Exercicio 8: Subcomandos MCP

```bash
# Ver status de autenticacao
claude auth status

# Listar MCP servers
claude mcp list

# Ver versao
claude --version

# Ajuda completa
claude --help
```

### Checklist de conclusao

- [ ] Praticou /clear, /compact, /cost, /context
- [ ] Configurou statusline customizada
- [ ] Renomeou e retomou sessao
- [ ] Usou modo nao-interativo (-p) com diferentes formatos
- [ ] Fez pipe de conteudo como contexto
- [ ] Criou script de automacao com Claude
- [ ] Testou batch processing com loop
- [ ] Combinou multiplas flags avancadas
- [ ] Usou subcomandos (auth, mcp, update)
- [ ] Processou output JSON com jq

---

> **Proximo modulo**: [08 - Skills (Habilidades Customizadas)](./08-skills.md) - Onde voce vai aprender a criar extensoes reutilizaveis que automatizam tarefas repetitivas
