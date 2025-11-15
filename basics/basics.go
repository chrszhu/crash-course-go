package basics

import (
	"errors"
	"fmt"
)

// Run demonstrates basics: vars, functions, error handling, slices, maps.
func Run() {
	// Variables & types
	var a int = 10
	b := 20 // short declaration
	fmt.Printf("a=%d b=%d\n", a, b)

	// Multiple return values and error handling (Go style vs Python exceptions)
	sum, err := AddPositive(a, b)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("sum:", sum)
	}

	// Slices (dynamic arrays)
	s := []int{1, 2, 3}
	s = append(s, 4)
	fmt.Println("slice:", s)

	// Maps (dicts)
	m := map[string]int{"one": 1, "two": 2}
	m["three"] = 3
	fmt.Println("map:", m)
}

// AddPositive returns sum if both are positive, otherwise returns an error.
func AddPositive(x, y int) (int, error) {
	if x < 0 || y < 0 {
		return 0, errors.New("only positive numbers allowed")
	}
	return x + y, nil
}
