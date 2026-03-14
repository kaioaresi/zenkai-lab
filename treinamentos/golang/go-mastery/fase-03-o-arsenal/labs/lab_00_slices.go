// Lab 00 — Slices em Profundidade
// Objetivo: Dominar slices — a estrutura de dados mais usada em Go
// Entender make, len, cap, append, cópia, e armadilhas comuns
//
// Execute: go run lab_00_slices.go

package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("=== Slices em Profundidade ===\n")

	// ============================================================
	// 1. CRIANDO SLICES: make, literal, nil
	// ============================================================

	fmt.Println("--- 1. Criando Slices ---")

	// Literal
	frutas := []string{"maçã", "banana", "laranja"}
	fmt.Printf("  Literal:  %v (len=%d, cap=%d)\n", frutas, len(frutas), cap(frutas))

	// make(tipo, length, capacity)
	nums := make([]int, 3, 10)
	fmt.Printf("  make:     %v (len=%d, cap=%d)\n", nums, len(nums), cap(nums))

	// make sem capacity (cap == len)
	nums2 := make([]int, 5)
	fmt.Printf("  make(5):  %v (len=%d, cap=%d)\n", nums2, len(nums2), cap(nums2))

	// nil slice vs empty slice
	var nilSlice []int
	emptySlice := []int{}
	fmt.Printf("  nil:      %v (len=%d, cap=%d, isNil=%t)\n",
		nilSlice, len(nilSlice), cap(nilSlice), nilSlice == nil)
	fmt.Printf("  empty:    %v (len=%d, cap=%d, isNil=%t)\n",
		emptySlice, len(emptySlice), cap(emptySlice), emptySlice == nil)
	// Ambos funcionam com append, range, len — use nil como zero value

	// ============================================================
	// 2. APPEND E REALOCAÇÃO
	// ============================================================

	fmt.Println("\n--- 2. Append e Realocação ---")

	s := make([]int, 0, 4)
	fmt.Printf("  Início:   len=%d, cap=%d, ptr=%p\n", len(s), cap(s), s)

	for i := 1; i <= 8; i++ {
		oldCap := cap(s)
		s = append(s, i)
		if cap(s) != oldCap {
			fmt.Printf("  append(%d): len=%d, cap=%d → REALOCOU! (cap anterior: %d, novo ptr: %p)\n",
				i, len(s), cap(s), oldCap, s)
		} else {
			fmt.Printf("  append(%d): len=%d, cap=%d\n", i, len(s), cap(s))
		}
	}
	// Quando cap é atingido, Go aloca novo array ~2x maior e copia tudo

	// ============================================================
	// 3. SLICE DE SLICE — GOTCHA! Array compartilhado
	// ============================================================

	fmt.Println("\n--- 3. Slice de Slice (GOTCHA!) ---")

	original := []int{1, 2, 3, 4, 5}
	sub := original[1:3] // [2, 3] — COMPARTILHA o array!

	fmt.Printf("  original:  %v\n", original)
	fmt.Printf("  sub[1:3]:  %v (len=%d, cap=%d)\n", sub, len(sub), cap(sub))

	// Modificar sub AFETA original!
	sub[0] = 99
	fmt.Printf("  sub[0]=99\n")
	fmt.Printf("  original:  %v  ← AFETADO!\n", original)
	fmt.Printf("  sub:       %v\n", sub)

	// Append dentro do cap também afeta!
	sub = append(sub, 88)
	fmt.Printf("  append(sub, 88)\n")
	fmt.Printf("  original:  %v  ← original[3] virou 88!\n", original)
	fmt.Printf("  sub:       %v\n", sub)

	// ============================================================
	// 4. COPY — Cópia segura e independente
	// ============================================================

	fmt.Println("\n--- 4. Copy para Cópias Independentes ---")

	src := []int{10, 20, 30, 40, 50}

	// Forma correta de copiar
	dst := make([]int, len(src))
	n := copy(dst, src)
	fmt.Printf("  src: %v\n", src)
	fmt.Printf("  dst: %v (copiou %d elementos)\n", dst, n)

	dst[0] = 999
	fmt.Printf("  dst[0]=999\n")
	fmt.Printf("  src: %v  ← NÃO afetado!\n", src)
	fmt.Printf("  dst: %v\n", dst)

	// Slice seguro de sub-slice (full slice expression)
	orig2 := []int{1, 2, 3, 4, 5}
	safe := orig2[1:3:3] // [low:high:max] — cap limitado a high-low
	fmt.Printf("\n  Full slice expression: orig2[1:3:3]\n")
	fmt.Printf("  safe: %v (len=%d, cap=%d) — cap limitado!\n", safe, len(safe), cap(safe))
	// Agora append em safe NÃO afeta orig2, pois vai realocar

	// ============================================================
	// 5. SLICE TRICKS
	// ============================================================

	fmt.Println("\n--- 5. Slice Tricks ---")

	// Remover elemento no índice i
	data := []int{1, 2, 3, 4, 5}
	i := 2 // remover o 3
	data = append(data[:i], data[i+1:]...)
	fmt.Printf("  Remover idx 2:    %v\n", data) // [1, 2, 4, 5]

	// Inserir elemento no índice i
	data2 := []int{1, 2, 4, 5}
	i = 2
	data2 = append(data2[:i+1], data2[i:]...)
	data2[i] = 3
	fmt.Printf("  Inserir 3 idx 2:  %v\n", data2) // [1, 2, 3, 4, 5]

	// Filtrar in-place (sem alocar novo slice)
	nums3 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	pares := nums3[:0] // reutiliza o array subjacente
	for _, v := range nums3 {
		if v%2 == 0 {
			pares = append(pares, v)
		}
	}
	fmt.Printf("  Filtrar pares:    %v\n", pares)

	// Reverter slice
	rev := []int{1, 2, 3, 4, 5}
	for left, right := 0, len(rev)-1; left < right; left, right = left+1, right-1 {
		rev[left], rev[right] = rev[right], rev[left]
	}
	fmt.Printf("  Reverter:         %v\n", rev)

	// Deduplicate (requer slice ordenado)
	sorted := []int{1, 1, 2, 2, 3, 3, 3, 4, 5, 5}
	j := 0
	for k := 1; k < len(sorted); k++ {
		if sorted[k] != sorted[j] {
			j++
			sorted[j] = sorted[k]
		}
	}
	sorted = sorted[:j+1]
	fmt.Printf("  Deduplicate:      %v\n", sorted)

	// ============================================================
	// 6. SLICES MULTIDIMENSIONAIS
	// ============================================================

	fmt.Println("\n--- 6. Slices Multidimensionais ---")

	// Matriz 3x3
	matrix := make([][]int, 3)
	for row := range matrix {
		matrix[row] = make([]int, 3)
		for col := range matrix[row] {
			matrix[row][col] = row*3 + col + 1
		}
	}
	for _, row := range matrix {
		fmt.Printf("  %v\n", row)
	}

	// ============================================================
	// 7. APPEND VARIÁDICO
	// ============================================================

	fmt.Println("\n--- 7. Append Variádico ---")

	a := []int{1, 2, 3}
	b := []int{4, 5, 6}
	a = append(a, b...) // concatenar slices
	fmt.Printf("  Concatenar: %v\n", a)

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: Slices são referências a arrays subjacentes.")
	fmt.Println("Use copy() ou full slice expression para evitar bugs sutis.")
	fmt.Println("Entenda len vs cap para otimizar alocações com make().")
}
