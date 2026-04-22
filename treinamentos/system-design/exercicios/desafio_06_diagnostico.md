# Desafio 06: Diagnostico de Cache e Performance

## Contexto

Um endpoint de leitura ficou lento. O time quer adicionar cache, mas ainda nao sabe se o workload
tem localidade, qual TTL usar, nem qual dado pode ficar stale.

Seu trabalho e diagnosticar se cache e a solucao correta e como operar esse cache com seguranca.

## Como Executar

Caminho A: coleta local.

```bash
make lab6-go
```

Caminho B: analise com evidencias prontas.

```text
exercicios/evidencias/desafio_06_resultados_exemplo.md
```

Use:

```text
exercicios/resposta_desafio_06_template.md
```

## Entrega

Crie `exercicios/resposta_desafio_06.md` respondendo:

### 1. Comparacao Sem Cache vs Com Cache

- throughput
- latencia media
- p99
- DB reads
- hit ratio

### 2. Diagnostico

Explique:

- por que cache ajudou ou nao ajudou
- se o workload tem chaves quentes
- se a capacidade do cache e suficiente
- risco de stale data
- risco de cache avalanche, breakdown ou penetration

### 3. Estrategia

Defina:

- cache-aside, write-through ou outra estrategia
- TTL
- politica de evicao
- invalidacao
- metricas e alertas

### 4. Trade-offs

Explique custo de:

- memoria
- consistencia
- operacao
- fallback para banco

### 5. Reflexao Feynman

Explique em ate 5 frases por que lembrar os pedidos mais comuns evita procurar no caderno lento
toda vez.

## Restricoes

- Nao use cache como resposta generica para toda lentidao.
- Nao ignore invalidacao.
- Nao ignore dados stale.
- Nao proponha Redis sem explicar o dado cacheado e TTL.

## Veja Tambem

- `exercicios/resposta_desafio_06_template.md`
- `exercicios/evidencias/desafio_06_resultados_exemplo.md`
- `exercicios/desafio_06_rubrica.md`
