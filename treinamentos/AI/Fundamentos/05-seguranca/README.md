# Fase 5 - Seguranca

> Objetivo: ensinar como projetar sistemas de AI que resistam a abuso, vazamento, manipulacao de contexto e falhas de governanca.

## Perfil da fase

- Formato dominante: `50% teoria / 50% pratica`
- Tipo de pratica: red team, estudo de caso, revisao de arquitetura, simulacao de abuso, desenho de guardrails e politicas de acesso
- Pre-requisito: conclusao das fases anteriores, especialmente integracoes, autonomia e operacao
- Saida esperada: o aluno consegue reconhecer riscos, desenhar mitigacoes e justificar controles de seguranca para uso real

## Matriz Zenkai da fase

- CMU: trust boundaries, controle de acesso, logs, auditoria, incident response e seguranca operacional
- ETH: modelagem de ameacas, invariantes de permissao e separacao entre dado e instrucao
- MIT: custo de defesa, disponibilidade, rate limit e impacto operacional de abuso
- NUS: controles praticos que reduzem risco sem inviabilizar produto

O eixo da fase e tratar LLM como componente dentro de uma superficie de ataque, nao como juiz confiavel da propria seguranca.

## Classificacao dos modulos

| Bloco | Formato |
|------|---------|
| Seguranca em prompt | `50/50` |
| Privacidade de dados | `50/50` |
| Robustez e filtros | `50/50` |
| Auditoria e transparencia | `50/50` |
| Controle de acesso | `50/50` |
| Seguranca em producao | `30/70` |

## Ordem dos modulos

1. [modulo-01-seguranca-em-prompt.md](./modulo-01-seguranca-em-prompt.md)
2. [modulo-02-privacidade-de-dados.md](./modulo-02-privacidade-de-dados.md)
3. [modulo-03-robustez-e-filtros.md](./modulo-03-robustez-e-filtros.md)
4. [modulo-04-auditoria-e-transparencia.md](./modulo-04-auditoria-e-transparencia.md)
5. [modulo-05-controle-de-acesso.md](./modulo-05-controle-de-acesso.md)
6. [modulo-06-seguranca-em-producao.md](./modulo-06-seguranca-em-producao.md)

## Regra de uso

Cada modulo deve ser estudado nesta sequencia:

1. ler o risco e o objetivo do controle
2. mapear a superficie de ataque ou falha
3. responder as perguntas sem consultar material
4. simular abuso, vazamento ou bypass com AI
5. registrar a decisao tecnica final e o que foi mitigado

## Projeto integrador da fase

Ao final desta fase, o aluno deve entregar:

- uma analise de prompt injection com vetor de ataque e mitigacao
- uma proposta de tratamento de dados sensiveis, limites de retencao por classe de dado e telemetria segura
- uma politica simples de filtro de entrada e saida
- um esquema de auditoria com logs, tool calls, trilha de decisao e redaction de conteudo bruto
- uma proposta de controle de acesso e fallback para operacao segura
- um mapa de riscos modernos envolvendo prompt injection indireta, RAG, tool misuse, output handling e consumo abusivo

## Criterio de conclusao da fase

O aluno conclui esta fase quando consegue produzir um threat model simples para um sistema com RAG e tools, com ataques, impacto, mitigacao, teste adversarial e evidencia auditavel.

## Referencias-base do acervo

- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering.pdf` <- livro-base canonico do treinamento
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/llm-security-developers-playbook.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/international-ai-safety-report.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering-system-design-patterns-2025.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`

## Regra desta fase

- usar `ai-engineering.pdf` como ancora para riscos gerais de aplicacoes com AI
- quando o topico for seguranca propriamente dita, considerar que o livro-base nao basta
- para prompt injection, abuso, controle e protecao, usar `llm-security-developers-playbook.pdf`
- para seguranca, governanca e risco sistemico, usar `international-ai-safety-report.pdf`
- para guardrails e padroes aplicados, usar os livros de `ai-engineering-system-design-patterns`

## Como esta fase se ancora no livro base

- `Chapter 5`: prompt engineering e defesa contra uso ruim de contexto
- `Chapter 6`: riscos de RAG e agentes como padroes de sistema
- `Chapter 10`: arquitetura, feedback, manutencao e desenho responsavel de aplicacoes

## Onde o livro base nao basta sozinho

- prompt injection em profundidade
- privacidade, governanca e modelos de risco
- controles de acesso, auditoria e seguranca operacional especializada

## Observacao pedagogica

Seguranca em AI nao deve ser ensinada como checklist solto. O aluno precisa entender superficies de ataque, trust boundaries, abuso de ferramentas, privacidade, auditoria e governanca antes de confiar um sistema a usuarios reais.

Nos modulos mais sensiveis, praticar tambem significa quebrar o sistema de forma controlada e revisar o que falha.
