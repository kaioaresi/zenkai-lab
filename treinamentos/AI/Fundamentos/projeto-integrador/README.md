# Projeto Integrador

> Objetivo: consolidar todas as fases do treinamento em um unico sistema de AI que seja explicavel, avaliavel, operavel e seguro.

## Papel do projeto

O projeto integrador existe para impedir que o aluno termine o treinamento apenas com conhecimento fragmentado por fase.

Aqui, tudo precisa convergir em um artefato unico:

- modelo
- contexto externo
- retrieval
- agentes ou workflow inteligente
- operacao
- seguranca
- avaliacao

## Resultado esperado

Ao final, o aluno deve entregar um sistema que demonstre:

- uso de LLM
- integracao com contexto externo
- pipeline de retrieval
- tool use ou integracao equivalente
- algum nivel de autonomia controlada
- observabilidade e metricas
- guardrails de seguranca
- avaliacao de qualidade reproduzivel

## Matriz Zenkai do projeto

- ETH: justificar arquitetura, metricas, limites e criterios de avaliacao com argumentos verificaveis
- MIT: demonstrar consciencia de custo, latencia, tokens, cache e restricoes de infraestrutura
- CMU: entregar um sistema observavel, testavel, versionado, seguro e manutenivel
- NUS: resolver um problema real com escopo claro, experiencia utilizavel e decisao de produto defensavel

O projeto nao e aprovado por parecer impressionante. Ele e aprovado quando cada escolha importante tem evidencia, trade-off e forma de verificacao.

## Estrutura do projeto

1. [guia-do-projeto.md](./guia-do-projeto.md)
2. [milestones.md](./milestones.md)
3. [rubrica-de-avaliacao.md](./rubrica-de-avaliacao.md)

## Regra principal

O projeto nao pode ser apenas uma demo funcional. Ele precisa provar:

- que resolve um problema delimitado
- que a arquitetura tem justificativa
- que os riscos foram tratados
- que existe criterio de qualidade

## Contrato de dominio

O aluno deve conseguir defender o projeto em quatro perguntas:

1. por que esta arquitetura e adequada para o problema?
2. como o sistema sabe quando esta certo, errado ou incerto?
3. que falhas de seguranca, custo e qualidade foram previstas?
4. que evidencia mostra melhoria sobre um baseline simples?

## Livro base do projeto

Para o projeto integrador, a referencia principal de arquitetura e decisao passa a ser:

- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering.pdf`

Regra complementar:

- quando a arquitetura final depender fortemente de autonomia, usar `building-applications-with-ai-agents.pdf`
- quando depender fortemente de operacao e deploy, usar `llm-engineers-handbook.pdf`
- quando depender fortemente de seguranca, usar os livros especializados da fase `05-seguranca`
- quando depender fortemente de avaliacao de RAG, usar `hands-on-rag-for-production.pdf`

## Como o projeto se ancora no livro base

O projeto deve refletir a progressao editorial do `ai-engineering.pdf`:

- entendimento do problema e da aplicacao
- criterio de avaliacao
- escolhas de prompt, contexto, RAG, agentes ou fine-tuning
- estrategia de dados e adaptacao
- decisoes de inferencia, custo e latencia
- arquitetura final com feedback e manutencao

## Pre-requisitos

- fases `01` a `06` estudadas
- capacidade de argumentar decisao tecnica por escrito
- capacidade de mostrar evidencias de qualidade, nao apenas prints ou narrativa

## Entrega final

A entrega final deve conter:

- descricao do problema
- desenho da arquitetura
- explicacao dos componentes
- casos de teste
- relatorio de avaliacao
- relatorio de operacao
- relatorio de seguranca
- backlog de melhorias futuras

## Observacao pedagogica

O projeto integrador e o ponto em que o curso deixa de ser sequencia de modulos e vira prova de dominio.
