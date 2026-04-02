# Labs em Go

Versoes em Go dos artefatos de codigo do treinamento `treinamentos/system-design/`.

## Como rodar

```bash
cd treinamentos/system-design/labs-golang
go mod download   # necessario para os labs Redis da fase 7

# labs HTTP
go run lab_00_monolito.go
go run lab_01_sincrono.go
go run lab_01_assincrono.go
go run lab_02_strong_consistency.go
go run lab_02_eventual_consistency.go

# benchmarks / simulacoes
go run lab_00_load_test.go
go run lab_01_comparacao.go
go run lab_02_comparacao.go
go run lab_03_escudo.go
go run lab_04_benchmark.go
go run lab_06_cache.go
```

## Mapa

| Fase | Python | Go |
|---|---|---|
| 0 | `lab_00_monolito.py`, `lab_00_load_test.py` | `lab_00_monolito.go`, `lab_00_load_test.go` |
| 1 | `lab_01_sincrono.py`, `lab_01_assincrono.py`, `lab_01_comparacao.py` | `lab_01_sincrono.go`, `lab_01_assincrono.go`, `lab_01_comparacao.go` |
| 2 | `lab_02_strong_consistency.py`, `lab_02_eventual_consistency.py`, `lab_02_comparacao.py` | `lab_02_strong_consistency.go`, `lab_02_eventual_consistency.go`, `lab_02_comparacao.go` |
| 3 | `lab_03_escudo.py` | `lab_03_escudo.go` |
| 4 | `lab_04_app.py`, `lab_04_benchmark.py` | `lab_04_app.go`, `lab_04_benchmark.go` |
| 5 | `lab_05_cap_theorem.py`, `lab_05_cap_test.py` | `lab_05_cap_theorem.go`, `lab_05_cap_test.go` |
| 6 | `lab_06_cache.py` | `lab_06_cache.go` |
| 7 | `lab_07_session_store.py`, `lab_07_pubsub.py`, `lab_07_leaderboard.py`, `lab_07_rate_limiter.py`, `lab_07_mini_cdn.py` | `lab_07_session_store.go`, `lab_07_pubsub.go`, `lab_07_leaderboard.go`, `lab_07_rate_limiter.go`, `lab_07_mini_cdn.go` |
