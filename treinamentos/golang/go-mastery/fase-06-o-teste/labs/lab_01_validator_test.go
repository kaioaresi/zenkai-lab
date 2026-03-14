// Lab 01 — Table-Driven Tests: Testes dos Validadores
// Objetivo: Aprender table-driven tests com []struct e t.Run
//
// Table-driven tests são O PADRÃO em Go. Permitem testar muitos cenários
// com pouca duplicação de código.
//
// Execute: go test -v lab_01_validator.go lab_01_validator_test.go

package main

import "testing"

// ============================================================
// 1. Table-Driven Test para IsEmail
// ============================================================
func TestIsEmail(t *testing.T) {
	// A "tabela" é um slice de structs anônimos
	tests := []struct {
		name     string // nome do sub-teste (aparece no output)
		input    string // entrada para a função
		expected bool   // resultado esperado
	}{
		// Casos válidos
		{"e-mail simples", "user@example.com", true},
		{"com subdomínio", "user@mail.example.com", true},
		{"com pontos no user", "first.last@example.com", true},
		{"com hífens", "user-name@my-domain.com", true},
		{"com números", "user123@domain456.com", true},
		{"com underscore", "user_name@example.com", true},
		{"com plus", "user+tag@example.com", true},
		{"domínio .co", "a@b.co", true},

		// Casos inválidos
		{"vazio", "", false},
		{"sem @", "userexample.com", false},
		{"sem domínio", "user@", false},
		{"sem user", "@example.com", false},
		{"sem TLD", "user@example", false},
		{"espaço", "user @example.com", false},
		{"domínio inicia com ponto", "user@.example.com", false},
	}

	// t.Run cria sub-testes — cada um aparece separado no output
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resultado := IsEmail(tt.input)
			if resultado != tt.expected {
				t.Errorf("IsEmail(%q) = %v; esperado %v", tt.input, resultado, tt.expected)
			}
		})
	}
}

// ============================================================
// 2. Table-Driven Test para IsCPF
// ============================================================
func TestIsCPF(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		// CPFs válidos (gerados com algoritmo correto)
		{"válido formatado", "529.982.247-25", true},
		{"válido sem formatação", "52998224725", true},
		{"outro válido", "347.066.120-98", true},

		// CPFs inválidos
		{"vazio", "", false},
		{"todos zeros", "000.000.000-00", false},
		{"todos uns", "111.111.111-11", false},
		{"todos dois", "222.222.222-22", false},
		{"todos noves", "999.999.999-99", false},
		{"dígitos insuficientes", "1234567890", false},
		{"dígitos demais", "123456789012", false},
		{"com letras", "529.982.247-AB", false},
		{"dígito verificador errado", "529.982.247-26", false},
		{"sequencial", "123.456.789-00", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resultado := IsCPF(tt.input)
			if resultado != tt.expected {
				t.Errorf("IsCPF(%q) = %v; esperado %v", tt.input, resultado, tt.expected)
			}
		})
	}
}

// ============================================================
// 3. Table-Driven Test para IsURL
// ============================================================
func TestIsURL(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		// URLs válidas
		{"https simples", "https://google.com", true},
		{"http simples", "http://example.com", true},
		{"com path", "https://api.example.com/v1/users", true},
		{"com query", "https://example.com?q=search", true},
		{"com porta", "http://localhost:8080", true},
		{"com fragment", "https://example.com/page#section", true},

		// URLs inválidas
		{"vazio", "", false},
		{"sem scheme", "google.com", false},
		{"ftp scheme", "ftp://files.com", false},
		{"sem host", "http://", false},
		{"apenas path", "/api/users", false},
		{"apenas texto", "não é uma url", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resultado := IsURL(tt.input)
			if resultado != tt.expected {
				t.Errorf("IsURL(%q) = %v; esperado %v", tt.input, resultado, tt.expected)
			}
		})
	}
}
