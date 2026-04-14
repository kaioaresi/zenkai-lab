# Modulo 07 - Avaliacao de RAG e Qualidade

## Contexto

Um pipeline de RAG nao esta pronto quando recupera documentos. Ele so fica util quando a equipe consegue provar que o retrieval e a resposta estao corretos o bastante para a tarefa.

## Conceitos

### O que avaliar

- relevancia dos documentos recuperados
- cobertura de citacoes
- fidelidade da resposta ao contexto
- taxa de erro de retrieval
- taxa de erro de geracao
- estabilidade entre consultas parecidas

### Tipos de avaliacao

- offline eval com golden set
- comparacao entre baseline e versao melhorada
- avaliacao humana com rubrica
- avaliacao automatizada com criterios objetivos

### O que nao confundir

- recuperacao boa nao garante resposta boa
- resposta fluida nao garante resposta certa
- judge model nao substitui rubrica bem definida
- metricas operacionais nao medem qualidade de conteudo por si so

## Mapa mental do fluxo

```text
consulta
  -> conjunto de teste
  -> retrieval baseline
  -> retrieval melhorado
  -> comparacao de resultados
  -> score de qualidade
  -> decisao tecnica
```

## Pratica

Monte uma avaliacao minima com:

1. um conjunto pequeno de consultas de teste
2. a resposta esperada ou os documentos esperados para cada consulta
3. uma execucao do baseline
4. uma execucao da versao com reranking, filtro ou outro ajuste
5. uma tabela simples com score, observacao e decisao

Use pelo menos tres criterios:

- relevancia do top-k
- citacao correta
- resposta ancorada na fonte

## Falhas comuns

- avaliar so pela impressao de qualidade
- medir custo e latencia e esquecer fidelidade
- nao separar consulta boa de contexto ruim
- nao manter um conjunto de teste fixo

## Checklist de dominio

- consigo montar um golden set simples
- consigo comparar baseline e versao melhorada com criterio objetivo
- consigo avaliar retrieval sem confundir com estilo de resposta
- consigo decidir se um ajuste melhorou ou piorou o sistema

## Referencia do acervo

- `intermediario/hands-on-rag-for-production.pdf`
- `intermediario/generative-ai-with-langchain-2e-leonid-kuligin.pdf`
- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
