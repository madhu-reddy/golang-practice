package main

import (
	"context"
	"fmt"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	// Get values from context
	requestID := r.Context().Value("requestID")
	userID := r.Context().Value("userID")

	fmt.Println("Handler running")
	fmt.Printf("Request ID: %s, User ID: %s\n", requestID, userID)
	fmt.Fprintf(w, "Hello User %s!", userID)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Before handler")

		// Add requestID to context
		ctx := context.WithValue(r.Context(), "requestID", "req-123")
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
		fmt.Println("After handler")
	})
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Add userID to context
		ctx := context.WithValue(r.Context(), "userID", "user-456")
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}

func main() {
	// Chain: logging → auth → handler
	h := loggingMiddleware(authMiddleware(http.HandlerFunc(handler)))

	http.ListenAndServe(":8080", h)
}

/*
Time    What Happens                          Context
────    ────────────                          ───────
  1     Request arrives                       { }
  2     loggingMiddleware: "Before handler"   { }
  3     loggingMiddleware: adds requestID     { requestID }
  4     authMiddleware: adds userID           { requestID, userID }
  5     handler: "Handler running"            { requestID, userID }
  6     handler: prints IDs                   { requestID, userID }
  7     handler: sends "Hello User..."        { requestID, userID }
  8     loggingMiddleware: "After handler"    { requestID, userID }
  9     Done
*/
