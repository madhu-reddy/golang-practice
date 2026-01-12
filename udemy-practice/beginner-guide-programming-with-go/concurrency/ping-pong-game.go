package main

import (
	"fmt"
	"time"
)

// The pinger prints a ping and waits for a pong
func pinger(pinger <-chan int, ponger chan<- int) {
	for {
		<-pinger
		fmt.Println("ping")
		time.Sleep(time.Second)
		ponger <- 1
	}
}

// The ponger prints a pong and waits for a ping
func ponger(pinger chan<- int, ponger <-chan int) {
	for {
		<-ponger
		fmt.Println("pong")
		time.Sleep(time.Second)
		pinger <- 1
	}
}

func main() {
	ping := make(chan int) // Create an unbuffered channel of type int
	pong := make(chan int)

	go pinger(ping, pong)
	go ponger(ping, pong)

	// The main goroutine starts the ping/pong by sending into the ping channel
	ping <- 1 // This sends an initial value (1) into the ping channel. The pinger goroutine is waiting on <-ping. When this value arrives, pinger starts its work.

	for {
		// Block the main thread until an interrupt
		time.Sleep(time.Second)
	}
}

/*

The pinger function:
Receives the 1 from the ping channel.
Prints "ping".
Sends a value (1) to the pong channel.
The ponger function:
Receives the 1 from the pong channel.
Prints "pong".
Sends a value (1) to the ping channel.
This process repeats indefinitely, creating an alternating sequence of "ping" and "pong".



func ponger(pinger chan<- int, ponger <-chan int)
pinger chan<- int: This channel is send-only for the ponger function. The function can only send values to it (e.g., pinger <- value).
ponger <-chan int: This channel is receive-only for the ponger function. The function can only receive values from it (e.g., value := <-ponger).

func pinger(pinger <-chan int, ponger chan<- int)
pinger <-chan int: This indicates that the pinger parameter is a receive-only channel. You can only receive data from pinger using <-pinger.
ponger chan<- int: This indicates that the ponger parameter is a send-only channel. You can only send data to ponger using ponger <- value.

<-ponger (or) <-pinger
It means "receive a value from the channel but do nothing with it." Essentially, the received value is consumed (read) and discarded without being stored or used further in the program.
*/
