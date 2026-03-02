# Modulo 04 - CLAUDE.md: O Cerebro do Projeto

> O arquivo mais importante do seu projeto quando voce usa Claude Code. Domine-o e multiplique sua produtividade.

---

## Indice

1. [O que e e por que e essencial](#41-o-que-e-e-por-que-e-essencial)
2. [CLAUDE.md vs Prompts Manuais](#42-claudemd-vs-prompts-manuais)
3. [Hierarquia completa com prioridades](#43-hierarquia-completa-com-prioridades)
4. [O que incluir](#44-o-que-incluir)
5. [O que NAO incluir](#45-o-que-nao-incluir)
6. [Tamanho e performance](#46-tamanho-e-performance)
7. [Importar arquivos com @](#47-importar-arquivos-com-)
8. [Memoria automatica](#48-memoria-automatica)
9. [Rules organizadas](#49-rules-organizadas)
10. [claudeMdExcludes para monorepos](#410-claudemdexcludes-para-monorepos)
11. [/init para gerar CLAUDE.md](#411-init-para-gerar-claudemd-automaticamente)
12. [Exemplos completos](#412-exemplos-completos-de-claudemd)
13. [Lab pratico](#413-lab-pratico)

---

## 4.1 O que e e por que e essencial

### O conceito

O `CLAUDE.md` e um arquivo de texto em Markdown que contem **instrucoes persistentes** para o Claude Code. Toda vez que voce inicia uma sessao, o Claude le este arquivo automaticamente e incorpora as instrucoes ao seu comportamento.

### A analogia: onboarding de um dev novo

Imagine que voce contratou um desenvolvedor junior extremamente talentoso. Ele sabe programar muito bem, mas nao conhece **nada** sobre o seu projeto. O que voce faria?

Voce escreveria um documento de onboarding explicando:

- "Para rodar o projeto, use `bun dev`, nao `npm start`"
- "Nossos testes ficam em `__tests__/` e usamos Vitest"
- "Nunca faca push direto na main - sempre crie PR"
- "O modulo de pagamento esta em `src/billing/` e usa Stripe"
- "Usamos ES modules, nunca CommonJS"

O `CLAUDE.md` e **exatamente** esse documento de onboarding. A diferenca e que, em vez de um humano lendo, e o Claude Code que le e segue essas instrucoes em cada sessao.

### Por que e essencial

Sem CLAUDE.md, voce precisa repetir as mesmas instrucoes a cada sessao:

```
> Use bun, nao npm
> Os testes usam vitest
> O estilo e 2 espacos, sem ponto-e-virgula
> Temos um monorepo com turbo
```

Com CLAUDE.md, tudo isso ja esta carregado. Voce vai direto ao ponto:

```
> Adicione validacao de email no formulario de cadastro
```

Claude ja sabe qual framework usar, onde estao os componentes, como rodar testes e qual estilo seguir.

---

## 4.2 CLAUDE.md vs Prompts Manuais

| Aspecto | Prompt Manual | CLAUDE.md |
|---------|---------------|-----------|
| **Persistencia** | Morre com a sessao | Persiste entre todas as sessoes |
| **Compartilhamento** | Apenas seu | Compartilhavel via git com o time |
| **Consistencia** | Depende de voce lembrar | Sempre carregado, sempre consistente |
| **Contexto** | Consome tokens a cada vez | Carregado uma vez no inicio |
| **Manutencao** | Nenhuma (se perde) | Versionado, revisavel, iteravel |
| **Escopo** | Sessao atual | Projeto inteiro ou subdiretorios |

### Quando usar prompts manuais

Prompts manuais ainda sao uteis para:

- Instrucoes unicas que nao se repetem
- Experimentacao rapida
- Contexto especifico de uma tarefa pontual

### Quando usar CLAUDE.md

Qualquer instrucao que voce se pega repetindo mais de uma vez pertence ao CLAUDE.md.

---

## 4.3 Hierarquia completa com prioridades

O Claude Code le multiplos arquivos CLAUDE.md em uma hierarquia definida. Quando ha conflito entre instrucoes, **a prioridade mais alta prevalece**. A ordem de carregamento e:

### Nivel 1: Managed Policy (Prioridade MAIS ALTA)

```
Linux:   /etc/claude-code/CLAUDE.md
macOS:   /Library/Application Support/ClaudeCode/CLAUDE.md
Windows: C:\Program Files\ClaudeCode\CLAUDE.md
```

**Caracteristicas:**
- Definido pela organizacao/empresa
- **Nao pode ser excluido** pelo usuario (via `claudeMdExcludes`)
- Carregado antes de qualquer outro
- Ideal para politicas corporativas de seguranca, compliance, padroes obrigatorios
- O usuario pode ver o conteudo mas nao pode sobrescreve-lo

**Exemplo de uso:**
```markdown
# Politica da Empresa - NAO REMOVA

## Seguranca
- NUNCA exponha credenciais, tokens ou API keys no codigo
- NUNCA commite arquivos .env
- Sempre use variáveis de ambiente para segredos
- NUNCA desabilite HTTPS em producao

## Compliance
- Todo código deve seguir LGPD para dados de usuários brasileiros
- Logs nao devem conter PII (Personally Identifiable Information)
- Auditoria obrigatoria em operacoes de banco de dados
```

### Nivel 2: Projeto Root (Compartilhado via Git)

```
./CLAUDE.md
# ou
./.claude/CLAUDE.md
```

**Caracteristicas:**
- Vive na raiz do repositorio
- **Commitado no git** - compartilhado com todo o time
- Carregado em toda sessao dentro do projeto
- Se ambos existirem, ambos sao carregados (mas evite duplicacao)

**Quando usar `./CLAUDE.md` vs `./.claude/CLAUDE.md`:**
- `./CLAUDE.md`: visibilidade maxima, todos veem na raiz
- `./.claude/CLAUDE.md`: mais organizado, mantem a raiz limpa

### Nivel 3: Usuario Home (Global)

```
~/.claude/CLAUDE.md
```

**Caracteristicas:**
- Aplicado a **todos** os projetos do usuario
- Nao e compartilhado com o time
- Ideal para preferencias pessoais que se aplicam a qualquer projeto

**Exemplo:**
```markdown
# Preferencias Globais do Usuario

## Idioma
- Sempre responda em portugues brasileiro
- Comentarios de codigo em ingles
- Mensagens de commit em ingles

## Estilo pessoal
- Prefiro explicacoes detalhadas antes de fazer mudancas
- Sempre mostre o diff antes de aplicar
- Use emojis em mensagens de commit (feat: 🚀, fix: 🐛, docs: 📝)
```

### Nivel 4: Local (Pessoal, Gitignored)

```
./CLAUDE.local.md
```

**Caracteristicas:**
- Na raiz do projeto, mas **NAO commitado** (incluido automaticamente no `.gitignore`)
- Instrucoes pessoais para este projeto especifico
- Nao visivel para outros membros do time
- Sobrescreve instrucoes do projeto root quando conflitam

**Exemplo:**
```markdown
# Configuracoes Locais (so minhas)

## Ambiente
- Meu banco local roda na porta 5433 (nao 5432)
- Uso o alias `d` para docker-compose
- Meu editor e o Neovim, nao VS Code

## Preferencias
- Estou focado no modulo de checkout esta semana
- Ignore o diretorio legacy/ - nao vou mexer la
- Quando eu pedir "teste rapido", rode so os testes do modulo atual
```

### Nivel 5: Subdiretorios (Sob Demanda)

```
./src/api/CLAUDE.md
./src/frontend/CLAUDE.md
./packages/auth/CLAUDE.md
```

**Caracteristicas:**
- Carregados **sob demanda** - so quando o Claude acessa arquivos naquele diretorio
- Nao consomem contexto se o Claude nao trabalhar naquela area
- Ideais para instrucoes especificas de modulos, pacotes ou dominios

**Exemplo (`./src/api/CLAUDE.md`):**
```markdown
# API Module

## Padroes
- Handlers seguem o padrao: request validation -> business logic -> response
- Erros usam a classe AppError de src/utils/errors.ts
- Toda rota precisa de middleware de autenticacao (exceto /health e /auth/*)
- Rate limiting obrigatorio em rotas publicas

## Testes
- Testes de integracao em __tests__/integration/
- Fixtures de banco em __tests__/fixtures/
- Rodar: `bun test src/api/`
```

### Diagrama de Prioridade

```
┌─────────────────────────────────────────┐
│  1. Managed Policy                      │  ← Prioridade MAIS ALTA
│     /etc/claude-code/CLAUDE.md          │     Nao pode ser excluido
├─────────────────────────────────────────┤
│  2. Projeto Root                        │  ← Compartilhado (git)
│     ./CLAUDE.md ou .claude/CLAUDE.md    │
├─────────────────────────────────────────┤
│  3. Usuario Home                        │  ← Global pessoal
│     ~/.claude/CLAUDE.md                 │
├─────────────────────────────────────────┤
│  4. Local                               │  ← Pessoal neste projeto
│     ./CLAUDE.local.md                   │     (gitignored)
├─────────────────────────────────────────┤
│  5. Subdiretorios                       │  ← Sob demanda
│     ./src/modulo/CLAUDE.md              │     (carregado quando acessado)
└─────────────────────────────────────────┘
```

> **DICA**: Quando ha conflito de instrucoes, o Claude tenta respeitar a hierarquia, mas na pratica, instrucoes mais especificas (subdiretorios) tendem a prevalecer sobre instrucoes mais genericas (projeto root), desde que nao contradigam managed policies.

---

## 4.4 O que incluir

### Regra de ouro

Inclua tudo que um **novo desenvolvedor precisaria saber** para ser produtivo no projeto, mas que **nao esta obvio** no codigo.

### Comandos de build, test e lint

```markdown
# Comandos

## Build
- `bun run build` - Build de producao
- `bun run dev` - Servidor de desenvolvimento (porta 3000)

## Testes
- `bun test` - Rodar todos os testes
- `bun test src/modulo/` - Testes de um modulo
- `bun test --watch` - Modo watch
- Sempre rode `bun test` antes de commitar

## Lint e Formatacao
- `bun run lint` - ESLint
- `bun run format` - Prettier
- `bun run lint:fix` - Corrigir automaticamente
- Pre-commit hook roda lint automaticamente
```

### Estilo de codigo diferente do padrao

Inclua apenas estilos que **diferem** do que Claude inferiria automaticamente:

```markdown
# Estilo de Codigo

- Usamos tabs (nao espacos) - configurado no .editorconfig
- Sem ponto-e-virgula no TypeScript (estilo Prettier padrao)
- Trailing commas em multi-line arrays e objects
- Imports ordenados: 1) node builtins, 2) externos, 3) internos, 4) relativos
- Componentes React: function declaration (nao arrow function)
- Preferir `interface` ao inves de `type` para objetos
- Enums sao proibidos - usar `as const` objects
```

### Instrucoes de teste e runner

```markdown
# Testes

- Framework: Vitest (NAO Jest, apesar da sintaxe similar)
- Fixtures: `src/__fixtures__/`
- Mocks: co-locados com o teste em `__mocks__/`
- Naming: `descricao.test.ts` (nunca `.spec.ts`)
- Padrao AAA: Arrange, Act, Assert (com comentarios separando)
- Coverage minima: 80% para novos modulos
- Testes de integracao precisam do banco rodando: `docker compose up db -d`
```

### Convencoes de Git e PRs

```markdown
# Git

## Branches
- `feature/<ticket>-descricao-curta`
- `bugfix/<ticket>-descricao-curta`
- `hotfix/<ticket>-descricao-curta`

## Commits
- Conventional Commits: `feat:`, `fix:`, `chore:`, `docs:`, `refactor:`, `test:`
- Mensagem em ingles, imperativo: "add user validation" (nao "added" ou "adds")
- Referenciar ticket: `feat: add login flow (#123)`

## PRs
- Titulo: mesmo formato do commit
- Descricao obrigatoria com: contexto, mudancas, como testar
- Pelo menos 1 reviewer antes de merge
- Squash merge na main
```

### Decisoes arquiteturais

```markdown
# Arquitetura

## Estrutura
- Monorepo com Turborepo
- `apps/web` - Frontend Next.js 14 (App Router)
- `apps/api` - Backend Fastify
- `packages/shared` - Tipos e utils compartilhados
- `packages/ui` - Component library

## Padroes
- Backend: Clean Architecture (use cases -> repositories -> entities)
- Frontend: Feature-based structure (nao page-based)
- Estado: Zustand para global, React Query para server state
- API: REST com versionamento /v1/, /v2/
- Autenticacao: JWT com refresh tokens
- Banco: PostgreSQL via Drizzle ORM (NAO Prisma)
```

### Variaveis de ambiente e configuracao

```markdown
# Ambiente

- `.env.example` contem todas as variaveis necessarias
- Copiar para `.env.local` antes de rodar
- Variaveis obrigatorias: DATABASE_URL, JWT_SECRET, STRIPE_KEY
- Redis obrigatorio para sessions: REDIS_URL
- Para testes: usar `.env.test` (banco separado)
```

### Gotchas e armadilhas conhecidas

```markdown
# Gotchas

- O hot reload quebra se voce editar `next.config.js` - reinicie o servidor
- O modulo de pagamento TEM que rodar com HTTPS local (use mkcert)
- Migrations devem ser criadas com `bun run db:migrate:create`, nunca manualmente
- O CI roda em Node 20 - nao use features de Node 22+
- O ESLint tem regras customizadas em `eslint-plugin-acme/` - nao desabilite
- Cache do Turbo as vezes causa builds estranhos: `bun run clean` resolve
```

---

## 4.5 O que NAO incluir

### Coisas que o Claude infere do codigo

Nao escreva coisas como:

```markdown
# NAO FACA ISSO

- Este projeto usa TypeScript        ← Claude ve o tsconfig.json
- Os componentes estao em src/       ← Claude ve a estrutura
- Usamos React                       ← Claude ve o package.json
- O ponto de entrada e index.ts      ← Claude ve o arquivo
```

### Convencoes padrao da linguagem

```markdown
# NAO FACA ISSO

- Use camelCase para variaveis         ← Padrao do JS/TS
- Classes devem ser PascalCase         ← Padrao universal
- Constantes em UPPER_SNAKE_CASE       ← Padrao universal
- Funcoes devem ter nomes descritivos  ← Obviedade
```

### Documentacao detalhada de API

```markdown
# NAO FACA ISSO - muito detalhado

## Endpoint POST /api/users
- Body: { name: string, email: string, password: string }
- Response 201: { id: string, name: string, email: string }
- Response 400: { error: string, details: ValidationError[] }
- Response 409: { error: "Email already exists" }
- Headers: Authorization: Bearer <token>
```

Em vez disso, linke para a documentacao:

```markdown
# API
- Documentacao completa: @docs/api-reference.md
- Swagger: http://localhost:3000/docs
```

### Informacoes que mudam frequentemente

```markdown
# NAO FACA ISSO

- Versao atual: 2.3.1          ← Muda a cada release
- Sprint atual: Sprint 47       ← Muda a cada 2 semanas
- Tech lead: João Silva         ← Pode mudar
- Deploy mais recente: 15/01    ← Muda constantemente
```

### Tutoriais e obviedades

```markdown
# NAO FACA ISSO

- Para criar um componente React, crie um arquivo .tsx
- Para instalar dependencias, use npm install
- Escreva codigo limpo e bem organizado
- Siga boas praticas de programacao
- Documente seu codigo
```

### Resumo: Incluir vs Excluir

| Incluir | Excluir |
|---------|---------|
| `bun test` (nao `npm test`) | "Este projeto usa TypeScript" |
| "Usamos tabs, nao espacos" | "Use camelCase para variaveis" |
| "Drizzle ORM, NAO Prisma" | Documentacao completa de cada endpoint |
| "Hot reload quebra ao editar config" | "Versao atual: 2.3.1" |
| Decisoes arquiteturais nao obvias | "Escreva codigo limpo" |

---

## 4.6 Tamanho e performance

### A meta: menos de 200 linhas

O CLAUDE.md e carregado no **inicio de toda sessao** e consome tokens do contexto. Um arquivo muito grande causa dois problemas:

1. **Consume contexto valioso**: cada linha ocupa espaco que poderia ser usado para seu codigo
2. **Diluicao de atencao**: com muitas instrucoes, o Claude pode ignorar as mais importantes

```
CLAUDE.md de 50 linhas  → ~500 tokens   → Ideal
CLAUDE.md de 200 linhas → ~2.000 tokens → Aceitavel
CLAUDE.md de 500 linhas → ~5.000 tokens → Problematico
CLAUDE.md de 1000 linhas → ~10.000 tokens → Claude vai ignorar regras
```

### Sinais de que seu CLAUDE.md esta grande demais

- Claude ignora regras que estao no arquivo
- Respostas ficam mais lentas no inicio da sessao
- Voce precisa reforcar instrucoes manualmente
- O arquivo tem secoes que raramente se aplicam

### Estrategias para reduzir

**1. Mova detalhes para rules:**

Em vez de um CLAUDE.md gigante, quebre em regras organizadas:

```
.claude/rules/
├── code-style.md          # Regras de estilo
├── testing.md             # Regras de teste
├── api-conventions.md     # Convencoes de API
├── git-workflow.md        # Fluxo de git
└── security.md            # Regras de seguranca
```

**2. Mova detalhes para skills:**

Se voce tem instrucoes longas para tarefas especificas (ex: como fazer code review), crie uma skill em vez de poluir o CLAUDE.md:

```
.claude/skills/code-review/
└── SKILL.md    # Instrucoes detalhadas de code review
```

**3. Use imports @:**

Em vez de copiar conteudo, referencie:

```markdown
# Veja detalhes em:
@docs/architecture.md
@docs/api-conventions.md
```

**4. Subdiretorios para contexto especifico:**

Mova instrucoes especificas de modulos para CLAUDE.md nos subdiretorios - eles so carregam quando necessario:

```
src/api/CLAUDE.md           # So carrega ao trabalhar na API
src/frontend/CLAUDE.md      # So carrega ao trabalhar no frontend
packages/auth/CLAUDE.md     # So carrega ao trabalhar no auth
```

---

## 4.7 Importar arquivos com @

O CLAUDE.md suporta importacao de conteudo externo usando a sintaxe `@caminho`. Quando o Claude le o CLAUDE.md, ele expande essas referencias e inclui o conteudo do arquivo referenciado.

### Sintaxe basica

```markdown
# Projeto

Leia as convencoes de API antes de trabalhar no backend:
@docs/api-conventions.md

Arquitetura geral do projeto:
@docs/architecture.md
```

### Tipos de caminhos

```markdown
# Relativo ao projeto (raiz do repositorio)
@docs/guide.md
@README.md

# Relativo ao home do usuario
@~/notes/personal-preferences.md
@~/.claude/global-rules.md

# Relativo ao diretorio atual do CLAUDE.md
@./local-file.md
```

### Profundidade maxima: 5 niveis

O sistema suporta imports aninhados (um arquivo importado pode importar outro), mas com limite de 5 niveis de profundidade para evitar loops infinitos:

```
CLAUDE.md         → Nivel 0
  @docs/arch.md   → Nivel 1
    @core.md      → Nivel 2
      @utils.md   → Nivel 3
        @types.md → Nivel 4
          @x.md   → Nivel 5 (MAXIMO)
            @y.md → IGNORADO (nao carrega)
```

### Boas praticas com imports

```markdown
# CLAUDE.md (raiz)

## Comandos Essenciais
- Build: `bun run build`
- Test: `bun test`
- Dev: `bun run dev`

## Convencoes
@docs/conventions.md

## Arquitetura
@docs/architecture-overview.md

## Gotchas
@docs/common-pitfalls.md
```

**Vantagens:**
- CLAUDE.md fica enxuto (poucas linhas proprias)
- Documentacao reutilizavel (mesmos docs servem para devs humanos)
- Facil de manter (edite o doc original, CLAUDE.md reflete automaticamente)

### Cuidado com o tamanho total

Mesmo usando imports, o conteudo total expandido ainda consome tokens. Se `@docs/architecture.md` tem 500 linhas, essas 500 linhas serao carregadas:

```markdown
# NAO FACA ISSO
@docs/api-reference-complete.md       # 2000 linhas!
@docs/database-schema-full.md         # 1500 linhas!
@CHANGELOG.md                         # 3000 linhas!
```

```markdown
# FACA ISSO
@docs/api-summary.md                  # 50 linhas resumidas
@docs/database-overview.md            # 30 linhas de visao geral
# CHANGELOG nao e relevante - nao importe
```

---

## 4.8 Memoria automatica

### Como funciona

O Claude Code tem um sistema de **memoria automatica** que permite ao Claude salvar informacoes importantes que ele descobre durante as sessoes. Essas memorias sao carregadas automaticamente nas proximas sessoes.

### Onde armazena

As memorias sao armazenadas no diretorio home do usuario, organizadas por projeto:

```
~/.claude/projects/
└── <hash-do-projeto>/
    └── memory/
        ├── MEMORY.md              # Indice principal
        ├── build-commands.md      # Memorias sobre build
        ├── debugging-tips.md      # Dicas de debug
        ├── architecture.md        # Decisoes arquiteturais
        └── gotchas.md             # Armadilhas descobertas
```

### MEMORY.md - O indice

O arquivo `MEMORY.md` e o indice principal de memorias. As **primeiras 200 linhas** sao carregadas automaticamente no startup de cada sessao. Conteudo alem de 200 linhas nao e carregado automaticamente (mas pode ser acessado sob demanda).

### Como o Claude salva memorias

Durante uma sessao, o Claude pode salvar memorias automaticamente quando:

- Descobre algo importante sobre o projeto (ex: "este projeto usa bun, nao npm")
- Voce corrige um comportamento (ex: "nao, use Vitest, nao Jest")
- Uma informacao sera util em sessoes futuras

Voce tambem pode pedir explicitamente:

```
> Lembre-se que o banco de staging roda na porta 5433
> Salve na memoria que devemos sempre rodar migrations antes dos testes
```

### Gerenciar memorias com /memory

O comando `/memory` abre uma interface interativa para gerenciar memorias:

```
/memory
```

Opcoes disponiveis:
- **Ver memorias**: listar todas as memorias salvas
- **Editar**: modificar uma memoria existente
- **Deletar**: remover memorias desatualizadas
- **Organizar**: mover memorias entre arquivos por topico

### Desabilitar memoria automatica

Se voce nao quer que o Claude salve memorias automaticamente:

**Via settings.json:**
```json
{
  "autoMemoryEnabled": false
}
```

**Via variavel de ambiente:**
```bash
export CLAUDE_CODE_DISABLE_AUTO_MEMORY=1
```

### Diferenca entre CLAUDE.md e Memoria Automatica

| Aspecto | CLAUDE.md | Memoria Automatica |
|---------|-----------|-------------------|
| **Quem cria** | Voce (humano) | Claude (automaticamente) |
| **Onde vive** | No projeto (git) | No home do usuario |
| **Compartilhado** | Sim (via git) | Nao (pessoal) |
| **Controle** | Total (voce edita) | Parcial (Claude decide o que salvar) |
| **Tamanho** | Voce controla | 200 linhas (auto-carregado) |
| **Quando usar** | Regras do projeto | Descobertas e preferencias |

---

## 4.9 Rules organizadas

### O diretorio .claude/rules/

Para projetos maiores, o CLAUDE.md pode ficar inchado. A solucao e usar **rules organizadas** em arquivos separados no diretorio `.claude/rules/`:

```
.claude/rules/
├── code-style.md          # Formatacao e convencoes
├── testing.md             # Requisitos de teste
├── security.md            # Diretrizes de seguranca
├── api-design.md          # Padroes de API
├── react-components.md    # Padroes de componentes
└── database.md            # Convencoes de banco
```

### Rules sempre carregadas

Se um arquivo em `.claude/rules/` nao tem frontmatter `paths:`, ele e **sempre carregado** (similar ao CLAUDE.md):

```markdown
<!-- .claude/rules/testing.md -->
# Regras de Teste

- Todo codigo novo DEVE ter testes
- Coverage minimo: 80%
- Testes de integracao para rotas de API
- Mock apenas dependencias externas (nunca mock funcoes internas)
- Nomes de teste: "should [comportamento esperado] when [condicao]"
```

### Rules condicionais com paths:

O recurso mais poderoso das rules: carregar regras **apenas quando o Claude trabalha em arquivos especificos**:

```markdown
<!-- .claude/rules/react-components.md -->
---
paths:
  - "src/components/**/*.tsx"
  - "src/features/**/*.tsx"
---

# Regras para Componentes React

- Usar function declaration (nao arrow function) para componentes
- Props tipadas com interface, nao type
- Componentes devem ser exportados com named export
- Estilos via Tailwind CSS (nunca CSS modules neste projeto)
- Componentes > 100 linhas devem ser quebrados em subcomponentes
- Storybook obrigatorio para componentes em `src/components/`
```

```markdown
<!-- .claude/rules/api-handlers.md -->
---
paths:
  - "src/api/**/*.ts"
  - "src/routes/**/*.ts"
---

# Regras para API Handlers

- Todo handler deve validar input com Zod
- Respostas seguem o formato: { data, error, meta }
- Erros logados com Winston, nunca console.log
- Rate limiting em rotas publicas
- Autenticacao via middleware (nao no handler)
```

### Padroes glob suportados

Os paths suportam padroes glob no estilo gitignore:

```yaml
paths:
  - "**/*.ts"                    # Qualquer .ts em qualquer nivel
  - "src/api/**/*.ts"            # .ts dentro de src/api/ (qualquer profundidade)
  - "*.config.{js,ts}"           # Arquivos de config na raiz
  - "packages/*/src/**"          # Qualquer arquivo em src/ de qualquer package
  - "!**/*.test.ts"              # Excluir arquivos de teste (negacao)
```

### Symlinks para compartilhar rules entre projetos

Se voce tem regras que se aplicam a multiplos projetos, pode usar symlinks:

```bash
# Regras compartilhadas em um diretorio central
mkdir -p ~/shared-claude-rules/

# Criar regras compartilhadas
cat > ~/shared-claude-rules/security.md << 'EOF'
# Seguranca (compartilhado)
- Nunca log PII
- Sanitizar inputs
- Usar prepared statements
EOF

# Symlink em cada projeto
cd meu-projeto-1
ln -s ~/shared-claude-rules/security.md .claude/rules/security.md

cd ../meu-projeto-2
ln -s ~/shared-claude-rules/security.md .claude/rules/security.md
```

### User-level rules

Alem de rules de projeto (`.claude/rules/`), voce pode ter rules pessoais que se aplicam a **todos** os projetos:

```
~/.claude/rules/
├── my-preferences.md      # Preferencias pessoais
├── response-style.md      # Como quero que o Claude responda
└── coding-habits.md       # Meus habitos de codigo
```

**Exemplo (`~/.claude/rules/my-preferences.md`):**
```markdown
# Minhas Preferencias

- Sempre responda em portugues brasileiro
- Antes de fazer mudancas grandes, explique o plano
- Quando encontrar um bug, explique a causa raiz antes de corrigir
- Prefiro solucoes simples a solucoes elegantes
- Mostre o diff resumido depois de cada edicao
```

---

## 4.10 claudeMdExcludes para monorepos

### O problema dos monorepos

Em monorepos grandes, pode haver dezenas de `CLAUDE.md` em subdiretorios que nao sao relevantes para o trabalho atual:

```
monorepo/
├── CLAUDE.md
├── packages/
│   ├── auth/CLAUDE.md           # Nao relevante agora
│   ├── billing/CLAUDE.md        # Nao relevante agora
│   ├── notifications/CLAUDE.md  # Nao relevante agora
│   ├── analytics/CLAUDE.md      # Nao relevante agora
│   └── frontend/CLAUDE.md       # SÓ ESTE interessa
└── ...
```

### A solucao: claudeMdExcludes

No `settings.local.json` (pessoal) ou `settings.json` (compartilhado), voce pode excluir CLAUDE.md especificos:

```json
// .claude/settings.local.json
{
  "claudeMdExcludes": [
    "packages/auth/CLAUDE.md",
    "packages/billing/CLAUDE.md",
    "packages/notifications/CLAUDE.md",
    "packages/analytics/CLAUDE.md"
  ]
}
```

### Padroes glob

Voce pode usar glob patterns para exclusoes em massa:

```json
{
  "claudeMdExcludes": [
    "packages/*/CLAUDE.md",           // Todos os packages
    "!packages/frontend/CLAUDE.md"    // Exceto frontend
  ]
}
```

### Restricao importante

O `claudeMdExcludes` **NAO pode excluir** o CLAUDE.md de managed policy (`/etc/claude-code/CLAUDE.md`). Isso e uma protecao de seguranca: administradores de sistema podem garantir que suas politicas sempre serao carregadas.

---

## 4.11 /init para gerar CLAUDE.md automaticamente

### O que faz

O comando `/init` analisa seu projeto e gera um CLAUDE.md inicial automaticamente. Ele examina:

- `package.json`, `Cargo.toml`, `go.mod`, `pyproject.toml` e outros manifests
- Estrutura de diretorios
- Arquivos de configuracao (ESLint, Prettier, tsconfig, etc.)
- Scripts de build e teste
- README.md existente
- `.gitignore` e outros configs

### Como usar

```bash
# Dentro de uma sessao Claude Code
/init
```

O Claude vai:
1. Explorar a estrutura do projeto
2. Ler arquivos de configuracao
3. Identificar comandos de build/test/lint
4. Detectar stack tecnologica
5. Gerar um CLAUDE.md com as informacoes encontradas

### Quando usar

- **Projetos novos**: gerar CLAUDE.md inicial como ponto de partida
- **Projetos existentes sem CLAUDE.md**: bootstrap rapido
- **Apos mudancas significativas**: regenerar e comparar com o atual

### Importante: revise o resultado

O `/init` gera um bom ponto de partida, mas voce deve **sempre revisar e ajustar** o resultado:

- Remova informacoes obvias que o Claude ja infere
- Adicione gotchas e decisoes arquiteturais que so voce conhece
- Ajuste os comandos se o /init errou algum
- Adicione convencoes de git e PR do seu time

```bash
# Fluxo recomendado
/init                              # Gera CLAUDE.md
# Revise o arquivo gerado
# Edite manualmente o que falta
# Commite no git
git add CLAUDE.md
git commit -m "docs: add CLAUDE.md for Claude Code"
```

---

## 4.12 Exemplos completos de CLAUDE.md

### Exemplo 1: Projeto Node.js / TypeScript

```markdown
# Projeto: API de E-commerce (Node.js + TypeScript)

## Comandos
- Dev: `bun run dev` (porta 3001)
- Build: `bun run build`
- Test: `bun test`
- Test watch: `bun test --watch`
- Lint: `bun run lint`
- Format: `bun run format`
- DB migrate: `bun run db:push`
- DB seed: `bun run db:seed`
- DB studio: `bun run db:studio`

## Stack
- Runtime: Bun (NAO Node.js para execucao)
- Framework: Hono
- ORM: Drizzle (NAO Prisma)
- Validacao: Zod
- Auth: JWT com jose library
- Testes: Bun test (compativel com Jest API)

## Estilo
- ES modules exclusivamente (nunca require/module.exports)
- Sem ponto-e-virgula
- Single quotes
- 2 espacos de indentacao
- Trailing commas
- Enums proibidos: usar `as const` satisfies
- Preferir `interface` para shapes de objetos

## Arquitetura
- `src/routes/` - Route handlers (Hono)
- `src/services/` - Business logic (injetavel)
- `src/repositories/` - Data access (Drizzle)
- `src/middleware/` - Middleware chain
- `src/schemas/` - Zod schemas (validacao + tipos)
- `src/utils/` - Helpers puras (sem side effects)

## Testes
- Co-locados: `modulo.test.ts` ao lado de `modulo.ts`
- Fixtures: `src/__fixtures__/`
- Banco de teste: SQLite in-memory (nao PostgreSQL)
- Padrao: describe > it > arrange/act/assert

## Git
- Conventional Commits em ingles
- Branch: `feature/<descricao>`, `fix/<descricao>`
- Squash merge na main
- Sempre criar PR com descricao

## Gotchas
- Drizzle migrations: `bun run db:generate` depois `bun run db:push`
- Bun test nao suporta `jest.mock()` - usar module mocking
- A variavel STRIPE_WEBHOOK_SECRET e diferente em dev vs prod
```

### Exemplo 2: Projeto Python

```markdown
# Projeto: ML Pipeline (Python)

## Comandos
- Setup: `uv sync`
- Dev: `uv run uvicorn app.main:app --reload`
- Test: `uv run pytest`
- Test verbose: `uv run pytest -v --tb=short`
- Test coverage: `uv run pytest --cov=app --cov-report=html`
- Lint: `uv run ruff check .`
- Format: `uv run ruff format .`
- Type check: `uv run mypy app/`

## Stack
- Python 3.12+ (usar type hints modernos: `list[str]`, nao `List[str]`)
- Package manager: uv (NAO pip, NAO poetry)
- Web: FastAPI + Uvicorn
- ML: scikit-learn, pandas, numpy
- DB: SQLAlchemy 2.0 (style async)
- Testes: pytest + pytest-asyncio
- Lint/Format: Ruff (NAO flake8, NAO black)

## Estilo
- Type hints obrigatorios em funcoes publicas
- Docstrings Google-style em funcoes publicas
- f-strings (nunca .format() ou %)
- Imports absolutos (nunca relativos com .)
- dataclasses ou Pydantic models (nunca dicts avulsos para dados estruturados)

## Arquitetura
- `app/api/` - Routers FastAPI
- `app/core/` - Config, security, dependencies
- `app/models/` - SQLAlchemy models
- `app/schemas/` - Pydantic schemas
- `app/services/` - Business logic
- `app/ml/` - Machine learning pipelines
- `app/utils/` - Helpers

## Testes
- Diretorio: `tests/` (raiz, nao dentro de app/)
- Naming: `test_modulo.py`
- Fixtures compartilhados: `tests/conftest.py`
- Banco de teste: SQLite in-memory
- `pytest.mark.asyncio` para testes async

## Gotchas
- Sempre ativar venv: `source .venv/bin/activate` ou usar `uv run`
- O modelo ML treinado fica em `models/` (gitignored, baixar com `dvc pull`)
- SQLAlchemy 2.0 syntax (select(), nao query())
- FastAPI dependency injection: Depends() em parametros
```

### Exemplo 3: Projeto Go

```markdown
# Projeto: Microservico de Notificacoes (Go)

## Comandos
- Build: `go build -o bin/notifier ./cmd/notifier`
- Run: `go run ./cmd/notifier`
- Test: `go test ./...`
- Test verbose: `go test -v ./...`
- Test race: `go test -race ./...`
- Lint: `golangci-lint run`
- Generate: `go generate ./...`
- Proto: `buf generate`

## Stack
- Go 1.22+
- HTTP: net/http (stdlib, NAO gin/echo)
- Router: chi
- DB: pgx (NAO database/sql diretamente)
- Migrations: goose
- Proto: buf + connect-go
- Config: envconfig
- Logs: slog (stdlib)
- Testes: stdlib testing + testify/assert

## Estilo
- Seguir Go Proverbs e Effective Go
- Errors: fmt.Errorf("contexto: %w", err) para wrapping
- Nomes curtos para variaveis locais (ctx, db, srv)
- Nomes descritivos para exportados
- Interfaces onde sao usadas (nao onde sao implementadas)
- Evitar init() - preferir injecao explicita

## Arquitetura
- `cmd/notifier/` - Entrypoint
- `internal/` - Codigo privado do servico
  - `internal/handler/` - HTTP handlers
  - `internal/service/` - Business logic
  - `internal/repository/` - Data access
  - `internal/model/` - Domain types
- `pkg/` - Codigo reutilizavel (libraries)
- `proto/` - Protocol Buffers definitions

## Testes
- Testes no mesmo pacote: `handler_test.go`
- Table-driven tests obrigatorios
- Mocks com interfaces (nao frameworks de mock)
- Testes de integracao: `//go:build integration`
- TestMain para setup/teardown de banco

## Gotchas
- `go generate` antes de build (gera mocks e proto)
- O servico depende de Kafka - subir com `docker compose up kafka -d`
- Conexao com DB usa connection pool (default 25 conns)
- Graceful shutdown implementado - respeitar context cancellation
```

---

## 4.13 Lab Pratico

### Exercicio 1: Criar CLAUDE.md do zero

1. Escolha um projeto existente (seu ou open source)
2. Crie um `CLAUDE.md` na raiz cobrindo:
   - Comandos de build/test/lint
   - Stack tecnologica e decisoes nao-obvias
   - Convencoes de estilo que diferem do padrao
   - Gotchas e armadilhas
3. Valide: abra uma sessao Claude e peca para ele explicar como rodar o projeto - ele deve usar as informacoes do CLAUDE.md

```bash
# Passo 1: navegue ao projeto
cd ~/meu-projeto

# Passo 2: crie o CLAUDE.md
# (escreva manualmente baseado no que voce sabe do projeto)

# Passo 3: valide
claude
> Como eu rodo este projeto?
> Quais sao as convencoes de teste?
```

### Exercicio 2: Usar /init

1. Abra um projeto que NAO tem CLAUDE.md
2. Use `/init` para gerar automaticamente
3. Compare o resultado com o que voce escreveria manualmente
4. Edite e melhore o resultado

```bash
cd ~/outro-projeto
claude
/init

# Revise o CLAUDE.md gerado
# Edite o que falta
# Remova o que e obvio
```

### Exercicio 3: Hierarquia de CLAUDE.md

1. Crie um CLAUDE.md na raiz do projeto com regras gerais
2. Crie um CLAUDE.md em um subdiretorio com regras especificas
3. Teste: peca para o Claude trabalhar em arquivos do subdiretorio e verifique que ambas as regras se aplicam

```bash
# Criar CLAUDE.md raiz
cat > CLAUDE.md << 'EOF'
# Projeto Demo

## Comandos
- Test: `npm test`

## Estilo Global
- Sempre usar TypeScript strict mode
- Mensagens de commit em ingles
EOF

# Criar CLAUDE.md de subdiretorio
mkdir -p src/api
cat > src/api/CLAUDE.md << 'EOF'
# API Module

## Regras Adicionais
- Todo handler deve ter validacao com Zod
- Respostas sempre no formato { data, error }
- Rate limiting obrigatorio em rotas publicas
EOF

# Testar
claude
> Crie um novo handler em src/api/ para listar usuarios
# Verifique que o Claude segue regras de AMBOS os CLAUDE.md
```

### Exercicio 4: Imports com @

1. Crie um arquivo de documentacao `docs/conventions.md`
2. Referencie-o no CLAUDE.md com `@docs/conventions.md`
3. Verifique que o Claude conhece o conteudo importado

```bash
# Criar doc externa
mkdir -p docs
cat > docs/conventions.md << 'EOF'
# Convencoes de Codigo

## Nomenclatura
- Componentes: PascalCase
- Hooks: useCamelCase (prefixo use)
- Utils: camelCase
- Constantes: UPPER_SNAKE_CASE
- Tipos: PascalCase com sufixo (UserDTO, CreateUserInput)
EOF

# Referenciar no CLAUDE.md
cat > CLAUDE.md << 'EOF'
# Meu Projeto

## Comandos
- Dev: `npm run dev`
- Test: `npm test`

## Convencoes
@docs/conventions.md
EOF

# Testar
claude
> Crie um hook React para buscar dados de usuario
# Verifique que o Claude usa o prefixo "use" e PascalCase conforme o doc
```

### Exercicio 5: Rules condicionais

1. Crie regras que so se aplicam a arquivos TypeScript
2. Crie regras que so se aplicam a arquivos de teste
3. Verifique que as regras carregam apenas quando relevante

```bash
mkdir -p .claude/rules

# Regra para componentes React
cat > .claude/rules/react.md << 'EOF'
---
paths:
  - "src/components/**/*.tsx"
  - "src/features/**/*.tsx"
---

# Regras para Componentes React
- Usar function declaration para componentes
- Props com interface nomeada: interface NomeProps {}
- Exportar como named export (nunca default)
- Storybook obrigatorio para componentes em src/components/
EOF

# Regra para testes
cat > .claude/rules/testing.md << 'EOF'
---
paths:
  - "**/*.test.ts"
  - "**/*.test.tsx"
  - "**/*.spec.ts"
---

# Regras para Testes
- Usar describe/it (nunca test())
- Padrao AAA: Arrange, Act, Assert
- Um assert por it (idealmente)
- Nomes: "should [verbo] when [condicao]"
EOF

# Testar
claude
> Crie um componente Button em src/components/Button.tsx
# Verifique que segue as regras de React

> Agora crie testes para o Button
# Verifique que segue as regras de testing
```

### Exercicio 6: Memoria automatica

1. Inicie uma sessao e ensine algo ao Claude
2. Verifique que a memoria foi salva
3. Inicie uma nova sessao e verifique que a memoria persiste

```bash
# Sessao 1: ensinar
claude
> Lembre-se: neste projeto, sempre usamos pnpm, nunca npm ou yarn
> Salve na memoria: o banco de staging esta em staging-db.empresa.com:5432

# Sair e verificar a memoria
/memory

# Sessao 2: verificar persistencia
claude
> Como instalo uma dependencia neste projeto?
# Claude deve responder com pnpm (nao npm)
```

### Checklist de conclusao

- [ ] Criou CLAUDE.md manual para um projeto
- [ ] Usou `/init` e comparou com o manual
- [ ] Testou hierarquia raiz + subdiretorio
- [ ] Usou imports com `@` para conteudo externo
- [ ] Criou rules condicionais com `paths:`
- [ ] Testou memoria automatica entre sessoes
- [ ] CLAUDE.md final tem menos de 200 linhas
- [ ] Claude segue todas as regras definidas

---

> **Proximo modulo**: [05 - Diretorio .claude e Configuracoes](./05-diretorio-claude-configuracoes.md) - Onde voce vai aprender a configurar TUDO no diretorio .claude/
