// Exercicio 01 — Pacote mathutil
// Objetivo: Criar funções matemáticas utilitárias com documentação godoc
//
// Execute: go run ex_01_mathutil.go
//
// Requisitos:
//   1. Implementar as seguintes funções com documentação godoc:
//      - Abs(x int) int             — valor absoluto
//      - Max(a, b int) int          — maior entre dois valores
//      - Min(a, b int) int          — menor entre dois valores
//      - Clamp(value, min, max int) int — limita value ao intervalo [min, max]
//      - IsPrime(n int) bool        — verifica se n é primo
//
//   2. Cada função deve ter:
//      - Comentário godoc (começa com nome da função)
//      - Tratamento de edge cases
//
//   3. Testar todas as funções no main com tabela de testes
//
// Saida esperada:
//   === MathUtil ===
//   Abs(-5) = 5
//   Abs(3) = 3
//   Max(3, 7) = 7
//   Min(3, 7) = 3
//   Clamp(15, 0, 10) = 10
//   Clamp(-5, 0, 10) = 0
//   Clamp(5, 0, 10) = 5
//   IsPrime(2) = true
//   IsPrime(17) = true
//   IsPrime(4) = false
//   IsPrime(1) = false
//
// Dicas:
//   - Abs: if x < 0 { return -x }
//   - IsPrime: testar divisores ate sqrt(n)
//   - Clamp: if value < min { return min } ...
//   - Em um projeto real, cada funcao estaria em mathutil/mathutil.go

package main

import "fmt"

// TODO: Abs retorna o valor absoluto de x.
// func Abs(x int) int { ... }

// TODO: Max retorna o maior entre a e b.
// func Max(a, b int) int { ... }

// TODO: Min retorna o menor entre a e b.
// func Min(a, b int) int { ... }

// TODO: Clamp limita value ao intervalo [min, max].
// Se value < min, retorna min. Se value > max, retorna max.
// func Clamp(value, min, max int) int { ... }

// TODO: IsPrime verifica se n é um número primo.
// Retorna false para n < 2.
// func IsPrime(n int) bool { ... }

func main() {
	fmt.Println("=== MathUtil ===\n")

	// TODO: Testar Abs com valores positivos, negativos e zero
	// TODO: Testar Max e Min
	// TODO: Testar Clamp com valor abaixo, dentro e acima do intervalo
	// TODO: Testar IsPrime com primos, não-primos e edge cases (0, 1, 2)

	fmt.Println("Implementar as funções mathutil!")
}
