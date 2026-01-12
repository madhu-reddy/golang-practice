package controller

import (
	"MVC/Todo-API/model"
	"MVC/Todo-API/views"
	"net/http"
)

// Ping handles the /ping route
func Ping(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		data := model.Response{
			Code: http.StatusOK,
			Body: "pong",
		}
		views.RenderJSON(w, data) // Send the response using the View
	}
}

// Register registers all routes for the application
func Register() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", Ping) // Register the /ping route
	return mux
}
