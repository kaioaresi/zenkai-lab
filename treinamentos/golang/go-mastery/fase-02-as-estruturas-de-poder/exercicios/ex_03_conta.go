// Exercício 03 — Conta Bancária com Métodos
//
// Objetivo:
//   Implementar uma conta bancária usando structs e métodos.
//   Praticar pointer receivers e tratamento de erros.
//
// Requisitos:
//   - Struct ContaBancaria: titular, saldo, extrato (slice de transações)
//   - Depositar(valor) error — não aceitar valores negativos
//   - Sacar(valor) error — não aceitar saldo insuficiente ou valor negativo
//   - Saldo() float64 — retornar saldo atual
//   - Extrato() — imprimir histórico de transações
//   - Transferir(destino *ContaBancaria, valor) error
//
// Saída esperada:
//   Conta de Alice: R$ 1000.00
//   Depósito de R$ 500.00 → Saldo: R$ 1500.00
//   Saque de R$ 200.00 → Saldo: R$ 1300.00
//   Erro: saldo insuficiente (saldo: R$ 1300.00, saque: R$ 5000.00)
//   Transferência: Alice → Bob: R$ 300.00
//
// Dicas:
//   - Use pointer receiver (*ContaBancaria) para modificar saldo
//   - Struct Transacao: Tipo, Valor, Saldo, Data
//   - Extrato: itere sobre slice de transações formatando cada uma
//   - time.Now() para timestamp das transações
//
// Execute: go run ex_03_conta.go

package main

import (
	"fmt"
	"time"
)

// Transacao registra uma operação na conta
type Transacao struct {
	Tipo  string
	Valor float64
	Saldo float64
	Data  time.Time
}

// ContaBancaria representa uma conta com histórico
type ContaBancaria struct {
	Titular    string
	saldo      float64 // privado — acesso apenas via métodos
	transacoes []Transacao
}

// NovaConta cria uma conta com depósito inicial
func NovaConta(titular string, saldoInicial float64) *ContaBancaria {
	// TODO: Criar conta e registrar depósito inicial (se > 0)
	_ = titular
	_ = saldoInicial
	return &ContaBancaria{}
}

// Depositar adiciona valor à conta
func (c *ContaBancaria) Depositar(valor float64) error {
	// TODO: Validar valor > 0
	// TODO: Adicionar ao saldo
	// TODO: Registrar transação no histórico
	_ = valor
	return fmt.Errorf("não implementado")
}

// Sacar remove valor da conta
func (c *ContaBancaria) Sacar(valor float64) error {
	// TODO: Validar valor > 0
	// TODO: Verificar saldo suficiente
	// TODO: Subtrair do saldo
	// TODO: Registrar transação
	_ = valor
	return fmt.Errorf("não implementado")
}

// Saldo retorna o saldo atual
func (c *ContaBancaria) Saldo() float64 {
	// TODO: Retornar saldo
	return 0
}

// Transferir move valor desta conta para outra
func (c *ContaBancaria) Transferir(destino *ContaBancaria, valor float64) error {
	// TODO: Sacar desta conta
	// TODO: Depositar na conta destino
	// TODO: Se depósito falhar, reverter saque (importante!)
	_ = destino
	_ = valor
	return fmt.Errorf("não implementado")
}

// Extrato imprime o histórico de transações
func (c *ContaBancaria) Extrato() {
	// TODO: Imprimir cabeçalho com titular
	// TODO: Iterar transações formatando:
	//   DATA | TIPO | VALOR | SALDO
	// TODO: Imprimir saldo final
	fmt.Println("  (não implementado)")
}

func main() {
	fmt.Println("=== Exercício: Conta Bancária ===\n")

	alice := NovaConta("Alice", 1000)
	bob := NovaConta("Bob", 500)

	fmt.Printf("  Alice: R$ %.2f\n", alice.Saldo())
	fmt.Printf("  Bob:   R$ %.2f\n\n", bob.Saldo())

	// Operações
	if err := alice.Depositar(500); err != nil {
		fmt.Printf("  Erro depósito: %v\n", err)
	}
	if err := alice.Sacar(200); err != nil {
		fmt.Printf("  Erro saque: %v\n", err)
	}

	// Saque com saldo insuficiente
	if err := alice.Sacar(5000); err != nil {
		fmt.Printf("  Erro esperado: %v\n", err)
	}

	// Transferência
	if err := alice.Transferir(bob, 300); err != nil {
		fmt.Printf("  Erro transferência: %v\n", err)
	}

	fmt.Println("\n--- Extrato Alice ---")
	alice.Extrato()

	fmt.Println("\n--- Extrato Bob ---")
	bob.Extrato()
}
