package main
import "fmt"
import "time"

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go goOne(ch1)
	go goTwo(ch2)

	select {
		case val1 := <- ch1:
			fmt.Println(val1)
			break
			fmt.Println("After break, so this statement doesn't execute")
    	case val2 := <-ch2:
			fmt.Println(val2)
			break
			fmt.Println("After break, so this statement doesn't execute")

	}
	time.Sleep(2 * time.Second)
}

func goTwo(ch2 chan string) {
	ch2 <- "Channel - 2"
}

func goOne(ch1 chan string) {
	ch1 <- "Channel - 1"
}