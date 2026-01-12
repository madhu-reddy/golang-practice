package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(http.ResponseWriter, *http.Request) {
		fmt.Fprint(w)
		

	}
}