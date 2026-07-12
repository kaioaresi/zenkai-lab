# ADR-0001 — Stack oficial do Level I

- **Status:** Accepted
- **Date:** 2026-07-12

## Context

O Level I precisa de um caminho único, local, documentado e simples para estudantes com programação básica. A stack deve suportar HTTP, contrato, persistência, cache, proxy, testes e carga sem antecipar orquestração distribuída.

## Decision drivers

- execução em macOS e Linux;
- tipagem e feedback rápido para iniciantes;
- ecossistema documentado;
- testes rápidos;
- imagens oficiais para ambiente reproduzível;
- baixo custo operacional local.

## Considered options

1. TypeScript/Node.js/Fastify.
2. Go/net-http or framework lightweight.
3. Python/FastAPI.

## Decision

Adotar como caminho oficial:

- Node.js 24.17.0 LTS in the reference container;
- TypeScript 5.9.3;
- Fastify 5.10.0;
- Vitest 4.1.10;
- SQLite, Redis, Nginx, Docker Compose, OpenAPI e k6 nos módulos em que seus pré-requisitos forem ensinados.

Outras linguagens são permitidas para portfólio, mas não substituem a validação do caminho oficial.

## Consequences

### Positive

- uma linguagem entre aplicação, scripts e testes;
- Fastify fornece logs estruturados, request ID, schema e injeção de requests para testes;
- TypeScript torna contratos e erros de integração visíveis cedo;
- execução local e em container.

### Negative

- npm adiciona cadeia de dependências;
- estudantes precisam compreender JavaScript assíncrono;
- versões recentes exigem uma política explícita de atualização.

## Revisit triggers

- dependência essencial perde suporte no Node LTS escolhido;
- clean install deixa de ser reproduzível;
- turma piloto demonstra que a stack impede, em vez de apoiar, os objetivos de System Design.

## Validation

Lockfile versionado, `npm run verify`, teste nativo e validação com a imagem oficial Node 24.
