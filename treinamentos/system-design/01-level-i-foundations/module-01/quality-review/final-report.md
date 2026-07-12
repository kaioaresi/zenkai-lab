# Relatório final de qualidade — Module 1

## Resumo executivo

O Module 1 preserva sua progressão conceitual e agora possui caminho solo offline, avaliações sem respostas expostas, rubricas calibráveis, avaliação de transferência, setup recuperável e uma fronteira explícita entre automação e julgamento pedagógico. A execução técnica passou. Não existe evidência empírica de turma, retenção ou concordância entre avaliadores.

**Recomendação objetiva:** **pilot-ready**. O módulo não deve ser anunciado como `self-paced ready` nem `certification-ready` até o piloto e a revisão externa produzirem evidência suficiente.

## Problemas corrigidos por prioridade

- **P0:** respostas separadas; Lab 1 solo; estados `STRUCTURE PASS/FAIL`, `CONTENT REVIEW REQUIRED` e `ASSESSMENT PENDING`; proibição de aprovação automática.
- **P1:** matriz de 29 testes, rubricas 0–4, dupla correção, três estados de avaliação, transferência para reserva de salas, duas topologias no Lab 3, auditoria de cálculos e glossário ampliado.
- **P1 setup:** diagnóstico e recuperação, comandos pela raiz, starter isolado, scripts separados.
- **P2:** checklist único, alternativas Markdown/CLI, descrição textual obrigatória, pacote de piloto e navegação lesson→lab→assessment→solution→remediation.

O inventário rastreável permanece em [inventory.md](./inventory.md).

## Arquivos e decisões

Foram alterados os READMEs diretamente ligados ao módulo, setup, glossário, progress, três lessons/labs, templates, assessments, solutions, scripts e package do starter. Foram criados testes, simulador solo, rubricas, transferência, pacote de piloto e estes relatórios. Nenhum Module 2–8 foi editado.

Decisões principais:

1. Node CLI + JSON, não serviço externo, para entrevista solo determinística.
2. Validator estrutural conservador; sem tentativa de atribuir nota semântica.
3. Soluções acessíveis apenas após tentativa/commit por regra pedagógica, não por DRM.
4. Topologia simples é recomendação rastreável, não resposta obrigatória.
5. 9h15 permanece estimativa até dados reais.

## Trade-offs

- O simulador melhora autonomia e teste, mas o dataset local pode ser inspecionado e não impede fraude deliberada.
- Checks mais estritos reduzem templates vazios aceitos, mas não detectam argumento plausível e errado.
- Revisão externa aumenta validade da aprovação, com custo de agenda e treinamento de avaliadores.
- Dupla correção melhora capacidade de medir confiabilidade, com custo adicional de correção.

## Evidência técnica

Consulte [validation-report.md](./validation-report.md). `npm ci`, lint, typecheck, starter tests, Module 1 tests, build, validação estrutural, links, execução isolada e endpoints passaram. Os validators declaram explicitamente seus limites.

## Maturidade antes e depois

| Dimensão | Antes | Depois | Evidência ainda ausente |
|---|---|---|---|
| Autonomia solo | Dependia do guia do instrutor | Fluxo offline testado + alternativa manual | Observação de aluno real |
| Validade da avaliação | Resposta junto ao enunciado | Tentativa/commit/pausa/solução/remediação | Relação com aprendizagem futura |
| Confiabilidade | Rubrica genérica | Âncoras 0–4 e protocolo de dupla correção | Concordância observada |
| Automação | Cobertura estreita e `PASS` ambíguo | 29 testes e estados honestos | Validação semântica, propositalmente humana |
| Retenção/transferência | Ausente | Instrumentos e novo domínio | Resultado 7–14 dias depois |
| Certificação | Exit gate pouco distinguível | Revisão externa e seis dimensões exigidas | Autoridade/processo operados na prática |

## Limitações e riscos restantes

- Nenhuma turma piloto ocorreu; timebox, abandono, clareza e remediação não foram calibrados.
- Nenhuma entrega real foi corrigida por dois avaliadores.
- Autocorreção solo é formativa, nunca aprovação formal.
- Dependências externas complementares podem mudar; a aula não depende delas.
- O material expandido legado ainda contém mais inglês que o caminho obrigatório; isso deve ser observado no piloto antes de uma reescrita ampla.
- O warning de install scripts do npm deve ser revisto caso a política de execução do ambiente mude; não bloqueou build/test.

## Itens que dependem do piloto

- percentual que conclui setup sem ajuda;
- mediana e dispersão por lesson;
- percentual que alcança nota 3 após uma remediação;
- diferença autoavaliação versus avaliação externa;
- concordância e divergências por dimensão;
- retenção, transferência e abandono;
- decisão de manter ou recalibrar 9h15.

## Próximo gate

Executar uma turma piloto pequena com o pacote de coleta, publicar limitações e dados faltantes, ajustar instruções/rubricas e repetir a validação técnica. Só então reavaliar `self-paced ready`; `certification-ready` requer ainda governança de revisores e confiabilidade demonstrada.

