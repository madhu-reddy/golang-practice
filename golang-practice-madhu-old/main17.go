package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Product struct {
	Id       int
	Name     string
	Quantity int
	Price    float64
}

var Products []Product

func homePage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the homepage")
	fmt.Println("Endpoint Hit: homePage")
}

func returnAllProducts(w http.ResponseWriter, r *http.Request) {
	log.Println("Endpoint hit: returnAllProducts")
	json.NewEncoder(w).Encode(Products)
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	log.Println(r.URL.Path)
	vars := mux.Vars(r)
	key := vars["id"]

	for _, product := range Products {
		if strconv.Itoa(product.Id) == key {
			json.NewEncoder(w).Encode(product)
		}
	}
}
func handleRequests() {
	myRouter := mux.NewRouter().StrictSlash(true)
	myRouter.HandleFunc("/products", returnAllProducts)
	myRouter.HandleFunc("/product/{id}", getProduct)
	myRouter.HandleFunc("/", homePage)

	http.ListenAndServe(":10000", myRouter)

}

func main() {
	Products = []Product{
		Product{Id: 1, Name: "Chair", Quantity: 100, Price: 100.00},
		Product{Id: 2, Name: "Desk", Quantity: 200, Price: 200.00},
	}
	handleRequests()
}
