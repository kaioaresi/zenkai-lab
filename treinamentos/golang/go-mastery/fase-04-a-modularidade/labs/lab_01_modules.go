// Lab 01 — Go Modules
// Objetivo: Entender o sistema de módulos — go.mod, versionamento,
// gerenciamento de dependências, comandos úteis
// Este arquivo demonstra conceitos com exemplos e comentários
//
// Execute: go run lab_01_modules.go

package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("=== Go Modules ===\n")

	// ============================================================
	// 1. O QUE É UM MÓDULO?
	// ============================================================

	fmt.Println("--- 1. O que é um Módulo ---")
	fmt.Println("  Um módulo é uma coleção de pacotes Go com versionamento.")
	fmt.Println("  Definido pelo arquivo go.mod na raiz do projeto.")
	fmt.Println("  Introduzido no Go 1.11, obrigatório desde Go 1.16.")

	// ============================================================
	// 2. go.mod — ESTRUTURA
	// ============================================================

	fmt.Println("\n--- 2. Estrutura do go.mod ---")

	gomod := `
  // Exemplo de go.mod:
  module github.com/usuario/meu-projeto    // caminho do módulo

  go 1.22                                   // versão mínima do Go

  require (
      github.com/fatih/color v1.16.0       // dependência direta
      golang.org/x/text v0.14.0            // dependência direta
  )

  require (
      github.com/mattn/go-colorable v0.1.13 // indirect (dependência de dependência)
      github.com/mattn/go-isatty v0.0.20    // indirect
      golang.org/x/sys v0.15.0              // indirect
  )

  // Outros blocos possíveis:
  // replace github.com/old/pkg => github.com/new/pkg v1.0.0
  // exclude github.com/broken/pkg v0.1.0
  // retract v1.0.0  // marca versão como retirada`

	fmt.Println(gomod)

	// ============================================================
	// 3. VERSIONAMENTO SEMÂNTICO (SemVer)
	// ============================================================

	fmt.Println("\n--- 3. Versionamento Semântico ---")
	fmt.Println("  Formato: vMAJOR.MINOR.PATCH")
	fmt.Println()

	versions := []struct {
		version string
		meaning string
	}{
		{"v1.0.0", "Versão estável inicial"},
		{"v1.1.0", "MINOR: novas funcionalidades, compatível"},
		{"v1.1.1", "PATCH: bug fix, compatível"},
		{"v2.0.0", "MAJOR: breaking changes!"},
	}
	for _, v := range versions {
		fmt.Printf("  %-10s → %s\n", v.version, v.meaning)
	}

	fmt.Println("\n  Regra importante para v2+:")
	fmt.Println("  O import path MUDA: github.com/user/pkg/v2")
	fmt.Println("  Isto permite v1 e v2 coexistirem no mesmo projeto!")

	// ============================================================
	// 4. COMANDOS ESSENCIAIS
	// ============================================================

	fmt.Println("\n--- 4. Comandos Essenciais ---")

	commands := []struct {
		cmd  string
		desc string
	}{
		{"go mod init github.com/user/pkg", "Criar módulo novo"},
		{"go mod tidy", "Limpar: adiciona faltantes, remove não usadas"},
		{"go mod download", "Baixar dependências para cache local"},
		{"go mod verify", "Verificar integridade das dependências"},
		{"go mod graph", "Mostrar grafo de dependências"},
		{"go mod vendor", "Copiar dependências para vendor/"},
		{"go mod edit -replace=old=new", "Substituir módulo (dev local)"},
		{"go get github.com/pkg@v1.2.3", "Adicionar/atualizar dependência"},
		{"go get github.com/pkg@latest", "Pegar última versão"},
		{"go get -u ./...", "Atualizar todas as dependências"},
		{"go list -m all", "Listar todos os módulos"},
		{"go list -m -versions github.com/pkg", "Listar versões disponíveis"},
	}
	for _, c := range commands {
		fmt.Printf("  %-45s  %s\n", c.cmd, c.desc)
	}

	// ============================================================
	// 5. go.sum — Integridade e Segurança
	// ============================================================

	fmt.Println("\n--- 5. go.sum ---")
	fmt.Println("  go.sum contém hashes criptográficos de cada dependência.")
	fmt.Println("  Garante que as dependências não foram alteradas.")
	fmt.Println("  SEMPRE commitar go.sum junto com go.mod!")
	fmt.Println()
	fmt.Println("  Exemplo de entrada no go.sum:")
	fmt.Println("  github.com/fatih/color v1.16.0 h1:abc123...")
	fmt.Println("  github.com/fatih/color v1.16.0/go.mod h1:def456...")
	fmt.Println()
	fmt.Println("  Go usa sum.golang.org como servidor de verificação (transparency log)")

	// ============================================================
	// 6. GOPROXY E GOPRIVATE
	// ============================================================

	fmt.Println("\n--- 6. GOPROXY e GOPRIVATE ---")
	fmt.Println("  GOPROXY=https://proxy.golang.org,direct")
	fmt.Println("    → Proxy padrão do Go. Cacheia módulos públicos.")
	fmt.Println("    → 'direct' como fallback para ir direto ao repositório.")
	fmt.Println()
	fmt.Println("  GOPRIVATE=github.com/minha-empresa/*")
	fmt.Println("    → Módulos privados: não passa pelo proxy público.")
	fmt.Println("    → Configure para repos privados da empresa.")
	fmt.Println()
	fmt.Println("  GONOSUMCHECK=github.com/minha-empresa/*")
	fmt.Println("    → Pula verificação de checksum para esses módulos.")

	// ============================================================
	// 7. REPLACE — Desenvolvimento local
	// ============================================================

	fmt.Println("\n--- 7. replace (desenvolvimento local) ---")

	replaceExample := `
  // No go.mod, para usar versão local de um módulo:
  replace github.com/user/shared-lib => ../shared-lib

  // Ou para forçar uma versão específica:
  replace github.com/broken/pkg v1.0.0 => github.com/fixed/pkg v1.1.0

  // Via comando:
  go mod edit -replace=github.com/user/pkg=../local-pkg

  // Remover replace:
  go mod edit -dropreplace=github.com/user/pkg

  // IMPORTANTE: replace é LOCAL. Não afeta quem importa seu módulo.`

	fmt.Println(replaceExample)

	// ============================================================
	// 8. WORKFLOW TÍPICO
	// ============================================================

	fmt.Println("\n--- 8. Workflow Típico ---")

	steps := []string{
		"mkdir meu-projeto && cd meu-projeto",
		"go mod init github.com/user/meu-projeto",
		"# escrever código, importar pacotes",
		"go mod tidy                    # sincronizar dependências",
		"go build ./...                 # compilar tudo",
		"go test ./...                  # testar tudo",
		"git add go.mod go.sum          # commitar módulo",
		"git tag v1.0.0 && git push --tags  # publicar versão",
	}
	for i, step := range steps {
		fmt.Printf("  %d. %s\n", i+1, step)
	}

	// ============================================================
	// 9. MULTI-MODULE WORKSPACE (Go 1.18+)
	// ============================================================

	fmt.Println("\n--- 9. Workspace (go.work) ---")

	workspace := `
  // go.work permite trabalhar com múltiplos módulos locais:
  go 1.22

  use (
      ./api
      ./shared
      ./worker
  )

  // Criar: go work init ./api ./shared ./worker
  // Adicionar: go work use ./new-module
  // NÃO commitar go.work (é para dev local)`

	fmt.Println(workspace)

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: Go Modules é o sistema de dependências padrão.")
	fmt.Println("Sempre 'go mod tidy' antes de commitar.")
	fmt.Println("Commitar go.mod E go.sum. Nunca editar go.sum manualmente.")
}
