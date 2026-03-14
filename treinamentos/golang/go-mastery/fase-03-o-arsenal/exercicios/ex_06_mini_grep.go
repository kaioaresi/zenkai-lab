// Exercício 06 — Mini Grep
// Objetivo: Buscar padrão (regex) em todos os arquivos de um diretório,
// exibindo nome do arquivo, número da linha e a linha correspondente.
// Suportar flag -i para busca case insensitive.
//
// Execute: go run ex_06_mini_grep.go <padrão> <diretório> [-i]
//
// Exemplos:
//   go run ex_06_mini_grep.go "func main" .
//   go run ex_06_mini_grep.go "error" ./src -i
//   go run ex_06_mini_grep.go "TODO|FIXME" . -i
//
// Requisitos:
//   1. Receber padrão e diretório via os.Args
//   2. Flag -i para case insensitive (regexp.MustCompile com (?i))
//   3. Percorrer todos os arquivos do diretório (filepath.Walk)
//   4. Para cada arquivo de texto, ler linha por linha (bufio.Scanner)
//   5. Testar cada linha contra o regex compilado
//   6. Exibir: arquivo:linha: conteúdo
//   7. Ao final, exibir estatísticas: arquivos lidos, matches encontrados
//
// Saída esperada:
//   lab_02_errors.go:15: var ErrNotFound = errors.New("recurso não encontrado")
//   lab_02_errors.go:42: func (e *AppError) Error() string {
//   ...
//   --- Resultado ---
//   Arquivos analisados: 12
//   Matches encontrados: 7
//
// Dicas:
//   - regexp.Compile / regexp.MustCompile para compilar o padrão
//   - Para -i: prefixar padrão com "(?i)" ou usar flag.Bool
//   - filepath.Ext(path) para filtrar apenas .go, .txt, etc.
//   - Pular arquivos binários (verificar se é UTF-8 válido)
//   - os.Args[1:] para pegar argumentos

package main

import (
	"fmt"
)

// TODO: func searchFile(path string, pattern *regexp.Regexp) ([]Match, error)

// TODO: type Match struct { File string; Line int; Text string }

func main() {
	fmt.Println("=== Mini Grep ===\n")

	// TODO: Parsear argumentos (padrão, diretório, flags)
	// TODO: Compilar regex
	// TODO: filepath.Walk no diretório
	// TODO: Para cada arquivo, searchFile
	// TODO: Exibir resultados e estatísticas

	fmt.Println("Implementar o mini grep!")
}
