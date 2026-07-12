# Calibração das rubricas — Module 1

Use estes exemplos antes da primeira correção e sempre que dois avaliadores divergirem. Eles calibram evidência, não transformam julgamento em algoritmo.

## Explain

| Nota | Evidência do aluno | Justificativa | Para a nota seguinte | Crítico/remediação |
|---:|---|---|---|---|
| 0 | “Boundary é firewall.” | Conceito prejudicial | Reconhecer responsabilidade | Corrigir conceito e reexplicar |
| 1 | Repete definição do glossário | Não aplica | Dar exemplo próprio | Explicar Alexandria sem leitura |
| 2 | Explica boundary, mas confunde hipótese com fato | Parcial; precisa correção | Classificar evidências independentemente | Refazer com cinco statements |
| 3 | Explica, aplica e responde pergunta sem ajuda | Domínio esperado | Adaptar a constraint inesperada | Praticar variação |
| 4 | Adapta, expõe limite e ensina outra pessoa | Evidência de generalização | — | Registrar exemplar anonimizado |

## Draw

| Nota | Evidência do aluno | Justificativa | Para a nota seguinte | Crítico/remediação |
|---:|---|---|---|---|
| 0 | Dados sensíveis ou desenho contraditório | Prejudicial | Remover risco e refazer | Erro crítico |
| 1 | Caixas sem title/relationships | Não comunica | Nomear responsabilidades/setas | Usar template acessível |
| 2 | Context correto, mas mistura database interno | Fronteira visível com nível misturado | Separar context/container | Redesenhar duas vistas |
| 3 | Vistas separadas, descritas e coerentes | Padrão esperado | Adaptar à audiência/mudança | Peer review sem explicação oral |
| 4 | Redesenha live e detecta inconsistência entre vistas | Comunicação/transferência fortes | — | Registrar rationale |

## Defend

| Nota | Evidência do aluno | Justificativa | Para a nota seguinte | Crítico/remediação |
|---:|---|---|---|---|
| 0 | “Microservices porque sim” | Sem drivers/pré-requisito | Comparar opções simples | Erro crítico se persiste |
| 1 | Escolhe opção por preferência | Sem evidência | Citar requisito e alternativa | Preencher decision matrix |
| 2 | Lista prós/contras, mas não escolhe ou não diz de quê depende | Análise sem decisão | Recomendar e definir condição | Refazer em 3 minutos |
| 3 | Escolhe com drivers, evidence e downside | Defesa suficiente | Definir reversal trigger preciso | Testar scenario change |
| 4 | Atualiza decisão quando contexto muda e explica o delta | Julgamento adaptativo | — | Registrar como anchor |

## Implement

| Nota | Evidência do aluno | Justificativa | Para a nota seguinte | Crítico/remediação |
|---:|---|---|---|---|
| 0 | Evidência fabricada ou credencial commitada | Inaceitável | Remover/rotacionar e repetir | Erro crítico |
| 1 | Arquivos sem execução/instrução | Não reproduzível | Adicionar commands/inputs | Executar clean path |
| 2 | Validator passa, mas outro aluno precisa de ajuda para reproduzir | Estrutura existe; autonomia insuficiente | Corrigir hidden step | Walkthrough limpo |
| 3 | Artefatos versionados e reproduzíveis; `STRUCTURE PASS` | Implementação esperada | Adicionar checks/traceability | Review técnico |
| 4 | Checks robustos, failure evidence e excelente recovery | Excede autonomia esperada | — | Reutilizar como exemplo |

## Critique

| Nota | Evidência do aluno | Justificativa | Para a nota seguinte | Crítico/remediação |
|---:|---|---|---|---|
| 0 | Nega riscos evidentes | Julgamento prejudicial | Nomear um limite real | Revisão orientada |
| 1 | “Pode não escalar” | Genérico | Ligar risco a driver/impacto | Usar risk template |
| 2 | Encontra três gaps, mas não prioriza nem propõe evidência | Crítica válida, pouco acionável | Priorizar e definir validação | Ordenar por impact/uncertainty |
| 3 | Prioriza riscos e propõe experimentos/owners | Critique esperado | Comparar custo da validação | Adicionar stopping rule |
| 4 | Identifica viés próprio e muda decisão com nova evidência | Metacognição forte | — | Registrar caso |

## Write

| Nota | Evidência do aluno | Justificativa | Para a nota seguinte | Crítico/remediação |
|---:|---|---|---|---|
| 0 | Ausente, plágio ou contraditório/perigoso | Inaceitável | Produzir tentativa própria | Erro crítico |
| 1 | Lista de tecnologias | Não documenta decisão | Adicionar context/drivers | Usar template |
| 2 | Brief completo, mas diagram e requirement divergem | Conteúdo parcial sem consistência | Resolver traceability | Cross-check artifacts |
| 3 | Documento conciso, coerente e review-ready | Padrão esperado | Melhorar síntese/revisit triggers | Revisão editorial |
| 4 | Permite decisão independente e antecipa objeções sem excesso | Alta maturidade | — | Exemplar anonimizado |

## Casos limítrofes 2 ↔ 3

### Borderline A — Implement

O validator passa, comandos existem, mas falham quando executados da raiz porque o aluno omitiu o diretório inicial. Nota **2**, não 3: estrutura não é reprodução autônoma. Para 3, documentar starting directory e demonstrar clean run.

### Borderline B — Defend

O aluno compara duas topologias e recomenda uma aplicação única, mas não liga a decisão ao prazo/equipe nem define quando revisitar. Nota **2**. Para 3, ligar drivers e registrar trigger observável.

### Borderline C — Draw

O desenho está correto visualmente, mas não tem descrição textual. Nota **2** por acessibilidade incompleta. Para 3, adicionar descrição que preserve significado sem depender da renderização.

## Dupla correção no piloto

1. Sortear ao menos 20% das entregas ou no mínimo cinco, o que for maior.
2. Dois avaliadores corrigem independentemente sem ver a nota do outro.
3. Registrar nota por dimensão e justificativa em `pilot/evaluator-ratings.csv`.
4. Calcular diferença absoluta por dimensão e percentual de notas idênticas/adjacentes.
5. Divergência ≥2 pontos exige reunião de adjudicação e registro do anchor usado.
6. Não alterar a nota original silenciosamente; guardar A, B e adjudicada.
7. A concordância observada é **inexistente antes do piloto**. Não inferir reliability a partir desta rubrica.

## Remediação

Toda remediação referencia a tentativa original, a lacuna, a atividade corretiva, o novo commit e a nova correção. Não apagar evidência de progresso.
