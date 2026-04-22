# Desafio 08: Diagnostico de Fronteira de Confianca

## Contexto

Uma API possui autenticacao, mas houve suspeita de acesso indevido a rota administrativa e
vazamento entre tenants. Tambem ha endpoints sensiveis recebendo bursts sem protecao suficiente.

Seu trabalho e diagnosticar autenticacao, autorizacao, isolamento multi-tenant, rate limit e secrets.

## Como Executar

Caminho A: coleta local.

```bash
make lab8-auth-go
make lab8-rate-limit-go
make lab8-tenant-go
```

Caminho B: analise com evidencias prontas.

```text
exercicios/evidencias/desafio_08_resultados_exemplo.md
```

Use:

```text
exercicios/resposta_desafio_08_template.md
```

## Entrega

Crie `exercicios/resposta_desafio_08.md` respondendo:

### 1. AuthN e AuthZ

- token valido
- token expirado
- sem token
- role insuficiente
- rota administrativa

### 2. Multi-Tenancy

Explique:

- como a consulta segura protege tenant
- como a consulta insegura vaza dado
- de onde o tenant_id deve vir

### 3. Rate Limit

Compare token bucket e sliding window.

### 4. Proposta

Inclua:

- validacao no backend
- policies por role
- tenant_id obrigatorio em queries
- rate limit em gateway/app
- gestao de secrets
- logs de auditoria

### 5. Reflexao Feynman

Explique em ate 5 frases por que cracha valido nao significa que a pessoa pode entrar em qualquer
sala do predio.

## Restricoes

- Nao confie em autorizacao no frontend.
- Nao aceite tenant_id vindo livremente do cliente.
- Nao registre secrets em logs.
- Nao trate rate limit apenas como performance; ele tambem e controle de seguranca.

## Veja Tambem

- `exercicios/resposta_desafio_08_template.md`
- `exercicios/evidencias/desafio_08_resultados_exemplo.md`
- `exercicios/desafio_08_rubrica.md`
