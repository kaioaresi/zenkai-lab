// Exercicio 09 — Escape Analysis
// Dificuldade: Medio
//
// OBJETIVO:
// Usar `go build -gcflags='-m'` para analisar decisoes de alocacao
// do compilador Go. Prever o que escapa para o heap vs. fica na stack,
// e otimizar codigo para reduzir alocacoes no heap.
//
// COMO ANALISAR:
//   go build -gcflags='-m' ex_09_escape.go
//   go build -gcflags='-m -m' ex_09_escape.go   (mais detalhado)
//
// INSTRUCOES:
// 1. Leia cada funcao e PREVEJA se as variaveis escapam para o heap ou ficam na stack
// 2. Execute `go build -gcflags='-m' ex_09_escape.go` para verificar suas previsoes
// 3. Implemente as versoes otimizadas (funcoes com sufixo _optimized) que
//    reduzem alocacoes no heap mantendo o mesmo comportamento
// 4. Compare os resultados com benchmarks:
//    go test -bench=. -benchmem ex_09_escape_test.go ex_09_escape.go

package main

import (
	"fmt"
	"strings"
)

// ============================================================
// CASO 1: Retornar ponteiro para variavel local
// PREVEJA: x escapa para o heap? Por que?
// ============================================================

func newInt(val int) *int {
	x := val
	return &x // TODO: Analise — x escapa para o heap?
}

// TODO: Implemente newInt_optimized
// Dica: Nem sempre e possivel evitar o escape quando retornamos um ponteiro.
// Considere se o chamador realmente PRECISA de um ponteiro.
// Se o valor for pequeno (int, bool, etc.), retorne por valor.
func newInt_optimized(val int) int {
	// TODO: Implemente uma versao que NAO escapa para o heap
	return 0
}

// ============================================================
// CASO 2: Slice de tamanho desconhecido em compile time
// PREVEJA: o slice escapa?
// ============================================================

func createSlice(size int) []int {
	s := make([]int, size) // TODO: Analise — escapa para o heap?
	for i := range s {
		s[i] = i * 2
	}
	return s
}

// TODO: Implemente createSlice_optimized
// Dica: Se voce sabe o tamanho maximo em compile time, use um array fixo.
// Arrays com tamanho conhecido podem ficar na stack.
func createSlice_optimized() [64]int {
	// TODO: Implemente usando array de tamanho fixo (64 elementos)
	// Preencha com i * 2
	var arr [64]int
	return arr
}

// ============================================================
// CASO 3: Interface causa escape
// PREVEJA: val escapa quando atribuido a uma interface?
// ============================================================

func printViaInterface(val int) string {
	var i interface{} = val // TODO: Analise — val escapa para o heap?
	return fmt.Sprintf("%v", i)
}

// TODO: Implemente printViaInterface_optimized
// Dica: Evite converter para interface{} quando possivel.
// Use formatacao tipada diretamente.
func printViaInterface_optimized(val int) string {
	// TODO: Implemente sem usar interface{}
	return ""
}

// ============================================================
// CASO 4: Closure capturando variavel
// PREVEJA: count escapa para o heap?
// ============================================================

func makeCounter() func() int {
	count := 0 // TODO: Analise — count escapa para o heap?
	return func() int {
		count++
		return count
	}
}

// TODO: Implemente Counter_optimized como struct em vez de closure
// Dica: Structs com metodos evitam o escape causado por closures.
type Counter_optimized struct {
	// TODO: Adicione o campo necessario
}

func (c *Counter_optimized) Increment() int {
	// TODO: Implemente
	return 0
}

// ============================================================
// CASO 5: String concatenacao vs Builder
// PREVEJA: Quantas alocacoes cada abordagem faz?
// ============================================================

func concatStrings(parts []string) string {
	result := ""
	for _, p := range parts {
		result += p + " " // TODO: Analise — quantas alocacoes?
	}
	return result
}

// TODO: Implemente concatStrings_optimized
// Dica: strings.Builder minimiza alocacoes ao crescer o buffer internamente.
func concatStrings_optimized(parts []string) string {
	// TODO: Use strings.Builder para reduzir alocacoes
	var b strings.Builder
	return b.String()
}

// ============================================================
// CASO 6: Struct grande vs struct pequena
// PREVEJA: Qual struct escapa quando passada para funcao?
// ============================================================

type SmallStruct struct {
	X, Y int
}

type BigStruct struct {
	Data [1024]byte
	Name string
}

func processSmall(s SmallStruct) int {
	return s.X + s.Y // TODO: Analise — s escapa?
}

func processBig(s *BigStruct) string {
	return s.Name // TODO: Analise — s escapa?
}

// ============================================================
// DEMONSTRACAO
// ============================================================

func main() {
	fmt.Println("=== Exercicio 09 — Escape Analysis ===")
	fmt.Println()
	fmt.Println("Execute para analisar escapes:")
	fmt.Println("  go build -gcflags='-m' ex_09_escape.go")
	fmt.Println("  go build -gcflags='-m -m' ex_09_escape.go")
	fmt.Println()
	fmt.Println("REGRAS GERAIS DE ESCAPE:")
	fmt.Println("  1. Ponteiro retornado de funcao -> escapa para heap")
	fmt.Println("  2. Variavel atribuida a interface{} -> pode escapar")
	fmt.Println("  3. Closure capturando variavel por referencia -> escapa")
	fmt.Println("  4. Slice/map com tamanho dinamico -> geralmente escapa")
	fmt.Println("  5. Valor passado por copia (sem ponteiro) -> fica na stack")
	fmt.Println()

	// Teste basico das funcoes
	ptr := newInt(42)
	fmt.Printf("newInt(42) = %d (ponteiro: %p)\n", *ptr, ptr)

	optimized := newInt_optimized(42)
	fmt.Printf("newInt_optimized(42) = %d (sem ponteiro)\n", optimized)

	slice := createSlice(10)
	fmt.Printf("createSlice(10) = %v\n", slice[:5])

	arr := createSlice_optimized()
	fmt.Printf("createSlice_optimized() = %v...\n", arr[:5])

	str := printViaInterface(42)
	fmt.Printf("printViaInterface(42) = %s\n", str)

	counter := makeCounter()
	fmt.Printf("makeCounter: %d, %d, %d\n", counter(), counter(), counter())

	parts := []string{"hello", "world", "from", "go"}
	fmt.Printf("concatStrings = %q\n", concatStrings(parts))

	fmt.Printf("processSmall = %d\n", processSmall(SmallStruct{X: 1, Y: 2}))
	fmt.Printf("processBig = %s\n", processBig(&BigStruct{Name: "test"}))

	fmt.Println()
	fmt.Println("TODO: Implemente as funcoes _optimized e compare com benchmarks!")
}
