# Nivel 04 - Pratico: Projetos Hands-On

> Coloque tudo em pratica: construa projetos reais do zero ao deploy usando todos os conceitos aprendidos

---

## Visao Geral

O nivel pratico e onde todo o conhecimento acumulado nos 15 modulos anteriores se transforma em **resultado concreto**. Aqui nao ha mais teoria -- apenas projetos reais, construidos passo a passo com Claude Code como seu parceiro de engenharia.

Cada modulo deste nivel e um **projeto completo**: do setup ao deploy, passando por planejamento, implementacao, testes, versionamento e publicacao. Os prompts exatos a usar com Claude Code estao documentados em cada etapa, para que voce possa seguir e reproduzir o workflow inteiro.

A progressao e intencional:

1. **Modulo 16**: Projeto simples (pagina web estatica) -- foco no workflow basico
2. **Modulo 17**: Projeto intermediario (app full-stack) -- foco em integrações e TDD
3. **Modulo 18**: Projeto final (SaaS completo) -- foco em aplicar TODOS os conceitos

Ao concluir este nivel, voce sera capaz de:

- Construir qualquer tipo de projeto web usando Claude Code como par de programacao
- Aplicar o workflow Plan -> Implement -> Test -> Commit -> Deploy de forma natural
- Configurar ambientes profissionais com CLAUDE.md, skills, agents, hooks e MCP
- Usar TDD de forma pratica com Claude Code executando o loop red-green-refactor
- Fazer deploy automatizado com CI/CD
- Avaliar criticamente o output do Claude Code e iterar ate atingir qualidade de producao

---

## Modulos

| # | Modulo | Descricao | Tempo Estimado |
|---|--------|-----------|----------------|
| 16 | [Projeto Pratico: Pagina Web Completa](./16-projeto-web.md) | Landing page profissional do zero: HTML semantico, CSS mobile-first, JavaScript interativo, TDD com Jest, acessibilidade WCAG 2.1 AA, git workflow, deploy em Netlify/Vercel/GitHub Pages | 3-4 horas |
| 17 | [Projeto Pratico: App Full-Stack](./17-projeto-fullstack.md) | Gerador de propostas comerciais: Next.js + TypeScript + Supabase + Stripe, autenticacao completa, CRUD com TDD, pagamentos, MCP servers, skills customizadas, deploy na Vercel com CI/CD | 6-8 horas |
| 18 | [Projeto Final: Aplicando Todos os Conceitos](./18-projeto-final.md) | Projeto capstone: SaaS dashboard demonstrando TODOS os 17 modulos anteriores, incluindo skills, agents, hooks, MCP, worktrees, agent teams, Plan Mode, TDD. Com rubrica de avaliacao e desafios extras | 8-12 horas |

---

## Pre-requisitos

- **Niveis 01, 02 e 03 concluidos** (especialmente os labs praticos de cada modulo)
- Node.js 18+ instalado
- Git configurado com conta GitHub
- Contas (gratuitas) em: Supabase, Stripe (modo teste), Vercel ou Netlify
- Claude Code instalado, autenticado e com plano ativo
- Confortavel com terminal, Git, e pelo menos um framework web

## Mentalidade Deste Nivel

Este nivel e sobre **fazer**. A diferenca entre saber e dominar e a pratica repetida. Voce vai:

- **Errar**: e esperado. O importante e diagnosticar e corrigir com ajuda do Claude Code
- **Iterar**: a primeira versao nunca e a final. Refine, melhore, otimize
- **Decidir**: voce tera autonomia para fazer escolhas tecnicas. Nao existe resposta unica
- **Documentar**: registre o que funcionou e o que nao funcionou para referencia futura

## Como Estudar

1. **Siga a ordem dos modulos** -- cada um prepara para o proximo
2. **Nao copie e cole cegamente** -- entenda cada prompt antes de usar
3. **Adapte ao seu contexto** -- os projetos sao sugestoes, voce pode modificar o dominio
4. **Faca pausas** -- sessoes de 2-3 horas sao mais produtivas que maratonas
5. **Use `/cost` e `/context`** ao longo de cada sessao para monitorar consumo
6. **Use `/clear` entre tarefas distintas** para manter o contexto limpo

## Estimativa de Custo

| Modulo | Sessoes | Custo Estimado (Claude Code) |
|--------|---------|-------------------------------|
| 16 | 1-2 | $3-6 |
| 17 | 2-3 | $8-15 |
| 18 | 3-4 | $15-25 |
| **Total** | **6-9** | **$26-46** |

Esses valores sao estimativas baseadas em uso moderado com modelo Sonnet. Uso de Opus ou agent teams aumenta o custo.

## O Que Voce Tera ao Final

Ao completar os tres modulos deste nivel, voce tera:

1. **Uma landing page profissional** publicada na internet (Modulo 16)
2. **Um app full-stack funcional** com auth, pagamentos e deploy (Modulo 17)
3. **Um SaaS dashboard completo** demonstrando dominio total do Claude Code (Modulo 18)
4. **Um portfolio de configuracoes** (.claude/ completo) reutilizavel em projetos futuros
5. **Confianca** para usar Claude Code em qualquer projeto profissional

---

> "A teoria te ensina o caminho. A pratica te faz caminhar. Agora e a hora de caminhar."

[Voltar: Nivel 03 - Avancado](../03-avancado/README.md) | [Inicio: README do Treinamento](../README.md)
