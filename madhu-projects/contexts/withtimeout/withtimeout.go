package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {

	var wg sync.WaitGroup

	ctx, cancel1 := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel1()

	ctx1, cancel2 := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel2()

	wg.Add(2)
	go performTask(ctx, &wg)
	go performTask(ctx1, &wg)

	// select {
	// case <-ctx.Done():
	// 	fmt.Println("Task timed out")

	// case <-ctx1.Done():
	// 	fmt.Println("Task timed out")
	// }

	wg.Wait()
	fmt.Println("All tasks completed or timed out.")
}

func performTask(ctx context.Context, wg *sync.WaitGroup) {
	select {
	case <-time.After(5 * time.Second):
		fmt.Println("Task completed successfully")
	case <-ctx.Done():
		fmt.Println("Task timed out")
	}

	wg.Done()
}
