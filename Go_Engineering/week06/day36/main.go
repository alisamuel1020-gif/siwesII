package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func processTask(ctx context.Context, taskName string, wg *sync.WaitGroup) {
	defer wg.Done()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println(taskName, "cancelled successfully.")
			return

		case <-ticker.C:
			fmt.Println(taskName, "is processing...")
		}
	}
}

func main() {
	fmt.Println("===== EMPLOYEE TASK MANAGER =====")

	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup

	wg.Add(3)

	go processTask(ctx, "Salary Calculation", &wg)
	go processTask(ctx, "Employee Record Retrieval", &wg)
	go processTask(ctx, "Bonus Calculation", &wg)

	time.Sleep(4 * time.Second)

	fmt.Println("\nCancelling all employee tasks...")

	cancel()

	wg.Wait()

	fmt.Println("All employee tasks completed successfully.")
}
