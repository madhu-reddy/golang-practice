package main

import (
	"encoding/json"
	"log"
)

type Person struct {
	FirstName string `json: firstname`
	LastName  string `json: lastname`
	Age       int    `json: age`
}

func main() {
	myJson := `
	[
		{
			"firstname": "Clark",
			"lastname": "Kent",
			"age": 30
		},
		{
			"firstname": "Bruce",
			"lastname": "Wayne",
			"age": 35
		}
		
	]`

	var jsondecode []Person

	err := json.Unmarshal([]byte(myJson), &jsondecode)

	if err != nil {
		log.Println("Error unmarshalling json", err)
	}

	log.Printf("Unmarshalled or jsondecoded: %v", jsondecode)

}
