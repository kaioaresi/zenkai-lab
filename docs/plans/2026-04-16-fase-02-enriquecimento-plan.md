# Fase 02 — Enriquecimento Incremental — Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Enriquecer o README da Fase 02 com 3 camadas de profundidade por conceito, citando trechos literais dos PDFs do acervo com página.

**Architecture:** Entrega faseada (A → B → C). Cada conceito segue template de 3 camadas (Essencial / Como funciona / Trade-offs) com citação inline (`— *Título*, p. X`). Checkpoint humano (diff) antes de cada commit.

**Tech Stack:** Markdown, PDFs em `~/Documentos/livros/livros/golang/`, git.

**Design:** `docs/plans/2026-04-16-fase-02-enriquecimento-design.md`

**Escopo deste plano:** apenas **Fase A** (Structs + Embedding + Ponteiros). Fases B e C terão planos próprios ao fim da Fase A, incorporando aprendizados de tom/estilo.

**Arquivo principal:** `treinamentos/golang/go-mastery/fase-02-as-estruturas-de-poder/README.md`

---

## Fase A — Fundação (dados)

### Task 1: Mapeamento de páginas — Structs

**Objetivo:** identificar páginas relevantes em cada PDF candidato sobre `struct`.

**PDFs candidatos:**
- `~/Documentos/livros/livros/golang/fundamentos-basicos/data-types-in-golang.pdf`
- `~/Documentos/livros/livros/golang/fundamentos-basicos/go-from-the-beginning-from-o-to-hero.pdf`
- `~/Documentos/livros/livros/golang/intermediario/efficient-golang-code.pdf`

**Step 1.1:** Ler índice/sumário de cada PDF (pages: "1-5") e localizar capítulo/seção sobre structs.

**Step 1.2:** Para cada PDF, ler as páginas do capítulo de struct e extrair 2-3 frases candidatas para cada camada (Essencial / Como funciona / Trade-offs).

**Step 1.3:** Montar tabela interna:

| Camada | Frase candidata | PDF | Página |
|--------|-----------------|-----|--------|
| Essencial | "..." | data-types | X |
| Como funciona | "..." | efficient-go | Y |
| Trade-offs | "..." | go-from-beginning | Z |

**Verificação:** pelo menos 1 frase candidata por camada (3 frases mínimo). Se alguma camada não tem, marcar como lacuna (usa doc oficial).

**Sem commit nesta task** — é só coleta.

---

### Task 2: Mapeamento de páginas — Embedding

**PDFs candidatos:**
- `go-from-the-beginning-from-o-to-hero.pdf`
- `efficient-golang-code.pdf`
- `9781801818896-go-for-devops.pdf` (pra uso real de embedding)

**Step 2.1:** Buscar capítulos/seções sobre `embedding`, `composition`, `anonymous fields` em cada PDF.

**Step 2.2:** Ler páginas relevantes e extrair frases candidatas por camada.

**Step 2.3:** Montar a mesma tabela da Task 1.

**Verificação:** pelo menos 1 frase candidata por camada.

---

### Task 3: Mapeamento de páginas — Ponteiros

**PDFs candidatos:**
- `go-from-the-beginning-from-o-to-hero.pdf`
- `efficient-golang-code.pdf`
- `data-types-in-golang.pdf`

**Step 3.1:** Buscar capítulos/seções sobre `pointers`, `&`, `*`, `new()`.

**Step 3.2:** Ler páginas relevantes e extrair frases candidatas por camada (especial atenção à Camada 3: "ausência de aritmética de ponteiros" como trade-off de segurança).

**Step 3.3:** Montar a tabela.

**Verificação:** pelo menos 1 frase candidata por camada.

---

### Task 4: Rascunho da seção "Structs" (3 camadas)

**Arquivo:** `treinamentos/golang/go-mastery/fase-02-as-estruturas-de-poder/README.md`

**Localização no arquivo:** substituir o bloco atual "### Structs" (linhas ~16-38).

**Step 4.1:** Escrever Camada 1 — O essencial
- Definição do que é struct e por que existe
- Exemplo mínimo (reaproveitar `Pessoa` do README atual)
- Citação escolhida na Task 1 (camada essencial)

**Step 4.2:** Escrever Camada 2 — Como funciona por dentro
- Inicialização nomeada vs posicional
- Structs anônimas e quando usar (testes, config inline)
- Zero-value de struct
- Citação escolhida na Task 1 (camada mecânica)

**Step 4.3:** Escrever Camada 3 — Trade-offs e pegadinhas
- Comparabilidade de structs (só se todos os campos forem comparáveis)
- Structs exportadas vs não exportadas (capital letter)
- Tags (`json:"..."`) como metadados para serialização
- Citação escolhida na Task 1 (camada avançada)

**Step 4.4:** Escrever linha final "**Leitura sugerida:**" com 1-2 PDFs complementares.

**Verificação:** 3 camadas completas, cada uma com 1 citação formatada (`> "..." — *Título*, p. X`), mini-código válido, fechamento com leitura sugerida.

**Sem commit ainda** — aguardar Tasks 5 e 6 pra commitar a fase A inteira de uma vez.

---

### Task 5: Rascunho da seção "Embedding (Composição)" (3 camadas)

**Localização:** substituir o bloco atual "### Embedding (Composição)" (linhas ~40-70).

**Step 5.1:** Camada 1 — O essencial
- Composição como alternativa à herança
- Embedding de struct (campo sem nome) e promoção de campos
- Reaproveitar exemplo `BaseResource` + `EC2Instance`

**Step 5.2:** Camada 2 — Como funciona por dentro
- Conflito de nomes na promoção (shadowing)
- Embedding de interfaces (como `io.ReadWriter`)
- Acesso via caminho completo quando há ambiguidade

**Step 5.3:** Camada 3 — Trade-offs e pegadinhas
- Embedding NÃO é "is-a" — é "has-a" com açúcar sintático
- Tipo embutido só aparece na serialização se for exportado
- Mudanças no tipo embutido vazam pro tipo que embute (risco de API)

**Step 5.4:** Linha "**Leitura sugerida:**"

**Verificação:** mesmo critério da Task 4.

---

### Task 6: Rascunho da seção "Ponteiros" (3 camadas)

**Localização:** substituir o bloco atual "### Ponteiros" (linhas ~91-106).

**Step 6.1:** Camada 1 — O essencial
- `&` (endereço) e `*` (desreferência)
- Quando usar ponteiro vs valor
- Exemplo simples com `int`

**Step 6.2:** Camada 2 — Como funciona por dentro
- `new(T)` vs `&T{}` (ambos alocam, diferenças de idiomática)
- Ponteiro como "referência segura" (tipada)
- Nil pointer e segfault — `if p != nil` check

**Step 6.3:** Camada 3 — Trade-offs e pegadinhas
- Ausência de aritmética de ponteiros (por que Go escolheu isso)
- Escape analysis: quando uma variável "escapa" pro heap
- Overhead de indireção vs cópia (quando cada um vale a pena)

**Step 6.4:** Linha "**Leitura sugerida:**"

**Verificação:** mesmo critério.

---

### Task 7: Revisão de diff e aprovação humana

**Step 7.1:** Gerar diff completo do README:

```bash
cd /home/aresi/projetos/zenkai-lab
git diff treinamentos/golang/go-mastery/fase-02-as-estruturas-de-poder/README.md
```

**Step 7.2:** Apresentar diff ao usuário. Pedir validação:
- Citações batem com o texto real dos PDFs?
- Páginas corretas?
- Tom adequado (nem infantilizado, nem hermético)?
- Mini-códigos fazem sentido?
- "Leitura sugerida" aponta pra PDFs reais?

**Step 7.3:** Se houver ajustes pedidos, aplicar e repetir Step 7.1. Se aprovado, seguir pra Task 8.

**Critério de pronto:** usuário responde "aprovado" ou equivalente.

---

### Task 8: Commit da Fase A

**Step 8.1:** Stage do arquivo:

```bash
cd /home/aresi/projetos/zenkai-lab
git add treinamentos/golang/go-mastery/fase-02-as-estruturas-de-poder/README.md
```

**Step 8.2:** Commit:

```bash
git commit -m "$(cat <<'EOF'
docs(fase-02): enriquece fase A — structs, embedding, ponteiros

Adiciona 3 camadas de profundidade (essencial/funcionamento/trade-offs)
em cada conceito, com citacoes literais dos PDFs do acervo e pagina
referenciada. Inclui linha "Leitura sugerida" por conceito.
EOF
)"
```

**Step 8.3:** Verificar:

```bash
git log --oneline -1
git show --stat HEAD
```

Expected: commit com a mensagem acima e só o README da fase-02 modificado.

---

### Task 9: Retrospectiva da Fase A (antes de planejar B)

**Step 9.1:** Perguntar ao usuário:
- Tom funcionou? Quer ajustar pra Fase B?
- Volume de citações (1 por camada) está bom, ou prefere mais/menos?
- Algo no template que deveria mudar pras próximas fases?

**Step 9.2:** Capturar feedback (se houver) no design doc como nota de revisão.

**Step 9.3:** Gerar plano da Fase B em novo arquivo `docs/plans/2026-04-16-fase-02-fase-b-plan.md` incorporando ajustes.

---

## Skills referenciados

- `superpowers:executing-plans` — execução task-by-task
- `superpowers:verification-before-completion` — validar antes de declarar Task 7 pronta

## Notas de execução

- **Sem TDD tradicional** — esta é tarefa de documentação; "teste" = diff bate com template e citações verificadas contra PDF.
- **Commits:** apenas 1 commit ao fim da Fase A (não por task individual), pra manter o README consistente durante o desenvolvimento.
- **Lacunas explícitas:** se um conceito × camada não encontra citação adequada no acervo, marcar com "(sem citação direta no acervo — ver [go.dev/ref/spec](https://go.dev/ref/spec))" ao invés de forçar.
