// Exercício 05 — Map, Filter, Reduce com Closures
//
// Objetivo:
//   Implementar as funções funcionais Map, Filter e Reduce usando
//   closures e slices de interface{} (any). Sem generics!
//   (Generics serão explorados na Fase 02)
//
// Requisitos:
//   - MapInts: transforma []int em []int aplicando uma função
//   - FilterInts: filtra []int mantendo elementos que satisfazem predicado
//   - ReduceInts: reduz []int a um único int com acumulador
//   - MapStrings: transforma []string em []string aplicando uma função
//   - FilterStrings: filtra []string mantendo elementos que satisfazem predicado
//
// Saída esperada:
//   Números:    [1 2 3 4 5 6 7 8 9 10]
//   Dobros:     [2 4 6 8 10 12 14 16 18 20]
//   Pares:      [2 4 6 8 10]
//   Soma:       55
//   Nomes:      [Alice Bob Charlie]
//   Maiúsculos: [ALICE BOB CHARLIE]
//   Longos:     [Alice Charlie]
//
// Dicas:
//   - Cada função recebe um slice tipado e uma closure
//   - MapInts: func MapInts(items []int, fn func(int) int) []int
//   - FilterInts usa func(int) bool como predicado
//   - ReduceInts precisa de valor inicial: func ReduceInts(items []int, init int, fn func(int, int) int) int
//   - Observe a repetição: na Fase 02 você verá como generics eliminam isso!
//
// Execute: go run ex_05_funcional.go

package main

import (
	"fmt"
	"strings"
)

// MapInts transforma cada elemento de um slice de int usando a função fn
func MapInts(items []int, fn func(int) int) []int {
	// TODO: Criar slice de resultado com mesmo tamanho
	// TODO: Iterar e aplicar fn a cada elemento
	// TODO: Retornar resultado
	result := make([]int, len(items))

	for i, v := range items {
		result[i] = fn(v)
	}

	return result
}

// FilterInts retorna elementos int que satisfazem o predicado
func FilterInts(items []int, predicado func(int) bool) []int {
	// TODO: Criar slice de resultado (vazio, sem tamanho pré-definido)
	// TODO: Iterar e adicionar ao resultado se predicado(item) == true
	// TODO: Retornar resultado

	var slice []int

	for _, v := range items {
		if predicado(v) {
			slice = append(slice, v)
		}
	}

	return slice
}

// ReduceInts reduz um slice de int a um único valor usando acumulador
func ReduceInts(items []int, inicial int, fn func(int, int) int) int {
	// TODO: Começar com valor inicial
	// TODO: Iterar aplicando fn(acumulador, item)
	// TODO: Retornar acumulador final

	soma := inicial
	for _, v := range items {
		soma += fn(inicial, v)
	}

	return soma
}

// MapStrings transforma cada elemento de um slice de string usando a função fn
func MapStrings(items []string, fn func(string) string) []string {
	// TODO: Criar slice de resultado com mesmo tamanho
	// TODO: Iterar e aplicar fn a cada elemento
	// TODO: Retornar resultado
	var sliceS []string
	for _, w := range items {
		sliceS = append(sliceS, fn(w))
	}

	return sliceS
}

// FilterStrings retorna elementos string que satisfazem o predicado
func FilterStrings(items []string, predicado func(string) bool) []string {
	// TODO: Criar slice de resultado (vazio, sem tamanho pré-definido)
	// TODO: Iterar e adicionar ao resultado se predicado(item) == true
	// TODO: Retornar resultado
	var sliceS []string
	for _, w := range items {
		if predicado(w) {
			sliceS = append(sliceS, w)
		}
	}

	return sliceS
}

func main() {
	fmt.Println("=== Exercício: Map, Filter, Reduce ===")

	// Teste com números
	numeros := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Printf("  Números:    %v\n", numeros)

	dobros := MapInts(numeros, func(n int) int { return n * 2 })
	fmt.Printf("  Dobros:     %v\n", dobros)

	soma := ReduceInts(numeros, 0, func(acc, n int) int { return acc + n })
	fmt.Printf("  Soma:       %d\n", soma)

	pares := FilterInts(numeros, func(n int) bool { return n%2 == 0 })
	fmt.Printf("  Pares:      %v\n", pares)

	// // Teste com strings
	fmt.Println()
	nomes := []string{"Alice", "Bob", "Charlie"}
	fmt.Printf("  Nomes:      %v\n", nomes)

	maiusculos := MapStrings(nomes, func(s string) string { return strings.ToUpper(s) })
	fmt.Printf("  Maiúsculos: %v\n", maiusculos)

	longos := FilterStrings(nomes, func(s string) bool { return len(s) > 3 })
	fmt.Printf("  Longos:     %v\n", longos)

	// Reflexão: note como precisamos de funções separadas para int e string.
	// Na Fase 02, você aprenderá generics e poderá escrever UMA única função
	// Map[T, U] que funciona para qualquer tipo!
}
