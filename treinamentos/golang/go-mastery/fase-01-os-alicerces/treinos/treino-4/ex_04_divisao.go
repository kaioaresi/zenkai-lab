// Exercício 04 — Divisão Segura com Error Handling
//
// Objetivo:
//   Implementar uma função de divisão segura que retorna (float64, error).
//   Praticar o padrão idiomático Go de tratamento de erros.
//
// Requisitos:
//   - Retornar erro para divisão por zero
//   - Retornar erro para NaN/Inf
//   - Suportar divisão inteira e float
//   - Criar erros customizados com contexto
//
// Saída esperada:
//   10 / 3   = 3.333333 (ok)
//   10 / 0   = erro: divisão por zero: 10.00 / 0.00
//   0 / 5    = 0.000000 (ok)
//   -15 / 4  = -3.750000 (ok)
//
// Dicas:
//   - Use fmt.Errorf para criar erros com contexto
//   - math.IsNaN() e math.IsInf() para validações extras
//   - Padrão Go: if err != nil { return }
//
// Execute: go run ex_04_divisao.go

package main

import (
	"fmt"
	"math"
)

// dividir realiza divisão segura, retornando erro quando inválida
func dividir(a, b float64) (float64, error) {
	// TODO: 1. Verificar se b é zero → retornar erro
	if b == 0 {
		return 0, fmt.Errorf("divisão por zero: %.2f / %.2f", a, b)
	}

	// TODO: 2. Calcular resultado

	result := a / b
	// TODO: 3. Verificar se resultado é NaN ou Inf → retornar erro

	if math.IsInf(result, 0) {
		return 0, fmt.Errorf("error: result inf -> %.2f / %.2f\n", a, b)
	}

	if math.IsNaN(result) {
		return 0, fmt.Errorf("error: result NaN -> %.2f / %.2f\n", a, b)
	}

	// TODO: 4. Retornar resultado e nil

	return result, nil
}

func main() {
	fmt.Println("=== Exercício: Divisão Segura ===")

	testes := []struct {
		a, b float64
	}{
		{10, 3},
		{10, 0},
		{0, 5},
		{-15, 4},
		{100, 7},
		{1, 0},
		{math.Inf(1), 2},
	}

	for _, t := range testes {
		resultado, err := dividir(t.a, t.b)
		if err != nil {
			fmt.Printf("  %.0f / %.0f = erro: %v\n", t.a, t.b, err)
		} else {
			fmt.Printf("  %.0f / %.0f = %f (ok)\n", t.a, t.b, resultado)
		}
	}
}
