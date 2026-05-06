// Exercício 03 — Conta Bancária com Métodos
//
// Objetivo:
//   Implementar uma conta bancária usando structs e métodos.
//   Praticar pointer receivers e tratamento de erros.
//
// Requisitos:
//   - Struct ContaBancaria: titular, saldo, extrato (slice de transações)
//   - Struct Transacao: Tipo, Valor, Saldo, Data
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
//   - Extrato: itere sobre slice de transações formatando cada uma
//   - time.Now() para timestamp das transações
//
// Execute: go run ex_03_conta.go

package main

import (
	"fmt"
	"log"
	"time"
)

// ContaBancaria representa uma conta com histórico
type ContaBancaria struct {
	Titular    string
	saldo      float64 // privado — acesso apenas via métodos
	transacoes []Transacao
}

// Transacao registra uma operação na conta
type Transacao struct {
	Tipo  string
	Valor float64
	Saldo float64
	Data  time.Time
}

func validatePositiveValue(valor float64) error {
	if valor < 0 {
		return fmt.Errorf("Error: não é permitido valores negativos!")
	}

	return nil
}

// NovaConta cria uma conta com depósito inicial
func NovaConta(titular string, saldoInicial float64) (*ContaBancaria, error) {
	// TODO: Criar conta e registrar depósito inicial (se > 0)
	if len(titular) < 3 {
		return nil, fmt.Errorf("Error: titular é obrigatório")
	}

	if err := validatePositiveValue(saldoInicial); err != nil {
		return nil, err
	}

	c := ContaBancaria{Titular: titular, transacoes: []Transacao{}}

	if saldoInicial > 0 {
		c.Depositar(saldoInicial)
	}

	return &c, nil
}

// Depositar adiciona valor à conta
func (c *ContaBancaria) Depositar(valor float64) error {
	// TODO: Validar valor > 0
	// TODO: Adicionar ao saldo
	// TODO: Registrar transação no histórico
	if err := validatePositiveValue(valor); err != nil {
		return err
	}

	c.saldo += valor
	c.registrarTransacao("deposito", valor)

	return nil
}

// Sacar remove valor da conta
func (c *ContaBancaria) Sacar(valor float64) error {
	// TODO: Validar valor > 0
	// TODO: Verificar saldo suficiente
	// TODO: Subtrair do saldo
	// TODO: Registrar transação
	if err := validatePositiveValue(valor); err != nil {
		return err
	}

	if valor > c.saldo {
		return fmt.Errorf("Error: saldo insuficiente!")
	}

	c.saldo -= valor
	c.registrarTransacao("saque", valor)
	return nil
}

// Saldo retorna o saldo atual
func (c *ContaBancaria) Saldo() float64 {
	return c.saldo
}

// Transferir move valor desta conta para outra
func (c *ContaBancaria) Transferir(destino *ContaBancaria, valor float64) error {
	// TODO: Sacar desta conta
	// TODO: Depositar na conta destino
	// TODO: Se depósito falhar, reverter saque (importante!)
	if err := validatePositiveValue(valor); err != nil {
		return err
	}

	if valor > c.saldo {
		return fmt.Errorf("Error: saldo insuficiente!")
	}

	if err := c.Sacar(valor); err != nil {
		return err
	}

	if err := destino.Depositar(valor); err != nil {
		c.Depositar(valor)
		return err
	}

	c.registrarTransacao("transferencia", valor)
	destino.registrarTransacao("transferencia", valor)

	return nil
}

func (c *ContaBancaria) registrarTransacao(tipo string, valor float64) {
	c.transacoes = append(c.transacoes, Transacao{Tipo: tipo, Valor: valor, Saldo: c.saldo, Data: time.Now()})
}

// Extrato imprime o histórico de transações
func (c *ContaBancaria) Extrato() {
	// TODO: Imprimir cabeçalho com titular
	// TODO: Iterar transações formatando:
	//   DATA | TIPO | VALOR | SALDO
	// TODO: Imprimir saldo final
	//   Conta de Alice: R$ 1000.00
	//   Depósito de R$ 500.00 → Saldo: R$ 1500.00
	//   Saque de R$ 200.00 → Saldo: R$ 1300.00
	//   Erro: saldo insuficiente (saldo: R$ 1300.00, saque: R$ 5000.00)
	//   Transferência: Alice → Bob: R$ 300.00

	fmt.Printf("Conta de %s: R$: %.2f\n", c.Titular, c.Saldo())
	for _, t := range c.transacoes {
		fmt.Printf("%s de R$: %.2f -> Saldo: R$: %.2f\n", t.Tipo, t.Valor, t.Saldo)
	}

}

func main() {
	fmt.Println("=== Exercício: Conta Bancária ===")

	alice, err := NovaConta("Alice", 1000)
	if err != nil {
		log.Fatalln(err)
	}

	bob, err := NovaConta("Bob", 0)
	if err != nil {
		log.Fatalln(err)
	}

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

	fmt.Println("--- Extrato Alice ---")
	alice.Extrato()

	fmt.Println("--- Extrato Bob ---")
	bob.Extrato()
}
