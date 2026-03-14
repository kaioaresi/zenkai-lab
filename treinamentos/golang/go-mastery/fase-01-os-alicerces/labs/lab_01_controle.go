// Lab 01 — Fluxo de Controle em Go
// Objetivo: Dominar if, switch, for e labels — as estruturas de controle
//
// Execute: go run lab_01_controle.go

package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

func main() {
	fmt.Println("=== Fluxo de Controle em Go ===\n")

	// ============================================================
	// 1. IF/ELSE COM INICIALIZAÇÃO
	// ============================================================
	// Go permite declarar uma variável no escopo do if

	fmt.Println("--- 1. If/Else com Inicialização ---")

	// if clássico
	x := 42
	if x > 0 {
		fmt.Printf("  %d é positivo\n", x)
	} else if x < 0 {
		fmt.Printf("  %d é negativo\n", x)
	} else {
		fmt.Println("  zero")
	}

	// if com inicialização — variável 'n' existe APENAS dentro do if/else
	if n := rand.Intn(100); n > 50 {
		fmt.Printf("  Sorteado %d (> 50)\n", n)
	} else {
		fmt.Printf("  Sorteado %d (<= 50)\n", n)
	}
	// 'n' não existe mais aqui!

	// Padrão Go idiomático: if err != nil
	if _, err := fmt.Println("  Chamada com verificação de erro"); err != nil {
		fmt.Printf("  Erro: %v\n", err)
	}

	// ============================================================
	// 2. SWITCH — Muito mais poderoso que em outras linguagens
	// ============================================================

	fmt.Println("\n--- 2. Switch ---")

	// Switch com expressão (sem fall-through automático!)
	dia := time.Now().Weekday()
	fmt.Printf("  Hoje é: %v → ", dia)
	switch dia {
	case time.Saturday, time.Sunday:
		fmt.Println("Final de semana!")
	case time.Monday:
		fmt.Println("Segunda... força!")
	case time.Friday:
		fmt.Println("Sexta-feira!")
	default:
		fmt.Println("Dia normal de trabalho.")
	}

	// Switch SEM expressão (substitui if/else if extensos)
	hora := time.Now().Hour()
	fmt.Printf("  Hora: %dh → ", hora)
	switch {
	case hora < 6:
		fmt.Println("Madrugada")
	case hora < 12:
		fmt.Println("Manhã")
	case hora < 18:
		fmt.Println("Tarde")
	default:
		fmt.Println("Noite")
	}

	// Type switch — identificar tipo em runtime
	fmt.Println("\n  Type switch:")
	valores := []any{"texto", 42, 3.14, true, nil}
	for _, v := range valores {
		switch t := v.(type) {
		case string:
			fmt.Printf("    string: %q (len=%d)\n", t, len(t))
		case int:
			fmt.Printf("    int: %d\n", t)
		case float64:
			fmt.Printf("    float64: %.2f\n", t)
		case bool:
			fmt.Printf("    bool: %t\n", t)
		case nil:
			fmt.Println("    nil!")
		default:
			fmt.Printf("    tipo desconhecido: %T\n", t)
		}
	}

	// Switch com fallthrough (raramente usado, mas existe)
	fmt.Print("\n  Fallthrough (nota >= 7): ")
	nota := 8
	switch {
	case nota >= 9:
		fmt.Print("Excelente! ")
		fallthrough
	case nota >= 7:
		fmt.Print("Aprovado!")
	case nota >= 5:
		fmt.Print("Recuperação")
	default:
		fmt.Print("Reprovado")
	}
	fmt.Println()

	// ============================================================
	// 3. FOR — A única estrutura de loop em Go
	// ============================================================

	fmt.Println("\n--- 3. For (3 formas) ---")

	// Forma 1: for clássico (init; condition; post)
	fmt.Print("  Clássico: ")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// Forma 2: for como while (apenas condição)
	fmt.Print("  While:    ")
	contador := 0
	for contador < 5 {
		fmt.Printf("%d ", contador)
		contador++
	}
	fmt.Println()

	// Forma 3: for infinito (break para sair)
	fmt.Print("  Infinito: ")
	soma := 0
	for {
		soma++
		if soma > 5 {
			break
		}
		fmt.Printf("%d ", soma)
	}
	fmt.Println()

	// ============================================================
	// 4. FOR RANGE — Iteração idiomática
	// ============================================================

	fmt.Println("\n--- 4. For Range ---")

	// Range sobre slice
	frutas := []string{"maçã", "banana", "laranja"}
	fmt.Println("  Slice:")
	for i, fruta := range frutas {
		fmt.Printf("    [%d] %s\n", i, fruta)
	}

	// Range sobre map (ordem NÃO garantida!)
	capitais := map[string]string{
		"Brasil":    "Brasília",
		"Argentina": "Buenos Aires",
		"Chile":     "Santiago",
	}
	fmt.Println("  Map:")
	for pais, capital := range capitais {
		fmt.Printf("    %s → %s\n", pais, capital)
	}

	// Range sobre string (itera RUNES, não bytes!)
	fmt.Println("  String (runes):")
	for i, r := range "Olá!" {
		fmt.Printf("    [%d] U+%04X '%c'\n", i, r, r)
	}

	// Range ignorando valor (apenas índice)
	fmt.Print("  Apenas índice: ")
	for i := range frutas {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// Range ignorando índice (apenas valor)
	fmt.Print("  Apenas valor:  ")
	for _, fruta := range frutas {
		fmt.Printf("%s ", fruta)
	}
	fmt.Println()

	// ============================================================
	// 5. BREAK, CONTINUE E LABELS
	// ============================================================

	fmt.Println("\n--- 5. Break, Continue e Labels ---")

	// Continue: pula para próxima iteração
	fmt.Print("  Pares (continue): ")
	for i := 0; i < 10; i++ {
		if i%2 != 0 {
			continue // pula ímpares
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// Labels: break/continue com alvo específico
	fmt.Println("  Labels (break outer loop):")
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				fmt.Printf("    [%d,%d] → break outer!\n", i, j)
				break outer // sai do loop EXTERNO
			}
			fmt.Printf("    [%d,%d]\n", i, j)
		}
	}

	// Labels com continue: pula para próxima iteração do loop externo
	fmt.Println("  Labels (continue outer loop):")
restart:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				fmt.Printf("    [%d,%d] → continue outer\n", i, j)
				continue restart // volta ao loop externo
			}
			fmt.Printf("    [%d,%d]\n", i, j)
		}
	}

	// ============================================================
	// 6. PADRÃO: for + select (preview de concorrência)
	// ============================================================

	fmt.Println("\n--- 6. For com Select (preview) ---")
	fmt.Println("  (Este padrão será explorado na fase de concorrência)")
	fmt.Println("  for { select { case msg := <-ch: ... case <-done: return } }")

	fmt.Println("\n" + strings.Repeat("─", 55))
	fmt.Println("Lição: Go tem apenas 'for' para loops — simples e poderoso.")
	fmt.Println("Labels permitem controle preciso em loops aninhados.")
	fmt.Println("Switch sem expressão substitui longas cadeias if/else.")
}
