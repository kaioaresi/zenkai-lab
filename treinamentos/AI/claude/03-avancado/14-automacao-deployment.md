# Modulo 14 - Automacao e Deployment

> Integre o Claude Code em pipelines de CI/CD, automatize tarefas com scripts batch, e faca deploy de aplicacoes

---

## Objetivos de Aprendizado

Ao final deste modulo, voce sera capaz de:

- Usar o Claude Code em modo nao-interativo para automacao
- Integrar o Claude Code em GitHub Actions e outros CI/CD
- Criar scripts de automacao batch
- Usar o Claude Code como MCP server
- Configurar pipelines automatizados de PR review e merge
- Fazer deploy em plataformas como Netlify, Vercel, Railway e Fly.io

---

## 14.1 Claude Code em Modo Nao-Interativo

O modo nao-interativo e a base de toda automacao com Claude Code. Ele permite executar prompts e receber respostas sem interacao humana.

### Modo Print (-p)

```bash
# Prompt simples
claude -p "Explique a estrutura deste projeto"

# Com modelo especifico
claude -p "Analise este codigo para bugs" --model opus

# Limitando turnos (evitar loops)
claude -p "Corrija os testes que estao falhando" --max-turns 10

# Limitando custo
claude -p "Refatore este modulo" --max-budget-usd 2.00
```

### Formatos de Saida

```bash
# Texto puro (padrao)
claude -p "Liste os arquivos TypeScript"
# Saida: src/index.ts, src/auth.ts, src/utils.ts...

# JSON completo
claude -p "Liste os arquivos TypeScript" --output-format json
# Saida: {"content": "...", "tokens": {...}, "cost": ...}

# JSON streaming (para processamento em tempo real)
claude -p "Analise cada arquivo em src/" --output-format stream-json
# Saida: linhas JSON conforme o Claude processa

# Validar output com JSON Schema
claude -p "Liste os bugs encontrados" --json-schema '{
  "type": "object",
  "properties": {
    "bugs": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "file": {"type": "string"},
          "line": {"type": "number"},
          "severity": {"type": "string"},
          "description": {"type": "string"}
        },
        "required": ["file", "line", "severity", "description"]
      }
    }
  }
}'
```

### Pipe de Conteudo

```bash
# Pipe de arquivo como contexto
cat src/auth.ts | claude -p "Revise este codigo para seguranca"

# Pipe de git diff
git diff | claude -p "Resuma estas mudancas para um commit message"

# Pipe de logs
tail -100 /var/log/app.log | claude -p "Identifique erros e sugira correcoes"

# Pipe de output de comando
npm test 2>&1 | claude -p "Analise os testes que falharam e sugira correcoes"

# Pipe de multiplos arquivos
find src/ -name "*.ts" -exec cat {} \; | claude -p "Busque vulnerabilidades de seguranca"
```

### Modo Nao-Interativo com Permissoes

```bash
# Permitir todas as edicoes (para automacao)
claude -p "Corrija os testes" --permission-mode acceptEdits

# Permitir tudo (CUIDADO - use somente em CI/CD controlado)
claude -p "Corrija e commite" --permission-mode bypassPermissions

# Somente leitura (seguro para analise)
claude -p "Analise o codebase" --permission-mode plan

# Ferramentas especificas
claude -p "Formate todos os arquivos" --allowedTools "Bash(npx prettier *)" --allowedTools "Read"
```

### System Prompt Customizado

```bash
# Adicionar instrucoes de sistema
claude -p "Revise o PR" --system-prompt "Voce e um revisor de codigo senior. Foque em seguranca e performance. Responda em portugues."

# Combinar com JSON output
claude -p "Liste problemas" \
  --system-prompt "Retorne uma lista JSON de problemas encontrados" \
  --output-format json
```

---

## 14.2 Scripts de Automacao Batch

### Script: Revisao de Todos os Arquivos Modificados

```bash
#!/bin/bash
# scripts/review-changed-files.sh
# Revisa cada arquivo modificado individualmente

set -euo pipefail

# Obter arquivos modificados
CHANGED_FILES=$(git diff --name-only HEAD~1)

if [[ -z "$CHANGED_FILES" ]]; then
    echo "Nenhum arquivo modificado."
    exit 0
fi

echo "Revisando $(echo "$CHANGED_FILES" | wc -l) arquivos..."

REPORT=""

for FILE in $CHANGED_FILES; do
    if [[ -f "$FILE" ]]; then
        echo "Revisando: $FILE"

        REVIEW=$(cat "$FILE" | claude -p "Revise este arquivo ($FILE) para:
1. Bugs e erros logicos
2. Vulnerabilidades de seguranca
3. Problemas de performance
4. Violacoes de boas praticas

Retorne um resumo conciso. Se nao encontrar problemas, diga 'OK'." \
            --model haiku \
            --max-turns 3 \
            --max-budget-usd 0.10 2>/dev/null || echo "Erro ao revisar")

        REPORT+="## $FILE\n$REVIEW\n\n"
    fi
done

echo -e "# Relatorio de Revisao\n\n$REPORT" > review-report.md
echo "Relatorio salvo em review-report.md"
```

### Script: Gerar Documentacao Automatica

```bash
#!/bin/bash
# scripts/generate-docs.sh
# Gera documentacao para todos os modulos

set -euo pipefail

MODULES_DIR="src/modules"
DOCS_DIR="docs/api"

mkdir -p "$DOCS_DIR"

for MODULE in "$MODULES_DIR"/*/; do
    MODULE_NAME=$(basename "$MODULE")
    echo "Documentando: $MODULE_NAME"

    claude -p "Analise o modulo em $MODULE e gere documentacao no formato:
## $MODULE_NAME

### Descricao
[descricao do modulo]

### Exports
[lista de funcoes/classes exportadas com tipos]

### Dependencias
[lista de dependencias internas e externas]

### Exemplos de Uso
[exemplos de como usar o modulo]" \
        --model sonnet \
        --max-turns 5 \
        --max-budget-usd 0.20 \
        --permission-mode plan > "$DOCS_DIR/$MODULE_NAME.md"
done

echo "Documentacao gerada em $DOCS_DIR/"
```

### Script: Batch Fix de Linting

```bash
#!/bin/bash
# scripts/batch-lint-fix.sh
# Corrige problemas de linting automaticamente

set -euo pipefail

# Rodar linter e capturar problemas
LINT_OUTPUT=$(npx eslint src/ --format json 2>/dev/null || true)

# Contar problemas
PROBLEM_COUNT=$(echo "$LINT_OUTPUT" | jq '[.[].errorCount, .[].warningCount] | add')

if [[ "$PROBLEM_COUNT" -eq 0 ]]; then
    echo "Nenhum problema de linting encontrado."
    exit 0
fi

echo "Encontrados $PROBLEM_COUNT problemas. Corrigindo..."

# Pedir ao Claude para corrigir
echo "$LINT_OUTPUT" | claude -p "Corrija TODOS os problemas de linting listados neste JSON.
Para cada arquivo, faca as edicoes necessarias.
NAO mude a logica do codigo, apenas corrija o style/formatting." \
    --permission-mode acceptEdits \
    --max-turns 20 \
    --max-budget-usd 1.00

# Verificar se resolveu
REMAINING=$(npx eslint src/ --format json 2>/dev/null | jq '[.[].errorCount, .[].warningCount] | add')
echo "Problemas restantes: $REMAINING (de $PROBLEM_COUNT)"
```

### Script: Commit Message Inteligente

```bash
#!/bin/bash
# scripts/smart-commit.sh
# Gera commit message inteligente baseada no diff

set -euo pipefail

DIFF=$(git diff --staged)

if [[ -z "$DIFF" ]]; then
    echo "Nenhuma mudanca staged. Use 'git add' primeiro."
    exit 1
fi

# Gerar commit message
MESSAGE=$(echo "$DIFF" | claude -p "Analise este git diff e gere uma commit message seguindo Conventional Commits.
Formato: <tipo>(<escopo>): <descricao curta>

Tipos: feat, fix, chore, docs, style, refactor, test, perf
Escopo: opcional, indica a area do codigo afetada
Descricao: imperativo, minusculo, sem ponto final

Exemplos:
- feat(auth): add JWT token refresh
- fix(api): handle null response from payment service
- chore(deps): update eslint to v9

Retorne APENAS a mensagem de commit, nada mais." \
    --model haiku \
    --max-turns 1 \
    --max-budget-usd 0.02)

echo "Commit message sugerida: $MESSAGE"
read -p "Usar esta mensagem? [s/n/e(ditar)] " CHOICE

case "$CHOICE" in
    s|S) git commit -m "$MESSAGE" ;;
    e|E) git commit -e -m "$MESSAGE" ;;
    *) echo "Commit cancelado." ;;
esac
```

---

## 14.3 GitHub Actions com Claude Code

### Action: Code Review Automatico em PRs

```yaml
# .github/workflows/claude-review.yml
name: Claude Code Review

on:
  pull_request:
    types: [opened, synchronize]

jobs:
  review:
    runs-on: ubuntu-latest
    permissions:
      pull-requests: write
      contents: read

    steps:
      - name: Checkout
        uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: '20'

      - name: Install Claude Code
        run: npm install -g @anthropic-ai/claude-code

      - name: Get PR Diff
        id: diff
        run: |
          git diff origin/${{ github.base_ref }}...HEAD > pr-diff.txt
          echo "DIFF_SIZE=$(wc -c < pr-diff.txt)" >> $GITHUB_OUTPUT

      - name: Review with Claude
        if: steps.diff.outputs.DIFF_SIZE != '0'
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
        run: |
          cat pr-diff.txt | claude -p "Voce e um revisor de codigo senior.
          Revise este diff de PR focando em:
          1. Bugs e erros logicos
          2. Vulnerabilidades de seguranca
          3. Problemas de performance
          4. Boas praticas

          Formato do relatorio:
          ## Resumo
          [1-2 frases]

          ## Problemas Encontrados
          ### Criticos
          - [arquivo:linha] descricao

          ### Avisos
          - [arquivo:linha] descricao

          ### Sugestoes
          - [arquivo:linha] descricao

          ## Veredicto
          APROVADO / MUDANCAS NECESSARIAS" \
            --model sonnet \
            --max-turns 5 \
            --max-budget-usd 0.50 \
            --permission-mode plan > review.md

      - name: Post Review Comment
        if: steps.diff.outputs.DIFF_SIZE != '0'
        uses: actions/github-script@v7
        with:
          script: |
            const fs = require('fs');
            const review = fs.readFileSync('review.md', 'utf8');
            await github.rest.issues.createComment({
              owner: context.repo.owner,
              repo: context.repo.repo,
              issue_number: context.issue.number,
              body: `## Claude Code Review\n\n${review}\n\n---\n_Revisao automatica por Claude Code_`
            });
```

### Action: Gerar Changelog Automatico

```yaml
# .github/workflows/changelog.yml
name: Generate Changelog

on:
  release:
    types: [created]

jobs:
  changelog:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Install Claude Code
        run: npm install -g @anthropic-ai/claude-code

      - name: Generate Changelog
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
        run: |
          # Pegar commits desde a ultima release
          PREVIOUS_TAG=$(git describe --tags --abbrev=0 HEAD~1 2>/dev/null || echo "")

          if [[ -n "$PREVIOUS_TAG" ]]; then
            COMMITS=$(git log ${PREVIOUS_TAG}..HEAD --oneline)
          else
            COMMITS=$(git log --oneline -50)
          fi

          echo "$COMMITS" | claude -p "Gere um changelog formatado a partir destes commits.

          Formato:
          ## O que mudou

          ### Novas Features
          - descricao da feature

          ### Correcoes de Bug
          - descricao da correcao

          ### Melhorias
          - descricao da melhoria

          ### Outros
          - descricao

          Agrupe commits relacionados. Escreva em portugues." \
            --model haiku \
            --max-turns 1 > CHANGELOG_ENTRY.md

      - name: Update Release Body
        uses: actions/github-script@v7
        with:
          script: |
            const fs = require('fs');
            const changelog = fs.readFileSync('CHANGELOG_ENTRY.md', 'utf8');
            await github.rest.repos.updateRelease({
              owner: context.repo.owner,
              repo: context.repo.repo,
              release_id: context.payload.release.id,
              body: changelog
            });
```

### Action: Fix Automatico de Testes Quebrados

```yaml
# .github/workflows/claude-fix-tests.yml
name: Auto Fix Tests

on:
  workflow_dispatch:
  push:
    branches: [main]

jobs:
  fix-tests:
    runs-on: ubuntu-latest
    if: failure()

    steps:
      - uses: actions/checkout@v4

      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: '20'

      - name: Install Dependencies
        run: npm ci

      - name: Run Tests (capture failures)
        id: tests
        continue-on-error: true
        run: npm test 2>&1 | tee test-output.txt

      - name: Fix with Claude
        if: steps.tests.outcome == 'failure'
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
        run: |
          npm install -g @anthropic-ai/claude-code
          cat test-output.txt | claude -p "Estes testes falharam.
          Analise o output, identifique a causa de cada falha, e corrija.
          NAO mude os testes, corrija o CODIGO fonte.
          Apos corrigir, execute os testes para verificar." \
            --permission-mode acceptEdits \
            --max-turns 15 \
            --max-budget-usd 1.00

      - name: Verify Fix
        if: steps.tests.outcome == 'failure'
        run: npm test

      - name: Create PR with Fix
        if: steps.tests.outcome == 'failure'
        uses: peter-evans/create-pull-request@v6
        with:
          title: "fix: auto-fix failing tests"
          body: "Correcoes automaticas geradas pelo Claude Code para testes que falharam."
          branch: auto-fix/tests
          commit-message: "fix: auto-fix failing tests (Claude Code)"
```

---

## 14.4 Claude Code como MCP Server

O Claude Code pode ser exposto como um MCP server, permitindo que outros clientes MCP o utilizem:

```bash
# Expor Claude Code como server MCP
claude mcp serve

# Com porta especifica
claude mcp serve --port 3100

# Com configuracao
claude mcp serve --config mcp-server-config.json
```

### Caso de Uso: Outro Claude Code Usando Este

```bash
# Terminal 1: Expor projeto A como MCP server
cd /home/aresi/projetos/projeto-a
claude mcp serve --port 3100

# Terminal 2: Projeto B conecta ao Projeto A
cd /home/aresi/projetos/projeto-b
claude mcp add --transport http projeto-a http://localhost:3100/mcp

# Agora o Claude no projeto B pode acessar ferramentas do projeto A
claude
> Use as ferramentas do projeto-a para consultar a API
```

---

## 14.5 Plataformas de Deployment

### Netlify

```bash
# Pedir ao Claude para configurar Netlify
claude -p "Configure este projeto para deploy na Netlify:
1. Crie netlify.toml com build command e publish directory
2. Configure redirects para SPA
3. Configure headers de seguranca
4. Adicione _redirects se necessario" \
  --permission-mode acceptEdits

# Resultado: Claude cria os arquivos de configuracao
```

**Exemplo de netlify.toml gerado:**

```toml
[build]
  command = "npm run build"
  publish = "dist"

[[redirects]]
  from = "/*"
  to = "/index.html"
  status = 200

[[headers]]
  for = "/*"
  [headers.values]
    X-Frame-Options = "DENY"
    X-Content-Type-Options = "nosniff"
    Referrer-Policy = "strict-origin-when-cross-origin"
```

### Vercel

```bash
# Pedir ao Claude para configurar Vercel
claude -p "Configure este projeto Next.js para deploy na Vercel:
1. Crie vercel.json com configuracoes otimizadas
2. Configure variaveis de ambiente
3. Configure domains e redirects" \
  --permission-mode acceptEdits
```

### Railway

```bash
# Deploy com Railway
claude -p "Configure este projeto Node.js para deploy no Railway:
1. Crie Procfile
2. Configure variáveis de ambiente
3. Configure health check
4. Crie docker-compose para desenvolvimento local" \
  --permission-mode acceptEdits
```

### Fly.io

```bash
# Deploy com Fly.io
claude -p "Configure este projeto para deploy no Fly.io:
1. Crie fly.toml com configuracao otimizada
2. Crie Dockerfile multi-stage
3. Configure auto-scaling
4. Configure health checks" \
  --permission-mode acceptEdits
```

### Modal (Webhooks e Background Jobs)

```bash
# Configurar webhook com Modal
claude -p "Crie um webhook handler com Modal que:
1. Recebe eventos de GitHub (push, PR)
2. Processa o evento
3. Envia notificacao para Slack
Use Python com modal SDK." \
  --permission-mode acceptEdits
```

---

## 14.6 Pipeline Completo: PR -> Review -> Merge

### Pipeline Automatizado

```yaml
# .github/workflows/auto-pipeline.yml
name: Automated PR Pipeline

on:
  pull_request:
    types: [opened, synchronize]

jobs:
  # Step 1: Lint e testes
  quality:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: npm ci
      - run: npm run lint
      - run: npm test

  # Step 2: Review automatico
  review:
    needs: quality
    runs-on: ubuntu-latest
    permissions:
      pull-requests: write
      contents: read
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Install Claude Code
        run: npm install -g @anthropic-ai/claude-code

      - name: Claude Review
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
        run: |
          git diff origin/${{ github.base_ref }}...HEAD | \
          claude -p "Revise este PR. Retorne JSON com campos:
          {
            \"approved\": true/false,
            \"summary\": \"resumo\",
            \"critical_issues\": [\"lista de problemas criticos\"],
            \"suggestions\": [\"lista de sugestoes\"]
          }" \
            --model sonnet \
            --max-turns 5 \
            --output-format json \
            --permission-mode plan > review.json

      - name: Process Review
        uses: actions/github-script@v7
        with:
          script: |
            const fs = require('fs');
            const result = JSON.parse(fs.readFileSync('review.json', 'utf8'));
            const review = JSON.parse(result.content || result.result);

            let body = `## Claude Code Review\n\n**${review.approved ? 'APROVADO' : 'MUDANCAS NECESSARIAS'}**\n\n`;
            body += `### Resumo\n${review.summary}\n\n`;

            if (review.critical_issues?.length > 0) {
              body += `### Problemas Criticos\n`;
              review.critical_issues.forEach(i => body += `- ${i}\n`);
            }

            if (review.suggestions?.length > 0) {
              body += `\n### Sugestoes\n`;
              review.suggestions.forEach(s => body += `- ${s}\n`);
            }

            await github.rest.issues.createComment({
              owner: context.repo.owner,
              repo: context.repo.repo,
              issue_number: context.issue.number,
              body: body
            });

            // Auto-approve se sem problemas criticos
            if (review.approved) {
              await github.rest.pulls.createReview({
                owner: context.repo.owner,
                repo: context.repo.repo,
                pull_number: context.issue.number,
                event: 'APPROVE',
                body: 'Auto-aprovado pelo Claude Code Review.'
              });
            }

  # Step 3: Auto-merge se aprovado
  auto-merge:
    needs: [quality, review]
    runs-on: ubuntu-latest
    if: github.event.pull_request.auto_merge != null
    steps:
      - name: Enable auto-merge
        uses: actions/github-script@v7
        with:
          script: |
            await github.rest.pulls.merge({
              owner: context.repo.owner,
              repo: context.repo.repo,
              pull_number: context.issue.number,
              merge_method: 'squash'
            });
```

---

## 14.7 Webhooks e Automacao

### Webhook Handler com Express

```javascript
// webhook-handler.js
const express = require('express');
const { exec } = require('child_process');
const app = express();

app.use(express.json());

// Webhook para novos issues do GitHub
app.post('/webhook/github/issue', async (req, res) => {
    const { action, issue } = req.body;

    if (action === 'opened') {
        const title = issue.title;
        const body = issue.body;

        // Claude analisa a issue e sugere implementacao
        exec(`echo "${body}" | claude -p "Analise esta issue: ${title}
                Sugira um plano de implementacao com:
                1. Arquivos a modificar
                2. Estimativa de complexidade (1-5)
                3. Passos de implementacao" \
                --model haiku --max-turns 3 --max-budget-usd 0.05`,
            (error, stdout) => {
                if (!error) {
                    // Postar comentario na issue via gh CLI
                    exec(`gh issue comment ${issue.number} --body "${stdout.replace(/"/g, '\\"')}"`);
                }
            }
        );
    }

    res.status(200).send('OK');
});

// Webhook para deploy concluido
app.post('/webhook/deploy', async (req, res) => {
    const { status, environment, url } = req.body;

    if (status === 'success') {
        exec(`claude -p "O deploy em ${environment} (${url}) foi concluido.
                Execute um smoke test verificando:
                1. Homepage carrega (HTTP 200)
                2. API /health retorna OK
                3. Nao ha erros no console" \
                --model haiku --max-turns 5`,
            (error, stdout) => {
                console.log('Smoke test result:', stdout);
            }
        );
    }

    res.status(200).send('OK');
});

app.listen(3000, () => console.log('Webhook handler listening on port 3000'));
```

---

## 14.8 Dicas de Seguranca para Automacao

### Nunca Commite Secrets

```bash
# Use secrets do GitHub Actions
env:
  ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}

# NUNCA faca isso:
env:
  ANTHROPIC_API_KEY: "sk-ant-xxxxx"  # PERIGOSO!
```

### Limite Permissoes em CI

```bash
# Sempre use o modo mais restritivo possivel
claude -p "..." --permission-mode plan           # Somente leitura (review)
claude -p "..." --permission-mode acceptEdits     # Edicoes sem bash (fix)
# Evite bypassPermissions em CI
```

### Limite Budget

```bash
# Sempre defina limite de custo em automacao
claude -p "..." --max-budget-usd 1.00 --max-turns 10
```

### Valide Output

```bash
# Use JSON Schema para garantir formato
claude -p "..." --json-schema '{"type":"object","required":["status","message"]}'

# Verifique exit code
if claude -p "..." --max-turns 5; then
    echo "Sucesso"
else
    echo "Falhou"
    exit 1
fi
```

---

## Lab 14 - Pratica com Automacao e Deployment

### Exercicio 1: Script de Commit Message Inteligente

```bash
# 1. Crie scripts/smart-commit.sh com o conteudo do exemplo acima
mkdir -p scripts
chmod +x scripts/smart-commit.sh

# 2. Faca algumas mudancas em arquivos
# 3. git add as mudancas
# 4. Execute o script
./scripts/smart-commit.sh
```

### Exercicio 2: Review Automatico de Diff

```bash
# 1. Faca algumas mudancas
# 2. Execute review via pipe
git diff | claude -p "Revise este diff para bugs, seguranca e boas praticas. Formato: ## Resumo, ## Problemas, ## Sugestoes" --model haiku --max-turns 3

# 3. Compare com review manual
```

### Exercicio 3: Batch Processing

```bash
# 1. Crie um script que analisa cada arquivo .md neste treinamento
for file in treinamentos/AI/claude/03-avancado/*.md; do
    echo "=== Analisando: $file ==="
    head -5 "$file" | claude -p "Este e o inicio de um modulo de treinamento. Avalie em 1 frase: o titulo e claro?" --model haiku --max-turns 1
done
```

### Exercicio 4: GitHub Action de Review

```bash
# 1. Crie .github/workflows/claude-review.yml com o template acima
# 2. Configure ANTHROPIC_API_KEY nos secrets do repo
# 3. Abra um PR e observe a review automatica
```

### Exercicio 5: Deploy Script

```bash
# 1. Peca ao Claude para gerar configuracao de deploy
claude -p "Gere um Dockerfile otimizado para um projeto Node.js/Express com:
- Multi-stage build
- Node 20 Alpine
- npm ci --production
- Non-root user
- Health check" --model sonnet --permission-mode plan

# 2. Salve o resultado e teste
```

### Exercicio 6: Pipeline Completo

```bash
# Crie um script que simula pipeline CI/CD:
# 1. Lint
# 2. Test
# 3. Claude Review
# 4. Build
# 5. Deploy (simulado)

cat << 'SCRIPT' > scripts/pipeline.sh
#!/bin/bash
set -euo pipefail

echo "=== ETAPA 1: Lint ==="
npx eslint src/ || echo "Lint warnings found"

echo "=== ETAPA 2: Test ==="
npm test || { echo "Tests failed!"; exit 1; }

echo "=== ETAPA 3: Claude Review ==="
git diff HEAD~1 | claude -p "Review rapido: OK ou BLOQUEIO?" \
  --model haiku --max-turns 1 --max-budget-usd 0.02

echo "=== ETAPA 4: Build ==="
npm run build || { echo "Build failed!"; exit 1; }

echo "=== ETAPA 5: Deploy ==="
echo "Deploy simulado com sucesso!"

echo "=== PIPELINE COMPLETO ==="
SCRIPT
chmod +x scripts/pipeline.sh
```

### Checklist de Conclusao

- [ ] Usar Claude em modo nao-interativo (`-p`) com diferentes flags
- [ ] Criar pipe de conteudo (git diff, cat, etc.) para Claude
- [ ] Usar `--output-format json` e processar com jq
- [ ] Criar script de automacao batch
- [ ] Criar (ou entender) GitHub Action de review automatico
- [ ] Configurar limites de custo e turnos para automacao
- [ ] Entender o fluxo PR -> Review -> Merge automatizado
- [ ] Usar `--permission-mode` adequado para cada cenario

---

> **Proximo modulo**: [Modulo 15 - Prompting Avancado e Boas Praticas](./15-prompting-avancado-boas-praticas.md) -- Domine as tecnicas que maximizam sua produtividade com Claude Code.
