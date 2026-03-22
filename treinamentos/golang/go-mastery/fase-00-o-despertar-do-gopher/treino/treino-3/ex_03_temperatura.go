// Exercício 03 — Conversor de Temperatura
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar um conversor de temperatura que:
// 1. Peça a temperatura e a unidade (C, F ou K)
// 2. Converta para as outras duas unidades
// 3. Exiba todas as conversões formatadas
//
// FÓRMULAS:
// C → F: F = C * 9/5 + 32
// C → K: K = C + 273.15
// K → C: C = K - 273.15
// F → C: C = (F - 32) * 5/9
//
// EXEMPLO DE SAÍDA:
// === Conversor de Temperatura ===
// Digite a temperatura: 100
// Unidade (C/F/K): C
//
// 100.00°C = 212.00°F = 373.15K
//
// DICAS:
// - Primeiro converta tudo para Celsius como base
// - Depois converta de Celsius para as outras

package main

import (
	"fmt"
	"strings"
)

func celsiusToFahrenheit(t float64) float64 {
	return t*9/5 + 32
}

func celsiusTokelvin(t float64) float64 {
	return t + 273.15
}

func kelvinToCelsius(t float64) float64 {
	return t - 273.15
}

func FahrenheitToCelsius(t float64) float64 {
	return (t - 32) * 5 / 9
}

func main() {

	var celsius, fahrenheit, kelvin float64
	var temp float64
	var unidade string

	fmt.Println("=== Conversor de Temperatura ===")

	fmt.Println("Digite a temperatura:")
	fmt.Scan(&temp)

	fmt.Println("Unidade (C/F/K):")
	fmt.Scan(&unidade)

	switch strings.ToLower(unidade) {
	case "c":
		celsius = temp
		fahrenheit = celsiusToFahrenheit(celsius)
		kelvin = celsiusTokelvin(celsius)
	case "f":
		fahrenheit = temp
		celsius = FahrenheitToCelsius(fahrenheit)
		kelvin = celsiusTokelvin(celsius)
	case "k":
		kelvin = temp
		celsius = kelvinToCelsius(kelvin)
		fahrenheit = celsiusToFahrenheit(celsius)
	default:
		fmt.Println("error: invalide values")
		return
	}

	fmt.Printf("%.2f ºC = %.2f ºF = %.2fK\n", celsius, fahrenheit, kelvin)
}
