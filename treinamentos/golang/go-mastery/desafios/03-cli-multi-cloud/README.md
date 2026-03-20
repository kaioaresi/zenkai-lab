# Desafio 03 - CLI Multi-Cloud

## Contexto

Sua empresa opera em AWS e GCP. Você precisa entregar uma CLI única para listar VMs, consultar custos e checar a saúde de serviços, independentemente do provider.

## Requisitos Obrigatórios

- CLI com Cobra e subcomandos por provider
- port única para operações como `ListVMs`, `GetCost` e `HealthCheck`
- adapters distintos por cloud
- configuração com Viper e profiles
- output em JSON, YAML e tabela
- testes com fakes para os adapters

## Requisitos Bônus

- shell completion
- cache local com TTL
- plugin system para novos providers
- modo interativo

## Arquitetura Sugerida

- ports para operações multi-cloud
- adapters por provider
- camada de formatter separada da lógica de negócio
- profiles em `~/.multicloud/`

## Critérios de Avaliação

- qualidade da abstração multi-cloud
- UX da CLI
- facilidade para adicionar novos providers
