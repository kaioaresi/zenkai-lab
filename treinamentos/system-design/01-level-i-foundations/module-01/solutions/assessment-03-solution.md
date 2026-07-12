# Assessment 1.3 — Resposta e remediação

Baseline ≈0.11 peak QPS; 10× ≈1.11; campanha ≈44.44. Compare, por exemplo, web client separado + application + relational store com server-rendered application + relational store. A primeira favorece evolução independente do client; a segunda reduz containers e operação. Ambas podem ser coerentes. Cache, fila e microservices continuam sem driver.

**Variante:** payload 1,000× torna bandwidth/storage potencialmente dominantes e exige recalcular antes de decidir.  
**Feedback:** “A conta está correta, mas sua decisão ignora que o estimate não mede service time.”
