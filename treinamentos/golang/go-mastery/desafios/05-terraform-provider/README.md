# Desafio 05 - Terraform Provider Custom

## Contexto

Sua empresa possui uma API interna para times e projetos. Você precisa expor essa API como provider Terraform para permitir gestão declarativa.

## Requisitos Obrigatórios

- provider com 2 resources: `team` e `project`
- 2 data sources: `teams` e `projects`
- CRUD completo
- import support
- acceptance tests
- documentação gerada com `tfplugindocs`

## Requisitos Bônus

- nested blocks para membros de time
- plan modifiers
- validators customizados
- modo debug

## Arquitetura Sugerida

- Terraform Plugin Framework
- client HTTP separado do resource logic
- models de state/plan claros
- testes de aceitação pequenos e objetivos

## Critérios de Avaliação

- aderência ao framework
- legibilidade do schema
- qualidade dos testes
