package main

import "log"

type User struct {
	Firstname string
	Lastname  string
}

func main() {
	myMap := make(map[string]User)

	medata := User{
		Firstname: "Madhu",
		Lastname:  "Kunta",
	}
	myMap["maddy"] = medata

	log.Println(myMap)
	log.Println(myMap["maddy"])
	log.Println(myMap["maddy"].Firstname)
}
