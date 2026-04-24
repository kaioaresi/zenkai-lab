// Exercício 1 — Sistema de Pagamentos (Interface + Polimorfismo)
// Objetivo

// Treinar:

// Interface como contrato
// Métodos em structs
// Polimorfismo na prática

// Cenário
// Você precisa modelar um sistema de pagamento que suporte múltiplos métodos:

// Cartão de crédito
// PIX
// Boleto

// Requisitos
// Crie uma interface:
// type Pagamento interface {
//     Pagar(valor float64) string
// }

// Crie 3 structs:

// CartaoCredito
// Pix
// Boleto

// Cada struct deve implementar o método Pagar

// Exemplo esperado de saída:

// Pagamento de R$100 realizado via Cartão de Crédito
// Pagamento de R$200 realizado via PIX
// Crie uma função:

// func ProcessarPagamento(p Pagamento, valor float64)

// Essa função deve ser genérica e aceitar qualquer tipo que implemente a interface.

// Desafio extra (importante)
// Adicione campos nas structs (ex: número do cartão, chave pix)
// Faça validações simples dentro dos métodos
// Retorne erro em vez de string (melhor prática)
// O que você deve perceber
// Interface desacopla implementação
// Você consegue adicionar novos meios de pagamento sem mudar o core

package main

import (
	"fmt"
	"log"
)

type Pagamento interface {
	Pagar(valor float64) error
	GetID() string
}

type CartaoCredito struct {
	ID           string
	Nome         string
	NumeroCartao string
}

type Pix struct {
	ID    string
	Chave string
}
type Boleto struct {
	ID   string
	Nome string
}

func validaValor(valor float64) error {
	if valor <= 0 {
		return fmt.Errorf("Valor invalido %.2f", valor)
	}

	return nil
}

func ValidaID(id string) error {
	if id == "" {
		return fmt.Errorf("ID não informado!")
	}

	return nil
}

func NewCartaoCredito(id string, nome string, numerocartao string) (*CartaoCredito, error) {
	if err := ValidaID(id); err != nil {
		return nil, err
	}

	if len(nome) < 3 {
		return nil, fmt.Errorf("Nome invalido!")
	}

	if len(numerocartao) < 11 {
		return nil, fmt.Errorf("Numero do cartão invalido!")
	}

	return &CartaoCredito{ID: id, Nome: nome, NumeroCartao: numerocartao}, nil
}

func (c *CartaoCredito) Pagar(valor float64) error {
	if err := validaValor(valor); err != nil {
		return err
	}

	return nil
}

func (c *CartaoCredito) GetID() string {
	return c.ID
}

func NewPix(id string, chave string) (*Pix, error) {
	if err := ValidaID(id); err != nil {
		return nil, err
	}
	if len(chave) < 8 {
		return nil, fmt.Errorf("chave pix invalida!")
	}

	return &Pix{ID: id, Chave: chave}, nil
}

func (p *Pix) GetID() string {
	return p.ID
}

func (p *Pix) Pagar(valor float64) error {

	if err := validaValor(valor); err != nil {
		return err
	}

	return nil

}

func NewBoleto(id string, nome string) (*Boleto, error) {
	if err := ValidaID(id); err != nil {
		return nil, err
	}

	if nome == "" {
		return nil, fmt.Errorf("Nome do beneficiario invalido!")
	}

	return &Boleto{ID: id, Nome: nome}, nil
}

func (b *Boleto) GetID() string {
	return b.ID
}

func (b *Boleto) Pagar(valor float64) error {
	if err := validaValor(valor); err != nil {
		return err
	}

	return nil
}

func ProcessarPagamento(p Pagamento, valor float64) error {

	id := p.GetID()
	fmt.Println("Processando pagamento ID:", id)
	if err := p.Pagar(valor); err != nil {
		return fmt.Errorf("falha no processamento do pagamento id=%s: %w", id, err)
	}

	return nil
}

func main() {

	c1, err := NewCartaoCredito("1", "Aresi", "12312312312")
	if err != nil {
		log.Fatalln(err)
	}

	p1, err := NewPix("2", "minha-chave")
	if err != nil {
		log.Fatalln(err)
	}

	b1, err := NewBoleto("3", "Darkin")
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println("Iniciando processamento de pagamentos!")

	err = ProcessarPagamento(c1, 100)
	if err != nil {
		log.Fatalln(err)
	}
	err = ProcessarPagamento(p1, 150)
	if err != nil {
		log.Fatalln(err)
	}
	err = ProcessarPagamento(b1, 200)
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println("Processamento de pagamentos finalizado!")
}
