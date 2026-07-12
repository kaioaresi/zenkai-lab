# Avaliação de transferência — referência comentada

Uma resposta coerente pode definir um sistema que mantém catálogo/capacidade de salas, consulta disponibilidade e confirma ou rejeita reserva. Identity e calendário corporativo podem permanecer externos. Invariante: uma sala não possui reservas confirmadas sobrepostas; outra possível: ocupação solicitada não excede capacidade declarada.

Topologias simples aceitáveis:

1. browser + web application server-rendered + relational store;
2. web client separado + HTTP application + relational store;
3. SaaS existente, se o estudante comparar limitações e mudar a system boundary.

Nenhuma é obrigatória. O avaliador procura método transferido: facts/assumptions, quality scenarios completos, units, sensitivity, views separadas e uma decisão com downside/revisit trigger.

Exemplo de crítica: estimate de reservas não mede pico concentrado antes de reuniões ou integração automática com calendários. Isso requer hipótese/medição, não microservices.
