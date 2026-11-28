package main

import "fmt"

func demonstrateDefer() {
	fmt.Println("Starting function...")

	defer fmt.Println("First deferred call")
	defer fmt.Println("Second deferred call")
	defer fmt.Println("Third deferred call")

	fmt.Println("Finishing function...")
}

func demonstratePanicRecovery() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered:", r)
		}
	}()

	fmt.Println("About to trigger panic...")

	panic("something went wrong")
}

func main() {
	fmt.Println("====== DEFER DEMONSTRATION ======")
	demonstrateDefer()

	fmt.Println("\n====== PANIC AND RECOVER DEMONSTRATION ======")
	demonstratePanicRecovery()

	fmt.Println("\nProgram continues normally.")
}
