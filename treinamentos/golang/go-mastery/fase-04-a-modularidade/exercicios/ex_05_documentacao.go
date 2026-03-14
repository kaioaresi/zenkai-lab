// Exercicio 05 — Documentação com Godoc
// Objetivo: Documentar um pacote completo seguindo convenções godoc,
// incluindo funções Example testáveis
//
// Execute: go run ex_05_documentacao.go
//
// Requisitos:
//   1. Criar um pacote "stringutil" documentado (simulado neste arquivo):
//      - Package doc comment (começa com "Package stringutil...")
//      - Reverse(s string) string   — inverte string (Unicode-safe)
//      - Truncate(s string, max int) string — trunca com "..."
//      - WordCount(s string) int     — conta palavras
//      - IsPalindrome(s string) bool — verifica palíndromo
//      - CamelToSnake(s string) string — converte camelCase para snake_case
//
//   2. Cada função deve ter:
//      - Comentário godoc começando com o nome da função
//      - Descrição do comportamento e edge cases
//      - Exemplo de uso no comentário
//
//   3. Criar funções Example* (em formato de _test.go):
//      - ExampleReverse()
//      - ExampleTruncate()
//      - ExampleIsPalindrome()
//      - Com comentário // Output: para verificação automática
//
//   4. Mostrar como a documentação seria visualizada
//
// Saida esperada:
//   === StringUtil (documentado) ===
//   Reverse("Hello"):      "olleH"
//   Reverse("Go é top"):   "pot é oG"
//   Truncate("abcdef", 4): "a..."
//   WordCount("Go é go"):  3
//   IsPalindrome("arara"): true
//   CamelToSnake("myVar"): "my_var"
//
// Dicas:
//   - []rune(s) para reverse Unicode-safe
//   - strings.Fields para word count
//   - strings.EqualFold para palindrome case-insensitive
//   - unicode.IsUpper para detectar CamelCase
//   - Em projeto real: stringutil/stringutil.go + stringutil/stringutil_test.go

package main

import "fmt"

// TODO: Documentar e implementar Reverse
// Reverse retorna a string s com caracteres em ordem inversa.
// É seguro para Unicode (usa runes, não bytes).
//
// Exemplo:
//
//	Reverse("Hello") // retorna "olleH"
//	Reverse("Go é")  // retorna "é oG"
// func Reverse(s string) string { ... }

// TODO: Documentar e implementar Truncate
// TODO: Documentar e implementar WordCount
// TODO: Documentar e implementar IsPalindrome
// TODO: Documentar e implementar CamelToSnake

// TODO: Criar funções Example* (formato _test.go):
//
// func ExampleReverse() {
//     fmt.Println(Reverse("Hello"))
//     // Output: olleH
// }
//
// func ExampleTruncate() {
//     fmt.Println(Truncate("Hello, World!", 8))
//     // Output: Hello...
// }

func main() {
	fmt.Println("=== StringUtil (documentado) ===\n")

	// TODO: Testar todas as funções
	// TODO: Mostrar que os Example* funcionariam como testes

	fmt.Println("Implementar e documentar as funções stringutil!")
	fmt.Println("Depois, execute: go doc -all")
}
