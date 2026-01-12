package main

import (
	"fmt"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Handler running")
	fmt.Fprintf(w, "Hello!")
}

func middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Before handler")
		next.ServeHTTP(w, r)
		fmt.Println("After handler")
	})
}

func main() {
	// Wrap handler with middleware
	h := middleware(http.HandlerFunc(handler))

	http.ListenAndServe(":8080", h)
}
