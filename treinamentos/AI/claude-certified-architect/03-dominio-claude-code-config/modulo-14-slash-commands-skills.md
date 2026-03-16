# Modulo 14 - Slash Commands e Skills Customizadas

> **Task Statement 3.2** | Dominio 3: Claude Code Configuration & Workflows (20%)
> Metodo Feynman: 30% Teoria | 70% Pratica

---

## Pergunta Gatilho

> Seu time quer que todos os desenvolvedores tenham um comando `/review` padronizado para code review. Ao mesmo tempo, voce pessoalmente quer um comando `/brainstorm` que gera saida verbosa para ideacao. Onde cada um desses comandos deve ficar? E como evitar que a saida verbosa do brainstorm polua o contexto principal?

---

## Analogia Feynman

Pense em uma empresa:

- **CLAUDE.md** = Manual do Funcionario. Todos leem no primeiro dia. Esta sempre ativo, sempre carregado. Define como a empresa funciona.
- **Commands** = Procedimentos operacionais. Voce so executa quando precisa: "Procedimento de review", "Procedimento de deploy". Sao acionados sob demanda.
- **Skills** = Especialistas on-call. Quando voce precisa de um especialista em seguranca, chama ele. Ele vem com seu proprio contexto, faz o trabalho, e vai embora.

A diferenca crucial: o Manual esta sempre aberto na mesa. Os Procedimentos e Especialistas so sao chamados quando necessarios.

---

## Teoria (30%)

### Custom Slash Commands

Arquivos Markdown que definem procedimentos reutilizaveis. Dois escopos:

| Escopo | Caminho | Compartilhado? | Caso de Uso |
|--------|---------|----------------|-------------|
| **Project** | `.claude/commands/` | SIM (git) | `/review`, `/deploy`, `/test` do time |
| **Personal** | `~/.claude/commands/` | NAO | `/brainstorm`, `/daily`, workflows pessoais |

**Estrutura de arquivo**:

```
.claude/commands/review.md
```

Isso cria o comando `/project:review` (project-scoped) automaticamente.

```
~/.claude/commands/brainstorm.md
```

Isso cria o comando `/user:brainstorm` (personal).

### Frontmatter de Commands

```yaml
---
context: fork
allowed-tools: ["Read", "Grep", "Glob"]
argument-hint: "caminho do arquivo ou diretorio para revisar"
---
```

| Campo | Funcao | Quando Usar |
|-------|--------|-------------|
| `context: fork` | Isola a execucao em um subagente separado | Saida verbosa que poluiria o contexto principal |
| `allowed-tools` | Restringe quais tools o command pode usar | Seguranca: evitar que um command de leitura faca writes |
| `argument-hint` | Texto de ajuda mostrado ao usuario | Sempre que o command aceita argumentos |

### Skills

Skills sao workflows mais complexos que commands. Ficam em `.claude/skills/` com um arquivo `SKILL.md`:

```
.claude/skills/
├── security-review/
│   └── SKILL.md
├── api-design/
│   └── SKILL.md
```

Tambem podem ser pessoais:

```
~/.claude/skills/
├── brainstorm/
│   └── SKILL.md
```

**Diferenca chave entre Commands e Skills**:

| Aspecto | Commands | Skills |
|---------|----------|--------|
| Complexidade | Procedimentos simples | Workflows multi-etapa |
| Estrutura | Arquivo unico `.md` | Diretorio com `SKILL.md` |
| Ativacao | Slash command explicito | Claude pode sugerir ou usuario invoca |
| Contexto | Pode usar `context: fork` | Carrega contexto do diretorio da skill |

### Distincao Critica: CLAUDE.md vs Commands/Skills

| CLAUDE.md | Commands/Skills |
|-----------|----------------|
| **Sempre carregado** | **Sob demanda** |
| Padroes universais | Procedimentos especificos |
| "Sempre use camelCase" | "Quando pedirem review, faca X, Y, Z" |
| Consome tokens SEMPRE | Consome tokens APENAS quando invocado |

**Regra do exame**: Se uma instrucao deve valer SEMPRE, vai no CLAUDE.md. Se e um procedimento que roda sob demanda, vai em commands/skills.

### context: fork - O Isolador

Quando um command gera muita saida (logs, analises longas, exploracao), usar `context: fork` evita que essa saida polua a janela de contexto principal.

Sem fork:
```
[contexto principal] <-- recebe TODA a saida verbosa, desperdicando tokens
```

Com fork:
```
[contexto principal] <-- recebe apenas o RESUMO
    └── [subagente fork] <-- processa toda a saida verbosa aqui
```

---

## Armadilhas do Exame

### Armadilha #1: Procedimento no CLAUDE.md

**Cenario**: Time coloca o passo-a-passo de code review no CLAUDE.md.

**Problema**: CLAUDE.md e carregado SEMPRE, gastando tokens mesmo quando ninguem esta fazendo review.
**Correcao**: Mover para `.claude/commands/review.md` -- so carrega quando `/review` e invocado.

### Armadilha #2: Sem Fork para Saida Verbosa

**Cenario**: Command de analise de seguranca gera 500 linhas de output.

**Problema**: Sem `context: fork`, essas 500 linhas entram no contexto principal, reduzindo espaco para o trabalho real.
**Correcao**: Adicionar `context: fork` no frontmatter.

### Armadilha #3: Personal vs Project

**Cenario**: Desenvolvedor cria `/review` em `~/.claude/commands/`.

**Problema**: So funciona no computador dele. Resto do time nao tem acesso.
**Correcao**: Mover para `.claude/commands/review.md` no repositorio.

---

## Lab Pratico (70%)

### Cenario

Seu time precisa de:
1. Um comando `/review` padronizado para TODOS (code review com checklist)
2. Um comando `/brainstorm` pessoal para voce (ideacao com saida verbosa)
3. Uma skill de security review que o Claude pode sugerir quando detecta problemas de seguranca

### Exercicio 1: Criar o Command /review do Time (15 min)

```bash
# Crie o diretorio de commands do projeto
mkdir -p .claude/commands
```

Crie o arquivo `.claude/commands/review.md`:

```markdown
---
allowed-tools: ["Read", "Grep", "Glob"]
argument-hint: "caminho do arquivo ou diretorio para revisar"
---

# Code Review Checklist

Analise o codigo no caminho fornecido seguindo esta checklist:

## 1. Corretude
- O codigo faz o que deveria?
- Ha edge cases nao tratados?
- Os tipos estao corretos?

## 2. Seguranca
- Ha inputs nao validados?
- Ha secrets hardcoded?
- Ha SQL injection ou XSS possivel?

## 3. Performance
- Ha queries N+1?
- Ha loops desnecessarios?
- Ha alocacoes excessivas de memoria?

## 4. Manutencao
- Os nomes sao descritivos?
- Ha duplicacao de codigo?
- O codigo segue as convencoes do CLAUDE.md?

## Output
Gere um relatorio com:
- APROVADO / REPROVADO
- Lista de issues encontradas (severity: alta/media/baixa)
- Sugestoes de melhoria
```

**Teste**: No Claude Code, digite `/project:review src/controllers/user.ts`

### Exercicio 2: Criar o Command Pessoal /brainstorm (10 min)

```bash
# Crie o diretorio de commands pessoais
mkdir -p ~/.claude/commands
```

Crie o arquivo `~/.claude/commands/brainstorm.md`:

```markdown
---
context: fork
argument-hint: "descreva o problema ou funcionalidade para brainstorm"
---

# Brainstorm Session

Voce e um facilitador de brainstorm. Para o problema descrito:

## Fase 1: Divergencia (gere o maximo de ideias)
- Liste pelo menos 10 abordagens diferentes
- Inclua ideias nao convencionais
- Nao filtre nada ainda

## Fase 2: Analise
Para cada ideia, avalie:
- Viabilidade tecnica (1-5)
- Esforco de implementacao (1-5)
- Impacto (1-5)

## Fase 3: Convergencia
- Selecione as 3 melhores ideias
- Para cada uma, esboce um plano de implementacao em alto nivel

## Resumo Final
Retorne APENAS o resumo com as 3 melhores ideias e seus planos.
```

**Perguntas**:

1. Por que usamos `context: fork` neste command?
2. Este command aparece para outros membros do time?
3. O que o contexto principal recebe apos a execucao?

<details>
<summary>Respostas</summary>

1. Porque a Fase 1 (10+ ideias) e Fase 2 (analise detalhada) geram muita saida verbosa. O fork isola isso e retorna apenas o resumo.
2. NAO. Esta em `~/.claude/commands/`, que e pessoal e nao versionado.
3. Apenas o resumo final -- as fases intermediarias ficam no subagente.

</details>

### Exercicio 3: Criar uma Skill de Security Review (15 min)

```bash
# Crie o diretorio da skill
mkdir -p .claude/skills/security-review
```

Crie o arquivo `.claude/skills/security-review/SKILL.md`:

```markdown
# Security Review Skill

## Quando Usar
Esta skill deve ser usada quando:
- O codigo lida com autenticacao ou autorizacao
- Ha manipulacao de dados sensiveis (PII, financeiro)
- Ha integracao com APIs externas
- Ha manipulacao de input do usuario

## Processo

### 1. Identificar Superficie de Ataque
- Listar todos os pontos de entrada de dados
- Identificar fluxos de dados sensiveis
- Mapear dependencias externas

### 2. Verificar OWASP Top 10
- [ ] Injection (SQL, NoSQL, Command)
- [ ] Broken Authentication
- [ ] Sensitive Data Exposure
- [ ] XML External Entities (XXE)
- [ ] Broken Access Control
- [ ] Security Misconfiguration
- [ ] Cross-Site Scripting (XSS)
- [ ] Insecure Deserialization
- [ ] Known Vulnerabilities (dependencies)
- [ ] Insufficient Logging

### 3. Verificar Praticas do Projeto
- Validacao de input com schemas (Zod/Joi)
- Sanitizacao de output
- Rate limiting
- Logging de eventos de seguranca

## Output
Relatorio com:
- Vulnerabilidades encontradas (critica/alta/media/baixa)
- Recomendacoes de correcao
- Referencia OWASP para cada item
```

### Exercicio 4: Diagnostico de Escopo (10 min)

Para cada situacao, indique onde a instrucao deve ficar:

| Situacao | CLAUDE.md | Command Project | Command Personal | Skill |
|----------|-----------|-----------------|------------------|-------|
| "Sempre use TypeScript strict mode" | | | | |
| "Procedimento de deploy para staging" | | | | |
| "Meu workflow pessoal de daily standup" | | | | |
| "Analise de performance quando detectar N+1" | | | | |
| "Todos os imports devem ser absolutos" | | | | |

<details>
<summary>Respostas</summary>

| Situacao | CLAUDE.md | Command Project | Command Personal | Skill |
|----------|-----------|-----------------|------------------|-------|
| "Sempre use TypeScript strict mode" | X | | | |
| "Procedimento de deploy para staging" | | X | | |
| "Meu workflow pessoal de daily standup" | | | X | |
| "Analise de performance quando detectar N+1" | | | | X |
| "Todos os imports devem ser absolutos" | X | | | |

**Regra**: "Sempre" = CLAUDE.md. "Procedimento sob demanda do time" = Command Project. "Meu workflow" = Command Personal. "Quando detectar X, faca Y" = Skill.

</details>

---

## Questoes de Simulado

### Questao 1

Um time tem um procedimento de code review com 15 passos detalhados. Atualmente esta no CLAUDE.md do projeto. Os desenvolvedores reclamam que o Claude esta lento e gastando muitos tokens mesmo em tarefas simples. Qual e a melhor solucao?

- A) Reduzir os 15 passos para 5 no CLAUDE.md
- B) Mover o procedimento para `.claude/commands/review.md`
- C) Mover o procedimento para `~/.claude/commands/review.md` de cada desenvolvedor
- D) Colocar o procedimento em um arquivo `.claude/rules/review.md` com path-specific rules

<details>
<summary>Resposta</summary>

**B) Mover o procedimento para `.claude/commands/review.md`**

Commands sao carregados sob demanda, enquanto CLAUDE.md e carregado SEMPRE. Mover para um command elimina o gasto de tokens em tarefas que nao sao review. A opcao C nao e compartilhada. A opcao D (path-specific) e para convencoes por tipo de arquivo, nao procedimentos.

</details>

### Questao 2

Um desenvolvedor criou um slash command que analisa logs de producao e gera relatorios extensos (centenas de linhas). O contexto principal do Claude esta ficando poluido. Qual configuracao de frontmatter resolve isso?

- A) `output: minimal`
- B) `verbose: false`
- C) `context: fork`
- D) `max-tokens: 100`

<details>
<summary>Resposta</summary>

**C) `context: fork`**

O `context: fork` isola a execucao em um subagente separado. Toda a saida verbosa fica no subagente, e apenas um resumo retorna para o contexto principal. As outras opcoes nao sao configuracoes validas de frontmatter.

</details>

### Questao 3

Qual e a diferenca PRINCIPAL entre Skills e CLAUDE.md?

- A) Skills suportam TypeScript, CLAUDE.md so suporta Markdown
- B) Skills sao carregadas sob demanda para workflows especificos, CLAUDE.md e sempre carregado como padrao universal
- C) Skills podem usar tools, CLAUDE.md nao pode referenciar tools
- D) Skills sao pessoais, CLAUDE.md e sempre compartilhado

<details>
<summary>Resposta</summary>

**B) Skills sao carregadas sob demanda para workflows especificos, CLAUDE.md e sempre carregado como padrao universal**

Esta e a distincao fundamental. CLAUDE.md define padroes que valem SEMPRE (convencoes, stack, regras). Skills definem workflows que sao ativados quando necessario (security review, performance analysis). A opcao D e incorreta porque ambos podem ter versoes pessoais e de projeto.

</details>

---

## Checkpoint Feynman

Explique para um colega:

1. **Quando voce colocaria uma instrucao no CLAUDE.md vs em um command?** (Dica: "sempre ativo" vs "sob demanda")
2. **O que acontece quando um command verboso roda SEM `context: fork`?** (Dica: poluicao de contexto)
3. **Qual a diferenca entre `.claude/commands/` e `~/.claude/commands/`?** (Dica: quem tem acesso)

Se voce consegue explicar esses tres pontos sem consultar as notas, voce domina o Task Statement 3.2.

---

> **Proximo modulo**: [Modulo 15 - Regras Path-Specific](./modulo-15-regras-path-specific.md)
