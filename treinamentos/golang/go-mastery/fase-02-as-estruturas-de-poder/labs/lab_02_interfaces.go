// Lab 02 — Interfaces em Go
// Objetivo: Entender interfaces implícitas — o coração do design Go
// Inspirado no pattern Resource/Collector do infra-vision-analyzer
//
// Execute: go run lab_02_interfaces.go

package main

import (
	"fmt"
	"math"
	"strings"
)

// ============================================================
// 1. DEFINIR INTERFACES (contratos)
// ============================================================

// Shape define o que qualquer forma geométrica deve saber fazer
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Stringer — toda shape sabe se descrever
// (Go já tem fmt.Stringer, mas vamos criar a nossa para entender)
type Describer interface {
	Describe() string
}

// ============================================================
// 2. IMPLEMENTAR INTERFACES (implicitamente!)
// ============================================================

// Circle implementa Shape + Describer SEM declarar
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (c Circle) Describe() string {
	return fmt.Sprintf("Círculo(r=%.2f)", c.Radius)
}

// Rectangle implementa Shape + Describer
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r Rectangle) Describe() string {
	return fmt.Sprintf("Retângulo(%.2f x %.2f)", r.Width, r.Height)
}

// Triangle implementa Shape + Describer
type Triangle struct {
	A, B, C float64 // Lados
}

func (t Triangle) Area() float64 {
	// Fórmula de Heron
	s := (t.A + t.B + t.C) / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

func (t Triangle) Describe() string {
	return fmt.Sprintf("Triângulo(%.2f, %.2f, %.2f)", t.A, t.B, t.C)
}

// ============================================================
// 3. USAR INTERFACES (polimorfismo)
// ============================================================

// printShapeInfo aceita QUALQUER tipo que satisfaça Shape
func printShapeInfo(s Shape) {
	fmt.Printf("  Área: %8.2f | Perímetro: %8.2f", s.Area(), s.Perimeter())

	// Type assertion: verificar se também é Describer
	if d, ok := s.(Describer); ok {
		fmt.Printf(" | %s", d.Describe())
	}

	fmt.Println()
}

// totalArea calcula área total de qualquer coleção de shapes
func totalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

// ============================================================
// 4. INTERFACE COMPOSTA
// ============================================================

// ShapeDescriber combina duas interfaces
type ShapeDescriber interface {
	Shape
	Describer
}

func printDetailed(sd ShapeDescriber) {
	fmt.Printf("  %s → Área=%.2f, Perímetro=%.2f\n",
		sd.Describe(), sd.Area(), sd.Perimeter())
}

// ============================================================
// 5. TYPE SWITCH
// ============================================================

func classifyShape(s Shape) string {
	switch v := s.(type) {
	case Circle:
		if v.Radius > 10 {
			return "Círculo grande"
		}
		return "Círculo pequeno"
	case Rectangle:
		if v.Width == v.Height {
			return "Quadrado"
		}
		return "Retângulo"
	case Triangle:
		if v.A == v.B && v.B == v.C {
			return "Triângulo equilátero"
		}
		return "Triângulo"
	default:
		return "Forma desconhecida"
	}
}

func main() {
	fmt.Println("=== Interfaces em Go ===\n")

	// Criar formas
	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 10, Height: 5},
		Rectangle{Width: 7, Height: 7},   // Quadrado
		Triangle{A: 3, B: 4, C: 5},
		Triangle{A: 5, B: 5, C: 5},       // Equilátero
		Circle{Radius: 15},
	}

	// Polimorfismo: mesma função, tipos diferentes
	fmt.Println("--- Informações das Formas ---")
	for _, s := range shapes {
		printShapeInfo(s)
	}

	// Área total
	fmt.Printf("\nÁrea total: %.2f\n", totalArea(shapes))

	// Type switch
	fmt.Println("\n--- Classificação ---")
	for _, s := range shapes {
		if d, ok := s.(Describer); ok {
			fmt.Printf("  %s → %s\n", d.Describe(), classifyShape(s))
		}
	}

	// Interface composta
	fmt.Println("\n--- Interface Composta ---")
	printDetailed(Circle{Radius: 3})
	printDetailed(Rectangle{Width: 8, Height: 4})

	// Demonstrar que interface é satisfeita implicitamente
	fmt.Println("\n--- Verificação de Interface ---")
	var s Shape = Circle{Radius: 1} // Circle satisfaz Shape
	fmt.Printf("  %T satisfaz Shape? Sim! Área=%.2f\n", s, s.Area())

	// Interface vazia (any) aceita qualquer tipo
	fmt.Println("\n--- Interface Vazia (any) ---")
	valores := []any{"texto", 42, 3.14, true, Circle{Radius: 2}}
	for _, v := range valores {
		fmt.Printf("  Valor: %-20v Tipo: %T\n", v, v)
	}

	fmt.Println("\n" + strings.Repeat("─", 50))
	fmt.Println("Lição: Em Go, interfaces são satisfeitas IMPLICITAMENTE.")
	fmt.Println("Se o tipo tem os métodos, ele satisfaz a interface.")
	fmt.Println("Não precisa de 'implements' como Java!")
}
