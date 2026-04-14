# Modulo 04 - Deploy de Modelos

## Contexto

Nem toda aplicacao com AI deve rodar do mesmo jeito. Em alguns casos faz sentido consumir uma API externa. Em outros, um modelo self-hosted e necessario por custo, controle ou privacidade.

Este modulo existe para comparar as estrategias de deploy de forma pragmatica.

## Conceitos

### Opcoes de deploy

- API externa
- modelo self-hosted
- modelo em ambiente gerenciado
- arquitetura hibrida

### Criterios de escolha

- custo
- latencia
- privacidade
- controle sobre versao
- dependencia de fornecedor
- facilidade de operacao

### Erros de decisao comuns

- escolher self-hosted apenas por aparencia tecnica
- escolher API sem medir custo em escala
- ignorar restricoes de compliance e dados
- subestimar custo de operacao do self-hosted

## Mapa mental do fluxo

```text
caso de uso
  -> requisitos de negocio
  -> requisitos operacionais
  -> escolha de deploy
  -> validacao de desempenho
  -> revisao de custo e risco
```

## Pratica

### Pratica principal

Compare dois cenarios reais:

1. deploy via API
2. deploy self-hosted

Para cada um, registre:

- custo estimado
- tempo de resposta
- risco operacional
- ganho de controle

### Pratica com AI

Use a AI para:

- revisar sua justificativa de escolha
- levantar riscos esquecidos
- simular perguntas de arquitetura sobre a decisao

### Entrega do modulo

Escreva uma recomendacao de deploy para um caso de uso especifico com justificativa tecnica.

## Falhas comuns

- tratar deploy como decisao puramente tecnica
- esquecer custo de operacao continuo
- ignorar restricoes de dados
- escolher arquitetura antes de definir o problema

## Checklist de dominio

- consigo comparar API externa e self-hosted
- consigo justificar escolha com criterios claros
- consigo explicar o impacto de privacidade e custo
- consigo reconhecer quando a decisao e hibrida

## Referencia do acervo

- `avancado/llm-engineers-handbook.pdf`
- `avancado/generative-ai-on-aws.pdf`
- `avancado/ai-engineering-system-design-patterns-for-applied-ai.pdf`
