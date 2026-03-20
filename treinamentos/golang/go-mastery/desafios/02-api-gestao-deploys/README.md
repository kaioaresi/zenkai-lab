# Desafio 02 - REST API de Gestão de Deploys

## Contexto

Sua equipe precisa de uma API interna para rastrear deploys em `dev`, `staging` e `prod`, consultar histórico, fazer rollback e inspecionar o estado atual de cada serviço.

## Requisitos Obrigatórios

- CRUD de deploys com filtros por ambiente, status e intervalo de datas
- operação de rollback que reativa o deploy anterior
- autenticação JWT
- persistência em SQLite ou Postgres
- middleware de logging, recovery e request ID
- testes de service e handler com cobertura alvo de 80%+
- Dockerfile multi-stage

## Requisitos Bônus

- webhook pós-deploy
- métricas Prometheus
- rate limiting
- audit log por usuário

## Arquitetura Sugerida

- `chi` para roteamento
- repository pattern
- services separados de handlers
- DTOs para request/response
- custom errors com mapeamento consistente para HTTP

## Critérios de Avaliação

- consistência REST
- rollback correto e seguro
- separação entre domínio, persistência e HTTP
- qualidade dos testes
