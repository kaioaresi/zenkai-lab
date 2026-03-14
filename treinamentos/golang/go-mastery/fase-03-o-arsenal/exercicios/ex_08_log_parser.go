// Exercício 08 — Log Parser (Projeto)
// Objetivo: Ler arquivos de log, parsear entradas estruturadas (JSON ou key=value),
// filtrar por nível/data/keyword, gerar relatório JSON com estatísticas
//
// Execute: go run ex_08_log_parser.go [arquivo.log]
//
// Requisitos:
//   1. Parsear dois formatos de log:
//      - JSON: {"level":"ERROR","msg":"timeout","ts":"2024-01-15T10:00:00Z"}
//      - Key=Value: level=ERROR msg="connection refused" ts=2024-01-15T10:00:00Z
//
//   2. Estrutura LogEntry:
//      - Timestamp time.Time
//      - Level     string (INFO, WARN, ERROR, FATAL)
//      - Message   string
//      - Fields    map[string]string (campos extras)
//
//   3. Filtros (aplicar via flags ou hardcoded):
//      - Por nível: --level=ERROR
//      - Por data: --after=2024-01-15
//      - Por keyword: --grep="timeout"
//
//   4. Relatório JSON de saída:
//      {
//        "total_entries": 150,
//        "by_level": { "INFO": 100, "WARN": 30, "ERROR": 15, "FATAL": 5 },
//        "filtered_entries": 15,
//        "time_range": { "start": "...", "end": "..." },
//        "top_messages": [
//          { "message": "timeout", "count": 8 },
//          { "message": "connection refused", "count": 5 }
//        ]
//      }
//
//   5. Se nenhum arquivo for passado, usar logs de exemplo embutidos
//
// Saída esperada:
//   === Log Parser ===
//   Lidos: 150 entradas
//   Filtro: level=ERROR
//   ...
//   === Relatório ===
//   { "total_entries": 150, ... }
//
// Dicas:
//   - Use bufio.Scanner para ler linha por linha
//   - strings.HasPrefix(line, "{") para detectar JSON
//   - json.Unmarshal para linhas JSON
//   - Para key=value: itere com scanner manual ou regexp
//   - time.Parse("2006-01-02T15:04:05Z", ts) para timestamps
//   - json.MarshalIndent para o relatório final
//   - sort.Slice para top messages

package main

import (
	"fmt"
)

// TODO: type LogEntry struct { ... }

// TODO: func parseLine(line string) (LogEntry, error) { ... }
// TODO: func parseJSONLine(line string) (LogEntry, error) { ... }
// TODO: func parseKVLine(line string) (LogEntry, error) { ... }

// TODO: func filterEntries(entries []LogEntry, level, keyword string) []LogEntry { ... }

// TODO: type Report struct { ... }
// TODO: func generateReport(entries, filtered []LogEntry) Report { ... }

func main() {
	fmt.Println("=== Log Parser ===\n")

	// Logs de exemplo (usar se nenhum arquivo for passado)
	_ = `{"level":"INFO","msg":"server started","ts":"2024-01-15T10:00:00Z"}
{"level":"INFO","msg":"connected to db","ts":"2024-01-15T10:00:01Z"}
{"level":"WARN","msg":"slow query","ts":"2024-01-15T10:01:00Z","duration":"2.3s"}
{"level":"ERROR","msg":"timeout","ts":"2024-01-15T10:02:00Z","service":"auth"}
{"level":"ERROR","msg":"timeout","ts":"2024-01-15T10:02:30Z","service":"payment"}
{"level":"INFO","msg":"health check ok","ts":"2024-01-15T10:03:00Z"}
{"level":"ERROR","msg":"connection refused","ts":"2024-01-15T10:04:00Z","host":"redis:6379"}
{"level":"WARN","msg":"retry attempt","ts":"2024-01-15T10:04:01Z","attempt":"2"}
{"level":"INFO","msg":"reconnected","ts":"2024-01-15T10:04:02Z"}
{"level":"FATAL","msg":"disk full","ts":"2024-01-15T10:05:00Z","disk":"/data"}`

	// TODO: Parsear linhas
	// TODO: Filtrar (ex: level=ERROR)
	// TODO: Gerar e imprimir relatório JSON

	fmt.Println("Implementar o Log Parser!")
}
