package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Simulate slow database query
	result, err := slowQuery(ctx)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}
}

func slowQuery(ctx context.Context) (string, error) {
	select {
	case <-time.After(5 * time.Second):
		// Query takes 5 seconds
		return "data from database", nil

	case <-ctx.Done():
		// Context timed out (2 seconds)
		return "", ctx.Err()
	}
}

// Use when: You want automatic timeout (API calls, database queries, etc.)

```
Output:

Error: context deadline exceeded

```