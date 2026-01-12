package main

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker: received cancel signal")
			return
		default:
			// Simulate work
			fmt.Println("Worker: working")
			time.Sleep(time.Second)
		}
	}
}

func main() {
	// Create a context with cancelation
	ctx, cancel := context.WithCancel(context.Background())

	// Start a worker goroutine with the context
	go worker(ctx)

	// Cancel the context after 3 seconds
	time.Sleep(3 * time.Second)
	cancel()
	time.Sleep(time.Second) // Wait for worker to receive cancel signal
	fmt.Println("Main: canceled")
}
