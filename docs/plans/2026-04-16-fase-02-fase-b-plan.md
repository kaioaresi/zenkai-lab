# Fase 02 — Fase B (Comportamento) — Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Enriquecer o README da Fase 02 (seções de comportamento/interação) com 3 camadas de profundidade por conceito, citando trechos literais dos PDFs do acervo.

**Architecture:** Mesmo template da Fase A (Essencial / Como funciona / Trade-offs) com citação inline `> "..." — *Título*, p. X` e linha "Leitura sugerida". Checkpoint humano antes do commit.

**Tech Stack:** Markdown, PDFs em `~/Documentos/livros/livros/golang/`, git.

**Design:** `docs/plans/2026-04-16-fase-02-enriquecimento-design.md` (inclui retrospectiva da Fase A).

**Escopo deste plano:** Fase B (4 conceitos) — **Métodos, Interfaces, Interface vazia + Type assertions, Stringer**.

**Arquivo principal:** `treinamentos/golang/go-mastery/fase-02-as-estruturas-de-poder/README.md`

**Convenções herdadas da Fase A** (confirmadas na retrospectiva):
- 1 citação por camada (3 por conceito) + linha "Leitura sugerida".
- H4 (`#### Camada 1/2/3 — ...`) para cada camada.
- Lacunas sinalizadas com `> Referência: [go.dev/ref/spec#...](...)` quando não há citação adequada no acervo.
- Mini-códigos curtos e didáticos, sintaticamente válidos.
- Números de página = numeração impressa no rodapé do livro (não índice físico do PDF).

---

## Fase B — Comportamento (interação)

### Task 1: Mapeamento de páginas — Métodos

**Objetivo:** identificar páginas relevantes sobre métodos, value receivers, pointer receivers, method sets.

**PDFs candidatos:**
- `~/Documentos/livros/livros/golang/fundamentos-basicos/go-from-the-beginning-from-o-to-hero.pdf` (seção "Adding implementation to structs", p. 59 — base para métodos)
- `~/Documentos/livros/livros/golang/intermediario/efficient-golang-code.pdf` (patterns de código idiomático)
- `~/Documentos/livros/livros/golang/avancado/9781801818896-go-for-devops.pdf` (aplicação em DevOps)

**Step 1.1:** Reler p. 59 de *Go, from the beginning* ("Adding implementation to structs") — já lida na Fase A.

**Step 1.2:** Ler TOC de `go-for-devops` (pages 5-15) para localizar capítulo sobre métodos ou OOP em Go.

**Step 1.3:** Ler páginas do capítulo identificado em `go-for-devops` e extrair frases para cada camada.

**Step 1.4:** Montar tabela interna conceito × camada × frase × página.

**Verificação:** 1 frase candidata por camada. Foco especial em Camada 3 (method sets: quando `*T` satisfaz interface mas `T` não; consistência de receiver type).

**Sem commit.** Só coleta.

---

### Task 2: Mapeamento de páginas — Interfaces

**PDFs candidatos:**
- `go-from-the-beginning-from-o-to-hero.pdf` (capítulo "Interfaces", p. 67-76 conforme TOC)
- `9781801818896-go-for-devops.pdf` (uso real de interfaces em contextos cloud)
- `intermediario/efficient-golang-code.pdf` (patterns)

**Step 2.1:** Ler físico PDF ~76-85 de `go-from-the-beginning` (book pages 67-76) — capítulo completo de Interfaces.

**Step 2.2:** Buscar no `go-for-devops` capítulos sobre interfaces (provavelmente cap. 2 ou 3 dos fundamentos Go). Ler TOC primeiro.

**Step 2.3:** Extrair frases candidatas por camada:
- Camada 1: definição "contrato de comportamento" + implementação implícita
- Camada 2: method set (T vs *T), satisfação implícita
- Camada 3: interface nil vs interface com valor nil (pegadinha clássica); interfaces pequenas são melhores; aceitar interfaces, retornar structs (provérbio Go)

**Step 2.4:** Tabela.

**Verificação:** 1 frase por camada. Camada 3 é a mais difícil de encontrar no acervo — se faltar, fallback para Effective Go / Proverbs.

---

### Task 3: Mapeamento de páginas — Interface Vazia e Type Assertions

**PDFs candidatos:**
- `go-from-the-beginning-from-o-to-hero.pdf` (seção "Type assertions" dentro de Interfaces, p. 72)
- `fundamentos-basicos/data-types-in-golang.pdf` (possível menção a `any`/`interface{}`)
- `9781801818896-go-for-devops.pdf`
- `intermediario/error-handling-in-golang.pdf` (errors.As / errors.Is usam type assertions)

**Step 3.1:** Ler p. 72 de `go-from-the-beginning` (dentro do cap. Interfaces já carregado na Task 2).

**Step 3.2:** Buscar `error-handling-in-golang.pdf` sobre `errors.As` — type assertion sobre error wrapping.

**Step 3.3:** Extrair frases por camada:
- Camada 1: `any` = `interface{}` (Go 1.18+); type assertion recupera tipo concreto
- Camada 2: forma segura `v, ok := x.(T)` vs forma de pânico `v := x.(T)`; type switch como alternativa limpa
- Camada 3: custo runtime (reflection), quando preferir generics a `any`, anti-pattern "`any` como primeira escolha"

**Step 3.4:** Tabela.

**Verificação:** 1 frase por camada. Camada 3 pode precisar de fallback (Effective Go ou Rob Pike talks).

---

### Task 4: Mapeamento de páginas — Stringer

**PDFs candidatos:**
- `go-from-the-beginning-from-o-to-hero.pdf`
- `9781801818896-go-for-devops.pdf`
- `fmt` package na doc oficial (fallback esperado)

**Step 4.1:** Buscar em `go-from-the-beginning` menção a `String()` ou `Stringer` (talvez no cap. Interfaces p. 67-76).

**Step 4.2:** Buscar em `go-for-devops` exemplo de `Stringer` em tipos de recursos.

**Step 4.3:** Extrair frases por camada:
- Camada 1: interface de uma função `String() string`; `fmt.Println` a chama automaticamente
- Camada 2: quando usar Stringer vs MarshalJSON; integração com `%v`, `%s`, `%+v`
- Camada 3: loop infinito se `String()` chama `fmt.Sprintf("%v", s)` com o próprio tipo (pegadinha clássica); custo de alocação em hot paths

**Step 4.4:** Tabela. Stringer é o conceito mais nichado — aceitar mais fallbacks à doc oficial é OK.

**Verificação:** pelo menos Camada 1 com citação do acervo; 2 e 3 podem ser fallback.

---

### Task 5: Rascunho da seção "Métodos" (3 camadas)

**Arquivo:** `treinamentos/golang/go-mastery/fase-02-as-estruturas-de-poder/README.md`

**Localização no arquivo:** substituir o bloco atual `### Métodos` (ver linhas no estado pós-Fase A — procurar pelo heading).

**Step 5.1:** Camada 1 — O essencial
- Método = função com receiver
- Value receiver (não muta) vs pointer receiver (muta)
- Reaproveitar exemplo `Pessoa.Apresentar()` e `Pessoa.Aniversario()` do README atual
- 1 citação do acervo

**Step 5.2:** Camada 2 — Como funciona por dentro
- Method set: `T` tem métodos com receiver value; `*T` tem métodos com receiver value *e* pointer
- Consistência: se um método do tipo é pointer receiver, todos devem ser (convenção forte)
- Chamada via variável endereçável: Go adiciona `&` automaticamente em `pessoa.Aniversario()` mesmo com pointer receiver

**Step 5.3:** Camada 3 — Trade-offs e pegadinhas
- Value receiver em struct grande = cópia a cada chamada (cuidado com perf)
- Pointer receiver em struct pequeno = indireção desnecessária (pode ser pior)
- Método em tipo alias de slice/map não precisa de pointer receiver para mutar o conteúdo (slice/map já são referências)

**Step 5.4:** "Leitura sugerida".

**Verificação:** 3 camadas, 1 citação por camada (ou fallback marcado), mini-código válido.

**Sem commit ainda.**

---

### Task 6: Rascunho da seção "Interfaces" (3 camadas)

**Localização:** substituir `### Interfaces`.

**Step 6.1:** Camada 1 — O essencial
- Contrato de comportamento; satisfação implícita
- Exemplo `Shape` do README atual (Circle + Rectangle)
- 1 citação de `Go, from the beginning` (cap. Interfaces)

**Step 6.2:** Camada 2 — Como funciona por dentro
- Interface value = par (tipo, valor)
- Pegar `*T` vs `T` como receiver muda qual interface é satisfeita
- Embedding de interfaces (já mencionado em Embedding — reforçar aqui)

**Step 6.3:** Camada 3 — Trade-offs e pegadinhas
- Interface nil vs interface com ponteiro nil (typed nil) — pegadinha da comparação `!= nil`
- "Aceite interfaces, retorne structs" (proverbio Go)
- Interfaces pequenas compõem melhor — evite Kitchen-Sink interfaces

**Step 6.4:** "Leitura sugerida".

---

### Task 7: Rascunho da seção "Interface Vazia e Type Assertions" (3 camadas)

**Localização:** substituir `### Interface Vazia e Type Assertions`.

**Step 7.1:** Camada 1 — O essencial
- `any` = `interface{}` (Go 1.18+); usado quando o tipo é conhecido só em runtime
- Type assertion segura: `v, ok := x.(T)`
- Reaproveitar `processar` do README atual

**Step 7.2:** Camada 2 — Como funciona por dentro
- Forma de pânico vs forma segura
- Type switch como forma canônica para múltiplos tipos
- Assertion em interface (narrowing): `w, ok := r.(io.Writer)`

**Step 7.3:** Camada 3 — Trade-offs e pegadinhas
- Custo runtime (reflection interna) — hot paths preferem generics
- Anti-pattern: `any` como tipagem "preguiçosa" quando generics ou interface concreta resolveriam melhor
- `errors.As` e `errors.Is` como type assertion disciplinada sobre erros encadeados

**Step 7.4:** "Leitura sugerida".

---

### Task 8: Rascunho da seção "Stringer Interface" (3 camadas)

**Localização:** substituir `### Stringer Interface`.

**Step 8.1:** Camada 1 — O essencial
- `fmt.Stringer`: `String() string`
- Chamado automaticamente por `%v`, `%s`, `fmt.Println`
- Reaproveitar exemplo `Servidor` do README atual

**Step 8.2:** Camada 2 — Como funciona por dentro
- Também vale para `%+v` (mas não sobrepõe)
- `GoStringer` (`%#v`) como alternativa para output de debug
- Preferência da stdlib: Stringer para output humano, MarshalJSON para serialização

**Step 8.3:** Camada 3 — Trade-offs e pegadinhas
- **Loop infinito clássico**: `func (s S) String() string { return fmt.Sprintf("%v", s) }` — recursão infinita. Use `%+v` com um tipo auxiliar ou formatação manual.
- Custo: Stringer em tipos chamados em hot paths aloca strings; considere bufferizar
- Use em enums (`type Status int`) para output legível

**Step 8.4:** "Leitura sugerida".

---

### Task 9: Revisão de diff e aprovação humana

**Step 9.1:** Gerar diff:

```bash
cd /home/aresi/projetos/zenkai-lab
git diff treinamentos/golang/go-mastery/fase-02-as-estruturas-de-poder/README.md
```

**Step 9.2:** Apresentar diff. Pedir validação (mesmos critérios da Fase A):
- Citações literais e páginas corretas
- Tom alinhado com Fase A (intermediário pragmático)
- Mini-códigos idiomáticos e compiláveis
- Lacunas marcadas honestamente com fallback a `go.dev/...`
- "Leitura sugerida" apontando para fontes reais

**Step 9.3:** Aplicar ajustes se houver. Repetir até "aprovado".

---

### Task 10: Commit da Fase B

**Step 10.1:** Stage.

```bash
git add treinamentos/golang/go-mastery/fase-02-as-estruturas-de-poder/README.md
```

**Step 10.2:** Commit:

```bash
git commit -m "$(cat <<'EOF'
docs(fase-02): enriquece fase B — metodos, interfaces, type assertions, stringer

Adiciona 3 camadas de profundidade (essencial/funcionamento/trade-offs)
em cada conceito de comportamento, com citacoes literais dos PDFs do
acervo e pagina referenciada. Inclui linha "Leitura sugerida" por
conceito. Mantem template validado na Fase A.
EOF
)"
```

**Step 10.3:** Verificar:

```bash
git log --oneline -2
git show --stat HEAD
```

Expected: 1 commit, só o README da Fase 02 modificado.

---

### Task 11: Retrospectiva da Fase B + plano da Fase C

**Step 11.1:** Perguntar ao usuário:
- Alguma seção ficou longa/curta demais? (Interfaces é a mais densa — atenção especial.)
- Fallbacks explícitos seguem adequados?
- Generics (Fase C) deve manter o mesmo template ou receber tratamento diferente (capstone)?

**Step 11.2:** Atualizar retrospectiva no design doc (seção 9).

**Step 11.3:** Gerar `docs/plans/2026-04-16-fase-02-fase-c-plan.md` para o conceito final (Generics) — provavelmente 1 task de mapeamento + 1 task de rascunho + review + commit, já que é só 1 conceito.

---

## Skills referenciados

- `superpowers:executing-plans` — execução task-by-task
- `superpowers:verification-before-completion` — validar antes de declarar Task 9 pronta

## Notas de execução

- **Sem TDD tradicional** — documentação; verificação = diff bate com template + citações conferidas contra PDF.
- **Um único commit ao fim da Fase B** (não por task) para manter o README consistente durante o desenvolvimento.
- **Atenção ao estado do arquivo pós-Fase A**: as seções `### Métodos`, `### Interfaces`, `### Interface Vazia e Type Assertions`, `### Stringer Interface` ainda estão no formato original (só código, sem camadas) — são os alvos da Fase B.
- **Lacunas aceitas**: se um conceito × camada não encontra citação no acervo, marcar como "(sem cobertura direta no acervo — ver [go.dev/ref/spec](https://go.dev/ref/spec) ou [Effective Go](https://go.dev/doc/effective_go))" conforme convenção já validada.
- **Reaproveitar exemplos existentes**: `Pessoa`, `Circle`/`Rectangle`, `processar`, `Servidor` já estão no README e foram desenhados para funcionar bem. Camada 1 reaproveita; Camadas 2 e 3 adicionam exemplos novos quando necessário.
