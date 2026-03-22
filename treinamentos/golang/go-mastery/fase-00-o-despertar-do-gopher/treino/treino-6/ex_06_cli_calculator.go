// Exercício 06 — Projeto: CLI Calculator
// Dificuldade: Desafio
//
// OBJETIVO:
// Criar uma calculadora interativa de linha de comando que:
//
// 1. Exiba um menu com operações:
//    [1] Soma
//    [2] Subtração
//    [3] Multiplicação
//    [4] Divisão
//    [5] Potência
//    [6] Raiz Quadrada
//    [7] Histórico
//    [0] Sair
//
// 2. Peça dois números (ou um, para raiz quadrada)
// 3. Execute a operação e exiba o resultado
// 4. Guarde um HISTÓRICO das últimas 10 operações
// 5. Trate erros: divisão por zero, entrada inválida
// 6. Volte ao menu após cada operação
//
// EXEMPLO DE SAÍDA:
// ╔══════════════════════════════╗
// ║     CLI CALCULATOR v1.0     ║
// ╠══════════════════════════════╣
// ║  [1] Soma                   ║
// ║  [2] Subtração              ║
// ║  [3] Multiplicação          ║
// ║  [4] Divisão                ║
// ║  [5] Potência               ║
// ║  [6] Raiz Quadrada          ║
// ║  [7] Histórico              ║
// ║  [0] Sair                   ║
// ╚══════════════════════════════╝
//
// Escolha: 1
// Primeiro número: 42
// Segundo número: 8
// Resultado: 42 + 8 = 50
//
// DICAS:
// - Use um loop for infinito para o menu
// - Use switch para selecionar operação
// - Use um slice []string para o histórico
// - Use fmt.Sprintf para formatar cada entrada do histórico
// - import "math" para Pow e Sqrt

package main

import (
	"fmt"
	"math"
)

const menu = `
╔══════════════════════════════╗
║     CLI CALCULATOR v1.0      ║
╠══════════════════════════════╣
║  [1] Soma                    ║
║  [2] Subtração               ║
║  [3] Multiplicação           ║
║  [4] Divisão                 ║
║  [5] Potência                ║
║  [6] Raiz Quadrada           ║
║  [7] Histórico               ║
║  [0] Sair                    ║
╚══════════════════════════════╝`

func Soma(a, b float64) float64 {
	return a + b
}

func Subtracao(a, b float64) float64 {
	return a - b
}

func Multiplicacao(a, b float64) float64 {
	return a * b
}
func Divisao(a, b float64) float64 {
	return a / b
}
func Potencia(a, b float64) float64 {
	return math.Pow(a, b)
}
func Raiz(a float64) float64 {
	return math.Sqrt(a)
}

func main() {

	var input int
	var number1, number2 float64

	for {
		fmt.Println(menu)
		fmt.Println("Selecione uma opção:")

		fmt.Scan(&input)

		if input == 0 {
			fmt.Println("saindo do menu")
			return
		}

		fmt.Println("Escolha:", input)
		switch input {
		case 1:
			fmt.Printf("digite primeiro número: ")
			fmt.Scan(&number1)

			fmt.Printf("digite segundo número: ")
			fmt.Scan(&number2)

			fmt.Printf("Resultado: %.2f + %.2f = %.2f\n", number1, number2, Soma(number1, number2))
		default:
			fmt.Println("Opção invalida!")
		}

	}
}
