# Evidencias Exemplo: Desafio 04

## Resultado Comparativo

| Cenario | Requests | Concorrencia | Sucesso | Falha | Throughput | Latencia media | p95 | p99 |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 instancia | 100 | 20 | 100 | 0 | 7.8 req/s | 2310ms | 4200ms | 5100ms |
| 4 instancias + nginx | 100 | 20 | 100 | 0 | 24.6 req/s | 760ms | 1500ms | 1900ms |

## Distribuicao por Instancia

| Instancia | Requests | Percentual |
|---|---:|---:|
| app-1 | 26 | 26% |
| app-2 | 24 | 24% |
| app-3 | 25 | 25% |
| app-4 | 25 | 25% |

## Leitura

O scale out melhorou throughput e p99, mas nao entregou 4x perfeito. Isso e esperado: existe
overhead de load balancer, concorrencia no host e custo fixo por request.

## Diagnostico Provavel

```text
O gargalo inicial era CPU-bound na camada de aplicacao. Scale out ajudou porque a app e stateless
e o nginx distribuiu bem o trafego.
```

## Riscos Restantes

- se houver sessao local, scale out quebra experiencia do usuario
- se todas instancias dependerem do mesmo banco, o banco vira novo gargalo
- se CPU do host saturar, adicionar containers no mesmo host nao resolve
- sem health check, o LB pode enviar trafego para container ruim

## Metricas Que Faltaram

- CPU por container
- memoria por container
- requests por instancia
- p95/p99 por instancia
- erros do nginx
- saturacao do host
- fila de conexoes
