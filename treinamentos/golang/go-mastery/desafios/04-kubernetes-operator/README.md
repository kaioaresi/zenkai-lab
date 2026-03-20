# Desafio 04 - Kubernetes Operator

## Contexto

Sua plataforma precisa de um operator que gerencie recursos `ManagedApp`. Quando alguém cria um `ManagedApp`, o operator deve provisionar `Deployment`, `Service`, `HPA` e `Ingress`.

## Requisitos Obrigatórios

- CRD `ManagedApp` com `image`, `replicas`, `port` e `host`
- reconciler com create/update/delete idempotente
- owner references
- finalizers para cleanup
- status conditions (`Available`, `Progressing`, `Degraded`)
- testes com `envtest`
- empacotamento via Docker

## Requisitos Bônus

- validating webhook
- métricas do operator
- leader election
- multi-namespace watch

## Arquitetura Sugerida

- `controller-runtime`
- reconciler pequeno e orientado a helpers
- atualização explícita de status
- predicates para reduzir ruído

## Critérios de Avaliação

- correção do loop de reconciliação
- idempotência
- tratamento de deleção e cleanup
