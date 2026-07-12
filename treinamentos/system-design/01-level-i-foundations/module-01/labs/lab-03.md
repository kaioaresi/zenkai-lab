# Laboratório 3 — Estimativas reproduzíveis e vistas arquiteturais

**Estimativa:** 40 minutos de prática guiada + 45 minutos independentes  
**Input:** approved brief and quality drivers  
**Output:** estimates plus context, containers and booking sequence diagrams

## Dataset de entrada

| Input | Baseline | Unit |
|---|---:|---|
| Active patients | 3,000 | patients |
| Availability searches | 600 | searches/day |
| Requisições por busca | 3 | requisições/busca |
| Tentativas de reserva | 120 | requisições/dia |
| Peak factor | 5 | multiplier |
| Appointment records | 120 | records/day |
| Effective record size | 2 | KiB/record |
| Planning allowance | 3 | multiplier |
| Average response payload | 10 | KiB/response |
| Tempo de resposta proposto | 0.5 | segundos/requisição |

## Parte 1 — Cálculo de referência (10 minutos)

Calcule:

1. requisições de leitura/dia;
2. requisições totais/dia;
3. average QPS;
4. peak QPS;
5. approximate in-flight concurrency;
6. raw annual storage;
7. planned annual storage;
8. peak response bandwidth.

Toda fórmula deve mostrar unidades. Registre pelo menos cinco hipóteses ou omissões.

## Parte 2 — Sensibilidade (5 minutos)

Crie duas variantes:

- **10× adoption:** multiply business operation counts by 10.
- **Campaign:** multiply operation counts by 100 and use 20× peak factor.

Para cada uma, responda:

- What order of magnitude changed?
- Does the starting architecture change?
- What measurement is now required?
- What did the calculation not model?

## Parte 3 — Diagrama de contexto (5 minutos)

Question: **Who uses Alexandria Appointments and which external systems does it depend on?**

Must contain one system of interest, three actor roles, identity provider, notification provider and labeled relationships.

## Parte 4 — Alternativas e diagrama de containers (10 minutos)

Question: **Which major applications/data stores fit the drivers with the least unjustified complexity?**

Compare pelo menos duas:

- **Referência A:** cliente web responsivo + aplicação HTTP + armazenamento relacional;
- **Referência B:** aplicação web renderizada no servidor + armazenamento relacional;
- **Alternative C:** existing scheduling SaaS, if you redefine owned/external responsibilities.

São alternativas de referência, não respostas obrigatórias. Escolha e justifique pelo encadeamento `requisito → alternativa → decisão → consequência`. Uma alternativa coerente é aceita. Cache, fila, microserviços e Kubernetes permanecem excluídos sem driver e pré-requisito comprovados.

## Parte 5 — Diagrama de sequência (5 minutos)

Question: **How is a booking confirmed or rejected?**

Inclua paciente, cliente web, aplicação, armazenamento e provedor de notificação, tanto no caminho de sucesso quanto no de conflito.

## Parte 6 — Revisão e decisão (5 minutos)

Use o checklist C4 e escreva:

```markdown
## Recommendation
## Evidence
## Known unknowns
## What changes at 10×
## What changes at campaign scale
## Revisit triggers
```

## Definição de pronto

- [ ] Inputs are separate from formulas.
- [ ] Units cancel correctly.
- [ ] Results use appropriate rounding.
- [ ] Average and peak are distinct.
- [ ] 10× and campaign variants are reproducible.
- [ ] Each diagram states type, scope and question.
- [ ] Relationships are directional and labeled.
- [ ] Diagrams do not mix abstraction levels.
- [ ] Sequence contains conflict path.
- [ ] Recommendation chooses one proportionate starting point.
- [ ] Editable sources and exports are committed.

## Ferramentas opcionais

- Spreadsheet plus Excalidraw/diagrams.net.
- Markdown/CSV plus Mermaid.
- Markdown/CSV plus PlantUML.

A ferramenta não é avaliada; correção do modelo, rastreabilidade e comunicação são.

## Arquivo inicial, comandos e verificação automatizada

```bash
mkdir -p portfolio/module-01
cp treinamentos/system-design/01-level-i-foundations/module-01/templates/estimates-template.csv portfolio/module-01/estimates.csv
# Adicione estimation-memo.md, context.md, containers.md e sequence.md:
node treinamentos/system-design/01-level-i-foundations/module-01/labs/validate-artifacts.mjs portfolio/module-01 lesson-03
npm --prefix treinamentos/system-design/01-level-i-foundations/starter run test:module-01
```

Saída esperada: `STRUCTURE PASS lesson-03`, seguida de `CONTENT REVIEW REQUIRED` e `ASSESSMENT PENDING`. A estrutura não certifica aritmética nem julgamento arquitetural; compare as fórmulas e a decisão em revisão por pares ou com instrutor.

Solução após a tentativa: [lab-03-solution.md](../solutions/lab-03-solution.md).

## Falhas comuns e recuperação

- CSV formula/output copied without units in memo.
- Context and containers merged.
- Sequence lacks conflict path.
- Para recuperar, preserve o commit e use `portfolio/module-01-attempt-2`; nunca remova evidência versionada às cegas.
