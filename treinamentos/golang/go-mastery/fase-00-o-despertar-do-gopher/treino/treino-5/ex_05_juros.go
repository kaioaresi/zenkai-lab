// Exercício 05 — Calculadora de Juros Compostos
// Dificuldade: Médio
//
// OBJETIVO:
// Criar uma calculadora de juros compostos que:
// 1. Peça: capital inicial, taxa mensal (%), número de meses
// 2. Calcule: M = C * (1 + i)^n
//    - M = montante final
//    - C = capital inicial
//    - i = taxa (em decimal, ex: 1% = 0.01)
//    - n = número de meses
// 3. Exiba mês a mês a evolução do investimento
// 4. Ao final, mostre o total investido, rendimento e montante
//
// EXEMPLO DE SAÍDA:
// === Calculadora de Juros Compostos ===
// Capital inicial (R$): 1000
// Taxa mensal (%): 1
// Número de meses: 12
//
// Mês  |    Saldo    | Rendimento
// -----|-------------|----------
//    1 | R$ 1.010,00 |  R$ 10,00
//    2 | R$ 1.020,10 |  R$ 10,10
//   ...
//   12 | R$ 1.126,83 |  R$ 11,16
//
// Capital investido: R$ 1.000,00
// Rendimento total:  R$   126,83
// Montante final:    R$ 1.126,83
//
// DICAS:
// - Use math.Pow(base, expoente) para potência
// - import "math"
// - Taxa de 1% = 0.01

package main

import (
	"fmt"
	"math"
)

func calc(c, t, m float64) float64 {
	// Calcule: M = C * (1 + t)^n
	//    - M = montante final
	//    - C = capital inicial
	//    - t = taxa (em decimal, ex: 1% = 0.01)
	//    - m = número de meses

	return c * math.Pow(1+(t/100), m)
}

func main() {
	var capital, taxa, nMeses float64

	fmt.Println("Qual capital inicial:")
	fmt.Scan(&capital)

	fmt.Println("Qual taxa (%):")
	fmt.Scan(&taxa)

	fmt.Println("Quantidade de meses:")
	fmt.Scan(&nMeses)

	fmt.Printf("%-4s | %-12s | %-12s\n", "Mês", "Saldo", "Rendimento")
	fmt.Println("-----|--------------|-------------")
	mesAnterior := capital
	for i := 1; i < int(nMeses+1); i++ {
		montante := calc(capital, taxa, float64(i))
		rendimento := montante - mesAnterior
		fmt.Printf("%5d|%14.2f|%12.2f\n", i, montante, rendimento)
		mesAnterior = montante // para calcular ganos do mes atual
	}

	fmt.Println()
	montante := calc(capital, taxa, nMeses)

	fmt.Printf("Capital investido: R$ %.2f\n", capital)
	fmt.Printf("Rendimento total:  R$ %.2f\n", montante-capital)
	fmt.Printf("Montante final:    R$ %.2f\n", montante)

}
