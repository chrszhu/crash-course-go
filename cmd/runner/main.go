package main

import (
	"fmt"
	"github.com/example/crash-course-go/basics"
	"github.com/example/crash-course-go/structs"
	"github.com/example/crash-course-go/concurrency"
)

func main() {
	fmt.Println("--- Basics ---")
	basics.Run()

	fmt.Println("\n--- Structs ---")
	structs.Run()

	fmt.Println("\n--- Concurrency ---")
	concurrency.Run()
}
