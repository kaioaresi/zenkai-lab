// Lab 02 — Funções em Go
// Objetivo: Dominar funções, múltiplos retornos, closures e funções como valores
//
// Execute: go run lab_02_funcoes.go

package main

import (
	"fmt"
	"math"
	"strings"
)

// ============================================================
// 1. FUNÇÃO BÁSICA COM MÚLTIPLOS RETORNOS
// ============================================================

// divide retorna quociente, resto e possível erro
func divide(a, b int) (int, int, error) {
	if b == 0 {
		return 0, 0, fmt.Errorf("divisão por zero: %d / %d", a, b)
	}
	return a / b, a % b, nil
}

// ============================================================
// 2. NAMED RETURNS (retornos nomeados)
// ============================================================

// minMax encontra o menor e maior valor de um slice
// Os retornos nomeados servem como documentação e permitem "naked return"
func minMax(nums []int) (min, max int) {
	if len(nums) == 0 {
		return // naked return: retorna zero values
	}
	min, max = nums[0], nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return // naked return: retorna min e max
}

// ============================================================
// 3. FUNÇÃO VARIÁDICA
// ============================================================

// soma aceita qualquer quantidade de argumentos int
func soma(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// ============================================================
// 4. FUNÇÕES COMO VALORES (first-class functions)
// ============================================================

// aplicar recebe uma função e a aplica a cada elemento do slice
func aplicar(nums []float64, fn func(float64) float64) []float64 {
	resultado := make([]float64, len(nums))
	for i, n := range nums {
		resultado[i] = fn(n)
	}
	return resultado
}

// ============================================================
// 5. CLOSURES
// ============================================================

// novoContador retorna uma closure que mantém estado
func novoContador() func() int {
	count := 0 // capturada pela closure
	return func() int {
		count++
		return count
	}
}

// somador retorna uma closure que soma ao acumulador
func somador(inicial float64) func(float64) float64 {
	acumulador := inicial
	return func(valor float64) float64 {
		acumulador += valor
		return acumulador
	}
}

// multiplicadorPor retorna uma closure que multiplica por n
func multiplicadorPor(n float64) func(float64) float64 {
	return func(x float64) float64 {
		return x * n
	}
}

func main() {
	fmt.Println("=== Funções em Go ===\n")

	// ============================================================
	// 1. Múltiplos retornos
	// ============================================================
	fmt.Println("--- 1. Múltiplos Retornos ---")

	q, r, err := divide(17, 5)
	if err != nil {
		fmt.Printf("  Erro: %v\n", err)
	} else {
		fmt.Printf("  17 / 5 = %d, resto %d\n", q, r)
	}

	// Ignorar valores com _
	_, _, err = divide(10, 0)
	if err != nil {
		fmt.Printf("  Erro capturado: %v\n", err)
	}

	// ============================================================
	// 2. Named returns
	// ============================================================
	fmt.Println("\n--- 2. Named Returns ---")

	nums := []int{3, 1, 4, 1, 5, 9, 2, 6}
	menor, maior := minMax(nums)
	fmt.Printf("  nums = %v\n", nums)
	fmt.Printf("  min = %d, max = %d\n", menor, maior)

	// Slice vazio retorna zero values
	m1, m2 := minMax([]int{})
	fmt.Printf("  vazio: min = %d, max = %d\n", m1, m2)

	// ============================================================
	// 3. Funções variádicas
	// ============================================================
	fmt.Println("\n--- 3. Funções Variádicas ---")

	fmt.Printf("  soma(1,2,3) = %d\n", soma(1, 2, 3))
	fmt.Printf("  soma(10,20,30,40,50) = %d\n", soma(10, 20, 30, 40, 50))
	fmt.Printf("  soma() = %d\n", soma())

	// Expandir slice com ...
	valores := []int{100, 200, 300}
	fmt.Printf("  soma(slice...) = %d\n", soma(valores...))

	// ============================================================
	// 4. Funções como valores
	// ============================================================
	fmt.Println("\n--- 4. Funções como Valores ---")

	numeros := []float64{1, 4, 9, 16, 25}
	fmt.Printf("  original:   %v\n", numeros)

	// Passar math.Sqrt como argumento
	raizes := aplicar(numeros, math.Sqrt)
	fmt.Printf("  sqrt:       %v\n", raizes)

	// Passar função anônima
	dobros := aplicar(numeros, func(x float64) float64 {
		return x * 2
	})
	fmt.Printf("  dobros:     %v\n", dobros)

	// Armazenar função em variável
	cubo := func(x float64) float64 { return x * x * x }
	cubos := aplicar(numeros, cubo)
	fmt.Printf("  cubos:      %v\n", cubos)

	// ============================================================
	// 5. Closures
	// ============================================================
	fmt.Println("\n--- 5. Closures ---")

	// Contador com estado
	cont := novoContador()
	fmt.Printf("  contador: %d, %d, %d\n", cont(), cont(), cont())

	// Dois contadores independentes
	contA := novoContador()
	contB := novoContador()
	fmt.Printf("  contA: %d, contB: %d, contA: %d, contB: %d\n",
		contA(), contB(), contA(), contB())

	// Somador/acumulador
	carteira := somador(100.0)
	fmt.Printf("  carteira(+50):  %.2f\n", carteira(50))
	fmt.Printf("  carteira(-30):  %.2f\n", carteira(-30))
	fmt.Printf("  carteira(+200): %.2f\n", carteira(200))

	// Fábrica de funções
	dobrar := multiplicadorPor(2)
	triplicar := multiplicadorPor(3)
	fmt.Printf("  dobrar(5) = %.0f\n", dobrar(5))
	fmt.Printf("  triplicar(5) = %.0f\n", triplicar(5))

	// ============================================================
	// 6. IIFE (Immediately Invoked Function Expression)
	// ============================================================
	fmt.Println("\n--- 6. IIFE ---")

	// Função anônima executada imediatamente
	resultado := func(a, b int) int {
		return a*a + b*b
	}(3, 4) // invocada aqui!

	fmt.Printf("  3² + 4² = %d (calculado por IIFE)\n", resultado)

	// IIFE para inicialização complexa
	config := func() map[string]string {
		m := make(map[string]string)
		m["env"] = "production"
		m["version"] = "1.0.0"
		m["app"] = "go-mastery"
		return m
	}()
	fmt.Printf("  config: %v\n", config)

	// ============================================================
	// 7. COMPOSIÇÃO DE FUNÇÕES
	// ============================================================
	fmt.Println("\n--- 7. Composição ---")

	// Pipeline de transformações
	pipeline := []func(float64) float64{
		func(x float64) float64 { return x + 10 },  // +10
		func(x float64) float64 { return x * 2 },    // *2
		func(x float64) float64 { return math.Sqrt(x) }, // sqrt
	}

	valor := 6.0
	for _, fn := range pipeline {
		valor = fn(valor)
	}
	fmt.Printf("  pipeline(6): +10 → *2 → sqrt = %.2f\n", valor)

	fmt.Println("\n" + strings.Repeat("─", 55))
	fmt.Println("Lição: Funções são cidadãos de primeira classe em Go.")
	fmt.Println("Closures capturam variáveis do escopo externo por referência.")
	fmt.Println("Múltiplos retornos + error é o padrão Go para tratamento de erros.")
}
