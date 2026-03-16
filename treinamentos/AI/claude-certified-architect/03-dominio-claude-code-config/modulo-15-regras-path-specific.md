# Modulo 15 - Regras Path-Specific

> **Task Statement 3.3** | Dominio 3: Claude Code Configuration & Workflows (20%)
> Metodo Feynman: 30% Teoria | 70% Pratica

---

## Pergunta Gatilho

> Seu projeto tem arquivos de teste (`*.test.tsx`) espalhados em 50+ diretorios, co-localizados com os componentes. Voce quer que TODOS os testes sigam as mesmas convencoes (describe/it, mocks padronizados, assertions). Qual e a melhor abordagem: um CLAUDE.md em cada diretorio, um unico CLAUDE.md raiz com tudo, ou algo mais elegante?

---

## Analogia Feynman

Imagine um predio comercial:

- **CLAUDE.md raiz** = Regras do predio inteiro ("nao fume", "use cracha"). Todos seguem, mas sao genericas.
- **Directory CLAUDE.md** = Regras de uma sala especifica ("sala 301: silencio absoluto"). So vale naquela sala.
- **Path-specific rules** = Regras por TIPO DE PESSOA, independente de onde estao ("todos os visitantes devem usar cracha vermelho"). Nao importa em qual andar o visitante esta -- a regra segue o visitante.

Os arquivos `*.test.tsx` sao como visitantes: estao espalhados por todo o predio (50+ diretorios). Voce nao vai colocar uma placa em cada sala. Voce cria uma regra que se aplica ao TIPO, nao ao LOCAL.

---

## Teoria (30%)

### Path-Specific Rules

Arquivos Markdown em `.claude/rules/` com frontmatter YAML que define a quais caminhos a regra se aplica:

```
.claude/rules/
├── testing.md        # Aplica a **/*.test.tsx
├── terraform.md      # Aplica a terraform/**/*
├── api-routes.md     # Aplica a src/routes/**/*.ts
└── migrations.md     # Aplica a db/migrations/**/*.sql
```

### Estrutura do Arquivo

```markdown
---
paths:
  - "**/*.test.tsx"
  - "**/*.test.ts"
  - "**/*.spec.ts"
---

# Convencoes de Teste

- Use describe/it (nao test())
- Mocks: jest.mock() no topo do arquivo
- Assertions: expect().toBe/toEqual (nao assert)
- Cada describe deve ter pelo menos um caso de edge case
```

### Glob Patterns -- Chave do Exame

| Pattern | Alcance | Exemplo |
|---------|---------|---------|
| `**/*.test.tsx` | TODOS os `.test.tsx` em qualquer profundidade | `src/a/b/c/Button.test.tsx` |
| `terraform/**/*` | TUDO dentro de `terraform/` | `terraform/modules/vpc/main.tf` |
| `src/routes/**/*.ts` | TypeScript dentro de `src/routes/` | `src/routes/v2/users.ts` |
| `*.md` | Markdown APENAS na raiz | `README.md` (nao `docs/guide.md`) |

**Poder do `**`**: O double-star cruza qualquer numero de subdiretorios. E isso que torna path-specific rules superiores a directory CLAUDE.md para padroes cross-directory.

### Comparacao: Tres Abordagens

| Criterio | CLAUDE.md Raiz | Directory CLAUDE.md | Path-Specific Rules |
|----------|---------------|--------------------|--------------------|
| Escopo | Todo o projeto | Um diretorio | Arquivos que matcham glob |
| Para testes em 50 dirs | Carrega SEMPRE, mesmo sem testes | Precisa de 50 copias | UM arquivo, aplica a todos |
| Tokens | Gasta tokens sempre | Duplicacao massiva | Carrega SO para arquivos matching |
| Manutencao | Tudo num arquivo so | 50 arquivos identicos | Um arquivo centralizado |

### Eficiencia de Tokens

Path-specific rules sao carregadas **APENAS quando o Claude esta trabalhando com arquivos que matcham o glob pattern**. Isso significa:

- Editando `src/utils/format.ts`? Regras de teste NAO sao carregadas.
- Editando `src/utils/format.test.ts`? Regras de teste SAO carregadas.

Isso e significativamente mais eficiente que colocar tudo no CLAUDE.md raiz (sempre carregado).

### Quando Usar Cada Abordagem

| Situacao | Abordagem Correta |
|----------|-------------------|
| Convencao vale para TODO o projeto sempre | CLAUDE.md raiz |
| Regra vale para UM diretorio especifico | Directory CLAUDE.md |
| Regra vale para um TIPO de arquivo em qualquer lugar | Path-specific rules |
| Regra vale para arquivos em um SUBTREE especifico | Path-specific rules com path prefix |

---

## Armadilhas do Exame

### Armadilha #1: Directory CLAUDE.md para Padroes Cross-Directory

**Cenario**: Testes co-localizados em 50 diretorios. Convencoes de teste precisam ser uniformes.

**Resposta errada**: "Criar CLAUDE.md em cada diretorio de teste"
**Por que errada**: 50 copias identicas = pesadelo de manutencao, duplicacao, inconsistencia quando alguem esquece de atualizar uma.

**Resposta correta**: Path-specific rule com `paths: ["**/*.test.tsx", "**/*.test.ts"]`

### Armadilha #2: CLAUDE.md Raiz para Regras de Nicho

**Cenario**: Regras de migracao SQL que so se aplicam a `db/migrations/`.

**Resposta errada**: "Colocar no CLAUDE.md raiz para garantir"
**Por que errada**: Gasta tokens SEMPRE, mesmo quando o Claude esta trabalhando em frontend.

**Resposta correta**: Path-specific rule com `paths: ["db/migrations/**/*.sql"]`

### Armadilha #3: Confundir `*` com `**`

**Cenario**: `paths: ["*.test.tsx"]` -- pega APENAS testes na raiz, nao em subdiretorios.

**Correcao**: `paths: ["**/*.test.tsx"]` -- pega testes em QUALQUER profundidade.

---

## Lab Pratico (70%)

### Cenario Principal

Voce trabalha no repositorio de um e-commerce com esta estrutura:

```
ecommerce/
├── src/
│   ├── routes/
│   │   ├── products.ts
│   │   ├── products.test.ts
│   │   ├── orders.ts
│   │   ├── orders.test.ts
│   │   └── users/
│   │       ├── auth.ts
│   │       ├── auth.test.ts
│   │       ├── profile.ts
│   │       └── profile.test.ts
│   ├── components/
│   │   ├── Button.tsx
│   │   ├── Button.test.tsx
│   │   ├── Modal.tsx
│   │   ├── Modal.test.tsx
│   │   └── forms/
│   │       ├── LoginForm.tsx
│   │       ├── LoginForm.test.tsx
│   │       ├── CheckoutForm.tsx
│   │       └── CheckoutForm.test.tsx
│   └── utils/
│       ├── format.ts
│       ├── format.test.ts
│       ├── validators.ts
│       └── validators.test.ts
├── terraform/
│   ├── main.tf
│   ├── variables.tf
│   └── modules/
│       └── vpc/
│           ├── main.tf
│           └── outputs.tf
├── db/
│   └── migrations/
│       ├── 001_create_users.sql
│       ├── 002_create_products.sql
│       └── 003_create_orders.sql
└── .claude/
    ├── CLAUDE.md
    └── rules/
```

### Exercicio 1: Identificar os Padroes (10 min)

Liste todos os padroes cross-directory que precisam de regras uniformes:

<details>
<summary>Resposta</summary>

1. **Testes TypeScript** (`**/*.test.ts`, `**/*.test.tsx`) -- 8 arquivos em 5 diretorios
2. **Infraestrutura Terraform** (`terraform/**/*.tf`) -- 4 arquivos em 2 diretorios
3. **Migracoes SQL** (`db/migrations/**/*.sql`) -- 3 arquivos em 1 diretorio
4. **Componentes React** (`src/components/**/*.tsx`, excluindo testes) -- pattern mais complexo
5. **Rotas da API** (`src/routes/**/*.ts`, excluindo testes)

</details>

### Exercicio 2: Criar Path-Specific Rules (20 min)

Crie os seguintes arquivos:

**`.claude/rules/testing.md`**:

```markdown
---
paths:
  - "**/*.test.ts"
  - "**/*.test.tsx"
  - "**/*.spec.ts"
  - "**/*.spec.tsx"
---

# Convencoes de Teste

## Estrutura
- Use `describe` para agrupar por funcionalidade
- Use `it` para cada caso (NAO use `test()`)
- Primeiro `it` deve ser o happy path
- Ultimo `it` deve ser edge case

## Mocks
- `jest.mock()` no TOPO do arquivo, logo apos imports
- Mock de servicos externos: sempre usar factory function
- Nunca mockar a implementacao interna de um modulo

## Assertions
- Use `expect().toBe()` para primitivos
- Use `expect().toEqual()` para objetos
- Use `expect().toThrow()` para erros
- NAO use `assert` do Node.js

## Naming
- Describe: nome do modulo/componente
- It: "should [verbo] when [condicao]"
- Exemplo: `it('should return 404 when user not found')`
```

**`.claude/rules/terraform.md`**:

```markdown
---
paths:
  - "terraform/**/*.tf"
  - "terraform/**/*.tfvars"
---

# Convencoes Terraform

## Naming
- Resources: snake_case com prefixo do provider (`aws_instance`, `aws_vpc`)
- Variables: snake_case descritivo (`instance_type`, `vpc_cidr`)
- Outputs: snake_case com contexto (`vpc_id`, `subnet_ids`)

## Organizacao
- `main.tf`: resources principais
- `variables.tf`: todas as variaveis
- `outputs.tf`: todos os outputs
- `providers.tf`: configuracao de providers

## Seguranca
- NUNCA hardcodar secrets em `.tf`
- Use `sensitive = true` para outputs sensiveis
- Use data sources para referenciar recursos existentes
```

**`.claude/rules/migrations.md`**:

```markdown
---
paths:
  - "db/migrations/**/*.sql"
---

# Convencoes de Migracao SQL

## Naming do Arquivo
- Formato: `NNN_descricao_em_snake_case.sql`
- Numeros sequenciais de 3 digitos: 001, 002, 003
- Descricao clara: `create_users`, `add_email_index`

## SQL
- Keywords em MAIUSCULO: SELECT, CREATE TABLE, ALTER TABLE
- Nomes de tabela em snake_case plural: `users`, `order_items`
- Nomes de coluna em snake_case: `created_at`, `user_id`
- Sempre incluir `created_at` e `updated_at` em tabelas novas
- Sempre definir ON DELETE para foreign keys

## Seguranca
- Migracoes devem ser reversiveis quando possivel
- Incluir comentario com rollback no topo do arquivo
- Nunca deletar colunas em producao sem periodo de deprecacao
```

### Exercicio 3: Teste de Eficiencia (10 min)

Para cada cenario abaixo, identifique QUAIS regras path-specific seriam carregadas:

| Claude esta editando... | Regras carregadas |
|-------------------------|-------------------|
| `src/routes/products.ts` | |
| `src/routes/products.test.ts` | |
| `terraform/main.tf` | |
| `db/migrations/004_add_index.sql` | |
| `src/components/Button.tsx` | |
| `README.md` | |

<details>
<summary>Respostas</summary>

| Claude esta editando... | Regras carregadas |
|-------------------------|-------------------|
| `src/routes/products.ts` | Nenhuma path-specific (so CLAUDE.md raiz) |
| `src/routes/products.test.ts` | `testing.md` (match `**/*.test.ts`) |
| `terraform/main.tf` | `terraform.md` (match `terraform/**/*.tf`) |
| `db/migrations/004_add_index.sql` | `migrations.md` (match `db/migrations/**/*.sql`) |
| `src/components/Button.tsx` | Nenhuma path-specific (so CLAUDE.md raiz) |
| `README.md` | Nenhuma path-specific (so CLAUDE.md raiz) |

**Observacao**: O CLAUDE.md raiz e SEMPRE carregado, independente do arquivo. Path-specific rules sao adicionais.

</details>

### Exercicio 4: Decisao Arquitetural (10 min)

Para cada situacao, escolha a abordagem correta e justifique:

**Situacao 1**: "Todos os arquivos do projeto devem usar aspas simples em strings"
- A) Path-specific rule com `paths: ["**/*"]`
- B) CLAUDE.md raiz
- C) Directory CLAUDE.md em cada diretorio

**Situacao 2**: "Arquivos `.stories.tsx` (Storybook) devem seguir convencoes especificas"
- A) CLAUDE.md no diretorio `src/components/`
- B) Path-specific rule com `paths: ["**/*.stories.tsx"]`
- C) CLAUDE.md raiz

**Situacao 3**: "O diretorio `scripts/` tem regras unicas que nao se aplicam a nenhum outro lugar"
- A) Path-specific rule com `paths: ["scripts/**/*"]`
- B) `scripts/CLAUDE.md`
- C) CLAUDE.md raiz com secao "Scripts"

<details>
<summary>Respostas</summary>

**Situacao 1**: **B) CLAUDE.md raiz** -- Regra universal que vale para TODOS os arquivos. Nao faz sentido usar path-specific com `**/*` porque isso e equivalente ao CLAUDE.md raiz, porem com overhead de frontmatter.

**Situacao 2**: **B) Path-specific rule** -- Stories podem estar em qualquer diretorio (co-localizadas com componentes). Glob pattern `**/*.stories.tsx` pega todas, independente do diretorio.

**Situacao 3**: **B) `scripts/CLAUDE.md`** -- Regras que se aplicam a UM diretorio especifico e nao cruzam para outros. Directory CLAUDE.md e a escolha ideal. Path-specific tambem funcionaria, mas Directory CLAUDE.md e mais simples para escopo unico.

</details>

---

## Questoes de Simulado

### Questao 1

Um time tem arquivos de teste co-localizados com componentes em mais de 50 diretorios. Querem que todos os testes sigam as mesmas convencoes de naming e estrutura. Qual e a abordagem MAIS eficiente?

- A) Adicionar as convencoes de teste no CLAUDE.md raiz do projeto
- B) Criar um CLAUDE.md em cada diretorio que contem testes
- C) Criar uma path-specific rule em `.claude/rules/testing.md` com `paths: ["**/*.test.tsx"]`
- D) Criar uma skill de teste em `.claude/skills/testing/SKILL.md`

<details>
<summary>Resposta</summary>

**C) Criar uma path-specific rule em `.claude/rules/testing.md` com `paths: ["**/*.test.tsx"]`**

Path-specific rules com glob patterns sao a solucao ideal para padroes cross-directory. Um unico arquivo de regra cobre TODOS os testes em qualquer diretorio. A opcao A gasta tokens sempre (mesmo sem testes). A opcao B requer 50 copias identicas. A opcao D e para workflows sob demanda, nao convencoes permanentes.

</details>

### Questao 2

Qual glob pattern captura TODOS os arquivos TypeScript dentro do diretorio `src/` e seus subdiretorios?

- A) `src/*.ts`
- B) `src/**/*.ts`
- C) `**/src/*.ts`
- D) `src/**.ts`

<details>
<summary>Resposta</summary>

**B) `src/**/*.ts`**

O `**` representa qualquer numero de subdiretorios. `src/**/*.ts` captura `src/index.ts`, `src/routes/api.ts`, `src/routes/v2/users.ts`, etc. A opcao A so pega arquivos diretamente em `src/`, nao subdiretorios. A opcao C procura `src/` em qualquer profundidade. A opcao D tem sintaxe invalida.

</details>

### Questao 3

Qual e a principal VANTAGEM de eficiencia das path-specific rules sobre o CLAUDE.md raiz?

- A) Path-specific rules sao compiladas em bytecode para execucao mais rapida
- B) Path-specific rules sao carregadas apenas quando o Claude trabalha com arquivos que matcham o pattern
- C) Path-specific rules usam compressao automatica de tokens
- D) Path-specific rules sao processadas em paralelo pelo modelo

<details>
<summary>Resposta</summary>

**B) Path-specific rules sao carregadas apenas quando o Claude trabalha com arquivos que matcham o pattern**

Isso significa economia direta de tokens. Se o Claude esta editando um arquivo frontend, regras de Terraform nao sao carregadas. O CLAUDE.md raiz, por outro lado, e sempre carregado independente do contexto, gastando tokens mesmo quando irrelevante.

</details>

---

## Checkpoint Feynman

Explique para um colega:

1. **Por que path-specific rules sao melhores que directory CLAUDE.md para padroes cross-directory?** (Dica: um arquivo vs muitas copias)
2. **Qual a diferenca entre `*.test.ts` e `**/*.test.ts`?** (Dica: profundidade de busca)
3. **Quando voce usaria CLAUDE.md raiz ao inves de path-specific rules?** (Dica: regras universais)

Se voce consegue explicar esses tres pontos sem consultar as notas, voce domina o Task Statement 3.3.

---

> **Proximo modulo**: [Modulo 16 - Plan Mode vs Execucao Direta](./modulo-16-plan-mode-execucao.md)
