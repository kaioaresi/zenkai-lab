# Desafio 09 - Chaos Testing Tool

## Contexto

Sua equipe quer uma ferramenta para executar experimentos de falha controlados em serviços internos e registrar resultados para game days.

## Requisitos Obrigatórios

- cenários de falha definidos em YAML
- injeção de latência, erro HTTP e indisponibilidade
- execução controlada por contexto e timeout
- relatório final com resultado por cenário
- testes cobrindo mecanismos de falha

## Requisitos Bônus

- integração com métricas
- modo dry-run
- comparação antes/depois do experimento
- dashboard de histórico

## Arquitetura Sugerida

- engine de cenários
- fault injectors por tipo
- coletor de evidências separado da execução

## Critérios de Avaliação

- segurança operacional
- capacidade de repetição dos testes
- qualidade do relatório
