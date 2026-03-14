// Lab 04 — Benchmark: Testes e Benchmarks de Busca
// Objetivo: Aprender testing.B para benchmarks e comparação de performance
//
// Execute testes: go test -v lab_04_search.go lab_04_search_test.go
// Execute benchmarks: go test -bench=. -benchmem lab_04_search.go lab_04_search_test.go
// Benchmark específico: go test -bench=BenchmarkLinear -benchmem lab_04_search.go lab_04_search_test.go
// Com mais iterações: go test -bench=. -benchmem -count=5 lab_04_search.go lab_04_search_test.go

package main

import "testing"

// ============================================================
// Testes de corretude (garantir que as buscas funcionam)
// ============================================================

func TestLinearSearch(t *testing.T) {
	data := []int{2, 4, 6, 8, 10}

	tests := []struct {
		name     string
		target   int
		expected int
	}{
		{"primeiro", 2, 0},
		{"meio", 6, 2},
		{"último", 10, 4},
		{"não existe", 5, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LinearSearch(data, tt.target); got != tt.expected {
				t.Errorf("LinearSearch(%v, %d) = %d; esperado %d", data, tt.target, got, tt.expected)
			}
		})
	}
}

func TestBinarySearch(t *testing.T) {
	data := []int{2, 4, 6, 8, 10}

	tests := []struct {
		name     string
		target   int
		expected int
	}{
		{"primeiro", 2, 0},
		{"meio", 6, 2},
		{"último", 10, 4},
		{"não existe", 5, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BinarySearch(data, tt.target); got != tt.expected {
				t.Errorf("BinarySearch(%v, %d) = %d; esperado %d", data, tt.target, got, tt.expected)
			}
		})
	}
}

func TestMapSearch(t *testing.T) {
	data := []int{2, 4, 6, 8, 10}
	m := BuildSearchMap(data)

	tests := []struct {
		name     string
		target   int
		expected int
	}{
		{"primeiro", 2, 0},
		{"meio", 6, 2},
		{"último", 10, 4},
		{"não existe", 5, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MapSearch(m, tt.target); got != tt.expected {
				t.Errorf("MapSearch(m, %d) = %d; esperado %d", tt.target, got, tt.expected)
			}
		})
	}
}

// ============================================================
// Benchmarks — medem performance real
// ============================================================
// Convenção: Benchmark + Nome
// O parâmetro é *testing.B (B de Benchmark)
// b.N é o número de iterações (Go ajusta automaticamente)

// --- Benchmark com tamanho fixo (10.000 elementos) ---

func BenchmarkLinearSearch_10k(b *testing.B) {
	data := GenerateSortedData(10000)
	target := data[9999] // Pior caso: último elemento

	// b.ResetTimer() reinicia o timer após o setup
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		LinearSearch(data, target)
	}
}

func BenchmarkBinarySearch_10k(b *testing.B) {
	data := GenerateSortedData(10000)
	target := data[9999]

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		BinarySearch(data, target)
	}
}

func BenchmarkMapSearch_10k(b *testing.B) {
	data := GenerateSortedData(10000)
	target := data[9999]
	m := BuildSearchMap(data) // Pré-processa o mapa

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		MapSearch(m, target)
	}
}

// --- Benchmark incluindo custo de construção do mapa ---

func BenchmarkMapSearch_10k_WithBuild(b *testing.B) {
	data := GenerateSortedData(10000)
	target := data[9999]

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		m := BuildSearchMap(data) // Inclui custo de construção
		MapSearch(m, target)
	}
}

// ============================================================
// Sub-benchmarks — comparar diferentes tamanhos
// ============================================================

func BenchmarkLinearSearch(b *testing.B) {
	sizes := []struct {
		name string
		size int
	}{
		{"100", 100},
		{"1000", 1000},
		{"10000", 10000},
		{"100000", 100000},
	}

	for _, s := range sizes {
		data := GenerateSortedData(s.size)
		target := data[s.size-1]

		// b.Run cria sub-benchmarks (aparece como BenchmarkLinearSearch/100, etc.)
		b.Run(s.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				LinearSearch(data, target)
			}
		})
	}
}

func BenchmarkBinarySearch(b *testing.B) {
	sizes := []struct {
		name string
		size int
	}{
		{"100", 100},
		{"1000", 1000},
		{"10000", 10000},
		{"100000", 100000},
	}

	for _, s := range sizes {
		data := GenerateSortedData(s.size)
		target := data[s.size-1]

		b.Run(s.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				BinarySearch(data, target)
			}
		})
	}
}

func BenchmarkMapSearch(b *testing.B) {
	sizes := []struct {
		name string
		size int
	}{
		{"100", 100},
		{"1000", 1000},
		{"10000", 10000},
		{"100000", 100000},
	}

	for _, s := range sizes {
		data := GenerateSortedData(s.size)
		target := data[s.size-1]
		m := BuildSearchMap(data)

		b.Run(s.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				MapSearch(m, target)
			}
		})
	}
}
