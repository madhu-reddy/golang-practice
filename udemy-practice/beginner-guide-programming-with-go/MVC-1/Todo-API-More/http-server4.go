package main

import (
	"MVC-1/Todo-API-More/controller"
	"MVC-1/Todo-API-More/model"
	"fmt"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql" // mysql driver
)

func main() {
	db := model.Connect()
	mux := controller.Register()
	defer db.Close()
	fmt.Println("Serving...")
	log.Fatal(http.ListenAndServe(":3000", mux))
}
