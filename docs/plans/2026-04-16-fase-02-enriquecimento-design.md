# Enriquecimento Incremental — Fase 02 (As Estruturas de Poder)

- **Data:** 2026-04-16
- **Escopo:** `treinamentos/golang/go-mastery/fase-02-as-estruturas-de-poder/README.md`
- **Objetivo:** elevar a profundidade conceitual do README com explicações em 3 camadas (iniciante → intermediário → avançado) por conceito, citando trechos literais dos PDFs em `~/Documentos/livros/livros/golang/` com página.

---

## 1. Contexto

A Fase 02 cobre os pilares de modelagem em Go: structs, embedding, métodos,
ponteiros, interfaces, type assertions, Stringer e generics. O README atual já
traz exemplos e analogias didáticas, mas fica no nível "o quê + exemplo".
Faltam camadas de "como funciona por dentro" e "trade-offs/pegadinhas", e
faltam referências verificáveis aos livros do acervo.

Este design formaliza como enriquecer o conteúdo existente sem reescrever o
que já está bom (analogia Feynman, pergunta gatilho, conexão com
infra-vision-analyzer, labs, exercícios).

---

## 2. Decisões de design

| Dimensão | Decisão |
|----------|---------|
| Formato | Enriquecer o README.md atual (sem arquivos auxiliares) |
| Modelo incremental | Progressão sequencial entre conceitos + 3 camadas internas por conceito |
| Estilo de citação | Inline, texto literal entre aspas, título em itálico, página numérica |
| Priorização de fonte | Explicação mais clara e completa vence, independente do nível do livro |
| Entrega | Faseada por cluster (3 commits — Fase A/B/C), checkpoint humano antes de cada commit |

---

## 3. Template por conceito (unidade atômica)

Cada conceito segue três camadas fixas:

1. **Camada 1 — O essencial**: definição, propósito, exemplo mínimo, 1 citação didática.
2. **Camada 2 — Como funciona por dentro**: mecânica, regras práticas, exemplo que exponha a diferença, 1 citação mecânica.
3. **Camada 3 — Trade-offs e pegadinhas**: edge cases, method sets, nil, interface satisfaction, 1 citação de referência.

Fechamento de cada conceito: linha **"Leitura sugerida"** apontando 1-2 PDFs complementares.

### Regras de citação

- Texto **literal**, entre aspas, nunca parafraseado.
- Formato: `> "frase" — *Título do Livro*, p. X`
- Página conforme numeração interna do PDF (não nº da imagem).
- Se não há trecho adequado: não força — marca como lacuna explícita ou usa doc oficial como fallback.

---

## 4. Fases

### Fase A — Fundação (dados)
1. Structs
2. Embedding
3. Ponteiros

**PDFs prioritários:** `data-types-in-golang`, `go-from-beginning-to-hero`, `efficient-golang-code`

### Fase B — Comportamento (interação)
4. Métodos
5. Interfaces
6. Interface vazia e Type assertions
7. Stringer

**PDFs prioritários:** `go-from-beginning-to-hero`, `efficient-golang-code`, `go-for-devops`, `error-handling-in-golang`

### Fase C — Abstração (reutilização)
8. Generics

**PDFs prioritários:** `efficient-golang-code`, `go-for-devops`, `golang-cheat-sheet-dojo`

### Ordem justificada
- **A antes de B:** métodos e pointer receivers pressupõem structs e ponteiros.
- **B antes de C:** generics fazem sentido depois de interfaces (evolução natural de "código polimórfico").
- **Stringer fecha B:** capstone aplicando interface do stdlib.

---

## 5. Fluxo de extração por fase

1. **Mapeamento prévio**: tabela interna de `conceito × PDFs candidatos × páginas relevantes`.
2. **Leitura**: extrair trechos com `Read` tool usando `pages:` parameter.
3. **Escolha por camada** (desempate: clareza > brevidade > autoridade):
   - Camada 1: livros introdutórios
   - Camada 2: intermediários (`efficient-golang-code`)
   - Camada 3: referência/avançado (`go-for-devops`, `effective_go`)
4. **Verificação**: toda citação tem texto literal + título + página.
5. **Fallback**: se nenhum PDF cobre, cita doc oficial explicitamente como fallback.
6. **Checkpoint humano**: diff completo apresentado antes do commit de cada fase.

---

## 6. Execução

### Artefatos
- Design: este arquivo.
- Plano de implementação: `docs/plans/2026-04-16-fase-02-enriquecimento-plan.md` (gerado pelo skill `writing-plans`).

### Ciclo por fase
1. Leitura dos PDFs candidatos.
2. Rascunho das camadas no README.
3. Diff apresentado para revisão humana.
4. Ajustes solicitados.
5. Commit semântico: `docs(fase-02): enriquece fase X — <conceitos>`.

### Falhas possíveis e resposta

| Falha | Resposta |
|-------|----------|
| PDF ilegível em alguma página | Reportar, trocar de fonte, não inventar |
| Conceito não coberto | Lacuna explícita + doc oficial como fallback |
| Tom de citação não agradou | Ajustar na fase atual, replicar padrão nas próximas |
| Página não localizada com precisão | Não usar a citação |

### Critérios de pronto (por fase)

- [ ] Todos os conceitos da fase com 3 camadas preenchidas
- [ ] Toda citação com texto literal + título em itálico + página
- [ ] Nenhuma citação fabricada
- [ ] Mini-código sintaticamente válido em cada camada
- [ ] "Leitura sugerida" com 1-2 PDFs reais do acervo
- [ ] Diff aprovado antes do commit

---

## 7. Fora de escopo

- `labs/` e `exercicios/` (só o README)
- Outras fases (00, 01, 03, ...)
- Edição dos PDFs (apenas leitura e citação)
- Seções novas no README que não existem hoje (enriquecer, não expandir o sumário)
- Remoção de conteúdo atual (Analogia Feynman, Pergunta Gatilho, Conexão com infra-vision-analyzer permanecem intactos)

---

## 8. Próximo passo

Invocar o skill `superpowers:writing-plans` para gerar o plano de implementação
passo-a-passo da **Fase A** (structs + embedding + ponteiros), com referências
específicas de páginas dos PDFs a serem lidas.
