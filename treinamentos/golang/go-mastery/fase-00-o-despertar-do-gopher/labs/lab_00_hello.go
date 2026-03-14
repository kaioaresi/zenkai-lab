// Lab 00 — Hello Gopher
// Objetivo: Entender a estrutura básica de um programa Go
//
// Execute: go run lab_00_hello.go

package main

import "fmt"

func main() {
	// Todo programa Go começa aqui: func main() no package main
	fmt.Println("Fala, Gopher! Bem-vindo ao mundo Go!")

	// fmt.Println adiciona \n automaticamente
	fmt.Println("Go foi criado em 2009 no Google")
	fmt.Println("Por Robert Griesemer, Rob Pike e Ken Thompson")

	// Variáveis com declaração curta (:=)
	linguagem := "Go"
	ano := 2009
	compilada := true

	// fmt.Printf para formatação controlada
	fmt.Printf("Linguagem: %s\n", linguagem)
	fmt.Printf("Ano: %d\n", ano)
	fmt.Printf("Compilada: %t\n", compilada)

	// Principais verbos de formatação:
	// %s = string
	// %d = inteiro decimal
	// %f = float (%.2f para 2 casas)
	// %t = boolean
	// %v = valor genérico (Go decide o formato)
	// %T = tipo da variável
	// %q = string entre aspas
	// %p = ponteiro (endereço de memória)
	fmt.Printf("\nTipo de 'linguagem': %T\n", linguagem)
	fmt.Printf("Tipo de 'ano': %T\n", ano)
	fmt.Printf("Tipo de 'compilada': %T\n", compilada)

	// Múltiplas variáveis na mesma linha
	x, y, z := 10, 20, 30
	fmt.Printf("\nx=%d, y=%d, z=%d\n", x, y, z)

	// Swap de variáveis (elegância Go)
	x, y = y, x
	fmt.Printf("Após swap: x=%d, y=%d\n", x, y)
}
