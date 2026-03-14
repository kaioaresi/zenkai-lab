// Lab 02 — Version Injection com ldflags
// Objetivo: Demonstrar como injetar versao, commit e data de build
// em variaveis Go via -ldflags no momento da compilacao.
//
// Execute:
//   go run lab_02_version.go
//
// Para testar com valores reais:
//   go run -ldflags "-X main.Version=v1.2.3 -X main.GitCommit=abc1234 -X main.BuildDate=2024-01-15T10:30:00Z" lab_02_version.go

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
)

// ============================================================
// Variaveis injetadas em tempo de BUILD via -ldflags
// ============================================================

// Estas variaveis sao definidas com valores padrao.
// Em tempo de build, -ldflags "-X main.Version=v1.0.0" substitui o valor.
var (
	Version   = "dev"     // Versao semantica (git tag)
	GitCommit = "unknown" // Hash curto do commit
	BuildDate = "unknown" // Data UTC do build
)

// ============================================================
// VersionInfo — Struct para serializar versao
// ============================================================

// VersionInfo contem todas as informacoes de versao
type VersionInfo struct {
	Version   string `json:"version"`
	GitCommit string `json:"git_commit"`
	BuildDate string `json:"build_date"`
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	Compiler  string `json:"compiler"`
}

// NewVersionInfo cria VersionInfo com dados atuais
func NewVersionInfo() VersionInfo {
	return VersionInfo{
		Version:   Version,
		GitCommit: GitCommit,
		BuildDate: BuildDate,
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		Compiler:  runtime.Compiler,
	}
}

// String retorna versao formatada para humanos
func (v VersionInfo) String() string {
	return fmt.Sprintf("%s (commit: %s, built: %s, %s %s/%s)",
		v.Version, v.GitCommit, v.BuildDate,
		v.GoVersion, v.OS, v.Arch)
}

// JSON retorna versao como JSON indentado
func (v VersionInfo) JSON() string {
	data, _ := json.MarshalIndent(v, "", "  ")
	return string(data)
}

func main() {
	fmt.Println("=== Version Injection com ldflags ===\n")

	info := NewVersionInfo()

	// Verificar se foi chamado com --version
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println(info)
		return
	}

	if len(os.Args) > 1 && os.Args[1] == "--version-json" {
		fmt.Println(info.JSON())
		return
	}

	// ============================================================
	// DEMONSTRACAO
	// ============================================================

	fmt.Println("--- Informacoes de Versao ---")
	fmt.Printf("  Version:    %s\n", Version)
	fmt.Printf("  Git Commit: %s\n", GitCommit)
	fmt.Printf("  Build Date: %s\n", BuildDate)
	fmt.Printf("  Go Version: %s\n", runtime.Version())
	fmt.Printf("  OS/Arch:    %s/%s\n", runtime.GOOS, runtime.GOARCH)

	fmt.Println("\n--- String Formatada ---")
	fmt.Printf("  %s\n", info)

	fmt.Println("\n--- JSON ---")
	fmt.Println(info.JSON())

	// ============================================================
	// COMO USAR
	// ============================================================
	fmt.Println("\n--- Como Injetar Valores ---")
	fmt.Println(`
  # Build com versao injetada:
  go build -ldflags "\
    -X main.Version=v1.2.3 \
    -X main.GitCommit=$(git rev-parse --short HEAD) \
    -X main.BuildDate=$(date -u +%%Y-%%m-%%dT%%H:%%M:%%SZ)" \
    -o minha-app .

  # Em Makefile (automatico):
  VERSION := $(shell git describe --tags --always --dirty)
  GIT_COMMIT := $(shell git rev-parse --short HEAD)
  BUILD_DATE := $(shell date -u '+%%Y-%%m-%%dT%%H:%%M:%%SZ')

  LDFLAGS := -ldflags "-s -w \
    -X main.Version=$(VERSION) \
    -X main.GitCommit=$(GIT_COMMIT) \
    -X main.BuildDate=$(BUILD_DATE)"

  build:
    go build $(LDFLAGS) -o bin/app .

  # Para pacotes internos, use o caminho completo:
  # -X github.com/user/repo/internal/version.Version=v1.0.0

  # Teste rapido com go run:
  go run -ldflags "-X main.Version=v1.0.0" lab_02_version.go --version
`)

	fmt.Println("---------------------------------------------")
	fmt.Println("PONTO CHAVE:")
	fmt.Println("  -ldflags \"-X pkg.Var=value\" injeta valores em tempo de build")
	fmt.Println("  -s -w remove debug symbols (binario menor)")
	fmt.Println("  runtime.Version(), GOOS, GOARCH sempre disponiveis")
	fmt.Println("  Padrao: --version flag para CLI tools")
}
