// Lab 00 — Sistema de Tipos em Go
// Objetivo: Explorar todos os tipos primitivos, zero values, conversões e inferência
//
// Execute: go run lab_00_tipos.go

package main

import (
	"fmt"
	"math"
	"strings"
	"unsafe"
)

func main() {
	fmt.Println("=== Sistema de Tipos em Go ===\n")

	// ============================================================
	// 1. TIPOS PRIMITIVOS E ZERO VALUES
	// ============================================================
	// Em Go, toda variável declarada sem valor recebe seu "zero value"

	fmt.Println("--- 1. Tipos Primitivos e Zero Values ---")

	var inteiro int         // zero value: 0
	var inteiro8 int8       // -128 a 127
	var inteiro16 int16     // -32768 a 32767
	var inteiro32 int32     // -2^31 a 2^31-1
	var inteiro64 int64     // -2^63 a 2^63-1
	var uinteiro uint       // 0 a 2^64-1 (em 64-bit)
	var flutuante32 float32 // zero value: 0.0
	var flutuante64 float64 // zero value: 0.0
	var texto string        // zero value: "" (string vazia)
	var booleano bool       // zero value: false
	var octeto byte         // alias para uint8
	var caractere rune      // alias para int32, representa um code point Unicode

	fmt.Printf("  int:     %d (tamanho: %d bytes)\n", inteiro, unsafe.Sizeof(inteiro))
	fmt.Printf("  int8:    %d (tamanho: %d bytes)\n", inteiro8, unsafe.Sizeof(inteiro8))
	fmt.Printf("  int16:   %d (tamanho: %d bytes)\n", inteiro16, unsafe.Sizeof(inteiro16))
	fmt.Printf("  int32:   %d (tamanho: %d bytes)\n", inteiro32, unsafe.Sizeof(inteiro32))
	fmt.Printf("  int64:   %d (tamanho: %d bytes)\n", inteiro64, unsafe.Sizeof(inteiro64))
	fmt.Printf("  uint:    %d (tamanho: %d bytes)\n", uinteiro, unsafe.Sizeof(uinteiro))
	fmt.Printf("  float32: %f (tamanho: %d bytes)\n", flutuante32, unsafe.Sizeof(flutuante32))
	fmt.Printf("  float64: %f (tamanho: %d bytes)\n", flutuante64, unsafe.Sizeof(flutuante64))
	fmt.Printf("  string:  %q (tamanho: %d bytes)\n", texto, unsafe.Sizeof(texto))
	fmt.Printf("  bool:    %t (tamanho: %d bytes)\n", booleano, unsafe.Sizeof(booleano))
	fmt.Printf("  byte:    %d (tamanho: %d bytes)\n", octeto, unsafe.Sizeof(octeto))
	fmt.Printf("  rune:    %d (tamanho: %d bytes)\n", caractere, unsafe.Sizeof(caractere))

	// ============================================================
	// 2. INFERÊNCIA DE TIPOS COM :=
	// ============================================================
	// O operador := declara e atribui, inferindo o tipo automaticamente

	fmt.Println("\n--- 2. Inferência de Tipos com := ---")

	idade := 30              // int
	altura := 1.75           // float64 (Go usa float64 por padrão)
	nome := "Gopher"         // string
	ativo := true            // bool
	letra := 'A'             // rune (int32) — aspas simples = rune!
	complexo := 3 + 4i       // complex128

	fmt.Printf("  idade    = %v (tipo: %T)\n", idade, idade)
	fmt.Printf("  altura   = %v (tipo: %T)\n", altura, altura)
	fmt.Printf("  nome     = %v (tipo: %T)\n", nome, nome)
	fmt.Printf("  ativo    = %v (tipo: %T)\n", ativo, ativo)
	fmt.Printf("  letra    = %v (tipo: %T, como char: %c)\n", letra, letra, letra)
	fmt.Printf("  complexo = %v (tipo: %T)\n", complexo, complexo)

	// ============================================================
	// 3. CONVERSÕES EXPLÍCITAS
	// ============================================================
	// Go NÃO faz conversão implícita. Toda conversão deve ser explícita.

	fmt.Println("\n--- 3. Conversões Explícitas ---")

	var x int = 42
	var y float64 = float64(x) // int → float64
	var z int = int(y)         // float64 → int (trunca!)

	fmt.Printf("  int → float64: %d → %f\n", x, y)
	fmt.Printf("  float64 → int: %f → %d (trunca!)\n", 3.99, int(3.99))
	fmt.Printf("  reconvertido:  %f → %d\n", y, z)

	// Cuidado com overflow em conversões!
	var grande int64 = 1000
	var pequeno int8 = int8(grande) // overflow silencioso!
	fmt.Printf("  int64 → int8:  %d → %d (overflow!)\n", grande, pequeno)

	// string ↔ []byte ↔ []rune
	s := "Go é legal"
	bytesSlice := []byte(s)   // string → []byte (UTF-8 bytes)
	runesSlice := []rune(s)   // string → []rune (Unicode code points)
	voltou := string(bytesSlice) // []byte → string

	fmt.Printf("  string:  %q\n", s)
	fmt.Printf("  []byte:  %v (len=%d)\n", bytesSlice, len(bytesSlice))
	fmt.Printf("  []rune:  %v (len=%d)\n", runesSlice, len(runesSlice))
	fmt.Printf("  voltou:  %q\n", voltou)

	// int → string (code point, NÃO número como texto!)
	fmt.Printf("  string(65) = %q (code point, não \"65\"!)\n", string(rune(65)))
	fmt.Printf("  Use fmt.Sprintf para número → texto: %q\n", fmt.Sprintf("%d", 65))

	// ============================================================
	// 4. RUNE vs BYTE — A diferença crucial para strings
	// ============================================================

	fmt.Println("\n--- 4. Rune vs Byte: Iterando \"Olá, 世界\" ---")

	mensagem := "Olá, 世界"

	// Iterando por BYTES (pode quebrar caracteres multi-byte)
	fmt.Printf("\n  Por bytes (len=%d):\n", len(mensagem))
	for i := 0; i < len(mensagem); i++ {
		fmt.Printf("    [%2d] byte=0x%02x (%3d)", i, mensagem[i], mensagem[i])
		if mensagem[i] < 128 {
			fmt.Printf(" → '%c'", mensagem[i])
		} else {
			fmt.Printf(" → (parte de multi-byte)")
		}
		fmt.Println()
	}

	// Iterando por RUNES (for range faz isso automaticamente!)
	fmt.Printf("\n  Por runes (rune count=%d):\n", len([]rune(mensagem)))
	for i, r := range mensagem {
		fmt.Printf("    [%2d] rune=U+%04X (%d) → '%c' (ocupa %d byte(s))\n",
			i, r, r, r, len(string(r)))
	}

	// ============================================================
	// 5. CONSTANTES E iota
	// ============================================================

	fmt.Println("\n--- 5. Constantes e iota ---")

	// Constantes podem ser "untyped" — mais flexíveis
	const pi = 3.14159265358979323846 // untyped, precisão total
	const e float64 = math.E          // typed

	fmt.Printf("  pi (untyped const):  %.20f\n", pi)
	fmt.Printf("  e  (typed float64):  %.20f\n", e)

	// iota — enumerador automático
	const (
		Domingo = iota // 0
		Segunda        // 1
		Terca          // 2
		Quarta         // 3
		Quinta         // 4
		Sexta          // 5
		Sabado         // 6
	)
	fmt.Printf("  Dias: Dom=%d, Seg=%d, ... Sab=%d\n", Domingo, Segunda, Sabado)

	// iota com expressão: flags em bits
	const (
		Read    = 1 << iota // 1
		Write               // 2
		Execute             // 4
	)
	perms := Read | Write
	fmt.Printf("  Permissões: R=%d W=%d X=%d | RW=%d (binário: %08b)\n",
		Read, Write, Execute, perms, perms)

	fmt.Println("\n" + strings.Repeat("─", 55))
	fmt.Println("Lição: Go é fortemente tipado. Conversões são SEMPRE explícitas.")
	fmt.Println("Use rune (for range) para Unicode correto, byte para dados brutos.")
}
