# Rubrica: Desafio 00

Use esta rubrica para avaliar a resposta em 100 pontos.

## Gate Obrigatorio

Antes de pontuar, aplique estes limites:

- Sem contexto de sistema real: nota maxima 70.
- Sem numeros ou estimativas: nota maxima 75.
- Sem decisao arquitetural clara: nota maxima 65.
- Sem trade-off no formato `Estou aceitando [custo] em troca de [beneficio]`: nota maxima 80.
- Apenas lista de ferramentas sem justificar problema, escala e restricao: nota maxima 60.
- Sem versao de entrevista de 20-40 segundos: nota maxima 90.

## 1. Gargalo Identificado - 20 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Identifica que o servidor/app unico e um ponto de gargalo |
| 5 | Usa evidencias do load test, nao apenas opiniao |
| 4 | Diferencia CPU, I/O, banco, rede e concorrencia |
| 3 | Cita metricas que faltam para confirmar a hipotese |
| 3 | Evita diagnostico vago como "falta microservico" |

Nota maxima exige explicar como a evidencia levou a conclusao.

Evidencias locais que fortalecem a resposta:

- inventario do processo e porta em uso
- resultado de health endpoint
- observacao de CPU, memoria, disco e conexoes durante a carga
- analise dos logs existentes e dos campos que faltam
- distincao entre throughput total do teste e pedidos processados com sucesso

## 2. Disponibilidade e Impacto - 20 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Explica que queda do unico servidor derruba todo o sistema |
| 4 | Estima RTO atual |
| 4 | Estima RPO atual |
| 4 | Calcula impacto financeiro com premissas declaradas |
| 3 | Cita impacto indireto em suporte, reputacao ou pedidos inconsistentes |

Nota maxima exige numeros, mesmo aproximados.

## 3. Arquitetura Proposta - 25 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Inclui load balancer |
| 4 | Inclui pelo menos 2 apps stateless |
| 4 | Externaliza banco de dados |
| 4 | Usa fila/worker para processamento lento |
| 3 | Inclui health checks |
| 3 | Explica trade-offs da nova arquitetura |
| 2 | Evita overengineering desnecessario |

Nota maxima exige desenho ASCII ou diagrama claro.

## 4. Mapeamento AWS - 20 pontos

| Pontos | Criterio |
|---:|---|
| 4 | Mapeia compute/load balancer corretamente |
| 4 | Mapeia banco gerenciado corretamente |
| 4 | Mapeia fila/worker corretamente |
| 4 | Mapeia observabilidade corretamente |
| 4 | Explica pelo menos um trade-off por decisao |

Servicos alternativos sao aceitos se a justificativa for coerente.

## 5. Observabilidade - 10 pontos

| Pontos | Criterio |
|---:|---|
| 3 | Lista metricas uteis por endpoint/fluxo |
| 2 | Define logs estruturados com correlation_id |
| 2 | Define alertas acionaveis |
| 2 | Diferencia liveness de readiness |
| 1 | Evita alertas genericos demais |

## 6. Reflexao Feynman - 5 pontos

| Pontos | Criterio |
|---:|---|
| 2 | Usa linguagem simples |
| 2 | Preserva a ideia tecnica correta |
| 1 | Fica em ate 5 frases |

## Faixas de Nota

| Nota | Interpretacao |
|---:|---|
| 90-100 | Staff-level para este desafio inicial |
| 75-89 | Senior bom, com pequenos ajustes |
| 60-74 | Entende a ideia, mas falta rigor ou evidencia |
| 40-59 | Resposta superficial, muito opinativa |
| 0-39 | Nao diagnostica nem propoe arquitetura coerente |

## Erros Que Derrubam a Nota

- Propor Kubernetes como primeira solucao sem justificar.
- Propor Kafka para uma pizzaria pequena sem necessidade.
- Falar "usar microservicos" sem explicar limites e operacao.
- Nao calcular impacto financeiro.
- Nao diferenciar liveness/readiness.
- Nao citar nenhuma metrica.
- Adicionar cache como solucao para tudo sem explicar o dado cacheado.
