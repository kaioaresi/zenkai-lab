// Lab 04 — Pipeline Pattern
// Objetivo: Entender o padrão pipeline — estágios conectados por channels
// Cada estágio é uma goroutine que recebe de um channel e envia para outro.
//
// Execute: go run lab_04_pipeline.go

package main

import "fmt"

// ============================================================
// Estágio 1: GERADOR — produz valores e envia para o channel
// ============================================================
// Retorna um channel somente-leitura (<-chan) — boa prática!
// O gerador é "dono" do channel: ele cria, escreve e fecha.
func gerador(nums ...int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out) // IMPORTANTE: fechar sinaliza fim dos dados
		for _, n := range nums {
			out <- n
		}
	}()

	return out
}

// ============================================================
// Estágio 2: DOBRAR — transforma cada valor (x2)
// ============================================================
// Recebe de um channel, processa, envia para outro
func dobrar(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for n := range in {
			out <- n * 2
		}
	}()

	return out
}

// ============================================================
// Estágio 3: FILTRAR PARES — só deixa passar números pares
// ============================================================
func filtrarPares(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for n := range in {
			if n%2 == 0 {
				out <- n
			}
		}
	}()

	return out
}

// ============================================================
// Estágio auxiliar: SOMAR — acumula todos os valores
// ============================================================
func somar(in <-chan int) int {
	total := 0
	for n := range in {
		total += n
	}
	return total
}

// ============================================================
// Estágio genérico: TRANSFORMAR — aplica qualquer função
// ============================================================
func transformar(in <-chan int, fn func(int) int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for n := range in {
			out <- fn(n)
		}
	}()

	return out
}

// ============================================================
// Estágio genérico: FILTRAR — aplica qualquer predicado
// ============================================================
func filtrar(in <-chan int, pred func(int) bool) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for n := range in {
			if pred(n) {
				out <- n
			}
		}
	}()

	return out
}

// ============================================================
// IMPRIMIR — estágio terminal que mostra os valores
// ============================================================
func imprimir(label string, in <-chan int) {
	for n := range in {
		fmt.Printf("  [%s] %d\n", label, n)
	}
}

func main() {
	fmt.Println("=== Pipeline Pattern ===\n")

	// ============================================================
	// 1. Pipeline SIMPLES — gerador → dobrar → consumir
	// ============================================================
	fmt.Println("--- Pipeline Simples ---")
	fmt.Println("  gerador(1,2,3,4,5) → dobrar → imprimir")

	// Conectando os estágios: a saída de um é a entrada do próximo
	p1 := gerador(1, 2, 3, 4, 5)
	p2 := dobrar(p1)
	imprimir("dobrado", p2)

	// ============================================================
	// 2. Pipeline COMPOSTO — gerador → dobrar → filtrar pares
	// ============================================================
	fmt.Println("\n--- Pipeline com Filtro ---")
	fmt.Println("  gerador(1..10) → dobrar → filtrarPares → imprimir")

	// Forma fluente: encadeando chamadas
	imprimir("par-dobrado", filtrarPares(dobrar(gerador(1, 2, 3, 4, 5, 6, 7, 8, 9, 10))))

	// ============================================================
	// 3. Pipeline com AGREGAÇÃO — soma total
	// ============================================================
	fmt.Println("\n--- Pipeline com Agregação ---")
	fmt.Println("  gerador(1..5) → dobrar → somar")

	total := somar(dobrar(gerador(1, 2, 3, 4, 5)))
	fmt.Printf("  Soma dos dobros de 1..5 = %d\n", total)
	// 1*2 + 2*2 + 3*2 + 4*2 + 5*2 = 2+4+6+8+10 = 30

	// ============================================================
	// 4. Pipeline GENÉRICO — funções customizáveis
	// ============================================================
	fmt.Println("\n--- Pipeline Genérico ---")
	fmt.Println("  gerador(1..20) → quadrado → filtrar(>50) → imprimir")

	dados := gerador(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20)

	// Estágio: elevar ao quadrado
	quadrados := transformar(dados, func(n int) int {
		return n * n
	})

	// Estágio: filtrar apenas maiores que 50
	grandes := filtrar(quadrados, func(n int) bool {
		return n > 50
	})

	imprimir("grande", grandes)

	// ============================================================
	// 5. Pipeline MULTI-ESTÁGIO — demonstrando fluxo de dados
	// ============================================================
	fmt.Println("\n--- Pipeline Multi-Estágio (com trace) ---")

	// Estágio 1: gerar números
	numeros := gerador(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)

	// Estágio 2: multiplicar por 3
	triplicados := transformar(numeros, func(n int) int {
		fmt.Printf("    [triplicar] %d → %d\n", n, n*3)
		return n * 3
	})

	// Estágio 3: filtrar maiores que 10
	grandesTriplicados := filtrar(triplicados, func(n int) bool {
		passou := n > 10
		if !passou {
			fmt.Printf("    [filtrar]   %d descartado (≤ 10)\n", n)
		}
		return passou
	})

	// Estágio 4: consumir
	fmt.Println("  Resultado final:")
	imprimir("resultado", grandesTriplicados)

	fmt.Println("\nObserve como os dados fluem estágio por estágio!")
	fmt.Println("Cada estágio processa um item por vez (não lotes).")
	fmt.Println("Channels conectam os estágios e close() propaga o fim.")
}
