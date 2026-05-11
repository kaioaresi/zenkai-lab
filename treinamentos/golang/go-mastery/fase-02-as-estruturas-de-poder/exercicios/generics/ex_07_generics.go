// Exercício 07 — Funções Utilitárias Genéricas
//
// Objetivo:
//   Implementar uma coleção de funções utilitárias genéricas reutilizáveis.
//
// Requisitos:
//   - Contains[T comparable]: verificar se slice contém elemento
//   - Map[T, U]: transformar []T em []U
//   - Filter[T]: filtrar slice por predicado
//   - Reduce[T, U]: acumular slice em valor único
//   - Unique[T comparable]: remover duplicatas
//   - GroupBy[T, K comparable]: agrupar por chave
//
// Saída esperada:
//   Contains([1,2,3], 2) = true
//   Map([1,2,3], *2) = [2,4,6]
//   Filter([1..10], par) = [2,4,6,8,10]
//   Reduce([1..5], soma) = 15
//   Unique([1,2,2,3,3,3]) = [1,2,3]
//   GroupBy(pessoas, cidade) = map[SP:[Ana] RJ:[Bob Carlos]]
//
// Dicas:
//   - Unique: use map[T]bool para rastrear vistos
//   - GroupBy: chave é func(T) K, resultado é map[K][]T
//   - Use comparable para Contains e Unique (precisam de ==)
//   - Use any para Map, Filter, Reduce (não precisam de ==)
//
// Execute: go run ex_07_generics.go

package main

import "fmt"

// Contains verifica se um slice contém o elemento
func Contains[T comparable](slice []T, alvo T) bool {
	// TODO: Iterar e comparar com ==
	for _, elem := range slice {
		if elem == alvo {
			return true
		}
	}
	return false
}

// Map transforma cada elemento de []T em []U
func Map[T any, U any](items []T, fn func(T) U) []U {
	// TODO: Criar resultado, iterar, aplicar fn
	var sliceF []U
	for _, elem := range items {
		sliceF = append(sliceF, fn(elem))
	}
	return sliceF
}

// Filter retorna elementos que satisfazem o predicado
func Filter[T any](items []T, pred func(T) bool) []T {
	// TODO: Iterar, testar predicado, append se true
	var sliceT []T
	for _, elem := range items {
		if pred(elem) {
			sliceT = append(sliceT, elem)
		}
	}
	return sliceT
}

// Reduce acumula elementos em um valor único
func Reduce[T any, U any](items []T, inicial U, fn func(U, T) U) U {
	// TODO: Começar com inicial, iterar aplicando fn
	soma := inicial
	for _, elem := range items {
		soma = fn(soma, elem)
	}
	return soma
}

// Unique remove elementos duplicados preservando ordem
func Unique[T comparable](items []T) []T {
	// TODO: Usar map[T]bool como "set"
	// Para cada item: se não visto, adicionar ao resultado e marcar como visto
	_ = items
	return nil
}

// GroupBy agrupa elementos por uma chave derivada
func GroupBy[T any, K comparable](items []T, keyFn func(T) K) map[K][]T {
	// TODO: Criar map[K][]T
	// Para cada item: calcular chave, append ao grupo
	_ = items
	_ = keyFn
	return nil
}

func main() {
	fmt.Println("=== Exercício: Utilitários Genéricos ===")

	// Contains
	fmt.Println("--- Contains ---")
	nums := []int{1, 2, 3, 4, 5}
	fmt.Printf("  Contains(%v, 3) = %t\n", nums, Contains(nums, 3))
	fmt.Printf("  Contains(%v, 9) = %t\n", nums, Contains(nums, 9))

	// Map
	fmt.Println("\n--- Map ---")
	dobros := Map(nums, func(n int) int { return n * 2 })
	fmt.Printf("  Map(%v, *2) = %v\n", nums, dobros)

	strs := Map(nums, func(n int) string { return fmt.Sprintf("#%d", n) })
	fmt.Printf("  Map(%v, string) = %v\n", nums, strs)

	// Filter
	fmt.Println("\n--- Filter ---")
	all := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	pares := Filter(all, func(n int) bool { return n%2 == 0 })
	fmt.Printf("  Filter(1..10, par) = %v\n", pares)

	// // Reduce
	fmt.Println("--- Reduce ---")
	soma := Reduce(all, 0, func(acc, n int) int { return acc + n })
	fmt.Printf("  Reduce(1..10, soma) = %d\n", soma)

	// // Unique
	// fmt.Println("\n--- Unique ---")
	// dups := []int{1, 2, 2, 3, 3, 3, 4, 4, 4, 4}
	// fmt.Printf("  Unique(%v) = %v\n", dups, Unique(dups))

	// dupStrs := []string{"go", "rust", "go", "python", "rust"}
	// fmt.Printf("  Unique(%v) = %v\n", dupStrs, Unique(dupStrs))

	// // GroupBy
	// fmt.Println("\n--- GroupBy ---")
	// type Pessoa struct {
	// 	Nome   string
	// 	Cidade string
	// }
	// pessoas := []Pessoa{
	// 	{"Ana", "SP"}, {"Bob", "RJ"}, {"Carlos", "RJ"},
	// 	{"Diana", "SP"}, {"Eve", "BH"},
	// }
	// porCidade := GroupBy(pessoas, func(p Pessoa) string { return p.Cidade })
	// for cidade, grupo := range porCidade {
	// 	nomes := Map(grupo, func(p Pessoa) string { return p.Nome })
	// 	fmt.Printf("  %s: %v\n", cidade, nomes)
	// }
}
