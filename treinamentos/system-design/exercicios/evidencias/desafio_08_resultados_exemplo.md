# Evidencias Exemplo: Desafio 08

## Auth Middleware

| Teste | Resultado |
|---|---|
| Cliente acessa `/perfil` | HTTP 200 |
| Cliente tenta `/admin/produtos` | HTTP 403 |
| Admin acessa `/admin/produtos` | HTTP 200 |
| Token expirado em `/perfil` | HTTP 401 |
| Sem token em `/perfil` | HTTP 401 |

## Multi-Tenancy

```text
Consulta segura por tenant-a retorna ord-001 e ord-002.
Tentativa de tenant-a ler ord-003 de tenant-b e bloqueada.
Consulta insegura sem tenant_id retorna ord-003 de tenant-b.
```

## Rate Limit

| Algoritmo | Leitura |
|---|---|
| Token bucket | permite burst curto e depois limita conforme reposicao |
| Sliding window | reduz abuso na fronteira entre janelas fixas |

## Diagnostico Provavel

```text
A fronteira principal nao e apenas autenticacao. O sistema precisa validar autorizacao por role,
tenant_id em toda query e limites de abuso em endpoints sensiveis.
```

## Controles Recomendados

- token assinado e com expiracao
- autorizacao no backend por role/policy
- tenant_id vindo do token/contexto confiavel
- filtro tenant_id obrigatorio em toda query
- rate limit no gateway e na aplicacao
- secrets fora do codigo e dos logs
- logs de auditoria com subject, tenant, action e decision
