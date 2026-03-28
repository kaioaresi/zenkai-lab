package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
)

func main() {
	deck := []string{"A", "B", "C", "D", "E"}
	fmt.Println("Valor inicial => ", deck)

	for i := len(deck) - 1; i > 0; i-- {

		sorted, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			log.Fatal(err)
		}

		j := int(sorted.Int64())

		deck[i], deck[j] = deck[j], deck[i]

	}

	fmt.Println("Resultado: ", deck)
}
