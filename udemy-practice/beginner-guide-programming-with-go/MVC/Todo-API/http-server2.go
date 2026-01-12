package main

import (
	"MVC/Todo-API/controller"
	"net/http"
)

func main() {
	mux := controller.Register()
	http.ListenAndServe(":3000", mux)
}
