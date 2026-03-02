# Nivel 03 - Avancado: Dominio Total do Claude Code

> Desbloqueie o potencial maximo do Claude Code com MCP, subagentes, hooks, worktrees, agent teams e automacao

---

## Visao Geral

O nivel avancado e onde voce se torna um **especialista** em Claude Code. Aqui voce vai aprender a estender as capacidades do Claude conectando-o a ferramentas externas via MCP, criar subagentes especializados que trabalham de forma autonoma, automatizar tarefas com hooks deterministicos, trabalhar em paralelo com worktrees, coordenar equipes de agentes, integrar o Claude Code em pipelines de CI/CD, e aplicar tecnicas avancadas de prompting que maximizam a produtividade.

A diferenca entre um usuario intermediario e um avancado e que o intermediario **usa** o Claude Code. O avancado **orquestra** o Claude Code -- cria ecossistemas inteiros de agentes, ferramentas, automacoes e integracao que transformam o fluxo de trabalho.

Ao concluir este nivel, voce sera capaz de:

- Conectar o Claude Code a qualquer ferramenta externa via Model Context Protocol (MCP)
- Criar subagentes especializados com contexto isolado, ferramentas restritas e memoria persistente
- Automatizar acoes deterministicas com hooks em todos os pontos do ciclo de vida
- Trabalhar em multiplas features em paralelo usando git worktrees
- Coordenar equipes de agentes para tarefas complexas de larga escala
- Integrar o Claude Code em pipelines de CI/CD e automacao de deployment
- Aplicar tecnicas avancadas de prompting e boas praticas consolidadas

---

## Modulos

| # | Modulo | Descricao | Tempo Estimado |
|---|--------|-----------|----------------|
| 09 | [Model Context Protocol (MCP)](./09-mcp.md) | Protocolo aberto para conectar Claude a ferramentas externas: transportes HTTP/SSE/Stdio, instalacao completa, escopos, autenticacao OAuth, resources com @, tool search, managed MCP, .mcp.json, casos praticos com GitHub/Sentry/PostgreSQL/Slack | 120-150 min |
| 10 | [Subagentes](./10-subagentes.md) | Assistentes especializados com contexto isolado: built-in agents, criacao customizada, frontmatter completo, escopos, memoria persistente, background execution, padroes avancados, 5+ exemplos completos | 90-120 min |
| 11 | [Hooks - Automacao Deterministica](./11-hooks.md) | Comandos shell automaticos em pontos do ciclo de vida: todos os eventos, input/output JSON, exit codes, 4 tipos de hooks, 8+ exemplos praticos completos, troubleshooting | 90-120 min |
| 12 | [Git Worktrees e Trabalho Paralelo](./12-worktrees.md) | Diretorios isolados para trabalho paralelo: integracao com Claude Code, cleanup automatico, worktrees em subagentes, gerenciamento manual, cenarios praticos | 60-90 min |
| 13 | [Agent Teams](./13-agent-teams.md) | Multiplas instancias coordenadas: lead + teammates, task list compartilhado, mailbox, modos de display, controle de equipe, custo e escala, limitacoes, casos de uso detalhados | 90-120 min |
| 14 | [Automacao e Deployment](./14-automacao-deployment.md) | Claude Code em CI/CD: modo nao-interativo, GitHub Actions, plataformas de deployment, webhooks, Claude como MCP server, pipelines automatizados, scripts batch | 90-120 min |
| 15 | [Prompting Avancado e Boas Praticas](./15-prompting-avancado-boas-praticas.md) | 4 principios fundamentais, prompting efetivo, 5 anti-padroes, workflows por tipo de tarefa, session management, CLAUDE.md best practices, extended thinking, otimizacao de performance, colaboracao em equipe | 90-120 min |

---

## Pre-requisitos

- **Nivel 01 e 02 completos**: voce deve dominar fundamentos, configuracao, permissoes, comandos slash e skills
- Terminal avancado: confortavel com shell scripting, JSON, pipes complexos, variaveis de ambiente
- Git avancado: worktrees, rebase, cherry-pick, resolucao de conflitos
- Experiencia com pelo menos um projeto real usando Claude Code
- Conta Anthropic com plano Max (recomendado para agent teams e uso intensivo)

## Mentalidade Deste Nivel

Pense neste nivel como a diferenca entre **pilotar um aviao** e **projetar a rota de voo e coordenar a frota**. Nos niveis anteriores, voce aprendeu a operar o Claude Code. Agora, voce vai aprender a construir **sistemas** em torno do Claude Code -- ecossistemas de agentes, ferramentas, automacoes e integracao que multiplicam sua capacidade.

O investimento aqui nao e apenas em produtividade individual. E em criar **infraestrutura de inteligencia** que beneficia todo o time e todo o pipeline de desenvolvimento.

## Como Estudar

1. **Leia o modulo completo** antes de fazer o lab pratico
2. **Tenha um projeto real aberto** - os conceitos avancados so fazem sentido com contexto real
3. **Faca o lab pratico** ao final de cada modulo - sao mais complexos que nos niveis anteriores
4. **Combine conceitos**: use MCP + subagentes + hooks juntos para ver o poder real
5. **Documente seus padroes**: crie seus proprios templates de agentes, hooks e skills
6. **Itere e refine**: volte aos modulos conforme descobre novos casos de uso

## Proximos Passos

Apos completar o nivel avancado, avance para o **Nivel 04 - Pratico**, onde voce vai aplicar tudo que aprendeu em projetos reais completos: desenvolvimento web, aplicacoes full-stack, e um projeto final integrado.

---

> "A diferenca entre um usuario avancado e um especialista nao e o que ele sabe -- e o que ele automatiza."
