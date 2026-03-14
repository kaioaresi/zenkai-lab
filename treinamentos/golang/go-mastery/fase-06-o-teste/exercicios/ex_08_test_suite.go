// Exercício 08 — Projeto: Test Suite para Pipeline Processor
// Dificuldade: Desafio
//
// OBJETIVO:
// Escrever uma test suite abrangente para um Pipeline Processor (da Fase 05).
// Meta: 90%+ de cobertura de código.
//
// REQUISITOS:
// 1. O pipeline está implementado abaixo (versão simplificada)
// 2. Criar ex_08_test_suite_test.go com testes completos
// 3. Testar cada estágio individualmente (unit tests)
// 4. Testar o pipeline completo (integration test)
// 5. Testar cenários de erro e edge cases
// 6. Verificar cobertura com: go test -cover
//
// Execute:
//   go test -v ex_08_test_suite.go ex_08_test_suite_test.go
//   go test -cover ex_08_test_suite.go ex_08_test_suite_test.go
//   go test -coverprofile=coverage.out ex_08_test_suite.go ex_08_test_suite_test.go
//   go tool cover -html=coverage.out

package main

import (
	"errors"
	"fmt"
	"strings"
)

// ============================================================
// Pipeline Processor — versão testável
// ============================================================

// Record representa um registro no pipeline
type Record struct {
	ID     int
	Name   string
	Email  string
	Score  float64
	Status string // "raw", "validated", "enriched", "written"
	Tags   []string
}

// ValidationError representa um erro de validação
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ============================================================
// Estágio 1: GENERATE — produz registros
// ============================================================
func Generate(count int) (<-chan Record, error) {
	if count <= 0 {
		return nil, errors.New("count deve ser > 0")
	}

	out := make(chan Record)
	go func() {
		defer close(out)
		for i := 1; i <= count; i++ {
			out <- Record{
				ID:     i,
				Name:   fmt.Sprintf("User-%d", i),
				Email:  fmt.Sprintf("user%d@example.com", i),
				Score:  float64(i) * 10.5,
				Status: "raw",
			}
		}
	}()

	return out, nil
}

// ============================================================
// Estágio 2: VALIDATE — valida registros
// ============================================================
func Validate(in <-chan Record) (<-chan Record, <-chan Record) {
	valid := make(chan Record)
	invalid := make(chan Record)

	go func() {
		defer close(valid)
		defer close(invalid)

		for r := range in {
			if err := validateRecord(r); err != nil {
				r.Status = "invalid"
				invalid <- r
			} else {
				r.Status = "validated"
				valid <- r
			}
		}
	}()

	return valid, invalid
}

func validateRecord(r Record) error {
	if r.Name == "" {
		return ValidationError{Field: "name", Message: "não pode ser vazio"}
	}
	if r.Email == "" {
		return ValidationError{Field: "email", Message: "não pode ser vazio"}
	}
	if !strings.Contains(r.Email, "@") {
		return ValidationError{Field: "email", Message: "formato inválido"}
	}
	if r.Score < 0 {
		return ValidationError{Field: "score", Message: "não pode ser negativo"}
	}
	return nil
}

// ============================================================
// Estágio 3: ENRICH — enriquece registros com dados adicionais
// ============================================================
func Enrich(in <-chan Record) <-chan Record {
	out := make(chan Record)

	go func() {
		defer close(out)

		for r := range in {
			// Adiciona tags baseadas no score
			if r.Score >= 100 {
				r.Tags = append(r.Tags, "premium")
			}
			if r.Score >= 50 {
				r.Tags = append(r.Tags, "active")
			} else {
				r.Tags = append(r.Tags, "starter")
			}

			r.Status = "enriched"
			out <- r
		}
	}()

	return out
}

// ============================================================
// Estágio 4: COLLECT — coleta resultados
// ============================================================
func Collect(in <-chan Record) []Record {
	var results []Record
	for r := range in {
		r.Status = "written"
		results = append(results, r)
	}
	return results
}

// ============================================================
// Pipeline completo
// ============================================================
func RunPipeline(count int) ([]Record, []Record, error) {
	generated, err := Generate(count)
	if err != nil {
		return nil, nil, fmt.Errorf("generate: %w", err)
	}

	valid, invalid := Validate(generated)
	enriched := Enrich(valid)

	// Coletar inválidos em goroutine separada
	var invalidRecords []Record
	done := make(chan struct{})
	go func() {
		invalidRecords = Collect(invalid)
		close(done)
	}()

	results := Collect(enriched)
	<-done // Espera coletar os inválidos

	return results, invalidRecords, nil
}

func main() {
	fmt.Println("=== Exercício 08 — Test Suite para Pipeline ===")
	fmt.Println("1. Crie ex_08_test_suite_test.go")
	fmt.Println("2. Teste cada estágio individualmente")
	fmt.Println("3. Teste o pipeline completo")
	fmt.Println("4. Teste edge cases e cenários de erro")
	fmt.Println("5. Meta: 90%+ de cobertura!")
	fmt.Println()
	fmt.Println("Execute:")
	fmt.Println("  go test -v -cover ex_08_test_suite.go ex_08_test_suite_test.go")

	// Demo rápida
	results, invalid, err := RunPipeline(5)
	if err != nil {
		fmt.Printf("Erro: %v\n", err)
		return
	}
	fmt.Printf("\nDemo: %d válidos, %d inválidos\n", len(results), len(invalid))
	for _, r := range results {
		fmt.Printf("  ID=%d Name=%s Score=%.1f Tags=%v Status=%s\n",
			r.ID, r.Name, r.Score, r.Tags, r.Status)
	}
}
