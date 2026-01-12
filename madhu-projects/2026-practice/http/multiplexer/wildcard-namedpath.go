package main

import (
	"fmt"
	"net/http"
)

func listUsers(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "GET - List all users")
}

func createUser(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "POST - Create user")
}

func getUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fmt.Fprintf(w, "GET - User ID: %s", id)
}

func updateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fmt.Fprintf(w, "PUT - Update user ID: %s", id)
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fmt.Fprintf(w, "DELETE - Delete user ID: %s", id)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", listUsers)
	mux.HandleFunc("POST /users", createUser)
	mux.HandleFunc("GET /users/{id}", getUser)
	mux.HandleFunc("PUT /users/{id}", updateUser)
	mux.HandleFunc("DELETE /users/{id}", deleteUser)
	http.ListenAndServe(":8080", mux)
}

/*
Pattern:  GET /users/{id}
                    ^^^^
                    This is the wildcard

URL: /users/123  → {id} captures "123"
URL: /users/abc  → {id} captures "abc"
URL: /users/john → {id} captures "john"

Wildcard = the {id} part in the pattern. It's a placeholder that matches any value in that URL segment.

*/
