// Exercício 01 — Table-Driven Test para CPF
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar um table-driven test com 10+ casos para validação de CPF.
// O validador já está implementado abaixo. Você deve escrever os TESTES.
//
// REQUISITOS:
// 1. Criar ex_01_table_cpf_test.go com TestValidarCPF
// 2. Usar []struct com campos: name, input, expected
// 3. Usar t.Run para cada caso
// 4. Mínimo 10 test cases incluindo:
//    - CPFs válidos (com e sem formatação)
//    - CPFs inválidos (todos iguais, tamanho errado, letras, dígito errado)
//    - Edge cases (vazio, espaços, caracteres especiais)
//
// Execute: go test -v ex_01_table_cpf.go ex_01_table_cpf_test.go

package main

import (
	"fmt"
	"strconv"
	"strings"
)

// ValidarCPF valida um CPF brasileiro
func ValidarCPF(cpf string) bool {
	// Remove formatação
	cpf = strings.ReplaceAll(cpf, ".", "")
	cpf = strings.ReplaceAll(cpf, "-", "")
	cpf = strings.TrimSpace(cpf)

	// Deve ter 11 dígitos
	if len(cpf) != 11 {
		return false
	}

	// Verifica se são todos dígitos
	for _, c := range cpf {
		if c < '0' || c > '9' {
			return false
		}
	}

	// Rejeita CPFs com todos os dígitos iguais
	allSame := true
	for i := 1; i < len(cpf); i++ {
		if cpf[i] != cpf[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return false
	}

	// Primeiro dígito verificador
	soma := 0
	for i := 0; i < 9; i++ {
		d, _ := strconv.Atoi(string(cpf[i]))
		soma += d * (10 - i)
	}
	resto := soma % 11
	d1 := 0
	if resto >= 2 {
		d1 = 11 - resto
	}

	// Segundo dígito verificador
	soma = 0
	for i := 0; i < 10; i++ {
		d, _ := strconv.Atoi(string(cpf[i]))
		soma += d * (11 - i)
	}
	resto = soma % 11
	d2 := 0
	if resto >= 2 {
		d2 = 11 - resto
	}

	dv1, _ := strconv.Atoi(string(cpf[9]))
	dv2, _ := strconv.Atoi(string(cpf[10]))

	return d1 == dv1 && d2 == dv2
}

func main() {
	fmt.Println("=== Exercício 01 — Table-Driven Test para CPF ===")
	fmt.Println("Crie o arquivo ex_01_table_cpf_test.go com os testes.")
	fmt.Println()
	fmt.Println("Execute: go test -v ex_01_table_cpf.go ex_01_table_cpf_test.go")
	fmt.Println()

	// Exemplos rápidos
	exemplos := []string{"529.982.247-25", "000.000.000-00", "123.456.789-00", "347.066.120-98"}
	for _, cpf := range exemplos {
		fmt.Printf("ValidarCPF(%q) = %v\n", cpf, ValidarCPF(cpf))
	}
}
