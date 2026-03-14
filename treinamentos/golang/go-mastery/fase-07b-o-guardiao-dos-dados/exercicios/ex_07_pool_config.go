// Exercicio 07 — Connection Pool: Configuracao e Monitoramento
// Dificuldade: Medio
//
// OBJETIVO:
// Configurar o connection pool do database/sql para diferentes cenários
// e monitorar seu comportamento com db.Stats().
//
// SETUP: go get github.com/mattn/go-sqlite3
//
// REQUISITOS:
// 1. Definir struct PoolConfig com campos:
//    - MaxOpenConns int
//    - MaxIdleConns int
//    - ConnMaxLifetime time.Duration
//    - ConnMaxIdleTime time.Duration
//
// 2. Implementar funções:
//    - applyPoolConfig(db *sql.DB, cfg PoolConfig)
//      → Aplicar todas as configurações do pool
//    - printStats(db *sql.DB, label string)
//      → Imprimir db.Stats() formatado (OpenConnections, InUse, Idle,
//        WaitCount, WaitDuration, MaxIdleClosed, MaxLifetimeClosed)
//    - simulateLoad(db *sql.DB, workers int, queriesPerWorker int) time.Duration
//      → Simular carga concorrente: cada worker executa N queries
//      → Retornar duração total da simulação
//    - compareConfigs(db *sql.DB, configs []PoolConfig)
//      → Executar a mesma carga com diferentes configurações
//      → Imprimir comparação de performance e stats
//
// 3. Definir pelo menos 3 configurações para comparar:
//    - "Conservador": MaxOpen=5, MaxIdle=2, Lifetime=1min
//    - "Balanceado": MaxOpen=25, MaxIdle=5, Lifetime=5min
//    - "Agressivo": MaxOpen=50, MaxIdle=25, Lifetime=15min
//
// 4. Demonstrar no main():
//    - Criar tabela simples para queries
//    - Executar simulação com cada configuração
//    - Mostrar stats após cada simulação
//    - Comparar WaitCount entre as configurações
//    - Mostrar guidelines de configuração para produção
//
// SAÍDA ESPERADA (exemplo):
//   === Exercicio 07 — Connection Pool ===
//
//   --- Config: Conservador (MaxOpen=5, MaxIdle=2) ---
//   Simulando 20 workers x 50 queries...
//   Duracao: 250ms
//   Stats: Open=5, InUse=0, Idle=2, WaitCount=187
//
//   --- Config: Balanceado (MaxOpen=25, MaxIdle=5) ---
//   Simulando 20 workers x 50 queries...
//   Duracao: 120ms
//   Stats: Open=20, InUse=0, Idle=5, WaitCount=0
//
//   --- Config: Agressivo (MaxOpen=50, MaxIdle=25) ---
//   Simulando 20 workers x 50 queries...
//   Duracao: 115ms
//   Stats: Open=20, InUse=0, Idle=20, WaitCount=0
//
//   --- Comparacao ---
//   Conservador: 250ms, WaitCount=187 ← goroutines esperaram por conexão!
//   Balanceado:  120ms, WaitCount=0   ← sem espera
//   Agressivo:   115ms, WaitCount=0   ← sem espera (pool maior que necessário)
//
//   --- Guidelines ---
//   - SEMPRE configure MaxOpenConns em produção (default 0 = ilimitado!)
//   - MaxIdleConns < MaxOpenConns
//   - ConnMaxLifetime: 5-15 min (menor que timeout do banco)
//   - Monitore WaitCount — se crescer, aumente MaxOpenConns
//   - Exporte db.Stats() como métricas (ex: Prometheus)
//
// DICA:
// - db.SetMaxOpenConns(n) limita conexões simultâneas
// - db.SetMaxIdleConns(n) limita conexões ociosas no pool
// - db.SetConnMaxLifetime(d) fecha conexões depois de um tempo
// - db.Stats().WaitCount indica quantas goroutines tiveram que esperar
// - Use sync.WaitGroup para coordenar os workers na simulação

package main

import "fmt"

// PoolConfig define a configuração de um connection pool
type PoolConfig struct {
	Name            string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime int // em segundos, para simplificar
	ConnMaxIdleTime int // em segundos, para simplificar
}

// TODO: Implemente applyPoolConfig(db, cfg)
// Aplica SetMaxOpenConns, SetMaxIdleConns, SetConnMaxLifetime, SetConnMaxIdleTime

// TODO: Implemente printStats(db, label)
// Leia db.Stats() e imprima: OpenConnections, InUse, Idle, WaitCount, WaitDuration

// TODO: Implemente simulateLoad(db, workers, queriesPerWorker) time.Duration
// Crie N goroutines, cada uma executando M queries simples (ex: SELECT 1)
// Use sync.WaitGroup e retorne a duração total

// TODO: Implemente compareConfigs(db, configs)
// Para cada config: aplicar config, resetar stats (reconectar ou aceitar acumulação),
// rodar simulação, imprimir resultados

func main() {
	fmt.Println("=== Exercicio 07 — Connection Pool ===")
	fmt.Println("Implemente configuração e monitoramento do pool")
	// TODO: Abrir banco SQLite in-memory
	// TODO: Criar tabela simples (ex: items com id e valor)
	// TODO: Popular tabela com dados para queries
	// TODO: Definir 3 configurações (Conservador, Balanceado, Agressivo)
	// TODO: Executar compareConfigs
	// TODO: Mostrar guidelines de produção
}
