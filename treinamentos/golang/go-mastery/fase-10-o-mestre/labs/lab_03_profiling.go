// Lab 03 — Profiling e Performance em Go
// Objetivo: Demonstrar como usar pprof para CPU/memory profiling,
// escape analysis e tecnicas de otimizacao.
//
// Execute: go run lab_03_profiling.go
//
// Para profiling real:
//   go test -cpuprofile=cpu.prof -memprofile=mem.prof -bench=. .
//   go tool pprof cpu.prof

package main

import (
	"fmt"
	"runtime"
	"sort"
	"time"
)

// ============================================================
// 1. FUNCAO CPU-INTENSIVA (para profiling de CPU)
// ============================================================

// fibonacci calcula Fibonacci de forma recursiva (intencionalmente lento)
func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

// fibonacciMemo calcula Fibonacci com memoization (otimizado)
func fibonacciMemo(n int, memo map[int]int) int {
	if n <= 1 {
		return n
	}
	if v, ok := memo[n]; ok {
		return v
	}
	memo[n] = fibonacciMemo(n-1, memo) + fibonacciMemo(n-2, memo)
	return memo[n]
}

// sortLargeSlice gera e ordena um slice grande
func sortLargeSlice(size int) []int {
	data := make([]int, size)
	for i := range data {
		data[i] = size - i // ordem reversa
	}
	sort.Ints(data)
	return data
}

// ============================================================
// 2. FUNCAO MEMORY-INTENSIVA (para profiling de memoria)
// ============================================================

// allocateSlices faz muitas alocacoes no heap
func allocateSlices(count, size int) [][]byte {
	result := make([][]byte, count)
	for i := 0; i < count; i++ {
		result[i] = make([]byte, size)
		// Escrever para evitar otimizacao do compilador
		for j := range result[i] {
			result[i][j] = byte(j % 256)
		}
	}
	return result
}

// wasteMemory demonstra alocacoes desnecessarias
func wasteMemory() {
	var total int
	for i := 0; i < 10000; i++ {
		// Cada iteracao aloca um novo slice (ruim!)
		s := fmt.Sprintf("item-%d", i)
		total += len(s)
	}
	_ = total
}

// ============================================================
// 3. ESCAPE ANALYSIS — O que vai para heap vs stack
// ============================================================

// staysOnStack — variavel NAO escapa (stack, rapido)
func staysOnStack() int {
	x := 42 // x fica na stack
	return x // retorna COPIA
}

// escapesToHeap — variavel ESCAPA para heap (mais lento)
func escapesToHeap() *int {
	x := 42  // x precisa ir para heap
	return &x // retorna PONTEIRO — x deve sobreviver a funcao
}

// interfaceEscape — interfaces podem causar escape
func interfaceEscape() {
	x := 42
	// Ao converter para interface{}, x pode escapar para heap
	var i interface{} = x
	_ = i
}

// ============================================================
// 4. METRICAS DE RUNTIME
// ============================================================

// printMemStats imprime estatisticas de memoria
func printMemStats(label string) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("  [%s]\n", label)
	fmt.Printf("    Alloc (em uso):     %6d KB\n", m.Alloc/1024)
	fmt.Printf("    TotalAlloc (total): %6d KB\n", m.TotalAlloc/1024)
	fmt.Printf("    Sys (do SO):        %6d KB\n", m.Sys/1024)
	fmt.Printf("    NumGC (coletas):    %6d\n", m.NumGC)
	fmt.Printf("    Goroutines:         %6d\n", runtime.NumGoroutine())
}

// benchmark mede tempo de execucao
func benchmark(name string, fn func()) {
	start := time.Now()
	fn()
	elapsed := time.Since(start)
	fmt.Printf("  %-30s %v\n", name, elapsed)
}

func main() {
	fmt.Println("=== Profiling e Performance em Go ===\n")

	// ============================================================
	// CPU PROFILING
	// ============================================================
	fmt.Println("--- 1. Benchmark: CPU-Intensivo ---")
	benchmark("fibonacci(35) recursivo:", func() {
		fibonacci(35)
	})

	benchmark("fibonacci(35) memoizado:", func() {
		memo := make(map[int]int)
		fibonacciMemo(35, memo)
	})

	benchmark("sort 1M elementos:", func() {
		sortLargeSlice(1_000_000)
	})

	// ============================================================
	// MEMORY PROFILING
	// ============================================================
	fmt.Println("\n--- 2. Metricas de Memoria ---")
	runtime.GC()
	printMemStats("Antes das alocacoes")

	_ = allocateSlices(1000, 1024) // 1000 slices de 1KB = ~1MB
	printMemStats("Apos alocar 1MB")

	runtime.GC()
	printMemStats("Apos GC")

	// ============================================================
	// ESCAPE ANALYSIS
	// ============================================================
	fmt.Println("\n--- 3. Escape Analysis ---")
	fmt.Println(`
  Para ver decisoes do compilador:
    go build -gcflags='-m' ./...

  Exemplos:

  func staysOnStack() int {
      x := 42
      return x    // x NAO escapa — fica na stack
  }

  func escapesToHeap() *int {
      x := 42
      return &x   // x ESCAPA para heap — precisa sobreviver
  }

  Regras gerais:
  - Ponteiros retornados         -> escapam para heap
  - Valores em interfaces        -> podem escapar
  - Closures capturando vars     -> podem escapar
  - Slices crescendo (append)    -> podem realocar no heap
  - Valores grandes (>64KB)      -> heap

  Por que importa:
  - Stack = automatico, rapido, sem GC
  - Heap = precisa de GC, mais lento
  - Menos escapes = menos pressao no GC = melhor performance
`)

	// ============================================================
	// PPROF — COMO USAR
	// ============================================================
	fmt.Println("--- 4. Usando pprof ---")
	fmt.Println(`
  # Para servidores HTTP, adicione no import:
  import _ "net/http/pprof"

  # E inicie o servidor de profiling:
  go func() {
      log.Println(http.ListenAndServe("localhost:6060", nil))
  }()

  # Comandos de profiling:

  # CPU profile (30 segundos)
  go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

  # Memory profile (heap)
  go tool pprof http://localhost:6060/debug/pprof/heap

  # Goroutine profile
  go tool pprof http://localhost:6060/debug/pprof/goroutine

  # Visualizar no browser (interativo)
  go tool pprof -http=:8081 cpu.prof

  # Em testes:
  go test -cpuprofile=cpu.prof -memprofile=mem.prof -bench=. .
  go tool pprof cpu.prof

  # Dentro do pprof interativo:
  (pprof) top10        # Top 10 funcoes mais custosas
  (pprof) list funcNome # Ver codigo com anotacoes
  (pprof) web          # Abrir grafo no browser
`)

	// ============================================================
	// DICAS DE OTIMIZACAO
	// ============================================================
	fmt.Println("--- 5. Dicas de Otimizacao ---")
	fmt.Println(`
  1. Prealocacao de slices:
     // Ruim: cresce dinamicamente
     var s []int
     for i := 0; i < 10000; i++ { s = append(s, i) }

     // Bom: prealoca capacidade
     s := make([]int, 0, 10000)
     for i := 0; i < 10000; i++ { s = append(s, i) }

  2. strings.Builder para concatenacao:
     // Ruim: cada + aloca nova string
     s := ""
     for i := 0; i < 10000; i++ { s += "x" }

     // Bom: buffer interno
     var sb strings.Builder
     for i := 0; i < 10000; i++ { sb.WriteString("x") }

  3. sync.Pool para objetos temporarios:
     var bufPool = sync.Pool{
         New: func() any { return new(bytes.Buffer) },
     }
     buf := bufPool.Get().(*bytes.Buffer)
     defer bufPool.Put(buf)

  4. Evitar interface{} quando possivel (causa escape)

  5. Usar -race em testes, NUNCA em producao
     go test -race ./...
`)

	fmt.Println("---------------------------------------------")
	fmt.Println("PONTO CHAVE:")
	fmt.Println("  Primeiro: medir com pprof (nao adivinhar!)")
	fmt.Println("  Escape analysis: go build -gcflags='-m' ./...")
	fmt.Println("  Stack = rapido, Heap = GC = mais lento")
	fmt.Println("  Prealocacao e sync.Pool sao as otimizacoes mais comuns")
}
