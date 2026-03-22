package main

import "fmt"

func main() {
	fmt.Println("=== Tabuada Completa (1 a 10) ===")
	for i := 1; i < 11; i++ {
		for j := 1; j < 11; j++ {
			fmt.Printf("%4d x %2d = %4d |", j, i, i*j)
		}
		fmt.Println()
	}
}
