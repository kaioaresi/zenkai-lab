# Modulo 18 - Projeto Final: Aplicando Todos os Conceitos

> Demonstre dominio completo do Claude Code construindo um projeto real que utiliza TODOS os 17 modulos anteriores

---

## Objetivo do Modulo

Este e o **projeto capstone** do treinamento. Aqui voce vai construir um projeto real e completo que demonstra dominio de **todos os conceitos** aprendidos nos 17 modulos anteriores. Nao se trata de um exercicio guiado passo a passo -- voce tera autonomia para tomar decisoes arquiteturais, escolher abordagens e resolver problemas, usando Claude Code como seu parceiro de engenharia.

O projeto sugerido e um **SaaS Dashboard** (painel administrativo) com funcionalidades reais: autenticacao, real-time, API, testes, CI/CD, e todos os recursos avancados do Claude Code que voce aprendeu.

Ao final deste modulo, voce tera:

- Um projeto completo que funciona como portfolio profissional
- Evidencia pratica de dominio de cada conceito do treinamento
- Um template reutilizavel de configuracao Claude Code para projetos futuros
- Confianca para usar Claude Code em projetos de producao

**Tempo estimado**: 8-12 horas (dividir em 3-4 sessoes)

---

## Pre-requisitos

- **Todos os 17 modulos anteriores concluidos** (especialmente os labs praticos)
- Experiencia com pelo menos um framework web (React, Next.js, Vue, etc.)
- Familiaridade com banco de dados relacional
- Conta em: GitHub, Supabase (ou outro DB), Vercel/Netlify, Stripe (opcional)
- Claude Code instalado, autenticado e com plano que suporte uso moderado

---

## Checklist de Competencias a Demonstrar

Cada item abaixo corresponde a um modulo do treinamento. O projeto final deve demonstrar **todos** eles:

### Nivel 1 - Fundamentos (Modulos 01-03)

| # | Competencia | Modulo | Como Demonstrar |
|---|-------------|--------|-----------------|
| 1 | Instalacao e uso basico do Claude Code | 01 | Usar Claude Code ao longo de todo o projeto |
| 2 | Integracao com IDE | 02 | Usar terminal + VS Code/JetBrains com `/ide` |
| 3 | Gestao de tokens e contexto | 03 | Usar `/cost`, `/context`, `/compact`, `/clear` entre tarefas. Trocar modelo quando apropriado |

### Nivel 2 - Intermediario (Modulos 04-08)

| # | Competencia | Modulo | Como Demonstrar |
|---|-------------|--------|-----------------|
| 4 | CLAUDE.md efetivo | 04 | Arquivo < 200 linhas, com comandos, arquitetura, padroes, git conventions |
| 5 | Diretorio .claude/ completo | 05 | settings.json, rules/, skills/, agents/, .mcp.json |
| 6 | Modos de permissao | 06 | Usar Plan Mode para explorar, Default para implementar, permissoes configuradas |
| 7 | Comandos slash e CLI | 07 | `/init`, `/compact`, `/clear`, `/model`, modo nao-interativo para automacao |
| 8 | Skills customizadas | 08 | Minimo 3 skills criadas para o projeto |

### Nivel 3 - Avancado (Modulos 09-15)

| # | Competencia | Modulo | Como Demonstrar |
|---|-------------|--------|-----------------|
| 9 | MCP servers | 09 | Pelo menos 2 servers configurados (ex: GitHub, database) |
| 10 | Subagentes | 10 | Pelo menos 2 subagentes customizados (reviewer, debugger, tester, etc.) |
| 11 | Hooks de automacao | 11 | Pelo menos 3 hooks (format, protect, notify ou similar) |
| 12 | Worktrees | 12 | Usar worktree para pelo menos uma feature paralela |
| 13 | Agent teams | 13 | Usar team para pelo menos uma tarefa complexa |
| 14 | Prompting avancado | 14-15 | Aplicar padroes de prompting efetivo em todo o projeto |
| 15 | TDD workflow | 14-15 | Pelo menos 2 features desenvolvidas com test-first |

---

## O Projeto: SaaS Dashboard

### Descricao

Construa um **dashboard de gerenciamento** para um SaaS ficticio ou real. O dashboard deve ter:

- **Autenticacao** de usuarios com diferentes roles (admin, user)
- **Dashboard** com metricas e graficos em tempo real
- **CRUD** de pelo menos uma entidade principal
- **API REST** com validacao e documentacao
- **Real-time** updates via WebSocket ou SSE
- **Pagamentos** (opcional, mas recomendado)
- **Deploy** automatizado com CI/CD

### Sugestoes de Dominio

Escolha o dominio que mais te interessa:

| Dominio | Entidade Principal | Metricas |
|---------|-------------------|----------|
| Helpdesk | Tickets de suporte | Tempo medio de resposta, tickets abertos/fechados |
| Analytics | Eventos de tracking | Pageviews, usuarios ativos, conversao |
| E-commerce | Pedidos | Vendas, ticket medio, produtos populares |
| DevOps | Deploys/Incidentes | Uptime, deploys por dia, MTTR |
| Financeiro | Transacoes | Receita, despesas, fluxo de caixa |
| CRM | Contatos/Deals | Pipeline, conversao, receita estimada |
| Educacao | Cursos/Alunos | Matriculas, conclusao, satisfacao |

### Stack Recomendada

| Camada | Opcao Principal | Alternativas |
|--------|----------------|--------------|
| Frontend | Next.js 14 (App Router) | Nuxt, SvelteKit, Remix |
| Linguagem | TypeScript | JavaScript |
| Estilo | Tailwind CSS | CSS Modules, Styled Components |
| Auth | Supabase Auth | NextAuth, Clerk, Auth0 |
| Database | PostgreSQL (Supabase) | PlanetScale, Neon, Railway |
| ORM | Supabase Client | Prisma, Drizzle |
| Real-time | Supabase Realtime | Socket.io, Pusher, Ably |
| Pagamentos | Stripe | LemonSqueezy, Paddle |
| Testes | Vitest + Testing Library | Jest, Playwright |
| Deploy | Vercel | Netlify, Railway, Fly.io |
| CI/CD | GitHub Actions | GitLab CI, CircleCI |

---

## Fase 1: Setup Profissional Completo

### 1.1 Criar Projeto

```bash
mkdir -p ~/projetos/saas-dashboard
cd ~/projetos/saas-dashboard
git init
claude
```

### 1.2 CLAUDE.md Otimizado

Crie um CLAUDE.md que demonstre dominio do Modulo 04. O arquivo deve ter **menos de 200 linhas** e incluir:

```
Crie um CLAUDE.md profissional para um projeto SaaS Dashboard com [seu dominio escolhido].

Requisitos do CLAUDE.md:
- Menos de 200 linhas (use @imports para detalhes)
- Secoes: Comandos, Arquitetura, Padroes de Codigo, Git, Testes, Deploy
- Referenciar: @.claude/rules/typescript.md, @.claude/rules/testing.md, @.claude/rules/api-design.md
- Incluir exemplos concretos de cada padrao
- Nao incluir obviedades que Claude infere do codigo
```

### 1.3 Diretorio .claude/ Completo

Configure **todo** o diretorio .claude/ de uma vez:

```
Configure o diretorio .claude/ completo para este projeto. Crie TODOS os seguintes arquivos:

1. .claude/settings.json:
   - Permissoes: allow para comandos de dev, deny para operacoes perigosas
   - Hooks (detalhados abaixo)
   - Variaveis de ambiente via env

2. .claude/rules/typescript.md:
   - TypeScript strict, sem any
   - Interfaces para objetos, types para unions
   - Async/await ao inves de .then()
   - Error handling com tipos customizados

3. .claude/rules/testing.md:
   - TDD: testes antes da implementacao para services
   - Padrao AAA (Arrange, Act, Assert)
   - Nomes em portugues
   - Minimo 70% cobertura em services e API routes
   - Mock de dependencias externas

4. .claude/rules/api-design.md:
   - REST conventions (GET list, POST create, PUT update, DELETE remove)
   - Response format: { data: T } ou { error: string, code: string }
   - Validacao com Zod em todo endpoint
   - Paginacao padrao: ?page=1&limit=20
   - Sorting: ?sort=created_at&order=desc

5. .claude/rules/security.md (condicional: paths: "src/app/api/**"):
   - Validar auth em todo endpoint protegido
   - Sanitizar inputs
   - Rate limiting em endpoints publicos
   - Nunca expor secrets no client
   - CORS configurado

6. .claude/.mcp.json:
   - GitHub MCP server
   - Database MCP server (se aplicavel)

7. .claude/.mcp.local.json (com placeholder para credenciais)
```

### 1.4 Skills Customizadas (Minimo 3)

```
Crie as seguintes skills em .claude/skills/:

SKILL 1: deploy
- Verificacoes pre-deploy (type check, lint, test, build)
- Deploy para preview ou producao
- Reporte com URL e status de cada verificacao

SKILL 2: db-migrate
- Criar migration SQL numerada
- Incluir RLS policies automaticamente
- Atualizar tipos TypeScript apos migration

SKILL 3: code-review
- Analisar diff atual ou de um PR
- Verificar: seguranca, performance, testes, acessibilidade
- Retornar: criticos, avisos, sugestoes
- Usar context: fork para nao poluir contexto principal

SKILL 4 (bonus): test-generator
- Receber path de um arquivo
- Analisar funcoes exportadas
- Gerar testes para cada funcao
- Incluir edge cases e cenarios de erro
```

### 1.5 Subagentes Customizados (Minimo 2)

```
Crie os seguintes subagentes em .claude/agents/:

AGENTE 1: code-reviewer
---
name: code-reviewer
description: Revisa codigo para qualidade, seguranca e boas praticas
tools: Read, Grep, Glob, Bash(git diff*)
model: sonnet
permissionMode: plan
---
Voce e um revisor de codigo senior especializado em TypeScript e Next.js.

Ao ser invocado:
1. Execute `git diff --cached` para ver mudancas staged (ou `git diff` para unstaged)
2. Para cada arquivo modificado:
   - Verifique qualidade do TypeScript (tipos, error handling)
   - Verifique seguranca (inputs nao validados, secrets expostos, SQL injection)
   - Verifique performance (queries N+1, re-renders desnecessarios)
   - Verifique se ha testes para o codigo novo
3. Retorne relatorio organizado por severidade:
   - CRITICO: deve corrigir antes de commit
   - AVISO: recomendado corrigir
   - SUGESTAO: melhoria opcional

AGENTE 2: debugger
---
name: debugger
description: Investiga e resolve bugs reportados
tools: Read, Grep, Glob, Bash
model: sonnet
---
Voce e um engenheiro de debugging especialista.

Ao receber a descricao de um bug:
1. Reproduza o problema (identifique os passos)
2. Localize a causa raiz no codigo
3. Proponha 2-3 solucoes possiveis com trade-offs
4. Recomende a melhor solucao
5. Sugira teste que previna regressao

AGENTE 3 (bonus): tester
---
name: tester
description: Executa testes e analisa cobertura
tools: Bash, Read, Grep
model: haiku
permissionMode: default
---
Voce e um engenheiro de QA automatizado.

Ao ser invocado:
1. Execute `npx vitest run --coverage`
2. Analise o relatorio de cobertura
3. Identifique arquivos criticos com cobertura < 70%
4. Para cada arquivo critico, sugira testes especificos a criar
5. Retorne: total de testes, passando, falhando, cobertura geral
```

### 1.6 Hooks de Automacao (Minimo 3)

```
Configure os seguintes hooks em .claude/settings.json:

HOOK 1: Auto-format apos edicoes
{
  "PostToolUse": [{
    "matcher": "Edit|Write",
    "hooks": [{
      "type": "command",
      "command": "jq -r '.tool_input.file_path // empty' | xargs -I {} npx prettier --write {}"
    }]
  }]
}

HOOK 2: Proteger arquivos sensiveis
{
  "PreToolUse": [{
    "matcher": "Edit|Write",
    "hooks": [{
      "type": "command",
      "command": ".claude/hooks/protect-files.sh"
    }]
  }]
}

Crie .claude/hooks/protect-files.sh que bloqueia edicao de:
- .env, .env.local, .env.production
- package-lock.json
- qualquer arquivo em .git/

HOOK 3: Notificacao quando Claude precisa atencao
{
  "Notification": [{
    "matcher": "",
    "hooks": [{
      "type": "command",
      "command": "notify-send 'Claude Code' 'Precisa da sua atencao' 2>/dev/null || echo 'Atencao necessaria'"
    }]
  }]
}

HOOK 4 (bonus): Re-injetar contexto apos compact
{
  "SessionStart": [{
    "matcher": "compact",
    "hooks": [{
      "type": "command",
      "command": "echo 'LEMBRETES: Use TypeScript strict. TDD para services. Rodar lint antes de commits. O projeto usa Supabase e Stripe.'"
    }]
  }]
}

HOOK 5 (bonus): Audit log de acoes
{
  "PostToolUse": [{
    "matcher": "Bash|Edit|Write",
    "hooks": [{
      "type": "command",
      "command": ".claude/hooks/audit-log.sh"
    }]
  }]
}

Crie .claude/hooks/audit-log.sh que loga em .claude/audit.log:
- Timestamp
- Ferramenta usada
- Arquivo afetado (se aplicavel)
- Tamanho da mudanca
```

### 1.7 Git Workflow Configurado

```
Configure o workflow git:

1. Crie .gitignore completo para o projeto
2. Faca o commit inicial com TUDO configurado:
   "feat: setup profissional completo com CLAUDE.md, .claude/, skills, agents, hooks"
3. Crie o repositorio no GitHub e faca push
4. Configure branch protection no GitHub (via gh CLI):
   - Requerer PR para merge na main
   - Requerer pelo menos 1 review
   - Requerer testes passando
```

---

## Fase 2: Implementacao Core

### 2.1 Planejamento com Plan Mode

Mude para Plan Mode e planeje a arquitetura:

```
Shift+Tab (Plan Mode)

Quero construir um SaaS Dashboard para [seu dominio]. Antes de implementar, preciso de um plano completo:

1. Arquitetura de dados: quais tabelas, relacoes, indices?
2. Arquitetura de componentes: quais paginas, layouts, componentes reutilizaveis?
3. API design: quais endpoints, request/response formats?
4. Autenticacao: quais roles, permissoes, middleware?
5. Real-time: quais dados precisam de atualizacao em tempo real?
6. Ordem de implementacao: quais dependencias entre features?

Crie um plano detalhado com estimativa de complexidade (S, M, L, XL) para cada tarefa.
```

Revise e refine o plano. Quando aprovado, salve:

```
Salve este plano em um arquivo docs/ARCHITECTURE.md para referencia futura.
Depois volte para o modo default (Shift+Tab).
```

### 2.2 Database Schema

```
Com base no plano de arquitetura, crie a migration inicial do banco de dados.

Use a skill /db-migrate para criar o schema com:
- Tabelas para todas as entidades planejadas
- Indices para queries frequentes
- RLS policies (cada usuario so acessa seus dados)
- Triggers para updated_at
- Trigger para criar profile apos signup
- Tipos enum onde apropriado

/db-migrate "schema inicial com todas as entidades"
```

### 2.3 Autenticacao (Modulo Anterior como Referencia)

```
Implemente autenticacao completa seguindo o mesmo padrao do Modulo 17:
- Supabase clients (server, client, middleware)
- Middleware de auth com rotas publicas e protegidas
- Paginas de login e signup
- Server Actions para auth
- Roles de usuario (admin vs user) via metadata do Supabase
```

### 2.4 CRUD com TDD

Para cada entidade principal, siga o ciclo TDD:

```
Vamos implementar o CRUD de [entidade] usando TDD.

PASSO 1: Escreva os testes do service em src/services/__tests__/[entidade].test.ts
- list (com filtros, paginacao, ordenacao)
- getById (encontrado, nao encontrado, outro usuario)
- create (sucesso, validacao, limite)
- update (sucesso, nao encontrado, permissao)
- delete (sucesso, cascade)

PASSO 2: Execute os testes -- todos devem falhar (red)
PASSO 3: Implemente src/services/[entidade].ts ate todos passarem (green)
PASSO 4: Refatore se necessario (refactor)
PASSO 5: Crie testes das API routes
PASSO 6: Implemente as API routes
PASSO 7: Execute todos os testes -- todos green
```

### 2.5 Interface do Dashboard

```
Crie a interface do dashboard com:

1. Layout (sidebar + header + content area)
2. Dashboard home com metricas em cards
3. Pagina de listagem com tabela, filtros, paginacao
4. Formulario de criacao/edicao
5. Pagina de detalhes

Use Tailwind CSS. Crie componentes de UI reutilizaveis em src/components/ui/.
Server Components por padrao, 'use client' apenas quando necessario.
```

### 2.6 Real-time com Supabase Realtime

```
Adicione atualizacoes em tempo real ao dashboard:

1. Configurar Supabase Realtime channel no client
2. Escutar INSERT, UPDATE, DELETE na tabela principal
3. Atualizar a UI automaticamente quando dados mudam
4. Mostrar indicador de "atualizacao em tempo real" (ponto verde pulsante)
5. Tratar reconexao em caso de perda de conexao

Crie um hook customizado: src/hooks/useRealtimeSubscription.ts
que encapsula a logica de subscription e cleanup.

Teste: abra duas abas do navegador. Crie um item em uma e veja aparecer na outra.
```

---

## Fase 3: Recursos Avancados do Claude Code

### 3.1 Usar Worktrees para Feature Paralela

Demonstre dominio de worktrees (Modulo 12):

```
Quero trabalhar em duas features ao mesmo tempo:
1. Feature A: graficos no dashboard (componente de chart)
2. Feature B: exportacao de dados (CSV/PDF)

Crie uma worktree para a Feature B:
claude --worktree feature-export

Na worktree, implemente a exportacao. Enquanto isso, na sessao principal, implemente os graficos.
Quando ambas estiverem prontas, faca merge de cada branch.
```

Na sessao principal:

```
Implemente graficos no dashboard usando uma biblioteca leve (ex: Recharts ou Chart.js).
Crie componentes:
- src/components/charts/LineChart.tsx
- src/components/charts/BarChart.tsx
- src/components/charts/PieChart.tsx

Use dados reais do banco. Os graficos devem atualizar em tempo real.
```

Na worktree (feature-export):

```
Implemente exportacao de dados:
- Botao "Exportar CSV" na listagem
- Botao "Exportar PDF" na pagina de detalhes
- API route que gera CSV: /api/export/csv
- API route que gera PDF: /api/export/pdf (pode usar @react-pdf/renderer ou html-pdf)
```

Apos completar ambas, volte a sessao principal:

```
Faca merge das duas features:
git merge feature-export (ou o nome da branch da worktree)
Resolva conflitos se houver.
Faca commit de merge.
```

### 3.2 Usar Agent Teams para Code Review

Demonstre dominio de Agent Teams (Modulo 13):

```
Habilite agent teams para uma revisao completa do projeto.

CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1 pode ser setado via settings.json:
{ "env": { "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS": "1" } }

Depois, na sessao Claude Code:

Crie um agent team com 3 teammates para revisar o projeto inteiro:

1. **Security Reviewer**: foca em vulnerabilidades, auth bypass, injection, secrets
2. **Performance Reviewer**: foca em queries lentas, re-renders, bundle size, caching
3. **UX/A11y Reviewer**: foca em acessibilidade, responsividade, loading states, error handling

Cada teammate deve:
- Analisar todo o codebase relevante a sua especialidade
- Produzir relatorio com criticos, avisos e sugestoes
- Priorizar por impacto

Coordene os resultados e crie um plano de acao consolidado.
```

Use os atalhos para navegar:

```
Shift+Down: alternar entre teammates
Ctrl+T: ver task list
Enter: ver sessao do teammate
Escape: voltar ao lead
```

### 3.3 Usar MCP Servers

Demonstre uso pratico dos MCP servers configurados:

```
# Usar MCP do GitHub para criar issues a partir dos problemas encontrados no review:

Para cada problema CRITICO encontrado no code review do agent team:
1. Crie uma issue no GitHub com titulo, descricao e label (bug, security, performance)
2. Atribua a issue ao milestone v1.1.0
3. Liste todas as issues criadas ao final

# Usar MCP do banco de dados para verificar:

1. Quantos registros existem em cada tabela?
2. Quais queries estao mais lentas? (pg_stat_statements se disponivel)
3. O schema esta correto? Compare com os tipos TypeScript.
```

### 3.4 Usar Skills Customizadas

Demonstre uso de cada skill criada:

```
# Skill de deploy:
/deploy preview

# Skill de code review:
/code-review

# Skill de test generator (se criada):
/test-generator src/services/[entidade].ts

# Skill de db-migrate (para adicionar nova feature):
/db-migrate "adicionar tabela de notificacoes"
```

### 3.5 Usar Subagentes

Demonstre uso de cada subagente:

```
# Invocar o code-reviewer antes de um commit importante:
Peca para o subagente code-reviewer analisar as mudancas atuais.

# Invocar o debugger para investigar um problema:
Estou com um bug: [descreva um problema real ou simulado]. Use o subagente debugger para investigar.

# Invocar o tester para verificar cobertura:
Use o subagente tester para analisar a cobertura de testes do projeto.
```

---

## Fase 4: Deploy e CI/CD

### 4.1 GitHub Actions

```
Crie o pipeline de CI/CD completo em .github/workflows/:

ci.yml:
- Trigger: push e PR para main
- Jobs:
  1. lint: ESLint + Prettier check
  2. type-check: tsc --noEmit
  3. test: vitest run --coverage (requer threshold de 70%)
  4. build: npm run build
  5. security: npm audit (apenas avisar, nao bloquear)

deploy-preview.yml:
- Trigger: PR aberto/atualizado
- Job: deploy para Vercel preview
- Comentar URL de preview no PR

deploy-production.yml:
- Trigger: push na main (apos merge do PR)
- Job: deploy para Vercel producao
- Criar release tag automatica
```

### 4.2 Deploy com Skill

```
Use a skill /deploy para fazer o deploy final:

/deploy production

Verifique que:
1. Type check passa
2. Lint passa
3. Todos os testes passam
4. Build compila sem erros
5. Deploy na Vercel funciona
6. Variaveis de ambiente estao configuradas
7. Webhook do Stripe (se usado) esta apontando para URL de producao
```

---

## Fase 5: Documentacao e Entrega

### 5.1 README do Projeto

```
Crie um README.md profissional para o projeto com:
- Nome e descricao
- Screenshot (placeholder)
- Tech stack
- Setup local (passo a passo)
- Variaveis de ambiente necessarias
- Como rodar testes
- Como fazer deploy
- Estrutura de pastas
- Contribuicao
- Licenca
```

### 5.2 Evidencias de Competencia

Documente as evidencias criando um arquivo `EVIDENCIAS.md`:

```
Crie EVIDENCIAS.md listando como cada competencia foi demonstrada neste projeto:

Para cada item do checklist de competencias:
- Qual arquivo/configuracao demonstra?
- Qual commit relevante?
- Screenshot ou output (se aplicavel)?

Isso serve como auto-avaliacao e portfolio.
```

---

## Rubrica de Avaliacao

### Criterios Obrigatorios (Must Have)

Cada item vale 1 ponto. **Minimo 15 de 20 para aprovacao.**

| # | Criterio | Pontos | Evidencia |
|---|----------|--------|-----------|
| 1 | Claude Code instalado e funcional | 1 | Projeto construido com Claude Code |
| 2 | CLAUDE.md efetivo (< 200 linhas) | 1 | Arquivo presente e funcional |
| 3 | settings.json com permissoes | 1 | .claude/settings.json |
| 4 | Rules organizadas (>= 2 rules) | 1 | .claude/rules/*.md |
| 5 | Skills customizadas (>= 3) | 1 | .claude/skills/*/SKILL.md |
| 6 | Subagentes customizados (>= 2) | 1 | .claude/agents/*.md |
| 7 | Hooks de automacao (>= 3) | 1 | Configuracao em settings.json + scripts |
| 8 | MCP servers (>= 1) | 1 | .claude/.mcp.json |
| 9 | Plan Mode usado para arquitetura | 1 | docs/ARCHITECTURE.md |
| 10 | TDD em pelo menos 2 features | 1 | Commits mostrando testes antes de codigo |
| 11 | Testes com >= 70% cobertura (services/API) | 1 | Output de vitest --coverage |
| 12 | Git workflow com commits convencionais | 1 | git log |
| 13 | Auth funcional com middleware | 1 | Paginas protegidas, login/logout |
| 14 | CRUD completo com validacao | 1 | API routes + service layer |
| 15 | Interface responsiva e acessivel | 1 | Dashboard funcional |
| 16 | Deploy em producao | 1 | URL publica funcional |
| 17 | CI/CD configurado | 1 | .github/workflows/ |
| 18 | Worktree usada em pelo menos 1 feature | 1 | git log mostrando branch de worktree |
| 19 | Real-time funcional | 1 | Dados atualizando sem refresh |
| 20 | Gestao de contexto demonstrada | 1 | Uso de /clear, /compact entre tarefas |

### Criterios Bonus (Nice to Have)

Cada item vale 0.5 ponto extra.

| # | Criterio | Pontos |
|---|----------|--------|
| B1 | Agent teams usado para review | 0.5 |
| B2 | Pagamentos com Stripe | 0.5 |
| B3 | Dark mode | 0.5 |
| B4 | i18n (multiplos idiomas) | 0.5 |
| B5 | Exportacao PDF/CSV | 0.5 |
| B6 | Graficos/charts | 0.5 |
| B7 | Rate limiting em APIs | 0.5 |
| B8 | Skill com context: fork | 0.5 |
| B9 | Subagente com memoria persistente | 0.5 |
| B10 | Hook de audit log | 0.5 |

### Classificacao

| Faixa | Nivel |
|-------|-------|
| 20/20 + 3 bonus | Mestre do Claude Code |
| 18-20/20 | Proficiente |
| 15-17/20 | Aprovado |
| 12-14/20 | Em Desenvolvimento (refazer areas fracas) |
| < 12/20 | Revisar modulos anteriores |

---

## Criterios de Conclusao

O projeto esta **concluido** quando:

1. Todos os 20 criterios obrigatorios tem evidencia
2. O app esta funcionando em URL publica
3. Todos os testes passam
4. O repositorio GitHub esta publico (ou compartilhado)
5. O arquivo EVIDENCIAS.md esta preenchido
6. Voce consegue explicar cada decisao tecnica que tomou

---

## Desafios Extras

Para quem quer ir alem:

### Desafio 1: Multi-tenancy
Adicione suporte a times/organizacoes. Usuarios podem pertencer a multiplas organizacoes. Cada organizacao tem seus proprios dados isolados. Implemente convite por email.

### Desafio 2: Automacao com Claude Code em CI
Configure Claude Code no pipeline de CI para:
- Review automatico de PRs (usar `claude -p "revise este diff: $(git diff main...HEAD)"`)
- Geracao automatica de changelogs
- Sugestao de testes para codigo novo

### Desafio 3: Extensibilidade
Crie um sistema de plugins onde usuarios podem adicionar integrações customizadas (ex: Slack, email, webhook). Cada plugin e uma skill do Claude Code.

### Desafio 4: Offline-first
Implemente suporte offline com Service Worker e sync quando voltar online.

### Desafio 5: Mobile
Crie uma versao mobile com React Native ou PWA completa.

### Desafio 6: Monorepo
Migre para monorepo com Turborepo: frontend, API, pacote compartilhado de tipos. Configure CLAUDE.md em cada pacote com instrucoes especificas.

---

## Dicas para Sessoes Eficientes

### Dividindo em Sessoes

O projeto e grande. Divida em sessoes focadas:

| Sessao | Duracao | Foco |
|--------|---------|------|
| 1 | 2h | Setup completo (.claude/, CLAUDE.md, skills, agents, hooks) |
| 2 | 2h | Auth + Schema + Migration |
| 3 | 2h | TDD do service + API routes |
| 4 | 2h | Interface do dashboard |
| 5 | 1h | Real-time + Worktrees |
| 6 | 1h | Agent teams + Code review |
| 7 | 1h | Deploy + CI/CD |
| 8 | 1h | Polish + Documentacao + Evidencias |

### Entre Sessoes

- Use `/clear` no inicio de cada sessao
- O CLAUDE.md vai reconectar o contexto automaticamente
- Use `/resume` se quiser continuar a mesma conversa
- Anote no CLAUDE.local.md onde parou

### Gerenciando Custo

- Use Sonnet para implementacao (mais rapido e barato)
- Use Opus para arquitetura e debugging complexo
- Use Haiku para subagentes de exploracao
- Monitore com `/cost` ao final de cada sessao
- Meta: $15-25 total para o projeto inteiro

---

## Template de Estrutura Final

Ao concluir, seu projeto deve ter uma estrutura similar a:

```
saas-dashboard/
├── .claude/
│   ├── CLAUDE.md                          # < 200 linhas
│   ├── settings.json                      # Permissoes + hooks
│   ├── settings.local.json                # Config local (gitignored)
│   ├── .mcp.json                          # MCP servers compartilhados
│   ├── .mcp.local.json                    # MCP com credenciais (gitignored)
│   ├── rules/
│   │   ├── typescript.md
│   │   ├── testing.md
│   │   ├── api-design.md
│   │   └── security.md
│   ├── skills/
│   │   ├── deploy/SKILL.md
│   │   ├── db-migrate/SKILL.md
│   │   ├── code-review/SKILL.md
│   │   └── test-generator/SKILL.md
│   ├── agents/
│   │   ├── code-reviewer.md
│   │   ├── debugger.md
│   │   └── tester.md
│   └── hooks/
│       ├── protect-files.sh
│       └── audit-log.sh
├── .github/
│   └── workflows/
│       ├── ci.yml
│       ├── deploy-preview.yml
│       └── deploy-production.yml
├── supabase/
│   └── migrations/
│       ├── 001_initial_schema.sql
│       └── 002_notifications.sql
├── src/
│   ├── app/
│   │   ├── (auth)/
│   │   │   ├── login/page.tsx
│   │   │   ├── signup/page.tsx
│   │   │   ├── layout.tsx
│   │   │   └── actions.ts
│   │   ├── (dashboard)/
│   │   │   ├── dashboard/page.tsx
│   │   │   ├── [entidade]/
│   │   │   │   ├── page.tsx
│   │   │   │   ├── nova/page.tsx
│   │   │   │   └── [id]/
│   │   │   │       ├── page.tsx
│   │   │   │       └── editar/page.tsx
│   │   │   ├── configuracoes/
│   │   │   │   └── plano/page.tsx
│   │   │   └── layout.tsx
│   │   ├── api/
│   │   │   ├── [entidade]/
│   │   │   │   ├── route.ts
│   │   │   │   └── [id]/route.ts
│   │   │   ├── stripe/
│   │   │   │   ├── checkout/route.ts
│   │   │   │   └── portal/route.ts
│   │   │   ├── webhooks/
│   │   │   │   └── stripe/route.ts
│   │   │   └── export/
│   │   │       ├── csv/route.ts
│   │   │       └── pdf/route.ts
│   │   ├── auth/callback/route.ts
│   │   ├── layout.tsx
│   │   ├── page.tsx
│   │   ├── error.tsx
│   │   ├── not-found.tsx
│   │   └── loading.tsx
│   ├── components/
│   │   ├── ui/
│   │   │   ├── Button.tsx
│   │   │   ├── Card.tsx
│   │   │   ├── Input.tsx
│   │   │   ├── Table.tsx
│   │   │   ├── Modal.tsx
│   │   │   ├── Badge.tsx
│   │   │   └── Select.tsx
│   │   ├── charts/
│   │   │   ├── LineChart.tsx
│   │   │   ├── BarChart.tsx
│   │   │   └── PieChart.tsx
│   │   ├── layout/
│   │   │   ├── Sidebar.tsx
│   │   │   ├── Header.tsx
│   │   │   └── MobileNav.tsx
│   │   └── UpgradePrompt.tsx
│   ├── services/
│   │   ├── [entidade].ts
│   │   └── __tests__/
│   │       └── [entidade].test.ts
│   ├── lib/
│   │   ├── supabase/
│   │   │   ├── client.ts
│   │   │   ├── server.ts
│   │   │   └── middleware.ts
│   │   └── stripe/
│   │       ├── server.ts
│   │       ├── client.ts
│   │       └── config.ts
│   ├── hooks/
│   │   ├── useRealtimeSubscription.ts
│   │   └── useDebounce.ts
│   ├── types/
│   │   └── database.ts
│   └── middleware.ts
├── docs/
│   └── ARCHITECTURE.md
├── CLAUDE.md
├── EVIDENCIAS.md
├── README.md
├── .env.example
├── .env.local                             # gitignored
├── .gitignore
├── vercel.json
├── vitest.config.ts
├── tailwind.config.ts
├── tsconfig.json
├── next.config.js
└── package.json
```

---

## Reflexao Final

Ao concluir este projeto, responda honestamente:

1. **Produtividade**: quanto tempo voce estima que economizou usando Claude Code vs sem ele?
2. **Qualidade**: o codigo produzido e melhor ou pior do que voce escreveria sozinho? Por que?
3. **Aprendizado**: voce aprendeu algo novo durante o projeto (tecnica, ferramenta, padrao)?
4. **Limites**: em quais situacoes o Claude Code nao foi util ou atrapalhou?
5. **Workflow**: qual configuracao voce vai levar para seus proximos projetos?
6. **Custo total**: quanto gastou nas sessoes? (`/cost` em cada sessao)
7. **Confianca**: de 1 a 10, quao confiante voce esta para usar Claude Code em projetos profissionais?

---

## Proximo Passo: Aplicar no Mundo Real

O treinamento terminou, mas a jornada continua. Agora voce deve:

1. **Aplicar em um projeto real do trabalho**: escolha uma tarefa real e use Claude Code
2. **Compartilhar com o time**: mostre seus resultados e configuracoes
3. **Iterar**: refine seu CLAUDE.md, skills e hooks conforme ganha experiencia
4. **Contribuir**: compartilhe skills e configuracoes com a comunidade
5. **Manter-se atualizado**: Claude Code evolui rapidamente -- acompanhe o changelog

---

> "Dominar uma ferramenta nao e sobre conhecer cada feature -- e sobre saber quando e como usar cada uma para resolver problemas reais. Agora voce sabe."

[Anterior: Modulo 17 - Projeto Full-Stack](./17-projeto-fullstack.md) | [Inicio: README do Treinamento](../README.md)
