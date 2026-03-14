// Exercício 02 — Benchmark de Busca de Strings
// Dificuldade: Médio
//
// OBJETIVO:
// Implementar 3 funções de busca de string e criar benchmarks para comparar.
//
// REQUISITOS:
// 1. Implementar 3 funções de busca (abaixo)
// 2. Criar ex_02_benchmark_busca_test.go com benchmarks
// 3. Usar b.ResetTimer() após setup
// 4. Comparar com -benchmem para ver alocações
//
// Execute: go test -bench=. -benchmem ex_02_benchmark_busca.go ex_02_benchmark_busca_test.go

package main

import "fmt"

// ============================================================
// 1. BuscaLinear — percorre o slice procurando a string
// ============================================================
func BuscaLinear(dados []string, alvo string) int {
	// TODO: Implemente busca linear
	// Retorna o índice ou -1 se não encontrou
	return -1
}

// ============================================================
// 2. BuscaMapa — usa map[string]int para lookup O(1)
// ============================================================
func ConstruirIndice(dados []string) map[string]int {
	// TODO: Construa um mapa de string→índice
	return nil
}

func BuscaMapa(indice map[string]int, alvo string) int {
	// TODO: Busca no mapa, retorna índice ou -1
	return -1
}

// ============================================================
// 3. BuscaComContains — usa strings.Contains em cada elemento
// ============================================================
func BuscaParcial(dados []string, substr string) []string {
	// TODO: Retorna todos os elementos que contêm substr
	return nil
}

// GerarDados gera N strings para teste
func GerarDados(n int) []string {
	dados := make([]string, n)
	for i := range dados {
		dados[i] = fmt.Sprintf("item-%05d", i)
	}
	return dados
}

func main() {
	fmt.Println("=== Exercício 02 — Benchmark de Busca de Strings ===")
	fmt.Println("1. Implemente as 3 funções de busca neste arquivo")
	fmt.Println("2. Crie ex_02_benchmark_busca_test.go com benchmarks")
	fmt.Println()
	fmt.Println("Execute:")
	fmt.Println("  go test -bench=. -benchmem ex_02_benchmark_busca.go ex_02_benchmark_busca_test.go")
}
