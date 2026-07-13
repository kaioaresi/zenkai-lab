# Evidencias Exemplo: Desafio 07

## Resultado da Mini CDN

| Edge | Hits | Misses | Total | Hit ratio |
|---|---:|---:|---:|---:|
| SP | 4 | 4 | 8 | 50.0% |
| US-East | 1 | 2 | 3 | 33.3% |
| EU-West | 1 | 2 | 3 | 33.3% |
| Global | 6 | 8 | 14 | 42.9% |

## Origem

```text
Sem CDN: 14 requests na origem
Com CDN: 8 requests na origem
Reducao de carga: 42.9%
HIT no edge: ~1ms
MISS via origem: 80-220ms
```

## Leitura

HITs sao muito mais rapidos que MISSes. O hit ratio global ainda e baixo porque o cache esta frio,
ha conteudos variados e uma invalidacao removeu `/produto/1` de todos os edges.

## Diagnostico Provavel

```text
CDN ajuda a reduzir latencia e carga na origem para conteudo reutilizavel, mas precisa de TTL,
Cache-Control e invalidacao bem definidos.
```

## Classificacao Recomendada

| Conteudo | Politica |
|---|---|
| `/css/style.css`, `/js/app.js`, videos versionados | cache publico longo |
| paginas de produto | TTL curto ou purge por evento |
| `/api/precos` | TTL curto, stale-while-revalidate se aceitavel |
| perfil, carrinho, pedidos do usuario | private/no-store |

## Metricas Que Faltaram

- hit ratio por rota
- hit ratio por edge
- origin latency
- purge propagation time
- stale responses total
- edge 4xx/5xx
