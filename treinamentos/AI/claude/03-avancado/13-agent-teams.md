# Modulo 13 - Agent Teams (Equipes de Agentes)

> Coordene multiplas instancias Claude para tarefas de larga escala com trabalho paralelo e comunicacao estruturada

---

## Objetivos de Aprendizado

Ao final deste modulo, voce sera capaz de:

- Entender a arquitetura de agent teams: lead, teammates, task list, mailbox
- Habilitar e configurar agent teams no Claude Code
- Criar e gerenciar equipes para diferentes cenarios
- Controlar teammates via atalhos de teclado
- Escolher entre modos de display (in-process e tmux)
- Estimar custos e otimizar o uso de tokens
- Conhecer limitacoes e boas praticas

---

## 13.1 O que sao Agent Teams

Agent Teams sao **multiplas instancias do Claude Code coordenadas** para trabalhar em uma tarefa complexa. Diferente de subagentes (que sao delegacoes pontuais), agent teams sao equipes persistentes que:

- Tem um **Lead** (coordenador) e multiplos **Teammates** (executores)
- Compartilham um **Task List** com tarefas e dependencias
- Se comunicam via **Mailbox** (mensagens entre agentes)
- Trabalham em **paralelo** em seus proprios contextos
- Cada teammate pode ter **role, modelo e ferramentas** especificos

### Analogia

Pense em agent teams como um **squad de desenvolvimento**:
- O **Lead** e o tech lead: define tarefas, distribui trabalho, coordena
- Os **Teammates** sao os devs: cada um pega uma tarefa e executa
- O **Task List** e o quadro Kanban: tarefas com status e dependencias
- O **Mailbox** e o Slack do time: comunicacao entre membros

### Quando Usar Agent Teams vs Subagentes

| Aspecto | Subagentes | Agent Teams |
|---------|-----------|-------------|
| **Tamanho da tarefa** | Pontual, bem definida | Complexa, multiplas partes |
| **Paralelismo** | 1-3 em paralelo | 3-5+ em paralelo |
| **Coordenacao** | Claude decide sozinho | Task list compartilhado |
| **Comunicacao** | Resultado volta ao pai | Mailbox entre agentes |
| **Custo** | Baixo (1 agente extra) | Alto (3-7x o custo normal) |
| **Duracao** | Minutos | Minutos a horas |

---

## 13.2 Habilitar Agent Teams

Agent Teams e uma funcionalidade **experimental**. Precisa ser habilitada explicitamente:

### Via Variavel de Ambiente

```bash
# Na sessao atual
CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1 claude

# Ou exportar para todas as sessoes
export CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1
claude
```

### Via settings.json

```json
// ~/.claude/settings.json (usuario)
{
  "env": {
    "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS": "1"
  }
}

// .claude/settings.json (projeto)
{
  "env": {
    "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS": "1"
  }
}
```

### Verificar se esta Habilitado

```
> Agent teams esta habilitado?

Claude: Sim, agent teams esta habilitado nesta sessao.
        Voce pode criar uma equipe com "crie um agent team para..."
```

---

## 13.3 Arquitetura

### Componentes

```
┌──────────────────────────────────────────────────┐
│                   LEAD SESSION                    │
│  (Coordenador - sua sessao principal)            │
│                                                   │
│  ┌──────────────────────────────────────────┐    │
│  │           TASK LIST                       │    │
│  │  [x] Task 1: Implementar auth (done)     │    │
│  │  [>] Task 2: Implementar API (teammate1) │    │
│  │  [>] Task 3: Escrever testes (teammate2) │    │
│  │  [ ] Task 4: Deploy (depends on 2,3)     │    │
│  └──────────────────────────────────────────┘    │
│                                                   │
│  ┌──────────────┐  ┌──────────────┐              │
│  │  MAILBOX     │  │  MAILBOX     │              │
│  │  teammate1   │  │  teammate2   │              │
│  └──────┬───────┘  └──────┬───────┘              │
│         │                  │                      │
└─────────┼──────────────────┼──────────────────────┘
          │                  │
    ┌─────▼──────┐    ┌─────▼──────┐
    │ TEAMMATE 1 │    │ TEAMMATE 2 │
    │ Backend Dev│    │ Test Writer │
    │ Sonnet     │    │ Sonnet     │
    │ Own context│    │ Own context│
    │ Own tools  │    │ Own tools  │
    └────────────┘    └────────────┘
```

### Lead Session

- E a sua sessao principal (onde voce interage)
- Coordena o trabalho: cria tarefas, atribui a teammates, monitora progresso
- Pode falar diretamente com qualquer teammate
- Recebe notificacoes quando teammates completam ou precisam de ajuda

### Team Config

- Define os teammates: roles, modelos, ferramentas
- Pode ser configurado via prompt ou via arquivo de configuracao
- Cada teammate tem sua especializacao

### Task List

- Lista compartilhada de tarefas com status
- Status: `pending`, `in-progress`, `completed`, `blocked`
- Suporta dependencias entre tarefas
- Visivel para todos os membros da equipe

### Mailbox

- Sistema de mensagens entre agentes
- Usado para coordenacao e troca de informacoes
- Cada agente tem sua propria caixa de entrada
- Lead pode enviar mensagens para qualquer teammate

### Teammates

- Instancias independentes do Claude Code
- Cada uma com seu proprio contexto isolado
- Podem usar ferramentas diferentes
- Podem usar modelos diferentes (Sonnet para uns, Haiku para outros)

---

## 13.4 Criar uma Equipe

### Via Comando no Chat

```
> Crie um agent team com 3 membros para refatorar o sistema de pagamentos:
  - Um backend dev para refatorar a API
  - Um frontend dev para atualizar os componentes
  - Um test writer para garantir cobertura de testes

Claude (Lead): Criando equipe...

Team "pagamentos-refactor" criado:
  1. backend-dev (Sonnet) - Refatorar API de pagamentos
  2. frontend-dev (Sonnet) - Atualizar componentes de checkout
  3. test-writer (Sonnet) - Escrever testes para as mudancas

Task List:
  [ ] Mapear endpoints atuais de pagamento
  [ ] Refatorar PaymentService para usar Strategy pattern
  [ ] Atualizar CheckoutForm component
  [ ] Atualizar PaymentHistory component
  [ ] Escrever testes unitarios para PaymentService
  [ ] Escrever testes E2E para fluxo de checkout

Atribuindo tarefas...
```

### Especificar Roles e Modelos

```
> Crie um agent team:
  - Lead: eu (coordeno)
  - Teammate "researcher" usando Haiku: pesquisa no codebase
  - Teammate "implementer" usando Sonnet: implementa mudancas
  - Teammate "reviewer" usando Opus: revisa qualidade e seguranca
```

### Pedir Aprovacao de Plano

```
> Crie um agent team para migrar de Express para Fastify.
  Quero aprovar o plano antes dos teammates comecarem.

Claude (Lead): Criando plano...

Plano proposto:
  1. researcher: Mapear todos os endpoints Express
  2. researcher: Identificar middlewares e plugins
  3. implementer: Migrar rotas para Fastify
  4. implementer: Migrar middlewares
  5. reviewer: Verificar cada migracao
  6. test-writer: Atualizar testes

Aprovar? [s/n]
```

---

## 13.5 Controlar a Equipe

### Atalhos de Teclado

| Atalho | Acao |
|--------|------|
| **Shift+Down** | Alternar entre teammates (ciclo) |
| **Ctrl+T** | Toggle task list (mostrar/esconder) |
| **Enter** | Ver sessao do teammate selecionado |
| **Escape** | Interromper teammate atual e voltar ao lead |

### Navegar entre Teammates

```
[Lead] > (Shift+Down)
[backend-dev] > (Shift+Down)
[frontend-dev] > (Shift+Down)
[test-writer] > (Shift+Down)
[Lead] > (volta ao inicio)
```

### Ver Task List

```
[Lead] > (Ctrl+T)

╔══════════════════════════════════════════════════╗
║                   TASK LIST                       ║
╠══════════════════════════════════════════════════╣
║ [x] T1: Mapear endpoints (researcher)  - DONE   ║
║ [>] T2: Migrar rotas (implementer)     - 60%    ║
║ [>] T3: Migrar middlewares (implementer)- 20%    ║
║ [ ] T4: Atualizar testes (test-writer)  - WAIT   ║
║ [ ] T5: Review final (reviewer)  - BLOCKED by 2,3║
╚══════════════════════════════════════════════════╝
```

### Falar Diretamente com um Teammate

```
[Lead] > @backend-dev qual o progresso na migracao das rotas?

[backend-dev responde]:
Migrei 8 de 12 rotas. As 4 restantes usam middleware customizado
que precisa ser adaptado para Fastify. Estou trabalhando nisso.
```

### Atribuir Tarefas

```
[Lead] > Atribua a tarefa de documentacao ao researcher

Claude: Tarefa "Documentar mudancas" atribuida ao researcher.
```

### Claim de Tarefas

Teammates tambem podem reivindicar tarefas:

```
[test-writer]: Vi que a tarefa de testes de integracao esta pendente.
               Posso comecar agora que T2 foi concluida.

[Lead]: Aprovado. Claim registrado.
```

---

## 13.6 Modos de Display

### In-Process (Padrao)

Todos os teammates rodam no mesmo terminal. Voce navega entre eles com Shift+Down:

```
┌──────────────────────────────────────┐
│ [Lead] [backend-dev] [frontend-dev]  │
│                                       │
│ > backend-dev esta trabalhando...    │
│   Migrando rota /api/payments...     │
│   ...                                │
│                                       │
│ [Shift+Down para alternar]           │
└──────────────────────────────────────┘
```

### Tmux (Split Panes)

Cada teammate tem seu proprio painel no tmux:

```
┌──────────────────┬───────────────────┐
│ [Lead]           │ [backend-dev]     │
│                  │                    │
│ Coordenando...  │ Migrando rotas... │
│                  │                    │
├──────────────────┼───────────────────┤
│ [frontend-dev]   │ [test-writer]     │
│                  │                    │
│ Atualizando     │ Escrevendo        │
│ componentes...  │ testes...         │
└──────────────────┴───────────────────┘
```

Para usar tmux mode:

```json
// settings.json
{
  "teammateMode": "tmux"
}
```

> **Requisito**: tmux deve estar instalado (`sudo apt install tmux` ou `brew install tmux`).

---

## 13.7 Especificar Teammates e Modelos

### Configuracao Detalhada

```
> Crie um agent team com a seguinte configuracao:

Teammates:
  1. "architect" (Opus): Define a arquitetura e padroes
     Ferramentas: Read, Grep, Glob (somente leitura)

  2. "backend" (Sonnet): Implementa o backend
     Ferramentas: todas

  3. "frontend" (Sonnet): Implementa o frontend
     Ferramentas: todas

  4. "qa" (Haiku): Escreve e roda testes
     Ferramentas: Read, Grep, Bash, Write

Regras:
  - architect define os padroes ANTES dos outros comecarem
  - backend e frontend trabalham em paralelo
  - qa so comeca apos backend e frontend terminarem
```

### Dependencias entre Tarefas

```
[Lead] > Task list com dependencias:
  T1: Definir interfaces (architect)
  T2: Implementar API (backend) - depende de T1
  T3: Implementar UI (frontend) - depende de T1
  T4: Testes unitarios (qa) - depende de T2, T3
  T5: Testes E2E (qa) - depende de T4
```

---

## 13.8 Shutdown e Cleanup

### Shutdown de Teammates Individuais

```
[Lead] > Encerre o teammate "researcher". Ele ja terminou.

Claude: Teammate "researcher" encerrado.
        Resultados salvos no task list.
        Teammates ativos: backend-dev, test-writer
```

### Cleanup do Team Inteiro

```
[Lead] > Encerre o team. Todos terminaram.

Claude: Encerrando team "pagamentos-refactor"...
  - backend-dev: 5 tasks concluidas, 0 pendentes
  - frontend-dev: 3 tasks concluidas, 0 pendentes
  - test-writer: 4 tasks concluidas, 0 pendentes
  - researcher: 2 tasks concluidas, 0 pendentes

Team encerrado. Resumo salvo em .claude/agent-memory/team-pagamentos-refactor/

Worktrees:
  [k] Manter worktrees dos teammates
  [r] Remover todas
  [m] Merge todas na branch atual
```

---

## 13.9 Token Usage e Custo

### Custo Estimado

Cada teammate e uma instancia separada do Claude Code. O custo e multiplicado:

| Configuracao | Custo Aproximado |
|-------------|-----------------|
| 1 sessao normal | 1x (baseline) |
| 1 lead + 2 teammates (Sonnet) | ~3x |
| 1 lead + 4 teammates (Sonnet) | ~5x |
| 1 lead + 4 teammates (Opus) | ~7-10x |
| 1 lead + 2 Sonnet + 2 Haiku | ~3-4x |

### Recomendacoes de Escala

| Aspecto | Recomendacao |
|---------|-------------|
| **Numero de teammates** | 3-5 (mais que isso e diminishing returns) |
| **Tarefas por teammate** | 5-6 (evitar teammates ociosos) |
| **Modelo dos teammates** | Sonnet para maioria, Haiku para pesquisa, Opus para critico |
| **Modelo do lead** | Sonnet ou Opus |
| **Duracao da sessao** | Monitorar com `/cost` regularmente |

### Otimizar Custos

```
> Crie um team economico:
  - Lead: Sonnet
  - 2 researchers: Haiku (pesquisa e barato)
  - 1 implementer: Sonnet (implementacao precisa de qualidade)
  - 1 reviewer: Haiku (review basico e barato)
```

### Monitorar Custos

```
[Lead] > /cost

Custo da sessao:
  Lead: $0.15
  backend-dev: $0.08
  frontend-dev: $0.06
  test-writer: $0.04
  Total: $0.33
```

---

## 13.10 Casos de Uso Detalhados

### Caso 1: Code Review Paralelo

```
> Crie um team de review com 3 perspectivas para a PR #42:
  - security-reviewer: foco em seguranca (OWASP Top 10)
  - perf-reviewer: foco em performance
  - quality-reviewer: foco em qualidade de codigo e testes

Cada um deve analisar independentemente e produzir um relatorio.
Eu vou consolidar os relatorios no final.
```

Resultado:

```
security-reviewer:
  - CRITICO: SQL injection em src/api/users.ts:45
  - AVISO: Password em plaintext no log em src/auth/login.ts:23

perf-reviewer:
  - CRITICO: N+1 query em src/api/orders.ts:78
  - SUGESTAO: Cache para endpoint /api/products

quality-reviewer:
  - AVISO: Funcao com 200 linhas em src/services/payment.ts
  - SUGESTAO: Falta testes para edge cases em src/utils/validator.ts
```

### Caso 2: Investigacao com Hipoteses

```
> Temos um bug de producao: usuarios perdem sessao aleatoriamente.
  Crie um team de investigacao:
  - hypothesis-1: investigue Redis (conexao, TTL, cluster)
  - hypothesis-2: investigue Load Balancer (sticky sessions, health checks)
  - hypothesis-3: investigue codigo da aplicacao (session middleware, cookies)

Cada um investigue sua hipotese independentemente.
Ao final, comparamos os achados.
```

### Caso 3: Implementacao Paralela de Features

```
> Sprint planning:
  Temos 4 features independentes para esta sprint.
  Crie um team de 4 implementadores, cada um em sua worktree:

  1. feature-auth: Sistema de autenticacao JWT
  2. feature-notifications: Sistema de notificacoes push
  3. feature-reports: Dashboard de relatorios
  4. feature-settings: Pagina de configuracoes do usuario

  Cada um deve implementar, testar, commitar e criar PR.
```

### Caso 4: Migracao de Grande Escala

```
> Precisamos migrar de JavaScript para TypeScript.
  Crie um team:
  - planner (Opus): Analise o codebase e crie plano de migracao
  - migrator-1 (Sonnet): Migre src/api/
  - migrator-2 (Sonnet): Migre src/services/
  - migrator-3 (Sonnet): Migre src/utils/ e src/lib/
  - test-updater (Sonnet): Atualize todos os testes para TypeScript

  O planner define a ordem e padroes.
  Os migradores trabalham em paralelo.
  O test-updater comeca quando os migradores terminarem os primeiros arquivos.
```

---

## 13.11 Limitacoes

| Limitacao | Detalhes |
|-----------|----------|
| **Sem resume de sessao** | Se a sessao do lead cair, o team inteiro e perdido. Nao ha como retomar |
| **Um team por sessao** | Nao e possivel ter multiplos teams na mesma sessao |
| **Sem nesting** | Teammates nao podem criar seus proprios teams (sem teams dentro de teams) |
| **Lead fixo** | O lead nao pode ser substituido durante a sessao |
| **Split panes requer tmux** | Modo tmux requer tmux instalado. No Windows, apenas in-process |
| **Experimental** | Funcionalidade experimental, pode mudar entre versoes |
| **Custo alto** | 3-7x o custo de uma sessao normal |
| **Complexidade** | Para tarefas simples, subagentes sao mais eficientes |
| **Contexto separado** | Teammates nao veem o contexto dos outros diretamente |
| **Coordenacao** | O lead precisa coordenar explicitamente (nao e magico) |

### Quando NAO Usar Agent Teams

- Tarefas que um unico agente resolve em minutos
- Tarefas que requerem contexto compartilhado intenso
- Sessoes curtas ou consultas rapidas
- Quando o orcamento de tokens e limitado
- Quando voce nao pode monitorar a sessao

---

## 13.12 Boas Praticas

### 1. Defina Roles Claros

```
# Bom: roles especificos
- backend-api: implementa endpoints REST
- frontend-ui: implementa componentes React
- test-e2e: escreve testes end-to-end

# Ruim: roles genericos
- worker-1: faz coisas
- worker-2: faz outras coisas
```

### 2. Tarefas Bem Definidas

```
# Bom: tarefa especifica com criterio de conclusao
Task: "Implementar endpoint POST /api/users com validacao de email,
       hash de senha com bcrypt, e resposta 201 com o user criado.
       Criterio: testes unitarios passando."

# Ruim: tarefa vaga
Task: "Fazer o cadastro de usuarios"
```

### 3. Dependencias Explicitas

```
# Bom: dependencias claras
T1: Definir schema do banco (architect)
T2: Criar migrations (backend) - depende de T1
T3: Implementar endpoints (backend) - depende de T2
T4: Implementar UI (frontend) - depende de T1
T5: Testes E2E (qa) - depende de T3, T4

# Ruim: sem dependencias (chaos)
T1: Fazer o banco
T2: Fazer a API
T3: Fazer o frontend
T4: Fazer os testes
```

### 4. Monitore Regularmente

```
# A cada 10-15 minutos, verifique:
[Lead] > /cost             # Custo acumulado
[Lead] > (Ctrl+T)          # Status das tarefas
[Lead] > @backend qual o progresso?  # Status de teammate
```

### 5. Use Worktrees

Certifique-se de que cada teammate trabalha em sua propria worktree para evitar conflitos:

```
> Crie o team com worktrees isoladas para cada membro
```

### 6. Comece Pequeno

```
# Primeira vez: 2 teammates para tarefa simples
> Crie um team de 2: um implementa, outro testa

# Depois: escale conforme necessidade
> Crie um team de 4 para a migracao
```

---

## Lab 13 - Pratica com Agent Teams

### Exercicio 1: Habilitar e Criar Team Basico

```bash
# 1. Habilite agent teams
export CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1
claude

# 2. Crie um team simples
> Crie um agent team de 2 membros para este projeto:
  - explorer: pesquisa o codebase e documenta a estrutura
  - reviewer: revisa a qualidade do codigo existente
```

### Exercicio 2: Navegar entre Teammates

```
# Use os atalhos:
# Shift+Down -> alternar entre teammates
# Ctrl+T -> ver task list
# Enter -> ver sessao do teammate
# Escape -> voltar ao lead
```

### Exercicio 3: Task List com Dependencias

```
> Crie as seguintes tarefas para o team:
  T1: explorer mapeia a estrutura de diretorios
  T2: explorer documenta as dependencias
  T3: reviewer analisa src/ (depende de T1)
  T4: reviewer gera relatorio (depende de T3)
```

### Exercicio 4: Comunicacao com Teammates

```
# Falar com teammate especifico
> @explorer qual o progresso?

# Enviar instrucao adicional
> @reviewer foque especialmente em tratamento de erros

# Ver resultado de um teammate
> Mostre o resultado do explorer
```

### Exercicio 5: Monitorar Custo

```
# Durante a sessao do team:
> /cost

# Compare com uma sessao normal
# Agent teams devem custar 3-5x mais
```

### Exercicio 6: Code Review Paralelo

```
> Crie um team de 3 reviewers para analisar este projeto:
  - security: foco em vulnerabilidades
  - performance: foco em performance e otimizacao
  - quality: foco em legibilidade e boas praticas

Cada um deve produzir um relatorio independente.
Eu consolido no final.
```

### Checklist de Conclusao

- [ ] Habilitar agent teams via variavel de ambiente
- [ ] Criar team com pelo menos 2 teammates
- [ ] Navegar entre teammates com Shift+Down
- [ ] Visualizar task list com Ctrl+T
- [ ] Falar diretamente com um teammate
- [ ] Monitorar custo com /cost
- [ ] Encerrar o team e verificar cleanup
- [ ] Comparar custo de team vs sessao normal
- [ ] Entender quando usar teams vs subagentes

---

> **Proximo modulo**: [Modulo 14 - Automacao e Deployment](./14-automacao-deployment.md) -- Integre o Claude Code em pipelines de CI/CD e automacao de deployment.
