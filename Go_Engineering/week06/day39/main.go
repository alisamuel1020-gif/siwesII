package main

import (
	"fmt"
	"net/http"
	"time"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to Employee Management System!")
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Request Method:", r.Method)
		fmt.Println("Request URL:", r.URL.Path)

		next.ServeHTTP(w, r)
	})
}

func timingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		duration := time.Since(start)

		fmt.Println("Request Processing Time:", duration)
	})
}

func employeesHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Employee Records")
	fmt.Fprintln(w, "EMP001 - Ali Samuel")
	fmt.Fprintln(w, "EMP002 - John Doe")
}

func main() {

	http.Handle("/", timingMiddleware(loggingMiddleware(http.HandlerFunc(homeHandler))))

	http.Handle("/employees", timingMiddleware(loggingMiddleware(http.HandlerFunc(employeesHandler))))

	fmt.Println("Server running at http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
