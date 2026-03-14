// Exercício 04 — Sistema de Animais com Embedding
//
// Objetivo:
//   Modelar um sistema de animais usando composição (embedding),
//   não herança. Demonstrar o "Go way" de reuso de código.
//
// Requisitos:
//   - BaseAnimal: Nome, Especie, Idade, Peso
//   - Métodos em BaseAnimal: Apresentar(), Envelhecer()
//   - Cachorro: embarca BaseAnimal, adiciona Raca, Latir(), Buscar()
//   - Gato: embarca BaseAnimal, adiciona Indoor, Miar(), Ronronar()
//   - Passaro: embarca BaseAnimal, adiciona Envergadura, Voar(), Cantar()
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

// Animal define o contrato para todos os animais
type Animal interface {
	Apresentar() string
	Som() string
}

// BaseAnimal contém dados comuns a todos os animais
type BaseAnimal struct {
	Nome    string
	Especie string
	Idade   int
	Peso    float64 // kg
}

// Apresentar retorna uma descrição do animal
func (b BaseAnimal) Apresentar() string {
	// TODO: Retornar fmt.Sprintf("%s (%s, %d anos, %.1fkg)", ...)
	return ""
}

// Envelhecer incrementa a idade
func (b *BaseAnimal) Envelhecer() {
	// TODO: Incrementar Idade
}

// ============================================================
// Cachorro
// ============================================================

type Cachorro struct {
	// TODO: Embarcar BaseAnimal
	Raca string
}

// Som implementa Animal
func (c Cachorro) Som() string {
	// TODO: Retornar "Au au!"
	return ""
}

// Buscar é comportamento específico de cachorro
func (c Cachorro) Buscar(objeto string) string {
	// TODO: Retornar fmt.Sprintf("%s buscou %s!", c.Nome, objeto)
	return ""
}

// ============================================================
// Gato
// ============================================================

type Gato struct {
	// TODO: Embarcar BaseAnimal
	Indoor bool
}

// TODO: Implementar Som() para Gato → "Miau!"
// TODO: Implementar Ronronar() → "Prrrrr..."

// ============================================================
// Passaro
// ============================================================

type Passaro struct {
	// TODO: Embarcar BaseAnimal
	Envergadura float64 // cm
}

// TODO: Implementar Som() para Passaro → "Tweet!"
// TODO: Implementar Voar() → "%s está voando com envergadura de %.0fcm"

// ============================================================
// Funções polimórficas
// ============================================================

func listarAnimais(animais []Animal) {
	// TODO: Iterar e imprimir Apresentar() e Som() de cada animal
	_ = animais
}

func main() {
	fmt.Println("=== Exercício: Animais com Embedding ===\n")

	// TODO: Criar instâncias de Cachorro, Gato e Passaro
	// TODO: Adicionar a um slice []Animal
	// TODO: Chamar listarAnimais
	// TODO: Demonstrar métodos específicos (Buscar, Ronronar, Voar)

	fmt.Println("  (implementar animais aqui)")
}
