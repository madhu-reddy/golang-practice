package main

import (
	"fmt"
	"os"
	"time"
)

func test(c chan int, quits chan struct{}) {
	for {
		time.Sleep(time.Second)
		select {
		case <-c:
			fmt.Println("Received")
		case <-quits:
			fmt.Println("Quit")
			os.Exit(0)
		}
	}
}

func main() {
	c := make(chan int)
	quits := make(chan struct{})

	go func() { // Anonymous Goroutine, sends "1 to the c channel" and an "empty struct (struct{}) to the quits channel"
		c <- 1
		time.Sleep(500 * time.Millisecond)
		quits <- struct{}{}

	}()

	go test(c, quits)
	//time.Sleep(3 * time.Second)
	select {}
}

/*
select {} without case statements will block the execution indefinitely until the program is explicitly stopped (e.g., by pressing Ctrl+C).
time.Sleep() pauses the execution of the current goroutine for a specified duration, but it does not block indefinitely unless specified.


Multiple Channels with select:

select allows you to block on multiple channels simultaneously.
It chooses whichever channel is ready first and proceeds with that case. If no channels are ready, it blocks until one becomes available.
*/
