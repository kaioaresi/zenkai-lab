// Lab 01 — Métodos em Go
// Objetivo: Entender value vs pointer receivers, method sets e promoção
//
// Execute: go run lab_01_metodos.go

package main

import (
	"fmt"
	"math"
	"strings"
)

// ============================================================
// 1. VALUE RECEIVER vs POINTER RECEIVER
// ============================================================

// Circulo demonstra as diferenças entre receivers
type Circulo struct {
	Raio float64
}

// Area usa VALUE receiver — não modifica o original
// Recebe uma CÓPIA do struct
func (c Circulo) Area() float64 {
	return math.Pi * c.Raio * c.Raio
}

// Perimetro — value receiver (apenas leitura)
func (c Circulo) Perimetro() float64 {
	return 2 * math.Pi * c.Raio
}

// String — value receiver (implementa fmt.Stringer)
func (c Circulo) String() string {
	return fmt.Sprintf("Circulo(r=%.2f)", c.Raio)
}

// Escalar usa POINTER receiver — modifica o original
// Recebe um PONTEIRO para o struct
func (c *Circulo) Escalar(fator float64) {
	c.Raio *= fator // modifica o Circulo original!
}

// SetRaio — pointer receiver (modifica)
func (c *Circulo) SetRaio(r float64) {
	c.Raio = r
}

// ============================================================
// 2. QUANDO USAR CADA UM
// ============================================================

// Configuracao é um struct grande — sempre use pointer receiver
type Configuracao struct {
	Host            string
	Porta           int
	MaxConexoes     int
	TimeoutSegundos int
	TLS             bool
	CertPath        string
	KeyPath         string
	LogLevel        string
	DatabaseURL     string
	CacheSize       int
}

// Validar — pointer receiver (struct grande, evita cópia)
func (c *Configuracao) Validar() error {
	if c.Host == "" {
		return fmt.Errorf("host não pode ser vazio")
	}
	if c.Porta <= 0 || c.Porta > 65535 {
		return fmt.Errorf("porta inválida: %d", c.Porta)
	}
	return nil
}

// Endereco — pointer receiver (consistência com Validar)
// Regra: se um método precisa ser pointer, faça TODOS pointer
func (c *Configuracao) Endereco() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Porta)
}

// ============================================================
// 3. METHOD SETS E INTERFACE SATISFACTION
// ============================================================

// Forma é uma interface simples
type Forma interface {
	Area() float64
	Perimetro() float64
}

// Redimensionavel requer pointer receiver (modifica)
type Redimensionavel interface {
	Escalar(fator float64)
}

// FormaRedimensionavel combina ambas
type FormaRedimensionavel interface {
	Forma
	Redimensionavel
}

// ============================================================
// 4. EMBEDDING E PROMOÇÃO DE MÉTODOS
// ============================================================

// Cor adiciona cor a qualquer forma
type Cor struct {
	R, G, B uint8
}

func (c Cor) Hex() string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func (c Cor) String() string {
	return c.Hex()
}

// CirculoColorido embarca Circulo e Cor
type CirculoColorido struct {
	Circulo     // métodos de Circulo são promovidos
	Cor         // métodos de Cor são promovidos
	Borda float64
}

// String override — quando embedded types têm mesmo método,
// o tipo externo deve resolver a ambiguidade
func (cc CirculoColorido) String() string {
	return fmt.Sprintf("CirculoColorido(r=%.2f, cor=%s, borda=%.1f)",
		cc.Raio, cc.Cor.Hex(), cc.Borda)
}

// ============================================================
// 5. MÉTODOS EM TIPOS DEFINIDOS (não-struct)
// ============================================================

// Celsius é um tipo baseado em float64
type Celsius float64

func (c Celsius) String() string {
	return fmt.Sprintf("%.1f°C", float64(c))
}

func (c Celsius) ParaFahrenheit() Fahrenheit {
	return Fahrenheit(float64(c)*9/5 + 32)
}

type Fahrenheit float64

func (f Fahrenheit) String() string {
	return fmt.Sprintf("%.1f°F", float64(f))
}

func (f Fahrenheit) ParaCelsius() Celsius {
	return Celsius((float64(f) - 32) * 5 / 9)
}

// StringSlice é um tipo baseado em slice — pode ter métodos!
type StringSlice []string

func (ss StringSlice) Contem(s string) bool {
	for _, item := range ss {
		if item == s {
			return true
		}
	}
	return false
}

func (ss StringSlice) Juntar(sep string) string {
	return strings.Join(ss, sep)
}

func main() {
	fmt.Println("=== Métodos em Go ===\n")

	// ============================================================
	// 1. Value vs Pointer Receiver
	// ============================================================
	fmt.Println("--- 1. Value vs Pointer Receiver ---")

	c := Circulo{Raio: 5}
	fmt.Printf("  Antes: %s, Área=%.2f\n", c, c.Area())

	// Pointer receiver: modifica o original
	c.Escalar(2) // Go converte automaticamente c → &c para pointer receiver
	fmt.Printf("  Depois de Escalar(2): %s, Área=%.2f\n", c, c.Area())

	// Value receiver: trabalha com cópia
	c2 := c // c2 é uma cópia
	c2.SetRaio(1)
	fmt.Printf("  c  (original): %s\n", c)   // não afetado
	fmt.Printf("  c2 (cópia):    %s\n", c2)  // modificado

	// Demonstrar que pointer receiver precisa de endereçável
	// Circulo{Raio: 3}.Escalar(2) // ERRO: não pode tomar endereço de literal
	ptr := &Circulo{Raio: 3}
	ptr.Escalar(2)
	fmt.Printf("  Via ponteiro: %s\n", ptr)

	// ============================================================
	// 2. Struct grande — consistência de pointer receivers
	// ============================================================
	fmt.Println("\n--- 2. Struct Grande (Pointer Receivers) ---")

	cfg := &Configuracao{
		Host:            "api.example.com",
		Porta:           443,
		MaxConexoes:     100,
		TimeoutSegundos: 30,
		TLS:             true,
		LogLevel:        "info",
	}
	if err := cfg.Validar(); err != nil {
		fmt.Printf("  Erro: %v\n", err)
	} else {
		fmt.Printf("  Válido: %s\n", cfg.Endereco())
	}

	// ============================================================
	// 3. Method Sets e Interfaces
	// ============================================================
	fmt.Println("\n--- 3. Method Sets e Interfaces ---")

	// Valor: method set inclui APENAS value receivers
	// Ponteiro: method set inclui value E pointer receivers

	circ := Circulo{Raio: 7}

	// Circulo (valor) satisfaz Forma (value receivers apenas)
	var f Forma = circ
	fmt.Printf("  Forma (valor): Área=%.2f\n", f.Area())

	// Circulo (valor) NÃO satisfaz Redimensionavel (precisa pointer receiver)
	// var r Redimensionavel = circ // ERRO de compilação!

	// *Circulo (ponteiro) satisfaz AMBAS as interfaces
	var fr FormaRedimensionavel = &circ
	fmt.Printf("  FormaRedimensionavel (ptr): Área=%.2f\n", fr.Area())
	fr.Escalar(0.5)
	fmt.Printf("  Após Escalar(0.5): Área=%.2f\n", fr.Area())

	fmt.Println("\n  Regra:")
	fmt.Println("    Valor  → só value receivers")
	fmt.Println("    *Valor → value + pointer receivers")

	// ============================================================
	// 4. Embedding e promoção de métodos
	// ============================================================
	fmt.Println("\n--- 4. Embedding e Promoção ---")

	cc := CirculoColorido{
		Circulo: Circulo{Raio: 10},
		Cor:     Cor{R: 255, G: 100, B: 50},
		Borda:   2.5,
	}

	// Métodos promovidos de Circulo
	fmt.Printf("  cc.Area() = %.2f (de Circulo)\n", cc.Area())
	fmt.Printf("  cc.Perimetro() = %.2f (de Circulo)\n", cc.Perimetro())

	// Métodos promovidos de Cor
	fmt.Printf("  cc.Hex() = %s (de Cor)\n", cc.Hex())

	// String do CirculoColorido (override)
	fmt.Printf("  cc.String() = %s (override)\n", cc)

	// Acesso explícito quando ambiguidade
	fmt.Printf("  cc.Circulo.String() = %s\n", cc.Circulo.String())
	fmt.Printf("  cc.Cor.String() = %s\n", cc.Cor.String())

	// CirculoColorido satisfaz Forma via promoção!
	var forma Forma = cc
	fmt.Printf("  Como Forma: Área=%.2f\n", forma.Area())

	// ============================================================
	// 5. Métodos em tipos não-struct
	// ============================================================
	fmt.Println("\n--- 5. Métodos em Tipos Customizados ---")

	temp := Celsius(100)
	fmt.Printf("  %s = %s\n", temp, temp.ParaFahrenheit())

	tempF := Fahrenheit(72)
	fmt.Printf("  %s = %s\n", tempF, tempF.ParaCelsius())

	linguagens := StringSlice{"Go", "Rust", "Python", "TypeScript"}
	fmt.Printf("  Contém Go? %t\n", linguagens.Contem("Go"))
	fmt.Printf("  Contém Java? %t\n", linguagens.Contem("Java"))
	fmt.Printf("  Juntas: %s\n", linguagens.Juntar(", "))

	fmt.Println("\n" + strings.Repeat("─", 55))
	fmt.Println("Lição: Value receiver = leitura. Pointer receiver = escrita.")
	fmt.Println("Se UM método precisa ser pointer, faça TODOS pointer (consistência).")
	fmt.Println("Valor satisfaz value receivers. Ponteiro satisfaz AMBOS.")
}
