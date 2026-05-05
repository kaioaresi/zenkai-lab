package main

import "fmt"

func isPalindromo(words []string) {

	for _, w := range words {
		runes := []rune(w)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			if runes[i] == runes[j] {
				fmt.Printf("Word => %s is a palindromo!\n", w)
			}
		}
	}
}

func main() {
	wrds := []string{"arara", "pão", "omo", "pedra"}
	isPalindromo(wrds)
}
