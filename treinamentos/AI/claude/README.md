# Claude Code - Treinamento Completo

> De zero a produtivo: domine o Claude Code do terminal ao deployment

---

## Sobre Este Treinamento

Este e um treinamento completo e progressivo para dominar o **Claude Code**, a ferramenta de engenharia de software com IA da Anthropic. O treinamento cobre desde a instalacao basica ate projetos full-stack de producao, passando por configuracoes avancadas, automacoes e workflows profissionais.

| Item | Detalhe |
|------|---------|
| **Modulos** | 18 modulos organizados em 4 niveis |
| **Nivel** | Iniciante ao Avancado |
| **Pre-requisitos** | Terminal basico, Git basico, conta Anthropic Pro/Max |
| **Formato** | Modulos progressivos com labs praticos |
| **Tempo Total** | 30-50 horas (depende da experiencia previa) |
| **Filosofia** | Aprender fazendo -- cada modulo tem lab pratico obrigatorio |

---

## Navegacao Rapida

| Nivel | Modulos | Foco | Tempo |
|-------|---------|------|-------|
| [01 - Iniciante](#nivel-01---iniciante-fundamentos) | 01-03 | Instalacao, IDEs, Tokens e Contexto | 3-5h |
| [02 - Intermediario](#nivel-02---intermediario-configuracao-e-dominio) | 04-08 | CLAUDE.md, .claude/, Permissoes, CLI, Skills | 7-10h |
| [03 - Avancado](#nivel-03---avancado-recursos-avancados) | 09-15 | MCP, Subagentes, Hooks, Worktrees, Agent Teams, Prompting | 10-15h |
| [04 - Pratico](#nivel-04---pratico-projetos-hands-on) | 16-18 | Projetos reais do zero ao deploy | 17-24h |

---

## Nivel 01 - Iniciante: Fundamentos

> [README do Nivel](./01-iniciante/README.md)

O ponto de partida. Aqui voce instala o Claude Code, entende como ele funciona, integra com sua IDE e aprende os conceitos fundamentais de tokens, contexto e modelos.

| # | Modulo | Descricao | Tempo |
|---|--------|-----------|-------|
| 01 | [Fundamentos e Instalacao](./01-iniciante/01-fundamentos-instalacao.md) | O que e Claude Code, diferenca do chat, instalacao em Linux/macOS/Windows, primeiro login, primeira interacao | 60-90 min |
| 02 | [IDEs e Integracao](./01-iniciante/02-ides-integracao.md) | VS Code Extension (atalhos, @ mentions, inline diffs), JetBrains plugin, terminal puro com tmux, Desktop App | 60-90 min |
| 03 | [Tokens, Contexto e Modelos](./01-iniciante/03-tokens-contexto-modelos.md) | Sistema de tokens, janela de 200k, context rot, modelos Opus/Sonnet/Haiku, extended thinking, custos | 60-90 min |

**Ao concluir**: voce sabe usar o Claude Code no dia a dia e entende como otimizar tokens e custos.

---

## Nivel 02 - Intermediario: Configuracao e Dominio

> [README do Nivel](./02-intermediario/README.md)

A diferenca entre usuario casual e power user. Aqui voce configura o Claude Code para trabalhar de forma inteligente e personalizada em cada projeto.

| # | Modulo | Descricao | Tempo |
|---|--------|-----------|-------|
| 04 | [CLAUDE.md - O Cerebro do Projeto](./02-intermediario/04-claude-md.md) | Hierarquia completa de arquivos, o que incluir/excluir, imports com @, /init, exemplos para diferentes tipos de projeto | 90-120 min |
| 05 | [Diretorio .claude e Configuracoes](./02-intermediario/05-diretorio-claude-configuracoes.md) | Mapa do .claude/, settings.json completo, rules condicionais, memoria automatica, .mcp.json | 90-120 min |
| 06 | [Modos de Permissao e Seguranca](./02-intermediario/06-modos-permissao-seguranca.md) | Os 4 modos (default, acceptEdits, plan, bypassPermissions), sistema de permissoes com wildcards, sandbox | 60-90 min |
| 07 | [Comandos Slash e CLI Avancado](./02-intermediario/07-comandos-slash-cli-avancado.md) | Todos os comandos slash, flags CLI, modo nao-interativo, pipe, batch processing, automacao | 90-120 min |
| 08 | [Skills - Habilidades Customizadas](./02-intermediario/08-skills.md) | Criar skills reutilizaveis, frontmatter completo, injecao dinamica, argumentos, skills bundled | 90-120 min |

**Ao concluir**: voce configura projetos como um profissional e cria skills que multiplicam sua produtividade.

---

## Nivel 03 - Avancado: Recursos Avancados

> [README do Nivel](./03-avancado/README.md)

O nivel de maestria. Aqui voce domina os recursos mais poderosos: integracao com servicos externos, subagentes, automacao deterministica, trabalho paralelo e equipes de agentes.

| # | Modulo | Descricao | Tempo |
|---|--------|-----------|-------|
| 09 | [Model Context Protocol (MCP)](./03-avancado/09-mcp.md) | Protocolo MCP, instalar servers HTTP/Stdio, GitHub, Sentry, PostgreSQL, autenticacao OAuth, @ mentions | 90-120 min |
| 10 | [Subagentes](./03-avancado/10-subagentes.md) | Subagentes built-in e customizados, frontmatter, memoria persistente, foreground vs background, padroes | 90-120 min |
| 11 | [Hooks - Automacao Deterministica](./03-avancado/11-hooks.md) | Eventos, matchers, tipos de hooks (command, HTTP, prompt, agent), auto-format, protecao de arquivos, notificacoes | 90-120 min |
| 12 | [Git Worktrees e Trabalho Paralelo](./03-avancado/12-worktrees.md) | Worktrees isoladas, branches paralelas, cleanup, worktrees em subagentes, boas praticas | 60-90 min |
| 13 | [Agent Teams - Equipes de Agentes](./03-avancado/13-agent-teams.md) | Lead + Teammates, task list, mailbox, tmux display, custo, casos de uso, limitacoes | 60-90 min |
| 14 | [Prompting Avancado](./03-avancado/14-prompting-avancado.md) | Principios fundamentais, prompts efetivos, padroes anti-produtivos, workflows por tipo de tarefa | 60-90 min |
| 15 | [Automacao e CI/CD](./03-avancado/15-automacao-cicd.md) | Claude Code em CI/CD, GitHub Actions, deploy automatizado, webhooks, batch processing | 60-90 min |

**Ao concluir**: voce utiliza todo o potencial do Claude Code, incluindo recursos experimentais e avancados.

---

## Nivel 04 - Pratico: Projetos Hands-On

> [README do Nivel](./04-pratico/README.md)

A prova de fogo. Aqui voce constroi projetos reais do zero ao deploy, aplicando tudo que aprendeu. Cada modulo e um projeto completo com prompts exatos, codigo real e deploy funcional.

| # | Modulo | Descricao | Tempo |
|---|--------|-----------|-------|
| 16 | [Projeto Pratico: Pagina Web Completa](./04-pratico/16-projeto-web.md) | Landing page profissional: HTML semantico, CSS mobile-first, JS interativo, TDD com Jest, WCAG 2.1 AA, deploy | 3-4h |
| 17 | [Projeto Pratico: App Full-Stack](./04-pratico/17-projeto-fullstack.md) | Gerador de propostas: Next.js + TypeScript + Supabase + Stripe, auth, CRUD com TDD, MCP, skills, deploy Vercel | 6-8h |
| 18 | [Projeto Final: Aplicando Todos os Conceitos](./04-pratico/18-projeto-final.md) | Projeto capstone: SaaS dashboard com todos os 17 modulos, rubrica de avaliacao, desafios extras | 8-12h |

**Ao concluir**: voce tem 3 projetos reais no portfolio e confianca para usar Claude Code em producao.

---

## Pre-requisitos

### Conhecimento

- **Terminal/Shell**: navegar entre diretorios, executar comandos, entender PATH e variaveis de ambiente
- **Git**: clone, add, commit, push, pull, branch, merge, pull request
- **Programacao**: familiaridade com pelo menos uma linguagem (JavaScript/TypeScript recomendado)
- **Web**: HTML, CSS e JavaScript basicos (para modulos praticos)

### Contas e Ferramentas

| Ferramenta | Obrigatorio | Para Que |
|-----------|-------------|----------|
| Conta Anthropic (Pro/Max) | Sim | Acesso ao Claude Code |
| Node.js 18+ | Sim | Runtime e ferramentas |
| Git | Sim | Controle de versao |
| VS Code ou JetBrains | Recomendado | Integracao IDE |
| Conta GitHub | Recomendado | Repositorios e PRs |
| Conta Supabase | Modulos 17-18 | Banco de dados e auth |
| Conta Stripe (teste) | Modulos 17-18 | Pagamentos |
| Conta Vercel/Netlify | Modulos 16-18 | Deploy |

---

## Como Usar Este Treinamento

### Abordagem Recomendada

1. **Siga a ordem dos niveis e modulos** -- cada um depende do anterior
2. **Leia o modulo completo** antes de fazer o lab pratico
3. **Execute todos os comandos e exemplos** -- nao apenas leia, faca
4. **Complete o lab pratico** de cada modulo antes de avancar -- e onde o aprendizado se consolida
5. **Use Claude Code enquanto estuda** -- abra uma sessao e pratique cada conceito em tempo real
6. **Anote o que funciona** -- crie seu proprio CLAUDE.md pessoal com os padroes que descobrir

### Ritmo de Estudo

| Ritmo | Frequencia | Duracao Total |
|-------|-----------|---------------|
| Intensivo | 4-6h/dia | 1-2 semanas |
| Moderado | 2h/dia | 3-4 semanas |
| Relaxado | 1h/dia | 6-8 semanas |
| Final de semana | 4h/semana | 8-12 semanas |

### Dicas de Produtividade

- **`/clear` entre modulos** para comecar com contexto limpo
- **`/cost` ao final de cada sessao** para monitorar gastos
- **Nao tente memorizar tudo** -- use os modulos como referencia e consulte quando precisar
- **Se travou, reformule o prompt** -- 90% dos problemas sao prompts imprecisos
- **Se Claude esta em loop, use `/clear`** e comece a tarefa do zero com prompt melhorado

---

## Recursos e Referencias

### Documentacao Oficial

- [Claude Code - Documentacao](https://docs.anthropic.com/en/docs/claude-code/overview)
- [Claude Code - CLI Reference](https://docs.anthropic.com/en/docs/claude-code/cli-usage)
- [Claude Code - Best Practices](https://docs.anthropic.com/en/docs/claude-code/best-practices)
- [Claude Code - Troubleshooting](https://docs.anthropic.com/en/docs/claude-code/troubleshooting)

### Comunidade

- [GitHub - Claude Code Issues](https://github.com/anthropics/claude-code/issues)
- [Anthropic Discord](https://discord.gg/anthropic)

### Plano Detalhado

Para uma visao detalhada de cada topico coberto em cada modulo, consulte o [Plano de Treinamento Completo](./PLANO-TREINAMENTO.md).

---

## Estrutura do Repositorio

```
treinamentos/AI/claude/
├── README.md                          # Voce esta aqui
├── PLANO-TREINAMENTO.md               # Plano detalhado de todos os modulos
├── 01-iniciante/
│   ├── README.md                      # Overview do nivel iniciante
│   ├── 01-fundamentos-instalacao.md
│   ├── 02-ides-integracao.md
│   └── 03-tokens-contexto-modelos.md
├── 02-intermediario/
│   ├── README.md                      # Overview do nivel intermediario
│   ├── 04-claude-md.md
│   ├── 05-diretorio-claude-configuracoes.md
│   ├── 06-modos-permissao-seguranca.md
│   ├── 07-comandos-slash-cli-avancado.md
│   └── 08-skills.md
├── 03-avancado/
│   ├── README.md                      # Overview do nivel avancado
│   ├── 09-mcp.md
│   ├── 10-subagentes.md
│   ├── 11-hooks.md
│   ├── 12-worktrees.md
│   ├── 13-agent-teams.md
│   ├── 14-prompting-avancado.md
│   └── 15-automacao-cicd.md
└── 04-pratico/
    ├── README.md                      # Overview do nivel pratico
    ├── 16-projeto-web.md
    ├── 17-projeto-fullstack.md
    └── 18-projeto-final.md
```

---

## Licenca e Autoria

Este treinamento foi criado para uso interno e educacional. O conteudo e baseado na documentacao oficial da Anthropic e na experiencia pratica com Claude Code.

**Criado por**: Zenkai Lab
**Ultima atualizacao**: Marco 2026
**Versao do Claude Code**: 1.x (verificar versao com `claude --version`)

---

> "A melhor forma de aprender e fazendo. Cada modulo tem labs praticos. Nao pule os labs. Execute, quebre, conserte, repita."
