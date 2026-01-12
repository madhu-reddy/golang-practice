package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	// Start a worker
	go worker(ctx)

	// Let it run for 3 seconds
	time.Sleep(3 * time.Second)

	// You decide to stop it
	cancel()

	// Wait a moment to see the result
	time.Sleep(1 * time.Second)
}

func worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker stopped")
			return
		default:
			fmt.Println("Working...")
			time.Sleep(500 * time.Millisecond)
		}
	}
}

// Use when: You want to stop something manually (user clicks cancel, etc.)


```
Output

Working...
Working...
Working...
Working...
Working...
Working...
Worker stopped
```