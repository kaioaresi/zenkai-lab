// Exercicio 02 — Refatorar Log Parser em Pacotes
// Objetivo: Reorganizar o Log Parser (Fase 03, ex_08) em pacotes separados
//
// Execute: Este exercicio nao roda sozinho. Ele define a estrutura alvo.
//          go run ex_02_refatorar.go (imprime instruções)
//
// Requisitos:
//   1. Pegar o Log Parser do exercicio ex_08_log_parser.go (Fase 03)
//   2. Refatorar em 3 pacotes:
//
//   Estrutura alvo:
//     logparser/
//     ├── go.mod                    (module logparser)
//     ├── cmd/
//     │   └── logparser/
//     │       └── main.go           (package main — ponto de entrada)
//     ├── parser/
//     │   ├── parser.go             (ParseLine, ParseJSON, ParseKV)
//     │   └── entry.go              (LogEntry struct)
//     ├── filter/
//     │   ├── filter.go             (ByLevel, ByKeyword, ByDateRange)
//     │   └── filter_test.go
//     └── reporter/
//         ├── reporter.go           (GenerateReport, Report struct)
//         └── reporter_test.go
//
//   3. Pacote parser/:
//      - type LogEntry struct { Timestamp, Level, Message, Fields }
//      - func ParseLine(line string) (LogEntry, error)
//      - func ParseFile(path string) ([]LogEntry, error)
//
//   4. Pacote filter/:
//      - func ByLevel(entries []parser.LogEntry, level string) []parser.LogEntry
//      - func ByKeyword(entries []parser.LogEntry, keyword string) []parser.LogEntry
//      - func ByDateRange(entries []parser.LogEntry, start, end time.Time) []parser.LogEntry
//
//   5. Pacote reporter/:
//      - type Report struct { Total, ByLevel, Filtered, TimeRange, TopMessages }
//      - func Generate(entries, filtered []parser.LogEntry) Report
//      - func (r Report) ToJSON() ([]byte, error)
//
//   6. cmd/logparser/main.go:
//      - Importar parser, filter, reporter
//      - flag.String para --file, --level, --grep
//      - Ler, filtrar, gerar relatório
//
// Dicas:
//   - go mod init logparser
//   - Cada pacote em seu diretório
//   - Exportar tipos e funções necessários (maiúscula)
//   - parser.LogEntry é usado por filter e reporter
//   - Comece criando os diretórios e movendo o código

package main

import "fmt"

func main() {
	fmt.Println("=== Exercicio: Refatorar Log Parser ===\n")

	fmt.Println("Este exercicio é de refatoração. Instruções:\n")

	fmt.Println("1. Copie o código do ex_08_log_parser.go (Fase 03)")
	fmt.Println("2. Crie a seguinte estrutura de diretórios:\n")

	tree := `   logparser/
   ├── go.mod
   ├── cmd/
   │   └── logparser/
   │       └── main.go
   ├── parser/
   │   ├── parser.go
   │   └── entry.go
   ├── filter/
   │   ├── filter.go
   │   └── filter_test.go
   └── reporter/
       ├── reporter.go
       └── reporter_test.go`

	fmt.Println(tree)

	fmt.Println("\n3. Mova cada funcionalidade para o pacote correto")
	fmt.Println("4. Exporte tipos e funções necessários")
	fmt.Println("5. Atualize imports em main.go")
	fmt.Println("6. Execute: cd logparser && go run ./cmd/logparser/")
	fmt.Println("7. Teste: go test ./...")

	// TODO: Criar a estrutura de diretórios e implementar os pacotes
}
