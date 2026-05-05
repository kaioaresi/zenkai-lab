# Modulo 01 - Fundamentos da Avaliacao

## Contexto

Sistemas com LLM podem parecer bons em testes informais e falhar em producao. Avaliar bem significa separar impressao de evidencias.

## Conceitos

### O que esta sendo avaliado

- qualidade da resposta
- aderencia ao objetivo
- fidelidade ao contexto
- utilidade para a tarefa
- estabilidade entre versoes

### Pergunta central

- o sistema resolve o problema?
- o sistema resolve pelo motivo certo?
- o sistema resolve com custo e confiabilidade aceitaveis?

### Tipos de qualidade

- corretude
- groundedness
- cobertura
- robustez
- consistencia
- custo-beneficio

## Mapa mental do fluxo

```text
problema real
  -> criterio de qualidade
  -> exemplos de teste
  -> execucao da avaliacao
  -> interpretacao do resultado
  -> decisao tecnica
```

## Explicacao expandida

### Zenkai Level Zero

Avaliar LLM nao e perguntar "a resposta parece boa?". Avaliacao e transformar qualidade em evidencias comparaveis. Sem avaliacao, toda melhoria vira opiniao.

O primeiro passo e separar:

- tarefa
- criterio de sucesso
- conjunto de exemplos
- metrica
- processo de revisao
- decisao que sera tomada com o resultado

### Modelo operacional

```text
hipotese de melhoria -> conjunto de teste -> execucao -> julgamento -> analise -> decisao
```

Se a avaliacao nao muda nenhuma decisao, ela e apenas decoracao.

### Tipos de avaliacao

- offline eval: antes de deploy
- online eval: em trafego real
- human eval: julgamento especializado
- automated eval: regra, metricas ou judge model
- regression eval: impede piora em casos conhecidos

### The Lab

Escolha uma feature com LLM e escreva um plano de avaliacao com 10 exemplos, criterio de sucesso, metrica primaria, metrica de seguranca e decisao de go/no-go.

## Pratica

### Pratica principal

Defina, para um caso simples de AI, quais respostas seriam consideradas:

1. corretas
2. uteis
3. parcialmente corretas
4. erradas

### Pratica com AI

Use a AI para:

- refinar criterios
- apontar ambiguidades de avaliacao
- sugerir casos de borda

### Entrega do modulo

Escreva uma definicao curta de qualidade para um caso de uso escolhido e liste como ela seria medida.

## Falhas comuns

- confundir opiniao com metricas
- medir apenas se a resposta "parece boa"
- ignorar a definicao da tarefa
- nao separar qualidade de custo e latencia

## Checklist de dominio

- consigo explicar o que significa qualidade no meu caso de uso
- consigo separar criterio de avaliacao de intuicao
- consigo identificar variaveis que mudam a nota

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `avancado/llm-engineers-handbook.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
