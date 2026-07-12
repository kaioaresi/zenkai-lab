# Lesson 1.2 — Requisitos, atributos de qualidade e restrições

**Trilha:** Obrigatório  
**Carga:** estudo 50m · prática 30m · exercício 35m · avaliação 40m · capstone 20m · **total 2h55**

## 1. Contexto do problema

“Rápido”, “sempre disponível”, “seguro” e “barato” parecem objetivos, mas não podem ser testados. Sem operação, ambiente, resposta e medida, arquiteturas incompatíveis declaram atender ao mesmo requisito.

## 2. Objetivos observáveis

- Diferenciar requisito funcional, invariante, atributo de qualidade (*quality attribute*), restrição e decisão.
- Escrever cenários mensuráveis.
- Priorizar exatamente três drivers Must.
- Expor conflitos entre qualidades.

## 3. Pré-requisitos

Brief e contexto da Lesson 1.1 aprovados. Sem boundary, qualidade não tem artifact nem actor definidos.

## 4. Vocabulário essencial

| Termo | Uso |
|---|---|
| Requisito funcional (*functional requirement*) | Comportamento observável. |
| Invariante (*invariant*) | Condição sempre verdadeira em estado válido. |
| Atributo de qualidade (*quality attribute*) | Como o comportamento deve ocorrer. |
| Critério de aceitação (*acceptance criterion*) | Procedimento/evidência de verificação. |
| Driver arquitetural (*architecture driver*) | Requisito/restrição que altera estrutura. |
| Percentil (*percentile*) | Posição na distribuição, como p95. |

## 5. Explicação progressiva dos conceitos

Funcional: “dado slot livre, paciente autenticado recebe confirmação ou conflito acionável”. Invariante: “um profissional não possui agendamentos confirmados sobrepostos”.

Um quality scenario contém **source, stimulus, environment, artifact, response, measure**:

> No pico de lançamento, quando paciente busca sete dias, 95% das requests válidas retornam em até 500 ms e menos de 1% falham por erro da aplicação.

O valor é **proposto** até existir evidência/aceite. Acceptance criterion descreve workload, duração, métrica e limiar. Constraint remove opções (“o piloto sai em oito semanas”); decision escolhe entre opções (“usar SQLite”).

Priorize Must/Should/Could/Won't now. Se tudo é Must, nada foi priorizado. Drivers do piloto: correção de reserva, autorização por recurso e resposta definitiva dentro da meta acordada. Latência, disponibilidade, custo, segurança e manutenção conflitam; declare o que vence e quem aceita.

## 6. Modelo mental

Requisitos são instrumentos de medição: funcionalidades dizem quais salas existem; invariantes definem segurança; quality scenarios descrevem teste de carga/tolerância; constraints definem terreno e orçamento.

## 7. Exemplo resolvido

`QA-02 Correctness`: quando duas requests válidas competem pelo mesmo slot, exatamente uma reserva confirmada é persistida e a outra recebe conflict. Prioridade Must porque o dano primário é double booking. Evidência futura: teste concorrente automatizado.

## 8. Diagrama explicado

```mermaid
flowchart TD
  G[Outcome: reduzir conflitos e confirmação]
  G --> F[Functional]
  G --> Q[Quality]
  G --> C[Constraints]
  F --> F1[Buscar e reservar]
  Q --> Q1[Sem sobreposição]
  Q --> Q2[p95 de busca]
  Q --> Q3[Autorização por recurso]
  C --> C1[Equipe pequena]
  C --> C2[8 semanas]
```

**Descrição:** drivers descendem do outcome. Tecnologias não aparecem como filhos do objetivo; serão decisões posteriores.

## 9. Alternativas

1. Máximo absoluto para toda request.
2. Percentis sob workload definido.
3. Melhoria relativa sobre baseline.

## 10. Trade-offs

| Opção | Vantagem | Limitação |
|---|---|---|
| Máximo absoluto | Pass/fail simples | Caudas tornam promessa frágil/cara |
| Percentis | Representa distribuição | Requer workload e instrumentação |
| Baseline relativo | Usa realidade observada | Pode melhorar e continuar inadequado |

**Recomendação:** percentis + workload e baseline futuro. Depende de medição representativa; antes disso, target permanece proposto.

## 11. Erros comuns

- Adjetivo sem medida.
- Média como experiência de cauda.
- Availability sem operação/janela.
- Technology choice como requirement.
- Todos os itens Must.
- Número copiado de Big Tech sem business impact local.

## 12. Prática guiada passo a passo

1. Abra [Lab 2](./labs/lab-02.md).
2. Escreva cinco requisitos e duas invariantes.
3. Reescreva cinco qualidades vagas.
4. Marque target proposto/validado.
5. Escolha três Must e documente conflitos.
6. Preencha [quality-template.md](./templates/quality-template.md).
7. Execute o validator.

## 13. Exercício independente

O orçamento cai pela metade, mas autorização e correção permanecem. Repriorize; nomeie o item que absorve o corte e justifique por que segurança não foi enfraquecida.

## 14. Comandos necessários

```bash
mkdir -p portfolio/module-01
cp treinamentos/system-design/01-level-i-foundations/module-01/templates/quality-template.md portfolio/module-01/quality-requirements.md
node treinamentos/system-design/01-level-i-foundations/module-01/labs/validate-artifacts.mjs portfolio/module-01 lesson-02
```

## 15. Resultado esperado

Catálogo identificado e rastreável, duas invariantes, cinco cenários completos, três Musts e driver tree com conflitos.

## 16. Critérios de sucesso

- Musts não contêm “rápido/seguro/disponível” sem contexto.
- Proposed targets têm owner/método de validação.
- Acceptance procedure poderia ser automatizado depois.
- Validador conclui com `STRUCTURE PASS` e código 0; conteúdo permanece `CONTENT REVIEW REQUIRED`.
- Avaliação permanece `ASSESSMENT PENDING` até revisão da rubrica.

## 17. Autoavaliação

- [ ] Sei por que SQLite é decision e não requirement.
- [ ] Sei transformar “available” em cenário.
- [ ] Consigo explicar p95 sem confundir com average.
- [ ] Nomeei duas qualidades conflitantes.

## 18. Solução comentada

Consulte [lab-02-solution.md](./solutions/lab-02-solution.md) após tentar. Avaliação: [Assessment 1.2](./assessments/assessment-02.md), **Explain + Critique + Write**.

O check automático verifica contagens/formatos; não avalia a qualidade do cenário. Siga [assessment-flow.md](./assessments/assessment-flow.md).

## 19. Próxima etapa

Agora “good enough” é verificável. A Lesson 1.3 estima a escala e escolhe diagramas para comunicar o design.

## 20. Referências complementares

- [ISO/IEC 25010:2023](https://www.iso.org/standard/78176.html)
- [arc42 Quality Requirements](https://docs.arc42.org/section-10/)
- [expanded-lesson-02.md](./solutions/expanded-lesson-02.md)
