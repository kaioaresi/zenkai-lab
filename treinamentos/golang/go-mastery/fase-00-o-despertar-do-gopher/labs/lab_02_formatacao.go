// Lab 02 — Formatação com fmt.Printf
// Objetivo: Dominar os verbos de formatação do Go
//
// Execute: go run lab_02_formatacao.go

package main

import "fmt"

func main() {
	nome := "Gopher"
	idade := 15
	altura := 1.7523
	ativo := true
	saldo := 1234567.89

	fmt.Println("=== Verbos de Formatação ===")

	// Strings
	fmt.Printf("%%s  → %s\n", nome)            // String
	fmt.Printf("%%q  → %q\n", nome)            // String com aspas
	fmt.Printf("%%10s → %10s (alinhado dir)\n", nome)
	fmt.Printf("%%-10s → %-10s (alinhado esq)\n", nome)

	// Inteiros
	fmt.Printf("\n%%d  → %d\n", idade)          // Decimal
	fmt.Printf("%%05d → %05d (zero padding)\n", idade) // Com zeros
	fmt.Printf("%%b  → %b (binário)\n", idade)  // Binário
	fmt.Printf("%%o  → %o (octal)\n", idade)    // Octal
	fmt.Printf("%%x  → %x (hex)\n", 255)        // Hexadecimal
	fmt.Printf("%%X  → %X (hex maiúsculo)\n", 255)

	// Floats
	fmt.Printf("\n%%f   → %f\n", altura)         // Float padrão (6 casas)
	fmt.Printf("%%.2f → %.2f\n", altura)         // 2 casas decimais
	fmt.Printf("%%e   → %e\n", saldo)            // Notação científica
	fmt.Printf("%%g   → %g\n", altura)           // Compacto

	// Booleans
	fmt.Printf("\n%%t  → %t\n", ativo)           // Boolean

	// Genéricos (úteis para debug)
	fmt.Printf("\n%%v  → %v\n", nome)            // Valor padrão
	fmt.Printf("%%v  → %v\n", idade)
	fmt.Printf("%%v  → %v\n", altura)
	fmt.Printf("%%T  → %T (tipo)\n", nome)       // Tipo da variável
	fmt.Printf("%%T  → %T (tipo)\n", idade)
	fmt.Printf("%%T  → %T (tipo)\n", altura)

	// Formatação de dinheiro
	// Go NÃO suporta %,.2f (separador de milhares) — isso não existe no fmt.
	// Para formatação com separador de milhares, use manipulação manual:
	saldoStr := fmt.Sprintf("%.2f", saldo)
	// Adicionar separador de milhares na parte inteira
	partes := fmt.Sprintf("%.2f", saldo)
	pontoIdx := len(partes) - 3 // posição do ponto decimal
	parteInteira := partes[:pontoIdx]
	parteDecimal := partes[pontoIdx:]
	// Inserir pontos como separador de milhar (padrão BR)
	resultado := ""
	for i, c := range parteInteira {
		if i > 0 && (len(parteInteira)-i)%3 == 0 {
			resultado += "."
		}
		resultado += string(c)
	}
	fmt.Printf("\nSaldo formatado: R$ %s%s\n", resultado, parteDecimal)
	fmt.Printf("Saldo simples:   R$ %s\n", saldoStr)
	// Para formatação locale-aware completa, use golang.org/x/text/message

	// Sprintf — retorna string em vez de imprimir
	mensagem := fmt.Sprintf("Olá, %s! Você tem %d anos.", nome, idade)
	fmt.Printf("\nSprintf: %s\n", mensagem)
}
