# Modulo 06 - Retrievers Customizados

## Contexto

Retrievers genericos funcionam ate o momento em que o dominio exige criterio proprio.

Este modulo ensina a sair da busca padrao e adicionar regras mais inteligentes de recuperacao.

## Conceitos

### O que e um retriever

E o componente responsavel por selecionar quais informacoes devem ir para o contexto do modelo.

### Quando customizar

Vale customizar quando o dominio pede:

- filtros por tipo de documento
- metadados
- prioridade por recencia
- priorizacao por papel ou usuario
- re-ranking
- busca hibrida entre lexical e semantica
- deduplicacao
- versionamento do corpus

### O objetivo

Um bom retriever nao busca "mais". Ele busca "melhor" para a tarefa.

### Recuperacao madura

Recuperacao madura nao depende so de similaridade vetorial. Ela combina criterio de dominio com sinais de qualidade como:

- hybrid retrieval para cobrir termos exatos e semantica
- reranking para ordenar melhor os candidatos
- freshness para preferir conteudo recente quando isso importa
- versionamento para evitar responder com corpus antigo
- deduplicacao para reduzir ruido e contexto desperdicado
- citacoes para rastrear a origem
- faithfulness para manter a resposta ancorada na fonte recuperada

## Mapa mental do fluxo

```text
consulta
  -> filtros de dominio
  -> busca inicial
  -> re-ranking ou heuristica
  -> selecao final
  -> contexto para o LLM
```

## Pratica

Implemente duas versoes de retrieval:

1. baseline simples
2. retriever customizado com filtros ou re-ranking

Compare:

- relevancia das fontes
- ruido recuperado
- estabilidade da resposta
- custo do pipeline
- cobertura de citacoes
- taxa de duplicacao
- frescor do corpus

Depois registre se o ganho veio de busca hibrida, reranking, metadados ou ajuste de recencia.

## Falhas comuns

- confundir customizacao com complexidade gratuita
- usar embedding como unica fonte de verdade
- esquecer metadados do dominio
- tentar compensar dado ruim com ranking sofisticado
- manter corpus sem versionamento
- misturar documentos antigos e novos sem criterio
- recuperar fontes repetidas sem deduplicacao

## Checklist de dominio

- consigo explicar por que um retriever generico pode falhar
- consigo propor criterio de selecao para um dominio
- consigo comparar baseline e retriever customizado
- consigo justificar hybrid retrieval, reranking ou freshness quando fizerem sentido
- consigo justificar o custo extra da customizacao

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
