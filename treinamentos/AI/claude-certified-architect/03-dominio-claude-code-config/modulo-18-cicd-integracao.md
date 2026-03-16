# Modulo 18 - CI/CD Integration (TS 3.6)

## Pergunta Gatilho

> Voce coloca `claude "review this PR"` no seu pipeline de CI. O job fica pendurado por 30 minutos e da timeout. O que voce esqueceu?

Se voce disse **a flag `-p`**, parabens. Se nao, este modulo vai salvar sua nota no exame.

---

## Analogia Feynman

Pense no Claude Code no CI/CD como um **inspetor de qualidade numa linha de montagem**:

- **Flag `-p` (non-interactive)**: O inspetor nao pode parar a esteira para fazer perguntas. Ele recebe a peca, inspeciona, e coloca o relatorio na caixa. Sem `-p`, ele fica parado esperando alguem responder - e a esteira inteira para.
- **`--output-format json`**: O relatorio do inspetor precisa ser lido por maquinas (outros jobs do pipeline), nao por humanos. JSON e o formato universal.
- **Instancia independente de review**: Voce nao pede ao mesmo operario que montou a peca para inspeciona-la. Um olhar fresco pega defeitos que o montador nao ve.
- **Incremental (reportar so novos issues)**: O inspetor recebe a lista de defeitos ja conhecidos e so reporta os NOVOS. Ninguem quer ler o mesmo defeito 50 vezes.
- **CLAUDE.md para CI**: O manual de qualidade que o inspetor segue. Define padroes de teste, fixtures, o que verificar.

---

## Teoria (30%)

### Flag `-p`: A Flag Mais Importante do CI/CD

```
+==================================================+
|  SEM -p NO CI = JOB PENDURADO = PIPELINE MORTO   |
|                                                   |
|  claude -p "review this code"    <- CORRETO       |
|  claude "review this code"       <- PENDURADO     |
|                                                   |
|  QUESTAO 10 DO EXAME. MEMORIZE.                   |
+==================================================+
```

A flag `-p` (ou `--print`) coloca o Claude em modo **non-interactive**:
- Nao espera input do usuario
- Processa o prompt e retorna o resultado
- Essencial para qualquer ambiente sem terminal interativo (CI, cron, scripts)

**Exemplo no GitHub Actions**:

```yaml
- name: Claude Code Review
  run: |
    claude -p "Review the changes in this PR for security issues and bugs" \
      --output-format json \
      > review-output.json
```

### Output Estruturado: JSON + JSON Schema

Para que outros jobs do pipeline consumam os resultados:

```bash
# Output como JSON
claude -p "Analyze this code for security issues" --output-format json

# Com schema para estrutura previsivel
claude -p "List all TODO comments" \
  --output-format json \
  --json-schema '{
    "type": "object",
    "properties": {
      "todos": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "file": {"type": "string"},
            "line": {"type": "number"},
            "text": {"type": "string"}
          }
        }
      }
    }
  }'
```

O `--json-schema` garante que o output segue uma estrutura previsivel que seu pipeline pode parsear com seguranca.

### Instancia Independente de Review

```
ERRADO:
  Claude escreve codigo -> mesmo Claude revisa -> "esta otimo!" (vies)

CERTO:
  Claude A escreve codigo -> Claude B revisa -> feedback imparcial
```

No CI/CD, a instancia de review e SEMPRE separada da sessao de desenvolvimento. Cada `claude -p` e uma nova instancia sem memoria das anteriores.

### Estrategia Incremental no CI

Problema: Se o Claude reporta os mesmos 50 issues conhecidos em todo PR, ninguem le o relatorio.

Solucao: Inclua os findings anteriores e peca so os novos:

```bash
# Busca issues conhecidos
KNOWN_ISSUES=$(cat known-issues.json)

# Pede apenas novos
claude -p "Review this PR. These issues are already known and tracked:
${KNOWN_ISSUES}

Report ONLY NEW issues not in the list above." \
  --output-format json > new-findings.json
```

### CLAUDE.md para CI: Padroes de Teste

O CLAUDE.md pode conter instrucoes especificas para o contexto de CI:

```markdown
# CLAUDE.md

## CI/CD Standards
- Testes devem usar fixtures de `test/fixtures/`, nunca dados hardcoded
- Coverage minimo: 80% para novos arquivos
- Testes de integracao: usar container Docker para banco de dados
- Nao commitar arquivos .env ou credenciais
- Review deve focar: seguranca, performance, testes ausentes
```

---

## Armadilhas do Exame

1. **Esquecer `-p` no CI**: A questao vai mostrar um pipeline YAML e perguntar por que o job pendurou. A resposta e SEMPRE a falta de `-p`. **Questao 10 do exame. MEMORIZE.**

2. **`--output-format json` sem `--json-schema`**: Funciona, mas a estrutura e imprevisivel. Para pipelines robustos, use ambos.

3. **"Usar a mesma sessao para dev e review"**: ERRADO. Review deve ser instancia independente. O exame pode oferecer "reuse the development session for efficiency" como opcao tentadora.

4. **"Reportar todos os issues em cada run"**: Ineficiente. A abordagem incremental (incluir findings conhecidos, reportar so novos) e a correta.

5. **`-p` vs `--print`**: Sao a mesma flag. O exame pode usar qualquer forma. Nao caia na armadilha de achar que sao diferentes.

6. **"CLAUDE.md nao e lido no CI"**: ERRADO. O Claude le o CLAUDE.md mesmo em modo `-p`. Use isso a seu favor para definir padroes de review.

---

## Lab Pratico (70%)

### Lab 18.1 - Pipeline Basico com Claude

**Objetivo**: Montar um workflow GitHub Actions com Claude Code.

**Passo 1** - Crie o workflow:

```yaml
# .github/workflows/claude-review.yml
name: Claude Code Review

on:
  pull_request:
    types: [opened, synchronize]

jobs:
  review:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0  # historico completo para diff

      - name: Install Claude Code
        run: npm install -g @anthropic-ai/claude-code

      - name: Run Review
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
        run: |
          # NOTA: -p e OBRIGATORIO no CI
          claude -p "Review the changes in this PR. Focus on:
          1. Security vulnerabilities
          2. Missing error handling
          3. Missing tests
          Report findings as a structured list." \
            --output-format json > review.json

      - name: Process Results
        run: |
          echo "## Claude Code Review" >> $GITHUB_STEP_SUMMARY
          cat review.json | jq -r '.result // .text // "No findings"' >> $GITHUB_STEP_SUMMARY
```

**Exercicio**: Identifique os 3 elementos criticos neste workflow:
1. `-p` para modo non-interactive
2. `--output-format json` para output estruturado
3. `ANTHROPIC_API_KEY` via secrets (nunca hardcoded)

### Lab 18.2 - Encontre os Bugs no Pipeline

**Exercicio**: Este workflow tem 4 problemas. Encontre todos:

```yaml
name: Claude Review
on: push

jobs:
  review:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Review
        env:
          ANTHROPIC_API_KEY: "sk-ant-abc123secretkey"
        run: |
          claude "Review this code for bugs"
          claude "Now fix the bugs you found"
```

**Problemas**:

1. **API key hardcoded** no YAML em vez de usar `${{ secrets.ANTHROPIC_API_KEY }}`
2. **Falta `-p`** em ambos os comandos `claude` - job vai pendurar
3. **"Fix the bugs you found"** na mesma sessao nao funciona - cada `claude -p` e instancia independente, sem memoria do anterior
4. **Trigger em todo `push`** em vez de `pull_request` - review em push direto para main nao faz sentido, e despertica recursos

**Versao corrigida**:

```yaml
name: Claude Review
on:
  pull_request:
    types: [opened, synchronize]

jobs:
  review:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Review
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
        run: |
          claude -p "Review this code for bugs. Output a structured report." \
            --output-format json > review.json
```

### Lab 18.3 - Output Estruturado com JSON Schema

**Objetivo**: Criar um comando que retorna findings em formato parseavel.

```bash
claude -p "Analyze the codebase for potential security issues" \
  --output-format json \
  --json-schema '{
    "type": "object",
    "properties": {
      "findings": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "severity": {
              "type": "string",
              "enum": ["critical", "high", "medium", "low"]
            },
            "file": {"type": "string"},
            "line": {"type": "number"},
            "description": {"type": "string"},
            "recommendation": {"type": "string"}
          },
          "required": ["severity", "file", "description"]
        }
      },
      "summary": {"type": "string"},
      "total_issues": {"type": "number"}
    },
    "required": ["findings", "summary", "total_issues"]
  }'
```

**Exercicio**: Adapte o schema acima para um caso de uso de "encontrar funcoes sem testes". Quais campos voce mudaria?

### Lab 18.4 - Review Incremental

**Objetivo**: Configurar review que reporta apenas novos issues.

```bash
#!/bin/bash
# ci-review.sh

# Passo 1: Buscar issues conhecidos (de runs anteriores)
if [ -f "known-issues.json" ]; then
  KNOWN=$(cat known-issues.json)
else
  KNOWN="[]"
fi

# Passo 2: Review incremental
claude -p "Review the changes in this PR.

Previously known issues (DO NOT report these again):
${KNOWN}

Report ONLY NEW issues found in this PR.
For each issue include: file, line, severity, description." \
  --output-format json > new-findings.json

# Passo 3: Merge findings para proxima run
jq -s '.[0] + .[1]' known-issues.json new-findings.json > updated-issues.json
mv updated-issues.json known-issues.json
```

**Exercicio**: Por que e importante nao reportar issues conhecidos? Liste 2 razoes:

1. **Signal-to-noise**: Devs ignoram relatorios com os mesmos 50 issues repetidos
2. **Acao**: Issues novos sao acionaveis - alguem precisa resolver. Issues conhecidos ja estao tracked.

### Lab 18.5 - CLAUDE.md para CI

**Objetivo**: Criar um CLAUDE.md otimizado para contexto de CI/CD.

```markdown
# CLAUDE.md

## Projeto
API REST em TypeScript com Express e PostgreSQL.

## Padroes de Teste
- Framework: Jest
- Fixtures em: test/fixtures/
- Mocks em: test/mocks/
- Coverage minimo: 80% para novos arquivos
- Testes de integracao usam banco em Docker (ver docker-compose.test.yml)

## Review Standards (CI)
- Prioridades de review: seguranca > corretude > performance > estilo
- Sempre verificar: SQL injection, XSS, auth bypass
- Verificar: error handling em toda chamada async
- Verificar: testes para novos endpoints
- Ignorar: formatacao (Prettier cuida disso)

## Convencoes
- Mensagens de commit: conventional commits
- Nomes de branch: feat/, fix/, chore/
- Imports: absolutos com @/ prefix
```

**Exercicio**: Este CLAUDE.md seria lido tanto em desenvolvimento interativo quanto no CI com `-p`. A secao "Review Standards (CI)" ajuda o Claude a focar no que importa durante review automatizado.

---

## Questoes de Simulado

### Questao 1
Um job de CI com Claude Code fica pendurado indefinidamente. Qual a causa mais provavel?

- A) O ANTHROPIC_API_KEY expirou
- B) O comando `claude` foi executado sem a flag `-p`
- C) O CLAUDE.md tem instrucoes invalidas
- D) O codebase e grande demais para analisar

<details>
<summary>Resposta</summary>

**B)** Sem `-p` (non-interactive), o Claude espera input interativo do usuario, que nunca vem num ambiente CI. O job fica pendurado ate o timeout. API key expirada (A) daria erro imediato. CLAUDE.md invalido (C) nao causa hang. Codebase grande (D) seria lento, nao pendurado.

</details>

### Questao 2
Qual a maneira correta de obter output estruturado do Claude Code no CI?

- A) `claude -p "..." | grep "result"`
- B) `claude -p "..." --output-format json --json-schema '{...}'`
- C) `claude -p "..." > output.txt` e parsear manualmente
- D) `claude -p "Format your response as JSON: ..."`

<details>
<summary>Resposta</summary>

**B)** `--output-format json` garante output em JSON. `--json-schema` garante uma estrutura previsivel. Grep (A) e fragil. Parsear texto (C) e propenso a erros. Pedir via prompt (D) nao garante compliance - o modelo pode ignorar ou formatar errado.

</details>

### Questao 3
Por que a instancia de review no CI deve ser independente da sessao de desenvolvimento?

- A) Por razoes de custo
- B) Para evitar vies - o mesmo agente tende a aprovar seu proprio codigo
- C) Porque o CI nao tem acesso a sessao de desenvolvimento
- D) B e C estao corretos

<details>
<summary>Resposta</summary>

**D)** Tanto o vies (B) quanto a separacao tecnica (C) sao razoes validas. O vies e a razao principal: um agente revisando seu proprio output tende a nao encontrar problemas. No CI, cada `claude -p` e naturalmente uma nova instancia sem contexto anterior.

</details>

### Questao 4
Qual combinacao de flags e obrigatoria para usar Claude Code em um pipeline CI/CD?

- A) `--verbose --output-format json`
- B) `-p` (minimo obrigatorio)
- C) `-p --output-format json --model claude-opus-4-6-20250715`
- D) `--non-interactive --ci-mode`

<details>
<summary>Resposta</summary>

**B)** A flag `-p` e o **minimo obrigatorio** - sem ela, o job pendurado. `--output-format json` e recomendado mas nao obrigatorio. `--verbose` (A) nao e necessario. `--non-interactive` e `--ci-mode` (D) nao existem - a flag correta e `-p` ou `--print`.

</details>

---

## Checkpoint Feynman

Sem consultar o material:

1. **Complete**: "No CI, sem a flag `___`, o job ___________."
2. **Desenhe**: Um pipeline de CI com Claude que faz review de PR, incluindo: checkout, instalacao, review com output JSON, e publicacao do resultado.
3. **Explique a um junior**: Por que voce nao deve pedir ao Claude para "corrigir os bugs que voce encontrou" na mesma sessao de CI?

Se conseguiu os tres, voce dominou o TS 3.6.
