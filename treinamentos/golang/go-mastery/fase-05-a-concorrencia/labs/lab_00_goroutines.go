// Lab 00 — Goroutines e WaitGroup
// Objetivo: Entender goroutines e sincronização básica
//
// Execute: go run lab_00_goroutines.go

package main

import (
	"fmt"
	"sync"
	"time"
)

// simulaTrabalho simula uma operação que leva tempo
func simulaTrabalho(id int, duracao time.Duration, wg *sync.WaitGroup) {
	defer wg.Done() // Marca como concluída quando terminar

	fmt.Printf("[Worker %d] Iniciando (vai levar %v)...\n", id, duracao)
	time.Sleep(duracao) // Simula trabalho
	fmt.Printf("[Worker %d] Concluído!\n", id)
}

func main() {
	fmt.Println("=== Goroutines + WaitGroup ===\n")

	// ============================================================
	// 1. SEM goroutines (sequencial)
	// ============================================================
	fmt.Println("--- Sequencial ---")
	inicio := time.Now()

	for i := 1; i <= 3; i++ {
		fmt.Printf("[Tarefa %d] Processando...\n", i)
		time.Sleep(500 * time.Millisecond)
		fmt.Printf("[Tarefa %d] Pronto!\n", i)
	}

	fmt.Printf("Sequencial levou: %v\n\n", time.Since(inicio))

	// ============================================================
	// 2. COM goroutines (concorrente)
	// ============================================================
	fmt.Println("--- Concorrente ---")
	inicio = time.Now()

	var wg sync.WaitGroup

	tarefas := []struct {
		id      int
		duracao time.Duration
	}{
		{1, 300 * time.Millisecond},
		{2, 500 * time.Millisecond},
		{3, 200 * time.Millisecond},
		{4, 400 * time.Millisecond},
		{5, 100 * time.Millisecond},
	}

	for _, t := range tarefas {
		wg.Add(1) // +1 para cada goroutine
		go simulaTrabalho(t.id, t.duracao, &wg)
	}

	wg.Wait() // Espera TODAS terminarem

	fmt.Printf("Concorrente levou: %v\n\n", time.Since(inicio))

	// ============================================================
	// 3. Closures em goroutines — HISTÓRICO e BEST PRACTICE
	// ============================================================
	fmt.Println("--- Closures em Goroutines ---")

	// HISTÓRICO (pré-Go 1.22):
	// Antes do Go 1.22, a variável do loop era compartilhada entre
	// todas as iterações. Isso causava um bug clássico onde todas
	// as goroutines capturavam a MESMA variável por referência,
	// e ao executar, todas viam o último valor do loop.
	//
	// A partir do Go 1.22+, cada iteração do loop cria uma NOVA
	// variável, eliminando esse bug. Como este treinamento usa
	// Go 1.24+, o código abaixo funciona corretamente.
	fmt.Println("\nGo 1.22+: cada iteração tem sua própria variável:")
	var wg2 sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			// Go 1.22+: i é per-iteration, cada goroutine vê seu próprio valor
			// Go <1.22: TODAS veriam i=5 (bug clássico!)
			fmt.Printf("  i=%d\n", i)
		}()
	}
	wg2.Wait()

	// BEST PRACTICE: passar como parâmetro
	// Mesmo com o fix do Go 1.22+, passar a variável como parâmetro
	// continua sendo uma boa prática porque:
	// 1. Torna a intenção explícita (código auto-documentado)
	// 2. Garante compatibilidade com versões anteriores do Go
	// 3. Evita surpresas quando a closure captura variáveis mutáveis
	fmt.Println("\nBest practice (parâmetro explícito — funciona em QUALQUER versão):")
	var wg3 sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg3.Add(1)
		go func(n int) { // Recebe cópia do valor
			defer wg3.Done()
			fmt.Printf("  n=%d\n", n)
		}(i) // Passa i como argumento
	}
	wg3.Wait()

	// DICA: Em versões anteriores ao Go 1.22, `go run -race` detectava
	// o bug de closure como uma race condition na variável do loop.
	// Mesmo no Go 1.24+, sempre use `go run -race` para detectar
	// outros tipos de race conditions no seu código.
	fmt.Println("\nDica: Use 'go run -race' para detectar race conditions!")
}
