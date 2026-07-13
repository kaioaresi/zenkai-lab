# Evidencias Exemplo: Desafio 06

## Resultado Comparativo

| Cenario | Requests | Duracao | Throughput | Latencia media | p99 | DB reads | Hit ratio |
|---|---:|---:|---:|---:|---:|---:|---:|
| Sem cache | 200 | 39.8s | 5.0 req/s | 199ms | 296ms | 200 | 0% |
| Cache-aside warm | 200 | 6.4s | 31.2 req/s | 32ms | 285ms | 32 | 84% |
| Write-through | 200 ops | 15.1s | 13.2 ops/s | read 28ms | write 207ms | 29 | 81% |

## Evolucao do Hit Ratio

| Bloco | Hit ratio |
|---|---:|
| 20 requests | 45% |
| 40 requests | 62% |
| 80 requests | 76% |
| 120 requests | 81% |
| 200 requests | 84% |

## Leitura

O cache ajudou porque o workload tem localidade: poucos usuarios populares aparecem muitas vezes.
No inicio, o cache esta frio e ainda busca no banco. Depois, o hit ratio sobe e a latencia media
cai. O p99 ainda pode mostrar misses, expiracoes ou writes.

## Diagnostico Provavel

```text
Cache-aside e adequado para leituras repetidas de dados de usuario que aceitam stale data por
alguns minutos. Write-through reduz risco de cache desatualizado apos escrita, mas aumenta latencia
de write.
```

## Riscos

- TTL longo aumenta janela de stale data
- TTL curto reduz hit ratio
- cache pequeno aumenta evictions
- expiracao simultanea pode causar avalanche
- hot key expirada pode causar breakdown
- chaves inexistentes podem causar penetration

## Metricas Que Faltaram

- `cache_hit_ratio`
- `cache_evictions_total`
- `cache_memory_bytes`
- `db_read_duration_seconds`
- `cache_miss_reason_total`
- `stale_read_total`
