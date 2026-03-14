// Lab 03 — Generics em Go (1.18+)
// Objetivo: Entender type parameters, constraints e structs genéricos
//
// Execute: go run lab_03_generics.go

package main

import (
	"fmt"
	"strings"
)

// ============================================================
// 1. FUNÇÃO GENÉRICA BÁSICA — Contains
// ============================================================

// Contains verifica se um slice contém um elemento
// comparable é uma constraint built-in: suporta == e !=
func Contains[T comparable](slice []T, alvo T) bool {
	for _, item := range slice {
		if item == alvo {
			return true
		}
	}
	return false
}

// ============================================================
// 2. FUNÇÕES GENÉRICAS — Map e Filter
// ============================================================

// Map transforma cada elemento de []T em []U
func Map[T any, U any](items []T, fn func(T) U) []U {
	resultado := make([]U, len(items))
	for i, item := range items {
		resultado[i] = fn(item)
	}
	return resultado
}

// Filter retorna elementos que satisfazem o predicado
func Filter[T any](items []T, pred func(T) bool) []T {
	var resultado []T
	for _, item := range items {
		if pred(item) {
			resultado = append(resultado, item)
		}
	}
	return resultado
}

// Reduce acumula elementos em um valor único
func Reduce[T any, U any](items []T, inicial U, fn func(U, T) U) U {
	acc := inicial
	for _, item := range items {
		acc = fn(acc, item)
	}
	return acc
}

// ============================================================
// 3. TYPE CONSTRAINTS — Customizadas
// ============================================================

// Number é uma constraint que aceita tipos numéricos
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Soma calcula a soma de um slice de qualquer tipo numérico
func Soma[T Number](nums []T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

// Min retorna o menor valor de um slice
func Min[T Number](nums []T) T {
	if len(nums) == 0 {
		var zero T
		return zero
	}
	min := nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
	}
	return min
}

// Max retorna o maior valor de um slice
func Max[T Number](nums []T) T {
	if len(nums) == 0 {
		var zero T
		return zero
	}
	max := nums[0]
	for _, n := range nums[1:] {
		if n > max {
			max = n
		}
	}
	return max
}

// ============================================================
// 4. CONSTRAINT COM ~ (underlying types)
// ============================================================

// Moeda é um tipo baseado em float64
type Moeda float64

// Metros é um tipo baseado em float64
type Metros float64

// Idade é um tipo baseado em int
type Idade int

// ~float64 na constraint Number permite usar Moeda e Metros!
// Sem ~, apenas float64 literal seria aceito.

// ============================================================
// 5. STRUCT GENÉRICO — Stack[T]
// ============================================================

// Stack é uma pilha genérica (LIFO)
type Stack[T any] struct {
	items []T
}

// Push adiciona elemento no topo
func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pop remove e retorna o elemento do topo
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	topo := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return topo, true
}

// Peek retorna o elemento do topo sem remover
func (s *Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

// Tamanho retorna o número de elementos
func (s *Stack[T]) Tamanho() int {
	return len(s.items)
}

// Vazia verifica se a pilha está vazia
func (s *Stack[T]) Vazia() bool {
	return len(s.items) == 0
}

// String retorna representação textual
func (s *Stack[T]) String() string {
	return fmt.Sprintf("Stack%v (topo → base)", s.items)
}

// ============================================================
// 6. STRUCT GENÉRICO — Pair e Result
// ============================================================

// Pair armazena dois valores de tipos diferentes
type Pair[T any, U any] struct {
	First  T
	Second U
}

// NewPair é um constructor genérico
func NewPair[T any, U any](first T, second U) Pair[T, U] {
	return Pair[T, U]{First: first, Second: second}
}

// Result representa sucesso ou erro (inspirado em Rust)
type Result[T any] struct {
	Value T
	Err   error
	ok    bool
}

// Ok cria um Result de sucesso
func Ok[T any](value T) Result[T] {
	return Result[T]{Value: value, ok: true}
}

// Fail cria um Result de erro
func Fail[T any](err error) Result[T] {
	return Result[T]{Err: err, ok: false}
}

// IsOk verifica se o resultado é sucesso
func (r Result[T]) IsOk() bool {
	return r.ok
}

// Unwrap retorna o valor ou panic se erro
func (r Result[T]) Unwrap() T {
	if !r.ok {
		panic(fmt.Sprintf("Unwrap em Result com erro: %v", r.Err))
	}
	return r.Value
}

// UnwrapOr retorna o valor ou um fallback
func (r Result[T]) UnwrapOr(fallback T) T {
	if !r.ok {
		return fallback
	}
	return r.Value
}

func main() {
	fmt.Println("=== Generics em Go ===\n")

	// ============================================================
	// 1. Contains genérico
	// ============================================================
	fmt.Println("--- 1. Contains ---")

	inteiros := []int{1, 2, 3, 4, 5}
	fmt.Printf("  Contains(%v, 3) = %t\n", inteiros, Contains(inteiros, 3))
	fmt.Printf("  Contains(%v, 9) = %t\n", inteiros, Contains(inteiros, 9))

	nomes := []string{"Go", "Rust", "Python"}
	fmt.Printf("  Contains(%v, \"Go\") = %t\n", nomes, Contains(nomes, "Go"))
	fmt.Printf("  Contains(%v, \"Java\") = %t\n", nomes, Contains(nomes, "Java"))

	// ============================================================
	// 2. Map, Filter, Reduce
	// ============================================================
	fmt.Println("\n--- 2. Map, Filter, Reduce ---")

	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Printf("  Original: %v\n", nums)

	dobros := Map(nums, func(n int) int { return n * 2 })
	fmt.Printf("  Map(*2):  %v\n", dobros)

	pares := Filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Printf("  Filter(par): %v\n", pares)

	soma := Reduce(nums, 0, func(acc, n int) int { return acc + n })
	fmt.Printf("  Reduce(soma): %d\n", soma)

	// Map com mudança de tipo: []int → []string
	strs := Map(nums, func(n int) string { return fmt.Sprintf("#%d", n) })
	fmt.Printf("  Map(string): %v\n", strs)

	// ============================================================
	// 3. Custom constraints (Number)
	// ============================================================
	fmt.Println("\n--- 3. Custom Constraints ---")

	ints := []int{5, 2, 8, 1, 9, 3}
	fmt.Printf("  ints: Soma=%d, Min=%d, Max=%d\n",
		Soma(ints), Min(ints), Max(ints))

	floats := []float64{3.14, 2.71, 1.41, 1.73}
	fmt.Printf("  floats: Soma=%.2f, Min=%.2f, Max=%.2f\n",
		Soma(floats), Min(floats), Max(floats))

	// ============================================================
	// 4. ~type (underlying types)
	// ============================================================
	fmt.Println("\n--- 4. Underlying Types (~) ---")

	// Funciona porque Number usa ~float64, não apenas float64
	precos := []Moeda{19.99, 29.99, 49.99, 9.99}
	total := Soma(precos)
	fmt.Printf("  Moeda: total = %.2f\n", float64(total))

	distancias := []Metros{100, 200, 50, 150}
	totalDist := Soma(distancias)
	fmt.Printf("  Metros: total = %.0f\n", float64(totalDist))

	idades := []Idade{25, 30, 22, 28}
	somaIdades := Soma(idades)
	fmt.Printf("  Idade: soma = %d, média = %d\n",
		int(somaIdades), int(somaIdades)/len(idades))

	// ============================================================
	// 5. Stack genérica
	// ============================================================
	fmt.Println("\n--- 5. Stack[T] ---")

	// Stack de inteiros
	var intStack Stack[int]
	intStack.Push(10)
	intStack.Push(20)
	intStack.Push(30)
	fmt.Printf("  %s\n", &intStack)

	if v, ok := intStack.Pop(); ok {
		fmt.Printf("  Pop: %d, restam: %d\n", v, intStack.Tamanho())
	}

	if v, ok := intStack.Peek(); ok {
		fmt.Printf("  Peek: %d (não remove)\n", v)
	}

	// Stack de strings
	var strStack Stack[string]
	strStack.Push("primeiro")
	strStack.Push("segundo")
	strStack.Push("terceiro")
	fmt.Printf("  %s\n", &strStack)

	for !strStack.Vazia() {
		v, _ := strStack.Pop()
		fmt.Printf("  Pop: %q\n", v)
	}

	// ============================================================
	// 6. Pair e Result
	// ============================================================
	fmt.Println("\n--- 6. Pair e Result ---")

	par := NewPair("Go", 2009)
	fmt.Printf("  Pair: %s foi criada em %d\n", par.First, par.Second)

	coordenada := NewPair(3.14, 2.71)
	fmt.Printf("  Pair: (%.2f, %.2f)\n", coordenada.First, coordenada.Second)

	// Result pattern
	r1 := Ok(42)
	fmt.Printf("  Result Ok: %d, IsOk=%t\n", r1.Unwrap(), r1.IsOk())

	r2 := Fail[int](fmt.Errorf("não encontrado"))
	fmt.Printf("  Result Fail: valor=%d (fallback), IsOk=%t\n",
		r2.UnwrapOr(-1), r2.IsOk())

	fmt.Println("\n" + strings.Repeat("─", 55))
	fmt.Println("Lição: Generics eliminam duplicação sem perder type safety.")
	fmt.Println("Use comparable para ==, ~ para underlying types.")
	fmt.Println("Structs genéricos (Stack[T]) criam containers reutilizáveis.")
}
