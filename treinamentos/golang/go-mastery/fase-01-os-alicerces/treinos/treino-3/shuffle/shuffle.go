package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
)

func shuffler(words []string) []string {
	for i := len(words) - 1; i > 0; i-- {

		sorted, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			log.Fatal(err)
		}

		j := int(sorted.Int64())

		words[i], words[j] = words[j], words[i]
	}

	return words
}

func main() {
	deck := []string{"A", "B", "C", "D", "E"}
	fmt.Println("Valor inicial => ", deck)
	deckShorted := shuffler(deck)
	fmt.Println("Resultado: ", deckShorted)
}
