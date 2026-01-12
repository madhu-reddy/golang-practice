package main

import "fmt"

func consume(ch chan int) {
	for {
		select {
		case num := <-ch:
			fmt.Printf("%d ", num)
			break
		}
	}
}

func main() {
	ch := make(chan int)
	go consume(ch)

	for i := 0; i < 5; i++ {
		ch <- i
	}

}

/*

for { ... }: This is an infinite loop, meaning it will keep running until manually stopped or the program exits.

select { ... }: This is a Go construct that waits on multiple channel operations. It behaves like a switch, but for channels. It picks a ready channel case and executes it.

case num := <-ch:: This case waits for a value to be received from channel ch. When something is sent to ch, it receives that value into num.

fmt.Printf("%d ", num): Prints the received value.

break: This breaks only the select, not the for loop. So the loop continues forever.



The answer is Nondeterministic since we did not use wait groups, and the main function can exit at any point in time, without waiting for the goroutine to finish.

Had we used the goroutine, 0 1 2 3 4 would be the right answer.

*/
