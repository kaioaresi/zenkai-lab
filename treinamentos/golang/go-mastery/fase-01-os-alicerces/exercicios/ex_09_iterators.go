// Exercício 09 — Iterators: Range over Functions (Go 1.23+)
//
// Objetivo:
//   Explorar o sistema de iterators introduzido no Go 1.23, criando
//   iterators customizados usando o padrão iter.Seq e compondo-os
//   com a sintaxe for-range.
//
// Requisitos:
//   - Requer Go 1.23 ou superior
//   - Fibonacci: iterator infinito que produz a sequência de Fibonacci
//   - Intervalo: iterator que produz números de início até fim (exclusivo)
//   - Filtrar: iterator que recebe outro iterator e um predicado, produzindo
//     apenas os valores que satisfazem a condição
//   - Mapear: iterator que recebe outro iterator e transforma cada valor
//   - Tomar: iterator que limita outro iterator a no máximo N valores
//   - Todos devem funcionar com for-range e suportar break
//
// Saída esperada:
//   === Exercício: Iterators (Go 1.23+) ===
//
//   --- Fibonacci (primeiros 10) ---
//     0 1 1 2 3 5 8 13 21 34
//
//   --- Intervalo(1, 6) ---
//     1 2 3 4 5
//
//   --- Fibonacci pares (primeiros 5) ---
//     0 2 8 34 144
//
//   --- Fibonacci ao quadrado (primeiros 6) ---
//     0 1 1 4 9 25
//
//   --- Composição: pares do intervalo 1..20 multiplicados por 10 ---
//     20 40 60 80 100 120 140 160 180 200
//
// Dicas:
//   - iter.Seq[V] é definido como: func(yield func(V) bool)
//   - A função yield retorna false quando o consumidor faz break
//   - Sempre verifique o retorno de yield: if !yield(v) { return }
//   - Filtrar e Mapear recebem um iter.Seq e retornam outro iter.Seq
//   - Import necessário: "iter"
//
// Execute: go run ex_09_iterators.go

package main

import (
	"fmt"
	"iter"
)

// Fibonacci retorna um iterator infinito da sequência de Fibonacci.
// Produz: 0, 1, 1, 2, 3, 5, 8, 13, 21, 34, ...
func Fibonacci() iter.Seq[int] {
	// TODO: Retornar func(yield func(int) bool)
	// TODO: Inicializar a, b := 0, 1
	// TODO: Loop infinito: yield(a), depois a, b = b, a+b
	// TODO: Se yield retornar false, encerrar (return)

	return func(yield func(int) bool) {
		_ = yield
	}
}

// Intervalo retorna um iterator que produz números de início até fim (exclusivo).
// Intervalo(1, 5) produz: 1, 2, 3, 4
func Intervalo(inicio, fim int) iter.Seq[int] {
	// TODO: Retornar func(yield func(int) bool)
	// TODO: for i := inicio; i < fim; i++ { yield(i) }
	// TODO: Se yield retornar false, encerrar

	return func(yield func(int) bool) {
		_ = yield
	}
}

// Filtrar retorna um iterator que produz apenas os valores do iterator
// de entrada que satisfazem o predicado.
func Filtrar[V any](seq iter.Seq[V], predicado func(V) bool) iter.Seq[V] {
	// TODO: Retornar func(yield func(V) bool)
	// TODO: Iterar sobre seq usando for v := range seq
	// TODO: Se predicado(v) == true, chamar yield(v)
	// TODO: Se yield retornar false, encerrar (break + return)

	return func(yield func(V) bool) {
		_ = seq
		_ = predicado
		_ = yield
	}
}

// Mapear retorna um iterator que transforma cada valor do iterator
// de entrada usando a função fn.
func Mapear[V any, U any](seq iter.Seq[V], fn func(V) U) iter.Seq[U] {
	// TODO: Retornar func(yield func(U) bool)
	// TODO: Iterar sobre seq usando for v := range seq
	// TODO: Chamar yield(fn(v))
	// TODO: Se yield retornar false, encerrar (break + return)

	return func(yield func(U) bool) {
		_ = seq
		_ = fn
		_ = yield
	}
}

// Tomar retorna um iterator que produz no máximo n valores do iterator
// de entrada.
func Tomar[V any](seq iter.Seq[V], n int) iter.Seq[V] {
	// TODO: Retornar func(yield func(V) bool)
	// TODO: Manter contador de quantos valores já foram produzidos
	// TODO: Iterar sobre seq, incrementar contador, yield valor
	// TODO: Parar quando contador atingir n ou yield retornar false

	return func(yield func(V) bool) {
		_ = seq
		_ = n
		_ = yield
	}
}

func main() {
	fmt.Println("=== Exercício: Iterators (Go 1.23+) ===")

	// 1. Fibonacci: primeiros 10 valores
	fmt.Println("\n--- Fibonacci (primeiros 10) ---")
	fmt.Print("  ")
	for v := range Tomar(Fibonacci(), 10) {
		fmt.Printf("%d ", v)
	}
	fmt.Println()

	// 2. Intervalo simples
	fmt.Println("\n--- Intervalo(1, 6) ---")
	fmt.Print("  ")
	for v := range Intervalo(1, 6) {
		fmt.Printf("%d ", v)
	}
	fmt.Println()

	// 3. Composição: Fibonacci pares (primeiros 5)
	fmt.Println("\n--- Fibonacci pares (primeiros 5) ---")
	fmt.Print("  ")
	pares := Filtrar(Fibonacci(), func(n int) bool { return n%2 == 0 })
	for v := range Tomar(pares, 5) {
		fmt.Printf("%d ", v)
	}
	fmt.Println()

	// 4. Composição: Fibonacci ao quadrado (primeiros 6)
	fmt.Println("\n--- Fibonacci ao quadrado (primeiros 6) ---")
	fmt.Print("  ")
	quadrados := Mapear(Fibonacci(), func(n int) int { return n * n })
	for v := range Tomar(quadrados, 6) {
		fmt.Printf("%d ", v)
	}
	fmt.Println()

	// 5. Composição complexa: pares de 1..20 multiplicados por 10
	fmt.Println("\n--- Composição: pares do intervalo 1..20 multiplicados por 10 ---")
	fmt.Print("  ")
	resultado := Mapear(
		Filtrar(Intervalo(1, 21), func(n int) bool { return n%2 == 0 }),
		func(n int) int { return n * 10 },
	)
	for v := range resultado {
		fmt.Printf("%d ", v)
	}
	fmt.Println()
}
