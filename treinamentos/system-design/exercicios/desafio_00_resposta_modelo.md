# Resposta Modelo: Desafio 00

Esta resposta e um exemplo de nivel esperado. Os numeros podem mudar conforme a maquina, mas a estrutura de raciocinio deve ser parecida.

## 1. Gargalo Identificado

O gargalo principal e o acoplamento entre request HTTP, processamento do pedido e gravacao local no mesmo processo.

Evidencias esperadas no load test:

- com poucos clientes, a latencia fica baixa e quase tudo responde com sucesso
- com concorrencia media, a latencia p95/p99 sobe
- com concorrencia alta, aparecem timeouts ou queda de throughput
- se a aplicacao processa pedido dentro do request, cada request ocupa recurso ate o trabalho terminar

Classificacao do gargalo:

| Possivel gargalo | Evidencia | Conclusao |
|---|---|---|
| CPU | CPU alta durante pico | Possivel se o processamento do pedido for pesado |
| I/O/banco local | latencia cresce em gravacoes | Provavel se SQLite/arquivo local for usado |
| Concorrencia | muitas requests aguardando | Provavel em monolito com processamento sincrono |
| Rede | erros de conexao antes de chegar na app | Menos provavel no lab local |

Metricas que faltam:

- latencia p50/p95/p99 por endpoint
- requests em andamento
- tempo de gravacao no banco
- taxa de erro por status HTTP
- CPU, memoria e file descriptors

## 2. Analise de Disponibilidade

No modelo atual, se o unico servidor cair, o sistema inteiro fica indisponivel. Nao ha outra instancia para receber trafego e nao ha failover automatico.

Premissas:

- 40 pedidos por hora no pico
- ticket medio de R$ 55
- 1 hora de indisponibilidade

Calculo:

```text
40 pedidos/hora * R$ 55 = R$ 2.200 por hora em receita direta em risco
```

Impactos indiretos:

- clientes desistem e pedem em concorrentes
- pedidos podem ficar em estado desconhecido
- suporte manual aumenta
- reputacao cai em horarios de maior demanda

RTO e RPO atuais:

| Metrica | Estimativa | Motivo |
|---|---:|---|
| RTO | 30-120 min | depende de alguem perceber, acessar servidor e reiniciar/restaurar |
| RPO | indefinido | banco local pode perder ultimas escritas se o disco/processo falhar |

## 3. Proposta de Arquitetura

Evolucao conservadora:

```text
Cliente
  |
  v
[ALB / Load Balancer]
  |
  +---------------------+
  |                     |
  v                     v
[App stateless #1]   [App stateless #2]
  |                     |
  +----------+----------+
             |
             v
        [RDS PostgreSQL]
             |
             v
        [SQS: pedidos]
             |
             v
        [Worker ECS/Lambda]
             |
             v
   [SNS/SES notificacao simulada]

Observabilidade:
Apps e workers -> CloudWatch Logs/Metrics
ALB health check -> /healthz e /readyz
```

Mudancas principais:

- Load balancer distribui trafego e remove instancias ruins do pool.
- Duas instancias stateless reduzem indisponibilidade por falha de processo.
- Banco gerenciado externo evita perder dados junto com a app.
- Fila desacopla aceite do pedido do processamento lento.
- Worker processa em segundo plano e permite retry.
- Health checks permitem failover automatico da camada de app.

Cache nao entra na primeira versao, porque o problema inicial e aceitar pedidos com confiabilidade. Se depois houver leitura frequente de cardapio, Redis ou cache HTTP pode ser avaliado.

## 4. Mapeamento AWS

| Problema | Servico AWS | Por que? | Trade-off |
|---|---|---|---|
| Servidor unico | ALB + ECS/Fargate com 2 tasks | distribui trafego e permite substituir instancia ruim | mais componentes e custo minimo maior |
| Banco local | RDS PostgreSQL Multi-AZ opcional | durabilidade, backup, operacao gerenciada | custo maior que arquivo local |
| Processamento lento no request | SQS + worker ECS/Lambda | desacopla pedido aceito do trabalho demorado | consistencia eventual no status do pedido |
| Falta de logs/metricas | CloudWatch Logs/Metrics | centraliza diagnostico inicial | custo por volume de logs |
| Pico de trafego | Auto Scaling por CPU/RPS/queue depth | adiciona capacidade conforme demanda | cold start e calibragem de thresholds |

## 5. Plano de Observabilidade

Metricas iniciais:

- `http_requests_total` por endpoint e status
- `http_request_duration_seconds` p50/p95/p99
- `orders_created_total`
- `order_processing_duration_seconds`
- `sqs_queue_depth`
- `db_query_duration_seconds`

Logs estruturados:

```json
{"level":"info","operation":"order.create","order_id":"ord-123","correlation_id":"req-1","duration_ms":42}
{"level":"warn","operation":"order.enqueue","order_id":"ord-123","retryable":true,"error":"sqs timeout"}
{"level":"error","operation":"db.insert_order","correlation_id":"req-1","error":"connection refused"}
```

Alertas iniciais:

- taxa de erro 5xx > 1% por 5 minutos
- p95 de criacao de pedido > 500ms por 10 minutos
- fila com mais de 100 pedidos pendentes por 5 minutos
- nenhuma instancia healthy atras do load balancer

Health checks:

- `GET /healthz`: retorna 200 se o processo esta vivo
- `GET /readyz`: retorna 200 apenas se app consegue falar com banco e fila

## 6. Reflexao Feynman

A pizzaria hoje tem uma unica pessoa atendendo telefone, anotando pedido, fazendo pizza e entregando. Quando chegam muitos pedidos ao mesmo tempo, essa pessoa vira fila e todo mundo espera. O primeiro conserto e colocar mais atendentes e uma esteira de pedidos. Assim, quem atende nao precisa parar para fazer a pizza, e se um atendente faltar, outro continua trabalhando.

## Decisao Final

Eu faria primeiro:

1. app stateless com 2 replicas atras de load balancer
2. banco externo gerenciado
3. fila para processamento lento
4. metricas/logs basicos

Eu nao faria primeiro:

- Kubernetes
- Kafka
- microservicos por dominio
- multi-regiao

Essas escolhas podem vir depois, quando houver escala ou necessidade operacional real.
