# Fase 6 - Avaliacao de Sistemas LLM

> Objetivo: ensinar a medir qualidade de sistemas com LLM de forma reproduzivel, comparavel e util para decisao tecnica.

## Perfil da fase

- Formato dominante: `50% teoria / 50% pratica`
- Tipo de pratica: construcao de golden sets, execucao de testes offline, experimentos online, avaliacao humana e analise de falhas
- Pre-requisito: Fases 1 a 5 concluidas
- Saida esperada: o aluno consegue provar se um sistema de AI funciona bem, onde falha e como acompanhar regressao de qualidade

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

## Referencias-base do acervo

- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/llm-engineers-handbook.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/hands-on-rag-for-production.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/fundamentos-basicos/how-to-lower-your-llm-costs.pdf`

## Observacao pedagogica

Esta fase existe para corrigir a maior lacuna do treinamento: sem avaliacao, construcao e operacao viram opiniao. A pratica aqui deve sempre resultar em criterio verificavel, nao em impressao subjetiva.
