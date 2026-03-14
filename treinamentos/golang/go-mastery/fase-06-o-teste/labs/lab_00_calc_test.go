// Lab 00 — Teste Básico: Testes da Calculadora
// Objetivo: Aprender testing.T, t.Error, t.Fatal, t.Log, t.Errorf
//
// Execute: go test -v lab_00_calc.go lab_00_calc_test.go

package main

import (
	"math"
	"testing"
)

// ============================================================
// 1. Teste BÁSICO — verifica um resultado simples
// ============================================================
// Convenção: Test + NomeDaFunção
// O parâmetro é *testing.T (T de Test)
func TestAdd(t *testing.T) {
	// t.Log imprime informação (visível com -v)
	t.Log("Testando função Add")

	resultado := Add(2, 3)
	esperado := 5.0

	if resultado != esperado {
		// t.Errorf marca o teste como FALHOU mas continua rodando
		t.Errorf("Add(2, 3) = %f; esperado %f", resultado, esperado)
	}
}

// ============================================================
// 2. Teste com MÚLTIPLAS verificações
// ============================================================
func TestSubtract(t *testing.T) {
	// Pode ter múltiplas verificações no mesmo teste
	if resultado := Subtract(10, 4); resultado != 6 {
		t.Errorf("Subtract(10, 4) = %f; esperado 6", resultado)
	}

	// Testar com números negativos
	if resultado := Subtract(5, 8); resultado != -3 {
		t.Errorf("Subtract(5, 8) = %f; esperado -3", resultado)
	}

	// Testar com zero
	if resultado := Subtract(0, 0); resultado != 0 {
		t.Errorf("Subtract(0, 0) = %f; esperado 0", resultado)
	}
}

// ============================================================
// 3. Teste com t.Fatal — para o teste imediatamente
// ============================================================
func TestMultiply(t *testing.T) {
	resultado := Multiply(3, 7)

	// t.Fatal para quando o resultado é tão errado que não faz sentido continuar
	if math.IsNaN(resultado) {
		t.Fatal("Multiply retornou NaN — algo está muito errado!")
	}

	if resultado != 21 {
		t.Errorf("Multiply(3, 7) = %f; esperado 21", resultado)
	}

	// Testar multiplicação por zero
	if Multiply(5, 0) != 0 {
		t.Error("Multiply(5, 0) deveria ser 0")
	}
}

// ============================================================
// 4. Teste com ERRO esperado — Divide por zero
// ============================================================
func TestDivide(t *testing.T) {
	// Caso normal
	resultado, err := Divide(10, 2)
	if err != nil {
		t.Fatalf("Divide(10, 2) retornou erro inesperado: %v", err)
	}
	if resultado != 5 {
		t.Errorf("Divide(10, 2) = %f; esperado 5", resultado)
	}

	// Caso de erro: divisão por zero
	_, err = Divide(10, 0)
	if err == nil {
		// t.Error marca como falha mas continua
		t.Error("Divide(10, 0) deveria retornar erro, mas retornou nil")
	}

	// Verificar mensagem de erro
	if err != nil && err.Error() != "divisão por zero" {
		t.Errorf("Esperava erro 'divisão por zero', recebeu: %v", err)
	}
}

// ============================================================
// 5. Teste com t.Log — informação de debug
// ============================================================
func TestPercentage(t *testing.T) {
	testes := []struct {
		valor    float64
		percent  float64
		esperado float64
	}{
		{200, 15, 30},
		{100, 50, 50},
		{0, 25, 0},
		{1000, 10, 100},
	}

	for _, tc := range testes {
		resultado := Percentage(tc.valor, tc.percent)
		// t.Logf é visível apenas com "go test -v"
		t.Logf("Percentage(%.0f, %.0f) = %.1f", tc.valor, tc.percent, resultado)

		if resultado != tc.esperado {
			t.Errorf("Percentage(%.0f, %.0f) = %f; esperado %f",
				tc.valor, tc.percent, resultado, tc.esperado)
		}
	}
}

// ============================================================
// 6. Teste de Power e Abs
// ============================================================
func TestPower(t *testing.T) {
	if Power(2, 10) != 1024 {
		t.Errorf("Power(2, 10) = %f; esperado 1024", Power(2, 10))
	}

	if Power(5, 0) != 1 {
		t.Errorf("Power(5, 0) = %f; esperado 1", Power(5, 0))
	}
}

func TestAbs(t *testing.T) {
	if Abs(-42) != 42 {
		t.Errorf("Abs(-42) = %f; esperado 42", Abs(-42))
	}

	if Abs(42) != 42 {
		t.Errorf("Abs(42) = %f; esperado 42", Abs(42))
	}

	if Abs(0) != 0 {
		t.Errorf("Abs(0) = %f; esperado 0", Abs(0))
	}
}
