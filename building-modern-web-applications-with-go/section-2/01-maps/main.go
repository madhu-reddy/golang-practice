package main

import "log"

func main() {
	//myMap := make(map[string]string)
	myMap := make(map[string]int)

	myMap["first"] = 1
	myMap["second"] = 2

	log.Println(myMap["first"])
	log.Println(myMap["second"])

}
