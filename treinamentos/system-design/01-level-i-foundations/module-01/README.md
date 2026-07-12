# Módulo 1 — Pensamento arquitetural e linguagem visual

**Status:** tecnicamente verificável; evidência de piloto inexistente; aprovação formal pendente.  
**Escopo:** Obrigatório. Referências expandidas são Recomendado; ferramentas alternativas são Extensão.

## Objetivo e sequência

Transformar pedido ambíguo em architecture package revisável:

```text
necessidade → boundary → drivers mensuráveis → estimates → diagrams → decision
```

| Lesson | Study | Guided | Independent | Assessment | Capstone | Estimativa total |
|---|---:|---:|---:|---:|---:|---:|
| [1.1 — System Boundary](./lesson-01.md) | 45m | 30m | 30m | 35m | 20m | 2h40 |
| [1.2 — Quality Requirements](./lesson-02.md) | 50m | 30m | 35m | 40m | 20m | 2h55 |
| [1.3 — Estimates and Diagrams](./lesson-03.md) | 60m | 40m | 45m | 50m | 25m | 3h40 |
| **Total estimado** | **2h35** | **1h40** | **1h50** | **2h05** | **1h05** | **9h15** |

9h15 é hipótese a calibrar; nenhuma turma piloto ocorreu.

## Caminho do aluno

1. Use [progress.md](../progress.md) como checklist único.
2. Leia lesson e complete lab/template.
3. Execute validator: `STRUCTURE PASS` verifica somente estrutura.
4. Registre `CONTENT REVIEW REQUIRED` e `ASSESSMENT PENDING`.
5. Complete exercício/assessment sem abrir `solutions/`.
6. Grave/transcreva ou produza ata; faça commit.
7. Aguarde 30 minutos; consulte solução, compare e remedie em novo commit.
8. Faça review externa quando disponível.
9. Complete a revisão do módulo e a avaliação de transferência.

Fluxo normativo: [assessment-flow.md](./assessments/assessment-flow.md).

## Comandos a partir da raiz do repositório

```bash
npm --prefix treinamentos/system-design/01-level-i-foundations/starter ci
npm --prefix treinamentos/system-design/01-level-i-foundations/starter run verify:starter
npm --prefix treinamentos/system-design/01-level-i-foundations/starter run verify:module-01
npm --prefix treinamentos/system-design/01-level-i-foundations/starter run verify:course
```

Student artifact:

```bash
node treinamentos/system-design/01-level-i-foundations/module-01/labs/validate-artifacts.mjs /path/to/portfolio lesson-01
```

Saída de sucesso obrigatória:

```text
STRUCTURE PASS
Estrutura válida. Correção, coerência, qualidade dos argumentos e domínio do aluno não foram avaliados.
CONTENT REVIEW REQUIRED
ASSESSMENT PENDING
```

Nenhum script emite `MODULE APPROVED`.

## Mapa de avaliações

- Aula 1.1: Explain + Draw.
- Aula 1.2: Explain + Critique + Write.
- Aula 1.3: Draw + Defend + Implement.
- Revisão do módulo: seis dimensões.
- Transfer: novo domínio após 7–14 dias.

Calibração: [rubric-calibration.md](./assessments/rubric-calibration.md). Soluções ficam separadas e só entram depois do commit.

## Autonomia e acessibilidade

- Product Owner solo: siga o [guia da entrevista solo](./solo/README.md), usando CLI ou cartas manuais.
- Diagramas: Mermaid/ASCII/PlantUML ou ferramenta visual aberta; sempre title, legend e textual description.
- Gravação: transcrição ou ata é alternativa equivalente.
- Cor nunca é o único canal de significado.
- Nenhuma ferramenta proprietária é obrigatória.

## Critério de saída

- technical structure/scripts passam;
- lesson assessments atingem ≥3 nas dimensões selecionadas;
- revisão do módulo ≥3 nas seis dimensões;
- transfer assessment concluída;
- revisor externo autorizado e evidência registrada;
- nenhum critical error aberto.

Sem revisão externa, o status máximo é `AUTOAVALIAÇÃO FORMATIVA — APROVAÇÃO FORMAL PENDENTE`.

## Recursos do instrutor

- [Instructor guide](./instructor-guide.md)
- [Pilot package](./pilot/README.md) — protocolo ainda sem dados
- [Quality inventory](./quality-review/inventory.md)
