# Alexandria Academy — System Design

Trilha progressiva para formar engenheiros capazes de compreender, desenhar, implementar, explicar, criticar e defender sistemas distribuídos em larga escala.

> Estado atual: Fundação executável e Module 1 tecnicamente verificáveis; nenhum piloto foi executado e a aprovação pedagógica depende de evidência externa. Modules 2–8 permanecem apenas especificados. Levels II–IV continuam como roadmaps.

## Princípios

- Entendimento antes de memorização.
- Raciocínio e trade-offs antes de receitas.
- Prática e validação em todas as etapas.
- Nenhum conceito avançado antes dos seus pré-requisitos.
- Cada nível reutiliza e aprofunda o conhecimento dos níveis anteriores.

## Jornada

```text
Level I                  Level II                 Level III                 Level IV
Foundations ──────────▶ Practitioner ──────────▶ Professional ──────────▶ Expert
entender sistemas       construir distribuídos  projetar para produção    decidir como Staff+
```

| Nível | Objetivo | Capstone | Certificação |
|---|---|---|---|
| [Level I](./01-level-i-foundations/) | Entender e projetar sistemas web pequenos e médios | Alexandria Appointments | Certified System Design Foundations |
| [Level II](./02-level-ii-practitioner/) | Construir sistemas distribuídos | Pequena arquitetura distribuída | Distributed Systems Practitioner |
| [Level III](./03-level-iii-professional/) | Projetar arquiteturas de produção | Plataforma escalável production-grade | Professional System Architect |
| [Level IV](./04-level-iv-expert/) | Decidir e liderar como Staff Engineer | Arquitetura em escala empresarial | Expert Systems Architect |

Ao concluir os quatro níveis, o estudante poderá obter a certificação **Golden System Design Master Architect**.

## Estrutura obrigatória de uma aula executável

Toda aula implementada seguirá a sequência autônoma:

1. Contexto do problema
2. Objetivos observáveis
3. Pré-requisitos
4. Vocabulário essencial
5. Explicação progressiva
6. Modelo mental
7. Exemplo resolvido
8. Diagrama explicado
9. Alternativas
10. Trade-offs
11. Erros comuns
12. Prática guiada
13. Exercício independente
14. Comandos necessários
15. Resultado esperado
16. Critérios de sucesso
17. Autoavaliação
18. Solução comentada
19. Próxima etapa
20. Referências complementares

## Validação Aramenteio

Cada aula avalia somente duas ou três dimensões entre **Explain, Draw, Defend, Implement, Critique e Write**. A revisão do módulo reúne as seis dimensões. Isso preserva rigor sem exigir seis entregas completas a cada aula.

## Architecture Review Board

Ao final de cada módulo, uma banca simulada formada por Google, Amazon, Netflix, Uber, Stripe e Cloudflare revisará correção técnica, lacunas, excessos, sequência, trade-offs e preparo para entrevistas e produção. A consolidação do moderador da Alexandria Academy será registrada em [Dialogo entre agents.md](./Dialogo%20entre%20agents.md).

## Convenção para expansão futura

Quando um módulo for criado, sua pasta deverá conter apenas os artefatos necessários:

```text
module-NN/
├── README.md              # índice e objetivos do módulo
├── lesson-NN.md           # aulas no template autônomo
├── labs/                  # implementações práticas
├── assessments/           # avaliações e module review
├── solutions/             # soluções comentadas
└── templates/             # starters dos artefatos
```

## Regra de progressão

O estudante avança somente após concluir o capstone do nível e demonstrar domínio nos Aramenteios anteriores. A estrutura ainda não representa conteúdo concluído nem certificações concedidas.
