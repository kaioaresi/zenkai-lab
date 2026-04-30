package main

import "fmt"

// # Exercício: Filtro Genérico (caso real de backend)

// ## Cenário

// Você está construindo um backend e precisa filtrar listas de dados.

// Exemplos comuns:

// * Filtrar usuários ativos
// * Filtrar pods com status `Running`
// * Filtrar logs com erro
// * Filtrar requests acima de X ms

// Esse padrão aparece constantemente em código de produção.

// ---

// ## Objetivo

// Criar uma função genérica chamada:

// ```go
// func Filter[T any](items []T, fn func(T) bool) []T
// ```

// ---

// ## Requisitos

// 1. A função deve:

//    * Receber uma lista de qualquer tipo (`[]T`)
//    * Receber uma função que decide se o item entra ou não
//    * Retornar uma nova lista filtrada

// 2. Não pode usar `interface{}`

// 3. Deve funcionar com qualquer tipo

// ---

// ## Exemplo de uso

// ### Struct de exemplo:

// ```go
// type User struct {
// 	Name   string
// 	Age    int
// 	Active bool
// }
// ```

// ### Uso:

// ```go
// users := []User{
// 	{"Kaio", 30, true},
// 	{"Ana", 22, false},
// 	{"João", 40, true},
// }

// activeUsers := Filter(users, func(u User) bool {
// 	return u.Active
// })

// fmt.Println(activeUsers)
// ```

// ---

// ## Outro exemplo (mesma função, outro tipo)

// ```go
// numbers := []int{1, 2, 3, 4, 5, 6}

// even := Filter(numbers, func(n int) bool {
// 	return n%2 == 0
// })

// fmt.Println(even) // [2 4 6]
// ```

// ---

// ## O que você vai aprender

// * Como declarar `[T any]`
// * Como passar função como argumento
// * Como o tipo é inferido automaticamente
// * Reuso real sem `interface{}`
// * Diferença prática em relação ao modelo antigo

// ---

// ## Erro comum (evitar)

// Se você fizer isso, não está usando generics corretamente:

// ```go
// func Filter(items []interface{}, fn func(interface{}) bool) []interface{}
// ```

// Isso é o modelo antigo.

// ---

// ## Desafio extra

// ### 1. Map

// ```go
// func Map[T any, R any](items []T, fn func(T) R) []R
// ```

// ### 2. Reduce

// ```go
// func Reduce[T any, R any](items []T, initial R, fn func(R, T) R) R
// ```

// ---

// ## Insight

// Esse padrão (`Filter`, `Map`, `Reduce`) é amplamente usado em:

// * Processamento de dados
// * Pipelines
// * Sistemas distribuídos
// * Manipulação de logs e eventos

// ---

// Agora implementa o `Filter` e me manda.
// Vou revisar com foco de produção (legibilidade, performance e nível técnico).

type User struct {
	Name   string
	Age    int
	Active bool
}

func Filter[T any](items []T, fn func(T) bool) []T {
	filtered := []T{}

	for _, v := range items {
		if fn(v) {
			filtered = append(filtered, v)
		}
	}

	return filtered
}

func CheckUserActive(u User) bool {
	return u.Active
}

func main() {
	// Case 1
	users := []User{
		{"Kaio", 30, true},
		{"Ana", 22, false},
		{"João", 40, true},
	}

	activeUsers := Filter(users, func(u User) bool {
		return u.Active
	})

	fmt.Println("Users => ", activeUsers)

	// Case 2
	numbers := []int{1, 2, 3, 4, 5, 6}

	even := Filter(numbers, func(n int) bool {
		return n%2 == 0
	})

	fmt.Println(even) // [2 4 6]
}
