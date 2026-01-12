package main

import (
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
)

func main() {
	file, err := os.OpenFile("/root/test2", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		fmt.Println(err)
		return

	}
	logrus.SetOutput(file)
	logrus.Println("Hello World LogRus")
}
