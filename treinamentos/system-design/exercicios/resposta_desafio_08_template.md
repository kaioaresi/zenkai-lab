# Resposta Desafio 08: Diagnostico de Fronteira de Confianca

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

## 1. Evidencias Coletadas

| Teste | Resultado | Interpretacao |
|---|---|---|
| Token valido em `/perfil` |  |  |
| Cliente em `/admin/*` |  |  |
| Admin em `/admin/*` |  |  |
| Token expirado |  |  |
| Sem token |  |  |

## 2. Multi-Tenancy

Consulta segura:

```text

```

Consulta insegura:

```text

```

Fonte confiavel do tenant:

```text

```

## 3. Rate Limit

| Algoritmo | Beneficio | Risco/limite | Onde usar |
|---|---|---|---|
| Token bucket |  |  |  |
| Sliding window |  |  |  |

## 4. Diagnostico

Falha principal:

```text

```

Evidencias:

- 
- 
- 

## 5. Proposta

Policies:

```text

```

Tenant isolation:

```text

```

Rate limit:

```text

```

Secrets e auditoria:

```text

```

## 6. Reflexao Feynman

```text

```

## 7. Versao de Entrevista (20-40 segundos)

Fale como se estivesse em entrevista internacional. Precisa conter contexto, escala,
decisao e trade-off.

```text

```
