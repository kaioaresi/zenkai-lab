# Desafio 02: Diagnostico de Inconsistencia

## Contexto

Voce opera um sistema em que usuarios relatam leituras antigas logo apos atualizacoes e algumas
operacoes aparecem duplicadas apos retry. O time quer exigir consistencia forte em tudo.

Seu trabalho e separar onde consistencia forte e obrigatoria, onde eventual consistency e aceitavel
e quais mecanismos reduzem duplicidade e divergencia.

## Como Executar

Caminho A: coleta local.

```bash
make lab2-strong-go
make lab2-eventual-go
make lab2-compare-go
```

Caminho B: analise com evidencias prontas.

```text
exercicios/evidencias/desafio_02_resultados_exemplo.md
```

Use:

```text
exercicios/resposta_desafio_02_template.md
```

## Entrega

Crie `exercicios/resposta_desafio_02.md` respondendo:

### 1. Comparacao Strong vs Eventual

- latencia de escrita
- throughput
- read-after-write correto
- taxa de stale reads
- impacto operacional

### 2. Diagnostico de Inconsistencia

Explique:

- qual sintoma indica replication lag
- qual sintoma indica falta de idempotencia
- qual sintoma indica lost update
- qual metrica faltou para confirmar

### 3. Decisao de Consistencia

Classifique:

- dados que exigem consistencia forte
- dados que aceitam consistencia eventual
- dados que precisam de reconciliacao

### 4. Proposta de Correcao

Inclua:

- idempotency key
- optimistic locking ou versionamento
- reconciliacao
- escolha de partition key
- indices por access pattern

### 5. Trade-offs

Explique o custo de cada decisao.

### 6. Reflexao Feynman

Explique em ate 5 frases por que copiar um pedido para varios cadernos pode fazer um caderno ficar
atrasado por alguns segundos.

## Restricoes

- Nao exija consistencia forte para todos os dados sem justificar.
- Nao ignore idempotencia em operacoes com retry.
- Nao escolha NoSQL ou SQL por preferencia pessoal.
- Nao fale "eventual consistency e errado"; explique quando e aceitavel.

## Veja Tambem

- `exercicios/resposta_desafio_02_template.md`
- `exercicios/evidencias/desafio_02_resultados_exemplo.md`
- `exercicios/desafio_02_rubrica.md`
