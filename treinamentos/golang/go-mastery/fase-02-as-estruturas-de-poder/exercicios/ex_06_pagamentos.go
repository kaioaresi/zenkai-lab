// Exercício 06 — Processamento de Pagamentos com Type Switch
//
// Objetivo:
//   Implementar processamento de diferentes tipos de pagamento
//   usando type switch. Cada tipo tem regras diferentes.
//
// Requisitos:
//   - Interface Pagamento com Valor() float64
//   - CartaoCredito: número, titular, parcelas (taxa: 2.5% por parcela > 1)
//   - Pix: chave, desconto de 5% para pagamento à vista
//   - Boleto: código, vencimento, multa de 2% se vencido
//   - processar(p Pagamento) retorna (valorFinal float64, descricao string)
//   - Use type switch para lógica específica por tipo
//
// Saída esperada:
//   CartaoCredito R$ 1000.00 em 3x → R$ 1075.00 (taxa: 7.5%)
//   Pix R$ 500.00 → R$ 475.00 (desconto 5%)
//   Boleto R$ 200.00 (vencido) → R$ 204.00 (multa 2%)
//   Total processado: R$ 1754.00
//
// Dicas:
//   - Type switch: switch p := pagamento.(type) { case CartaoCredito: ... }
//   - CartaoCredito taxa: valor * (1 + 0.025 * float64(parcelas-1))
//   - Pix desconto: valor * 0.95
//   - Boleto multa: verificar se time.Now().After(vencimento)
//
// Execute: go run ex_06_pagamentos.go

package main

import (
	"fmt"
	"time"
)

// Pagamento é a interface comum
type Pagamento interface {
	Valor() float64
}

// ============================================================
// CartaoCredito
// ============================================================

type CartaoCredito struct {
	Numero   string
	Titular  string
	Total    float64
	Parcelas int
}

func (c CartaoCredito) Valor() float64 {
	// TODO: Retornar Total
	return 0
}

// ============================================================
// Pix
// ============================================================

type Pix struct {
	Chave string
	Total float64
}

func (p Pix) Valor() float64 {
	// TODO: Retornar Total
	return 0
}

// ============================================================
// Boleto
// ============================================================

type Boleto struct {
	Codigo     string
	Total      float64
	Vencimento time.Time
}

func (b Boleto) Valor() float64 {
	// TODO: Retornar Total
	return 0
}

// ============================================================
// Processamento
// ============================================================

// processar aplica regras específicas por tipo de pagamento
func processar(p Pagamento) (float64, string) {
	// TODO: Usar type switch para identificar o tipo e aplicar regras:
	//
	// switch v := p.(type) {
	// case CartaoCredito:
	//     // Se parcelas > 1: taxa = 2.5% por parcela extra
	//     // valorFinal = v.Total * (1 + 0.025 * float64(v.Parcelas - 1))
	// case Pix:
	//     // Desconto de 5%
	//     // valorFinal = v.Total * 0.95
	// case Boleto:
	//     // Se vencido (time.Now().After(v.Vencimento)): multa 2%
	//     // valorFinal = v.Total * 1.02
	// default:
	//     // Tipo desconhecido
	// }

	_ = p
	return 0, "não implementado"
}

func main() {
	fmt.Println("=== Exercício: Pagamentos com Type Switch ===\n")

	pagamentos := []Pagamento{
		CartaoCredito{
			Numero:   "****1234",
			Titular:  "João Silva",
			Total:    1000.00,
			Parcelas: 3,
		},
		Pix{
			Chave: "joao@email.com",
			Total: 500.00,
		},
		Boleto{
			Codigo:     "23793.12345 67890.123456 78901.234567 1 12340000020000",
			Total:      200.00,
			Vencimento: time.Now().Add(-48 * time.Hour), // vencido há 2 dias
		},
		Pix{
			Chave: "11999998888",
			Total: 750.00,
		},
		CartaoCredito{
			Numero:   "****5678",
			Titular:  "Maria Santos",
			Total:    300.00,
			Parcelas: 1, // à vista, sem taxa
		},
	}

	totalProcessado := 0.0
	for _, p := range pagamentos {
		valor, desc := processar(p)
		fmt.Printf("  %s → R$ %.2f\n", desc, valor)
		totalProcessado += valor
	}
	fmt.Printf("\n  Total processado: R$ %.2f\n", totalProcessado)
}
