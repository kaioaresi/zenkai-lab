# Resposta Desafio 04: Diagnostico de Escalabilidade em Docker

## 1. Evidencias Coletadas

| Cenario | Requests | Concorrencia | Sucesso | Falha | Throughput | p95 | p99 |
|---|---:|---:|---:|---:|---:|---:|---:|
| 1 instancia |  |  |  |  |  |  |  |
| 4 instancias + nginx |  |  |  |  |  |  |  |

Distribuicao por instancia:

| Instancia | Requests | Percentual |
|---|---:|---:|
|  |  |  |

Fonte dos dados:

```text

```

## 2. Diagnostico

Gargalo principal:

```text

```

Evidencias:

- 
- 
- 

Classificacao:

| Tipo | Sim/Nao | Justificativa |
|---|---|---|
| CPU-bound |  |  |
| I/O-bound |  |  |
| Load balancer |  |  |
| Estado local |  |  |
| Dependencia compartilhada |  |  |

## 3. Docker

Comandos usados:

```bash

```

Observacoes de `docker stats`:

```text

```

## 4. Proposta de Evolucao

```text

```

Metrica de autoscaling:

```text

```

Capacity planning minimo:

```text

```

## 5. Trade-offs

- 
- 
- 

## 6. Reflexao Feynman

```text

```
