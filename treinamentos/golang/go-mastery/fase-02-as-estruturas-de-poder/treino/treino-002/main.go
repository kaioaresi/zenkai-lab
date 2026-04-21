package main

import "fmt"

type Leitor interface {
	Ler() string
}

type Documento struct{ titulo string }

func (d Documento) Ler() string { return d.titulo }

type File struct{ data string }

func (f File) Ler() string { return f.data }

func main() {

	var l Leitor = Documento{"Runbook"}
	var f File = File{"Info data"}
	fmt.Println(l.Ler())
	fmt.Println(f.Ler())
}
