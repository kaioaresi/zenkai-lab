// Exercicio 03 — Internal Package: Validator
// Objetivo: Criar um pacote internal/validator com funções de validação
// e demonstrar o que pode e não pode importá-lo
//
// Execute: go run ex_03_internal.go (imprime instruções)
//
// Requisitos:
//   1. Criar a seguinte estrutura:
//
//     meu-projeto/
//     ├── go.mod
//     ├── cmd/
//     │   └── app/
//     │       └── main.go              ✅ Pode importar internal/validator
//     ├── internal/
//     │   └── validator/
//     │       ├── validator.go         Funções de validação
//     │       └── validator_test.go    Testes
//     └── pkg/
//         └── models/
//             └── user.go             ✅ Pode importar internal/validator
//
//   2. internal/validator/validator.go:
//      - func IsEmail(s string) bool      — verifica formato email
//      - func IsNotEmpty(s string) bool   — verifica string não vazia
//      - func IsInRange(n, min, max int) bool — verifica intervalo
//      - func IsURL(s string) bool        — verifica formato URL
//      - func MinLength(s string, min int) bool
//      - func MaxLength(s string, max int) bool
//
//   3. cmd/app/main.go:
//      - Importar e usar internal/validator
//      - Validar um formulário de cadastro
//
//   4. Demonstrar que outro módulo NÃO consegue importar internal/
//
// Saida esperada:
//   === Validação de Cadastro ===
//   Nome "":           INVÁLIDO (vazio)
//   Nome "Al":         INVÁLIDO (mínimo 3 caracteres)
//   Nome "Alice":      VÁLIDO
//   Email "abc":       INVÁLIDO (formato)
//   Email "a@b.com":   VÁLIDO
//   Idade 200:         INVÁLIDO (fora do intervalo 0-150)
//   Idade 30:          VÁLIDO
//
// Dicas:
//   - strings.Contains(s, "@") e strings.Contains(s, ".") para email
//   - strings.HasPrefix(s, "http") para URL
//   - Testes: func TestIsEmail(t *testing.T) { ... }

package main

import "fmt"

func main() {
	fmt.Println("=== Exercicio: Internal Validator ===\n")

	fmt.Println("Este exercicio requer criar a estrutura de diretórios.\n")

	fmt.Println("1. Crie os diretórios:")
	fmt.Println("   mkdir -p internal/validator cmd/app pkg/models\n")

	fmt.Println("2. Implemente internal/validator/validator.go:")
	fmt.Println("   - IsEmail, IsNotEmpty, IsInRange, IsURL")
	fmt.Println("   - MinLength, MaxLength\n")

	fmt.Println("3. Use em cmd/app/main.go:")
	fmt.Println("   import \"meu-projeto/internal/validator\"\n")

	fmt.Println("4. Tente importar de fora do módulo e veja o erro:")
	fmt.Println("   use of internal package not allowed\n")

	// TODO: Implementar validator e demonstrar acesso

	// Simulação local do que o validator faria:
	fmt.Println("--- Simulação ---")
	testCases := []struct {
		desc  string
		valid bool
	}{
		{"Nome vazio", false},
		{"Nome 'Alice'", true},
		{"Email 'abc'", false},
		{"Email 'a@b.com'", true},
	}
	for _, tc := range testCases {
		status := "VÁLIDO"
		if !tc.valid {
			status = "INVÁLIDO"
		}
		fmt.Printf("  %-20s → %s\n", tc.desc, status)
	}
}
