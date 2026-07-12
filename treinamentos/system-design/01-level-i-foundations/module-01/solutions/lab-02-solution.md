# Lab 2 — Solução comentada

## Insuficiente

“Must: fast, scalable, secure, available, cheap.” Não há operação, environment, measure, priority real ou verificação.

## Adequada

- `INV-01`: não existem confirmed appointments sobrepostos por clinician.
- `INV-02`: patient recebe somente appointments próprios.
- `QA-01`: no launch peak, search p95 ≤500 ms e application error <1%; target proposed.
- `QA-02`: duas requests para um slot produzem exatamente um confirmed commit; Must.
- `QA-03`: unauthorized lookup não retorna appointment data; Must.
- Três Musts defendidos por harm; availability/cost/operability classificados sem marcar tudo Must.

## Excelente

Possui acceptance procedures, owner de validation, traceability ao outcome, conflito correctness × latency e plano para renegociar target com evidência.

## Feedback simulado

“O p95 está bem estruturado, mas a origem de 500 ms é desconhecida. Mantenha `proposed`, nomeie Product como owner e valide experiência antes do freeze.”
