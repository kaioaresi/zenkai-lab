package main

import "fmt"

type Person struct {
	Name string
	Address
	Age int32
}

type Address struct {
	StName string
	Zip    string
	Number int32
}

func main() {

	p1 := Person{Name: "Aresi", Age: 199, Address: Address{"st principal", "123123123", 30}}

	fmt.Println(p1.Address.StName) // embeding
	fmt.Println(p1.StName)         // embeding
}
