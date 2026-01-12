package main

import (
	"fmt"
	"os"
)

func main() {
	f, err := os.ReadFile("filename.ext")

	if err != nil {
		//log.Fatal(err)
		fmt.Println("test")
	}

	fmt.Println(f)

}
