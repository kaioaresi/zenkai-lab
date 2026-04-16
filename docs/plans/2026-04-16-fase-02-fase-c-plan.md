# Fase 02 — Fase C (Abstração) — Implementation Plan

**Goal:** Enriquecer a seção `Generics (Go 1.18+)` do README da Fase 02 com 3 camadas de profundidade, mantendo o template validado nas Fases A/B e usando citações literais do acervo sempre que houver cobertura suficiente.

**Architecture:** Mesmo template das fases anteriores: `#### Camada 1 — O essencial`, `#### Camada 2 — Como funciona por dentro`, `#### Camada 3 — Trade-offs e pegadinhas`, com 1 citação por camada quando possível e linha final `Leitura sugerida`.

**Design:** `docs/plans/2026-04-16-fase-02-enriquecimento-design.md`

**Arquivo principal:** `treinamentos/golang/go-mastery/fase-02-as-estruturas-de-poder/README.md`

**Escopo desta fase:** apenas `### Generics (Go 1.18+)`.

---

## Task 1: Mapeamento de páginas — Generics

**PDFs candidatos:**
- `~/Documentos/livros/livros/golang/avancado/9781801818896-go-for-devops.pdf` (capítulo "Generics – the new kid on the block", p. 91-101)
- `~/Documentos/livros/livros/golang/intermediario/efficient-golang-code.pdf` (somente se trouxer exemplo curto reutilizável)
- fallback oficial: `go.dev/blog/intro-generics`, `go.dev/blog/when-generics`, spec de type parameters/constraints

**Step 1.1:** Ler o capítulo de generics em `go-for-devops`, cobrindo:
- type parameters;
- constraints;
- type constraints with methods;
- gotchas to watch for;
- when to use generics.

**Step 1.2:** Montar tabela interna `camada × frase candidata × página × uso`.

**Step 1.3:** Decidir cedo as lacunas:
- se houver boa definição para Camada 1 e mecânica para Camada 2, usar acervo;
- se "quando não usar generics" vier mais forte em doc oficial, assumir fallback explícito na Camada 3.

**Verificação:** pelo menos 2 citações do acervo; fallback oficial aceito para a terceira camada se o acervo não for suficientemente claro.

---

## Task 2: Rascunho da seção `Generics (Go 1.18+)`

**Step 2.1:** Camada 1 — O essencial
- type parameters como forma de escrever algoritmos reutilizáveis sem perder segurança de tipo;
- reaproveitar `Contains[T comparable]` do README atual;
- 1 citação introdutória do acervo.

**Step 2.2:** Camada 2 — Como funciona por dentro
- constraints como contratos sobre operações permitidas;
- `comparable`, unions com `~`, constraints com métodos;
- inferência de tipo na chamada;
- 1 citação mecânica do acervo.

**Step 2.3:** Camada 3 — Trade-offs e pegadinhas
- nem todo problema precisa de generics;
- interfaces continuam melhores quando o polimorfismo é comportamental;
- custo de complexidade API, legibilidade e type inference ruim em assinaturas excessivas;
- 1 citação do acervo ou fallback oficial.

**Step 2.4:** Linha `Leitura sugerida`.

**Verificação:** mini-códigos curtos, sintaticamente válidos e alinhados ao tom das Fases A/B.

---

## Task 3: Revisão de diff e checkpoint

**Step 3.1:** Gerar diff só do README.

**Step 3.2:** Validar:
- consistência de tom com Fases A/B;
- ligação explícita com `Interfaces` e `Type Assertions`;
- lacunas marcadas honestamente quando o acervo não cobrir suficientemente.

---

## Task 4: Commit da Fase C

**Step 4.1:** Stage do README.

**Step 4.2:** Commit sugerido:

`docs(fase-02): enriquece fase C — generics`

**Step 4.3:** Verificar `git log --oneline -2` e `git show --stat HEAD`.

---

## Task 5: Fechamento da Fase 02

**Step 5.1:** Registrar retrospectiva da Fase C no design.

**Step 5.2:** Fazer uma passada final de consistência entre `Interfaces`, `Type Assertions` e `Generics` para evitar repetição e contradição.

**Step 5.3:** Confirmar que a Fase 02 inteira ficou com cobertura homogênea.
