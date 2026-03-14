// Lab 03 — Multi-Format Output
// Objetivo: Mesmos dados em JSON, YAML, Table; detecção de terminal
//
// Execute: go run lab_03_output.go
// Execute: go run lab_03_output.go --format json
// Execute: go run lab_03_output.go --format yaml
// Execute: go run lab_03_output.go --format table
// Execute: go run lab_03_output.go | cat    (pipe → JSON automático)
//
// NOTA: Para YAML, instale: go get gopkg.in/yaml.v3
// Este lab funciona sem yaml.v3 — faz YAML manual se não disponível

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"golang.org/x/term"
)

// ============================================================
// 1. Dados — struct e dados de exemplo
// ============================================================

// Service representa um serviço monitorado
type Service struct {
	Name     string  `json:"name" yaml:"name"`
	Status   string  `json:"status" yaml:"status"`
	Region   string  `json:"region" yaml:"region"`
	CPU      float64 `json:"cpu_percent" yaml:"cpu_percent"`
	Memory   int     `json:"memory_mb" yaml:"memory_mb"`
	Replicas int     `json:"replicas" yaml:"replicas"`
}

// getSampleData retorna dados de exemplo
func getSampleData() []Service {
	return []Service{
		{Name: "api-gateway", Status: "healthy", Region: "us-east-1", CPU: 45.2, Memory: 512, Replicas: 3},
		{Name: "auth-service", Status: "healthy", Region: "us-east-1", CPU: 22.8, Memory: 256, Replicas: 2},
		{Name: "order-service", Status: "degraded", Region: "eu-west-1", CPU: 89.5, Memory: 1024, Replicas: 4},
		{Name: "payment-api", Status: "healthy", Region: "us-west-2", CPU: 15.3, Memory: 384, Replicas: 2},
		{Name: "notification", Status: "down", Region: "us-east-1", CPU: 0.0, Memory: 0, Replicas: 0},
		{Name: "analytics", Status: "healthy", Region: "eu-west-1", CPU: 67.1, Memory: 2048, Replicas: 5},
	}
}

// ============================================================
// 2. Output: JSON
// ============================================================

func outputJSON(services []Service) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(services)
}

// ============================================================
// 3. Output: YAML (manual, sem dependência externa)
// ============================================================

// outputYAML gera YAML manualmente
// NOTA: Em produção, use gopkg.in/yaml.v3:
//   import "gopkg.in/yaml.v3"
//   yaml.NewEncoder(os.Stdout).Encode(services)
func outputYAML(services []Service) error {
	for i, s := range services {
		if i > 0 {
			fmt.Println()
		}
		fmt.Printf("- name: %s\n", s.Name)
		fmt.Printf("  status: %s\n", s.Status)
		fmt.Printf("  region: %s\n", s.Region)
		fmt.Printf("  cpu_percent: %.1f\n", s.CPU)
		fmt.Printf("  memory_mb: %d\n", s.Memory)
		fmt.Printf("  replicas: %d\n", s.Replicas)
	}
	return nil
}

// ============================================================
// 4. Output: Table (formatação alinhada)
// ============================================================

func outputTable(services []Service) error {
	// tabwriter alinha colunas automaticamente
	// minwidth=0, tabwidth=4, padding=2, padchar=' '
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)

	// Header
	fmt.Fprintln(w, "NAME\tSTATUS\tREGION\tCPU%\tMEMORY\tREPLICAS")
	fmt.Fprintln(w, "----\t------\t------\t----\t------\t--------")

	for _, s := range services {
		// Indicador visual de status
		statusIcon := statusIndicator(s.Status)

		fmt.Fprintf(w, "%s\t%s %s\t%s\t%.1f\t%d MB\t%d\n",
			s.Name,
			statusIcon, s.Status,
			s.Region,
			s.CPU,
			s.Memory,
			s.Replicas,
		)
	}

	w.Flush()

	// Resumo
	fmt.Println()
	healthy, degraded, down := countByStatus(services)
	fmt.Printf("Total: %d | Healthy: %d | Degraded: %d | Down: %d\n",
		len(services), healthy, degraded, down)

	return nil
}

// statusIndicator retorna um indicador textual para o status
func statusIndicator(status string) string {
	switch status {
	case "healthy":
		return "[OK]"
	case "degraded":
		return "[!!]"
	case "down":
		return "[XX]"
	default:
		return "[??]"
	}
}

func countByStatus(services []Service) (healthy, degraded, down int) {
	for _, s := range services {
		switch s.Status {
		case "healthy":
			healthy++
		case "degraded":
			degraded++
		case "down":
			down++
		}
	}
	return
}

// ============================================================
// 5. Terminal Detection — detecta se stdout é terminal ou pipe
// ============================================================

// isTerminal verifica se stdout é um terminal interativo
// Quando stdout é redirecionado (pipe ou arquivo), não é terminal
func isTerminal() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}

// ============================================================
// 6. Smart Output Selection
// ============================================================

// selectFormat escolhe o formato baseado na flag ou detecção de terminal
func selectFormat(requestedFormat string) string {
	if requestedFormat != "" {
		return requestedFormat
	}

	// Smart selection: table para terminal, JSON para pipe
	if isTerminal() {
		return "table"
	}
	return "json"
}

// output escreve os dados no formato escolhido
func output(services []Service, format string) error {
	switch strings.ToLower(format) {
	case "json":
		return outputJSON(services)
	case "yaml":
		return outputYAML(services)
	case "table":
		return outputTable(services)
	default:
		return fmt.Errorf("formato desconhecido: %s (use: json, yaml, table)", format)
	}
}

// ============================================================
// 7. Main
// ============================================================

func main() {
	// Ler formato do argumento
	var requestedFormat string
	for i, arg := range os.Args[1:] {
		if arg == "--format" || arg == "-f" {
			if i+1 < len(os.Args[1:]) {
				requestedFormat = os.Args[i+2]
			}
		}
		// Aceita formato direto: go run lab_03_output.go json
		if arg == "json" || arg == "yaml" || arg == "table" {
			requestedFormat = arg
		}
	}

	// Smart format selection
	format := selectFormat(requestedFormat)

	// Só mostra header se for terminal (não poluir pipe)
	if isTerminal() {
		fmt.Println("=== Multi-Format Output ===")
		fmt.Printf("Formato: %s (terminal: %v)\n\n", format, isTerminal())
	}

	services := getSampleData()

	if err := output(services, format); err != nil {
		fmt.Fprintf(os.Stderr, "Erro: %v\n", err)
		os.Exit(1)
	}

	if isTerminal() {
		fmt.Println()
		fmt.Println("Teste smart output:")
		fmt.Println("  go run lab_03_output.go              → table (terminal)")
		fmt.Println("  go run lab_03_output.go | cat        → json (pipe)")
		fmt.Println("  go run lab_03_output.go --format yaml")
	}
}
