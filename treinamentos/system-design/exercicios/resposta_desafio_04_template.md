# Resposta Desafio 04: Diagnostico de Escalabilidade em Docker

## Contrato de Resposta Guiada

Antes de concluir, garanta que sua resposta tenha:

| Item | Resposta curta |
|---|---|
| Sistema real usado como contexto |  |
| Escala assumida | usuarios: / QPS: / dados:  |
| Restricao dominante | latencia / consistencia / disponibilidade / custo / seguranca / operacao |
| Decisao arquitetural principal |  |
| Alternativa rejeitada |  |
| Trade-off explicito | Estou aceitando [custo] em troca de [beneficio]. |
| Gargalo ou falha provavel |  |
| Metrica que valida a decisao |  |

Resposta sem numeros, decisao e trade-off explicito ainda esta conceitual.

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

## 7. Versao de Entrevista (20-40 segundos)

Fale como se estivesse em entrevista internacional. Precisa conter contexto, escala,
decisao e trade-off.

```text

```
