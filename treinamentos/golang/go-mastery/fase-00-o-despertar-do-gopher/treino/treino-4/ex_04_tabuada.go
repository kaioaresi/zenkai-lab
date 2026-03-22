// Exercício 04 — Tabuada Formatada
// Dificuldade: Médio
//
// OBJETIVO:
// Criar um programa que:
// 1. Peça um número ao usuário
// 2. Exiba a tabuada de 1 a 10 com formatação alinhada
// 3. Use Printf com largura fixa para alinhar as colunas
//
// EXEMPLO DE SAÍDA:
// === Tabuada do 7 ===
//    7 x  1 =   7
//    7 x  2 =  14
//    7 x  3 =  21
//    7 x  4 =  28
//    7 x  5 =  35
//    7 x  6 =  42
//    7 x  7 =  49
//    7 x  8 =  56
//    7 x  9 =  63
//    7 x 10 =  70
//
// BÔNUS: Exibir tabuada de TODOS os números de 1 a 10 lado a lado
//
// DICAS:
// - Use %4d para alinhar números à direita com 4 espaços
// - Use um loop for (adiante de Fase 01, mas tente!)

// package main

// import "fmt"

// func main() {
// 	var n int
// 	fmt.Println("Digite um numero:")
// 	fmt.Scan(&n)

// 	fmt.Printf("=== Tabuada do %d ===\n", n)

// 	for i := 1; i < 11; i++ {
// 		fmt.Printf("%4d x %2d = %4d\n", n, i, n*i)
// 	}
// }
