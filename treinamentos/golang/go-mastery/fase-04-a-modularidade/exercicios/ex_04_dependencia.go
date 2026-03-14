// Exercicio 04 — Dependência Externa: github.com/fatih/color
// Objetivo: Usar um pacote externo para criar saída colorida no terminal
//
// Execute:
//   go mod init status-reporter  (se necessário)
//   go get github.com/fatih/color
//   go run ex_04_dependencia.go
//
// Requisitos:
//   1. Instalar dependência: go get github.com/fatih/color
//
//   2. Criar um Status Reporter com níveis coloridos:
//      - INFO:    verde
//      - WARN:    amarelo
//      - ERROR:   vermelho
//      - SUCCESS: verde bold
//      - DEBUG:   cinza (white)
//
//   3. Implementar:
//      - type StatusReporter struct {}
//      - func (sr *StatusReporter) Info(msg string)
//      - func (sr *StatusReporter) Warn(msg string)
//      - func (sr *StatusReporter) Error(msg string)
//      - func (sr *StatusReporter) Success(msg string)
//      - func (sr *StatusReporter) Debug(msg string)
//
//   4. Cada método imprime:
//      [TIMESTAMP] [LEVEL] mensagem
//      Com LEVEL colorido apropriadamente
//
//   5. Criar relatório de deploy simulado usando o reporter
//
// Saida esperada (com cores no terminal):
//   [10:30:01] [INFO]    Iniciando deploy v2.1.0
//   [10:30:02] [INFO]    Conectando ao cluster...
//   [10:30:03] [SUCCESS] Conectado ao cluster prod-01
//   [10:30:04] [WARN]    Pod api-7d está com alto uso de CPU
//   [10:30:05] [INFO]    Atualizando imagem...
//   [10:30:06] [ERROR]   Timeout ao atualizar pod api-3a
//   [10:30:07] [WARN]    Retentando...
//   [10:30:08] [SUCCESS] Deploy concluído com sucesso
//   [10:30:09] [DEBUG]   Tempo total: 8.2s
//
// Dicas:
//   - color.New(color.FgGreen).Sprint("[INFO]") para colorir texto
//   - color.New(color.FgRed, color.Bold) para vermelho bold
//   - time.Now().Format("15:04:05") para timestamp
//   - go mod tidy após implementar

package main

import (
	"fmt"
)

// TODO: import "github.com/fatih/color"

// TODO: type StatusReporter struct { ... }

// TODO: func (sr *StatusReporter) Info(msg string) { ... }
// TODO: func (sr *StatusReporter) Warn(msg string) { ... }
// TODO: func (sr *StatusReporter) Error(msg string) { ... }
// TODO: func (sr *StatusReporter) Success(msg string) { ... }
// TODO: func (sr *StatusReporter) Debug(msg string) { ... }

func main() {
	fmt.Println("=== Status Reporter (com cores) ===\n")

	// TODO: Criar StatusReporter
	// TODO: Simular relatório de deploy:
	//   Info("Iniciando deploy v2.1.0")
	//   Info("Conectando ao cluster...")
	//   Success("Conectado ao cluster prod-01")
	//   Warn("Pod api-7d com alto uso de CPU")
	//   Error("Timeout ao atualizar pod api-3a")
	//   Success("Deploy concluído com sucesso")
	//   Debug("Tempo total: 8.2s")

	fmt.Println("Implementar StatusReporter com github.com/fatih/color!")
	fmt.Println("Execute: go get github.com/fatih/color")
}
