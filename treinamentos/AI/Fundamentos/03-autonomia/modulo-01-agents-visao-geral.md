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

### Tool calling: como ferramentas funcionam na pratica

Nas APIs modernas (Anthropic, OpenAI, Google), o agente acessa ferramentas por meio de **tool calling** (tambem chamado de function calling).

O fluxo e:

```mermaid
flowchart LR
    A["Sistema define ferramentas"] --> B["LLM escolhe ferramenta e parametros"]
    B --> C["Sistema executa a ferramenta"]
    C --> D["Resultado volta ao contexto"]
    D --> E{"Continua ou conclui?"}
    E -->|Continua| B
    E -->|Conclui| F["Resposta final"]
```

Por que isso e central para agentes:

- ferramentas sao a interface entre o LLM e o mundo real
- o LLM nao executa codigo — ele decide qual ferramenta chamar e com quais argumentos
- a execucao e sempre do lado do sistema que hospeda o agente

Erros comuns nesse mecanismo:

- dar ferramentas demais ao agente (aumenta ambiguidade de escolha)
- descrever ferramentas de forma vaga (o LLM escolhe errado)
- nao validar os argumentos antes de executar a ferramenta

Referencias:

- Anthropic tool use: https://docs.anthropic.com/en/docs/build-with-claude/tool-use
- OpenAI function calling: https://platform.openai.com/docs/guides/function-calling

## Mapa mental do fluxo

```mermaid
flowchart LR
    A["Objetivo"] --> B["Contexto"]
    B --> C["Decisao"]
    C --> D["Ferramenta"]
    D --> E["Observacao"]
    E --> F{"Nova decisao?"}
    F -->|Sim| C
    F -->|Nao| G["Conclusao"]
```

## Explicacao expandida

### Zenkai Level Zero

Agente nao e qualquer chamada a LLM. Um agente combina modelo, objetivo, estado, ferramentas e ciclo de decisao. A diferenca central e que ele pode escolher proximos passos, nao apenas responder uma pergunta.

Um agente minimo tem:

```text
objetivo -> observacao -> decisao -> acao -> nova observacao -> parada
```

Sem criterio de parada, permissao e avaliacao, autonomia vira imprevisibilidade.

### Modelo operacional

Ao desenhar um agente, explicite:

- qual e a tarefa
- que ferramentas ele pode usar
- que estado ele carrega
- quais acoes exigem confirmacao humana
- como ele sabe que terminou
- como falhas sao registradas

### Diagnostico aplicado

| Sintoma | Hipotese | Controle |
|---|---|---|
| agente entra em loop | falta de criterio de parada | limite de passos e detector de progresso |
| usa ferramenta errada | tool schema ruim | descricoes e exemplos melhores |
| toma acao perigosa | permissao ampla demais | allowlist e aprovacao humana |
| resposta final nao auditavel | ausencia de trace | log de observacoes e acoes |

### The Lab

Desenhe um agente para triagem de tickets. Defina objetivo, ferramentas, estado, limite de passos, regras de escalonamento e situacoes em que ele deve parar e pedir ajuda humana.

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

- `avancado/ai-engineering.pdf`
- `fundamentos-basicos/ai-agents.pdf`
- `fundamentos-basicos/ai-agents-in-20-terms.pdf`
- `intermediario/building-applications-with-ai-agents.pdf`
