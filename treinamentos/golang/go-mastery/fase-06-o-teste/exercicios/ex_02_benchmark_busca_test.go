// Exercício 02 — Benchmark de Busca de Strings (ESQUELETO)
//
// TODO: Implemente os benchmarks abaixo para comparar as 3 buscas.
//
// Execute: go test -bench=. -benchmem ex_02_benchmark_busca.go ex_02_benchmark_busca_test.go

package main

import "testing"

// TODO: Implemente benchmarks para cada tipo de busca
// Use tamanhos: 100, 1000, 10000

func BenchmarkBuscaLinear(b *testing.B) {
	// TODO: Gere dados, escolha um alvo (pior caso: último elemento)
	// Use b.ResetTimer() após setup
	// Loop b.N vezes chamando BuscaLinear
}

func BenchmarkBuscaMapa(b *testing.B) {
	// TODO: Gere dados, construa o índice (mapa)
	// Use b.ResetTimer() após setup do mapa
	// Loop b.N vezes chamando BuscaMapa
}

func BenchmarkBuscaMapa_ComConstrucao(b *testing.B) {
	// TODO: Mesma coisa mas INCLUINDO o custo de ConstruirIndice
	// Para comparar: quando vale a pena construir o mapa?
}

func BenchmarkBuscaParcial(b *testing.B) {
	// TODO: Busca parcial (substring)
	// Use b.ResetTimer() após setup
	// Loop b.N vezes chamando BuscaParcial
}

// TODO: (Bônus) Crie sub-benchmarks com b.Run para diferentes tamanhos
// func BenchmarkComparacao(b *testing.B) {
//     sizes := []int{100, 1000, 10000}
//     for _, size := range sizes {
//         b.Run(fmt.Sprintf("Linear_%d", size), func(b *testing.B) { ... })
//         b.Run(fmt.Sprintf("Mapa_%d", size), func(b *testing.B) { ... })
//     }
// }
