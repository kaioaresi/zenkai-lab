# Evidencias Exemplo: Desafio 00

Use este arquivo quando sua maquina local nao representar bem o comportamento esperado ou quando
voce quiser focar apenas na analise. Os numeros abaixo sao plausiveis para o lab, mas nao sao uma
verdade universal. O objetivo e treinar o raciocinio: comparar cenarios, levantar hipotese e
defender uma evolucao arquitetural.

## Contexto da Coleta

Aplicacao:

```text
Pizzaria monolito em Go
1 processo
1 porta HTTP: 8000
processamento de pedido dentro do request
1 unidade serial de trabalho para preparar pedidos
estado mantido no processo
```

Ambiente simulado:

```text
Maquina local de desenvolvimento
Sem load balancer
Sem banco externo
Sem fila externa
Sem autoscaling
Timeout do cliente de carga: 10s
```

## Resultado dos Testes de Carga

O throughput abaixo e calculado pelo gerador de carga usando o total de tentativas dividido pela
duracao total. Para diagnostico, compare esse numero junto com sucesso, falha e latencia; throughput
alto com erro alto nao significa que a aplicacao processou pedidos com saude.

| Cenario | Clientes | Requests/cliente | Total | Sucesso | Falha | Taxa de erro | Duracao total | Throughput | Latencia media | Latencia maxima |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Leve | 10 | 5 | 50 | 50 | 0 | 0.0% | 63s | 0.8 req/s | 7100ms | 9800ms |
| Medio | 50 | 5 | 250 | 83 | 167 | 66.8% | 105s | 2.4 req/s | 9300ms | 10000ms |
| Pesado | 200 | 5 | 1000 | 87 | 913 | 91.3% | 111s | 9.0 req/s | 9800ms | 10000ms |

## Leitura Inicial

O throughput nao cresce de forma saudavel com a quantidade de clientes. A latencia chega perto do
timeout de 10s e as falhas aumentam muito nos cenarios medio e pesado.

Isso sugere que o problema principal nao e simplesmente "falta de maquina". O comportamento parece
um gargalo serial: muitas requests chegam ao mesmo tempo, mas poucas conseguem atravessar a etapa
de processamento antes do timeout.

## Evidencias Operacionais

Durante o teste pesado, foram observados estes sintomas:

| Recurso | Observacao | Interpretacao |
|---|---|---|
| CPU | uso moderado, sem ficar travado em 100% | CPU nao parece ser o gargalo principal |
| Memoria | estavel, sem swap | memoria nao parece ser o gargalo principal |
| Disco | sem espera relevante | I/O local nao explica sozinho a falha |
| Rede | localhost, sem perda externa | rede externa nao e a causa primaria |
| App | requests aguardam enquanto uma unidade de trabalho processa pedido | gargalo de concorrencia/processamento serial |

## Diagnostico Provavel

```text
Gargalo principal: processamento serial dentro do request HTTP.
```

Evidencias:

- A latencia cresce conforme aumenta a concorrencia.
- A taxa de erro cresce por timeout.
- CPU e memoria nao mostram saturacao proporcional.
- O design do lab possui uma unica unidade de trabalho para processar pedidos.
- O sistema aceita mais conexoes do que consegue processar em tempo util.

## Metricas Que Faltaram

Para ter mais confianca, a aplicacao deveria expor:

- `http_requests_total` por endpoint e status
- `http_request_duration_seconds` p50/p95/p99
- `in_flight_requests`
- `orders_created_total`
- `order_processing_duration_seconds`
- tamanho da fila interna ou quantidade de requests aguardando
- erros por tipo: timeout, validacao, dependencia, panico

## Disponibilidade

Riscos encontrados:

| Risco | Situacao atual | Impacto |
|---|---|---|
| Servidor unico | sim | queda derruba todo o sistema |
| Processo unico | sim | crash interrompe pedidos |
| Estado local | sim | perda de processo pode perder estado em memoria |
| Sem load balancer | sim | nao ha failover automatico |
| Sem banco externo | sim | durabilidade fraca |
| Sem fila externa | sim | processamento lento prende o request |
| Sem observabilidade | parcial | diagnostico depende de teste manual |

Estimativa:

```text
RTO: 30 a 120 minutos, dependendo de alguem perceber, acessar a maquina e reiniciar/restaurar.
RPO: indefinido, porque o estado esta local e nao ha evidencia de backup/replicacao confiavel.
```

Impacto financeiro exemplo:

```text
40 pedidos/hora * R$ 55 = R$ 2.200 por hora em receita direta em risco
```

## Primeira Evolucao Recomendada

```text
Cliente
  |
  v
[Load Balancer]
  |
  +---------------------+
  |                     |
  v                     v
[App stateless #1]   [App stateless #2]
  |                     |
  +----------+----------+
             |
             v
       [Banco externo]
             |
             v
       [Fila de pedidos]
             |
             v
          [Worker]
```

Ordem sugerida:

1. Separar estado da aplicacao usando banco externo.
2. Tornar a aplicacao stateless.
3. Colocar duas instancias atras de load balancer.
4. Mover processamento lento para fila e worker.
5. Adicionar logs estruturados, metricas e health/readiness.

Cache nao e a primeira mudanca, porque o problema observado esta no fluxo de criacao/processamento
de pedidos. Cache so faria sentido para leituras frequentes, como cardapio, e desde que dados stale
por alguns segundos sejam aceitaveis.
