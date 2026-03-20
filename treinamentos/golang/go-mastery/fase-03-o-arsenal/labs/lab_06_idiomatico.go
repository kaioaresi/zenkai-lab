// =============================================================================
// Lab 06 — Go Idiomático: Escrevendo Como um Gopher
// =============================================================================
//
// Neste lab você vai praticar padrões idiomáticos de Go que tornam o código
// mais limpo, eficiente e fácil de ler. Cada seção demonstra o padrão "errado"
// (funciona mas não é idiomático) e o padrão "correto".
//
// Execute: go run lab_06_idiomatico.go
// =============================================================================

package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// =============================================================================
// 1. strings.EqualFold — comparação case-insensitive sem alocação
// =============================================================================

func compareHostsWrong(a, b string) bool {
	// ❌ ToLower aloca 2 strings novas na heap
	return strings.ToLower(a) == strings.ToLower(b)
}

func compareHostsRight(a, b string) bool {
	// ✅ EqualFold compara byte a byte com Unicode case folding — zero alocação
	return strings.EqualFold(a, b)
}

// Benchmark para ver a diferença
func BenchmarkCompareWrong(b *testing.B) {
	for b.Loop() {
		compareHostsWrong("Production-Server-01", "production-server-01")
	}
}

func BenchmarkCompareRight(b *testing.B) {
	for b.Loop() {
		compareHostsRight("Production-Server-01", "production-server-01")
	}
}

// =============================================================================
// 2. slices.Contains — busca em slice sem loop manual
// =============================================================================

func isAllowedEnvWrong(env string) bool {
	allowed := []string{"dev", "staging", "prod"}
	// ❌ Loop manual para algo tão simples
	for _, e := range allowed {
		if e == env {
			return true
		}
	}
	return false
}

func isAllowedEnvRight(env string) bool {
	allowed := []string{"dev", "staging", "prod"}
	// ✅ Go 1.21+ — intenção clara, uma linha
	return slices.Contains(allowed, env)
}

// =============================================================================
// 3. Early return — guard clauses em vez de if-else aninhado
// =============================================================================

type DeployRequest struct {
	Service string
	Version string
	Env     string
}

// ❌ Pirâmide da perdição — cada validação adiciona um nível
func validateDeployWrong(req DeployRequest) error {
	if req.Service != "" {
		if req.Version != "" {
			if req.Env == "dev" || req.Env == "staging" || req.Env == "prod" {
				return nil
			} else {
				return fmt.Errorf("env inválido: %s", req.Env)
			}
		} else {
			return fmt.Errorf("version é obrigatório")
		}
	} else {
		return fmt.Errorf("service é obrigatório")
	}
}

// ✅ Guard clauses — fluxo linear, fácil de ler e estender
func validateDeployRight(req DeployRequest) error {
	if req.Service == "" {
		return fmt.Errorf("service é obrigatório")
	}
	if req.Version == "" {
		return fmt.Errorf("version é obrigatório")
	}
	validEnvs := []string{"dev", "staging", "prod"}
	if !slices.Contains(validEnvs, req.Env) {
		return fmt.Errorf("env inválido: %s", req.Env)
	}
	return nil
}

// =============================================================================
// 4. append com spread — merge de slices sem loop
// =============================================================================

func mergeHostsWrong(primary, secondary []string) []string {
	result := make([]string, len(primary))
	copy(result, primary)
	// ❌ Loop desnecessário
	for _, h := range secondary {
		result = append(result, h)
	}
	return result
}

func mergeHostsRight(primary, secondary []string) []string {
	result := make([]string, len(primary))
	copy(result, primary)
	// ✅ Uma operação, mais eficiente
	result = append(result, secondary...)
	return result
}

// =============================================================================
// 5. Erro + valor em escopo limitado
// =============================================================================

func parsePortWrong(s string) {
	// ❌ val vaza para o escopo externo mesmo que dê erro
	val, err := strconv.Atoi(s)
	if err != nil {
		fmt.Printf("  ❌ Porta inválida: %s\n", s)
		return
	}
	fmt.Printf("  ✅ Porta: %d\n", val)
}

func parsePortRight(s string) {
	// ✅ val só existe dentro do if — escopo mínimo
	if val, err := strconv.Atoi(s); err == nil {
		fmt.Printf("  ✅ Porta: %d\n", val)
	} else {
		fmt.Printf("  ❌ Porta inválida: %s\n", s)
	}
}

// =============================================================================
// Demonstração
// =============================================================================

func main() {
	fmt.Println("=== Go Idiomático ===")
	fmt.Println()

	// 1. EqualFold
	fmt.Println("1. Comparação case-insensitive:")
	fmt.Printf("  Wrong: %v\n", compareHostsWrong("Server-01", "server-01"))
	fmt.Printf("  Right: %v\n", compareHostsRight("Server-01", "server-01"))
	fmt.Println("  (Mesmo resultado, mas Right tem zero alocação)")
	fmt.Println()

	// 2. slices.Contains
	fmt.Println("2. Busca em slice:")
	fmt.Printf("  Wrong: %v\n", isAllowedEnvWrong("prod"))
	fmt.Printf("  Right: %v\n", isAllowedEnvRight("prod"))
	fmt.Println()

	// 3. Early return
	fmt.Println("3. Validação com guard clauses:")
	req := DeployRequest{Service: "api", Version: "", Env: "prod"}
	fmt.Printf("  Wrong: %v\n", validateDeployWrong(req))
	fmt.Printf("  Right: %v\n", validateDeployRight(req))
	fmt.Println()

	// 4. Merge de slices
	fmt.Println("4. Merge de slices:")
	primary := []string{"host-1", "host-2"}
	secondary := []string{"host-3", "host-4"}
	fmt.Printf("  Wrong: %v\n", mergeHostsWrong(primary, secondary))
	fmt.Printf("  Right: %v\n", mergeHostsRight(primary, secondary))
	fmt.Println()

	// 5. Escopo de erro
	fmt.Println("5. Parse de porta (escopo de erro):")
	fmt.Println("  Válida:")
	parsePortRight("8080")
	fmt.Println("  Inválida:")
	parsePortRight("abc")

	fmt.Println()
	fmt.Println("💡 Execute os benchmarks com: go test -bench=. -benchmem lab_06_idiomatico.go")
}
