# Modulo 01 - Agents: Visao Geral

## Contexto

Antes de falar em multi-agent systems ou orquestracao, o aluno precisa separar agente de chatbot, assistente, pipeline e automacao tradicional.

Este modulo existe para criar uma definicao tecnica util de agente, sem exagero de autonomia nem simplificacao demais.

## Conceitos

### O que e um agente

Um agente e um sistema que:

- percebe informacao do ambiente
- decide proximo passo com base em objetivo e contexto
- age por meio de ferramentas, chamadas de API ou outras saidas observaveis
- ajusta a proxima acao com base no retorno da execucao

### O que um agente nao e

- nao e apenas um prompt bonito
- nao e um chatbot com outro nome
- nao e uma automacao estatica de passos fixos
- nao e inteligencia autonoma irrestrita

### Quando faz sentido usar agente

Use agente quando:

- a tarefa exige escolha dinamica de ferramentas
- o problema nao cabe bem em fluxo 100% deterministico
- ha variacao real de contexto entre execucoes
- a saida precisa depender de observacao anterior

Nao use agente quando:

- uma regra simples resolve
- um script linear e suficiente
- a variacao do problema e baixa
- o custo de autonomia supera o beneficio

### Elementos basicos

- objetivo
- estado
- ferramentas
- politica de decisao
- criterio de parada
- observacao

## Mapa mental do fluxo

```text
objetivo
  -> contexto
  -> decisao
  -> ferramenta
  -> observacao
  -> nova decisao
  -> conclusao
```

## Pratica

### Pratica principal

Responda sem consultar:

1. O que muda entre um fluxo automatizado e um agente?
2. Qual e o risco de chamar qualquer sistema com LLM de agente?
3. Que tipo de problema realmente exige decisao em tempo de execucao?

### Pratica com AI

Use a AI para:

- comparar agente, workflow e assistente em exemplos concretos
- testar contraexemplos de tarefas que nao precisam de agente
- revisar sua propria definicao de agente ate ficar curta e precisa
- pedir uma critica da sua decisao, mas fechar a resposta com um contraexemplo ou criterio objetivo

### Entrega do modulo

Escreva uma definicao propria de agente em no maximo 5 linhas, um exemplo valido de uso e um contraexemplo em que agente nao faz sentido.

## Falhas comuns

- confundir autonomia com imprevisibilidade
- achar que agente e sinonimo de ferramenta
- usar LLM onde um fluxo simples basta
- ignorar criterio de parada e custo de loop

## Checklist de dominio

- consigo distinguir agente de chatbot e de pipeline
- consigo explicar quando um agente e justificavel
- consigo listar os componentes minimos de um agente
- consigo apontar quando nao usar agente

## Referencia do acervo

- `fundamentos-basicos/ai-agents.pdf`
- `fundamentos-basicos/ai-agents-in-20-terms.pdf`
- `intermediario/building-applications-with-ai-agents.pdf`
