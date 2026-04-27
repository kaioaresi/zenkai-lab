package main

import (
	"fmt"
)

func guessType(value any) string {
	if s, ok := value.(string); ok {
		return "string: " + s
	}

	switch x := value.(type) {
	case int:
		return fmt.Sprintf("int: %d", x)
	default:
		return fmt.Sprintf("tipo: %T", x)
	}

}

func main() {

	fmt.Println(guessType(123.2))
}
