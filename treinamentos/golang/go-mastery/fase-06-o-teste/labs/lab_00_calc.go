// Lab 00 — Teste Básico: Calculadora
// Objetivo: Aprender a estrutura básica de testes em Go
//
// Este arquivo contém as funções a serem testadas.
// O arquivo lab_00_calc_test.go contém os testes.
//
// Execute os testes: go test -v -run TestCalc
// Execute apenas este lab: go test -v lab_00_calc.go lab_00_calc_test.go

package main

import (
	"errors"
	"fmt"
	"math"
)

// ============================================================
// Funções da calculadora
// ============================================================

// Add soma dois números float64
func Add(a, b float64) float64 {
	return a + b
}

// Subtract subtrai b de a
func Subtract(a, b float64) float64 {
	return a - b
}

// Multiply multiplica dois números
func Multiply(a, b float64) float64 {
	return a * b
}

// Divide divide a por b. Retorna erro se b for zero.
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisão por zero")
	}
	return a / b, nil
}

// Percentage calcula a porcentagem de um valor.
// Ex: Percentage(200, 15) = 30 (15% de 200)
func Percentage(value, percent float64) float64 {
	return value * percent / 100
}

// Power eleva base à potência exp
func Power(base, exp float64) float64 {
	return math.Pow(base, exp)
}

// Abs retorna o valor absoluto
func Abs(n float64) float64 {
	if n < 0 {
		return -n
	}
	return n
}

// ============================================================
// main — permite rodar o arquivo diretamente para ver as funções
// ============================================================
func main() {
	fmt.Println("=== Lab 00 — Calculadora ===")
	fmt.Println("Este lab é focado em TESTES. Use:")
	fmt.Println("  go test -v lab_00_calc.go lab_00_calc_test.go")
	fmt.Println()

	// Demonstração das funções
	fmt.Printf("Add(2, 3) = %.1f\n", Add(2, 3))
	fmt.Printf("Subtract(10, 4) = %.1f\n", Subtract(10, 4))
	fmt.Printf("Multiply(3, 7) = %.1f\n", Multiply(3, 7))

	resultado, err := Divide(10, 3)
	fmt.Printf("Divide(10, 3) = %.4f, err=%v\n", resultado, err)

	_, err = Divide(10, 0)
	fmt.Printf("Divide(10, 0) = err=%v\n", err)

	fmt.Printf("Percentage(200, 15) = %.1f\n", Percentage(200, 15))
	fmt.Printf("Power(2, 10) = %.0f\n", Power(2, 10))
	fmt.Printf("Abs(-42) = %.0f\n", Abs(-42))
}
