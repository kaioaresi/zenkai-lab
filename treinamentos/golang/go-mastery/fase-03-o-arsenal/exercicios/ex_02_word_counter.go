// Exercício 02 — Contador de Frequência de Palavras
// Objetivo: Ler um arquivo de texto, contar a frequência de cada palavra,
// e exibir as 10 mais frequentes
//
// Execute: go run ex_02_word_counter.go [arquivo.txt]
//
// Requisitos:
//   1. Receber o caminho do arquivo como argumento (os.Args)
//   2. Ler o arquivo linha por linha com bufio.Scanner
//   3. Normalizar: lowercase, remover pontuação
//   4. Contar frequência com map[string]int
//   5. Ordenar por frequência decrescente
//   6. Exibir top 10 com barra visual
//
// Saída esperada (exemplo):
//   === Top 10 Palavras ===
//   1. the     45 ████████████████████
//   2. of      32 ██████████████
//   3. and     28 ████████████
//   ...
//
// Se nenhum arquivo for passado, usar um texto de exemplo embutido.
//
// Dicas:
//   - strings.Fields(line) divide por espaço
//   - strings.ToLower(word) normaliza
//   - strings.Trim(word, ".,;:!?\"'()[]") remove pontuação
//   - sort.Slice para ordenar por frequência
//   - strings.Repeat("█", n) para barra visual

package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== Contador de Frequência de Palavras ===\n")

	// TODO: Verificar os.Args para arquivo ou usar texto de exemplo
	// textoExemplo := `Go is an open source programming language...`

	// TODO: Ler arquivo linha por linha (ou usar textoExemplo)

	// TODO: Para cada linha, dividir em palavras, normalizar, contar

	// TODO: Converter map para slice de pares, ordenar por frequência

	// TODO: Exibir top 10 com barra visual

	fmt.Println("Implementar o contador de palavras!")
}
