// Exercício 06 — Fuzz Testing
// Dificuldade: Médio
//
// OBJETIVO:
// Criar fuzz tests para um parser JSON simplificado.
// Fuzz testing gera inputs aleatórios para encontrar bugs.
//
// REQUISITOS:
// 1. Implementar ParseConfig que parseia JSON para Config
// 2. Criar ex_06_fuzz_test.go com testing.F
// 3. Adicionar seed corpus com inputs conhecidos
// 4. O parser NÃO deve dar panic com nenhum input
//
// Execute: go test -fuzz=FuzzParseConfig -fuzztime=10s ex_06_fuzz.go ex_06_fuzz_test.go

package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ============================================================
// Modelo
// ============================================================

type Config struct {
	Name    string `json:"name"`
	Port    int    `json:"port"`
	Debug   bool   `json:"debug"`
	Version string `json:"version"`
}

// ============================================================
// ParseConfig — parseia JSON para Config com validação
// ============================================================
// TODO: Implemente esta função para que:
// - Retorne erro para JSON inválido
// - Retorne erro se Name estiver vazio
// - Retorne erro se Port estiver fora do range 1-65535
// - NUNCA dê panic (fuzz vai testar isso!)

func ParseConfig(data []byte) (*Config, error) {
	if len(data) == 0 {
		return nil, errors.New("dados vazios")
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}

	// TODO: Adicione validações:
	// - Name não pode ser vazio
	// - Port deve estar entre 1 e 65535

	return &config, nil
}

func main() {
	fmt.Println("=== Exercício 06 — Fuzz Testing ===")
	fmt.Println("1. Complete as validações em ParseConfig")
	fmt.Println("2. Crie ex_06_fuzz_test.go com FuzzParseConfig")
	fmt.Println()
	fmt.Println("Execute:")
	fmt.Println("  go test -fuzz=FuzzParseConfig -fuzztime=10s ex_06_fuzz.go ex_06_fuzz_test.go")
}
