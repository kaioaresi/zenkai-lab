// Exercício 04 — Sistema de Animais com Embedding
//
// Objetivo:
//   Modelar um sistema de animais usando composição (embedding),
//   não herança. Demonstrar o "Go way" de reuso de código.
//
// Requisitos:
//   - BaseAnimal: Nome, Especie, Idade, Peso
//   - Métodos em BaseAnimal: Apresentar(), Envelhecer()
//   	- Cachorro: embarca BaseAnimal, adiciona Raca, Latir(), Buscar()
//   	- Gato: embarca BaseAnimal, adiciona Indoor, Miar(), Ronronar()
//   	- Passaro: embarca BaseAnimal, adiciona Envergadura, Voar(), Cantar()
//   - Interface Animal com Apresentar() string e Som() string
//   - Função listarAnimais que aceita []Animal
//
// Saída esperada:
//   Rex (Cachorro/Labrador, 3 anos): Au au!
//   Mimi (Gato, 5 anos): Miau!
//   Blu (Papagaio, 2 anos): Tweet! (envergadura: 30cm)
//
// Dicas:
//   - Embedding promove campos E métodos do BaseAnimal
//   - Cada tipo específico implementa Som() diferente
//   - Apresentar() pode ser promovido do BaseAnimal
//   - Use composição: "tem um" BaseAnimal, não "é um" BaseAnimal
//
// Execute: go run ex_04_animais.go

package main

import "fmt"

// BaseAnimal contém dados comuns a todos os animais
type BaseAnimal struct {
	Nome    string
	Especie string
	Idade   int
	Peso    float64 // kg
}

// Animal define o contrato para todos os animais
type Animal interface {
	Apresentar() string
	Som() string
}

// Apresentar retorna uma descrição do animal
func (b BaseAnimal) Apresentar() string {
	// TODO: Retornar fmt.Sprintf("%s (%s, %d anos, %.1fkg)", ...)
	return fmt.Sprintf("%s (%s, %d anos, %.1fkg)", b.Nome, b.Especie, b.Idade, b.Peso)
}

// Envelhecer incrementa a idade
func (b *BaseAnimal) Envelhecer() {
	// TODO: Incrementar Idade
	b.Idade++
}

// ============================================================
// Cachorro
// ============================================================

type Cachorro struct {
	// TODO: Embarcar BaseAnimal
	BaseAnimal
	Raca string
}

// Som implementa Animal
func (c Cachorro) Som() string {
	// TODO: Retornar "Au au!"
	return "Au au!"
}

// Buscar é comportamento específico de cachorro
func (c Cachorro) Buscar(objeto string) string {
	// TODO: Retornar fmt.Sprintf("%s buscou %s!", c.Nome, objeto)
	return fmt.Sprintf("%s buscou %s!", c.Nome, objeto)
}

// ============================================================
// Gato
// ============================================================

type Gato struct {
	// TODO: Embarcar BaseAnimal
	BaseAnimal
	Indoor bool
}

// TODO: Implementar Som() para Gato → "Miau!"
func (g Gato) Som() string {
	return "Miau!"
}

// TODO: Implementar Ronronar() → "Prrrrr..."
func (g Gato) Ronronar() string {
	return "Prrrrr..."
}

// ============================================================
// Passaro
// ============================================================

type Passaro struct {
	// TODO: Embarcar BaseAnimal
	BaseAnimal
	Envergadura float64 // cm
}

// TODO: Implementar Som() para Passaro → "Tweet!"
func (p Passaro) Som() string {
	return "Tweet!"
}

// TODO: Implementar Voar() → "%s está voando com envergadura de %.0fcm"
func (p Passaro) Voar() string {
	return fmt.Sprintf("%s está voando com envergadura de %.0fcm", p.Nome, p.Envergadura)
}

func (p Passaro) Cantar() string {
	return fmt.Sprintf("Fiu fiu!")
}

// ============================================================
// Funções polimórficas
// ============================================================

func listarAnimais(animais []Animal) {
	// TODO: Iterar e imprimir Apresentar() e Som() de cada animal
	for _, a := range animais {
		fmt.Printf("%s: %s\n", a.Apresentar(), a.Som())
	}
}

func main() {
	fmt.Println("=== Exercício: Animais com Embedding ===")

	// TODO: Criar instâncias de Cachorro, Gato e Passaro
	c := Cachorro{Raca: "mastin", BaseAnimal: BaseAnimal{Nome: "Rex", Especie: "Cachorro", Idade: 3, Peso: 70}}
	g := Gato{Indoor: true, BaseAnimal: BaseAnimal{Nome: "Pidiotti", Especie: "Siames", Idade: 1, Peso: 0.3}}
	p := Passaro{Envergadura: 2.0, BaseAnimal: BaseAnimal{Nome: "Roak", Especie: "Corvo", Idade: 2, Peso: 5}}

	// TODO: Adicionar a um slice []Animal
	zoo := []Animal{c, g, p}

	// TODO: Chamar listarAnimais
	listarAnimais(zoo)

	fmt.Println()

	// TODO: Demonstrar métodos específicos (Buscar, Ronronar, Voar)
	fmt.Println(c, c.Apresentar(), c.Buscar("bola"), c.Som())
	fmt.Println(g, g.Apresentar(), g.Ronronar(), g.Som())
	fmt.Println(p, p.Apresentar(), p.Voar(), p.Som(), p.Cantar())

}
