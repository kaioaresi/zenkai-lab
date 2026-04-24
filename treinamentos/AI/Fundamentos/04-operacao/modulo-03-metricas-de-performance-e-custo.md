# Modulo 03 - Metricas de Performance e Custo

## Contexto

Uma aplicacao com AI pode funcionar e ainda assim ser inviavel em custo, lenta demais ou cara para escalar.

Este modulo existe para ensinar a medir o que realmente importa em producao.

## Conceitos

### Metricas principais

- latencia total
- latencia por etapa
- custo por request
- custo por token
- taxa de erro
- taxa de retry
- throughput
- cache hit rate

### Metricas de qualidade

Em sistemas com LLM, metricas operacionais nao bastam. Quando fizer sentido, tambem medir:

- groundedness
- task success rate
- precision e recall de retrieval
- tool success rate
- taxa de resposta util validada por humano
- regressao de qualidade entre versoes

### Por que medir

Sem metricas, o time:

- nao compara versoes
- nao detecta regressao
- nao justifica custo
- nao escolhe entre alternativas tecnicas com base real

### Leitura correta das metricas

Uma mudanca pode:

- reduzir custo e aumentar latencia
- reduzir latencia e piorar qualidade
- melhorar cache e esconder um problema de contexto
- aumentar throughput e piorar groundedness

## Mapa mental do fluxo

```text
request
  -> contagem de tokens
  -> chamada ao modelo
  -> resposta
  -> agregacao de custo e tempo
  -> comparacao entre versoes
```

## Pratica

### Pratica principal

Compare duas versoes de uma mesma aplicacao e levante:

1. latencia media
2. custo estimado
3. taxa de erro
4. uso de cache
5. pelo menos uma metrica de qualidade

### Pratica com AI

Use a AI para:

- interpretar um conjunto pequeno de metricas
- sugerir quais metricas faltam
- explicar trade-offs entre custo, latencia e qualidade

### Entrega do modulo

Monte uma tabela simples de metricas operacionais e de qualidade com definicao, unidade, forma de coleta e decisao associada.

## Falhas comuns

- medir somente tempo total
- ignorar custo por token
- comparar sistemas sem mesma carga de entrada
- assumir que resultado melhor em um caso significa melhor em producao
- validar sistema so por latencia e custo

## Checklist de dominio

- consigo identificar metricas minimas de operacao
- consigo comparar custo e latencia entre abordagens
- consigo explicar trade-offs de performance
- consigo evitar conclusoes sem base de medicao

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `fundamentos-basicos/how-to-lower-your-llm-costs.pdf`
- `avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`
