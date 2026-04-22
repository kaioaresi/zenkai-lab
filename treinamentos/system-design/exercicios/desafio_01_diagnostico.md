# Desafio 01: Diagnostico de Cascading Failure

## Contexto

Voce recebeu dois fluxos de pedido: um sincrono, que processa tudo dentro do request, e outro
assincrono, que aceita o pedido e delega o trabalho para uma fila interna com workers.

Durante pico, o fluxo sincrono fica lento, clientes repetem tentativas e a equipe suspeita que
"precisa de microservicos". Seu trabalho e diagnosticar o problema de comunicacao antes de propor
uma evolucao.

## Como Executar

Caminho A: coleta local.

```bash
make lab1-sync-go
make lab1-async-go
make lab1-compare-go
```

Caminho B: analise com evidencias prontas.

```text
exercicios/evidencias/desafio_01_resultados_exemplo.md
```

Use:

```text
exercicios/resposta_desafio_01_template.md
```

## Entrega

Crie `exercicios/resposta_desafio_01.md` respondendo:

### 1. Diagnostico do Fluxo Sincrono

- qual sintoma aparece sob concorrencia
- qual evidencia sustenta a conclusao
- onde ocorre acoplamento temporal
- qual risco de cascading failure existe

### 2. Comparacao Sync vs Async

Compare:

- throughput
- taxa de erro
- latencia p95/p99 ou maxima
- comportamento do caller
- comportamento do worker/fila

### 3. Confiabilidade da Comunicacao

Explique:

- qual timeout voce configuraria
- quando faria retry
- como evitar retry storm
- onde precisa de idempotencia
- quando enviar para DLQ

### 4. Proposta de Evolucao

Desenhe uma evolucao simples em ASCII art.

Requisitos minimos:

- tirar trabalho lento do request
- proteger o caller com timeout
- adicionar retry com backoff e jitter
- tornar o consumer idempotente
- monitorar fila, erros e latencia
- evitar Kafka se uma fila simples resolver

### 5. Trade-offs

Explique o custo de trocar sync por async:

- consistencia eventual
- mais componentes para operar
- necessidade de reprocessamento
- semantica de entrega

### 6. Reflexao Feynman

Explique em ate 5 frases por que fazer tudo no telefone da pizzaria trava o atendimento quando
muitos clientes ligam ao mesmo tempo.

## Restricoes

- Nao proponha microservicos como resposta generica.
- Nao use Kafka sem justificar replay, ordering ou multiplos consumidores.
- Nao faca retry infinito.
- Nao ignore idempotencia.
- Nao trate async como "mais simples"; ele troca latencia por complexidade operacional.

## Veja Tambem

- `exercicios/resposta_desafio_01_template.md`
- `exercicios/evidencias/desafio_01_resultados_exemplo.md`
- `exercicios/desafio_01_rubrica.md`
