# Evidencias Exemplo: Desafio 05

## Cenario

```text
Sistema de estoque durante network partition.
Pedido pode ser aceito em regioes diferentes.
Overselling causa custo financeiro e suporte manual.
Indisponibilidade por alguns minutos e aceitavel durante partition severa.
```

## Comportamento Observado

| Modo | Durante partition | Resultado | Risco |
|---|---|---|---|
| CP | recusa operacoes sem quorum | menor disponibilidade | usuario nao consegue comprar |
| AP | aceita operacoes localmente | maior disponibilidade | estoque pode ficar negativo |

## Premissas

| Item | Valor |
|---|---:|
| QPS medio | 200 |
| QPS pico | 2000 |
| Ticket medio | R$ 120 |
| Erro toleravel de estoque | 0 para itens escassos |
| Stale data aceitavel | ate 5s para catalogo, nao para checkout |

## Decisao Recomendada

```text
Checkout de estoque escasso deve favorecer CP ou reserva central forte.
Catalogo, recomendacao e contadores podem favorecer AP/eventual consistency.
```

## Alternativas

| Alternativa | Beneficio | Custo |
|---|---|---|
| CP no checkout | evita overselling | menor disponibilidade durante partition |
| AP com reconciliacao | alta disponibilidade | compensacao e suporte para divergencias |
| Reserva por fila central | controla ordem | aumenta latencia e cria dependencia critica |

## O Que Nao Fazer Agora

- nao aplicar CP em todo o sistema
- nao usar Kafka apenas porque existe pico
- nao prometer multi-regiao ativo-ativo sem reconciliacao
- nao ignorar custo de operacao
