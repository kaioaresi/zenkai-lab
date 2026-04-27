package main

import "fmt"

func Contains[T comparable](slc []T, item T) bool {
	for _, v := range slc {
		if v == item {
			return true
		}
	}
	return false
}

// generics custom
type Number interface {
	~int | ~float64
}

func Soma[T Number](nums []T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

// alternativa
type Value[T ~string | ~bool | ~int] struct {
	val T
}

func NewValue[T ~string | ~bool | ~int](v T) Value[T] {
	return Value[T]{val: v}
}

func main() {
	n := []int{1, 2, 3, 4}
	fmt.Println(Contains(n, 2))

	n2 := []float64{1, 2, 3, 99}
	fmt.Println(Soma(n2))

	fmt.Println(NewValue("deploy"))
	fmt.Println(NewValue[int](42))

}
