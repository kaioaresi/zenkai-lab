# Inventário de qualidade — Module 1

**Data da auditoria:** 2026-07-12  
**Estado:** inventário produzido antes das correções desta revisão.  
**Escopo:** Module 1, setup, diagnóstico, glossário, progresso e scripts diretamente necessários.

| ID | Problema | Evidência | Impacto | Prioridade | Arquivos afetados | Correção proposta | Critério de aceitação |
|---|---|---|---|---|---|---|---|
| Q-01 | Assessments revelam respostas | Os quatro arquivos contêm `Resposta-modelo` ou `Model response` | Contamina tentativa e invalida avaliação | P0 | `assessments/*.md` | Mover respostas para `solutions/assessment-*.md`; documentar attempt→commit→solution→remediation | Busca/teste encontra zero respostas equivalentes em `assessments/` |
| Q-02 | Lab 1 solo depende do instructor guide | `lab-01.md` manda o Product Owner usar fact sheet restrita | Aluno solo não consegue entrevistar sem revelar material do instrutor | P0 | `labs/lab-01.md`, `instructor-guide.md` | Criar simulador CLI determinístico e cards manuais acessíveis | Testes positivos/negativos; log de perguntas; unknown; undiscovered facts após entrega |
| Q-03 | Validator confunde estrutura com aprendizagem | Saída atual `PASS`; lessons dizem “corrija até PASS” | Falsa certificação e feedback epistemicamente incorreto | P0 | validators, lessons, labs, README, progress | Estados `STRUCTURE PASS/FAIL`, `CONTENT REVIEW REQUIRED`, `ASSESSMENT PENDING`; proibir `MODULE APPROVED` | Nenhum validator emite aprovação pedagógica; mensagem de limite explícita |
| Q-04 | Cobertura automática mínima | Dois testes cobrem somente Lesson 1 positiva e brief incompleto | Templates/placeholder/semântica estrutural básica passam indevidamente | P1 | `validate-artifacts.mjs`, tests | Testar 3 lessons e matriz mínima exigida | Casos positivos + todos os negativos solicitados passam |
| Q-05 | Template pode ser aceito sem preenchimento | Validator procura headings/tokens que já existem no template | Aluno obtém sucesso sem produzir artefato | P0/P1 | templates, validator | Detectar seção vazia, placeholder, texto instrucional e contagem mínima | Templates originais falham para cada lesson |
| Q-06 | Rubricas pouco confiáveis | Tabelas resumem 0–4 sem exemplos/evidência/next score | Baixa consistência entre avaliadores | P1 | assessments, instructor guide | Manual calibrado para seis dimensões, casos 0–4 e fronteiras 2/3 | Dois casos limítrofes; protocolo de dupla correção e divergência |
| Q-07 | Autoavaliação parece próxima de aprovação | Solo path permite score próprio e exit gate não distingue status | Risco de autocertificação | P1 | assessments, README, progress | Três estados: formativa, review externa, formal | Evidência requerida e limitações declaradas em cada estado |
| Q-08 | Sem retenção/transferência | Tudo usa Alexandria Appointments | Pode medir memorização do cenário, não método | P1 | assessments | Avaliação posterior de reserva de salas | Produz boundary, requisitos, estimates e diagrams em novo domínio |
| Q-09 | Lab 3 prescreve topologia | “Must contain responsive web client, application and relational store” | Arquitetura vira resposta memorizada | P1 | lesson/lab/assessment/solution 3 | Tratar como referência/restrição alternativa; comparar ao menos duas topologias | Trace requirement→alternative→decision; alternativas coerentes aceitas |
| Q-10 | Fórmulas não têm contrato completo consistente | Lessons/solutions mostram números, mas template CSV omite concurrency/bandwidth/rounding | Divergência e revisão difícil | P1 | Lesson/Lab/Template/Solution 3 | Criar memo/tabela canônicos com input, unidade, fórmula, resultado, rounding, interpretation, limitation, decision support | Cálculos auditados e iguais em todos os artefatos |
| Q-11 | Idioma/vocabulário inconsistente | Mistura `actor`, `boundary`, `owner`, `Must`, `reviewer`, português | Carga extrínseca para iniciante | P1 | lessons/labs/assessments/glossary | Primeira ocorrência PT + *EN*; termo principal consistente | Glossário com definição, exemplo, contraexemplo e primeira lesson |
| Q-12 | Setup e recovery incompletos | Depende de `jq`; comandos partem de diretórios diferentes; Compose v2 ausente no host validado | Falhas de onboarding sem diagnóstico | P1 | setup, starter README/scripts | Matriz command/output/exit/recovery/evidence; curl sem jq; raiz do repo | Caminhos native/no-network/daemon/compose/port/lock/health documentados |
| Q-13 | Scripts do starter acoplados ao curso | `verify` chama `../module-01`; cópia isolada falha | Starter não é autônomo | P1 | `package.json`, starter README/scripts | Separar `verify:starter`, `verify:module-01`, `verify:course` | `verify:starter` funciona com starter isolado; dependências documentadas |
| Q-14 | Acessibilidade/navegação não totalmente operacional | Exige gravação sem alternativa uniforme; múltiplos checklists; commands sem starting dir | Aluno solo pode perder a fonte oficial | P2 | lessons/labs/README/progress | Ata equivalente, Markdown/Mermaid, progress como única fonte | Links válidos; cada lesson aponta entradas→artefatos→structure→assessment→remediation |
| Q-15 | Sem evidência empírica/pacote piloto | 9h15 é estimativa; não há forms nem protocolo de retenção/inter-rater | Não é possível calibrar maturidade | P1 | novo `pilot/`, validation docs | Templates, hypotheses e maturity gates “a validar” | Nenhuma afirmação de piloto executado; dados ausentes marcados |
| Q-16 | Status de maturidade superestimado | README diz “pilot implementation complete/validated” | Pode ser interpretado como pilot-ready empiricamente | P0/P1 | root/module README, reports | Separar technical validation de pilot evidence | Status final usa categoria com justificativa e limitações |
| Q-17 | Checks de conteúdo podem ser enganados | Tokens em comments/instructions contam; CSV não é realmente analisado | Falso `STRUCTURE PASS` | P1 | validator | Remover comments, parsear headings/tables/CSV e validar células | Negative fixtures cobrem comment-only e instructional text |
| Q-18 | Preparação de certificação incompleta | Module review sem calibrations/transfer/retention | Aprovação não confiável | P1 | assessments/solutions/instructor guide | Integrar rubrics, transfer e external review status | Formal approval exige review externa registrada; não autocertifica |

## Ordem de correção

1. Q-01, Q-02, Q-03, Q-05 e Q-16.
2. Q-04, Q-06–Q-10, Q-13, Q-15 e Q-18.
3. Q-11, Q-12 e Q-14.
4. Validação integrada e relatório final.

## Fronteira da automação

Automação pode verificar presença, preenchimento mínimo, formato, contagens, unidades declaradas, caminhos e consistência sintática. Não pode concluir se a fronteira é apropriada, se a recomendação é convincente, se o diagrama comunica bem, se a crítica demonstra maturidade ou se o aluno explica/defende oralmente. Esses pontos exigem revisão semântica e, para aprovação formal, avaliação externa registrada.
