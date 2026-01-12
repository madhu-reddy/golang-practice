package main

import (
	"fmt"
	"os"
)

func main() {
	path := "/home/madhu/test1"
	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Error: ", err)

	}

	b := make([]byte, 4)
	for {
		n, err := file.Read(b)
		if err != nil {
			fmt.Println("Error: ", err)
			break
		}
		fmt.Println(b[0:n])
		fmt.Println(string(b[0:n]))

	}
}
