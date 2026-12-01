package main

import (
	"fmt"
	"time"
)

func main() {
	messages := make(chan string)

	go func() {
		time.Sleep(3 * time.Second)
		messages <- "Salary calculation completed!"
	}()

	select {
	case message := <-messages:
		fmt.Println(message)

	case <-time.After(2 * time.Second):
		fmt.Println("Timeout! Salary calculation took too long.")
	}
}
