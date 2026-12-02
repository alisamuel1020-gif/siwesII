package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	fmt.Println("===== EMPLOYEE HTTP REQUEST MANAGER =====")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	url := "https://jsonplaceholder.typicode.com/users/1"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		fmt.Println("Request creation failed:", err)
		return
	}

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			fmt.Println("Request timed out:", ctx.Err())
		} else if ctx.Err() == context.Canceled {
			fmt.Println("Request was cancelled:", ctx.Err())
		} else {
			fmt.Println("HTTP request failed:", err)
		}
		return
	}

	defer resp.Body.Close()

	fmt.Println("HTTP request completed!")
	fmt.Println("Status:", resp.Status)

	if resp.StatusCode != http.StatusOK {
		fmt.Println("Unexpected HTTP status code:", resp.StatusCode)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Failed to read response:", err)
		return
	}

	fmt.Println("\nEmployee Information:")
	fmt.Println(string(body))
}
