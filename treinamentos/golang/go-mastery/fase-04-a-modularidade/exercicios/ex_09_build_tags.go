// Exercicio 09 — Build Tags
// Dificuldade: Medio
//
// OBJETIVO:
// Entender build tags (build constraints) para compilação condicional.
//
// CONCEITO:
// Build tags permitem incluir/excluir arquivos da compilação
// baseado em condições (OS, arch, tags customizadas).
//
// SINTAXE (Go 1.17+):
//   //go:build linux
//   //go:build windows && amd64
//   //go:build !production
//   //go:build integration
//
// SINTAXE LEGADA (antes de Go 1.17):
//   // +build linux
//   // +build !production
//
// REQUISITOS:
// 1. Criar 3 arquivos (conceitual — descreva no main como fariam):
//    - config_dev.go    com //go:build !production
//    - config_prod.go   com //go:build production
//    - config.go        (interface comum)
//
// 2. config_dev.go deve retornar:
//    - Debug: true
//    - LogLevel: "debug"
//    - DatabaseURL: "sqlite://:memory:"
//
// 3. config_prod.go deve retornar:
//    - Debug: false
//    - LogLevel: "info"
//    - DatabaseURL: "postgres://prod-server:5432/app"
//
// 4. Demonstrar como compilar:
//    go build -tags production -o app-prod .
//    go build -o app-dev .  (sem tag = dev)
//
// 5. Demonstrar build tags para testes:
//    go test -tags integration ./...
//
// DICA:
// - Build tags devem ser a PRIMEIRA linha do arquivo
// - Linha em branco obrigatória entre build tag e package
// - Use go vet para validar build tags

package main

import "fmt"

// Config representa a configuração da aplicação
type Config struct {
	Debug       bool
	LogLevel    string
	DatabaseURL string
	AppName     string
}

// Simulação: em projetos reais, cada config estaria em arquivo separado
// com build tags diferentes.

func getDevConfig() Config {
	return Config{
		Debug:       true,
		LogLevel:    "debug",
		DatabaseURL: "sqlite://:memory:",
		AppName:     "myapp-dev",
	}
}

func getProdConfig() Config {
	return Config{
		Debug:       false,
		LogLevel:    "info",
		DatabaseURL: "postgres://prod-server:5432/app",
		AppName:     "myapp",
	}
}

func main() {
	fmt.Println("Exercicio 09 — Build Tags")
	fmt.Println()

	// TODO: Criar os arquivos separados com build tags reais:
	//
	// --- config.go ---
	// package main
	// type Config struct { ... }
	// func GetConfig() Config  // implementada nos arquivos condicionais
	//
	// --- config_dev.go ---
	// //go:build !production
	//
	// package main
	// func GetConfig() Config {
	//     return Config{Debug: true, LogLevel: "debug", ...}
	// }
	//
	// --- config_prod.go ---
	// //go:build production
	//
	// package main
	// func GetConfig() Config {
	//     return Config{Debug: false, LogLevel: "info", ...}
	// }

	fmt.Println("Simulação (sem build tags reais neste arquivo único):")
	fmt.Println()

	dev := getDevConfig()
	prod := getProdConfig()

	fmt.Println("  Config DEV (go build -o app):")
	fmt.Printf("    Debug=%t, LogLevel=%s, DB=%s\n", dev.Debug, dev.LogLevel, dev.DatabaseURL)

	fmt.Println("  Config PROD (go build -tags production -o app):")
	fmt.Printf("    Debug=%t, LogLevel=%s, DB=%s\n", prod.Debug, prod.LogLevel, prod.DatabaseURL)

	fmt.Println()
	fmt.Println("Comandos para compilação condicional:")
	fmt.Println("  go build -o app-dev .")
	fmt.Println("  go build -tags production -o app-prod .")
	fmt.Println("  go test -tags integration ./...")
	fmt.Println()
	fmt.Println("DESAFIO: Separe este código em 3 arquivos com build tags reais!")
}
