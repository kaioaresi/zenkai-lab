# Resposta Desafio 00: Diagnostico Local da Pizzaria Monolito

Use este template para organizar sua analise. Preencha com numeros reais do seu ambiente ou use
as evidencias de `exercicios/evidencias/desafio_00_resultados_exemplo.md` quando nao puder rodar
o lab localmente.

## Contrato de Resposta Guiada

Antes de concluir, garanta que sua resposta tenha:

| Item | Resposta curta |
|---|---|
| Sistema real usado como contexto |  |
| Escala assumida | usuarios: / QPS: / dados:  |
| Restricao dominante | latencia / consistencia / disponibilidade / custo / seguranca / operacao |
| Decisao arquitetural principal |  |
| Alternativa rejeitada |  |
| Trade-off explicito | Estou aceitando [custo] em troca de [beneficio]. |
| Gargalo ou falha provavel |  |
| Metrica que valida a decisao |  |

Resposta sem numeros, decisao e trade-off explicito ainda esta conceitual.

## 1. Inventario do Processo

| Item | Resposta |
|---|---| 
| Processo da aplicacao | 649406 |
| Usuario que executa | aresi |
| Porta principal | 8000 |
| Quantidade de instancias | 1 |
| Supervisor/restart automatico | pts/0 |
| Estado local identificado | não identificado |

Comandos usados:

```bash
ps aux | grep lab0 | grep -v grep

// Get pid dad and id childer
ps -ef --forest | grep 649406
ss -lntp | grep <child pid>

// or
ss -lntp | grep <app name>

```

Conclusao:

```text
O processo está sendo executado localmente, com apenas um processo sem usar nenhum mecanismo que carante algum nivel de failover, se o processo sair, o serviço fica fora, outro ponto é que não existe nenhum mecanismo que garanta armazenamento de dados externo, ou seja se o processo morar todos dados vão junto.

```

## 2. Portas e Endpoints

| Endpoint | Resultado | Observacao |
|---|---|---|
| `/health` ou `/healthz` |  |  |
| `/readyz` |  |  |
| `/cardapio` |  |  |
| `/pedido/{pizza}` |  |  |

Conclusao sobre health/readiness:

```text
O processo está sendo executado na porta "8000", com path "/health" retornando uma msg padrão, não existe path de "/readyz", demais path funcionam.

```

## 3. Logs Encontrados

| Fonte de log | Existe? | O que mostra | Lacuna |
|---|---|---|---|
| stdout/processo | apenas no processo principal | nada | nada |
| arquivo local | não | não | não |
| journalctl/systemd | nada | nada | nada |

Campos que faltam para diagnostico:

- 
- 
- 

## 4. Resultado do Load Test

| Cenario | Clientes | Requests/cliente | Total | Sucesso | Falha | Taxa de erro | Throughput | Latencia media | Latencia maxima |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Leve | 10 | 5 | 50 |  |  |  |  |  |  |
| Medio | 50 | 5 | 250 |  |  |  |  |  |  |
| Pesado | 200 | 5 | 1000 |  |  |  |  |  |  |

Leitura dos resultados:

```text

```

## 5. Uso de Recursos Durante o Teste

| Recurso | Evidencia observada | Interpretacao |
|---|---|---|
| CPU |  |  |
| Memoria |  |  |
| Disco/I/O |  |  |
| Rede/conexoes |  |  |
| Processo/app |  |  |

## 6. Gargalo Provavel

Gargalo identificado:

```text

```

Evidencias:

- 
- 
- 

Classificacao:

| Tipo | Sim/Nao | Justificativa |
|---|---|---|
| CPU |  |  |
| Memoria |  |  |
| I/O/banco local |  |  |
| Rede |  |  |
| Fila interna |  |  |
| Concorrencia/processamento serial |  |  |

Metricas que faltaram para confirmar melhor:

- 
- 
- 

## 7. Analise de Disponibilidade

| Risco | Existe? | Impacto |
|---|---|---|
| Servidor unico |  |  |
| Processo unico |  |  |
| Banco/estado local |  |  |
| Sem restart automatico |  |  |
| Sem load balancer |  |  |
| Sem backup validado |  |  |
| Sem health check externo |  |  |

O que acontece se o servidor cair:

```text

```

## 8. RTO, RPO e Impacto Financeiro

Premissas:

| Premissa | Valor |
|---|---:|
| Pedidos por hora no pico |  |
| Ticket medio |  |
| Tempo fora do ar avaliado | 1 hora |

Calculo:

```text
pedidos/hora * ticket medio = receita/hora em risco
```

Resultado:

```text

```

RTO atual:

```text

```

RPO atual:

```text

```

## 9. Primeira Evolucao Arquitetural

Desenho ASCII:

```text

```

Mudancas propostas:

1. 
2. 
3. 
4. 

O que melhora:

- 
- 
- 

Nova complexidade criada:

- 
- 
- 

## 10. Mapeamento AWS

| Problema | Servico AWS | Por que? | Trade-off |
|---|---|---|---|
| Servidor unico |  |  |  |
| Banco local |  |  |  |
| Processamento lento no request |  |  |  |
| Falta de logs/metricas |  |  |  |
| Pico de trafego |  |  |  |

## 11. Plano de Observabilidade

Metricas de dashboard:

- 
- 
- 
- 

Logs estruturados importantes:

```json

```

Alertas iniciais:

- 
- 
- 

Liveness:

```text

```

Readiness:

```text

```

## 12. Reflexao Feynman

Explique em ate 5 frases:

```text

```

## 13. Versao de Entrevista (20-40 segundos)

Fale como se estivesse em entrevista internacional. Precisa conter contexto, escala,
decisao e trade-off.

```text

```
