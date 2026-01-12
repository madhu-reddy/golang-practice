package main

import (
	"fmt"
	"os"
)

func main() {

	f, _ := os.Open("temp.txt")
	b := make([]byte, 50)
	for {
		n, err := f.Read(b)
		fmt.Println((b[0:n]))
		if err != nil {
			break
		}
	}
}
