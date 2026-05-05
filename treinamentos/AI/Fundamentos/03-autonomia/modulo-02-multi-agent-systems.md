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

### Padroes principais de coordenacao

- **supervisor**: um agente orquestra e delega para subagentes especializados. O supervisor conhece o objetivo global; os subagentes nao precisam.

- **router**: classifica a tarefa e encaminha para o agente mais adequado. Sem retorno ao router apos a execucao — handoff unico.

- **swarm**: agentes descentralizados passam controle entre si com base no contexto. Sem supervisor central. Cada agente pode transferir para outro ao detectar que a tarefa saiu do seu escopo.

- **blackboard**: agentes leem e escrevem em um espaco de conhecimento compartilhado. Cada agente age quando ve informacao relevante para ele. Nao ha mensagens diretas entre agentes.

- **contract-net**: agente gerenciador anuncia uma tarefa; agentes candidatos fazem "propostas" (declarando capacidade e disponibilidade); o gerenciador escolhe o melhor candidato e atribui a tarefa. Inspirado em contratos de mercado. Util quando agentes tem capacidades heterogeneas e a atribuicao precisa ser dinamica.
  - Referencia: https://dl.acm.org/doi/10.1145/1236.1257

Escolha de padrao:

- problema hierarquico e bem definido → supervisor
- roteamento por especialidade → router
- colaboracao fluida sem hierarquia → swarm
- conhecimento compartilhado e leitura ativa → blackboard
- capacidades heterogeneas e atribuicao dinamica → contract-net

### Decisao de arquitetura

Multi-agent nao e a resposta padrao. A pergunta correta e:

- existe ganho real de separacao de responsabilidade?
- existe ganho real de paralelismo?
- existe ganho real de confiabilidade?
- existe governanca suficiente para suportar a complexidade?

## Mapa mental do fluxo

```mermaid
flowchart TD
    A[pedido] --> B[classificacao]
    B --> C[roteamento ou decomposicao]
    C --> D[agentes especialistas]
    D --> E[consolidacao]
    E --> F[verificacao]
    F --> G[resposta final]
```

## Explicacao expandida

### Zenkai Level Zero

Multi-agent system nao e colocar varios LLMs conversando. Ele so faz sentido quando ha decomposicao real de papeis, informacao ou responsabilidades.

Antes de usar multiplos agentes, pergunte:

- a tarefa tem subproblemas independentes?
- ha ganho de verificacao cruzada?
- os agentes precisam de ferramentas diferentes?
- existe um coordenador ou protocolo de decisao?
- o custo adicional se justifica?

### Modelo operacional

Arquiteturas comuns:

```text
supervisor -> workers -> agregacao
planner -> executor -> critic
debate -> juiz
especialistas -> roteador -> resposta final
```

O risco principal e criar mais superficie de erro. Cada agente adiciona latencia, custo, estado e possibilidade de desalinhamento.

### Diagnostico aplicado

| Falha | Possivel causa |
|---|---|
| agentes discordam sem convergir | falta de protocolo de decisao |
| custo explode | muita conversa intermediaria |
| resultado piora | papeis redundantes |
| erro se propaga | ausencia de validacao entre etapas |

### The Lab

Projete um sistema com tres papeis: pesquisador, executor e revisor. Defina contrato de entrada e saida de cada papel, regra de parada, quem decide em conflito e quais logs seriam necessarios para auditar a decisao final.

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

- `avancado/ai-engineering.pdf`
- `intermediario/building-applications-with-ai-agents.pdf`
- `intermediario/startup-technical-guide-ai-agents-final.pdf`
- `avancado/mastering-multi-agent-systems.pdf`
- `avancado/agentic-architectural-patterns-for-building-multi-agent-systems.pdf`
- `avancado/buildingapplicationswithaiagents-designingandimplementingmultiagentsystems.pdf`
