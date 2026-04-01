// Exercício 06 — Fibonacci com Memoização via Closure
//
// Objetivo:
//   Implementar Fibonacci de duas formas e comparar performance:
//   1. Recursivo ingênuo (lento, exponencial)
//   2. Com memoização usando closure (rápido, linear)
//
// Requisitos:
//   - fibNaive: recursão simples sem cache
//   - fibMemo: retorna closure com cache interno (map[int]int)
//   - Medir tempo de execução de ambos
//   - Demonstrar a diferença para n=40
//
// Saída esperada:
//   fibNaive(10)  = 55         (tempo: ~Xμs)
//   fibMemo(10)   = 55         (tempo: ~Xμs)
//   fibNaive(40)  = 102334155  (tempo: ~Xs — LENTO!)
//   fibMemo(40)   = 102334155  (tempo: ~Xμs — RÁPIDO!)
//   fibMemo(100)  = 3736710778780434371 (impossível sem memo!)
//
// Dicas:
//   - fibNaive: return fibNaive(n-1) + fibNaive(n-2)
//   - fibMemo: use map[int]int como cache dentro da closure
//   - A closure deve se referenciar recursivamente (declare a variável antes)
//   - Use time.Now() e time.Since() para medir
//
// Execute: go run ex_06_fibonacci.go

package main

import (
	"fmt"
	"time"
)

// fibNaive calcula fibonacci recursivamente (sem otimização)
func fibNaive(n int) int {
	// TODO: Caso base: n <= 1 → retornar n
	// TODO: Caso recursivo: fibNaive(n-1) + fibNaive(n-2)
	if n <= 1 {
		return n
	}

	return fibNaive(n-1) + fibNaive(n-2)
}

// novoFibMemo retorna uma closure com memoização interna
func novoFibMemo() func(int) int {
	// TODO: 1. Criar cache: cache := map[int]int{}

	// TODO: 2. Declarar a variável da função ANTES de definir
	//       (necessário para recursão em closure)
	//       var fib func(int) int

	// TODO: 3. Definir a função com memoização:
	//       fib = func(n int) int {
	//           if resultado, ok := cache[n]; ok { return resultado }
	//           if n <= 1 { return n }
	//           cache[n] = fib(n-1) + fib(n-2)
	//           return cache[n]
	//       }

	// TODO: 4. Retornar fib

	cache := make(map[int]int)
	var fib func(int) int

	fib = func(n int) int {
		if resultado, ok := cache[n]; ok {
			return resultado
		}
		if n <= 1 {
			return n
		}
		cache[n] = fib(n-1) + fib(n-2)
		return cache[n]
	}

	return fib
}

func main() {
	fmt.Println("=== Exercício: Fibonacci com Memoização ===")

	fib := novoFibMemo()

	// Teste básico
	fmt.Println("--- Primeiros 15 números ---")
	for i := 0; i < 15; i++ {
		fmt.Printf("  fib(%2d) = %d\n", i, fib(i))
	}

	// Comparação de performance
	fmt.Println("\n--- Comparação de Performance ---")

	// fibNaive para valores pequenos
	start := time.Now()
	r1 := fibNaive(30)
	d1 := time.Since(start)
	fmt.Printf("  fibNaive(30) = %-12d (tempo: %v)\n", r1, d1)

	// fibMemo para valores pequenos
	fibM := novoFibMemo() // cache novo
	start = time.Now()
	r2 := fibM(30)
	d2 := time.Since(start)
	fmt.Printf("  fibMemo(30)  = %-12d (tempo: %v)\n", r2, d2)

	// fibMemo para valores grandes (impossível com naive!)
	start = time.Now()
	r3 := fibM(80)
	d3 := time.Since(start)
	fmt.Printf("  fibMemo(80)  = %-20d (tempo: %v)\n", r3, d3)

	fmt.Println("\n  Nota: fibNaive(80) levaria ANOS para calcular!")
}
