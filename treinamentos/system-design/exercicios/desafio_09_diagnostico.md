# Desafio 09: Diagnostico de Incidente com Observabilidade

## Contexto

Usuarios relatam lentidao no checkout. A media parece aceitavel, mas p99 esta alto. Logs existem,
mas nem sempre permitem seguir uma request. Traces indicam que um servico pode ser o gargalo.

Seu trabalho e diagnosticar o incidente usando metricas, logs, traces, SLI/SLO e runbook.

## Como Executar

Caminho A: coleta local.

```bash
make lab9-logging-go
make lab9-tracing-go
make lab9-metrics-go
curl http://localhost:8091/produtos
curl http://localhost:8091/metrics
```

Caminho B: analise com evidencias prontas.

```text
exercicios/evidencias/desafio_09_resultados_exemplo.md
```

Use:

```text
exercicios/resposta_desafio_09_template.md
```

## Entrega

Crie `exercicios/resposta_desafio_09.md` respondendo:

### 1. Sinais Coletados

- metricas
- logs
- traces
- sintomas do usuario

### 2. Diagnostico

Explique:

- por que media esconde p99
- qual span/servico e gargalo
- como correlation_id ajuda
- qual alerta deveria disparar

### 3. SLI/SLO

Defina:

- SLI de disponibilidade
- SLI de latencia
- SLO inicial
- error budget

### 4. Runbook

Inclua passos objetivos para investigar o incidente.

### 5. Reflexao Feynman

Explique em ate 5 frases por que olhar so a media da fila da pizzaria esconde os clientes que
esperaram muito tempo.

## Restricoes

- Nao confie apenas em media.
- Nao crie alerta sem acao clara.
- Nao ignore correlation_id.
- Nao misture dashboard com alerta.

## Veja Tambem

- `exercicios/resposta_desafio_09_template.md`
- `exercicios/evidencias/desafio_09_resultados_exemplo.md`
- `exercicios/desafio_09_rubrica.md`
