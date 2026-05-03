# Modulo 03 - Agent Engineering

## Contexto

Agente bom nao nasce de prompt magico. Ele nasce de engenharia de comportamento, restricoes, observabilidade e criterio de parada.

Este modulo existe para tratar agent engineering como disciplina de projeto.

## Conceitos

### O que e agent engineering

Agent engineering e o trabalho de desenhar:

- objetivo
- instrucoes
- ferramentas
- memoria
- limites
- validacao
- fallback
- parada segura

### Componentes de projeto

- papel do agente
- escopo de autonomia
- entrada esperada
- saida esperada
- ferramentas permitidas
- politica de escalonamento
- sinal de erro ou bloqueio

### Qualidade do agente

Um agente e melhor quando:

- decide com consistencia
- usa ferramentas certas
- para na hora certa
- registra o que fez
- nao inventa autonomia onde nao existe

### O que precisa ser especificado

- o que o agente pode fazer sozinho
- o que ele deve perguntar
- o que ele nunca pode fazer
- como ele lida com incerteza
- quando ele devolve controle ao humano

## Mapa mental do fluxo

```mermaid
flowchart LR
    A["Objetivo"] --> B["Design do papel"]
    B --> C["Restricoes"]
    C --> D["Tools"]
    D --> E["Memoria"]
    E --> F["Validacao"]
    F --> G["Parada"]
```

## Pratica

### Pratica principal

Pegue um caso e descreva:

1. qual e o papel do agente
2. quais ferramentas ele pode usar
3. quais sao os limites claros de autonomia
4. o que acontece quando ele falha

### Pratica com AI

Use a AI para:

- revisar um prompt de agente e apontar ambiguidades
- propor limites mais claros de autonomia
- comparar duas especificacoes do mesmo agente
- validar se a especificacao tem lacunas, mas fechar com uma ficha tecnica propria e verificavel

### Entrega do modulo

Produza uma ficha de projeto do agente com objetivo, tools, limites, fallback, criterio de parada e um criterio objetivo de validacao.

## Falhas comuns

- depender de prompt generico sem contrato de comportamento
- esquecer criterio de parada
- misturar papel do agente com implementacao da interface
- nao prever fallback humano

## Checklist de dominio

- consigo especificar um agente antes de implementa-lo
- consigo separar autonomia de permissao
- consigo definir fallback e stop condition
- consigo revisar um agente por contrato, nao por impressao

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `fundamentos-basicos/ai-agents.pdf`
- `intermediario/building-applications-with-ai-agents.pdf`
- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
- `avancado/agentic-architectural-patterns-for-building-multi-agent-systems.pdf`
