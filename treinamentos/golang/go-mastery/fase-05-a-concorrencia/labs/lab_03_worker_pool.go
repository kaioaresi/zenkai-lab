// Lab 03 — Worker Pool Pattern
// Objetivo: Implementar pool de workers para processamento concorrente
// Este é um dos patterns mais usados em Go e presente no infra-vision-analyzer
//
// Execute: go run lab_03_worker_pool.go

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Job representa uma unidade de trabalho
type Job struct {
	ID   int
	Data string
}

// Result representa o resultado de um job processado
type Result struct {
	JobID      int
	WorkerID   int
	Output     string
	Duration   time.Duration
}

// worker é uma goroutine que processa jobs continuamente
func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		inicio := time.Now()

		// Simula processamento (tempo variável)
		duracao := time.Duration(rand.Intn(500)+100) * time.Millisecond
		time.Sleep(duracao)

		// Produz resultado
		results <- Result{
			JobID:    job.ID,
			WorkerID: id,
			Output:   fmt.Sprintf("Processado: %s", job.Data),
			Duration: time.Since(inicio),
		}
	}

	fmt.Printf("  [Worker %d] Finalizando (channel de jobs fechou)\n", id)
}

func main() {
	fmt.Println("=== Worker Pool Pattern ===\n")

	const (
		numWorkers = 3
		numJobs    = 10
	)

	// Channels
	jobs := make(chan Job, numJobs)       // Buffer para todos os jobs
	results := make(chan Result, numJobs) // Buffer para todos os resultados

	// ============================================================
	// 1. Iniciar Workers
	// ============================================================
	var wg sync.WaitGroup
	fmt.Printf("Iniciando %d workers...\n", numWorkers)

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	// ============================================================
	// 2. Enviar Jobs
	// ============================================================
	fmt.Printf("Enviando %d jobs...\n\n", numJobs)

	for j := 1; j <= numJobs; j++ {
		jobs <- Job{
			ID:   j,
			Data: fmt.Sprintf("tarefa-%d", j),
		}
	}
	close(jobs) // Sinaliza que não há mais jobs

	// ============================================================
	// 3. Coletar Resultados (em goroutine separada)
	// ============================================================
	go func() {
		wg.Wait()      // Espera todos workers terminarem
		close(results) // Fecha channel de resultados
	}()

	// ============================================================
	// 4. Processar Resultados
	// ============================================================
	fmt.Println("Resultados:")
	fmt.Println("─────────────────────────────────────────────────")
	fmt.Printf("%-6s %-10s %-25s %s\n", "Job", "Worker", "Output", "Duração")
	fmt.Println("─────────────────────────────────────────────────")

	totalDuracao := time.Duration(0)
	count := 0

	for r := range results {
		fmt.Printf("%-6d %-10d %-25s %v\n", r.JobID, r.WorkerID, r.Output, r.Duration)
		totalDuracao += r.Duration
		count++
	}

	fmt.Println("─────────────────────────────────────────────────")
	fmt.Printf("Total: %d jobs processados\n", count)
	fmt.Printf("Tempo total de processamento: %v\n", totalDuracao)
	fmt.Printf("(Em sequencial levaria: %v)\n", totalDuracao)
	fmt.Printf("Workers usados: %d\n", numWorkers)
}
