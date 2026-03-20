# Desafio 07 - Pipeline CI/CD Engine

## Contexto

Sua equipe quer uma engine de pipelines interna em Go capaz de executar estágios declarativos, controlar concorrência e relatar status em tempo real.

## Requisitos Obrigatórios

- parser de pipeline em YAML
- execução por estágios e jobs
- worker pool configurável
- retries, timeout e cancelamento com `context`
- persistência de status em memória ou banco
- API ou CLI para acompanhar execução
- testes de concorrência e cenários de falha

## Requisitos Bônus

- DAG de dependências
- templates reutilizáveis
- WebSocket para progresso
- plugins de executor

## Arquitetura Sugerida

- scheduler separado dos executores
- modelo de pipeline imutável durante execução
- logs e eventos por job

## Critérios de Avaliação

- robustez da concorrência
- clareza do modelo de execução
- resiliência a falhas
