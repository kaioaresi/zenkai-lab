// Lab 03 — Entrada do Usuário
// Objetivo: Ler dados do teclado com fmt.Scanf e bufio.Scanner
//
// Execute: go run lab_03_entrada.go

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// ============================================================
	// 1. fmt.Scanf — leitura simples (para valores individuais)
	// ============================================================
	var nome string
	var idade int

	fmt.Print("Digite seu nome: ")
	fmt.Scanf("%s", &nome) // & = endereço da variável

	fmt.Print("Digite sua idade: ")
	fmt.Scanf("%d", &idade)

	fmt.Printf("Olá, %s! Você tem %d anos.\n\n", nome, idade)

	// ============================================================
	// 2. bufio.Scanner — leitura de linhas completas
	// ============================================================
	// Scanf para de ler no primeiro espaço!
	// Para ler uma frase inteira, use bufio.Scanner
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Digite uma frase completa: ")
	scanner.Scan() // Lê uma linha inteira
	frase := scanner.Text()

	fmt.Printf("Você digitou: %q\n", frase)
	fmt.Printf("Tamanho: %d caracteres\n", len(frase))
	fmt.Printf("Palavras: %d\n", len(strings.Fields(frase)))
	fmt.Printf("Maiúscula: %s\n", strings.ToUpper(frase))

	// ============================================================
	// 3. Loop de leitura
	// ============================================================
	fmt.Println("\nDigite números (um por linha, 'sair' para terminar):")

	soma := 0
	count := 0

	for scanner.Scan() {
		texto := scanner.Text()
		if texto == "sair" {
			break
		}

		var num int
		_, err := fmt.Sscanf(texto, "%d", &num)
		if err != nil {
			fmt.Printf("  '%s' não é um número válido\n", texto)
			continue
		}

		soma += num
		count++
		fmt.Printf("  Parcial: soma=%d, count=%d\n", soma, count)
	}

	if count > 0 {
		fmt.Printf("\nResultado: soma=%d, média=%.2f\n", soma, float64(soma)/float64(count))
	} else {
		fmt.Println("\nNenhum número digitado.")
	}
}
