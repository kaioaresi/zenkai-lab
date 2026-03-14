// Exercicio 07 — Struct Validator com Reflect
// Objetivo: Usar reflect para construir um validador genérico que lê tags
// "validate" e verifica constraints nos campos
//
// Execute: go run ex_07_reflect.go
//
// Requisitos:
//   1. Ler struct tags "validate" e suportar as seguintes regras:
//      - required      — campo não pode ser zero value
//      - min=N         — mínimo (int: valor, string: comprimento)
//      - max=N         — máximo (int: valor, string: comprimento)
//      - email         — deve conter @ e .
//      - oneof=a|b|c   — valor deve ser um dos listados
//
//   2. Implementar:
//      - func Validate(s any) []ValidationError
//      - type ValidationError struct { Field, Rule, Message string }
//
//   3. O validador deve:
//      - Aceitar qualquer struct (via reflect)
//      - Iterar campos exportados
//      - Parsear a tag "validate" (separada por vírgula)
//      - Aplicar cada regra ao valor do campo
//      - Retornar lista de erros de validação
//
//   4. Testar com:
//      type User struct {
//          Name   string `validate:"required,min=2,max=50"`
//          Email  string `validate:"required,email"`
//          Age    int    `validate:"min=0,max=150"`
//          Role   string `validate:"required,oneof=admin|user|guest"`
//      }
//
// Saida esperada:
//   === Struct Validator ===
//
//   Validando User válido: OK (0 erros)
//
//   Validando User inválido:
//     - Name: rule 'required' failed (campo obrigatório)
//     - Email: rule 'email' failed (formato de email inválido)
//     - Age: rule 'min=0' failed (valor abaixo do mínimo)
//     - Role: rule 'oneof=admin|user|guest' failed (valor não permitido)
//
// Dicas:
//   - reflect.TypeOf(s) para obter tipo, .Field(i) para cada campo
//   - field.Tag.Get("validate") para ler a tag
//   - strings.Split(tag, ",") para separar regras
//   - strings.HasPrefix(rule, "min=") para parsear regras com valor
//   - reflect.ValueOf(s).Field(i).IsZero() para verificar zero value
//   - Para min/max em string: field.Len(); para int: field.Int()
//   - field.Kind() para saber se é string, int, etc.

package main

import (
	"fmt"
)

// TODO: type ValidationError struct { Field, Rule, Message string }

// TODO: func Validate(s any) []ValidationError { ... }

// TODO: funções auxiliares para cada regra:
// func checkRequired(value reflect.Value) bool { ... }
// func checkMin(value reflect.Value, min int) bool { ... }
// func checkMax(value reflect.Value, max int) bool { ... }
// func checkEmail(value reflect.Value) bool { ... }
// func checkOneOf(value reflect.Value, options []string) bool { ... }

type User struct {
	Name  string `validate:"required,min=2,max=50"`
	Email string `validate:"required,email"`
	Age   int    `validate:"min=0,max=150"`
	Role  string `validate:"required,oneof=admin|user|guest"`
}

func main() {
	fmt.Println("=== Struct Validator ===\n")

	// TODO: Validar user válido
	_ = User{Name: "Alice", Email: "alice@go.dev", Age: 30, Role: "admin"}

	// TODO: Validar user inválido
	_ = User{Name: "", Email: "invalido", Age: -5, Role: "superadmin"}

	// TODO: Imprimir erros de validação

	fmt.Println("Implementar o struct validator com reflect!")
}
