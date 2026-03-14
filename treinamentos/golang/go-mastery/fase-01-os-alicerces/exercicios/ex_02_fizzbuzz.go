// Exercício 02 — FizzBuzz com Switch (sem if/else!)
//
// Objetivo:
//   Implementar FizzBuzz de 1 a 100 usando APENAS switch (nenhum if/else).
//
// Regras:
//   - Múltiplos de 15: "FizzBuzz"
//   - Múltiplos de 3:  "Fizz"
//   - Múltiplos de 5:  "Buzz"
//   - Outros:          o número
//
// Saída esperada (primeiros 15):
//   1, 2, Fizz, 4, Buzz, Fizz, 7, 8, Fizz, Buzz, 11, Fizz, 13, 14, FizzBuzz
//
// Dica:
//   Use switch SEM expressão (switch { case condição: ... })
//   Isso é equivalente a switch true { ... }
//
// Execute: go run ex_02_fizzbuzz.go

package main

import "fmt"

func fizzBuzz(n int) string {
	// TODO: Implementar usando APENAS switch (não use if/else)
	//
	// switch {
	// case <condição para múltiplo de 15>:
	//     return "FizzBuzz"
	// case <condição para múltiplo de 3>:
	//     ...
	// case <condição para múltiplo de 5>:
	//     ...
	// default:
	//     ...
	// }

	_ = n // remova esta linha ao implementar
	return ""
}

func main() {
	fmt.Println("=== Exercício: FizzBuzz com Switch ===\n")

	for i := 1; i <= 100; i++ {
		resultado := fizzBuzz(i)
		fmt.Printf("%s ", resultado)
		// Quebra de linha a cada 10 itens para legibilidade
		if i%10 == 0 {
			fmt.Println()
		}
	}
}
