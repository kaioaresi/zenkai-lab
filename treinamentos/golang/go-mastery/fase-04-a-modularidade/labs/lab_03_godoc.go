// Lab 03 — Documentação com Godoc
// Objetivo: Dominar as convenções de documentação em Go —
// comentários de pacote, funções, exemplos testáveis, deprecated
//
// Execute: go run lab_03_godoc.go

package main

import (
	"fmt"
	"math"
	"strings"
)

// ============================================================
// 1. DOCUMENTAÇÃO DE PACOTE
// ============================================================
//
// Convenção: comentário IMEDIATAMENTE antes da declaração 'package'
// no arquivo principal do pacote (geralmente doc.go ou pacote.go)
//
// Exemplo para um pacote "mathutil":
//
//   // Package mathutil fornece funções matemáticas utilitárias
//   // para operações comuns que não estão na biblioteca padrão.
//   //
//   // O pacote inclui funções para clamping, verificação de primos,
//   // e operações com valores absolutos.
//   package mathutil
//
// REGRAS:
// - Primeira frase: "Package <nome> ..." (sempre começa com Package)
// - Explique O QUE o pacote faz, não COMO
// - Para pacotes grandes, use um arquivo doc.go dedicado

// ============================================================
// 2. DOCUMENTAÇÃO DE TIPOS E FUNÇÕES
// ============================================================

// Vector2D representa um vetor bidimensional com componentes X e Y.
//
// Operações suportadas incluem adição, escala e cálculo de magnitude.
// Todos os métodos retornam novos vetores (imutabilidade).
type Vector2D struct {
	X, Y float64
}

// New cria um novo Vector2D com as coordenadas especificadas.
//
// Exemplo:
//
//	v := New(3.0, 4.0)
//	fmt.Println(v) // {3 4}
func New(x, y float64) Vector2D {
	return Vector2D{X: x, Y: y}
}

// Add retorna a soma de dois vetores.
//
// A operação é comutativa: a.Add(b) == b.Add(a).
func (v Vector2D) Add(other Vector2D) Vector2D {
	return Vector2D{X: v.X + other.X, Y: v.Y + other.Y}
}

// Scale retorna o vetor multiplicado por um escalar.
//
// Valores negativos invertem a direção do vetor.
func (v Vector2D) Scale(factor float64) Vector2D {
	return Vector2D{X: v.X * factor, Y: v.Y * factor}
}

// Magnitude retorna o comprimento (norma euclidiana) do vetor.
//
// Para um vetor (x, y), a magnitude é sqrt(x² + y²).
// Sempre retorna um valor >= 0.
func (v Vector2D) Magnitude() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

// Normalize retorna o vetor unitário (magnitude 1) na mesma direção.
//
// Retorna o vetor zero se a magnitude for zero (evita divisão por zero).
func (v Vector2D) Normalize() Vector2D {
	mag := v.Magnitude()
	if mag == 0 {
		return Vector2D{}
	}
	return v.Scale(1 / mag)
}

// Distance calcula a distância euclidiana entre dois vetores (pontos).
func Distance(a, b Vector2D) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// ============================================================
// 3. CONSTANTES E VARIÁVEIS DOCUMENTADAS
// ============================================================

// Direções cardeais como vetores unitários.
var (
	// Up é o vetor unitário apontando para cima (0, 1).
	Up = Vector2D{X: 0, Y: 1}

	// Right é o vetor unitário apontando para a direita (1, 0).
	Right = Vector2D{X: 1, Y: 0}

	// Zero é o vetor nulo (0, 0).
	Zero = Vector2D{X: 0, Y: 0}
)

// MaxComponents define o número máximo de componentes suportados.
const MaxComponents = 2

// ============================================================
// 4. DEPRECATED
// ============================================================

// Length retorna a magnitude do vetor.
//
// Deprecated: Use [Vector2D.Magnitude] em vez disso.
// Length será removido na v2.0.0.
func (v Vector2D) Length() float64 {
	return v.Magnitude()
}

// ============================================================
// 5. EXAMPLE FUNCTIONS (Funções de Exemplo Testáveis)
// ============================================================
//
// Em arquivos _test.go, funções Example* são:
// 1. Exibidas na documentação godoc
// 2. Executadas como testes (go test verifica o output!)
//
// Formato:
//
//   func ExampleVector2D_Add() {
//       a := New(1, 2)
//       b := New(3, 4)
//       fmt.Println(a.Add(b))
//       // Output: {4 6}
//   }
//
//   func ExampleDistance() {
//       a := New(0, 0)
//       b := New(3, 4)
//       fmt.Println(Distance(a, b))
//       // Output: 5
//   }
//
// Convenção de nomes:
//   ExampleNomeTipo           → exemplo do tipo
//   ExampleNomeTipo_Metodo    → exemplo de um método
//   ExampleFuncao             → exemplo de função
//   ExampleFuncao_sufixo      → exemplo adicional com sufixo descritivo

// ============================================================
// 6. LINKS E REFERÊNCIAS
// ============================================================
//
// No godoc, referências entre pacotes/tipos usam colchetes:
//
//   // ParseDuration analisa uma string de duração.
//   // Veja [time.Duration] para o tipo retornado.
//   // Consulte [fmt.Errorf] para o formato de erro.
//   // Veja também [Vector2D.Normalize] para normalização.
//
// URLs são automaticamente linkados:
//   // Para mais informações: https://go.dev/doc/effective_go

// ============================================================
// 7. SEÇÕES E LISTAS
// ============================================================
//
// Godoc suporta formatação especial:
//
// # Heading (título de seção — Go 1.19+)
//
// Listas:
//   - Item 1
//   - Item 2
//   - Item 3
//
// Código (indentado com tab ou espaços extras):
//
//	v := New(1, 2)
//	fmt.Println(v.Magnitude()) // 2.236...

func main() {
	fmt.Println("=== Documentação com Godoc ===\n")

	// ============================================================
	// DEMONSTRAÇÕES
	// ============================================================

	fmt.Println("--- 1. Usando o tipo documentado ---")
	v1 := New(3, 4)
	v2 := New(1, 2)
	fmt.Printf("  v1 = %+v\n", v1)
	fmt.Printf("  v2 = %+v\n", v2)
	fmt.Printf("  v1 + v2 = %+v\n", v1.Add(v2))
	fmt.Printf("  v1.Magnitude() = %.2f\n", v1.Magnitude())
	fmt.Printf("  v1.Normalize() = %+v\n", v1.Normalize())
	fmt.Printf("  Distance(v1, v2) = %.2f\n", Distance(v1, v2))

	fmt.Println("\n--- 2. Regras de Documentação ---")
	rules := []struct {
		rule    string
		example string
	}{
		{"Começa com nome do item",
			"// New cria um novo Vector2D..."},
		{"Primeira frase é o resumo",
			"Exibida em listas de pacotes e autocomplete"},
		{"Package docs começam com 'Package <nome>'",
			"// Package mathutil fornece..."},
		{"Use [Tipo.Metodo] para referências",
			"// Veja [Vector2D.Magnitude]"},
		{"Deprecated com 'Deprecated:'",
			"// Deprecated: Use Magnitude em vez disso."},
		{"Exemplos em _test.go com func Example*",
			"func ExampleVector2D_Add() { ... }"},
		{"Código indentado vira bloco de código",
			"//     v := New(1, 2)"},
	}
	for i, r := range rules {
		fmt.Printf("  %d. %s\n     %s\n", i+1, r.rule, r.example)
	}

	fmt.Println("\n--- 3. Como Visualizar ---")
	fmt.Println("  Opções para ver a documentação gerada:")
	fmt.Println()
	fmt.Println("  # Servidor local (recomendado)")
	fmt.Println("  go install golang.org/x/pkgsite/cmd/pkgsite@latest")
	fmt.Println("  pkgsite")
	fmt.Println("  # Abrir http://localhost:8080")
	fmt.Println()
	fmt.Println("  # No terminal")
	fmt.Println("  go doc Vector2D")
	fmt.Println("  go doc Vector2D.Add")
	fmt.Println("  go doc -all")
	fmt.Println()
	fmt.Println("  # Online (para pacotes públicos)")
	fmt.Println("  https://pkg.go.dev/github.com/user/pkg")

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: Documentação em Go é código. Sem tags, sem XML.")
	fmt.Println("Comentários acima da declaração = documentação.")
	fmt.Println("Examples em _test.go são testes E documentação!")
}
