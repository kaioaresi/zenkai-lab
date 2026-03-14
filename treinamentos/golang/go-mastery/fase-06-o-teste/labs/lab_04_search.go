// Lab 04 — Benchmark: Comparando Implementações de Busca
// Objetivo: Usar benchmarks para medir e comparar performance
//
// Execute os testes: go test -v lab_04_search.go lab_04_search_test.go
// Execute benchmarks: go test -bench=. -benchmem lab_04_search.go lab_04_search_test.go

package main

import (
	"fmt"
	"sort"
)

// ============================================================
// 1. Busca LINEAR — O(n)
// ============================================================
// Percorre item por item até encontrar o alvo
func LinearSearch(data []int, target int) int {
	for i, v := range data {
		if v == target {
			return i
		}
	}
	return -1
}

// ============================================================
// 2. Busca BINÁRIA — O(log n)
// ============================================================
// Requer dados ordenados. Divide o espaço de busca pela metade a cada passo.
func BinarySearch(data []int, target int) int {
	low, high := 0, len(data)-1

	for low <= high {
		mid := low + (high-low)/2

		switch {
		case data[mid] == target:
			return mid
		case data[mid] < target:
			low = mid + 1
		default:
			high = mid - 1
		}
	}

	return -1
}

// ============================================================
// 3. Busca por MAP — O(1) amortizado
// ============================================================
// Pré-processa os dados em um mapa para lookup instantâneo
func BuildSearchMap(data []int) map[int]int {
	m := make(map[int]int, len(data))
	for i, v := range data {
		m[v] = i
	}
	return m
}

func MapSearch(m map[int]int, target int) int {
	if idx, ok := m[target]; ok {
		return idx
	}
	return -1
}

// ============================================================
// Helpers
// ============================================================

// GenerateSortedData gera um slice ordenado de 0 a n-1
func GenerateSortedData(n int) []int {
	data := make([]int, n)
	for i := range data {
		data[i] = i * 2 // Valores pares: 0, 2, 4, 6, ...
	}
	return data
}

// ============================================================
// main — demonstração e comparação informal
// ============================================================
func main() {
	fmt.Println("=== Lab 04 — Benchmark de Busca ===")
	fmt.Println("Este lab é focado em BENCHMARKS. Use:")
	fmt.Println("  go test -bench=. -benchmem lab_04_search.go lab_04_search_test.go")
	fmt.Println()

	sizes := []int{100, 1000, 10000}

	for _, size := range sizes {
		data := GenerateSortedData(size)
		target := data[size-1] // Pior caso para linear: último elemento
		searchMap := BuildSearchMap(data)

		fmt.Printf("--- Tamanho: %d ---\n", size)
		fmt.Printf("  LinearSearch: idx=%d\n", LinearSearch(data, target))
		fmt.Printf("  BinarySearch: idx=%d\n", BinarySearch(data, target))
		fmt.Printf("  MapSearch:    idx=%d\n", MapSearch(searchMap, target))

		// Usar sort.SearchInts da stdlib para comparação
		idx := sort.SearchInts(data, target)
		fmt.Printf("  sort.SearchInts: idx=%d\n", idx)
		fmt.Println()
	}

	fmt.Println("Execute os benchmarks para ver a diferença real de performance!")
	fmt.Println("  go test -bench=. -benchmem lab_04_search.go lab_04_search_test.go")
}
