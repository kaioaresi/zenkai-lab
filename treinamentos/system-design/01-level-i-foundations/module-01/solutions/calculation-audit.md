# Auditoria técnica dos cálculos do Module 1

## Convenções

- Dia: 86,400 seconds.
- KiB/MiB: binário, 1 KiB=1,024 bytes e 1 MiB=1,024 KiB.
- QPS: requests/second neste contexto.
- Arredondar somente na apresentação, mantendo valores intermediários.
- Todos os resultados são estimativas condicionadas às entradas.

## QPS médio

- Inputs: 600 searches/day × 3 requests/search + 120 booking requests/day.
- Formula/unidade: `(600 searches/day × 3 requests/search + 120 requests/day) ÷ 86,400 seconds/day`.
- Resultado: `1,920 requests/day ÷ 86,400 = 0.022222... requests/s`.
- Arredondamento: `0.022 QPS` (dois algarismos significativos seriam `0.022`; três mantidos aqui).
- Interpretação: média distribuída pelo dia.
- Limitação: não representa bursts, horários fechados, assets, retries nem fan-out interno.
- Suporta: mostrar que o average business-operation count é pequeno.
- Não suporta: afirmar capacidade de uma instância.

## QPS de pico

- Input: average `0.022222... QPS`; peak factor assumido `5×`.
- Formula: `0.022222... requests/s × 5 = 0.111111... requests/s`.
- Arredondamento: `0.11 QPS`.
- Interpretação: cenário de planejamento, não observação.
- Limitação: peak factor é hipótese; uma peak window conhecida é superior.
- Suporta: sensibilidade inicial.
- Não suporta: SLA/capacity.

## Concorrência aproximada

- Inputs: `λ=0.111111 requests/s`; mean response time `W=0.5 seconds/request`.
- Formula/unidade: `L≈λW = requests/s × seconds/request = requests`.
- Resultado: `0.055555... requests in flight`, arredondado `0.056` (ou `0.055` se truncamento explicitamente evitado; preferir `0.056`).
- Interpretação: número médio esperado em voo sob hipóteses estacionárias.
- Limitação: não modela distribuição de latency, queue/burst ou dependências.
- Suporta: mostrar que baseline concurrency count não é driver provável.
- Não suporta: escolher thread/connection pool.

## Armazenamento anual

- Inputs: `120 records/day`, `2 KiB/record`, `365 days/year`, allowance `3×`.
- Raw: `120 × 2 × 365 = 87,600 KiB/year`.
- Conversão: `87,600 ÷ 1,024 = 85.546875 MiB/year` → `85.5 MiB/year`.
- Planning: `85.546875 × 3 = 256.640625 MiB/year` → `257 MiB/year`.
- Limitação: 2 KiB/record é effective estimate; attachment, indexes, audit, backups/replicas podem mudar escala.
- Suporta: ordem de grandeza do dataset lógico.
- Não suporta: disk sizing de produção.

## Bandwidth de respostas

- Inputs: `0.111111 responses/s`, `10 KiB/response`.
- Formula: `0.111111 responses/s × 10 KiB/response = 1.11111 KiB/s`.
- Arredondamento: `1.1 KiB/s`.
- Limitação: ignora requests, protocol overhead, browser assets, telemetry e terceiros.
- Suporta: concluir que payload de business response não domina baseline.
- Não suporta: network capacity.

## Sensibilidade

| Scenario | Requests/day | Peak factor | Average QPS | Peak QPS |
|---|---:|---:|---:|---:|
| baseline | 1,920 | 5 | 0.0222 | 0.1111 |
| adoption-10x | 19,200 | 5 | 0.2222 | 1.1111 |
| campaign-100x | 192,000 | 20 | 2.2222 | 44.4444 |

Os cenários multiplicam business operations e assumem fan-out constante. Isso é limitação explícita.

## Estimate versus benchmark versus load test

- Estimate: cálculo baseado em hipóteses; barato e amplo.
- Benchmark: mede operação/componente em ambiente controlado.
- Load test: mede sistema sob workload definido.

Nenhum substitui automaticamente os outros. A decisão correta é usar a evidência mais barata capaz de reduzir a incerteza relevante.
