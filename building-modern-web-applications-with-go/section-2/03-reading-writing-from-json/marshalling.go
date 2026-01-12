package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type Person struct {
	Name string `json: name`
	Age  int    `json: age`
}

func main() {
	var mySlice []Person
	var m1 Person

	m1.Name = "John"
	m1.Age = 30
	mySlice = append(mySlice, m1)

	m1.Name = "Jane"
	m1.Age = 25
	mySlice = append(mySlice, m1)

	newJson, err := json.MarshalIndent(mySlice, "", "  ")
	if err != nil {
		log.Println("error marshalling", err)

	}

	fmt.Println(string(newJson))
}
