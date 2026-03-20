# Desafio 01 - Mini System Analyzer

> Versão indexada do desafio clássico em [../../desafio-final/](../../desafio-final/).

## Contexto

Construir uma ferramenta CLI + API que coleta, analisa e reporta informações do sistema operacional, aplicando concorrência, arquitetura hexagonal, middleware HTTP, configuração e observabilidade.

## Requisitos Obrigatórios

- CLI com Cobra: `scan`, `serve`, `version`
- collectors para CPU, memória, disco, processos e rede
- execução concorrente com `context`, `channels`, `WaitGroup` e acesso thread-safe ao store
- REST API com `chi`
- arquitetura hexagonal
- configuração com Viper
- logging estruturado com Zap
- testes com `httptest` e `go test -race`
- Dockerfile multi-stage e Makefile
- CI com lint, test e build

## Requisitos Bônus

- request-scoped logger
- métricas Prometheus
- perfis de scan
- WebSocket para progresso em tempo real

## Arquitetura Sugerida

```text
sysanalyzer/
├── cmd/
├── internal/api/
├── internal/collector/
├── internal/config/
├── internal/util/
├── Makefile
├── Dockerfile
└── .github/workflows/ci.yml
```

## Critérios de Avaliação

Use os mesmos 10 critérios descritos em [../../avaliacao/README.md](../../avaliacao/README.md).

## Referência

Para a especificação detalhada completa, consulte [../../desafio-final/README.md](../../desafio-final/README.md).
