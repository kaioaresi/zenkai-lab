// Lab 02 — Internal Packages em Go
// Objetivo: Entender o padrão internal/ — encapsulamento forçado pelo compilador
// Este arquivo demonstra o conceito com exemplos e estrutura de diretórios
//
// Execute: go run lab_02_internal.go

package main

import (
	"fmt"
	"strings"
)

// ============================================================
// O PADRÃO internal/
// ============================================================
//
// Go tem um mecanismo especial para pacotes dentro de diretórios
// chamados "internal". O COMPILADOR impede imports de fora.
//
// Regra: um pacote internal/ só pode ser importado por código
// que esteja NO MESMO DIRETÓRIO PAI (ou sub-diretórios dele).

func main() {
	fmt.Println("=== Internal Packages em Go ===\n")

	// ============================================================
	// 1. ESTRUTURA DE DIRETÓRIOS
	// ============================================================

	fmt.Println("--- 1. Estrutura de Diretórios ---")

	tree := `
  meu-projeto/
  ├── go.mod
  ├── cmd/
  │   └── server/
  │       └── main.go              ✅ Pode importar internal/
  ├── internal/                    ← Pacotes PRIVADOS do módulo
  │   ├── config/
  │   │   └── config.go            Só acessível dentro de meu-projeto/
  │   ├── database/
  │   │   └── db.go                Só acessível dentro de meu-projeto/
  │   └── validator/
  │       └── validator.go         Só acessível dentro de meu-projeto/
  ├── pkg/                         ← Pacotes PÚBLICOS (importáveis por outros)
  │   └── models/
  │       └── user.go              Qualquer módulo pode importar
  └── api/
      ├── handler.go               ✅ Pode importar internal/
      └── internal/                ← internal ANINHADO (só para api/)
          └── middleware/
              └── auth.go          Só acessível dentro de api/`

	fmt.Println(tree)

	// ============================================================
	// 2. REGRAS DE ACESSO
	// ============================================================

	fmt.Println("\n--- 2. Regras de Acesso ---")

	rules := []struct {
		from   string
		to     string
		ok     bool
		reason string
	}{
		{"cmd/server/main.go", "internal/config", true,
			"Mesmo módulo, acima de internal/"},
		{"api/handler.go", "internal/database", true,
			"Mesmo módulo, acima de internal/"},
		{"pkg/models/user.go", "internal/validator", true,
			"Mesmo módulo, acima de internal/"},
		{"(outro módulo)", "internal/config", false,
			"Outro módulo NÃO pode importar internal/"},
		{"api/handler.go", "api/internal/middleware", true,
			"Dentro de api/, acima de api/internal/"},
		{"cmd/server/main.go", "api/internal/middleware", false,
			"cmd/ está fora de api/, não pode acessar api/internal/"},
	}

	for _, r := range rules {
		status := "✅"
		if !r.ok {
			status = "❌"
		}
		fmt.Printf("  %s  %-30s → %-25s  %s\n", status, r.from, r.to, r.reason)
	}

	// ============================================================
	// 3. EXEMPLO: internal/config
	// ============================================================

	fmt.Println("\n--- 3. Exemplo: internal/config ---")

	configCode := `
  // internal/config/config.go
  package config

  import "os"

  // Config contém a configuração da aplicação
  type Config struct {
      Port     int
      DBHost   string
      LogLevel string
  }

  // Load carrega configuração do ambiente
  func Load() *Config {
      return &Config{
          Port:     getEnvInt("PORT", 8080),
          DBHost:   getEnvStr("DB_HOST", "localhost"),
          LogLevel: getEnvStr("LOG_LEVEL", "info"),
      }
  }

  // funções não exportadas — privadas ao pacote config
  func getEnvStr(key, fallback string) string {
      if v := os.Getenv(key); v != "" {
          return v
      }
      return fallback
  }`

	fmt.Println(configCode)

	// ============================================================
	// 4. EXEMPLO: Quem pode e quem NÃO pode importar
	// ============================================================

	fmt.Println("\n--- 4. Imports Válidos e Inválidos ---")

	validCode := `
  // cmd/server/main.go — ✅ VÁLIDO
  package main

  import (
      "github.com/user/meu-projeto/internal/config"    // ✅ OK
      "github.com/user/meu-projeto/internal/database"   // ✅ OK
      "github.com/user/meu-projeto/pkg/models"          // ✅ OK (público)
  )

  func main() {
      cfg := config.Load()
      // ...
  }`

	fmt.Println(validCode)

	invalidCode := `
  // Em OUTRO módulo (github.com/outro/projeto) — ❌ INVÁLIDO
  package main

  import (
      "github.com/user/meu-projeto/internal/config"  // ❌ ERRO DE COMPILAÇÃO!
      // use of internal package not allowed

      "github.com/user/meu-projeto/pkg/models"       // ✅ OK (pkg/ é público)
  )`

	fmt.Println(invalidCode)

	// ============================================================
	// 5. QUANDO USAR internal/
	// ============================================================

	fmt.Println("\n--- 5. Quando Usar ---")

	useCases := []string{
		"Código que é implementação interna, não API pública",
		"Helpers e utilitários específicos do projeto",
		"Tipos que podem mudar sem aviso (sem garantia de compatibilidade)",
		"Lógica de negócio que não deve ser importada por outros módulos",
		"Database repositories, config loaders, validators internos",
	}
	for _, uc := range useCases {
		fmt.Printf("  - %s\n", uc)
	}

	// ============================================================
	// 6. internal/ vs pkg/ vs cmd/
	// ============================================================

	fmt.Println("\n--- 6. internal/ vs pkg/ vs cmd/ ---")

	comparison := []struct {
		dir  string
		desc string
	}{
		{"cmd/", "Binários/executáveis (package main)"},
		{"internal/", "Código privado do módulo (compilador impede import externo)"},
		{"pkg/", "Código público reutilizável (convenção, sem enforcement)"},
	}
	for _, c := range comparison {
		fmt.Printf("  %-12s → %s\n", c.dir, c.desc)
	}

	fmt.Println()
	fmt.Println("  NOTA: pkg/ é convenção, NÃO é enforcement do compilador.")
	fmt.Println("  internal/ é a ÚNICA forma de impedir imports pelo compilador.")
	fmt.Println("  Projetos modernos tendem a usar menos pkg/ e mais internal/.")

	// Demonstrar o conceito com código real simulado
	fmt.Println("\n--- 7. Simulação Prática ---")
	demonstrateInternal()

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: internal/ é a ferramenta de encapsulamento do Go.")
	fmt.Println("Use para código que NÃO é API pública do seu módulo.")
	fmt.Println("O compilador garante — não é apenas convenção!")
}

// demonstrateInternal simula o comportamento de pacotes internal
func demonstrateInternal() {
	// Simulando o que seria internal/validator
	type Validator struct {
		rules map[string]func(string) bool
	}

	v := Validator{
		rules: map[string]func(string) bool{
			"email":    func(s string) bool { return strings.Contains(s, "@") },
			"notempty": func(s string) bool { return len(s) > 0 },
		},
	}

	tests := map[string]string{
		"email":    "alice@go.dev",
		"notempty": "",
	}

	for rule, value := range tests {
		if fn, ok := v.rules[rule]; ok {
			status := "PASS"
			if !fn(value) {
				status = "FAIL"
			}
			fmt.Printf("  Validate(%s, %q): %s\n", rule, value, status)
		}
	}
	fmt.Println("  (Este validator estaria em internal/ — inacessível externamente)")
}
