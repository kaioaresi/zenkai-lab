# Lab 3 — Solução comentada

## Cálculos

```text
baseline average = 1,920 / 86,400 = 0.022222... QPS → 0.022 QPS
baseline peak = 0.022222... × 5 = 0.111111... QPS → 0.11 QPS
10× peak = 1.111111... QPS → 1.11 QPS
campaign = (192,000 / 86,400) × 20 = 44.4444... QPS → 44.44 QPS
concurrency ≈ 0.111111 requests/s × 0.5 s/request = 0.055555... → 0.056 requests in flight
storage raw = 120 × 2 KiB × 365 = 87,600 KiB = 85.546875 MiB/year
storage planning = 85.546875 MiB × 3 = 256.640625 MiB/year → 257 MiB/year
bandwidth = 0.111111 × 10 KiB = 1.11111 KiB/s → 1.1 KiB/s
```

## Insuficiente

“Precisamos Kubernetes porque marketing prevê 100×.” Estimate não mede service time, fan-out ou bottleneck e não justifica mecanismo.

## Adequada

Recomenda uma aplicação lógica e store relacional; registra load test como evidência requerida no campaign; três vistas possuem título, legend, textual description e sequence conflict path.

## Excelente

Planilha parametrizada, unit checks, range para record size, sensitivity priorizada, editable diagrams, known unknowns e precise revisit triggers.

## Feedback simulado

“Sua aritmética está correta, mas `requests/day` não modela burst de 15 minutos. Adicione window model antes de usar o número para capacity.”

Auditoria completa de input, unidade, arredondamento, interpretação, limitação e decisão: [calculation-audit.md](./calculation-audit.md).
