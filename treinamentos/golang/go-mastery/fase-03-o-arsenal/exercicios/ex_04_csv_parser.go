// Exercício 04 — Parser CSV Manual
// Objetivo: Parsear um arquivo CSV manualmente usando bufio.Scanner,
// lidando com campos entre aspas e vírgulas dentro de valores
//
// Execute: go run ex_04_csv_parser.go
//
// Requisitos:
//   1. Ler CSV linha por linha com bufio.Scanner
//   2. Parsear cada linha em campos, respeitando:
//      - Campos separados por vírgula
//      - Campos entre aspas duplas podem conter vírgulas
//      - Aspas duplas escapadas como "" dentro de campos quoted
//   3. Primeira linha = headers
//   4. Retornar []map[string]string (cada map = uma linha)
//   5. Exibir resultado formatado
//
// Saída esperada:
//   === CSV Parser ===
//   Registro 1:
//     nome:    Alice Silva
//     email:   alice@go.dev
//     cidade:  São Paulo
//
//   Registro 2:
//     nome:    Bob "Bobby" Costa
//     email:   bob@go.dev
//     cidade:  Rio de Janeiro
//
//   Total: 3 registros
//
// Dicas:
//   - Crie uma função parseLine(line string) []string
//   - Itere caractere por caractere, rastreando se está dentro de aspas
//   - Use strings.Builder para construir cada campo
//   - Se não tiver arquivo, use strings.NewReader com CSV embutido
//
// CSV de exemplo:
//   nome,email,cidade
//   Alice Silva,alice@go.dev,São Paulo
//   "Bob ""Bobby"" Costa",bob@go.dev,Rio de Janeiro
//   Carol Santos,carol@go.dev,"Belo Horizonte, MG"

package main

import (
	"fmt"
)

// TODO: func parseLine(line string) []string { ... }

// TODO: func parseCSV(input string) ([]map[string]string, error) { ... }

func main() {
	fmt.Println("=== CSV Parser ===\n")

	// TODO: Definir CSV de exemplo como string
	// TODO: Parsear CSV
	// TODO: Exibir registros formatados
	// TODO: Exibir total

	fmt.Println("Implementar o parser CSV!")
}
