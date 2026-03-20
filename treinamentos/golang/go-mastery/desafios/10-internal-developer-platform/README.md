# Desafio 10 - Internal Developer Platform

## Contexto

Você precisa construir uma API de plataforma interna que permita provisionar serviços, acompanhar deploys, consultar métricas e automatizar operações rotineiras para times de produto.

## Requisitos Obrigatórios

- API HTTP com autenticação e autorização
- catálogo de serviços
- workflow de provisionamento e deploy
- persistência de estado
- integração com pelo menos 2 adapters externos
- observabilidade com logs e métricas
- testes por camada
- Docker e CI/CD

## Requisitos Bônus

- filas assíncronas
- multi-tenant
- rate limiting
- trilha de auditoria
- runbooks automatizados

## Arquitetura Sugerida

- hexagonal/ports & adapters
- domínio separado de integração
- handlers finos
- services orientados a casos de uso

## Critérios de Avaliação

- arquitetura
- extensibilidade
- qualidade operacional
- cobertura de testes
