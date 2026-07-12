# Assessment 1.3 — Draw + Defend + Implement

## Enunciado

Marketing projeta 100× operações com concentração de pico 20× em um dia mensal. Calcule os cenários, desenhe contexto, containers e sequência, compare ao menos duas topologias simples e defenda uma decisão para baseline e campanha.

## Evidências esperadas

- cálculos baseline, 10× e campanha com unidades;
- três diagramas editáveis e respectivas descrições textuais;
- rastreabilidade requisito → alternativa → decisão;
- limitações e gatilhos de revisão;
- hash ou link do commit anterior à consulta da solução.

## Rubrica 0–4

| Nota | Draw | Defend | Implement |
|---:|---|---|---|
| 0 | Ausente/perigoso | Sem recomendação | Não reproduzível |
| 1 | Um desenho mistura níveis | Escolha por moda | Números estáticos sem fonte |
| 2 | Vistas com ambiguidades | Trade-offs genéricos | Requer ajuda para reproduzir |
| 3 | Vistas coerentes, acessíveis e com paths de sucesso/conflito | Decisão proporcional aos drivers/evidência | Cenários reproduzíveis com unidades e fontes editáveis |
| 4 | Adapta vista à audiência e detecta inconsistências | Define experimento e gatilho preciso de reversão | Inclui checks, intervalos e excelente rastreabilidade |

Passagem nesta avaliação: nota ≥3 nas três dimensões. Isso não equivale à aprovação formal do módulo.

## Erros críticos

- média apresentada como pico;
- unidades ausentes;
- cache, fila, Kubernetes ou microservices sem driver;
- sequência sem caminho de sucesso ou conflito;
- arquitetura de referência copiada sem comparação/justificativa.

## Instruções de entrega

1. Execute o validator estrutural e registre sua saída como evidência técnica, não pedagógica.
2. Faça commit dos cálculos, diagramas e memo.
3. Registre o hash em `assessment-03-attempt.md`.
4. Solicite revisão ou marque `REVISÃO EXTERNA PENDENTE`.
5. Siga [assessment-flow.md](./assessment-flow.md) somente após a tentativa.
