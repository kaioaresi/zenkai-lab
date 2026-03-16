# Modulo 13 - Hierarquia CLAUDE.md

> **Task Statement 3.1** | Dominio 3: Claude Code Configuration & Workflows (20%)
> Metodo Feynman: 30% Teoria | 70% Pratica

---

## Pergunta Gatilho

> Um novo desenvolvedor entrou no time na segunda-feira. Ele usa Claude Code no mesmo repositorio que o resto do time. Porem, o Claude dele nao segue as convencoes de naming de API que todos os outros seguem. O CLAUDE.md do projeto existe e esta correto. O que esta acontecendo?

---

## Analogia Feynman

Imagine tres camadas de roupa:

1. **Roupa intima** (User-level `~/.claude/CLAUDE.md`) -- so voce ve. Ninguem mais tem acesso. Nao vai no git.
2. **Uniforme do time** (Project-level `.claude/CLAUDE.md`) -- todos do time usam. Vai no git, e compartilhado.
3. **Crachas de setor** (Directory-level `subdir/CLAUDE.md`) -- regras especificas de um diretorio.

Se voce coloca a regra de naming na roupa intima, o novo membro do time chega pelado -- sem nenhuma instrucao. O uniforme e o que garante que todos jogam com as mesmas regras.

---

## Teoria (30%)

### Os Tres Niveis da Hierarquia

| Nivel | Caminho | Versionado (Git)? | Compartilhado? | Caso de Uso |
|-------|---------|-------------------|----------------|-------------|
| **User** | `~/.claude/CLAUDE.md` | NAO | NAO | Preferencias pessoais (editor, idioma, estilo) |
| **Project** | `.claude/CLAUDE.md` (raiz do repo) | SIM | SIM | Convencoes do time, padroes de API, stack |
| **Directory** | `subdir/CLAUDE.md` | SIM | SIM | Regras especificas de um subdiretorio |

### Ordem de Carregamento

```
User-level (pessoal)
  └── Project-level (time)
       └── Directory-level (subdiretorio)
```

Todas as camadas sao carregadas simultaneamente. Em caso de conflito, a camada mais especifica (directory) tem precedencia sobre a mais geral (user).

### Organizacao Modular

Em projetos grandes, um unico CLAUDE.md fica inchado. A solucao e modularizar:

```
.claude/
├── CLAUDE.md          # Arquivo principal (pode importar outros)
├── rules/
│   ├── api-naming.md
│   ├── testing.md
│   └── security.md
```

**Sintaxe de import** no CLAUDE.md principal:

```markdown
@import rules/api-naming.md
@import rules/testing.md
@import rules/security.md
```

### Comando /memory

Quando o comportamento do Claude esta inconsistente e voce nao sabe qual instrucao esta sendo carregada:

```
/memory
```

Esse comando mostra exatamente quais arquivos CLAUDE.md estao ativos na sessao atual, permitindo debugar conflitos entre niveis.

### Conceitos Criticos para o Exame

- **User-level NAO e versionado** -- regras que devem ser compartilhadas NUNCA devem ficar aqui
- **Project-level E versionado** -- este e o local correto para convencoes do time
- **@import** permite organizacao modular sem duplicar conteudo
- **Directory CLAUDE.md** aplica-se APENAS ao diretorio onde esta (nao a subdiretorios recursivamente de forma automatica)

---

## Armadilhas do Exame

### Armadilha #1: A Favorita do Exame
**Cenario**: Novo membro do time nao segue convencoes. CLAUDE.md do projeto esta correto.

**Resposta errada**: "O CLAUDE.md do projeto tem um bug"
**Resposta correta**: As instrucoes estao no **user-level** (`~/.claude/CLAUDE.md`) de outro desenvolvedor, que nunca e compartilhado.

### Armadilha #2: Confundir Escopo
**Cenario**: Regra precisa valer para todos do time em todos os diretorios.

**Resposta errada**: Colocar em `~/.claude/CLAUDE.md`
**Resposta correta**: Colocar em `.claude/CLAUDE.md` (project-level, versionado no git)

### Armadilha #3: Directory vs Path-Specific
**Cenario**: Regra precisa valer para arquivos `*.test.tsx` espalhados em 50 diretorios.

**Resposta errada**: Criar CLAUDE.md em cada diretorio
**Resposta correta**: Usar path-specific rules em `.claude/rules/` com glob patterns (Modulo 15)

---

## Lab Pratico (70%)

### Cenario

Voce trabalha em um time de 5 pessoas no repositorio `api-gateway`. A situacao:

- **Desenvolvedor A** (voce): Claude segue perfeitamente as convencoes de naming de API (camelCase para campos JSON, kebab-case para URLs)
- **Desenvolvedor B** (entrou na semana passada): Claude dele gera campos em snake_case e URLs em camelCase
- Ambos trabalham no mesmo repositorio
- O repositorio tem um `.claude/CLAUDE.md` correto com as convencoes

### Exercicio 1: Diagnostico (10 min)

Sem rodar nenhum comando ainda, responda:

1. Por que o Desenvolvedor A tem o comportamento correto e o B nao?
2. Onde provavelmente estao as instrucoes que o A segue mas o B nao tem?
3. Qual comando o Desenvolvedor B poderia usar para diagnosticar isso?

<details>
<summary>Resposta</summary>

1. O Desenvolvedor A provavelmente tem instrucoes adicionais no **user-level** (`~/.claude/CLAUDE.md`) que reforcem ou definam as convencoes de naming. O Desenvolvedor B, sendo novo, nao tem esse arquivo.
2. Em `~/.claude/CLAUDE.md` do Desenvolvedor A -- arquivo pessoal, nao versionado, nao compartilhado.
3. O comando `/memory` mostra quais CLAUDE.md estao carregados na sessao.

</details>

### Exercicio 2: Correcao (15 min)

Crie a estrutura correta de arquivos para que TODOS os desenvolvedores (atuais e futuros) sigam as convencoes:

```bash
# Passo 1: Crie o diretorio de regras
mkdir -p .claude/rules

# Passo 2: Crie o arquivo de convencoes de API
cat > .claude/rules/api-naming.md << 'EOF'
# Convencoes de Naming - API Gateway

## Campos JSON
- Sempre usar camelCase: userId, createdAt, orderTotal
- NUNCA usar snake_case: user_id, created_at, order_total

## URLs
- Sempre usar kebab-case: /api/user-profiles, /api/order-items
- NUNCA usar camelCase: /api/userProfiles, /api/orderItems

## Exemplos

### Correto
```json
{
  "userId": "abc-123",
  "createdAt": "2025-01-15T10:00:00Z",
  "orderTotal": 150.00
}
```

### Incorreto
```json
{
  "user_id": "abc-123",
  "created_at": "2025-01-15T10:00:00Z",
  "order_total": 150.00
}
```
EOF
```

```bash
# Passo 3: Atualize o CLAUDE.md principal com import
cat > .claude/CLAUDE.md << 'EOF'
# API Gateway - Convencoes do Time

Este projeto e um API Gateway em Node.js/TypeScript.

## Regras
@import rules/api-naming.md

## Stack
- Runtime: Node.js 20
- Linguagem: TypeScript 5.x
- Framework: Express.js
- Testes: Jest
EOF
```

```bash
# Passo 4: Commite para que o time todo tenha acesso
git add .claude/
git commit -m "feat: add CLAUDE.md with API naming conventions"
```

### Exercicio 3: Migracao de User para Project (10 min)

Voce descobre que o Desenvolvedor A tem este conteudo em `~/.claude/CLAUDE.md`:

```markdown
# Minhas Regras

## API Naming
- JSON fields: camelCase
- URLs: kebab-case

## Pessoal
- Prefiro respostas em portugues
- Use comentarios detalhados no codigo
```

Separe o que deve ir para **project-level** e o que deve ficar em **user-level**:

<details>
<summary>Resposta</summary>

**Deve ir para `.claude/CLAUDE.md` (project-level)**:
- Regras de API Naming (camelCase, kebab-case) -- sao convencoes do TIME

**Deve ficar em `~/.claude/CLAUDE.md` (user-level)**:
- Preferencia de idioma (portugues) -- e PESSOAL
- Estilo de comentarios -- e PESSOAL

**Regra geral**: Se a regra deve ser seguida por TODOS, vai no project-level. Se e preferencia individual, fica no user-level.

</details>

### Exercicio 4: Organizacao Modular (15 min)

O projeto cresceu e agora tem convencoes para: naming de API, testes, seguranca, logging, e banco de dados. Crie a estrutura modular completa:

```bash
mkdir -p .claude/rules

# Crie cada arquivo de regra
touch .claude/rules/api-naming.md
touch .claude/rules/testing.md
touch .claude/rules/security.md
touch .claude/rules/logging.md
touch .claude/rules/database.md
```

Atualize o `.claude/CLAUDE.md` principal:

```markdown
# API Gateway - Convencoes do Time

## Stack
- Runtime: Node.js 20
- Linguagem: TypeScript 5.x

## Regras do Projeto
@import rules/api-naming.md
@import rules/testing.md
@import rules/security.md
@import rules/logging.md
@import rules/database.md
```

**Pergunta**: Qual a vantagem dessa abordagem sobre um unico CLAUDE.md gigante?

<details>
<summary>Resposta</summary>

1. **Manutencao**: Cada arquivo tem um unico proposito, facil de encontrar e editar
2. **Code review**: PRs que mudam regras de teste nao poluem regras de seguranca
3. **Tokens**: Organizacao clara ajuda o modelo a encontrar regras relevantes
4. **Onboarding**: Novos membros entendem a estrutura rapidamente

</details>

---

## Questoes de Simulado

### Questao 1

Um time de 8 desenvolvedores trabalha no mesmo repositorio. O tech lead configurou convencoes de codigo detalhadas no Claude Code. Novos membros do time reportam que o Claude nao segue essas convencoes. Onde PROVAVELMENTE estao as instrucoes?

- A) Em `.claude/CLAUDE.md` no repositorio, mas com erro de sintaxe
- B) Em `~/.claude/CLAUDE.md` no computador do tech lead
- C) Em um arquivo `.clauderc` na raiz do projeto
- D) Em variaveis de ambiente do sistema do tech lead

<details>
<summary>Resposta</summary>

**B) Em `~/.claude/CLAUDE.md` no computador do tech lead**

O user-level CLAUDE.md (`~/.claude/CLAUDE.md`) NAO e versionado e NAO e compartilhado. Se o tech lead colocou as convencoes la, apenas ele tera acesso. Novos membros nao recebem essas instrucoes. A solucao e mover para `.claude/CLAUDE.md` (project-level), que e versionado no git.

</details>

### Questao 2

Um projeto precisa de regras diferentes para o diretorio `frontend/` (React) e `backend/` (Python). Qual abordagem e MAIS adequada?

- A) Dois arquivos `~/.claude/CLAUDE.md` separados, um para cada desenvolvedor
- B) Um unico `.claude/CLAUDE.md` com todas as regras misturadas
- C) Arquivos `frontend/CLAUDE.md` e `backend/CLAUDE.md` com regras especificas de cada diretorio
- D) Usar variaveis de ambiente para alternar entre configs

<details>
<summary>Resposta</summary>

**C) Arquivos `frontend/CLAUDE.md` e `backend/CLAUDE.md` com regras especificas de cada diretorio**

Directory-level CLAUDE.md e exatamente para isso: regras que se aplicam apenas a um diretorio especifico. A opcao A nao e compartilhada com o time. A opcao B mistura contextos desnecessariamente. A opcao D nao existe como mecanismo do Claude Code.

</details>

### Questao 3

Qual comando permite verificar quais arquivos CLAUDE.md estao sendo carregados na sessao atual do Claude Code?

- A) `claude --list-config`
- B) `/memory`
- C) `claude config show`
- D) `/debug claude-md`

<details>
<summary>Resposta</summary>

**B) /memory**

O comando `/memory` exibe os arquivos CLAUDE.md ativos na sessao, permitindo diagnosticar por que certas instrucoes nao estao sendo seguidas. E a ferramenta principal para debugar comportamento inconsistente entre desenvolvedores.

</details>

### Questao 4

Um time quer organizar um CLAUDE.md extenso em modulos separados. Qual e o mecanismo correto?

- A) Criar multiplos `.claude/CLAUDE.md` com sufixos numerados
- B) Usar `@import rules/nome-do-arquivo.md` no CLAUDE.md principal
- C) Adicionar links simbolicos para arquivos externos
- D) Usar `#include` como em C/C++

<details>
<summary>Resposta</summary>

**B) Usar `@import rules/nome-do-arquivo.md` no CLAUDE.md principal**

A sintaxe `@import` permite modularizar o CLAUDE.md, importando arquivos do diretorio `.claude/rules/`. Isso mantém a organizacao limpa e facilita manutencao. As outras opcoes nao sao mecanismos validos do Claude Code.

</details>

---

## Checkpoint Feynman

Explique para um colega que nunca usou Claude Code:

1. **Por que existem tres niveis de CLAUDE.md?** (Dica: pense em "quem precisa saber")
2. **Qual e o erro mais comum que causa inconsistencia entre desenvolvedores?** (Dica: onde a regra esta salva)
3. **Como voce organizaria as regras de um projeto com 10 convencoes diferentes?** (Dica: modularizacao)

Se voce consegue explicar esses tres pontos sem consultar as notas, voce domina o Task Statement 3.1.

---

> **Proximo modulo**: [Modulo 14 - Slash Commands e Skills Customizadas](./modulo-14-slash-commands-skills.md)
