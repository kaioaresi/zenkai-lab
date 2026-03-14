// Lab 01 — Table-Driven Tests: Validadores
// Objetivo: Funções de validação para testar com table-driven tests
//
// Execute os testes: go test -v lab_01_validator.go lab_01_validator_test.go

package main

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// ============================================================
// IsEmail valida um endereço de e-mail (validação simplificada)
// ============================================================
func IsEmail(email string) bool {
	if email == "" {
		return false
	}

	// Regex simplificada para e-mail
	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

// ============================================================
// IsCPF valida um CPF brasileiro (com ou sem formatação)
// ============================================================
func IsCPF(cpf string) bool {
	// Remove formatação
	cpf = strings.ReplaceAll(cpf, ".", "")
	cpf = strings.ReplaceAll(cpf, "-", "")
	cpf = strings.TrimSpace(cpf)

	// Deve ter 11 dígitos
	if len(cpf) != 11 {
		return false
	}

	// Verifica se todos são dígitos
	for _, c := range cpf {
		if c < '0' || c > '9' {
			return false
		}
	}

	// Rejeita CPFs com todos os dígitos iguais (ex: 111.111.111-11)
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

	// Calcula primeiro dígito verificador
	soma := 0
	for i := 0; i < 9; i++ {
		digit, _ := strconv.Atoi(string(cpf[i]))
		soma += digit * (10 - i)
	}
	resto := soma % 11
	var d1 int
	if resto < 2 {
		d1 = 0
	} else {
		d1 = 11 - resto
	}

	// Calcula segundo dígito verificador
	soma = 0
	for i := 0; i < 10; i++ {
		digit, _ := strconv.Atoi(string(cpf[i]))
		soma += digit * (11 - i)
	}
	resto = soma % 11
	var d2 int
	if resto < 2 {
		d2 = 0
	} else {
		d2 = 11 - resto
	}

	// Verifica dígitos verificadores
	dv1, _ := strconv.Atoi(string(cpf[9]))
	dv2, _ := strconv.Atoi(string(cpf[10]))

	return d1 == dv1 && d2 == dv2
}

// ============================================================
// IsURL valida uma URL
// ============================================================
func IsURL(rawURL string) bool {
	if rawURL == "" {
		return false
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}

	// Deve ter scheme (http ou https) e host
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	if u.Host == "" {
		return false
	}

	return true
}

// ============================================================
// main — demonstração das funções
// ============================================================
func main() {
	fmt.Println("=== Lab 01 — Validadores ===")
	fmt.Println("Este lab é focado em TABLE-DRIVEN TESTS. Use:")
	fmt.Println("  go test -v lab_01_validator.go lab_01_validator_test.go")
	fmt.Println()

	// E-mails
	emails := []string{"user@example.com", "invalid@", "", "a@b.co", "user@.com"}
	for _, e := range emails {
		fmt.Printf("IsEmail(%q) = %v\n", e, IsEmail(e))
	}

	fmt.Println()

	// CPFs
	cpfs := []string{"529.982.247-25", "000.000.000-00", "12345678901", "111.111.111-11"}
	for _, c := range cpfs {
		fmt.Printf("IsCPF(%q) = %v\n", c, IsCPF(c))
	}

	fmt.Println()

	// URLs
	urls := []string{"https://google.com", "ftp://files.com", "", "http://", "https://api.example.com/v1"}
	for _, u := range urls {
		fmt.Printf("IsURL(%q) = %v\n", u, IsURL(u))
	}
}
