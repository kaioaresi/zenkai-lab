# Resposta Desafio 08: Diagnostico de Fronteira de Confianca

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
