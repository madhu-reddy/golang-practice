package main

import (
	"fmt"
	"strings"
)

func main() {
	reader := strings.NewReader("Let us catch up over a cup of coffee")
	var n int
	var err error
	buf := make([]byte, 5)
	for {
		n, err = reader.Read(buf)
		//fmt.Println(string(buf[:n]), err)
		fmt.Println((buf[:n]))
		if err != nil {
			break
		}
	}

}
