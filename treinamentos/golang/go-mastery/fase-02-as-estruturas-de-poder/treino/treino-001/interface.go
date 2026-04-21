package main

import "fmt"

type Describable interface {
	describe() string
}

type Point struct {
	x int
	y int
}

type Shape interface {
	area() int
	location() Point
}

type Rectangle struct {
	x int
	y int
}

func (r Rectangle) area() int {
	return r.x * r.y
}

func (r Rectangle) location() Point {
	return Point{x: r.x, y: r.y}
}

func printArea(shape Shape) {
	fmt.Println(shape.area())
}

type Square struct {
	side int
}

func (s Square) area() int {
	return s.side * s.side
}

func (s Square) location() Point {
	return Point{x: s.side, y: s.side}
}

func main() {

	var shape1 Shape = Rectangle{5, 2}
	var shape2 Shape = Square{5}

	printArea(shape1)
	printArea(shape2)
}
