# Modulo 04 - Ciclo Thought -> Action -> Observation

## Contexto

Um agente nao "pensa uma vez e responde". Ele entra em ciclo, observa o retorno da acao e decide o proximo passo.

Este modulo existe para tornar esse ciclo visivel, controlavel e depuravel.

## Conceitos

### ReAct: o nome desse padrao na literatura

O ciclo `thought -> action -> observation` descrito neste modulo e conhecido na literatura como **ReAct** (Reasoning + Acting).

O paper original (2022) mostrou que intercalar raciocinio explicito com acoes melhora desempenho em tarefas que exigem uso de ferramentas.

- Paper: https://arxiv.org/abs/2210.03629
- Nome completo: "ReAct: Synergizing Reasoning and Acting in Language Models"

Por que nomear importa:

- frameworks como LangChain, LangGraph e smolagents usam "ReAct" como nome de agente
- a documentacao de APIs e bibliotecas referencia o paper ao descrever o padrao
- saber o nome permite buscar variantes, criticas e evolucoes na literatura

**Variantes conhecidas:**
- **ReAct basico**: thought -> action -> observation em loop
- **Reflexion**: adiciona uma etapa de auto-avaliacao antes da proxima acao
  - Paper: https://arxiv.org/abs/2303.11366
- **Plan-and-Execute**: separa planejamento de execucao em fases distintas

### O ciclo base

```text
Thought
  -> Action
  -> Observation
  -> Thought
  -> Action
  -> Observation
```

### O que Thought significa aqui

`Thought` e a etapa de planejamento ou decisao resumida que antecede a acao. Neste treinamento, isso nao significa expor raciocinio interno completo nem depender de chain-of-thought literal como artefato final.

### O que cada etapa faz

- `Thought`: o agente avalia objetivo, estado e proximo passo em formato resumido e auditavel
- `Action`: o agente chama uma ferramenta ou executa uma operacao
- `Observation`: o agente recebe o resultado real da acao e registra evidencias

### Por que isso importa

Sem observation, o agente vira opiniao sem verificacao.

Sem action, o agente vira apenas texto.

Sem thought estruturado, o agente vira sequencia cega de chamadas.

### Controle do loop

O loop precisa de:

- limite de iteracoes
- criterio de sucesso
- criterio de erro
- criterio de escalonamento
- politica de parada segura

## Mapa mental do fluxo

```text
objetivo
  -> raciocinar
  -> agir
  -> observar
  -> revisar estado
  -> repetir ou parar
```

## Explicacao expandida

### Zenkai Level Zero

O ciclo `thought -> action -> observation` e um modelo de controle. Ele separa raciocinio interno, acao externa e evidencia retornada pelo ambiente.

Em produto, nem todo pensamento precisa ser exposto ao usuario. O que precisa ser registrado e suficiente para auditoria:

- qual acao foi escolhida
- com quais parametros
- qual observacao voltou
- qual decisao operacional foi tomada depois

### Modelo operacional

```text
estado atual
  -> selecionar proxima acao
  -> executar ferramenta
  -> receber observacao
  -> atualizar estado
  -> decidir continuar ou parar
```

O ciclo falha quando observacoes ruins sao tratadas como verdade, quando ferramentas retornam erro silencioso ou quando o agente continua sem progresso.

### Diagnostico aplicado

| Sintoma | Possivel causa | Defesa |
|---|---|---|
| repete a mesma ferramenta | estado nao registra progresso | detector de repeticao |
| interpreta erro como sucesso | observacao mal tipada | status explicito |
| para cedo demais | criterio de sucesso fraco | checklist de conclusao |
| continua demais | falta de budget | max steps e max tokens |

### The Lab

Simule manualmente tres iteracoes de um agente que busca informacao e atualiza um ticket. Para cada iteracao, escreva estado, acao, observacao, decisao e criterio de parada.

## Pratica

### Pratica principal

Desenhe o ciclo de um agente para uma tarefa real e marque:

1. onde entra a decisao resumida
2. onde entra a ferramenta
3. onde entra a verificacao
4. onde o loop deve parar
5. qual evidenca confirma que a observacao foi suficiente

### Pratica com AI

Use a AI para:

- simular falhas no ciclo
- apontar loops sem fim
- discutir quando a observacao e insuficiente
- revisar se o fluxo depende de pensamento exposto demais ou de evidencias fracas

### Entrega do modulo

Escreva um fluxo completo de `Thought -> Action -> Observation` para um caso real, com pelo menos dois ciclos, incluindo decisao resumida, acao, observacao e criterio de verificacao.

## Falhas comuns

- tratar o primeiro pensamento como resposta final
- nao registrar a observacao
- deixar o loop sem limite
- confundir raciocinio interno com saida do sistema
- exigir pensamento literal em vez de planejamento resumido e evidenciavel

## Checklist de dominio

- consigo explicar o ciclo sem ambiguidade
- consigo identificar os pontos de controle do loop
- consigo reconhecer riscos de execucao infinita
- consigo desenhar uma iteracao agente-ferramenta-observacao

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `fundamentos-basicos/ai-agents-in-20-terms.pdf`
- `intermediario/building-applications-with-ai-agents.pdf`
- `avancado/towards-a-science-of-scaling-agent-systems.pdf`
