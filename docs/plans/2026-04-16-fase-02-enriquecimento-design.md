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

## 8. Estado atual e próximos passos

### Estado atual

- **Fase A concluída** e consolidada no commit `2f39b94`.
- **Fase B concluída** no commit `ebb724d`.
- **Fase C concluída no conteúdo**: `Generics (Go 1.18+)` já foi migrado para o template final validado.
- **README alvo atualizado ao fim da Fase 02**: todos os conceitos principais da fase já seguem o template final.
- **Plano da Fase B já gerado** em `docs/plans/2026-04-16-fase-02-fase-b-plan.md`.
- **Plano da Fase C gerado e executado** em `docs/plans/2026-04-16-fase-02-fase-c-plan.md`.

### Próxima execução

1. Revisão final de consistência da Fase 02 como um todo.
2. Decidir se a mesma estratégia será aplicada à próxima fase do curso.
3. Reutilizar este design como template-base para fases futuras, ajustando apenas lacunas do acervo e ordem dos conceitos.

---

## 9. Retrospectiva da Fase A (2026-04-16)

- **Commit:** `2f39b94` — 1 arquivo, +112 / −26 (só o README da Fase 02).
- **Tom, volume de citações (1 por camada), marcação de lacunas com `> Referência: go.dev/...`, H4 para camadas e mini-códigos didáticos:** todos confirmados pelo usuário como OK. Template mantido sem alteração para Fases B e C.
- **Lacunas relevantes encontradas no acervo:**
  - `go-from-the-beginning` não tem capítulo dedicado a ponteiros (TOC confirmado: pula de Interfaces p.67 para Your first project p.77).
  - `efficient-golang-code` é carousel slide-deck de 8 páginas focado em patterns de redução de código — não serve como fonte conceitual para structs/embedding/ponteiros. Pode ser útil para *exemplos de código idiomático* nas Fases B/C.
  - `data-types-in-golang` é carousel slide-deck enxuto (8-10 páginas), bom para definições-âncora curtas nas Camadas 1.
- **Observação operacional:** páginas físicas do PDF `go-from-the-beginning` têm offset de ~+9 em relação aos números do TOC (frontmatter). Ao citar, sempre uso o número impresso no rodapé da página (numeração interna do livro), conforme regra do design.

---

## 10. Diretrizes de continuação

- **Não reabrir decisões da Fase A** sem evidência de regressão: o template, tom e densidade de citações já foram aprovados.
- **Reaproveitar exemplos existentes do README** como ponto de partida nas Camadas 1 sempre que possível; expandir apenas nas Camadas 2 e 3.
- **Preferir fallback honesto** (`go.dev`, `Effective Go`) quando o acervo não cobrir bem Stringer, method sets, typed nil ou detalhes de type assertions.
- **Preservar coerência entre conceitos vizinhos**:
  - `Métodos` deve preparar o terreno para method sets em `Interfaces`.
  - `Interfaces` deve preparar o terreno para narrowing em `Type assertions`.
  - `Stringer` deve fechar a fase como aplicação concreta de interface da stdlib.
- **Retrospectivas futuras** devem ser adicionadas neste mesmo documento, uma seção por fase, mantendo histórico de ajustes de estilo e lacunas do acervo.

---

## 11. Checkpoint operacional da retomada

### Estado real do README no momento desta continuação

- `Structs`, `Embedding` e `Ponteiros` já estão enriquecidos no template final.
- `Métodos` já foi migrado para o template final com 3 camadas, citação por camada e "Leitura sugerida".
- `Interfaces` já foi migrado para o template final, com fallback explícito para `typed nil` e method sets onde o acervo não cobre bem.
- `Interface Vazia e Type Assertions` já foi migrado para o template final, incluindo trade-off explícito entre `any`, interfaces e generics.
- `Generics` já foi migrado para o template final, com foco em type parameters, constraints e critério de uso prudente.
- `Stringer Interface` já foi migrado para o template final, com fallback oficial nas camadas onde o acervo não era suficiente.

### Implicação prática

O trabalho de enriquecimento da Fase 02 foi concluído: houve **migração completa das seções-alvo** do formato antigo para o template validado na Fase A.

### Sequência recomendada de edição

1. revisão de coerência cruzada entre `Interfaces`, `Interface Vazia e Type Assertions` e `Generics`
2. compressão de trechos excessivamente longos, se surgirem em feedback futuro
3. reaproveitamento do padrão na próxima fase

Essa ordem preserva o ganho principal obtido nesta fase: progressão didática consistente sem sacrificar honestidade sobre as lacunas do acervo.

---

## 12. Riscos específicos da Fase B

- **Method sets e receiver type**: alto risco de explicação confusa se `Métodos` e `Interfaces` forem escritos isoladamente. A mesma regra precisa aparecer com a mesma formulação nas duas seções.
- **Typed nil em interfaces**: risco alto de simplificação excessiva. Se o acervo não trouxer uma frase realmente boa, é melhor usar fallback explícito da doc oficial do que uma citação fraca.
- **Stringer**: o acervo pode não cobrir suficientemente bem a interface `fmt.Stringer`. Assumir desde já que fallback oficial é aceitável para Camadas 2 e 3.
- **`any` versus generics**: evitar antecipar demais a Fase C. Em `Interface Vazia e Type Assertions`, basta marcar o trade-off; a explicação completa fica para `Generics`.

### Regra de consistência editorial

Quando uma pegadinha aparecer em mais de uma seção, a primeira ocorrência carrega a explicação principal e a segunda apenas referencia a regra já estabelecida. Neste ciclo:

- explicação principal de **receiver type / method set** nasce em `Métodos`;
- explicação principal de **typed nil** nasce em `Interfaces`;
- explicação principal de **narrowing por assertion** nasce em `Interface Vazia e Type Assertions`.

---

## 13. Condição de saída da Fase B e gatilho da Fase C

### Fase B é considerada encerrada quando

- as quatro seções de comportamento estiverem no template de 3 camadas;
- cada seção tiver citações literais válidas ou fallback explícito e honesto;
- o diff tiver sido revisado em checkpoint humano;
- a retrospectiva da Fase B estiver registrada neste arquivo;
- existir um commit dedicado para a fase.

### Só abrir a Fase C depois de registrar

- quais lacunas do acervo permaneceram em method sets, typed nil, type assertions e Stringer;
- se o volume textual de `Interfaces` ficou adequado ou precisa compressão;
- se `Generics` deve seguir o mesmo peso das outras seções ou receber tratamento de capstone conceitual.

---

## 14. Retrospectiva da Fase B (2026-04-16)

- **Escopo entregue:** `Métodos`, `Interfaces`, `Interface Vazia e Type Assertions` e `Stringer Interface` foram migrados do formato legado para o template completo de 3 camadas.
- **Resultado editorial:** a progressão entre conceitos ficou coerente:
  - `Métodos` agora prepara explicitamente method sets;
  - `Interfaces` reaproveita essa base e concentra a pegadinha de `typed nil`;
  - `Type assertions` assume o papel de narrowing controlado;
  - `Stringer` fecha a fase com uma interface real da stdlib.
- **Lacunas do acervo confirmadas:**
  - `typed nil` não teve citação forte e precisa continuar com fallback oficial;
  - `Stringer` teve cobertura suficiente para ancoragem conceitual, mas não para as pegadinhas de recursão e formatação;
  - trade-offs entre `any` e generics também precisaram de fallback oficial.
- **Qualidade do acervo por fonte nesta fase:**
  - `go-from-the-beginning` foi útil para definição de interfaces, type assertions e encadeamento didático;
  - `go-for-devops` foi a melhor fonte para métodos, `Stringer`, blank interface e a regra pragmática de consistência de receivers;
  - `efficient-golang-code` e `error-handling-in-golang` não adicionaram material conceitual forte o bastante para citação principal nesta fase.
- **Decisão mantida para a Fase C:** `Generics` deve seguir o mesmo template, mas com peso de capstone conceitual. A seção precisa enfatizar quando generics ajudam de fato e quando interface simples continua sendo a melhor escolha.

---

## 15. Retrospectiva da Fase C (2026-04-16)

- **Escopo entregue:** `Generics (Go 1.18+)` foi migrado do bloco-base para o template completo de 3 camadas.
- **Resultado editorial:** a fase agora fecha com uma progressão natural:
  - `Interfaces` apresenta polimorfismo por comportamento;
  - `Type assertions` mostra narrowing em runtime;
  - `Generics` fecha com reutilização tipada em compile time.
- **Qualidade do acervo nesta fase:**
  - `go-for-devops` foi suficiente para sustentar as três camadas principais, inclusive com capítulos específicos sobre type parameters, constraints, gotchas e critério de uso;
  - não foi necessário recorrer ao acervo secundário como fonte principal;
  - a doc oficial permanece útil como leitura complementar mais normativa.
- **Decisão de tom confirmada:** `Generics` recebeu tratamento de capstone, mas sem virar seção desproporcional. O foco ficou em critério de uso, não em inventário completo da feature.
- **Lição reutilizável para próximas fases:** quando o acervo tem um capítulo dedicado e coeso, a seção pode usar majoritariamente uma fonte única sem perder densidade, desde que as três camadas permaneçam distintas.

---

## 16. Encerramento da Fase 02

- **Status:** concluída.
- **Cobertura final:** `Structs`, `Embedding`, `Ponteiros`, `Métodos`, `Interfaces`, `Interface Vazia e Type Assertions`, `Generics` e `Stringer Interface` seguem o mesmo padrão editorial.
- **Fallbacks oficiais usados onde necessário:** ponteiros, method sets, typed nil, assertions e Stringer tiveram marcação honesta quando o acervo não bastou.
- **Decisão para reutilização futura:** manter este design como base e adaptar apenas prioridades de fonte, lacunas do acervo e ordem pedagógica por fase.
