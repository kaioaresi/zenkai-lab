# Modulo 15 - Prompting Avancado e Boas Praticas

> Domine as tecnicas que maximizam sua produtividade: prompting efetivo, anti-padroes, workflows por tipo de tarefa, e otimizacao de performance

---

## Objetivos de Aprendizado

Ao final deste modulo, voce sera capaz de:

- Aplicar os 4 principios fundamentais do uso efetivo do Claude Code
- Escrever prompts especificos que produzem resultados consistentes
- Identificar e evitar os 5 anti-padroes mais comuns
- Aplicar workflows otimizados para cada tipo de tarefa
- Gerenciar sessoes de forma eficiente
- Otimizar CLAUDE.md para maximo impacto
- Usar extended thinking estrategicamente
- Configurar o ambiente para performance maxima

---

## 15.1 Os 4 Principios Fundamentais

Estes principios sao a base de todo uso efetivo do Claude Code. Internalize-os antes de aprender tecnicas especificas.

### Principio 1: Contexto e seu Gargalo

A janela de contexto (200k tokens) e um recurso **finito e precioso**. Tudo que o Claude processa -- arquivos lidos, outputs de comandos, historico da conversa, instrucoes -- consome tokens do mesmo pool.

**Implicacoes praticas:**

```
# Ruim: acumular lixo no contexto
> Leia todos os 50 arquivos em src/
> Agora me explique como funciona o auth

# Bom: ser cirurgico
> Explique como funciona a autenticacao.
> Os arquivos relevantes provavelmente estao em src/auth/ ou src/middleware/

# Melhor: delegar pesquisa a subagente
> Use o Explore para mapear o sistema de autenticacao e me retorne um resumo
```

**Metricas para monitorar:**
```
> /context       # Ver uso atual da janela
> /cost          # Ver custo acumulado
```

**Quando agir:**
| Contexto usado | Acao |
|----------------|------|
| < 30% | Confortavel, continue trabalhando |
| 30-60% | Comece a ser seletivo |
| 60-80% | Use `/compact` ou `/clear` |
| > 80% | `/clear` e comece nova sessao |

### Principio 2: Verificacao Habilita Autonomia

Quanto mais formas de verificar voce da ao Claude, mais autonomia ele pode ter com seguranca.

```
# Baixa autonomia (voce precisa verificar tudo)
> Crie uma funcao de validacao de email

# Media autonomia (Claude pode testar)
> Crie uma funcao de validacao de email. Execute npm test para verificar.

# Alta autonomia (Claude tem todo o feedback loop)
> Crie uma funcao de validacao de email em src/utils/validate.ts.
  Siga o padrao de HotDogValidator.ts.
  Execute npm test -- validate para verificar.
  Execute npm run lint para garantir formatacao.
  O teste deve cobrir: emails validos, invalidos, edge cases (unicode, +alias, subdomains).
```

**Regra**: Sempre inclua no prompt **como** o Claude pode verificar se o resultado esta correto.

### Principio 3: Separe Pesquisa de Implementacao

Nao peca ao Claude para pesquisar E implementar na mesma respiracao. Isso polui o contexto com informacao que nao sera mais necessaria.

```
# Ruim: tudo junto
> Descubra como funciona o sistema de pagamentos e refatore para usar Strategy pattern

# Bom: separar em etapas
# Etapa 1: Pesquisa (Plan Mode ou subagente)
> /plan
> Como funciona o sistema de pagamentos? Mapeie os componentes.

# Etapa 2: Implementacao (baseada no conhecimento)
> Baseado no mapeamento, refatore PaymentService para usar Strategy pattern.
  Os strategies sao: StripeStrategy, PayPalStrategy, PIXStrategy.
  Cada um implementa a interface PaymentStrategy.
```

Ou com subagentes:

```
> Use o Explore para mapear o sistema de pagamentos.
> [resultado volta resumido]
> Agora refatore usando Strategy pattern baseado no mapeamento.
```

### Principio 4: Configure seu Ambiente

Cada minuto investido em configuracao (CLAUDE.md, skills, hooks, agentes) economiza **horas** de prompting repetitivo.

```
# Sem configuracao (repetir toda sessao):
> Sempre use bun ao inves de npm
> Siga o padrao TypeScript strict
> Execute testes antes de commit
> Use Conventional Commits
> Imports absolutos com @/

# Com configuracao (automatico toda sessao):
# CLAUDE.md:
Build: bun run build
Test: bun test
Lint: bun run lint
Use TypeScript strict mode. Imports absolutos com @/.
Commits: Conventional Commits (feat:, fix:, chore:).
```

---

## 15.2 Prompting Efetivo

### Anatomia de um Bom Prompt

```
[CONTEXTO] + [TAREFA ESPECIFICA] + [PADRAO A SEGUIR] + [VERIFICACAO] + [CRITERIO DE SUCESSO]
```

### 1. Seja Especifico

```
# Vago (resultado imprevisivel)
> Adicione validacao

# Especifico (resultado previsivel)
> Adicione validacao de input na funcao createUser em src/api/users.ts:
  - name: string, 2-100 chars, sem caracteres especiais
  - email: formato valido com regex
  - password: minimo 8 chars, 1 maiuscula, 1 numero, 1 especial
  Retorne 400 com mensagem descritiva se invalido.
```

### 2. De Contexto

```
# Sem contexto (Claude precisa adivinhar)
> Corrija o bug de login

# Com contexto (Claude sabe exatamente o que fazer)
> Usuarios reportam que nao conseguem logar com email+senha.
  Erro no console: "TypeError: user.comparePassword is not a function"
  O bug esta provavelmente em src/auth/login.ts ou src/models/User.ts.
  O User model deveria ter o metodo comparePassword via bcrypt.
```

### 3. Referencie Padroes Existentes

```
# Sem referencia (Claude inventa um padrao)
> Crie endpoint para deletar usuarios

# Com referencia (Claude segue o padrao existente)
> Crie endpoint DELETE /api/users/:id seguindo o padrao de src/api/products.ts.
  Mesmo formato de resposta, mesmo middleware de autenticacao, mesmo error handling.
```

### 4. Inclua Verificacao

```
# Sem verificacao (voce precisa checar manualmente)
> Corrija o memory leak no worker

# Com verificacao (Claude verifica sozinho)
> Corrija o memory leak no worker.
  Verifique executando:
  - node --max-old-space-size=256 scripts/stress-test.js
  - Monitore com process.memoryUsage() a cada 1000 iteracoes
  O uso de memoria deve estabilizar, nao crescer indefinidamente.
```

### 5. Defina Criterios de Sucesso

```
# Sem criterio (como saber se terminou?)
> Otimize a performance

# Com criterio (mensuravel)
> Otimize o endpoint GET /api/products/search:
  - Atualmente: ~800ms para 10k produtos
  - Meta: < 200ms para 10k produtos
  - Metrica: medir com `time curl localhost:3000/api/products/search?q=widget`
  - Nao pode quebrar testes existentes
```

### Tabela de Referencia Rapida

| Tipo de Tarefa | Elementos do Prompt |
|----------------|-------------------|
| **Bug fix** | Sintoma + erro exato + arquivos suspeitos + como reproduzir |
| **Feature** | Requisitos + padrao a seguir + verificacao + criterio |
| **Refactoring** | Motivacao + padrao alvo + arquivos afetados + testes que devem passar |
| **Review** | Diff ou arquivos + criterios de revisao + formato de saida |
| **Exploracao** | Pergunta especifica + area do codebase + profundidade desejada |

---

## 15.3 Os 5 Anti-padroes

### Anti-padrao 1: Kitchen Sink Session

**Sintoma**: Uma sessao que acumula tarefas nao relacionadas por horas.

```
# Sessao que comecou as 9h
> Corrija o bug de login           (auth)
> Adicione pagina de settings      (UI)
> Otimize queries do dashboard     (database)
> Atualize o README                (docs)
> Configure deploy no Railway      (infra)
```

**Problema**: O contexto esta cheio de informacao de 5 dominios diferentes. O Claude comeca a misturar conceitos e ignorar instrucoes.

**Solucao**:

```
# Uma sessao por tarefa
claude            # Sessao 1: bug de login
> /clear
claude            # Sessao 2: pagina de settings
> /clear
```

Ou use `/clear` entre tarefas:

```
> Corrija o bug de login
> [concluido]
> /clear
> Adicione pagina de settings
> [concluido]
> /clear
```

### Anti-padrao 2: CLAUDE.md Gigante

**Sintoma**: CLAUDE.md com 500+ linhas tentando documentar TUDO.

```markdown
# CLAUDE.md com 500 linhas incluindo:
- Historia completa do projeto
- Documentacao de toda a API
- Guia de estilo de 100 linhas
- Biografia de cada membro do time
- Descricao de cada endpoint
- Changelog dos ultimos 6 meses
```

**Problema**: O Claude tem tanta informacao que as instrucoes criticas se perdem no ruido.

**Solucao**: CLAUDE.md < 200 linhas. Mova detalhes para skills, rules, ou documentacao externa:

```markdown
# CLAUDE.md (conciso, < 200 linhas)
## Comandos
- Build: bun run build
- Test: bun test
- Lint: bun run lint

## Estilo
- TypeScript strict, imports absolutos @/
- Conventional Commits: feat:, fix:, chore:

## Arquitetura
- API: src/api/ (Express + Zod validation)
- DB: src/models/ (Prisma ORM)
- Testes: co-locados (*.test.ts)

## Regras Criticas
- NUNCA commite secrets
- SEMPRE execute testes antes de commit
- PRs requerem review
```

### Anti-padrao 3: Trust-Then-Verify Gap

**Sintoma**: Aceitar tudo que o Claude faz sem verificar, e descobrir problemas muito depois.

```
> Refatore todo o sistema de autenticacao
> [Claude faz 30 edits]
> Parece bom, obrigado!
# ...2 dias depois, testes estao quebrando
```

**Problema**: Sem verificacao em tempo real, erros se acumulam.

**Solucao**: Verificacao incremental:

```
> Refatore o sistema de autenticacao.
  Apos cada grupo de mudancas, execute bun test.
  Se algum teste falhar, corrija antes de continuar.
  No final, execute toda a suite de testes.
```

Ou use hooks para verificacao automatica:

```json
{
  "hooks": {
    "PostToolUse": [{
      "matcher": "Edit|Write",
      "hooks": [{"type": "command", "command": ".claude/hooks/run-related-tests.sh"}]
    }]
  }
}
```

### Anti-padrao 4: Exploracao Infinita

**Sintoma**: O Claude le arquivo apos arquivo indefinidamente sem convergir para uma resposta.

```
> Como funciona o sistema de pagamentos?
Claude: Deixe-me ler src/payments/... [le 20 arquivos]
        Deixe-me ler src/billing/... [le 15 arquivos]
        Deixe-me ler src/orders/... [le 10 arquivos]
        Deixe-me ler tests/... [le 25 arquivos]
        [contexto 95% cheio]
        Hmm, e um sistema complexo...
```

**Problema**: O Claude entra em modo de exploracao sem limite, consumindo todo o contexto.

**Solucao**: Usar subagentes para pesquisa ou limitar o escopo:

```
# Com subagente (contexto principal preservado)
> Use o Explore para mapear o sistema de pagamentos.
  Retorne: componentes principais, fluxo de dados, dependencias.

# Com escopo limitado
> Explique o fluxo de checkout em src/payments/checkout.ts.
  NAO explore outros arquivos a menos que sejam imports diretos.
```

### Anti-padrao 5: Correcao em Loop

**Sintoma**: O Claude tenta corrigir um erro, cria outro, tenta corrigir esse, cria outro...

```
> Corrija o teste de login
Claude: [edita auth.ts]
> Os testes ainda falham
Claude: [edita auth.ts de novo]
> Agora outros testes quebraram
Claude: [edita mais coisas]
> Piorou...
```

**Problema**: O Claude esta preso em um ciclo de tentativa e erro sem entender a causa raiz.

**Solucao**: Pare, limpe, reformule:

```
> /clear
> O teste de login em tests/auth.test.ts esta falhando.
  ANTES de editar qualquer coisa:
  1. Execute o teste e capture o output completo
  2. Leia o codigo do teste para entender o que ele espera
  3. Leia o codigo testado para entender o que ele faz
  4. Identifique a CAUSA RAIZ da divergencia
  5. EXPLIQUE a causa antes de corrigir
  6. Faca a correcao MINIMA necessaria
  7. Execute o teste para confirmar
```

---

## 15.4 Workflows por Tipo de Tarefa

### Workflow: Nova Feature

```
# 1. PLANEJAR (Plan Mode ou subagente)
> /plan
> Preciso implementar [feature].
  Requisitos: [lista]
  Quais arquivos precisam ser criados/modificados?
  Qual a ordem de implementacao?

# 2. IMPLEMENTAR (sair do Plan Mode)
> Implemente a feature seguindo o plano.
  Comece por [primeiro item do plano].
  Siga o padrao de [arquivo existente similar].

# 3. TESTAR
> Execute os testes. Corrija quaisquer falhas.
  Adicione testes para os novos cenarios se necessario.

# 4. REVISAR
> Revise todas as mudancas (git diff).
  Verifique: error handling, edge cases, tipos, imports.

# 5. COMMITAR
> Commite as mudancas com mensagem Conventional Commits.
  Execute lint antes do commit.
```

### Workflow: Bug Fix

```
# 1. REPRODUZIR
> O bug e: [descricao do sintoma]
  Erro: [mensagem de erro exata]
  Para reproduzir: [passos]
  Execute e confirme que o erro acontece.

# 2. LOCALIZAR
> O erro provavelmente esta em [area].
  Use grep para buscar [padrao relevante].
  Identifique o arquivo e linha exatos.

# 3. CAUSA RAIZ
> ANTES de corrigir, explique a causa raiz.
  Por que o codigo atual esta errado?
  Qual a correcao minima necessaria?

# 4. CORRIGIR
> Aplique a correcao.
  Execute o teste que reproduz o bug.
  Execute toda a suite para garantir nao-regressao.

# 5. PREVENIR
> Adicione teste que previne regressao deste bug.
  O teste deve falhar sem o fix e passar com ele.
```

### Workflow: Code Review

```
# 1. OBTER DIFF
> Mostre o diff do PR (ou git diff main...HEAD)

# 2. ANALISAR (criterios especificos)
> Revise focando em:
  - Seguranca: SQL injection, XSS, secrets, auth bypass
  - Performance: N+1, loops desnecessarios, cache
  - Correctness: logica, edge cases, error handling
  - Style: naming, formatacao, imports
  - Tests: cobertura, edge cases

# 3. RELATORIO
> Formato: Criticos / Avisos / Sugestoes
  Com localizacao exata (arquivo:linha)
```

### Workflow: Refactoring

```
# 1. ENTENDER (subagente ou Plan Mode)
> Use o Explore para mapear como [modulo] funciona.
  Quais sao os componentes? Quais as dependencias?
  Quais testes cobrem este modulo?

# 2. PLANEJAR
> Quero refatorar para [padrao alvo].
  Motivacao: [por que].
  Crie um plano passo a passo.
  Cada passo deve ser testavel independentemente.

# 3. IMPLEMENTAR (passo a passo)
> Execute o passo 1 do plano.
  Depois de cada passo, execute os testes.
  NAO avance para o proximo passo se algum teste falhar.

# 4. VERIFICAR
> Execute toda a suite de testes.
  Compare performance antes vs depois (se aplicavel).
  git diff para revisao final.
```

---

## 15.5 Session Management

### /rename - Nomear Sessoes

```
> /rename auth-bug-fix
# Facilita encontrar sessoes depois

# Convencoes de nome:
# tipo-descricao: bug-login, feat-notifications, refactor-api
```

### /clear - Limpar entre Tarefas

```
> [concluiu tarefa 1]
> /clear
> [comeca tarefa 2 com contexto limpo]
```

### /compact - Comprimir sem Perder Tudo

```
> /compact
# Comprime o historico mantendo informacoes essenciais
# Use quando:
# - Contexto > 60%
# - Tarefa ainda nao terminou
# - Nao quer perder o progresso
```

### /rewind - Voltar no Tempo

```
> /rewind
# Mostra checkpoints da sessao
# Selecione um ponto para voltar
# Util quando o Claude foi para direcao errada
```

### /resume - Retomar Sessoes

```bash
# Listar sessoes recentes
claude --resume

# Retomar sessao por nome
claude -r "auth-bug-fix"

# Continuar a sessao mais recente
claude -c
```

### Checkpoints Mentais

Antes de operacoes grandes, crie um "checkpoint mental":

```
> Antes de comecar a refatorar, confirme:
  - Todos os testes passam atualmente? (execute bun test)
  - Qual o estado do git? (execute git status)
  - Estamos na branch correta? (execute git branch --show-current)

> [Claude confirma tudo OK]
> Agora comece a refatorar.
```

---

## 15.6 CLAUDE.md Best Practices

### Clareza > Completude

```markdown
# BOM: Claro e acionavel
## Comandos
- Test: `bun test`
- Build: `bun run build`
- Lint: `bun run lint` (executar antes de commits)

# RUIM: Completo mas verboso
## Comandos de Teste
Para executar os testes do projeto, utilizamos o Bun como test runner.
O Bun foi escolhido em 2024 como substituto do Jest devido a performance
superior (3x mais rapido em media). Os testes estao organizados em...
[mais 30 linhas que ninguem le]
```

### Menos de 200 Linhas

| Conteudo | Fica no CLAUDE.md? | Alternativa |
|----------|--------------------|-------------|
| Build/test commands | Sim | - |
| Regras de estilo **que diferem** do padrao | Sim | - |
| Convencoes de git | Sim | - |
| Decisoes arquiteturais importantes | Sim (resumo) | `.claude/rules/architecture.md` |
| Documentacao de API | Nao | Skill ou docs/ |
| Guia de estilo completo | Nao | `.claude/rules/style.md` |
| Tutorial de onboarding | Nao | README.md |
| Changelog | Nao | CHANGELOG.md |
| Informacao que muda frequentemente | Nao | Variavel de ambiente ou skill |

### Somente Informacao Project-Specific

```markdown
# BOM: Info que Claude nao consegue inferir do codigo
- Usamos feature flags via LaunchDarkly (NAO processo.env)
- O endpoint /api/legacy/* e mantido para compatibilidade, nao modificar
- Testes E2E rodam contra staging, nao dev local

# RUIM: Info que Claude ja sabe
- Use funcoes puras quando possivel
- Escreva codigo limpo e legivel
- Trate erros adequadamente
- Use nomes descritivos para variaveis
```

### Mover Conteudo para Rules quando CLAUDE.md Inchar

```
.claude/rules/
├── code-style.md          # Convencoes de formatacao
├── testing.md             # Requisitos de teste
├── api-design.md          # Padroes de API
├── security.md            # Diretrizes de seguranca
└── database.md            # Convencoes de banco
```

Rules com frontmatter condicional:

```yaml
# .claude/rules/api-design.md
---
paths:
  - "src/api/**/*.ts"
  - "src/routes/**/*.ts"
---

## Padroes de API
- Respostas sempre no formato: { data, error, meta }
- Validacao com Zod schemas
- Rate limiting em todos os endpoints publicos
- Autenticacao via Bearer token no header
```

---

## 15.7 Extended Thinking

Extended thinking permite que o Claude "pense mais profundamente" antes de responder, usando tokens de raciocinio.

### Quando Usar MAIS Extended Thinking

| Cenario | Por que |
|---------|---------|
| Decisoes arquiteturais | Precisa avaliar tradeoffs complexos |
| Debugging sutil | Causa raiz nao e obvia |
| Algoritmos complexos | Precisa raciocinar sobre corretude |
| Seguranca critica | Nao pode ter falsos negativos |
| Planejamento de larga escala | Muitas dependencias e ordem importa |

```bash
# Configurar thinking alto
claude --model opus
> /config
# Ajustar thinking tokens para alto

# Ou via variavel
export MAX_THINKING_TOKENS=20000
```

### Quando Usar MENOS Extended Thinking

| Cenario | Por que |
|---------|---------|
| Tarefas simples e bem definidas | Nao precisa de raciocinio profundo |
| Edicoes de formatacao | Mecanico, nao requer pensamento |
| Busca de informacao | Read/Grep sao suficientes |
| Geracao de boilerplate | Template, nao raciocinio |
| Batch processing | Volume > profundidade |

```bash
# Usar Haiku ou Sonnet para tarefas simples
claude --model haiku
> Formate todos os imports em src/
```

### Effort Level (Opus)

```
# Low: tarefas simples, respostas rapidas
# Medium: maioria das tarefas (padrao)
# High: tarefas complexas que requerem raciocinio profundo
```

---

## 15.8 Dicas Avancadas

### 1. Subagentes para Isolar Pesquisa

```
# Pesquisa nao polui contexto principal
> Use o Explore para entender como o sistema de cache funciona.
> [resultado: "O cache usa Redis com TTL de 1h, implementado em src/cache/..."]
> Baseado nisso, otimize o TTL para 15 minutos nos endpoints de busca.
```

### 2. Plan Mode para Tarefas Complexas

```
> /plan
> Preciso migrar de Express para Fastify.
  Qual o plano? Quais riscos? Qual a ordem?

> [Claude analisa em modo read-only, cria plano]
> [Voce revisa e ajusta o plano]

> /plan off
> Execute o plano, comecando pelo passo 1.
```

### 3. Delegacao Eficiente

```
# Ineficiente: tudo na conversa principal
> Pesquise o bug, crie o fix, escreva testes, atualize docs

# Eficiente: delegacao paralela
> 1. Use o debugger para investigar o bug
> 2. [resultado volta]
> 3. Implemente o fix baseado na investigacao
> 4. [subagente de testes] Escreva testes para o fix
> 5. [subagente de docs] Atualize a documentacao
```

### 4. Checkpoints Estrategicos

```
# Antes de operacoes grandes
> Confirme que tudo esta verde:
  - git status (limpo?)
  - bun test (todos passam?)
  - bun run build (compila?)

# Apos grupos de mudancas
> Verifique: bun test && bun run lint
  Se tudo OK, continue. Se nao, corrija antes de prosseguir.
```

### 5. Referencia por Exemplo

```
# Ao inves de descrever o padrao, aponte para um exemplo
> Crie o endpoint POST /api/notifications seguindo EXATAMENTE o padrao
  de src/api/products/create.ts. Mesmo tratamento de erro, mesma validacao,
  mesmo formato de resposta.
```

### 6. Prompt Incremental

```
# Ao inves de um prompt gigante, va em etapas
> Passo 1: Crie a interface NotificationService
> [verifica]
> Passo 2: Implemente EmailNotification
> [verifica]
> Passo 3: Implemente PushNotification
> [verifica]
> Passo 4: Integre no endpoint
> [verifica]
```

---

## 15.9 Performance Optimization

### /context Profiling

```
> /context

Uso da Janela de Contexto:
  Total: 42% (84,000 / 200,000 tokens)

  Breakdown:
  - System prompts: 5,000 tokens (2.5%)
  - CLAUDE.md: 3,000 tokens (1.5%)
  - Historico de conversa: 45,000 tokens (22.5%)
  - Ferramentas carregadas: 8,000 tokens (4%)
  - MCP tools: 12,000 tokens (6%)
  - Outputs de comandos: 11,000 tokens (5.5%)
```

Baseado no profiling:

| Item | Se alto | Acao |
|------|---------|------|
| Historico | > 30% | `/compact` ou `/clear` |
| CLAUDE.md | > 5% | Reduzir, mover para rules |
| MCP tools | > 10% | Habilitar Tool Search |
| Outputs | > 10% | Limitar outputs com `--max-turns` |

### Otimizacao Iterativa

```
# Sessao 1: Identifique gargalos
> /context  # Ver uso

# Sessao 2: Otimize
# - Reduza CLAUDE.md
# - Habilite Tool Search para MCP
# - Use subagentes para pesquisa

# Sessao 3: Verifique melhoria
> /context  # Comparar
```

### Configuracoes de Performance

```json
// settings.json otimizado
{
  "env": {
    "ENABLE_TOOL_SEARCH": "auto:5",
    "MAX_MCP_OUTPUT_TOKENS": "25000",
    "CLAUDE_AUTOCOMPACT_PCT_OVERRIDE": "80"
  }
}
```

---

## 15.10 Team Collaboration

### CLAUDE.md Compartilhado

```markdown
# CLAUDE.md (versionado no git)
# Este arquivo e mantido por todo o time.
# Antes de editar, discuta com o time.

## Comandos (validados pelo CI)
- Build: bun run build
- Test: bun test
- Lint: bun run lint
- Deploy staging: bun run deploy:staging

## Convencoes do Time
- Branches: feature/<ticket>-<descricao>
- Commits: Conventional Commits
- PRs: requerem 1 review + CI verde
- Merge: squash merge na main

## Arquitetura (atualizado em 2025-12)
- Monorepo com Turborepo
- packages/api: Express + Prisma
- packages/web: Next.js + React
- packages/shared: tipos e utils compartilhados
```

### Team Skills Compartilhadas

```
.claude/skills/
├── team-pr-review/          # Review padronizado
│   └── SKILL.md
├── team-bug-report/         # Template de bug report
│   └── SKILL.md
├── team-deploy-checklist/   # Checklist de deploy
│   └── SKILL.md
└── team-onboarding/         # Onboarding de novos membros
    └── SKILL.md
```

### Hooks para Consistencia

```json
// .claude/settings.json (compartilhado)
{
  "hooks": {
    "PreToolUse": [{
      "matcher": "Edit|Write",
      "hooks": [{
        "type": "command",
        "command": ".claude/hooks/ensure-types.sh"
      }]
    }],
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

### Onboarding de Novos Membros

Crie uma skill de onboarding:

```markdown
<!-- .claude/skills/team-onboarding/SKILL.md -->
---
name: team-onboarding
description: Orienta novos membros do time sobre o projeto
---

## Bem-vindo ao Projeto!

### Primeiros Passos
1. Clone o repositorio
2. Execute `bun install`
3. Copie `.env.example` para `.env` e configure
4. Execute `bun test` para verificar que tudo funciona
5. Leia o CLAUDE.md para entender as convencoes

### Arquitetura
!`tree -L 2 -I 'node_modules|dist|.git'`

### Dependencias Principais
!`cat package.json | jq '.dependencies'`

### Testes
!`bun test --reporter summary 2>&1 | tail -5`

### Perguntas Frequentes
- Como rodar localmente? `bun run dev`
- Como criar PR? `gh pr create`
- Onde ficam os testes? Co-locados: `*.test.ts`
```

---

## Lab 15 - Pratica com Prompting Avancado

### Exercicio 1: Prompt Vago vs Especifico

```
# 1. Prompt vago
> Melhore o codigo em src/

# 2. Prompt especifico
> No arquivo src/utils/validate.ts, funcao validateEmail:
  - Adicione validacao de formato com regex RFC 5322
  - Adicione verificacao de dominio permitido (lista: gmail.com, outlook.com, empresa.com)
  - Retorne { valid: boolean, error?: string }
  - Execute bun test -- validate para verificar

# 3. Compare: qual produziu melhor resultado? Menos tokens?
> /cost
```

### Exercicio 2: Workflow de Bug Fix

```
# Simule um bug fix seguindo o workflow completo:
# 1. Reproduzir
> O teste X esta falhando. Execute e confirme.

# 2. Localizar
> Identifique o arquivo e linha exatos do problema.

# 3. Causa raiz
> ANTES de corrigir, explique a causa raiz.

# 4. Corrigir
> Aplique a correcao minima. Execute o teste.

# 5. Prevenir
> Adicione teste de regressao.
```

### Exercicio 3: Separar Pesquisa de Implementacao

```
# 1. Pesquisa com subagente
> Use o Explore para mapear [area do codigo]. Retorne:
  - Componentes principais
  - Dependencias
  - Padroes usados

# 2. Implementacao com contexto limpo
> Baseado no mapeamento, implemente [tarefa].
```

### Exercicio 4: Anti-padrao Kitchen Sink

```
# Teste a diferenca:

# Sessao 1 (kitchen sink): Faca 3 tarefas diferentes sem /clear
# Observe a qualidade na terceira tarefa

# Sessao 2 (limpa): Use /clear entre cada tarefa
# Observe a qualidade na terceira tarefa

# Compare qualidade e tokens gastos
```

### Exercicio 5: CLAUDE.md Otimizado

```
# 1. Verifique o tamanho do seu CLAUDE.md
wc -l CLAUDE.md

# 2. Se > 200 linhas, otimize:
#    - Mova detalhes para .claude/rules/
#    - Remova obviedades
#    - Use /init para gerar versao otimizada

# 3. Teste: o Claude ainda segue as regras criticas?
```

### Exercicio 6: Extended Thinking Comparativo

```
# 1. Tarefa complexa com Haiku
> [tarefa de debugging complexo] (com haiku)

# 2. Mesma tarefa com Opus + alto thinking
> [mesma tarefa] (com opus)

# 3. Compare: qualidade, tempo, custo
> /cost
```

### Exercicio 7: Performance Profiling

```
# 1. Faca /context no inicio da sessao
> /context

# 2. Trabalhe por 15-20 minutos

# 3. Faca /context novamente
> /context

# 4. Identifique o que mais consome contexto
# 5. Otimize: /compact, tool search, subagentes
```

### Checklist de Conclusao

- [ ] Escrever prompt seguindo a anatomia: contexto + tarefa + padrao + verificacao + criterio
- [ ] Identificar pelo menos 2 anti-padroes em seu uso atual
- [ ] Aplicar workflow completo de bug fix
- [ ] Aplicar workflow completo de nova feature
- [ ] Usar /clear entre tarefas diferentes
- [ ] Usar /compact quando contexto > 60%
- [ ] Separar pesquisa de implementacao (subagente ou Plan Mode)
- [ ] Verificar CLAUDE.md < 200 linhas
- [ ] Usar /context para profiling de performance
- [ ] Comparar resultado de prompt vago vs especifico

---

## Resumo: Checklist do Power User

Use esta checklist como referencia rapida para uso diario:

```
ANTES de cada sessao:
[ ] Estou no diretorio correto do projeto?
[ ] CLAUDE.md esta atualizado?
[ ] Qual modelo devo usar para esta tarefa?

DURANTE a sessao:
[ ] Estou sendo especifico nos prompts?
[ ] Estou incluindo verificacao nos pedidos?
[ ] Estou monitorando /context periodicamente?
[ ] Estou usando /clear entre tarefas diferentes?
[ ] Estou usando subagentes para pesquisa?

APOS a sessao:
[ ] As mudancas foram testadas?
[ ] As mudancas foram commitadas?
[ ] Preciso atualizar CLAUDE.md com algo novo?
[ ] Preciso criar skill/hook para automatizar algo repetitivo?
```

---

> "A produtividade maxima nao vem de prompts melhores. Vem de um ambiente bem configurado onde prompts simples produzem resultados excelentes."

---

> **Parabens!** Voce completou o **Nivel 03 - Avancado** do treinamento Claude Code. Avance para o **Nivel 04 - Pratico** para aplicar tudo em projetos reais.
