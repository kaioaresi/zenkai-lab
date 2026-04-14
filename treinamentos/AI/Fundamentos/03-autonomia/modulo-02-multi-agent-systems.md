# Modulo 02 - Multi-Agent Systems

## Contexto

Depois de entender agente individual, o proximo passo e estudar quando dividir responsabilidades entre varios agentes faz sentido.

Este modulo existe para tirar multi-agent do campo da moda e colocar no campo de arquitetura com trade-offs claros.

## Conceitos

### O que e um multi-agent system

Um multi-agent system e uma arquitetura em que dois ou mais agentes colaboram, negociam, passam trabalho adiante ou consolidam resultados para cumprir um objetivo comum.

### Quando multi-agent ajuda

- tarefas com especialidades distintas
- problemas que pedem analise paralela
- cenarios com roteamento por dominio
- fluxos com handoff explicito entre papeis

### Quando multi-agent atrapalha

- problema pequeno demais
- gargalo de custo e latencia
- dificil de monitorar e testar
- coordenacao vira complexidade sem ganho real

### Padroes principais

- supervisor
- router
- swarm
- blackboard
- contract-net

### Decisao de arquitetura

Multi-agent nao e a resposta padrao. A pergunta correta e:

- existe ganho real de separacao de responsabilidade?
- existe ganho real de paralelismo?
- existe ganho real de confiabilidade?
- existe governanca suficiente para suportar a complexidade?

## Mapa mental do fluxo

```text
pedido
  -> classificacao
  -> roteamento ou decomposicao
  -> agentes especialistas
  -> consolidacao
  -> verificacao
  -> resposta final
```

## Pratica

### Pratica principal

Escolha um caso real e responda:

1. esse problema pede um agente unico ou varios agentes?
2. qual padrao de coordenacao encaixa melhor?
3. onde estao os riscos de coordenacao?

### Pratica com AI

Use a AI para:

- comparar supervisor, router e swarm no mesmo caso
- tensionar sua decisao com contraexemplos
- identificar o ponto em que a arquitetura fica excessiva
- pedir revisao dos trade-offs, mas registrar a decisao final com justificativa tecnica propria

### Entrega do modulo

Desenhe um sistema multi-agent minimo para um caso concreto, explique por que ele merece existir e cite pelo menos um sinal objetivo de que seria excessivo.

## Falhas comuns

- multiplicar agentes sem necessidade
- criar multi-agent sem criterio de responsabilidade
- nao definir handoff nem ownership
- confundir paralelismo com qualidade

## Checklist de dominio

- consigo explicar o que caracteriza um multi-agent system
- consigo justificar a divisao entre agentes
- consigo reconhecer over-engineering
- consigo associar problemas a padroes de coordenacao

## Referencia do acervo

- `intermediario/building-applications-with-ai-agents.pdf`
- `intermediario/startup-technical-guide-ai-agents-final.pdf`
- `avancado/mastering-multi-agent-systems.pdf`
- `avancado/agentic-architectural-patterns-for-building-multi-agent-systems.pdf`
- `avancado/buildingapplicationswithaiagents-designingandimplementingmultiagentsystems.pdf`
