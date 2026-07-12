# Laboratório 2 — Cenários de qualidade e drivers arquiteturais

**Estimativa:** 30 minutos de prática guiada + 35 minutos independentes  
**Input:** approved `brief.md`  
**Output:** `quality-requirements.md` and `architecture-driver-tree.*`

## Parte 1 — Núcleo funcional (5 minutos)

Escreva cinco requisitos com ator, ação e resultado observável. Inclua:

- search availability;
- create booking;
- reject a conflicting booking;
- view authorized appointments;
- cancel under the defined business rule.

Escreva separadamente pelo menos dois invariantes.

## Parte 2 — Transforme qualidades vagas em cenários (10 minutos)

Rewrite these statements:

1. A busca deve ser rápida.
2. A reserva deve sempre funcionar.
3. Os dados do paciente devem estar seguros.
4. A aplicação deve ser fácil de operar.
5. O sistema deve ser barato.

Use a tabela:

| ID | Attribute | Source | Stimulus | Environment | Artifact | Response | Measure | Target status |
|---|---|---|---|---|---|---|---|---|
| QA-01 |  |  |  |  |  |  |  | Proposed/validated |

Rules:

- targets without evidence are marked **proposed**;
- “seguro” deve nomear ativo, ator/ameaça e ação protegida;
- “disponível” deve nomear operação, resposta útil e janela de medição;
- “barato” deve informar orçamento ou restrição comparativa;
- each scenario links to a business outcome or risk.

## Parte 3 — Priorize (5 minutos)

Escolha exatamente:

- three Must drivers;
- three Should requirements;
- remaining requirements as Could or Won't now.

Para cada Must, escreva:

```text
Reason:
Harm if absent:
Conflict with another driver:
Owner who accepts the trade-off:
```

## Parte 4 — Árvore de drivers (3 minutos)

Draw:

```text
business outcome
├── functional drivers
├── quality drivers
└── constraints
```

Não desenhe tecnologias como filhas do objetivo de negócio.

## Parte 5 — Revisão de aceite (2 minutos)

Escolha um cenário e descreva o futuro procedimento de teste. Informe carga (*workload*), duração/janela, sinal medido e limiar de aprovação.

## Definição de pronto

- [ ] Five functional requirements are observable.
- [ ] Two invariants are explicit.
- [ ] Five quality scenarios contain all six scenario elements.
- [ ] Proposed targets have validation owners/methods.
- [ ] Exactly three Must drivers are defended.
- [ ] At least two conflicts are documented.
- [ ] Driver tree traces to business outcome.
- [ ] Acceptance procedure could later be automated.

## Variação adicional

O orçamento é reduzido pela metade, mantendo o invariante de segurança. Repriorize sem enfraquecer autorização e explique qual item de qualidade ou escopo absorve a redução.

## Arquivo inicial, comandos e verificação automatizada

```bash
mkdir -p portfolio/module-01
cp treinamentos/system-design/01-level-i-foundations/module-01/templates/quality-template.md portfolio/module-01/quality-requirements.md
# Adicione driver-tree.md e valide:
node treinamentos/system-design/01-level-i-foundations/module-01/labs/validate-artifacts.mjs portfolio/module-01 lesson-02
```

Saída estrutural esperada: `STRUCTURE PASS lesson-02`, `CONTENT REVIEW REQUIRED` e `ASSESSMENT PENDING`. Counts/formato passam; a qualidade dos cenários ainda requer revisão humana.

Solução após a tentativa: [lab-02-solution.md](../solutions/lab-02-solution.md).

## Falhas comuns e recuperação

- “Must secure”: rewrite with asset, actor/threat, response and measure.
- Meta estimada marcada como validada: mude o status para proposta e adicione validação.
- Para recomeçar, copie o template para `portfolio/module-01-attempt-2`; preserve a tentativa anterior para comparação.
