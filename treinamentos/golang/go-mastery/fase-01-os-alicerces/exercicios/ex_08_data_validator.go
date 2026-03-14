// Exercício 08 (Projeto) — Validador de Dados
//
// Objetivo:
//   Construir um validador de dados que verifica CPF, email e datas.
//   Praticar funções puras, múltiplos retornos e tratamento de erros.
//
// Requisitos:
//   1. ValidarCPF(cpf string) (bool, error)
//      - Aceitar com ou sem formatação (123.456.789-09 ou 12345678909)
//      - Validar dígitos verificadores (algoritmo real do CPF)
//      - Rejeitar CPFs com todos os dígitos iguais (111.111.111-11)
//
//   2. ValidarEmail(email string) (bool, error)
//      - Usar regexp para validação
//      - Verificar formato: algo@dominio.ext
//      - Retornar erro descritivo para cada caso
//
//   3. ValidarData(data, formato string) (time.Time, error)
//      - Parse com time.Parse usando layout Go
//      - Suportar formatos: "02/01/2006", "2006-01-02"
//      - Retornar o time.Time parseado
//
//   4. ValidarTudo: validar um struct com todos os campos
//
// Saída esperada:
//   CPF "123.456.789-09":  válido=true
//   CPF "111.111.111-11":  válido=false, erro: CPF com dígitos repetidos
//   Email "user@go.dev":   válido=true
//   Email "invalido":      válido=false, erro: formato inválido
//   Data "25/12/2024":     2024-12-25 (ok)
//   Data "31/02/2024":     erro: data inválida
//
// Dicas:
//   - CPF: remova pontuação, verifique 11 dígitos, calcule verificadores
//   - Algoritmo CPF: multiplicar dígitos por pesos decrescentes, mod 11
//   - Email: regexp `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
//   - Data: time.Parse("02/01/2006", data) — layout fixo do Go!
//   - Use strings.NewReplacer para limpar CPF
//
// Execute: go run ex_08_data_validator.go

package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// ============================================================
// VALIDADOR DE CPF
// ============================================================

// ValidarCPF verifica se um CPF é válido usando o algoritmo oficial
func ValidarCPF(cpf string) (bool, error) {
	// TODO: 1. Remover formatação (pontos e traço)
	//       cpf = strings.NewReplacer(".", "", "-", "").Replace(cpf)

	// TODO: 2. Verificar se tem 11 dígitos

	// TODO: 3. Rejeitar CPFs com todos dígitos iguais (111.111.111-11, etc.)

	// TODO: 4. Calcular primeiro dígito verificador
	//       Multiplicar os 9 primeiros dígitos por 10, 9, 8, ..., 2
	//       Somar tudo, calcular: 11 - (soma % 11)
	//       Se >= 10, dígito = 0

	// TODO: 5. Calcular segundo dígito verificador
	//       Multiplicar os 10 primeiros dígitos por 11, 10, 9, ..., 2
	//       Mesma lógica

	// TODO: 6. Comparar com os dígitos 10 e 11 do CPF

	_ = cpf
	_ = strings.NewReplacer
	return false, fmt.Errorf("não implementado")
}

// ============================================================
// VALIDADOR DE EMAIL
// ============================================================

// ValidarEmail verifica se um email tem formato válido
func ValidarEmail(email string) (bool, error) {
	// TODO: 1. Verificar se não está vazio

	// TODO: 2. Aplicar regex para validação
	//       pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	//       matched, err := regexp.MatchString(pattern, email)

	// TODO: 3. Retornar resultado

	_ = email
	_ = regexp.MatchString
	return false, fmt.Errorf("não implementado")
}

// ============================================================
// VALIDADOR DE DATA
// ============================================================

// ValidarData faz parse de uma string de data no formato especificado
func ValidarData(data, formato string) (time.Time, error) {
	// TODO: 1. Usar time.Parse(formato, data)
	//       Lembre: Go usa layouts de referência, não "YYYY-MM-DD"
	//       "02/01/2006" = DD/MM/YYYY
	//       "2006-01-02" = YYYY-MM-DD

	// TODO: 2. Retornar o time.Time parseado ou erro

	_ = data
	_ = formato
	return time.Time{}, fmt.Errorf("não implementado")
}

// ============================================================
// VALIDAÇÃO COMPLETA
// ============================================================

// Pessoa representa dados a serem validados
type Pessoa struct {
	Nome       string
	CPF        string
	Email      string
	Nascimento string
}

// ValidarPessoa valida todos os campos de uma Pessoa
func ValidarPessoa(p Pessoa) []error {
	// TODO: 1. Validar nome (não vazio, mínimo 3 caracteres)
	// TODO: 2. Validar CPF com ValidarCPF
	// TODO: 3. Validar Email com ValidarEmail
	// TODO: 4. Validar Nascimento com ValidarData (formato "02/01/2006")
	// TODO: 5. Coletar todos os erros em um slice e retornar

	_ = p
	return []error{fmt.Errorf("não implementado")}
}

func main() {
	fmt.Println("=== Exercício: Validador de Dados ===\n")

	// Teste CPF
	fmt.Println("--- CPF ---")
	cpfs := []string{"123.456.789-09", "111.111.111-11", "529.982.247-25", "000.000.000-00"}
	for _, cpf := range cpfs {
		valido, err := ValidarCPF(cpf)
		if err != nil {
			fmt.Printf("  CPF %-18s → erro: %v\n", cpf, err)
		} else {
			fmt.Printf("  CPF %-18s → válido: %t\n", cpf, valido)
		}
	}

	// Teste Email
	fmt.Println("\n--- Email ---")
	emails := []string{"user@example.com", "invalido", "a@b.co", "@no-user.com", "user@.com"}
	for _, email := range emails {
		valido, err := ValidarEmail(email)
		if err != nil {
			fmt.Printf("  Email %-20s → erro: %v\n", email, err)
		} else {
			fmt.Printf("  Email %-20s → válido: %t\n", email, valido)
		}
	}

	// Teste Data
	fmt.Println("\n--- Data ---")
	datas := []struct {
		data, formato string
	}{
		{"25/12/2024", "02/01/2006"},
		{"2024-12-25", "2006-01-02"},
		{"31/02/2024", "02/01/2006"},
		{"invalid", "02/01/2006"},
	}
	for _, d := range datas {
		t, err := ValidarData(d.data, d.formato)
		if err != nil {
			fmt.Printf("  Data %-15s → erro: %v\n", d.data, err)
		} else {
			fmt.Printf("  Data %-15s → %s (ok)\n", d.data, t.Format("2006-01-02"))
		}
	}

	// Teste completo
	fmt.Println("\n--- Validação Completa ---")
	pessoa := Pessoa{
		Nome:       "João Silva",
		CPF:        "529.982.247-25",
		Email:      "joao@email.com",
		Nascimento: "15/03/1990",
	}
	erros := ValidarPessoa(pessoa)
	if len(erros) == 0 {
		fmt.Printf("  %s: todos os dados válidos!\n", pessoa.Nome)
	} else {
		fmt.Printf("  %s: %d erro(s):\n", pessoa.Nome, len(erros))
		for _, e := range erros {
			fmt.Printf("    - %v\n", e)
		}
	}
}
