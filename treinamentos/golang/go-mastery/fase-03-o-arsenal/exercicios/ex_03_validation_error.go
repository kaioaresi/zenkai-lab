// Exercício 03 — ValidationError Customizado
// Objetivo: Criar um tipo de erro customizado rico para validação de campos
//
// Execute: go run ex_03_validation_error.go
//
// Requisitos:
//   1. Criar tipo ValidationError com campos:
//      - Code    string            (ex: "REQUIRED", "INVALID_FORMAT", "TOO_SHORT")
//      - Field   string            (ex: "email", "name", "password")
//      - Message string            (mensagem legível)
//      - Details map[string]string (detalhes extras: min_length, pattern, etc.)
//
//   2. Implementar:
//      - Error() string      — formato: "[CODE] field 'Field': Message"
//      - Unwrap() error      — retornar erro interno (se houver)
//
//   3. Construtores:
//      - ErrRequired(field string) *ValidationError
//      - ErrInvalidFormat(field, pattern string) *ValidationError
//      - ErrTooShort(field string, minLen int) *ValidationError
//
//   4. Demonstrar errors.Is e errors.As com ValidationError
//
// Saída esperada:
//   === Erros de Validação ===
//   [REQUIRED] campo 'nome': campo obrigatório
//   [INVALID_FORMAT] campo 'email': formato inválido (esperado: user@domain.com)
//   [TOO_SHORT] campo 'senha': muito curto (mínimo: 8 caracteres)
//
//   errors.As funciona: Code=REQUIRED, Field=nome
//
// Dicas:
//   - Use var ErrValidation = errors.New("erro de validação") como sentinela
//   - ValidationError pode conter Err error para wrapping
//   - fmt.Sprintf para formatar a mensagem

package main

import (
	"fmt"
)

// TODO: var ErrValidation = errors.New("erro de validação")

// TODO: type ValidationError struct { ... }

// TODO: func (e *ValidationError) Error() string { ... }

// TODO: func (e *ValidationError) Unwrap() error { ... }

// TODO: func ErrRequired(field string) *ValidationError { ... }

// TODO: func ErrInvalidFormat(field, pattern string) *ValidationError { ... }

// TODO: func ErrTooShort(field string, minLen int) *ValidationError { ... }

func main() {
	fmt.Println("=== Erros de Validação ===\n")

	// TODO: Criar erros de validação e imprimir
	// TODO: Demonstrar errors.As para extrair ValidationError
	// TODO: Demonstrar errors.Is com ErrValidation

	fmt.Println("Implementar ValidationError!")
}
