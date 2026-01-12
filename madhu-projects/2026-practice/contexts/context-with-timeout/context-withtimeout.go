package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Create a context that cancels after 2 seconds
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()

	// Start task in background
	go performTask(ctx)

	// Wait for something to happen
	select {
	case <-ctx.Done():
		fmt.Println("Task timed out")
	}

}

func performTask(ctx context.Context) {
	select {
	case <-time.After(5 * time.Second):
		fmt.Println("Task completed successfully")

	}
}
