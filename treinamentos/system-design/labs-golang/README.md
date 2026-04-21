# Labs em Go

Versoes em Go dos artefatos de codigo do treinamento `treinamentos/system-design/`.

## Como rodar

Cada lab fica em seu proprio diretorio com seu `go.mod`.

```bash
cd treinamentos/system-design/labs-golang

# labs HTTP
go run ./lab_00_monolito
go run ./lab_01_sincrono
go run ./lab_01_assincrono
go run ./lab_02_strong_consistency
go run ./lab_02_eventual_consistency

# benchmarks / simulacoes
go run ./lab_00_load_test
go run ./lab_01_comparacao
go run ./lab_02_comparacao
go run ./lab_03_escudo
go run ./lab_04_benchmark
go run ./lab_06_cache

# seguranca e observabilidade
go run ./lab_08_auth_middleware
go run ./lab_08_rate_limiter
go run ./lab_08_multi_tenant
go run ./lab_09_structured_logging
go run ./lab_09_tracing
go run ./lab_09_metricas
```

## Mapa

| Fase | Python | Go |
|---|---|---|
| 0 | `lab_00_monolito.py`, `lab_00_load_test.py` | `lab_00_monolito/`, `lab_00_load_test/` |
| 1 | `lab_01_sincrono.py`, `lab_01_assincrono.py`, `lab_01_comparacao.py` | `lab_01_sincrono/`, `lab_01_assincrono/`, `lab_01_comparacao/` |
| 2 | `lab_02_strong_consistency.py`, `lab_02_eventual_consistency.py`, `lab_02_comparacao.py` | `lab_02_strong_consistency/`, `lab_02_eventual_consistency/`, `lab_02_comparacao/` |
| 3 | `lab_03_escudo.py` | `lab_03_escudo/` |
| 4 | `lab_04_app.py`, `lab_04_benchmark.py` | `lab_04_app/`, `lab_04_benchmark/` |
| 5 | `lab_05_cap_theorem.py`, `lab_05_cap_test.py` | `lab_05_cap_theorem/`, `lab_05_cap_test/` |
| 6 | `lab_06_cache.py` | `lab_06_cache/` |
| 7 | `lab_07_session_store.py`, `lab_07_pubsub.py`, `lab_07_leaderboard.py`, `lab_07_rate_limiter.py`, `lab_07_mini_cdn.py` | `lab_07_session_store/`, `lab_07_pubsub/`, `lab_07_leaderboard/`, `lab_07_rate_limiter/`, `lab_07_mini_cdn/` |
| 8 | - | `lab_08_auth_middleware/`, `lab_08_rate_limiter/`, `lab_08_multi_tenant/` |
| 9 | - | `lab_09_metricas/`, `lab_09_structured_logging/`, `lab_09_tracing/` |
