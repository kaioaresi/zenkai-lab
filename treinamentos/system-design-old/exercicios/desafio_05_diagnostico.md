# Desafio 05: Design Review de Trade-offs

## Contexto

Voce esta em uma revisao de arquitetura. O time quer escolher uma solucao para operar durante
network partition e tambem quer adicionar componentes complexos sem estimativas claras.

Seu trabalho e conduzir a decisao: requisito, alternativas, trade-offs e escolha defendivel.

## Como Executar

Caminho A: coleta local.

```bash
make lab5-go
make lab5-test-go
```

Caminho B: analise com evidencias prontas.

```text
exercicios/evidencias/desafio_05_resultados_exemplo.md
```

Use:

```text
exercicios/resposta_desafio_05_template.md
```

## Entrega

Crie `exercicios/resposta_desafio_05.md` respondendo:

### 1. Requisitos e Premissas

- requisito funcional principal
- requisitos nao-funcionais
- QPS estimado
- storage estimado
- tolerancia a stale data
- impacto de indisponibilidade

### 2. CP vs AP

Explique:

- comportamento durante partition
- quando recusar operacao
- quando responder com dado possivelmente stale
- custo para usuario e negocio

### 3. Alternativas

Compare no minimo 3 alternativas.

### 4. Decisao

Declare:

- solucao escolhida
- por que ela atende melhor
- trade-off aceito
- o que nao sera feito agora

### 5. Reflexao Feynman

Explique em ate 5 frases por que, quando duas lojas perdem comunicacao, elas precisam escolher
entre continuar vendendo com risco de estoque errado ou parar para nao vender errado.

## Restricoes

- Nao escolha tecnologia antes de declarar requisito.
- Nao ignore custo operacional.
- Nao use "depende" como resposta final.
- Nao proponha multi-regiao sem RTO/RPO e custo.

## Veja Tambem

- `exercicios/resposta_desafio_05_template.md`
- `exercicios/evidencias/desafio_05_resultados_exemplo.md`
- `exercicios/desafio_05_rubrica.md`
