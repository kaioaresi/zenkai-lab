// Exercício 02 — Calculadora de IMC
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar uma calculadora de IMC (Índice de Massa Corporal) que:
// 1. Peça peso (kg) e altura (metros) do usuário
// 2. Calcule: IMC = peso / (altura * altura)
// 3. Classifique o resultado:
//    - IMC < 18.5    → "Abaixo do peso"
//    - 18.5 ≤ IMC < 25 → "Peso normal"
//    - 25 ≤ IMC < 30   → "Sobrepeso"
//    - IMC ≥ 30       → "Obesidade"
// 4. Imprima o IMC com 2 casas decimais e a classificação
//
// EXEMPLO DE SAÍDA:
// === Calculadora de IMC ===
// Peso (kg): 75
// Altura (m): 1.80
//
// Seu IMC: 23.15
// Classificação: Peso normal
//
// DICAS:
// - Use float64 para peso e altura
// - Use if/else para classificação (adiante de Fase 01, mas tente!)
// - fmt.Printf("%.2f", valor) para 2 casas decimais

package main

import "fmt"

func checkTable(imc float64) string {

	switch {
	case imc < 18.5:
		return "Abaixo do peso"
	case imc < 25:
		return "Peso normal"
	case imc < 30:
		return "Sobrepeso"

	default:
		return "Obesidade"
	}
}

func main() {
	var peso float64
	var altura float64

	fmt.Println("Qual seu peso ?")
	fmt.Scan(&peso)

	fmt.Println("Qual sua altura ?")
	fmt.Scan(&altura)

	fmt.Println()

	imc := peso / (altura * altura)
	result := checkTable(imc)

	fmt.Println("=== Calculadora de IMC ===")
	fmt.Printf("Peso (kg): %v\n", peso)
	fmt.Printf("Altura (m): %v\n", altura)
	fmt.Printf("Seu IMC: %.2f\n", imc)
	fmt.Printf("Classificação: %s\n", result)
}
