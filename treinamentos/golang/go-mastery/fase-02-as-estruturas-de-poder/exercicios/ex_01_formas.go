// Exercício 01 — Sistema de Formas Geométricas
//
// Objetivo:
//   Criar um sistema polimórfico com interface Shape.
//   Implementar Circle, Rectangle e Triangle.
//
// Requisitos:
//   - Interface Shape com Area() e Perimeter() float64
//   - Circle: raio
//   - Rectangle: largura e altura
//   - Triangle: 3 lados (usar Heron para área)
//   - Função totalArea que soma áreas de []Shape
//   - Implementar fmt.Stringer para cada tipo
//
// Saída esperada:
//   Círculo(r=5.00): Área=78.54, Perímetro=31.42
//   Retângulo(10.00x5.00): Área=50.00, Perímetro=30.00
//   Triângulo(3.00,4.00,5.00): Área=6.00, Perímetro=12.00
//   Área total: 134.54
//
// Dicas:
//   - math.Pi para pi, math.Sqrt para raiz
//   - Fórmula de Heron: s = (a+b+c)/2; area = sqrt(s*(s-a)*(s-b)*(s-c))
//   - []Shape pode conter qualquer tipo que implemente a interface
//
// Execute: go run ex_01_formas.go

package main

import (
	"fmt"
	"math"
)

// Shape define o contrato para formas geométricas
type Shape interface {
	Area() float64
	Perimeter() float64
}

// ============================================================
// Circle
// ============================================================

type Circle struct {
	Radius float64
}

// TODO: Implementar Area() float64 para Circle
// TODO: Implementar Perimeter() float64 para Circle
// TODO: Implementar String() string para Circle (fmt.Stringer)

// ============================================================
// Rectangle
// ============================================================

type Rectangle struct {
	Width, Height float64
}

// TODO: Implementar Area() float64 para Rectangle
// TODO: Implementar Perimeter() float64 para Rectangle
// TODO: Implementar String() string para Rectangle

// ============================================================
// Triangle
// ============================================================

type Triangle struct {
	A, B, C float64
}

// TODO: Implementar Area() float64 para Triangle (usar Heron)
// TODO: Implementar Perimeter() float64 para Triangle
// TODO: Implementar String() string para Triangle

// ============================================================
// Função polimórfica
// ============================================================

// totalArea calcula a soma de áreas de qualquer coleção de Shapes
func totalArea(shapes []Shape) float64 {
	// TODO: Iterar e somar todas as áreas
	_ = shapes
	return 0
}

func main() {
	fmt.Println("=== Exercício: Formas Geométricas ===\n")

	_ = math.Pi
	_ = math.Sqrt

	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 10, Height: 5},
		Triangle{A: 3, B: 4, C: 5},
		Circle{Radius: 2.5},
		Rectangle{Width: 7, Height: 7},
	}

	for _, s := range shapes {
		fmt.Printf("  %v: Área=%.2f, Perímetro=%.2f\n", s, s.Area(), s.Perimeter())
	}

	fmt.Printf("\n  Área total: %.2f\n", totalArea(shapes))
}
