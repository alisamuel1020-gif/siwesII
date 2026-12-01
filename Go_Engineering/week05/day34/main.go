package main

import (
	"fmt"
	"sync"
)

var balance int = 1000

var mutex sync.Mutex

func main() {
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()

		mutex.Lock()
		defer mutex.Unlock()

		balance += 500
	}()

	go func() {
		defer wg.Done()

		mutex.Lock()
		defer mutex.Unlock()

		balance += 300
	}()

	wg.Wait()

	fmt.Println("Final Balance:", balance)
}
