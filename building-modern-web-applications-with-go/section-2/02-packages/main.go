package main

import (
	"log"

	"github.com/madhu/myniceprogram/helpers"
)

func main() {
	log.Println("Hello Madhu")

	var myVar helpers.Madhustruct
	myVar.TypeName = "Madhu"
	myVar.TypeNumber = 9

	log.Println(myVar)
	log.Println(myVar.TypeName)
}
