package main

import "fmt"

type Contador struct {
	n int
}

func (c *Contador) Ler() int {
	return c.n
}

func (c *Contador) Incrementar() {
	c.n++
}

func main() {
	c1 := Contador{10}
	c1.Incrementar()
	fmt.Println(c1.Ler())
}
