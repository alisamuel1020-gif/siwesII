package main

import (
	"fmt"
	"sync"
	"time"
)

func calculateSalary(wg *sync.WaitGroup, results chan<- string) {
	defer wg.Done()

	time.Sleep(2 * time.Second)

	sendResult(results, "Annual salary calculation completed.")
}

func retrieveEmployee(wg *sync.WaitGroup, results chan<- string) {
	defer wg.Done()

	time.Sleep(1 * time.Second)

	sendResult(results, "Employee information retrieved.")
}

func calculateBonus(wg *sync.WaitGroup, results chan<- string) {
	defer wg.Done()

	time.Sleep(3 * time.Second)

	sendResult(results, "Employee bonus calculation completed.")
}

func sendResult(results chan<- string, message string) {
	results <- message
}

func main() {
	fmt.Println("===== CONCURRENT TASK PROCESSOR =====")

	var wg sync.WaitGroup

	results := make(chan string)

	wg.Add(3)

	go calculateSalary(&wg, results)
	go retrieveEmployee(&wg, results)
	go calculateBonus(&wg, results)

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Println(result)
	}

	fmt.Println("All tasks completed.")
}
