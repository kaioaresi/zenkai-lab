// Lab 03 — Connection Pool com database/sql
// Objetivo: Demonstrar configuração e monitoramento do pool
// de conexões que o database/sql gerencia automaticamente.
//
// SETUP: go get github.com/mattn/go-sqlite3
// Execute: go run lab_03_pool.go

package main

import (
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// ============================================================
// 1. CONFIGURAÇÃO DO POOL
// ============================================================

func configurePool(db *sql.DB) {
	// MaxOpenConns — máximo de conexões abertas (ativas + ociosas)
	// Default: 0 (ilimitado) — PERIGOSO em produção!
	db.SetMaxOpenConns(25)

	// MaxIdleConns — máximo de conexões ociosas mantidas no pool
	// Default: 2 — pode ser baixo para alto tráfego
	db.SetMaxIdleConns(5)

	// ConnMaxLifetime — tempo máximo de vida de uma conexão
	// Após expirar, a conexão é fechada e removida do pool
	// Útil para balanceamento de carga e conexões stale
	db.SetConnMaxLifetime(5 * time.Minute)

	// ConnMaxIdleTime — tempo máximo que uma conexão ociosa fica no pool
	// Após expirar sem uso, a conexão é fechada
	db.SetConnMaxIdleTime(1 * time.Minute)
}

// ============================================================
// 2. MONITORAMENTO DO POOL
// ============================================================

func printPoolStats(db *sql.DB, label string) {
	stats := db.Stats()
	fmt.Printf("  [%s] Pool Stats:\n", label)
	fmt.Printf("    OpenConnections: %d  (total de conexões abertas agora)\n", stats.OpenConnections)
	fmt.Printf("    InUse:          %d  (conexões sendo usadas)\n", stats.InUse)
	fmt.Printf("    Idle:           %d  (conexões ociosas no pool)\n", stats.Idle)
	fmt.Printf("    WaitCount:      %d  (goroutines que esperaram por conexão)\n", stats.WaitCount)
	fmt.Printf("    WaitDuration:   %v  (tempo total de espera)\n", stats.WaitDuration)
	fmt.Printf("    MaxIdleClosed:  %d  (conexões fechadas por MaxIdleConns)\n", stats.MaxIdleClosed)
	fmt.Printf("    MaxLifeClosed:  %d  (conexões fechadas por ConnMaxLifetime)\n", stats.MaxLifetimeClosed)
	fmt.Printf("    MaxIdleTimeClosed: %d (conexões fechadas por ConnMaxIdleTime)\n", stats.MaxIdleTimeClosed)
}

// ============================================================
// 3. SIMULAÇÃO DE CARGA
// ============================================================

func simulateLoad(db *sql.DB, concurrency int, queries int) {
	var wg sync.WaitGroup

	start := time.Now()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for j := 0; j < queries; j++ {
				// Cada query pega uma conexão do pool
				var result int
				err := db.QueryRow("SELECT ? + ?", workerID, j).Scan(&result)
				if err != nil {
					log.Printf("Worker %d: erro: %v", workerID, err)
					return
				}

				// Simular processamento
				time.Sleep(1 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
	elapsed := time.Since(start)

	fmt.Printf("  %d workers x %d queries = %d total em %v\n",
		concurrency, queries, concurrency*queries, elapsed.Round(time.Millisecond))
}

// ============================================================
// 4. DEMONSTRAÇÃO DE LIMITES DO POOL
// ============================================================

func demonstratePoolLimits(db *sql.DB) {
	// Configurar pool muito pequeno para demonstrar espera
	db.SetMaxOpenConns(3) // Apenas 3 conexões
	db.SetMaxIdleConns(1)

	fmt.Println("  Pool configurado: MaxOpen=3, MaxIdle=1")
	fmt.Println("  Executando 10 goroutines simultâneas...")

	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make(map[int]time.Duration)

	start := time.Now()

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			queryStart := time.Now()

			// Esta query vai "segurar" a conexão por 50ms
			var val int
			err := db.QueryRow("SELECT ?", id).Scan(&val)
			if err != nil {
				log.Printf("Goroutine %d: %v", id, err)
				return
			}
			time.Sleep(50 * time.Millisecond) // Simula processamento lento

			elapsed := time.Since(queryStart)
			mu.Lock()
			results[id] = elapsed
			mu.Unlock()
		}(i)
	}

	wg.Wait()
	totalElapsed := time.Since(start)

	// Mostrar quem esperou mais
	for id, dur := range results {
		waited := ""
		if dur > 60*time.Millisecond {
			waited = " <-- esperou por conexão"
		}
		fmt.Printf("    Goroutine %2d: %v%s\n", id, dur.Round(time.Millisecond), waited)
	}
	fmt.Printf("  Tempo total: %v\n", totalElapsed.Round(time.Millisecond))
}

// ============================================================
// GUIDELINES DE PRODUÇÃO
// ============================================================

func printGuidelines() {
	fmt.Println(`
  GUIDELINES DE POOL PARA PRODUCAO:

  MaxOpenConns:
    - PostgreSQL: 25-50 (max_connections padrão = 100)
    - MySQL: 25-50 (max_connections padrão = 151)
    - Regra: N_conns = N_CPU_cores * 2 + N_disks
    - NUNCA deixe ilimitado (0) em produção!

  MaxIdleConns:
    - 5-10 para aplicações com tráfego constante
    - Menor que MaxOpenConns
    - Conexões ociosas consomem memória

  ConnMaxLifetime:
    - 5-15 minutos
    - Menor que wait_timeout do banco
    - Ajuda no balanceamento de carga

  ConnMaxIdleTime:
    - 1-5 minutos
    - Libera conexões sem uso

  MONITORAMENTO:
    - Exporte db.Stats() como métricas Prometheus
    - Alerte se WaitCount crescer
    - Alerte se MaxLifetimeClosed for muito alto`)
}

// ============================================================
// DEMONSTRAÇÃO
// ============================================================

func main() {
	fmt.Println("=== Lab 03 — Connection Pool ===\n")

	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 1. Estado inicial (defaults)
	fmt.Println("--- 1. Estado Inicial (defaults) ---")
	printPoolStats(db, "Default")

	// 2. Configurar pool
	fmt.Println("\n--- 2. Configurar Pool ---")
	configurePool(db)
	fmt.Println("  MaxOpenConns: 25")
	fmt.Println("  MaxIdleConns: 5")
	fmt.Println("  ConnMaxLifetime: 5min")
	fmt.Println("  ConnMaxIdleTime: 1min")

	// 3. Simulação de carga leve
	fmt.Println("\n--- 3. Carga Leve (5 workers x 10 queries) ---")
	simulateLoad(db, 5, 10)
	printPoolStats(db, "Após carga leve")

	// 4. Simulação de carga pesada
	fmt.Println("\n--- 4. Carga Pesada (20 workers x 20 queries) ---")
	simulateLoad(db, 20, 20)
	printPoolStats(db, "Após carga pesada")

	// 5. Demonstrar limites do pool
	fmt.Println("\n--- 5. Pool Pequeno (demonstrar espera) ---")
	demonstratePoolLimits(db)
	printPoolStats(db, "Pool pequeno")

	// 6. Guidelines
	fmt.Println("\n--- 6. Guidelines de Produção ---")
	printGuidelines()

	fmt.Println("\n" + "─────────────────────────────────────────────────")
	fmt.Println("PONTOS CHAVE:")
	fmt.Println("  database/sql gerencia o pool AUTOMATICAMENTE")
	fmt.Println("  SEMPRE configure MaxOpenConns em produção")
	fmt.Println("  db.Stats() é sua janela para o pool")
	fmt.Println("  Exporte stats como métricas para monitoramento")
	fmt.Println("  Pool pequeno demais = goroutines esperando")
	fmt.Println("  Pool grande demais = muitas conexões no banco")
}
