// Exercício 01 — Table-Driven Test para CPF (ESQUELETO)
//
// TODO: Complete os test cases da tabela abaixo.
// Cada caso deve ter: name, input, expected (bool)
//
// Execute: go test -v ex_01_table_cpf.go ex_01_table_cpf_test.go

package main

import "testing"

func TestValidarCPF(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		// TODO: Adicione pelo menos 10 test cases

		// --- CPFs válidos ---
		// {"válido formatado", "529.982.247-25", true},
		// {"válido sem formatação", "52998224725", true},
		// TODO: adicione mais CPFs válidos

		// --- CPFs inválidos: todos dígitos iguais ---
		// {"todos zeros", "000.000.000-00", false},
		// {"todos uns", "111.111.111-11", false},
		// TODO: adicione mais

		// --- CPFs inválidos: tamanho errado ---
		// {"curto demais", "1234567890", false},
		// {"longo demais", "123456789012", false},

		// --- CPFs inválidos: caracteres inválidos ---
		// {"com letras", "529.982.247-AB", false},

		// --- CPFs inválidos: dígito verificador errado ---
		// {"dígito errado", "529.982.247-26", false},

		// --- Edge cases ---
		// {"vazio", "", false},
		// {"espaços", "   ", false},
		// {"caracteres especiais", "***********", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: Chame ValidarCPF e compare com tt.expected
			_ = tt // remova esta linha ao implementar
		})
	}
}
