// Exercício 07 — Mini Interpretador de Expressões
//
// Objetivo:
//   Implementar um interpretador simples que avalia expressões matemáticas
//   como "2 + 3 * 4". Usar defer para cleanup/logging.
//
// Requisitos:
//   - Suportar operações: +, -, *, /
//   - Respeitar precedência (* e / antes de + e -)
//   - Retornar erro para expressões inválidas
//   - Retornar erro para divisão por zero
//   - Usar defer para log de entrada/saída da avaliação
//
// Saída esperada:
//   "2 + 3"       = 5.00
//   "2 + 3 * 4"   = 14.00 (respeitando precedência!)
//   "10 / 2 + 3"  = 8.00
//   "10 / 0"      = erro: divisão por zero
//   "2 + + 3"     = erro: expressão inválida
//
// Dicas:
//   - Tokenize: strings.Fields() separa por espaços
//   - Para precedência simples:
//     1. Parse tudo em números e operadores
//     2. Primeiro passe: resolva * e /
//     3. Segundo passe: resolva + e -
//   - Use strconv.ParseFloat para converter strings em números
//   - defer para log: defer fmt.Printf("[eval] saindo de avaliar(%q)\n", expr)
//
// Execute: go run ex_07_interpretador.go

package main

import (
	"fmt"
	"strconv"
	"strings"
)

// avaliar interpreta e calcula uma expressão matemática simples
// Exemplos: "2 + 3", "10 / 2 + 3 * 4"
func avaliar(expr string) (float64, error) {
	// Log de entrada/saída com defer
	defer func() {
		// TODO: usar defer para logar entrada/saída da avaliação
	}()

	// TODO: 1. Tokenizar: separar em tokens com strings.Fields()
	tokens := strings.Fields(expr)

	// TODO: 2. Validar: deve ter número ímpar de tokens (num op num op num ...)

	if len(tokens)%2 != 1 {
		return 0, fmt.Errorf("error: input com formato incorreto!")
	}

	// TODO: 3. Separar em listas de números e operadores
	numeros := []float64{}
	operadores := []string{}
	//       Para cada token par (0, 2, 4...): parse como float64
	//       Para cada token ímpar (1, 3, 5...): guardar como operador

	for i, token := range tokens {
		if i%2 == 0 {
			num, err := strconv.ParseFloat(token, 64)
			if err != nil {
				return 0, err
			}
			numeros = append(numeros, num)
		}

		if token == "+" || token == "-" || token == "/" || token == "*" {
			operadores = append(operadores, token)
		}

	}

	fmt.Println("Numero => ", numeros)
	fmt.Println("Operadores => ", operadores)

	// TODO: 4. Primeiro passe — resolver * e / (maior precedência)
	//       Iterar operadores, quando encontrar * ou /:
	//       - Calcular numeros[i] op numeros[i+1]
	//       - Substituir pelo resultado
	//       - Remover o operador e o número extra

	// TODO: 5. Segundo passe — resolver + e -
	//       Mesmo processo para + e -

	// TODO: 6. Retornar o número final

	_ = expr
	_ = strings.Fields
	_ = strconv.ParseFloat
	// return 0, fmt.Errorf("não implementado")
	return 0, nil
}

func main() {
	fmt.Println("=== Exercício: Mini Interpretador ===")

	expressoes := []string{
		"2 + 3",
		"2 + 3 * 4",
		"10 / 2 + 3",
		"100 - 50 * 2 + 10",
		"10 / 0",
		"42",
		"",
	}

	for _, expr := range expressoes {
		resultado, err := avaliar(expr)
		if err != nil {
			fmt.Printf("  %-25q = erro: %v\n", expr, err)
		} else {
			fmt.Printf("  %-25q = %.2f\n", expr, resultado)
		}
	}
}
