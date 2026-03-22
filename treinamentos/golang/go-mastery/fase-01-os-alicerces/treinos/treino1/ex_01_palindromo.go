// Exercício 01 — Verificador de Palíndromo com Unicode
//
// Objetivo:
//   Implementar uma função que verifica se uma string é um palíndromo,
//   com suporte completo a Unicode (acentos, caracteres especiais).
//
// Requisitos:
//   - Ignorar maiúsculas/minúsculas ("Ana" → true)
//   - Ignorar espaços e pontuação ("A man a plan a canal Panama" → true)
//   - Suportar Unicode ("Socorram-me, subi no ônibus em Marrocos" → true)
//   - Usar runes (não bytes!) para comparação
//
// Saída esperada:
//   "arara"                → palíndromo: true
//   "Ana"                  → palíndromo: true
//   "golang"               → palíndromo: false
//   "A man a plan a canal Panama" → palíndromo: true
//   "Socorram-me subi no ônibus em Marrocos" → palíndromo: true
//
// Dicas:
//   - Use strings.ToLower() para normalizar
//   - Use unicode.IsLetter() ou unicode.IsDigit() para filtrar
//   - Converta para []rune para indexação correta
//   - Compare runes do início com runes do fim
//
// Execute: go run ex_01_palindromo.go

package main

import (
	"fmt"
	"strings"
	"unicode"
)

// ePalindromo verifica se a string é um palíndromo, ignorando
// maiúsculas, espaços e pontuação, com suporte a Unicode.
func ePalindromo(s string) bool {
	// TODO: 1. Converter para minúsculas com strings.ToLower()
	s = strings.ToLower(s)
	fmt.Println("lower", s)
	// TODO: 2. Filtrar apenas letras/dígitos (usar unicode.IsLetter ou unicode.IsDigit)
	//       Dica: itere com for range (runes!) e construa um []rune limpo

	var runes []rune
	for _, runeS := range s {
		if unicode.IsLetter(runeS) || unicode.IsDigit(runeS) {
			runes = append(runes, rune(runeS))
		}
	}

	fmt.Println(runes)

	// TODO: 3. Comparar runes do início com runes do fim
	//       runes[i] == runes[len(runes)-1-i]

	for i := 0; i < len(runes); i++ {

		// TODO: 4. Retornar true se for palíndromo, false caso contrário
		if runes[i] != runes[len(runes)-1-i] {
			return false
		}
	}

	return true
}

func main() {
	// fmt.Println("Arara =>", ePalindromo("arAra"))
	// fmt.Println("golang =>", ePalindromo("golang"))
	// fmt.Println("A man a plan a canal Panama =>", ePalindromo("A man a plan a canal Panama"))
	testes := []struct {
		entrada  string
		esperado bool
	}{
		{"arara", true},
		{"Ana", true},
		{"golang", false},
		{"A man a plan a canal Panama", true},
		{"Socorram-me subi no onibus em Marrocos", true},
		{"race a car", false},
		{"", true},
	}

	fmt.Println("=== Exercício: Palíndromo Unicode ===\n")
	for _, t := range testes {
		resultado := ePalindromo(t.entrada)
		status := "PASS"
		if resultado != t.esperado {
			status = "FAIL"
		}
		fmt.Printf("  [%s] %-45q → %t (esperado: %t)\n",
			status, t.entrada, resultado, t.esperado)
	}
}
