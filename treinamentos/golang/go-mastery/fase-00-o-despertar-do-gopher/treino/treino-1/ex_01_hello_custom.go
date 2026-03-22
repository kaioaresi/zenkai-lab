// Exercício 01 — Hello Personalizado
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar um programa que:
// 1. Peça o nome do usuário
// 2. Peça a linguagem favorita
// 3. Imprima uma saudação personalizada usando fmt.Printf
// 4. Mostre a data atual (pesquise o package "time")
//
// EXEMPLO DE SAÍDA:
// Digite seu nome: Maria
// Qual sua linguagem favorita? Python
//
// Olá, Maria! 👋
// Você gosta de Python, mas vai amar Go!
// Hoje é: 2026-03-14
//
// DICAS:
// - Use fmt.Scanf ou bufio.Scanner para input
// - Use time.Now() para data atual
// - Use time.Format("2006-01-02") para formatar data
//   (Go usa essa data específica como referência de formato)

package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

func main() {
	todayTime := time.Now().Format("2006-01-02")

	// Opção de resolução 1
	// var userName, linguagem string
	// fmt.Println("Digite o seu nome?")
	// fmt.Scanf("%s", &userName)
	// fmt.Println("Qual linguagem você gosta de programar:")
	// fmt.Scanf("%s", &linguagem)
	// fmt.Println()

	// fmt.Printf("Olá, %s\nVocê gosta de %s, mas vai amar Go!\nHoje é: %v\n", userName, linguagem, todayTime)

	// Opção de resolução 2
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Digite o seu nome?")
	scanner.Scan()
	name := scanner.Text()

	fmt.Println("Qual linguagem você gosta de programar:")
	scanner.Scan()
	lang := scanner.Text()
	fmt.Println()

	fmt.Printf("Olá, %s\nVocê gosta de %s, mas vai amar Go!\nHoje é: %v\n", name, lang, todayTime)

}
