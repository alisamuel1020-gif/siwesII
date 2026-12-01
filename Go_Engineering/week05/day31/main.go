package main

import (
	"fmt"
	"sync"
)

func printNumber(number int, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Println("Goroutine:", number)
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go printNumber(i, &wg)
	}

	wg.Wait()

	fmt.Println("All goroutines have finished!")
}
