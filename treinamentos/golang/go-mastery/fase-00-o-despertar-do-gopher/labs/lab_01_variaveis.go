// Lab 01 — Variáveis e Tipos
// Objetivo: Entender o sistema de tipos e declaração de variáveis
//
// Execute: go run lab_01_variaveis.go

package main

import "fmt"

func main() {
	// ============================================================
	// 1. DECLARAÇÃO COM var (pode ser usada fora de funções)
	// ============================================================
	var nome string = "Gopher"
	var idade int = 15
	var altura float64 = 1.75
	var ativo bool = true

	fmt.Println("=== Declaração com var ===")
	fmt.Printf("Nome: %s, Idade: %d, Altura: %.2f, Ativo: %t\n",
		nome, idade, altura, ativo)

	// ============================================================
	// 2. DECLARAÇÃO CURTA := (APENAS dentro de funções)
	// ============================================================
	linguagem := "Go"       // string inferida
	versao := 1.24          // float64 inferida
	compilada := true       // bool inferida
	mascote := '🐹'         // rune (int32) inferida

	fmt.Println("\n=== Declaração curta := ===")
	fmt.Printf("Linguagem: %s (tipo: %T)\n", linguagem, linguagem)
	fmt.Printf("Versão: %v (tipo: %T)\n", versao, versao)
	fmt.Printf("Compilada: %v (tipo: %T)\n", compilada, compilada)
	fmt.Printf("Mascote: %c (tipo: %T, valor: %d)\n", mascote, mascote, mascote)

	// ============================================================
	// 3. ZERO VALUES — Go inicializa tudo!
	// ============================================================
	var zeroInt int
	var zeroFloat float64
	var zeroString string
	var zeroBool bool

	fmt.Println("\n=== Zero Values ===")
	fmt.Printf("int:     %d\n", zeroInt)     // 0
	fmt.Printf("float64: %f\n", zeroFloat)   // 0.000000
	fmt.Printf("string:  %q\n", zeroString)  // "" (vazio)
	fmt.Printf("bool:    %t\n", zeroBool)    // false

	// ============================================================
	// 4. CONSTANTES e iota
	// ============================================================
	const pi = 3.14159265359
	const empresa = "Google"

	// iota — enumerador automático
	const (
		Domingo = iota // 0
		Segunda        // 1
		Terca          // 2
		Quarta         // 3
		Quinta         // 4
		Sexta          // 5
		Sabado         // 6
	)

	fmt.Println("\n=== Constantes ===")
	fmt.Printf("Pi: %.5f\n", pi)
	fmt.Printf("Empresa: %s\n", empresa)
	fmt.Printf("Domingo=%d, Segunda=%d, Sabado=%d\n", Domingo, Segunda, Sabado)

	// iota com expressão
	const (
		KB = 1 << (10 * (iota + 1)) // 1024
		MB                          // 1048576
		GB                          // 1073741824
	)

	fmt.Printf("\nKB=%d, MB=%d, GB=%d\n", KB, MB, GB)

	// ============================================================
	// 5. CONVERSÃO DE TIPOS (explícita!)
	// ============================================================
	var inteiro int = 42
	var decimal float64 = float64(inteiro) // Obrigatório converter
	var pequeno int32 = int32(inteiro)

	fmt.Println("\n=== Conversão de Tipos ===")
	fmt.Printf("int: %d → float64: %f → int32: %d\n", inteiro, decimal, pequeno)

	// CUIDADO: conversão pode perder dados
	var grande float64 = 3.99
	var truncado int = int(grande) // Trunca, não arredonda!
	fmt.Printf("float64: %.2f → int: %d (truncado!)\n", grande, truncado)
}
