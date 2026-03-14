// Lab 04 — Reflect em Go
// Objetivo: Entender o pacote reflect — inspecionar tipos em runtime,
// iterar campos/tags de structs, e converter struct para map
// IMPORTANTE: reflect é poderoso mas lento. Prefira type assertions quando possível.
//
// Execute: go run lab_04_reflect.go

package main

import (
	"fmt"
	"reflect"
	"strings"
)

// ============================================================
// TIPOS PARA DEMONSTRAÇÃO
// ============================================================

type User struct {
	ID       int    `json:"id" validate:"required"`
	Name     string `json:"name" validate:"required,min=2"`
	Email    string `json:"email" validate:"required,email"`
	Age      int    `json:"age,omitempty" validate:"min=0,max=150"`
	IsAdmin  bool   `json:"is_admin"`
	password string // não exportado
}

type Address struct {
	Street string `json:"street"`
	City   string `json:"city"`
	State  string `json:"state"`
}

type Employee struct {
	User             // embedded
	Department string `json:"department"`
	Salary     float64 `json:"salary" validate:"min=0"`
}

func main() {
	fmt.Println("=== Reflect em Go ===\n")

	// ============================================================
	// 1. reflect.TypeOf e reflect.ValueOf
	// ============================================================

	fmt.Println("--- 1. TypeOf e ValueOf ---")

	values := []any{42, "hello", 3.14, true, User{ID: 1, Name: "Alice"}}
	for _, v := range values {
		t := reflect.TypeOf(v)
		val := reflect.ValueOf(v)
		fmt.Printf("  Valor: %-30v | Tipo: %-20s | Kind: %s\n", val, t, t.Kind())
	}

	// ============================================================
	// 2. KINDS — Categorias fundamentais de tipos
	// ============================================================

	fmt.Println("\n--- 2. Kinds ---")
	fmt.Println("  Kind != Type")
	fmt.Println("  Type = User (tipo definido)")
	fmt.Println("  Kind = struct (categoria fundamental)")

	type MyInt int
	var mi MyInt = 42
	t := reflect.TypeOf(mi)
	fmt.Printf("  MyInt: Type=%s, Kind=%s\n", t, t.Kind())

	var s []int
	t = reflect.TypeOf(s)
	fmt.Printf("  []int: Type=%s, Kind=%s, Elem=%s\n", t, t.Kind(), t.Elem())

	var m map[string]int
	t = reflect.TypeOf(m)
	fmt.Printf("  map:   Type=%s, Kind=%s, Key=%s, Elem=%s\n", t, t.Kind(), t.Key(), t.Elem())

	// ============================================================
	// 3. ITERANDO CAMPOS DE STRUCT
	// ============================================================

	fmt.Println("\n--- 3. Iterando Campos de Struct ---")

	user := User{ID: 1, Name: "Alice", Email: "alice@go.dev", Age: 30, IsAdmin: true}
	userType := reflect.TypeOf(user)
	userValue := reflect.ValueOf(user)

	fmt.Printf("  Struct: %s (campos: %d)\n", userType.Name(), userType.NumField())
	for i := 0; i < userType.NumField(); i++ {
		field := userType.Field(i)
		value := userValue.Field(i)

		exported := "exportado"
		if !field.IsExported() {
			exported = "NÃO exportado"
		}

		fmt.Printf("    [%d] %-10s %-8s = %-12v (%s)\n",
			i, field.Name, field.Type, value, exported)
	}

	// ============================================================
	// 4. LENDO STRUCT TAGS
	// ============================================================

	fmt.Println("\n--- 4. Struct Tags ---")

	for i := 0; i < userType.NumField(); i++ {
		field := userType.Field(i)

		jsonTag := field.Tag.Get("json")
		validateTag := field.Tag.Get("validate")

		fmt.Printf("    %-10s json:%-20q validate:%q\n",
			field.Name, jsonTag, validateTag)
	}

	// Tag completa (raw)
	field, _ := userType.FieldByName("Email")
	fmt.Printf("\n  Tag completa de Email: %q\n", field.Tag)
	// Lookup retorna (valor, existe)
	jsonVal, jsonOk := field.Tag.Lookup("json")
	fmt.Printf("  Tag 'json' existe? %t, valor: %q\n", jsonOk, jsonVal)

	// ============================================================
	// 5. SETANDO VALORES VIA REFLECT
	// ============================================================

	fmt.Println("\n--- 5. Setando Valores (requer ponteiro!) ---")

	user2 := User{ID: 1, Name: "Bob", Age: 25}
	fmt.Printf("  Antes: %+v\n", user2)

	// PRECISA de ponteiro para modificar!
	v := reflect.ValueOf(&user2).Elem() // Elem() derreferencia o ponteiro

	// Verificar se pode setar
	nameField := v.FieldByName("Name")
	if nameField.CanSet() {
		nameField.SetString("Roberto")
	}

	ageField := v.FieldByName("Age")
	if ageField.CanSet() {
		ageField.SetInt(26)
	}

	// Campo não exportado NÃO pode ser setado
	pwField := v.FieldByName("password")
	fmt.Printf("  password.CanSet(): %t (não exportado!)\n", pwField.CanSet())

	fmt.Printf("  Depois: %+v\n", user2)

	// ============================================================
	// 6. STRUCT TO MAP — Uso prático
	// ============================================================

	fmt.Println("\n--- 6. Struct to Map (uso prático) ---")

	user3 := User{ID: 42, Name: "Carol", Email: "carol@go.dev", Age: 28, IsAdmin: false}
	result := structToMap(user3)
	for k, v := range result {
		fmt.Printf("    %s: %v\n", k, v)
	}

	// Com tag json
	fmt.Println("\n  Com nomes das tags JSON:")
	resultJSON := structToMapWithTag(user3, "json")
	for k, v := range resultJSON {
		fmt.Printf("    %s: %v\n", k, v)
	}

	// ============================================================
	// 7. EMBEDDED STRUCTS
	// ============================================================

	fmt.Println("\n--- 7. Embedded Structs ---")

	emp := Employee{
		User:       User{ID: 1, Name: "Dave", Email: "dave@go.dev"},
		Department: "Engineering",
		Salary:     75000,
	}

	empType := reflect.TypeOf(emp)
	for i := 0; i < empType.NumField(); i++ {
		field := empType.Field(i)
		fmt.Printf("    %-12s Type=%-10s Anonymous=%t\n",
			field.Name, field.Type, field.Anonymous)
	}

	// Acessar campo do embedded
	empVal := reflect.ValueOf(emp)
	name := empVal.FieldByName("Name") // Acessa via promoção
	fmt.Printf("    Promoted field Name: %v\n", name)

	// ============================================================
	// 8. INSPECIONANDO MÉTODOS
	// ============================================================

	fmt.Println("\n--- 8. Métodos ---")

	var buf strings.Builder
	bufType := reflect.TypeOf(&buf)

	fmt.Printf("  *strings.Builder tem %d métodos:\n", bufType.NumMethod())
	for i := 0; i < bufType.NumMethod() && i < 5; i++ {
		method := bufType.Method(i)
		fmt.Printf("    %s%s\n", method.Name, method.Type)
	}
	if bufType.NumMethod() > 5 {
		fmt.Printf("    ... e mais %d\n", bufType.NumMethod()-5)
	}

	// ============================================================
	// 9. QUANDO NÃO USAR REFLECT
	// ============================================================

	fmt.Println("\n--- 9. Quando NÃO Usar Reflect ---")

	warnings := []string{
		"Reflect é LENTO (10-100x mais lento que código direto)",
		"Erros de reflect são em RUNTIME, não em compilação",
		"Código com reflect é difícil de ler e manter",
		"Perde type safety — panic em vez de erro de compilação",
		"",
		"PREFIRA:",
		"  - Interfaces para polimorfismo",
		"  - Generics (Go 1.18+) para código genérico tipado",
		"  - Type assertions/switches para tipos conhecidos",
		"  - Code generation (go generate) para metaprogramação",
		"",
		"USE reflect QUANDO:",
		"  - Serialização/deserialização (JSON, ORM, etc.)",
		"  - Frameworks de validação baseados em tags",
		"  - Ferramentas de debug e inspeção",
		"  - Quando não há alternativa com tipos estáticos",
	}
	for _, w := range warnings {
		fmt.Printf("  %s\n", w)
	}

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: reflect inspeciona tipos em runtime — poderoso mas custoso.")
	fmt.Println("Use para serialização, validação por tags, debug.")
	fmt.Println("Para código normal, prefira interfaces e generics.")
}

// ============================================================
// FUNÇÕES UTILITÁRIAS
// ============================================================

// structToMap converte qualquer struct para map[string]any
// usando os nomes dos campos da struct
func structToMap(s any) map[string]any {
	result := make(map[string]any)
	v := reflect.ValueOf(s)
	t := reflect.TypeOf(s)

	// Se for ponteiro, derreferencia
	if t.Kind() == reflect.Ptr {
		v = v.Elem()
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return result
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue // pular campos não exportados
		}
		result[field.Name] = v.Field(i).Interface()
	}
	return result
}

// structToMapWithTag converte struct para map usando nomes de uma tag específica
func structToMapWithTag(s any, tagName string) map[string]any {
	result := make(map[string]any)
	v := reflect.ValueOf(s)
	t := reflect.TypeOf(s)

	if t.Kind() == reflect.Ptr {
		v = v.Elem()
		t = t.Elem()
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		tag := field.Tag.Get(tagName)
		if tag == "" || tag == "-" {
			continue
		}

		// Extrair o nome (antes da primeira vírgula)
		name := tag
		if idx := strings.Index(tag, ","); idx != -1 {
			name = tag[:idx]
		}

		// Pular se omitempty e valor é zero
		if strings.Contains(tag, "omitempty") {
			if v.Field(i).IsZero() {
				continue
			}
		}

		result[name] = v.Field(i).Interface()
	}
	return result
}
