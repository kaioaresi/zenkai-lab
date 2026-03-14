// Lab 00 — Cobra CLI Basics
// Objetivo: Demonstrar padrões Cobra para CLI: comandos, flags, args
//
// Execute: go run lab_00_cobra.go
// Execute: go run lab_00_cobra.go version
// Execute: go run lab_00_cobra.go greet --name "Gopher" --shout
// Execute: go run lab_00_cobra.go scan --region us-east-1 --timeout 30
//
// NOTA: Este lab requer o pacote cobra. Instale com:
//   go get github.com/spf13/cobra
//
// Se estiver fora de um módulo Go:
//   go mod init lab_cobra && go get github.com/spf13/cobra

package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// ============================================================
// 1. Variáveis de flags (persistentes e locais)
// ============================================================

var (
	// Flag persistente (disponível em todos os subcomandos)
	verbose bool

	// Flags do comando greet
	greetName  string
	greetShout bool

	// Flags do comando scan
	scanRegion  string
	scanTimeout int
	scanFormat  string
)

// ============================================================
// 2. Root Command — comando principal da CLI
// ============================================================

// rootCmd é o comando raiz — executado quando nenhum subcomando é fornecido
var rootCmd = &cobra.Command{
	Use:   "mytool",
	Short: "Ferramenta CLI de exemplo",
	Long: `MyTool é uma ferramenta CLI de demonstração que mostra
os padrões do Cobra para construir CLIs em Go.

Exemplos:
  mytool version
  mytool greet --name "Mundo"
  mytool scan --region us-east-1`,

	// Run é executado quando o comando raiz é chamado sem subcomandos
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("=== MyTool CLI ===")
		fmt.Println()
		fmt.Println("Use --help para ver os comandos disponíveis")
		fmt.Println()

		if verbose {
			fmt.Println("[VERBOSE] Modo verbose ativado")
		}
	},
}

// ============================================================
// 3. Version Command — subcomando simples
// ============================================================

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Exibe a versão da ferramenta",
	// Aliases permitem chamar o comando por nomes alternativos
	Aliases: []string{"ver", "v"},
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("mytool v1.0.0")
		fmt.Printf("Build: %s\n", time.Now().Format("2006-01-02"))
		fmt.Println("Go: go1.24")

		if verbose {
			fmt.Println("[VERBOSE] Compilado com todas as flags de debug")
		}
	},
}

// ============================================================
// 4. Greet Command — subcomando com flags locais
// ============================================================

var greetCmd = &cobra.Command{
	Use:   "greet",
	Short: "Envia uma saudação",
	Long:  "Envia uma saudação personalizada com opções de formatação",
	Example: `  mytool greet --name "Gopher"
  mytool greet --name "Mundo" --shout`,
	Run: func(cmd *cobra.Command, args []string) {
		msg := fmt.Sprintf("Olá, %s!", greetName)

		if greetShout {
			msg = strings.ToUpper(msg)
		}

		fmt.Println(msg)

		if verbose {
			fmt.Printf("[VERBOSE] Nome: %s, Shout: %v\n", greetName, greetShout)
		}
	},
}

// ============================================================
// 5. Scan Command — subcomando com múltiplas flags
// ============================================================

var scanCmd = &cobra.Command{
	Use:   "scan [target]",
	Short: "Simula um scan de infraestrutura",
	Long:  "Realiza um scan simulado em uma região da cloud",
	// Args valida os argumentos posicionais
	Args: cobra.MaximumNArgs(1), // aceita 0 ou 1 argumento
	Run: func(cmd *cobra.Command, args []string) {
		target := "all"
		if len(args) > 0 {
			target = args[0]
		}

		fmt.Println("=== Scan de Infraestrutura ===")
		fmt.Printf("Região:  %s\n", scanRegion)
		fmt.Printf("Target:  %s\n", target)
		fmt.Printf("Timeout: %ds\n", scanTimeout)
		fmt.Printf("Formato: %s\n", scanFormat)
		fmt.Println()

		if verbose {
			fmt.Println("[VERBOSE] Configuração detalhada:")
			fmt.Printf("  região=%s timeout=%d formato=%s target=%s\n",
				scanRegion, scanTimeout, scanFormat, target)
		}

		// Simula scan
		fmt.Println("Iniciando scan...")
		resources := []struct {
			Type   string
			Name   string
			Status string
		}{
			{"EC2", "web-server-01", "running"},
			{"EC2", "api-server-01", "running"},
			{"RDS", "main-db", "available"},
			{"S3", "app-assets", "active"},
			{"Lambda", "process-orders", "active"},
		}

		for i, r := range resources {
			time.Sleep(100 * time.Millisecond) // Simula delay
			fmt.Printf("  [%d/%d] %s/%s → %s\n", i+1, len(resources), r.Type, r.Name, r.Status)
		}

		fmt.Printf("\nScan concluído! %d recursos encontrados.\n", len(resources))
	},
}

// ============================================================
// 6. Init — registra comandos e flags
// ============================================================

func init() {
	// Flag persistente — disponível em TODOS os subcomandos
	// PersistentFlags() propaga para todos os filhos
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "saída detalhada")

	// Registrando subcomandos no root
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(greetCmd)
	rootCmd.AddCommand(scanCmd)

	// Flags locais do greet — só disponíveis neste comando
	greetCmd.Flags().StringVarP(&greetName, "name", "n", "Mundo", "nome para saudar")
	greetCmd.Flags().BoolVarP(&greetShout, "shout", "s", false, "GRITAR a saudação")

	// Flags locais do scan
	scanCmd.Flags().StringVarP(&scanRegion, "region", "r", "us-east-1", "região da cloud")
	scanCmd.Flags().IntVarP(&scanTimeout, "timeout", "t", 60, "timeout em segundos")
	scanCmd.Flags().StringVarP(&scanFormat, "format", "f", "table", "formato de saída (table, json, yaml)")
}

// ============================================================
// 7. Main
// ============================================================

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
