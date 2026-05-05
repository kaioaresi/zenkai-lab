# Fase 6 - Avaliacao de Sistemas LLM

> Objetivo: ensinar a medir qualidade de sistemas com LLM de forma reproduzivel, comparavel e util para decisao tecnica.

## Perfil da fase

- Formato dominante: `50% teoria / 50% pratica`
- Tipo de pratica: construcao de golden sets, execucao de testes offline, experimentos online, avaliacao humana e analise de falhas
- Pre-requisito: Fases 1 a 5 concluidas
- Saida esperada: o aluno consegue provar se um sistema de AI funciona bem, onde falha e como acompanhar regressao de qualidade

## Matriz Zenkai da fase

- ETH: definicao de metricas, rubricas, amostragem, comparabilidade e validade de julgamento
- CMU: regressao, pipelines de avaliacao, CI de qualidade e manutencao de golden sets
- MIT: custo de avaliacao, latencia de experimentos e trade-off entre avaliacao automatica e humana
- NUS: avaliacao como mecanismo de decisao de produto, rollout e melhoria continua

O eixo da fase e transformar opiniao em evidencia: toda melhoria precisa de baseline, criterio e comparacao.

## Ordem dos modulos

1. [modulo-01-fundamentos-da-avaliacao.md](./modulo-01-fundamentos-da-avaliacao.md)
2. [modulo-02-golden-sets-e-rubricas.md](./modulo-02-golden-sets-e-rubricas.md)
3. [modulo-03-offline-eval-e-regressao.md](./modulo-03-offline-eval-e-regressao.md)
4. [modulo-04-online-eval-e-experimentos.md](./modulo-04-online-eval-e-experimentos.md)
5. [modulo-05-avaliacao-humana-e-judge-models.md](./modulo-05-avaliacao-humana-e-judge-models.md)
6. [modulo-06-groundedness-retrieval-e-task-success.md](./modulo-06-groundedness-retrieval-e-task-success.md)

## Regra de uso

Cada modulo deve ser estudado nesta sequencia:

1. entender o criterio de qualidade do sistema
2. definir o que sera medido e com qual unidade
3. construir uma base de teste pequena e confiavel
4. executar a avaliacao com casos reais e casos adversariais
5. registrar conclusao, limite e proxima melhoria

## Projeto integrador da fase

Ao final desta fase, o aluno deve entregar:

- um golden set com casos tipicos, borda e falha conhecida
- um script ou processo de offline eval com metricas de regressao
- uma proposta de online eval com experimento controlado
- uma rubrica de avaliacao humana
- um relatorio de groundedness, task success e retrieval quality
- uma analise de limites de judge models

## Criterio de conclusao da fase

O aluno conclui esta fase quando consegue montar um plano de avaliacao que decide go/no-go para uma mudanca real, separando retrieval, geracao, groundedness, seguranca e sucesso da tarefa.

## Referencias-base do acervo

- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering.pdf` <- livro-base canonico do treinamento
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/llm-engineers-handbook.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/hands-on-rag-for-production.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/fundamentos-basicos/how-to-lower-your-llm-costs.pdf`

## Regra desta fase

- usar `ai-engineering.pdf` como leitura principal para metodologia de avaliacao
- quando o topico for avaliacao de sistemas em producao, usar `llm-engineers-handbook.pdf`
- quando o foco for groundedness, retrieval quality e RAG eval, usar `hands-on-rag-for-production.pdf`
- quando o sistema envolver workflows com MCP e agentes conectados, usar `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`

## Como esta fase se ancora no livro base

- `Chapter 3`: metodologia de avaliacao, metricas e limites de medir foundation models
- `Chapter 4`: construcao de pipeline de avaliacao confiavel
- `Chapter 10`: feedback do usuario e manutencao de qualidade no sistema

## Onde o livro base nao basta sozinho

- avaliacao de RAG com groundedness e retrieval quality em profundidade
- rotinas de avaliacao em producao com stack operacional
- workflows avaliativos para MCP e agentes conectados

## Observacao pedagogica

Esta fase existe para corrigir a maior lacuna do treinamento: sem avaliacao, construcao e operacao viram opiniao. A pratica aqui deve sempre resultar em criterio verificavel, nao em impressao subjetiva.
